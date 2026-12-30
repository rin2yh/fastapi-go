//go:build !arm64 && !amd64

package p107

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p106"
	"unsafe"
)

func Fn1606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, bi, b, l, C, W, bj, bk, g, bl, X, bm, Y, D, Z, bn int32
	var aa, bo, ab, E, ac, bp, ad, bq, ae, F, af, br, ag, bs, ah, G int32
	var ai, bt, aj, bu, ak, H, al, bv, am, bw, an, I, ao, bx, ap, by int32
	var aq, bz, d, bA, ar, bB, as, bC, at, bD, au, bE, av, bF, aw, bG int32
	var e, n, bH, bI, bJ, ax, ay, o, az, aA, p, aB, aC, q, aD, aE int32
	var r, aF, aG, s, aH, aI, t, aJ, aK, aL, J, K, L, N, O, P int32
	var Q, c, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, aM, aN, aO, aP, b5, R, b6, j, aQ int32
	var aR, b7, b8, b9, aS, h, i, aT, ca, aU, cb, cc, S, cd, ce, aV int32
	var cf, aW, cg, ch, ci, cj, T, aX, aY, aZ, a0, a1, u, a2, a3, f int32
	var v, a4, a5, w, a6, a7, x, a8, a9, y, ba, bb, z, bc, bd, A int32
	var be, bf, B, bg, bh, k int32
	var U, ck, cl, cm, cn int64
	_ = bJ
	V = 0
	bi = m.G0
	b = bi - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	l = m.G1
	ck = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cn
	if l3 == V {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C <= -1 {
		goto a
	}
	if C == 0 {
		goto s
	}
	if l2 != 0 {
		goto t
	}
	W = 0
	bj = m.G1
	bk = Fn1520(m, l3, l1+l2<<2, b+32, b+64, W, C, bj+43076)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bk < W {
		goto z
	}
	if g != 0 {
		D = g
		goto A
	}
	bl = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < X {
		goto B
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = X + 1
B:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	D = Y
A:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Z != 0 {
		E = Z
		goto C
	}
	bn = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < aa {
		goto D
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = aa + 1
D:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	E = ab
C:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac != 0 {
		F = ac
		goto E
	}
	bp = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ad {
		goto F
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = ad + 1
F:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	F = ae
E:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af != 0 {
		G = af
		goto G
	}
	br = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ag {
		goto H
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = ag + 1
H:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	G = ah
G:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ai != 0 {
		H = ai
		goto I
	}
	bt = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < aj {
		goto J
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = aj + 1
J:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	H = ak
I:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al != 0 {
		I = al
		goto K
	}
	bv = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < am {
		goto L
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = am + 1
L:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	I = an
K:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ao != 0 {
		J = E
		K = D
		L = ao
		N = F
		O = G
		P = H
		Q = I
		goto u
	}
	bx = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ap {
		goto M
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ap + 1
M:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	J = E
	K = D
	L = aq
	N = F
	O = G
	P = H
	Q = I
u:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto e
	}
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[4])))
	bM = m.Env.PyDict_SetItem(m, c, bL, K)
	a = m.M
	if bM < 0 {
		goto b
	}
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[5])))
	bP = m.Env.PyDict_SetItem(m, c, bO, J)
	a = m.M
	if bP < 0 {
		goto b
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[6])))
	bS = m.Env.PyDict_SetItem(m, c, bR, N)
	a = m.M
	if bS < 0 {
		goto b
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[7])))
	bV = m.Env.PyDict_SetItem(m, c, bU, O)
	a = m.M
	if bV < 0 {
		goto b
	}
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[8])))
	bY = m.Env.PyDict_SetItem(m, c, bX, P)
	a = m.M
	if bY < 0 {
		goto b
	}
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[9])))
	b1 = m.Env.PyDict_SetItem(m, c, b0, Q)
	a = m.M
	if b1 < 0 {
		goto b
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[10])))
	b4 = m.Env.PyDict_SetItem(m, c, b3, L)
	a = m.M
	if 0 <= b4 {
		goto N
	}
b:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	aO = m.G1
	Fn1309(m, aO+43058, 755, aO+1774)
	a = m.M
	f = 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		k = f
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		k = f
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bh
	if bh != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = f
d:
	m.G0 = b + 96
	return k
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if o == 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto o
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto p
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto p
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto q
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	aL = m.G1
	Fn1309(m, aL+43058, 743, aL+1774)
	a = m.M
	k = 0
	goto d
z:
	if g == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 43076
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	bH = m.G15
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, n+102398, b)
	a = m.M
	goto a
s:
	if l2 != 0 {
		goto t
	}
	bz = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(bz)))
	if d < 1073741824 {
		goto O
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
P:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
Q:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
R:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
S:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE
T:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
v:
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	J = e
	K = e
	L = e
	N = e
	O = e
	P = e
	Q = e
	goto u
U:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = d + 6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	if 1073741817 < d {
		goto v
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = d + 7
	goto v
V:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = d + 5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	if d != 1073741819 {
		goto U
	}
	goto T
W:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = d + 4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	if d < 1073741820 {
		goto V
	}
	goto S
X:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = d + 3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	if d != 1073741821 {
		goto W
	}
	goto R
Y:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	if d < 1073741822 {
		goto X
	}
	goto Q
O:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	if d != 1073741823 {
		goto Y
	}
	goto P
N:
	aP = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[11])))
	R = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[12])))
	b6 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, b5, R, b6)
	a = m.M
	if j == 0 {
		goto Z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		h = j
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ + 1
	h = j
w:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	aT = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ca
	aU = b + 32 | 4
	cb = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[14])))
	cc = m.G8
	S = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if cb != S {
		goto ab
	}
	aV = 24
ac:
	cf = m.G8
	aW = *(*int32)(unsafe.Add(a, uint32(cf+aV)))
	if aW == 0 {
		goto x
	}
	cg = m.G8
	ch = m.T0[aW].(func(*base.Module, int32, int32, int32, int32) int32)(m, cg, aU, -2147483645, 0)
	a = m.M
	T = ch
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if T == 0 {
		goto c
	}
	u = T
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		f = u
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		f = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = u
	goto f
c:
	a1 = m.G1
	Fn1309(m, a1+43058, 757, a1+1774)
	a = m.M
	u = 0
	goto ae
Z:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto af
	}
	b7 = m.G17
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aR, b8)
	a = m.M
	if b9 == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aS = Fn1312(m, R)
	a = m.M
	if aS == 0 {
		goto c
	}
	h = aS
	goto w
aa:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
x:
	ci = m.G8
	cj = m.Env.PyObject_VectorcallDict(m, ci, aU, int32(-2147483645), int32(0))
	a = m.M
	T = cj
	goto ad
ab:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(S)+85)))
	if cd&8 == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(S)+28))
	aV = ce
	goto ac
}
func Fn1618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	b4 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[16])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 88411
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21592
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, x+102398, b)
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
	Fn1309(m, a1+88288, 869, a1+1774)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 88411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 21592
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, B+102398, b+32)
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
	ag = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[17])))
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
	Fn1309(m, aS+88288, 870, aS+1774)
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
	ba = Fn1520(m, l3, W, b+56, b+72, l2, w, a9+88411)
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
	a5 = Fn1520(m, l3, W, b+56, b+72, l2, w, a4+88411)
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
	al = m.G24
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		f = al
		goto d
	}
	an = m.G24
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
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[18])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[18])))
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
	bo = m.G22
	if o != bo {
		goto S
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G22
	if av != bp {
		goto T
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	b6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bq = m.G23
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
	b0 = m.G24
	l = b0
	goto m
o:
	bZ = m.G23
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
	bE = m.G11
	if o != bE {
		goto W
	}
	bF = m.G23
	if d == c {
		e = bF
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = m.G11
	if bG != bH {
		goto c
	}
	bI = m.G24
	bJ = m.G23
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
	bD = m.G24
	e = bD
	goto a
S:
	bu = m.G25
	if o != bu {
		goto V
	}
	bv = m.G23
	if d == c {
		e = bv
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = m.G25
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
	bx = m.G23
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
	br = m.G25
	if av != br {
		goto c
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(N) {
		goto ad
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bt = m.G23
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
	bA = m.G22
	if ax != bA {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(T) {
		goto af
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = m.G23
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
	bL = m.G10
	if o != bL {
		goto ah
	}
	bM = m.G23
	if d == c {
		e = bM
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = m.G10
	if aG != bN {
		goto ai
	}
	bO = Fn1619(m, d, c)
	a = m.M
	e = bO
	goto a
X:
	aF = bJ
	goto Y
ah:
	bR = m.G26
	if o != bR {
		goto c
	}
	bS = m.G23
	if d == c {
		e = bS
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = m.G26
	if aH != bT {
		goto aj
	}
	bU = Fn1621(m, d, c)
	a = m.M
	e = bU
	goto a
ai:
	bP = m.G26
	if aG != bP {
		goto c
	}
	bQ = Fn1620(m, d, c)
	a = m.M
	e = bQ
	goto a
aj:
	bV = m.G10
	if aH != bV {
		goto c
	}
	bW = Fn1622(m, d, c)
	a = m.M
	e = bW
	goto a
}
func Fn2861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bl, b, G, H, I, ab, J, bm, bn, ac, bo, ad, bp, ae, K int32
	var af, bq, ag, br, ah, L, ai, bs, aj, bt, ak, N, al, bu, r, am int32
	var O, bv, s, bw, bx, by, t, an, ao, P, ap, bz, l, bA, aq, bB int32
	var ar, bC, bD, bE, u, as, Q, c, R, S, T, bF, at, bG, n, bH int32
	var bI, v, bJ, bK, bL, w, au, av, x, aw, ax, y, ay, az, z, aA int32
	var aB, aC, U, bM, bN, bO, bP, aD, f, bQ, bR, bS, bT, bU, V, aE int32
	var aF, aG, bV, aH, bW, aI, bX, aJ, bY, bZ, d, aK, b0, W, b1, o int32
	var aL, aM, b2, b3, b4, aN, g, b5, b6, X, Y, aO, aP, aQ, aR, e int32
	var h, aS, aT, aU, b7, k, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var Z, a5, a6, i, j, a7, A, p, a8, a9, B, ba, bb, C, bc, bd int32
	var D, be, bf, E, bg, bh, F, bi, bj, q int32
	var bk, b8, b9, ca int64
	_, _ = by, bL
	aa = 0
	bl = m.G0
	b = bl - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	G = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ca
	if l3 == aa {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto g
	}
	if H == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 69675
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 102944
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, v+102398, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	aC = m.G1
	Fn2729(m, aC+69649, 329, aC+2572)
	a = m.M
	q = 0
c:
	m.G0 = b + 128
	return q
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto n
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto o
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F == 0 {
		q = p
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		q = p
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	q = p
	goto c
a:
	a7 = m.G1
	Fn2729(m, a7+69649, j, a7+2572)
	a = m.M
	A = i
	p = 0
	goto u
d:
	aK = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[22])))
	W = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[23])))
	b1 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, b0, W, b1)
	a = m.M
	if o == 0 {
		goto H
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		g = o
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aL + 1
	g = o
w:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b6 = m.G28
	if b5 == b6 {
		goto I
	}
	e = 0
	h = g
	aS = b + 96 | 4
	aT = -2147483648
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	aU = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b7
	k = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[25])))
	if k == 0 {
		goto K
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aV + 1
L:
	aW = m.Env.PyObject_Vectorcall(m, h, aS, aT, k)
	a = m.M
	if e == 0 {
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto p
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto x
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto y
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aW != 0 {
		A = d
		p = aW
		goto u
	}
	i = d
	j = 351
	goto a
e:
	bV = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < aH {
		goto M
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = aH + 1
M:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = m.G5
	if 1073741823 < aI {
		d = bX
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	bY = m.G5
	if aJ != 0 {
		d = bY
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bZ = m.G5
	d = bZ
	goto d
z:
	if aG != 0 {
		goto e
	}
	d = c
	goto d
f:
	aD = 348
	f = m.Env.PyObject_RichCompare(m, c, n, int32(2))
	a = m.M
	if f != 0 {
		goto N
	}
	i = c
	j = aD
	goto a
O:
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = m.G22
	if U == bM {
		goto f
	}
	bN = m.G25
	if U != bN {
		goto P
	}
	if c == n {
		goto e
	}
	goto f
q:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
Q:
	bG = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[26])))
	bH = m.G5
	if n != bH {
		goto O
	}
	bI = m.G5
	if c != bI {
		goto f
	}
	goto e
s:
	if l2 != 1 {
		goto G
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	bz = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(bz)))
	if l < 1073741824 {
		goto S
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
T:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bB
A:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	bE = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[26])))
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = as + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	Q = m.G5
	c = u
	R = Q
	S = Q
	T = Q
	goto q
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
t:
	J = 0
	bm = m.G1
	bn = Fn2834(m, l3, l1+l2<<2, b+96, J, b+64, l2, H, bm+69675, J)
	a = m.M
	if bn < J {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ac != 0 {
		K = ac
		goto V
	}
	bo = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ad {
		goto W
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = ad + 1
W:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	K = ae
V:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af != 0 {
		L = af
		goto X
	}
	bq = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ag {
		goto Y
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = ag + 1
Y:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	L = ah
X:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai != 0 {
		N = ai
		goto Z
	}
	bs = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aj {
		goto aa
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = aj + 1
aa:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	N = ak
Z:
	al = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if al != 0 {
		O = al
		goto ab
	}
	bu = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[26])))
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = am + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	O = r
ab:
	if l2 != 0 {
		c = O
		R = N
		S = K
		T = L
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bv != 0 {
		c = O
		R = N
		S = K
		T = L
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 69675
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 102944
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, s+102398, b+32)
	a = m.M
	goto g
F:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	goto t
ae:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = l + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	if 1073741821 < l {
		goto A
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = l + 3
	goto A
S:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	if l != 1073741823 {
		goto ae
	}
	goto T
P:
	bO = m.G11
	if U != bO {
		goto f
	}
	if c == n {
		goto e
	}
	bP = m.Env.PyUnicode_Equal(m, c, n)
	a = m.M
	aG = base.B2i32(bP != 0)
	goto z
N:
	bQ = m.G23
	if f == bQ {
		goto B
	}
	bR = m.G24
	if f == bR {
		goto B
	}
	bS = m.G5
	if f != bS {
		goto af
	}
B:
	bT = m.G23
	V = base.B2i32(f == bT)
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto C
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if 0 <= V {
		aG = V
		goto z
	}
	i = c
	j = aD
	goto a
af:
	bU = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	V = bU
	goto ag
H:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto D
	}
	b2 = m.G17
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aM, b3)
	a = m.M
	if b4 != 0 {
		goto ah
	}
	i = d
	j = 351
	goto a
D:
	aN = Fn2745(m, W)
	a = m.M
	if aN != 0 {
		g = aN
		goto w
	}
	i = d
	j = 351
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
I:
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aO {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO + 1
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aP {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aP + 1
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	e = Y
	h = X
	aS = b + 96
	aT = 1
	goto J
K:
	if e == 0 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	Z = 351
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		i = d
		j = Z
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		i = d
		j = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = d
	j = Z
	goto a
}
func Fn2932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bt, b, l, D, E, ac, F, bu, bv, ad, bw, ae, bx, af, G int32
	var ag, by, ah, bz, ai, H, aj, bA, ak, bB, al, I, am, bC, an, bD int32
	var ao, J, ap, bE, aq, bF, ar, K, as, bG, at, bH, au, L, bI, n int32
	var bJ, bK, bL, o, av, aw, N, ax, bM, h, bN, ay, az, bO, aA, bP int32
	var bQ, aB, O, bR, bS, aC, p, bT, bU, bV, q, aD, aE, r, aF, aG int32
	var s, aH, aI, t, aJ, aK, u, aL, aM, v, aN, aO, aP, bW, bX, P int32
	var bY, bZ, aQ, b0, b1, Q, b2, b3, f, R, S, T, U, V, W, aR int32
	var b4, b5, X, b6, i, aS, aT, b7, b8, b9, aU, d, ca, cb, Y, Z int32
	var aV, aW, aX, aY, c, e, aZ, a0, a1, cc, g, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, j, w, bf, bg, x, bh, bi, y int32
	var bj, bk, z, bl, bm, A, bn, bo, B, bp, bq, C, br, bs, k int32
	var aa, cd, ce, cf, cg int64
	_, _ = bL, bV
	ab = 0
	bt = m.G0
	b = bt - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	l = m.G1
	cd = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cg
	if l3 == ab {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 64640
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 102944
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, p+102398, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	aP = m.G1
	Fn2729(m, aP+64614, 3483, aP+2572)
	a = m.M
	k = 0
c:
	m.G0 = b + 144
	return k
k:
	aR = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b5 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[22])))
	X = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[23])))
	b6 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, b5, X, b6)
	a = m.M
	if i == 0 {
		goto D
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		d = i
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aS + 1
	d = i
v:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = m.G28
	if ca == cb {
		goto E
	}
	c = 0
	e = d
	aZ = b + 96 | 4
	a0 = -2147483648
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	a1 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	g = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[32])))
	if g == 0 {
		goto G
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a2 + 1
H:
	a3 = m.Env.PyObject_Vectorcall(m, e, aZ, a0, g)
	a = m.M
	if c == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto w
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto x
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if a3 == 0 {
		goto a
	}
	j = a3
I:
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if w == 0 {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		goto r
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		k = j
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < br {
		k = j
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	k = j
	goto c
y:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	if 1073741823 < P {
		goto J
	}
	bZ = m.G5
	aQ = P + 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aQ
	Q = aQ
K:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	if 1073741823 < Q {
		goto L
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = Q + 1
L:
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	R = f
	S = f
	T = f
	U = f
	V = f
	W = f
	goto k
z:
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	P = bX
	goto y
t:
	if l2 != 1 {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bM = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(bM)))
	if h < 1073741824 {
		goto N
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
O:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	bO = *(*int32)(unsafe.Add(a, uint32(az)))
	O = bO
P:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bR
	if 1073741823 < O {
		goto z
	}
	bS = m.G5
	aC = O + 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = aC
	P = aC
	goto y
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if o == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
u:
	F = 0
	bu = m.G1
	bv = Fn2834(m, l3, l1+l2<<2, b+96, F, b+64, l2, D, bu+64640, F)
	a = m.M
	if bv < F {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad != 0 {
		G = ad
		goto Q
	}
	bw = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ae {
		goto R
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = ae + 1
R:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	G = af
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag != 0 {
		H = ag
		goto S
	}
	by = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ah {
		goto T
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ah + 1
T:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	H = ai
S:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj != 0 {
		I = aj
		goto U
	}
	bA = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ak {
		goto V
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ak + 1
V:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	I = al
U:
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if am != 0 {
		J = am
		goto W
	}
	bC = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < an {
		goto X
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = an + 1
X:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	J = ao
W:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap != 0 {
		K = ap
		goto Y
	}
	bE = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aq {
		goto Z
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq + 1
Z:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	K = ar
Y:
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if as != 0 {
		L = as
		goto aa
	}
	bG = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < at {
		goto ab
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = at + 1
ab:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	L = au
aa:
	if l2 != 0 {
		R = G
		S = L
		T = H
		U = I
		V = J
		W = K
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bI != 0 {
		R = G
		S = L
		T = H
		U = I
		V = J
		W = K
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 64640
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 102944
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, n+102398, b+32)
	a = m.M
	goto d
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	goto u
ad:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = h + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	if h < 1073741822 {
		goto ae
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bP
	goto z
N:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	if h != 1073741823 {
		goto ad
	}
	goto O
ae:
	bQ = m.G5
	aB = h + 3
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aB
	O = aB
	goto P
J:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	Q = b1
	goto K
a:
	be = m.G1
	Fn2729(m, be+64614, 3511, be+2572)
	a = m.M
	j = 0
	goto I
D:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto af
	}
	b7 = m.G17
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aT, b8)
	a = m.M
	if b9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aU = Fn2745(m, X)
	a = m.M
	if aU == 0 {
		goto a
	}
	d = aU
	goto v
E:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aV {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aV + 1
ag:
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aW {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW + 1
ah:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	c = Z
	e = Y
	aZ = b + 96
	a0 = 1
	goto F
G:
	if c == 0 {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto s
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bt, b, l, D, E, ac, F, bu, bv, ad, bw, ae, bx, af, G int32
	var ag, by, ah, bz, ai, H, aj, bA, ak, bB, al, I, am, bC, an, bD int32
	var ao, J, ap, bE, aq, bF, ar, K, as, bG, at, bH, au, L, bI, n int32
	var bJ, bK, bL, o, av, aw, N, ax, bM, h, bN, ay, az, bO, aA, bP int32
	var bQ, aB, O, bR, bS, aC, p, bT, bU, bV, q, aD, aE, r, aF, aG int32
	var s, aH, aI, t, aJ, aK, u, aL, aM, v, aN, aO, aP, bW, bX, P int32
	var bY, bZ, aQ, b0, b1, Q, b2, b3, f, R, S, T, U, V, W, aR int32
	var b4, b5, X, b6, i, aS, aT, b7, b8, b9, aU, d, ca, cb, Y, Z int32
	var aV, aW, aX, aY, c, e, aZ, a0, a1, cc, g, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, j, w, bf, bg, x, bh, bi, y int32
	var bj, bk, z, bl, bm, A, bn, bo, B, bp, bq, C, br, bs, k int32
	var aa, cd, ce, cf, cg int64
	_, _ = bL, bV
	ab = 0
	bt = m.G0
	b = bt - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	l = m.G1
	cd = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cg
	if l3 == ab {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 64927
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 102944
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, p+102398, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	aP = m.G1
	Fn2729(m, aP+64901, 3615, aP+2572)
	a = m.M
	k = 0
c:
	m.G0 = b + 144
	return k
k:
	aR = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b5 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[22])))
	X = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[23])))
	b6 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, b5, X, b6)
	a = m.M
	if i == 0 {
		goto D
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		d = i
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aS + 1
	d = i
v:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = m.G28
	if ca == cb {
		goto E
	}
	c = 0
	e = d
	aZ = b + 96 | 4
	a0 = -2147483648
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	a1 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	g = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[38])))
	if g == 0 {
		goto G
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a2 + 1
H:
	a3 = m.Env.PyObject_Vectorcall(m, e, aZ, a0, g)
	a = m.M
	if c == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto w
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto x
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if a3 == 0 {
		goto a
	}
	j = a3
I:
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if w == 0 {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		goto r
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		k = j
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < br {
		k = j
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	k = j
	goto c
y:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	if 1073741823 < P {
		goto J
	}
	bZ = m.G5
	aQ = P + 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aQ
	Q = aQ
K:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	if 1073741823 < Q {
		goto L
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = Q + 1
L:
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	R = f
	S = f
	T = f
	U = f
	V = f
	W = f
	goto k
z:
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	P = bX
	goto y
t:
	if l2 != 1 {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bM = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(bM)))
	if h < 1073741824 {
		goto N
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
O:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	bO = *(*int32)(unsafe.Add(a, uint32(az)))
	O = bO
P:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bR
	if 1073741823 < O {
		goto z
	}
	bS = m.G5
	aC = O + 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = aC
	P = aC
	goto y
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if o == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
u:
	F = 0
	bu = m.G1
	bv = Fn2834(m, l3, l1+l2<<2, b+96, F, b+64, l2, D, bu+64927, F)
	a = m.M
	if bv < F {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad != 0 {
		G = ad
		goto Q
	}
	bw = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ae {
		goto R
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = ae + 1
R:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	G = af
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag != 0 {
		H = ag
		goto S
	}
	by = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ah {
		goto T
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ah + 1
T:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	H = ai
S:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj != 0 {
		I = aj
		goto U
	}
	bA = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ak {
		goto V
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ak + 1
V:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	I = al
U:
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if am != 0 {
		J = am
		goto W
	}
	bC = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < an {
		goto X
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = an + 1
X:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	J = ao
W:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap != 0 {
		K = ap
		goto Y
	}
	bE = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aq {
		goto Z
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq + 1
Z:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	K = ar
Y:
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if as != 0 {
		L = as
		goto aa
	}
	bG = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < at {
		goto ab
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = at + 1
ab:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	L = au
aa:
	if l2 != 0 {
		R = G
		S = L
		T = H
		U = I
		V = J
		W = K
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bI != 0 {
		R = G
		S = L
		T = H
		U = I
		V = J
		W = K
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 64927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 102944
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, n+102398, b+32)
	a = m.M
	goto d
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	goto u
ad:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = h + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	if h < 1073741822 {
		goto ae
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bP
	goto z
N:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	if h != 1073741823 {
		goto ad
	}
	goto O
ae:
	bQ = m.G5
	aB = h + 3
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aB
	O = aB
	goto P
J:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	Q = b1
	goto K
a:
	be = m.G1
	Fn2729(m, be+64901, 3643, be+2572)
	a = m.M
	j = 0
	goto I
D:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto af
	}
	b7 = m.G17
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aT, b8)
	a = m.M
	if b9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aU = Fn2745(m, X)
	a = m.M
	if aU == 0 {
		goto a
	}
	d = aU
	goto v
E:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aV {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aV + 1
ag:
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aW {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW + 1
ah:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	c = Z
	e = Y
	aZ = b + 96
	a0 = 1
	goto F
G:
	if c == 0 {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto s
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bp, b, h, q, r, ac, s, bq, br, ad, bs, ae, bt, af, t int32
	var ag, bu, ah, bv, ai, u, aj, bw, ak, bx, al, v, am, by, an, bz int32
	var ao, w, ap, bA, aq, bB, ar, x, as, bC, at, bD, au, y, av, bE int32
	var aw, bF, ax, z, ay, bG, az, bH, aA, A, aB, bI, aC, bJ, aD, B int32
	var aE, bK, aF, bL, aG, C, bM, l, bN, bO, bP, D, aH, bQ, i, bR int32
	var aI, aJ, bS, aK, bT, bU, aL, E, bV, bW, aM, n, bX, bY, bZ, F int32
	var o, aN, aO, aP, aQ, b0, b1, G, b2, b3, aR, b4, b5, H, b6, b7 int32
	var aS, b8, b9, I, ca, cb, aT, cc, cd, J, ce, cf, aU, cg, ch, K int32
	var ci, cj, aV, ck, cl, L, cm, cn, c, N, O, P, Q, R, S, T int32
	var U, V, W, aW, co, cp, X, cq, j, aX, aY, cr, cs, ct, aZ, e int32
	var cu, cv, Y, Z, a0, a1, a2, a3, d, f, a4, a5, a6, cw, g, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, aa, p, bl int32
	var bm, bn, bo int32
	var k, cx, cy, cz, cA, cB, cC int64
	_, _ = bP, bZ
	ab = 0
	bp = m.G0
	b = bp - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	h = m.G1
	cx = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cC
	if l3 == ab {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 69248
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 102944
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, n+102398, b)
	a = m.M
b:
	F = 0
r:
	o = *(*int32)(unsafe.Add(a, uint32(b+64+F)))
	if o == 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
c:
	aP = F + 4
	if aP != 44 {
		F = aP
		goto r
	}
	aQ = m.G1
	Fn2729(m, aQ+69222, 3670, aQ+2572)
	a = m.M
	bo = 0
s:
	m.G0 = b + 176
	return bo
d:
	aW = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cp = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[22])))
	X = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[23])))
	cq = *(*int32)(unsafe.Add(a, uint32(X)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, cp, X, cq)
	a = m.M
	if j == 0 {
		goto t
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		e = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aX + 1
	e = j
j:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cv = m.G28
	if cu == cv {
		goto u
	}
	d = 0
	f = e
	a4 = b + 112 | 4
	a5 = -2147483648
v:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = co
	a6 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cw
	g = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[46])))
	if g == 0 {
		goto w
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a7 + 1
x:
	a8 = m.Env.PyObject_Vectorcall(m, f, a4, a5, g)
	a = m.M
	if d == 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if a8 == 0 {
		goto a
	}
	bk = a8
y:
	aa = 0
z:
	p = *(*int32)(unsafe.Add(a, uint32(b+64+aa)))
	if p == 0 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	bn = aa + 4
	if bn != 44 {
		aa = bn
		goto z
	}
	bo = bk
	goto s
m:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b2
	if 1073741823 < G {
		goto A
	}
	b3 = m.G5
	aR = G + 1
	*(*int32)(unsafe.Add(a, uint32(b3))) = aR
	H = aR
B:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	if 1073741823 < H {
		goto C
	}
	b7 = m.G5
	aS = H + 1
	*(*int32)(unsafe.Add(a, uint32(b7))) = aS
	I = aS
D:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ca
	if 1073741823 < I {
		goto E
	}
	cb = m.G5
	aT = I + 1
	*(*int32)(unsafe.Add(a, uint32(cb))) = aT
	J = aT
F:
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ce
	if 1073741823 < J {
		goto G
	}
	cf = m.G5
	aU = J + 1
	*(*int32)(unsafe.Add(a, uint32(cf))) = aU
	K = aU
H:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ci
	if 1073741823 < K {
		goto I
	}
	cj = m.G5
	aV = K + 1
	*(*int32)(unsafe.Add(a, uint32(cj))) = aV
	L = aV
J:
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cm
	if 1073741823 < L {
		goto K
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = L + 1
K:
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	N = c
	O = c
	P = c
	Q = c
	R = c
	S = c
	T = c
	U = c
	V = c
	W = c
	goto d
n:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	G = b1
	goto m
h:
	if l2 != 1 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aH {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aH + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	bQ = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if i < 1073741824 {
		goto M
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
N:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	bS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	E = bS
O:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	if 1073741823 < E {
		goto n
	}
	bW = m.G5
	aM = E + 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = aM
	G = aM
	goto m
i:
	s = 0
	bq = m.G1
	br = Fn2834(m, l3, l1+l2<<2, b+112, s, b+64, l2, q, bq+69248, s)
	a = m.M
	if br < s {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad != 0 {
		t = ad
		goto P
	}
	bs = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ae {
		goto Q
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ae + 1
Q:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	t = af
P:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag != 0 {
		u = ag
		goto R
	}
	bu = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ah {
		goto S
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = ah + 1
S:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	u = ai
R:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj != 0 {
		v = aj
		goto T
	}
	bw = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ak {
		goto U
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = ak + 1
U:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	v = al
T:
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if am != 0 {
		w = am
		goto V
	}
	by = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < an {
		goto W
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = an + 1
W:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	w = ao
V:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap != 0 {
		x = ap
		goto X
	}
	bA = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < aq {
		goto Y
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = aq + 1
Y:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	x = ar
X:
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if as != 0 {
		y = as
		goto Z
	}
	bC = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < at {
		goto aa
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = at + 1
aa:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	y = au
Z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if av != 0 {
		z = av
		goto ab
	}
	bE = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aw {
		goto ac
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = aw + 1
ac:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	z = ax
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ay != 0 {
		A = ay
		goto ad
	}
	bG = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < az {
		goto ae
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = az + 1
ae:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	A = aA
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aB != 0 {
		B = aB
		goto af
	}
	bI = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < aC {
		goto ag
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aC + 1
ag:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	B = aD
af:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE != 0 {
		C = aE
		goto ah
	}
	bK = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aF {
		goto ai
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = aF + 1
ai:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	C = aG
ah:
	if l2 != 0 {
		N = t
		O = C
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = z
		V = A
		W = B
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bM != 0 {
		N = t
		O = C
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = z
		V = A
		W = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 69248
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, l+102398, b+32)
	a = m.M
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	goto i
ak:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = i + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	if i < 1073741822 {
		goto al
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bT
	goto n
M:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	if i != 1073741823 {
		goto ak
	}
	goto N
al:
	bU = m.G5
	aL = i + 3
	*(*int32)(unsafe.Add(a, uint32(bU))) = aL
	E = aL
	goto O
A:
	b4 = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	H = b5
	goto B
C:
	b8 = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	I = b9
	goto D
E:
	cc = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	J = cd
	goto F
G:
	cg = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	K = ch
	goto H
I:
	ck = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	L = cl
	goto J
a:
	bj = m.G1
	Fn2729(m, bj+69222, 3711, bj+2572)
	a = m.M
	bk = 0
	goto y
t:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto am
	}
	cr = m.G17
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aY, cs)
	a = m.M
	if ct == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aZ = Fn2745(m, X)
	a = m.M
	if aZ == 0 {
		goto a
	}
	e = aZ
	goto j
u:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a0 + 1
an:
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a1 + 1
ao:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto o
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	d = Z
	f = Y
	a4 = b + 112
	a5 = 1
	goto v
w:
	if d == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
}
func Fn2937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bo, b, h, I, J, ac, K, ad, L, bp, bq, ae, br, af, bs int32
	var ag, l, ah, bt, ai, bu, aj, n, ak, bv, al, bw, am, o, an, bx int32
	var ao, by, ap, p, aq, bz, ar, bA, as, q, at, bB, au, bC, av, r int32
	var aw, bD, ax, bE, ay, s, az, bF, aA, bG, aB, t, aC, bH, aD, bI int32
	var aE, u, bJ, N, bK, O, aF, P, aG, bL, i, bM, aH, aI, bN, aJ int32
	var bO, bP, aK, Q, bQ, bR, aL, v, bS, bT, bU, bV, bW, R, bX, bY int32
	var aM, bZ, b0, S, b1, b2, aN, b3, b4, T, b5, b6, aO, b7, b8, U int32
	var b9, ca, aP, cb, cc, V, cd, ce, c, w, x, y, z, A, B, C int32
	var D, E, aQ, cf, cg, ch, W, ci, j, aR, aS, cj, ck, cl, aT, e int32
	var cm, cn, X, Y, aU, aV, aW, aX, f, d, aY, aZ, a0, co, g, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, Z, F, bf int32
	var bg, bh, bi, G, cp, cq, cr, aa, H, bj, bk, bl, bm, bn int32
	var k, cs, ct, cu, cv, cw, cx int64
	_, _ = bU, cr
	ab = 0
	bo = m.G0
	b = bo - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	h = m.G1
	cs = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cx
	if l3 == ab {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto c
	}
	if I == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 64713
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21592
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, v+102398, b)
	a = m.M
c:
	aa = 0
t:
	H = *(*int32)(unsafe.Add(a, uint32(b+64+aa)))
	if H == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
d:
	bl = aa + 4
	if bl != 44 {
		aa = bl
		goto t
	}
	bm = m.G1
	Fn2729(m, bm+64687, 3845, bm+2572)
	a = m.M
	bn = 0
u:
	m.G0 = b + 176
	return bn
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 64713
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 21592
	cp = m.G15
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, G+102398, b+32)
	a = m.M
	goto c
b:
	aQ = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ch = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[22])))
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[23])))
	ci = *(*int32)(unsafe.Add(a, uint32(W)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ch, W, ci)
	a = m.M
	if j == 0 {
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		e = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aR + 1
	e = j
l:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cn = m.G28
	if cm == cn {
		goto w
	}
	f = e
	d = 0
	aY = b + 112 | 4
	aZ = -2147483648
x:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cg
	a0 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	g = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[54])))
	if g == 0 {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + 1
z:
	a2 = m.Env.PyObject_Vectorcall(m, f, aY, aZ, g)
	a = m.M
	if d == 0 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto e
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		goto n
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	if a8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if a2 == 0 {
		goto a
	}
	be = a2
A:
	Z = 0
B:
	F = *(*int32)(unsafe.Add(a, uint32(b+64+Z)))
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
	bh = Z + 4
	if bh != 44 {
		Z = bh
		goto B
	}
	bn = be
	goto u
o:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bX
	if 1073741823 < R {
		goto C
	}
	bY = m.G5
	aM = R + 1
	*(*int32)(unsafe.Add(a, uint32(bY))) = aM
	S = aM
D:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b1
	if 1073741823 < S {
		goto E
	}
	b2 = m.G5
	aN = S + 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = aN
	T = aN
F:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b5
	if 1073741823 < T {
		goto G
	}
	b6 = m.G5
	aO = T + 1
	*(*int32)(unsafe.Add(a, uint32(b6))) = aO
	U = aO
H:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b9
	if 1073741823 < U {
		goto I
	}
	ca = m.G5
	aP = U + 1
	*(*int32)(unsafe.Add(a, uint32(ca))) = aP
	V = aP
J:
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cd
	if 1073741823 < V {
		goto K
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = V + 1
K:
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	w = c
	x = c
	y = c
	z = c
	A = c
	B = c
	C = c
	D = c
	E = c
	goto b
p:
	bV = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	R = bW
	goto o
h:
	if l2 != 2 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aF {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aF + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aG {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	bL = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(bL)))
	if i < 1073741824 {
		goto N
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bM
O:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	bN = *(*int32)(unsafe.Add(a, uint32(aI)))
	Q = bN
P:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bQ
	if 1073741823 < Q {
		goto p
	}
	bR = m.G5
	aL = Q + 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = aL
	R = aL
	goto o
i:
	L = 0
	bp = m.G1
	bq = Fn2834(m, l3, l1+l2<<2, b+112, L, b+64, l2, I, bp+64713, L)
	a = m.M
	if bq < L {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae != 0 {
		l = ae
		goto Q
	}
	br = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < af {
		goto R
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = af + 1
R:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	l = ag
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah != 0 {
		n = ah
		goto S
	}
	bt = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ai {
		goto T
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = ai + 1
T:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	n = aj
S:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak != 0 {
		o = ak
		goto U
	}
	bv = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < al {
		goto V
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = al + 1
V:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	o = am
U:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an != 0 {
		p = an
		goto W
	}
	bx = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ao {
		goto X
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ao + 1
X:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	p = ap
W:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq != 0 {
		q = aq
		goto Y
	}
	bz = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ar {
		goto Z
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = ar + 1
Z:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	q = as
Y:
	at = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if at != 0 {
		r = at
		goto aa
	}
	bB = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < au {
		goto ab
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = au + 1
ab:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = av
	r = av
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aw != 0 {
		s = aw
		goto ac
	}
	bD = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ax {
		goto ad
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = ax + 1
ad:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	s = ay
ac:
	az = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if az != 0 {
		t = az
		goto ae
	}
	bF = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < aA {
		goto af
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = aA + 1
af:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	t = aB
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aC != 0 {
		u = aC
		goto ag
	}
	bH = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < aD {
		goto ah
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = aD + 1
ah:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	u = aE
ag:
	if 1 < uint32(l2) {
		w = l
		x = u
		y = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bJ == 0 {
		bi = l2
		goto k
	}
	N = l2 + 1
	if N == 2 {
		w = l
		x = u
		y = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+64+N<<2)))
	if bK == 0 {
		bi = N
		goto k
	}
	w = l
	x = u
	y = n
	z = o
	A = p
	B = q
	C = r
	D = s
	E = t
	goto b
j:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	goto i
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	goto j
ak:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	if i < 1073741822 {
		goto al
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	goto p
N:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	if i != 1073741823 {
		goto ak
	}
	goto O
al:
	bP = m.G5
	aK = i + 3
	*(*int32)(unsafe.Add(a, uint32(bP))) = aK
	Q = aK
	goto P
C:
	bZ = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	S = b0
	goto D
E:
	b3 = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	T = b4
	goto F
G:
	b7 = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	U = b8
	goto H
I:
	cb = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	V = cc
	goto J
a:
	bd = m.G1
	Fn2729(m, bd+64687, 3886, bd+2572)
	a = m.M
	be = 0
	goto A
v:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto am
	}
	cj = m.G17
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aS, ck)
	a = m.M
	if cl == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aT = Fn2745(m, W)
	a = m.M
	if aT == 0 {
		goto a
	}
	e = aT
	goto l
w:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU + 1
an:
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aV {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aV + 1
ao:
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
	f = X
	d = Y
	aY = b + 112
	aZ = 1
	goto x
y:
	if d == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
}
func Fn2945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bt, b, l, D, E, ac, F, bu, bv, ad, bw, ae, bx, af, G int32
	var ag, by, ah, bz, ai, H, aj, bA, ak, bB, al, I, am, bC, an, bD int32
	var ao, J, ap, bE, aq, bF, ar, K, as, bG, at, bH, au, L, bI, n int32
	var bJ, bK, bL, o, av, aw, N, ax, bM, h, bN, ay, az, bO, aA, bP int32
	var bQ, aB, O, bR, bS, aC, p, bT, bU, bV, q, aD, aE, r, aF, aG int32
	var s, aH, aI, t, aJ, aK, u, aL, aM, v, aN, aO, aP, bW, bX, P int32
	var bY, bZ, aQ, b0, b1, Q, b2, b3, f, R, S, T, U, V, W, aR int32
	var b4, b5, X, b6, i, aS, aT, b7, b8, b9, aU, d, ca, cb, Y, Z int32
	var aV, aW, aX, aY, c, e, aZ, a0, a1, cc, g, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, j, w, bf, bg, x, bh, bi, y int32
	var bj, bk, z, bl, bm, A, bn, bo, B, bp, bq, C, br, bs, k int32
	var aa, cd, ce, cf, cg int64
	_, _ = bL, bV
	ab = 0
	bt = m.G0
	b = bt - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	l = m.G1
	cd = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cg
	if l3 == ab {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 71516
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 102944
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, p+102398, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	aP = m.G1
	Fn2729(m, aP+71490, 4320, aP+2572)
	a = m.M
	k = 0
c:
	m.G0 = b + 144
	return k
k:
	aR = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b5 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[22])))
	X = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[23])))
	b6 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, b5, X, b6)
	a = m.M
	if i == 0 {
		goto D
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		d = i
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aS + 1
	d = i
v:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = m.G28
	if ca == cb {
		goto E
	}
	c = 0
	e = d
	aZ = b + 96 | 4
	a0 = -2147483648
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	a1 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	g = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[60])))
	if g == 0 {
		goto G
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a2 + 1
H:
	a3 = m.Env.PyObject_Vectorcall(m, e, aZ, a0, g)
	a = m.M
	if c == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto w
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto x
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if a3 == 0 {
		goto a
	}
	j = a3
I:
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if w == 0 {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		goto r
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		k = j
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < br {
		k = j
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	k = j
	goto c
y:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	if 1073741823 < P {
		goto J
	}
	bZ = m.G5
	aQ = P + 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aQ
	Q = aQ
K:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	if 1073741823 < Q {
		goto L
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = Q + 1
L:
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	R = f
	S = f
	T = f
	U = f
	V = f
	W = f
	goto k
z:
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	P = bX
	goto y
t:
	if l2 != 1 {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bM = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(bM)))
	if h < 1073741824 {
		goto N
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
O:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	bO = *(*int32)(unsafe.Add(a, uint32(az)))
	O = bO
P:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bR
	if 1073741823 < O {
		goto z
	}
	bS = m.G5
	aC = O + 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = aC
	P = aC
	goto y
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if o == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
u:
	F = 0
	bu = m.G1
	bv = Fn2834(m, l3, l1+l2<<2, b+96, F, b+64, l2, D, bu+71516, F)
	a = m.M
	if bv < F {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad != 0 {
		G = ad
		goto Q
	}
	bw = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ae {
		goto R
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = ae + 1
R:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	G = af
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag != 0 {
		H = ag
		goto S
	}
	by = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ah {
		goto T
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ah + 1
T:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	H = ai
S:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj != 0 {
		I = aj
		goto U
	}
	bA = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ak {
		goto V
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ak + 1
V:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	I = al
U:
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if am != 0 {
		J = am
		goto W
	}
	bC = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < an {
		goto X
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = an + 1
X:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	J = ao
W:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap != 0 {
		K = ap
		goto Y
	}
	bE = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aq {
		goto Z
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq + 1
Z:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	K = ar
Y:
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if as != 0 {
		L = as
		goto aa
	}
	bG = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < at {
		goto ab
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = at + 1
ab:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	L = au
aa:
	if l2 != 0 {
		R = G
		S = L
		T = H
		U = I
		V = J
		W = K
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bI != 0 {
		R = G
		S = L
		T = H
		U = I
		V = J
		W = K
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 71516
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 102944
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, n+102398, b+32)
	a = m.M
	goto d
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	goto u
ad:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = h + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	if h < 1073741822 {
		goto ae
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bP
	goto z
N:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	if h != 1073741823 {
		goto ad
	}
	goto O
ae:
	bQ = m.G5
	aB = h + 3
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aB
	O = aB
	goto P
J:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	Q = b1
	goto K
a:
	be = m.G1
	Fn2729(m, be+71490, 4359, be+2572)
	a = m.M
	j = 0
	goto I
D:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto af
	}
	b7 = m.G17
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aT, b8)
	a = m.M
	if b9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aU = Fn2745(m, X)
	a = m.M
	if aU == 0 {
		goto a
	}
	d = aU
	goto v
E:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aV {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aV + 1
ag:
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aW {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW + 1
ah:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	c = Z
	e = Y
	aZ = b + 96
	a0 = 1
	goto F
G:
	if c == 0 {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto s
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bs, b, l, O, P, ac, Q, ad, R, bt, bu, ae, bv, af, bw int32
	var ag, n, ah, bx, ai, by, aj, o, ak, bz, al, bA, am, p, an, bB int32
	var ao, bC, ap, q, aq, bD, ar, bE, as, r, bF, S, bG, T, at, U int32
	var au, bH, g, bI, av, aw, bJ, ax, bK, bL, ay, V, bM, bN, az, s int32
	var bO, bP, bQ, bR, bS, W, bT, bU, h, t, u, v, w, x, aA, bV int32
	var bW, bX, X, bY, i, aB, aC, bZ, b0, b1, aD, d, b2, b3, Y, Z int32
	var aE, aF, aG, aH, c, e, aI, aJ, aK, b4, f, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, j, y, aY, aZ, z, a0, a1, A int32
	var a2, a3, B, a4, a5, C, a6, a7, D, a8, a9, E, ba, bb, bc, F int32
	var b5, b6, b7, G, bd, be, H, bf, bg, I, bh, bi, J, bj, bk, K int32
	var bl, bm, L, bn, bo, N, bp, bq, br, k int32
	var aa, b8, b9, ca, cb int64
	_, _ = bQ, b7
	ab = 0
	bs = m.G0
	b = bs - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	l = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	if l3 == ab {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto e
	}
	if O == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 70456
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21592
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, s+102398, b)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	br = m.G1
	Fn2729(m, br+70430, 4382, br+2572)
	a = m.M
	k = 0
c:
	m.G0 = b + 144
	return k
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 70456
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 21592
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, F+102398, b+32)
	a = m.M
	goto e
d:
	aA = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bX = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[22])))
	X = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[23])))
	bY = *(*int32)(unsafe.Add(a, uint32(X)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bX, X, bY)
	a = m.M
	if i == 0 {
		goto F
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		d = i
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aB + 1
	d = i
x:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = m.G28
	if b2 == b3 {
		goto G
	}
	c = 0
	e = d
	aI = b + 96 | 4
	aJ = -2147483648
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	aK = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b4
	f = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[66])))
	if f == 0 {
		goto I
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + 1
J:
	aM = m.Env.PyObject_Vectorcall(m, e, aI, aJ, f)
	a = m.M
	if c == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if aM == 0 {
		goto a
	}
	j = aM
K:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto m
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto n
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto o
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto q
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a8 {
		goto r
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a9
	if a9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		k = j
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		k = j
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	k = j
	goto c
A:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bT
	if 1073741823 < W {
		goto L
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = W + 1
L:
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	t = h
	u = h
	v = h
	w = h
	x = h
	goto d
B:
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	W = bS
	goto A
t:
	if l2 != 2 {
		goto E
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < at {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = at + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < au {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = au + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	bH = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(bH)))
	if g < 1073741824 {
		goto O
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
P:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	bJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	V = bJ
Q:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	if 1073741823 < V {
		goto B
	}
	bN = m.G5
	az = V + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = az
	W = az
	goto A
u:
	R = 0
	bt = m.G1
	bu = Fn2834(m, l3, l1+l2<<2, b+96, R, b+64, l2, O, bt+70456, R)
	a = m.M
	if bu < R {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae != 0 {
		n = ae
		goto R
	}
	bv = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < af {
		goto S
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = af + 1
S:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	n = ag
R:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah != 0 {
		o = ah
		goto T
	}
	bx = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ai {
		goto U
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ai + 1
U:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	o = aj
T:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak != 0 {
		p = ak
		goto V
	}
	bz = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < al {
		goto W
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = al + 1
W:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	p = am
V:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an != 0 {
		q = an
		goto X
	}
	bB = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ao {
		goto Y
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ao + 1
Y:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	q = ap
X:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq != 0 {
		r = aq
		goto Z
	}
	bD = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ar {
		goto aa
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = ar + 1
aa:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	r = as
Z:
	if 1 < uint32(l2) {
		t = n
		u = r
		v = o
		w = p
		x = q
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bF == 0 {
		bc = l2
		goto w
	}
	S = l2 + 1
	if S == 2 {
		t = n
		u = r
		v = o
		w = p
		x = q
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+64+S<<2)))
	if bG == 0 {
		bc = S
		goto w
	}
	t = n
	u = r
	v = o
	w = p
	x = q
	goto d
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ad {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	goto u
D:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ac {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ac + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	goto v
ad:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	if g < 1073741822 {
		goto ae
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	goto B
O:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	if g != 1073741823 {
		goto ad
	}
	goto P
ae:
	bL = m.G5
	ay = g + 3
	*(*int32)(unsafe.Add(a, uint32(bL))) = ay
	V = ay
	goto Q
a:
	aX = m.G1
	Fn2729(m, aX+70430, 4424, aX+2572)
	a = m.M
	j = 0
	goto K
F:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto af
	}
	bZ = m.G17
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aC, b0)
	a = m.M
	if b1 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aD = Fn2745(m, X)
	a = m.M
	if aD == 0 {
		goto a
	}
	d = aD
	goto x
G:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto C
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	c = Z
	e = Y
	aI = b + 96
	aJ = 1
	goto H
I:
	if c == 0 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto s
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bs, b, l, O, P, ac, Q, ad, R, bt, bu, ae, bv, af, bw int32
	var ag, n, ah, bx, ai, by, aj, o, ak, bz, al, bA, am, p, an, bB int32
	var ao, bC, ap, q, aq, bD, ar, bE, as, r, bF, S, bG, T, at, U int32
	var au, bH, g, bI, av, aw, bJ, ax, bK, bL, ay, V, bM, bN, az, s int32
	var bO, bP, bQ, bR, bS, W, bT, bU, h, t, u, v, w, x, aA, bV int32
	var bW, bX, X, bY, i, aB, aC, bZ, b0, b1, aD, d, b2, b3, Y, Z int32
	var aE, aF, aG, aH, c, e, aI, aJ, aK, b4, f, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, j, y, aY, aZ, z, a0, a1, A int32
	var a2, a3, B, a4, a5, C, a6, a7, D, a8, a9, E, ba, bb, bc, F int32
	var b5, b6, b7, G, bd, be, H, bf, bg, I, bh, bi, J, bj, bk, K int32
	var bl, bm, L, bn, bo, N, bp, bq, br, k int32
	var aa, b8, b9, ca, cb int64
	_, _ = bQ, b7
	ab = 0
	bs = m.G0
	b = bs - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	l = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	if l3 == ab {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto e
	}
	if O == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 69427
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21592
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, s+102398, b)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	br = m.G1
	Fn2729(m, br+69401, 4447, br+2572)
	a = m.M
	k = 0
c:
	m.G0 = b + 144
	return k
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 69427
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 21592
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, F+102398, b+32)
	a = m.M
	goto e
d:
	aA = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bX = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[22])))
	X = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[23])))
	bY = *(*int32)(unsafe.Add(a, uint32(X)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bX, X, bY)
	a = m.M
	if i == 0 {
		goto F
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		d = i
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aB + 1
	d = i
x:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = m.G28
	if b2 == b3 {
		goto G
	}
	c = 0
	e = d
	aI = b + 96 | 4
	aJ = -2147483648
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	aK = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b4
	f = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[72])))
	if f == 0 {
		goto I
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + 1
J:
	aM = m.Env.PyObject_Vectorcall(m, e, aI, aJ, f)
	a = m.M
	if c == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if aM == 0 {
		goto a
	}
	j = aM
K:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto m
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto n
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto o
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto q
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a8 {
		goto r
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a9
	if a9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		k = j
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		k = j
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	k = j
	goto c
A:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bT
	if 1073741823 < W {
		goto L
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = W + 1
L:
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	t = h
	u = h
	v = h
	w = h
	x = h
	goto d
B:
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	W = bS
	goto A
t:
	if l2 != 2 {
		goto E
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < at {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = at + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < au {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = au + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	bH = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(bH)))
	if g < 1073741824 {
		goto O
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
P:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	bJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	V = bJ
Q:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	if 1073741823 < V {
		goto B
	}
	bN = m.G5
	az = V + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = az
	W = az
	goto A
u:
	R = 0
	bt = m.G1
	bu = Fn2834(m, l3, l1+l2<<2, b+96, R, b+64, l2, O, bt+69427, R)
	a = m.M
	if bu < R {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae != 0 {
		n = ae
		goto R
	}
	bv = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < af {
		goto S
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = af + 1
S:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	n = ag
R:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah != 0 {
		o = ah
		goto T
	}
	bx = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ai {
		goto U
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ai + 1
U:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	o = aj
T:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak != 0 {
		p = ak
		goto V
	}
	bz = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < al {
		goto W
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = al + 1
W:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	p = am
V:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an != 0 {
		q = an
		goto X
	}
	bB = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ao {
		goto Y
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ao + 1
Y:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	q = ap
X:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq != 0 {
		r = aq
		goto Z
	}
	bD = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ar {
		goto aa
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = ar + 1
aa:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	r = as
Z:
	if 1 < uint32(l2) {
		t = n
		u = r
		v = o
		w = p
		x = q
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bF == 0 {
		bc = l2
		goto w
	}
	S = l2 + 1
	if S == 2 {
		t = n
		u = r
		v = o
		w = p
		x = q
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+64+S<<2)))
	if bG == 0 {
		bc = S
		goto w
	}
	t = n
	u = r
	v = o
	w = p
	x = q
	goto d
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ad {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	goto u
D:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ac {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ac + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	goto v
ad:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	if g < 1073741822 {
		goto ae
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	goto B
O:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	if g != 1073741823 {
		goto ad
	}
	goto P
ae:
	bL = m.G5
	ay = g + 3
	*(*int32)(unsafe.Add(a, uint32(bL))) = ay
	V = ay
	goto Q
a:
	aX = m.G1
	Fn2729(m, aX+69401, 4481, aX+2572)
	a = m.M
	j = 0
	goto K
F:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto af
	}
	bZ = m.G17
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aC, b0)
	a = m.M
	if b1 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aD = Fn2745(m, X)
	a = m.M
	if aD == 0 {
		goto a
	}
	d = aD
	goto x
G:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto C
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	c = Z
	e = Y
	aI = b + 96
	aJ = 1
	goto H
I:
	if c == 0 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto s
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn3424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bi, b, bj, d, bk, bl, L, N, bm, bn, bo, bp, bq, br, O, D int32
	var P, bs, bt, bu, bv, bw, bx, Q, i, R, by, bz, bA, S, T, bB int32
	var bC, u, U, V, W, X, bD, l, Y, bE, bF, bG, bH, bI, bJ, bK int32
	var Z, n, aa, bL, bM, bN, bO, bP, bQ, bR, ab, ac, bS, bT, f, ad int32
	var bU, bV, bW, ae, af, bX, bY, o, ag, ah, ai, aj, ak, bZ, b0, al int32
	var v, am, b1, b2, b3, an, b4, e, b5, b6, b7, E, F, ao, ap, aq int32
	var ar, s, p, as, at, b8, au, w, av, aw, ax, ay, az, aA, aB, b9 int32
	var ca, cb, aC, aD, cc, cd, g, aE, ce, cf, cg, aF, aG, ch, ci, q int32
	var aH, aI, aJ, aK, aL, cj, ck, aM, x, aN, cl, cm, cn, aO, co, h int32
	var cp, aP, cq, cr, cs, ct, cu, G, H, aQ, aR, aS, aT, t, r, aU int32
	var aV, cv, aW, y, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var z, I, J, a9, ba, bb, bc, A, B, C, bd, be, j, k, bf, bg int32
	var c, bh, K int32
	_, _, _, _, _, _, _, _, _, _, _ = bo, bu, bA, bG, bN, bW, b3, cb, cg, cn, cs
	bi = m.G0
	b = bi - 176
	m.G0 = b
	bj = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[73])))
	if bk != 0 {
		goto B
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+72))
	i = bl
C:
	if i != 0 {
		goto D
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 31314
	by = m.G18
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, R+55644, b)
	a = m.M
	c = 2012
a:
	bh = m.G1
	Fn3161(m, bh+63893, c, bh+811)
	a = m.M
	K = 0
f:
	m.G0 = b + 176
	return K
B:
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = N + 44537
		bm = m.G18
		bn = *(*int32)(unsafe.Add(a, uint32(bm)))
		bo = m.Env.PyErr_Format(m, bn, N+55644, b+144)
		a = m.M
		c = 2010
		goto a
	}
	bp = m.G5
	if L == bp {
		bq = m.G44
		br = *(*int32)(unsafe.Add(a, uint32(bq)))
		O = 0
		Fn3198(m, br, O, O)
		a = m.M
		c = 2010
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if D == 0 {
		P = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = P + 31314
		bs = m.G18
		bt = *(*int32)(unsafe.Add(a, uint32(bs)))
		bu = m.Env.PyErr_Format(m, bt, P+55644, b+160)
		a = m.M
		c = 2011
		goto a
	}
	bv = m.G5
	if D != bv {
		i = D
		goto C
	}
	bw = m.G44
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	Q = 0
	Fn3198(m, bx, Q, Q)
	a = m.M
	c = 2011
	goto a
D:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
E:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = T
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i
	u = m.Env.PyObject_VectorcallMethod(m, bC, b+168, int32(-2147483647), T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if u == 0 {
		c = 2012
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if bD == 0 {
		goto F
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if l != 0 {
		goto G
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y + 58604
	bE = m.G18
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, Y+55644, b+80)
	a = m.M
	c = 2014
	goto a
c:
	if j == 0 {
		c = k
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		c = k
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	if bg != 0 {
		c = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = k
	goto a
i:
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		j = A
		k = B
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = be
	if be != 0 {
		j = A
		k = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	j = A
	k = B
	goto c
j:
	A = 0
	B = bb
	C = bc
	goto i
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if J == 0 {
		c = I
		goto a
	}
	bb = I
	bc = J
	goto j
m:
	z = a7
	I = a8
	J = 0
	goto k
b:
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		K = a4
		goto f
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	K = a6
	goto f
n:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	goto b
o:
	if aD == 0 {
		goto b
	}
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[73])))
	if cd == 0 {
		goto p
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g != 0 {
		goto H
	}
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aE + 44537
	ce = m.G18
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, aE+55644, b+128)
	a = m.M
	c = 2015
	goto a
F:
	n = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if n != 0 {
		goto I
	}
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa + 64846
	bL = m.G18
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, aa+55644, b+16)
	a = m.M
	c = 2018
	goto a
G:
	bH = m.G23
	if l == bH {
		goto q
	}
	bI = m.G24
	if l == bI {
		goto q
	}
	bJ = m.G5
	if l != bJ {
		goto J
	}
q:
	bK = m.G23
	aD = base.B2i32(l == bK)
	goto o
J:
	Z = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= Z {
		aD = Z
		goto o
	}
	c = 2014
	goto a
I:
	bO = m.G23
	if n == bO {
		goto r
	}
	bP = m.G24
	if n == bP {
		goto r
	}
	bQ = m.G5
	if n != bQ {
		goto K
	}
r:
	bR = m.G23
	ac = base.B2i32(n == bR)
L:
	if ac == 0 {
		goto b
	}
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[73])))
	if bT == 0 {
		goto s
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f != 0 {
		goto M
	}
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad + 44537
	bU = m.G18
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, ad+55644, b+64)
	a = m.M
	c = 2019
	goto a
K:
	ab = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= ab {
		ac = ab
		goto L
	}
	c = 2018
	goto a
s:
	v = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if v != 0 {
		goto N
	}
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 64846
	b1 = m.G18
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, am+55644, b+32)
	a = m.M
	c = 2020
	goto a
M:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
O:
	af = 2019
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[75])))
	o = Fn3143(m, bY)
	a = m.M
	if o == 0 {
		bb = af
		bc = f
		goto j
	}
	ag = m.Env.PyObject_IsInstance(m, f, o)
	a = m.M
	if ag == -1 {
		A = o
		B = af
		C = f
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if ag != 0 {
		goto s
	}
	bZ = m.G44
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	al = 0
	Fn3198(m, b0, al, al)
	a = m.M
	c = 2019
	goto a
N:
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		e = v
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = an + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	e = b4
P:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b5 == 0 {
		goto Q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = m.G28
	if b6 == b7 {
		goto R
	}
	s = e
	p = 0
	as = b + 172
	at = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = p
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b8
	au = 0
	w = Fn3151(m, s, as, at, au)
	a = m.M
	if p == au {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if w != 0 {
		goto T
	}
	c = 2020
	goto a
Q:
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB + 44537
	b9 = m.G18
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, aB+55644, b+48)
	a = m.M
	aC = 2020
	if e == 0 {
		c = aC
		goto a
	}
	a7 = e
	a8 = aC
	goto m
R:
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ao {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ao + 1
U:
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ap + 1
V:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	s = E
	p = F
	as = b + 168
	at = 2
	goto S
T:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto b
	}
	a3 = w
	goto n
p:
	x = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if x != 0 {
		goto W
	}
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN + 58604
	cl = m.G18
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, aN+55644, b+96)
	a = m.M
	c = 2016
	goto a
H:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aF + 1
X:
	aG = 2015
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[76])))
	q = Fn3143(m, ci)
	a = m.M
	if q == 0 {
		a7 = g
		a8 = aG
		goto m
	}
	aH = m.Env.PyObject_IsInstance(m, g, q)
	a = m.M
	if aH == -1 {
		z = g
		I = aG
		J = q
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if aH != 0 {
		goto p
	}
	cj = m.G44
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aM = 0
	Fn3198(m, ck, aM, aM)
	a = m.M
	c = 2015
	goto a
W:
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		h = x
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aO + 1
	co = *(*int32)(unsafe.Add(a, uint32(d)+64))
	h = co
Y:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cp == 0 {
		aP = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP + 44537
		cq = m.G18
		cr = *(*int32)(unsafe.Add(a, uint32(cq)))
		cs = m.Env.PyErr_Format(m, cr, aP+55644, b+112)
		a = m.M
		j = h
		k = 2016
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cu = m.G28
	if ct == cu {
		goto Z
	}
	t = h
	r = 0
	aU = b + 172
	aV = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cv
	aW = 0
	y = Fn3151(m, t, aU, aV, aW)
	a = m.M
	if r == aW {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	if y != 0 {
		goto ab
	}
	c = 2016
	goto a
Z:
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aQ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aQ + 1
ac:
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aR + 1
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	t = G
	r = H
	aU = b + 168
	aV = 2
	goto aa
ab:
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a2
	if a2 != 0 {
		goto b
	}
	a3 = y
	goto n
}
func Fn3894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bh, b, aa, w, ab, I, ac, J, ad, K, ae, bi, af, bj, L int32
	var ag, N, ah, O, ai, x, bk, bl, bm, bn, aj, bo, ak, al, P, Q int32
	var bp, R, S, j, k, bq, br, bs, bt, am, l, an, bu, bv, ao, bw int32
	var bx, c, ap, aq, ar, as, by, bz, bA, bB, T, bC, bD, bE, bF, f int32
	var at, au, av, bG, U, bH, r, aw, ax, bI, bJ, bK, ay, d, bL, bM int32
	var V, W, az, aA, aB, aC, s, aD, n, aE, o, aF, aG, aH, aI, e int32
	var aJ, aK, bN, bO, p, bP, q, aL, aM, aN, aO, y, aP, aQ, z, aR int32
	var aS, aT, aU, aV, aW, A, X, aX, aY, aZ, a0, Y, h, i, a1, a2 int32
	var g, B, a3, a4, C, a5, a6, D, a7, a8, t, E, bQ, bR, bS, F int32
	var a9, ba, G, bb, bc, H, bd, be, bf, u int32
	var bT, bU int64
	var bV, bg, v float64
	_, _ = bm, bS
	Z = 0
	bh = m.G0
	b = bh - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aa = m.G1
	bT = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	if l3 == Z {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto p
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 50497
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21592
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, x+102398, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if G == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bb {
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bc
	if bc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	bf = m.G1
	Fn3701(m, bf+50483, 775, bf+2189)
	a = m.M
	u = 0
d:
	m.G0 = b + 96
	return u
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F == 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 50497
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 21592
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, E+102398, b+32)
	a = m.M
	goto b
K:
	t = k + 2
	goto a
L:
	t = k + 3
	goto a
M:
	t = l2 + Q
	goto a
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
N:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	c = m.Env.PyObject_VectorcallMethod(m, bx, b+64, int32(-2147483647), ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if c != 0 {
		goto O
	}
	ar = m.G1
	Fn3701(m, ar+50483, 783, ar+2189)
	a = m.M
	g = 0
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		u = g
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		u = g
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		u = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = g
	goto d
t:
	ak = 3
	al = l2 & ak
	if al == ak {
		S = l2
		goto P
	}
	P = b + 80 + l2<<2
	Q = 0
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(P)))
	if bp == 0 {
		goto M
	}
	R = Q + 1
	if al^R != 3 {
		P = P + 4
		Q = R
		goto Q
	}
	S = l2 + R
P:
	if uint32(l2) < 3 {
		goto e
	}
	j = b + 80 + S<<2
	k = S
R:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if bq == 0 {
		t = k
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if br != 0 {
		goto S
	}
	t = k + 1
	goto a
H:
	bn = m.G1
	aj = 0
	bo = Fn3786(m, l3, ab, b+64, b+80, l2, w, bn+50497, aj)
	a = m.M
	if bo < aj {
		goto b
	}
	goto t
p:
	if l2 != 3 {
		goto J
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto e
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	bi = m.G1
	af = 0
	bj = Fn3786(m, l3, ab, b+64, b+80, l2, w, bi+50497, af)
	a = m.M
	if bj < af {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto t
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	goto q
I:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	goto r
S:
	bs = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bs == 0 {
		goto K
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bt == 0 {
		goto L
	}
	am = k + 4
	if am != 3 {
		j = j + 16
		k = am
		goto R
	}
	goto e
O:
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G22
	bz = m.G1
	if as != by {
		goto Z
	}
	bV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	v = bV
g:
	bF = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), v))
	a = m.M
	f = bF
aa:
	if f == 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	av = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[80])))
	U = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[81])))
	bH = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bG, U, bH)
	a = m.M
	if r == 0 {
		goto ab
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		d = r
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw + 1
	d = r
w:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bM = m.G28
	if bL == bM {
		goto ac
	}
	s = d
	aD = b + 68
	n = 0
	aE = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	o = Fn3687(m, s, aD, aE)
	a = m.M
	if n == 0 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto n
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if o == 0 {
		goto o
	}
	e = m.Env.PyNumber_Negative(m, o)
	a = m.M
	if e == 0 {
		z = o
		goto y
	}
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
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[82])))
	p = Fn3887(m, bO, bu, float64(1))
	a = m.M
	if p == 0 {
		goto A
	}
	bP = m.G5
	q = m.Env.PyNumber_Power(m, e, p, bP)
	a = m.M
	if q == 0 {
		z = p
		goto y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	y = Fn3827(m, bv, q, 0)
	a = m.M
	if y != 0 {
		goto ae
	}
	A = q
	X = f
	aX = 784
af:
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	a0 = m.G1
	Fn3701(m, a0+50483, aX, a0+2189)
	a = m.M
	Y = 0
	if X == Y {
		g = Y
		goto f
	}
	h = X
	i = Y
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		g = i
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		g = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = i
	goto f
u:
	A = c
	X = 0
	aX = 783
	goto af
Z:
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[82])))
	bB = m.G25
	if as != bB {
		goto ag
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T&1 != 0 {
		v = float64(0)
		goto g
	}
	if 15 < uint32(T) {
		goto ah
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = base.F64_convert_i32_s(bC * (1 - T&2))
	goto g
ag:
	bE = m.Env.PyNumber_Subtract(m, bA, c)
	a = m.M
	f = bE
	goto aa
ah:
	bg = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(bg, float64(-1)) != 0 {
		v = bg
		goto g
	}
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		v = float64(-1)
		goto g
	}
	goto u
E:
	h = f
	i = 0
	goto h
o:
	aW = m.G1
	Fn3701(m, aW+50483, 784, aW+2189)
	a = m.M
	goto E
ab:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto ai
	}
	bI = m.G17
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, ax, bJ)
	a = m.M
	if bK == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	ay = Fn3704(m, U)
	a = m.M
	if ay == 0 {
		goto o
	}
	d = ay
	goto w
ac:
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < az {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = az + 1
aj:
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aA + 1
ak:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto F
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	s = V
	aD = b + 64
	n = W
	aE = 2
	goto ad
i:
	aV = m.G1
	Fn3701(m, aV+50483, 784, aV+2189)
	a = m.M
	goto E
A:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto i
y:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto G
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	if e == 0 {
		goto i
	}
	goto A
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		h = f
		i = y
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		h = f
		i = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = f
	i = y
	goto h
}
func Fn4224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, b, R, a9, u, S, G, T, H, U, ba, bb, I, V, J, W int32
	var v, bc, bd, be, bf, bg, X, K, L, Y, bh, Z, aa, N, k, l int32
	var bi, bj, bk, bl, ab, i, bm, bn, bo, j, ac, bp, ad, ae, w, O int32
	var bq, br, bs, af, ag, bt, bu, f, ah, ai, aj, bv, bw, c, ak, P int32
	var al, am, an, bx, ao, by, ap, bz, bA, d, aq, bB, ar, bC, as, bD int32
	var bE, n, bF, bG, x, at, au, av, aw, ax, ay, az, aA, bH, aB, bI int32
	var aC, bJ, bK, e, aD, bL, aE, bM, aF, bN, bO, o, bP, bQ, y, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, p, q, r, z, aQ, aR, aS int32
	var aT, aU, aV, g, aW, bR, Q, A, aX, aY, h, B, aZ, a0, C, a1 int32
	var a2, s, D, bS, bT, bU, E, a3, a4, F, a5, a6, a7, t int32
	var bV int64
	_, _ = be, bU
	a8 = m.G0
	b = a8 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	bV = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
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
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto m
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 30946
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21592
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, v+102398, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	a7 = m.G1
	Fn4131(m, a7+30773, 297, a7+1148)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 30946
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 21592
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, D+102398, b+32)
	a = m.M
	goto c
D:
	s = k + 2
	goto b
E:
	s = k + 3
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto F
	}
	bm = m.G1
	bn = m.G6
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	m.Env.PyErr_SetString(m, bo, bm+42410)
	a = m.M
n:
	aY = m.G1
	Fn4131(m, aY+30773, 298, aY+1148)
	a = m.M
	h = 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		t = h
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		t = h
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		t = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = h
	goto e
o:
	X = (2 - l2) & 3
	if X == 0 {
		N = l2
		goto G
	}
	K = l2
	L = b + 56 + l2<<2
	Y = X
H:
	bh = *(*int32)(unsafe.Add(a, uint32(L)))
	if bh == 0 {
		s = K
		goto b
	}
	Z = K + 1
	aa = Y + -1
	if aa != 0 {
		K = Z
		L = L + 4
		Y = aa
		goto H
	}
	N = Z
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = N
	l = b + 56 + N<<2
I:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if bi == 0 {
		s = k
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bj != 0 {
		goto J
	}
	s = k + 1
	goto b
A:
	bf = m.G1
	bg = Fn4171(m, l3, S, b+64, b+56, l2, u, bf+30946)
	a = m.M
	if bg < 0 {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto C
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto f
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	ba = m.G1
	bb = Fn4171(m, l3, S, b+64, b+56, l2, u, ba+30946)
	a = m.M
	if bb < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
B:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto m
J:
	bk = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bk == 0 {
		goto D
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bl == 0 {
		goto E
	}
	ab = k + 4
	if ab != 2 {
		k = ab
		l = l + 16
		goto I
	}
	goto f
F:
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ac + 1
O:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ad = b + 68
	ae = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[85])))
	O = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[86])))
	if O != bq {
		goto P
	}
	af = 24
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(w+af)))
	if ag == 0 {
		goto p
	}
	bt = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, ad, -2147483646, 0)
	a = m.M
	f = bt
R:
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
	if f == 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aj + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	c = m.Env.PyObject_VectorcallMethod(m, bw, b+64, int32(-2147483646), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto j
	}
	P = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		am = P
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto j
	}
	am = al
T:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if c == 0 {
		goto n
	}
	bx = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[88])))
	by = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ap == 0 {
		goto U
	}
	bz = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, j, ao)
	a = m.M
	d = bz
V:
	if d != 0 {
		goto W
	}
	g = 299
a:
	aW = m.G1
	Fn4131(m, aW+30773, g, aW+1148)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = bR
	A = 0
X:
	if 1073741823 < Q {
		h = A
		goto g
	}
	aX = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		h = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = A
	goto g
p:
	bu = m.Env.PyObject_VectorcallDict(m, w, ad, int32(-2147483646), int32(0))
	a = m.M
	f = bu
	goto R
P:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(O)+85)))
	if br&8 == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(O)+28))
	af = bs
	goto Q
U:
	bA = m.Env.PyObject_GetAttr(m, j, ao)
	a = m.M
	d = bA
	goto V
W:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
Y:
	bB = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[89])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if as == 0 {
		goto Z
	}
	bD = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	n = bD
aa:
	if n != 0 {
		goto ab
	}
	p = d
	q = 299
	r = 0
	z = d
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto r
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	if p == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	if r == 0 {
		g = q
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		g = q
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		g = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	g = q
	goto a
Z:
	bE = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	n = bE
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	x = m.Env.PyObject_VectorcallMethod(m, bG, b+64, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if x == 0 {
		g = 299
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	bH = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[91])))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aC == 0 {
		goto ad
	}
	bJ = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, j, aB)
	a = m.M
	e = bJ
ae:
	if e != 0 {
		goto af
	}
	g = 300
	goto a
ad:
	bK = m.Env.PyObject_GetAttr(m, j, aB)
	a = m.M
	e = bK
	goto ae
af:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aD + 1
ag:
	bL = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[89])))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if aF == 0 {
		goto ah
	}
	bN = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	o = bN
ai:
	if o != 0 {
		goto aj
	}
	p = 0
	q = 300
	r = e
	z = e
	goto ac
ah:
	bO = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	o = bO
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	y = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if y == 0 {
		g = 300
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(aO <= 1073741823) {
		h = c
		goto g
	}
	aP = aO + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	Q = aP
	A = c
	goto X
}
func Fn4941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bh, b, bi, H, I, S, bj, bk, h, y, bl, bm, bn, z, T int32
	var c, U, bo, J, bp, s, V, A, bq, br, bs, W, X, Y, bt, bu int32
	var bv, Z, e, aa, K, bw, bx, t, ab, ac, ad, by, bz, L, N, ae int32
	var af, ag, ah, u, n, ai, aj, i, ak, al, am, an, ao, ap, aq, bA int32
	var ar, bB, as, bC, bD, j, at, au, bE, av, bF, aw, bG, bH, f, bI int32
	var ax, bJ, ay, bK, bL, g, bM, k, az, bN, bO, d, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, bP, bQ, v, aN, aO, bR, bS int32
	var B, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, C, o, w, p, D int32
	var O, aZ, a0, a1, a2, a3, a4, a5, P, Q, a6, a7, E, a8, a9, l int32
	var F, q, ba, bb, bc, bd, r, G, be, bf, bg, x int32
	var bT int64
	_, _ = bn, bs
	R = 0
	bh = m.G0
	b = bh - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	bi = m.G1
	bT = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	if l3 == R {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto a
	}
	if H == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 33914
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 102944
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, A+102398, b)
	a = m.M
a:
	bg = m.G1
	Fn4841(m, bg+33900, 281, bg+890)
	a = m.M
	x = 0
b:
	m.G0 = b + 96
	return x
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		x = r
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		x = r
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		x = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = r
	goto b
c:
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if l == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	r = F
	goto f
h:
	a9 = m.G1
	Fn4841(m, a9+33900, 287, a9+890)
	a = m.M
	r = 0
	goto f
i:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
I:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	t = m.Env.PyObject_VectorcallMethod(m, bx, b+64, int32(-2147483647), K)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if t != 0 {
		goto J
	}
	ad = 0
	o = ad
	w = e
	p = K
	D = ad
	O = 287
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto s
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if p == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	a5 = m.G1
	Fn4841(m, a5+33900, O, a5+890)
	a = m.M
	P = 0
	if D != 0 {
		l = P
		F = P
		q = D
		goto c
	}
	r = P
	goto f
K:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto L
	}
	bt = m.G17
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, Y, bu)
	a = m.M
	if bv == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	Z = Fn4865(m, J)
	a = m.M
	if Z == 0 {
		goto h
	}
	e = Z
	goto i
M:
	if h == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
l:
	U = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[93])))
	J = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[94])))
	bp = *(*int32)(unsafe.Add(a, uint32(J)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bo, J, bp)
	a = m.M
	if s == 0 {
		goto K
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < V {
		e = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = V + 1
	e = s
	goto i
n:
	if l2 != 1 {
		goto H
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	c = z
	goto l
o:
	bj = m.G1
	bk = Fn4920(m, l3, l1+l2<<2, b+64, b+60, l2, H, bj+33914)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bk < 0 {
		goto M
	}
	if l2 != 0 {
		c = h
		goto l
	}
	if h != 0 {
		c = h
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 33914
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 102944
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, y+102398, b+32)
	a = m.M
	goto a
G:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto o
d:
	a8 = m.G1
	Fn4841(m, a8+33900, E, a8+890)
	a = m.M
	l = d
	F = 0
	q = i
	goto c
P:
	Q = 289
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		E = Q
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		E = Q
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	E = Q
	goto d
J:
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bz = m.G28
	if by == bz {
		goto Q
	}
	u = e
	n = 0
	ai = b + 68
	aj = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	i = Fn4847(m, u, ai, aj)
	a = m.M
	if n == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if i == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
S:
	bA = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[96])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if as == 0 {
		goto T
	}
	bC = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	j = bC
U:
	at = 288
	au = 0
	if j != 0 {
		goto V
	}
	o = au
	w = c
	p = 0
	D = i
	O = at
	goto r
Q:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
W:
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
X:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto v
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	u = L
	n = N
	ai = b + 64
	aj = 2
	goto R
T:
	bD = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	j = bD
	goto U
V:
	bE = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[97])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aw == 0 {
		goto Y
	}
	bG = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	f = bG
Z:
	if f == 0 {
		C = au
		goto e
	}
	bI = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[98])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if ay == 0 {
		goto aa
	}
	bK = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	g = bK
ab:
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bM = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[99])))
	if k == 0 {
		goto w
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = az + 1
ac:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[100])))
	d = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483644), k)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if d != 0 {
		goto ad
	}
	E = 288
	goto d
Y:
	bH = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	f = bH
	goto Z
e:
	o = C
	w = c
	p = j
	D = i
	O = at
	goto r
aa:
	bL = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	g = bL
	goto ab
w:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		C = g
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		C = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	C = g
	goto e
ad:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aK + 1
ae:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + 1
af:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483647), aM)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if v == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	B = m.Env.PyObject_VectorcallMethod(m, bS, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	if B == 0 {
		aT = m.G1
		Fn4841(m, aT+33900, 289, aT+890)
		a = m.M
		l = d
		F = 0
		q = i
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aW + 1
ag:
	l = d
	F = d
	q = i
	goto c
}
func Fn5542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, bz, b, e, W, X, l, Y, Z, aa, bA, I, J, ab, K, ac int32
	var ad, ae, bB, bC, af, L, N, ag, bD, ah, ai, O, r, s, bE, bF int32
	var bG, bH, aj, P, ak, Q, al, B, bI, bJ, bK, bL, am, R, n, bM int32
	var an, bN, bO, t, ao, ap, bP, S, bQ, bR, aq, bS, bT, v, ar, as int32
	var at, au, bU, av, bV, aw, bW, bX, c, C, ax, ay, bY, T, bZ, w int32
	var az, aA, b0, b1, b2, aB, d, o, aC, f, aD, aE, g, b3, aF, b4 int32
	var b5, aG, b6, b7, b8, b9, aH, x, aI, aJ, aK, aL, aM, aN, aO, ca int32
	var cb, D, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, h int32
	var i, j, a2, U, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var k, bf, V, bg, y, z, bh, bi, u, E, bj, bk, bl, bm, bn, bo int32
	var bp, A, F, cc, cd, ce, G, bq, br, H, bs, bt, bu, bv, bw, bx int32
	var by, p int32
	var cf int64
	_, _ = bK, ce
	q = 0
	bz = m.G0
	b = bz - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == q {
		p = q
		goto b
	}
	W = 2
	if W < l2 {
		goto G
	}
	X = W
H:
	l = m.Env.PyTuple_FromArray(m, l1+8, X+-2)
	a = m.M
	if l != 0 {
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		p = q
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z == 0 {
		bp = q
		goto n
	}
	p = q
b:
	m.G0 = b + 80
	return p
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto p
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	by = m.G1
	Fn5439(m, by+54530, 104, by+1454)
	a = m.M
	p = q
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 54563
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 21592
	cc = m.G15
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, F+102398, b+32)
	a = m.M
	goto h
J:
	A = s + 2
	goto e
K:
	A = s + 3
	goto e
n:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = bp
	goto b
I:
	aa = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	cf = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cf
	if l3 == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto h
	}
	if I == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
M:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
L:
	ad = 2
	if l2 < ad {
		goto P
	}
	ae = ad
Q:
	bB = m.G1
	bC = Fn5526(m, l3, l1+l2<<2, b+64, e, b+56, ae, I, bB+54563, 1)
	a = m.M
	if bC < 0 {
		goto h
	}
	if 1 < l2 {
		goto f
	}
	af = (2 - l2) & 3
	if af == 0 {
		O = l2
		goto R
	}
	L = b + 56 + l2<<2
	N = l2
	ag = af
S:
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if bD == 0 {
		A = N
		goto e
	}
	ah = N + 1
	ai = ag + -1
	if ai != 0 {
		L = L + 4
		N = ah
		ag = ai
		goto S
	}
	O = ah
R:
	if uint32(l2+1) < 3 {
		goto f
	}
	r = b + 56 + O<<2
	s = O
T:
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if bE == 0 {
		A = s
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bF != 0 {
		goto U
	}
	A = s + 1
	goto e
G:
	X = l2
	goto H
f:
	bL = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[105])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if an == 0 {
		goto V
	}
	bN = m.T0[an].(func(*base.Module, int32, int32) int32)(m, n, am)
	a = m.M
	t = bN
W:
	if t != 0 {
		goto X
	}
	k = 105
a:
	bf = m.G1
	Fn5439(m, bf+54530, k, bf+1454)
	a = m.M
	V = 0
	bg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bg == V {
		u = V
		goto i
	}
	y = V
	z = bg
r:
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		u = y
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	if bi != 0 {
		u = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = y
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		goto j
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= bl {
		goto s
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		p = u
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		p = u
		goto b
	}
	bp = u
	goto n
q:
	if l2 < 2 {
		goto Y
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto f
P:
	ae = l2
	goto Q
U:
	bG = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bG == 0 {
		goto J
	}
	bH = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bH == 0 {
		goto K
	}
	aj = s + 4
	if aj != 2 {
		r = r + 16
		s = aj
		goto T
	}
	goto f
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 54563
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21592
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, B+102398, b)
	a = m.M
	goto d
V:
	bO = m.Env.PyObject_GetAttr(m, n, am)
	a = m.M
	t = bO
	goto W
X:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	bP = m.G5
	if t == bP {
		goto ab
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	aq = 106
	bS = m.G6
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	v = Fn5435(m, bT, b+68, -2147483647, S)
	a = m.M
	if v == S {
		k = aq
		goto a
	}
	ar = 0
	Fn5470(m, v, ar, ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		k = aq
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	au = 106
	if at != 0 {
		k = au
		goto a
	}
	bd = v
	be = au
ac:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	k = be
	goto a
ab:
	bU = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[107])))
	bV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aw == 0 {
		goto ad
	}
	bW = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, n, av)
	a = m.M
	c = bW
ae:
	C = 107
	if c == 0 {
		k = C
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
af:
	ay = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[108])))
	T = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[109])))
	bZ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bY, T, bZ)
	a = m.M
	if w == 0 {
		goto ag
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		d = w
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = az + 1
	d = w
u:
	o = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if o == 0 {
		a0 = d
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aC {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aC + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = R
	f = m.Env.PyNumber_Add(m, o, l)
	a = m.M
	if f != 0 {
		goto ai
	}
	h = o
	i = d
	j = 0
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto k
	}
	U = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		a4 = U
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3
aj:
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if i == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if j == 0 {
		k = C
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		k = C
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	bc = 107
	if bb != 0 {
		k = bc
		goto a
	}
	bd = j
	be = bc
	goto ac
ad:
	bX = m.Env.PyObject_GetAttr(m, n, av)
	a = m.M
	c = bX
	goto ae
v:
	a1 = 0
	h = a1
	i = a0
	j = a1
	goto c
w:
	a0 = 0
	goto v
ag:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ak
	}
	b0 = m.G17
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aA, b1)
	a = m.M
	if b2 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aB = Fn5441(m, T)
	a = m.M
	if aB == 0 {
		goto w
	}
	d = aB
	goto u
ai:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	g = m.Env.PyDict_Copy(m, e)
	a = m.M
	if g == 0 {
		h = 0
		i = d
		j = f
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b3)+64))
	if aF == 0 {
		goto al
	}
	b4 = m.G1
	b5 = m.Env.Py_EnterRecursiveCall(m, b4+10679)
	a = m.M
	if b5 != 0 {
		h = g
		i = d
		j = f
		goto c
	}
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, d, f, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aG != 0 {
		x = aG
		goto y
	}
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 != 0 {
		h = g
		i = d
		j = f
		goto c
	}
	b7 = m.G1
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	m.Env.PyErr_SetString(m, b9, b7+42561)
	a = m.M
	h = g
	i = d
	j = f
	goto c
y:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto A
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto B
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aO = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, cb, b+64, int32(-2147483645), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto E
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if D == 0 {
		k = C
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aV {
		goto F
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	if aW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		y = aX
		z = n
		goto r
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	y = aZ
	z = n
	goto r
al:
	aH = m.Env.PyObject_Call(m, d, f, g)
	a = m.M
	if aH == 0 {
		h = g
		i = d
		j = f
		goto c
	}
	x = aH
	goto y
}
func Fn6290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bh, b, bi, G, H, P, bj, bk, o, w, bl, bm, bn, x, Q int32
	var c, bo, R, bp, S, bq, y, br, bs, bt, T, U, bu, g, V, W int32
	var bv, bw, e, X, I, Y, Z, aa, bx, p, by, bz, J, bA, bB, bC int32
	var K, bD, bE, bF, ab, bG, ac, ad, h, bH, bI, bJ, bK, bL, L, ae int32
	var af, bM, ag, bN, ah, bO, bP, i, bQ, ai, bR, aj, bS, bT, j, ak int32
	var bU, al, bV, am, bW, bX, an, ao, ap, aq, ar, as, bY, at, bZ, au int32
	var b0, b1, k, b2, av, b3, aw, b4, b5, d, ax, ay, b6, az, b7, aA int32
	var b8, b9, z, A, N, f, aB, ca, cb, aC, B, aD, cc, aE, cd, ce int32
	var cf, aF, C, aG, aH, aI, aJ, aK, aL, aM, aN, aO, cg, aP, ch, ci int32
	var aQ, aR, aS, aT, aU, cj, aV, ck, cl, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, s, q, t, l, a5, a6, a7, a8, D, E, a9, ba, n, bb int32
	var u, bc, bd, r, F, be, bf, bg, v int32
	var cm int64
	_, _ = bn, bt
	O = 0
	bh = m.G0
	b = bh - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	bi = m.G1
	cm = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cm
	if l3 == O {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto c
	}
	if G == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 64051
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 102944
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+102398, b)
	a = m.M
c:
	bg = m.G1
	Fn6151(m, bg+63952, 197, bg+1275)
	a = m.M
	v = 0
f:
	m.G0 = b + 64
	return v
p:
	if g == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = V + 1
D:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	e = m.Env.PyObject_VectorcallMethod(m, bw, b+56, int32(-2147483647), W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto i
	}
	I = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		Z = I
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y
E:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if e == 0 {
		goto q
	}
	bx = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[115])))
	by = m.G5
	if p != by {
		goto F
	}
	bz = m.G5
	if e != bz {
		goto g
	}
d:
	bM = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[116])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if ah == 0 {
		goto G
	}
	bO = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	i = bO
H:
	if i != 0 {
		goto I
	}
	n = 200
a:
	bb = m.G1
	Fn6151(m, bb+63952, n, bb+1275)
	a = m.M
	u = 0
j:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		r = u
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		r = u
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = u
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if F == 0 {
		v = r
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		v = r
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		v = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = r
	goto f
J:
	bu = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	g = bu
	goto p
K:
	if o == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
l:
	bo = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[113])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if S == 0 {
		goto J
	}
	bq = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	g = bq
	goto p
n:
	if l2 != 1 {
		goto C
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	c = x
	goto l
o:
	bj = m.G1
	bk = Fn6255(m, l3, l1+l2<<2, b+56, b+52, l2, G, bj+64051)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bk < 0 {
		goto K
	}
	if l2 != 0 {
		c = o
		goto l
	}
	if o != 0 {
		c = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 64051
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 102944
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, w+102398, b+32)
	a = m.M
	goto c
B:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	goto o
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		n = E
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		n = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = E
	goto a
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto s
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if l == 0 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if s == 0 {
		n = t
		goto a
	}
	D = s
	E = t
	goto r
t:
	s = 0
	q = a2
	t = a3
	l = a4
	goto e
b:
	bY = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[117])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if au == 0 {
		goto N
	}
	b0 = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	k = b0
O:
	if k != 0 {
		goto P
	}
	n = 201
	goto a
g:
	ad = 199
	h = m.Env.PyObject_RichCompare(m, e, p, int32(2))
	a = m.M
	if h == 0 {
		n = ad
		goto a
	}
	bH = m.G23
	if h == bH {
		goto u
	}
	bI = m.G24
	if h == bI {
		goto u
	}
	bJ = m.G5
	if h != bJ {
		goto Q
	}
u:
	bK = m.G23
	L = base.B2i32(h == bK)
R:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto v
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if L < 0 {
		n = ad
		goto a
	}
	if L == 0 {
		goto b
	}
	goto d
q:
	ac = m.G1
	Fn6151(m, ac+63952, 198, ac+1275)
	a = m.M
	r = 0
	goto k
F:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = m.G22
	if J == bA {
		goto g
	}
	bB = m.G25
	if J != bB {
		goto S
	}
	if e == p {
		goto d
	}
	goto g
S:
	bC = m.G10
	if J != bC {
		goto g
	}
	if e == p {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if K != bD {
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if bE != bF {
		goto b
	}
	if K == 1 {
		goto d
	}
	ab = 16
	bG = m.Env.Memcmp(m, e+ab, p+ab, K)
	a = m.M
	if bG == 0 {
		goto d
	}
	goto b
Q:
	bL = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	L = bL
	goto R
G:
	bP = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	i = bP
	goto H
I:
	bQ = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[117])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aj == 0 {
		goto T
	}
	bS = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	j = bS
U:
	ak = 200
	if j != 0 {
		goto V
	}
	a2 = i
	a3 = ak
	a4 = 0
	goto t
T:
	bT = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	j = bT
	goto U
V:
	bU = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[118])))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bV)+76))
	if am == 0 {
		goto W
	}
	bW = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, j, al, i)
	a = m.M
	an = bW
X:
	ao = 0
	if an < ao {
		s = j
		q = i
		t = ak
		l = ao
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
W:
	bX = m.Env.PyObject_SetAttr(m, j, al, i)
	a = m.M
	an = bX
	goto X
N:
	b1 = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	k = b1
	goto O
P:
	b2 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[119])))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aw == 0 {
		goto Y
	}
	b4 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, k, av)
	a = m.M
	d = b4
Z:
	if d != 0 {
		goto aa
	}
	D = k
	E = 201
	goto r
Y:
	b5 = m.Env.PyObject_GetAttr(m, k, av)
	a = m.M
	d = b5
	goto Z
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	b6 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[116])))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aA == 0 {
		goto ab
	}
	b8 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	z = b8
ac:
	A = 201
	N = 0
	if z == N {
		a2 = d
		a3 = A
		a4 = N
		goto t
	}
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f == 0 {
		s = z
		q = d
		t = A
		l = N
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aB + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = m.G12
	if ca != cb {
		goto ae
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aC <= B {
		goto y
	}
	if B <= aC>>1 {
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aD + 1
af:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B + 1
	cc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cc+B<<2))) = f
h:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto A
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[120])))
	aO = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[113])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cg)+76))
	if aP == 0 {
		goto ag
	}
	ch = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, c, aO, aN)
	a = m.M
	aQ = ch
ah:
	aR = 0
	if aR <= aQ {
		goto ai
	}
	a0 = 202
aj:
	a1 = m.G1
	Fn6151(m, a1+63952, a0, a1+1275)
	a = m.M
	u = aR
	goto j
ab:
	b9 = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	z = b9
	goto ac
ae:
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aF = 0
	C = m.Env.PyObject_VectorcallMethod(m, cf, b+56, int32(-2147483646), aF)
	a = m.M
	if C != 0 {
		goto ak
	}
	s = aF
	q = d
	t = A
	l = f
	goto e
y:
	aE = 0
	cd = m.Env.PyList_Append(m, d, f)
	a = m.M
	if aE <= cd {
		goto h
	}
	s = aE
	q = d
	t = A
	l = f
	goto e
ak:
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto h
ag:
	ci = m.Env.PyObject_SetAttr(m, c, aO, aN)
	a = m.M
	aQ = ci
	goto ah
ai:
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[120])))
	aU = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[116])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if aV == 0 {
		goto al
	}
	ck = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, c, aU, aT)
	a = m.M
	aW = ck
am:
	if 0 <= aW {
		goto an
	}
	a0 = 203
	goto aj
al:
	cl = m.Env.PyObject_SetAttr(m, c, aU, aT)
	a = m.M
	aW = cl
	goto am
an:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		u = aX
		goto j
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	u = aZ
	goto j
}
func Fn8317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bl, b, bm, L, N, Y, O, bn, bo, p, E, bp, bq, br, F int32
	var Z, n, aa, G, ab, bs, ac, ad, u, bt, H, bu, bv, bw, ae, af int32
	var bx, ag, ah, ai, aj, ak, al, c, am, by, P, bz, v, an, ao, bA int32
	var bB, bC, ap, l, bD, bE, Q, R, aq, ar, as, at, w, au, r, av int32
	var aw, h, ax, ay, az, aA, f, bF, bG, bH, bI, aB, aC, aD, aE, aF int32
	var aG, bJ, S, bK, x, aH, aI, bL, bM, bN, aJ, j, bO, aK, bP, aL int32
	var bQ, bR, i, I, aM, aN, bS, T, bT, y, aO, aP, bU, bV, bW, aQ int32
	var s, bX, bY, U, V, aR, aS, aT, aU, z, t, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, W, J, g, a5, bZ, b0, b1, a6, b2, b3, b4 int32
	var a7, b5, b6, b7, a8, b8, b9, ca, A, cb, cc, cd, ce, k, B, C int32
	var a9, ba, bb, bc, bd, be, bf, d, e, bg, o, q, bh, bi, K, bj int32
	var bk, D int32
	var cf int64
	_, _, _ = br, bt, bw
	X = 0
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	bm = m.G1
	cf = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cf
	if l3 == X {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 53245
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 102944
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, H+102398, b)
	a = m.M
b:
	al = m.G1
	Fn8113(m, al+53227, 47, al+2298)
	a = m.M
	D = 0
e:
	m.G0 = b + 80
	return D
c:
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		D = o
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bj {
		D = o
		goto e
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bk
	if bk != 0 {
		D = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	D = o
	goto e
a:
	bg = m.G1
	Fn8113(m, bg+53227, e, bg+2298)
	a = m.M
	o = 0
	q = d
	goto c
m:
	am = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[125])))
	P = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[126])))
	bz = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, by, P, bz)
	a = m.M
	if v == 0 {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		l = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = an + 1
	l = v
n:
	bD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bE = m.G28
	if bD == bE {
		goto F
	}
	w = l
	au = b + 68
	r = 0
	av = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	aw = 0
	h = Fn8111(m, w, au, av, aw)
	a = m.M
	if r == aw {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	f = 55
	if h == 0 {
		d = c
		e = f
		goto a
	}
	bF = m.G23
	if h == bF {
		goto p
	}
	bG = m.G24
	if h == bG {
		goto p
	}
	bH = m.G5
	if h != bH {
		goto H
	}
p:
	bI = m.G23
	aC = base.B2i32(h == bI)
I:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto q
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if aC == 0 {
		goto J
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		W = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aF + 1
	W = n
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	J = 58
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		d = c
		e = J
		goto a
	}
	a5 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[128])))
	b0 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[129])))
	b1 = m.Env.PyDict_SetItem(m, g, bZ, b0)
	a = m.M
	if b1 < 0 {
		goto d
	}
	a6 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[130])))
	b3 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[131])))
	b4 = m.Env.PyDict_SetItem(m, g, b2, b3)
	a = m.M
	if b4 < 0 {
		goto d
	}
	a7 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[132])))
	b6 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[133])))
	b7 = m.Env.PyDict_SetItem(m, g, b5, b6)
	a = m.M
	if b7 < 0 {
		goto d
	}
	a8 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[134])))
	b9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[135])))
	ca = m.Env.PyDict_SetItem(m, g, b8, b9)
	a = m.M
	if ca < 0 {
		goto d
	}
	A = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[136])))
	cc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[137])))
	cd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[125])))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[138])))
	k = Fn8107(m, A+801680, 8, cb, c, cc, cd, ce)
	a = m.M
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = g
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
	if B == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= C {
		o = k
		q = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = C + 1
	if C == 1073741823 {
		o = k
		q = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		o = k
		q = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = k
	q = c
	goto c
s:
	bx = *(*int32)(unsafe.Add(a, uint32(G)+152))
	ag = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, G, 0)
	a = m.M
	if ag != 0 {
		c = ag
		goto m
	}
	ah = 47
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		d = ai
		e = ah
		goto a
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	d = ak
	e = ah
	goto a
K:
	if p == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
h:
	aa = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[123])))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[124])))
	if ab < 1 {
		goto s
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if bs != 12 {
		goto s
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[124]))) = ad
	u = *(*int32)(unsafe.Add(a, uint32(ac+930772+ad<<2)+2468))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	bt = m.Env.PyObject_Init(m, u, G)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	c = u
	goto m
j:
	if l2 != 1 {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	n = F
	goto h
k:
	O = 0
	bn = m.G1
	bo = Fn8310(m, l3, l1+l2<<2, b+64, O, b+60, l2, L, bn+53245, O)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bo < O {
		goto K
	}
	if l2 != 0 {
		n = p
		goto h
	}
	if p != 0 {
		n = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 53245
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 102944
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, E+102398, b+32)
	a = m.M
	goto b
C:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto k
E:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto t
	}
	bA = m.G17
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, ao, bB)
	a = m.M
	if bC != 0 {
		goto N
	}
	d = c
	e = 55
	goto a
t:
	ap = Fn8120(m, P)
	a = m.M
	if ap != 0 {
		l = ap
		goto n
	}
	d = c
	e = 55
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
F:
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
O:
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
P:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	w = Q
	au = b + 64
	r = R
	av = 2
	goto G
v:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		d = c
		e = f
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		d = c
		e = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = c
	e = f
	goto a
Q:
	if 1073741823 < I {
		d = c
		e = f
		goto a
	}
	bd = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		d = c
		e = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = c
	e = f
	goto a
R:
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bb {
		d = c
		e = f
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	if bc != 0 {
		d = c
		e = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = c
	e = f
	goto a
H:
	aB = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aB < 0 {
		goto R
	}
	aC = aB
	goto I
J:
	aG = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[125])))
	S = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[127])))
	bK = *(*int32)(unsafe.Add(a, uint32(S)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, S, bK)
	a = m.M
	if x == 0 {
		goto S
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		j = x
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aH + 1
	j = x
w:
	bO = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[139])))
	bP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aL == 0 {
		goto T
	}
	bQ = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, j, aK)
	a = m.M
	i = bQ
U:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if i == 0 {
		goto Q
	}
	if 1073741823 < I {
		goto x
	}
	aM = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aN = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[125])))
	T = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[140])))
	bT = *(*int32)(unsafe.Add(a, uint32(T)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bS, T, bT)
	a = m.M
	if y == 0 {
		goto V
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		s = y
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aO + 1
	s = y
y:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bY = m.G28
	if bX == bY {
		goto W
	}
	z = i
	t = 0
	aV = b + 68
	aW = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	aX = 0
	aY = Fn8111(m, z, aV, aW, aX)
	a = m.M
	if t == aX {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto z
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto A
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	if aY == 0 {
		d = c
		e = f
		goto a
	}
	W = aY
	goto r
S:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto Y
	}
	bL = m.G17
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, aI, bM)
	a = m.M
	if bN == 0 {
		d = c
		e = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aJ = Fn8120(m, S)
	a = m.M
	if aJ == 0 {
		d = c
		e = f
		goto a
	}
	j = aJ
	goto w
T:
	bR = m.Env.PyObject_GetAttr(m, j, aK)
	a = m.M
	i = bR
	goto U
V:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto Z
	}
	bU = m.G17
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, aP, bV)
	a = m.M
	if bW == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aQ = Fn8120(m, T)
	a = m.M
	if aQ == 0 {
		goto v
	}
	s = aQ
	goto y
W:
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aR {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aR + 1
aa:
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aS {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aS + 1
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	z = U
	t = V
	aV = b + 64
	aW = 3
	goto X
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		d = c
		e = J
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		d = c
		e = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	e = J
	goto a
}
func Fn8436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, b, C, bi, D, E, V, F, W, G, X, H, Y, I, bj, bk int32
	var Z, bl, aa, bm, ab, k, bn, J, bo, K, bp, q, ac, L, N, ad int32
	var O, ae, P, af, bq, ag, br, ah, l, bs, ai, aj, bt, bu, bv, j int32
	var ak, bw, bx, Q, by, R, bz, n, al, am, bA, bB, bC, an, e, bD int32
	var bE, S, T, ao, ap, aq, ar, g, as, d, at, bF, i, au, f, av int32
	var aw, ax, ay, az, aA, bG, aB, bH, aC, bI, bJ, c, bK, bL, aD, r int32
	var aE, bM, bN, bO, aF, s, aG, aH, bP, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, o, aX, aY, h, t, aZ, a0, u int32
	var a1, a2, v, a3, a4, w, a5, a6, U, x, bQ, bR, bS, y, a7, a8 int32
	var z, a9, ba, A, bb, bc, B, bd, be, bf, p int32
	var bg, bT, bU int64
	_, _, _ = bs, bv, bS
	bh = m.G0
	b = bh - 112
	m.G0 = b
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	C = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	bT = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	if l3 == 0 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto g
	}
	if D == 0 {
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
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 6898
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	bs = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto J
	}
	ai = l + 4913
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	if l2 < 3 {
		goto L
	}
	aj = 4
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, l+102398, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto h
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		goto i
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto j
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	bf = m.G1
	Fn8113(m, bf+6834, 754, bf+2298)
	a = m.M
	p = 0
c:
	m.G0 = b + 112
	return p
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 6898
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21592
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, x+102398, b+32)
	a = m.M
	goto g
a:
	ak = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	by = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[125])))
	R = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[144])))
	bz = *(*int32)(unsafe.Add(a, uint32(R)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, by, R, bz)
	a = m.M
	if n == 0 {
		goto N
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		e = n
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = al + 1
	e = n
v:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = m.G28
	if bD == bE {
		goto O
	}
	g = e
	as = b + 64 | 4
	d = 0
	at = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bF = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[145])))
	if i == 0 {
		goto Q
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = au + 1
R:
	f = m.Env.PyObject_Vectorcall(m, g, as, at, i)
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
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if f == 0 {
		goto d
	}
	bG = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[146])))
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aC == 0 {
		goto S
	}
	bI = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, Q, aB)
	a = m.M
	c = bI
T:
	if c == 0 {
		goto U
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = m.G12
	if bK != bL {
		goto V
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aD <= r {
		goto y
	}
	if r <= aD>>1 {
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aE + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + 1
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bM+r<<2))) = f
e:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		o = aU
		goto A
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	o = aW
A:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		h = o
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		h = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = o
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		p = h
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		p = h
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a6
	if a6 != 0 {
		p = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = h
	goto c
q:
	switch l2 + -3 {
	case 0:
		L = 0
		goto B
	case 1:
		goto X
	default:
		goto I
	}
r:
	I = 0
	bj = m.G1
	bk = Fn8310(m, l3, l1+l2<<2, b+64, I, b+96, l2, D, bj+6898, I)
	a = m.M
	if bk < I {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z != 0 {
		k = Z
		goto Y
	}
	bl = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < aa {
		goto Z
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = aa + 1
Z:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	k = ab
Y:
	if 2 < uint32(l2) {
		j = k
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bn != 0 {
		goto aa
	}
	U = l2
	goto k
s:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	goto r
t:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	goto s
u:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	goto t
H:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto u
aa:
	J = l2 + 1
	if J == 3 {
		j = k
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+96+J<<2)))
	if bo == 0 {
		U = J
		goto k
	}
	K = l2 + 2
	if K == 3 {
		j = k
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b+96+K<<2)))
	if bp == 0 {
		U = K
		goto k
	}
	j = k
	goto a
B:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	if L != 0 {
		j = L
		goto a
	}
	bq = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ag {
		goto ai
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = ag + 1
ai:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	j = ah
	goto a
X:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	L = q
	goto B
J:
	ai = l + 5666
	goto K
L:
	aj = 3
	goto M
C:
	o = 0
	goto A
U:
	aR = m.G1
	Fn8113(m, aR+6834, 756, aR+2298)
	a = m.M
	goto C
D:
	aQ = m.G1
	Fn8113(m, aQ+6834, 755, aQ+2298)
	a = m.M
	h = 0
	goto f
N:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto ak
	}
	bA = m.G17
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, am, bB)
	a = m.M
	if bC == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	an = Fn8120(m, R)
	a = m.M
	if an == 0 {
		goto D
	}
	e = an
	goto v
O:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
al:
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
am:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto E
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	g = S
	as = b + 64
	d = T
	at = 2
	goto P
d:
	aP = m.G1
	Fn8113(m, aP+6834, 755, aP+2298)
	a = m.M
	h = 0
	goto f
Q:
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
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
S:
	bJ = m.Env.PyObject_GetAttr(m, Q, aB)
	a = m.M
	c = bJ
	goto T
F:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto G
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	aK = m.G1
	Fn8113(m, aK+6834, 756, aK+2298)
	a = m.M
	goto C
y:
	bP = m.Env.PyList_Append(m, c, f)
	a = m.M
	if 0 <= bP {
		goto e
	}
	goto F
V:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aF = 0
	s = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483646), aF)
	a = m.M
	if s == aF {
		goto F
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto e
}
func Fn8437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, b, C, bi, D, E, V, F, W, G, X, H, Y, I, bj, bk int32
	var Z, bl, aa, bm, ab, k, bn, J, bo, K, bp, q, ac, L, N, ad int32
	var O, ae, P, af, bq, ag, br, ah, l, bs, ai, aj, bt, bu, bv, j int32
	var ak, bw, bx, Q, by, R, bz, n, al, am, bA, bB, bC, an, e, bD int32
	var bE, S, T, ao, ap, aq, ar, g, as, d, at, bF, i, au, f, av int32
	var aw, ax, ay, az, aA, bG, aB, bH, aC, bI, bJ, c, bK, bL, aD, r int32
	var aE, bM, bN, bO, aF, s, aG, aH, bP, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, o, aX, aY, h, t, aZ, a0, u int32
	var a1, a2, v, a3, a4, w, a5, a6, U, x, bQ, bR, bS, y, a7, a8 int32
	var z, a9, ba, A, bb, bc, B, bd, be, bf, p int32
	var bg, bT, bU int64
	_, _, _ = bs, bv, bS
	bh = m.G0
	b = bh - 112
	m.G0 = b
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	C = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	bT = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	if l3 == 0 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto g
	}
	if D == 0 {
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
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 5146
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	bs = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto J
	}
	ai = l + 4913
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	if l2 < 3 {
		goto L
	}
	aj = 4
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, l+102398, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto h
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		goto i
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto j
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	bf = m.G1
	Fn8113(m, bf+5083, 758, bf+2298)
	a = m.M
	p = 0
c:
	m.G0 = b + 112
	return p
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 5146
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21592
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, x+102398, b+32)
	a = m.M
	goto g
a:
	ak = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	by = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[125])))
	R = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[151])))
	bz = *(*int32)(unsafe.Add(a, uint32(R)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, by, R, bz)
	a = m.M
	if n == 0 {
		goto N
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		e = n
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = al + 1
	e = n
v:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = m.G28
	if bD == bE {
		goto O
	}
	g = e
	as = b + 64 | 4
	d = 0
	at = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bF = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[145])))
	if i == 0 {
		goto Q
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = au + 1
R:
	f = m.Env.PyObject_Vectorcall(m, g, as, at, i)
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
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if f == 0 {
		goto d
	}
	bG = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[146])))
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aC == 0 {
		goto S
	}
	bI = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, Q, aB)
	a = m.M
	c = bI
T:
	if c == 0 {
		goto U
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = m.G12
	if bK != bL {
		goto V
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aD <= r {
		goto y
	}
	if r <= aD>>1 {
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aE + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + 1
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bM+r<<2))) = f
e:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		o = aU
		goto A
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	o = aW
A:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		h = o
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		h = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = o
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		p = h
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		p = h
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a6
	if a6 != 0 {
		p = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = h
	goto c
q:
	switch l2 + -3 {
	case 0:
		L = 0
		goto B
	case 1:
		goto X
	default:
		goto I
	}
r:
	I = 0
	bj = m.G1
	bk = Fn8310(m, l3, l1+l2<<2, b+64, I, b+96, l2, D, bj+5146, I)
	a = m.M
	if bk < I {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z != 0 {
		k = Z
		goto Y
	}
	bl = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < aa {
		goto Z
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = aa + 1
Z:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	k = ab
Y:
	if 2 < uint32(l2) {
		j = k
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bn != 0 {
		goto aa
	}
	U = l2
	goto k
s:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	goto r
t:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	goto s
u:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	goto t
H:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto u
aa:
	J = l2 + 1
	if J == 3 {
		j = k
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+96+J<<2)))
	if bo == 0 {
		U = J
		goto k
	}
	K = l2 + 2
	if K == 3 {
		j = k
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b+96+K<<2)))
	if bp == 0 {
		U = K
		goto k
	}
	j = k
	goto a
B:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	if L != 0 {
		j = L
		goto a
	}
	bq = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ag {
		goto ai
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = ag + 1
ai:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	j = ah
	goto a
X:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	L = q
	goto B
J:
	ai = l + 5666
	goto K
L:
	aj = 3
	goto M
C:
	o = 0
	goto A
U:
	aR = m.G1
	Fn8113(m, aR+5083, 760, aR+2298)
	a = m.M
	goto C
D:
	aQ = m.G1
	Fn8113(m, aQ+5083, 759, aQ+2298)
	a = m.M
	h = 0
	goto f
N:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto ak
	}
	bA = m.G17
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, am, bB)
	a = m.M
	if bC == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	an = Fn8120(m, R)
	a = m.M
	if an == 0 {
		goto D
	}
	e = an
	goto v
O:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
al:
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
am:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto E
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	g = S
	as = b + 64
	d = T
	at = 2
	goto P
d:
	aP = m.G1
	Fn8113(m, aP+5083, 759, aP+2298)
	a = m.M
	h = 0
	goto f
Q:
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
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
S:
	bJ = m.Env.PyObject_GetAttr(m, Q, aB)
	a = m.M
	c = bJ
	goto T
F:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto G
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	aK = m.G1
	Fn8113(m, aK+5083, 760, aK+2298)
	a = m.M
	goto C
y:
	bP = m.Env.PyList_Append(m, c, f)
	a = m.M
	if 0 <= bP {
		goto e
	}
	goto F
V:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aF = 0
	s = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483646), aF)
	a = m.M
	if s == aF {
		goto F
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto e
}
func Fn8439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, b, C, bi, D, E, V, F, W, G, X, H, Y, I, bj, bk int32
	var Z, bl, aa, bm, ab, k, bn, J, bo, K, bp, q, ac, L, N, ad int32
	var O, ae, P, af, bq, ag, br, ah, l, bs, ai, aj, bt, bu, bv, j int32
	var ak, bw, bx, Q, by, R, bz, n, al, am, bA, bB, bC, an, e, bD int32
	var bE, S, T, ao, ap, aq, ar, g, as, d, at, bF, i, au, f, av int32
	var aw, ax, ay, az, aA, bG, aB, bH, aC, bI, bJ, c, bK, bL, aD, r int32
	var aE, bM, bN, bO, aF, s, aG, aH, bP, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, o, aX, aY, h, t, aZ, a0, u int32
	var a1, a2, v, a3, a4, w, a5, a6, U, x, bQ, bR, bS, y, a7, a8 int32
	var z, a9, ba, A, bb, bc, B, bd, be, bf, p int32
	var bg, bT, bU int64
	_, _, _ = bs, bv, bS
	bh = m.G0
	b = bh - 112
	m.G0 = b
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	C = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	bT = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	if l3 == 0 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto g
	}
	if D == 0 {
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
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 49037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	bs = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto J
	}
	ai = l + 4913
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	if l2 < 3 {
		goto L
	}
	aj = 4
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, l+102398, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto h
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		goto i
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto j
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	bf = m.G1
	Fn8113(m, bf+49012, 779, bf+2298)
	a = m.M
	p = 0
c:
	m.G0 = b + 112
	return p
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 49037
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21592
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, x+102398, b+32)
	a = m.M
	goto g
a:
	ak = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	by = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[125])))
	R = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[155])))
	bz = *(*int32)(unsafe.Add(a, uint32(R)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, by, R, bz)
	a = m.M
	if n == 0 {
		goto N
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		e = n
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = al + 1
	e = n
v:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = m.G28
	if bD == bE {
		goto O
	}
	g = e
	as = b + 64 | 4
	d = 0
	at = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bF = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[156])))
	if i == 0 {
		goto Q
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = au + 1
R:
	f = m.Env.PyObject_Vectorcall(m, g, as, at, i)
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
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if f == 0 {
		goto d
	}
	bG = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[146])))
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aC == 0 {
		goto S
	}
	bI = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, Q, aB)
	a = m.M
	c = bI
T:
	if c == 0 {
		goto U
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = m.G12
	if bK != bL {
		goto V
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aD <= r {
		goto y
	}
	if r <= aD>>1 {
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aE + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + 1
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bM+r<<2))) = f
e:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		o = aU
		goto A
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	o = aW
A:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		h = o
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		h = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = o
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		p = h
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		p = h
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a6
	if a6 != 0 {
		p = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = h
	goto c
q:
	switch l2 + -3 {
	case 0:
		L = 0
		goto B
	case 1:
		goto X
	default:
		goto I
	}
r:
	I = 0
	bj = m.G1
	bk = Fn8310(m, l3, l1+l2<<2, b+64, I, b+96, l2, D, bj+49037, I)
	a = m.M
	if bk < I {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z != 0 {
		k = Z
		goto Y
	}
	bl = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < aa {
		goto Z
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = aa + 1
Z:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	k = ab
Y:
	if 2 < uint32(l2) {
		j = k
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bn != 0 {
		goto aa
	}
	U = l2
	goto k
s:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	goto r
t:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	goto s
u:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	goto t
H:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto u
aa:
	J = l2 + 1
	if J == 3 {
		j = k
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+96+J<<2)))
	if bo == 0 {
		U = J
		goto k
	}
	K = l2 + 2
	if K == 3 {
		j = k
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b+96+K<<2)))
	if bp == 0 {
		U = K
		goto k
	}
	j = k
	goto a
B:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	if L != 0 {
		j = L
		goto a
	}
	bq = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ag {
		goto ai
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = ag + 1
ai:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	j = ah
	goto a
X:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	L = q
	goto B
J:
	ai = l + 5666
	goto K
L:
	aj = 3
	goto M
C:
	o = 0
	goto A
U:
	aR = m.G1
	Fn8113(m, aR+49012, 786, aR+2298)
	a = m.M
	goto C
D:
	aQ = m.G1
	Fn8113(m, aQ+49012, 785, aQ+2298)
	a = m.M
	h = 0
	goto f
N:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto ak
	}
	bA = m.G17
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, am, bB)
	a = m.M
	if bC == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	an = Fn8120(m, R)
	a = m.M
	if an == 0 {
		goto D
	}
	e = an
	goto v
O:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
al:
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
am:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto E
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	g = S
	as = b + 64
	d = T
	at = 2
	goto P
d:
	aP = m.G1
	Fn8113(m, aP+49012, 785, aP+2298)
	a = m.M
	h = 0
	goto f
Q:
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
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
S:
	bJ = m.Env.PyObject_GetAttr(m, Q, aB)
	a = m.M
	c = bJ
	goto T
F:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto G
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	aK = m.G1
	Fn8113(m, aK+49012, 786, aK+2298)
	a = m.M
	goto C
y:
	bP = m.Env.PyList_Append(m, c, f)
	a = m.M
	if 0 <= bP {
		goto e
	}
	goto F
V:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aF = 0
	s = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483646), aF)
	a = m.M
	if s == aF {
		goto F
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto e
}
func Fn9100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a4, b, T, v, U, C, V, D, W, E, X, F, a5, a6, G int32
	var Y, H, Z, I, aa, w, a7, a8, a9, J, ba, bb, ab, ac, K, L int32
	var bc, N, O, i, j, bd, be, bf, bg, ad, bh, d, c, ae, bi, af int32
	var bj, bk, bl, l, P, ag, ah, bm, ai, bn, bo, bp, bq, br, aj, bs int32
	var ak, bt, n, bu, al, bv, bw, am, an, bx, ao, by, bz, bA, o, Q int32
	var ap, aq, bB, ar, bC, bD, bE, bF, bG, as, bH, at, bI, p, bJ, au int32
	var av, bK, aw, bL, bM, bN, q, R, ax, ay, bO, az, bP, bQ, bR, bS int32
	var bT, aA, bU, aB, bV, r, bW, aC, aD, bX, k, aE, bY, bZ, g, aF int32
	var aG, h, aH, b0, b1, b2, b3, s, aI, aJ, aK, aL, aM, b4, b5, b6 int32
	var b7, aN, aO, aP, e, aQ, f, x, aR, aS, aT, aU, aV, aW, t, y int32
	var b8, b9, ca, z, aX, aY, A, aZ, a0, B, a1, a2, a3, u int32
	var cb, cc int64
	_, _, _ = a9, b7, ca
	S = 0
	a4 = m.G0
	b = a4 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	T = m.G1
	cb = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cc
	if l3 == S {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
		goto r
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w + 64573
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w + 21592
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, w+102398, b+16)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	a3 = m.G1
	Fn8996(m, a3+64556, 284, a3+2734)
	a = m.M
	u = 0
f:
	m.G0 = b + 112
	return u
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y + 64573
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y + 21592
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, y+102398, b+48)
	a = m.M
	goto d
E:
	t = j + 2
	goto c
F:
	t = j + 3
	goto c
G:
	t = l2 + L
	goto c
g:
	bh = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bh != c {
		goto H
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
	f = d
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	if d == 0 {
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto n
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if c == 0 {
		u = f
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		u = f
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		u = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = f
	goto f
u:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		O = l2
		goto I
	}
	K = b + 96 + l2<<2
	L = 0
J:
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if bc == 0 {
		goto G
	}
	N = L + 1
	if ac^N != 3 {
		K = K + 4
		L = N
		goto J
	}
	O = l2 + N
I:
	if uint32(l2) < 3 {
		goto g
	}
	i = b + 96 + O<<2
	j = O
K:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if bd == 0 {
		t = j
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if be != 0 {
		goto L
	}
	t = j + 1
	goto c
B:
	J = 0
	ba = m.G1
	bb = Fn9058(m, l3, U, b+80, J, b+96, l2, v, ba+64573, J)
	a = m.M
	if bb < J {
		goto d
	}
	goto u
r:
	if l2 != 3 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	goto g
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = 0
	a5 = m.G1
	a6 = Fn9058(m, l3, U, b+80, F, b+96, l2, v, a5+64573, F)
	a = m.M
	if a6 < F {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto s
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto t
L:
	bf = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bf == 0 {
		goto E
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bg == 0 {
		goto F
	}
	ad = j + 4
	if ad != 3 {
		i = i + 16
		j = ad
		goto K
	}
	goto g
H:
	bi = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[159])))
	if c == af {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = m.G11
	if bj != bk {
		goto S
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bl != 1 {
		goto v
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = l & 32
	ag = int32(uint32(l)>>2) & 7
	if ag == 1 {
		goto T
	}
	if ag != 2 {
		goto U
	}
	if P == 0 {
		goto V
	}
	if l&64 != 0 {
		goto W
	}
	ah = 28
X:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c+ah))))
	n = bm
h:
	if n == 115 {
		goto o
	}
v:
	bx = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[160])))
	if c == ao {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = m.G11
	if by != bz {
		goto Y
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bA != 1 {
		goto w
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = o & 32
	ap = int32(uint32(o)>>2) & 7
	if ap == 1 {
		goto Z
	}
	if ap != 2 {
		goto aa
	}
	if Q == 0 {
		goto ab
	}
	if o&64 != 0 {
		goto ac
	}
	aq = 28
ad:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c+aq))))
	p = bB
i:
	if p == 114 {
		goto p
	}
w:
	bK = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[161])))
	if c == aw {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = m.G11
	if bL != bM {
		goto ae
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bN != 1 {
		goto x
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = q & 32
	ax = int32(uint32(q)>>2) & 7
	if ax == 1 {
		goto af
	}
	if ax != 2 {
		goto ag
	}
	if R == 0 {
		goto ah
	}
	if q&64 != 0 {
		goto ai
	}
	ay = 28
aj:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c+ay))))
	r = bO
j:
	if r == 97 {
		goto q
	}
x:
	bX = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[162])))
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aE + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	g = m.Env.PyObject_VectorcallMethod(m, bZ, b+80, int32(-2147483646), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	h = 294
	if g == 0 {
		e = h
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b0 = m.G11
	if aH == b0 {
		goto al
	}
	b1 = m.G5
	if g != b1 {
		goto am
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	b2 = m.G35
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	s = Fn8991(m, b3, b+84, -2147483647)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if s == 0 {
		e = h
		goto a
	}
	Fn9071(m, s)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		e = h
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL == 0 {
		aP = s
		goto A
	}
	e = h
a:
	aQ = m.G1
	Fn8996(m, aQ+64556, e, aQ+2734)
	a = m.M
	f = 0
	goto b
o:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G11
	if bv != bw {
		goto an
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am + 1
	f = d
	goto b
S:
	bu = m.Env.PyObject_RichCompare(m, c, af, int32(2))
	a = m.M
	al = Fn9096(m, bu)
	a = m.M
	if 0 <= al {
		goto ao
	}
	e = 288
	goto a
U:
	if P == 0 {
		goto ap
	}
	if l&64 != 0 {
		goto aq
	}
	aj = 28
ar:
	ak = c + aj
as:
	bt = *(*int32)(unsafe.Add(a, uint32(ak)))
	n = bt
	goto h
V:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	n = br
	goto h
T:
	if P == 0 {
		goto at
	}
	if l&64 != 0 {
		goto au
	}
	ai = 28
av:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c+ai))))
	n = bn
	goto h
W:
	ah = 20
	goto X
at:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	n = bp
	goto h
au:
	ai = 20
	goto av
ap:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ak = bs
	goto as
aq:
	aj = 20
	goto ar
ao:
	if al == 0 {
		goto v
	}
	goto o
an:
	an = m.Env.PyObject_Str(m, d)
	a = m.M
	if an != 0 {
		f = an
		goto b
	}
	e = 289
	goto a
p:
	av = m.Env.PyObject_Repr(m, d)
	a = m.M
	if av != 0 {
		f = av
		goto b
	}
	e = 291
	goto a
Y:
	bJ = m.Env.PyObject_RichCompare(m, c, ao, int32(2))
	a = m.M
	au = Fn9096(m, bJ)
	a = m.M
	if 0 <= au {
		goto aw
	}
	e = 290
	goto a
aa:
	if Q == 0 {
		goto ax
	}
	if o&64 != 0 {
		goto ay
	}
	as = 28
az:
	at = c + as
aA:
	bI = *(*int32)(unsafe.Add(a, uint32(at)))
	p = bI
	goto i
ab:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	p = bG
	goto i
Z:
	if Q == 0 {
		goto aB
	}
	if o&64 != 0 {
		goto aC
	}
	ar = 28
aD:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c+ar))))
	p = bC
	goto i
ac:
	aq = 20
	goto ad
aB:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	p = bE
	goto i
aC:
	ar = 20
	goto aD
ax:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	at = bH
	goto aA
ay:
	as = 20
	goto az
aw:
	if au == 0 {
		goto w
	}
	goto p
q:
	aD = m.Env.PyObject_ASCII(m, d)
	a = m.M
	if aD != 0 {
		f = aD
		goto b
	}
	e = 293
	goto a
ae:
	bW = m.Env.PyObject_RichCompare(m, c, aw, int32(2))
	a = m.M
	aC = Fn9096(m, bW)
	a = m.M
	if 0 <= aC {
		goto aE
	}
	e = 292
	goto a
ag:
	if R == 0 {
		goto aF
	}
	if q&64 != 0 {
		goto aG
	}
	aA = 28
aH:
	aB = c + aA
aI:
	bV = *(*int32)(unsafe.Add(a, uint32(aB)))
	r = bV
	goto j
ah:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(bS))))
	r = bT
	goto j
af:
	if R == 0 {
		goto aJ
	}
	if q&64 != 0 {
		goto aK
	}
	az = 28
aL:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c+az))))
	r = bP
	goto j
ai:
	ay = 20
	goto aj
aJ:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	r = bR
	goto j
aK:
	az = 20
	goto aL
aF:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aB = bU
	goto aI
aG:
	aA = 20
	goto aH
aE:
	if aC == 0 {
		goto x
	}
	goto q
A:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	e = h
	goto a
am:
	aM = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 21735
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, aM+21363, b)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		e = h
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		e = h
		goto a
	}
	aP = g
	goto A
}
func Fn9531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, bd, b, be, H, I, R, bf, bg, j, w, bh, bi, bj, x, S int32
	var c, bk, T, bl, U, bm, y, bn, bo, bp, V, W, bq, f, p, X int32
	var Y, br, bs, g, Z, J, aa, ab, ac, bt, bu, bv, bw, ad, ae, af int32
	var ag, ah, bx, K, by, q, ai, aj, bz, bA, bB, ak, i, bC, al, bD int32
	var am, bE, bF, d, an, ao, ap, aq, bG, ar, bH, as, bI, bJ, o, bK int32
	var bL, h, at, au, av, aw, ax, ay, bM, bN, bO, bP, az, z, aA, aB int32
	var aC, aD, aE, aF, aG, bQ, aH, bR, aI, bS, bT, k, bU, aJ, bV, aK int32
	var bW, bX, l, bY, n, aL, bZ, b0, A, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, B, L, N, O, a0, a1, C, D, E int32
	var a2, a3, r, s, F, G, a4, a5, a6, a7, e, a8, P, a9, t, u int32
	var ba, bb, bc, v int32
	var b1 int64
	_, _ = bj, bp
	Q = 0
	bd = m.G0
	b = bd - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	be = m.G1
	b1 = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b1
	if l3 == Q {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 33825
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 102944
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, y+102398, b)
	a = m.M
b:
	bc = m.G1
	Fn9284(m, bc+33759, 1053, bc+2460)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
j:
	p = 1054
	if f == 0 {
		e = p
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
F:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	g = m.Env.PyObject_VectorcallMethod(m, bs, b+64, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto e
	}
	J = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		ab = J
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa
G:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	if g == 0 {
		e = p
		goto a
	}
	bt = m.G23
	if g == bt {
		goto k
	}
	bu = m.G24
	if g == bu {
		goto k
	}
	bv = m.G5
	if g != bv {
		goto H
	}
k:
	bw = m.G23
	ae = base.B2i32(g == bw)
I:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if ae != 0 {
		goto m
	}
	ah = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[167])))
	K = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[168])))
	by = *(*int32)(unsafe.Add(a, uint32(K)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bx, K, by)
	a = m.M
	if q == 0 {
		goto J
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		i = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ai + 1
	i = q
n:
	bC = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[169])))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if am == 0 {
		goto K
	}
	bE = m.T0[am].(func(*base.Module, int32, int32) int32)(m, i, al)
	a = m.M
	d = bE
L:
	if d != 0 {
		goto M
	}
	an = 0
	B = i
	L = an
	N = an
	O = 1054
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	if N == 0 {
		r = L
		s = O
		goto f
	}
	C = L
	D = N
	E = O
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		r = C
		s = E
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 != 0 {
		r = C
		s = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	r = C
	s = E
f:
	if r == 0 {
		e = s
		goto a
	}
	F = r
	G = s
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		e = G
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		e = G
		goto a
	}
	a6 = F
	a7 = G
Q:
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	e = a7
a:
	a8 = m.G1
	Fn9284(m, a8+33759, e, a8+2460)
	a = m.M
	P = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a9 == P {
		v = P
		goto c
	}
	t = P
	u = a9
p:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		v = t
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		v = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	v = t
	goto c
R:
	bq = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	f = bq
	goto j
S:
	if j == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	bk = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[165])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if U == 0 {
		goto R
	}
	bm = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	f = bm
	goto j
h:
	if l2 != 1 {
		goto E
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	c = x
	goto g
i:
	bf = m.G1
	bg = Fn9409(m, l3, l1+l2<<2, b+64, b+60, l2, H, bf+33825)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bg < 0 {
		goto S
	}
	if l2 != 0 {
		c = j
		goto g
	}
	if j != 0 {
		c = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 33825
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 102944
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, w+102398, b+32)
	a = m.M
	goto b
D:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < R {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = R + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto i
q:
	B = k
	L = c
	N = aZ
	O = 1055
	goto N
d:
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		t = aW
		u = c
		goto p
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	t = aY
	u = c
	goto p
m:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
V:
	bQ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[170])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aI == 0 {
		goto W
	}
	bS = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	k = bS
X:
	if k != 0 {
		goto Y
	}
	F = c
	G = 1055
	goto P
r:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if aD == 0 {
		goto d
	}
	goto m
t:
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		e = p
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aB
	aC = 1054
	if aB != 0 {
		e = aC
		goto a
	}
	a6 = z
	a7 = aC
	goto Q
H:
	ad = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ad < 0 {
		z = g
		goto t
	}
	ae = ad
	goto I
J:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto Z
	}
	bz = m.G17
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, aj, bA)
	a = m.M
	if bB == 0 {
		e = p
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ak = Fn9297(m, K)
	a = m.M
	if ak == 0 {
		e = p
		goto a
	}
	i = ak
	goto n
K:
	bF = m.Env.PyObject_GetAttr(m, i, al)
	a = m.M
	d = bF
	goto L
M:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
aa:
	bG = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[170])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if as == 0 {
		goto ab
	}
	bI = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	o = bI
ac:
	if o != 0 {
		goto ad
	}
	C = d
	D = d
	E = 1054
	goto O
ab:
	bJ = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	o = bJ
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	h = m.Env.PyObject_VectorcallMethod(m, bL, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if h == 0 {
		e = 1054
		goto a
	}
	bM = m.G23
	if h == bM {
		goto y
	}
	bN = m.G24
	if h == bN {
		goto y
	}
	bO = m.G5
	if h != bO {
		goto ae
	}
y:
	bP = m.G23
	aD = base.B2i32(h == bP)
	goto r
ae:
	az = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= az {
		aD = az
		goto r
	}
	z = h
	goto t
W:
	bT = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	k = bT
	goto X
Y:
	bU = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[172])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aK == 0 {
		goto af
	}
	bW = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, aJ)
	a = m.M
	l = bW
ag:
	if l != 0 {
		goto ah
	}
	aZ = 0
	goto q
af:
	bX = m.Env.PyObject_GetAttr(m, c, aJ)
	a = m.M
	l = bX
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bY = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[173])))
	if n == 0 {
		aZ = l
		goto q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aL + 1
ai:
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[174])))
	A = m.Env.PyObject_VectorcallMethod(m, b0, b+64, int32(-2147483646), n)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if A == 0 {
		e = 1055
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
}
func Fn9632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, b, ad, bq, u, ae, H, af, I, ag, J, br, bs, K, ah, L int32
	var ai, v, bt, bu, bv, N, bw, bx, aj, O, P, ak, by, al, am, Q int32
	var o, p, bz, bA, bB, bC, an, bD, ao, ap, l, bE, aq, bF, bG, q int32
	var ar, as, bH, bI, w, bJ, at, bK, bL, h, au, av, bM, bN, aw, ax int32
	var R, ay, az, aA, bO, aB, bP, bQ, i, aC, aD, bR, bS, aE, aF, S int32
	var aG, aH, aI, f, T, d, aJ, bT, bU, aK, aL, aM, x, bV, aN, U int32
	var e, y, j, g, bW, bX, aO, bY, V, aP, W, aQ, X, aR, Y, aS int32
	var aT, bZ, b0, b1, aU, aV, aW, aX, aY, aZ, a0, a1, z, c, a2, a3 int32
	var b2, b3, b4, b5, a4, a5, b6, Z, a6, b7, b8, aa, A, a7, a8, k int32
	var a9, ba, bb, bc, bd, b9, ab, ac, B, be, r, bf, n, C, bg, bh int32
	var D, bi, bj, s, E, ca, cb, cc, F, bk, bl, G, bm, bn, bo, t int32
	var cd int64
	_, _ = bv, cc
	bp = m.G0
	b = bp - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ad = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	cd = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cd
	if l3 == 0 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 8845
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21592
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, v+102398, b)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	bo = m.G1
	Fn9551(m, bo+8824, 157, bo+1909)
	a = m.M
	t = 0
f:
	m.G0 = b + 80
	return t
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bk {
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bl
	if bl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 8845
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 21592
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, E+102398, b+32)
	a = m.M
	goto d
J:
	s = o + 2
	goto b
K:
	s = o + 3
	goto b
g:
	bD = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[177])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aq == 0 {
		goto L
	}
	bF = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, l, ao)
	a = m.M
	q = bF
M:
	if q != 0 {
		goto N
	}
	r = 172
h:
	bf = m.G1
	Fn9551(m, bf+8824, r, bf+1909)
	a = m.M
	n = 0
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		t = n
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		t = n
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		t = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = n
	goto f
t:
	aj = (2 - l2) & 3
	if aj == 0 {
		Q = l2
		goto O
	}
	O = l2
	P = b + 72 + l2<<2
	ak = aj
P:
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	if by == 0 {
		s = O
		goto b
	}
	al = O + 1
	am = ak + -1
	if am != 0 {
		O = al
		P = P + 4
		ak = am
		goto P
	}
	Q = al
O:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = Q
	p = b + 72 + Q<<2
Q:
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	if bz == 0 {
		s = o
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bA != 0 {
		goto R
	}
	s = o + 1
	goto b
G:
	N = 0
	bw = m.G1
	bx = Fn9625(m, l3, ae, b+56, N, b+72, l2, u, bw+8845, N)
	a = m.M
	if bx < N {
		goto d
	}
	goto t
r:
	if l2 != 2 {
		goto I
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto g
s:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = 0
	br = m.G1
	bs = Fn9625(m, l3, ae, b+56, J, b+72, l2, u, br+8845, J)
	a = m.M
	if bs < J {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
H:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto s
R:
	bB = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bB == 0 {
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bC == 0 {
		goto K
	}
	an = o + 4
	if an != 2 {
		o = an
		p = p + 16
		goto Q
	}
	goto g
L:
	bG = m.Env.PyObject_GetAttr(m, l, ao)
	a = m.M
	q = bG
	goto M
N:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	bH = m.G23
	bI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	w = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if q != bH {
		goto W
	}
	bJ = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[178])))
	if w == 0 {
		goto X
	}
	bK = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l, at)
	a = m.M
	h = bK
Y:
	au = 173
	if h == 0 {
		r = au
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = av + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aw = m.Env.PyObject_VectorcallMethod(m, bN, b+56, int32(-2147483646), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto m
	}
	R = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		az = R
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto m
	}
	az = ay
aa:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if aw != 0 {
		f = aw
		goto v
	}
	r = au
	goto h
v:
	T = 0
	d = m.Env.PyList_New(m, T)
	a = m.M
	if d == T {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bT = m.G12
	if aJ == bT {
		goto ab
	}
	bU = m.G29
	if aJ != bU {
		goto ac
	}
ab:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		U = aK
		e = f
		y = aK
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + 1
	aM = 0
	U = aM
	e = f
	y = aM
w:
	j = U
	g = 0
n:
	if y != 0 {
		goto ad
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bX = m.G12
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bW != bX {
		goto ae
	}
	if aO <= j {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(bY+j<<2)))
	aP = *(*int32)(unsafe.Add(a, uint32(V)))
	if aP < 1073741824 {
		X = V
		aR = aP
		goto x
	}
	Y = V
y:
	z = j + 1
	c = Y
af:
	if g == 0 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto o
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	b2 = m.G23
	if c == b2 {
		goto z
	}
	b3 = m.G24
	if c == b3 {
		goto z
	}
	b4 = m.G5
	if c != b4 {
		goto ag
	}
z:
	b5 = m.G23
	a5 = base.B2i32(c == b5)
ah:
	if a5 == 0 {
		j = z
		g = c
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b6 <= Z {
		goto ai
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b7+Z<<2))) = c
	j = z
	g = c
	goto n
W:
	bO = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[180])))
	if w == 0 {
		goto ak
	}
	bP = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l, aB)
	a = m.M
	i = bP
al:
	aC = 175
	if i == 0 {
		r = aC
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aD + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	aE = m.Env.PyObject_VectorcallMethod(m, bS, b+56, int32(-2147483646), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto p
	}
	S = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		aH = S
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG
an:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if aE == 0 {
		r = aC
		goto h
	}
	f = aE
	goto v
X:
	bL = m.Env.PyObject_GetAttr(m, l, at)
	a = m.M
	h = bL
	goto Y
ak:
	bQ = m.Env.PyObject_GetAttr(m, l, aB)
	a = m.M
	i = bQ
	goto al
A:
	if 1073741823 < ab {
		n = B
		goto i
	}
	be = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = be
	if be != 0 {
		n = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	n = B
	goto i
c:
	bd = m.G1
	Fn9551(m, bd+8824, 176, bd+1909)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = b9
	ac = f
	B = T
	goto A
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto B
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if k == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
ac:
	x = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if x == 0 {
		k = 0
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bV)+112))
	if aN == 0 {
		k = x
		goto a
	}
	U = -1
	e = x
	y = aN
	goto w
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a7 {
		k = e
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a8
	if a8 != 0 {
		k = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	k = e
	goto a
D:
	if aa == 0 {
		k = e
		goto a
	}
	A = aa
	goto C
j:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto E
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	if g == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0 <= 1073741823 {
		goto ao
	}
	n = d
	goto i
ad:
	aS = m.T0[y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if aS != 0 {
		z = j
		c = aS
		goto af
	}
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto j
	}
	bZ = m.G30
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = Fn9571(m, aT, b0)
	a = m.M
	if b1 != 0 {
		goto ap
	}
	aa = g
	goto D
x:
	*(*int32)(unsafe.Add(a, uint32(X))) = aR + 1
	Y = X
	goto y
ae:
	if aO <= j {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+16+j<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aQ {
		Y = W
		goto y
	}
	X = W
	aR = aQ
	goto x
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
ao:
	a1 = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	ab = a1
	ac = d
	B = d
	goto A
ag:
	a4 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if a4 < 0 {
		aa = c
		goto D
	}
	a5 = a4
	goto ah
ai:
	b8 = m.Env.PyList_Append(m, d, c)
	a = m.M
	if b8 == 0 {
		j = z
		g = c
		goto n
	}
	A = c
	goto C
}
func Fn10798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, ad, ba, A, ae, L, af, N, ag, bb, bc, O, ah, P, ai int32
	var B, bd, be, bf, bg, bh, aj, Q, R, ak, bi, al, am, S, i, j int32
	var bj, bk, bl, bm, an, ao, C, f, bn, T, bo, q, ap, aq, bp, bq int32
	var br, ar, g, as, at, au, bs, av, bt, aw, bu, bv, d, U, D, bw int32
	var ax, bx, ay, by, bz, c, r, bA, az, bB, bC, bD, V, bE, bF, bG int32
	var aA, bH, bI, bJ, aB, bK, s, W, aC, X, aD, bL, aE, aF, aG, t int32
	var aH, Y, Z, aa, bM, bN, ab, aI, bO, ac, bP, bQ, bR, aJ, bS, bT int32
	var bU, bV, bW, aK, bX, bY, aL, bZ, b0, b1, b2, b3, aM, b4, b5, b6 int32
	var b7, b8, b9, aN, ca, E, aO, cb, cc, cd, aP, u, aQ, aR, ce, cf int32
	var k, aS, e, aT, aU, aV, aW, aX, aY, v, w, x, aZ, cg, F, G int32
	var l, n, a0, a1, h, H, a2, a3, y, I, ch, ci, cj, J, a4, a5 int32
	var K, a6, a7, a8, z int32
	var ck int64
	var cl, cm, o, p float64
	_, _ = bf, cj
	a9 = m.G0
	b = a9 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ad = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	ck = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ck
	if l3 == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto p
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto q
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 78813
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21592
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, B+102398, b)
	a = m.M
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	a8 = m.G1
	Fn10645(m, a8+78803, 304, a8+2510)
	a = m.M
	z = 0
g:
	m.G0 = b + 80
	return z
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 78813
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 21592
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, I+102398, b+32)
	a = m.M
	goto e
D:
	y = i + 2
	goto d
E:
	y = i + 3
	goto d
h:
	ao = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[183])))
	T = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[184])))
	bo = *(*int32)(unsafe.Add(a, uint32(T)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bn, T, bo)
	a = m.M
	if q == 0 {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		g = q
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
	g = q
r:
	as = m.Env.PyObject_IsInstance(m, C, g)
	a = m.M
	if as != -1 {
		goto G
	}
	v = g
	w = 0
	x = 305
i:
	Fn10620(m, v)
	a = m.M
	Fn10620(m, w)
	a = m.M
	aZ = m.G1
	Fn10645(m, aZ+78803, x, aZ+2510)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	F = cg
	G = 0
s:
	if F == 0 {
		h = G
		goto l
	}
	l = F
	n = G
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		h = n
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		h = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = n
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		z = h
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a2 {
		z = h
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a3
	if a3 != 0 {
		z = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	z = h
	goto g
t:
	aj = (2 - l2) & 3
	if aj == 0 {
		S = l2
		goto H
	}
	Q = l2
	R = b + 72 + l2<<2
	ak = aj
I:
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if bi == 0 {
		y = Q
		goto d
	}
	al = Q + 1
	am = ak + -1
	if am != 0 {
		Q = al
		R = R + 4
		ak = am
		goto I
	}
	S = al
H:
	if uint32(l2+1) < 3 {
		goto h
	}
	i = S
	j = b + 72 + S<<2
J:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if bj == 0 {
		y = i
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bk != 0 {
		goto K
	}
	y = i + 1
	goto d
A:
	bg = m.G1
	bh = Fn10745(m, l3, ae, b+56, b+72, l2, A, bg+78813)
	a = m.M
	if bh < 0 {
		goto e
	}
	goto t
p:
	if l2 != 2 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto h
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	bb = m.G1
	bc = Fn10745(m, l3, ae, b+56, b+72, l2, A, bb+78813)
	a = m.M
	if bc < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto t
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto q
K:
	bl = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bl == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bm == 0 {
		goto E
	}
	an = i + 4
	if an != 2 {
		i = an
		j = j + 16
		goto J
	}
	goto h
u:
	v = 0
	w = aX
	x = aY
	goto i
v:
	aX = 0
	aY = 305
	goto u
F:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto P
	}
	bp = m.G17
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, aq, bq)
	a = m.M
	if br == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ar = Fn10651(m, T)
	a = m.M
	if ar == 0 {
		goto v
	}
	g = ar
	goto r
G:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if as == 0 {
		goto Q
	}
	bs = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[185])))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if aw == 0 {
		goto R
	}
	bu = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	d = bu
S:
	U = 0
	D = 306
	if d == U {
		aX = U
		aY = D
		goto u
	}
	bw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[185])))
	bx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ay == 0 {
		goto T
	}
	by = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, C, ax)
	a = m.M
	c = by
U:
	if c == 0 {
		v = d
		w = U
		x = D
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G22
	if r != bA {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G22
	if az != bB {
		goto W
	}
	cl = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cm = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bC = m.G23
	if base.F64_gt(cm, cl) == 0 {
		goto b
	}
	e = bC
a:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		l = f
		n = e
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		l = f
		n = e
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = f
	n = e
	goto m
n:
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aS + 1
	e = k
	goto a
j:
	cf = m.G24
	k = cf
	goto n
y:
	ce = m.G23
	if 0 < aR {
		k = ce
		goto n
	}
	goto j
o:
	if u == 0 {
		goto j
	}
	if s&2 != 0 {
		goto X
	}
	aQ = u
Y:
	aR = aQ
	goto y
c:
	aP = m.Env.PyObject_RichCompare(m, d, c, int32(4))
	a = m.M
	if aP != 0 {
		e = aP
		goto a
	}
	v = d
	w = c
	x = D
	goto i
b:
	cd = m.G24
	e = cd
	goto a
Z:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = cb - cc
	goto o
Q:
	ca = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[186])))
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		F = f
		G = E
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aO + 1
	F = f
	G = E
	goto s
R:
	bv = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	d = bv
	goto S
T:
	bz = m.Env.PyObject_GetAttr(m, C, ax)
	a = m.M
	c = bz
	goto U
V:
	bJ = m.G25
	if r != bJ {
		goto aa
	}
	if d == c {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G25
	if aB != bK {
		goto ab
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != W {
		goto ac
	}
	t = int32(uint32(s) >> 3)
ad:
	if t == 0 {
		goto j
	}
	if t == 1 {
		goto Z
	}
	aH = t<<2 + 8
	Y = t
	Z = d + aH
	aa = c + aH
ae:
	bM = *(*int32)(unsafe.Add(a, uint32(Z)))
	bN = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bM - bN
	if uint32(Y) < 2 {
		u = ab
		goto o
	}
	aI = -4
	if ab == 0 {
		Y = Y + -1
		Z = Z + aI
		aa = aa + aI
		goto ae
	}
	u = ab
	goto o
W:
	bD = m.G25
	if az != bD {
		goto c
	}
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(V) {
		goto af
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = m.G23
	if base.F64_gt(o, base.F64_convert_i32_s(bE*(1-V&3))) == 0 {
		goto b
	}
	e = bF
	goto a
af:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto ag
	}
	bG = m.G23
	if base.F64_gt(o, float64(0)) == 0 {
		goto b
	}
	e = bG
	goto a
ag:
	aA = V & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto ah
	}
	bH = m.G23
	if 1 < uint32(aA) {
		e = bH
		goto a
	}
	if base.F64_lt(o, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
ah:
	if aA == 0 {
		goto b
	}
	bI = m.G23
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = bI
	goto a
aa:
	bU = m.G11
	if r != bU {
		goto ai
	}
	if d == c {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G11
	if bV != bW {
		goto c
	}
	aK = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aK != -1 {
		goto z
	}
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto z
	}
	v = d
	w = c
	x = D
	goto i
ab:
	bO = m.G22
	if aB != bO {
		goto c
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ac) {
		goto aj
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = m.G23
	if base.F64_lt(p, base.F64_convert_i32_s(bP*(1-ac&3))) == 0 {
		goto b
	}
	e = bQ
	goto a
ac:
	aC = 3
	X = s & aC
	aD = W & aC
	if uint32(aD) < uint32(X) {
		goto j
	}
	bL = m.G23
	if uint32(X) < uint32(aD) {
		k = bL
		goto n
	}
	aE = 3
	aF = int32(uint32(s) >> (uint(aE) % 32))
	aG = (aF - int32(uint32(W)>>(uint(aE)%32))) * (1 - X)
	if aG != 0 {
		aR = aG
		goto y
	}
	t = aF
	goto ad
aj:
	if uint64(base.I64_reinterpret_f64(p)<<1) < 18437736874454810624 {
		goto ak
	}
	bR = m.G23
	if base.F64_lt(p, float64(0)) == 0 {
		goto b
	}
	e = bR
	goto a
ak:
	aJ = ac & 3
	if base.F64_ge(p, float64(0)) == 0 {
		goto al
	}
	if 1 < uint32(aJ) {
		goto b
	}
	bS = m.G23
	if base.F64_lt(p, float64(1.073741824e+09)) != 0 {
		e = bS
		goto a
	}
	goto c
al:
	bT = m.G23
	if aJ == 0 {
		e = bT
		goto a
	}
	if base.F64_gt(p, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
z:
	b8 = m.G24
	b9 = m.G23
	if 0 < aK {
		goto am
	}
	aN = b8
an:
	e = aN
	goto a
ai:
	bY = m.G10
	if r != bY {
		goto ao
	}
	if d == c {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = m.G10
	if aL != bZ {
		goto ap
	}
	b0 = Fn10799(m, d, c)
	a = m.M
	e = b0
	goto a
ao:
	b3 = m.G26
	if r != b3 {
		goto c
	}
	if d == c {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = m.G26
	if aM != b4 {
		goto aq
	}
	b5 = Fn10801(m, d, c)
	a = m.M
	e = b5
	goto a
ap:
	b1 = m.G26
	if aL != b1 {
		goto c
	}
	b2 = Fn10800(m, d, c)
	a = m.M
	e = b2
	goto a
aq:
	b6 = m.G10
	if aM != b6 {
		goto c
	}
	b7 = Fn10802(m, d, c)
	a = m.M
	e = b7
	goto a
am:
	aN = b9
	goto an
X:
	aQ = 0 - u
	goto Y
}
