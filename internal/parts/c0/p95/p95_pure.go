//go:build !arm64 && !amd64

package p95

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p94"
	"unsafe"
)

func Fn824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 74049
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 24710
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+98279, b)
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
	Fn393(m, bm+74006, 4231, bm+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 74049
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 24710
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+98279, b+32)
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
	Fn393(m, a7+74006, x, a7+1936)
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
	bu = Fn529(m, l3, af, b+64, T, b+80, l2, B, bt+74049, T)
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
	bp = Fn529(m, l3, af, b+64, P, b+80, l2, B, bo+74049, P)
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
	Fn393(m, a1+74006, 4245, a1+1936)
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
	at = Fn415(m, Y)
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
	w = Fn404(m, bY, b+68, -2147483647)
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
	Fn406(m, w, aU, aU)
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
	Fn393(m, aX+74006, 4248, aX+1936)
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
func Fn835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 69047
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 24710
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+98279, b)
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
	Fn393(m, bm+69028, 4441, bm+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 69047
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 24710
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+98279, b+32)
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
	Fn393(m, a7+69028, x, a7+1936)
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
	bu = Fn529(m, l3, af, b+64, T, b+80, l2, B, bt+69047, T)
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
	bp = Fn529(m, l3, af, b+64, P, b+80, l2, B, bo+69047, P)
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
	Fn393(m, a1+69028, 4471, a1+1936)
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
	at = Fn415(m, Y)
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
	w = Fn404(m, bY, b+68, -2147483647)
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
	Fn406(m, w, aU, aU)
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
	Fn393(m, aX+69028, 4474, aX+1936)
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
func Fn884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 81865
	bF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto D
	}
	Z = r + 5792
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
	ab = r + 24710
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, r+98279, b)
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
	Fn393(m, ae+80809, 5703, ae+1936)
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
	Fn393(m, bm+80809, e, bm+1936)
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
	bu = Fn529(m, l3, l1+l2<<2, b+56, H, b+72, l2, E, bt+81865, H)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 98896
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, x+98279, b+32)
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
	Z = r + 6863
	goto E
F:
	aa = 1
	goto G
H:
	ab = r + 98896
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
	at = Fn415(m, L)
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
	l = Fn543(m, d, aW, aW)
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
	n = Fn543(m, d, 1, 0)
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
	o = Fn543(m, d, 2, 0)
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
func Fn887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 15563
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H + 24710
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, H+98279, b+16)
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
	Fn393(m, bR+15552, 5755, bR+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 15563
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 24710
	cJ = m.G10
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, ac+98279, b+48)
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
	b0 = Fn529(m, l3, aC, b+72, ak, b+88, l2, G, bZ+15563, ak)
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
	bV = Fn529(m, l3, aC, b+72, ah, b+88, l2, G, bU+15563, ah)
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
	Fn393(m, bI+15552, Z, bI+1936)
	a = m.M
	g = 0
	e = b
	goto a
R:
	aP = Fn600(m, I, J)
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
	aN = Fn428(m, ca)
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
	Fn393(m, bF+15552, w, bF+1936)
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
	L = Fn577(m, d, s, aQ)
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
	n = Fn765(m, a0+772540, c, cq)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, a2+24481, b)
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
	cl = Fn601(m, d)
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
	Fn393(m, bs+15552, az, bs+1936)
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
	cD = Fn428(m, cC)
	a = m.M
	ay = cD
	goto I
aj:
	cA = m.G35
	if a8 != cA {
		goto E
	}
	cB = Fn582(m, f, h)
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
func Fn1086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 83108
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 24710
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, z+98279, b)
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
	Fn941(m, br+83053, 35, br+825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 83108
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 24710
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, H+98279, b+32)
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
	s = Fn966(m, r, az, aA)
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
	bA = Fn1073(m, l3, ae, b+56, b+72, l2, y, bz+83108)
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
	bv = Fn1073(m, l3, ae, b+56, b+72, l2, y, bu+83108)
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
	au = Fn948(m, W)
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
	Fn941(m, ba+83053, 37, ba+825)
	a = m.M
	e = 0
	goto a
aj:
	bV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if aN&67108864 == 0 {
		goto ap
	}
	bW = Fn1087(m, l, g)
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
	Fn941(m, bg+83053, 40, bg+825)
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
	Fn941(m, bf+83053, 40, bf+825)
	a = m.M
	goto F
X:
	u = cd
	goto Y
}
func Fn1586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 24710
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, q+98279, b+16)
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
	Fn1375(m, an+79347, 688, an+2201)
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
	m.Env.PyErr_SetString(m, bN, bL+46286)
	a = m.M
r:
	a7 = m.G1
	Fn1375(m, a7+79347, 689, a7+2201)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bH
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, aa+90986, b+48)
	a = m.M
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r + 24710
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, r+98279, b+64)
	a = m.M
	goto b
o:
	if l2 != 2 {
		goto B
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 81865
	bw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, I+90986, b)
	a = m.M
	goto b
p:
	G = 0
	bm = m.G1
	bn = Fn1500(m, l3, l1+l2<<2, b+96, G, b+128, l2, D, bm+81865, G)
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
	Fn1375(m, a6+79347, e, a6+2201)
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
func Fn1608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 20348
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 98896
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, C+98279, b)
	a = m.M
c:
	bI = m.G1
	Fn1375(m, bI+20334, 1188, bI+2201)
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
	Fn1375(m, bC+20334, 1208, bC+2201)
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
	Fn1375(m, bB+20334, j, bB+2201)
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
	u = Fn1367(m, t, aE, aF)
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
	bM = Fn1500(m, l3, l1+l2<<2, b+64, T, b+60, l2, R, bL+20348, T)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 20348
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 98896
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, A+98279, b+32)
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
	ay = Fn1378(m, X)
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
	b7 = Fn1523(m, q, k)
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
	w = Fn1603(m, b+76, cB)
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
	x = Fn1367(m, cD, b+68, -2147483647)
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
	Fn1408(m, x, br, br)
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
	bl = Fn1501(m, L, cx)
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
func Fn2358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bz = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	co = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[51])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 48719
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, y+98279, b)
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
	Fn1958(m, bx+48685, 566, bx+1003)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 48719
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 24710
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, G+98279, b+32)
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
	ak = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[52])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[53])))
	T = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[54])))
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
	az = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[55])))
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
	Fn1958(m, bo+48685, e, bo+1003)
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
	bG = Fn2256(m, l3, aa, b+64, P, b+56, l2, x, bF+48719, P)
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
	bB = Fn2256(m, l3, aa, b+64, L, b+56, l2, x, bA+48719, L)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[56])))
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
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[57])))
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
	av = Fn1978(m, T)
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
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[58])))
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b6 = m.G17
	if b5 == b6 {
		o = z
		goto ah
	}
	aE = Fn2310(m, z, b4)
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
	b7 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	k = Fn2311(m, b+84, 3, b9+74, aG<<25>>31+int32(uint32(aG)>>2)&7)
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
	cc = m.G69
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cd
	ce = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[61])))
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
func Fn2381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cc = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[63])))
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
	bs = Fn2256(m, l3, l1+l2<<2, b+80, 0, b+64, Z, G, br+40639, aa)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 40639
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 24710
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, B+98279, b+32)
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
	Fn1958(m, bp+40605, 822, bp+1003)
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
	Fn1958(m, a8+40605, n, a8+1003)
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
	au = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[64])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 40639
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, t+98279, b)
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
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[65])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[66])))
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
	Fn1958(m, a6+40605, P, a6+1003)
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
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[67])))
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
	bR = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[69])))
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
	aQ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[70])))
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
	Fn1958(m, a3+40605, a2, a3+1003)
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
	aW = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[70])))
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
	b7 = Fn2336(m, i)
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
func Fn2440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bA, b, o, bB, R, S, ai, T, aj, U, ak, V, al, W, bC, bD int32
	var am, bE, an, bF, ao, i, ap, bG, aq, bH, ar, j, as, bI, at, bJ int32
	var au, k, av, bK, aw, bL, ax, l, bM, X, bN, Y, bO, Z, bP, aa int32
	var ay, ab, az, ac, aA, ad, aB, bQ, aC, bR, bS, bT, n, bU, aD, bV int32
	var aE, bW, s, bX, t, bY, bZ, b0, d, e, f, g, aF, u, ae, af int32
	var ag, ah, aG, b1, aH, aI, v, b2, b3, aJ, aK, aL, aM, c, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, b4, p, b5, b6, b7, b8, b9, w, aV, aW int32
	var q, aX, aY, aZ, a0, a1, a2, h, x, a3, a4, y, a5, a6, z, a7 int32
	var a8, A, a9, ba, B, bb, bc, C, bd, be, D, bf, bg, E, bh, bi int32
	var F, G, ca, cb, cc, H, bj, bk, I, bl, bm, J, bn, bo, K, bp int32
	var bq, L, br, bs, N, bt, bu, O, bv, bw, P, bx, by, bz, r int32
	var Q, cd, ce, cf, cg int64
	_, _, _ = b0, b2, cc
	bA = m.G0
	b = bA - 144
	m.G0 = b
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	o = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	cd = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
	if l3 == 0 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto f
	}
	if R == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 21264
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, t+98279, b)
	a = m.M
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if I == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if J == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if K == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if L == 0 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		goto j
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if N == 0 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bt {
		goto k
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bu
	if bu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if O == 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bv {
		goto l
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bw
	if bw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if P == 0 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bx {
		goto m
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = by
	if by != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	bz = m.G1
	Fn1958(m, bz+21230, 1326, bz+1003)
	a = m.M
	r = 0
c:
	m.G0 = b + 144
	return r
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 21264
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 24710
	ca = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, G+98279, b+32)
	a = m.M
	goto f
a:
	aF = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[76])))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+124))
	af = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[77])))
	if aG < 1 {
		goto A
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if b1 != 80 {
		goto A
	}
	aH = m.G1
	aI = aG + -1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[77]))) = aI
	v = *(*int32)(unsafe.Add(a, uint32(aH+787972+aI<<2)+uint32(_consts[78])))
	base.MemoryFill(m, v, int32(0), int32(80))
	b2 = m.Env.PyObject_Init(m, v, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, v)
	a = m.M
	c = v
F:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aN {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aN + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ag
	aO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aO {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aO + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	aP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aP {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aP + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ae
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aQ {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aQ + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aR + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aS + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aT + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aU + 1
N:
	b4 = m.G2
	p = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[79])))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[80])))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[81])))
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[82])))
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[83])))
	w = Fn2282(m, b5, b4+1080, b6, c, b7, b8, b9)
	a = m.M
	if w == 0 {
		q = c
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		h = w
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW == 0 {
		a1 = w
		a2 = c
		goto B
	}
	h = w
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if y == 0 {
		goto p
	}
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if z == 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto q
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if A == 0 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto r
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if B == 0 {
		goto s
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		goto s
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if C == 0 {
		goto t
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		goto t
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = be
	if be != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	D = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if D == 0 {
		goto u
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto u
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	if bg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if E == 0 {
		r = h
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		r = h
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		r = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	r = h
	goto c
v:
	if l2 != 4 {
		goto E
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < az {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = az + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aB {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aB + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	bQ = m.G30
	aC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aC {
		goto S
	}
	bR = m.G30
	*(*int32)(unsafe.Add(a, uint32(bR))) = aC + 1
S:
	bS = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bS
	bT = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(bT)))
	if n < 1073741824 {
		goto T
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
U:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bV
C:
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = s
	bX = m.G30
	d = s
	e = bX
	f = s
	g = s
	goto a
w:
	W = 0
	bC = m.G1
	bD = Fn2256(m, l3, l1+l2<<2, b+64, W, b+112, l2, R, bC+21264, W)
	a = m.M
	if bD < W {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if am != 0 {
		i = am
		goto V
	}
	bE = m.G30
	an = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < an {
		goto W
	}
	bF = m.G30
	*(*int32)(unsafe.Add(a, uint32(bF))) = an + 1
W:
	ao = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	i = ao
V:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ap != 0 {
		j = ap
		goto X
	}
	bG = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aq {
		goto Y
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = aq + 1
Y:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	j = ar
X:
	as = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if as != 0 {
		k = as
		goto Z
	}
	bI = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < at {
		goto aa
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = at + 1
aa:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = au
	k = au
Z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if av != 0 {
		l = av
		goto ab
	}
	bK = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aw {
		goto ac
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = aw + 1
ac:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	l = ax
ab:
	if 3 < uint32(l2) {
		d = l
		e = i
		f = j
		g = k
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bM != 0 {
		goto ad
	}
	F = l2
	goto d
x:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	goto w
y:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	goto x
z:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aj {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aj + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	goto y
D:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	goto z
ad:
	X = l2 + 1
	if X == 4 {
		d = l
		e = i
		f = j
		g = k
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b+112+X<<2)))
	if bN == 0 {
		F = X
		goto d
	}
	Y = l2 + 2
	if Y == 4 {
		d = l
		e = i
		f = j
		g = k
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b+112+Y<<2)))
	if bO == 0 {
		F = Y
		goto d
	}
	Z = l2 + 3
	if Z == 4 {
		d = l
		e = i
		f = j
		g = k
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b+112+Z<<2)))
	if bP == 0 {
		F = Z
		goto d
	}
	d = l
	e = i
	f = j
	g = k
	goto a
ai:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = n + 2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aE
	if 1073741821 < n {
		goto C
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = n + 3
	goto C
T:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	if n != 1073741823 {
		goto ai
	}
	goto U
B:
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	h = a1
	goto e
n:
	aX = m.G1
	Fn1958(m, aX+21230, 1326, aX+1003)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		h = 0
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	a0 = 0
	if aZ != 0 {
		h = a0
		goto e
	}
	a1 = a0
	a2 = q
	goto B
A:
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+152))
	aJ = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if aJ != 0 {
		c = aJ
		goto F
	}
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		q = aK
		goto n
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	q = aM
	goto n
}
func Fn2452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1986(m, l0)
	a = m.M
	goto l
a:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c3 == 0 {
		goto c
	}
	bU = m.G1
	Fn2290(m)
	a = m.M
	Fn1958(m, bU+71485, g, bU+1003)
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
	cZ = Fn2340(m)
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
	bN = 24710
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM + bN
	c0 = m.G25
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, bM+49421, b+64)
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
	m.Env.PyErr_SetString(m, b1, bZ+64609)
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
	b6 = m.Env.PyErr_Format(m, b5, b3+67404, b)
	a = m.M
	g = 1523
	goto a
O:
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[84])))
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
	cm = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[53])))
	Z = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[85])))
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
	cf = m.Env.PyErr_Format(m, ce, cc+98363, b+32)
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
	aF = 24710
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE + aF
	cg = m.G25
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, aE+49421, b+48)
	a = m.M
	aG = 0
	j = U
	k = d
	l = aC
	n = aG
	o = aG
	goto b
Y:
	aF = 98896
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
	cl = Fn2343(m, ck, 2)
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
	aX = Fn1978(m, Z)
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
	cA = m.Env.PyErr_Format(m, cz, cx+67404, b+16)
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
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[86])))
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
	cI = m.Env.Py_EnterRecursiveCall(m, cH+15237)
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
	m.Env.PyErr_SetString(m, cM, cK+46857)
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
	t = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[87])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[88])))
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
	bC = Fn2298(m, l0, F, b+108)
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
	Fn1996(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
I:
	bN = 98896
	goto J
}
func Fn2764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bw, b, X, bx, t, Y, I, Z, J, aa, K, by, bz, L, ab, N int32
	var ac, u, bA, bB, bC, O, bD, bE, ad, P, Q, ae, bF, af, ag, R int32
	var i, j, bG, bH, bI, bJ, ah, p, c, v, bK, ai, bL, aj, bM, bN int32
	var d, ak, bO, bP, w, al, S, am, an, ao, ap, aq, bQ, ar, bR, as int32
	var bS, bT, bU, bV, at, bW, au, bX, av, bY, bZ, b0, b1, aw, b2, ax int32
	var b3, ay, b4, b5, b6, b7, az, k, aA, f, T, b8, aB, aC, U, aD int32
	var q, aE, V, aF, aG, aH, aI, g, h, W, b9, aJ, ca, aK, cb, cc int32
	var cd, ce, aL, cf, aM, cg, aN, ch, ci, cj, ck, aO, cl, aP, cm, aQ int32
	var cn, co, cp, cq, aR, aS, x, aT, aU, aV, aW, aX, aY, l, y, z int32
	var cr, cs, A, aZ, a0, a1, a2, a3, a4, a5, a6, n, a7, B, a8, a9 int32
	var ba, bb, bc, bd, C, be, bf, D, bg, bh, E, bi, bj, bk, bl, e int32
	var bm, o, bn, bo, bp, bq, r, F, ct, cu, cv, G, br, bs, H, bt int32
	var bu, bv, s int32
	var cw int64
	_, _, _ = bC, cs, cv
	bw = m.G0
	b = bw - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
	cw = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cw
	if l3 == 0 {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto t
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto u
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 6115
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 24710
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, u+98279, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	bv = m.G1
	Fn2586(m, bv+5871, 288, bv+1061)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 6115
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 24710
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, F+98279, b+32)
	a = m.M
	goto c
H:
	r = i + 2
	goto b
I:
	r = i + 3
	goto b
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	bK = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[91])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aj == v {
		goto J
	}
	bM = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	d = bM
K:
	if d == 0 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	w = m.Env.PyObject_VectorcallMethod(m, bP, b+56, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto i
	}
	S = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		an = S
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto i
	}
	an = am
M:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if w == 0 {
		goto v
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	bQ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[93])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bR)+76))
	if as == 0 {
		goto N
	}
	bS = m.G5
	bT = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, bS)
	a = m.M
	at = bT
O:
	if 0 <= at {
		goto P
	}
	e = 292
a:
	bm = m.G1
	Fn2586(m, bm+5871, e, bm+1061)
	a = m.M
	o = 0
x:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto y
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if p == 0 {
		s = o
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		s = o
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		s = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	s = o
	goto e
z:
	ad = (2 - l2) & 3
	if ad == 0 {
		R = l2
		goto Q
	}
	P = l2
	Q = b + 72 + l2<<2
	ae = ad
R:
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bF == 0 {
		r = P
		goto b
	}
	af = P + 1
	ag = ae + -1
	if ag != 0 {
		P = af
		Q = Q + 4
		ae = ag
		goto R
	}
	R = af
Q:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = R
	j = b + 72 + R<<2
S:
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if bG == 0 {
		r = i
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bH != 0 {
		goto T
	}
	r = i + 1
	goto b
E:
	O = 0
	bD = m.G1
	bE = Fn2696(m, l3, Y, b+56, O, b+72, l2, t, bD+6115, O)
	a = m.M
	if bE < O {
		goto c
	}
	goto z
t:
	if l2 != 2 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto f
u:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = 0
	by = m.G1
	bz = Fn2696(m, l3, Y, b+56, K, b+72, l2, t, by+6115, K)
	a = m.M
	if bz < K {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
F:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto u
T:
	bI = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bI == 0 {
		goto H
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bJ == 0 {
		goto I
	}
	ah = i + 4
	if ah != 2 {
		i = ah
		j = j + 16
		goto S
	}
	goto f
J:
	bN = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	d = bN
	goto K
A:
	Fn2702(m, k, b+92, b+88, b+84)
	a = m.M
	b9 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[93])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ca)+76))
	if aK == 0 {
		goto Y
	}
	cb = m.G5
	cc = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, c, aJ, cb)
	a = m.M
	aL = cc
Z:
	if 0 <= aL {
		goto aa
	}
	n = 292
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+92))
	B = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = W
	if B == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	if h == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if C == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		e = n
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		e = n
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		e = n
		goto a
	}
	bk = n
	bl = E
ab:
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	e = bk
	goto a
g:
	aI = 0
	g = aI
	h = aI
	W = T
	goto A
ac:
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		o = aF
		goto x
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	o = aH
	goto x
v:
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(k)+92))
	f = *(*int32)(unsafe.Add(a, uint32(aA)))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = T
	if f == T {
		goto ad
	}
	b8 = m.G5
	if f != b8 {
		goto ae
	}
ad:
	if f == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto g
N:
	bU = m.G5
	bV = m.Env.PyObject_SetAttr(m, c, ar, bU)
	a = m.M
	at = bV
	goto O
P:
	bW = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[94])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bX)+76))
	if av == 0 {
		goto af
	}
	bY = m.G5
	bZ = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, c, au, bY)
	a = m.M
	aw = bZ
ag:
	if 0 <= aw {
		goto ah
	}
	e = 293
	goto a
af:
	b0 = m.G5
	b1 = m.Env.PyObject_SetAttr(m, c, au, b0)
	a = m.M
	aw = b1
	goto ag
ah:
	b2 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[91])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b3)+76))
	if ay == 0 {
		goto ai
	}
	b4 = m.G5
	b5 = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, b4)
	a = m.M
	az = b5
aj:
	if 0 <= az {
		goto ac
	}
	e = 294
	goto a
ai:
	b6 = m.G5
	b7 = m.Env.PyObject_SetAttr(m, c, ax, b6)
	a = m.M
	az = b7
	goto aj
ae:
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
ak:
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if q != 0 {
		goto al
	}
	V = 0
C:
	g = V
	h = U
	W = f
	goto A
al:
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		V = q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aE + 1
	V = q
	goto C
Y:
	cd = m.G5
	ce = m.Env.PyObject_SetAttr(m, c, aJ, cd)
	a = m.M
	aL = ce
	goto Z
aa:
	cf = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[94])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cg)+76))
	if aN == 0 {
		goto am
	}
	ch = m.G5
	ci = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, c, aM, ch)
	a = m.M
	aO = ci
an:
	if 0 <= aO {
		goto ao
	}
	n = 293
	goto B
am:
	cj = m.G5
	ck = m.Env.PyObject_SetAttr(m, c, aM, cj)
	a = m.M
	aO = ck
	goto an
ao:
	cl = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[91])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cm)+76))
	if aQ == 0 {
		goto ap
	}
	cn = m.G5
	co = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, c, aP, cn)
	a = m.M
	aR = co
aq:
	if 0 <= aR {
		goto ar
	}
	n = 294
	goto B
ap:
	cp = m.G5
	cq = m.Env.PyObject_SetAttr(m, c, aP, cp)
	a = m.M
	aR = cq
	goto aq
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(k)+92))
	x = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = W
	if x == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if h == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if g == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto D
	}
	cr = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if cr == l {
		goto D
	}
	cs = m.Env.PyException_SetTraceback(m, z, l)
	a = m.M
D:
	A = *(*int32)(unsafe.Add(a, uint32(k)+88))
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = z
	if A == 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	if y == 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	a3 = 290
	if l == 0 {
		e = a3
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		e = a3
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	a6 = 290
	if a5 != 0 {
		e = a6
		goto a
	}
	bk = a6
	bl = l
	goto ab
}
func Fn3957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cu = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[96])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 10177
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 24710
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, C+98279, b)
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
	Fn3792(m, bE+10153, 42, bE+969)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 10177
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 24710
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, L+98279, b+32)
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
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[97])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[98])))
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
	y = b4 + 969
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
	Fn3792(m, cq+10153, x, y)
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
	bM = Fn3958(m, l3, as, b+64, b+80, l2, B, bL+10177)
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
	bH = Fn3958(m, l3, as, b+64, b+80, l2, B, bG+10177)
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
	ak = cb + 969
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
	d = Fn3959(m, o, bS, aL)
	a = m.M
	if d == 0 {
		w = c
		h = o
		x = ae
		y = b5 + 969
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
	y = ca + 969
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
	ag = bZ + 969
av:
	cd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cd)+84))
	if aR&67108864 == 0 {
		goto aw
	}
	ce = Fn3811(m, p, g)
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
		ak = cj + 969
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
func Fn4889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cv = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[99])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 89170
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 98896
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, H+98279, b)
	a = m.M
b:
	bo = m.G1
	Fn4709(m, bo+89105, 124, bo+1425)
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
	Fn4709(m, bj+89105, f, bj+1425)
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
	Y = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[100])))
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
	bs = Fn4877(m, l3, l1+l2<<2, b+64, Q, b+60, l2, O, br+89170, Q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 89170
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 98896
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, F+98279, b+32)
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
	bD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[101])))
	R = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[102])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[103])))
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
	am = Fn4890(m, k, p)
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
	m.Env.PyErr_SetString(m, cn, cl+46286)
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
	ag = Fn4712(m, R)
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
	ar = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[104])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[105])))
	bW = m.Env.PyDict_SetItem(m, d, bV, c)
	a = m.M
	if bW < 0 {
		goto x
	}
	ay = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[106])))
	bY = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[107])))
	bZ = m.Env.PyDict_SetItem(m, d, bX, bY)
	a = m.M
	if bZ < 0 {
		goto x
	}
	b0 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[108])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[108])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[109])))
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
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[110])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[111])))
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
	J = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[112])))
	T = *(*int32)(unsafe.Add(a, uint32(J)+4))
	co = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[113])))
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
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[114])))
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
func Fn5221(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, bJ, bH+64609)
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
	Fn5223(m)
	a = m.M
	Fn5106(m, bC+86594, b, bC+883)
	a = m.M
	H = ab
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5117(m, l0)
	a = m.M
	bD = H
A:
	m.G0 = c + 16
	return bD
B:
	bK = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[115])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[116])))
	J = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[117])))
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
	aj = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[118])))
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
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bY
	x = 86
	bZ = m.G6
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	s = Fn5105(m, b0, c+12, -2147483647)
	a = m.M
	if s == ar {
		b = x
		goto a
	}
	K = 0
	Fn5137(m, s, K, K, K)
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
	ai = Fn5109(m, J)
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
	b1 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[116])))
	L = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[120])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[121])))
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
	ax = Fn5109(m, L)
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
	P = Fn5105(m, u, aG, aH)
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
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ce
	y = 89
	cf = m.G6
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	v = Fn5105(m, cg, c+12, -2147483647)
	a = m.M
	if v == aN {
		b = y
		goto a
	}
	Q = 0
	Fn5137(m, v, Q, Q, Q)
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
	ch = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[116])))
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[117])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[123])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[115])))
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
	aT = Fn5109(m, R)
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
	a2 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[124])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[124])))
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
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[125])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[126])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[127])))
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
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[128])))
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
func Fn6545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cv = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[130])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 55508
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 98896
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, D+98279, b)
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
	Fn6457(m, ay+55472, 160, ay+2252)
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
	as = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[131])))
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
	bQ = Fn6503(m, l3, l1+l2<<2, b+64, T, b+80, l2, R, bP+55508, T)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 55508
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 98896
	bS = m.G10
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, z+98279, b+32)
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
	Fn6457(m, bE+55472, j, bE+2252)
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
	aH = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[131])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[132])))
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
	I = Fn6454(m, p, G, H, aU)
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
	cm = Fn6513(m, q, g)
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
func Fn7411(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, aT, b, aU, Q, aV, aW, aX, R, S, s, i, T, U, V, W int32
	var X, Y, B, aY, aZ, a0, a1, C, Z, D, aa, a2, E, a3, ab, a4 int32
	var ac, ad, ae, af, ag, ah, ai, F, aj, a5, ak, a6, t, G, al, a7 int32
	var am, an, ao, ap, a8, aq, d, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, H, b7, b8, b9, ca, cb, I, cc, cd, ce, cf, J, cg int32
	var ch, ar, ci, cj, j, ck, cl, cm, as, o, at, cn, co, k, cp, au int32
	var av, u, cq, cr, cs, aw, ct, cu, cv, v, cw, cx, l, cy, ax, ay int32
	var cz, K, cA, cB, cC, cD, cE, L, N, cF, cG, cH, cI, n, az, aA int32
	var cJ, cK, cL, aB, aC, cM, p, q, r, cN, cO, cP, w, aD, aE, x int32
	var aF, aG, c, aH, f, e, g, y, aI, aJ, z, aK, aL, aM, aN, cQ int32
	var aO, cR, cS, O, aP, A, cT, aQ, aR, cU, cV, cW, cX, cY, cZ, aS int32
	var P int32
	var c0, c1, c2 int64
	_ = a2
	h = 0
	aT = m.G0
	b = aT - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	aU = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[133])))
	if Q == h {
		goto q
	}
	if Q == l0 {
		P = h
		goto i
	}
	aV = m.G1
	aW = m.G6
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+97397)
	a = m.M
	P = -1
i:
	m.G0 = b + 256
	return P
q:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
r:
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[133]))) = l0
	s = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[134]))) = s
	i = 1
	if s == 0 {
		c = i
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < T {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = T + 1
s:
	U = m.G1
	V = m.Env.PyImport_AddModuleRef(m, U+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[135]))) = V
	if V == 0 {
		c = i
		goto a
	}
	W = m.G1
	X = m.Env.PyImport_AddModuleRef(m, W+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[136]))) = X
	if X == 0 {
		c = i
		goto a
	}
	Y = 0
	B = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[133])))
	aZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[135])))
	a0 = m.Env.PyObject_SetAttrString(m, aY, B+83040, aZ)
	a = m.M
	if Y <= a0 {
		goto t
	}
	f = Y
	e = 0
	g = i
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if y == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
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
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	cQ = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[133])))
	if aO == 0 {
		goto u
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[134])))
	if f^1|base.B2i32(cS == 0) != 0 {
		A = aO
		goto v
	}
	O = m.G1
	Fn7416(m, O+65037, g, O+2085)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[133])))
	if aP == 0 {
		goto c
	}
	A = aP
v:
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[133]))) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
c:
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[133])))
	if cZ != 0 {
		goto w
	}
	aS = -1
x:
	P = aS
	goto i
a:
	aH = 0
	f = aH
	e = aH
	g = c
	goto b
t:
	a1 = m.G7
	C = *(*int32)(unsafe.Add(a, uint32(a1)))
	if C&-65536 == 51314688 {
		goto y
	}
	Z = 16
	*(*int32)(unsafe.Add(a, uint32(b+Z))) = int32(uint32(C) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(C)>>(uint(Z)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D + 65042
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 50801
	aa = b + 48
	a2 = m.Env.PyOS_snprintf(m, aa, int32(200), D+74492, b)
	a = m.M
	E = 0
	a3 = m.Env.PyErr_WarnEx(m, E, aa, int32(1))
	a = m.M
	if a3 < E {
		aG = E
		goto j
	}
y:
	ab = 0
	a4 = m.G1
	ac = m.Env.PyTuple_New(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[137]))) = ac
	if ac != 0 {
		goto z
	}
	f = ab
	e = 0
	g = i
	goto b
j:
	f = aG
	e = 0
	g = 1
	goto b
z:
	ad = 0
	ae = m.G1
	af = m.Env.PyBytes_FromStringAndSize(m, ae+98896, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[138]))) = af
	if af == 0 {
		f = ad
		e = 0
		g = i
		goto b
	}
	ag = 0
	ah = m.G1
	ai = m.Env.PyUnicode_FromStringAndSize(m, ah+98896, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[139]))) = ai
	if ai == 0 {
		f = ag
		e = 0
		g = i
		goto b
	}
	F = 0
	aj = 1
	a5 = m.G1
	ak = m.Env.PyUnicode_DecodeUTF8(m, a5+465952, aj, F)
	a = m.M
	if ak == F {
		goto h
	}
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[140]))) = ak
	t = 32
	G = aj
A:
	al = m.G1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(al+465856+t+-28))))
	am = a7 & 31
	an = 0
	ao = m.Env.PyUnicode_DecodeUTF8(m, al+465952+G, am, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	if ao == an {
		goto h
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ap == 0 {
		goto h
	}
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a8+830980+t))) = ap
	aq = t + 4
	if aq != 112 {
		t = aq
		G = G + am
		goto A
	}
	d = 1
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[140])))
	bb = m.Env.PyObject_Hash(m, ba)
	a = m.M
	if bb == -1 {
		c = d
		goto a
	}
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[141])))
	be = m.Env.PyObject_Hash(m, bd)
	a = m.M
	if be == -1 {
		c = d
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[142])))
	bh = m.Env.PyObject_Hash(m, bg)
	a = m.M
	if bh == -1 {
		c = d
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[143])))
	bk = m.Env.PyObject_Hash(m, bj)
	a = m.M
	if bk == -1 {
		c = d
		goto a
	}
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[144])))
	bn = m.Env.PyObject_Hash(m, bm)
	a = m.M
	if bn == -1 {
		c = d
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[145])))
	bq = m.Env.PyObject_Hash(m, bp)
	a = m.M
	if bq == -1 {
		c = d
		goto a
	}
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[146])))
	bt = m.Env.PyObject_Hash(m, bs)
	a = m.M
	if bt == -1 {
		c = d
		goto a
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[147])))
	bw = m.Env.PyObject_Hash(m, bv)
	a = m.M
	if bw == -1 {
		c = d
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[148])))
	bz = m.Env.PyObject_Hash(m, by)
	a = m.M
	if bz == -1 {
		c = d
		goto a
	}
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[149])))
	bC = m.Env.PyObject_Hash(m, bB)
	a = m.M
	if bC == -1 {
		c = d
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[150])))
	bF = m.Env.PyObject_Hash(m, bE)
	a = m.M
	if bF == -1 {
		c = d
		goto a
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[151])))
	bI = m.Env.PyObject_Hash(m, bH)
	a = m.M
	if bI == -1 {
		c = d
		goto a
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[152])))
	bL = m.Env.PyObject_Hash(m, bK)
	a = m.M
	if bL == -1 {
		c = d
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[153])))
	bO = m.Env.PyObject_Hash(m, bN)
	a = m.M
	if bO == -1 {
		c = d
		goto a
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[154])))
	bR = m.Env.PyObject_Hash(m, bQ)
	a = m.M
	if bR == -1 {
		c = d
		goto a
	}
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[155])))
	bU = m.Env.PyObject_Hash(m, bT)
	a = m.M
	if bU == -1 {
		c = d
		goto a
	}
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[156])))
	bX = m.Env.PyObject_Hash(m, bW)
	a = m.M
	if bX == -1 {
		c = d
		goto a
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[157])))
	b0 = m.Env.PyObject_Hash(m, bZ)
	a = m.M
	if b0 == -1 {
		c = d
		goto a
	}
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[158])))
	b3 = m.Env.PyObject_Hash(m, b2)
	a = m.M
	if b3 == -1 {
		c = d
		goto a
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[159])))
	b6 = m.Env.PyObject_Hash(m, b5)
	a = m.M
	if b6 == -1 {
		c = d
		goto a
	}
	H = 0
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[160])))
	b9 = m.Env.PyObject_Hash(m, b8)
	a = m.M
	if b9 != -1 {
		goto B
	}
	f = 0
	e = H
	g = d
	goto b
k:
	aG = 1
	goto j
d:
	aF = 1
	f = aF
	e = x
	g = aF
	goto b
h:
	f = F
	e = 0
	g = 1
	goto b
B:
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[161])))
	if cb == 0 {
		goto C
	}
	I = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[133])))
	cd = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[148])))
	ce = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[146])))
	cf = m.Env.PyObject_SetAttr(m, cc, cd, ce)
	a = m.M
	if cf < 0 {
		goto k
	}
C:
	J = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if J == 0 {
		x = H
		goto d
	}
	cg = m.G1
	ch = m.Env.PyDict_GetItemString(m, J, cg+65042)
	a = m.M
	if ch != 0 {
		goto D
	}
	ar = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[133])))
	cj = m.Env.PyDict_SetItemString(m, J, ar+65042, ci)
	a = m.M
	if cj < 0 {
		goto k
	}
D:
	j = m.G1
	c0 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c2
	ck = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cm
	as = m.Env.PyTuple_FromArray(m, b+48, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[162]))) = as
	if as == 0 {
		x = H
		goto d
	}
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn7412(m, o, b+44, b+40, b+36)
	a = m.M
	at = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[151])))
	k = Fn7413(m, co, b+48)
	a = m.M
	if k == 0 {
		goto l
	}
	cp = Fn7414(m, k)
	a = m.M
	if cp < 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	cq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn7410(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	cr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn7410(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	cs = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn7410(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
E:
	L = 0
	N = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[134])))
	cG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[145])))
	cH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[162])))
	cI = m.Env.PyDict_SetItem(m, cF, cG, cH)
	a = m.M
	if L <= cI {
		goto F
	}
	f = 1
	e = L
	g = 12
	goto b
n:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn7418(m, o, cN, cO, cP)
	a = m.M
	w = 1
	if r == 0 {
		f = w
		e = p
		g = q
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		f = w
		e = p
		g = q
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		f = w
		e = p
		g = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = w
	e = p
	g = q
	goto b
o:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	p = l
	q = 10
	r = cM
	goto n
l:
	Fn7410(m, k)
	a = m.M
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	ct = m.G3
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = Fn7415(m, o, cu)
	a = m.M
	if cv == 0 {
		p = aw
		q = 8
		r = 0
		goto n
	}
	v = m.G1
	Fn7416(m, v+65042, 8, v+2085)
	a = m.M
	Fn7417(m, o, b+32, b+28, b+24)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[152])))
	l = Fn7413(m, cx, b+48)
	a = m.M
	if l == 0 {
		goto o
	}
	cy = Fn7414(m, l)
	a = m.M
	if cy < 0 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn7410(m, cz)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	cA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn7410(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	cB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn7410(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	cC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn7418(m, o, cC, cD, cE)
	a = m.M
	goto E
F:
	n = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		x = L
		goto d
	}
	az = 0
	aA = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[134])))
	cK = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[150])))
	cL = m.Env.PyDict_SetItem(m, cJ, cK, n)
	a = m.M
	if cL < az {
		x = az
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
u:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU != 0 {
		goto c
	}
	cV = m.G1
	cW = m.G3
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	m.Env.PyErr_SetString(m, cX, cV+65037)
	a = m.M
	goto c
w:
	aS = 0
	goto x
}
func Fn7684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bV, b, o, bW, O, P, an, Q, ao, R, ap, S, aq, T, ar, U int32
	var as, V, bX, bY, at, bZ, au, b0, av, W, aw, b1, p, ax, X, ay int32
	var b2, az, b3, aA, Y, aB, b4, aC, b5, aD, Z, aE, b6, aF, b7, aG int32
	var aa, b8, q, b9, ca, cb, r, aH, aI, c, s, aJ, aK, t, aL, aM int32
	var aN, u, aO, aP, aQ, aR, v, aS, aT, aU, aV, aW, w, aX, ab, ac int32
	var ad, ae, af, ag, aY, cc, aZ, cd, a0, ah, ce, x, a1, ai, cf, a2 int32
	var cg, a3, aj, ch, a4, ci, a5, ak, cj, a6, ck, a7, f, g, h, i int32
	var j, a8, y, al, a9, cl, ba, bb, z, cm, k, cn, bc, bd, be, co int32
	var cp, cq, A, bf, bg, B, bh, bi, C, bj, bk, D, bl, bm, E, bn int32
	var bo, bp, cr, bq, br, bs, bt, d, bu, bv, bw, bx, by, bz, cs, F int32
	var ct, cu, bA, cv, G, bB, bC, l, bD, bE, bF, bG, bH, bI, e, H int32
	var bJ, bK, I, bL, bM, J, bN, bO, K, bP, bQ, L, bR, bS, N, bT int32
	var bU, n int32
	var am, cw, cx, cy int64
	_, _, _, _ = cb, cm, cn, cq
	bV = m.G0
	b = bV - 128
	m.G0 = b
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	o = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	cw = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cy
	if l3 == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto e
	}
	if O == 0 {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 22909
	cn = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto H
	}
	bc = k + 5792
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
	be = k + 24710
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, k+98279, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if E == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	bp = m.G1
	Fn7465(m, bp+22905, 766, bp+1473)
	a = m.M
	n = 0
c:
	m.G0 = b + 128
	return n
a:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bJ {
		goto k
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bK
	if bK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bL {
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bM
	if bM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		goto m
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bO
	if bO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bP {
		goto n
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ
	if bQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L == 0 {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bR {
		goto o
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bS
	if bS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if N == 0 {
		n = e
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		n = e
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		n = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	n = e
	goto c
x:
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	e = bI
	goto a
p:
	bD = m.G1
	Fn7465(m, bD+22905, 766, bD+1473)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		e = 0
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	bG = 0
	if bF != 0 {
		e = bG
		goto a
	}
	bH = l
	bI = bG
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = al
	bu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bu {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bu + 1
N:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = g
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bv + 1
O:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = f
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bw + 1
P:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = h
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bx + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = i
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = by + 1
R:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bz {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bz + 1
S:
	cs = m.G2
	F = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[170])))
	cu = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[171])))
	bA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[172])))
	cv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[173])))
	G = Fn7654(m, ct, cs+4263, cu, d, bA, bA, cv)
	a = m.M
	if G == 0 {
		l = d
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		e = G
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC == 0 {
		bH = d
		bI = G
		goto x
	}
	e = G
	goto a
z:
	cr = *(*int32)(unsafe.Add(a, uint32(y)+152))
	bq = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, y, 0)
	a = m.M
	if bq != 0 {
		d = bq
		goto y
	}
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		l = br
		goto p
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	l = bt
	goto p
d:
	a8 = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[168])))
	al = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[169])))
	if a9 < 1 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if cl != 120 {
		goto z
	}
	ba = m.G1
	bb = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[169]))) = bb
	z = *(*int32)(unsafe.Add(a, uint32(ba+831140+bb<<2)+3088))
	base.MemoryFill(m, z, int32(0), int32(120))
	cm = m.Env.PyObject_Init(m, z, y)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	d = z
	goto y
q:
	c = 0
	switch l2 + -1 {
	case 0:
		ab = c
		ac = c
		ad = c
		ae = c
		af = c
		goto A
	case 1:
		aT = c
		aU = c
		aV = c
		aW = c
		goto B
	case 2:
		aP = c
		aQ = c
		aR = c
		goto C
	case 3:
		aM = c
		aN = c
		goto D
	case 4:
		aK = c
		goto E
	case 5:
		goto T
	default:
		goto G
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
r:
	V = 0
	bX = m.G1
	bY = Fn7598(m, l3, l1+l2<<2, b+64, V, b+96, l2, O, bX+22909, V)
	a = m.M
	if bY < V {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if at != 0 {
		W = at
		goto U
	}
	bZ = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < au {
		goto V
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = au + 1
V:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
	W = av
U:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aw != 0 {
		X = aw
		goto W
	}
	b1 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[167])))
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	X = p
W:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ay != 0 {
		Y = ay
		goto Y
	}
	b2 = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < az {
		goto Z
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = az + 1
Z:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	Y = aA
Y:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB != 0 {
		Z = aB
		goto aa
	}
	b4 = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aC {
		goto ab
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = aC + 1
ab:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	Z = aD
aa:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aE != 0 {
		aa = aE
		goto ac
	}
	b6 = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aF {
		goto ad
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = aF + 1
ad:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	aa = aG
ac:
	if l2 != 0 {
		f = X
		g = W
		h = Y
		i = Z
		j = aa
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b8 != 0 {
		f = X
		g = W
		h = Y
		i = Z
		j = aa
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 22909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 98896
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, q+98279, b+32)
	a = m.M
	goto e
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	goto r
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	goto s
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	goto u
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	goto v
F:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	goto w
A:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aY {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aY + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	if ac != 0 {
		ah = ac
		goto al
	}
	cc = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aZ {
		goto am
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = aZ + 1
am:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	ah = a0
al:
	if ab != 0 {
		ai = ab
		goto an
	}
	ce = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[167])))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a1 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	ai = x
an:
	if ad != 0 {
		aj = ad
		goto ap
	}
	cf = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < a2 {
		goto aq
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = a2 + 1
aq:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	aj = a3
ap:
	if ae != 0 {
		ak = ae
		goto ar
	}
	ch = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < a4 {
		goto as
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = a4 + 1
as:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	ak = a5
ar:
	if af != 0 {
		f = ai
		g = ah
		h = aj
		i = ak
		j = af
		goto d
	}
	cj = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < a6 {
		goto at
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = a6 + 1
at:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	f = ai
	g = ah
	h = aj
	i = ak
	j = a7
	goto d
B:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aX + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	ab = aW
	ac = w
	ad = aV
	ae = aU
	af = aT
	goto A
C:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aS + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	aT = aP
	aU = aQ
	aV = aR
	aW = v
	goto B
D:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aO + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	aP = aM
	aQ = aN
	aR = u
	goto C
E:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aL + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	aM = aK
	aN = t
	goto D
T:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	aK = s
	goto E
H:
	bc = k + 6863
	goto I
J:
	bd = 1
	goto K
L:
	be = k + 98896
	goto M
}
func Fn8184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bH, c, bI, Q, R, aj, S, bJ, bK, o, I, bL, bM, bN, J int32
	var ak, p, al, bO, bP, am, an, K, bQ, bR, bS, ao, ap, L, bT, aq int32
	var ar, as, d, T, q, r, bU, bV, at, bW, U, au, V, av, W, aw int32
	var X, ax, ay, bX, bY, bZ, az, aA, b0, Y, aB, b1, b2, aC, aD, b int32
	var aE, aF, b3, aG, b4, aH, b5, b6, e, Z, x, b7, A, b8, b9, aa int32
	var ca, cb, cc, j, cd, ce, cf, cg, ch, ab, aI, aJ, ci, B, aK, aL int32
	var cj, aM, ck, aN, cl, cm, f, aO, cn, co, cp, cq, aP, aQ, aR, aS int32
	var cr, aT, cs, aU, ct, cu, C, aV, aW, aX, cv, ac, cw, D, aY, aZ int32
	var cx, cy, cz, a0, g, cA, a1, cB, a2, cC, cD, y, N, cE, cF, ad int32
	var ae, a3, a4, a5, a6, E, a7, z, a8, s, a9, ba, bb, bc, bd, be int32
	var af, cG, bf, cH, bg, cI, cJ, t, O, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, F, G, bq, br, bs, bt, h, k, u, v, i, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, ag, ah, l, n, bD, bE, w, P, bF, bG int32
	var H int32
	var cK int64
	_, _ = bN, bS
	ai = 0
	bH = m.G0
	c = bH - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ai
	bI = m.G1
	cK = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cK
	if l3 == ai {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 75254
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K + 98896
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, K+98279, c)
	a = m.M
b:
	ar = m.G1
	Fn7966(m, ar+75171, 457, ar+1698)
	a = m.M
	H = 0
d:
	m.G0 = c + 64
	return H
e:
	P = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if P == 0 {
		H = w
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		H = w
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bG
	if bG != 0 {
		H = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	H = w
	goto d
c:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		w = l
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		w = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	w = l
	goto e
q:
	if ah == 0 {
		w = ag
		goto e
	}
	l = ag
	n = ah
	goto c
r:
	bC = m.G1
	Fn7966(m, bC+75171, bB, bC+1698)
	a = m.M
	ag = 0
	ah = bA
	goto q
a:
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto s
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if h == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	bA = u
	bB = v
	goto r
t:
	bt = 0
	h = bt
	k = bq
	u = br
	v = bs
	i = bt
	goto a
u:
	q = as
	r = 0
O:
	if T != 0 {
		goto P
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bU != bV {
		goto Q
	}
	if at <= q {
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bW+q<<2)))
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if au < 1073741824 {
		W = U
		aw = au
		goto v
	}
	X = U
w:
	aD = q + 1
	b = X
R:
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
	b3 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[175])))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aH == 0 {
		goto S
	}
	b5 = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, b, aG)
	a = m.M
	e = b5
T:
	Z = 460
	x = 0
	if e == x {
		F = Z
		G = x
		goto g
	}
	b7 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[176])))
	b8 = m.G5
	if A != b8 {
		goto U
	}
	b9 = m.G5
	if e != b9 {
		goto h
	}
	B = 1
i:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if B == 0 {
		q = aD
		r = b
		goto O
	}
	cj = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[177])))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aN == 0 {
		goto V
	}
	cl = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, b, aM)
	a = m.M
	f = cl
W:
	aO = 461
	if f == 0 {
		F = aO
		G = x
		goto g
	}
	cn = m.G31
	if f == cn {
		goto y
	}
	co = m.G30
	if f == co {
		goto y
	}
	cp = m.G5
	if f != cp {
		goto X
	}
y:
	cq = m.G31
	aQ = base.B2i32(f == cq)
Y:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if aQ == 0 {
		goto Z
	}
	cr = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[178])))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aU == 0 {
		goto aa
	}
	ct = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, b, aT)
	a = m.M
	C = ct
ab:
	if C != 0 {
		goto ac
	}
	F = 462
	G = x
g:
	h = 0
	k = d
	u = b
	v = F
	i = G
	goto a
ad:
	L = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if L != 0 {
		goto ae
	}
	bA = 0
	bB = 459
	goto r
af:
	if o == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
m:
	al = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bO = m.G20
	if al == bO {
		goto ag
	}
	bP = m.G21
	if al != bP {
		goto ad
	}
ag:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		an = 0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	an = 0
ah:
	as = 0
	d = p
	T = an
	goto u
o:
	if l2 != 1 {
		goto N
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ak {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ak + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = J
	p = J
	goto m
p:
	S = 0
	bJ = m.G1
	bK = Fn8112(m, l3, l1+l2<<2, c+56, S, c+52, l2, Q, bJ+75254, S)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bK < S {
		goto af
	}
	if l2 != 0 {
		p = o
		goto m
	}
	if o != 0 {
		p = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = I + 75254
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = I + 98896
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, I+98279, c+32)
	a = m.M
	goto b
M:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = R
	goto p
ae:
	bT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bT)+112))
	if aq != 0 {
		as = -1
		d = L
		T = aq
		goto u
	}
	bq = L
	br = 0
	bs = 459
	goto t
A:
	h = bo
	k = d
	u = b
	v = bp
	i = 0
	goto a
f:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto B
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	b0 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[179])))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aB {
		aC = Y
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aB + 1
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[179])))
	aC = b2
ak:
	ag = aC
	ah = r
	goto q
P:
	ax = m.T0[T].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ax != 0 {
		aD = q
		b = ax
		goto R
	}
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto f
	}
	bX = m.G22
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = Fn7990(m, ay, bY)
	a = m.M
	if bZ != 0 {
		goto al
	}
	bq = d
	br = r
	bs = 459
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
	X = W
	goto w
Q:
	if at <= q {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		X = V
		goto w
	}
	W = V
	aw = av
	goto v
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
S:
	b6 = m.Env.PyObject_GetAttr(m, b, aG)
	a = m.M
	e = b6
	goto T
am:
	ci = m.Env.PyUnicode_Equal(m, e, A)
	a = m.M
	B = base.B2i32(ci != 0)
	goto i
h:
	j = m.Env.PyObject_RichCompare(m, e, A, int32(2))
	a = m.M
	if j != 0 {
		goto an
	}
	h = e
	k = d
	u = b
	v = Z
	i = x
	goto a
U:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = m.G35
	if aa == ca {
		goto h
	}
	cb = m.G36
	if aa != cb {
		goto ao
	}
	if e != A {
		goto h
	}
	B = 1
	goto i
ao:
	cc = m.G17
	if aa != cc {
		goto h
	}
	if e != A {
		goto am
	}
	B = 1
	goto i
an:
	cd = m.G31
	if j == cd {
		goto C
	}
	ce = m.G30
	if j == ce {
		goto C
	}
	cf = m.G5
	if j != cf {
		goto ap
	}
C:
	cg = m.G31
	ab = base.B2i32(j == cg)
aq:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto D
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if 0 <= ab {
		B = ab
		goto i
	}
	bo = e
	bp = Z
	goto A
ap:
	ch = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	ab = ch
	goto aq
V:
	cm = m.Env.PyObject_GetAttr(m, b, aM)
	a = m.M
	f = cm
	goto W
X:
	aP = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aP < 0 {
		bo = f
		bp = aO
		goto A
	}
	aQ = aP
	goto Y
E:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = bn
	n = b
	goto c
Z:
	aX = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[180])))
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[181])))
	cw = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cv, ac, cw)
	a = m.M
	if D == 0 {
		goto ar
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aY {
		g = D
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aY + 1
	g = D
F:
	cA = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[177])))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a2 == 0 {
		goto as
	}
	cC = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, b, a1)
	a = m.M
	y = cC
at:
	N = 464
	if y != 0 {
		goto au
	}
	h = 0
	k = d
	u = b
	v = N
	i = g
	goto a
aa:
	cu = m.Env.PyObject_GetAttr(m, b, aT)
	a = m.M
	C = cu
	goto ab
ac:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		l = C
		n = b
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		l = C
		n = b
		goto c
	}
	bn = C
	goto E
G:
	F = 464
	G = x
	goto g
ar:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto av
	}
	cx = m.G11
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_GivenExceptionMatches(m, aZ, cy)
	a = m.M
	if cz == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	a0 = Fn7969(m, ac)
	a = m.M
	if a0 == 0 {
		goto G
	}
	g = a0
	goto F
as:
	cD = m.Env.PyObject_GetAttr(m, b, a1)
	a = m.M
	y = cD
	goto at
au:
	cE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cF = m.G43
	if cE == cF {
		goto aw
	}
	E = g
	a7 = -2147483647
	z = 0
	a8 = c + 60
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = z
	s = Fn7958(m, E, a8, a7)
	a = m.M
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
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		goto H
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto I
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	af = 0
	if s == af {
		F = N
		G = af
		goto g
	}
	cG = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[178])))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if bg == 0 {
		goto ay
	}
	cI = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, b, bf)
	a = m.M
	t = cI
az:
	if t != 0 {
		goto aA
	}
	h = s
	k = d
	u = b
	v = N
	i = af
	goto a
aw:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a3 + 1
aB:
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a4 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a4 + 1
aC:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto J
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	E = ad
	a7 = 2
	z = ae
	a8 = c + 56
	goto ax
ay:
	cJ = m.Env.PyObject_GetAttr(m, b, bf)
	a = m.M
	t = cJ
	goto az
aA:
	O = Fn8185(m, s, t, 0)
	a = m.M
	if O == 0 {
		h = s
		k = d
		u = b
		v = N
		i = t
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bj {
		goto L
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	if bk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		l = O
		n = b
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm == 0 {
		bn = O
		goto E
	}
	l = O
	n = b
	goto c
}
func Fn8494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, aq, bK, E, ar, Y, as, Z, at, bL, bM, aa, au, ab, av int32
	var F, bN, bO, bP, bQ, bR, aw, ac, ad, ax, bS, ay, az, ae, p, q int32
	var bT, bU, bV, bW, aA, aB, af, ag, bX, ah, bY, v, aC, aD, bZ, b0 int32
	var b1, aE, j, b2, b3, ai, aj, aF, aG, aH, aI, r, aJ, w, aK, b4 int32
	var g, aL, aM, aN, aO, b5, aP, b6, aQ, b7, b8, e, aR, b9, ca, aS int32
	var aT, aU, aV, aW, G, cb, aX, cc, ak, H, I, J, aY, K, c, x int32
	var h, i, cd, ce, aZ, cf, al, a0, am, a1, an, a2, ao, a3, a4, cg int32
	var ch, ci, a5, a6, a7, a8, d, y, a9, ba, cj, bb, ck, bc, cl, cm int32
	var l, bd, be, bf, cn, bg, co, bh, cp, cq, f, cr, cs, bi, L, bj int32
	var ct, cu, cv, cw, bk, N, bl, bm, bn, bo, bp, bq, br, O, z, P int32
	var Q, bs, bt, s, t, u, bu, bv, A, B, bw, cx, R, ap, S, bx int32
	var n, o, by, bz, k, T, bA, bB, U, bC, bD, C, V, cy, cz, cA int32
	var W, bE, bF, X, bG, bH, bI, D int32
	var cB int64
	_, _ = bP, cA
	bJ = m.G0
	b = bJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aq = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bK
	cB = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cB
	if l3 == 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto u
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto v
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 90906
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 24710
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, F+98279, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bG {
		goto l
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bH
	if bH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	bI = m.G1
	Fn8378(m, bI+90850, 546, bI+1789)
	a = m.M
	D = 0
d:
	m.G0 = b + 80
	return D
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bE {
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bF
	if bF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 90906
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 24710
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, V+98279, b+32)
	a = m.M
	goto b
L:
	C = p + 2
	goto a
M:
	C = p + 3
	goto a
e:
	aB = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bX = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[184])))
	ah = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[185])))
	bY = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bX, ah, bY)
	a = m.M
	if v == 0 {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		j = v
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aC + 1
	j = v
w:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b3 = m.G43
	if b2 == b3 {
		goto O
	}
	r = 0
	aJ = b + 60
	w = j
	aK = -2147483647
P:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	g = Fn8385(m, w, aJ, aK)
	a = m.M
	if r == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if g == 0 {
		goto n
	}
	b5 = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[186])))
	b6 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aQ == 0 {
		goto Q
	}
	b7 = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, ag, aP)
	a = m.M
	e = b7
R:
	if e != 0 {
		goto S
	}
	A = 0
	B = 549
f:
	bw = m.G1
	Fn8378(m, bw+90850, B, bw+1789)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	R = A
	ap = cx
	S = 0
T:
	if 1073741823 < ap {
		n = R
		o = S
		goto o
	}
	bx = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		n = R
		o = S
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = R
	o = S
o:
	if n == 0 {
		k = o
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		k = o
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		k = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	k = o
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bA {
		goto p
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bB
	if bB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		D = k
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bC {
		D = k
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bD
	if bD != 0 {
		D = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	D = k
	goto d
y:
	aw = (2 - l2) & 3
	if aw == 0 {
		ae = l2
		goto U
	}
	ac = l2
	ad = b + 72 + l2<<2
	ax = aw
V:
	bS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bS == 0 {
		C = ac
		goto a
	}
	ay = ac + 1
	az = ax + -1
	if az != 0 {
		ac = ay
		ad = ad + 4
		ax = az
		goto V
	}
	ae = ay
U:
	if uint32(l2+1) < 3 {
		goto e
	}
	p = ae
	q = b + 72 + ae<<2
W:
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	if bT == 0 {
		C = p
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bU != 0 {
		goto X
	}
	C = p + 1
	goto a
I:
	bQ = m.G1
	bR = Fn8419(m, l3, ar, b+56, b+72, l2, E, bQ+90906)
	a = m.M
	if bR < 0 {
		goto b
	}
	goto y
u:
	if l2 != 2 {
		goto K
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	goto e
v:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	bL = m.G1
	bM = Fn8419(m, l3, ar, b+56, b+72, l2, E, bL+90906)
	a = m.M
	if bM < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto y
J:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	goto v
X:
	bV = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bV == 0 {
		goto L
	}
	bW = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bW == 0 {
		goto M
	}
	aA = p + 4
	if aA != 2 {
		p = aA
		q = q + 16
		goto W
	}
	goto e
h:
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bu {
		A = s
		B = t
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bv
	if bv != 0 {
		A = s
		B = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	A = s
	B = t
	goto f
q:
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		goto z
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bt
	if bt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	if Q == 0 {
		A = O
		B = P
		goto f
	}
	s = O
	t = P
	u = Q
	goto h
A:
	O = d
	z = bq
	P = br
	Q = c
	goto q
r:
	bq = f
	br = 551
	goto A
n:
	bp = m.G1
	Fn8378(m, bp+90850, 548, bp+1789)
	a = m.M
	k = 0
	goto g
N:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto ac
	}
	bZ = m.G11
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aD, b0)
	a = m.M
	if b1 == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aE = Fn8384(m, ah)
	a = m.M
	if aE == 0 {
		goto n
	}
	j = aE
	goto w
O:
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF + 1
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aG + 1
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto B
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	r = aj
	aJ = b + 56
	w = ai
	aK = 2
	goto P
Q:
	b8 = m.Env.PyObject_GetAttr(m, ag, aP)
	a = m.M
	e = b8
	goto R
S:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b9 = m.G20
	if aR == b9 {
		goto af
	}
	ca = m.G21
	if aR != ca {
		goto ag
	}
af:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if aS <= 1073741823 {
		goto ah
	}
	K = 0
	c = e
	x = 0
s:
	h = 0
	i = K
i:
	if x != 0 {
		goto ai
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = m.G20
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cd != ce {
		goto aj
	}
	if aZ <= i {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = *(*int32)(unsafe.Add(a, uint32(cf+i<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if a0 < 1073741824 {
		an = al
		a2 = a0
		goto C
	}
	ao = al
D:
	d = ao
	y = i + 1
ak:
	if h == 0 {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto t
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	cj = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[186])))
	ck = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if bc == 0 {
		goto al
	}
	cl = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, af, bb)
	a = m.M
	l = cl
am:
	if l != 0 {
		goto an
	}
	s = d
	t = 550
	u = c
	goto h
E:
	if 1073741823 < ak {
		K = H
		c = I
		x = J
		goto s
	}
	aY = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		K = H
		c = I
		x = J
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	K = H
	c = I
	x = J
	goto s
ag:
	aV = 0
	aW = 549
	G = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if G != 0 {
		goto ao
	}
	O = aV
	z = e
	P = aW
	Q = 0
	goto q
ah:
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	aU = 0
	ak = aT
	H = aU
	I = e
	J = aU
	goto E
ao:
	cb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cb)+112))
	if aX == 0 {
		O = aV
		z = e
		P = aW
		Q = G
		goto q
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = cc
	H = -1
	I = G
	J = aX
	goto E
j:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a7 <= 1073741823 {
		goto ap
	}
	n = h
	o = g
	goto o
ai:
	a3 = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if a3 != 0 {
		d = a3
		y = i
		goto ak
	}
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto j
	}
	cg = m.G22
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = Fn8457(m, a4, ch)
	a = m.M
	if ci != 0 {
		goto aq
	}
	s = h
	t = 549
	u = c
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(an))) = a2 + 1
	ao = an
	goto D
aj:
	if aZ <= i {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+16+i<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a1 {
		ao = am
		goto D
	}
	an = am
	a2 = a1
	goto C
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
ap:
	a8 = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	R = h
	ap = a8
	S = g
	goto T
al:
	cm = m.Env.PyObject_GetAttr(m, af, bb)
	a = m.M
	l = cm
	goto am
an:
	bd = m.Env.PySequence_Contains(m, l, d)
	a = m.M
	if !(0 <= bd) {
		bq = l
		br = 550
		goto A
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	if bd != 0 {
		h = d
		i = y
		goto i
	}
	cn = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[186])))
	co = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if bh == 0 {
		goto ar
	}
	cp = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, g, bg)
	a = m.M
	f = cp
as:
	if f != 0 {
		goto at
	}
	s = d
	t = 551
	u = c
	goto h
ar:
	cq = m.Env.PyObject_GetAttr(m, g, bg)
	a = m.M
	f = cq
	goto as
at:
	cr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cs = m.G20
	if cr != cs {
		goto au
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+16))
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bi <= L {
		goto H
	}
	if L <= bi>>1 {
		goto H
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bj + 1
av:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L + 1
	ct = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(ct+L<<2))) = d
k:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		h = d
		i = y
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		h = d
		i = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = d
	i = y
	goto i
au:
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	bk = 0
	N = m.Env.PyObject_VectorcallMethod(m, cw, b+56, int32(-2147483646), bk)
	a = m.M
	if N == bk {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto k
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bm
	if bm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto k
H:
	cu = m.Env.PyList_Append(m, f, d)
	a = m.M
	if 0 <= cu {
		goto k
	}
	goto r
	goto r
}
func Fn9148(m *base.Module, l0 int32) {
	a := m.M
	var ao, ap, aq, ar, as, at, au, b, x, y, c, z, A, d, B, C int32
	var e, D, E, f, F, G, g, H, I, h, J, K, i, L, N, j int32
	var O, P, k, Q, R, l, S, T, n, U, V, o, W, X, p, Y int32
	var Z, q, aa, ab, r, ac, ad, s, ae, af, t, ag, ah, u, ai, aj int32
	var v, ak, al, av, am, w, aw, an, ax int32
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+196))
	if ap == 0 {
		goto a
	}
	aq = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aq != 0 {
		goto a
	}
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+24))
	if at != ar+5155 {
		goto a
	}
	au = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if au != 0 {
		goto v
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto t
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	av = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[188])))
	if 7 < w {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if aw != 104 {
		goto w
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[188]))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(an+847252+w<<2+1176))) = l0
	return
v:
	return
w:
	ax = *(*int32)(unsafe.Add(a, uint32(am)+160))
	m.T0[ax].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto v
}
func Fn9406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, bg, e, s, bh, bi, Q, D, bj, bk, bl, bm, R, E, bn, S int32
	var bo, bp, c, l, o, T, bq, U, F, br, V, bs, bt, p, W, X int32
	var Y, f, Z, bu, bv, aa, bw, ab, ac, bx, by, bz, bA, ad, ae, bB int32
	var bC, af, bD, ag, bE, ah, bF, bG, ai, aj, bH, bI, ak, al, bJ, am int32
	var an, bK, bL, bM, ao, bN, ap, aq, bO, bP, ar, as, bQ, at, bR, au int32
	var bS, av, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, q, b3, aw, b4 int32
	var ax, G, b5, ay, b6, b7, b, r, n, b8, az, H, b9, aA, ca, cb int32
	var d, aB, cc, t, cd, ce, cf, aC, cg, aD, aE, ch, ci, cj, ck, aF int32
	var aG, cl, aH, aI, cm, aJ, cn, aK, co, aL, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, I, cz, aM, aN, cA, aO, aP, cB, cC, cD, aQ, cE int32
	var aR, aS, cF, cG, aT, cH, cI, cJ, aU, aV, cK, aW, cL, aX, cM, aY int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, k, cX, u, v, aZ, g int32
	var h, i, j, cY, a0, w, J, a1, a2, x, a3, a4, y, a5, a6, z int32
	var K, a7, a8, A, a9, ba, B, bb, bc, C int32
	var bd, L, cZ, c0, c1, be, N, c2, bf, O, c3 float64
	_, _, _ = b1, cx, cV
	P = 0
	bg = m.G0
	e = bg - 48
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bh {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
		C = P
	}
k:
	m.G0 = e + 48
	return C
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto u
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	C = A
	goto k
v:
	if 1073741823 < K {
		goto w
	}
	a8 = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	A = a7
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	K = z
	a7 = c
	goto v
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	C = x
	goto k
y:
	if 1073741823 < J {
		goto z
	}
	a2 = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
z:
	x = a1
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	J = w
	a1 = b
	goto y
a:
	Fn9232(m, j)
	a = m.M
	Fn9232(m, h)
	a = m.M
	Fn9232(m, g)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cY == 0 {
		goto J
	}
	a0 = m.G1
	Fn9408(m)
	a = m.M
	Fn9254(m, a0+21924, i, a0+1766)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9265(m, l0)
	a = m.M
	C = P
	goto k
f:
	aZ = 0
	g = aZ
	h = aZ
	i = u
	j = v
	goto a
A:
	b4 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[189])))
	G = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if ay == 0 {
		goto K
	}
	b6 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, G, ax)
	a = m.M
	b = b6
L:
	r = 488
	n = 0
	if b == n {
		u = r
		v = n
		goto f
	}
	b8 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[191])))
	H = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aA == 0 {
		goto M
	}
	ca = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, H, az)
	a = m.M
	d = ca
N:
	if d != 0 {
		goto O
	}
	g = b
	h = 0
	i = r
	j = n
	goto a
B:
	u = aw
	v = 0
	goto f
I:
	if l2 != 0 {
		goto A
	}
	aw = 488
	goto B
H:
	if l2 != 0 {
		goto A
	}
	aw = 486
	goto B
G:
	bi = m.G5
	if l2 == bi {
		goto P
	}
	Q = 484
	D = 0
	if l2 == D {
		u = Q
		v = D
		goto f
	}
	bj = m.G1
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	m.Env.PyErr_SetString(m, bl, bj+30419)
	a = m.M
	u = Q
	v = D
	goto f
P:
	bm = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[189])))
	E = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(E)+4))
	S = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if S == 0 {
		goto Q
	}
	bo = m.T0[S].(func(*base.Module, int32, int32) int32)(m, E, R)
	a = m.M
	c = bo
R:
	l = 486
	o = 0
	if c != 0 {
		goto S
	}
	T = 0
	g = o
	h = T
	i = l
	j = T
	goto a
Q:
	bp = m.Env.PyObject_GetAttr(m, E, R)
	a = m.M
	c = bp
	goto R
S:
	bq = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[190])))
	F = *(*int32)(unsafe.Add(a, uint32(s)+8))
	br = *(*int32)(unsafe.Add(a, uint32(F)+4))
	V = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if V == 0 {
		goto T
	}
	bs = m.T0[V].(func(*base.Module, int32, int32) int32)(m, F, U)
	a = m.M
	p = bs
U:
	if p != 0 {
		goto V
	}
	g = o
	h = 0
	i = l
	j = c
	goto a
T:
	bt = m.Env.PyObject_GetAttr(m, F, U)
	a = m.M
	p = bt
	goto U
V:
	W = m.Env.PyObject_Size(m, p)
	a = m.M
	if W == -1 {
		g = o
		h = p
		i = l
		j = c
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto C
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	f = m.Env.PyLong_FromSsize_t(m, W)
	a = m.M
	if f == 0 {
		g = o
		h = 0
		i = l
		j = c
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G35
	if Z != bu {
		goto W
	}
	bv = m.G5
	if f == bv {
		goto X
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(aa) {
		goto Y
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = bw * (1 - aa&3)
	if ab != 0 {
		goto Z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac <= 1073741823 {
		goto aa
	}
	A = c
	goto d
c:
	if q == 0 {
		g = o
		h = f
		i = l
		j = c
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	K = b3
	a7 = q
	goto v
W:
	bH = m.G36
	if Z != bH {
		goto ab
	}
	bI = m.G5
	if f == bI {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ak) {
		goto ac
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(al) {
		goto D
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = bJ * (1 - al&3)
	if am != 0 {
		goto ad
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an <= 1073741823 {
		goto ae
	}
	A = c
	goto d
X:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bA)+48))
	if ad == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ae == 0 {
		goto g
	}
	bB = m.G41
	bC = m.G5
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, c, bC)
	a = m.M
	if bB != af {
		q = af
		goto c
	}
	bD = m.G41
	ag = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ag {
		goto g
	}
	bE = m.G41
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ah
	if ah != 0 {
		goto g
	}
	bF = m.G41
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
g:
	bG = m.G1
	ai = 0
	aj = m.G5
	Fn9341(m, c, aj, bG+98234, ai)
	a = m.M
	g = ai
	h = aj
	i = l
	j = c
	goto a
q:
	cZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	by = m.Env.PyFloat_FromDouble(m, base.F64_sub(cZ, L))
	a = m.M
	q = by
	goto c
Z:
	L = base.F64_convert_i32_s(ab)
	goto q
Y:
	bd = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	if base.F64_ne(bd, float64(-1)) != 0 {
		L = bd
		goto q
	}
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		L = float64(-1)
		goto q
	}
	g = o
	h = f
	i = l
	j = c
	goto a
aa:
	z = ac + 1
	goto m
ab:
	b2 = m.Env.PyNumber_Subtract(m, c, f)
	a = m.M
	q = b2
	goto c
p:
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bP)+48))
	if ar == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if as == 0 {
		goto h
	}
	bQ = m.G41
	at = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	if bQ != at {
		q = at
		goto c
	}
	bR = m.G41
	au = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < au {
		goto h
	}
	bS = m.G41
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = av
	if av != 0 {
		goto h
	}
	bT = m.G41
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 45
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bV
	bY = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 44
	bZ = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, bY+98679, e)
	a = m.M
	g = o
	h = f
	i = l
	j = c
	goto a
D:
	bN = m.G36
	ap = *(*int32)(unsafe.Add(a, uint32(bN)+48))
	if ap == 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if aq == 0 {
		goto p
	}
	bO = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	q = bO
	goto c
ac:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bM&1 == 0 {
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao <= 1073741823 {
		goto af
	}
	A = c
	goto d
ad:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bL = m.Env.PyLong_FromSsize_t(m, bK*(1-ak&3)-am)
	a = m.M
	q = bL
	goto c
ae:
	z = an + 1
	goto m
af:
	z = ao + 1
	goto m
K:
	b7 = m.Env.PyObject_GetAttr(m, G, ax)
	a = m.M
	b = b7
	goto L
M:
	cb = m.Env.PyObject_GetAttr(m, H, az)
	a = m.M
	d = cb
	goto N
O:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cc = m.G35
	if aB != cc {
		goto ag
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = m.G35
	if t != cd {
		goto ah
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	c1 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ce = m.Env.PyFloat_FromDouble(m, base.F64_sub(c0, c1))
	a = m.M
	k = ce
b:
	if k == 0 {
		g = b
		h = d
		i = r
		j = n
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)))
	J = cX
	a1 = k
	goto y
ag:
	cy = m.G36
	if aB != cy {
		goto ai
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = m.G36
	if I != cz {
		goto aj
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(aM) {
		goto ak
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aN) {
		goto E
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = cA * (1 - aN&3)
	if aO != 0 {
		goto al
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	if aP <= 1073741823 {
		goto am
	}
	x = b
	goto e
ah:
	cf = m.G36
	if t != cf {
		goto an
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aC) {
		goto ao
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = cg * (1 - aC&3)
	if aD != 0 {
		goto ap
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if aE <= 1073741823 {
		goto aq
	}
	x = b
	goto e
an:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if cj&1 == 0 {
		goto r
	}
	ck = m.G35
	aF = *(*int32)(unsafe.Add(a, uint32(ck)+48))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aG == 0 {
		goto r
	}
	cl = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, b, d)
	a = m.M
	k = cl
	goto b
s:
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ci = m.Env.PyFloat_FromDouble(m, base.F64_sub(c2, N))
	a = m.M
	k = ci
	goto b
ap:
	N = base.F64_convert_i32_s(aD)
	goto s
ao:
	be = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(be, float64(-1)) != 0 {
		N = be
		goto s
	}
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		N = float64(-1)
		goto s
	}
	g = b
	h = d
	i = r
	j = n
	goto a
aq:
	w = aE + 1
	goto o
r:
	aH = *(*int32)(unsafe.Add(a, uint32(t)+48))
	if aH == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if aI == 0 {
		goto i
	}
	cm = m.G41
	aJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, b, d)
	a = m.M
	if cm != aJ {
		k = aJ
		goto b
	}
	cn = m.G41
	aK = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aK {
		goto i
	}
	co = m.G41
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = aL
	if aL != 0 {
		goto i
	}
	cp = m.G41
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 45
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ct
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cr
	cu = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = e + 44
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, cu+98679, e+16)
	a = m.M
	g = b
	h = d
	i = r
	j = n
	goto a
ai:
	cW = m.Env.PyNumber_Subtract(m, b, d)
	a = m.M
	k = cW
	goto b
t:
	aU = *(*int32)(unsafe.Add(a, uint32(I)+48))
	if aU == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if aV == 0 {
		goto j
	}
	cK = m.G41
	aW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, b, d)
	a = m.M
	if cK != aW {
		k = aW
		goto b
	}
	cL = m.G41
	aX = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aX {
		goto j
	}
	cM = m.G41
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = aY
	if aY != 0 {
		goto j
	}
	cN = m.G41
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 45
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cR
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = cP
	cS = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = e + 44
	cT = m.G10
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, cS+98679, e+32)
	a = m.M
	g = b
	h = d
	i = r
	j = n
	goto a
aj:
	cG = m.G35
	if I != cG {
		goto t
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(aT) {
		goto ar
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = base.F64_convert_i32_s(cH * (1 - aT&3))
F:
	c3 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cJ = m.Env.PyFloat_FromDouble(m, base.F64_sub(O, c3))
	a = m.M
	k = cJ
	goto b
E:
	cE = m.G36
	aR = *(*int32)(unsafe.Add(a, uint32(cE)+48))
	if aR == 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if aS == 0 {
		goto t
	}
	cF = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, b, d)
	a = m.M
	k = cF
	goto b
ak:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cD&1 == 0 {
		goto E
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if aQ <= 1073741823 {
		goto as
	}
	x = b
	goto e
al:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cC = m.Env.PyLong_FromSsize_t(m, cB*(1-aM&3)-aO)
	a = m.M
	k = cC
	goto b
am:
	w = aP + 1
	goto o
as:
	w = aQ + 1
	goto o
ar:
	bf = m.Env.PyLong_AsDouble(m, b)
	a = m.M
	if base.F64_ne(bf, float64(-1)) != 0 {
		O = bf
		goto F
	}
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI != 0 {
		g = b
		h = d
		i = r
		j = n
		goto a
	}
	O = float64(-1)
	goto F
}
func Fn9608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, by, b, d, S, T, i, U, V, bz, L, N, W, X, Y, bA int32
	var bB, j, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, B, aj, C, bC int32
	var bD, bE, g, q, bF, bG, bH, ak, al, am, D, O, bI, bJ, bK, an int32
	var ao, bL, bM, k, ap, aq, bN, ar, bO, as, bP, bQ, e, at, au, av int32
	var h, bR, aw, bS, bT, ax, bU, bV, bW, bX, ay, E, az, aA, aB, aC int32
	var aD, aE, aF, bY, P, bZ, w, aG, aH, b0, b1, b2, aI, l, b3, aJ int32
	var b4, aK, b5, b6, f, aL, aM, b7, aN, b8, aO, b9, ca, n, cb, aP int32
	var cc, aQ, cd, ce, t, aR, aS, cf, cg, Q, R, aT, aU, aV, aW, aX int32
	var u, x, aY, aZ, o, a0, a1, a2, a3, a4, a5, F, ch, a6, ci, a7 int32
	var cj, ck, a8, G, a9, ba, bb, bc, bd, r, be, bf, bg, y, v, z int32
	var bh, bi, H, I, bj, bk, c, bl, A, J, bm, bn, bo, bp, bq, br int32
	var bs, K, cl, cm, cn, bt, bu, bv, bw, bx, s int32
	var co int64
	_, _ = bE, cn
	p = 0
	by = m.G0
	b = by - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == p {
		s = p
		goto c
	}
	S = 1
	if S < l2 {
		goto G
	}
	T = S
H:
	i = m.Env.PyTuple_FromArray(m, l1+4, T+-1)
	a = m.M
	if i != 0 {
		goto I
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		s = p
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V == 0 {
		bs = p
		goto i
	}
	s = p
c:
	m.G0 = b + 80
	return s
b:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	bx = m.G1
	Fn9448(m, bx+12306, 514, bx+741)
	a = m.M
	s = p
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 12525
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 98896
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, K+98279, b+32)
	a = m.M
	goto b
i:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = bs
	goto c
I:
	bz = m.G1
	co = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto m
	}
	if l2 == 0 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
J:
	X = 1
	if l2 < X {
		goto L
	}
	Y = X
M:
	bA = m.G1
	bB = Fn9537(m, l3, l1+l2<<2, b+64, d, b+60, Y, L, bA+12525, 1)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bB < 0 {
		goto N
	}
	if 0 < l2 {
		g = j
		goto e
	}
	Z = (1 - l2) & 7
	if Z == 0 {
		ae = l2
		goto O
	}
	aa = l2
	ab = Z
P:
	if j == 0 {
		goto l
	}
	ac = aa + 1
	ad = ab + -1
	if ad != 0 {
		aa = ac
		ab = ad
		goto P
	}
	ae = ac
O:
	if uint32(l2+6) < 7 {
		g = j
		goto e
	}
	af = ae + -1
Q:
	if j == 0 {
		goto l
	}
	ag = af + 8
	if ag != 0 {
		af = ag
		goto Q
	}
	g = j
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto R
	}
	bF = m.G1
	bG = m.G6
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+46286)
	a = m.M
	c = 515
a:
	bl = m.G1
	Fn9448(m, bl+12306, c, bl+741)
	a = m.M
	A = 0
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bm {
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bn
	if bn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		s = A
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		s = A
		goto c
	}
	bs = A
	goto i
G:
	T = l2
	goto H
m:
	if l2 < 1 {
		goto S
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	g = B
	goto e
L:
	Y = l2
	goto M
N:
	if j == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 12525
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 98896
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, C+98279, b)
	a = m.M
	goto b
R:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	al = b + 68
	am = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[193])))
	O = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[194])))
	if O != bI {
		goto V
	}
	an = 24
W:
	ao = *(*int32)(unsafe.Add(a, uint32(D+an)))
	if ao == 0 {
		goto p
	}
	bL = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, D, al, -2147483646, 0)
	a = m.M
	k = bL
X:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if k != 0 {
		goto Y
	}
	c = 515
	goto a
p:
	bM = m.Env.PyObject_VectorcallDict(m, D, al, int32(-2147483646), int32(0))
	a = m.M
	k = bM
	goto X
V:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(O)+85)))
	if bJ&8 == 0 {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(O)+28))
	an = bK
	goto W
Y:
	bN = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[195])))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if as == 0 {
		goto Z
	}
	bP = m.T0[as].(func(*base.Module, int32, int32) int32)(m, k, ar)
	a = m.M
	e = bP
aa:
	if e == 0 {
		r = k
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	av = 0
	h = m.Env.PyDict_Copy(m, d)
	a = m.M
	if h != 0 {
		goto ab
	}
	y = av
	v = e
	z = 515
g:
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if y == 0 {
		c = z
		goto a
	}
	H = y
	I = z
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		c = I
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		c = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	c = I
	goto a
Z:
	bQ = m.Env.PyObject_GetAttr(m, k, ar)
	a = m.M
	e = bQ
	goto aa
d:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bf
	if bf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	bg = 515
	if e == 0 {
		c = bg
		goto a
	}
	y = 0
	v = e
	z = bg
	goto g
ab:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+64))
	if aw == 0 {
		goto ad
	}
	bS = m.G1
	bT = m.Env.Py_EnterRecursiveCall(m, bS+15237)
	a = m.M
	if bT != 0 {
		r = h
		goto d
	}
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, e, i, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ax != 0 {
		E = ax
		goto u
	}
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU != 0 {
		r = h
		goto d
	}
	bV = m.G1
	bW = m.G12
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	m.Env.PyErr_SetString(m, bX, bV+46857)
	a = m.M
	r = h
	goto d
u:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	aF = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[196])))
	P = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[197])))
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bY, P, bZ)
	a = m.M
	if w == 0 {
		goto ae
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		l = w
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aG + 1
	l = w
y:
	b3 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[198])))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aK == 0 {
		goto af
	}
	b5 = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, l, aJ)
	a = m.M
	f = b5
ag:
	if f != 0 {
		goto ah
	}
	y = av
	v = l
	z = 516
	goto g
ad:
	ay = m.Env.PyObject_Call(m, e, i, h)
	a = m.M
	if ay == 0 {
		r = h
		goto d
	}
	E = ay
	goto u
ae:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto z
	}
	b0 = m.G11
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aH, b1)
	a = m.M
	if b2 != 0 {
		goto ai
	}
	c = 516
	goto a
z:
	aI = Fn9455(m, P)
	a = m.M
	if aI != 0 {
		l = aI
		goto y
	}
	c = 516
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
af:
	b6 = m.Env.PyObject_GetAttr(m, l, aJ)
	a = m.M
	f = b6
	goto ag
ah:
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	b7 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[199])))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if aO == 0 {
		goto aj
	}
	b9 = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, g, aN)
	a = m.M
	n = b9
ak:
	if n != 0 {
		goto al
	}
	H = f
	I = 516
	goto ac
aj:
	ca = m.Env.PyObject_GetAttr(m, g, aN)
	a = m.M
	n = ca
	goto ak
al:
	cb = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[200])))
	cc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aQ == 0 {
		goto am
	}
	cd = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, n, aP)
	a = m.M
	t = cd
an:
	if t != 0 {
		goto ao
	}
	y = f
	v = n
	z = 516
	goto g
am:
	ce = m.Env.PyObject_GetAttr(m, n, aP)
	a = m.M
	t = ce
	goto an
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	cf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cg = m.G43
	if cf == cg {
		goto ap
	}
	aX = -2147483647
	u = 0
	x = f
	aY = b + 68
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	aZ = 0
	o = Fn9439(m, x, aY, aX, aZ)
	a = m.M
	if u == aZ {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	F = 516
	if o == 0 {
		c = F
		goto a
	}
	ch = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[201])))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if a7 == 0 {
		goto ar
	}
	cj = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, g, a6, o)
	a = m.M
	a8 = cj
as:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if a8 < 0 {
		goto at
	}
	if 1073741823 < G {
		goto E
	}
	a9 = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		A = ba
		goto n
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	A = bc
	goto n
ap:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aT {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aT + 1
au:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
av:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto F
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aX = 2
	u = R
	x = Q
	aY = b + 64
	goto aq
ar:
	ck = m.Env.PyObject_SetAttr(m, g, a6, o)
	a = m.M
	a8 = ck
	goto as
at:
	if 1073741823 < G {
		c = F
		goto a
	}
	bd = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		c = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = F
	goto a
}
