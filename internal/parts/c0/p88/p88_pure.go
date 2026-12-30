//go:build !arm64 && !amd64

package p88

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p87"
	"unsafe"
)

func Fn819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b3 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[1])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 89977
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
	Fn388(m, bm+89934, 4231, bm+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 89977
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
	bB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[2])))
	Y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[3])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[4])))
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
	x = 4245
	y = c
g:
	a7 = m.G1
	Fn388(m, a7+89934, x, a7+2351)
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
	bu = Fn524(m, l3, af, b+64, T, b+80, l2, B, bt+89977, T)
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
	bp = Fn524(m, l3, af, b+64, P, b+80, l2, B, bo+89977, P)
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
	k = 4245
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
	Fn388(m, a1+89934, 4245, a1+2351)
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
	k = 4246
	l = d
	goto b
Q:
	ab = 4245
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
	az = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[4])))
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
	i = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[5])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[6])))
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
		x = 4246
		y = d
		goto g
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[7])))
	if f != bQ {
		goto al
	}
	bR = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[8])))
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
	Fn388(m, aX+89934, 4248, aX+2351)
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
func Fn830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b3 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[1])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 82652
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
	Fn388(m, bm+82633, 4441, bm+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 82652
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
	bB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[2])))
	Y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[3])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[4])))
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
	x = 4471
	y = c
g:
	a7 = m.G1
	Fn388(m, a7+82633, x, a7+2351)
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
	bu = Fn524(m, l3, af, b+64, T, b+80, l2, B, bt+82652, T)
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
	bp = Fn524(m, l3, af, b+64, P, b+80, l2, B, bo+82652, P)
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
	k = 4471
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
	Fn388(m, a1+82633, 4471, a1+2351)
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
	k = 4472
	l = d
	goto b
Q:
	ab = 4471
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
	az = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[4])))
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
	i = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[5])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[9])))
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
		x = 4472
		y = d
		goto g
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[7])))
	if f != bQ {
		goto al
	}
	bR = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[8])))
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
	Fn388(m, aX+82633, 4474, aX+2351)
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
func Fn879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, O, bs, E, F, P, G, Q, H, bt, bu, R, bv, S, bw int32
	var T, I, bx, x, by, bz, bA, y, U, V, z, W, J, K, X, bB int32
	var Y, bC, bD, bE, r, bF, Z, aa, ab, bG, bH, bI, A, ac, ad, ae int32
	var d, bJ, c, g, bK, af, bL, ag, bM, bN, bO, bP, ah, ai, aj, ak int32
	var bQ, al, bR, bS, am, bT, an, bU, ao, bV, bW, bX, bY, ap, aq, bZ int32
	var L, b0, t, ar, as, b1, b2, b3, at, k, au, av, aw, b4, ax, b5 int32
	var ay, b6, b7, i, b8, az, b9, aA, ca, cb, aB, aC, aD, cc, aE, cd int32
	var aF, ce, cf, f, cg, ch, aG, aH, aI, ci, B, N, aJ, h, cj, aK int32
	var ck, aL, cl, cm, aM, aN, aO, cn, aP, co, aQ, cp, cq, j, cr, aR int32
	var cs, aS, ct, cu, aT, aU, aV, aW, l, cv, aX, cw, aY, cx, cy, aZ int32
	var a0, a1, n, cz, a2, cA, a3, cB, cC, a4, a5, a6, o, cD, a7, cE int32
	var a8, cF, cG, a9, ba, bb, bc, bd, be, bf, p, q, bg, bh, u, v int32
	var bi, bj, bk, bl, e, bm, s, C, bn, bo, D, bp, bq, w int32
	var cH int64
	_, _, _ = bA, bF, bI
	br = m.G0
	b = br - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	cH = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cH
	if l3 == 0 {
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
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 102489
	bF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto D
	}
	Z = r + 6181
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	if l2 < 1 {
		goto F
	}
	aa = 2
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	if l2 < 1 {
		goto H
	}
	ab = r + 30144
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, r+122397, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	ae = m.G1
	Fn388(m, ae+100801, 5703, ae+2351)
	a = m.M
	w = 0
e:
	m.G0 = b + 80
	return w
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		w = s
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		w = s
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		w = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = s
	goto e
a:
	bm = m.G1
	Fn388(m, bm+100801, e, bm+2351)
	a = m.M
	s = 0
	goto h
p:
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	e = bl
	goto a
j:
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bi {
		e = v
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bj
	if bj != 0 {
		e = v
		goto a
	}
	bk = u
	bl = v
	goto p
c:
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		e = q
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bh
	if bh != 0 {
		e = q
		goto a
	}
	bk = p
	bl = q
	goto p
b:
	bd = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < be {
		s = bd
		goto h
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = be + 1
	s = bf
	goto h
J:
	aq = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[2])))
	L = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[12])))
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, L, b0)
	a = m.M
	if t == 0 {
		goto K
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		k = t
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
	k = t
q:
	au = m.Env.PyObject_IsInstance(m, d, k)
	a = m.M
	if au != -1 {
		goto L
	}
	u = k
	v = 5708
	goto j
r:
	bK = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[13])))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bL)+76))
	if ag == 0 {
		goto M
	}
	bM = m.G5
	bN = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, g, af, bM)
	a = m.M
	ah = bN
N:
	if 0 <= ah {
		goto O
	}
	e = 5705
	goto a
k:
	bJ = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d != bJ {
		goto J
	}
	g = c
	goto r
m:
	switch l2 + -1 {
	case 0:
		J = 0
		goto s
	case 1:
		goto P
	default:
		goto C
	}
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
n:
	H = 0
	bt = m.G1
	bu = Fn524(m, l3, l1+l2<<2, b+56, H, b+72, l2, E, bt+102489, H)
	a = m.M
	if bu < H {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R != 0 {
		I = R
		goto Q
	}
	bv = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < S {
		goto R
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = S + 1
R:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	I = T
Q:
	if l2 != 0 {
		d = I
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bx != 0 {
		d = I
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 122975
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, x+122397, b+32)
	a = m.M
	goto f
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto n
B:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto o
s:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	if J != 0 {
		d = J
		goto k
	}
	bB = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < Y {
		goto V
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = Y + 1
V:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g = bE
	goto r
P:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	J = z
	goto s
D:
	Z = r + 7131
	goto E
F:
	aa = 1
	goto G
H:
	ab = r + 122975
	goto I
M:
	bO = m.G5
	bP = m.Env.PyObject_SetAttr(m, g, af, bO)
	a = m.M
	ah = bP
	goto N
O:
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[16])))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[14])))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bQ)+76))
	if al == 0 {
		goto X
	}
	bR = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, g, ak, aj)
	a = m.M
	am = bR
Y:
	if 0 <= am {
		goto Z
	}
	e = 5706
	goto a
X:
	bS = m.Env.PyObject_SetAttr(m, g, ak, aj)
	a = m.M
	am = bS
	goto Y
Z:
	bT = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[15])))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bU)+76))
	if ao == 0 {
		goto aa
	}
	bV = m.G5
	bW = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, g, an, bV)
	a = m.M
	ap = bW
ab:
	if 0 <= ap {
		goto b
	}
	e = 5707
	goto a
aa:
	bX = m.G5
	bY = m.Env.PyObject_SetAttr(m, g, an, bX)
	a = m.M
	ap = bY
	goto ab
K:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto t
	}
	b1 = m.G11
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, as, b2)
	a = m.M
	if b3 != 0 {
		goto ac
	}
	e = 5708
	goto a
t:
	at = Fn410(m, L)
	a = m.M
	if at != 0 {
		k = at
		goto q
	}
	e = 5708
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
L:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if au == 0 {
		goto ad
	}
	b4 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[17])))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if ay == 0 {
		goto ae
	}
	b6 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	i = b6
af:
	if i != 0 {
		goto ag
	}
	e = 5709
	goto a
v:
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto b
ad:
	aW = 0
	l = Fn538(m, d, aW, aW)
	a = m.M
	if l != 0 {
		goto ah
	}
	e = 5714
	goto a
ae:
	b7 = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	i = b7
	goto af
ag:
	b8 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[13])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if aA == 0 {
		goto ai
	}
	ca = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, c, az, i)
	a = m.M
	aB = ca
aj:
	if 0 <= aB {
		goto ak
	}
	u = i
	v = 5709
	goto j
ai:
	cb = m.Env.PyObject_SetAttr(m, c, az, i)
	a = m.M
	aB = cb
	goto aj
ak:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	cc = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[18])))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aF == 0 {
		goto al
	}
	ce = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	f = ce
am:
	if f != 0 {
		goto an
	}
	e = 5710
	goto a
al:
	cf = m.Env.PyObject_GetAttr(m, d, aE)
	a = m.M
	f = cf
	goto am
an:
	cg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ch = m.G36
	if cg != ch {
		goto ao
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto ap
	}
	h = f
l:
	cj = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[14])))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ck)+76))
	if aL == 0 {
		goto aq
	}
	cl = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, h)
	a = m.M
	aM = cl
ar:
	if 0 <= aM {
		goto as
	}
	p = h
	q = 5710
	goto c
x:
	if 1073741823 < N {
		h = B
		goto l
	}
	aJ = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		h = B
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = B
	goto l
ao:
	aI = m.Env.PyNumber_Long(m, f)
	a = m.M
	if aI != 0 {
		goto at
	}
	u = f
	v = 5710
	goto j
ap:
	aH = aG + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	B = f
	N = aH
	goto x
at:
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	B = aI
	N = ci
	goto x
aq:
	cm = m.Env.PyObject_SetAttr(m, c, aK, h)
	a = m.M
	aM = cm
	goto ar
as:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	cn = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[19])))
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aQ == 0 {
		goto au
	}
	cp = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, d, aP)
	a = m.M
	j = cp
av:
	if j != 0 {
		goto aw
	}
	e = 5711
	goto a
au:
	cq = m.Env.PyObject_GetAttr(m, d, aP)
	a = m.M
	j = cq
	goto av
aw:
	cr = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[15])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cs)+76))
	if aS == 0 {
		goto ax
	}
	ct = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, c, aR, j)
	a = m.M
	aT = ct
ay:
	if 0 <= aT {
		goto az
	}
	p = j
	q = 5711
	goto c
ax:
	cu = m.Env.PyObject_SetAttr(m, c, aR, j)
	a = m.M
	aT = cu
	goto ay
az:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV == 0 {
		bc = j
		goto v
	}
	goto b
ah:
	cv = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[13])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cw)+76))
	if aY == 0 {
		goto aA
	}
	cx = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aX, l)
	a = m.M
	aZ = cx
aB:
	if 0 <= aZ {
		goto aC
	}
	p = l
	q = 5714
	goto c
aA:
	cy = m.Env.PyObject_SetAttr(m, c, aX, l)
	a = m.M
	aZ = cy
	goto aB
aC:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	n = Fn538(m, d, 1, 0)
	a = m.M
	if n == 0 {
		e = 5715
		goto a
	}
	cz = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[14])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cA)+76))
	if a3 == 0 {
		goto aD
	}
	cB = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, c, a2, n)
	a = m.M
	a4 = cB
aE:
	if 0 <= a4 {
		goto aF
	}
	p = n
	q = 5715
	goto c
aD:
	cC = m.Env.PyObject_SetAttr(m, c, a2, n)
	a = m.M
	a4 = cC
	goto aE
aF:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	o = Fn538(m, d, 2, 0)
	a = m.M
	if o == 0 {
		e = 5716
		goto a
	}
	cD = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[15])))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cE)+76))
	if a8 == 0 {
		goto aG
	}
	cF = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, a7, o)
	a = m.M
	a9 = cF
aH:
	if 0 <= a9 {
		goto aI
	}
	p = o
	q = 5716
	goto c
aG:
	cG = m.Env.PyObject_SetAttr(m, c, a7, o)
	a = m.M
	a9 = cG
	goto aH
aI:
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto b
	}
	bc = o
	goto v
}
func Fn882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, b, aB, bT, G, aC, af, aD, ag, aE, ah, bU, bV, ai, aF, aj int32
	var aG, H, bW, bX, bY, ak, bZ, b0, aH, al, am, aI, b1, aJ, aK, an int32
	var q, r, b2, b3, b4, b5, aL, b6, d, x, I, aM, b7, b8, b9, ca int32
	var aN, cb, cc, J, ao, K, aO, cd, ce, aP, cf, cg, ch, s, aQ, L int32
	var aR, aS, ci, cj, ck, aT, cl, cm, i, cn, co, aU, aV, t, aW, cp int32
	var ap, N, aq, aX, c, aY, aZ, a0, cq, n, a1, cr, a2, cs, ct, cu int32
	var cv, a3, a4, a5, f, a6, a7, h, cw, ar, a8, cx, y, as, a9, at int32
	var ba, bb, bc, bd, z, be, au, av, aw, cy, cz, ax, bf, cA, cB, cC int32
	var cD, ay, cE, cF, A, bg, O, B, bh, bi, bj, bk, bl, bm, bn, u int32
	var cG, cH, cI, v, bo, bp, P, bq, br, az, bs, Q, R, S, bt, bu int32
	var bv, bw, bx, T, U, V, C, by, bz, W, X, Y, bA, bB, bC, bD int32
	var bE, w, o, p, bF, aA, j, k, l, bG, bH, Z, bI, g, e, aa int32
	var bJ, bK, ab, bL, bM, D, ac, cJ, cK, cL, ad, bN, bO, ae, bP, bQ int32
	var bR, E, F int32
	var cM int64
	var cN float64
	_, _, _ = bY, cv, cL
	bS = m.G0
	b = bS - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aB = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	cM = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cM
	if l3 == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto e
	}
	if G == 0 {
		goto q
	}
	aC = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto r
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 19386
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H + 30144
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, H+122397, b+16)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ae == 0 {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bP {
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bQ
	if bQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	bR = m.G1
	Fn388(m, bR+19375, 5755, bR+2351)
	a = m.M
	E = 0
	F = b
g:
	m.G0 = F + 96
	return E
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad == 0 {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bN {
		goto f
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bO
	if bO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 19386
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 30144
	cJ = m.G10
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, ac+122397, b+48)
	a = m.M
	goto e
N:
	D = q + 2
	goto d
O:
	D = q + 3
	goto d
h:
	b6 = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	x = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[16])))
	if d == x {
		K = x
		goto P
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b7 = m.G36
	if aM != b7 {
		goto Q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = x
	ao = b8 & 1
s:
	if ao == 0 {
		goto R
	}
	K = J
P:
	aO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aO {
		g = K
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aO + 1
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[16])))
	g = ce
	e = b
a:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if aa == 0 {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bJ {
		goto m
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bK
	if bK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
m:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if ab == 0 {
		E = g
		F = e
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bL {
		E = g
		F = e
		goto g
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bM
	if bM != 0 {
		E = g
		F = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	E = g
	F = e
	goto g
t:
	aH = (2 - l2) & 3
	if aH == 0 {
		an = l2
		goto S
	}
	al = l2
	am = b + 88 + l2<<2
	aI = aH
T:
	b1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if b1 == 0 {
		D = al
		goto d
	}
	aJ = al + 1
	aK = aI + -1
	if aK != 0 {
		al = aJ
		am = am + 4
		aI = aK
		goto T
	}
	an = aJ
S:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = an
	r = b + 88 + an<<2
U:
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b2 == 0 {
		D = q
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b3 != 0 {
		goto V
	}
	D = q + 1
	goto d
K:
	ak = 0
	bZ = m.G1
	b0 = Fn524(m, l3, aC, b+72, ak, b+88, l2, G, bZ+19386, ak)
	a = m.M
	if b0 < ak {
		goto e
	}
	goto t
q:
	if l2 != 2 {
		goto M
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aF {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aF + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aG {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aG + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	goto h
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aE {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aE + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = 0
	bU = m.G1
	bV = Fn524(m, l3, aC, b+72, ah, b+88, l2, G, bU+19386, ah)
	a = m.M
	if bV < ah {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto t
L:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aD {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aD + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	goto r
V:
	b4 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b4 == 0 {
		goto N
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b5 == 0 {
		goto O
	}
	aL = q + 4
	if aL != 2 {
		q = aL
		r = r + 16
		goto U
	}
	goto h
i:
	bI = m.G1
	Fn388(m, bI+19375, Z, bI+2351)
	a = m.M
	g = 0
	e = b
	goto a
R:
	aP = Fn595(m, I, J)
	a = m.M
	if 0 <= aP {
		goto aa
	}
	Z = 5768
	goto i
Q:
	b9 = m.G35
	if aM == b9 {
		cN = *(*float64)(unsafe.Add(a, uint32(d)+8))
		J = x
		ao = base.F64_eq(cN, float64(0))
		goto s
	}
	ca = m.Env.PyObject_RichCompare(m, d, x, int32(2))
	a = m.M
	aN = Fn423(m, ca)
	a = m.M
	if !(0 <= aN) {
		Z = 5766
		goto i
	}
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[16])))
	J = cc
	ao = aN
	goto s
aa:
	if aP == 0 {
		goto ab
	}
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[22])))
	ch = m.G5
	s = m.Env.PyNumber_Power(m, cg, I, ch)
	a = m.M
	if s != 0 {
		goto ac
	}
	Z = 5769
	goto i
b:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		g = j
		e = k
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		g = j
		e = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = j
	e = k
	goto a
c:
	bF = m.G1
	Fn388(m, bF+19375, w, bF+2351)
	a = m.M
	aA = 0
	if p == aA {
		g = aA
		e = o
		goto a
	}
	j = aA
	k = o
	l = p
	goto b
u:
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	w = bC
	o = b
	p = bE
	goto c
v:
	bA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bA {
		w = W
		o = b
		p = Y
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bB
	if bB != 0 {
		w = W
		o = b
		p = Y
		goto c
	}
	bC = W
	bD = X
	bE = Y
	goto u
n:
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < by {
		goto w
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bz
	if bz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if U == 0 {
		w = T
		o = b
		p = V
		goto c
	}
	W = T
	X = U
	Y = V
	goto v
x:
	T = bv
	U = 0
	V = bw
	C = bx
	goto n
y:
	bt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bt {
		w = Q
		o = b
		p = S
		goto c
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bu
	if bu != 0 {
		w = Q
		o = b
		p = S
		goto c
	}
	bC = Q
	bD = R
	bE = S
	goto u
ab:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cj = m.G36
	if ci != cj {
		goto ad
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ck&2 != 0 {
		goto ae
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		t = d
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
	t = d
z:
	aW = m.Env.PyObject_Str(m, t)
	a = m.M
	if aW != 0 {
		goto af
	}
	bv = 5772
	bw = 0
	bx = t
	goto x
ac:
	aQ = 0
	L = Fn572(m, d, s, aQ)
	a = m.M
	if L == 0 {
		Q = 5769
		R = s
		S = aQ
		goto y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		g = L
		e = b
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		g = L
		e = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = L
	e = b
	goto a
j:
	aY = 5773
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ == -1 {
		az = aY
		goto o
	}
	a0 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[23])))
	n = Fn760(m, a0+888700, c, cq)
	a = m.M
	if n == 0 {
		az = aY
		goto o
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cr = m.G17
	if a1 == cr {
		goto ag
	}
	a2 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 30210
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, a2+29915, b)
	a = m.M
ah:
	Q = 5773
	R = n
	S = c
	goto y
A:
	if 1073741823 < ap {
		c = N
		goto j
	}
	aX = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = aX
	if aX != 0 {
		c = N
		goto j
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	c = N
	goto j
B:
	if i != 0 {
		goto ai
	}
	Z = 5772
	goto i
ad:
	cm = m.Env.PyNumber_Absolute(m, d)
	a = m.M
	i = cm
	goto B
ae:
	cl = Fn596(m, d)
	a = m.M
	i = cl
	goto B
ai:
	cn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	co = m.G17
	if cn != co {
		t = i
		goto z
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(aU <= 1073741823) {
		c = i
		goto j
	}
	aV = aU + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	ap = aV
	N = i
	aq = i
	goto A
af:
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	ap = cp
	N = aW
	aq = t
	goto A
o:
	bs = m.G1
	Fn388(m, bs+19375, az, bs+2351)
	a = m.M
	j = 0
	k = b
	l = c
	goto b
ag:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if a3 == -1 {
		goto ah
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	f = m.Env.PyLong_FromSsize_t(m, aZ-a3)
	a = m.M
	if f == 0 {
		goto D
	}
	a6 = 0
	a7 = 5774
	h = m.Env.PyNumber_Negative(m, I)
	a = m.M
	if h == a6 {
		T = a7
		U = a6
		V = c
		C = f
		goto n
	}
	cw = m.G5
	if f == cw {
		goto E
	}
	ar = 0
	if f == h {
		B = ar
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cx = m.G36
	if a8 != cx {
		goto aj
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if y != as {
		goto ak
	}
	z = int32(uint32(y) >> 3)
al:
	if z == 0 {
		B = ar
		goto k
	}
	if z == 1 {
		goto am
	}
	be = z<<2 + 8
	au = z
	av = f + be
	aw = h + be
an:
	cy = *(*int32)(unsafe.Add(a, uint32(av)))
	cz = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = cy - cz
	if uint32(au) < 2 {
		A = ax
		goto F
	}
	bf = -4
	if ax == 0 {
		au = au + -1
		av = av + bf
		aw = aw + bf
		goto an
	}
	A = ax
F:
	if A == 0 {
		B = ar
		goto k
	}
	if y&2 != 0 {
		goto ao
	}
	bg = A
ap:
	O = bg
p:
	B = int32(uint32(O) >> 31)
k:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if B == 0 {
		goto aq
	}
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		j = bl
		k = b
		l = c
		goto b
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	j = bn
	k = b
	l = c
	goto b
D:
	az = 5774
	goto o
am:
	cE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	A = cE - cF
	goto F
I:
	if 0 <= ay {
		B = ay
		goto k
	}
	T = a7
	U = h
	V = c
	C = f
	goto n
E:
	cC = m.Env.PyObject_RichCompare(m, f, h, int32(0))
	a = m.M
	cD = Fn423(m, cC)
	a = m.M
	ay = cD
	goto I
aj:
	cA = m.G35
	if a8 != cA {
		goto E
	}
	cB = Fn577(m, f, h)
	a = m.M
	ay = cB
	goto I
ak:
	a9 = 3
	at = y & a9
	ba = as & a9
	if !(uint32(at) <= uint32(ba)) {
		O = -1
		goto p
	}
	if !(uint32(ba) <= uint32(at)) {
		O = 1
		goto p
	}
	bb = 3
	bc = int32(uint32(y) >> (uint(bb) % 32))
	bd = (bc - int32(uint32(as)>>(uint(bb)%32))) * (1 - at)
	if bd != 0 {
		O = bd
		goto p
	}
	z = bc
	goto al
ao:
	bg = 0 - A
	goto ap
aq:
	u = m.Env.PyNumber_Negative(m, I)
	a = m.M
	if u == 0 {
		goto D
	}
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[22])))
	cI = m.G5
	v = m.Env.PyNumber_Power(m, cH, u, cI)
	a = m.M
	if v == 0 {
		W = 5774
		X = u
		Y = c
		goto v
	}
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	P = m.Env.PyNumber_FloorDivide(m, d, v)
	a = m.M
	if P == 0 {
		bv = 5774
		bw = c
		bx = v
		goto x
	}
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		j = P
		k = b
		l = c
		goto b
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		j = P
		k = b
		l = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = P
	k = b
	l = c
	goto b
}
func Fn1081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, b, ad, bt, y, ae, K, af, L, ag, bu, bv, N, ah, O, ai int32
	var z, bw, bx, by, bz, bA, aj, P, Q, ak, bB, al, am, R, n, o int32
	var bC, bD, bE, bF, an, bG, S, i, bH, T, j, bI, ao, U, ap, V int32
	var aq, bJ, k, c, d, ar, bK, W, bL, q, as, at, bM, bN, bO, au int32
	var f, bP, bQ, X, Y, av, aw, ax, ay, az, r, p, aA, s, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, bR, aL, bS, aM, bT, t, bU, l int32
	var g, bV, aN, bW, bX, bY, bZ, b0, Z, aO, aa, aP, b1, aQ, ab, aR int32
	var b2, b3, ac, b4, A, aS, B, aT, aU, b5, aV, b6, aW, C, aX, aY int32
	var aZ, a0, b7, a1, b8, a2, b9, ca, a3, D, a4, a5, a6, a7, a8, a9 int32
	var ba, cb, h, bb, E, bc, cc, cd, u, bd, be, bf, bg, v, bh, bi int32
	var e, F, bj, bk, G, bl, bm, w, H, ce, cf, cg, I, bn, bo, J int32
	var bp, bq, br, x int32
	var ch int64
	_, _ = by, cg
	bs = m.G0
	b = bs - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ad = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	ch = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ch
	if l3 == 0 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto v
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto w
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 104076
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 30144
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, z+122397, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bp {
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bq
	if bq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	br = m.G1
	Fn936(m, br+104056, 35, br+740)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bn {
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bo
	if bo != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 104076
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30144
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, H+122397, b+32)
	a = m.M
	goto c
K:
	w = n + 2
	goto b
L:
	w = n + 3
	goto b
f:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(i)+92))
	T = bH
M:
	j = *(*int32)(unsafe.Add(a, uint32(T)))
	if j == 0 {
		goto N
	}
	bI = m.G5
	if j != bI {
		goto O
	}
N:
	ao = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if ao != 0 {
		T = ao
		goto M
	}
	U = 0
	k = U
	c = U
	d = U
P:
	ar = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[26])))
	W = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[27])))
	bL = *(*int32)(unsafe.Add(a, uint32(W)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bK, W, bL)
	a = m.M
	if q == 0 {
		goto Q
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		f = q
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
	f = q
x:
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bQ = m.G43
	if bP == bQ {
		goto R
	}
	az = b + 60
	r = f
	p = 0
	aA = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	s = Fn961(m, r, az, aA)
	a = m.M
	if p == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if s == 0 {
		goto k
	}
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
	if k == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if d == 0 {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto n
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	bR = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[28])))
	bS = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aM == 0 {
		goto T
	}
	bT = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, S, aL)
	a = m.M
	h = bT
U:
	if h == 0 {
		goto V
	}
	bb = m.Env.PySequence_Contains(m, h, s)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if bb < 0 {
		goto W
	}
	if 1073741823 < E {
		goto z
	}
	bc = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	if bc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	cc = m.G30
	cd = m.G31
	if bb == 1 {
		goto X
	}
	u = cc
Y:
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		v = u
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bd + 1
	v = u
A:
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bh {
		e = v
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bi
	if bi != 0 {
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = v
a:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		x = e
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		x = e
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		x = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = e
	goto e
B:
	aj = (2 - l2) & 3
	if aj == 0 {
		R = l2
		goto Z
	}
	P = l2
	Q = b + 72 + l2<<2
	ak = aj
aa:
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bB == 0 {
		w = P
		goto b
	}
	al = P + 1
	am = ak + -1
	if am != 0 {
		P = al
		Q = Q + 4
		ak = am
		goto aa
	}
	R = al
Z:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = R
	o = b + 72 + R<<2
ab:
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	if bC == 0 {
		w = n
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bD != 0 {
		goto ac
	}
	w = n + 1
	goto b
H:
	bz = m.G1
	bA = Fn1068(m, l3, ae, b+56, b+72, l2, y, bz+104076)
	a = m.M
	if bA < 0 {
		goto c
	}
	goto B
v:
	if l2 != 2 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto f
w:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	bu = m.G1
	bv = Fn1068(m, l3, ae, b+56, b+72, l2, y, bu+104076)
	a = m.M
	if bv < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto B
I:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto w
ac:
	bE = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bE == 0 {
		goto K
	}
	bF = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bF == 0 {
		goto L
	}
	an = n + 4
	if an != 2 {
		n = an
		o = o + 16
		goto ab
	}
	goto f
O:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ap + 1
ah:
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aq {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aq + 1
ai:
	bJ = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	k = j
	c = V
	d = bJ
	goto P
T:
	cb = m.Env.PyObject_GetAttr(m, S, aL)
	a = m.M
	h = cb
	goto U
k:
	t = *(*int32)(unsafe.Add(a, uint32(i)+88))
	bU = m.G10
	if t == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = *(*int32)(unsafe.Add(a, uint32(bU)))
	if l != g {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = 0
	B = t
ak:
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto p
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	b5 = m.G30
	aV = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aV {
		goto al
	}
	b6 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b6))) = aV + 1
al:
	aW = *(*int32)(unsafe.Add(a, uint32(i)+92))
	C = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = k
	if C == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	if c == 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	b7 = m.G30
	if d == 0 {
		e = b7
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	b8 = m.G30
	if 1073741823 < a1 {
		e = b8
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	b9 = m.G30
	if a2 != 0 {
		e = b9
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ca = m.G30
	e = ca
	goto a
Q:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto am
	}
	bM = m.G11
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, at, bN)
	a = m.M
	if bO == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	au = Fn943(m, W)
	a = m.M
	if au == 0 {
		goto k
	}
	f = au
	goto x
R:
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
an:
	aw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aw {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aw + 1
ao:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto C
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	az = b + 56
	r = X
	p = Y
	aA = 2
	goto S
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	D = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = k
	if D == 0 {
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		goto s
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a5
	if a5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	if c == 0 {
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto t
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if d == 0 {
		goto u
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto u
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	ba = m.G1
	Fn936(m, ba+104056, 37, ba+740)
	a = m.M
	e = 0
	goto a
aj:
	bV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if aN&67108864 == 0 {
		goto ap
	}
	bW = Fn1082(m, l, g)
	a = m.M
	ac = bW
D:
	if ac == 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+88))
	A = b4
E:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aS
	if A == aS {
		goto p
	}
	B = A
	goto ak
ap:
	bX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+84))
	if -1 < bY {
		goto h
	}
	if -1 < aN {
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if bZ&1073741824 == 0 {
		goto h
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if b0&64 == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if Z == 0 {
		goto aq
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if aO < 1 {
		goto g
	}
	aa = Z + 16
	aP = aO
ar:
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if b1 == g {
		A = t
		goto E
	}
	aQ = aP + -1
	if aQ == 0 {
		goto g
	}
	aa = aa + 4
	aP = aQ
	goto ar
h:
	b3 = m.Env.PyErr_GivenExceptionMatches(m, l, g)
	a = m.M
	ac = b3
	goto D
aq:
	ab = l
as:
	if ab == 0 {
		goto at
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ab)+128))
	if aR != g {
		ab = aR
		goto as
	}
	A = t
	goto E
at:
	b2 = m.G14
	ac = base.B2i32(g == b2)
	goto D
F:
	v = 0
	goto A
V:
	bg = m.G1
	Fn936(m, bg+104056, 40, bg+740)
	a = m.M
	goto F
W:
	if 1073741823 < E {
		goto G
	}
	be = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	bf = m.G1
	Fn936(m, bf+104056, 40, bf+740)
	a = m.M
	goto F
X:
	u = cd
	goto Y
}
func Fn1581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bk, b, p, bl, D, E, O, F, P, G, bm, bn, Q, bo, R, bp int32
	var S, i, T, bq, U, br, V, j, W, bs, X, bt, Y, k, bu, H int32
	var bv, I, bw, bx, by, bz, q, bA, bB, bC, Z, r, bD, bE, bF, l int32
	var aa, bG, bH, bI, bJ, bK, s, ab, ac, t, ad, ae, u, af, ag, v int32
	var ah, ai, w, aj, ak, x, al, am, an, g, c, h, bL, bM, bN, ao int32
	var ap, aq, y, J, bO, bP, bQ, ar, as, bR, bS, d, at, au, av, bT int32
	var bU, z, aw, K, ax, ay, az, aA, aB, bV, aC, bW, aD, bX, bY, aE int32
	var aF, bZ, aG, b0, aH, b1, b2, aI, b3, aJ, b4, aK, b5, b6, aL, b7 int32
	var aM, b8, aN, b9, ca, aO, A, aP, f, cb, aQ, cc, aR, cd, ce, aS int32
	var B, aT, aU, aV, aW, cf, aX, cg, ch, aY, ci, aZ, cj, a0, ck, cl int32
	var a1, a2, a3, a4, a5, e, a6, a7, L, n, a8, a9, o, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, C int32
	var N, cm, cn, co int64
	_, _, _, _ = bz, bC, bF, bK
	bk = m.G0
	b = bk - 160
	m.G0 = b
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	p = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	cm = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = co
	if l3 == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 30144
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, q+122397, b+16)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if t == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if u == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if v == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if w == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if x == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	an = m.G1
	Fn1370(m, an+99070, 688, an+2711)
	a = m.M
	C = 0
i:
	m.G0 = b + 160
	return C
C:
	g = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto D
	}
	bL = m.G1
	bM = m.G6
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+54429)
	a = m.M
r:
	a7 = m.G1
	Fn1370(m, a7+99070, 689, a7+2711)
	a = m.M
	L = 0
	if c == L {
		o = L
		goto j
	}
	n = L
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		o = n
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		o = n
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = n
j:
	if g == 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto s
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto u
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		C = o
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		C = o
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	C = o
	goto i
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if s == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if l != 0 {
		goto C
	}
	aa = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bH
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, aa+113406, b+48)
	a = m.M
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r + 30144
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, r+122397, b+64)
	a = m.M
	goto b
o:
	if l2 != 2 {
		goto B
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 102489
	bw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, I+113406, b)
	a = m.M
	goto b
p:
	G = 0
	bm = m.G1
	bn = Fn1495(m, l3, l1+l2<<2, b+96, G, b+128, l2, D, bm+102489, G)
	a = m.M
	if bn < G {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Q != 0 {
		i = Q
		goto E
	}
	bo = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < R {
		goto F
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = R + 1
F:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	i = S
E:
	T = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if T != 0 {
		j = T
		goto G
	}
	bq = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < U {
		goto H
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = U + 1
H:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V
	j = V
G:
	W = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if W != 0 {
		k = W
		goto I
	}
	bs = m.G30
	X = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < X {
		goto J
	}
	bt = m.G30
	*(*int32)(unsafe.Add(a, uint32(bt))) = X + 1
J:
	Y = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Y
	k = Y
I:
	if 2 <= uint32(l2) {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if bu == 0 {
		Z = l2
		goto v
	}
	H = l2 + 1
	if H == 2 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b+128+H<<2)))
	if bv != 0 {
		goto m
	}
	Z = H
	goto v
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	goto p
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	goto q
D:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ao + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	ap = b + 100
	aq = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[34])))
	J = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[35])))
	if J != bO {
		goto N
	}
	ar = 24
O:
	as = *(*int32)(unsafe.Add(a, uint32(y+ar)))
	if as == 0 {
		goto w
	}
	bR = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, ap, -2147483646, 0)
	a = m.M
	d = bR
P:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if d == 0 {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	z = m.Env.PyObject_VectorcallMethod(m, bU, b+96, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto n
	}
	K = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		ay = K
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax
R:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if z == 0 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto y
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aB
	if aB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	bV = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[37])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bW)+76))
	if aD == 0 {
		goto S
	}
	bX = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, c, aC, g)
	a = m.M
	aE = bX
T:
	aF = 0
	if aF <= aE {
		goto U
	}
	e = 690
a:
	a6 = m.G1
	Fn1370(m, a6+99070, e, a6+2711)
	a = m.M
	n = aF
	goto k
w:
	bS = m.Env.PyObject_VectorcallDict(m, y, ap, int32(-2147483646), int32(0))
	a = m.M
	d = bS
	goto P
N:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(J)+85)))
	if bP&8 == 0 {
		goto w
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+28))
	ar = bQ
	goto O
S:
	bY = m.Env.PyObject_SetAttr(m, c, aC, g)
	a = m.M
	aE = bY
	goto T
U:
	bZ = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[38])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(b0)+76))
	if aH == 0 {
		goto V
	}
	b1 = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, i)
	a = m.M
	aI = b1
W:
	if 0 <= aI {
		goto X
	}
	e = 691
	goto a
V:
	b2 = m.Env.PyObject_SetAttr(m, c, aG, i)
	a = m.M
	aI = b2
	goto W
X:
	b3 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[39])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if aK == 0 {
		goto Y
	}
	b5 = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, c, aJ, j)
	a = m.M
	aL = b5
Z:
	if 0 <= aL {
		goto aa
	}
	e = 692
	goto a
Y:
	b6 = m.Env.PyObject_SetAttr(m, c, aJ, j)
	a = m.M
	aL = b6
	goto Z
aa:
	b7 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[40])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(b8)+76))
	if aN == 0 {
		goto ab
	}
	b9 = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, c, aM, k)
	a = m.M
	aO = b9
ac:
	if 0 <= aO {
		goto ad
	}
	e = 693
	goto a
ab:
	ca = m.Env.PyObject_SetAttr(m, c, aM, k)
	a = m.M
	aO = ca
	goto ac
ad:
	A = 694
	aP = 0
	f = m.Env.PyList_New(m, aP)
	a = m.M
	if f == aP {
		e = A
		goto a
	}
	cb = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[41])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cc)+76))
	if aR == 0 {
		goto ae
	}
	cd = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, c, aQ, f)
	a = m.M
	aS = cd
af:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if aS < 0 {
		goto ag
	}
	if 1073741823 < B {
		goto z
	}
	aT = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[42])))
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[43])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if aX == 0 {
		goto ah
	}
	cg = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, aV)
	a = m.M
	aY = cg
ai:
	if 0 <= aY {
		goto aj
	}
	e = 695
	goto a
ae:
	ce = m.Env.PyObject_SetAttr(m, c, aQ, f)
	a = m.M
	aS = ce
	goto af
ag:
	if 1073741823 < B {
		e = A
		goto a
	}
	a5 = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		e = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = A
	goto a
ah:
	ch = m.Env.PyObject_SetAttr(m, c, aW, aV)
	a = m.M
	aY = ch
	goto ai
aj:
	ci = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[33])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if a0 == 0 {
		goto ak
	}
	ck = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, c, aZ, l)
	a = m.M
	a1 = ck
al:
	if 0 <= a1 {
		goto am
	}
	e = 696
	goto a
ak:
	cl = m.Env.PyObject_SetAttr(m, c, aZ, l)
	a = m.M
	a1 = cl
	goto al
am:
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
func Fn1603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, bJ, b, bK, R, S, an, T, bL, bM, l, A, bN, bO, bP, B int32
	var ao, r, bQ, bR, n, bS, U, o, bT, ap, V, C, bU, bV, bW, aq int32
	var ar, as, W, at, bX, p, d, e, au, av, bY, X, bZ, s, aw, ax int32
	var b0, b1, b2, ay, i, b3, b4, D, Y, az, aA, aB, aC, aD, t, aE int32
	var aF, u, E, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, F, aQ, aR int32
	var aS, v, b5, q, k, b6, aT, b7, b8, b9, ca, cb, Z, aU, aV, aa int32
	var cc, aW, ab, aX, cd, ce, ac, cf, G, aY, H, aZ, a0, cg, a1, ch int32
	var a2, I, a3, a4, a5, a6, ci, a7, cj, a8, a9, ba, J, bb, bc, bd int32
	var be, ad, bf, bg, bh, bi, bj, ck, cl, cm, cn, ae, co, bk, af, cp int32
	var cq, cr, K, cs, ct, c, cu, cv, cw, L, cx, cy, cz, bl, ag, cA int32
	var cB, w, ah, bm, bn, bo, cC, cD, x, bp, bq, br, bs, bt, bu, bv int32
	var ai, N, bw, bx, by, j, h, O, bz, bA, bB, bC, aj, cE, ak, P int32
	var al, bD, bE, bF, g, f, Q, bG, bH, bI, y, z int32
	var cF int64
	_, _ = bP, bW
	am = 0
	bJ = m.G0
	b = bJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	bK = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cF
	if l3 == am {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto c
	}
	if R == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 24221
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 122975
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, C+122397, b)
	a = m.M
c:
	bI = m.G1
	Fn1370(m, bI+24207, 1188, bI+2711)
	a = m.M
	y = 0
	z = b
f:
	m.G0 = z + 80
	return y
a:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if Q == 0 {
		y = g
		z = f
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bG {
		y = g
		z = f
		goto f
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bH
	if bH != 0 {
		y = g
		z = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	y = g
	z = f
	goto f
u:
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	g = bE
	f = b
	goto a
v:
	if 1073741823 < ak {
		g = P
		f = b
		goto a
	}
	bD = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bD
	if bD != 0 {
		g = P
		f = b
		goto a
	}
	bE = P
	bF = al
	goto u
w:
	cE = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = cE
	P = 0
	al = aj
	goto v
x:
	bC = m.G1
	Fn1370(m, bC+24207, 1208, bC+2711)
	a = m.M
	aj = c
	goto w
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bB = m.G1
	Fn1370(m, bB+24207, j, bB+2711)
	a = m.M
	if h != 0 {
		aj = h
		goto w
	}
	g = 0
	f = b
	goto a
y:
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	j = bw
	h = bx
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(N))) = ai
	ak = ai
	P = N
	al = N
	goto v
e:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+87)))
	if cv&32 != 0 {
		goto L
	}
	cw = m.G1
	L = m.Env.PyObject_Repr(m, r)
	a = m.M
	if L != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto x
N:
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[45])))
	cm = m.Env.PyObject_GetOptionalAttr(m, r, cl, b+64)
	a = m.M
	if cm != 0 {
		goto O
	}
	cn = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ae {
		K = ae
		goto A
	}
	co = m.G5
	bk = ae + 1
	*(*int32)(unsafe.Add(a, uint32(co))) = bk
	K = bk
A:
	cs = m.G5
	if 1073741823 < K {
		g = cs
		f = b
		goto a
	}
	ct = m.G5
	ai = K + 1
	N = ct
	goto z
B:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	av = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[46])))
	X = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[47])))
	bZ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bY, X, bZ)
	a = m.M
	if s == au {
		goto P
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		i = s
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aw + 1
	i = s
C:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b4 = m.G43
	if b3 == b4 {
		goto Q
	}
	aD = 0
	t = i
	aE = b + 68
	aF = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	u = Fn1362(m, t, aE, aF)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto D
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if u == 0 {
		goto S
	}
	if e == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if d == 0 {
		c = u
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		c = u
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		c = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = u
	goto e
T:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = as + 1
U:
	W = *(*int32)(unsafe.Add(a, uint32(o)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
V:
	bX = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	p = o
	d = bX
	e = W
	goto B
W:
	if l == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+84))
	if -1 < bR {
		goto N
	}
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(n)+92))
	U = bS
X:
	o = *(*int32)(unsafe.Add(a, uint32(U)))
	if o == 0 {
		goto Y
	}
	bT = m.G5
	if o != bT {
		goto T
	}
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if ap != 0 {
		U = ap
		goto X
	}
	V = 0
	p = V
	d = V
	e = V
	goto B
s:
	if l2 != 1 {
		goto K
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	r = B
	goto m
t:
	T = 0
	bL = m.G1
	bM = Fn1495(m, l3, l1+l2<<2, b+64, T, b+60, l2, R, bL+24221, T)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bM < T {
		goto W
	}
	if l2 != 0 {
		r = l
		goto m
	}
	if l != 0 {
		r = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 24221
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 122975
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, A+122397, b+32)
	a = m.M
	goto c
J:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto t
d:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	v = *(*int32)(unsafe.Add(a, uint32(n)+88))
	b5 = m.G4
	if v == aS {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(v)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b5)))
	if q != k {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = 0
	H = v
ac:
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	cg = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < a1 {
		goto ad
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = a1 + 1
ad:
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+92))
	I = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = p
	if I == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	if e == 0 {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto p
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ci = m.G5
	if d == 0 {
		g = ci
		f = b
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	cj = m.G5
	if 1073741823 < a7 {
		g = cj
		f = b
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	a9 = m.G5
	if a8 == 0 {
		bE = a9
		bF = d
		goto u
	}
	g = a9
	f = b
	goto a
P:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto ae
	}
	b0 = m.G11
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, ax, b1)
	a = m.M
	if b2 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	ay = Fn1373(m, X)
	a = m.M
	if ay == 0 {
		goto d
	}
	i = ay
	goto C
Q:
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = az + 1
af:
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aA {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA + 1
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto E
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	aD = D
	t = Y
	aE = b + 64
	aF = 2
	goto R
S:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
g:
	ba = *(*int32)(unsafe.Add(a, uint32(n)+92))
	J = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = p
	if J == 0 {
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto q
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	if bc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		goto r
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	ad = 0
	bf = 1198
	if d == ad {
		j = bf
		h = ad
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		j = bf
		h = ad
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	bi = 0
	bj = 1198
	if bh != 0 {
		j = bj
		h = bi
		goto b
	}
	bw = bj
	bx = bi
	by = d
	goto y
ab:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b6)+84))
	if aT&67108864 == 0 {
		goto ah
	}
	b7 = Fn1518(m, q, k)
	a = m.M
	ac = b7
F:
	if ac == 0 {
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, uint32(n)+88))
	G = cf
G:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = aY
	if G == aY {
		goto n
	}
	H = G
	goto ac
ah:
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+84))
	if -1 < b9 {
		goto h
	}
	if -1 < aT {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if ca&1073741824 == 0 {
		goto h
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cb&64 == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if Z == 0 {
		goto ai
	}
	aU = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if aU < 1 {
		goto g
	}
	aV = aU
	aa = Z + 16
aj:
	cc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cc == k {
		G = v
		goto G
	}
	aW = aV + -1
	if aW == 0 {
		goto g
	}
	aV = aW
	aa = aa + 4
	goto aj
h:
	ce = m.Env.PyErr_GivenExceptionMatches(m, q, k)
	a = m.M
	ac = ce
	goto F
ai:
	ab = q
ak:
	if ab == 0 {
		goto al
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ab)+128))
	if aX != k {
		ab = aX
		goto ak
	}
	G = v
	goto G
al:
	cd = m.G14
	ac = base.B2i32(k == cd)
	goto F
O:
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if af == 0 {
		j = 1203
		h = 0
		goto b
	}
	cp = m.G5
	if af != cp {
		c = af
		goto e
	}
	cq = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	K = cr
	goto A
L:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if bv <= 1073741823 {
		goto am
	}
	g = c
	f = b
	goto a
M:
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[48])))
	cy = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cz = m.G17
	if cy != cz {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
ao:
	ag = 1208
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[49])))
	w = Fn1598(m, b+76, cB)
	a = m.M
	if w == 0 {
		j = ag
		h = c
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
H:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	cC = m.G25
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	x = Fn1362(m, cD, b+68, -2147483647)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto I
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if x == 0 {
		j = ag
		h = c
		goto b
	}
	br = 0
	Fn1403(m, x, br, br)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bs {
		j = ag
		h = c
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bt
	bu = 1208
	if bt == 0 {
		bw = bu
		bx = c
		by = x
		goto y
	}
	j = bu
	h = c
	goto b
an:
	bl = Fn1496(m, L, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	if bl == 0 {
		goto x
	}
	goto ao
am:
	ai = bv + 1
	N = c
	goto z
}
func Fn3031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bU, b, q, bV, N, O, al, P, am, Q, an, R, ao, S, ap, T int32
	var aq, bW, bX, ar, bY, as, bZ, at, U, au, b0, av, b1, aw, V, ax int32
	var b2, ay, b3, az, W, aA, b4, aB, b5, aC, X, aD, b6, aE, b7, aF int32
	var Y, b8, r, b9, ca, cb, s, aG, aH, c, t, aI, aJ, u, aK, aL int32
	var aM, v, aN, aO, aP, aQ, w, aR, aS, aT, aU, aV, x, aW, Z, aa int32
	var ab, ac, ad, ae, aX, cc, aY, cd, aZ, af, ce, a0, cf, a1, ag, cg int32
	var a2, ch, a3, ah, ci, a4, cj, a5, ai, ck, a6, cl, a7, g, h, i int32
	var j, k, a8, y, aj, a9, cm, ba, bb, f, cn, l, co, bc, bd, be int32
	var cp, cq, cr, z, bf, bg, A, bh, bi, B, bj, bk, C, bl, bm, D int32
	var bn, bo, bp, cs, bq, br, bs, bt, d, bu, bv, bw, bx, by, bz, ct int32
	var n, cu, cv, cw, cx, cy, E, bA, bB, o, bC, bD, bE, bF, bG, bH int32
	var e, F, bI, bJ, G, bK, bL, H, bM, bN, I, bO, bP, J, bQ, bR int32
	var K, bS, bT, p int32
	var ak, cz, cA, cB, L int64
	_, _, _, _ = cb, cn, co, cr
	bU = m.G0
	b = bU - 128
	m.G0 = b
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	q = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	cz = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cB
	if l3 == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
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
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 51416
	co = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto H
	}
	bc = l + 6181
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	if l2 < 1 {
		goto J
	}
	bd = 6
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	if l2 < 1 {
		goto L
	}
	be = l + 30144
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	cp = m.G10
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, l+122397, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	bp = m.G1
	Fn2373(m, bp+51391, 783, bp+2228)
	a = m.M
	p = 0
c:
	m.G0 = b + 128
	return p
a:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bM {
		goto m
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bN
	if bN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bO {
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bP
	if bP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bQ {
		goto o
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bR
	if bR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if K == 0 {
		p = e
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		p = e
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bT
	if bT != 0 {
		p = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	p = e
	goto c
x:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	e = bH
	goto a
p:
	bC = m.G1
	Fn2373(m, bC+51391, 783, bC+2228)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		e = 0
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	bF = 0
	if bE != 0 {
		e = bF
		goto a
	}
	bG = o
	bH = bF
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aj
	bu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bu {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bu + 1
N:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bv + 1
O:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bw + 1
P:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bx + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = by + 1
R:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bz {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bz + 1
S:
	ct = m.G2
	n = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[56])))
	cv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[57])))
	cw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[58])))
	cx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[59])))
	cy = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[60])))
	E = Fn2885(m, cu, ct+1419, cv, d, cw, cx, cy)
	a = m.M
	if E == 0 {
		o = d
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		e = E
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB == 0 {
		bG = d
		bH = E
		goto x
	}
	e = E
	goto a
z:
	cs = *(*int32)(unsafe.Add(a, uint32(y)+152))
	bq = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, y, 0)
	a = m.M
	if bq != 0 {
		d = bq
		goto y
	}
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		o = br
		goto p
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	o = bt
	goto p
d:
	a8 = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[54])))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[55])))
	if a9 < 1 {
		goto z
	}
	cm = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if cm != 32 {
		goto z
	}
	ba = m.G1
	bb = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[55]))) = bb
	f = *(*int32)(unsafe.Add(a, uint32(ba+905908+bb<<2)+uint32(_consts[61])))
	L = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(f))) = L
	cn = m.Env.PyObject_Init(m, f, y)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	d = f
	goto y
q:
	c = 0
	switch l2 + -1 {
	case 0:
		Z = c
		aa = c
		ab = c
		ac = c
		ad = c
		goto A
	case 1:
		aS = c
		aT = c
		aU = c
		aV = c
		goto B
	case 2:
		aO = c
		aP = c
		aQ = c
		goto C
	case 3:
		aL = c
		aM = c
		goto D
	case 4:
		aJ = c
		goto E
	case 5:
		goto T
	default:
		goto G
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
r:
	bW = m.G1
	bX = Fn2868(m, l3, l1+l2<<2, b+64, b+96, l2, N, bW+51416)
	a = m.M
	if bX < 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ar != 0 {
		U = ar
		goto U
	}
	bY = m.G61
	as = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < as {
		goto V
	}
	bZ = m.G61
	*(*int32)(unsafe.Add(a, uint32(bZ))) = as + 1
V:
	at = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	U = at
U:
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au != 0 {
		V = au
		goto W
	}
	b0 = m.G61
	av = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < av {
		goto X
	}
	b1 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b1))) = av + 1
X:
	aw = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	V = aw
W:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax != 0 {
		W = ax
		goto Y
	}
	b2 = m.G61
	ay = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ay {
		goto Z
	}
	b3 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b3))) = ay + 1
Z:
	az = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	W = az
Y:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aA != 0 {
		X = aA
		goto aa
	}
	b4 = m.G61
	aB = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aB {
		goto ab
	}
	b5 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b5))) = aB + 1
ab:
	aC = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	X = aC
aa:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aD != 0 {
		Y = aD
		goto ac
	}
	b6 = m.G61
	aE = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aE {
		goto ad
	}
	b7 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b7))) = aE + 1
ad:
	aF = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	Y = aF
ac:
	if l2 != 0 {
		g = V
		h = U
		i = W
		j = X
		k = Y
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b8 != 0 {
		g = V
		h = U
		i = W
		j = X
		k = Y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 51416
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 122975
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, r+122397, b+32)
	a = m.M
	goto e
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	goto r
t:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	goto s
u:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	goto t
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	goto u
w:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	goto v
F:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	goto w
A:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aX + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	if aa != 0 {
		af = aa
		goto al
	}
	cc = m.G61
	aY = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aY {
		goto am
	}
	cd = m.G61
	*(*int32)(unsafe.Add(a, uint32(cd))) = aY + 1
am:
	aZ = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	af = aZ
al:
	if Z != 0 {
		ag = Z
		goto an
	}
	ce = m.G61
	a0 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < a0 {
		goto ao
	}
	cf = m.G61
	*(*int32)(unsafe.Add(a, uint32(cf))) = a0 + 1
ao:
	a1 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
	ag = a1
an:
	if ab != 0 {
		ah = ab
		goto ap
	}
	cg = m.G61
	a2 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < a2 {
		goto aq
	}
	ch = m.G61
	*(*int32)(unsafe.Add(a, uint32(ch))) = a2 + 1
aq:
	a3 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	ah = a3
ap:
	if ac != 0 {
		ai = ac
		goto ar
	}
	ci = m.G61
	a4 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < a4 {
		goto as
	}
	cj = m.G61
	*(*int32)(unsafe.Add(a, uint32(cj))) = a4 + 1
as:
	a5 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	ai = a5
ar:
	if ad != 0 {
		g = ag
		h = af
		i = ah
		j = ai
		k = ad
		goto d
	}
	ck = m.G61
	a6 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < a6 {
		goto at
	}
	cl = m.G61
	*(*int32)(unsafe.Add(a, uint32(cl))) = a6 + 1
at:
	a7 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	g = ag
	h = af
	i = ah
	j = ai
	k = a7
	goto d
B:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aW + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	Z = aV
	aa = x
	ab = aU
	ac = aT
	ad = aS
	goto A
C:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aR + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	aS = aO
	aT = aP
	aU = aQ
	aV = w
	goto B
D:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aN + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	aO = aL
	aP = aM
	aQ = v
	goto C
E:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aK + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	aL = aJ
	aM = u
	goto D
T:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aI + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	aJ = t
	goto E
H:
	bc = l + 7131
	goto I
J:
	bd = 1
	goto K
L:
	be = l + 122975
	goto M
}
func Fn3033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bU, b, q, bV, R, S, ap, T, aq, U, ar, V, as, W, at, X int32
	var au, bW, bX, av, bY, r, aw, Y, ax, bZ, s, ay, Z, az, b0, aA int32
	var b1, aB, aa, aC, b2, aD, b3, aE, ab, aF, b4, aG, b5, aH, ac, b6 int32
	var t, b7, b8, b9, u, aI, aJ, c, v, aK, aL, w, aM, aN, aO, x int32
	var aP, aQ, aR, aS, y, aT, aU, aV, aW, aX, z, aY, ad, ae, af, ag int32
	var ah, ai, aZ, ca, A, a0, aj, cb, B, a1, ak, cc, a2, cd, a3, al int32
	var ce, a4, cf, a5, am, cg, a6, ch, a7, g, h, i, j, k, a8, C int32
	var an, a9, ci, ba, bb, e, cj, l, ck, bc, bd, be, cl, cm, cn, D int32
	var bf, bg, E, bh, bi, F, bj, bk, G, bl, bm, H, bn, bo, bp, co int32
	var bq, br, bs, bt, d, bu, bv, bw, bx, by, bz, cp, n, cq, cr, cs int32
	var ct, cu, I, bA, bB, o, bC, bD, bE, bF, bG, bH, f, J, bI, bJ int32
	var K, bK, bL, L, bM, bN, N, bO, bP, O, bQ, bR, P, bS, bT, p int32
	var ao, cv, cw, cx, Q int64
	_, _, _, _ = b9, cj, ck, cn
	bU = m.G0
	b = bU - 128
	m.G0 = b
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	q = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	cv = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	if l3 == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto e
	}
	if R == 0 {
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
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 51416
	ck = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto H
	}
	bc = l + 6181
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	if l2 < 1 {
		goto J
	}
	bd = 6
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	if l2 < 1 {
		goto L
	}
	be = l + 30144
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, l+122397, b)
	a = m.M
b:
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
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if H == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	bp = m.G1
	Fn2373(m, bp+51391, 793, bp+2228)
	a = m.M
	p = 0
c:
	m.G0 = b + 128
	return p
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if J == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L == 0 {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bM {
		goto m
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bN
	if bN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bP
	if bP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if O == 0 {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto o
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if P == 0 {
		p = f
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		p = f
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		p = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	p = f
	goto c
x:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	f = bH
	goto a
p:
	bC = m.G1
	Fn2373(m, bC+51391, 793, bC+2228)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		f = 0
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	bF = 0
	if bE != 0 {
		f = bF
		goto a
	}
	bG = o
	bH = bF
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = an
	bu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bu {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bu + 1
N:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bv + 1
O:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bw + 1
P:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bx + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = by + 1
R:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = k
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bz {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bz + 1
S:
	cp = m.G2
	n = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[56])))
	cr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	cs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[58])))
	ct = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[59])))
	cu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[60])))
	I = Fn2885(m, cq, cp+1420, cr, d, cs, ct, cu)
	a = m.M
	if I == 0 {
		o = d
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		f = I
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB == 0 {
		bG = d
		bH = I
		goto x
	}
	f = I
	goto a
z:
	co = *(*int32)(unsafe.Add(a, uint32(C)+152))
	bq = m.T0[co].(func(*base.Module, int32, int32) int32)(m, C, 0)
	a = m.M
	if bq != 0 {
		d = bq
		goto y
	}
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		o = br
		goto p
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	o = bt
	goto p
d:
	a8 = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[64])))
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[65])))
	if a9 < 1 {
		goto z
	}
	ci = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if ci != 36 {
		goto z
	}
	ba = m.G1
	bb = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[65]))) = bb
	e = *(*int32)(unsafe.Add(a, uint32(ba+905908+bb<<2)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	cj = m.Env.PyObject_Init(m, e, C)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	d = e
	goto y
q:
	c = 0
	switch l2 + -1 {
	case 0:
		ad = c
		ae = c
		af = c
		ag = c
		ah = c
		goto A
	case 1:
		aU = c
		aV = c
		aW = c
		aX = c
		goto B
	case 2:
		aQ = c
		aR = c
		aS = c
		goto C
	case 3:
		aN = c
		aO = c
		goto D
	case 4:
		aL = c
		goto E
	case 5:
		goto T
	default:
		goto G
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
r:
	bW = m.G1
	bX = Fn2868(m, l3, l1+l2<<2, b+64, b+96, l2, R, bW+51416)
	a = m.M
	if bX < 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av != 0 {
		Y = av
		goto U
	}
	bY = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[62])))
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	Y = r
U:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ax != 0 {
		Z = ax
		goto W
	}
	bZ = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[63])))
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ay + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	Z = s
W:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az != 0 {
		aa = az
		goto Y
	}
	b0 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aA {
		goto Z
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = aA + 1
Z:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	aa = aB
Y:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aC != 0 {
		ab = aC
		goto aa
	}
	b2 = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < aD {
		goto ab
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = aD + 1
ab:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aE
	ab = aE
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aF != 0 {
		ac = aF
		goto ac
	}
	b4 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aG {
		goto ad
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = aG + 1
ad:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	ac = aH
ac:
	if l2 != 0 {
		g = Z
		h = Y
		i = aa
		j = ab
		k = ac
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b6 != 0 {
		g = Z
		h = Y
		i = aa
		j = ab
		k = ac
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 51416
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 122975
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, t+122397, b+32)
	a = m.M
	goto e
s:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	goto r
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	goto s
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < as {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = as + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	goto t
v:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ar + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	goto u
w:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	goto v
F:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	goto w
A:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aZ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aZ + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	if ae != 0 {
		aj = ae
		goto al
	}
	ca = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[62])))
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a0 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	aj = A
al:
	if ad != 0 {
		ak = ad
		goto an
	}
	cb = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[63])))
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a1 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	ak = B
an:
	if af != 0 {
		al = af
		goto ap
	}
	cc = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < a2 {
		goto aq
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = a2 + 1
aq:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	al = a3
ap:
	if ag != 0 {
		am = ag
		goto ar
	}
	ce = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < a4 {
		goto as
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = a4 + 1
as:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	am = a5
ar:
	if ah != 0 {
		g = ak
		h = aj
		i = al
		j = am
		k = ah
		goto d
	}
	cg = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < a6 {
		goto at
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = a6 + 1
at:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	g = ak
	h = aj
	i = al
	j = am
	k = a7
	goto d
B:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aY + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	ad = aX
	ae = z
	af = aW
	ag = aV
	ah = aU
	goto A
C:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aT + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	aU = aQ
	aV = aR
	aW = aS
	aX = y
	goto B
D:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aP + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	aQ = aN
	aR = aO
	aS = x
	goto C
E:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aM + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	aN = aL
	aO = w
	goto D
T:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	aL = v
	goto E
H:
	bc = l + 7131
	goto I
J:
	bd = 1
	goto K
L:
	be = l + 122975
	goto M
}
func Fn3647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bv, b, f, Q, R, Y, S, Z, bw, bx, aa, by, ab, bz, ac int32
	var j, ad, bA, ae, bB, af, k, ag, bC, ah, bD, ai, l, aj, bE, ak int32
	var bF, al, n, am, bG, an, bH, ao, o, ap, bI, aq, bJ, ar, p, bK int32
	var T, bL, U, bM, bN, bO, bP, q, bQ, bR, bS, as, r, bT, bU, bV int32
	var s, at, bW, bX, bY, bZ, b0, t, au, av, u, aw, ax, v, ay, az int32
	var w, aA, aB, x, aC, aD, y, aE, aF, z, aG, aH, A, aI, aJ, B int32
	var aK, aL, aM, aN, C, V, W, aO, b1, aP, aQ, d, b2, b3, aR, aS int32
	var aT, aU, c, aV, aW, aX, aY, aZ, a0, a1, a2, a3, b4, D, b5, b6 int32
	var a4, b7, E, a5, a6, g, a7, a8, a9, ba, bb, bc, e, F, bd, be int32
	var G, bf, bg, H, bh, bi, I, bj, bk, J, bl, bm, K, bn, bo, L int32
	var bp, bq, N, br, bs, O, bt, bu, h int32
	var P, b8, b9, ca, cb, cc, i int64
	_, _, _, _, _ = bP, bS, bV, b0, b2
	X = 0
	bv = m.G0
	b = bv - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = X
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	f = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cc
	if l3 == X {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto a
	}
	if Q == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 44503
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 30144
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, q+122397, b+16)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if u == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if v == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if w == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if x == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if y == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+168))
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
	A = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if A == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if B == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	aM = m.G1
	Fn3437(m, aM+44436, 102, aM+976)
	a = m.M
	h = 0
c:
	m.G0 = b + 192
	return h
E:
	aN = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[74])))
	V = *(*int32)(unsafe.Add(a, uint32(b)+148))
	W = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[75])))
	if aO < 1 {
		goto z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if b1 != 44 {
		goto z
	}
	aP = m.G1
	aQ = aO + -1
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[75]))) = aQ
	d = *(*int32)(unsafe.Add(a, uint32(aP+914116+aQ<<2)+1952))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	b2 = m.Env.PyObject_Init(m, d, C)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
F:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = W
	aV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aV {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aV + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	aW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aW {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aW + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aX + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aY + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a0 + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a1 + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = o
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a2 + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a3 + 1
O:
	b4 = m.G2
	D = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[76])))
	b6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[77])))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[78])))
	b7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[79])))
	E = Fn3643(m, b5, b4+2097, b6, c, a4, a4, b7)
	a = m.M
	if E == 0 {
		g = c
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		e = E
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 == 0 {
		bb = E
		bc = c
		goto A
	}
	e = E
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if F == 0 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if G == 0 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto o
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if H == 0 {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if I == 0 {
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bj {
		goto q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bk
	if bk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if J == 0 {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		goto r
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bm
	if bm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	K = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if K == 0 {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto s
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bo
	if bo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	L = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if L == 0 {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		goto t
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if N == 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < br {
		goto u
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bs
	if bs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	O = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if O == 0 {
		h = e
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		h = e
		goto c
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bu
	if bu != 0 {
		h = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	h = e
	goto c
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if t == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
v:
	s = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if s != 0 {
		goto E
	}
	at = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at + 44503
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bX
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, at+113406, b+48)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r + 44503
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r + 30144
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, r+122397, b+64)
	a = m.M
	goto a
w:
	if l2 != 2 {
		goto D
	}
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 44503
	bM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, U+113406, b)
	a = m.M
	goto a
x:
	bw = m.G1
	bx = Fn3632(m, l3, l1+l2<<2, b+96, b+144, l2, Q, bw+44503)
	a = m.M
	if bx < 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aa != 0 {
		j = aa
		goto P
	}
	by = m.G61
	ab = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ab {
		goto Q
	}
	bz = m.G61
	*(*int32)(unsafe.Add(a, uint32(bz))) = ab + 1
Q:
	ac = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	j = ac
P:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ad != 0 {
		k = ad
		goto R
	}
	bA = m.G61
	ae = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ae {
		goto S
	}
	bB = m.G61
	*(*int32)(unsafe.Add(a, uint32(bB))) = ae + 1
S:
	af = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = af
	k = af
R:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ag != 0 {
		l = ag
		goto T
	}
	bC = m.G61
	ah = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ah {
		goto U
	}
	bD = m.G61
	*(*int32)(unsafe.Add(a, uint32(bD))) = ah + 1
U:
	ai = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ai
	l = ai
T:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aj != 0 {
		n = aj
		goto V
	}
	bE = m.G61
	ak = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ak {
		goto W
	}
	bF = m.G61
	*(*int32)(unsafe.Add(a, uint32(bF))) = ak + 1
W:
	al = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = al
	n = al
V:
	am = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if am != 0 {
		o = am
		goto X
	}
	bG = m.G61
	an = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < an {
		goto Y
	}
	bH = m.G61
	*(*int32)(unsafe.Add(a, uint32(bH))) = an + 1
Y:
	ao = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ao
	o = ao
X:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ap != 0 {
		p = ap
		goto Z
	}
	bI = m.G61
	aq = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < aq {
		goto aa
	}
	bJ = m.G61
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aq + 1
aa:
	ar = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ar
	p = ar
Z:
	if 2 <= uint32(l2) {
		goto v
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if bK == 0 {
		as = l2
		goto B
	}
	T = l2 + 1
	if T == 2 {
		goto v
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b+144+T<<2)))
	if bL != 0 {
		goto v
	}
	as = T
	goto B
y:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < Z {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = Z + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = S
	goto x
C:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Y {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = Y + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
	goto y
A:
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	e = bb
	goto d
m:
	a7 = m.G1
	Fn3437(m, a7+44436, 102, a7+976)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		e = 0
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	ba = 0
	if a9 != 0 {
		e = ba
		goto d
	}
	bb = ba
	bc = g
	goto A
z:
	b3 = *(*int32)(unsafe.Add(a, uint32(C)+152))
	aR = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, C, 0)
	a = m.M
	if aR != 0 {
		c = aR
		goto F
	}
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		g = aS
		goto m
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	g = aU
	goto m
}
func Fn3649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bv, b, f, Q, R, Y, S, Z, bw, bx, aa, by, ab, bz, ac int32
	var j, ad, bA, ae, bB, af, k, ag, bC, ah, bD, ai, l, aj, bE, ak int32
	var bF, al, n, am, bG, an, bH, ao, o, ap, bI, aq, bJ, ar, p, bK int32
	var T, bL, U, bM, bN, bO, bP, q, bQ, bR, bS, as, r, bT, bU, bV int32
	var s, at, bW, bX, bY, bZ, b0, t, au, av, u, aw, ax, v, ay, az int32
	var w, aA, aB, x, aC, aD, y, aE, aF, z, aG, aH, A, aI, aJ, B int32
	var aK, aL, aM, aN, C, V, W, aO, b1, aP, aQ, d, b2, b3, aR, aS int32
	var aT, aU, c, aV, aW, aX, aY, aZ, a0, a1, a2, a3, b4, D, b5, b6 int32
	var a4, b7, E, a5, a6, g, a7, a8, a9, ba, bb, bc, e, F, bd, be int32
	var G, bf, bg, H, bh, bi, I, bj, bk, J, bl, bm, K, bn, bo, L int32
	var bp, bq, N, br, bs, O, bt, bu, h int32
	var P, b8, b9, ca, cb, cc, i int64
	_, _, _, _, _ = bP, bS, bV, b0, b2
	X = 0
	bv = m.G0
	b = bv - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = X
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	f = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cc
	if l3 == X {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto a
	}
	if Q == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 44503
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 30144
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, q+122397, b+16)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if u == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if v == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if w == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if x == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if y == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+168))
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
	A = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if A == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if B == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	aM = m.G1
	Fn3437(m, aM+44436, 118, aM+976)
	a = m.M
	h = 0
c:
	m.G0 = b + 192
	return h
E:
	aN = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[80])))
	V = *(*int32)(unsafe.Add(a, uint32(b)+148))
	W = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[81])))
	if aO < 1 {
		goto z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if b1 != 44 {
		goto z
	}
	aP = m.G1
	aQ = aO + -1
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[81]))) = aQ
	d = *(*int32)(unsafe.Add(a, uint32(aP+914116+aQ<<2)+1988))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	b2 = m.Env.PyObject_Init(m, d, C)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
F:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = W
	aV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aV {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aV + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	aW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aW {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aW + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aX + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aY + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a0 + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a1 + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = o
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a2 + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a3 + 1
O:
	b4 = m.G2
	D = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[76])))
	b6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[82])))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[78])))
	b7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[79])))
	E = Fn3643(m, b5, b4+2098, b6, c, a4, a4, b7)
	a = m.M
	if E == 0 {
		g = c
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		e = E
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 == 0 {
		bb = E
		bc = c
		goto A
	}
	e = E
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if F == 0 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if G == 0 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto o
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if H == 0 {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if I == 0 {
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bj {
		goto q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bk
	if bk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if J == 0 {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		goto r
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bm
	if bm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	K = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if K == 0 {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto s
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bo
	if bo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	L = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if L == 0 {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		goto t
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if N == 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < br {
		goto u
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bs
	if bs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	O = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if O == 0 {
		h = e
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		h = e
		goto c
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bu
	if bu != 0 {
		h = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	h = e
	goto c
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if t == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
v:
	s = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if s != 0 {
		goto E
	}
	at = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at + 44503
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bX
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, at+113406, b+48)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r + 44503
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r + 30144
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, r+122397, b+64)
	a = m.M
	goto a
w:
	if l2 != 2 {
		goto D
	}
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 44503
	bM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, U+113406, b)
	a = m.M
	goto a
x:
	bw = m.G1
	bx = Fn3632(m, l3, l1+l2<<2, b+96, b+144, l2, Q, bw+44503)
	a = m.M
	if bx < 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aa != 0 {
		j = aa
		goto P
	}
	by = m.G61
	ab = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ab {
		goto Q
	}
	bz = m.G61
	*(*int32)(unsafe.Add(a, uint32(bz))) = ab + 1
Q:
	ac = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	j = ac
P:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ad != 0 {
		k = ad
		goto R
	}
	bA = m.G61
	ae = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ae {
		goto S
	}
	bB = m.G61
	*(*int32)(unsafe.Add(a, uint32(bB))) = ae + 1
S:
	af = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = af
	k = af
R:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ag != 0 {
		l = ag
		goto T
	}
	bC = m.G61
	ah = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ah {
		goto U
	}
	bD = m.G61
	*(*int32)(unsafe.Add(a, uint32(bD))) = ah + 1
U:
	ai = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ai
	l = ai
T:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aj != 0 {
		n = aj
		goto V
	}
	bE = m.G61
	ak = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ak {
		goto W
	}
	bF = m.G61
	*(*int32)(unsafe.Add(a, uint32(bF))) = ak + 1
W:
	al = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = al
	n = al
V:
	am = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if am != 0 {
		o = am
		goto X
	}
	bG = m.G61
	an = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < an {
		goto Y
	}
	bH = m.G61
	*(*int32)(unsafe.Add(a, uint32(bH))) = an + 1
Y:
	ao = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ao
	o = ao
X:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ap != 0 {
		p = ap
		goto Z
	}
	bI = m.G61
	aq = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < aq {
		goto aa
	}
	bJ = m.G61
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aq + 1
aa:
	ar = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ar
	p = ar
Z:
	if 2 <= uint32(l2) {
		goto v
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if bK == 0 {
		as = l2
		goto B
	}
	T = l2 + 1
	if T == 2 {
		goto v
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b+144+T<<2)))
	if bL != 0 {
		goto v
	}
	as = T
	goto B
y:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < Z {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = Z + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = S
	goto x
C:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Y {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = Y + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
	goto y
A:
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	e = bb
	goto d
m:
	a7 = m.G1
	Fn3437(m, a7+44436, 118, a7+976)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		e = 0
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	ba = 0
	if a9 != 0 {
		e = ba
		goto d
	}
	bb = ba
	bc = g
	goto A
z:
	b3 = *(*int32)(unsafe.Add(a, uint32(C)+152))
	aR = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, C, 0)
	a = m.M
	if aR != 0 {
		c = aR
		goto F
	}
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		g = aS
		goto m
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	g = aU
	goto m
}
func Fn4279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 34951
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30144
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+122397, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn3995(m, aq+34912, 363, aq+2258)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 34951
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30144
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+122397, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[85])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[86])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[86]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+917876+T<<2)+2604))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	p = Fn4219(m, aK, aJ+2450, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn4207(m, l3, F, b+56, b+72, l2, l, az+34951)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn4207(m, l3, F, b+56, b+72, l2, l, au+34951)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn3995(m, ac+34912, 363, ac+2258)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn4882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, bM, b, bN, bO, ah, bP, bQ, bR, ai, bS, I, bT, v, aj, ak int32
	var bU, bV, bW, al, n, bX, bY, J, K, am, an, ao, ap, aq, w, ar int32
	var r, as, l, at, au, av, aw, L, ax, ay, bZ, b0, c, az, N, aA int32
	var aB, aC, b1, O, b2, b3, b4, b5, b6, b7, aD, aE, b8, aF, aG, aH int32
	var aI, b9, ca, cb, cc, aJ, cd, ce, C, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, cq, cr, f, cs, P, ct, cu, cv, cw, cx, Q, aK int32
	var aL, cy, cz, cA, cB, cC, cD, R, aM, aN, d, cE, aO, cF, cG, cH int32
	var cI, cJ, cK, aP, aQ, cL, aR, aS, x, aT, aU, cM, aV, cN, aW, aX int32
	var cO, cP, D, aY, aZ, E, F, e, a0, a1, S, a2, a3, a4, a5, cQ int32
	var G, a6, a7, s, cR, y, T, cS, g, cT, h, cU, cV, cW, cX, a8 int32
	var cY, a9, U, ba, V, W, bb, bc, X, bd, cZ, z, be, Y, Z, bf int32
	var c0, bg, aa, t, c1, c2, c3, H, ab, bh, ac, bi, c4, bj, ad, bk int32
	var c5, bl, A, ae, c6, af, c7, i, bm, bn, c8, bo, j, bp, k, bq int32
	var br, bs, bt, B, bu, bv, bw, bx, o, p, q, by, bz, bA, bB, bC int32
	var bD, bE, c9, da, u, bF, bG, db, dc, bH, bI, bJ, bK, dd, bL int32
	_, _ = cr, cx
	ag = 0
	bM = m.G0
	b = bM - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bN {
	case 0:
		goto L
	case 1:
		goto M
	default:
		bL = ag
	}
N:
	m.G0 = b + 48
	return bL
v:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bL = dd
	goto N
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4787(m, l0)
	a = m.M
	goto v
b:
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cR == 0 {
		goto h
	}
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(y)+88))
	if T != 0 {
		goto O
	}
	g = 0
P:
	cT = m.G22
	h = *(*int32)(unsafe.Add(a, uint32(cT)))
	if g == h {
		i = T
		goto Q
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+84))
	if -1 < cV {
		goto k
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if cW&64 == 0 {
		goto k
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cX)+84))
	if -1 < a8 {
		goto w
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if cY&64 == 0 {
		goto w
	}
	a9 = 1
	if g == h {
		z = a9
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if U == 0 {
		goto R
	}
	ba = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if 1 <= ba {
		goto S
	}
	be = 0
T:
	af = be
x:
	if af == 0 {
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(y)+88))
	i = c7
Q:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = bm
	if i != 0 {
		goto U
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)+92))
	c8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	o = c8
	p = bm
	q = bo
e:
	if o == 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto l
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if p == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bE + 50327
	c9 = m.G6
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	u = m.Env.PyObject_CallFunction(m, da, bE+30144, b)
	a = m.M
	if u != 0 {
		goto V
	}
	if i == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	if bG == 0 {
		bJ = i
		goto y
	}
c:
	bK = m.G1
	Fn4778(m, bK+89513, s, bK+2419)
	a = m.M
	goto h
W:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto v
i:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		goto h
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a5 + 1
	goto h
p:
	bX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bY = m.G43
	if bX == bY {
		goto X
	}
	aq = b + 40
	w = n
	ar = -2147483648
	r = 0
Y:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	l = Fn4803(m, w, aq, ar)
	a = m.M
	if r == as {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	L = 82
	if l == 0 {
		s = L
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ax + 1
Z:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ay
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	c = m.Env.PyObject_VectorcallMethod(m, b0, b+36, int32(-2147483647), ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto r
	}
	N = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		aB = N
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA
aa:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if c == 0 {
		s = L
		goto b
	}
	b1 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[93])))
	if O != b2 {
		goto ab
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b3 == 0 {
		goto ac
	}
	b4 = m.G1
	b5 = m.G6
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+3531)
	a = m.M
	e = -1
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if e == 1 {
		goto W
	}
	if e != 0 {
		s = L
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto i
s:
	s = 82
	goto b
M:
	if l2 != 0 {
		goto i
	}
	goto s
L:
	bO = m.G5
	if l2 == bO {
		goto ad
	}
	ah = 80
	if l2 == 0 {
		s = ah
		goto b
	}
	bP = m.G1
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.Env.PyErr_SetString(m, bR, bP+77816)
	a = m.M
	s = ah
	goto b
ad:
	ai = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[94])))
	I = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[95])))
	bT = *(*int32)(unsafe.Add(a, uint32(I)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bS, I, bT)
	a = m.M
	if v == 0 {
		goto ae
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		n = v
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aj + 1
	n = v
	goto p
ae:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto af
	}
	bU = m.G11
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, ak, bV)
	a = m.M
	if bW == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	al = Fn4818(m, I)
	a = m.M
	if al != 0 {
		n = al
		goto p
	}
	goto s
X:
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	K = *(*int32)(unsafe.Add(a, uint32(n)+12))
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
ag:
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < an {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = an + 1
ah:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto B
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	aq = b + 36
	w = J
	ar = 1
	r = K
	goto Y
ab:
	aH = *(*int32)(unsafe.Add(a, uint32(O)+40))
	if aH == 0 {
		goto C
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI == 0 {
		goto C
	}
	b9 = m.T0[aI].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	f = b9
t:
	if f != 0 {
		goto ai
	}
	Fn4883(m, c)
	a = m.M
	e = -1
	goto a
ac:
	b7 = m.G5
	aD = Fn4792(m, c, b7, b+44)
	a = m.M
	if aD != 1 {
		e = aD
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
aj:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b8)+40))
	if aF == 0 {
		goto D
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if aG == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aG
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	e = 1
	goto a
j:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	e = F
	goto a
u:
	cE = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[93])))
	if aO != cF {
		goto ak
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cG == 0 {
		goto al
	}
	cH = m.G1
	cI = m.G6
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	m.Env.PyErr_SetString(m, cJ, cH+3531)
	a = m.M
	x = -1
E:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		e = x
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU == 0 {
		E = d
		F = x
		goto j
	}
	e = x
	goto a
C:
	ca = m.G64
	if O != ca {
		goto F
	}
	cb = m.Env.PyGen_GetCode(m, c)
	a = m.M
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+25)))
	if cc&1 == 0 {
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aJ {
		d = c
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
	d = c
	goto u
F:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[96])))
	C = m.Env.PyObject_VectorcallMethod(m, ce, b+36, int32(-2147483647), int32(0))
	a = m.M
	if C != 0 {
		f = C
		goto t
	}
	cf = m.G4
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_ExceptionMatches(m, cg)
	a = m.M
	if ch == 0 {
		f = C
		goto t
	}
	ci = m.G1
	cj = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[96])))
	cl = m.Env.PyObject_HasAttr(m, c, ck)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, cj)
	a = m.M
	if cl != 0 {
		f = C
		goto t
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cn
	co = m.G1
	cp = m.G10
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, co+50473, b+32)
	a = m.M
	e = -1
	goto a
ai:
	cs = m.Env.PyIter_Check(m, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cs != 0 {
		goto am
	}
	ct = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ct
	cu = m.G1
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, cu+122707, b+16)
	a = m.M
	Q = -1
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		e = Q
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL == 0 {
		E = f
		F = Q
		goto j
	}
	e = Q
	goto a
am:
	cy = m.G65
	cz = m.G1
	if P == cy {
		goto an
	}
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[93])))
	if P != cA {
		d = f
		goto u
	}
an:
	cB = m.G1
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	m.Env.PyErr_SetString(m, cD, cB+77943)
	a = m.M
	R = -1
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		e = R
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN == 0 {
		E = f
		F = R
		goto j
	}
	e = R
	goto a
ak:
	cM = *(*int32)(unsafe.Add(a, uint32(aO)+112))
	aV = m.T0[cM].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aV
	if aV == 0 {
		goto ao
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cN)+40))
	if aW == 0 {
		goto G
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if aX == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aX
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	e = 1
	goto a
al:
	cK = m.G5
	aP = Fn4792(m, d, cK, b+44)
	a = m.M
	if aP != 1 {
		x = aP
		goto E
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ + 1
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cL)+40))
	if aR == 0 {
		goto H
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if aS == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aS
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	x = 1
	goto E
ao:
	cO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cP = Fn4808(m, cO, b+44)
	a = m.M
	if cP != 0 {
		goto aq
	}
	D = 0
ar:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		e = D
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		e = D
		goto a
	}
	E = d
	F = D
	goto j
aq:
	D = -1
	goto ar
O:
	cS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	g = cS
	goto P
k:
	c6 = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	af = c6
	goto x
w:
	if a8&67108864 == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= Y {
		goto as
	}
	ae = 0
I:
	af = ae
	goto x
d:
	be = z
	goto T
R:
	X = g
at:
	if X == 0 {
		goto au
	}
	bd = *(*int32)(unsafe.Add(a, uint32(X)+128))
	if bd != h {
		X = bd
		goto at
	}
	z = a9
	goto d
S:
	V = U + 16
	W = ba + -1
av:
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	bc = base.B2i32(bb == h)
	if bb == h {
		z = bc
		goto d
	}
	if W != 0 {
		V = V + 4
		W = W + -1
		goto av
	}
	z = bc
	goto d
au:
	cZ = m.G14
	z = base.B2i32(h == cZ)
	goto d
as:
	Z = h + 16
	bf = Y
aw:
	c0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if g == c0 {
		goto ax
	}
	bg = bf + -1
	if bg != 0 {
		Z = Z + 4
		bf = bg
		goto aw
	}
	aa = 0
ay:
	t = *(*int32)(unsafe.Add(a, uint32(h+16+aa<<2)))
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+84))
	if -1 < c2 {
		goto f
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if c3&64 == 0 {
		goto f
	}
	H = 1
	if g == t {
		A = H
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if ab == 0 {
		goto az
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if bh < 1 {
		goto f
	}
	ac = ab + 16
	bi = bh
aA:
	c4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if c4 == t {
		A = H
		goto g
	}
	bj = bi + -1
	if bj == 0 {
		goto f
	}
	ac = ac + 4
	bi = bj
	goto aA
ax:
	ae = 1
	goto I
g:
	ae = A
	goto I
aB:
	A = 0
	goto g
f:
	bl = aa + 1
	if bl != Y {
		aa = bl
		goto ay
	}
	goto aB
az:
	ad = g
aC:
	if ad == 0 {
		goto aD
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ad)+128))
	if bk != t {
		ad = bk
		goto aC
	}
	A = H
	goto g
aD:
	c5 = m.G14
	if t == c5 {
		A = H
		goto g
	}
	goto f
U:
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bp + 1
aE:
	k = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	if k == 0 {
		goto J
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bq + 1
J:
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < br {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = br + 1
aF:
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bs + 1
aG:
	bt = *(*int32)(unsafe.Add(a, uint32(y)+92))
	B = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = i
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	if k == 0 {
		o = B
		p = j
		q = 0
		goto e
	}
aH:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		o = B
		p = j
		q = k
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		o = B
		p = j
		q = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = B
	p = j
	q = k
	goto e
K:
	if k != 0 {
		goto aH
	}
	o = B
	p = j
	q = 0
	goto e
y:
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto c
V:
	m.Env.PyException_SetCause(m, u, i)
	a = m.M
	db = m.G6
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	m.Env.PyErr_SetObject(m, dc, u)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bH {
		goto c
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bI
	if bI != 0 {
		goto c
	}
	bJ = u
	goto y
}
func Fn7136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, bF, b, c, bG, bH, al, bI, bJ, bK, am, an, bL, T, bM, v int32
	var ao, ap, bN, bO, bP, aq, k, w, ar, x, bQ, as, bR, bS, bT, bU int32
	var bV, at, au, av, aw, j, bW, bX, U, V, ax, ay, az, aA, aB, y int32
	var aC, r, bY, g, aD, aE, aF, aG, bZ, p, b0, aH, aI, aJ, aK, b1 int32
	var b2, b3, b4, b5, aL, b6, W, G, aM, H, I, J, aN, aO, aP, X int32
	var Y, f, Z, h, K, aQ, s, z, aR, aS, aT, b7, b8, b9, aa, aU int32
	var ca, l, cb, cc, L, aV, aW, aX, A, cd, aY, ce, cf, cg, ch, ci int32
	var B, C, aZ, a0, ab, ac, a1, a2, n, q, N, O, cj, D, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, ck, P, bb, bc, cl, cm, cn, co, bd, ad int32
	var be, bf, ae, bg, cp, bh, cq, bi, Q, R, S, bj, bk, d, e, bl int32
	var bm, t, bn, bo, cr, af, cs, ct, o, cu, cv, ag, ah, bp, bq, br int32
	var bs, bt, E, bu, ai, F, bv, bw, bx, by, bz, aj, bA, bB, bC, bD int32
	var cw, i, cx, bE, cy, ak int32
	_ = b5
	u = 0
	bF = m.G0
	b = bF - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bG {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	default:
		ak = u
	}
p:
	m.G0 = b + 16
	return ak
d:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ak = cy
	goto p
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6845(m, l0)
	a = m.M
	goto d
b:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cx == 0 {
		goto e
	}
	Fn7095(m, 1)
	a = m.M
	bE = m.G1
	Fn6832(m, bE+79319, i, bE+1435)
	a = m.M
	goto e
K:
	Fn6856(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto d
c:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		goto e
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = bD + 1
	goto e
f:
	m.Env.PyErr_Clear(m)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cr != 0 {
		goto c
	}
	af = 318
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[97])))
	o = Fn6822(m, ct)
	a = m.M
	if o == 0 {
		i = af
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cv = m.G43
	if cu == cv {
		goto L
	}
	bt = b + 8
	E = o
	bu = -2147483648
	ai = 0
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	F = Fn6824(m, E, bt, bu)
	a = m.M
	Fn6787(m, ai)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bv {
		goto r
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bw
	if bw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	if F == 0 {
		i = af
		goto b
	}
	bx = Fn7091(m, l0, F, b+12)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto s
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	if bx == 1 {
		goto K
	}
	if bx != 0 {
		i = af
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bA {
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bB
	if bB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto c
a:
	if e == 0 {
		i = d
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		i = d
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		i = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = d
	goto b
t:
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bj {
		d = R
		e = S
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bk
	if bk != 0 {
		d = R
		e = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	d = R
	e = S
	goto a
i:
	h = X
	K = Y
	aQ = Z
j:
	switch K {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	cl = m.G31
	if h == cl {
		goto u
	}
	cm = m.G30
	if h == cm {
		goto u
	}
	cn = m.G5
	if h != cn {
		goto P
	}
u:
	co = m.G31
	ad = base.B2i32(h == co)
Q:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto v
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if ad != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bg {
		bh = ae
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bg + 1
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bh = cp
T:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	Fn6856(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	cq = Fn7113(m, bh)
	a = m.M
	ak = cq
	goto p
w:
	X = aN
	Y = 0
	f = aO
	Z = aP
	goto i
g:
	aN = H
	aO = I
	aP = J
	goto w
k:
	bW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bX = m.G43
	if bW == bX {
		goto U
	}
	aB = b + 8
	y = j
	aC = -2147483647
	r = 0
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	bY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bY
	g = Fn6824(m, y, aB, aC)
	a = m.M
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
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	if g != 0 {
		goto W
	}
	i = 309
	goto b
X:
	X = l2
	Y = 1
	f = k
	Z = u
	goto i
J:
	if l2 != 0 {
		goto c
	}
	i = 318
	goto b
I:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		H = l2
		I = aw
		J = u
		goto g
	}
	d = 315
	e = aw
	goto a
H:
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		goto Y
	}
	d = 310
	e = au
	goto a
G:
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		goto Z
	}
	w = 309
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ar == 0 {
		d = w
		e = k
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if x == 0 {
		d = w
		e = k
		goto a
	}
	bQ = m.G63
	as = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if x == as {
		t = k
		goto f
	}
	bR = m.G22
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.G29
	if x == bS {
		d = w
		e = k
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if x == bU {
		d = w
		e = k
		goto a
	}
	bV = Fn6869(m, x, as)
	a = m.M
	if bV == 0 {
		d = w
		e = k
		goto a
	}
	t = k
	goto f
F:
	bH = m.G5
	if l2 == bH {
		goto aa
	}
	al = 302
	if l2 == 0 {
		i = al
		goto b
	}
	bI = m.G1
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.Env.PyErr_SetString(m, bK, bI+34095)
	a = m.M
	i = al
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	am = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = am
	an = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[98])))
	T = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[99])))
	bM = *(*int32)(unsafe.Add(a, uint32(T)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bL, T, bM)
	a = m.M
	if v == am {
		goto ab
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		j = v
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ao + 1
	j = v
	goto k
ab:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto y
	}
	bN = m.G11
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, ap, bO)
	a = m.M
	if bP != 0 {
		goto ac
	}
	i = 309
	goto b
y:
	aq = Fn6835(m, T)
	a = m.M
	if aq != 0 {
		j = aq
		goto k
	}
	i = 309
	goto b
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
Z:
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = at + 1
ad:
	goto X
Y:
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = av + 1
ae:
	X = l2
	Y = 2
	f = au
	Z = u
	goto i
U:
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ax + 1
af:
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
ag:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aB = b + 4
	y = U
	aC = 2
	r = V
	goto V
W:
	bZ = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[100])))
	if p != b0 {
		goto ah
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if aH <= 1073741823 {
		goto ai
	}
	aN = g
	aO = g
	aP = p
	goto w
A:
	if 1073741823 < W {
		H = g
		I = G
		J = p
		goto g
	}
	aM = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		H = g
		I = G
		J = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	H = g
	I = G
	J = p
	goto g
ah:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if aJ == 0 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if aK != 0 {
		goto ak
	}
aj:
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b1
	b2 = m.G1
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, b2+30007, b)
	a = m.M
al:
	Q = g
	R = 309
	S = 0
	goto t
ai:
	aI = aH + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	W = aI
	G = g
	goto A
am:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	W = b6
	G = aL
	goto A
ak:
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if aL != 0 {
		goto am
	}
	goto al
an:
	h = ck
	K = 2
	goto j
R:
	K = 0
	aQ = ad
	goto j
ao:
	bi = 310
	if h == 0 {
		d = bi
		e = f
		goto a
	}
	Q = h
	R = bi
	S = f
	goto t
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cj
	D = Fn6824(m, q, O, N)
	a = m.M
	if n == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	a7 = 310
	if D == 0 {
		d = a7
		e = f
		goto a
	}
	a8 = Fn7091(m, l0, D, b+12)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto C
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	if a8 == 1 {
		goto ap
	}
	if a8 != 0 {
		d = a7
		e = f
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto an
aq:
	B = *(*int32)(unsafe.Add(a, uint32(l)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ + 1
ar:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a0 + 1
as:
	ab = 2
	ac = b + 4
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		n = C
		q = B
		N = ab
		O = ac
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		n = C
		q = B
		N = ab
		O = ac
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = C
	q = B
	N = ab
	O = ac
	goto h
at:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aX == 0 {
		d = s
		e = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if A == 0 {
		d = s
		e = f
		goto a
	}
	cd = m.G63
	aY = *(*int32)(unsafe.Add(a, uint32(cd)))
	if A == aY {
		t = f
		goto f
	}
	ce = m.G22
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.G29
	if A == cf {
		d = s
		e = f
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if A == ch {
		d = s
		e = f
		goto a
	}
	ci = Fn6869(m, A, aY)
	a = m.M
	if ci != 0 {
		t = f
		goto f
	}
	d = s
	e = f
	goto a
au:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto d
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	Fn6787(m, b8)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b9 == 0 {
		goto S
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aU {
		l = aa
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aU + 1
	ca = *(*int32)(unsafe.Add(a, uint32(c)+24))
	l = ca
av:
	cb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cc = m.G43
	if cb == cc {
		goto aq
	}
	n = 0
	q = l
	N = -2147483647
	O = b + 8
	goto h
N:
	s = 309
	z = Fn7112(m, f)
	a = m.M
	if z == 0 {
		d = s
		e = f
		goto a
	}
	aR = Fn7091(m, l0, z, b+12)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	if aR == 1 {
		goto au
	}
	if aR != 0 {
		goto at
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	h = b7
	K = 1
	goto j
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aQ
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bb {
		goto o
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bc
	if bc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto d
P:
	bd = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bd < 0 {
		goto ao
	}
	ad = bd
	goto Q
L:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bp {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bp + 1
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bq {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bq + 1
ax:
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto E
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	bt = b + 4
	E = ag
	bu = 1
	ai = ah
	goto M
}
func Fn7138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, bz, b, e, bA, bB, ai, bC, bD, bE, aj, ak, bF, Q, bG, t int32
	var al, am, bH, bI, bJ, an, k, u, ao, v, bK, ap, bL, bM, bN, bO int32
	var bP, aq, ar, as, at, j, bQ, bR, R, S, au, av, aw, ax, ay, w int32
	var q, az, bS, g, aA, aB, aC, aD, bT, T, bU, aE, aF, aG, aH, bV int32
	var bW, bX, bY, bZ, aI, b0, U, G, aJ, x, y, V, W, f, h, H int32
	var r, z, aK, aL, aM, b1, I, aN, aO, b2, X, aP, b3, l, b4, b5 int32
	var aQ, A, b6, aR, b7, b8, b9, ca, cb, B, C, aS, aT, Y, Z, aU int32
	var aV, n, p, J, K, cc, D, aW, aX, aY, aZ, a0, a1, a2, a3, cd int32
	var L, a4, a5, ce, cf, cg, ch, a6, a7, a8, a9, aa, ba, ci, bb, cj int32
	var bc, N, O, P, bd, be, c, d, bf, bg, s, bh, bi, ck, ab, cl int32
	var cm, o, cn, co, ac, ad, bj, bk, bl, bm, E, bn, bo, ae, F, bp int32
	var bq, br, bs, bt, af, bu, bv, bw, bx, cp, i, cq, by, cr, ag int32
	_ = bZ
	ah = 0
	bz = m.G0
	b = bz - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bA {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	default:
		ag = ah
	}
p:
	m.G0 = b + 16
	return ag
e:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = cr
	goto p
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6845(m, l0)
	a = m.M
	goto e
b:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cq == 0 {
		goto f
	}
	Fn7095(m, 1)
	a = m.M
	by = m.G1
	Fn6832(m, by+73726, i, by+1435)
	a = m.M
	goto f
J:
	Fn6856(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto e
c:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		goto f
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = bx + 1
	goto f
g:
	m.Env.PyErr_Clear(m)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	ck = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ck != 0 {
		goto c
	}
	ab = 333
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[97])))
	o = Fn6822(m, cm)
	a = m.M
	if o == 0 {
		i = ab
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	co = m.G43
	if cn == co {
		goto K
	}
	E = o
	bn = b + 8
	bo = -2147483648
	ae = 0
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	F = Fn6824(m, E, bn, bo)
	a = m.M
	Fn6787(m, ae)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		goto r
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	if F == 0 {
		i = ab
		goto b
	}
	br = Fn7091(m, l0, F, b+12)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bs {
		goto s
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bt
	if bt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	if br == 1 {
		goto J
	}
	if br != 0 {
		i = ab
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bu {
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bv
	if bv != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto c
a:
	if d == 0 {
		i = c
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		i = c
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		i = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = c
	goto b
t:
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bd {
		c = O
		d = P
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = be
	if be != 0 {
		c = O
		d = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	c = O
	d = P
	goto a
i:
	h = V
	H = W
j:
	switch H {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	ce = m.G31
	if h == ce {
		goto u
	}
	cf = m.G30
	if h == cf {
		goto u
	}
	cg = m.G5
	if h != cg {
		goto O
	}
u:
	ch = m.G31
	a7 = base.B2i32(h == ch)
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if a7 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ba {
		bb = aa
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ba + 1
	ci = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bb = ci
R:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = f
	Fn6856(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	cj = Fn7113(m, bb)
	a = m.M
	ag = cj
	goto p
d:
	V = x
	W = 0
	f = y
	goto i
k:
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bR = m.G43
	if bQ == bR {
		goto S
	}
	ay = b + 8
	w = j
	q = 0
	az = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	bS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bS
	g = Fn6824(m, w, ay, az)
	a = m.M
	if q == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if g != 0 {
		goto U
	}
	i = 327
	goto b
I:
	if l2 != 0 {
		goto c
	}
	i = 333
	goto b
H:
	at = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	if l2 != 0 {
		x = l2
		y = at
		goto d
	}
	c = 330
	d = at
	goto a
G:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	if l2 != 0 {
		goto V
	}
	c = 328
	d = ar
	goto a
F:
	k = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	if l2 != 0 {
		goto W
	}
	u = 327
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ao == 0 {
		c = u
		d = k
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if v == 0 {
		c = u
		d = k
		goto a
	}
	bK = m.G63
	ap = *(*int32)(unsafe.Add(a, uint32(bK)))
	if v == ap {
		s = k
		goto g
	}
	bL = m.G22
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.G29
	if v == bM {
		c = u
		d = k
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if v == bO {
		c = u
		d = k
		goto a
	}
	bP = Fn6869(m, v, ap)
	a = m.M
	if bP == 0 {
		c = u
		d = k
		goto a
	}
	s = k
	goto g
E:
	bB = m.G5
	if l2 == bB {
		goto X
	}
	ai = 321
	if l2 == 0 {
		i = ai
		goto b
	}
	bC = m.G1
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.Env.PyErr_SetString(m, bE, bC+34095)
	a = m.M
	i = ai
	goto b
X:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aj
	ak = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[98])))
	Q = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[99])))
	bG = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bF, Q, bG)
	a = m.M
	if t == aj {
		goto Y
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		j = t
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = al + 1
	j = t
	goto k
Y:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto x
	}
	bH = m.G11
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, am, bI)
	a = m.M
	if bJ != 0 {
		goto Z
	}
	i = 327
	goto b
x:
	an = Fn6835(m, Q)
	a = m.M
	if an != 0 {
		j = an
		goto k
	}
	i = 327
	goto b
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
W:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq + 1
aa:
	V = l2
	W = 1
	f = k
	goto i
V:
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = as + 1
ab:
	V = l2
	W = 2
	f = ar
	goto i
S:
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = au + 1
ac:
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = av + 1
ad:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto y
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	ay = b + 4
	w = R
	q = S
	az = 2
	goto T
U:
	bT = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[100])))
	if T != bU {
		goto ae
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if aE <= 1073741823 {
		goto af
	}
	x = g
	y = g
	goto d
z:
	if 1073741823 < U {
		x = g
		y = G
		goto d
	}
	aJ = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		x = g
		y = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	x = g
	y = G
	goto d
ae:
	aG = *(*int32)(unsafe.Add(a, uint32(T)+40))
	if aG == 0 {
		goto ag
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if aH != 0 {
		goto ah
	}
ag:
	bV = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	bW = m.G1
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, bW+30007, b)
	a = m.M
ai:
	N = g
	O = 327
	P = 0
	goto t
af:
	aF = aE + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	U = aF
	G = g
	goto z
aj:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	U = b0
	G = aI
	goto z
ah:
	aI = m.T0[aH].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if aI != 0 {
		goto aj
	}
	goto ai
ak:
	h = cd
	H = 2
	goto j
al:
	h = b1
	H = 1
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	cc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cc
	D = Fn6824(m, p, K, J)
	a = m.M
	if n == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	a0 = 328
	if D == 0 {
		c = a0
		d = f
		goto a
	}
	a1 = Fn7091(m, l0, D, b+12)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		goto B
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	if a1 == 1 {
		goto am
	}
	if a1 != 0 {
		c = a0
		d = f
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto ak
an:
	B = *(*int32)(unsafe.Add(a, uint32(l)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aS + 1
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aT + 1
ap:
	Y = 2
	Z = b + 4
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		n = C
		p = B
		J = Y
		K = Z
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		n = C
		p = B
		J = Y
		K = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = C
	p = B
	J = Y
	K = Z
	goto h
aq:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aQ == 0 {
		c = r
		d = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if A == 0 {
		c = r
		d = f
		goto a
	}
	b6 = m.G63
	aR = *(*int32)(unsafe.Add(a, uint32(b6)))
	if A == aR {
		s = f
		goto g
	}
	b7 = m.G22
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.G29
	if A == b8 {
		c = r
		d = f
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if A == ca {
		c = r
		d = f
		goto a
	}
	cb = Fn6869(m, A, aR)
	a = m.M
	if cb != 0 {
		s = f
		goto g
	}
	c = r
	d = f
	goto a
N:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	Fn6787(m, b2)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aP {
		l = X
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aP + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	l = b3
ar:
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b5 = m.G43
	if b4 == b5 {
		goto an
	}
	n = 0
	p = l
	J = -2147483647
	K = b + 8
	goto h
M:
	r = 327
	z = Fn7112(m, f)
	a = m.M
	if z == 0 {
		c = r
		d = f
		goto a
	}
	aK = Fn7091(m, l0, z, b+12)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto C
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	if aK == 1 {
		goto as
	}
	if aK != 0 {
		goto aq
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto al
as:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = f
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
am:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = f
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a4 {
		goto o
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a5
	if a5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto e
Q:
	H = 0
	goto j
at:
	bc = 328
	if h == 0 {
		c = bc
		d = f
		goto a
	}
	N = h
	O = bc
	P = f
	goto t
O:
	a6 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if a6 < 0 {
		goto at
	}
	a7 = a6
	goto P
K:
	ac = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bj {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bj + 1
au:
	bk = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bk {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bk + 1
av:
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bl {
		goto D
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	if bm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	E = ac
	bn = b + 4
	bo = 1
	ae = ad
	goto L
}
func Fn7336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, bI, b, bJ, B, ar, Q, as, bK, bL, bM, bN, bO, C, bP, bQ int32
	var bR, R, at, S, au, bS, T, bT, w, av, D, bU, bV, bW, aw, bX int32
	var bY, bZ, ax, U, f, b0, b1, E, F, ay, az, aA, aB, s, aC, x int32
	var aD, aE, g, aF, aG, V, aH, aI, aJ, W, X, aK, b2, aL, b3, aM int32
	var b4, b5, c, Y, aN, aO, t, b6, Z, l, b7, aP, aa, aQ, ab, aR int32
	var b8, n, G, o, aS, b9, ac, ca, y, aT, aU, cb, cc, cd, aV, ad int32
	var aW, e, aX, aY, aZ, a0, ce, cf, cg, ch, p, a1, a2, a3, H, ae int32
	var a4, a5, a6, a7, I, a8, a9, af, z, ci, cj, ck, ba, ag, d, bb int32
	var cl, cm, u, cn, bc, bd, be, ah, bf, bg, ai, bh, bi, aj, bj, bk int32
	var ak, bl, bm, bn, al, am, an, J, h, v, ao, K, bo, bp, L, bq int32
	var br, N, bs, bt, bu, bv, bw, bx, by, ap, i, j, k, bz, bA, q int32
	var r, bB, bC, O, bD, bE, P, bF, bG, bH, A int32
	var co int64
	_, _ = bR, bW
	aq = 0
	bI = m.G0
	b = bI - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	bJ = m.G1
	co = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = co
	if l3 == aq {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto q
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 23708
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 122975
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, D+122397, b)
	a = m.M
a:
	bH = m.G1
	Fn7208(m, bH+23686, 151, bH+2326)
	a = m.M
	A = 0
c:
	m.G0 = b + 80
	return A
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bG
	if bG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto a
d:
	if q == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	if bC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if O == 0 {
		A = r
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		A = r
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bE
	if bE != 0 {
		A = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	A = r
	goto c
b:
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		q = j
		r = k
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		q = j
		r = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	q = j
	r = k
	goto d
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bo {
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	if h == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if v == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	by = m.G1
	Fn7208(m, by+23686, ao, by+2326)
	a = m.M
	ap = 0
	if J == ap {
		q = h
		r = ap
		goto d
	}
	i = J
	j = h
	k = ap
	goto b
L:
	b2 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[102])))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aM == 0 {
		goto M
	}
	b4 = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, g, aL)
	a = m.M
	c = b4
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Y = 0
	if c == Y {
		J = Y
		h = Y
		v = V
		ao = aJ
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	Z = b6
O:
	l = *(*int32)(unsafe.Add(a, uint32(Z)))
	if l == 0 {
		goto P
	}
	b7 = m.G5
	if l != b7 {
		goto Q
	}
P:
	aP = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aP != 0 {
		Z = aP
		goto O
	}
	aa = 0
	n = aa
	G = aa
	o = aa
R:
	aS = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[103])))
	ac = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[104])))
	ca = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, b9, ac, ca)
	a = m.M
	if y == 0 {
		goto S
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aT + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	e = y
U:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+52))
	aZ = *(*int32)(unsafe.Add(a, uint32(aX)+56))
	if aZ == 0 {
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if a0 == 0 {
		goto t
	}
	ce = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	p = ce
u:
	if p != 0 {
		goto V
	}
	af = e
v:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	Fn7185(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	ci = m.G54
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = Fn7337(m, t, cj)
	a = m.M
	if ck != 0 {
		goto W
	}
	bn = 155
X:
	al = 0
	am = z
	an = bn
w:
	Fn7338(m, t, n, G, o)
	a = m.M
	J = c
	h = al
	v = am
	ao = an
	goto f
l:
	aK = 0
	J = aK
	h = aK
	v = W
	ao = X
	goto f
x:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b1 = m.G43
	if b0 == b1 {
		goto Y
	}
	s = 0
	aC = b + 60
	x = f
	aD = -2147483648
Z:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	g = Fn7199(m, x, aC, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	if s == aE {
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
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	aJ = 153
	if g != 0 {
		goto L
	}
	W = V
	X = aJ
	goto l
aa:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto z
	}
	bX = m.G11
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aw, bY)
	a = m.M
	if bZ != 0 {
		goto ab
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	W = ax
	X = 153
	goto l
n:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	au = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[103])))
	T = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[105])))
	bT = *(*int32)(unsafe.Add(a, uint32(T)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bS, T, bT)
	a = m.M
	if w == S {
		goto aa
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	f = w
	goto x
q:
	if l2 != 1 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	goto n
I:
	bM = m.G1
	bN = Fn7328(m, l3, ar, b+56, b+52, l2, B, bM+23708)
	a = m.M
	if bN < 0 {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bO != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 23708
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 122975
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, C+122397, b+32)
	a = m.M
	goto a
J:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	bK = m.G1
	bL = Fn7328(m, l3, ar, b+56, b+52, l2, B, bK+23708)
	a = m.M
	if 0 <= bL {
		goto n
	}
	goto r
z:
	U = Fn7211(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	if U != 0 {
		f = U
		goto x
	}
	W = 0
	X = 153
	goto l
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
Y:
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ay {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ay + 1
af:
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = az + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	s = E
	aC = b + 56
	x = F
	aD = 1
	goto Z
M:
	b5 = m.Env.PyObject_GetAttr(m, g, aL)
	a = m.M
	c = b5
	goto N
Q:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ + 1
ah:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aR + 1
ai:
	b8 = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	n = ab
	G = l
	o = b8
	goto R
S:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto B
	}
	cb = m.G11
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aU, cc)
	a = m.M
	if cd != 0 {
		goto aj
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	af = aV
	goto v
B:
	ad = Fn7211(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	aW = 0
	if ad == aW {
		af = aW
		goto v
	}
	e = ad
	goto U
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
t:
	if aY == 0 {
		goto ak
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if cf != 0 {
		cg = Fn7216(m, e, c)
		a = m.M
		p = cg
		goto u
	}
ak:
	ch = Fn7217(m, e, c)
	a = m.M
	p = ch
	goto u
V:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	H = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = G
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	if H == ae {
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto o
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	if n == 0 {
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	I = 0
	if o == 0 {
		i = c
		j = I
		k = p
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(a8 <= 1073741823) {
		i = c
		j = I
		k = p
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		i = c
		j = I
		k = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = c
	j = I
	k = p
	goto b
W:
	ba = m.G1
	Fn7208(m, ba+23686, 155, ba+2326)
	a = m.M
	Fn7318(m, t, b+76, b+68, b+72)
	a = m.M
	ag = 157
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		bn = ag
		goto X
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bb + 1
al:
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[104])))
	u = Fn7198(m, cm)
	a = m.M
	if u == 0 {
		al = d
		am = z
		an = ag
		goto w
	}
	cn = m.Env.PyObject_SetItem(m, u, c, d)
	a = m.M
	if !(0 <= cn) {
		al = d
		am = u
		an = ag
		goto w
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto E
	}
	ah = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		bg = ah
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf
am:
	*(*int32)(unsafe.Add(a, uint32(d))) = bg + 1
E:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bh {
		goto F
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bi
	if bi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn7338(m, t, n, G, o)
	a = m.M
	i = c
	j = d
	k = d
	goto b
}
func Fn9347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, b, Z, bz, x, aa, J, ab, K, ac, L, bA, bB, N, ad, O int32
	var ae, y, bC, bD, bE, P, bF, bG, af, Q, R, ag, bH, ah, ai, S int32
	var r, s, bI, bJ, bK, bL, aj, bM, ak, al, p, bN, am, bO, bP, c int32
	var an, bQ, bR, bS, bT, ao, ap, aq, ar, as, bU, T, bV, u, at, au int32
	var bW, bX, bY, av, aw, ax, ay, j, bZ, az, b0, aA, b1, b2, d, aB int32
	var aC, b3, aD, U, z, b4, b5, b6, aE, o, aF, b7, b8, b9, aG, k int32
	var aH, aI, ca, cb, V, W, aJ, aK, aL, aM, l, aN, g, aO, cc, cd int32
	var ce, q, aP, A, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, cf, a0 int32
	var cg, a1, ch, ci, f, a2, a3, cj, ck, B, a4, X, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, C, bd, be, D, Y, bf, bg, bh, n, h, i, bi int32
	var bj, bk, bl, bm, bn, e, bo, t, E, bp, bq, F, br, bs, v, G int32
	var cl, cm, cn, H, bt, bu, I, bv, bw, bx, w int32
	var co int64
	_, _ = bE, cn
	by = m.G0
	b = by - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	co = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto n
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 57825
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30144
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, y+122397, b)
	a = m.M
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bx = m.G1
	Fn8947(m, bx+57791, 566, bx+918)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 57825
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 30144
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, G+122397, b+32)
	a = m.M
	goto d
G:
	v = r + 2
	goto c
H:
	v = r + 3
	goto c
g:
	bM = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[108])))
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if am == 0 {
		goto I
	}
	bO = m.T0[am].(func(*base.Module, int32, int32) int32)(m, p, ak)
	a = m.M
	c = bO
J:
	an = 567
	if c == 0 {
		e = an
		goto a
	}
	bQ = m.G31
	if c == bQ {
		goto o
	}
	bR = m.G30
	if c == bR {
		goto o
	}
	bS = m.G5
	if c != bS {
		goto K
	}
o:
	bT = m.G31
	ap = base.B2i32(c == bT)
L:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if ap == 0 {
		goto h
	}
	as = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[109])))
	T = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[110])))
	bV = *(*int32)(unsafe.Add(a, uint32(T)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bU, T, bV)
	a = m.M
	if u == 0 {
		goto M
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		j = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
	j = u
q:
	bZ = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[111])))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aA == 0 {
		goto N
	}
	b1 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, j, az)
	a = m.M
	d = b1
O:
	if d != 0 {
		goto P
	}
	D = j
	Y = 568
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto r
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	if bg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	bh = 0
	if d == bh {
		e = Y
		goto a
	}
	n = d
	h = bh
	i = Y
b:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto s
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if h == 0 {
		e = i
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		e = i
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		e = i
		goto a
	}
	bm = h
	bn = i
R:
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	e = bn
a:
	bo = m.G1
	Fn8947(m, bo+57791, e, bo+918)
	a = m.M
	t = 0
t:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		goto j
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		w = t
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < br {
		w = t
		goto f
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bs
	if bs != 0 {
		w = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	w = t
	goto f
u:
	af = (2 - l2) & 3
	if af == 0 {
		S = l2
		goto S
	}
	Q = l2
	R = b + 56 + l2<<2
	ag = af
T:
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	if bH == 0 {
		v = Q
		goto c
	}
	ah = Q + 1
	ai = ag + -1
	if ai != 0 {
		Q = ah
		R = R + 4
		ag = ai
		goto T
	}
	S = ah
S:
	if uint32(l2+1) < 3 {
		goto g
	}
	r = S
	s = b + 56 + S<<2
U:
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	if bI == 0 {
		v = r
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bJ != 0 {
		goto V
	}
	v = r + 1
	goto c
D:
	P = 0
	bF = m.G1
	bG = Fn9245(m, l3, aa, b+64, P, b+56, l2, x, bF+57825, P)
	a = m.M
	if bG < P {
		goto d
	}
	goto u
m:
	if l2 != 2 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto g
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = 0
	bA = m.G1
	bB = Fn9245(m, l3, aa, b+64, L, b+56, l2, x, bA+57825, L)
	a = m.M
	if bB < L {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
E:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto n
V:
	bK = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bK == 0 {
		goto G
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bL == 0 {
		goto H
	}
	aj = r + 4
	if aj != 2 {
		r = aj
		s = s + 16
		goto U
	}
	goto g
I:
	bP = m.Env.PyObject_GetAttr(m, p, ak)
	a = m.M
	c = bP
	goto J
aa:
	C = 568
	if g == 0 {
		n = l
		h = k
		i = C
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		n = l
		h = k
		i = C
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		n = l
		h = k
		i = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = l
	h = k
	i = C
	goto b
h:
	cf = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[112])))
	cg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if a1 == 0 {
		goto ab
	}
	ch = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, p, a0)
	a = m.M
	f = ch
ac:
	a2 = 573
	if f == 0 {
		e = a2
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a3 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	B = m.Env.PyObject_VectorcallMethod(m, ck, b+64, int32(-2147483646), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto k
	}
	X = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		a6 = X
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5
ae:
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if B == 0 {
		e = a2
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		t = ba
		goto t
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	t = bc
	goto t
af:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		e = an
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	ay = 567
	if ax == 0 {
		bm = c
		bn = ay
		goto R
	}
	e = ay
	goto a
K:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ao < 0 {
		goto af
	}
	ap = ao
	goto L
M:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto w
	}
	bW = m.G11
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, au, bX)
	a = m.M
	if bY != 0 {
		goto ag
	}
	e = 568
	goto a
w:
	av = Fn8967(m, T)
	a = m.M
	if av != 0 {
		j = av
		goto q
	}
	e = 568
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
N:
	b2 = m.Env.PyObject_GetAttr(m, j, az)
	a = m.M
	d = b2
	goto O
P:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	b3 = m.G1
	aD = 569
	U = 0
	z = m.Env.PyObject_Repr(m, al)
	a = m.M
	if z == U {
		n = d
		h = U
		i = aD
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[114])))
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b6 = m.G17
	if b5 == b6 {
		o = z
		goto ah
	}
	aE = Fn9299(m, z, b4)
	a = m.M
	if aE == 0 {
		n = d
		h = U
		i = aD
		goto b
	}
	o = aE
ah:
	aF = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	k = Fn9300(m, b+84, 3, b9+74, aG<<25>>31+int32(uint32(aG)>>2)&7)
	a = m.M
	if k == 0 {
		D = o
		Y = 569
		goto Q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = m.G43
	if ca == cb {
		goto ai
	}
	l = d
	aN = b + 64 | 4
	g = 0
	aO = -2147483646
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	cc = m.G71
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cd
	ce = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[117])))
	if q == 0 {
		goto aa
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aP + 1
ak:
	A = m.Env.PyObject_Vectorcall(m, l, aN, aO, q)
	a = m.M
	if g == 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto A
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if A != 0 {
		goto al
	}
	e = 568
	goto a
ai:
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aJ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ + 1
am:
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aK {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aK + 1
an:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto C
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	l = V
	aN = b + 64
	g = W
	aO = 3
	goto aj
al:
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
	goto h
ab:
	ci = m.Env.PyObject_GetAttr(m, p, a0)
	a = m.M
	f = ci
	goto ac
}
func Fn9370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, bq, b, T, U, g, V, G, H, W, I, X, Y, Z, br, aa int32
	var bs, ab, bt, ac, bu, ad, q, ae, J, K, af, bv, ag, ah, L, j int32
	var k, bw, bx, by, bz, ai, N, aj, O, ak, bA, al, bB, am, r, c int32
	var an, ao, ap, bC, bD, s, aq, ar, t, bE, bF, bG, as, at, bH, au int32
	var bI, av, bJ, bK, e, bL, bM, bN, bO, aw, ax, ay, az, aA, aB, aC int32
	var bP, bQ, u, aD, aE, aF, aG, aH, aI, bR, bS, v, aJ, aK, aL, aM int32
	var aN, bT, bU, d, aO, aP, bV, aQ, bW, aR, bX, bY, f, bZ, b0, b1 int32
	var b2, aS, aT, aU, aV, b3, aW, b4, aX, b5, b6, i, b7, aY, aZ, a0 int32
	var a1, a2, a3, P, w, l, a4, a5, a6, Q, b8, R, S, x, a7, n int32
	var a8, h, y, a9, ba, z, bb, bc, A, bd, be, bf, bg, o, B, b9 int32
	var ca, cb, C, bh, bi, D, bj, bk, E, bl, bm, bn, bo, bp, p int32
	var cc, cd int64
	_, _ = bG, cb
	F = 0
	bq = m.G0
	b = bq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	T = 2
	if T < l2 {
		goto E
	}
	U = T
F:
	g = m.Env.PyTuple_FromArray(m, l1+8, U+-2)
	a = m.M
	if g == 0 {
		p = F
		goto c
	}
	V = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cd
	if l3 == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto p
	}
	if G == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
H:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
G:
	Y = 2
	if l2 < Y {
		goto K
	}
	Z = Y
L:
	br = m.G1
	aa = 0
	bs = Fn9245(m, l3, l1+l2<<2, b+80, 0, b+64, Z, G, br+48851, aa)
	a = m.M
	if bs < aa {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab != 0 {
		q = ab
		goto M
	}
	bt = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ac {
		goto N
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = ac + 1
N:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	q = ad
M:
	if 1 < l2 {
		r = q
		goto d
	}
	ae = (2 - l2) & 3
	if ae == 0 {
		L = l2
		goto O
	}
	J = b + 64 + l2<<2
	K = l2
	af = ae
P:
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	if bv == 0 {
		o = K
		goto e
	}
	ag = K + 1
	ah = af + -1
	if ah != 0 {
		J = J + 4
		K = ag
		af = ah
		goto P
	}
	L = ag
O:
	if uint32(l2+1) < 3 {
		r = q
		goto d
	}
	j = b + 64 + L<<2
	k = L
Q:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if bw == 0 {
		o = k
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bx != 0 {
		goto R
	}
	o = k + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 48851
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 30144
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, B+122397, b+32)
	a = m.M
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if C == 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto f
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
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
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		goto j
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	bp = m.G1
	Fn8947(m, bp+48817, 822, bp+918)
	a = m.M
	p = F
c:
	m.G0 = b + 96
	return p
E:
	U = l2
	goto F
S:
	o = k + 2
	goto e
T:
	o = k + 3
	goto e
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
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
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= bf {
		p = h
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		p = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	p = h
	goto c
b:
	a8 = m.G1
	Fn8947(m, a8+48817, n, a8+918)
	a = m.M
	h = 0
	goto a
U:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	bH = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[120])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if av == 0 {
		goto V
	}
	bJ = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	e = bJ
W:
	if e != 0 {
		goto X
	}
	n = 833
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 48851
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30144
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, t+122397, b)
	a = m.M
	goto f
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
Z:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bD, b+80, int32(-2147483647), ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if s != 0 {
		goto U
	}
	n = 832
	goto b
o:
	if l2 < 2 {
		goto Y
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	bA = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < al {
		goto ac
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = al + 1
ac:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	r = am
	goto d
K:
	Z = l2
	goto L
R:
	by = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if by == 0 {
		goto S
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bz == 0 {
		goto T
	}
	ai = k + 4
	if ai != 2 {
		j = j + 16
		k = ai
		goto Q
	}
	r = q
	goto d
V:
	bK = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	e = bK
	goto W
X:
	bL = m.G31
	if e == bL {
		goto t
	}
	bM = m.G30
	if e == bM {
		goto t
	}
	bN = m.G5
	if e != bN {
		goto ad
	}
t:
	bO = m.G31
	ay = base.B2i32(e == bO)
ae:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if ay == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + 1
af:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bQ, b+80, int32(-2147483647), aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if u != 0 {
		goto ag
	}
	n = 834
	goto b
w:
	if 1073741823 < R {
		h = x
		goto a
	}
	a7 = R + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a7
	if a7 != 0 {
		h = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	h = x
	goto a
x:
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = b8
	S = Q
	x = 0
	goto w
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	a6 = m.G1
	Fn8947(m, a6+48817, P, a6+918)
	a = m.M
	if w != 0 {
		Q = w
		goto x
	}
	h = 0
	goto a
ad:
	aw = 0
	ax = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aw <= ax {
		ay = ax
		goto ae
	}
	P = 833
	w = aw
	l = e
	goto n
g:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bU, b+80, int32(-2147483644), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if d != 0 {
		goto ai
	}
	n = 836
	goto b
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto A
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	aI = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bS, b+80, int32(-2147483645), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if v == 0 {
		n = 835
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto g
ai:
	bV = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[126])))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aR == 0 {
		goto ak
	}
	bX = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, d, aQ)
	a = m.M
	f = bX
al:
	if f != 0 {
		goto am
	}
	a2 = 837
an:
	a3 = m.G1
	Fn8947(m, a3+48817, a2, a3+918)
	a = m.M
	Q = d
	goto x
ak:
	bY = m.Env.PyObject_GetAttr(m, d, aQ)
	a = m.M
	f = bY
	goto al
am:
	bZ = m.G31
	if f == bZ {
		goto C
	}
	b0 = m.G30
	if f == b0 {
		goto C
	}
	b1 = m.G5
	if f != b1 {
		goto ao
	}
C:
	b2 = m.G31
	aT = base.B2i32(f == b2)
ap:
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
	if aT == 0 {
		goto h
	}
	b3 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[126])))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aX == 0 {
		goto aq
	}
	b5 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, d, aW)
	a = m.M
	i = b5
ar:
	if i != 0 {
		goto as
	}
	a2 = 838
	goto an
ao:
	aS = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aS {
		aT = aS
		goto ap
	}
	P = 837
	w = d
	l = f
	goto n
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0 <= 1073741823 {
		goto at
	}
	h = d
	goto a
aq:
	b6 = m.Env.PyObject_GetAttr(m, d, aW)
	a = m.M
	i = b6
	goto ar
as:
	b7 = Fn9325(m, i)
	a = m.M
	if !(0 <= b7) {
		P = 838
		w = d
		l = i
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto h
at:
	a1 = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	R = a1
	S = d
	x = d
	goto w
}
func Fn9441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ap, bW, b, c, bX, bY, aq, bZ, b0, b1, ar, as, at, au, b2, b3 int32
	var b4, b5, b6, b7, b8, d, av, b9, ca, aw, ax, K, ay, cb, az, T int32
	var aA, aB, y, cc, cd, ce, cf, U, aC, aD, aE, aF, cg, ch, ci, aG int32
	var L, aH, V, aI, aJ, W, aK, z, A, aL, aM, h, X, aN, aO, cj int32
	var Y, p, B, ck, cl, aP, aQ, aR, aS, aT, C, D, aU, cm, Z, cn int32
	var E, aV, aW, co, cp, cq, aX, aY, e, x, N, f, aZ, aa, a0, cr int32
	var a1, ab, a2, cs, a3, ac, a4, ct, a5, ad, a6, cu, a7, ae, a8, cv int32
	var a9, ba, bb, bc, bd, cw, cx, cy, cz, cA, cB, cC, i, cD, cE, be int32
	var bf, bg, cF, O, af, bh, q, r, bi, bj, bk, bl, cG, bm, cH, cI int32
	var ag, bn, cJ, cK, cL, cM, ah, bo, ai, bp, bq, br, bs, cN, aj, ak int32
	var bt, cO, bu, cP, s, bv, cQ, cR, cS, cT, cU, cV, cW, t, bw, cX int32
	var cY, F, bx, by, bz, bA, bB, bC, bD, bE, al, j, k, l, n, o int32
	var bF, bG, bH, bI, bJ, bK, bL, cZ, bM, bN, c0, c1, c2, am, an, ao int32
	var G, H, I, J, P, Q, R, S, bO, bP, u, v, w, bQ, bR, bS int32
	var bT, g, c3, bU, c4, bV int32
	_, _, _, _, _ = b6, cf, ci, cA, c2
	ap = 0
	bW = m.G0
	b = bW - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bX {
	case 0:
		goto F
	case 1:
		goto G
	default:
		bV = ap
	}
H:
	m.G0 = b + 112
	return bV
l:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bV = c4
	goto H
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8975(m, l0)
	a = m.M
	goto l
a:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c3 == 0 {
		goto c
	}
	bU = m.G1
	Fn9279(m)
	a = m.M
	Fn8947(m, bU+86347, g, bU+918)
	a = m.M
	goto c
d:
	if v == 0 {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bQ {
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bR
	if bR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	if w == 0 {
		g = u
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		g = u
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		g = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	g = u
	goto a
m:
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		u = Q
		v = R
		w = S
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bP
	if bP != 0 {
		u = Q
		v = R
		w = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	u = Q
	v = R
	w = S
	goto d
e:
	if G == 0 {
		u = H
		v = I
		w = J
		goto d
	}
	P = G
	Q = H
	R = I
	S = J
	goto m
h:
	G = am
	H = an
	I = ao
	J = 0
	goto e
n:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto o
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bK = 1523
	bL = 0
	cZ = Fn9329(m)
	a = m.M
	if cZ != 0 {
		am = p
		an = bK
		ao = bL
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	bM = m.G1
	if p != 0 {
		goto I
	}
	bN = 30144
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM + bN
	c0 = m.G25
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, bM+59132, b+64)
	a = m.M
	am = p
	an = bK
	ao = bL
	goto h
b:
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		G = j
		H = l
		I = n
		J = o
		goto e
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		G = j
		H = l
		I = n
		J = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	G = j
	H = l
	I = n
	J = o
	goto e
i:
	x = 1524
	N = 0
	f = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if f != 0 {
		goto K
	}
	aZ = 0
	j = aZ
	k = e
	l = x
	n = aZ
	o = N
	goto b
G:
	if l2 != 0 {
		goto L
	}
	g = 1529
	goto a
F:
	bY = m.G5
	if l2 == bY {
		goto M
	}
	aq = 1520
	if l2 == 0 {
		g = aq
		goto a
	}
	bZ = m.G1
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	m.Env.PyErr_SetString(m, b1, bZ+77816)
	a = m.M
	g = aq
	goto a
M:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+56))
	if at == 0 {
		goto N
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if au != 0 {
		goto O
	}
N:
	b2 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	b3 = m.G1
	b4 = m.G10
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, b3+81188, b)
	a = m.M
	g = 1523
	goto a
O:
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[127])))
	d = m.T0[au].(func(*base.Module, int32, int32) int32)(m, ar, b8)
	a = m.M
	if d == 0 {
		g = 1523
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b9 = m.G21
	if av == b9 {
		goto P
	}
	ca = m.G20
	if av != ca {
		goto Q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aw != 2 {
		y = aw
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ay {
		az = ax
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ay + 1
	cb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = cb
R:
	T = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if aA <= 1073741823 {
		aJ = K
		W = T
		aK = aA
		goto q
	}
	z = K
	A = T
r:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		C = z
		D = A
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM == 0 {
		aR = z
		aS = d
		aT = A
		goto s
	}
	C = z
	D = A
f:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	aU = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[109])))
	Z = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[128])))
	cn = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cm, Z, cn)
	a = m.M
	if E == 0 {
		goto S
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		e = E
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aV + 1
	e = E
	goto i
s:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	C = aR
	D = aT
	goto f
T:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	cj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(cj)+112))
	p = m.T0[Y].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if p != 0 {
		goto U
	}
	bH = 0
	goto n
u:
	X = 0
	j = X
	k = d
	l = 1523
	n = X
	o = X
	goto b
Q:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto T
	}
	goto u
q:
	*(*int32)(unsafe.Add(a, uint32(W))) = aK + 1
	z = aJ
	A = W
	goto r
V:
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aH {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aH + 1
W:
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741824 <= aI {
		z = L
		A = V
		goto r
	}
	aJ = L
	W = V
	aK = aI
	goto q
p:
	if y < 3 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	cc = m.G1
	cd = m.G25
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, cc+122481, b+32)
	a = m.M
	goto u
P:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aB == 2 {
		goto V
	}
	y = aB
	goto p
X:
	U = 0
	aC = 1523
	if !(U <= y) {
		aD = 0
		j = U
		k = d
		l = aC
		n = aD
		o = aD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	aE = m.G1
	if y == 1 {
		goto Y
	}
	aF = 30144
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE + aF
	cg = m.G25
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, aE+59132, b+48)
	a = m.M
	aG = 0
	j = U
	k = d
	l = aC
	n = aG
	o = aG
	goto b
Y:
	aF = 122975
	goto Z
U:
	B = m.T0[Y].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if B == 0 {
		bH = 1
		goto n
	}
	ck = m.T0[Y].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	cl = Fn9332(m, ck, 2)
	a = m.M
	if !(0 <= cl) {
		P = p
		Q = 1523
		R = B
		S = h
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		C = p
		D = B
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		C = p
		D = B
		goto f
	}
	aR = p
	aS = h
	aT = B
	goto s
S:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto v
	}
	co = m.G11
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, aW, cp)
	a = m.M
	if cq != 0 {
		goto aa
	}
	g = 1524
	goto a
v:
	aX = Fn8967(m, Z)
	a = m.M
	if aX != 0 {
		e = aX
		goto i
	}
	g = 1524
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
L:
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aY {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aY + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l2
	goto c
K:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a0 {
		a1 = aa
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a0 + 1
	cr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a1 = cr
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a2 {
		a3 = ab
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a2 + 1
	cs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a3 = cs
ad:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a3
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a4 {
		a5 = ac
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a4 + 1
	ct = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = ct
ae:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a5
	ad = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a6 {
		a7 = ad
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a6 + 1
	cu = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a7 = cu
af:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = a7
	ae = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a8 {
		a9 = ae
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a8 + 1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a9 = cv
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+56))
	if bc == 0 {
		goto ah
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if bd != 0 {
		goto ai
	}
ah:
	cw = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cw
	cx = m.G1
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, cx+81188, b+16)
	a = m.M
aj:
	j = 0
	k = e
	l = x
	n = f
	o = N
	goto b
ai:
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[129])))
	i = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, ba, cC)
	a = m.M
	if i == 0 {
		goto aj
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cE = m.G21
	if cD != cE {
		goto ak
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if be <= 1073741823 {
		goto al
	}
	q = i
j:
	r = m.Env.PyNumber_Add(m, f, q)
	a = m.M
	if r != 0 {
		goto am
	}
	j = 0
	k = e
	l = x
	n = f
	o = q
	goto b
w:
	if 1073741823 < af {
		q = O
		goto j
	}
	bh = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		q = O
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	q = O
	goto j
ak:
	bg = m.Env.PySequence_Tuple(m, i)
	a = m.M
	if bg == 0 {
		j = i
		k = e
		l = x
		n = f
		o = N
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	O = bg
	af = cF
	goto w
al:
	bf = be + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	O = i
	af = bf
	goto w
am:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto x
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bk {
		goto y
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bl
	if bl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cG)+64))
	if bm == 0 {
		goto an
	}
	cH = m.G1
	cI = m.Env.Py_EnterRecursiveCall(m, cH+19140)
	a = m.M
	if cI == 0 {
		goto ao
	}
	j = r
	k = e
	l = x
	n = 0
	o = N
	goto b
k:
	j = r
	k = e
	l = x
	n = al
	o = 0
	goto b
z:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto A
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < br {
		goto B
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bs
	if bs != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ai
	cN = m.G5
	if ai == cN {
		goto ap
	}
	aj = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aj != 0 {
		goto aq
	}
	g = 1527
	goto a
an:
	ah = 0
	bo = m.Env.PyObject_Call(m, e, r, ah)
	a = m.M
	if bo == ah {
		al = ah
		goto k
	}
	ai = bo
	goto z
ao:
	ag = 0
	bn = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, e, r, ag)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bn != 0 {
		ai = bn
		goto z
	}
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ != 0 {
		al = ag
		goto k
	}
	cK = m.G1
	cL = m.G12
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	m.Env.PyErr_SetString(m, cM, cK+55227)
	a = m.M
	al = ag
	goto k
ap:
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bv {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bv + 1
ar:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cR
	cU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cQ
	cV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cV
	cW = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[130])))
	if t == 0 {
		bB = s
		goto as
	}
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bw {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bw + 1
at:
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[131])))
	F = m.Env.PyObject_VectorcallMethod(m, cY, b+80, int32(-2147483645), t)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bx {
		goto C
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = by
	if by != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bz {
		goto D
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bA
	if bA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if F != 0 {
		goto au
	}
	bB = 0
as:
	am = bB
	an = 1529
	ao = 0
	goto h
aq:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bt {
		bu = ak
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bt + 1
	cO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bu = cO
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	cP = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(cP))) = bu
	goto c
au:
	bC = Fn9287(m, l0, F, b+108)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		goto E
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	if bC == 1 {
		goto aw
	}
	if bC == 0 {
		goto c
	}
	g = 1529
	goto a
aw:
	Fn8985(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
I:
	bN = 122975
	goto J
}
func Fn10946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, bF, b, ar, B, as, Q, at, R, au, S, av, bG, bH, T, aw int32
	var U, ax, V, ay, C, bI, bJ, bK, bL, bM, az, aA, W, X, bN, Y int32
	var Z, q, r, bO, bP, bQ, bR, aB, bS, bT, s, l, bU, aa, n, bV int32
	var aC, ab, aD, ac, aE, bW, ad, e, f, aF, bX, bY, c, aG, aH, bZ int32
	var b0, aI, b1, aJ, b2, b3, o, b4, ae, aK, b5, aL, d, aM, aN, b6 int32
	var b7, b8, b9, ca, aO, aP, cb, v, cc, aQ, p, g, af, ag, cd, aR int32
	var ce, cf, cg, ch, ci, ah, cj, aS, ai, aT, ck, aU, aj, ak, aV, al int32
	var aW, cl, cm, am, an, cn, D, aX, E, aY, aZ, a0, ao, a1, a2, a3 int32
	var a4, co, cp, F, a5, a6, ap, a7, t, u, a8, G, a9, ba, bb, bc int32
	var bd, be, w, h, x, y, i, bf, H, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, cq, j, k, bq, br, I, bs, bt, J, bu, bv, K, bw int32
	var bx, z, L, cr, cs, ct, N, by, bz, O, bA, bB, P, bC, bD, bE int32
	var A int32
	var cu, cv int64
	_, _ = bK, ct
	aq = 0
	bF = m.G0
	b = bF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ar = m.G1
	cu = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cv
	if l3 == aq {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto y
	}
	as = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 10693
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 30144
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, C+122397, b)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bA {
		goto j
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bB
	if bB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	bE = m.G1
	Fn10781(m, bE+10669, 42, bE+884)
	a = m.M
	A = 0
d:
	m.G0 = b + 96
	return A
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < by {
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 10693
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 30144
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, L+122397, b+32)
	a = m.M
	goto b
N:
	z = r + 2
	goto a
O:
	z = r + 3
	goto a
P:
	z = l2 + X
	goto a
e:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(l)+92))
	aa = bU
Q:
	n = *(*int32)(unsafe.Add(a, uint32(aa)))
	if n == 0 {
		goto R
	}
	bV = m.G5
	if n != bV {
		goto S
	}
R:
	aC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aC != 0 {
		aa = aC
		goto Q
	}
	ab = 0
	ad = ab
	e = ab
	f = ab
T:
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aF + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	c = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto B
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	bZ = m.G1
	if c == 0 {
		goto V
	}
	b0 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[135])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aJ == 0 {
		goto W
	}
	b2 = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, c, aI)
	a = m.M
	o = b2
X:
	b4 = m.G1
	ae = 50
	if o != 0 {
		goto Y
	}
	aK = 0
	w = c
	h = aK
	x = ae
	y = b4 + 884
	i = aK
f:
	bf = *(*int32)(unsafe.Add(a, uint32(l)+92))
	H = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ad
	if H == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	if e == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto o
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if i == 0 {
		goto p
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto p
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	cq = m.G1
	Fn10781(m, cq+10669, x, y)
	a = m.M
	j = w
	k = 0
g:
	if j == 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto r
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto s
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		goto s
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
	if bv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		A = k
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		A = k
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bx
	if bx != 0 {
		A = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	A = k
	goto d
C:
	az = 3
	aA = l2 & az
	if aA == az {
		Z = l2
		goto Z
	}
	W = b + 80 + l2<<2
	X = 0
aa:
	bN = *(*int32)(unsafe.Add(a, uint32(W)))
	if bN == 0 {
		goto P
	}
	Y = X + 1
	if aA^Y != 3 {
		W = W + 4
		X = Y
		goto aa
	}
	Z = l2 + Y
Z:
	if uint32(l2) < 3 {
		goto e
	}
	q = b + 80 + Z<<2
	r = Z
ab:
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if bO == 0 {
		z = r
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bP != 0 {
		goto ac
	}
	z = r + 1
	goto a
K:
	bL = m.G1
	bM = Fn10947(m, l3, as, b+64, b+80, l2, B, bL+10693)
	a = m.M
	if bM < 0 {
		goto b
	}
	goto C
y:
	if l2 != 3 {
		goto M
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ax + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ay {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ay + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	goto e
z:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = av + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	bG = m.G1
	bH = Fn10947(m, l3, as, b+64, b+80, l2, B, bG+10693)
	a = m.M
	if bH < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto C
A:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	goto z
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	goto A
ac:
	bQ = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bQ == 0 {
		goto N
	}
	bR = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bR == 0 {
		goto O
	}
	aB = r + 4
	if aB != 3 {
		q = q + 16
		r = aB
		goto ab
	}
	goto e
S:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aD + 1
aj:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aE + 1
ak:
	bW = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	ad = n
	e = ac
	f = bW
	goto T
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	G = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ad
	if G == 0 {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		goto u
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	if e == 0 {
		goto v
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto v
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if f == 0 {
		j = t
		k = u
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		j = t
		k = u
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		j = t
		k = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = t
	k = u
	goto g
D:
	*(*int32)(unsafe.Add(a, uint32(ap))) = a7 + 1
	t = a6
	u = ap
	goto t
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	co = m.G30
	cp = m.G31
	if a2 != 0 {
		goto al
	}
	F = co
am:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741824 <= a5 {
		t = c
		u = F
		goto t
	}
	a6 = c
	ap = F
	a7 = a5
	goto D
V:
	cb = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l)+88))
	cc = m.G54
	aQ = 0
	if v != 0 {
		goto an
	}
	aj = 46
	ak = cb + 884
G:
	aV = 0
	w = aV
	h = aV
	x = aj
	y = ak
	i = aQ
	goto f
W:
	b3 = m.Env.PyObject_GetAttr(m, c, aI)
	a = m.M
	o = b3
	goto X
Y:
	b5 = m.G1
	aL = 0
	d = Fn10948(m, o, bS, aL)
	a = m.M
	if d == 0 {
		w = c
		h = o
		x = ae
		y = b5 + 884
		i = aL
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto H
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	b6 = m.G31
	if d == b6 {
		goto I
	}
	b7 = m.G30
	if d == b7 {
		goto I
	}
	b8 = m.G5
	if d != b8 {
		goto ao
	}
I:
	b9 = m.G31
	a2 = base.B2i32(d == b9)
	goto E
ao:
	ca = m.G1
	aO = 0
	aP = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aO <= aP {
		a2 = aP
		goto E
	}
	w = c
	h = aO
	x = ae
	y = ca + 884
	i = d
	goto f
h:
	a0 = 0
	ao = m.G30
	a1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741824 <= a1 {
		t = a0
		u = ao
		goto t
	}
	a6 = a0
	ap = ao
	a7 = a1
	goto D
J:
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto h
w:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = aX
	if D == aX {
		goto h
	}
	E = D
	goto J
x:
	an = 0
	if am == an {
		w = an
		h = an
		x = af
		y = ag
		i = aQ
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l)+88))
	D = cn
	goto w
i:
	cm = m.Env.PyErr_GivenExceptionMatches(m, p, g)
	a = m.M
	am = cm
	goto x
ap:
	al = p
aq:
	if al == 0 {
		goto ar
	}
	aW = *(*int32)(unsafe.Add(a, uint32(al)+128))
	if aW != g {
		al = aW
		goto aq
	}
	D = v
	goto w
an:
	p = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int32)(unsafe.Add(a, uint32(cc)))
	if p == g {
		*(*int32)(unsafe.Add(a, uint32(l)+88)) = 0
		E = v
		goto J
	}
	if c != 0 {
		goto as
	}
	af = 46
at:
	if c != 0 {
		goto au
	}
	ag = bZ + 884
av:
	cd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cd)+84))
	if aR&67108864 == 0 {
		goto aw
	}
	ce = Fn10800(m, p, g)
	a = m.M
	am = ce
	goto x
as:
	af = 0
	goto at
au:
	ag = 0
	goto av
aw:
	cf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+84))
	if -1 < cg {
		goto i
	}
	if -1 < aR {
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if ch&1073741824 == 0 {
		goto i
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if ci&64 == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if ah == 0 {
		goto ap
	}
	cj = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if !(1 <= aS) {
		aj = 46
		ak = cj + 884
		goto G
	}
	ai = ah + 16
	aT = aS
ax:
	ck = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ck == g {
		D = v
		goto w
	}
	aU = aT + -1
	if aU != 0 {
		ai = ai + 4
		aT = aU
		goto ax
	}
	aj = af
	ak = ag
	goto G
ar:
	cl = m.G14
	am = base.B2i32(g == cl)
	goto x
al:
	F = cp
	goto am
}
func Fn11878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, bp, b, bq, O, P, W, Q, br, bs, o, F, bt, bu, bv, G int32
	var X, c, bw, Y, bx, Z, by, H, bz, bA, bB, aa, ab, bC, k, ac int32
	var ad, bD, R, bE, x, ae, af, bF, bG, bH, ag, l, bI, ah, bJ, ai int32
	var bK, bL, p, aj, ak, al, am, an, ao, ap, aq, bM, ar, bN, as, bO int32
	var bP, g, bQ, bR, bS, bT, at, au, av, aw, ax, d, bU, bV, bW, ay int32
	var bX, bY, bZ, b0, az, b1, aA, b2, b3, h, b4, b5, b6, b7, aB, aC int32
	var aD, aE, b8, aF, b9, aG, ca, cb, q, cc, cd, ce, aH, aI, cf, aJ int32
	var cg, aK, ch, ci, i, aL, aM, cj, ck, I, aN, S, aO, aP, aQ, aR int32
	var aS, n, r, cl, cm, cn, aT, aU, aV, J, T, co, cp, cq, aW, aX int32
	var cr, cs, j, aY, aZ, a0, a1, a2, ct, cu, K, a3, U, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, y, z, bd, be, L, A, bf, bg, s, t int32
	var u, B, C, D, bh, bi, e, f, bj, v, w, bk, bl, N, bm, bn int32
	var bo, E int32
	var cv int64
	_, _ = bv, bB
	V = 0
	bp = m.G0
	b = bp - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	bq = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cv
	if l3 == V {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto b
	}
	if O == 0 {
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
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 111673
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 122975
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, H+122397, b)
	a = m.M
b:
	bo = m.G1
	Fn11698(m, bo+111608, 124, bo+1643)
	a = m.M
	E = 0
d:
	m.G0 = b + 80
	return E
n:
	ac = 125
	if k != 0 {
		goto H
	}
	e = 0
	f = ac
a:
	bj = m.G1
	Fn11698(m, bj+111608, f, bj+1643)
	a = m.M
	v = e
	w = 0
o:
	if v == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		E = w
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bm {
		E = w
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bn
	if bn != 0 {
		E = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	E = w
	goto d
I:
	bC = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	k = bC
	goto n
J:
	if o == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
h:
	bw = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[137])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if Z == 0 {
		goto I
	}
	by = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	k = by
	goto n
l:
	if l2 != 1 {
		goto G
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	c = G
	goto h
m:
	Q = 0
	br = m.G1
	bs = Fn11866(m, l3, l1+l2<<2, b+64, Q, b+60, l2, O, br+111673, Q)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bs < Q {
		goto J
	}
	if l2 != 0 {
		c = o
		goto h
	}
	if o != 0 {
		c = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 111673
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 122975
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, F+122397, b+32)
	a = m.M
	goto b
F:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto m
H:
	ad = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[138])))
	R = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[139])))
	bE = *(*int32)(unsafe.Add(a, uint32(R)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bD, R, bE)
	a = m.M
	if x == 0 {
		goto M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ae {
		l = x
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ae + 1
	l = x
p:
	bI = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[140])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if ai == 0 {
		goto N
	}
	bK = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, l, ah)
	a = m.M
	p = bK
O:
	if p == 0 {
		bc = l
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	al = 0
	am = Fn11879(m, k, p)
	a = m.M
	if am < al {
		y = al
		z = p
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if am != 0 {
		goto P
	}
	n = 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto Q
	}
	cl = m.G1
	cm = m.G6
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetString(m, cn, cl+54429)
	a = m.M
	e = n
	f = 133
	goto a
i:
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		e = C
		f = D
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		e = C
		f = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	e = C
	f = D
	goto a
c:
	if s == 0 {
		e = t
		f = u
		goto a
	}
	B = s
	C = t
	D = u
	goto i
s:
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		goto v
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	L = 125
	A = 0
	if y == A {
		s = z
		t = A
		u = L
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		s = z
		t = A
		u = L
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		s = z
		t = A
		u = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = z
	t = A
	u = L
	goto c
q:
	y = bc
	z = 0
	goto s
w:
	bc = 0
	goto q
M:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto R
	}
	bF = m.G11
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, af, bG)
	a = m.M
	if bH == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	ag = Fn11701(m, R)
	a = m.M
	if ag == 0 {
		goto w
	}
	l = ag
	goto p
N:
	bL = m.Env.PyObject_GetAttr(m, l, ah)
	a = m.M
	p = bL
	goto O
x:
	B = d
	C = 0
	D = 127
	goto i
P:
	bM = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[141])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if as == 0 {
		goto S
	}
	bO = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	g = bO
T:
	if g != 0 {
		goto U
	}
	e = 0
	f = ac
	goto a
S:
	bP = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	g = bP
	goto T
U:
	bQ = m.G31
	if g == bQ {
		goto y
	}
	bR = m.G30
	if g == bR {
		goto y
	}
	bS = m.G5
	if g != bS {
		goto V
	}
y:
	bT = m.G31
	av = base.B2i32(g == bT)
W:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if av != 0 {
		goto X
	}
	n = 0
	goto e
V:
	at = 0
	au = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if at <= au {
		av = au
		goto W
	}
	s = g
	t = at
	u = 125
	goto c
X:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		e = 0
		f = 127
		goto a
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[142])))
	bW = m.Env.PyDict_SetItem(m, d, bV, c)
	a = m.M
	if bW < 0 {
		goto x
	}
	ay = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[143])))
	bY = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[144])))
	bZ = m.Env.PyDict_SetItem(m, d, bX, bY)
	a = m.M
	if bZ < 0 {
		goto x
	}
	b0 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[145])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aA == 0 {
		goto Y
	}
	b2 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	h = b2
Z:
	if h != 0 {
		goto aa
	}
	e = d
	f = 130
	goto a
Y:
	b3 = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	h = b3
	goto Z
aa:
	b4 = m.G31
	if h == b4 {
		goto A
	}
	b5 = m.G30
	if h == b5 {
		goto A
	}
	b6 = m.G5
	if h != b6 {
		goto ab
	}
A:
	b7 = m.G31
	aC = base.B2i32(h == b7)
ac:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	if aC == 0 {
		goto f
	}
	b8 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[145])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aG == 0 {
		goto ad
	}
	ca = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	q = ca
ae:
	if q != 0 {
		goto af
	}
	e = d
	f = 131
	goto a
ab:
	aB = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aB {
		aC = aB
		goto ac
	}
	s = h
	t = d
	u = 130
	goto c
f:
	cf = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[146])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aK == 0 {
		goto ag
	}
	ch = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, aJ)
	a = m.M
	i = ch
ah:
	aL = 132
	if i == 0 {
		e = d
		f = aL
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aM + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	I = m.Env.PyObject_VectorcallMethod(m, ck, b+64, int32(-2147483646), int32(0))
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto j
	}
	S = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		aP = S
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO
aj:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if I == 0 {
		e = d
		f = aL
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		n = d
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aS
	if aS != 0 {
		n = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	n = d
	goto e
ad:
	cb = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	q = cb
	goto ae
af:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[148])))
	ce = m.Env.PyDict_SetItem(m, d, cd, q)
	a = m.M
	if !(0 <= ce) {
		B = q
		C = d
		D = 131
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto f
ag:
	ci = m.Env.PyObject_GetAttr(m, c, aJ)
	a = m.M
	i = ci
	goto ah
Q:
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aT + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aU = b + 68
	aV = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[149])))
	T = *(*int32)(unsafe.Add(a, uint32(J)+4))
	co = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[150])))
	if T != co {
		goto al
	}
	aW = 24
am:
	aX = *(*int32)(unsafe.Add(a, uint32(J+aW)))
	if aX == 0 {
		goto C
	}
	cr = m.T0[aX].(func(*base.Module, int32, int32, int32, int32) int32)(m, J, aU, -2147483646, 0)
	a = m.M
	j = cr
an:
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	a0 = 133
	if j == 0 {
		e = n
		f = a0
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a1 + 1
ao:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	K = m.Env.PyObject_VectorcallMethod(m, cu, b+64, int32(-2147483647), a2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto k
	}
	U = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		a5 = U
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4
ap:
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if K == 0 {
		e = n
		f = a0
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	a9 = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ba {
		v = n
		w = a9
		goto o
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba + 1
	v = n
	w = bb
	goto o
C:
	cs = m.Env.PyObject_VectorcallDict(m, J, aU, int32(-2147483646), int32(0))
	a = m.M
	j = cs
	goto an
al:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(T)+85)))
	if cp&8 == 0 {
		goto C
	}
	cq = *(*int32)(unsafe.Add(a, uint32(T)+28))
	aW = cq
	goto am
}
func Fn12210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bE, c, bF, d, bG, ac, bH, bI, bJ, bK, ad, I, bL, ae, bM, bN int32
	var l, af, bO, J, bP, r, ag, ah, bQ, bR, bS, ai, g, bT, aj, bU int32
	var ak, bV, bW, o, al, am, an, ao, ap, aq, ar, bX, bY, x, bZ, b0 int32
	var s, K, as, at, au, b1, L, b2, t, av, aw, b3, b4, b5, ax, h int32
	var b6, ay, b7, az, b8, b9, i, aA, aB, ca, cb, N, O, aC, aD, aE int32
	var aF, u, p, aG, aH, aI, P, aJ, aK, aL, aM, cc, aN, cd, ce, y int32
	var cf, cg, v, Q, aO, aP, aQ, ch, R, ci, w, aR, aS, cj, ck, cl int32
	var aT, f, cm, aU, cn, aV, co, cp, j, z, aW, cq, aX, S, cr, aY int32
	var cs, ct, aZ, a0, a1, cu, a2, a3, T, cv, a4, cw, cx, a5, cy, a6 int32
	var U, cz, a7, cA, cB, e, a8, a9, ba, cC, cD, n, bb, V, bc, bd int32
	var be, cE, bf, W, cF, bg, cG, cH, bh, bi, bj, k, bk, cI, A, cJ int32
	var bl, cK, bm, cL, cM, q, cN, cO, B, bn, bo, bp, bq, br, bs, X int32
	var bt, cP, Y, bu, C, D, bv, bw, bx, E, Z, aa, by, bz, F, G int32
	var bA, bB, b, ab, cQ, bC, H, bD int32
	bE = m.G0
	c = bE - 16
	m.G0 = c
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bF != 0 {
		bD = 0
		goto A
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bG = m.G5
	if l2 == bG {
		goto B
	}
	ac = 84
	if l2 == 0 {
		b = ac
		goto a
	}
	bH = m.G1
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	m.Env.PyErr_SetString(m, bJ, bH+77816)
	a = m.M
	b = ac
a:
	ab = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cQ == ab {
		H = ab
		goto b
	}
	bC = m.G1
	Fn12212(m)
	a = m.M
	Fn12095(m, bC+108381, b, bC+798)
	a = m.M
	H = ab
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn12106(m, l0)
	a = m.M
	bD = H
A:
	m.G0 = c + 16
	return bD
B:
	bK = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[152])))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if ae == 0 {
		goto C
	}
	bM = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, I, ad)
	a = m.M
	l = bM
D:
	if l != 0 {
		goto E
	}
	b = 85
	goto a
C:
	bN = m.Env.PyObject_GetAttr(m, I, ad)
	a = m.M
	l = bN
	goto D
E:
	af = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[153])))
	J = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[154])))
	bP = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bO, J, bP)
	a = m.M
	if r == 0 {
		goto F
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		g = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
	g = r
e:
	bT = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[155])))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if ak == 0 {
		goto G
	}
	bV = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, g, aj)
	a = m.M
	o = bV
H:
	if o == 0 {
		bx = g
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if l == o {
		goto I
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bY
	x = 86
	bZ = m.G6
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	s = Fn12094(m, b0, c+12, -2147483647)
	a = m.M
	if s == ar {
		b = x
		goto a
	}
	K = 0
	Fn12126(m, s, K, K, K)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		b = x
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		b = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b = x
	goto a
j:
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		b = G
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		b = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	b = G
	goto a
k:
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto l
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bz
	if bz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	if Z == 0 {
		b = aa
		goto a
	}
	F = Z
	G = aa
	goto j
f:
	E = l
	Z = bx
	aa = 85
	goto k
m:
	bx = 0
	goto f
F:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto J
	}
	bQ = m.G11
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, ah, bR)
	a = m.M
	if bS == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	ai = Fn12098(m, J)
	a = m.M
	if ai == 0 {
		goto m
	}
	g = ai
	goto e
G:
	bW = m.Env.PyObject_GetAttr(m, g, aj)
	a = m.M
	o = bW
	goto H
I:
	au = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[153])))
	L = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[157])))
	b2 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b1, L, b2)
	a = m.M
	if t == 0 {
		goto K
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		h = t
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = av + 1
	h = t
n:
	b6 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[158])))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if az == 0 {
		goto L
	}
	b8 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, h, ay)
	a = m.M
	i = b8
M:
	if i != 0 {
		goto N
	}
	F = h
	G = 87
	goto j
K:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto o
	}
	b3 = m.G11
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, aw, b4)
	a = m.M
	if b5 != 0 {
		goto O
	}
	b = 87
	goto a
o:
	ax = Fn12098(m, L)
	a = m.M
	if ax != 0 {
		h = ax
		goto n
	}
	b = 87
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
L:
	b9 = m.Env.PyObject_GetAttr(m, h, ay)
	a = m.M
	i = b9
	goto M
N:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto p
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	ca = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cb = m.G43
	if ca == cb {
		goto P
	}
	u = i
	p = 0
	aG = c + 12
	aH = -2147483648
Q:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	P = Fn12094(m, u, aG, aH)
	a = m.M
	if p == aI {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	if P != 0 {
		goto R
	}
	b = 87
	goto a
P:
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aC + 1
S:
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aD {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aD + 1
T:
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto r
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	u = N
	p = O
	aG = c + 8
	aH = 1
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	cc = m.G5
	if P != cc {
		goto U
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ce
	y = 89
	cf = m.G6
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	v = Fn12094(m, cg, c+12, -2147483647)
	a = m.M
	if v == aN {
		b = y
		goto a
	}
	Q = 0
	Fn12126(m, v, Q, Q, Q)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		b = y
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		b = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	b = y
	goto a
U:
	aQ = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[153])))
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[154])))
	ci = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ch, R, ci)
	a = m.M
	if w == 0 {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		f = w
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aR + 1
	f = w
s:
	cm = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[160])))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aV == 0 {
		goto W
	}
	co = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, f, aU)
	a = m.M
	j = co
X:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto Y
	}
	if 1073741823 < z {
		goto t
	}
	aW = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	cq = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[152])))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cr)+76))
	if aY == 0 {
		goto Z
	}
	cs = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, S, aX, j)
	a = m.M
	aZ = cs
aa:
	if 0 <= aZ {
		goto ab
	}
	C = j
	D = 90
ac:
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bv {
		b = D
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bw
	if bw != 0 {
		b = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	b = D
	goto a
V:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto u
	}
	cj = m.G11
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aS, ck)
	a = m.M
	if cl != 0 {
		goto ad
	}
	b = 90
	goto a
u:
	aT = Fn12098(m, R)
	a = m.M
	if aT != 0 {
		f = aT
		goto s
	}
	b = 90
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
W:
	cp = m.Env.PyObject_GetAttr(m, f, aU)
	a = m.M
	j = cp
	goto X
Y:
	Y = 90
	if 1073741823 < z {
		b = Y
		goto a
	}
	bu = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		b = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = Y
	goto a
Z:
	ct = m.Env.PyObject_SetAttr(m, S, aX, j)
	a = m.M
	aZ = ct
	goto aa
ab:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto v
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	cu = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[161])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(T)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cv)+76))
	if a4 == 0 {
		goto ae
	}
	cw = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, T, a2, a3)
	a = m.M
	a5 = cw
af:
	if 0 <= a5 {
		goto ag
	}
	b = 91
	goto a
ae:
	cx = m.Env.PyObject_SetAttr(m, T, a2, a3)
	a = m.M
	a5 = cx
	goto af
ag:
	cy = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[161])))
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if a7 == 0 {
		goto ah
	}
	cA = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, U, a6)
	a = m.M
	e = cA
ai:
	a8 = 92
	if e == 0 {
		b = a8
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a9 + 1
aj:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	n = m.Env.PyObject_VectorcallMethod(m, cD, c+8, int32(-2147483647), ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto d
	}
	V = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		bd = V
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto d
	}
	bd = bc
ak:
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	if n == 0 {
		b = a8
		goto a
	}
	cE = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[163])))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cF)+76))
	if bg == 0 {
		goto al
	}
	cG = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, W, bf, n)
	a = m.M
	bh = cG
am:
	if 0 <= bh {
		goto an
	}
	C = n
	D = 92
	goto ac
ah:
	cB = m.Env.PyObject_GetAttr(m, U, a6)
	a = m.M
	e = cB
	goto ai
al:
	cH = m.Env.PyObject_SetAttr(m, W, bf, n)
	a = m.M
	bh = cH
	goto am
an:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		A = k
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bk + 1
	cI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = cI
ao:
	cJ = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[164])))
	cK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bm == 0 {
		goto ap
	}
	cL = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, A, bl)
	a = m.M
	q = cL
aq:
	if q != 0 {
		goto ar
	}
	E = k
	Z = 0
	aa = 93
	goto k
ap:
	cM = m.Env.PyObject_GetAttr(m, A, bl)
	a = m.M
	q = cM
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	B = m.Env.PyObject_VectorcallMethod(m, cO, c+8, int32(-2147483646), int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto x
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto y
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if B == 0 {
		b = 93
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < br {
		goto z
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bs
	if bs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bt {
		H = X
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bt + 1
	cP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = cP
	goto b
}
func Fn13534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, bO, b, ah, w, R, S, ai, T, bP, bQ, aj, x, ak, U, al int32
	var y, am, V, bR, z, bS, bT, bU, A, an, ao, W, ap, B, aq, C int32
	var ar, c, g, bV, as, h, bW, at, bX, D, bY, bZ, b0, E, au, av int32
	var F, aw, ax, ay, b1, d, az, b2, b3, b4, b5, aA, aB, aC, aD, aE int32
	var aF, aG, b6, aH, b7, aI, b8, b9, ca, cb, aJ, l, cc, X, n, cd int32
	var aK, Y, aL, Z, aM, ce, o, f, e, aN, cf, aO, cg, aP, ch, ci int32
	var r, cj, ck, s, t, aQ, aR, aa, ab, aS, aT, i, p, G, H, aU int32
	var I, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, u, q, cl, bb, cm, cn, co, cp, cq, ac, bc, ad, bd, cr, be int32
	var ae, bf, cs, ct, af, cu, J, bg, K, bh, bi, bj, L, bk, bl, bm int32
	var bn, bo, bp, bq, N, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, j, bE, bF, bG, bH, k, O, bI, bJ, P, bK, bL, Q, bM int32
	var bN, v int32
	var cv, cw int64
	_, _ = bU, b0
	ag = 0
	bO = m.G0
	b = bO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ah = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ag {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto i
	}
	if R == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 66234
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 122975
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, D+122397, b)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	ay = m.G1
	Fn13446(m, ay+66198, 160, ay+2762)
	a = m.M
	v = 0
d:
	m.G0 = b + 96
	return v
z:
	az = 164
	if d == 0 {
		j = az
		goto a
	}
	b2 = m.G31
	if d == b2 {
		goto A
	}
	b3 = m.G30
	if d == b3 {
		goto A
	}
	b4 = m.G5
	if d != b4 {
		goto L
	}
A:
	b5 = m.G31
	aB = base.B2i32(d == b5)
M:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if aB != 0 {
		goto N
	}
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		k = aE
		goto e
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	k = aG
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bI {
		goto l
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ
	if bJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bK {
		goto m
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bL
	if bL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q == 0 {
		v = k
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bM {
		v = k
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bN
	if bN != 0 {
		v = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	v = k
	goto d
O:
	b1 = m.Env.PyObject_GetAttr(m, h, as)
	a = m.M
	d = b1
	goto z
n:
	bV = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[168])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if at == 0 {
		goto O
	}
	bX = m.T0[at].(func(*base.Module, int32, int32) int32)(m, h, as)
	a = m.M
	d = bX
	goto z
x:
	if l2 != 1 {
		goto K
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	B = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aq + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ar {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ar + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	c = C
	g = B
	goto n
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
y:
	T = 0
	bP = m.G1
	bQ = Fn13492(m, l3, l1+l2<<2, b+64, T, b+80, l2, R, bP+66234, T)
	a = m.M
	if bQ < T {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aj != 0 {
		U = aj
		goto S
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ak + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	U = x
S:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if al != 0 {
		V = al
		goto U
	}
	y = *(*int32)(unsafe.Add(a, uint32(w)+12))
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = am + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	V = y
U:
	if l2 != 0 {
		c = V
		g = U
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bR != 0 {
		c = V
		g = U
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 66234
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 122975
	bS = m.G10
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, z+122397, b+32)
	a = m.M
	goto i
J:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	goto y
b:
	bF = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < bG {
		k = bF
		goto e
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG + 1
	k = bH
	goto e
C:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
a:
	bE = m.G1
	Fn13446(m, bE+66198, j, bE+2762)
	a = m.M
	k = 0
	goto e
D:
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	j = bD
	goto a
X:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		j = az
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	bB = 164
	if bA != 0 {
		j = bB
		goto a
	}
	bC = d
	bD = bB
	goto D
L:
	aA = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aA < 0 {
		goto X
	}
	aB = aA
	goto M
N:
	b6 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[168])))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b7)+76))
	if aI == 0 {
		goto Y
	}
	b8 = m.G30
	b9 = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, h, aH, b8)
	a = m.M
	aJ = b9
Z:
	if 0 <= aJ {
		goto aa
	}
	j = 166
	goto a
Y:
	ca = m.G30
	cb = m.Env.PyObject_SetAttr(m, h, aH, ca)
	a = m.M
	aJ = cb
	goto Z
aa:
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(l)+92))
	X = cc
ab:
	n = *(*int32)(unsafe.Add(a, uint32(X)))
	if n == 0 {
		goto ac
	}
	cd = m.G5
	if n != cd {
		goto ad
	}
ac:
	aK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aK != 0 {
		X = aK
		goto ab
	}
	Y = 0
	o = Y
	f = Y
	e = Y
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
af:
	cf = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[169])))
	cg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aP == 0 {
		goto ag
	}
	ch = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, h, aO)
	a = m.M
	r = ch
ah:
	if r == 0 {
		goto ai
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = m.G43
	if cj == ck {
		goto aj
	}
	i = 0
	p = c
	G = b + 68
	H = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aU = 0
	I = Fn13443(m, p, G, H, aU)
	a = m.M
	if i == aU {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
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
	if I == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	if e == 0 {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto q
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if o == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if f == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	if a8 != 0 {
		goto b
	}
	goto C
ad:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aL + 1
ak:
	Z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aM {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aM + 1
al:
	ce = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	o = n
	f = ce
	e = Z
	goto ae
ag:
	ci = m.Env.PyObject_GetAttr(m, h, aO)
	a = m.M
	r = ci
	goto ah
f:
	u = *(*int32)(unsafe.Add(a, uint32(l)+88))
	if u == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if q != g {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = 0
	K = u
an:
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	bj = *(*int32)(unsafe.Add(a, uint32(l)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = o
	if L == 0 {
		goto t
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto t
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	if e == 0 {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto u
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if f == 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto b
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp == 0 {
		goto C
	}
	goto b
ai:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
aj:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ + 1
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aR + 1
ap:
	aa = 2
	ab = b + 64
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		i = t
		p = s
		G = ab
		H = aa
		goto o
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		i = t
		p = s
		G = ab
		H = aa
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = t
	p = s
	G = ab
	H = aa
	goto o
g:
	bq = *(*int32)(unsafe.Add(a, uint32(l)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = o
	if N == 0 {
		goto v
	}
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < br {
		goto v
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bs
	if bs != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto w
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	bv = 168
	if f == 0 {
		j = bv
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		j = bv
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	by = 168
	if bx == 0 {
		bC = f
		bD = by
		goto D
	}
	j = by
	goto a
am:
	cl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	if bb&67108864 == 0 {
		goto aq
	}
	cm = Fn13502(m, q, g)
	a = m.M
	af = cm
H:
	if af == 0 {
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l)+88))
	J = cu
I:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = bg
	if J == bg {
		goto s
	}
	K = J
	goto an
aq:
	cn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+84))
	if -1 < co {
		goto h
	}
	if -1 < bb {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if cp&1073741824 == 0 {
		goto h
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if cq&64 == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if ac == 0 {
		goto ar
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if bc < 1 {
		goto g
	}
	ad = ac + 16
	bd = bc
as:
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cr == g {
		J = u
		goto I
	}
	be = bd + -1
	if be == 0 {
		goto g
	}
	ad = ad + 4
	bd = be
	goto as
h:
	ct = m.Env.PyErr_GivenExceptionMatches(m, q, g)
	a = m.M
	af = ct
	goto H
ar:
	ae = q
at:
	if ae == 0 {
		goto au
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if bf != g {
		ae = bf
		goto at
	}
	J = u
	goto I
au:
	cs = m.G14
	af = base.B2i32(g == cs)
	goto H
}
