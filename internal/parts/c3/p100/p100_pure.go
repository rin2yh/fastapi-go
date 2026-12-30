//go:build !arm64 && !amd64

package p100

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p99"
	"unsafe"
)

func Fn2027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bt, b, ah, bu, C, ai, Q, aj, R, ak, bv, bw, S, al, T, am int32
	var D, bx, by, bz, bA, bB, an, U, V, ao, bC, ap, aq, W, o, p int32
	var bD, bE, bF, bG, ar, as, E, bH, X, at, bI, au, av, t, bJ, bK int32
	var aw, ax, ay, az, aA, d, aB, aC, bL, bM, q, Y, Z, aD, bN, bO int32
	var c, u, aE, aF, aG, bP, aH, aa, bQ, aI, bR, bS, h, bT, bU, v int32
	var w, aJ, aK, ab, ac, aL, aM, e, f, F, G, bV, bW, l, aN, H int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, bX, aW, ad, bY, aX, bZ, b0, aY int32
	var g, ae, aZ, b1, b2, b3, a0, b4, b5, b6, x, b7, b8, b9, ca, r int32
	var y, a1, I, a2, a3, z, n, a4, a5, a6, a7, a8, af, a9, s, J int32
	var ba, bb, bc, ag, i, bd, be, bf, bg, j, k, bh, bi, K, bj, bk int32
	var L, bl, bm, A, N, cb, cc, cd, O, bn, bo, P, bp, bq, br, B int32
	var ce, bs int64
	_, _, _ = bz, bJ, cd
	bt = m.G0
	b = bt - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ah = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	ce = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ce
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
	ai = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 28527
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 20997
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, D+99579, b)
	a = m.M
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bp {
		goto h
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bq
	if bq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	br = m.G1
	Fn1806(m, br+28504, 595, br+1136)
	a = m.M
	B = 0
e:
	m.G0 = b + 80
	return B
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bn {
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bo
	if bo != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 28527
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 20997
	cb = m.G15
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, N+99579, b+32)
	a = m.M
	goto c
H:
	A = o + 2
	goto a
I:
	A = o + 3
	goto a
f:
	as = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2])))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3])))
	if at < 1 {
		goto t
	}
	bI = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if bI != 16 {
		goto t
	}
	au = m.G1
	av = at + -1
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[3]))) = av
	t = *(*int32)(unsafe.Add(a, uint32(au+849524+av<<2)+2308))
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(t))) = bs
	bJ = m.Env.PyObject_Init(m, t, E)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	d = t
J:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = X
	aB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aB {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aB + 1
K:
	aC = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[5])))
	q = Fn1797(m, bM, b+64, 1)
	a = m.M
	if q != 0 {
		goto L
	}
	Y = 598
	Z = d
u:
	aD = m.G1
	Fn1806(m, aD+28504, Y, aD+1136)
	a = m.M
	j = 0
	k = Z
b:
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto v
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		B = j
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bl {
		B = j
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bm
	if bm != 0 {
		B = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = j
	goto e
w:
	an = (2 - l2) & 3
	if an == 0 {
		W = l2
		goto M
	}
	U = l2
	V = b + 56 + l2<<2
	ao = an
N:
	bC = *(*int32)(unsafe.Add(a, uint32(V)))
	if bC == 0 {
		A = U
		goto a
	}
	ap = U + 1
	aq = ao + -1
	if aq != 0 {
		U = ap
		V = V + 4
		ao = aq
		goto N
	}
	W = ap
M:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = W
	p = b + 56 + W<<2
O:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if bD == 0 {
		A = o
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bE != 0 {
		goto P
	}
	A = o + 1
	goto a
E:
	bA = m.G1
	bB = Fn1933(m, l3, ai, b+64, b+56, l2, C, bA+28527)
	a = m.M
	if bB < 0 {
		goto c
	}
	goto w
r:
	if l2 != 2 {
		goto G
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto f
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	bv = m.G1
	bw = Fn1933(m, l3, ai, b+64, b+56, l2, C, bv+28527)
	a = m.M
	if bw < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
F:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto s
P:
	bF = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bF == 0 {
		goto H
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bG == 0 {
		goto I
	}
	ar = o + 4
	if ar != 2 {
		o = ar
		p = p + 16
		goto O
	}
	goto f
L:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[4])))
	c = Fn1798(m, q, bO)
	a = m.M
	if c != 0 {
		goto U
	}
	s = q
	J = 598
j:
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		goto x
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	bc = m.G1
	Fn1806(m, bc+28504, J, bc+1136)
	a = m.M
	ag = 0
	if c == ag {
		j = ag
		k = d
		goto b
	}
	i = ag
k:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto y
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if i != 0 {
		goto V
	}
	j = 0
	k = d
	goto b
t:
	bK = *(*int32)(unsafe.Add(a, uint32(E)+152))
	aw = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, E, 0)
	a = m.M
	if aw != 0 {
		d = aw
		goto J
	}
	ax = 595
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		Y = ax
		Z = ay
		goto u
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	Y = ax
	Z = aA
	goto u
U:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	if u == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
W:
	bP = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[6])))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aI == 0 {
		goto X
	}
	bR = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, aa, aH)
	a = m.M
	h = bR
Y:
	if h != 0 {
		goto Z
	}
	z = 603
	n = c
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if h == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto m
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	a8 = m.G1
	Fn1806(m, a8+28504, z, a8+1136)
	a = m.M
aa:
	i = 0
	goto k
X:
	bS = m.Env.PyObject_GetAttr(m, aa, aH)
	a = m.M
	h = bS
	goto Y
n:
	a9 = m.G1
	Fn1806(m, a9+28504, af, a9+1136)
	a = m.M
	goto aa
Z:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = m.G23
	if bT == bU {
		goto ab
	}
	e = 0
	f = c
	F = b + 64 | 4
	G = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
	bV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	bW = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[7])))
	if l == 0 {
		goto ac
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aN + 1
ad:
	H = m.Env.PyObject_Vectorcall(m, f, F, G, l)
	a = m.M
	if e == 0 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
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
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if H != 0 {
		goto ae
	}
	af = 600
	goto n
ab:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ + 1
af:
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
ag:
	ab = 2
	ac = b + 64
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		e = w
		f = v
		F = ac
		G = ab
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		e = w
		f = v
		F = ac
		G = ab
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = w
	f = v
	F = ac
	G = ab
	goto o
ac:
	I = 600
	if e == 0 {
		z = I
		n = f
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		z = I
		n = f
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		z = I
		n = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	z = I
	n = f
	goto g
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	bX = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[8])))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(bY)+76))
	if aX == 0 {
		goto ah
	}
	bZ = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, ad, aW, H)
	a = m.M
	aY = bZ
ai:
	if 0 <= aY {
		goto aj
	}
	af = 605
	goto n
ah:
	b0 = m.Env.PyObject_SetAttr(m, ad, aW, H)
	a = m.M
	aY = b0
	goto ai
aj:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		af = 607
		goto n
	}
	ae = 607
	aZ = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[9])))
	b2 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[10])))
	b3 = m.Env.PyDict_SetItem(m, g, b1, b2)
	a = m.M
	if b3 < 0 {
		s = g
		J = ae
		goto j
	}
	a0 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[11])))
	b5 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[12])))
	b6 = m.Env.PyDict_SetItem(m, g, b4, b5)
	a = m.M
	if b6 < 0 {
		s = g
		J = ae
		goto j
	}
	x = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[13])))
	b8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15])))
	ca = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[16])))
	r = Fn1801(m, x+682220, b7, d, b8, b9, ca)
	a = m.M
	if r == 0 {
		s = g
		J = ae
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = g
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
	if y == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		i = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a1 + 1
	i = r
	goto k
V:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		j = i
		k = d
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		j = i
		k = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = i
	k = d
	goto b
}
func Fn2029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, b, af, bq, D, ag, R, ah, S, ai, br, bs, T, aj, U, ak int32
	var E, bt, bu, bv, bw, bx, al, V, W, am, by, an, ao, X, p, q int32
	var bz, bA, bB, bC, ap, aq, F, bD, l, ar, bE, as, at, u, bF, bG int32
	var au, av, aw, ax, ay, i, az, bH, bI, r, Y, Z, aA, bJ, bK, c int32
	var v, aB, aC, aD, bL, aE, bM, aF, bN, bO, g, bP, bQ, w, x, aG int32
	var aH, aa, ab, aI, aJ, d, e, G, H, bR, n, aK, I, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, bS, aT, bT, aU, bU, bV, aV, f, ac, aW, bW int32
	var bX, bY, aX, bZ, b0, b1, y, b2, b3, b4, b5, s, z, aY, J, aZ int32
	var a0, A, o, a1, a2, a3, a4, a5, ad, a6, t, K, a7, a8, a9, ae int32
	var h, ba, bb, bc, bd, j, k, be, bf, L, bg, bh, N, bi, bj, B int32
	var O, b6, b7, b8, P, bk, bl, Q, bm, bn, bo, C int32
	var b9 int64
	_, _, _ = bv, bF, b8
	bp = m.G0
	b = bp - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	af = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	b9 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	if l3 == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto r
	}
	ag = l1 + l2<<2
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
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 26295
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 20997
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, E+99579, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bn
	if bn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	bo = m.G1
	Fn1806(m, bo+26272, 620, bo+1136)
	a = m.M
	C = 0
e:
	m.G0 = b + 80
	return C
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 26295
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 20997
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, O+99579, b+32)
	a = m.M
	goto c
H:
	B = p + 2
	goto a
I:
	B = p + 3
	goto a
f:
	aq = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[19])))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[20])))
	if ar < 1 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bE != 12 {
		goto t
	}
	as = m.G1
	at = ar + -1
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[20]))) = at
	u = *(*int32)(unsafe.Add(a, uint32(as+849524+at<<2)+2344))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	bF = m.Env.PyObject_Init(m, u, F)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	i = u
J:
	az = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[5])))
	r = Fn1797(m, bI, b+64, 1)
	a = m.M
	if r != 0 {
		goto K
	}
	Y = 623
	Z = i
u:
	aA = m.G1
	Fn1806(m, aA+26272, Y, aA+1136)
	a = m.M
	j = 0
	k = Z
b:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto v
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto i
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		C = j
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		C = j
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		C = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	C = j
	goto e
w:
	al = (2 - l2) & 3
	if al == 0 {
		X = l2
		goto L
	}
	V = l2
	W = b + 56 + l2<<2
	am = al
M:
	by = *(*int32)(unsafe.Add(a, uint32(W)))
	if by == 0 {
		B = V
		goto a
	}
	an = V + 1
	ao = am + -1
	if ao != 0 {
		V = an
		W = W + 4
		am = ao
		goto M
	}
	X = an
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = X
	q = b + 56 + X<<2
N:
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if bz == 0 {
		B = p
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bA != 0 {
		goto O
	}
	B = p + 1
	goto a
E:
	bw = m.G1
	bx = Fn1933(m, l3, ag, b+64, b+56, l2, D, bw+26295)
	a = m.M
	if bx < 0 {
		goto c
	}
	goto w
r:
	if l2 != 2 {
		goto G
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto f
s:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	br = m.G1
	bs = Fn1933(m, l3, ag, b+64, b+56, l2, D, br+26295)
	a = m.M
	if bs < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
F:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto s
O:
	bB = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bB == 0 {
		goto H
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bC == 0 {
		goto I
	}
	ap = p + 4
	if ap != 2 {
		p = ap
		q = q + 16
		goto N
	}
	goto f
K:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[21])))
	c = Fn1798(m, r, bK)
	a = m.M
	if c != 0 {
		goto T
	}
	t = r
	K = 623
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		goto x
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	a9 = m.G1
	Fn1806(m, a9+26272, K, a9+1136)
	a = m.M
	ae = 0
	if c == ae {
		j = ae
		k = i
		goto b
	}
	h = ae
k:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto y
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if h != 0 {
		goto U
	}
	j = 0
	k = i
	goto b
t:
	bG = *(*int32)(unsafe.Add(a, uint32(F)+152))
	au = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, F, 0)
	a = m.M
	if au != 0 {
		i = au
		goto J
	}
	av = 620
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		Y = av
		Z = aw
		goto u
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	Y = av
	Z = ay
	goto u
T:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
	if v == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
V:
	bL = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[6])))
	bM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if aF == 0 {
		goto W
	}
	bN = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, l, aE)
	a = m.M
	g = bN
X:
	if g != 0 {
		goto Y
	}
	A = 628
	o = c
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if g == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	a5 = m.G1
	Fn1806(m, a5+26272, A, a5+1136)
	a = m.M
Z:
	h = 0
	goto k
W:
	bO = m.Env.PyObject_GetAttr(m, l, aE)
	a = m.M
	g = bO
	goto X
n:
	a6 = m.G1
	Fn1806(m, a6+26272, ad, a6+1136)
	a = m.M
	goto Z
Y:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G23
	if bP == bQ {
		goto aa
	}
	d = 0
	e = c
	G = b + 64 | 4
	H = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bR = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[7])))
	if n == 0 {
		goto ab
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aK + 1
ac:
	I = m.Env.PyObject_Vectorcall(m, e, G, H, n)
	a = m.M
	if d == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if I != 0 {
		goto ad
	}
	ad = 625
	goto n
aa:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aG + 1
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + 1
af:
	aa = 2
	ab = b + 64
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		d = x
		e = w
		G = ab
		H = aa
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		d = x
		e = w
		G = ab
		H = aa
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = x
	e = w
	G = ab
	H = aa
	goto o
ab:
	J = 625
	if d == 0 {
		A = J
		o = e
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		A = J
		o = e
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		A = J
		o = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	A = J
	o = e
	goto g
ad:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = I
	bS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[8])))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if aU == 0 {
		goto ag
	}
	bU = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, l, aT, I)
	a = m.M
	aV = bU
ah:
	if 0 <= aV {
		goto ai
	}
	ad = 630
	goto n
ag:
	bV = m.Env.PyObject_SetAttr(m, l, aT, I)
	a = m.M
	aV = bV
	goto ah
ai:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		ad = 632
		goto n
	}
	ac = 632
	aW = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[9])))
	bX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[22])))
	bY = m.Env.PyDict_SetItem(m, f, bW, bX)
	a = m.M
	if bY < 0 {
		t = f
		K = ac
		goto j
	}
	aX = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[11])))
	b0 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[23])))
	b1 = m.Env.PyDict_SetItem(m, f, bZ, b0)
	a = m.M
	if b1 < 0 {
		t = f
		K = ac
		goto j
	}
	y = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
	b3 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
	b5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[25])))
	s = Fn1801(m, y+682248, b2, i, b3, b4, b5)
	a = m.M
	if s == 0 {
		t = f
		K = ac
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = f
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	if z == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		h = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aY + 1
	h = s
	goto k
U:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		j = h
		k = i
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		j = h
		k = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = h
	k = i
	goto b
}
func Fn2530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, b, w, bP, T, U, aq, V, bQ, bR, ar, bS, as, bT, at, W int32
	var au, bU, av, bV, aw, X, ax, bW, ay, bX, az, Y, aA, bY, aB, bZ int32
	var aC, Z, aD, b0, aE, b1, aF, aa, b2, x, b3, b4, b5, y, aG, aH int32
	var ab, aI, b6, o, b7, aJ, aK, b8, aL, b9, ca, aM, ac, cb, cc, aN int32
	var z, cd, ce, cf, A, aO, aP, B, aQ, aR, C, aS, aT, D, aU, aV int32
	var E, aW, aX, aY, cg, ch, ad, ci, cj, p, q, ae, af, ag, ah, c int32
	var aZ, ck, a0, a1, r, k, a2, cl, F, a3, a4, a5, a6, a7, a8, a9 int32
	var d, e, ba, cm, ai, cn, s, bb, bc, co, cp, cq, bd, i, cr, cs int32
	var aj, ak, be, bf, bg, bh, l, j, bi, bj, ct, n, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, al, am, G, an, ao, bt, bu, H, I, J, K int32
	var bv, bw, f, g, h, bx, t, L, u, by, bz, bA, bB, N, bC, bD int32
	var O, bE, bF, P, bG, bH, Q, bI, bJ, R, bK, bL, S, bM, bN, v int32
	var ap, cu, cv, cw int64
	_, _ = b5, cf
	bO = m.G0
	b = bO - 128
	m.G0 = b
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	w = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bP
	cu = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cw
	if l3 == 0 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto e
	}
	if T == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 68942
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 100125
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, z+99579, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	aY = m.G1
	Fn2362(m, aY+68916, 1826, aY+2486)
	a = m.M
	v = 0
d:
	m.G0 = b + 128
	return v
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ + 1
I:
	ck = m.G5
	if q == ck {
		goto J
	}
	a0 = 1860
	a1 = m.Env.PyObject_Size(m, c)
	a = m.M
	if a1 != -1 {
		goto K
	}
	f = 0
	g = c
	h = a0
a:
	bx = m.G1
	Fn2362(m, bx+68916, h, bx+2486)
	a = m.M
	t = f
	L = g
	u = 0
L:
	if t == 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto l
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		goto u
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
u:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bE {
		goto n
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bF
	if bF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		goto o
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bH
	if bH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == 0 {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bK {
		goto q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bL
	if bL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
q:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		v = u
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		v = u
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bN
	if bN != 0 {
		v = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	v = u
	goto d
v:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	if 1073741823 < ad {
		goto M
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = ad + 1
M:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	q = p
	ae = p
	af = p
	ag = p
	ah = p
	goto k
w:
	cg = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ad = ch
	goto v
s:
	if l2 != 1 {
		goto H
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aI {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	b6 = m.G5
	o = *(*int32)(unsafe.Add(a, uint32(b6)))
	if o < 1073741824 {
		goto O
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b7
P:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	b8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	ac = b8
Q:
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cb
	if 1073741823 < ac {
		goto w
	}
	cc = m.G5
	aN = ac + 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = aN
	ad = aN
	goto v
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
t:
	V = 0
	bQ = m.G1
	bR = Fn2467(m, l3, l1+l2<<2, b+96, V, b+64, l2, T, bQ+68942, V)
	a = m.M
	if bR < V {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ar != 0 {
		W = ar
		goto R
	}
	bS = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < as {
		goto S
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = as + 1
S:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	W = at
R:
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au != 0 {
		X = au
		goto T
	}
	bU = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < av {
		goto U
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = av + 1
U:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	X = aw
T:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ax != 0 {
		Y = ax
		goto V
	}
	bW = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ay {
		goto W
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = ay + 1
W:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	Y = az
V:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aA != 0 {
		Z = aA
		goto X
	}
	bY = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aB {
		goto Y
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aB + 1
Y:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	Z = aC
X:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aD != 0 {
		aa = aD
		goto Z
	}
	b0 = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aE {
		goto aa
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = aE + 1
aa:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	aa = aF
Z:
	if l2 != 0 {
		q = W
		ae = aa
		af = X
		ag = Y
		ah = Z
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b2 != 0 {
		q = W
		ae = aa
		af = X
		ag = Y
		ah = Z
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 68942
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 100125
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, x+99579, b+32)
	a = m.M
	goto e
G:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	goto t
ac:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = o + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	if o < 1073741822 {
		goto ad
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b9
	goto w
O:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	if o != 1073741823 {
		goto ac
	}
	goto P
ad:
	ca = m.G5
	aM = o + 3
	*(*int32)(unsafe.Add(a, uint32(ca))) = aM
	ac = aM
	goto Q
x:
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		f = I
		g = J
		h = K
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		f = I
		g = J
		h = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	f = I
	g = J
	h = K
	goto a
y:
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bt {
		goto z
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bu
	if bu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	if al == 0 {
		f = am
		g = an
		h = ao
		goto a
	}
	H = al
	I = am
	J = an
	K = ao
	goto x
b:
	ba = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[30])))
	ai = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[31])))
	cn = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cm, ai, cn)
	a = m.M
	if s == 0 {
		goto ae
	}
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		i = s
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bb + 1
	i = s
A:
	cr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cs = m.G23
	if cr == cs {
		goto af
	}
	l = i
	j = 0
	bi = b + 96 | 4
	bj = -2147483648
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	ct = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[32])))
	if n == 0 {
		goto ah
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bk + 1
ai:
	bl = m.Env.PyObject_Vectorcall(m, l, bi, bj, n)
	a = m.M
	if j == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto B
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		goto C
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	if br != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if bl != 0 {
		t = d
		L = e
		u = bl
		goto L
	}
	f = d
	g = e
	h = 1864
	goto a
J:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		d = a7
		e = c
		goto b
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	d = a9
	e = c
	goto b
K:
	r = m.Env.PyLong_FromSsize_t(m, a1)
	a = m.M
	if r == 0 {
		f = 0
		g = c
		h = a0
		goto a
	}
	k = m.Env.PyList_New(m, int32(1))
	a = m.M
	if k == 0 {
		f = r
		g = c
		h = 1861
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a2 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a2 + 1
aj:
	cl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(cl))) = q
	F = m.Env.PyNumber_Add(m, c, k)
	a = m.M
	if F == 0 {
		al = 0
		am = r
		G = k
		an = c
		ao = 1861
		goto y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(a5 <= 1073741823) {
		d = r
		e = F
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		d = r
		e = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = r
	e = F
	goto b
ae:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto E
	}
	co = m.G18
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, bc, cp)
	a = m.M
	if cq != 0 {
		goto ak
	}
	f = d
	g = e
	h = 1864
	goto a
E:
	bd = Fn2378(m, ai)
	a = m.M
	if bd != 0 {
		i = bd
		goto A
	}
	f = d
	g = e
	h = 1864
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
af:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < be {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = be + 1
al:
	bf = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bf {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bf + 1
am:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	l = aj
	j = ak
	bi = b + 96
	bj = 1
	goto ag
ah:
	bs = 1864
	if j == 0 {
		H = l
		I = d
		J = e
		K = bs
		goto x
	}
	al = l
	am = d
	G = j
	an = e
	ao = bs
	goto y
}
func Fn2566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, b, f, bU, j, C, D, ag, E, bV, bW, ah, bX, ai, bY, aj int32
	var F, ak, bZ, al, b0, am, G, an, b1, ao, b2, ap, H, aq, b3, ar int32
	var b4, as, I, at, b5, au, b6, av, J, aw, b7, ax, b8, ay, K, az int32
	var b9, aA, ca, aB, L, aC, cb, aD, cc, aE, N, aF, cd, aG, ce, aH int32
	var O, aI, cf, aJ, cg, aK, P, aL, ch, aM, ci, aN, Q, cj, k, ck int32
	var cl, cm, l, aO, aP, cn, aQ, co, aR, R, aS, cp, aT, cq, aU, S int32
	var aV, cr, aW, cs, aX, T, aY, ct, aZ, cu, a0, U, a1, cv, a2, cw int32
	var a3, V, a4, cx, a5, cy, a6, W, a7, cz, a8, cA, a9, X, ba, cB int32
	var bb, cC, bc, Y, bd, cD, be, cE, bf, Z, bg, cF, bh, cG, bi, aa int32
	var bj, cH, bk, cI, bl, n, o, p, q, r, s, t, u, v, w, x int32
	var bm, cJ, cK, ab, cL, i, bn, y, cM, cN, cO, z, ac, A, bo, bp int32
	var bq, br, bs, cP, cQ, cR, bt, d, cS, cT, ad, ae, bu, bv, bw, bx int32
	var c, e, by, bz, bA, cU, g, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, af, B, bP, bQ, bR, bS int32
	var h, cV, cW, cX, cY, cZ, c0 int64
	_, _ = cm, cO
	bT = m.G0
	b = bT - 176
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	f = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	cV = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c0
	if l3 == 0 {
		goto i
	}
	j = 0
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < j {
		z = j
		goto c
	}
	if C == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 67029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 100125
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, y+99579, b)
	a = m.M
	z = 0
c:
	ac = z
q:
	A = *(*int32)(unsafe.Add(a, uint32(b+64+ac)))
	if A == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bp
	if bp != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
d:
	bq = ac + 4
	if bq != 48 {
		ac = bq
		goto q
	}
	br = m.G1
	Fn2362(m, br+67003, 3540, br+2486)
	a = m.M
	bS = 0
r:
	m.G0 = b + 176
	return bS
k:
	af = 0
s:
	B = *(*int32)(unsafe.Add(a, uint32(b+64+af)))
	if B == 0 {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bP {
		goto e
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bQ
	if bQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
e:
	bR = af + 4
	if bR != 48 {
		af = bR
		goto s
	}
	bS = bO
	goto r
a:
	bN = m.G1
	Fn2362(m, bN+67003, 3587, bN+2486)
	a = m.M
	bO = 0
	goto k
f:
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cT = m.G23
	if cS == cT {
		goto t
	}
	c = 0
	e = d
	by = b + 112 | 4
	bz = -2147483648
u:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	bA = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cU
	g = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[41])))
	if g == 0 {
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bB + 1
w:
	bC = m.Env.PyObject_Vectorcall(m, e, by, bz, g)
	a = m.M
	if c == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bF {
		goto l
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bG
	if bG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if bC == 0 {
		goto a
	}
	bO = bC
	goto k
x:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto y
	}
	cP = m.G18
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, bs, cQ)
	a = m.M
	if cR == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	bt = Fn2378(m, ab)
	a = m.M
	if bt == 0 {
		goto a
	}
	d = bt
	goto f
b:
	bm = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cK = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[30])))
	ab = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[42])))
	cL = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, cK, ab, cL)
	a = m.M
	if i == 0 {
		goto x
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		d = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bn + 1
	d = i
	goto f
i:
	if l2 != 1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if aO < 1073741824 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
A:
	cn = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aQ {
		goto B
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = aQ + 1
B:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	R = aR
C:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aS != 0 {
		S = aS
		goto D
	}
	cp = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aT {
		goto E
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aT + 1
E:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	S = aU
D:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aV != 0 {
		T = aV
		goto F
	}
	cr = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aW {
		goto G
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = aW + 1
G:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	T = aX
F:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aY != 0 {
		U = aY
		goto H
	}
	ct = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aZ {
		goto I
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aZ + 1
I:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	U = a0
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a1 != 0 {
		V = a1
		goto J
	}
	cv = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < a2 {
		goto K
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = a2 + 1
K:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	V = a3
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a4 != 0 {
		W = a4
		goto L
	}
	cx = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < a5 {
		goto M
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = a5 + 1
M:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	W = a6
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a7 != 0 {
		X = a7
		goto N
	}
	cz = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < a8 {
		goto O
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = a8 + 1
O:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a9
	X = a9
N:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ba != 0 {
		Y = ba
		goto P
	}
	cB = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < bb {
		goto Q
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = bb + 1
Q:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	Y = bc
P:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bd != 0 {
		Z = bd
		goto R
	}
	cD = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < be {
		goto S
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = be + 1
S:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	Z = bf
R:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bg != 0 {
		aa = bg
		goto T
	}
	cF = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < bh {
		goto U
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = bh + 1
U:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	aa = bi
T:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bj != 0 {
		n = T
		o = S
		p = U
		q = V
		r = W
		s = R
		t = X
		u = Y
		v = Z
		w = aa
		x = bj
		goto b
	}
	cH = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < bk {
		goto V
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = bk + 1
V:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	n = T
	o = S
	p = U
	q = V
	r = W
	s = R
	t = X
	u = Y
	v = Z
	w = aa
	x = bl
	goto b
j:
	E = 0
	bV = m.G1
	bW = Fn2467(m, l3, l1+l2<<2, b+112, E, b+64, l2, C, bV+67029, E)
	a = m.M
	if bW < E {
		z = j
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah != 0 {
		F = ah
		goto W
	}
	bX = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ai {
		goto X
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = ai + 1
X:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	F = aj
W:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak != 0 {
		G = ak
		goto Y
	}
	bZ = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < al {
		goto Z
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = al + 1
Z:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	G = am
Y:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an != 0 {
		H = an
		goto aa
	}
	b1 = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ao {
		goto ab
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = ao + 1
ab:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	H = ap
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aq != 0 {
		I = aq
		goto ac
	}
	b3 = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ar {
		goto ad
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ar + 1
ad:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	I = as
ac:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if at != 0 {
		J = at
		goto ae
	}
	b5 = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < au {
		goto af
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = au + 1
af:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	J = av
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aw != 0 {
		K = aw
		goto ag
	}
	b7 = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ax {
		goto ah
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = ax + 1
ah:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	K = ay
ag:
	az = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if az != 0 {
		L = az
		goto ai
	}
	b9 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aA {
		goto aj
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = aA + 1
aj:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	L = aB
ai:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aC != 0 {
		N = aC
		goto ak
	}
	cb = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aD {
		goto al
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = aD + 1
al:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	N = aE
ak:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aF != 0 {
		O = aF
		goto am
	}
	cd = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aG {
		goto an
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = aG + 1
an:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	O = aH
am:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI != 0 {
		P = aI
		goto ao
	}
	cf = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < aJ {
		goto ap
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = aJ + 1
ap:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	P = aK
ao:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aL != 0 {
		Q = aL
		goto aq
	}
	ch = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aM {
		goto ar
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = aM + 1
ar:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	Q = aN
aq:
	if l2 != 0 {
		n = H
		o = G
		p = I
		q = J
		r = K
		s = F
		t = L
		u = N
		v = O
		w = P
		x = Q
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cj != 0 {
		n = H
		o = G
		p = I
		q = J
		r = K
		s = F
		t = L
		u = N
		v = O
		w = P
		x = Q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 67029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 100125
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, k+99579, b+32)
	a = m.M
	z = j
	goto c
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ag {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	goto j
z:
	*(*int32)(unsafe.Add(a, uint32(l))) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aP != 0 {
		R = aP
		goto C
	}
	goto A
t:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bu {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bu + 1
at:
	bv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bv {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bv + 1
au:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto n
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	c = ae
	e = ad
	by = b + 112
	bz = 1
	goto u
v:
	if c == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn4264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bp, b, bq, S, T, ad, br, ae, bs, o, K, bt, bu, bv, L int32
	var af, f, ag, bw, U, bx, A, ah, N, by, bz, bA, ai, aj, ak, bB int32
	var bC, bD, al, am, i, bE, an, bF, ao, bG, bH, g, ap, aq, bI, ar int32
	var bJ, as, bK, bL, t, bM, bN, V, W, at, au, av, aw, ax, B, u int32
	var ay, az, c, aA, aB, aC, aD, aE, aF, bO, bP, bQ, bR, aG, aH, aI int32
	var p, aJ, bS, aK, bT, aL, bU, bV, j, aM, bW, X, bX, C, aN, aO int32
	var bY, bZ, b0, aP, k, b1, aQ, b2, aR, b3, b4, q, aS, aT, aU, d int32
	var aV, aW, aX, aY, b5, b6, b7, b8, aZ, a0, r, a1, b9, a2, ca, a3 int32
	var cb, cc, h, a4, cd, Y, ce, D, a5, a6, cf, cg, ch, a7, l, ci int32
	var a8, cj, a9, ck, cl, s, ba, bb, v, bc, bd, be, bf, E, Z, aa int32
	var ab, O, F, P, Q, bg, bh, G, H, I, bi, bj, w, x, y, z int32
	var bk, bl, n, bm, e, R, bn, bo, J int32
	var cm int64
	_, _ = bv, bA
	ac = 0
	bp = m.G0
	b = bp - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	bq = m.G1
	cm = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cm
	if l3 == ac {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto c
	}
	if S == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 42263
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 100125
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, N+99579, b)
	a = m.M
c:
	am = m.G1
	Fn4056(m, am+42256, 660, am+2134)
	a = m.M
	J = 0
d:
	m.G0 = b + 64
	return J
a:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		J = e
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bn {
		J = e
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bo
	if bo != 0 {
		J = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	J = e
	goto d
b:
	bm = m.G1
	Fn4056(m, bm+42256, n, bm+2134)
	a = m.M
	e = 0
	goto a
f:
	bE = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[46])))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ao == 0 {
		goto L
	}
	bG = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, i, an)
	a = m.M
	g = bG
M:
	if g != 0 {
		goto N
	}
	G = i
	H = 0
	I = 661
o:
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		w = H
		x = I
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		w = H
		x = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	w = H
	x = I
e:
	if w == 0 {
		n = x
		goto b
	}
	y = w
	z = x
g:
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		n = z
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		n = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = z
	goto b
O:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto p
	}
	bB = m.G18
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, ak, bC)
	a = m.M
	if bD != 0 {
		goto P
	}
	n = 661
	goto b
Q:
	if o == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
h:
	ag = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[44])))
	U = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[45])))
	bx = *(*int32)(unsafe.Add(a, uint32(U)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bw, U, bx)
	a = m.M
	if A == 0 {
		goto O
	}
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		i = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
	i = A
	goto f
m:
	if l2 != 1 {
		goto K
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	f = L
	goto h
n:
	br = m.G1
	ae = 0
	bs = Fn4199(m, l3, l1+l2<<2, b+56, b+52, l2, S, br+42263, ae)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bs < ae {
		goto Q
	}
	if l2 != 0 {
		f = o
		goto h
	}
	if o != 0 {
		f = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 42263
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 100125
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, K+99579, b+32)
	a = m.M
	goto c
J:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	goto n
p:
	al = Fn4080(m, U)
	a = m.M
	if al != 0 {
		i = al
		goto f
	}
	n = 661
	goto b
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
L:
	bH = m.Env.PyObject_GetAttr(m, i, an)
	a = m.M
	g = bH
	goto M
N:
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
	bI = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[47])))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if as == 0 {
		goto T
	}
	bK = m.T0[as].(func(*base.Module, int32, int32) int32)(m, f, ar)
	a = m.M
	t = bK
U:
	if t != 0 {
		goto V
	}
	y = g
	z = 661
	goto g
T:
	bL = m.Env.PyObject_GetAttr(m, f, ar)
	a = m.M
	t = bL
	goto U
V:
	bM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bN = m.G23
	if bM == bN {
		goto W
	}
	ax = b + 60
	B = g
	u = 0
	ay = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	az = 0
	c = Fn4081(m, B, ax, ay, az)
	a = m.M
	if u == az {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	if c != 0 {
		goto Y
	}
	n = 661
	goto b
W:
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
Z:
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
aa:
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
	ax = b + 56
	B = V
	u = W
	ay = 2
	goto X
Y:
	bO = m.G9
	if c == bO {
		goto u
	}
	bP = m.G10
	if c == bP {
		goto u
	}
	bQ = m.G5
	if c != bQ {
		goto ab
	}
u:
	bR = m.G9
	aI = base.B2i32(c == bR)
ac:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI != 0 {
		goto ad
	}
	if 1073741823 < p {
		goto v
	}
	aJ = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	bS = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[48])))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aL == 0 {
		goto ae
	}
	bU = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, f, aK)
	a = m.M
	j = bU
af:
	if j != 0 {
		goto ag
	}
	n = 662
	goto b
j:
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto w
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	if O == 0 {
		w = P
		x = Q
		goto e
	}
	G = O
	H = P
	I = Q
	goto o
k:
	O = 0
	F = Z
	P = aa
	Q = ab
	goto j
ab:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aG <= aH {
		aI = aH
		goto ac
	}
	Z = c
	aa = aG
	ab = 661
	goto k
ag:
	aM = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[44])))
	X = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[45])))
	bX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, bW, X, bX)
	a = m.M
	if C == 0 {
		goto ah
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		k = C
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aN + 1
	k = C
x:
	b1 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[49])))
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aR == 0 {
		goto ai
	}
	b3 = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, k, aQ)
	a = m.M
	q = b3
aj:
	aS = 662
	if q == 0 {
		Z = j
		aa = k
		ab = aS
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	d = Fn4265(m, j, q)
	a = m.M
	if d != 0 {
		goto ak
	}
	O = q
	F = j
	P = 0
	Q = aS
	goto j
ad:
	if 1073741823 < p {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	if p == 1073741823 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	goto a
ae:
	bV = m.Env.PyObject_GetAttr(m, f, aK)
	a = m.M
	j = bV
	goto af
z:
	Z = j
	aa = 0
	ab = 662
	goto k
ah:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto al
	}
	bY = m.G18
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, aO, bZ)
	a = m.M
	if b0 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aP = Fn4080(m, X)
	a = m.M
	if aP == 0 {
		goto z
	}
	k = aP
	goto x
ai:
	b4 = m.Env.PyObject_GetAttr(m, k, aQ)
	a = m.M
	q = b4
	goto aj
ak:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	b5 = m.G9
	if d == b5 {
		goto C
	}
	b6 = m.G10
	if d == b6 {
		goto C
	}
	b7 = m.G5
	if d != b7 {
		goto am
	}
C:
	b8 = m.G9
	a0 = base.B2i32(d == b8)
an:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0 == 0 {
		goto ao
	}
	if 1073741823 < r {
		goto D
	}
	a1 = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	b9 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[50])))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if a3 == 0 {
		goto ap
	}
	cb = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, f, a2)
	a = m.M
	h = cb
aq:
	if h != 0 {
		goto ar
	}
	n = 663
	goto b
am:
	aZ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aZ {
		a0 = aZ
		goto an
	}
	w = d
	x = 662
	goto e
ar:
	a4 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[44])))
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[45])))
	ce = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cd, Y, ce)
	a = m.M
	if D == 0 {
		goto as
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		l = D
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a5 + 1
	l = D
E:
	ci = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[51])))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if a9 == 0 {
		goto at
	}
	ck = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, l, a8)
	a = m.M
	s = ck
au:
	if s != 0 {
		goto av
	}
	G = l
	H = h
	I = 663
	goto o
ao:
	if r <= 1073741823 {
		goto aw
	}
	e = d
	goto a
ap:
	cc = m.Env.PyObject_GetAttr(m, f, a2)
	a = m.M
	h = cc
	goto aq
aw:
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	if r == 1073741823 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		e = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = d
	goto a
as:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto F
	}
	cf = m.G18
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, a6, cg)
	a = m.M
	if ch != 0 {
		goto ax
	}
	y = h
	z = 663
	goto g
F:
	a7 = Fn4080(m, Y)
	a = m.M
	if a7 != 0 {
		l = a7
		goto E
	}
	y = h
	z = 663
	goto g
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
at:
	cl = m.Env.PyObject_GetAttr(m, l, a8)
	a = m.M
	s = cl
	goto au
av:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto G
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	v = Fn4226(m, h, s)
	a = m.M
	if v == 0 {
		O = 0
		F = s
		P = h
		Q = 663
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto H
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto I
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
	if E == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E
	if E != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	e = v
	goto a
}
func Fn4298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, c, bs, H, I, ae, J, af, K, ag, L, ah, N, ai, O int32
	var aj, P, ak, Q, al, bt, am, bu, bv, bw, R, an, ao, bx, i, ap int32
	var j, aq, by, ar, bz, as, k, bA, bB, at, bC, bD, bE, bF, au, bG int32
	var bH, av, bI, aw, bJ, ax, l, bK, S, bL, T, ay, U, az, V, aA int32
	var W, aB, X, aC, Y, aD, Z, aE, aa, aF, bM, bN, ab, aG, aH, bO int32
	var n, aI, ac, aJ, bP, aK, bQ, aL, ad, bR, bS, aM, bT, bU, bV, bW int32
	var aN, bX, bY, aO, bZ, aP, b0, aQ, d, b1, aR, aS, b2, b3, b4, e int32
	var f, g, b5, b6, o, p, aT, aU, q, aV, aW, r, aX, aY, s, aZ int32
	var a0, t, a1, a2, u, a3, a4, v, a5, a6, w, a7, a8, a9, x, b7 int32
	var b8, b9, y, ba, bb, z, bc, bd, A, be, bf, B, bg, bh, C, bi int32
	var bj, D, bk, bl, E, bm, bn, F, bo, bp, bq, h int32
	var G, ca, cb, cc, cd int64
	_, _, _ = b1, b4, b9
	br = m.G0
	b = br - 144
	m.G0 = b
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	c = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	ca = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	if l3 == 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto d
	}
	if H == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	case 8:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 56740
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 20997
	b1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto K
	}
	aR = d + 4790
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	if l2 < 2 {
		goto M
	}
	aS = 8
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, d+99579, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z == 0 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if A == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if B == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if C == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if D == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if E == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if F == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	bq = m.G1
	Fn4056(m, bq+56733, 1075, bq+2134)
	a = m.M
	h = 0
c:
	m.G0 = b + 144
	return h
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 56740
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 20997
	b7 = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, x+99579, b+32)
	a = m.M
	goto d
a:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	o = Fn4299(m, b5, b6, e, g, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if s == 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto o
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if u == 0 {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto q
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	v = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if v == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	w = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if w == 0 {
		h = o
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		h = o
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		h = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	h = o
	goto c
s:
	switch l2 + -2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto O
	default:
		goto J
	}
t:
	bt = m.G1
	am = 0
	bu = Fn4199(m, l3, l1+l2<<2, b+64, b+112, l2, H, bt+56740, am)
	a = m.M
	if bu < am {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bv != 0 {
		goto P
	}
	bw = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[57])))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
P:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ao != 0 {
		j = ao
		goto R
	}
	bx = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[57])))
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ap + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	j = i
R:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aq != 0 {
		k = aq
		goto T
	}
	by = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ar {
		goto U
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ar + 1
U:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	k = as
T:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bA != 0 {
		goto V
	}
	bB = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < at {
		goto W
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = at + 1
W:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bD
V:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bE != 0 {
		goto X
	}
	bF = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < au {
		goto Y
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = au + 1
Y:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bH
X:
	av = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if av != 0 {
		l = av
		goto Z
	}
	bI = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < aw {
		goto aa
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aw + 1
aa:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	l = ax
Z:
	if 1 < uint32(l2) {
		e = j
		f = l
		g = k
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bK == 0 {
		a9 = l2
		goto B
	}
	S = l2 + 1
	if S == 2 {
		e = j
		f = l
		g = k
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b+112+S<<2)))
	if bL == 0 {
		a9 = S
		goto B
	}
	e = j
	f = l
	g = k
	goto a
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	goto t
v:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	goto u
w:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	goto v
x:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	goto w
y:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = L
	goto x
z:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = K
	goto y
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = J
	goto z
I:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I
	goto A
C:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aF {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aF + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	bM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bM != 0 {
		goto al
	}
	bN = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[57])))
	aG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aG {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aG + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
al:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aH != 0 {
		ac = aH
		goto an
	}
	bO = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[57])))
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aI + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	ac = n
an:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aJ != 0 {
		ad = aJ
		goto ap
	}
	bP = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < aK {
		goto aq
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aK + 1
aq:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	ad = aL
ap:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bR != 0 {
		goto ar
	}
	bS = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < aM {
		goto as
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = aM + 1
as:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
ar:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bV != 0 {
		goto at
	}
	bW = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aN {
		goto au
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aN + 1
au:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
at:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aO != 0 {
		e = ac
		f = aO
		g = ad
		goto a
	}
	bZ = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aP {
		goto av
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aP + 1
av:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	e = ac
	f = aQ
	g = ad
	goto a
D:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aD {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aD + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	goto C
E:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aC {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aC + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	goto D
F:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aB {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aB + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	goto E
G:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aA {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aA + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	goto F
H:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	goto G
O:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ay {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ay + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T
	goto H
K:
	aR = d + 5543
	goto L
M:
	aS = 2
	goto N
}
func Fn4319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b1, b, b2, ad, ae, az, b3, aA, b4, o, C, b5, b6, b7, D int32
	var aB, k, af, aC, b8, ag, b9, v, aD, E, ca, cb, cc, aE, aF, aG int32
	var cd, ce, cf, aH, ah, aI, aJ, aK, c, cg, aL, ch, ci, cj, aM, ck int32
	var cl, aN, cm, aO, aP, aQ, aR, p, aS, aT, cn, co, ai, aj, aU, aV int32
	var cp, F, G, ak, al, w, aW, aX, aY, aZ, a0, d, a1, a2, H, g int32
	var h, i, cq, l, a3, a4, a5, u, a6, a7, am, e, I, a8, cr, cs int32
	var a9, ba, bb, bc, an, ct, bd, cu, ao, J, K, be, L, x, j, q int32
	var n, cv, cw, bf, cx, ap, bg, aq, bh, ar, bi, N, as, bj, cy, cz int32
	var cA, bk, bl, y, bm, bn, bo, bp, cB, cC, f, bq, br, cD, cE, cF int32
	var cG, bs, bt, bu, bv, bw, bx, by, bz, at, bA, bB, bC, bD, bE, bF int32
	var bG, bH, z, A, O, P, Q, R, bI, bJ, S, T, U, V, W, bK int32
	var bL, bM, bN, bO, bP, X, bQ, bR, bS, au, av, aw, ax, Y, Z, aa int32
	var ab, bT, bU, r, s, t, bV, bW, bX, bY, ac, bZ, b0, B int32
	var cH int64
	_, _, _ = b7, cc, cj
	ay = 0
	b1 = m.G0
	b = b1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	b2 = m.G1
	cH = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cH
	if l3 == ay {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto a
	}
	if ad == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E + 10901
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E + 100125
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, E+99579, b+16)
	a = m.M
a:
	aK = m.G1
	Fn4056(m, aK+10894, 1375, aK+2134)
	a = m.M
	B = 0
c:
	m.G0 = b + 96
	return B
d:
	if t == 0 {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bV {
		goto g
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bW
	if bW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	if r == 0 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bX {
		goto h
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bY
	if bY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ac == 0 {
		B = s
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bZ {
		B = s
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b0
	if b0 != 0 {
		B = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	B = s
	goto c
t:
	bT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bT {
		r = Y
		s = Z
		t = aa
		goto d
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bU
	if bU != 0 {
		r = Y
		s = Z
		t = aa
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	r = Y
	s = Z
	t = aa
	goto d
u:
	if ax == 0 {
		r = au
		s = av
		t = aw
		goto d
	}
	Y = au
	Z = av
	aa = aw
	ab = ax
	goto t
v:
	X = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if X == 0 {
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bQ {
		goto i
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bR
	if bR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	bS = m.G1
	Fn4056(m, bS+10894, bN, bS+2134)
	a = m.M
	au = bM
	av = 0
	aw = bO
	ax = bP
	goto u
w:
	cg = m.G5
	if c != cg {
		goto O
	}
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aL + 15672
	ch = m.G4
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, aL+99830, b)
	a = m.M
P:
	aW = 0
	aX = 1376
Q:
	aY = 0
	S = aW
	T = aY
	U = aY
	V = aX
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	bM = T
	bN = V
	bO = U
	bP = S
	goto v
R:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto x
	}
	cd = m.G18
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aG, ce)
	a = m.M
	if cf != 0 {
		goto S
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = aH
T:
	aJ = 0
	bM = aI
	bN = 1376
	bO = aJ
	bP = aJ
	goto v
U:
	if o == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
l:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	aC = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[44])))
	ag = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[59])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b8, ag, b9)
	a = m.M
	if v == af {
		goto R
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aD + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	c = v
	goto w
r:
	if l2 != 1 {
		goto N
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aB + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	k = D
	goto l
s:
	b3 = m.G1
	aA = 0
	b4 = Fn4199(m, l3, l1+l2<<2, b+72, b+68, l2, ad, b3+10901, aA)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b4 < aA {
		goto U
	}
	if l2 != 0 {
		k = o
		goto l
	}
	if o != 0 {
		k = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 10901
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C + 100125
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, C+99579, b+48)
	a = m.M
	goto a
M:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	goto s
x:
	ah = Fn4080(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	if ah != 0 {
		c = ah
		goto w
	}
	aI = 0
	goto T
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto z
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	g = H
	h = H
	i = H
m:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cq = Fn4301(m, d, aZ, b+92, b+84, b+88, a0)
	a = m.M
	switch cq + 1 {
	case 0:
		O = g
		P = h
		Q = i
		R = 1376
		goto A
	case 1:
		goto Y
	default:
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if g == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if i == a5 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	am = 0
	e = Fn4259(m, u, am, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	I = 1377
	if e == am {
		z = h
		A = I
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cr = m.G31
	if a8 == cr {
		goto Z
	}
	cs = m.G32
	if a8 != cs {
		goto aa
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		L = a9
		x = a9
		goto p
	}
	bb = ba + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	bc = 0
	ao = bb
	J = bc
	K = bc
ab:
	if 1073741823 < ao {
		L = J
		x = K
		goto p
	}
	be = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		L = J
		x = K
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	L = J
	x = K
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	j = h
	q = L
ac:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x != 0 {
		goto ad
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cw = m.G31
	bf = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cv != cw {
		goto ae
	}
	if bf <= q {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(cx+q<<2)))
	bg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bg < 1073741824 {
		ar = ap
		bi = bg
		goto B
	}
	N = ap
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	y = N
	bm = q + 1
af:
	if j == 0 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bp {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bp + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	f = m.Env.PyObject_VectorcallMethod(m, cC, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto D
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if f == 0 {
		goto E
	}
	cD = m.G9
	if f == cD {
		goto F
	}
	cE = m.G10
	if f == cE {
		goto F
	}
	cF = m.G5
	if f != cF {
		goto ah
	}
F:
	cG = m.G9
	bt = base.B2i32(f == cG)
ai:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto G
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	if bt == bw {
		j = y
		q = bm
		goto ac
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bx + 1
aj:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto H
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bA {
		goto I
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bB
	if bB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	Y = y
	Z = l
	aa = u
	ab = l
	goto t
J:
	aZ = 0
	a0 = aR
	d = p
	goto y
O:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = m.G11
	cl = m.G1
	if aM == ck {
		goto ak
	}
	aN = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[61])))
	cm = m.G33
	if aM != cm {
		goto al
	}
ak:
	aO = m.Env.PyDict_Size(m, c)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if aP <= 1073741823 {
		goto am
	}
	ak = aO
	al = 1
	w = c
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	if w != 0 {
		aZ = ak
		a0 = al
		d = w
		goto y
	}
	goto P
al:
	if aN == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aR = 0
	p = m.Env.PyObject_VectorcallMethod(m, aN, b+72, int32(-2147483647), aR)
	a = m.M
	if p != 0 {
		goto ao
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	aW = aS
	aX = 1376
	goto Q
am:
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + aQ
	ak = aO
	al = aQ
	w = c
	goto K
f:
	ak = F
	al = 0
	w = G
	goto K
an:
	cp = m.Env.PyObject_GetIter(m, c)
	a = m.M
	F = 0
	G = cp
	goto f
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cn = m.G32
	if aT == cn {
		goto J
	}
	co = m.G31
	if aT == co {
		goto J
	}
	ai = m.Env.PyObject_GetIter(m, p)
	a = m.M
	aj = 0
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		F = aj
		G = ai
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		F = aj
		G = ai
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	F = aj
	G = ai
	goto f
A:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		S = O
		T = P
		U = Q
		V = R
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		S = O
		T = P
		U = Q
		V = R
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	S = O
	T = P
	U = Q
	V = R
	goto j
b:
	O = l
	P = z
	Q = u
	R = A
	goto A
E:
	z = y
	A = 1378
	goto b
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	bE = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
		bH = bE
		goto ap
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF + 1
	bH = bG
ap:
	au = h
	av = bH
	aw = i
	ax = g
	goto u
aa:
	an = m.Env.PyObject_GetIter(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	if an == 0 {
		z = h
		A = I
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(ct)+112))
	if bd == 0 {
		z = h
		A = I
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = cu
	J = -1
	K = bd
	goto ab
e:
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		g = l
		h = j
		i = u
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		g = l
		h = j
		i = u
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = l
	h = j
	i = u
	goto m
ad:
	as = m.T0[x].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	if as != 0 {
		y = as
		bm = q
		goto af
	}
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto e
	}
	cy = m.G27
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = Fn4100(m, bj, cz)
	a = m.M
	if cA == 0 {
		z = j
		A = I
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(ar))) = bi + 1
	N = ar
	goto C
ae:
	if bf <= q {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n+q<<2+16)))
	bh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bh {
		N = aq
		goto C
	}
	ar = aq
	bi = bh
	goto B
ah:
	bs = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bs < 0 {
		goto E
	}
	bt = bs
	goto ai
}
func Fn5668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b5, b, b6, ab, ac, aB, ad, b7, b8, q, J, b9, ca, cb, K int32
	var aC, v, aD, j, L, cc, cd, ce, aE, aF, cf, aG, cg, aH, ch, ci int32
	var e, aI, aJ, cj, ck, aK, aL, aM, N, cl, aN, ae, af, aO, cm, O int32
	var ag, P, Q, aP, R, d, w, aQ, r, h, i, cn, co, aR, cp, ah int32
	var aS, ai, aT, aU, aj, ak, aV, aW, cq, cr, cs, al, aX, aY, aZ, a0 int32
	var a1, a2, a3, c, a4, ct, cu, a5, a6, S, a7, cv, a8, am, a9, ba int32
	var x, cw, cx, cy, cz, an, bb, bc, cA, cB, cC, T, bd, ao, be, bf int32
	var bg, ap, y, z, bh, bi, g, bj, bk, cD, aq, s, A, bl, cE, cF int32
	var bm, bn, bo, bp, bq, f, t, br, bs, bt, bu, bv, bw, cG, cH, u int32
	var bx, by, bz, ar, cI, as, cJ, at, bA, bB, U, au, bC, bD, bE, cK int32
	var bF, bG, cL, cM, cN, V, bH, bI, bJ, bK, W, X, Y, Z, B, av int32
	var aw, ax, ay, az, bL, bM, C, D, E, F, G, bN, bO, k, l, n int32
	var o, p, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var H, aa, b3, b4, I int32
	var cO int64
	_, _, _, _, _ = cb, ce, cz, cC, cN
	aA = 0
	b5 = m.G0
	b = b5 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	b6 = m.G1
	cO = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cO
	if l3 == aA {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto a
	}
	if ab == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 11397
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 100125
	cc = m.G15
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, L+99579, b+48)
	a = m.M
a:
	b1 = m.G1
	Fn5423(m, b1+11364, 552, b1+1681)
	a = m.M
	I = 0
c:
	m.G0 = b + 112
	return I
v:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa == 0 {
		I = H
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b3 {
		I = H
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4
	if b4 != 0 {
		I = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	I = H
	goto c
b:
	b2 = m.G1
	Fn5423(m, b2+11364, 553, b2+1681)
	a = m.M
	H = aD
	goto v
P:
	cf = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[63])))
	cg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aH == 0 {
		goto Q
	}
	ch = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, v, aG)
	a = m.M
	e = ch
R:
	if e != 0 {
		goto S
	}
	aI = 0
	ae = aI
	af = aI
w:
	aO = 0
	k = ae
	l = af
	n = 0
	o = aO
	p = aO
d:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto x
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if k == 0 {
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		goto i
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bS
	if bS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bT {
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bV {
		goto k
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bW
	if bW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto l
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bY
	if bY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if o == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
T:
	if q == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
m:
	aD = 0
	j = m.Env.PyList_New(m, aD)
	a = m.M
	if j != 0 {
		goto P
	}
	goto b
t:
	if l2 != 1 {
		goto O
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aC {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aC + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	v = K
	goto m
u:
	ad = 0
	b7 = m.G1
	b8 = Fn5541(m, l3, l1+l2<<2, b+104, ad, b+100, l2, ab, b7+11397, ad)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if b8 < ad {
		goto T
	}
	if l2 != 0 {
		v = q
		goto m
	}
	if q != 0 {
		v = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J + 11397
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J + 100125
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, J+99579, b+80)
	a = m.M
	goto a
N:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aB {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aB + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	goto u
Q:
	ci = m.Env.PyObject_GetAttr(m, v, aG)
	a = m.M
	e = ci
	goto R
e:
	aQ = 0
	r = R
	h = aQ
	i = aQ
W:
	if w != 0 {
		goto X
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G31
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cn != co {
		goto Y
	}
	if aR <= r {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(cp+r<<2)))
	aS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aS < 1073741824 {
		aU = aS
		aj = ah
		goto y
	}
	ak = ah
z:
	a3 = r + 1
	c = ak
Z:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = m.G32
	if a4 == ct {
		goto aa
	}
	cu = m.G31
	if a4 != cu {
		goto ab
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5 != 2 {
		x = a5
		goto A
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a7 {
		a8 = a6
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a7 + 1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = cv
ac:
	am = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a9 <= 1073741823 {
		bf = S
		bg = a9
		ap = am
		goto B
	}
	y = S
	z = am
C:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		f = y
		t = z
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi == 0 {
		bo = y
		bp = c
		bq = z
		goto D
	}
	f = y
	t = z
g:
	if h == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto n
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if i == 0 {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bv + 1
ad:
	bw = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	u = m.Env.PyObject_VectorcallMethod(m, cH, b+104, int32(-2147483646), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto E
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bz = 0
	if u != 0 {
		goto ae
	}
	ar = 0
	B = f
	av = ar
	aw = bz
	ax = ar
	ay = ar
	az = t
F:
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto G
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	C = av
	D = az
	E = aw
	F = ax
	G = ay
af:
	if D == 0 {
		k = C
		l = d
		n = E
		o = F
		p = G
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bN {
		k = C
		l = d
		n = E
		o = F
		p = G
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		k = C
		l = d
		n = E
		o = F
		p = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	k = C
	l = d
	n = E
	o = F
	p = G
	goto d
H:
	if 1073741823 < ag {
		R = O
		d = P
		w = Q
		goto e
	}
	aP = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		R = O
		d = P
		w = Q
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	R = O
	d = P
	w = Q
	goto e
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	O = -1
	ag = cm
	P = N
	Q = aN
	goto H
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cj = m.G31
	if aJ == cj {
		goto ah
	}
	ck = m.G32
	if aJ != ck {
		goto ai
	}
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK <= 1073741823 {
		goto aj
	}
	R = 0
	d = e
	w = 0
	goto e
ai:
	N = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if N != 0 {
		goto ak
	}
	ae = e
	af = 0
	goto w
aj:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	aM = 0
	O = aM
	ag = aL
	P = e
	Q = aM
	goto H
ak:
	cl = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cl)+112))
	if aN != 0 {
		goto ag
	}
	ae = e
	af = N
	goto w
p:
	if h == 0 {
		C = W
		D = i
		E = X
		F = Y
		G = Z
		goto af
	}
	B = h
	av = W
	aw = X
	ax = Y
	ay = Z
	az = i
	goto F
I:
	W = 0
	X = bI
	Y = bJ
	Z = bK
	goto p
h:
	bH = 0
	W = c
	X = bH
	Y = bH
	Z = V
	goto p
al:
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	cK = Fn5550(m)
	a = m.M
	if cK != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC
	bF = m.G1
	if s != 0 {
		goto an
	}
	bG = 20997
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bF + bG
	cL = m.G26
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, bF+42843, b+32)
	a = m.M
am:
	bI = s
	bJ = 0
	bK = 0
	goto I
f:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto K
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	if h == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if i == 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto r
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	H = j
	goto v
X:
	aV = m.T0[w].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aV != 0 {
		a3 = r
		c = aV
		goto Z
	}
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto f
	}
	cq = m.G27
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = Fn5458(m, aW, cr)
	a = m.M
	if cs != 0 {
		goto ap
	}
	al = 0
	bI = al
	bJ = al
	bK = al
	goto I
y:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU + 1
	ak = aj
	goto z
Y:
	if aR <= r {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+16+r<<2)))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aT {
		ak = ai
		goto z
	}
	aU = aT
	aj = ai
	goto y
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
L:
	goto al
D:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	f = bo
	t = bq
	goto g
ab:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if g != 0 {
		goto aq
	}
	V = 0
	goto h
B:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bg + 1
	y = bf
	z = ap
	goto C
ar:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bd {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bd + 1
as:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741824 <= be {
		y = T
		z = ao
		goto C
	}
	bf = T
	bg = be
	ap = ao
	goto B
A:
	if x < 3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cw = m.G1
	cx = m.G26
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, cw+99663, b)
	a = m.M
	V = 0
	goto h
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba == 2 {
		goto ar
	}
	x = ba
	goto A
at:
	an = 0
	if x < an {
		V = an
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	bb = m.G1
	if x == 1 {
		goto au
	}
	bc = 20997
av:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb + bc
	cA = m.G26
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, bb+42843, b+16)
	a = m.M
	V = an
	goto h
au:
	bc = 100125
	goto av
aq:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto M
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cD)+112))
	s = m.T0[aq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if s == 0 {
		bC = 0
		goto L
	}
	A = m.T0[aq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if A == 0 {
		bC = 1
		goto L
	}
	bl = 0
	cE = m.T0[aq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	cF = Fn5547(m, cE, 2)
	a = m.M
	if !(bl <= cF) {
		W = bl
		X = s
		Y = g
		Z = A
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		f = s
		t = A
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		f = s
		t = A
		goto g
	}
	bo = s
	bp = g
	bq = A
	goto D
ae:
	cI = *(*int32)(unsafe.Add(a, uint32(j)+16))
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cI <= as {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = as + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(cJ+as<<2))) = u
	U = 0
s:
	au = 0
	if U == au {
		r = a3
		h = f
		i = t
		goto W
	}
	B = f
	av = u
	aw = bz
	ax = au
	ay = au
	az = t
	goto F
aw:
	at = m.Env.PyList_Append(m, j, u)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bA {
		U = at
		goto s
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bB
	if bB != 0 {
		U = at
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	U = at
	goto s
an:
	bG = 100125
	goto ao
}
func Fn5669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b5, b, b6, ab, ac, aB, ad, b7, b8, q, J, b9, ca, cb, K int32
	var aC, v, aD, j, L, cc, cd, ce, aE, aF, cf, aG, cg, aH, ch, ci int32
	var e, aI, aJ, cj, ck, aK, aL, aM, N, cl, aN, ae, af, aO, cm, O int32
	var ag, P, Q, aP, R, d, w, aQ, r, h, i, cn, co, aR, cp, ah int32
	var aS, ai, aT, aU, aj, ak, aV, aW, cq, cr, cs, al, aX, aY, aZ, a0 int32
	var a1, a2, a3, c, a4, ct, cu, a5, a6, S, a7, cv, a8, am, a9, ba int32
	var x, cw, cx, cy, cz, an, bb, bc, cA, cB, cC, T, bd, ao, be, ap int32
	var bf, bg, y, z, bh, bi, g, bj, bk, cD, aq, s, A, bl, cE, cF int32
	var bm, bn, bo, bp, bq, f, t, br, bs, bt, bu, bv, bw, cG, cH, u int32
	var bx, by, bz, ar, cI, as, cJ, at, bA, bB, U, au, bC, bD, bE, cK int32
	var bF, bG, cL, cM, cN, V, bH, bI, bJ, bK, W, X, Y, Z, av, aw int32
	var ax, ay, az, B, bL, bM, C, D, E, F, G, bN, bO, k, l, n int32
	var o, p, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var H, aa, b3, b4, I int32
	var cO int64
	_, _, _, _, _ = cb, ce, cz, cC, cN
	aA = 0
	b5 = m.G0
	b = b5 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	b6 = m.G1
	cO = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cO
	if l3 == aA {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto a
	}
	if ab == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 18047
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 100125
	cc = m.G15
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, L+99579, b+48)
	a = m.M
a:
	b1 = m.G1
	Fn5423(m, b1+18014, 555, b1+1681)
	a = m.M
	I = 0
c:
	m.G0 = b + 112
	return I
v:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa == 0 {
		I = H
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b3 {
		I = H
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4
	if b4 != 0 {
		I = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	I = H
	goto c
b:
	b2 = m.G1
	Fn5423(m, b2+18014, 556, b2+1681)
	a = m.M
	H = aD
	goto v
P:
	cf = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[63])))
	cg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aH == 0 {
		goto Q
	}
	ch = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, v, aG)
	a = m.M
	e = ch
R:
	if e != 0 {
		goto S
	}
	aI = 0
	ae = aI
	af = aI
w:
	aO = 0
	k = ae
	l = af
	n = 0
	o = aO
	p = aO
d:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto x
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if k == 0 {
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		goto i
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bS
	if bS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bT {
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bV {
		goto k
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bW
	if bW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto l
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bY
	if bY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if o == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
T:
	if q == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
m:
	aD = 0
	j = m.Env.PyList_New(m, aD)
	a = m.M
	if j != 0 {
		goto P
	}
	goto b
t:
	if l2 != 1 {
		goto O
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aC {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aC + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	v = K
	goto m
u:
	ad = 0
	b7 = m.G1
	b8 = Fn5541(m, l3, l1+l2<<2, b+104, ad, b+100, l2, ab, b7+18047, ad)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if b8 < ad {
		goto T
	}
	if l2 != 0 {
		v = q
		goto m
	}
	if q != 0 {
		v = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J + 18047
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J + 100125
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, J+99579, b+80)
	a = m.M
	goto a
N:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aB {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aB + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	goto u
Q:
	ci = m.Env.PyObject_GetAttr(m, v, aG)
	a = m.M
	e = ci
	goto R
e:
	aQ = 0
	r = R
	h = aQ
	i = aQ
W:
	if w != 0 {
		goto X
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G31
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cn != co {
		goto Y
	}
	if aR <= r {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(cp+r<<2)))
	aS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aS < 1073741824 {
		aU = aS
		aj = ah
		goto y
	}
	ak = ah
z:
	a3 = r + 1
	c = ak
Z:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = m.G32
	if a4 == ct {
		goto aa
	}
	cu = m.G31
	if a4 != cu {
		goto ab
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5 != 2 {
		x = a5
		goto A
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a7 {
		a8 = a6
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a7 + 1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = cv
ac:
	am = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a9 <= 1073741823 {
		ap = am
		bf = a9
		bg = S
		goto B
	}
	y = am
	z = S
C:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		f = y
		t = z
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi == 0 {
		bo = y
		bp = c
		bq = z
		goto D
	}
	f = y
	t = z
g:
	if i == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto n
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bv + 1
ad:
	bw = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	u = m.Env.PyObject_VectorcallMethod(m, cH, b+104, int32(-2147483646), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto E
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bz = 0
	if u != 0 {
		goto ae
	}
	ar = 0
	av = f
	aw = ar
	ax = bz
	ay = ar
	az = ar
	B = t
F:
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto G
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	C = aw
	D = av
	E = ax
	F = ay
	G = az
af:
	if D == 0 {
		k = C
		l = d
		n = E
		o = F
		p = G
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bN {
		k = C
		l = d
		n = E
		o = F
		p = G
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		k = C
		l = d
		n = E
		o = F
		p = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	k = C
	l = d
	n = E
	o = F
	p = G
	goto d
H:
	if 1073741823 < ag {
		R = O
		d = P
		w = Q
		goto e
	}
	aP = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		R = O
		d = P
		w = Q
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	R = O
	d = P
	w = Q
	goto e
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	O = -1
	ag = cm
	P = N
	Q = aN
	goto H
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cj = m.G31
	if aJ == cj {
		goto ah
	}
	ck = m.G32
	if aJ != ck {
		goto ai
	}
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK <= 1073741823 {
		goto aj
	}
	R = 0
	d = e
	w = 0
	goto e
ai:
	N = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if N != 0 {
		goto ak
	}
	ae = e
	af = 0
	goto w
aj:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	aM = 0
	O = aM
	ag = aL
	P = e
	Q = aM
	goto H
ak:
	cl = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cl)+112))
	if aN != 0 {
		goto ag
	}
	ae = e
	af = N
	goto w
p:
	if i == 0 {
		C = W
		D = h
		E = X
		F = Y
		G = Z
		goto af
	}
	av = h
	aw = W
	ax = X
	ay = Y
	az = Z
	B = i
	goto F
I:
	W = 0
	X = bI
	Y = bJ
	Z = bK
	goto p
h:
	bH = 0
	W = c
	X = bH
	Y = bH
	Z = V
	goto p
al:
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	cK = Fn5550(m)
	a = m.M
	if cK != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC
	bF = m.G1
	if s != 0 {
		goto an
	}
	bG = 20997
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bF + bG
	cL = m.G26
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, bF+42843, b+32)
	a = m.M
am:
	bI = s
	bJ = 0
	bK = 0
	goto I
f:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto K
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	if i == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if h == 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto r
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	H = j
	goto v
X:
	aV = m.T0[w].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aV != 0 {
		a3 = r
		c = aV
		goto Z
	}
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto f
	}
	cq = m.G27
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = Fn5458(m, aW, cr)
	a = m.M
	if cs != 0 {
		goto ap
	}
	al = 0
	bI = al
	bJ = al
	bK = al
	goto I
y:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU + 1
	ak = aj
	goto z
Y:
	if aR <= r {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+16+r<<2)))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aT {
		ak = ai
		goto z
	}
	aU = aT
	aj = ai
	goto y
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
L:
	goto al
D:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	f = bo
	t = bq
	goto g
ab:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if g != 0 {
		goto aq
	}
	V = 0
	goto h
B:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bf + 1
	y = ap
	z = bg
	goto C
ar:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bd {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bd + 1
as:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741824 <= be {
		y = ao
		z = T
		goto C
	}
	ap = ao
	bf = be
	bg = T
	goto B
A:
	if x < 3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cw = m.G1
	cx = m.G26
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, cw+99663, b)
	a = m.M
	V = 0
	goto h
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba == 2 {
		goto ar
	}
	x = ba
	goto A
at:
	an = 0
	if x < an {
		V = an
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	bb = m.G1
	if x == 1 {
		goto au
	}
	bc = 20997
av:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb + bc
	cA = m.G26
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, bb+42843, b+16)
	a = m.M
	V = an
	goto h
au:
	bc = 100125
	goto av
aq:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto M
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cD)+112))
	s = m.T0[aq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if s == 0 {
		bC = 0
		goto L
	}
	A = m.T0[aq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if A == 0 {
		bC = 1
		goto L
	}
	bl = 0
	cE = m.T0[aq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	cF = Fn5547(m, cE, 2)
	a = m.M
	if !(bl <= cF) {
		W = bl
		X = s
		Y = g
		Z = A
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		f = A
		t = s
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		f = A
		t = s
		goto g
	}
	bo = A
	bp = g
	bq = s
	goto D
ae:
	cI = *(*int32)(unsafe.Add(a, uint32(j)+16))
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cI <= as {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = as + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(cJ+as<<2))) = u
	U = 0
s:
	au = 0
	if U == au {
		r = a3
		h = f
		i = t
		goto W
	}
	av = f
	aw = u
	ax = bz
	ay = au
	az = au
	B = t
	goto F
aw:
	at = m.Env.PyList_Append(m, j, u)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bA {
		U = at
		goto s
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bB
	if bB != 0 {
		U = at
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	U = at
	goto s
an:
	bG = 100125
	goto ao
}
func Fn5894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, bp, b, H, I, J, U, K, V, L, W, bq, br, X, bs, r int32
	var Y, k, Z, bt, s, aa, l, bu, N, bv, O, bw, P, ab, Q, ac int32
	var R, ad, bx, t, ae, by, u, af, v, bz, bA, bB, h, i, bC, ag int32
	var ah, c, bD, ai, bE, bF, n, aj, ak, bG, bH, bI, bJ, bK, al, bL int32
	var am, bM, an, bN, bO, ao, bP, ap, bQ, aq, bR, bS, ar, bT, as, bU int32
	var at, bV, bW, au, bX, av, bY, aw, bZ, b0, ax, ay, az, aA, b1, aB int32
	var b2, b3, aC, aD, aE, aF, b4, aG, b5, b6, aH, b7, e, b8, aI, b9 int32
	var aJ, ca, cb, aK, aL, aM, cc, f, cd, aN, ce, aO, cf, cg, aP, aQ int32
	var aR, g, ch, aS, ci, aT, cj, ck, aU, aV, aW, aX, aY, aZ, o, p int32
	var a0, a1, d, a2, j, w, a3, a4, x, a5, a6, y, a7, a8, z, a9 int32
	var ba, A, bb, bc, S, B, cl, cm, cn, C, bd, be, D, bf, bg, E int32
	var bh, bi, F, bj, bk, G, bl, bm, bn, q int32
	var bo, co, cp, cq int64
	_, _ = bB, cn
	T = 0
	bp = m.G0
	b = bp - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	H = m.G1
	co = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	if l3 == T {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 20997
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, v+99579, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	bn = m.G1
	Fn5784(m, bn+72732, 73, bn+1243)
	a = m.M
	q = 0
d:
	m.G0 = b + 128
	return q
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 20997
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, B+99579, b+32)
	a = m.M
	goto e
b:
	bC = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[71])))
	if bD == 0 {
		goto s
	}
	ai = 81
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[82])))
	n = Fn5780(m, bF)
	a = m.M
	if n == 0 {
		d = ai
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bG = m.G5
	if n != bG {
		goto s
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[83])))
	bJ = m.G37
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	al = 0
	Fn5825(m, bK, bI, al, al)
	a = m.M
	d = ai
a:
	a2 = m.G1
	Fn5784(m, a2+72732, d, a2+1243)
	a = m.M
	j = 0
u:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto l
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto n
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		q = j
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		q = j
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		q = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = j
	goto d
o:
	if l2 != 3 {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ab {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ab + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ac {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ac + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ad {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ad + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	bx = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[69])))
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	by = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[70])))
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = af + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	h = u
	i = t
	goto b
p:
	bq = m.G1
	br = Fn5888(m, l3, l1+l2<<2, b+64, b+96, l2, I, bq+76841)
	a = m.M
	if br < 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if X != 0 {
		k = X
		goto G
	}
	bs = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[69])))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	k = r
G:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Z != 0 {
		l = Z
		goto I
	}
	bt = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[70])))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	l = s
I:
	if 2 < uint32(l2) {
		h = l
		i = k
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bu != 0 {
		goto K
	}
	S = l2
	goto j
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	goto p
r:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	goto q
z:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	goto r
K:
	N = l2 + 1
	if N == 3 {
		h = l
		i = k
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b+96+N<<2)))
	if bv == 0 {
		S = N
		goto j
	}
	O = l2 + 2
	if O == 3 {
		h = l
		i = k
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+O<<2)))
	if bw == 0 {
		S = O
		goto j
	}
	h = l
	i = k
	goto b
s:
	bL = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[72])))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bM)+76))
	if an == 0 {
		goto O
	}
	bN = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, ah)
	a = m.M
	ao = bN
P:
	if 0 <= ao {
		goto Q
	}
	d = 82
	goto a
O:
	bO = m.Env.PyObject_SetAttr(m, c, am, ah)
	a = m.M
	ao = bO
	goto P
Q:
	bP = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[73])))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bQ)+76))
	if aq == 0 {
		goto R
	}
	bR = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, c, ap, ag)
	a = m.M
	ar = bR
S:
	if 0 <= ar {
		goto T
	}
	d = 83
	goto a
R:
	bS = m.Env.PyObject_SetAttr(m, c, ap, ag)
	a = m.M
	ar = bS
	goto S
T:
	bT = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[74])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bU)+76))
	if at == 0 {
		goto U
	}
	bV = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, c, as, i)
	a = m.M
	au = bV
V:
	if 0 <= au {
		goto W
	}
	d = 84
	goto a
U:
	bW = m.Env.PyObject_SetAttr(m, c, as, i)
	a = m.M
	au = bW
	goto V
W:
	bX = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[75])))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bY)+76))
	if aw == 0 {
		goto X
	}
	bZ = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, av, h)
	a = m.M
	ax = bZ
Y:
	if 0 <= ax {
		goto Z
	}
	d = 85
	goto a
X:
	b0 = m.Env.PyObject_SetAttr(m, c, av, h)
	a = m.M
	ax = b0
	goto Y
Z:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[76])))
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[77])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b1)+76))
	if aB == 0 {
		goto aa
	}
	b2 = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, az)
	a = m.M
	aC = b2
ab:
	if 0 <= aC {
		goto ac
	}
	d = 86
	goto a
aa:
	b3 = m.Env.PyObject_SetAttr(m, c, aA, az)
	a = m.M
	aC = b3
	goto ab
ac:
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[76])))
	aF = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[78])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if aG == 0 {
		goto ad
	}
	b5 = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, c, aF, aE)
	a = m.M
	aH = b5
ae:
	if 0 <= aH {
		goto af
	}
	d = 87
	goto a
ad:
	b6 = m.Env.PyObject_SetAttr(m, c, aF, aE)
	a = m.M
	aH = b6
	goto ae
af:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	b7 = m.G36
	e = Fn5791(m, b7, b+68, -2147483648)
	a = m.M
	if e == 0 {
		d = 88
		goto a
	}
	b8 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[79])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if aJ == 0 {
		goto ag
	}
	ca = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, c, aI, e)
	a = m.M
	aK = ca
ah:
	if 0 <= aK {
		goto ai
	}
	o = 88
	p = e
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		d = o
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	if a1 != 0 {
		d = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = o
	goto a
ag:
	cb = m.Env.PyObject_SetAttr(m, c, aI, e)
	a = m.M
	aK = cb
	goto ah
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cc = m.G36
	f = Fn5791(m, cc, b+68, -2147483648)
	a = m.M
	if f == 0 {
		d = 89
		goto a
	}
	cd = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[80])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ce)+76))
	if aO == 0 {
		goto aj
	}
	cf = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, f)
	a = m.M
	aP = cf
ak:
	if 0 <= aP {
		goto al
	}
	o = 89
	p = f
	goto v
aj:
	cg = m.Env.PyObject_SetAttr(m, c, aN, f)
	a = m.M
	aP = cg
	goto ak
al:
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
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g == 0 {
		d = 90
		goto a
	}
	ch = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[81])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if aT == 0 {
		goto am
	}
	cj = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, g)
	a = m.M
	aU = cj
an:
	if 0 <= aU {
		goto ao
	}
	o = 90
	p = g
	goto v
am:
	ck = m.Env.PyObject_SetAttr(m, c, aS, g)
	a = m.M
	aU = ck
	goto an
ao:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		j = aX
		goto u
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	j = aZ
	goto u
}
func Fn6817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bB, b, bC, P, Q, ag, bD, bE, n, C, bF, bG, bH, D, ah int32
	var c, bI, ai, bJ, aj, bK, E, bL, bM, bN, ak, al, bO, r, am, an int32
	var bP, ao, bQ, R, bR, w, ap, aq, bS, bT, bU, ar, g, bV, as, bW int32
	var at, bX, bY, e, au, av, bZ, aw, b0, ax, b1, b2, f, S, ay, b3 int32
	var T, b4, x, az, aA, b5, b6, b7, aB, h, b8, aC, b9, aD, ca, cb int32
	var i, aE, aF, aG, cc, U, cd, y, aH, aI, ce, cf, cg, aJ, j, ch int32
	var aK, ci, aL, cj, ck, d, aM, aN, aO, cl, cm, s, V, aP, aQ, aR int32
	var cn, co, cp, cq, cr, cs, ct, cu, aS, aT, cv, t, u, aU, aV, cw int32
	var cx, W, X, aW, aX, aY, aZ, a0, z, v, a1, l, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, Y, cy, bc, cz, bd, cA, cB, be, F, bf int32
	var cC, bg, cD, bh, cE, cF, Z, bi, aa, bj, G, H, I, J, ab, ac int32
	var ad, bk, bl, K, L, N, bm, bn, o, p, q, bo, bp, bq, br, ae int32
	var bs, bt, bu, k, bv, A, O, bw, bx, by, B int32
	var cG, cH, cI, bz, bA int64
	var cJ float64
	_, _ = bH, bN
	af = 0
	bB = m.G0
	b = bB - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	bC = m.G1
	cG = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	if l3 == af {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto b
	}
	if P == 0 {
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
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 29021
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 100125
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, E+99579, b)
	a = m.M
b:
	by = m.G1
	Fn6649(m, by+28981, 206, by+1841)
	a = m.M
	B = 0
d:
	m.G0 = b + 80
	return B
o:
	if r != 0 {
		goto J
	}
	k = 208
a:
	bv = m.G1
	Fn6649(m, bv+28981, k, bv+1841)
	a = m.M
	A = 0
K:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		B = A
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		B = A
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bx
	if bx != 0 {
		B = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	B = A
	goto d
L:
	bO = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	r = bO
	goto o
M:
	if n == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
g:
	bI = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[85])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aj == 0 {
		goto L
	}
	bK = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	r = bK
	goto o
m:
	if l2 != 1 {
		goto I
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ah {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ah + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	c = D
	goto g
n:
	bD = m.G1
	bE = Fn6781(m, l3, l1+l2<<2, b+64, b+60, l2, P, bD+29021)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bE < 0 {
		goto M
	}
	if l2 != 0 {
		c = n
		goto g
	}
	if n != 0 {
		c = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 29021
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 100125
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, C+99579, b+32)
	a = m.M
	goto b
H:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto n
J:
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	bP = m.G5
	if r != bP {
		goto e
	}
	ao = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[86])))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[87])))
	bR = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, R, bR)
	a = m.M
	if w == 0 {
		goto P
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		g = w
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ap + 1
	g = w
q:
	bV = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[88])))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if at == 0 {
		goto Q
	}
	bX = m.T0[at].(func(*base.Module, int32, int32) int32)(m, g, as)
	a = m.M
	e = bX
R:
	if e == 0 {
		aa = g
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	bZ = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[89])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if ax == 0 {
		goto S
	}
	b1 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	f = b1
T:
	if f != 0 {
		goto U
	}
	S = 0
	K = S
	L = S
	N = S
V:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		o = K
		p = L
		q = N
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		o = K
		p = L
		q = N
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = K
	p = L
	q = N
i:
	if o == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	if bp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if q == 0 {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	ae = 209
	if p == 0 {
		k = ae
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		k = ae
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		k = ae
		goto a
	}
	bu = p
W:
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
s:
	k = 209
	goto a
t:
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bk {
		goto u
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bl
	if bl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	if e == 0 {
		o = ab
		p = ac
		q = ad
		goto i
	}
	K = ab
	L = ac
	N = ad
	goto V
f:
	J = G
	ab = H
	ac = 0
	ad = I
	goto t
h:
	bj = 0
	G = aa
	H = bj
	I = bj
	goto f
v:
	G = f
	H = 0
	I = i
	goto f
X:
	if 1073741823 < F {
		k = Y
		goto a
	}
	bi = F + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	if bi != 0 {
		k = Y
		goto a
	}
	bu = l
	goto W
e:
	cC = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[85])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if bh == 0 {
		goto Y
	}
	cE = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, c, bg)
	a = m.M
	Z = cE
Z:
	if Z != 0 {
		A = Z
		goto K
	}
	k = 210
	goto a
P:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto aa
	}
	bS = m.G18
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, aq, bT)
	a = m.M
	if bU == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	ar = Fn6652(m, R)
	a = m.M
	if ar == 0 {
		goto s
	}
	g = ar
	goto q
Q:
	bY = m.Env.PyObject_GetAttr(m, g, as)
	a = m.M
	e = bY
	goto R
S:
	b2 = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	f = b2
	goto T
U:
	ay = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[86])))
	T = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[87])))
	b4 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b3, T, b4)
	a = m.M
	if x == 0 {
		goto ab
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		h = x
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az + 1
	h = x
w:
	b8 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[90])))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aD == 0 {
		goto ac
	}
	ca = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, h, aC)
	a = m.M
	i = ca
ad:
	if i != 0 {
		goto ae
	}
	G = f
	H = h
	I = 0
	goto f
ab:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto af
	}
	b5 = m.G18
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aA, b6)
	a = m.M
	if b7 == 0 {
		aa = f
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aB = Fn6652(m, T)
	a = m.M
	if aB == 0 {
		aa = f
		goto h
	}
	h = aB
	goto w
ac:
	cb = m.Env.PyObject_GetAttr(m, h, aC)
	a = m.M
	i = cb
	goto ad
ae:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aG = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[86])))
	U = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[87])))
	cd = *(*int32)(unsafe.Add(a, uint32(U)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cc, U, cd)
	a = m.M
	if y == 0 {
		goto ag
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		j = y
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aH + 1
	j = y
y:
	ch = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[91])))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aL == 0 {
		goto ah
	}
	cj = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, j, aK)
	a = m.M
	d = cj
ai:
	if d == 0 {
		G = f
		H = j
		I = i
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = m.G12
	cm = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[92])))
	if aO != cl {
		goto aj
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V&1 == 0 {
		goto ak
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aP {
		u = s
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aP + 1
	u = s
A:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cx = m.G23
	if cw == cx {
		goto al
	}
	a0 = b + 64 | 4
	z = e
	v = 0
	a1 = -2147483645
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	l = Fn6647(m, z, a0, a1)
	a = m.M
	if v == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	Y = 209
	if l == 0 {
		k = Y
		goto a
	}
	cy = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[85])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cz)+76))
	if bd == 0 {
		goto an
	}
	cA = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, c, bc, l)
	a = m.M
	be = cA
ao:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if be < 0 {
		goto X
	}
	if 1073741823 < F {
		goto e
	}
	bf = F + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto e
ag:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto ap
	}
	ce = m.G18
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aI, cf)
	a = m.M
	if cg == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aJ = Fn6652(m, U)
	a = m.M
	if aJ == 0 {
		goto v
	}
	j = aJ
	goto y
ah:
	ck = m.Env.PyObject_GetAttr(m, j, aK)
	a = m.M
	d = ck
	goto ai
c:
	if t != 0 {
		u = t
		goto A
	}
	J = f
	ab = 0
	ac = d
	ad = i
	goto t
aq:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aQ != 0 {
		goto ar
	}
	aT = aS
as:
	cv = m.Env.PyLong_FromLong(m, aT+16)
	a = m.M
	t = cv
	goto c
aj:
	cs = m.G34
	if aO != cs {
		goto at
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ct = m.Env.PyFloat_FromDouble(m, base.F64_add(cJ, float64(16)))
	a = m.M
	t = ct
	goto c
ak:
	aQ = V & 2
	aR = int32(uint32(V) >> 3)
	if aR == 1 {
		goto aq
	}
	if aR != 2 {
		goto au
	}
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bz = cH<<30 | cI
	if aQ != 0 {
		goto av
	}
	bA = bz
aw:
	cn = m.Env.PyLong_FromLongLong(m, bA+16)
	a = m.M
	t = cn
	goto c
au:
	co = m.G12
	cp = *(*int32)(unsafe.Add(a, uint32(co)+48))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, s, d)
	a = m.M
	t = cr
	goto c
av:
	bA = 0 - bz
	goto aw
at:
	cu = m.Env.PyNumber_Add(m, s, d)
	a = m.M
	t = cu
	goto c
ar:
	aT = 0 - aS
	goto as
al:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aW {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aW + 1
ax:
	aX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aX {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aX + 1
ay:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto G
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	a0 = b + 64
	z = W
	v = X
	a1 = 4
	goto am
an:
	cB = m.Env.PyObject_SetAttr(m, c, bc, l)
	a = m.M
	be = cB
	goto ao
Y:
	cF = m.Env.PyObject_GetAttr(m, c, bg)
	a = m.M
	Z = cF
	goto Z
}
func Fn7604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, az, b, aA, x, y, F, aB, aC, h, r, aD, aE, aF, s, G int32
	var c, aG, aH, aI, t, aJ, aK, aL, H, I, J, aM, z, aN, k, K int32
	var L, aO, aP, aQ, N, d, aR, O, aS, P, aT, aU, e, aV, aW, u int32
	var i, Q, R, S, T, aX, U, A, aY, V, j, l, n, W, X, Y int32
	var g, Z, aa, ab, ac, ad, ae, af, ag, B, aZ, ah, a0, ai, a1, a2 int32
	var aj, v, ak, a3, al, a4, am, a5, a6, C, an, ao, ap, o, aq, ar int32
	var D, as, at, au, f, av, p, w, aw, ax, ay, q int32
	var a7 int64
	_, _ = aF, aL
	E = 0
	az = m.G0
	b = az - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	aA = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	if l3 == E {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 14433
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 100125
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+99579, b)
	a = m.M
b:
	ay = m.G1
	Fn7374(m, ay+14404, 86, ay+1651)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		q = p
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		q = p
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = p
	goto c
a:
	av = m.G1
	Fn7374(m, av+14404, f, av+1651)
	a = m.M
	p = 0
	goto k
e:
	f = 89
	goto a
l:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto e
f:
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	D = 89
	if e == 0 {
		f = D
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		f = D
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		f = D
		goto a
	}
	au = e
	goto l
v:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	o = u
	goto f
w:
	if 1073741823 < v {
		f = B
		goto a
	}
	an = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an == 0 {
		au = g
		goto l
	}
	f = B
	goto a
d:
	a3 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[94])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if am == 0 {
		goto x
	}
	a5 = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	C = a5
y:
	if C != 0 {
		p = C
		goto k
	}
	f = 90
	goto a
z:
	J = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[95])))
	z = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[96])))
	aN = *(*int32)(unsafe.Add(a, uint32(z)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aM, z, aN)
	a = m.M
	if k == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		d = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = K + 1
	d = k
o:
	aR = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[97])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if P == 0 {
		goto B
	}
	aT = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	e = aT
C:
	if e == 0 {
		o = d
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = m.G23
	if aV != aW {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
E:
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = R + 1
F:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto p
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	aX = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[98])))
	if U == 0 {
		goto v
	}
	j = U
	l = u
	n = i
	W = b + 56
	X = 1
G:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
H:
	g = m.Env.PyObject_Vectorcall(m, l, W, X, j)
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
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	B = 89
	if g == 0 {
		f = B
		goto a
	}
	aZ = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[94])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a0)+76))
	if ai == 0 {
		goto I
	}
	a1 = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, ah, g)
	a = m.M
	aj = a1
J:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if aj < 0 {
		goto w
	}
	if 1073741823 < v {
		goto d
	}
	ak = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
K:
	if h == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[94])))
	aI = m.Env.PyObject_HasAttrWithError(m, c, aH)
	a = m.M
	switch aI + 1 {
	case 0:
		f = 88
		goto a
	case 1:
		goto z
	default:
		goto d
	}
i:
	if l2 != 1 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto h
j:
	aB = m.G1
	aC = Fn7584(m, l3, l1+l2<<2, b+56, b+52, l2, x, aB+14433)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aC < 0 {
		goto K
	}
	if l2 != 0 {
		c = h
		goto h
	}
	if h != 0 {
		c = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 14433
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 100125
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+99579, b+32)
	a = m.M
	goto b
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto j
A:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto N
	}
	aO = m.G18
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, L, aP)
	a = m.M
	if aQ == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	N = Fn7381(m, z)
	a = m.M
	if N == 0 {
		goto e
	}
	d = N
	goto o
B:
	aU = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	e = aU
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aY = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[98])))
	if V == A {
		o = d
		goto f
	}
	j = V
	l = d
	n = A
	W = b + 60
	X = -2147483648
	goto G
I:
	a2 = m.Env.PyObject_SetAttr(m, c, ah, g)
	a = m.M
	aj = a2
	goto J
x:
	a6 = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	C = a6
	goto y
}
func Fn8612(m *base.Module) int32 {
	a := m.M
	var ag, b, C, c, w, ah, ai, aj, ak, D, x, al, am, an, ao, E int32
	var s, ap, aq, ar, as, at, au, F, o, av, aw, ax, ay, az, aA, aB int32
	var G, y, aC, aD, aE, aF, aG, H, f, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, I, t, aS, aT, aU, aV, aW, aX, J, h, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, K, i, a8, a9, ba, bb, L, bc int32
	var bd, be, bf, N, j, bg, bh, bi, bj, O, bk, bl, bm, bn, P, u int32
	var bo, bp, bq, br, bs, bt, Q, p, bu, bv, bw, bx, by, bz, R, k int32
	var bA, bB, bC, bD, bE, bF, bG, bH, S, g, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, T, d, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, U, l, cd, ce, cf int32
	var cg, ch, ci, cj, ck, V, n, cl, cm, cn, co, cp, cq, cr, cs, W int32
	var q, ct, cu, cv, cw, cx, cy, cz, X, r, cA, cB, cC, cD, cE, cF int32
	var cG, Y, v, cH, cI, cJ, cK, cL, cM, Z, e, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, aa, ab, ac, A, ad, B, ae, af int32
	var z int32
	var c0, c1, c2 int64
	ag = m.G0
	b = ag - 160
	m.G0 = b
	C = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		z = C
		goto b
	}
	w = m.G1
	c0 = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c0
	ah = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[101])))
	aj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[102])))
	ak = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[103])))
	D = Fn8630(m, b+92, b+96, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[104]))) = D
	if D == 0 {
		goto a
	}
	x = m.G1
	c1 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c1
	al = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	am = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[101])))
	an = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[102])))
	ao = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[106])))
	E = Fn8630(m, b+88, b+96, am, an, ao, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[107]))) = E
	if E == 0 {
		goto a
	}
	s = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[101])))
	at = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[111])))
	au = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[112])))
	F = Fn8630(m, b+84, b+96, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[113]))) = F
	if F == 0 {
		goto a
	}
	o = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[101])))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119])))
	G = Fn8630(m, b+80, b+96, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120]))) = G
	if G == 0 {
		goto a
	}
	y = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[101])))
	aF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[122])))
	aG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[123])))
	H = Fn8630(m, b+76, b+96, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[124]))) = H
	if H == 0 {
		goto a
	}
	f = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	I = Fn8630(m, b+72, b+96, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134]))) = I
	if I == 0 {
		goto a
	}
	t = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[101])))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[137])))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[138])))
	J = Fn8630(m, b+68, b+96, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[139]))) = J
	if J == 0 {
		goto a
	}
	h = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	K = Fn8630(m, b+64, b+96, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147]))) = K
	if K == 0 {
		goto a
	}
	i = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bb
	L = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	N = Fn8630(m, b+60, b+96, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154]))) = N
	if N == 0 {
		goto a
	}
	j = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	bk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[101])))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	P = Fn8630(m, b+56, b+96, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158]))) = P
	if P == 0 {
		goto a
	}
	u = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[101])))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[160])))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[161])))
	Q = Fn8630(m, b+52, b+96, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[162]))) = Q
	if Q == 0 {
		goto a
	}
	p = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	c2 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c2
	bw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[101])))
	by = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[165])))
	bz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[166])))
	R = Fn8630(m, b+48, b+96, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[167]))) = R
	if R == 0 {
		goto a
	}
	k = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101])))
	bG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[172])))
	bH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[173])))
	S = Fn8630(m, b+44, b+96, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[174]))) = S
	if S == 0 {
		goto a
	}
	g = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[179])))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bS
	T = Fn8630(m, b+40, b+96, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181]))) = T
	if T == 0 {
		goto a
	}
	d = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193])))
	U = Fn8630(m, b+36, b+96, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194]))) = U
	if U == 0 {
		goto a
	}
	l = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[101])))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[197])))
	ck = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[198])))
	V = Fn8630(m, b+32, b+96, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[199]))) = V
	if V == 0 {
		goto a
	}
	n = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101])))
	cr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[201])))
	cs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[202])))
	W = Fn8630(m, b+28, b+96, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[203]))) = W
	if W == 0 {
		goto a
	}
	q = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[101])))
	cy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[206])))
	cz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[207])))
	X = Fn8630(m, b+24, b+96, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[208]))) = X
	if X == 0 {
		goto a
	}
	r = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[101])))
	cF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[210])))
	cG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[211])))
	Y = Fn8630(m, b+20, b+96, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[212]))) = Y
	if Y == 0 {
		goto a
	}
	v = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[101])))
	cL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[214])))
	cM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[215])))
	Z = Fn8630(m, b+16, b+96, cK, cL, cM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[216]))) = Z
	if Z == 0 {
		goto a
	}
	e = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
	aa = Fn8630(m, b+12, b+96, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223]))) = aa
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		z = 0
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	A = 0
	if ac == A {
		af = A
		goto c
	}
	z = A
b:
	m.G0 = b + 160
	return z
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = af
	goto b
a:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		z = C
		goto b
	}
	B = -1
	ae = ad + B
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		z = B
		goto b
	}
	af = B
	goto c
}
func Fn8861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bL, d, aq, bM, aa, bN, A, ar, as, bO, bP, bQ, at, i, bR, au int32
	var bS, av, bT, bU, v, K, aw, ax, L, bV, bW, ay, az, B, aA, aB int32
	var c, aC, aD, aE, bX, ab, bY, C, aF, aG, bZ, b0, b1, aH, j, b2 int32
	var aI, b3, aJ, b4, b5, b, ac, aK, aL, aM, aN, b6, ad, b7, D, aO int32
	var aP, b8, b9, ca, aQ, k, cb, aR, cc, aS, cd, ce, f, z, N, aT int32
	var aU, ae, cf, aV, aW, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var O, cr, P, af, aX, e, aY, cs, ag, ct, E, aZ, a0, cu, cv, cw int32
	var a1, l, cx, a2, cy, a3, cz, cA, g, a4, a5, ah, cB, a6, a7, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, Q, cN, R, ai, a8, h int32
	var aj, cO, a9, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, S, n int32
	var ba, bb, c0, bc, c1, c2, c3, bd, ak, al, am, an, be, F, bf, bg int32
	var bh, bi, bj, bk, bl, c4, c5, bm, bn, bo, bp, bq, br, bs, bt, ao int32
	var bu, bv, bw, bx, p, q, r, o, s, t, u, by, bz, T, U, V int32
	var W, X, Y, bA, bB, w, x, G, Z, y, bC, bD, bE, bF, bG, bH int32
	var bI, ap, H, I, bJ, bK, J int32
	bL = m.G0
	d = bL - 48
	m.G0 = d
	aq = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[224])))
	aa = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[225])))
	bN = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bM, aa, bN)
	a = m.M
	if A == 0 {
		goto L
	}
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ar {
		i = A
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ar + 1
	i = A
l:
	bR = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[226])))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if av == 0 {
		goto M
	}
	bT = m.T0[av].(func(*base.Module, int32, int32) int32)(m, i, au)
	a = m.M
	v = bT
N:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if v == 0 {
		goto O
	}
	if 1073741823 < K {
		goto m
	}
	aw = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	ax = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[227])))
	bV = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[228])))
	bW = m.Env.PyObject_GetOptionalAttr(m, v, bV, d+16)
	a = m.M
	if bW != 0 {
		goto P
	}
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		c = L
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
	c = L
n:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	aE = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[224])))
	ab = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[229])))
	bY = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, bX, ab, bY)
	a = m.M
	if C == 0 {
		goto Q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		j = C
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aF + 1
	j = C
p:
	b2 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[230])))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aJ == 0 {
		goto R
	}
	b4 = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, j, aI)
	a = m.M
	b = b4
S:
	if b != 0 {
		goto T
	}
	ac = 0
	T = j
	U = ac
	V = ac
	W = c
	X = 350
	Y = ac
U:
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bA {
		w = U
		x = V
		G = W
		Z = X
		y = Y
		goto e
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bB
	if bB != 0 {
		w = U
		x = V
		G = W
		Z = X
		y = Y
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	w = U
	x = V
	G = W
	Z = X
	y = Y
e:
	if x == 0 {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	if w == 0 {
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto g
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	if y == 0 {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		goto h
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bH
	if bH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	bI = m.G1
	Fn8768(m, bI+56080, Z, bI+2674)
	a = m.M
	ap = 0
	if G == ap {
		J = ap
		goto c
	}
	H = ap
	I = G
q:
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bJ {
		J = H
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bK
	if bK != 0 {
		J = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	J = H
c:
	m.G0 = d + 48
	return J
a:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto r
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if p == 0 {
		w = q
		x = r
		G = s
		Z = t
		y = u
		goto e
	}
	T = p
	U = q
	V = r
	W = s
	X = t
	Y = u
	goto U
b:
	aB = m.G1
	Fn8768(m, aB+56080, 349, aB+2674)
	a = m.M
	J = 0
	goto c
L:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto V
	}
	bO = m.G18
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, as, bP)
	a = m.M
	if bQ == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	at = Fn8770(m, aa)
	a = m.M
	if at == 0 {
		goto b
	}
	i = at
	goto l
M:
	bU = m.Env.PyObject_GetAttr(m, i, au)
	a = m.M
	v = bU
	goto N
O:
	if 1073741823 < K {
		goto b
	}
	aA = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
P:
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if az != 0 {
		c = az
		goto n
	}
	B = 0
	p = B
	q = B
	r = B
	o = v
	s = B
	t = 349
	u = B
	goto a
s:
	p = bv
	q = bw
	r = b
	o = b
	s = c
	t = bx
	u = 0
	goto a
t:
	bu = 0
	bv = bu
	bw = bu
	bx = 352
	goto s
i:
	p = ao
	q = 0
	r = b
	o = b
	s = c
	t = z
	u = N
	goto a
d:
	bt = m.G1
	Fn8768(m, bt+56080, 350, bt+2674)
	a = m.M
	H = 0
	I = c
	goto q
Q:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto W
	}
	bZ = m.G18
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aG, b0)
	a = m.M
	if b1 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aH = Fn8770(m, ab)
	a = m.M
	if aH == 0 {
		goto d
	}
	j = aH
	goto p
R:
	b5 = m.Env.PyObject_GetAttr(m, j, aI)
	a = m.M
	b = b5
	goto S
T:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aM {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 1
X:
	aN = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[224])))
	ad = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[225])))
	b7 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, b6, ad, b7)
	a = m.M
	if D == 0 {
		goto Y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		k = D
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aO + 1
	k = D
v:
	cb = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[231])))
	cc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aS == 0 {
		goto Z
	}
	cd = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, k, aR)
	a = m.M
	f = cd
aa:
	z = 352
	N = 0
	if f == N {
		ao = k
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cf = m.G14
	if ae != cf {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if aV <= 1073741823 {
		goto ac
	}
	e = f
j:
	aY = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[224])))
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[225])))
	ct = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cs, ag, ct)
	a = m.M
	if E == 0 {
		goto ad
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		l = E
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aZ + 1
	l = E
x:
	cx = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[232])))
	cy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if a3 == 0 {
		goto ae
	}
	cz = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, l, a2)
	a = m.M
	g = cz
af:
	if g != 0 {
		goto ag
	}
	p = e
	q = l
	r = b
	o = b
	s = c
	t = z
	u = N
	goto a
Y:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto ah
	}
	b8 = m.G18
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, aP, b9)
	a = m.M
	if ca == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aQ = Fn8770(m, ad)
	a = m.M
	if aQ == 0 {
		goto t
	}
	k = aQ
	goto v
Z:
	ce = m.Env.PyObject_GetAttr(m, k, aR)
	a = m.M
	f = ce
	goto aa
y:
	if 1073741823 < af {
		e = P
		goto j
	}
	aX = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		e = P
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = P
	goto j
ab:
	cg = m.G12
	if ae != cg {
		goto ai
	}
	ch = m.G12
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+44))
	cj = m.T0[ci].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	O = cj
z:
	if O != 0 {
		goto aj
	}
	bv = 0
	bw = f
	bx = z
	goto s
ac:
	aW = aV + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	P = f
	af = aW
	goto y
ai:
	ck = m.G34
	if ae == ck {
		cl = m.G34
		cm = *(*int32)(unsafe.Add(a, uint32(cl)+44))
		cn = m.T0[cm].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		O = cn
		goto z
	}
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[233])))
	cq = m.Env.PyObject_Format(m, f, cp)
	a = m.M
	O = cq
	goto z
aj:
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	P = O
	af = cr
	goto y
ad:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto ak
	}
	cu = m.G18
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, a0, cv)
	a = m.M
	if cw == 0 {
		ao = e
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	a1 = Fn8770(m, ag)
	a = m.M
	if a1 == 0 {
		ao = e
		goto i
	}
	l = a1
	goto x
ae:
	cA = m.Env.PyObject_GetAttr(m, l, a2)
	a = m.M
	g = cA
	goto af
ag:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cB = m.G14
	if ah != cB {
		goto al
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a6 <= 1073741823 {
		goto am
	}
	h = g
k:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = m.G14
	if aj != cO {
		goto an
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		n = c
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
	n = c
B:
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bb
	c0 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	bc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ak = 25
	al = 31
	am = 2
	an = 7
	be = *(*int32)(unsafe.Add(a, uint32(n)+16))
	F = Fn8762(m, d+16, 6, c1+c2+c3+17, bd<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(bd)>>(uint(am)%32))&an|(bc<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(bc)>>(uint(am)%32))&an)|(be<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(be)>>(uint(am)%32))&an))
	a = m.M
	if F != 0 {
		goto ao
	}
	p = e
	q = h
	r = b
	o = b
	s = c
	t = z
	u = n
	goto a
C:
	if 1073741823 < ai {
		h = R
		goto k
	}
	a8 = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		h = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = R
	goto k
al:
	cC = m.G12
	if ah != cC {
		goto ap
	}
	cD = m.G12
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+44))
	cF = m.T0[cE].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	Q = cF
D:
	if Q != 0 {
		goto aq
	}
	p = e
	q = 0
	r = b
	o = b
	s = c
	t = z
	u = g
	goto a
am:
	a7 = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	R = g
	ai = a7
	goto C
ap:
	cG = m.G34
	if ah == cG {
		cH = m.G34
		cI = *(*int32)(unsafe.Add(a, uint32(cH)+44))
		cJ = m.T0[cI].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		Q = cJ
		goto D
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[233])))
	cM = m.Env.PyObject_Format(m, g, cL)
	a = m.M
	Q = cM
	goto D
aq:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	R = Q
	ai = cN
	goto C
an:
	cP = m.G12
	if aj != cP {
		goto ar
	}
	cQ = m.G12
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+44))
	cS = m.T0[cR].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	S = cS
E:
	if S != 0 {
		n = S
		goto B
	}
	p = e
	q = h
	r = b
	o = b
	s = c
	t = z
	u = N
	goto a
ar:
	cT = m.G34
	if aj == cT {
		cU = m.G34
		cV = *(*int32)(unsafe.Add(a, uint32(cU)+44))
		cW = m.T0[cV].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		S = cW
		goto E
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[233])))
	cZ = m.Env.PyObject_Format(m, c, cY)
	a = m.M
	S = cZ
	goto E
ao:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	bl = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	bm = m.Env.PyObject_VectorcallMethod(m, c5, d+4, int32(-2147483645), int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
I:
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	br = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < br {
		goto K
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	if bs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
K:
	if bm != 0 {
		H = bm
		I = c
		goto q
	}
	goto d
	goto d
}
func Fn9075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, Z, bs, w, aa, H, ab, I, ac, bt, bu, J, ad, K, ae int32
	var x, bv, bw, bx, by, bz, af, L, N, ag, bA, ah, ai, O, i, j int32
	var bB, bC, bD, bE, aj, bF, ak, bG, al, am, bH, P, bI, o, an, ao int32
	var bJ, bK, bL, ap, bM, Q, bN, p, aq, ar, bO, bP, bQ, as, e, bR int32
	var bS, R, S, at, au, av, aw, k, q, ax, ay, y, az, aA, aB, aC int32
	var aD, aE, aF, bT, T, bU, r, aG, aH, bV, bW, bX, aI, d, bY, aJ int32
	var bZ, aK, b0, b1, f, z, aL, b2, b3, U, V, aM, aN, aO, aP, s int32
	var aQ, l, aR, b4, b5, A, aS, aT, aU, aV, aW, aX, aY, aZ, a0, W int32
	var a1, g, b6, b7, X, Y, a2, a3, a4, a5, n, t, a6, a7, B, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, c, bh, h, C, bi, bj, D, bk int32
	var bl, u, E, b8, b9, ca, F, bm, bn, G, bo, bp, bq, v int32
	var cb int64
	_, _ = bx, ca
	br = m.G0
	b = br - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	cb = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	if l3 == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto m
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto n
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 63623
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 20997
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, x+99579, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto h
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	bq = m.G1
	Fn8917(m, bq+63614, 296, bq+2374)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 63623
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 20997
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, E+99579, b+32)
	a = m.M
	goto c
I:
	u = i + 2
	goto b
J:
	u = i + 3
	goto b
f:
	bF = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bG = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[240])))
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ak != bF {
		goto K
	}
	bH = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[241])))
	bI = *(*int32)(unsafe.Add(a, uint32(P)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, al, P, bI)
	a = m.M
	if o == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		g = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = an + 1
	g = o
o:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = m.G23
	if b6 == b7 {
		goto M
	}
	n = 0
	t = g
	a6 = b + 68
	a7 = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	B = Fn8911(m, t, a6, a7)
	a = m.M
	if n == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	if B != 0 {
		goto O
	}
	c = 299
a:
	bh = m.G1
	Fn8917(m, bh+63614, c, bh+2374)
	a = m.M
	h = 0
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bj
	if bj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		v = h
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		v = h
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		v = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	v = h
	goto e
q:
	af = (2 - l2) & 3
	if af == 0 {
		O = l2
		goto P
	}
	L = l2
	N = b + 56 + l2<<2
	ag = af
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if bA == 0 {
		u = L
		goto b
	}
	ah = L + 1
	ai = ag + -1
	if ai != 0 {
		L = ah
		N = N + 4
		ag = ai
		goto Q
	}
	O = ah
P:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = O
	j = b + 56 + O<<2
R:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if bB == 0 {
		u = i
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bC != 0 {
		goto S
	}
	u = i + 1
	goto b
F:
	by = m.G1
	bz = Fn9042(m, l3, aa, b+64, b+56, l2, w, by+63623)
	a = m.M
	if bz < 0 {
		goto c
	}
	goto q
m:
	if l2 != 2 {
		goto H
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto f
n:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	bt = m.G1
	bu = Fn9042(m, l3, aa, b+64, b+56, l2, w, bt+63623)
	a = m.M
	if bu < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
G:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto n
S:
	bD = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bD == 0 {
		goto I
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bE == 0 {
		goto J
	}
	aj = i + 4
	if aj != 2 {
		i = aj
		j = j + 16
		goto R
	}
	goto f
K:
	bM = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[242])))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, al, Q, bN)
	a = m.M
	if p == 0 {
		goto X
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		e = p
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + 1
	e = p
r:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bS = m.G23
	if bR == bS {
		goto Y
	}
	k = 0
	q = e
	ax = b + 68
	ay = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	y = Fn8911(m, q, ax, ay)
	a = m.M
	if k == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if y != 0 {
		goto aa
	}
	c = 301
	goto a
L:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto t
	}
	bJ = m.G18
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, ao, bK)
	a = m.M
	if bL != 0 {
		goto ab
	}
	c = 299
	goto a
t:
	ap = Fn8930(m, P)
	a = m.M
	if ap != 0 {
		g = ap
		goto o
	}
	c = 299
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
X:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto u
	}
	bO = m.G18
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, ar, bP)
	a = m.M
	if bQ != 0 {
		goto ac
	}
	c = 301
	goto a
u:
	as = Fn8930(m, Q)
	a = m.M
	if as != 0 {
		e = as
		goto r
	}
	c = 301
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
Y:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = at + 1
ad:
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
ae:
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
	k = S
	q = R
	ax = b + 64
	ay = 2
	goto Z
aa:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	aF = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[240])))
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[243])))
	bU = *(*int32)(unsafe.Add(a, uint32(T)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bT, T, bU)
	a = m.M
	if r == 0 {
		goto af
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		d = r
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aG + 1
	d = r
x:
	bY = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[244])))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aK == 0 {
		goto ag
	}
	b0 = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, d, aJ)
	a = m.M
	f = b0
ah:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto ai
	}
	if 1073741823 < z {
		goto y
	}
	aL = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b3 = m.G23
	if b2 == b3 {
		goto aj
	}
	s = f
	aQ = b + 68
	l = 0
	aR = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b5
	A = Fn8911(m, s, aQ, aR)
	a = m.M
	if l == 0 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto z
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	if A != 0 {
		goto al
	}
	c = 302
	goto a
af:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto A
	}
	bV = m.G18
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, aH, bW)
	a = m.M
	if bX != 0 {
		goto am
	}
	c = 302
	goto a
A:
	aI = Fn8930(m, T)
	a = m.M
	if aI != 0 {
		d = aI
		goto x
	}
	c = 302
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ag:
	b1 = m.Env.PyObject_GetAttr(m, d, aJ)
	a = m.M
	f = b1
	goto ah
ai:
	W = 302
	if 1073741823 < z {
		c = W
		goto a
	}
	a1 = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		c = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = W
	goto a
aj:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aM + 1
an:
	aN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aN + 1
ao:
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
	s = U
	aQ = b + 64
	l = V
	aR = 3
	goto ak
al:
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		h = aY
		goto g
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	h = a0
	goto g
M:
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a2 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a2 + 1
ap:
	a3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a3 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a3 + 1
aq:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	n = Y
	t = X
	a6 = b + 64
	a7 = 2
	goto N
O:
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	be = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bf {
		h = be
		goto g
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf + 1
	h = bg
	goto g
}
func Fn9160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, bz, b, J, K, L, ah, N, ai, O, aj, P, ak, Q, al, bA int32
	var bB, am, bC, an, bD, ao, l, ap, bE, aq, bF, ar, n, bG, R, bH int32
	var S, bI, t, as, at, u, au, T, U, V, av, W, aw, X, ax, bJ int32
	var ay, bK, az, Y, bL, aA, bM, aB, o, bN, aC, aD, bO, bP, bQ, c int32
	var i, bR, bS, bT, g, bU, bV, bW, aE, aF, Z, aG, aH, bX, h, aI int32
	var bY, bZ, v, aJ, aK, aL, aM, aN, aO, aP, b0, aa, b1, p, aQ, aR int32
	var b2, b3, b4, aS, d, b5, aT, b6, aU, b7, b8, e, ab, aV, b9, ca int32
	var ac, ad, aW, aX, aY, aZ, j, a0, q, a1, cb, cc, w, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, ae, af, x, bb, f, bc, k, y, bd, be int32
	var z, bf, bg, A, bh, bi, B, bj, bk, C, bl, bm, ag, D, cd, ce int32
	var cf, E, bn, bo, F, bp, bq, G, br, bs, H, bt, bu, I, bv, bw int32
	var bx, r int32
	var by, cg, ch, ci int64
	_, _, _ = bN, bQ, cf
	s = 0
	bz = m.G0
	b = bz - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	J = m.G1
	cg = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	if l3 == s {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto f
	}
	if K == 0 {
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
		goto w
	case 5:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 32690
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 20997
	bN = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto L
	}
	aC = o + 4790
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 3 {
		goto N
	}
	aD = 5
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, o+99579, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bx = m.G1
	Fn8917(m, bx+32662, 1037, bx+2374)
	a = m.M
	r = 0
d:
	m.G0 = b + 128
	return r
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 32690
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 20997
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, D+99579, b+32)
	a = m.M
	goto f
b:
	bR = m.G9
	bS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c == bR {
		goto x
	}
	bU = m.G10
	if c == bU {
		goto x
	}
	bV = m.G5
	if c != bV {
		goto P
	}
x:
	bW = m.G9
	aF = base.B2i32(c == bW)
Q:
	if aF == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		aH = Z
		goto R
	}
	aG = Z + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	aH = aG
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bX = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[249])))
	if h == 0 {
		goto S
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aI + 1
T:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[250])))
	v = m.Env.PyObject_VectorcallMethod(m, bZ, b+64, int32(-2147483646), h)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	if v != 0 {
		goto U
	}
	f = 1040
a:
	bc = m.G1
	Fn8917(m, bc+32662, f, bc+2374)
	a = m.M
	k = 0
A:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		r = k
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		r = k
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	if bm != 0 {
		r = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	r = k
	goto d
r:
	switch l2 + -3 {
	case 0:
		T = s
		U = 0
		goto B
	case 1:
		at = s
		goto C
	case 2:
		goto V
	default:
		goto K
	}
s:
	bA = m.G1
	bB = Fn9042(m, l3, l1+l2<<2, b+64, b+96, l2, K, bA+32690)
	a = m.M
	if bB < 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am != 0 {
		l = am
		goto W
	}
	bC = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < an {
		goto X
	}
	bD = m.G10
	*(*int32)(unsafe.Add(a, uint32(bD))) = an + 1
X:
	ao = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	l = ao
W:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ap != 0 {
		n = ap
		goto Y
	}
	bE = m.G9
	aq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aq {
		goto Z
	}
	bF = m.G9
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq + 1
Z:
	ar = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	n = ar
Y:
	if 2 < uint32(l2) {
		c = n
		i = l
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bG != 0 {
		goto aa
	}
	ag = l2
	goto k
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto s
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto t
v:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto u
w:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto v
J:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto w
aa:
	R = l2 + 1
	if R == 3 {
		c = n
		i = l
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bH == 0 {
		ag = R
		goto k
	}
	S = l2 + 2
	if S == 3 {
		c = n
		i = l
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b+96+S<<2)))
	if bI == 0 {
		ag = S
		goto k
	}
	c = n
	i = l
	goto b
B:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = av + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if U != 0 {
		Y = U
		goto aj
	}
	bJ = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ay {
		goto ak
	}
	bK = m.G10
	*(*int32)(unsafe.Add(a, uint32(bK))) = ay + 1
ak:
	az = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	Y = az
aj:
	if T != 0 {
		c = T
		i = Y
		goto b
	}
	bL = m.G9
	aA = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aA {
		goto al
	}
	bM = m.G9
	*(*int32)(unsafe.Add(a, uint32(bM))) = aA + 1
al:
	aB = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	c = aB
	i = Y
	goto b
C:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = au + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	T = at
	U = u
	goto B
V:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = as + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	at = t
	goto C
L:
	aC = o + 5543
	goto M
N:
	aD = 3
	goto O
P:
	aE = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aE {
		aF = aE
		goto Q
	}
	f = 1039
	goto a
D:
	if 1073741823 < af {
		f = x
		goto a
	}
	bb = af + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bb
	if bb != 0 {
		f = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	f = x
	goto a
e:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		k = a8
		goto A
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	k = ba
	goto A
p:
	b5 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[252])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aU == 0 {
		goto ao
	}
	b7 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, d, aT)
	a = m.M
	e = b7
ap:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto aq
	}
	ae = d
	af = ab
	x = 1041
	goto D
S:
	ae = g
	af = aH
	x = 1040
	goto D
U:
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	aP = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[240])))
	aa = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[251])))
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, b0, aa, b1)
	a = m.M
	if p == 0 {
		goto ar
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		d = p
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ + 1
	d = p
	goto p
ar:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto F
	}
	b2 = m.G18
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aR, b3)
	a = m.M
	if b4 != 0 {
		goto as
	}
	f = 1041
	goto a
F:
	aS = Fn8930(m, aa)
	a = m.M
	if aS != 0 {
		d = aS
		goto p
	}
	f = 1041
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ao:
	b8 = m.Env.PyObject_GetAttr(m, d, aT)
	a = m.M
	e = b8
	goto ap
aq:
	if 1073741823 < ab {
		goto G
	}
	aV = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = m.G23
	if b9 == ca {
		goto at
	}
	j = 0
	a0 = b + 68
	q = e
	a1 = -2147483646
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	cb = m.G79
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cc
	w = Fn8911(m, q, a0, a1)
	a = m.M
	if j == 0 {
		goto q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto q
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	if w != 0 {
		goto av
	}
	f = 1041
	goto a
at:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aW {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aW + 1
aw:
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aX {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aX + 1
ax:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto I
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	j = ad
	a0 = b + 64
	q = ac
	a1 = 3
	goto au
av:
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto e
}
func Fn9579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, V, bs, y, W, H, X, I, Y, J, bt, bu, K, Z, L int32
	var aa, z, bv, bw, bx, N, by, bz, ab, O, P, ac, bA, ad, ae, Q int32
	var k, l, bB, bC, bD, bE, af, bF, ag, j, h, bG, ah, bH, bI, d int32
	var bJ, bK, bL, bM, ai, aj, ak, al, am, bN, bO, an, bP, bQ, p, ao int32
	var ap, aq, bR, bS, bT, bU, ar, as, at, bV, R, bW, q, au, av, bX int32
	var bY, bZ, aw, i, b0, b1, S, T, ax, ay, az, aA, r, aB, n, aC int32
	var aD, f, aE, aF, aG, aH, b2, b3, b4, b5, aI, aJ, aK, aL, aM, b6 int32
	var b7, aN, b8, b9, s, aO, aP, aQ, ca, aR, cb, aS, cc, cd, e, aT int32
	var aU, aV, ce, cf, g, aW, U, aX, aY, aZ, cg, ch, ci, cj, a0, a1 int32
	var a2, a3, a4, ck, cl, a5, cm, cn, t, a6, a7, a8, co, a9, cp, ba int32
	var cq, cr, bb, bc, bd, be, u, v, bf, bg, A, B, c, bh, o, C int32
	var bi, bj, D, bk, bl, w, E, cs, ct, cu, F, bm, bn, G, bo, bp int32
	var bq, x int32
	var cv int64
	_, _ = bx, cu
	br = m.G0
	b = br - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	cv = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cv
	if l3 == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto m
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto n
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 35710
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 20997
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, z+99579, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	bq = m.G1
	Fn9343(m, bq+35693, 1340, bq+2269)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 35710
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 20997
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, E+99579, b+32)
	a = m.M
	goto c
F:
	w = k + 2
	goto b
G:
	w = k + 3
	goto b
f:
	bF = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[255])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if ah == 0 {
		goto H
	}
	bH = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, h, ag)
	a = m.M
	d = bH
I:
	if d != 0 {
		goto J
	}
	c = 1342
a:
	bh = m.G1
	Fn9343(m, bh+35693, c, bh+2269)
	a = m.M
	o = 0
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		x = o
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		x = o
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		x = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	x = o
	goto e
p:
	ab = (2 - l2) & 3
	if ab == 0 {
		Q = l2
		goto K
	}
	O = l2
	P = b + 72 + l2<<2
	ac = ab
L:
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if bA == 0 {
		w = O
		goto b
	}
	ad = O + 1
	ae = ac + -1
	if ae != 0 {
		O = ad
		P = P + 4
		ac = ae
		goto L
	}
	Q = ad
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = Q
	l = b + 72 + Q<<2
M:
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	if bB == 0 {
		w = k
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bC != 0 {
		goto N
	}
	w = k + 1
	goto b
C:
	N = 0
	by = m.G1
	bz = Fn9435(m, l3, W, b+56, N, b+72, l2, y, by+35710, N)
	a = m.M
	if bz < N {
		goto c
	}
	goto p
m:
	if l2 != 2 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto f
n:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = 0
	bt = m.G1
	bu = Fn9435(m, l3, W, b+56, J, b+72, l2, y, bt+35710, J)
	a = m.M
	if bu < J {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto n
N:
	bD = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bD == 0 {
		goto F
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bE == 0 {
		goto G
	}
	af = k + 4
	if af != 2 {
		k = af
		l = l + 16
		goto M
	}
	goto f
H:
	bI = m.Env.PyObject_GetAttr(m, h, ag)
	a = m.M
	d = bI
	goto I
J:
	bJ = m.G9
	if d == bJ {
		goto q
	}
	bK = m.G10
	if d == bK {
		goto q
	}
	bL = m.G5
	if d != bL {
		goto S
	}
q:
	bM = m.G9
	aj = base.B2i32(d == bM)
T:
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
	if aj != 0 {
		goto U
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bO
	an = 1343
	bP = m.G6
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	p = Fn9355(m, bQ, b+60, -2147483647)
	a = m.M
	if p == am {
		c = an
		goto a
	}
	Fn9469(m, p, 0)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		c = an
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	aq = 1343
	if ap != 0 {
		c = aq
		goto a
	}
	A = p
	B = aq
i:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	c = B
	goto a
j:
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bf {
		c = v
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bg
	if bg != 0 {
		c = v
		goto a
	}
	A = u
	B = v
	goto i
S:
	ai = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ai {
		aj = ai
		goto T
	}
	u = d
	v = 1342
	goto j
U:
	bR = m.G9
	if j == bR {
		goto s
	}
	bS = m.G10
	if j == bS {
		goto s
	}
	bT = m.G5
	if j != bT {
		goto V
	}
s:
	bU = m.G9
	as = base.B2i32(j == bU)
W:
	if as == 0 {
		goto t
	}
	at = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[257])))
	R = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[258])))
	bW = *(*int32)(unsafe.Add(a, uint32(R)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bV, R, bW)
	a = m.M
	if q == 0 {
		goto X
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		i = q
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = au + 1
	i = q
u:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b1 = m.G23
	if b0 == b1 {
		goto Y
	}
	r = i
	aB = b + 60
	n = 0
	aC = -2147483648
Z:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	f = Fn9355(m, r, aB, aC)
	a = m.M
	if n == aD {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if f != 0 {
		goto aa
	}
	c = 1344
	goto a
V:
	ar = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= ar {
		as = ar
		goto W
	}
	c = 1344
	goto a
t:
	ca = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[259])))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aS == 0 {
		goto ab
	}
	cc = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, h, aR)
	a = m.M
	e = cc
ac:
	aT = 1346
	if e == 0 {
		c = aT
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aU + 1
ad:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	g = m.Env.PyObject_VectorcallMethod(m, cf, b+56, int32(-2147483647), aV)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto l
	}
	U = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		aY = U
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX
ae:
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if g == 0 {
		c = aT
		goto a
	}
	cg = m.G9
	if g == cg {
		goto w
	}
	ch = m.G10
	if g == ch {
		goto w
	}
	ci = m.G5
	if g != ci {
		goto af
	}
w:
	cj = m.G9
	a1 = base.B2i32(g == cj)
ag:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if a1 == 0 {
		goto ah
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cl
	a5 = 1347
	cm = m.G6
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	t = Fn9355(m, cn, b+60, -2147483647)
	a = m.M
	if t == a4 {
		c = a5
		goto a
	}
	Fn9469(m, t, 0)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		c = a5
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	a8 = 1347
	if a7 != 0 {
		c = a8
		goto a
	}
	A = t
	B = a8
	goto i
X:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto y
	}
	bX = m.G18
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, av, bY)
	a = m.M
	if bZ != 0 {
		goto ai
	}
	c = 1344
	goto a
y:
	aw = Fn9362(m, R)
	a = m.M
	if aw != 0 {
		i = aw
		goto u
	}
	c = 1344
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
Y:
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
aj:
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ay {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ay + 1
ak:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	r = S
	aB = b + 56
	n = T
	aC = 1
	goto Z
aa:
	b2 = m.G9
	if f == b2 {
		goto A
	}
	b3 = m.G10
	if f == b3 {
		goto A
	}
	b4 = m.G5
	if f != b4 {
		goto al
	}
A:
	b5 = m.G9
	aJ = base.B2i32(f == b5)
am:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if aJ != 0 {
		goto t
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b7
	aN = 1345
	b8 = m.G6
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	s = Fn9355(m, b9, b+60, -2147483647)
	a = m.M
	if s == aM {
		c = aN
		goto a
	}
	Fn9469(m, s, 0)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		c = aN
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	aQ = 1345
	if aP != 0 {
		c = aQ
		goto a
	}
	A = s
	B = aQ
	goto i
al:
	aI = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aI {
		aJ = aI
		goto am
	}
	u = f
	v = 1344
	goto j
ab:
	cd = m.Env.PyObject_GetAttr(m, h, aR)
	a = m.M
	e = cd
	goto ac
af:
	a0 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= a0 {
		a1 = a0
		goto ag
	}
	u = g
	v = 1346
	goto j
ah:
	co = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[263])))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cp)+76))
	if ba == 0 {
		goto an
	}
	cq = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, h, a9, j)
	a = m.M
	bb = cq
ao:
	if 0 <= bb {
		goto ap
	}
	c = 1348
	goto a
an:
	cr = m.Env.PyObject_SetAttr(m, h, a9, j)
	a = m.M
	bb = cr
	goto ao
ap:
	bc = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		o = bc
		goto o
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	o = be
	goto o
}
func Fn10160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, b, ak, bF, W, X, al, Y, am, Z, bG, bH, an, bI, ao, bJ int32
	var ap, aa, bK, F, bL, bM, bN, G, aq, ar, H, as, ab, ac, at, bO int32
	var au, bP, av, f, bQ, aw, c, bR, ax, j, bS, ay, az, aA, bT, bU int32
	var bV, I, aB, aC, aD, k, aE, bW, bX, aF, A, aG, aH, aI, bY, bZ int32
	var g, aJ, aK, aL, aM, b0, b1, aN, b2, b3, b4, b5, aO, aP, b6, b7 int32
	var aQ, aR, aS, d, aT, ad, b8, aU, aV, B, b9, i, aW, aX, aY, ca int32
	var cb, l, ae, aZ, a0, a1, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, a2, a3, cp, n, e, a4, af, cq, a5, a6, C, cr, ag int32
	var a7, a8, a9, ba, J, cs, ct, cu, cv, cw, bb, bc, bd, be, cx, ah int32
	var bf, cy, cz, o, K, bg, bh, bi, p, q, r, s, bj, bk, t, u int32
	var bl, L, N, O, P, bm, bn, bo, bp, bq, br, v, w, x, Q, R int32
	var S, bs, bt, T, D, bu, ai, y, z, bv, bw, aj, bx, h, U, by int32
	var bz, V, bA, bB, E int32
	var cA, cB, cC, bC, bD int64
	var cD float64
	_, _, _, _, _ = bN, bS, bV, co, cw
	bE = m.G0
	b = bE - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ak = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	cA = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cA
	if l3 == 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto i
	}
	if W == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 15691
	bS = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto J
	}
	ay = j + 4790
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	if l2 < 1 {
		goto L
	}
	az = 2
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	if l2 < 1 {
		goto N
	}
	aA = j + 20997
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, j+99579, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if I == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	aD = m.G1
	Fn9973(m, aD+15678, 492, aD+2323)
	a = m.M
	E = 0
e:
	m.G0 = b + 112
	return E
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if V == 0 {
		E = h
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bA {
		E = h
		goto e
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bB
	if bB != 0 {
		E = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	E = h
	goto e
l:
	bx = m.G1
	Fn9973(m, bx+15678, aj, bx+2323)
	a = m.M
	h = aw
	goto b
P:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax != 1 {
		goto Q
	}
	if 1073741823 < k {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	if k == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 2
s:
	aE = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aF = 0
	A = m.Env.PyObject_VectorcallMethod(m, bX, b+96, int32(-2147483646), aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if A != 0 {
		goto R
	}
	L = 494
	N = aF
	O = c
	P = 0
S:
	bm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bm {
		v = L
		w = N
		x = P
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bn
	if bn != 0 {
		v = L
		w = N
		x = P
		goto f
	}
	bo = L
	bp = N
	bq = O
	br = P
T:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	v = bo
	w = bp
	x = br
f:
	if x == 0 {
		T = v
		D = w
		goto m
	}
	Q = v
	R = w
	S = x
U:
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bs {
		T = Q
		D = R
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bt
	if bt != 0 {
		T = Q
		D = R
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	T = Q
	D = R
m:
	bu = m.G1
	Fn9973(m, bu+15678, T, bu+2323)
	a = m.M
	ai = 0
	if D == ai {
		h = ai
		goto b
	}
	y = ai
	z = D
n:
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bv {
		h = y
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bw
	if bw != 0 {
		h = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	h = y
	goto b
g:
	bQ = m.G1
	aw = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[266])))
	ax = m.Env.PySequence_Contains(m, c, bR)
	a = m.M
	if aw <= ax {
		goto P
	}
	aj = 493
	goto l
p:
	switch l2 + -1 {
	case 0:
		ab = 0
		goto u
	case 1:
		goto V
	default:
		goto I
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
q:
	Z = 0
	bG = m.G1
	bH = Fn10103(m, l3, l1+l2<<2, b+96, Z, b+88, l2, W, bG+15691, Z)
	a = m.M
	if bH < Z {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if an != 0 {
		aa = an
		goto W
	}
	bI = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ao {
		goto X
	}
	bJ = m.G10
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ao + 1
X:
	ap = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	aa = ap
W:
	if l2 != 0 {
		f = aa
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bK != 0 {
		f = aa
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F + 15691
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F + 100125
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, F+99579, b+64)
	a = m.M
	goto i
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	goto q
H:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = al + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	goto r
u:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	if ab != 0 {
		f = ab
		goto g
	}
	bO = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < au {
		goto ab
	}
	bP = m.G10
	*(*int32)(unsafe.Add(a, uint32(bP))) = au + 1
ab:
	av = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = av
	f = av
	goto g
V:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	ab = H
	goto u
J:
	ay = j + 5543
	goto K
L:
	az = 1
	goto M
N:
	aA = j + 100125
	goto O
a:
	bl = m.G1
	Fn9973(m, bl+15678, t, bl+2323)
	a = m.M
	y = 0
	z = u
	goto n
h:
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		v = p
		w = q
		x = s
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		v = p
		w = q
		x = s
		goto f
	}
	bo = p
	bp = q
	bq = r
	br = s
	goto T
v:
	if bb == 0 {
		goto ad
	}
	bc = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		o = bc
		goto o
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	o = be
o:
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K == 0 {
		goto ae
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 1
af:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = c
	y = K
	z = g
	goto n
w:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aT)+56))
	if ad == 0 {
		goto x
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if b8 == 0 {
		goto x
	}
	aU = 499
	aV = m.G5
	B = m.Env.PySlice_New(m, aV, d, aV)
	a = m.M
	if B == 0 {
		t = aU
		u = d
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	i = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if i == 0 {
		t = aU
		u = d
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = m.G12
	cb = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[270])))
	if aY != ca {
		goto ag
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae&1 == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		e = l
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ + 1
	e = l
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a4)+56))
	if af == 0 {
		goto A
	}
	cq = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if cq == 0 {
		goto A
	}
	a5 = 499
	a6 = m.G5
	C = m.Env.PySlice_New(m, e, a6, a6)
	a = m.M
	if C == 0 {
		p = a5
		q = d
		r = e
		s = i
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	if ag == 0 {
		p = a5
		q = d
		r = e
		s = i
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto C
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	J = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if J != 0 {
		goto ai
	}
	L = 499
	N = d
	O = ag
	P = i
	goto S
Q:
	if 1073741823 < k {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
aj:
	aP = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aQ = m.Env.PyObject_VectorcallMethod(m, b7, b+96, int32(-2147483646), int32(0))
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if aQ != 0 {
		d = aQ
		goto w
	}
	aj = 498
	goto l
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	aI = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bZ, b+96, int32(-2147483645), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto E
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto F
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if g == 0 {
		aj = 494
		goto l
	}
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[271])))
	aN = Fn10161(m, g, b1)
	a = m.M
	if !(0 <= aN) {
		t = 495
		u = g
		goto a
	}
	if aN == 0 {
		d = g
		goto w
	}
	b2 = m.G9
	if f == b2 {
		goto G
	}
	b3 = m.G10
	if f == b3 {
		goto G
	}
	b4 = m.G5
	if f != b4 {
		goto ak
	}
G:
	b5 = m.G9
	bb = base.B2i32(f == b5)
	goto v
ak:
	aO = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aO {
		bb = aO
		goto v
	}
	t = 496
	u = g
	goto a
c:
	if n != 0 {
		e = n
		goto z
	}
	Q = 499
	R = d
	S = i
	goto U
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a0 != 0 {
		goto am
	}
	a3 = a2
an:
	cp = m.Env.PyLong_FromLong(m, a3+1)
	a = m.M
	n = cp
	goto c
x:
	ck = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ck
	cl = m.G1
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, cl+58385, b+32)
	a = m.M
	t = 499
	u = d
	goto a
ag:
	ch = m.G34
	if aY != ch {
		goto ao
	}
	cD = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ci = m.Env.PyFloat_FromDouble(m, base.F64_add(cD, float64(1)))
	a = m.M
	n = ci
	goto c
ah:
	a0 = ae & 2
	a1 = int32(uint32(ae) >> 3)
	if a1 == 1 {
		goto al
	}
	if a1 != 2 {
		goto ap
	}
	cB = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cC = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bC = cB<<30 | cC
	if a0 != 0 {
		goto aq
	}
	bD = bC
ar:
	cc = m.Env.PyLong_FromLongLong(m, bD+1)
	a = m.M
	n = cc
	goto c
ap:
	cd = m.G12
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+48))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, d, l)
	a = m.M
	n = cg
	goto c
aq:
	bD = 0 - bC
	goto ar
ao:
	cj = m.Env.PyNumber_Add(m, d, l)
	a = m.M
	n = cj
	goto c
am:
	a3 = 0 - a2
	goto an
ai:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = i
	y = J
	z = d
	goto n
A:
	cs = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cs
	ct = m.G1
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, ct+58385, b+48)
	a = m.M
	p = 499
	q = d
	r = e
	s = i
	goto h
ad:
	cx = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[272])))
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bf {
		o = ah
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bf + 1
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[272])))
	o = cz
	goto o
ae:
	bh = 0
	bi = 496
	if o == bh {
		t = bi
		u = g
		goto a
	}
	p = bi
	q = g
	r = o
	s = bh
	goto h
}
func Fn10377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, b, d, bb, T, D, E, U, F, V, G, W, H, X, I, Y int32
	var J, Z, K, aa, bc, bd, be, bf, ab, bg, bh, bi, bj, ac, bk, bl int32
	var bm, bn, ad, bo, bp, bq, br, ae, bs, bt, bu, bv, af, bw, bx, by int32
	var bz, ag, bA, bB, ah, f, ai, L, bC, g, bD, bE, bF, h, aj, ak int32
	var N, al, O, am, P, an, Q, ao, R, ap, i, aq, ar, S, as, bG int32
	var at, bH, au, bI, bJ, bK, bL, av, bM, bN, bO, bP, aw, bQ, bR, bS int32
	var bT, ax, bU, bV, bW, bX, ay, bY, bZ, b0, b1, az, b2, b3, aA, j int32
	var aB, k, b4, b5, b6, b7, b8, b9, ca, l, n, aC, aD, o, aE, aF int32
	var p, aG, aH, q, aI, aJ, r, aK, aL, s, aM, aN, t, aO, aP, u int32
	var aQ, aR, c, cb, aS, aT, aU, cc, cd, ce, v, aV, aW, w, aX, aY int32
	var x, aZ, a0, y, a1, a2, z, a3, a4, A, a5, a6, B, a7, a8, a9 int32
	var e int32
	var C, cf, cg, ch, ci int64
	_, _, _ = bF, cb, ce
	ba = m.G0
	b = ba - 144
	m.G0 = b
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	d = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	cf = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 76841
	cb = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto I
	}
	aS = c + 4790
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	if l2 < 1 {
		goto K
	}
	aT = 7
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	if l2 < 1 {
		goto M
	}
	aU = c + 20997
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	cc = m.G15
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, c+99579, b)
	a = m.M
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if x == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if y == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if z == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if A == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if B == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	a9 = m.G1
	Fn10278(m, a9+76456, 178, a9+2424)
	a = m.M
	e = 0
b:
	m.G0 = b + 144
	return e
c:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+136))
	l = Fn10379(m, b4, b5, b6, b7, b8, b9, ca, k)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if n == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if o == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if p == 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if q == 0 {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	r = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if r == 0 {
		goto p
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto p
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	s = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if s == 0 {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if t == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	u = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if u == 0 {
		e = l
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		e = l
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		e = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = l
	goto b
s:
	switch l2 + -1 {
	case 0:
		ar = 0
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	case 6:
		goto O
	default:
		goto H
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if h == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
t:
	bc = m.G1
	bd = Fn10378(m, l3, l1+l2<<2, b+64, b+112, l2, D, bc+76841)
	a = m.M
	if bd < 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if be != 0 {
		goto P
	}
	bf = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ab {
		goto Q
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = ab + 1
Q:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
P:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bi != 0 {
		goto R
	}
	bj = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ac {
		goto S
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = ac + 1
S:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
R:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bm != 0 {
		goto T
	}
	bn = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ad {
		goto U
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ad + 1
U:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
T:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bq != 0 {
		goto V
	}
	br = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ae {
		goto W
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = ae + 1
W:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bt
V:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bu != 0 {
		goto X
	}
	bv = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < af {
		goto Y
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = af + 1
Y:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
X:
	by = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if by != 0 {
		goto Z
	}
	bz = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ag {
		goto aa
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = ag + 1
aa:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bB
Z:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ah != 0 {
		L = ah
		goto ab
	}
	f = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	L = f
ab:
	if l2 != 0 {
		k = L
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bC != 0 {
		k = L
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 100125
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, g+99579, b+32)
	a = m.M
	goto d
u:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	goto t
v:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	goto u
w:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	goto v
x:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	goto w
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
	goto x
z:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	goto y
G:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	goto z
A:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < as {
		at = ar
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = as + 1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	at = bG
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	if at != 0 {
		goto al
	}
	bH = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < au {
		goto am
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = au + 1
am:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ
al:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bK != 0 {
		goto an
	}
	bL = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < av {
		goto ao
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = av + 1
ao:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bN
an:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bO != 0 {
		goto ap
	}
	bP = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < aw {
		goto aq
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aw + 1
aq:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bR
ap:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bS != 0 {
		goto ar
	}
	bT = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ax {
		goto as
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = ax + 1
as:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bV
ar:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bW != 0 {
		goto at
	}
	bX = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ay {
		goto au
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = ay + 1
au:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bZ
at:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b0 != 0 {
		goto av
	}
	b1 = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < az {
		goto aw
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = az + 1
aw:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b3
av:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aA != 0 {
		k = aA
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(T)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aB + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	k = j
	goto c
B:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aq + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	ar = i
	goto A
C:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	goto B
D:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	goto C
E:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	goto D
F:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
	goto E
O:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = N
	goto F
I:
	aS = c + 5543
	goto J
K:
	aT = 1
	goto L
M:
	aU = c + 100125
	goto N
}
func Fn10829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, b, aj, by, A, ak, P, al, Q, am, R, bz, bA, S, an, T int32
	var ao, B, bB, bC, bD, U, bE, bF, ap, V, W, aq, bG, ar, as, X int32
	var p, q, bH, bI, bJ, bK, at, bL, Y, j, bM, Z, k, bN, au, aa int32
	var av, ab, aw, bO, l, c, d, ax, bP, ac, bQ, r, ay, az, bR, bS int32
	var bT, aA, f, bU, bV, s, t, aB, aC, ad, ae, aD, aE, n, g, C int32
	var D, aF, u, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, bW, aQ, bX int32
	var aR, bY, v, bZ, o, h, b0, aS, b1, b2, b3, b4, b5, af, aT, ag int32
	var aU, b6, aV, ah, aW, b7, b8, ai, b9, E, aX, F, aY, aZ, ca, a0 int32
	var cb, a1, G, a2, a3, a4, a5, cc, a6, cd, a7, ce, cf, a8, H, a9 int32
	var ba, bb, bc, bd, be, bf, cg, i, bg, I, bh, ch, ci, w, bi, bj int32
	var bk, bl, x, bm, bn, e, J, bo, bp, K, bq, br, y, L, cj, ck int32
	var cl, N, bs, bt, O, bu, bv, bw, z int32
	var cm int64
	_, _ = bD, cl
	bx = m.G0
	b = bx - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aj = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	cm = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cm
	if l3 == 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto w
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto x
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 80751
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 20997
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, B+99579, b)
	a = m.M
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bw = m.G1
	Fn10624(m, bw+80539, 359, bw+2289)
	a = m.M
	z = 0
e:
	m.G0 = b + 80
	return z
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 80751
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 20997
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, L+99579, b+32)
	a = m.M
	goto c
K:
	y = p + 2
	goto b
L:
	y = p + 3
	goto b
f:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(j)+92))
	Z = bM
M:
	k = *(*int32)(unsafe.Add(a, uint32(Z)))
	if k == 0 {
		goto N
	}
	bN = m.G5
	if k != bN {
		goto O
	}
N:
	au = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if au != 0 {
		Z = au
		goto M
	}
	aa = 0
	l = aa
	c = aa
	d = aa
P:
	ax = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[280])))
	ac = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[281])))
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bP, ac, bQ)
	a = m.M
	if r == 0 {
		goto Q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		f = r
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ay + 1
	f = r
y:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = m.G23
	if bU == bV {
		goto R
	}
	n = f
	g = 0
	C = b + 60
	D = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	aF = 0
	u = Fn10622(m, n, C, D, aF)
	a = m.M
	if g == aF {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if u == 0 {
		goto l
	}
	if c == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto o
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	bW = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[282])))
	bX = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aR == 0 {
		goto S
	}
	bY = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, Y, aQ)
	a = m.M
	i = bY
T:
	if i == 0 {
		goto U
	}
	bg = m.Env.PySequence_Contains(m, i, u)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if bg < 0 {
		goto V
	}
	if 1073741823 < I {
		goto A
	}
	bh = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	ch = m.G10
	ci = m.G9
	if bg == 1 {
		goto W
	}
	w = ch
X:
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		x = w
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bi + 1
	x = w
B:
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		e = x
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		e = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = x
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto p
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		goto p
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		z = e
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		z = e
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		z = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	z = e
	goto e
C:
	ap = (2 - l2) & 3
	if ap == 0 {
		X = l2
		goto Y
	}
	V = l2
	W = b + 72 + l2<<2
	aq = ap
Z:
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if bG == 0 {
		y = V
		goto b
	}
	ar = V + 1
	as = aq + -1
	if as != 0 {
		V = ar
		W = W + 4
		aq = as
		goto Z
	}
	X = ar
Y:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = X
	q = b + 72 + X<<2
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if bH == 0 {
		y = p
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bI != 0 {
		goto ab
	}
	y = p + 1
	goto b
H:
	U = 0
	bE = m.G1
	bF = Fn10751(m, l3, ak, b+56, U, b+72, l2, A, bE+80751, U)
	a = m.M
	if bF < U {
		goto c
	}
	goto C
w:
	if l2 != 2 {
		goto J
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto f
x:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = 0
	bz = m.G1
	bA = Fn10751(m, l3, ak, b+56, R, b+72, l2, A, bz+80751, R)
	a = m.M
	if bA < R {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto C
I:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto x
ab:
	bJ = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bJ == 0 {
		goto K
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bK == 0 {
		goto L
	}
	at = p + 4
	if at != 2 {
		p = at
		q = q + 16
		goto aa
	}
	goto f
O:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = av + 1
ag:
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
ah:
	bO = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	l = k
	c = ab
	d = bO
	goto P
S:
	cg = m.Env.PyObject_GetAttr(m, Y, aQ)
	a = m.M
	i = cg
	goto T
l:
	v = *(*int32)(unsafe.Add(a, uint32(j)+88))
	bZ = m.G15
	if v == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if o != h {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = 0
	F = v
aj:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ
	if aZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	ca = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < a0 {
		goto ak
	}
	cb = m.G10
	*(*int32)(unsafe.Add(a, uint32(cb))) = a0 + 1
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	G = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = l
	if G == 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		goto r
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto s
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	cc = m.G10
	if d == 0 {
		e = cc
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	cd = m.G10
	if 1073741823 < a6 {
		e = cd
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	ce = m.G10
	if a7 != 0 {
		e = ce
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cf = m.G10
	e = cf
	goto a
Q:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto al
	}
	bR = m.G18
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, az, bS)
	a = m.M
	if bT == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aA = Fn10627(m, ac)
	a = m.M
	if aA == 0 {
		goto l
	}
	f = aA
	goto y
R:
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aB + 1
am:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aC + 1
an:
	ad = 2
	ae = b + 56
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		n = s
		g = t
		C = ae
		D = ad
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		n = s
		g = t
		C = ae
		D = ad
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = s
	g = t
	C = ae
	D = ad
	goto j
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	H = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = l
	if H == 0 {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto t
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	if c == 0 {
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto u
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if d == 0 {
		goto v
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto v
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	bf = m.G1
	Fn10624(m, bf+80539, 361, bf+2289)
	a = m.M
	e = 0
	goto a
ai:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	if aS&67108864 == 0 {
		goto ao
	}
	b1 = Fn10760(m, o, h)
	a = m.M
	ai = b1
D:
	if ai == 0 {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	E = b9
E:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = aX
	if E == aX {
		goto q
	}
	F = E
	goto aj
ao:
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+84))
	if -1 < b3 {
		goto h
	}
	if -1 < aS {
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if b4&1073741824 == 0 {
		goto h
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if b5&64 == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if af == 0 {
		goto ap
	}
	aT = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if aT < 1 {
		goto g
	}
	ag = af + 16
	aU = aT
aq:
	b6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b6 == h {
		E = v
		goto E
	}
	aV = aU + -1
	if aV == 0 {
		goto g
	}
	ag = ag + 4
	aU = aV
	goto aq
h:
	b8 = m.Env.PyErr_GivenExceptionMatches(m, o, h)
	a = m.M
	ai = b8
	goto D
ap:
	ah = o
ar:
	if ah == 0 {
		goto as
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ah)+128))
	if aW != h {
		ah = aW
		goto ar
	}
	E = v
	goto E
as:
	b7 = m.G21
	ai = base.B2i32(h == b7)
	goto D
F:
	x = 0
	goto B
U:
	bl = m.G1
	Fn10624(m, bl+80539, 364, bl+2289)
	a = m.M
	goto F
V:
	if 1073741823 < I {
		goto G
	}
	bj = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bk = m.G1
	Fn10624(m, bk+80539, 364, bk+2289)
	a = m.M
	goto F
W:
	w = ci
	goto X
}
func Fn11082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bF, b, am, bG, W, X, an, Y, ao, bH, bI, ap, bJ, D, aq, Z int32
	var bK, E, bL, bM, bN, F, ar, as, G, at, aa, ab, au, bO, H, av int32
	var I, aw, d, bP, ac, bQ, t, ax, n, bR, ay, az, aA, bS, bT, bU int32
	var J, aB, aC, aD, aE, bV, bW, bX, aF, f, aG, aH, aI, aJ, bY, bZ int32
	var b0, b1, i, aK, aL, aM, b2, ad, b3, u, aN, aO, b4, b5, b6, aP int32
	var g, aQ, aR, aS, aT, b7, b8, b9, ca, c, aU, aV, aW, cb, ae, cc int32
	var v, aX, aY, cd, ce, cf, aZ, h, a0, a1, a2, a3, cg, ch, ci, cj int32
	var j, a4, a5, o, a6, a7, e, a8, a9, ba, ck, cl, bb, af, K, ag int32
	var cm, bc, L, ah, cn, co, cp, bd, be, cq, cr, w, bf, bg, ai, N int32
	var bh, bi, bj, bk, bl, O, bm, bn, bo, aj, ak, p, q, r, s, bp int32
	var P, x, al, bq, br, bs, l, Q, R, S, T, bt, bu, y, z, A int32
	var B, bv, bw, bx, by, bz, bA, k, U, bB, bC, V, bD, bE, C int32
	var cs int64
	_, _, _ = bN, bR, bU
	bF = m.G0
	b = bF - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	am = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	cs = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	if l3 == 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto g
	}
	if W == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 66310
	bR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto R
	}
	ay = n + 4790
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	if l2 < 1 {
		goto T
	}
	az = 2
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	if l2 < 1 {
		goto V
	}
	aA = n + 20997
W:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, n+99579, b)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	aD = m.G1
	Fn10885(m, aD+66302, 272, aD+2805)
	a = m.M
	C = 0
d:
	m.G0 = b + 96
	return C
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		C = k
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bD {
		C = k
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bE
	if bE != 0 {
		C = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	C = k
	goto d
q:
	if y == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	if z == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	if B == 0 {
		k = A
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bz {
		k = A
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bA
	if bA != 0 {
		k = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = A
	goto b
e:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	y = Q
	z = S
	A = T
	B = R
	goto q
l:
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	bs = m.G1
	Fn10885(m, bs+66302, al, bs+2805)
	a = m.M
	l = 0
	if i == l {
		y = P
		z = l
		A = l
		B = l
		goto q
	}
	Q = P
	R = l
	S = l
	T = l
	goto e
a:
	bp = m.G1
	Fn10885(m, bp+66302, s, bp+2805)
	a = m.M
	Q = p
	R = q
	S = r
	T = 0
	goto e
t:
	ak = 0
	p = ak
	q = ak
	r = ak
	s = 274
	goto a
u:
	bm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bm {
		goto v
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bn
	if bn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	bo = m.G1
	Fn10885(m, bo+66302, bl, bo+2805)
	a = m.M
	aj = 0
	Q = c
	R = aj
	S = aj
	T = aj
	goto e
w:
	bk = 0
	p = c
	q = bk
	r = bk
	s = 277
	goto a
x:
	bj = m.G1
	Fn10885(m, bj+66302, 273, bj+2805)
	a = m.M
	k = 0
	goto b
m:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+52))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+56))
	if aI == 0 {
		goto y
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if aJ == 0 {
		goto y
	}
	bY = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, d, f)
	a = m.M
	i = bY
z:
	if i != 0 {
		goto X
	}
	P = 0
	x = f
	al = 273
	goto l
Y:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto Z
	}
	bV = m.G18
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, aE, bW)
	a = m.M
	if bX == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aF = Fn10904(m, ac)
	a = m.M
	if aF == 0 {
		goto x
	}
	f = aF
	goto m
f:
	aw = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[286])))
	ac = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[287])))
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bP, ac, bQ)
	a = m.M
	if t == 0 {
		goto Y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		f = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ax + 1
	f = t
	goto m
n:
	switch l2 + -1 {
	case 0:
		aa = 0
		goto A
	case 1:
		goto aa
	default:
		goto Q
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ar {
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = as
	if as != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
o:
	bH = m.G1
	bI = Fn11038(m, l3, l1+l2<<2, b+64, b+56, l2, W, bH+66310)
	a = m.M
	if bI < 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap != 0 {
		Z = ap
		goto ab
	}
	bJ = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[285])))
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aq + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	Z = D
ab:
	if l2 != 0 {
		I = Z
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bK != 0 {
		I = Z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 66310
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 100125
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, E+99579, b+32)
	a = m.M
	goto g
p:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ao {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ao + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	goto o
P:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < an {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = an + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	goto p
A:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < au {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = au + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	if aa != 0 {
		I = aa
		goto f
	}
	bO = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[285])))
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = av + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	I = H
	goto f
aa:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = at + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	aa = G
	goto A
R:
	ay = n + 5543
	goto S
T:
	az = 1
	goto U
V:
	aA = n + 100125
	goto W
y:
	if aH == 0 {
		goto ai
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if bZ != 0 {
		b0 = Fn11056(m, d, f)
		a = m.M
		i = b0
		goto z
	}
ai:
	b1 = Fn11057(m, d, f)
	a = m.M
	i = b1
	goto z
X:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aM = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[286])))
	ad = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[288])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, b2, ad, b3)
	a = m.M
	if u == 0 {
		goto aj
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		g = u
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aN + 1
	g = u
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+52))
	aS = *(*int32)(unsafe.Add(a, uint32(aQ)+56))
	if aS == 0 {
		goto D
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if aT == 0 {
		goto D
	}
	b7 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	c = b7
E:
	if c != 0 {
		goto ak
	}
	bl = 274
	O = g
	goto u
aj:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto al
	}
	b4 = m.G18
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, aO, b5)
	a = m.M
	if b6 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aP = Fn10904(m, ad)
	a = m.M
	if aP == 0 {
		goto t
	}
	g = aP
	goto C
D:
	if aR == 0 {
		goto am
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if b8 != 0 {
		b9 = Fn11056(m, d, g)
		a = m.M
		c = b9
		goto E
	}
am:
	ca = Fn11057(m, d, g)
	a = m.M
	c = ca
	goto E
ak:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	aW = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[286])))
	ae = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[289])))
	cc = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cb, ae, cc)
	a = m.M
	if v == 0 {
		goto an
	}
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		h = v
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aX + 1
	h = v
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+52))
	a2 = *(*int32)(unsafe.Add(a, uint32(a0)+56))
	if a2 == 0 {
		goto H
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if a3 == 0 {
		goto H
	}
	cg = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, d, h)
	a = m.M
	j = cg
I:
	if j != 0 {
		goto ao
	}
	P = c
	x = h
	al = 277
	goto l
an:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto ap
	}
	cd = m.G18
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aY, ce)
	a = m.M
	if cf == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aZ = Fn10904(m, ae)
	a = m.M
	if aZ == 0 {
		goto w
	}
	h = aZ
	goto G
H:
	if a1 == 0 {
		goto aq
	}
	ch = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if ch != 0 {
		ci = Fn11056(m, d, h)
		a = m.M
		j = ci
		goto I
	}
aq:
	cj = Fn11057(m, d, h)
	a = m.M
	j = cj
	goto I
ao:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto J
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	o = Fn11083(m, j, i, 0)
	a = m.M
	if o == 0 {
		bl = 277
		O = j
		goto u
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto K
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	e = Fn11083(m, o, c, 0)
	a = m.M
	if e == 0 {
		P = c
		x = o
		al = 277
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto L
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	ba = 0
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[290])))
	bb = Fn11084(m, I, cl)
	a = m.M
	if !(ba <= bb) {
		p = c
		q = ba
		r = e
		s = 279
		goto a
	}
	af = 0
	if bb == af {
		ai = af
		goto M
	}
	K = Fn11085(m, e, c, 0)
	a = m.M
	if K != 0 {
		goto ar
	}
	p = c
	q = af
	r = e
	s = 280
	goto a
M:
	N = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if N != 0 {
		goto as
	}
	p = c
	q = ai
	r = e
	s = 283
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ag = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	bc = b + 64 | 4
	L = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[292])))
	ah = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[293])))
	if ah != cn {
		goto at
	}
	bd = 24
au:
	be = *(*int32)(unsafe.Add(a, uint32(L+bd)))
	if be == 0 {
		goto N
	}
	cq = m.T0[be].(func(*base.Module, int32, int32, int32, int32) int32)(m, L, bc, -2147483644, 0)
	a = m.M
	w = cq
av:
	if w != 0 {
		goto aw
	}
	p = c
	q = K
	r = e
	s = 281
	goto a
N:
	cr = m.Env.PyObject_VectorcallDict(m, L, bc, int32(-2147483644), int32(0))
	a = m.M
	w = cr
	goto av
at:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+85)))
	if co&8 == 0 {
		goto N
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	bd = cp
	goto au
aw:
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto O
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	ai = K
	goto M
as:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = c
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bi + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = e
	Q = c
	R = ai
	S = e
	T = N
	goto e
}
func Fn11624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, b, af, bw, D, ag, O, ah, P, ai, bx, by, Q, aj, R, ak int32
	var E, bz, bA, bB, bC, bD, al, S, T, am, bE, an, ao, U, o, p int32
	var bF, bG, bH, bI, ap, r, bJ, V, bK, bL, bM, bN, s, aq, bO, W int32
	var bP, t, ar, as, bQ, bR, bS, at, e, bT, au, bU, av, bV, bW, j int32
	var aw, ax, bX, ay, bY, az, bZ, b0, l, c, aA, aB, aC, aD, X, b1 int32
	var aE, aF, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, F, Y, G int32
	var Z, aG, d, aH, cd, ce, cf, aI, n, aJ, aK, aL, cg, aa, ch, u int32
	var aM, aN, ci, cj, ck, aO, aP, aQ, aR, aS, f, cl, aT, cm, aU, cn int32
	var co, g, aV, aW, cp, cq, ab, ac, aX, aY, aZ, a0, q, v, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, ad, H, a9, ba, ae, bb, w, x, y, bc int32
	var bd, be, bf, bg, h, i, bh, z, A, bi, bj, bk, bl, k, I, bm int32
	var bn, J, bo, bp, B, K, cr, cs, ct, L, bq, br, N, bs, bt, bu int32
	var C int32
	var cu int64
	_, _ = bB, ct
	bv = m.G0
	b = bv - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	af = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bw
	cu = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cu
	if l3 == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto n
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto o
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 67
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 20997
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, E+99579, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	bu = m.G1
	Fn11523(m, bu+37, 91, bu+2439)
	a = m.M
	C = 0
e:
	m.G0 = b + 96
	return C
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 67
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 20997
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, K+99579, b+32)
	a = m.M
	goto c
J:
	B = o + 2
	goto b
K:
	B = o + 3
	goto b
f:
	r = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[296])))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[297])))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[298])))
	bN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[299])))
	s = Fn11520(m, r+829568, bK, bL, bM, bN)
	a = m.M
	if s == 0 {
		goto L
	}
	aq = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[298])))
	W = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[300])))
	bP = *(*int32)(unsafe.Add(a, uint32(W)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bO, W, bP)
	a = m.M
	if t == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		e = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
	e = t
p:
	bT = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[301])))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if av == 0 {
		goto N
	}
	bV = m.T0[av].(func(*base.Module, int32, int32) int32)(m, e, au)
	a = m.M
	j = bV
O:
	if j == 0 {
		a8 = e
		goto q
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
	bX = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[302])))
	bY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if az == 0 {
		goto P
	}
	bZ = m.T0[az].(func(*base.Module, int32, int32) int32)(m, V, ay)
	a = m.M
	l = bZ
Q:
	if l != 0 {
		goto R
	}
	w = j
	x = 0
	y = 100
s:
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		h = x
		i = y
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		h = x
		i = y
		goto a
	}
	be = w
	bf = x
	bg = y
S:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	h = bf
	i = bg
a:
	bh = m.G1
	Fn11523(m, bh+37, i, bh+2439)
	a = m.M
	z = h
	A = 0
T:
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		goto t
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bj
	if bj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if z == 0 {
		k = A
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bk {
		k = A
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bl
	if bl != 0 {
		k = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = A
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		C = k
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		C = k
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		C = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	C = k
	goto e
u:
	al = (2 - l2) & 3
	if al == 0 {
		U = l2
		goto U
	}
	S = l2
	T = b + 56 + l2<<2
	am = al
V:
	bE = *(*int32)(unsafe.Add(a, uint32(T)))
	if bE == 0 {
		B = S
		goto b
	}
	an = S + 1
	ao = am + -1
	if ao != 0 {
		S = an
		T = T + 4
		am = ao
		goto V
	}
	U = an
U:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = U
	p = b + 56 + U<<2
W:
	bF = *(*int32)(unsafe.Add(a, uint32(p)))
	if bF == 0 {
		B = o
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bG != 0 {
		goto X
	}
	B = o + 1
	goto b
G:
	bC = m.G1
	bD = Fn11608(m, l3, ag, b+64, b+56, l2, D, bC+67)
	a = m.M
	if bD < 0 {
		goto c
	}
	goto u
n:
	if l2 != 2 {
		goto I
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto f
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	bx = m.G1
	by = Fn11608(m, l3, ag, b+64, b+56, l2, D, bx+67)
	a = m.M
	if by < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto o
X:
	bH = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bH == 0 {
		goto J
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bI == 0 {
		goto K
	}
	ap = o + 4
	if ap != 2 {
		o = ap
		p = p + 16
		goto W
	}
	goto f
j:
	h = 0
	i = 100
	goto a
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto w
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	ae = 0
	bb = 100
	if ad == ae {
		h = ae
		i = bb
		goto a
	}
	w = ad
	x = ae
	y = bb
	goto s
q:
	ad = 0
	H = a8
	goto v
k:
	cl = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[303])))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aU == 0 {
		goto ac
	}
	cn = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, f, aT)
	a = m.M
	g = cn
ad:
	if g != 0 {
		goto ae
	}
	w = f
	x = n
	y = 101
	goto s
L:
	aS = m.G1
	Fn11523(m, aS+37, 96, aS+2439)
	a = m.M
	k = 0
	goto g
M:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto af
	}
	bQ = m.G18
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, as, bR)
	a = m.M
	if bS == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	at = Fn11526(m, W)
	a = m.M
	if at == 0 {
		goto j
	}
	e = at
	goto p
N:
	bW = m.Env.PyObject_GetAttr(m, e, au)
	a = m.M
	j = bW
	goto O
P:
	b0 = m.Env.PyObject_GetAttr(m, V, ay)
	a = m.M
	l = b0
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	c = Fn11548(m, j, b+68, -2147483647)
	a = m.M
	if c == 0 {
		ad = j
		H = l
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G14
	if X != b1 {
		goto ag
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE <= 1073741823 {
		goto ah
	}
	d = c
l:
	aH = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = Fn11616(m, b+84, cf+4, aI<<25>>31+int32(uint32(aI)>>2)&7)
	a = m.M
	if n == 0 {
		a8 = d
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aL = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[298])))
	aa = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[300])))
	ch = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cg, aa, ch)
	a = m.M
	if u == 0 {
		goto ai
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		f = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aM + 1
	f = u
	goto k
aj:
	if 1073741823 < Y {
		goto j
	}
	aP = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	aQ = 100
	aR = 0
	if aP != 0 {
		h = aR
		i = aQ
		goto a
	}
	be = c
	bf = aR
	bg = aQ
	goto S
A:
	if 1073741823 < Z {
		d = G
		goto l
	}
	aG = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		d = G
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = G
	goto l
ag:
	b2 = m.G12
	if X != b2 {
		goto ak
	}
	b3 = m.G12
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+44))
	b5 = m.T0[b4].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = b5
B:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if F == 0 {
		goto aj
	}
	G = F
	Z = Y
	goto A
ah:
	aF = aE + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	G = c
	Z = aF
	goto A
ak:
	b6 = m.G34
	if X == b6 {
		b7 = m.G34
		b8 = *(*int32)(unsafe.Add(a, uint32(b7)+44))
		b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		F = b9
		goto B
	}
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[306])))
	cc = m.Env.PyObject_Format(m, c, cb)
	a = m.M
	F = cc
	goto B
ai:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto C
	}
	ci = m.G18
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aN, cj)
	a = m.M
	if ck != 0 {
		goto al
	}
	h = n
	i = 101
	goto a
C:
	aO = Fn11526(m, aa)
	a = m.M
	if aO != 0 {
		f = aO
		goto k
	}
	h = n
	i = 101
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ac:
	co = m.Env.PyObject_GetAttr(m, f, aT)
	a = m.M
	g = co
	goto ad
ae:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cq = m.G23
	if cp == cq {
		goto am
	}
	q = 0
	v = g
	a1 = b + 64 | 4
	a2 = -2147483645
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	a3 = Fn11548(m, v, a1, a2)
	a = m.M
	if q == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	if a3 != 0 {
		z = n
		A = a3
		goto T
	}
	h = n
	i = 101
	goto a
am:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aX {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aX + 1
ao:
	aY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aY {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aY + 1
ap:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	q = ac
	v = ab
	a1 = b + 64
	a2 = 4
	goto an
}
func Fn11834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, cp, b, aH, aI, j, cq, ap, aq, aJ, aK, aL, cr, cs, i, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, Y, aW, Z, ct, cu, cv, p int32
	var cw, aX, cx, aY, cy, cz, q, aZ, cA, ar, cB, r, a0, cC, cD, g int32
	var a1, a2, a3, a4, a5, a6, a7, cE, cF, a8, a9, ba, bb, aa, bc, cG int32
	var bd, cH, ab, as, ac, ad, be, ae, c, I, bf, s, e, f, cI, cJ int32
	var bg, cK, at, bh, au, bi, av, bj, aw, bk, bl, cL, cM, cN, bm, bn int32
	var bo, bp, bq, br, d, bs, cO, cP, bt, bu, af, bv, cQ, bw, ax, bx int32
	var by, J, cR, cS, cT, cU, bz, bA, cV, cW, cX, ag, bB, ay, bC, az int32
	var bD, bE, K, L, bF, bG, h, bH, bI, cY, aA, t, u, cZ, c0, bJ int32
	var bK, bL, bM, bN, v, w, bO, bP, bQ, bR, c1, bS, bT, bU, bV, bW int32
	var c2, bX, bY, c3, c4, c5, k, l, n, o, bZ, b0, aB, aC, aD, aE int32
	var aF, aG, ah, ai, aj, ak, al, b1, b2, b3, b4, b5, b6, b7, x, y int32
	var z, A, b8, N, O, P, Q, R, b9, ca, B, C, D, E, cb, cc int32
	var S, T, U, cd, F, V, G, H, ce, cf, cg, ch, am, ci, cj, ck int32
	var cl, an, c6, c7, c8, cm, cn, co, W, X int32
	var c9 int64
	_, _, _, _, _ = cv, cU, cX, c5, c8
	ao = 0
	cp = m.G0
	b = cp - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	aH = 1
	if aH < l2 {
		goto I
	}
	aI = aH
J:
	j = m.Env.PyTuple_FromArray(m, l1+4, aI+-1)
	a = m.M
	if j == 0 {
		W = b
		X = ao
		goto d
	}
	cq = m.G1
	c9 = *(*int64)(unsafe.Add(a, uint32(cq)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c9
	if l3 == 0 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto a
	}
	if ap == 0 {
		goto p
	}
	if l2 == 0 {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aJ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aJ + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
K:
	aK = 1
	if l2 < aK {
		goto M
	}
	aL = aK
N:
	cr = m.G1
	cs = Fn11803(m, l3, l1+l2<<2, b+112, b+108, aL, ap, cr+76841)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cs < 0 {
		goto O
	}
	if 0 < l2 {
		p = i
		goto h
	}
	aM = (1 - l2) & 7
	if aM == 0 {
		aR = l2
		goto P
	}
	aN = l2
	aO = aM
Q:
	if i == 0 {
		goto q
	}
	aP = aN + 1
	aQ = aO + -1
	if aQ != 0 {
		aN = aP
		aO = aQ
		goto Q
	}
	aR = aP
P:
	if uint32(l2+6) < 7 {
		p = i
		goto h
	}
	aS = aR + -1
R:
	if i == 0 {
		goto q
	}
	aT = aS + 8
	if aT != 0 {
		aS = aT
		goto R
	}
	p = i
h:
	cw = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[308])))
	cx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aY == 0 {
		goto S
	}
	cy = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, p, aX)
	a = m.M
	q = cy
T:
	if q != 0 {
		goto U
	}
	aZ = 0
	S = 147
	T = aZ
	U = aZ
e:
	cd = m.G1
	Fn11713(m, cd+73537, S, cd+1896)
	a = m.M
	F = b
	V = 0
	G = T
	H = U
r:
	if G == 0 {
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ce {
		goto i
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cf
	if cf != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	if H == 0 {
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cg {
		goto j
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ch
	if ch != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(F)+108))
	if am == 0 {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ci {
		goto k
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cj
	if cj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k:
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ck {
		W = F
		X = V
		goto d
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	if cl != 0 {
		W = F
		X = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	W = F
	X = V
d:
	m.G0 = W + 128
	return X
I:
	aI = l2
	goto J
a:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto s
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	co = m.G1
	Fn11713(m, co+73537, 146, co+1896)
	a = m.M
	W = b
	X = ao
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an + 100125
	c6 = m.G15
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, an+99579, b+80)
	a = m.M
	goto a
p:
	if l2 < 1 {
		goto V
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aW {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	p = Y
	goto h
M:
	aL = l2
	goto N
O:
	if i == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 100125
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, Z+99579, b)
	a = m.M
	goto a
S:
	cz = m.Env.PyObject_GetAttr(m, p, aX)
	a = m.M
	q = cz
	goto T
U:
	cA = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	cB = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[309])))
	if r == ar {
		a5 = q
		goto X
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a0 + 1
Y:
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[310])))
	g = m.Env.PyObject_Vectorcall(m, cD, b+112|4, int32(-2147483646), r)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto u
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if g != 0 {
		goto Z
	}
	a5 = 0
X:
	a6 = 0
	aC = a5
	aD = ar
	aE = a6
	aF = a6
aa:
	aG = 0
	if aC == aG {
		x = aD
		y = aE
		z = aF
		A = aG
		goto c
	}
	ah = aC
	ai = aD
	aj = aE
	ak = aF
	al = aG
ab:
	b1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b1 {
		x = ai
		y = aj
		z = ak
		A = al
		goto c
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b2
	if b2 != 0 {
		x = ai
		y = aj
		z = ak
		A = al
		goto c
	}
	b3 = ah
	b4 = ai
	b5 = aj
	b6 = ak
	b7 = al
ac:
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	x = b4
	y = b5
	z = b6
	A = b7
c:
	b8 = 147
	if x == 0 {
		B = b8
		C = y
		D = z
		E = A
		goto l
	}
	N = b8
	O = x
	P = y
	Q = z
	R = A
v:
	b9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b9 {
		B = N
		C = P
		D = Q
		E = R
		goto l
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ca
	if ca != 0 {
		B = N
		C = P
		D = Q
		E = R
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	B = N
	C = P
	D = Q
	E = R
l:
	if E == 0 {
		S = B
		T = C
		U = D
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cb {
		S = B
		T = C
		U = D
		goto e
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cc
	if cc != 0 {
		S = B
		T = C
		U = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	S = B
	T = C
	U = D
	goto e
Z:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cE = m.G31
	if a7 == cE {
		goto ad
	}
	cF = m.G32
	if a7 != cF {
		goto ae
	}
ad:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a8 <= 1073741823 {
		goto af
	}
	ae = 0
	c = g
	I = 0
m:
	bf = 0
	s = ae
	e = bf
	f = bf
ag:
	if I != 0 {
		goto ah
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = m.G31
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cI != cJ {
		goto ai
	}
	if bg <= s {
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = *(*int32)(unsafe.Add(a, uint32(cK+s<<2)))
	bh = *(*int32)(unsafe.Add(a, uint32(at)))
	if bh < 1073741824 {
		av = at
		bj = bh
		goto w
	}
	aw = at
x:
	br = s + 1
	d = aw
aj:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cO = m.G32
	if bs == cO {
		goto ak
	}
	cP = m.G31
	if bs != cP {
		goto al
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bt != 2 {
		J = bt
		goto y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bv {
		bw = bu
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bv + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bw = cQ
am:
	ax = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bx <= 1073741823 {
		az = ax
		bD = af
		bE = bx
		goto z
	}
	K = ax
	L = af
A:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		v = K
		w = L
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG == 0 {
		bL = d
		bM = K
		bN = L
		goto B
	}
	v = K
	w = L
g:
	if f == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if e == 0 {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto o
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	c1 = m.Env.PyObject_SetAttr(m, p, w, v)
	a = m.M
	if c1 != -1 {
		s = br
		e = v
		f = w
		goto ag
	}
	N = 148
	O = c
	P = w
	Q = v
	R = 0
	goto v
b:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bZ {
		x = l
		y = n
		z = o
		A = 0
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b0
	aB = 0
	if b0 == aB {
		b3 = k
		b4 = l
		b5 = n
		b6 = o
		b7 = aB
		goto ac
	}
	x = l
	y = n
	z = o
	A = aB
	goto c
C:
	if 1073741823 < as {
		ae = ab
		c = ac
		I = ad
		goto m
	}
	be = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		ae = ab
		c = ac
		I = ad
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ae = ab
	c = ac
	I = ad
	goto m
ae:
	bb = 0
	aa = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if aa != 0 {
		goto an
	}
	bc = 0
	k = g
	l = bc
	n = bb
	o = bc
	goto b
af:
	a9 = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	ba = 0
	ab = ba
	as = a9
	ac = g
	ad = ba
	goto C
an:
	cG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cG)+112))
	if bd == 0 {
		k = g
		l = aa
		n = bb
		o = 0
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = -1
	as = cH
	ac = aa
	ad = bd
	goto C
D:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto E
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	c2 = Fn11830(m)
	a = m.M
	if c2 != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	bX = m.G1
	if t != 0 {
		goto ap
	}
	bY = 20997
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX + bY
	c3 = m.G26
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, bX+42843, b+64)
	a = m.M
ao:
	aC = t
	aD = c
	aE = f
	aF = e
	goto aa
ar:
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bS {
		goto F
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bT
	if bT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	ah = t
	ai = c
	aj = f
	ak = e
	al = h
	goto ab
f:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bo = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bp {
		F = b
		V = bo
		G = f
		H = e
		goto r
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp + 1
	F = b
	V = bq
	G = f
	H = e
	goto r
ah:
	bk = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bk != 0 {
		br = s
		d = bk
		goto aj
	}
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto f
	}
	cL = m.G27
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = Fn11735(m, bl, cM)
	a = m.M
	if cN != 0 {
		goto as
	}
	N = 147
	O = c
	P = f
	Q = e
	R = 0
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(av))) = bj + 1
	aw = av
	goto x
ai:
	if bg <= s {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16+s<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bi {
		aw = au
		goto x
	}
	av = au
	bj = bi
	goto w
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
B:
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	v = bM
	w = bN
	goto g
al:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h == 0 {
		k = d
		l = c
		n = f
		o = e
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto H
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	cY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cY)+112))
	t = m.T0[aA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if t != 0 {
		goto at
	}
	bU = 0
	goto D
z:
	*(*int32)(unsafe.Add(a, uint32(az))) = bE + 1
	K = az
	L = bD
	goto A
au:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bB {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bB + 1
av:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741824 <= bC {
		K = ay
		L = ag
		goto A
	}
	az = ay
	bD = ag
	bE = bC
	goto z
y:
	if J < 3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	cR = m.G1
	cS = m.G26
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, cR+99663, b+32)
	a = m.M
	k = d
	l = c
	n = f
	o = e
	goto b
ak:
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if by == 2 {
		goto au
	}
	J = by
	goto y
aw:
	if J < 0 {
		k = d
		l = c
		n = f
		o = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	bz = m.G1
	if J == 1 {
		goto ax
	}
	bA = 20997
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz + bA
	cV = m.G26
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, bz+42843, b+48)
	a = m.M
	k = d
	l = c
	n = f
	o = e
	goto b
ax:
	bA = 100125
	goto ay
at:
	u = m.T0[aA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if u == 0 {
		bU = 1
		goto D
	}
	cZ = m.T0[aA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c0 = Fn11827(m, cZ, 2)
	a = m.M
	if c0 < 0 {
		goto ar
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		v = u
		w = t
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		v = u
		w = t
		goto g
	}
	bL = h
	bM = u
	bN = t
	goto B
ap:
	bY = 100125
	goto aq
}
