//go:build !arm64 && !amd64

package p90

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p89"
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 90544
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 30434
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+123345, b)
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
	Fn388(m, bm+90501, 4231, bm+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 90544
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30434
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+123345, b+32)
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
	Fn388(m, a7+90501, x, a7+2422)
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
	bu = Fn524(m, l3, af, b+64, T, b+80, l2, B, bt+90544, T)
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
	bp = Fn524(m, l3, af, b+64, P, b+80, l2, B, bo+90544, P)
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
	Fn388(m, a1+90501, 4245, a1+2422)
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
	Fn388(m, aX+90501, 4248, aX+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 83184
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 30434
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+123345, b)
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
	Fn388(m, bm+83165, 4441, bm+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 83184
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30434
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+123345, b+32)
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
	Fn388(m, a7+83165, x, a7+2422)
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
	bu = Fn524(m, l3, af, b+64, T, b+80, l2, B, bt+83184, T)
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
	bp = Fn524(m, l3, af, b+64, P, b+80, l2, B, bo+83184, P)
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
	Fn388(m, a1+83165, 4471, a1+2422)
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
	Fn388(m, aX+83165, 4474, aX+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 10828
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 30434
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+123345, b)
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
	Fn388(m, bm+10809, 4478, bm+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 10828
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30434
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+123345, b+32)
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
	x = 4494
	y = c
g:
	a7 = m.G1
	Fn388(m, a7+10809, x, a7+2422)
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
	bu = Fn524(m, l3, af, b+64, T, b+80, l2, B, bt+10828, T)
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
	bp = Fn524(m, l3, af, b+64, P, b+80, l2, B, bo+10828, P)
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
	Fn388(m, a1+10809, 4494, a1+2422)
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
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[10])))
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
	Fn388(m, aX+10809, 4497, aX+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 84545
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 30434
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+123345, b)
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
	Fn388(m, bm+84526, 4501, bm+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 84545
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30434
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+123345, b+32)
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
	x = 4515
	y = c
g:
	a7 = m.G1
	Fn388(m, a7+84526, x, a7+2422)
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
	bu = Fn524(m, l3, af, b+64, T, b+80, l2, B, bt+84545, T)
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
	bp = Fn524(m, l3, af, b+64, P, b+80, l2, B, bo+84545, P)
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
	Fn388(m, a1+84526, 4515, a1+2422)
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
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[11])))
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
	Fn388(m, aX+84526, 4518, aX+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 3278
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 30434
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+123345, b)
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
	Fn388(m, bm+3259, 5026, bm+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 3278
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30434
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+123345, b+32)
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
	x = 5051
	y = c
g:
	a7 = m.G1
	Fn388(m, a7+3259, x, a7+2422)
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
	bu = Fn524(m, l3, af, b+64, T, b+80, l2, B, bt+3278, T)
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
	bp = Fn524(m, l3, af, b+64, P, b+80, l2, B, bo+3278, P)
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
	Fn388(m, a1+3259, 5051, a1+2422)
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
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[12])))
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
	Fn388(m, aX+3259, 5054, aX+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 41377
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 30434
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+123345, b)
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
	Fn388(m, bm+41358, 5370, bm+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 41377
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30434
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+123345, b+32)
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
	x = 5401
	y = c
g:
	a7 = m.G1
	Fn388(m, a7+41358, x, a7+2422)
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
	bu = Fn524(m, l3, af, b+64, T, b+80, l2, B, bt+41377, T)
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
	bp = Fn524(m, l3, af, b+64, P, b+80, l2, B, bo+41377, P)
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
	Fn388(m, a1+41358, 5401, a1+2422)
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
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[13])))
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
	Fn388(m, aX+41358, 5404, aX+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 19767
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 30434
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+123345, b)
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
	Fn388(m, bm+19748, 5576, bm+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 19767
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30434
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+123345, b+32)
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
	x = 5592
	y = c
g:
	a7 = m.G1
	Fn388(m, a7+19748, x, a7+2422)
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
	bu = Fn524(m, l3, af, b+64, T, b+80, l2, B, bt+19767, T)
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
	bp = Fn524(m, l3, af, b+64, P, b+80, l2, B, bo+19767, P)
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
	Fn388(m, a1+19748, 5592, a1+2422)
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
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[14])))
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
	Fn388(m, aX+19748, 5595, aX+2422)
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
	bT = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	cM = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[16])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 19620
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H + 30434
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, H+123345, b+16)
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
	Fn388(m, bR+19609, 5755, bR+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 19620
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 30434
	cJ = m.G10
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, ac+123345, b+48)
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
	x = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[17])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[17])))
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
	b0 = Fn524(m, l3, aC, b+72, ak, b+88, l2, G, bZ+19620, ak)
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
	bV = Fn524(m, l3, aC, b+72, ah, b+88, l2, G, bU+19620, ah)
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
	Fn388(m, bI+19609, Z, bI+2422)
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
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[17])))
	J = cc
	ao = aN
	goto s
aa:
	if aP == 0 {
		goto ab
	}
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[18])))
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
	Fn388(m, bF+19609, w, bF+2422)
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
	cq = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[19])))
	n = Fn760(m, a0+900604, c, cq)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 30500
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, a2+30205, b)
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
	Fn388(m, bs+19609, az, bs+2422)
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
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[18])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	ch = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[21])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 104683
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 30434
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, z+123345, b)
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
	Fn936(m, br+104663, 35, br+789)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 104683
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30434
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, H+123345, b+32)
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
	bK = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[22])))
	W = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[23])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[24])))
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
	bA = Fn1068(m, l3, ae, b+56, b+72, l2, y, bz+104683)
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
	bv = Fn1068(m, l3, ae, b+56, b+72, l2, y, bu+104683)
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
	Fn936(m, ba+104663, 37, ba+789)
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
	Fn936(m, bg+104663, 40, bg+789)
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
	Fn936(m, bf+104663, 40, bf+789)
	a = m.M
	goto F
X:
	u = cd
	goto Y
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
	bl = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	b7 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[26])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 112873
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 30434
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, x+123345, b)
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
	Fn1370(m, bj+112842, 698, bj+2819)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 112873
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 30434
	b4 = m.G10
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, E+123345, b+32)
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
	bz = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[27])))
	R = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[28])))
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
	al = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[29])))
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
	Fn1370(m, a4+112842, A, a4+2819)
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
	bs = Fn1495(m, l3, X, b+64, N, b+56, l2, w, br+112873, N)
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
	bn = Fn1495(m, l3, X, b+64, J, b+56, l2, w, bm+112873, J)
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
	Fn1370(m, a5+112842, 699, a5+2819)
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
	an = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[30])))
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
	ap = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[31])))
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
	l = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[32])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[33])))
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
	Fn1370(m, aT+112842, 706, aT+2819)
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
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[34])))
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
	cF = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 24492
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 123923
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, C+123345, b)
	a = m.M
c:
	bI = m.G1
	Fn1370(m, bI+24478, 1188, bI+2819)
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
	Fn1370(m, bC+24478, 1208, bC+2819)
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
	Fn1370(m, bB+24478, j, bB+2819)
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
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[36])))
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
	bY = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[27])))
	X = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[37])))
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
	bM = Fn1495(m, l3, l1+l2<<2, b+64, T, b+60, l2, R, bL+24492, T)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 24492
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 123923
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, A+123345, b+32)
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
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[38])))
	cy = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cz = m.G17
	if cy != cz {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
ao:
	ag = 1208
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[39])))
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
	b8 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 44857
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 30434
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, q+123345, b+16)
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
	Fn3437(m, aM+44790, 102, aM+1025)
	a = m.M
	h = 0
c:
	m.G0 = b + 192
	return h
E:
	aN = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[46])))
	V = *(*int32)(unsafe.Add(a, uint32(b)+148))
	W = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[47])))
	if aO < 1 {
		goto z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if b1 != 44 {
		goto z
	}
	aP = m.G1
	aQ = aO + -1
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[47]))) = aQ
	d = *(*int32)(unsafe.Add(a, uint32(aP+926020+aQ<<2)+1952))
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
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[48])))
	b6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[49])))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[50])))
	b7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[51])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at + 44857
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bX
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, at+114032, b+48)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r + 44857
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r + 30434
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, r+123345, b+64)
	a = m.M
	goto a
w:
	if l2 != 2 {
		goto D
	}
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 44857
	bM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, U+114032, b)
	a = m.M
	goto a
x:
	bw = m.G1
	bx = Fn3632(m, l3, l1+l2<<2, b+96, b+144, l2, Q, bw+44857)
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
	Fn3437(m, a7+44790, 102, a7+1025)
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
	b8 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 44857
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 30434
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, q+123345, b+16)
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
	Fn3437(m, aM+44790, 118, aM+1025)
	a = m.M
	h = 0
c:
	m.G0 = b + 192
	return h
E:
	aN = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[52])))
	V = *(*int32)(unsafe.Add(a, uint32(b)+148))
	W = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[53])))
	if aO < 1 {
		goto z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if b1 != 44 {
		goto z
	}
	aP = m.G1
	aQ = aO + -1
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[53]))) = aQ
	d = *(*int32)(unsafe.Add(a, uint32(aP+926020+aQ<<2)+1988))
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
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[48])))
	b6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[54])))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[50])))
	b7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[51])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at + 44857
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bX
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, at+114032, b+48)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r + 44857
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r + 30434
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, r+123345, b+64)
	a = m.M
	goto a
w:
	if l2 != 2 {
		goto D
	}
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 44857
	bM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, U+114032, b)
	a = m.M
	goto a
x:
	bw = m.G1
	bx = Fn3632(m, l3, l1+l2<<2, b+96, b+144, l2, Q, bw+44857)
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
	Fn3437(m, a7+44790, 118, a7+1025)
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
func Fn5273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, be, b, E, F, G, Z, H, aa, I, ab, J, ac, K, ad, bf int32
	var ae, bg, af, bh, ag, bi, ah, h, ai, bj, aj, bk, ak, i, bl, L int32
	var bm, N, bn, p, al, am, q, an, O, P, Q, ao, R, ap, S, aq int32
	var bo, ar, bp, as, T, bq, at, br, au, j, bs, av, aw, bt, bu, bv int32
	var d, e, ax, r, U, V, W, ay, bw, az, aA, g, bx, by, aB, aC int32
	var aD, aE, c, aF, aG, aH, aI, aJ, bz, k, bA, bB, bC, bD, bE, s int32
	var aK, aL, l, aM, aN, aO, aP, aQ, aR, f, t, aS, aT, u, aU, aV int32
	var v, aW, aX, w, aY, aZ, x, a0, a1, X, y, bF, bG, bH, z, a2 int32
	var a3, A, a4, a5, B, a6, a7, C, a8, a9, D, ba, bb, bc, n int32
	var bd, bI, bJ, bK, Y int64
	_, _, _, _ = bs, bv, bx, bH
	o = 0
	be = m.G0
	b = be - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	E = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	if l3 == o {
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
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 90705
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30434
	bs = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto B
	}
	av = j + 6331
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	if l2 < 3 {
		goto D
	}
	aw = 5
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, j+123345, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	if a7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	bc = m.G1
	Fn5024(m, bc+90671, 202, bc+2224)
	a = m.M
	n = 0
c:
	m.G0 = b + 128
	return n
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 90705
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30434
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, y+123345, b+32)
	a = m.M
	goto e
a:
	ax = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[58])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[59])))
	if ay < 1 {
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bw != 28 {
		goto v
	}
	az = m.G1
	aA = ay + -1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[59]))) = aA
	g = *(*int32)(unsafe.Add(a, uint32(az+936884+aA<<2)+1972))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(g))) = Y
	bx = m.Env.PyObject_Init(m, g, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
F:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aF {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aF + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	aH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aH {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aH + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ + 1
K:
	bz = m.G2
	k = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60])))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64])))
	s = Fn5250(m, bA, bz+3167, bB, c, bC, bD, bE)
	a = m.M
	if s == 0 {
		l = c
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		f = s
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL == 0 {
		aQ = c
		aR = s
		goto w
	}
	f = s
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aV
	if aV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		n = f
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		n = f
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		n = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	n = f
	goto c
p:
	switch l2 + -3 {
	case 0:
		O = o
		P = 0
		goto x
	case 1:
		am = o
		goto y
	case 2:
		goto L
	default:
		goto A
	}
q:
	bf = m.G1
	ae = 0
	bg = Fn5240(m, l3, l1+l2<<2, b+64, b+96, l2, F, bf+90705, ae)
	a = m.M
	if bg < ae {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af != 0 {
		h = af
		goto M
	}
	bh = m.G30
	ag = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ag {
		goto N
	}
	bi = m.G30
	*(*int32)(unsafe.Add(a, uint32(bi))) = ag + 1
N:
	ah = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	h = ah
M:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ai != 0 {
		i = ai
		goto O
	}
	bj = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < aj {
		goto P
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = aj + 1
P:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ak
	i = ak
O:
	if 2 < uint32(l2) {
		d = i
		e = h
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bl != 0 {
		goto Q
	}
	X = l2
	goto j
r:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	goto q
s:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	goto r
t:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	goto s
u:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto t
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	goto u
Q:
	L = l2 + 1
	if L == 3 {
		d = i
		e = h
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b+96+L<<2)))
	if bm == 0 {
		X = L
		goto j
	}
	N = l2 + 2
	if N == 3 {
		d = i
		e = h
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+96+N<<2)))
	if bn == 0 {
		X = N
		goto j
	}
	d = i
	e = h
	goto a
x:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	if P != 0 {
		T = P
		goto Z
	}
	bo = m.G30
	ar = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ar {
		goto aa
	}
	bp = m.G30
	*(*int32)(unsafe.Add(a, uint32(bp))) = ar + 1
aa:
	as = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	T = as
Z:
	if O != 0 {
		d = O
		e = T
		goto a
	}
	bq = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < at {
		goto ab
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = at + 1
ab:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	d = au
	e = T
	goto a
y:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	O = am
	P = q
	goto x
L:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	am = p
	goto y
B:
	av = j + 7301
	goto C
D:
	aw = 3
	goto E
w:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	f = aR
	goto d
k:
	aM = m.G1
	Fn5024(m, aM+90671, 202, aM+2224)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		f = 0
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	aP = 0
	if aO != 0 {
		f = aP
		goto d
	}
	aQ = l
	aR = aP
	goto w
v:
	by = *(*int32)(unsafe.Add(a, uint32(r)+152))
	aB = m.T0[by].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if aB != 0 {
		c = aB
		goto F
	}
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		l = aC
		goto k
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	l = aE
	goto k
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
	Fn6832(m, by+74178, i, by+1506)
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
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[65])))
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
	m.Env.PyErr_SetString(m, bE, bC+34428)
	a = m.M
	i = ai
	goto b
X:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aj
	ak = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[66])))
	Q = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[67])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[68])))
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
	bZ = m.Env.PyErr_Format(m, bY, bW+30297, b)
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
	bz = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	co = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[70])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 58247
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, y+123345, b)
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
	Fn8947(m, bx+58213, 566, bx+967)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 58247
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 30434
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, G+123345, b+32)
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
	ak = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[71])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[72])))
	T = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[73])))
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
	az = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[74])))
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
	Fn8947(m, bo+58213, e, bo+967)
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
	bG = Fn9245(m, l3, aa, b+64, P, b+56, l2, x, bF+58247, P)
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
	bB = Fn9245(m, l3, aa, b+64, L, b+56, l2, x, bA+58247, L)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[75])))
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
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[76])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[77])))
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
	b7 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[79])))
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
	q = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[80])))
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
	ct = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[81])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 42468
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 123923
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, v+123345, b)
	a = m.M
b:
	bj = m.G1
	Fn8947(m, bj+42434, 661, bj+967)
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
	Fn8947(m, bg+42434, d, bg+967)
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
	P = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[82])))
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
	bn = Fn9245(m, l3, l1+l2<<2, b+56, F, b+52, l2, D, bm+42468, F)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 42468
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 123923
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, t+123345, b+32)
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
	V = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[83])))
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
	bG = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[72])))
	G = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[84])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[85])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[89])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[87])))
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
	ci = m.Env.Py_EnterRecursiveCall(m, ch+19374)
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
	m.Env.PyErr_SetString(m, cm, ck+55649)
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
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[86])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[87])))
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
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[72])))
	J = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[88])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[87])))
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
	Fn8947(m, bU+86914, g, bU+967)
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
	bN = 30434
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM + bN
	c0 = m.G25
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, bM+59554, b+64)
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
	m.Env.PyErr_SetString(m, b1, bZ+78268)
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
	b6 = m.Env.PyErr_Format(m, b5, b3+81690, b)
	a = m.M
	g = 1523
	goto a
O:
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[90])))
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
	cm = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[72])))
	Z = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[91])))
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
	cf = m.Env.PyErr_Format(m, ce, cc+123429, b+32)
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
	aF = 30434
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE + aF
	cg = m.G25
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, aE+59554, b+48)
	a = m.M
	aG = 0
	j = U
	k = d
	l = aC
	n = aG
	o = aG
	goto b
Y:
	aF = 123923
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
	cA = m.Env.PyErr_Format(m, cz, cx+81690, b+16)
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
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[92])))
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
	cI = m.Env.Py_EnterRecursiveCall(m, cH+19374)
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
	m.Env.PyErr_SetString(m, cM, cK+55649)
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
	t = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[93])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[94])))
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
	bN = 123923
	goto J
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
	cG = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[95])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 5744
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 123923
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, D+123345, b)
	a = m.M
a:
	bz = m.G1
	Fn10022(m, bz+5720, 437, bz+1738)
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
	Fn10022(m, bu+5720, V, bu+1738)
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
	ac = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[96])))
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
	bF = Fn10194(m, l3, l1+l2<<2, b+56, b+52, l2, L, bE+5744)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 5744
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 123923
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, B+123345, b+32)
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
	ao = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[96])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[97])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[98])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[99])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[98])))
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
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[100])))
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
	cn = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[101])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 64698
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 123923
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, v+123345, b)
	a = m.M
b:
	bj = m.G1
	Fn10781(m, bj+64495, 859, bj+933)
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
	X = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[103])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[103])))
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
	Fn10781(m, bd+64495, d, bd+933)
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
	O = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[102])))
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
	bn = Fn10947(m, l3, l1+l2<<2, b+64, b+60, l2, C, bm+64698)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 64698
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 123923
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, t+123345, b+32)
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
	ah = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[104])))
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
	aj = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[105])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[106])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[107])))
	F = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[108])))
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
	aQ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[109])))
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
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[110])))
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
	at = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[111])))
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
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[112])))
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
	al = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	an = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[115])))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[116])))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[117])))
	F = Fn11334(m, b+92, b+96, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[118]))) = F
	if F == 0 {
		goto a
	}
	j = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	G = Fn11334(m, b+88, b+96, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124]))) = G
	if G == 0 {
		goto a
	}
	s = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[115])))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[126])))
	aC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117])))
	H = Fn11334(m, b+84, b+96, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[127]))) = H
	if H == 0 {
		goto a
	}
	f = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	I = Fn11334(m, b+80, b+96, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135]))) = I
	if I == 0 {
		goto a
	}
	g = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	J = Fn11334(m, b+76, b+96, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142]))) = J
	if J == 0 {
		goto a
	}
	e = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	K = Fn11334(m, b+72, b+96, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152]))) = K
	if K == 0 {
		goto a
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	A = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[115])))
	bc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[154])))
	bd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[155])))
	N = Fn11334(m, b+68, b+96, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[156]))) = N
	if N == L {
		goto a
	}
	d = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	O = Fn11334(m, b+64, b+96, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162]))) = O
	if O == 0 {
		goto a
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	B = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[115])))
	bv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[154])))
	bw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[155])))
	Q = Fn11334(m, b+60, b+96, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[164]))) = Q
	if Q == P {
		goto a
	}
	n = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[166])))
	bD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[167])))
	R = Fn11334(m, b+56, b+96, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[168]))) = R
	if R == 0 {
		goto a
	}
	o = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	bI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[171])))
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[172])))
	S = Fn11334(m, b+52, b+96, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173]))) = S
	if S == 0 {
		goto a
	}
	h = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	T = Fn11334(m, b+48, b+96, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180]))) = T
	if T == 0 {
		goto a
	}
	k = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184])))
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[185])))
	U = Fn11334(m, b+44, b+96, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186]))) = U
	if U == 0 {
		goto a
	}
	i = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189])))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[190])))
	V = Fn11334(m, b+40, b+96, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[191]))) = V
	if V == 0 {
		goto a
	}
	t = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[115])))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[193])))
	ce = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[194])))
	W = Fn11334(m, b+36, b+96, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[195]))) = W
	if W == 0 {
		goto a
	}
	u = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[115])))
	ci = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[197])))
	cj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[198])))
	X = Fn11334(m, b+32, b+96, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[199]))) = X
	if X == 0 {
		goto a
	}
	p = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[115])))
	co = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[201])))
	cp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[202])))
	Y = Fn11334(m, b+28, b+96, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[203]))) = Y
	if Y == 0 {
		goto a
	}
	l = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[115])))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[166])))
	cx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[205])))
	Z = Fn11334(m, b+24, b+96, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[206]))) = Z
	if Z == 0 {
		goto a
	}
	v = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[115])))
	cB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[171])))
	cC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[208])))
	aa = Fn11334(m, b+20, b+96, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[209]))) = aa
	if aa == 0 {
		goto a
	}
	w = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[115])))
	cG = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[211])))
	cH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[212])))
	ab = Fn11334(m, b+16, b+96, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[213]))) = ab
	if ab == 0 {
		goto a
	}
	q = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[115])))
	cM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[216])))
	cN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[217])))
	ac = Fn11334(m, b+12, b+96, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[218]))) = ac
	if ac == 0 {
		goto a
	}
	x = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[115])))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[220])))
	cS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[221])))
	ad = Fn11334(m, b+8, b+96, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[222]))) = ad
	if ad == 0 {
		goto a
	}
	y = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[115])))
	cW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[224])))
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[225])))
	ae = Fn11334(m, b+4, b+96, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[226]))) = ae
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
	cv = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[227])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 112280
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 123923
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, H+123345, b)
	a = m.M
b:
	bo = m.G1
	Fn11698(m, bo+112215, 124, bo+1714)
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
	Fn11698(m, bj+112215, f, bj+1714)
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
	Y = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[228])))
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
	bs = Fn11866(m, l3, l1+l2<<2, b+64, Q, b+60, l2, O, br+112280, Q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 112280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 123923
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, F+123345, b+32)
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
	bD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[229])))
	R = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[230])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[231])))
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
	m.Env.PyErr_SetString(m, cn, cl+54851)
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
	ar = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[232])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[233])))
	bW = m.Env.PyDict_SetItem(m, d, bV, c)
	a = m.M
	if bW < 0 {
		goto x
	}
	ay = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[234])))
	bY = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[235])))
	bZ = m.Env.PyDict_SetItem(m, d, bX, bY)
	a = m.M
	if bZ < 0 {
		goto x
	}
	b0 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[236])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[236])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[237])))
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
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[238])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[239])))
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
	J = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[240])))
	T = *(*int32)(unsafe.Add(a, uint32(J)+4))
	co = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[241])))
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
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[242])))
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
	cc = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[244])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30434
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, t+123345, b)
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
	Fn13203(m, bo+100520, 108, bo+2568)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, C+123345, b+32)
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
	al = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[245])))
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
	Fn13203(m, bb+100520, c, bb+2568)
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
	bw = Fn13324(m, l3, Z, b+64, b+80, l2, s, bv+103078, ah)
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
	br = Fn13324(m, l3, Z, b+64, b+80, l2, s, bq+103078, ad)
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
	ar = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[246])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[247])))
	R = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[248])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[249])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[250])))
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
	m.Env.PyErr_SetString(m, b1, bZ+54851)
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
	x = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[251])))
	U = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[252])))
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
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[253])))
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
