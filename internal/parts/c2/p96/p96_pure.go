//go:build !arm64 && !amd64

package p96

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p95"
	"unsafe"
)

func Fn666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, b, an, bD, A, ao, T, ap, U, aq, bE, bF, V, ar, W, as int32
	var B, bG, bH, bI, bJ, bK, at, X, Y, au, bL, av, aw, Z, n, o int32
	var bM, bN, bO, bP, ax, bQ, aa, ab, ac, ay, bR, d, t, bS, ad, k int32
	var bT, az, ae, aA, af, aB, bU, ag, f, g, bV, aC, bW, aD, bX, bY int32
	var c, ah, bZ, b0, b1, aE, b2, b3, p, q, aF, aG, ai, aj, aH, aI int32
	var l, h, C, D, r, aJ, aK, aL, aM, aN, aO, E, aP, aQ, aR, aS int32
	var aT, u, aU, aV, ak, aW, b4, aX, b5, b6, e, al, b7, aY, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, F, v, cj, ck, w, am, aZ int32
	var a0, a1, cl, cm, x, a2, a3, a4, cn, a5, a6, s, G, H, a7, I int32
	var a8, a9, ba, bb, bc, bd, J, be, bf, K, bg, bh, L, bi, bj, N int32
	var bk, bl, bm, i, j, bn, bo, bp, bq, br, bs, O, bt, bu, P, bv int32
	var bw, y, Q, co, cp, cq, R, bx, by, S, bz, bA, bB, z int32
	var cr int64
	_, _ = bI, cq
	bC = m.G0
	b = bC - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	an = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	cr = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	if l3 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto x
	}
	ao = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto y
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 33081
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21106
	bG = m.G13
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, B+104387, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bz {
		goto h
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bA
	if bA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	bB = m.G1
	Fn557(m, bB+33069, 179, bB+1090)
	a = m.M
	z = 0
e:
	m.G0 = b + 96
	return z
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = by
	if by != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 33081
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 21106
	co = m.G13
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, Q+104387, b+32)
	a = m.M
	goto c
I:
	y = n + 2
	goto a
J:
	y = n + 3
	goto a
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ay {
		d = ac
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ay + 1
	bR = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	d = bR
K:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(t)+92))
	ad = bS
L:
	k = *(*int32)(unsafe.Add(a, uint32(ad)))
	if k == 0 {
		goto M
	}
	bT = m.G5
	if k != bT {
		goto N
	}
M:
	az = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if az != 0 {
		ad = az
		goto L
	}
	ae = 0
	ag = ae
	f = ae
	g = ae
O:
	bV = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[2])))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aD == 0 {
		goto P
	}
	bX = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, d, aC)
	a = m.M
	c = bX
Q:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	if c != 0 {
		goto R
	}
	bZ = m.G4
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = Fn556(m, t, b0)
	a = m.M
	if b1 != 0 {
		goto S
	}
	G = ah
	H = 182
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	I = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ag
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
	if f == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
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
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if J == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	bm = m.G1
	Fn557(m, bm+33069, H, bm+1090)
	a = m.M
	i = G
	j = 0
g:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if c == 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if i == 0 {
		goto r
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto r
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto s
	}
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		goto s
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bu
	if bu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		z = j
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bv {
		z = j
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bw
	if bw != 0 {
		z = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	z = j
	goto e
A:
	at = (2 - l2) & 3
	if at == 0 {
		Z = l2
		goto T
	}
	X = l2
	Y = b + 56 + l2<<2
	au = at
U:
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bL == 0 {
		y = X
		goto a
	}
	av = X + 1
	aw = au + -1
	if aw != 0 {
		X = av
		Y = Y + 4
		au = aw
		goto U
	}
	Z = av
T:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = Z
	o = b + 56 + Z<<2
V:
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if bM == 0 {
		y = n
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bN != 0 {
		goto W
	}
	y = n + 1
	goto a
F:
	bJ = m.G1
	bK = Fn638(m, l3, ao, b+64, b+56, l2, A, bJ+33081)
	a = m.M
	if bK < 0 {
		goto c
	}
	goto A
x:
	if l2 != 2 {
		goto H
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto f
y:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	bE = m.G1
	bF = Fn638(m, l3, ao, b+64, b+56, l2, A, bE+33081)
	a = m.M
	if bF < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto A
G:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto y
W:
	bO = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bO == 0 {
		goto I
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bP == 0 {
		goto J
	}
	ax = n + 4
	if ax != 2 {
		n = ax
		o = o + 16
		goto V
	}
	goto f
N:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aA + 1
ab:
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aB {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aB + 1
ac:
	bU = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	ag = k
	f = af
	g = bU
	goto O
P:
	bY = m.Env.PyObject_GetAttr(m, d, aC)
	a = m.M
	c = bY
	goto Q
S:
	ak = m.G1
	Fn557(m, ak+33069, 182, ak+1090)
	a = m.M
	Fn558(m, t, b+92, b+84, b+88)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aX == 0 {
		goto ad
	}
	b5 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, d, aW)
	a = m.M
	e = b5
ae:
	if e != 0 {
		goto af
	}
	G = ah
	H = 184
	goto i
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = m.G22
	if b2 == b3 {
		goto ah
	}
	l = c
	h = 0
	C = b + 68
	D = -2147483646
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	r = Fn587(m, l, C, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	if h == 0 {
		goto u
	}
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
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto B
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if r != 0 {
		goto ai
	}
	G = aL
	H = 187
	goto i
ah:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aF + 1
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aG + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	ai = 3
	aj = b + 64
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		l = q
		h = p
		C = aj
		D = ai
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		l = q
		h = p
		C = aj
		D = ai
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = q
	h = p
	C = aj
	D = ai
	goto t
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(t)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = ag
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	if E == aP {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	u = 0
	if g == u {
		i = u
		j = r
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		i = u
		j = r
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		i = u
		j = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = u
	j = r
	goto g
ad:
	b6 = m.Env.PyObject_GetAttr(m, d, aW)
	a = m.M
	e = b6
	goto ae
af:
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = m.G25
	if al != b7 {
		goto al
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aY + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
an:
	v = 185
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[4])))
	w = Fn665(m, b+80, ck)
	a = m.M
	if w == 0 {
		s = v
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
C:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	cl = m.G13
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	x = Fn587(m, cm, b+68, -2147483647)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if x == 0 {
		s = v
		goto b
	}
	a4 = 0
	cn = m.G5
	Fn595(m, x, a4, a4, cn)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		s = v
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		s = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = v
b:
	G = e
	H = s
	goto i
al:
	b8 = m.G24
	if al != b8 {
		goto ao
	}
	b9 = m.G24
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+44))
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = cb
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if F != 0 {
		goto an
	}
	s = 185
	goto b
ao:
	cc = m.G23
	if al == cc {
		cd = m.G23
		ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
		cf = m.T0[ce].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		F = cf
		goto E
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[5])))
	ci = m.Env.PyObject_Format(m, e, ch)
	a = m.M
	F = ci
	goto E
}
func Fn667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, b, an, bD, A, ao, T, ap, U, aq, bE, bF, V, ar, W, as int32
	var B, bG, bH, bI, bJ, bK, at, X, Y, au, bL, av, aw, Z, n, o int32
	var bM, bN, bO, bP, ax, bQ, aa, ab, ac, ay, bR, d, t, bS, ad, k int32
	var bT, az, ae, aA, af, aB, bU, ag, f, g, bV, aC, bW, aD, bX, bY int32
	var c, ah, bZ, b0, b1, aE, b2, b3, p, q, aF, aG, ai, aj, aH, aI int32
	var l, h, C, D, r, aJ, aK, aL, aM, aN, aO, E, aP, aQ, aR, aS int32
	var aT, u, aU, aV, ak, aW, b4, aX, b5, b6, e, al, b7, aY, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, F, v, cj, ck, w, am, aZ int32
	var a0, a1, cl, cm, x, a2, a3, a4, cn, a5, a6, s, G, H, a7, I int32
	var a8, a9, ba, bb, bc, bd, J, be, bf, K, bg, bh, L, bi, bj, N int32
	var bk, bl, bm, i, j, bn, bo, bp, bq, br, bs, O, bt, bu, P, bv int32
	var bw, y, Q, co, cp, cq, R, bx, by, S, bz, bA, bB, z int32
	var cr int64
	_, _ = bI, cq
	bC = m.G0
	b = bC - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	an = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	cr = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	if l3 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto x
	}
	ao = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto y
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 33183
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21106
	bG = m.G13
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, B+104387, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bz {
		goto h
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bA
	if bA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	bB = m.G1
	Fn557(m, bB+33171, 190, bB+1090)
	a = m.M
	z = 0
e:
	m.G0 = b + 96
	return z
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = by
	if by != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 33183
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 21106
	co = m.G13
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, Q+104387, b+32)
	a = m.M
	goto c
I:
	y = n + 2
	goto a
J:
	y = n + 3
	goto a
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ay {
		d = ac
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ay + 1
	bR = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	d = bR
K:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(t)+92))
	ad = bS
L:
	k = *(*int32)(unsafe.Add(a, uint32(ad)))
	if k == 0 {
		goto M
	}
	bT = m.G5
	if k != bT {
		goto N
	}
M:
	az = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if az != 0 {
		ad = az
		goto L
	}
	ae = 0
	ag = ae
	f = ae
	g = ae
O:
	bV = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[6])))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aD == 0 {
		goto P
	}
	bX = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, d, aC)
	a = m.M
	c = bX
Q:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	if c != 0 {
		goto R
	}
	bZ = m.G4
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = Fn556(m, t, b0)
	a = m.M
	if b1 != 0 {
		goto S
	}
	G = ah
	H = 193
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	I = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ag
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
	if f == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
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
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if J == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	bm = m.G1
	Fn557(m, bm+33171, H, bm+1090)
	a = m.M
	i = G
	j = 0
g:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if c == 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if i == 0 {
		goto r
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto r
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto s
	}
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		goto s
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bu
	if bu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		z = j
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bv {
		z = j
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bw
	if bw != 0 {
		z = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	z = j
	goto e
A:
	at = (2 - l2) & 3
	if at == 0 {
		Z = l2
		goto T
	}
	X = l2
	Y = b + 56 + l2<<2
	au = at
U:
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bL == 0 {
		y = X
		goto a
	}
	av = X + 1
	aw = au + -1
	if aw != 0 {
		X = av
		Y = Y + 4
		au = aw
		goto U
	}
	Z = av
T:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = Z
	o = b + 56 + Z<<2
V:
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if bM == 0 {
		y = n
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bN != 0 {
		goto W
	}
	y = n + 1
	goto a
F:
	bJ = m.G1
	bK = Fn638(m, l3, ao, b+64, b+56, l2, A, bJ+33183)
	a = m.M
	if bK < 0 {
		goto c
	}
	goto A
x:
	if l2 != 2 {
		goto H
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto f
y:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	bE = m.G1
	bF = Fn638(m, l3, ao, b+64, b+56, l2, A, bE+33183)
	a = m.M
	if bF < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto A
G:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto y
W:
	bO = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bO == 0 {
		goto I
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bP == 0 {
		goto J
	}
	ax = n + 4
	if ax != 2 {
		n = ax
		o = o + 16
		goto V
	}
	goto f
N:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aA + 1
ab:
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aB {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aB + 1
ac:
	bU = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	ag = k
	f = af
	g = bU
	goto O
P:
	bY = m.Env.PyObject_GetAttr(m, d, aC)
	a = m.M
	c = bY
	goto Q
S:
	ak = m.G1
	Fn557(m, ak+33171, 193, ak+1090)
	a = m.M
	Fn558(m, t, b+92, b+84, b+88)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aX == 0 {
		goto ad
	}
	b5 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, d, aW)
	a = m.M
	e = b5
ae:
	if e != 0 {
		goto af
	}
	G = ah
	H = 195
	goto i
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = m.G22
	if b2 == b3 {
		goto ah
	}
	l = c
	h = 0
	C = b + 68
	D = -2147483646
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	r = Fn587(m, l, C, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	if h == 0 {
		goto u
	}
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
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto B
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if r != 0 {
		goto ai
	}
	G = aL
	H = 198
	goto i
ah:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aF + 1
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aG + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	ai = 3
	aj = b + 64
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		l = q
		h = p
		C = aj
		D = ai
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		l = q
		h = p
		C = aj
		D = ai
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = q
	h = p
	C = aj
	D = ai
	goto t
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(t)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = ag
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	if E == aP {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	u = 0
	if g == u {
		i = u
		j = r
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		i = u
		j = r
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		i = u
		j = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = u
	j = r
	goto g
ad:
	b6 = m.Env.PyObject_GetAttr(m, d, aW)
	a = m.M
	e = b6
	goto ae
af:
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = m.G25
	if al != b7 {
		goto al
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aY + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
an:
	v = 196
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[7])))
	w = Fn665(m, b+80, ck)
	a = m.M
	if w == 0 {
		s = v
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
C:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	cl = m.G13
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	x = Fn587(m, cm, b+68, -2147483647)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if x == 0 {
		s = v
		goto b
	}
	a4 = 0
	cn = m.G5
	Fn595(m, x, a4, a4, cn)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		s = v
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		s = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = v
b:
	G = e
	H = s
	goto i
al:
	b8 = m.G24
	if al != b8 {
		goto ao
	}
	b9 = m.G24
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+44))
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = cb
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if F != 0 {
		goto an
	}
	s = 196
	goto b
ao:
	cc = m.G23
	if al == cc {
		cd = m.G23
		ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
		cf = m.T0[ce].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		F = cf
		goto E
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[5])))
	ci = m.Env.PyObject_Format(m, e, ch)
	a = m.M
	F = ci
	goto E
}
func Fn839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, bZ, b, b0, ag, ah, az, ai, b1, b2, p, R, b3, b4, b5, S int32
	var aA, f, b6, aB, b7, aC, b8, T, b9, ca, cb, aD, aE, cc, g, aF int32
	var cd, aG, ce, aH, cf, cg, c, aj, aI, aJ, aK, ch, ak, ci, D, aL int32
	var aM, cj, ck, cl, aN, h, cm, cn, al, am, aO, aP, aQ, aR, x, E int32
	var aS, aT, aU, j, aV, aW, aX, aY, aZ, co, cp, F, G, a0, a1, an int32
	var ao, a2, a3, k, q, U, V, a4, r, a5, a6, a7, a8, a9, W, H int32
	var X, ba, bb, e, bc, bd, be, ap, d, aq, l, ar, bf, cq, cr, i int32
	var bg, bh, bi, Y, bj, cs, ct, bk, bl, bm, bn, bo, bp, bq, cu, cv int32
	var I, J, br, bs, as, at, bt, bu, Z, s, n, aa, bv, y, bw, bx int32
	var by, bz, bA, ab, bB, bC, bD, bE, bF, bG, au, av, bH, bI, bJ, z int32
	var A, B, C, bK, K, aw, ac, ad, ae, bL, bM, bN, ax, L, N, O int32
	var P, bO, bP, t, u, v, w, bQ, bR, bS, bT, bU, bV, o, af, bW int32
	var bX, bY, Q int32
	var cw int64
	_, _ = b5, cb
	ay = 0
	bZ = m.G0
	b = bZ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	b0 = m.G1
	cw = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cw
	if l3 == ay {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto a
	}
	if ag == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 10331
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 104795
	b9 = m.G13
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, T+104387, b)
	a = m.M
a:
	bY = m.G1
	Fn702(m, bY+10303, 224, bY+1578)
	a = m.M
	Q = 0
c:
	m.G0 = b + 64
	return Q
r:
	if g != 0 {
		goto O
	}
	aF = m.G1
	Fn702(m, aF+10303, 227, aF+1578)
	a = m.M
	o = 0
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af == 0 {
		Q = o
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bW {
		Q = o
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bX
	if bX != 0 {
		Q = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	Q = o
	goto c
P:
	cc = m.Env.PyObject_GetAttr(m, f, aB)
	a = m.M
	g = cc
	goto r
Q:
	if p == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
e:
	b6 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[9])))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aC == 0 {
		goto P
	}
	b8 = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, f, aB)
	a = m.M
	g = b8
	goto r
p:
	if l2 != 1 {
		goto N
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aA {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aA + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	f = S
	goto e
q:
	ai = 0
	b1 = m.G1
	b2 = Fn785(m, l3, l1+l2<<2, b+56, ai, b+52, l2, ag, b1+10331, ai)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b2 < ai {
		goto Q
	}
	if l2 != 0 {
		f = p
		goto e
	}
	if p != 0 {
		f = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 10331
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 104795
	b3 = m.G13
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, R+104387, b+32)
	a = m.M
	goto a
M:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < az {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = az + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	goto q
O:
	cd = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[10])))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aH == 0 {
		goto T
	}
	cf = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, g, aG)
	a = m.M
	c = cf
U:
	if c != 0 {
		goto V
	}
	aj = 0
	K = g
	aw = 227
	ac = aj
	ad = aj
	ae = aj
s:
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		goto t
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bM
	if bM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	bN = m.G1
	Fn702(m, bN+10303, aw, bN+1578)
	a = m.M
	ax = 0
	if c == ax {
		t = ax
		u = ac
		v = ad
		w = ae
		goto f
	}
	L = ax
	N = ac
	O = ad
	P = ae
u:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		t = L
		u = N
		v = O
		w = P
		goto f
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		t = L
		u = N
		v = O
		w = P
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = L
	u = N
	v = O
	w = P
f:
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
	if u == 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bS {
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bT
	if bT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	if w == 0 {
		o = t
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bU {
		o = t
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bV
	if bV != 0 {
		o = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = t
	goto d
T:
	cg = m.Env.PyObject_GetAttr(m, g, aG)
	a = m.M
	c = cg
	goto U
V:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aK = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[11])))
	ak = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[12])))
	ci = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, ch, ak, ci)
	a = m.M
	if D == 0 {
		goto W
	}
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aL {
		h = D
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aL + 1
	h = D
w:
	cm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cn = m.G22
	if cm == cn {
		goto X
	}
	x = 0
	E = h
	aS = b + 60
	aT = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aU = 0
	j = Fn701(m, E, aS, aT, aU)
	a = m.M
	if x == aU {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		goto x
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aY
	if aY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	if j == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ + 1
Z:
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G22
	if co == cp {
		goto aa
	}
	k = 0
	q = c
	U = b + 60
	V = -2147483647
k:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	a4 = 0
	r = Fn701(m, q, U, V, a4)
	a = m.M
	if k == a4 {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto l
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto y
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	a9 = 229
	if r == 0 {
		bH = j
		bI = a9
		goto z
	}
	W = 0
	H = Fn817(m, r, W, W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if H == W {
		goto ab
	}
	if 1073741823 < X {
		goto A
	}
	ba = X + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	bb = 0
	e = m.Env.PyList_New(m, bb)
	a = m.M
	if e != 0 {
		goto ac
	}
	z = H
	A = j
	B = bb
	C = 230
b:
	bK = m.G1
	Fn702(m, bK+10303, C, bK+1578)
	a = m.M
	L = 0
	N = z
	O = A
	P = B
	goto u
z:
	bJ = 0
	z = bJ
	A = bH
	B = bJ
	C = bI
	goto b
j:
	bH = 0
	bI = 228
	goto z
W:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ad
	}
	cj = m.G17
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aM, ck)
	a = m.M
	if cl == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aN = Fn709(m, ak)
	a = m.M
	if aN == 0 {
		goto j
	}
	h = aN
	goto w
X:
	al = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aO {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aO + 1
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aP {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aP + 1
af:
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
	x = am
	E = al
	aS = b + 56
	aT = 2
	goto Y
aa:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a0 + 1
ag:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a1 + 1
ah:
	an = 2
	ao = b + 56
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		k = G
		q = F
		U = ao
		V = an
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		k = G
		q = F
		U = ao
		V = an
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = G
	q = F
	U = ao
	V = an
	goto k
m:
	z = d
	A = au
	B = e
	C = av
	goto b
ab:
	if 1073741823 < X {
		goto C
	}
	bG = X + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	z = 0
	A = j
	B = W
	C = a9
	goto b
ac:
	bc = 231
	bd = Fn787(m, j, H)
	a = m.M
	if !(0 <= bd) {
		z = H
		A = j
		B = e
		C = bc
		goto b
	}
	ap = bd
	aq = H
	ar = j
	be = ap
	d = aq
	l = ar
ai:
	if be == 0 {
		goto aj
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bf + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	i = m.Env.PyObject_VectorcallMethod(m, cr, b+56, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if i != 0 {
		goto al
	}
	au = l
	av = 232
	goto m
E:
	z = ab
	A = d
	B = e
	C = bc
	goto b
F:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bn + 1
am:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
an:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = m.G22
	if cu == cv {
		goto ao
	}
	Z = -2147483647
	s = c
	n = 0
	aa = b + 60
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	bv = 0
	y = Fn701(m, s, aa, Z, bv)
	a = m.M
	if n == bv {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < by {
		goto I
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	if y != 0 {
		goto ap
	}
	au = d
	av = 234
	goto m
aj:
	bk = m.Env.PyList_AsTuple(m, e)
	a = m.M
	if bk == 0 {
		goto aq
	}
	L = bk
	N = d
	O = l
	P = e
	goto u
al:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bi <= Y {
		goto J
	}
	if Y <= bi>>1 {
		goto J
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bj + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y + 1
	cs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(cs+Y<<2))) = i
	goto F
J:
	ct = m.Env.PyList_Append(m, e, i)
	a = m.M
	if ct != -1 {
		goto F
	}
	K = i
	aw = 232
	ac = d
	ad = l
	ae = e
	goto s
aq:
	au = l
	av = 235
	goto m
ao:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = br + 1
as:
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bs + 1
at:
	as = 2
	at = b + 56
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		Z = as
		s = I
		n = J
		aa = at
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		Z = as
		s = I
		n = J
		aa = at
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Z = as
	s = I
	n = J
	aa = at
	goto n
ap:
	bA = 0
	ab = Fn817(m, y, bA, bA)
	a = m.M
	if ab == 0 {
		K = y
		aw = 234
		ac = d
		ad = d
		ae = e
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	bF = Fn787(m, d, ab)
	a = m.M
	if 0 <= bF {
		ap = bF
		aq = ab
		ar = d
		be = ap
		d = aq
		l = ar
		goto ai
	}
	goto E
	goto E
}
func Fn1084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bG, b, ae, bH, z, af, R, ag, S, ah, bI, bJ, T, ai, U, aj int32
	var A, bK, bL, bM, bN, bO, ak, V, W, al, bP, am, an, X, l, n int32
	var bQ, bR, bS, bT, ao, bU, ap, f, c, bV, aq, bW, bX, d, ar, bY int32
	var bZ, b0, b1, as, at, au, av, B, aw, b2, Y, b3, p, ax, ay, b4 int32
	var b5, b6, az, o, b7, b8, C, aA, aB, aC, aD, aE, aF, aG, b9, Z int32
	var ca, q, aH, aI, cb, cc, cd, aJ, g, aK, ce, aa, cf, r, aL, aM int32
	var cg, ch, ci, aN, h, s, aO, aP, aQ, aR, cj, ck, D, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, cl, cm, E, a0, a1, a2, a3, a4, a5, a6, cn int32
	var co, t, a7, a8, cp, cq, F, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, G, H, I, u, bp, bq, J, K, L int32
	var br, bs, i, j, bt, bu, ab, ac, e, bv, ad, bw, v, w, bx, by int32
	var k, N, bz, bA, x, O, cr, cs, ct, P, bB, bC, Q, bD, bE, bF int32
	var y int32
	var cu int64
	_, _ = bM, ct
	bG = m.G0
	b = bG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ae = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
	cu = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cu
	if l3 == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto m
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto N
	case 1:
		goto n
	case 2:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 8244
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 21106
	bK = m.G13
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, A+104387, b)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bE
	if bE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	bF = m.G1
	Fn886(m, bF+8228, 1067, bF+2447)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 8244
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 21106
	cr = m.G13
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, O+104387, b+32)
	a = m.M
	goto d
Q:
	x = l + 2
	goto b
R:
	x = l + 3
	goto b
g:
	bU = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[16])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aq == 0 {
		goto S
	}
	bW = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	d = bW
T:
	ar = 1068
	if d == 0 {
		e = ar
		goto a
	}
	bY = m.G12
	if d == bY {
		goto o
	}
	bZ = m.G11
	if d == bZ {
		goto o
	}
	b0 = m.G5
	if d != b0 {
		goto U
	}
o:
	b1 = m.G12
	at = base.B2i32(d == b1)
V:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if at == 0 {
		goto W
	}
	if 1073741823 < B {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
X:
	aw = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[17])))
	Y = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[18])))
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, b2, Y, b3)
	a = m.M
	if p == 0 {
		goto Y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		o = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ax + 1
	o = p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.Env.PyObject_VectorcallMethod(m, b8, b+64, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if C != 0 {
		goto Z
	}
	e = 1069
a:
	bv = m.G1
	Fn886(m, bv+8228, e, bv+2447)
	a = m.M
	ad = 0
	bw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bw == ad {
		k = ad
		goto j
	}
	v = ad
	w = bw
t:
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bx {
		k = v
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = by
	if by != 0 {
		k = v
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = v
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		y = k
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		y = k
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bA
	if bA != 0 {
		y = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	y = k
	goto f
u:
	ak = (2 - l2) & 3
	if ak == 0 {
		X = l2
		goto aa
	}
	V = l2
	W = b + 56 + l2<<2
	al = ak
ab:
	bP = *(*int32)(unsafe.Add(a, uint32(W)))
	if bP == 0 {
		x = V
		goto b
	}
	am = V + 1
	an = al + -1
	if an != 0 {
		V = am
		W = W + 4
		al = an
		goto ab
	}
	X = am
aa:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = X
	n = b + 56 + X<<2
ac:
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if bQ == 0 {
		x = l
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bR != 0 {
		goto ad
	}
	x = l + 1
	goto b
N:
	bN = m.G1
	bO = Fn978(m, l3, af, b+64, b+56, l2, z, bN+8244)
	a = m.M
	if bO < 0 {
		goto d
	}
	goto u
m:
	if l2 != 2 {
		goto P
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto g
n:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	bI = m.G1
	bJ = Fn978(m, l3, af, b+64, b+56, l2, z, bI+8244)
	a = m.M
	if bJ < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
O:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto n
ad:
	bS = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bS == 0 {
		goto Q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bT == 0 {
		goto R
	}
	ao = l + 4
	if ao != 2 {
		l = ao
		n = n + 16
		goto ac
	}
	goto g
S:
	bX = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	d = bX
	goto T
k:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	e = ac
	goto a
h:
	if i == 0 {
		e = j
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		e = j
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		e = j
		goto a
	}
	ab = i
	ac = j
	goto k
v:
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		i = J
		j = K
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		i = J
		j = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	i = J
	j = K
	goto h
l:
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto w
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	if I == 0 {
		i = G
		j = H
		goto h
	}
	J = G
	K = H
	L = I
	goto v
x:
	bo = 0
	G = bo
	H = 1069
	I = bo
	u = c
	goto l
y:
	J = 0
	K = 1071
	L = c
	goto v
z:
	G = 0
	H = 1071
	I = c
	u = g
	goto l
ai:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if bl <= 1073741823 {
		goto aj
	}
	e = 1074
	goto a
ak:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		e = ar
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	bk = 1068
	if bj == 0 {
		ab = d
		ac = bk
		goto k
	}
	e = bk
	goto a
U:
	as = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if as < 0 {
		goto ak
	}
	at = as
	goto V
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	E = m.Env.PyObject_VectorcallMethod(m, cm, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	if E != 0 {
		goto am
	}
	e = 1073
	goto a
B:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto c
W:
	if 1073741823 < B {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
an:
	aG = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[17])))
	Z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[21])))
	ca = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, b9, Z, ca)
	a = m.M
	if q == 0 {
		goto ao
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		g = q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aH + 1
	g = q
C:
	aK = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[17])))
	aa = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[22])))
	cf = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, ce, aa, cf)
	a = m.M
	if r == 0 {
		goto ap
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		h = r
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aL + 1
	h = r
D:
	s = Fn997(m, g, h, 0)
	a = m.M
	if s != 0 {
		goto aq
	}
	G = h
	H = 1071
	I = c
	u = g
	goto l
Y:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto ar
	}
	b4 = m.G17
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, ay, b5)
	a = m.M
	if b6 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	az = Fn899(m, Y)
	a = m.M
	if az == 0 {
		goto x
	}
	o = az
	goto q
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aF
	if aF == 0 {
		aY = C
		goto B
	}
	goto c
ao:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto as
	}
	cb = m.G17
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aI, cc)
	a = m.M
	if cd == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aJ = Fn899(m, Z)
	a = m.M
	if aJ == 0 {
		goto y
	}
	g = aJ
	goto C
ap:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto at
	}
	cg = m.G17
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aM, ch)
	a = m.M
	if ci == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aN = Fn899(m, aa)
	a = m.M
	if aN == 0 {
		goto z
	}
	h = aN
	goto D
aq:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto F
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, ck, b+64, int32(-2147483646), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto G
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	if D == 0 {
		e = 1071
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto c
	}
	aY = D
	goto B
am:
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a4 + 1
au:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a5 + 1
av:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	t = m.Env.PyObject_VectorcallMethod(m, co, b+64, int32(-2147483647), a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		goto J
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	if a8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if t == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, cq, b+64, int32(-2147483645), int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto K
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if F == 0 {
		e = 1074
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto M
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		v = bf
		w = c
		goto t
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	v = bh
	w = c
	goto t
aj:
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	bn = 1074
	if bm != 0 {
		e = bn
		goto a
	}
	ab = c
	ac = bn
	goto k
}
func Fn1095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, o, bI, K, L, ab, N, ac, bJ, bK, ad, bL, ae, bM, af int32
	var O, ag, bN, p, ah, P, ai, bO, q, aj, Q, ak, bP, al, bQ, am int32
	var R, bR, S, bS, bT, an, ao, ap, T, aq, U, ar, bU, as, bV, bW int32
	var bX, r, at, bY, s, au, bZ, av, b0, b1, b2, b3, b4, V, W, X int32
	var Y, Z, aw, ax, ay, t, c, e, f, u, v, b5, az, b6, aA, b7 int32
	var w, b8, b9, ca, cb, aB, aC, aD, cc, aE, cd, aF, ce, cf, g, cg int32
	var aG, ch, aH, ci, cj, aI, aJ, aK, ck, aL, cl, aM, cm, cn, h, co int32
	var aN, cp, aO, cq, cr, aP, aQ, aR, i, cs, aS, ct, aT, cu, cv, aU int32
	var aV, aW, cw, aX, cx, aY, cy, cz, aZ, cA, a0, cB, a1, cC, cD, a2 int32
	var a3, a4, a5, cE, a6, cF, cG, a7, cH, a8, cI, a9, cJ, cK, ba, bb int32
	var bc, bd, j, k, be, bf, d, bg, l, x, bh, bi, y, bj, bk, z int32
	var bl, bm, A, bn, bo, B, bp, bq, C, br, bs, bt, D, cL, cM, cN int32
	var E, bu, bv, F, bw, bx, G, by, bz, H, bA, bB, I, bC, bD, J int32
	var bE, bF, bG, n int32
	var aa, cO, cP, cQ int64
	_, _ = ca, cN
	bH = m.G0
	b = bH - 128
	m.G0 = b
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	o = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	cO = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cQ
	if l3 == 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto d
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
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 21106
	b8 = m.G13
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, w+104387, b)
	a = m.M
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < by {
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	if bz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if J == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bG = m.G1
	Fn886(m, bG+74825, 1272, bG+2447)
	a = m.M
	n = 0
c:
	m.G0 = b + 128
	return n
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 21106
	cL = m.G13
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, D+104387, b+32)
	a = m.M
	goto d
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if C == 0 {
		n = l
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < br {
		n = l
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	n = l
	goto c
a:
	bg = m.G1
	Fn886(m, bg+74825, d, bg+2447)
	a = m.M
	l = 0
	goto j
v:
	if 0 <= aB {
		goto E
	}
	j = 1311
	k = f
p:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		d = j
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		d = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = j
	goto a
F:
	cb = m.Env.PyObject_SetAttr(m, c, az, f)
	a = m.M
	aB = cb
	goto v
q:
	b5 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[31])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b6)+76))
	if aA == 0 {
		goto F
	}
	b7 = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, c, az, f)
	a = m.M
	aB = b7
	goto v
w:
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		t = V
		c = W
		e = X
		f = aw
		u = Y
		v = Z
		goto q
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	t = V
	c = W
	e = X
	f = ay
	u = Y
	v = Z
	goto q
r:
	if l2 != 2 {
		goto D
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ar + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	bU = m.G12
	as = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < as {
		goto I
	}
	bV = m.G12
	*(*int32)(unsafe.Add(a, uint32(bV))) = as + 1
I:
	bW = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	bX = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[29])))
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = at + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	bY = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[30])))
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	bZ = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < av {
		goto L
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = av + 1
L:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b4 = m.G12
	V = r
	W = b2
	X = b3
	Y = s
	Z = b4
	goto w
s:
	bJ = m.G1
	bK = Fn978(m, l3, l1+l2<<2, b+64, b+96, l2, K, bJ+77019)
	a = m.M
	if bK < 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad != 0 {
		O = ad
		goto M
	}
	bL = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ae {
		goto N
	}
	bM = m.G12
	*(*int32)(unsafe.Add(a, uint32(bM))) = ae + 1
N:
	af = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	O = af
M:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ag != 0 {
		P = ag
		goto O
	}
	bN = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[29])))
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	P = p
O:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ai != 0 {
		Q = ai
		goto Q
	}
	bO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[30])))
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	Q = q
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ak != 0 {
		R = ak
		goto S
	}
	bP = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < al {
		goto T
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = al + 1
T:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	R = am
S:
	if 1 < uint32(l2) {
		goto x
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bR == 0 {
		bt = l2
		goto u
	}
	S = l2 + 1
	if S == 2 {
		goto x
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b+96+S<<2)))
	if bS == 0 {
		bt = S
		goto u
	}
x:
	bT = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if R == bT {
		V = P
		W = ao
		X = an
		Y = Q
		Z = O
		goto w
	}
	ap = m.Env.PyObject_GetIter(m, R)
	a = m.M
	if ap != 0 {
		t = P
		c = ao
		e = an
		f = ap
		u = Q
		v = O
		goto q
	}
	d = 1311
	goto a
t:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	goto s
C:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	goto t
E:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	cc = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[32])))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aF == 0 {
		goto W
	}
	ce = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, e, aE)
	a = m.M
	g = ce
X:
	if g != 0 {
		goto Y
	}
	d = 1312
	goto a
W:
	cf = m.Env.PyObject_GetAttr(m, e, aE)
	a = m.M
	g = cf
	goto X
Y:
	cg = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[33])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ch)+76))
	if aH == 0 {
		goto Z
	}
	ci = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, g)
	a = m.M
	aI = ci
aa:
	if 0 <= aI {
		goto ab
	}
	j = 1312
	k = g
	goto p
Z:
	cj = m.Env.PyObject_SetAttr(m, c, aG, g)
	a = m.M
	aI = cj
	goto aa
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	ck = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[34])))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aM == 0 {
		goto ac
	}
	cm = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, e, aL)
	a = m.M
	h = cm
ad:
	if h != 0 {
		goto ae
	}
	d = 1313
	goto a
ac:
	cn = m.Env.PyObject_GetAttr(m, e, aL)
	a = m.M
	h = cn
	goto ad
ae:
	co = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[35])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cp)+76))
	if aO == 0 {
		goto af
	}
	cq = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, h)
	a = m.M
	aP = cq
ag:
	if 0 <= aP {
		goto ah
	}
	j = 1313
	k = h
	goto p
af:
	cr = m.Env.PyObject_SetAttr(m, c, aN, h)
	a = m.M
	aP = cr
	goto ag
ah:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		d = 1314
		goto a
	}
	cs = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[36])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ct)+76))
	if aT == 0 {
		goto ai
	}
	cu = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, i)
	a = m.M
	aU = cu
aj:
	if 0 <= aU {
		goto ak
	}
	j = 1314
	k = i
	goto p
ai:
	cv = m.Env.PyObject_SetAttr(m, c, aS, i)
	a = m.M
	aU = cv
	goto aj
ak:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	cw = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[37])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cx)+76))
	if aY == 0 {
		goto al
	}
	cy = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aX, t)
	a = m.M
	aZ = cy
am:
	if 0 <= aZ {
		goto an
	}
	d = 1315
	goto a
al:
	cz = m.Env.PyObject_SetAttr(m, c, aX, t)
	a = m.M
	aZ = cz
	goto am
an:
	cA = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[38])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cB)+76))
	if a1 == 0 {
		goto ao
	}
	cC = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, u)
	a = m.M
	a2 = cC
ap:
	if 0 <= a2 {
		goto aq
	}
	d = 1316
	goto a
ao:
	cD = m.Env.PyObject_SetAttr(m, c, a0, u)
	a = m.M
	a2 = cD
	goto ap
aq:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[39])))
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[40])))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cE)+76))
	if a6 == 0 {
		goto ar
	}
	cF = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, a4)
	a = m.M
	a7 = cF
as:
	if 0 <= a7 {
		goto at
	}
	d = 1317
	goto a
ar:
	cG = m.Env.PyObject_SetAttr(m, c, a5, a4)
	a = m.M
	a7 = cG
	goto as
at:
	cH = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[41])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cI)+76))
	if a9 == 0 {
		goto au
	}
	cJ = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, c, a8, v)
	a = m.M
	ba = cJ
av:
	if 0 <= ba {
		goto aw
	}
	d = 1318
	goto a
au:
	cK = m.Env.PyObject_SetAttr(m, c, a8, v)
	a = m.M
	ba = cK
	goto av
aw:
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		l = bb
		goto j
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	l = bd
	goto j
}
func Fn1105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bM, b, bN, Q, R, af, bO, bP, l, K, bQ, bR, bS, L, ag int32
	var e, ah, bT, S, bU, A, ai, N, bV, bW, bX, aj, ak, al, bY, bZ int32
	var b0, am, h, an, ao, b1, b2, ap, B, aq, ar, b3, b4, T, U, as int32
	var at, au, av, aw, C, p, ax, b5, b6, c, ay, az, aA, aB, aC, aD int32
	var aE, b7, b8, aF, b9, V, aG, aH, W, ca, cb, cc, cd, aI, aJ, aK int32
	var aL, ce, cf, cg, X, aM, Y, aN, D, aO, aP, f, aQ, aR, ch, aS int32
	var E, aT, ci, cj, aU, aV, aW, aX, aY, aZ, ck, a0, cl, cm, cn, a1 int32
	var d, a2, co, Z, cp, F, a3, a4, cq, cr, cs, a5, i, ct, a6, cu int32
	var a7, cv, cw, n, a8, a9, ba, bb, bc, bd, cx, aa, cy, be, cz, cA int32
	var cB, cC, q, G, cD, cE, H, bf, bg, ab, bh, bi, cF, bj, cG, bk int32
	var cH, cI, g, bl, bm, cJ, cK, O, bn, ac, bo, bp, bq, br, bs, bt int32
	var bu, bv, j, bw, r, s, t, bx, by, u, v, I, w, bz, bA, bB int32
	var bC, bD, bE, bF, x, o, bG, ad, y, z, bH, bI, k, P, bJ, bK int32
	var bL, J int32
	var cL int64
	_, _, _, _, _ = bS, bX, cd, cg, cn
	ae = 0
	bM = m.G0
	b = bM - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	bN = m.G1
	cL = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cL
	if l3 == ae {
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
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N + 50773
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N + 104795
	bV = m.G13
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, N+104387, b+48)
	a = m.M
b:
	bL = m.G1
	Fn886(m, bL+50755, 1369, bL+2447)
	a = m.M
	J = 0
g:
	m.G0 = b + 128
	return J
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P == 0 {
		J = k
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		J = k
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bK
	if bK != 0 {
		J = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	J = k
	goto g
h:
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bH {
		k = y
		goto d
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bI
	if bI != 0 {
		k = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = y
	goto d
c:
	bG = m.G1
	Fn886(m, bG+50755, x, bG+2447)
	a = m.M
	ad = 0
	if o == ad {
		k = ad
		goto d
	}
	y = ad
	z = o
	goto h
q:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	x = bD
	o = bF
	goto c
j:
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	if v != 0 {
		goto M
	}
	x = u
	o = w
	goto c
i:
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bx {
		x = r
		o = t
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = by
	if by == 0 {
		bD = r
		bE = s
		bF = t
		goto q
	}
	x = r
	o = t
	goto c
e:
	a2 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[17])))
	Z = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[46])))
	cp = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, co, Z, cp)
	a = m.M
	if F == 0 {
		goto N
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		i = F
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a3 + 1
	i = F
s:
	ct = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[47])))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if a7 == 0 {
		goto O
	}
	cv = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, i, a6)
	a = m.M
	n = cv
P:
	if n != 0 {
		goto Q
	}
	r = 1371
	s = i
	t = d
	goto i
f:
	a1 = m.G1
	Fn886(m, a1+50755, 1370, a1+2447)
	a = m.M
	k = 0
	goto d
k:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
R:
	ao = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	ap = 0
	B = m.Env.PyObject_VectorcallMethod(m, b2, b+112, int32(-2147483646), ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if B != 0 {
		goto S
	}
	u = 1370
	v = 0
	I = h
	w = ap
	goto j
T:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto U
	}
	bY = m.G17
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, al, bZ)
	a = m.M
	if b0 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	am = Fn899(m, S)
	a = m.M
	if am == 0 {
		goto f
	}
	h = am
	goto k
V:
	if l == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
l:
	ah = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[17])))
	S = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[43])))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bT, S, bU)
	a = m.M
	if A == 0 {
		goto T
	}
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ai {
		h = A
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ai + 1
	h = A
	goto k
o:
	if l2 != 1 {
		goto L
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	e = L
	goto l
p:
	bO = m.G1
	bP = Fn978(m, l3, l1+l2<<2, b+112, b+108, l2, Q, bO+50773)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bP < 0 {
		goto V
	}
	if l2 != 0 {
		e = l
		goto l
	}
	if l != 0 {
		e = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K + 50773
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K + 104795
	bQ = m.G13
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, K+104387, b+80)
	a = m.M
	goto b
K:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	goto p
S:
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b4 = m.G22
	if b3 == b4 {
		goto Y
	}
	aw = b + 116
	C = h
	p = 0
	ax = -2147483646
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	c = Fn895(m, C, aw, ax)
	a = m.M
	if p == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if c == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = m.G32
	if aE == b7 {
		goto aa
	}
	b8 = m.G37
	if aE != b8 {
		goto ab
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aF != 1 {
		W = aF
		goto w
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(b9)))
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if aG <= 1073741823 {
		Y = V
		aN = aG
		goto x
	}
	D = V
y:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		d = D
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP == 0 {
		aW = c
		aX = D
		goto z
	}
	d = D
	goto e
Y:
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ac:
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = at + 1
ad:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto A
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aw = b + 112
	C = T
	p = U
	ax = 3
	goto Z
ae:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	ck = Fn1027(m)
	a = m.M
	if ck != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0 + 21106
	cl = m.G26
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, a0+41674, b+32)
	a = m.M
	goto f
z:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	d = aX
	goto e
af:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	ch = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ch)+112))
	E = m.T0[aS].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if E == 0 {
		goto ae
	}
	aT = 0
	ci = m.T0[aS].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cj = Fn1032(m, ci, 1)
	a = m.M
	if aT <= cj {
		goto ag
	}
	u = 1370
	v = f
	I = E
	w = aT
	goto j
D:
	r = 1370
	s = c
	t = 0
	goto i
ab:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto af
	}
	goto D
x:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
	D = Y
	goto y
ah:
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741824 <= aM {
		D = X
		goto y
	}
	Y = X
	aN = aM
	goto x
w:
	if W < 2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	ca = m.G1
	cb = m.G26
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, ca+104471, b)
	a = m.M
	goto D
aa:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH == 1 {
		goto ah
	}
	W = aH
	goto w
ai:
	aI = 0
	aJ = 1370
	if W < aI {
		r = aJ
		s = c
		t = aI
		goto i
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + 21106
	ce = m.G26
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, aL+41674, b+16)
	a = m.M
	r = aJ
	s = c
	t = aK
	goto i
ag:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		d = E
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		d = E
		goto e
	}
	aW = f
	aX = E
	goto z
a:
	bw = m.G1
	Fn886(m, bw+50755, j, bw+2447)
	a = m.M
	y = 0
	z = d
	goto h
N:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto E
	}
	cq = m.G17
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, a4, cr)
	a = m.M
	if cs != 0 {
		goto aj
	}
	j = 1371
	goto a
E:
	a5 = Fn899(m, Z)
	a = m.M
	if a5 != 0 {
		i = a5
		goto s
	}
	j = 1371
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
O:
	cw = m.Env.PyObject_GetAttr(m, i, a6)
	a = m.M
	n = cw
	goto P
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	ba = 0
	bb = Fn1106(m, d, n)
	a = m.M
	if !(ba <= bb) {
		u = 1371
		v = ba
		I = n
		w = d
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	if bb == 0 {
		goto ak
	}
	cx = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[48])))
	cy = m.G5
	if aa == cy {
		goto al
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(be)+84))
	cA = m.G25
	if be == cA {
		goto H
	}
	if cz&268435456 == 0 {
		goto H
	}
al:
	cB = m.Env.PyNumber_Remainder(m, aa, d)
	a = m.M
	q = cB
am:
	G = 1372
	if q == 0 {
		j = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	cD = m.G26
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	H = Fn895(m, cE, b+116, -2147483647)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	if H == 0 {
		j = G
		goto a
	}
	ab = 0
	Fn934(m, H, ab, ab, ab)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bh {
		j = G
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bi
	if bi != 0 {
		j = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	j = G
	goto a
ak:
	cF = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[49])))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bk == 0 {
		goto an
	}
	cH = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, e, bj)
	a = m.M
	g = cH
ao:
	bl = 1373
	if g == 0 {
		j = bl
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bm + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	O = m.Env.PyObject_VectorcallMethod(m, cK, b+112, int32(-2147483646), int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto n
	}
	ac = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		bp = ac
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo
aq:
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if O == 0 {
		j = bl
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bs
	if bs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	bt = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < bu {
		y = bt
		z = d
		goto h
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu + 1
	y = bv
	z = d
	goto h
H:
	cC = m.Env.PyUnicode_Format(m, aa, d)
	a = m.M
	q = cC
	goto am
an:
	cI = m.Env.PyObject_GetAttr(m, e, bj)
	a = m.M
	g = cI
	goto ao
M:
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(bB <= 1073741823) {
		x = u
		o = w
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		x = u
		o = w
		goto c
	}
	bD = u
	bE = v
	bF = w
	goto q
}
func Fn1177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bQ, b, bR, ad, ae, at, bS, bT, p, L, bU, bV, bW, N, au int32
	var c, av, aw, bX, bY, h, ax, ay, az, aA, O, bZ, b0, b1, aB, aC int32
	var aD, aE, aF, b2, b3, b4, b5, b6, aG, b7, b8, f, aH, aI, aJ, aK int32
	var aL, b9, ca, af, aM, aN, ag, ah, cb, ai, d, aO, P, cc, aj, q int32
	var cd, aP, ak, aQ, al, aR, ce, u, v, w, cf, aS, cg, aT, ch, ci int32
	var g, z, aU, aV, aW, aX, cj, ck, cl, cm, e, aY, aZ, a0, cn, co int32
	var a1, Q, a2, cp, cq, cr, a3, R, a4, a5, a6, cs, S, a7, ct, cu int32
	var cv, cw, a8, am, cx, a9, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, T, r, cJ, cK, an, ba, bb, cL, cM, i, cN, cO, ao, ap, bc int32
	var bd, be, bf, A, aq, bg, bh, B, bi, bj, C, cP, bk, bl, U, D int32
	var E, F, bm, V, W, X, Y, Z, bn, bo, j, k, l, n, aa, bp int32
	var bq, G, o, x, y, ab, br, bs, bt, bu, bv, ar, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, H, I, J, bJ, bK, s, t int32
	var bL, bM, ac, bN, bO, bP, K int32
	var cQ int64
	_, _, _ = bW, b1, b6
	as = 0
	bQ = m.G0
	b = bQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	bR = m.G1
	cQ = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cQ
	if l3 == as {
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
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O + 7695
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O + 104795
	bZ = m.G13
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, O+104387, b+16)
	a = m.M
a:
	bP = m.G1
	Fn886(m, bP+7677, 1750, bP+2447)
	a = m.M
	K = 0
d:
	m.G0 = b + 96
	return K
e:
	if t == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto g
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	if bM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		K = s
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bN {
		K = s
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bO
	if bO != 0 {
		K = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	K = s
	goto d
h:
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bJ {
		s = H
		t = J
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bK
	if bK != 0 {
		s = H
		t = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	s = H
	t = J
	goto e
b:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	if v == by {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	if u == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	if w == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	bF = 0
	bG = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < bH {
		H = bG
		I = d
		J = bF
		goto h
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = bH + 1
	H = bI
	I = d
	J = bF
	goto h
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < br {
		goto l
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bs
	if bs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto m
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	bv = m.G1
	Fn886(m, bv+7677, G, bv+2447)
	a = m.M
	ar = 0
	if x == ar {
		s = ar
		t = y
		goto e
	}
	H = ar
	I = x
	J = y
	goto h
I:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+56))
	if aE == 0 {
		goto J
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if aF != 0 {
		goto K
	}
J:
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	b3 = m.G1
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, b3+52717, b)
	a = m.M
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = 1751
	aI = aG
L:
	aJ = 0
	V = aH
	W = h
	X = aJ
	Y = aI
	Z = aJ
M:
	bn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bn {
		j = V
		k = X
		l = Y
		n = Z
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bo
	if bo != 0 {
		j = V
		k = X
		l = Y
		n = Z
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	j = V
	k = X
	l = Y
	n = Z
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aa == 0 {
		G = j
		o = k
		x = l
		y = n
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bp {
		G = j
		o = k
		x = l
		y = n
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bq
	if bq != 0 {
		G = j
		o = k
		x = l
		y = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	G = j
	o = k
	x = l
	y = n
	goto c
N:
	if p == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
O:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	h = m.Env.PyObject_VectorcallMethod(m, bY, b+88, int32(-2147483647), aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	if h != 0 {
		goto I
	}
	aA = 0
	G = 1751
	o = az
	x = aA
	y = aA
	goto c
r:
	if l2 != 1 {
		goto H
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < au {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = au + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	c = N
	goto n
s:
	bS = m.G1
	bT = Fn978(m, l3, l1+l2<<2, b+88, b+72, l2, ad, bS+7695)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bT < 0 {
		goto N
	}
	if l2 != 0 {
		c = p
		goto n
	}
	if p != 0 {
		c = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 7695
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 104795
	bU = m.G13
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, L+104387, b+48)
	a = m.M
	goto a
G:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < at {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = at + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	goto s
R:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ca = m.G24
	if b9 != ca {
		goto S
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		aN = af
		goto T
	}
	aM = af + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	aN = aM
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	ai = aN
	d = f
U:
	if 1073741823 < ai {
		goto w
	}
	aO = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(P)+92))
	aj = cc
V:
	q = *(*int32)(unsafe.Add(a, uint32(aj)))
	if q == 0 {
		goto W
	}
	cd = m.G5
	if q != cd {
		goto X
	}
W:
	aP = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if aP != 0 {
		aj = aP
		goto V
	}
	ak = 0
	u = ak
	v = ak
	w = ak
Y:
	cf = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[36])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aT == 0 {
		goto Z
	}
	ch = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	g = ch
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	z = 0
	if g == z {
		S = z
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+52))
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+56))
	if aW == 0 {
		goto x
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if aX == 0 {
		goto x
	}
	cj = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, g, d)
	a = m.M
	e = cj
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	if e != 0 {
		goto ab
	}
	S = g
o:
	Fn871(m, S)
	a = m.M
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	ct = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn871(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	cu = m.G51
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = Fn885(m, P, cv)
	a = m.M
	if cw != 0 {
		goto ac
	}
	D = 1753
	E = 0
	F = z
p:
	Fn888(m, P, v, u, w)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bm == 0 {
		j = D
		k = E
		l = d
		n = F
		goto f
	}
	V = D
	W = bm
	X = E
	Y = d
	Z = F
	goto M
K:
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[51])))
	f = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, h, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	if f != 0 {
		goto R
	}
	aH = 1751
	aI = 0
	goto L
S:
	ag = m.Env.PyNumber_Long(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	if ag == 0 {
		ah = 0
		j = 1751
		k = ah
		l = ah
		n = ah
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = cb
	d = ag
	goto U
X:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ + 1
ad:
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aR {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aR + 1
ae:
	ce = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	u = q
	v = al
	w = ce
	goto Y
Z:
	ci = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	g = ci
	goto aa
x:
	if aV == 0 {
		goto af
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if ck != 0 {
		cl = Fn1023(m, g, d)
		a = m.M
		e = cl
		goto y
	}
af:
	cm = Fn1024(m, g, d)
	a = m.M
	e = cm
	goto y
ab:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = m.G37
	if cn != co {
		goto ag
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a1 <= Q {
		goto A
	}
	if Q <= a1>>1 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q + 1
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cp+Q<<2))) = e
	goto b
A:
	a6 = 0
	cs = m.Env.PyList_Append(m, c, e)
	a = m.M
	if a6 <= cs {
		goto b
	}
	S = a6
	goto o
ag:
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	a3 = 0
	R = m.Env.PyObject_VectorcallMethod(m, cr, b+88, int32(-2147483646), a3)
	a = m.M
	if R == a3 {
		S = a0
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto b
ac:
	a8 = m.G1
	Fn886(m, a8+7677, 1753, a8+2447)
	a = m.M
	Fn887(m, P, b+80, b+84, b+76)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cx = m.G25
	if am != cx {
		goto ai
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		r = d
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a9 + 1
	r = d
B:
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[53])))
	an = m.Env.PyUnicode_Concat(m, cK, r)
	a = m.M
	if an != 0 {
		goto aj
	}
	D = 1755
	E = r
	F = z
	goto p
ai:
	cy = m.G24
	if am != cy {
		goto ak
	}
	cz = m.G24
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+44))
	cB = m.T0[cA].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	T = cB
C:
	if T != 0 {
		r = T
		goto B
	}
	D = 1755
	E = 0
	F = z
	goto p
ak:
	cC = m.G23
	if am == cC {
		cD = m.G23
		cE = *(*int32)(unsafe.Add(a, uint32(cD)+44))
		cF = m.T0[cE].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		T = cF
		goto C
	}
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[54])))
	cI = m.Env.PyObject_Format(m, d, cH)
	a = m.M
	T = cI
	goto C
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[55])))
	i = Fn883(m, cM)
	a = m.M
	if i == 0 {
		goto al
	}
	cN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cO = m.G22
	if cN == cO {
		goto am
	}
	A = i
	aq = 0
	bg = -2147483647
	bh = b + 92
an:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	B = Fn895(m, A, bh, bg)
	a = m.M
	Fn871(m, aq)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bi {
		goto E
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	if bj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	if B != 0 {
		goto ao
	}
al:
	U = 0
q:
	D = 1756
	E = U
	F = an
	goto p
ao:
	C = 0
	cP = m.G5
	Fn934(m, B, C, C, cP)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bk {
		U = C
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	if bl != 0 {
		U = C
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	U = C
	goto q
am:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bc {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bc + 1
ap:
	bd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bd {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bd + 1
aq:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	A = ao
	aq = ap
	bg = 2
	bh = b + 88
	goto an
}
func Fn1889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bx, b, ae, D, af, P, ag, Q, ah, by, bz, R, bA, bB, bC int32
	var bD, E, bE, bF, bG, bH, bI, ai, S, T, aj, bJ, ak, al, U, r int32
	var s, bK, bL, bM, bN, am, F, an, bO, bP, bQ, bR, bS, bT, ao, bU int32
	var c, bV, ap, bW, bX, g, V, bY, bZ, b0, aq, b1, b2, h, G, ar int32
	var b3, b4, W, X, as, at, au, av, t, z, aw, ax, k, ay, az, aA int32
	var aB, b5, aC, b6, aD, b7, b8, aE, aF, aG, aH, b9, aI, ca, aJ, cb int32
	var cc, l, cd, ce, aK, aL, aM, Y, cf, cg, ch, u, Z, ci, cj, d int32
	var A, aN, aO, ck, aP, cl, aQ, cm, cn, n, aR, aS, aT, co, aU, cp int32
	var aV, cq, cr, i, cs, aW, ct, aX, cu, cv, j, aY, cw, aZ, cx, a0 int32
	var cy, cz, a1, a2, a3, a4, a5, v, a6, a7, a8, a9, aa, ab, ac, o int32
	var p, w, q, ba, bb, bc, bd, be, bf, bg, e, f, bh, x, y, bi int32
	var bj, H, bk, bl, I, bm, bn, J, bo, bp, B, K, cA, cB, cC, L int32
	var bq, br, N, bs, bt, O, bu, bv, bw, C int32
	var cD, cE int64
	_, _, _, _ = bD, bG, bS, cC
	ad = 0
	bx = m.G0
	b = bx - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	ae = m.G1
	cD = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cE
	if l3 == ad {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto q
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto r
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E + 21226
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E + 21106
	bE = m.G13
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, E+104387, b+16)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+116))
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
	O = *(*int32)(unsafe.Add(a, uint32(b)+120))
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
	Fn1782(m, bw+21171, 180, bw+798)
	a = m.M
	C = 0
e:
	m.G0 = b + 128
	return C
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
c:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K + 21226
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K + 21106
	cA = m.G13
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, K+104387, b+64)
	a = m.M
	goto b
I:
	B = r + 2
	goto c
J:
	B = r + 3
	goto c
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if F != 0 {
		goto K
	}
	an = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an + 21226
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP
	bQ = m.G13
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, an+91793, b+48)
	a = m.M
	goto b
s:
	ai = (2 - l2) & 3
	if ai == 0 {
		U = l2
		goto L
	}
	S = l2
	T = b + 112 + l2<<2
	aj = ai
M:
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if bJ == 0 {
		B = S
		goto c
	}
	ak = S + 1
	al = aj + -1
	if al != 0 {
		S = ak
		T = T + 4
		aj = al
		goto M
	}
	U = ak
L:
	if uint32(l2+1) < 3 {
		goto j
	}
	r = U
	s = b + 112 + U<<2
N:
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if bK == 0 {
		B = r
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bL != 0 {
		goto O
	}
	B = r + 1
	goto c
F:
	bH = m.G1
	bI = Fn1884(m, l3, af, b+96, b+112, l2, D, bH+21226)
	a = m.M
	if bI < 0 {
		goto b
	}
	goto s
q:
	if l2 != 2 {
		goto H
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 21226
	bA = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, R+91793, b)
	a = m.M
	goto b
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	by = m.G1
	bz = Fn1884(m, l3, af, b+96, b+112, l2, D, by+21226)
	a = m.M
	if bz < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto s
G:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	goto r
O:
	bM = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bM == 0 {
		goto I
	}
	bN = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bN == 0 {
		goto J
	}
	am = r + 4
	if am != 2 {
		r = am
		s = s + 16
		goto N
	}
	goto j
K:
	bT = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[59])))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if ap == 0 {
		goto R
	}
	bW = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	g = bW
S:
	V = 181
	if g != 0 {
		goto T
	}
	e = 0
	f = V
a:
	bh = m.G1
	Fn1782(m, bh+21171, f, bh+798)
	a = m.M
	x = e
	y = 0
t:
	if x == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	if bj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if I == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		goto m
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if J == 0 {
		C = y
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		C = y
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		C = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	C = y
	goto e
R:
	bX = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	g = bX
	goto S
T:
	bY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+87)))
	if bZ&16 == 0 {
		goto u
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aq == 0 {
		goto u
	}
	b1 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, g, F)
	a = m.M
	h = b1
U:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto V
	}
	if 1073741823 < G {
		goto v
	}
	ar = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b4 = m.G22
	if b3 == b4 {
		goto W
	}
	t = 0
	z = h
	aw = b + 100
	ax = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	k = Fn1776(m, z, aw, ax)
	a = m.M
	if t == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if k != 0 {
		goto Y
	}
	e = 0
	f = V
	goto a
u:
	b2 = m.Env.PyObject_GetAttr(m, g, F)
	a = m.M
	h = b2
	goto U
x:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	e = bf
	f = bg
	goto a
f:
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto y
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	if o == 0 {
		e = p
		f = q
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		e = p
		f = q
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		e = p
		f = q
		goto a
	}
	be = o
	bf = p
	bg = q
	goto x
o:
	o = aa
	p = 0
	w = ab
	q = ac
	goto f
V:
	if 1073741823 < G {
		e = 0
		f = V
		goto a
	}
	a7 = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	a8 = 181
	a9 = 0
	if a7 != 0 {
		e = a9
		f = a8
		goto a
	}
	be = g
	bf = a9
	bg = a8
	goto x
W:
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < as {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
Z:
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
aa:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto z
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	t = X
	z = W
	aw = b + 96
	ax = 2
	goto X
Y:
	b5 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[59])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b6)+76))
	if aD == 0 {
		goto ab
	}
	b7 = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, c, aC, k)
	a = m.M
	aE = b7
ac:
	aF = 0
	if aF <= aE {
		goto ad
	}
	aa = aF
	ab = k
	ac = 181
	goto o
ab:
	b8 = m.Env.PyObject_SetAttr(m, c, aC, k)
	a = m.M
	aE = b8
	goto ac
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	b9 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[59])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aJ == 0 {
		goto ae
	}
	cb = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, c, aI)
	a = m.M
	l = cb
af:
	if l != 0 {
		goto ag
	}
	e = 0
	f = 182
	goto a
ae:
	cc = m.Env.PyObject_GetAttr(m, c, aI)
	a = m.M
	l = cc
	goto af
ag:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[60])))
	aK = m.Env.PyObject_IsInstance(m, l, ce)
	a = m.M
	if aK == -1 {
		aa = 0
		ab = l
		ac = 182
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if aK != 0 {
		goto ah
	}
	v = 0
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6 <= 1073741823 {
		goto ai
	}
	x = v
	y = c
	goto t
ah:
	Y = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[62])))
	ch = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[63])))
	u = Fn1771(m, cg, b+96, 1, ch, 2)
	a = m.M
	if u == 0 {
		e = 0
		f = 184
		goto a
	}
	Z = 0
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[61])))
	d = Fn1772(m, u, cj)
	a = m.M
	if d == 0 {
		aa = Z
		ab = u
		ac = 184
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	if A == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	ck = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[64])))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aQ == 0 {
		goto aj
	}
	cm = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	n = cm
ak:
	if n != 0 {
		goto al
	}
	e = d
	f = 186
	goto a
aj:
	cn = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	n = cn
	goto ak
al:
	aR = m.Env.PyObject_IsInstance(m, n, d)
	a = m.M
	if aR == -1 {
		o = Z
		p = d
		w = n
		q = 186
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if aR == 0 {
		v = d
		goto g
	}
	co = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[59])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aV == 0 {
		goto am
	}
	cq = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	i = cq
an:
	if i != 0 {
		goto ao
	}
	e = d
	f = 187
	goto a
am:
	cr = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	i = cr
	goto an
ao:
	cs = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[64])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aX == 0 {
		goto ap
	}
	cu = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, aW)
	a = m.M
	j = cu
aq:
	aY = 187
	if j == 0 {
		o = Z
		p = d
		w = i
		q = aY
		goto f
	}
	cw = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[65])))
	cx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cx)+76))
	if a0 == 0 {
		goto ar
	}
	cy = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, j, aZ, i)
	a = m.M
	a1 = cy
as:
	if 0 <= a1 {
		goto at
	}
	o = j
	p = d
	w = i
	q = aY
	goto f
ap:
	cv = m.Env.PyObject_GetAttr(m, c, aW)
	a = m.M
	j = cv
	goto aq
ar:
	cz = m.Env.PyObject_SetAttr(m, j, aZ, i)
	a = m.M
	a1 = cz
	goto as
at:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		v = d
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	if a5 != 0 {
		v = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = d
	goto g
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + 1
	x = v
	y = c
	goto t
}
func Fn2044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, ai, bs, D, aj, N, ak, O, al, bt, bu, P, am, Q, an int32
	var E, bv, bw, bx, by, bz, ao, R, S, ap, bA, aq, ar, T, o, p int32
	var bB, bC, bD, bE, as, h, U, at, bF, bG, au, bH, bI, bJ, e, bK int32
	var av, bL, aw, bM, bN, d, V, ax, r, bO, ay, bP, bQ, bR, W, bS int32
	var bT, az, bU, bV, aA, bW, F, X, aB, aC, aD, aE, s, bX, aF, Y int32
	var Z, aa, bY, bZ, ab, aG, b0, ac, b1, b2, aH, b3, b4, b5, b6, b7 int32
	var b8, b9, aI, ca, cb, aJ, cc, ad, cd, ce, cf, cg, ch, aK, ci, cj int32
	var ck, cl, cm, cn, aL, co, cp, cq, cr, aM, cs, ct, aN, ae, cu, cv int32
	var q, aO, c, aP, aQ, cw, cx, cy, cz, aR, aS, aT, j, aU, cA, cB int32
	var aV, aW, aX, cC, aY, cD, aZ, cE, cF, k, t, a0, a1, a2, a3, a4 int32
	var a5, a6, cG, a7, cH, a8, cI, cJ, G, af, l, cK, a9, ba, bb, bc int32
	var cL, cM, u, bd, be, ag, ah, v, w, x, bf, f, g, bg, bh, n int32
	var i, H, bi, bj, I, bk, bl, y, J, cN, cO, cP, K, bm, bn, L int32
	var bo, bp, bq, z, A int32
	var cQ int64
	var cR, cS, B, C float64
	_, _ = bx, cP
	br = m.G0
	b = br - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ai = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	cQ = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cQ
	if l3 == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto g
	}
	if D == 0 {
		goto r
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto s
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 56833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 21106
	bv = m.G13
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, E+104387, b)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	bq = m.G1
	Fn1960(m, bq+56765, 309, bq+2131)
	a = m.M
	z = 0
	A = b
i:
	m.G0 = A + 80
	return z
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bn
	if bn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 56833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 21106
	cN = m.G13
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, J+104387, b+32)
	a = m.M
	goto g
D:
	y = o + 2
	goto e
E:
	y = o + 3
	goto e
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	at = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bF = m.G10
	bG = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[68])))
	if at == bF {
		goto F
	}
	bH = m.G38
	if at != bH {
		goto G
	}
F:
	bI = Fn2014(m, U, au)
	a = m.M
	e = bI
H:
	if e == 0 {
		goto I
	}
	bK = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[68])))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aw == 0 {
		goto J
	}
	bM = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, h, av)
	a = m.M
	d = bM
K:
	V = 316
	ax = 0
	if d == ax {
		be = V
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bO = m.G23
	if r != bO {
		goto L
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = m.G23
	if ay != bP {
		goto M
	}
	cR = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cS = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bQ = m.G12
	if base.F64_ne(cS, cR) != 0 {
		goto a
	}
	c = bQ
b:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	cw = m.G12
	if c == cw {
		goto v
	}
	cx = m.G11
	if c == cx {
		goto v
	}
	cy = m.G5
	if c != cy {
		goto N
	}
v:
	cz = m.G12
	aT = base.B2i32(c == cz)
O:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT != 0 {
		goto P
	}
	if 1073741823 < j {
		goto w
	}
	aU = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+87)))
	if cB&2 != 0 {
		goto Q
	}
	aV = m.G11
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		f = aV
		g = b
		goto c
	}
	aX = m.G11
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	f = aX
	g = b
c:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		n = f
		i = g
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		n = f
		i = g
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = f
	i = g
l:
	H = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if H == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(i)+76))
	if I == 0 {
		z = n
		A = i
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		z = n
		A = i
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		z = n
		A = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	z = n
	A = i
	goto i
x:
	ao = (2 - l2) & 3
	if ao == 0 {
		T = l2
		goto R
	}
	R = l2
	S = b + 72 + l2<<2
	ap = ao
S:
	bA = *(*int32)(unsafe.Add(a, uint32(S)))
	if bA == 0 {
		y = R
		goto e
	}
	aq = R + 1
	ar = ap + -1
	if ar != 0 {
		R = aq
		S = S + 4
		ap = ar
		goto S
	}
	T = aq
R:
	if uint32(l2+1) < 3 {
		goto j
	}
	o = T
	p = b + 72 + T<<2
T:
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if bB == 0 {
		y = o
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bC != 0 {
		goto U
	}
	y = o + 1
	goto e
A:
	by = m.G1
	bz = Fn2001(m, l3, aj, b+56, b+72, l2, D, by+56833)
	a = m.M
	if bz < 0 {
		goto g
	}
	goto x
r:
	if l2 != 2 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto j
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	bt = m.G1
	bu = Fn2001(m, l3, aj, b+56, b+72, l2, D, bt+56833)
	a = m.M
	if bu < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto x
B:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto s
U:
	bD = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bD == 0 {
		goto D
	}
	bE = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bE == 0 {
		goto E
	}
	as = o + 4
	if as != 2 {
		o = as
		p = p + 16
		goto T
	}
	goto j
G:
	bJ = m.Env.PyObject_GetItem(m, U, au)
	a = m.M
	e = bJ
	goto H
f:
	Fn1944(m, w)
	a = m.M
	Fn1944(m, v)
	a = m.M
	bf = m.G1
	Fn1960(m, bf+56765, x, bf+2131)
	a = m.M
	f = ax
	g = b
	goto c
n:
	v = 0
	w = ag
	x = ah
	goto f
t:
	ag = 0
	ah = be
	goto n
o:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		c = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aO + 1
	c = q
	goto b
p:
	cv = m.G11
	q = cv
	goto o
q:
	cu = m.G12
	if ae == 0 {
		q = cu
		goto o
	}
	goto p
d:
	aN = m.Env.PyObject_RichCompare(m, e, d, int32(2))
	a = m.M
	if aN != 0 {
		c = aN
		goto b
	}
	ag = d
	ah = V
	goto n
Z:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = cs - ct
	goto q
I:
	aM = m.G1
	Fn1960(m, aM+56765, 315, aM+2131)
	a = m.M
	n = 0
	i = b
	goto l
J:
	bN = m.Env.PyObject_GetAttr(m, h, av)
	a = m.M
	d = bN
	goto K
aa:
	cm = m.G40
	if r != cm {
		goto d
	}
	cn = m.G12
	if e == d {
		c = cn
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G40
	if aL != co {
		goto ab
	}
	cp = Fn2046(m, e, d)
	a = m.M
	c = cp
	goto b
ac:
	ck = m.G40
	if aJ != ck {
		goto d
	}
	cl = Fn2045(m, e, d)
	a = m.M
	c = cl
	goto b
a:
	cj = m.G11
	c = cj
	goto b
L:
	bU = m.G24
	if r != bU {
		goto ad
	}
	bV = m.G12
	if e == d {
		c = bV
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = m.G24
	if aA != bW {
		goto ae
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F != X {
		goto af
	}
	s = int32(uint32(F) >> 3)
ag:
	bX = m.G12
	if s == 0 {
		q = bX
		goto o
	}
	if s == 1 {
		goto Z
	}
	aF = s<<2 + 8
	Y = e + aF
	Z = s
	aa = d + aF
ah:
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bY - bZ
	if uint32(Z) < 2 {
		ae = ab
		goto q
	}
	aG = -4
	if ab == 0 {
		Y = Y + aG
		Z = Z + -1
		aa = aa + aG
		goto ah
	}
	ae = ab
	goto q
M:
	bR = m.G24
	if ay != bR {
		goto d
	}
	B = *(*float64)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(W) {
		goto ai
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bT = m.G12
	if base.F64_ne(B, base.F64_convert_i32_s(bS*(1-W&3))) != 0 {
		goto a
	}
	c = bT
	goto b
ai:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(B)<<1) {
		goto a
	}
	az = W & 3
	if base.F64_ge(B, float64(0)) == 0 {
		goto aj
	}
	if 1 < uint32(az) {
		goto a
	}
	if base.F64_lt(B, float64(1.073741824e+09)) == 0 {
		goto d
	}
	goto a
aj:
	if az == 0 {
		goto a
	}
	if base.F64_gt(B, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	goto a
ad:
	b3 = m.G25
	if r != b3 {
		goto ak
	}
	b4 = m.G12
	if e == d {
		c = b4
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b6 = m.G25
	if b5 != b6 {
		goto d
	}
	b7 = m.G11
	b8 = m.G12
	b9 = m.Env.PyUnicode_Equal(m, e, d)
	a = m.M
	if b9 != 0 {
		goto al
	}
	aI = b7
am:
	c = aI
	goto b
ae:
	b0 = m.G23
	if aA != b0 {
		goto d
	}
	C = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(ac) {
		goto an
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b2 = m.G12
	if base.F64_ne(C, base.F64_convert_i32_s(b1*(1-ac&3))) != 0 {
		goto a
	}
	c = b2
	goto b
af:
	aB = 3
	aC = F & aB
	if aC != X&aB {
		goto p
	}
	aD = 3
	aE = int32(uint32(F) >> (uint(aD) % 32))
	if base.B2i32(aE-int32(uint32(X)>>(uint(aD)%32)) != 0)&base.B2i32(aC != 1) != 0 {
		goto p
	}
	s = aE
	goto ag
an:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(C)<<1) {
		goto a
	}
	aH = ac & 3
	if base.F64_ge(C, float64(0)) == 0 {
		goto ao
	}
	if 1 < uint32(aH) {
		goto a
	}
	if base.F64_lt(C, float64(1.073741824e+09)) != 0 {
		goto a
	}
	goto d
ao:
	if aH == 0 {
		goto a
	}
	if base.F64_gt(C, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	goto a
ak:
	ca = m.G39
	if r != ca {
		goto aa
	}
	cb = m.G12
	if e == d {
		c = cb
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = m.G39
	if aJ != cc {
		goto ac
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ad != cd {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ce != cf {
		goto a
	}
	cg = m.G12
	if ad == 1 {
		c = cg
		goto b
	}
	ch = m.G12
	aK = 16
	ci = m.Env.Memcmp(m, e+aK, d+aK, ad)
	a = m.M
	if ci == 0 {
		c = ch
		goto b
	}
	goto a
al:
	aI = b8
	goto am
ab:
	cq = m.G39
	if aL != cq {
		goto d
	}
	cr = Fn2047(m, e, d)
	a = m.M
	c = cr
	goto b
N:
	aR = 0
	aS = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aS < aR {
		v = c
		w = aR
		x = V
		goto f
	}
	aT = aS
	goto O
Q:
	cC = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[68])))
	cD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aZ == 0 {
		goto ap
	}
	cE = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, h, aY)
	a = m.M
	k = cE
aq:
	t = 318
	if k == 0 {
		be = t
		goto t
	}
	a0 = 0
	a1 = m.Env.PySequence_Contains(m, e, k)
	a = m.M
	if a1 < a0 {
		v = k
		w = a0
		x = t
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	if a1 != 1 {
		goto ar
	}
	a4 = m.G12
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		f = a4
		g = b
		goto c
	}
	a6 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	f = a6
	g = b
	goto c
P:
	if !(j <= 1073741823) {
		f = c
		g = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		f = c
		g = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		f = c
		g = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	g = b
	goto c
ap:
	cF = m.Env.PyObject_GetAttr(m, h, aY)
	a = m.M
	k = cF
	goto aq
ar:
	cG = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[68])))
	cH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if a8 == 0 {
		goto as
	}
	cI = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, h, a7)
	a = m.M
	G = cI
at:
	af = 0
	if G == af {
		ag = af
		ah = t
		goto n
	}
	l = m.Env.PyList_New(m, int32(1))
	a = m.M
	if l == 0 {
		v = G
		w = af
		x = t
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(cK))) = G
	a9 = 0
	ba = m.Env.PySequence_Contains(m, e, l)
	a = m.M
	if a9 <= ba {
		goto au
	}
	v = a9
	w = l
	x = t
	goto f
as:
	cJ = m.Env.PyObject_GetAttr(m, h, a7)
	a = m.M
	G = cJ
	goto at
au:
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto z
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	cL = m.G11
	cM = m.G12
	if ba == 1 {
		goto av
	}
	u = cL
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		f = u
		g = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bd + 1
	f = u
	g = b
	goto c
av:
	u = cM
	goto aw
}
func Fn3138(m *base.Module) int32 {
	a := m.M
	var ay, b, J, c, q, az, aA, aB, aC, aD, K, k, aE, L, aF, aG int32
	var aH, aI, N, r, aJ, aK, aL, aM, aN, O, s, aO, aP, aQ, aR, aS int32
	var P, t, aT, aU, aV, aW, aX, Q, u, aY, aZ, a0, a1, a2, R, l int32
	var a3, S, a4, a5, a6, a7, T, v, a8, a9, ba, bb, bc, U, w, bd int32
	var be, bf, bg, bh, V, x, bi, bj, bk, bl, bm, W, y, bn, bo, bp int32
	var bq, br, X, n, bs, Y, bt, bu, bv, bw, Z, z, bx, by, bz, bA int32
	var bB, aa, A, bC, bD, bE, bF, bG, ab, B, bH, bI, bJ, bK, bL, ac int32
	var o, bM, bN, bO, bP, bQ, bR, ad, f, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, ae, p, b0, b1, b2, b3, b4, b5, af, C, b6, b7, b8, b9, ca int32
	var ag, D, cb, cc, cd, ce, cf, ah, E, cg, ch, ci, cj, ai, F, ck int32
	var cl, cm, cn, aj, d, co, cp, cq, cr, cs, ct, cu, cv, cw, ak, g int32
	var cx, cy, cz, cA, cB, cC, cD, cE, al, i, cF, cG, cH, cI, cJ, cK int32
	var cL, am, h, cM, cN, cO, an, cP, cQ, cR, cS, ao, j, cT, ap, cU int32
	var cV, cW, cX, aq, e, cY, cZ, c0, c1, ar, c2, c3, c4, c5, as, at int32
	var au, H, av, I, aw, ax, G int32
	var c6, c7, c8 int64
	ay = m.G0
	b = ay - 144
	m.G0 = b
	J = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		G = J
		goto b
	}
	q = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[71])))
	aC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[72])))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[73])))
	K = Fn3158(m, b+108, b+112, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[74]))) = K
	if K == 0 {
		goto a
	}
	k = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aE
	L = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71])))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[78])))
	N = Fn3158(m, b+104, b+112, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[79]))) = N
	if N == 0 {
		goto a
	}
	r = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[71])))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[82])))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[83])))
	O = Fn3158(m, b+100, b+112, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[84]))) = O
	if O == 0 {
		goto a
	}
	s = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[71])))
	aR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[82])))
	aS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[83])))
	P = Fn3158(m, b+96, b+112, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[86]))) = P
	if P == 0 {
		goto a
	}
	t = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[71])))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[82])))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[83])))
	Q = Fn3158(m, b+92, b+112, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[88]))) = Q
	if Q == 0 {
		goto a
	}
	u = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[71])))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[72])))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[90])))
	R = Fn3158(m, b+88, b+112, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[91]))) = R
	if R == 0 {
		goto a
	}
	l = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[71])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[93])))
	T = Fn3158(m, b+84, b+112, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[94]))) = T
	if T == 0 {
		goto a
	}
	v = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[71])))
	bb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[82])))
	bc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[97])))
	U = Fn3158(m, b+80, b+112, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[98]))) = U
	if U == 0 {
		goto a
	}
	w = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[71])))
	bg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[82])))
	bh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[97])))
	V = Fn3158(m, b+76, b+112, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[100]))) = V
	if V == 0 {
		goto a
	}
	x = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[71])))
	bl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[82])))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[97])))
	W = Fn3158(m, b+72, b+112, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[102]))) = W
	if W == 0 {
		goto a
	}
	y = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[71])))
	bq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[72])))
	br = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[104])))
	X = Fn3158(m, b+68, b+112, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[105]))) = X
	if X == 0 {
		goto a
	}
	n = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bs
	Y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	bt = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[71])))
	bv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77])))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107])))
	Z = Fn3158(m, b+64, b+112, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108]))) = Z
	if Z == 0 {
		goto a
	}
	z = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[71])))
	bA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[82])))
	bB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[97])))
	aa = Fn3158(m, b+60, b+112, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[110]))) = aa
	if aa == 0 {
		goto a
	}
	A = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[71])))
	bF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[82])))
	bG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[97])))
	ab = Fn3158(m, b+56, b+112, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[112]))) = ab
	if ab == 0 {
		goto a
	}
	B = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[71])))
	bK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[82])))
	bL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[97])))
	ac = Fn3158(m, b+52, b+112, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[114]))) = ac
	if ac == 0 {
		goto a
	}
	o = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	bR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	ad = Fn3158(m, b+48, b+112, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119]))) = ad
	if ad == 0 {
		goto a
	}
	f = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	ae = Fn3158(m, b+44, b+112, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126]))) = ae
	if ae == 0 {
		goto a
	}
	p = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[71])))
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[129])))
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[130])))
	af = Fn3158(m, b+40, b+112, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[131]))) = af
	if af == 0 {
		goto a
	}
	C = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[71])))
	b9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[133])))
	ca = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[134])))
	ag = Fn3158(m, b+36, b+112, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[135]))) = ag
	if ag == 0 {
		goto a
	}
	D = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[71])))
	ce = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[137])))
	cf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[138])))
	ah = Fn3158(m, b+32, b+112, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[139]))) = ah
	if ah == 0 {
		goto a
	}
	E = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cg
	c6 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_rotl(c6, int64(32))
	ch = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[71])))
	ci = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[142])))
	cj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[143])))
	ai = Fn3158(m, b+28, b+112, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[144]))) = ai
	if ai == 0 {
		goto a
	}
	F = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ck
	c7 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_rotl(c7, int64(32))
	cl = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[71])))
	cm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[146])))
	cn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[147])))
	aj = Fn3158(m, b+24, b+112, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[148]))) = aj
	if aj == 0 {
		goto a
	}
	d = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	ak = Fn3158(m, b+20, b+112, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152]))) = ak
	if ak == 0 {
		goto a
	}
	g = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157])))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158])))
	al = Fn3158(m, b+16, b+112, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[159]))) = al
	if al == 0 {
		goto a
	}
	i = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	cK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161])))
	am = Fn3158(m, b+12, b+112, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162]))) = am
	if am == 0 {
		goto a
	}
	h = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cO
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	cP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	ao = Fn3158(m, b+8, b+112, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169]))) = ao
	if ao == 0 {
		goto a
	}
	j = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cT
	c8 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = c8
	ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	cU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173])))
	cX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174])))
	aq = Fn3158(m, b+4, b+112, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175]))) = aq
	if aq == 0 {
		goto a
	}
	e = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c1
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	as = Fn3158(m, b, b+112, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180]))) = as
	if as == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		G = 0
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	H = 0
	if au == H {
		ax = H
		goto c
	}
	G = H
b:
	m.G0 = b + 144
	return G
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	G = ax
	goto b
a:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		G = J
		goto b
	}
	I = -1
	aw = av + I
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		G = I
		goto b
	}
	ax = I
	goto c
}
func Fn4213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bC, c, bD, P, Q, ak, R, bE, bF, o, G, bG, bH, bI, H int32
	var al, b, am, bJ, S, bK, u, an, I, bL, bM, bN, ao, ap, aq, ar int32
	var bO, bP, bQ, T, bR, U, v, as, at, bS, V, bT, w, au, av, aw int32
	var bU, bV, bW, W, bX, X, x, ax, ay, bY, az, bZ, aA, b0, b1, d int32
	var aB, b2, Y, b3, y, aC, aD, b4, b5, b6, aE, l, aF, J, aG, aH int32
	var i, b7, Z, p, b8, aI, aa, aJ, ab, aK, b9, n, e, f, ca, cb int32
	var cc, cd, aL, aM, ac, aN, aO, aP, ce, ad, cf, z, aQ, aR, cg, ch int32
	var ci, aS, q, aT, aU, aV, cj, K, ae, ck, cl, aW, aX, aY, A, aZ int32
	var L, a0, a1, a2, a3, a4, a5, af, a6, a7, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, N, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, cv, ag int32
	var cw, B, bi, bj, cx, cy, cz, bk, j, cA, cB, ah, ai, bl, bm, bn int32
	var bo, t, C, bp, bq, br, bs, bt, bu, bv, g, h, bw, r, s, D int32
	var E, bx, by, k, O, bz, bA, bB, F int32
	var cC int64
	_, _ = bI, bN
	aj = 0
	bC = m.G0
	c = bC - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aj
	bD = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cC
	if l3 == aj {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto b
	}
	if P == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 668
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I + 104795
	bL = m.G13
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, I+104387, c)
	a = m.M
b:
	bB = m.G1
	Fn4108(m, bB+642, 334, bB+1242)
	a = m.M
	F = 0
g:
	m.G0 = c + 64
	return F
c:
	O = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if O == 0 {
		F = k
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		F = k
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		F = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	F = k
	goto g
i:
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		k = D
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	if by != 0 {
		k = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	k = D
	goto c
d:
	if s == 0 {
		k = r
		goto c
	}
	D = r
	E = s
	goto i
a:
	bw = m.G1
	Fn4108(m, bw+642, h, bw+1242)
	a = m.M
	r = 0
	s = g
	goto d
h:
	g = 0
	h = 339
	goto a
j:
	bY = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[182])))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aA == 0 {
		goto R
	}
	b0 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, b, az)
	a = m.M
	d = b0
S:
	if d != 0 {
		goto T
	}
	g = 0
	h = 341
	goto a
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ay {
		k = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 1
	k = b
	goto c
k:
	at = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[183])))
	V = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[184])))
	bT = *(*int32)(unsafe.Add(a, uint32(V)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bS, V, bT)
	a = m.M
	if w == 0 {
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if au < 1073741824 {
		goto V
	}
	if b == w {
		goto e
	}
	goto j
v:
	if 1073741823 < U {
		goto w
	}
	as = U + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	if b != v {
		goto k
	}
	goto e
W:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto X
	}
	bO = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, ar, bP)
	a = m.M
	if bQ == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	T = Fn4110(m, S)
	a = m.M
	if T == 0 {
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	U = bR
	v = T
	goto v
Y:
	aq = an + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	U = aq
	v = u
	goto v
Z:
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
l:
	am = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[183])))
	S = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[185])))
	bK = *(*int32)(unsafe.Add(a, uint32(S)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, S, bK)
	a = m.M
	if u == 0 {
		goto W
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if an < 1073741824 {
		goto Y
	}
	if b != u {
		goto k
	}
	goto e
t:
	if l2 != 1 {
		goto Q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = H
	b = H
	goto l
u:
	R = 0
	bE = m.G1
	bF = Fn4159(m, l3, l1+l2<<2, c+56, R, c+52, l2, P, bE+668, R)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bF < R {
		goto Z
	}
	if l2 != 0 {
		b = o
		goto l
	}
	if o != 0 {
		b = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G + 668
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G + 104795
	bG = m.G13
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, G+104387, c+32)
	a = m.M
	goto b
P:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Q
	goto u
w:
	if b == v {
		goto e
	}
	goto k
x:
	if 1073741823 < X {
		goto y
	}
	ax = X + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	if b != x {
		goto j
	}
	goto e
U:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto ac
	}
	bU = m.G17
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, aw, bV)
	a = m.M
	if bW == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	W = Fn4110(m, V)
	a = m.M
	if W == 0 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bX
	x = W
	goto x
V:
	av = au + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	X = av
	x = w
	goto x
y:
	if b != x {
		goto j
	}
	goto e
R:
	b1 = m.Env.PyObject_GetAttr(m, b, az)
	a = m.M
	d = b1
	goto S
T:
	aB = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[183])))
	Y = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[186])))
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, b2, Y, b3)
	a = m.M
	if y == 0 {
		goto ad
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		l = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aC + 1
	l = y
z:
	aF = m.Env.PySequence_Contains(m, l, d)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if aF < 0 {
		goto ae
	}
	if 1073741823 < J {
		goto A
	}
	aG = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	if aF != 1 {
		goto af
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		D = b
		E = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	D = b
	E = d
	goto i
ad:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto B
	}
	b4 = m.G17
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, aD, b5)
	a = m.M
	if b6 != 0 {
		goto ag
	}
	g = d
	h = 342
	goto a
B:
	aE = Fn4110(m, Y)
	a = m.M
	if aE != 0 {
		l = aE
		goto z
	}
	g = d
	h = 342
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
f:
	bh = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[183])))
	ag = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[187])))
	cw = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cv, ag, cw)
	a = m.M
	if B == 0 {
		goto ah
	}
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		j = B
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bi + 1
	j = B
C:
	cA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cB = m.G22
	if cA == cB {
		goto ai
	}
	t = 0
	C = j
	bp = -2147483647
	bq = c + 60
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	br = Fn4101(m, C, bq, bp)
	a = m.M
	if t == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto D
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	if br != 0 {
		r = br
		s = d
		goto d
	}
	g = d
	h = 352
	goto a
E:
	if e == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if n == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if f == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto f
F:
	Fn4087(m, a6)
	a = m.M
	cm = m.G13
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = Fn4173(m, i, cn)
	a = m.M
	if co != 0 {
		goto G
	}
	cp = m.G26
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = Fn4173(m, i, cq)
	a = m.M
	if cr != 0 {
		goto G
	}
	cs = m.G6
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = Fn4173(m, i, ct)
	a = m.M
	if cu == 0 {
		goto ak
	}
G:
	N = *(*int32)(unsafe.Add(a, uint32(i)+88))
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = a8
	if N == a8 {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a9 {
		goto p
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ba
	if ba != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	Fn4174(m, i, e, n, f)
	a = m.M
	goto f
q:
	a6 = af
	a7 = 345
	goto F
H:
	if aO != 0 {
		goto E
	}
	aP = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[183])))
	ad = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[188])))
	cf = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, ce, ad, cf)
	a = m.M
	if z == 0 {
		goto al
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		q = z
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ + 1
	q = z
I:
	aT = m.Env.PySequence_Contains(m, q, d)
	a = m.M
	if aT < 0 {
		af = q
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto J
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if aT != 1 {
		goto E
	}
	cj = m.G32
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if d != cj {
		goto am
	}
	if 1073741823 < K {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 1
an:
	A = b
ao:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+92))
	L = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = n
	if L == 0 {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a0 {
		goto r
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a1
	if a1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	if e == 0 {
		goto s
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto s
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if f != 0 {
		goto ap
	}
	r = A
	s = d
	goto d
ae:
	ac = 342
	if 1073741823 < J {
		g = d
		h = ac
		goto a
	}
	aN = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		g = d
		h = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = d
	h = ac
	goto a
af:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	Z = b7
aq:
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	if p == 0 {
		goto ar
	}
	b8 = m.G5
	if p != b8 {
		goto as
	}
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aI != 0 {
		Z = aI
		goto aq
	}
	aa = 0
	n = aa
	e = aa
	f = aa
at:
	ca = m.G12
	if b == ca {
		goto K
	}
	cb = m.G11
	if b == cb {
		goto K
	}
	cc = m.G5
	if b != cc {
		goto au
	}
K:
	cd = m.G12
	aO = base.B2i32(b == cd)
	goto H
as:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ + 1
av:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aK {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aK + 1
aw:
	b9 = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	n = p
	e = ab
	f = b9
	goto at
au:
	aL = 0
	aM = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if aL <= aM {
		aO = aM
		goto H
	}
	af = aL
	goto q
L:
	af = 0
	goto q
al:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto ax
	}
	cg = m.G17
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aR, ch)
	a = m.M
	if ci == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	aS = Fn4110(m, ad)
	a = m.M
	if aS == 0 {
		goto L
	}
	q = aS
	goto I
am:
	if 1073741823 < K {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 1
ay:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ae
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	aW = m.Env.PyObject_VectorcallMethod(m, cl, c+56, int32(-2147483647), ae)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aX {
		goto M
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	if aY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
M:
	if aW != 0 {
		A = aW
		goto ao
	}
	a6 = ae
	a7 = 347
	goto F
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(a4 <= 1073741823) {
		r = A
		s = d
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		r = A
		s = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = A
	s = d
	goto d
ak:
	Fn4174(m, i, e, n, f)
	a = m.M
	g = d
	h = a7
	goto a
ah:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto N
	}
	cx = m.G17
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_GivenExceptionMatches(m, bj, cy)
	a = m.M
	if cz != 0 {
		goto az
	}
	g = d
	h = 352
	goto a
N:
	bk = Fn4110(m, ag)
	a = m.M
	if bk != 0 {
		j = bk
		goto C
	}
	g = d
	h = 352
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
ai:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bl {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bl + 1
aA:
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bm {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bm + 1
aB:
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto O
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	t = ai
	C = ah
	bp = 2
	bq = c + 56
	goto aj
}
func Fn4366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bL, b, ar, bM, F, as, W, at, X, au, bN, bO, Y, av, Z, aw int32
	var G, bP, bQ, bR, bS, bT, ax, aa, ab, ay, bU, az, aA, ac, q, r int32
	var bV, bW, bX, bY, aB, aC, c, ad, aD, x, bZ, ae, h, b0, aE, af int32
	var aF, ag, aG, b1, ah, s, t, ai, aH, aI, i, b2, b3, d, aJ, f int32
	var b4, b5, g, b6, b7, aj, ak, aK, aL, aM, aN, aO, y, al, aP, u int32
	var aQ, aR, b8, b9, ca, aS, aT, cb, cc, H, am, aU, aV, aW, aX, aY int32
	var an, aZ, z, cd, ce, v, a0, a1, a2, a3, a4, I, a5, a6, a7, a8 int32
	var a9, J, ba, bb, bc, bd, be, bf, j, k, l, bg, ao, bh, bi, K int32
	var cf, cg, ch, bj, ap, ci, bk, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, L, n, A, cu, cv, B, bl, bm, bn, cw, cx, C, bo, bp int32
	var w, bq, br, o, e, N, bs, bt, O, bu, bv, P, bw, bx, by, bz int32
	var bA, aq, bB, Q, R, bC, bD, p, S, bE, bF, D, T, cy, cz, cA int32
	var U, bG, bH, V, bI, bJ, bK, E int32
	var cB int64
	_, _ = bR, cA
	bL = m.G0
	b = bL - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ar = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	cB = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cB
	if l3 == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto q
	}
	as = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto r
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 30738
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 21106
	bP = m.G13
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, G+104387, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	bK = m.G1
	Fn4242(m, bK+30707, 267, bK+919)
	a = m.M
	E = 0
f:
	m.G0 = b + 96
	return E
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bG {
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bH
	if bH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 30738
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 21106
	cy = m.G13
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, T+104387, b+32)
	a = m.M
	goto d
H:
	D = q + 2
	goto c
I:
	D = q + 3
	goto c
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	aD = b + 76
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+92))
	ae = bZ
J:
	h = *(*int32)(unsafe.Add(a, uint32(ae)))
	if h == 0 {
		goto K
	}
	b0 = m.G5
	if h != b0 {
		goto L
	}
K:
	aE = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aE != 0 {
		ae = aE
		goto J
	}
	af = 0
	ah = af
	s = af
	t = af
M:
	ai = 0
	aH = Fn4367(m, c, aC)
	a = m.M
	if ai <= aH {
		goto N
	}
	aI = 0
	j = 269
	k = aI
	l = aI
a:
	bg = 0
	ao = j
	bh = k
	bi = l
O:
	Fn4225(m, bg)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	Fn4225(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	Fn4225(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	cf = m.G13
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = Fn4342(m, x, cg)
	a = m.M
	if ch == K {
		o = ao
		e = ai
		goto b
	}
	bj = m.G1
	Fn4242(m, bj+30707, ao, bj+919)
	a = m.M
	Fn4340(m, x, b+92, b+88, b+84)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = m.G25
	if ap != ci {
		goto P
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		n = c
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bk + 1
	n = c
s:
	A = 273
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[192])))
	B = m.Env.PyUnicode_Concat(m, cv, n)
	a = m.M
	if B != 0 {
		goto Q
	}
	o = A
	e = n
b:
	Fn4344(m, x, t, ah, s)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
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
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	if e == 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto l
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	bA = m.G1
	Fn4242(m, bA+30707, o, bA+919)
	a = m.M
	aq = 0
	bB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bB == aq {
		p = aq
		goto m
	}
	Q = bB
	R = aq
R:
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		p = R
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		p = R
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	p = R
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		E = p
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		E = p
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	if bF != 0 {
		E = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	E = p
	goto f
t:
	ax = (2 - l2) & 3
	if ax == 0 {
		ac = l2
		goto S
	}
	aa = l2
	ab = b + 64 + l2<<2
	ay = ax
T:
	bU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bU == 0 {
		D = aa
		goto c
	}
	az = aa + 1
	aA = ay + -1
	if aA != 0 {
		aa = az
		ab = ab + 4
		ay = aA
		goto T
	}
	ac = az
S:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = ac
	r = b + 64 + ac<<2
U:
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if bV == 0 {
		D = q
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bW != 0 {
		goto V
	}
	D = q + 1
	goto c
E:
	bS = m.G1
	bT = Fn4333(m, l3, as, b+72, b+64, l2, F, bS+30738)
	a = m.M
	if bT < 0 {
		goto d
	}
	goto t
q:
	if l2 != 2 {
		goto G
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	goto g
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	bN = m.G1
	bO = Fn4333(m, l3, as, b+72, b+64, l2, F, bN+30738)
	a = m.M
	if bO < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
F:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto r
V:
	bX = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bX == 0 {
		goto H
	}
	bY = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bY == 0 {
		goto I
	}
	aB = q + 4
	if aB != 2 {
		q = aB
		r = r + 16
		goto U
	}
	goto g
L:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aF + 1
aa:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aG {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aG + 1
ab:
	b1 = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	ah = h
	s = b1
	t = ag
	goto M
N:
	if aH != 0 {
		goto ac
	}
	i = 270
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[193])))
	d = Fn4238(m, b3)
	a = m.M
	if d != 0 {
		goto ad
	}
	aJ = 0
	j = i
	k = aJ
	l = aJ
	goto a
ac:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
ae:
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ah
	if J == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	if t == 0 {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	Q = c
	R = c
	goto R
ad:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		j = i
		k = 0
		l = d
		goto a
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[194])))
	g = Fn4238(m, b5)
	a = m.M
	if g == 0 {
		j = i
		k = f
		l = d
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = m.G22
	if b6 == b7 {
		goto af
	}
	aO = aD
	y = g
	al = 0
	aP = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	u = Fn4239(m, y, aO, aP)
	a = m.M
	Fn4225(m, al)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	if u == 0 {
		j = i
		k = f
		l = d
		goto a
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[195])))
	ca = m.Env.PyDict_SetItem(m, f, b9, u)
	a = m.M
	if ca < 0 {
		bg = u
		ao = i
		bh = f
		bi = d
		goto O
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = m.G22
	if cb == cc {
		goto ah
	}
	aY = -2147483646
	an = 0
	aZ = aD
	z = d
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	v = Fn4239(m, z, aZ, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	Fn4225(m, an)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if v != 0 {
		goto aj
	}
	j = i
	k = a2
	l = 0
	goto a
af:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
ak:
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL + 1
al:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aO = b + 72
	y = aj
	al = ak
	aP = 2
	goto ag
ah:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aU {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aU + 1
am:
	aV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aV + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aY = 3
	an = am
	aZ = b + 72
	z = H
	goto ai
aj:
	I = 0
	Fn4275(m, v, I, I, I)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	j = i
	k = I
	l = a7
	goto a
P:
	cj = m.G24
	if ap != cj {
		goto ao
	}
	ck = m.G24
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+44))
	cm = m.T0[cl].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = cm
B:
	if L == 0 {
		o = 273
		e = ai
		goto b
	}
	n = L
	goto s
ao:
	cn = m.G23
	if ap == cn {
		co = m.G23
		cp = *(*int32)(unsafe.Add(a, uint32(co)+44))
		cq = m.T0[cp].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		L = cq
		goto B
	}
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[197])))
	ct = m.Env.PyObject_Format(m, c, cs)
	a = m.M
	L = ct
	goto B
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto C
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bm
	if bm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	cw = m.G13
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	C = Fn4239(m, cx, b+76, -2147483647)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	if C == 0 {
		o = A
		e = bn
		goto b
	}
	w = 0
	Fn4275(m, C, w, w, w)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		o = A
		e = w
		goto b
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		o = A
		e = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = A
	e = w
	goto b
}
func Fn4389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bN, b, as, bO, A, at, Z, au, aa, av, bP, bQ, ab, aw, ac, ax int32
	var B, bR, bS, bT, bU, bV, ay, ad, ae, az, bW, aA, aB, af, k, l int32
	var bX, bY, bZ, b0, aC, aD, c, ag, t, b1, ah, g, b2, aE, ai, aF int32
	var aj, aG, b3, ak, n, o, aH, aI, aJ, p, aK, aL, aM, aN, al, am int32
	var b4, b5, d, e, aO, aP, b6, b7, b8, C, b9, ca, cb, aQ, q, aR int32
	var cc, cd, ce, aS, aT, cf, cg, D, an, aU, aV, aW, aX, aY, ao, aZ int32
	var u, ch, ci, r, a0, a1, a2, a3, a4, a5, E, a6, a7, a8, a9, F int32
	var ba, bb, bc, bd, be, bf, G, H, I, bg, J, K, L, N, bh, bi int32
	var ap, bj, bk, O, cj, ck, cl, bl, aq, cm, bm, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, P, h, v, cy, cz, w, bn, bo, bp, cA int32
	var cB, x, bq, br, s, bs, bt, i, f, Q, bu, bv, R, bw, bx, S int32
	var by, bz, bA, bB, bC, ar, bD, T, U, bE, bF, j, V, bG, bH, y int32
	var W, cC, cD, cE, X, bI, bJ, Y, bK, bL, bM, z int32
	var cF int64
	_, _ = bT, cE
	bN = m.G0
	b = bN - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	as = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	cF = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	if l3 == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto s
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto t
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 31225
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21106
	bR = m.G13
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, B+104387, b)
	a = m.M
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
i:
	bM = m.G1
	Fn4242(m, bM+31194, 323, bM+919)
	a = m.M
	z = 0
e:
	m.G0 = b + 96
	return z
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bI {
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bJ
	if bJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 31225
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 21106
	cC = m.G13
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, W+104387, b+32)
	a = m.M
	goto c
J:
	y = k + 2
	goto b
K:
	y = k + 3
	goto b
f:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	ah = b1
L:
	g = *(*int32)(unsafe.Add(a, uint32(ah)))
	if g == 0 {
		goto M
	}
	b2 = m.G5
	if g != b2 {
		goto N
	}
M:
	aE = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if aE != 0 {
		ah = aE
		goto L
	}
	ai = 0
	ak = ai
	n = ai
	o = ai
O:
	aH = 325
	aI = 0
	aJ = m.Env.PyObject_Size(m, c)
	a = m.M
	if aJ == -1 {
		goto u
	}
	p = m.Env.PyLong_FromSsize_t(m, aJ)
	a = m.M
	if p == 0 {
		goto u
	}
	aK = 0
	aL = Fn4390(m, p, aD)
	a = m.M
	if aK <= aL {
		goto P
	}
	J = p
	K = aH
	L = aK
	N = 0
j:
	bh = J
	bi = 0
	ap = K
	bj = L
	bk = N
Q:
	Fn4225(m, bi)
	a = m.M
	Fn4225(m, bh)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	Fn4225(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	Fn4225(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	cj = m.G13
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = Fn4342(m, t, ck)
	a = m.M
	if cl == O {
		i = ap
		f = aI
		goto a
	}
	bl = m.G1
	Fn4242(m, bl+31194, ap, bl+919)
	a = m.M
	Fn4340(m, t, b+92, b+88, b+84)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = m.G25
	if aq != cm {
		goto R
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		h = c
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bm + 1
	h = c
v:
	v = 332
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[200])))
	w = m.Env.PyUnicode_Concat(m, cz, h)
	a = m.M
	if w != 0 {
		goto S
	}
	i = v
	f = h
a:
	Fn4344(m, t, n, ak, o)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Q == 0 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bu {
		goto k
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bv
	if bv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == 0 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bw {
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bx
	if bx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < by {
		goto m
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bz
	if bz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto n
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	bC = m.G1
	Fn4242(m, bC+31194, i, bC+919)
	a = m.M
	ar = 0
	bD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bD == ar {
		j = ar
		goto o
	}
	T = bD
	U = ar
T:
	bE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bE {
		j = U
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bF
	if bF != 0 {
		j = U
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	j = U
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		z = j
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bG {
		z = j
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bH
	if bH != 0 {
		z = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	z = j
	goto e
w:
	ay = (2 - l2) & 3
	if ay == 0 {
		af = l2
		goto U
	}
	ad = l2
	ae = b + 64 + l2<<2
	az = ay
V:
	bW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bW == 0 {
		y = ad
		goto b
	}
	aA = ad + 1
	aB = az + -1
	if aB != 0 {
		ad = aA
		ae = ae + 4
		az = aB
		goto V
	}
	af = aA
U:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = af
	l = b + 64 + af<<2
W:
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	if bX == 0 {
		y = k
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bY != 0 {
		goto X
	}
	y = k + 1
	goto b
G:
	bU = m.G1
	bV = Fn4333(m, l3, at, b+72, b+64, l2, A, bU+31225)
	a = m.M
	if bV < 0 {
		goto c
	}
	goto w
s:
	if l2 != 2 {
		goto I
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ax + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	goto f
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	bP = m.G1
	bQ = Fn4333(m, l3, at, b+72, b+64, l2, A, bP+31225)
	a = m.M
	if bQ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
H:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	goto t
X:
	bZ = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bZ == 0 {
		goto J
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if b0 == 0 {
		goto K
	}
	aC = k + 4
	if aC != 2 {
		k = aC
		l = l + 16
		goto W
	}
	goto f
N:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aF + 1
ac:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aG + 1
ad:
	b3 = m.Env.PyException_GetTraceback(m, g)
	a = m.M
	ak = g
	n = aj
	o = b3
	goto O
g:
	bg = 0
	J = bg
	K = H
	L = I
	N = bg
	goto j
u:
	H = aH
	I = 0
	goto g
P:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if aL == 0 {
		goto ae
	}
	al = 326
	am = 0
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[193])))
	d = Fn4238(m, b5)
	a = m.M
	if d == am {
		H = al
		I = am
		goto g
	}
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto af
	}
	J = 0
	K = 328
	L = am
	N = d
	goto j
h:
	J = G
	K = 328
	L = e
	N = d
	goto j
ae:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	F = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ak
	if F == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	if n == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if o == 0 {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto r
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	T = c
	U = c
	goto T
af:
	aO = 0
	aP = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[201])))
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[202])))
	b8 = m.Env.PyDict_SetItem(m, e, b6, b7)
	a = m.M
	if b8 < aO {
		G = aO
		goto h
	}
	C = 0
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[203])))
	cb = m.Env.PyDict_SetItem(m, e, ca, aD)
	a = m.M
	if cb < C {
		G = C
		goto h
	}
	aQ = m.Env.PyObject_Size(m, c)
	a = m.M
	if aQ == -1 {
		G = C
		goto h
	}
	q = m.Env.PyLong_FromSsize_t(m, aQ)
	a = m.M
	if q == 0 {
		G = C
		goto h
	}
	aR = 0
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[204])))
	ce = m.Env.PyDict_SetItem(m, e, cd, q)
	a = m.M
	if !(aR <= ce) {
		bh = aR
		bi = q
		ap = 328
		bj = e
		bk = d
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cg = m.G22
	if cf == cg {
		goto ah
	}
	aY = -2147483646
	ao = 0
	aZ = b + 76
	u = d
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	r = Fn4239(m, u, aZ, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	Fn4225(m, ao)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto A
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	if r == a5 {
		H = al
		I = a2
		goto g
	}
	E = 0
	Fn4275(m, r, E, E, E)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	H = al
	I = E
	goto g
ah:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aU {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aU + 1
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aV {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aV + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	aY = 3
	ao = an
	aZ = b + 72
	u = D
	goto ai
R:
	cn = m.G24
	if aq != cn {
		goto al
	}
	co = m.G24
	cp = *(*int32)(unsafe.Add(a, uint32(co)+44))
	cq = m.T0[cp].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	P = cq
D:
	if P == 0 {
		i = 332
		f = aI
		goto a
	}
	h = P
	goto v
al:
	cr = m.G23
	if aq == cr {
		cs = m.G23
		ct = *(*int32)(unsafe.Add(a, uint32(cs)+44))
		cu = m.T0[ct].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		P = cu
		goto D
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[197])))
	cx = m.Env.PyObject_Format(m, c, cw)
	a = m.M
	P = cx
	goto D
S:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto E
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	cA = m.G13
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	x = Fn4239(m, cB, b+76, -2147483647)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	if x == 0 {
		i = v
		f = bp
		goto a
	}
	s = 0
	Fn4275(m, x, s, s, s)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bs {
		i = v
		f = s
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bt
	if bt != 0 {
		i = v
		f = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	i = v
	f = s
	goto a
}
func Fn4419(m *base.Module) int32 {
	a := m.M
	var s, b, i, d, c, t, u, v, w, x, y, z, A, B, C, j int32
	var e, D, E, k, F, G, H, I, l, n, o, g, p, h, q, r int32
	var f int32
	s = m.G0
	b = s - 48
	m.G0 = b
	i = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		f = i
		goto a
	}
	c = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213])))
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[214])))
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[215])))
	j = Fn4426(m, b+12, b+16, A, B, C, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216]))) = j
	if j == 0 {
		goto b
	}
	e = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	l = Fn4426(m, b+8, b+16, G, H, I, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222]))) = l
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		f = 0
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	g = 0
	if o == g {
		r = g
		goto c
	}
	f = g
a:
	m.G0 = b + 48
	return f
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = r
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		f = i
		goto a
	}
	h = -1
	q = p + h
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		f = h
		goto a
	}
	r = h
	goto c
}
func Fn4831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bN, b, ao, F, ap, U, aq, V, ar, W, as, bO, bP, X, at int32
	var Y, au, Z, av, G, bQ, bR, bS, bT, bU, aw, ax, aa, ab, bV, ac int32
	var ad, q, r, bW, bX, bY, bZ, ay, az, ae, b0, af, b1, x, aA, aB int32
	var b2, b3, b4, aC, e, b5, aD, b6, aE, b7, b8, c, ag, ah, aF, aG int32
	var b9, aH, ca, aI, cb, cc, d, aJ, aK, cd, ai, ce, y, aL, aM, cf int32
	var cg, ch, aN, f, ci, aO, cj, aP, ck, cl, g, aQ, aR, cm, cn, aj int32
	var ak, aS, aT, aU, aV, z, s, aW, aX, aY, h, aZ, a0, a1, a2, al int32
	var co, cp, H, i, a3, a4, a5, a6, cq, a7, am, cr, a8, j, a9, A int32
	var B, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, k, t, u, v, w, br, bs, I, J, K, L, bt, bu, l int32
	var n, o, bv, bw, bx, by, p, bz, C, N, bA, bB, O, bC, bD, P int32
	var bE, bF, D, Q, cs, ct, cu, R, bG, bH, S, bI, bJ, T, bK, bL int32
	var bM, E int32
	var cv, cw int64
	_, _ = bS, cu
	an = 0
	bN = m.G0
	b = bN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ao = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	if l3 == an {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto p
	}
	ap = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 21106
	bQ = m.G13
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, G+104387, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	bM = m.G1
	Fn4675(m, bM+90462, 234, bM+1805)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 21106
	cs = m.G13
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, Q+104387, b+32)
	a = m.M
	goto c
M:
	D = r + 2
	goto b
N:
	D = r + 3
	goto b
O:
	D = l2 + ab
	goto b
f:
	az = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[225])))
	af = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[226])))
	b1 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b0, af, b1)
	a = m.M
	if x == 0 {
		goto P
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		e = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
	e = x
s:
	b5 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[227])))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aE == 0 {
		goto Q
	}
	b7 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	c = b7
R:
	ag = 238
	if c != 0 {
		goto S
	}
	ah = 0
	k = e
	t = ah
	u = ah
	v = ah
	w = ag
g:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if v == 0 {
		l = t
		n = u
		o = w
		goto j
	}
	I = t
	J = u
	K = v
	L = w
T:
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		l = I
		n = J
		o = L
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		l = I
		n = J
		o = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	l = I
	n = J
	o = L
j:
	if n == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if l == 0 {
		p = o
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		p = o
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		p = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = o
a:
	bz = m.G1
	Fn4675(m, bz+90462, p, bz+1805)
	a = m.M
	C = 0
U:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		E = C
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		E = C
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bF
	if bF != 0 {
		E = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	E = C
	goto e
u:
	aw = 3
	ax = l2 & aw
	if ax == aw {
		ad = l2
		goto V
	}
	aa = b + 80 + l2<<2
	ab = 0
W:
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bV == 0 {
		goto O
	}
	ac = ab + 1
	if ax^ac != 3 {
		aa = aa + 4
		ab = ac
		goto W
	}
	ad = l2 + ac
V:
	if uint32(l2) < 3 {
		goto f
	}
	q = b + 80 + ad<<2
	r = ad
X:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if bW == 0 {
		D = r
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bX != 0 {
		goto Y
	}
	D = r + 1
	goto b
J:
	bT = m.G1
	bU = Fn4803(m, l3, ap, b+64, b+80, l2, F, bT+91764)
	a = m.M
	if bU < 0 {
		goto c
	}
	goto u
p:
	if l2 != 3 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	goto f
q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	bO = m.G1
	bP = Fn4803(m, l3, ap, b+64, b+80, l2, F, bO+91764)
	a = m.M
	if bP < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	goto q
K:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	goto r
Y:
	bY = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bY == 0 {
		goto M
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bZ == 0 {
		goto N
	}
	ay = r + 4
	if ay != 3 {
		q = q + 16
		r = ay
		goto X
	}
	goto f
P:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto v
	}
	b2 = m.G17
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aB, b3)
	a = m.M
	if b4 != 0 {
		goto af
	}
	p = 238
	goto a
v:
	aC = Fn4680(m, af)
	a = m.M
	if aC != 0 {
		e = aC
		goto s
	}
	p = 238
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
Q:
	b8 = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	c = b8
	goto R
S:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	b9 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[228])))
	ca = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aI == 0 {
		goto ag
	}
	cb = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, ae, aH)
	a = m.M
	d = cb
ah:
	if d != 0 {
		goto ai
	}
	aJ = 0
	I = aJ
	J = aJ
	K = c
	L = 239
	goto T
ag:
	cc = m.Env.PyObject_GetAttr(m, ae, aH)
	a = m.M
	d = cc
	goto ah
ai:
	aK = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[225])))
	ai = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[226])))
	ce = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cd, ai, ce)
	a = m.M
	if y == 0 {
		goto aj
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		f = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
	f = y
x:
	ci = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[229])))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aP == 0 {
		goto ak
	}
	ck = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, f, aO)
	a = m.M
	g = ck
al:
	if g == 0 {
		bp = f
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cn = m.G22
	if cm == cn {
		goto am
	}
	z = g
	s = 0
	aW = b + 68
	aX = -2147483648
an:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	h = Fn4668(m, z, aW, aX)
	a = m.M
	if s == aY {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	al = 0
	if h == al {
		bp = al
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G22
	if co != cp {
		goto ao
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a3 + 1
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a4 + 1
aq:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cq = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[230])))
	if a7 == 0 {
		goto ar
	}
	j = a7
	a9 = b + 64
	A = H
	B = i
	ba = 2
as:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bb + 1
at:
	bc = m.Env.PyObject_Vectorcall(m, A, a9, ba, j)
	a = m.M
	if B == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if bc != 0 {
		C = bc
		goto U
	}
	p = 238
	goto a
G:
	bq = 0
	k = d
	t = bq
	u = bq
	v = c
	w = 239
	goto g
aj:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto au
	}
	cf = m.G17
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aM, cg)
	a = m.M
	if ch == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aN = Fn4680(m, ai)
	a = m.M
	if aN == 0 {
		goto G
	}
	f = aN
	goto x
ak:
	cl = m.Env.PyObject_GetAttr(m, f, aO)
	a = m.M
	g = cl
	goto al
y:
	k = d
	t = bp
	u = 0
	v = c
	w = 239
	goto g
am:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aS + 1
av:
	aT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aT + 1
aw:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	z = aj
	s = ak
	aW = b + 64
	aX = 1
	goto an
ax:
	k = d
	t = 0
	u = h
	v = c
	w = ag
	goto g
ar:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	k = d
	t = al
	u = h
	v = H
	w = ag
	goto g
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	cr = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[230])))
	if a8 == am {
		goto ax
	}
	j = a8
	a9 = b + 68
	A = c
	B = am
	ba = -2147483647
	goto as
}
func Fn5261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bg, b, bh, g, c, l, ak, bi, bj, n, al, o, p, q, am int32
	var an, r, s, ao, bk, ap, aq, bl, bm, t, ar, u, as, bn, at, bo int32
	var bp, bq, v, au, br, w, av, bs, x, aw, bt, y, ax, bu, z, ay int32
	var bv, A, az, bw, B, aA, bx, C, aB, by, D, aC, bz, E, aD, bA int32
	var F, aE, bB, G, aF, bC, H, aG, bD, I, aH, bE, J, aI, bF, K int32
	var aJ, bG, L, aK, bH, N, aL, bI, O, aM, bJ, P, aN, bK, Q, aO int32
	var bL, R, aP, bM, S, aQ, bN, T, aR, bO, U, aS, bP, V, aT, bQ int32
	var W, aU, bR, X, aV, bS, Y, aW, bT, Z, aX, bU, aa, aY, bV, ab int32
	var aZ, bW, ac, a0, a1, a2, ad, ae, bX, a3, a4, af, d, e, bY, bZ int32
	var b0, b1, a5, b2, a6, b3, b4, b5, b6, b7, ag, b8, b9, ca, cb, h int32
	var cc, cd, ce, cf, a7, cg, ah, i, a8, a9, ch, ba, f, j, ci, cj int32
	var ck, ai, k, bb, bc, bd, be, bf int32
	_, _, _, _ = b7, cb, ce, ck
	aj = 0
	bg = m.G0
	b = bg - 384
	m.G0 = b
	base.MemoryFill(m, b+240, aj, int32(140))
	bh = m.G1
	base.MemoryCopy(m, b+96, bh+717440, int32(144))
	if l3 == aj {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto a
	}
	if g == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch l2 {
	case 0:
		goto g
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h + 56344
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + 104795
	cc = m.G13
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, h+104387, b+16)
	a = m.M
a:
	ai = 0
k:
	k = *(*int32)(unsafe.Add(a, uint32(b+240+ai)))
	if k == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	bd = ai + 4
	if bd != 140 {
		ai = bd
		goto k
	}
	be = m.G1
	Fn5078(m, be+56303, 1122, be+1639)
	a = m.M
	bf = 0
l:
	m.G0 = b + 384
	return bf
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j + 56344
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j + 104795
	ci = m.G13
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, j+104387, b+64)
	a = m.M
	goto a
m:
	f = d + 2
	goto b
n:
	f = d + 3
	goto b
o:
	cf = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < a7 {
		goto p
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = a7 + 1
p:
	ah = 0
q:
	i = *(*int32)(unsafe.Add(a, uint32(b+240+ah)))
	if i == 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto e
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	ch = m.G5
	ba = ah + 4
	if ba != 140 {
		ah = ba
		goto q
	}
	bf = ch
	goto l
f:
	if l2 != 1 {
		goto j
	}
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 56344
	b8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
	b9 = m.G13
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, ag+91793, b)
	a = m.M
	goto a
g:
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+87)))
	if bj&4 == 0 {
		goto r
	}
	n = l2 << 2
	al = l1 + n
	o = b + 96 + n
	p = 0
s:
	q = p << 2
	am = *(*int32)(unsafe.Add(a, uint32(l3+16+q)))
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if an == 0 {
		goto t
	}
	r = b + 240 + n
	s = o + 4
	ao = an
u:
	bk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bk == am {
		goto v
	}
	ap = 4
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if aq != 0 {
		r = r + ap
		s = s + ap
		ao = aq
		goto u
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 0
	bl = m.G1
	bm = Fn5205(m, am, b+96, o, b+380, bl+56344)
	a = m.M
	switch bm + 1 {
	case 0:
		goto a
	default:
	case 2:
		goto w
	}
h:
	at = p + 1
	if at != g {
		p = at
		goto s
	}
x:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bq != 0 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = v
y:
	br = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if br != 0 {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = w
A:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bs != 0 {
		goto C
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aw + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = x
C:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if bt != 0 {
		goto E
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = y
E:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if bu != 0 {
		goto G
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ay + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = z
G:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if bv != 0 {
		goto I
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = az + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = A
I:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if bw != 0 {
		goto K
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aA + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = B
K:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if bx != 0 {
		goto M
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aB {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aB + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = C
M:
	by = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if by != 0 {
		goto O
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = D
O:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if bz != 0 {
		goto Q
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = E
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bA != 0 {
		goto S
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aE {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aE + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = F
S:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bB != 0 {
		goto U
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aF {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aF + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = G
U:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bC != 0 {
		goto W
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aG {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aG + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = H
W:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bD != 0 {
		goto Y
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aH {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aH + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = I
Y:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if bE != 0 {
		goto aa
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aI + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = J
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if bF != 0 {
		goto ac
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = K
ac:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if bG != 0 {
		goto ae
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aK {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aK + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = L
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if bH != 0 {
		goto ag
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aL {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aL + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = N
ag:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if bI != 0 {
		goto ai
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aM {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aM + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = O
ai:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if bJ != 0 {
		goto ak
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aN {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aN + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = P
ak:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if bK != 0 {
		goto am
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aO {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aO + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Q
am:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if bL != 0 {
		goto ao
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aP + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = R
ao:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if bM != 0 {
		goto aq
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aQ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = S
aq:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if bN != 0 {
		goto as
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aR + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = T
as:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if bO != 0 {
		goto au
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aS + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = U
au:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if bP != 0 {
		goto aw
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aT {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aT + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = V
aw:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if bQ != 0 {
		goto ay
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aU {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aU + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = W
ay:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if bR != 0 {
		goto aA
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+116))
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aV {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aV + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = X
aA:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if bS != 0 {
		goto aC
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aW {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = Y
aC:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if bT != 0 {
		goto aE
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aX {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aX + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = Z
aE:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if bU != 0 {
		goto aG
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aY {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aY + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = aa
aG:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if bV != 0 {
		goto aI
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+132))
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aZ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aZ + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = ab
aI:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if bW != 0 {
		goto aK
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+136))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a0 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ac
aK:
	if 0 < l2 {
		goto c
	}
	a1 = (1 - l2) & 3
	if a1 == 0 {
		af = l2
		goto aM
	}
	a2 = a1
	ad = l2
	ae = b + 240 + l2<<2
aN:
	bX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bX == 0 {
		f = ad
		goto b
	}
	a3 = ad + 1
	a4 = a2 + -1
	if a4 != 0 {
		a2 = a4
		ad = a3
		ae = ae + 4
		goto aN
	}
	af = a3
aM:
	if uint32(l2+2) < 3 {
		goto c
	}
	d = af
	e = b + 240 + af<<2
aO:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if bY == 0 {
		f = d
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bZ != 0 {
		goto aP
	}
	f = d + 1
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = l
	goto g
r:
	bo = m.G1
	bp = Fn5207(m, l3, b+96, b+240, l2, g, bo+56344, 1)
	a = m.M
	if bp < 0 {
		goto a
	}
	goto x
w:
	u = *(*int32)(unsafe.Add(a, uint32(al+q)))
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = as + 1
aR:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+380))
	*(*int32)(unsafe.Add(a, uint32(b+240+bn<<2))) = u
	goto h
v:
	t = *(*int32)(unsafe.Add(a, uint32(al+q)))
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	goto h
c:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if b2 != 0 {
		goto o
	}
	a6 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6 + 56344
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4
	b5 = m.G13
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, a6+91793, b+48)
	a = m.M
	goto a
aP:
	b0 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if b0 == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if b1 == 0 {
		goto n
	}
	a5 = d + 4
	if a5 != 1 {
		d = a5
		e = e + 16
		goto aO
	}
	goto c
	goto c
}
func Fn5287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bB, b, aj, A, ak, O, al, P, am, Q, an, R, bC, bD, S int32
	var ao, T, ap, U, aq, B, bE, bF, bG, V, bH, bI, ar, as, W, X int32
	var bJ, Y, Z, o, p, bK, bL, bM, bN, at, bO, au, av, h, d, bP int32
	var aw, bQ, bR, e, aa, bS, bT, bU, bV, ax, ay, az, l, aA, bW, aB int32
	var bX, aC, bY, bZ, i, aD, v, ab, c, b0, b1, aE, b2, aF, b3, b4 int32
	var q, aG, aH, b5, aI, b6, b7, w, x, aJ, aK, ac, ad, aL, aM, j int32
	var n, C, D, aN, k, aO, aP, aQ, aR, aS, b8, aT, b9, aU, ca, cb int32
	var aV, E, aW, cc, aX, cd, aY, ce, cf, r, aZ, a0, cg, a1, ch, a2 int32
	var ci, a3, cj, ck, s, cl, cm, F, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, ae, bi, bj, bk, af, ag, ah, f, g, bl int32
	var t, u, bm, bn, G, bo, bp, H, bq, br, I, bs, bt, y, J, cn int32
	var co, cp, K, bu, bv, L, bw, bx, N, by, bz, bA, z int32
	var cq, cr int64
	_, _ = bG, cp
	ai = 0
	bB = m.G0
	b = bB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aj = m.G1
	cq = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	if l3 == ai {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto r
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 44283
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21106
	bE = m.G13
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, B+104387, b)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		goto i
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < by {
		goto j
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	bA = m.G1
	Fn5078(m, bA+44249, 1787, bA+1639)
	a = m.M
	z = 0
g:
	m.G0 = b + 96
	return z
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bu {
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bv
	if bv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 44283
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 21106
	cn = m.G13
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, J+104387, b+32)
	a = m.M
	goto e
I:
	y = p + 2
	goto c
J:
	y = p + 3
	goto c
K:
	y = l2 + X
	goto c
h:
	bO = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[234])))
	av = *(*int32)(unsafe.Add(a, uint32(b)+88))
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aw == 0 {
		goto L
	}
	bQ = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, d, au)
	a = m.M
	e = bQ
M:
	aa = 1789
	if e != 0 {
		goto N
	}
	f = 0
	g = aa
a:
	bl = m.G1
	Fn5078(m, bl+44249, g, bl+1639)
	a = m.M
	t = f
	u = 0
u:
	if t == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto m
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		z = u
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		z = u
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		z = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	z = u
	goto g
v:
	ar = 3
	as = l2 & ar
	if as == ar {
		Z = l2
		goto O
	}
	W = b + 80 + l2<<2
	X = 0
P:
	bJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if bJ == 0 {
		goto K
	}
	Y = X + 1
	if as^Y != 3 {
		W = W + 4
		X = Y
		goto P
	}
	Z = l2 + Y
O:
	if uint32(l2) < 3 {
		goto h
	}
	o = b + 80 + Z<<2
	p = Z
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if bK == 0 {
		y = p
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bL != 0 {
		goto R
	}
	y = p + 1
	goto c
F:
	V = 0
	bH = m.G1
	bI = Fn5203(m, l3, ak, b+64, V, b+80, l2, A, bH+44283, V)
	a = m.M
	if bI < V {
		goto e
	}
	goto v
r:
	if l2 != 3 {
		goto H
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	goto h
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	R = 0
	bC = m.G1
	bD = Fn5203(m, l3, ak, b+64, R, b+80, l2, A, bC+44283, R)
	a = m.M
	if bD < R {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto v
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	goto s
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto t
R:
	bM = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bM == 0 {
		goto I
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bN == 0 {
		goto J
	}
	at = p + 4
	if at != 3 {
		o = o + 16
		p = at
		goto Q
	}
	goto h
L:
	bR = m.Env.PyObject_GetAttr(m, d, au)
	a = m.M
	e = bR
	goto M
N:
	bS = m.G12
	if e == bS {
		goto w
	}
	bT = m.G11
	if e == bT {
		goto w
	}
	bU = m.G5
	if e != bU {
		goto Y
	}
w:
	bV = m.G12
	az = base.B2i32(e == bV)
Z:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if az != 0 {
		goto aa
	}
	if 1073741823 < l {
		goto x
	}
	aA = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	bW = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[234])))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aC == 0 {
		goto ab
	}
	bY = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, h, aB)
	a = m.M
	i = bY
ac:
	aD = 0
	if i == aD {
		f = aD
		g = aa
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v + 1
	if v == 1073741823 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v == 0 {
		ab = i
		goto y
	}
	c = i
b:
	b0 = m.G5
	if c == b0 {
		goto d
	}
	b1 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[235])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aF == 0 {
		goto ad
	}
	b3 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	q = b3
ae:
	if q != 0 {
		goto af
	}
	f = c
	g = 1790
	goto a
z:
	f = c
	g = 1793
	goto a
n:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	f = af
	g = ag
	goto a
ag:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto z
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	bk = 1793
	if bj != 0 {
		f = c
		g = bk
		goto a
	}
	af = c
	ag = bk
	ah = d
	goto n
ah:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		f = ax
		g = aa
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	bh = 1789
	ae = 0
	if bg == ae {
		af = ae
		ag = bh
		ah = e
		goto n
	}
	f = ae
	g = bh
	goto a
Y:
	ax = 0
	ay = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ay < ax {
		goto ah
	}
	az = ay
	goto Z
y:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	c = ab
	goto b
aa:
	if 1073741823 < l {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
	if l == 1073741823 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		c = e
		goto b
	}
	ab = e
	goto y
ab:
	bZ = m.Env.PyObject_GetAttr(m, h, aB)
	a = m.M
	i = bZ
	goto ac
ai:
	if E <= 1073741823 {
		goto aj
	}
	f = c
	g = aS
	goto a
d:
	cc = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[236])))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aY == 0 {
		goto ak
	}
	ce = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, h, aX)
	a = m.M
	r = ce
al:
	if r != 0 {
		goto am
	}
	f = c
	g = 1792
	goto a
ad:
	b4 = m.Env.PyObject_GetAttr(m, d, aE)
	a = m.M
	q = b4
	goto ae
af:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	b5 = m.G5
	if q != b5 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
an:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = m.G22
	if b6 == b7 {
		goto ao
	}
	j = 0
	n = c
	C = b + 68
	D = -2147483646
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aN = 0
	k = Fn5063(m, n, C, D, aN)
	a = m.M
	if j == aN {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto p
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	aS = 1791
	if k != 0 {
		goto ap
	}
	f = c
	g = aS
	goto a
ao:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ + 1
aq:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aK + 1
ar:
	ac = 3
	ad = b + 64
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		j = x
		n = w
		C = ad
		D = ac
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		j = x
		n = w
		C = ad
		D = ac
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = x
	n = w
	C = ad
	D = ac
	goto o
ap:
	b8 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[235])))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if aU == 0 {
		goto as
	}
	ca = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, d, aT, k)
	a = m.M
	aV = ca
at:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if aV < 0 {
		goto ai
	}
	if 1073741823 < E {
		goto d
	}
	aW = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
as:
	cb = m.Env.PyObject_SetAttr(m, d, aT, k)
	a = m.M
	aV = cb
	goto at
ak:
	cf = m.Env.PyObject_GetAttr(m, h, aX)
	a = m.M
	r = cf
	goto al
am:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	cg = m.G5
	if r == cg {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a1 + 1
au:
	ch = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[236])))
	ci = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if a3 == 0 {
		goto av
	}
	cj = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, h, a2)
	a = m.M
	s = cj
aw:
	if s == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	F = m.Env.PyObject_VectorcallMethod(m, cm, b+64, int32(-2147483645), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	if F == 0 {
		goto z
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if bb <= 1073741823 {
		goto ax
	}
	t = c
	u = ba
	goto u
av:
	ck = m.Env.PyObject_GetAttr(m, h, a2)
	a = m.M
	s = ck
	goto aw
ax:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	t = c
	u = bc
	goto u
aj:
	bd = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	be = 1791
	if bd == 0 {
		af = c
		ag = be
		ah = k
		goto n
	}
	f = c
	g = be
	goto a
}
func Fn5829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bK, b, ak, bL, G, al, T, am, U, an, bM, bN, V, ao, W, ap int32
	var H, bO, bP, bQ, bR, bS, aq, X, Y, ar, bT, as, at, Z, r, s int32
	var bU, bV, bW, bX, au, x, aa, c, av, bY, bZ, aw, ax, I, b0, ay int32
	var az, aA, aB, f, ab, e, g, b1, b2, aC, b3, ac, aD, ad, aE, ae int32
	var aF, af, aG, aH, b4, b5, b6, aI, aJ, aK, b7, ag, b8, y, aL, aM int32
	var b9, ca, cb, aN, k, cc, cd, ah, ai, aO, aP, aQ, aR, z, aS, t int32
	var aT, i, aU, aV, aW, aX, aY, aZ, ce, a0, a1, J, cf, cg, ch, a2 int32
	var a3, a4, a5, d, l, a6, a7, a8, ci, aj, cj, ck, a9, ba, bb, cl int32
	var cm, bc, cn, co, cp, u, bd, cq, cr, K, be, bf, bg, bh, bi, bj int32
	var cs, ct, bk, L, bl, cu, bm, cv, cw, cx, bn, N, bo, bp, n, o int32
	var j, h, p, bq, br, bs, bt, bu, bv, A, B, C, bw, v, w, D int32
	var bx, by, bz, bA, q, O, bB, bC, P, bD, bE, E, Q, cy, cz, cA int32
	var R, bF, bG, S, bH, bI, bJ, F int32
	var cB int64
	_, _ = bQ, cA
	bK = m.G0
	b = bK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ak = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	cB = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cB
	if l3 == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto f
	}
	if G == 0 {
		goto r
	}
	al = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto s
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 44913
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 21106
	bO = m.G13
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, H+104387, b)
	a = m.M
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bH {
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bI
	if bI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	bJ = m.G1
	Fn5516(m, bJ+44873, 2617, bJ+2659)
	a = m.M
	F = 0
h:
	m.G0 = b + 80
	return F
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bF {
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
	if bG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 44913
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 21106
	cy = m.G13
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, Q+104387, b+32)
	a = m.M
	goto f
L:
	E = r + 2
	goto c
M:
	E = r + 3
	goto c
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aa = 0
	c = m.Env.PyList_New(m, aa)
	a = m.M
	if c == aa {
		goto N
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bY = m.G37
	if av == bY {
		goto O
	}
	bZ = m.G32
	if av != bZ {
		goto P
	}
O:
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		ax = 0
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aw + 1
	ax = 0
Q:
	aB = 0
	f = x
	ab = ax
R:
	e = 0
	g = aB
a:
	if ab != 0 {
		goto S
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b2 = m.G37
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b1 != b2 {
		goto T
	}
	if aC <= g {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(b3+g<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aD < 1073741824 {
		ae = ac
		aF = aD
		goto t
	}
	af = ac
u:
	d = af
	l = g + 1
U:
	if e == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	a8 = 2620
	ci = m.Env.PyObject_Size(m, d)
	a = m.M
	switch ci + 1 {
	case 0:
		n = c
		o = d
		j = f
		h = 0
		p = a8
		goto b
	default:
	case 2:
		goto V
	}
W:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = m.G37
	if cs != ct {
		goto X
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bk <= L {
		goto v
	}
	if L <= bk>>1 {
		goto v
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bl + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L + 1
	cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cu+L<<2))) = d
	e = d
	g = l
	goto a
w:
	aq = (2 - l2) & 3
	if aq == 0 {
		Z = l2
		goto Z
	}
	X = l2
	Y = b + 72 + l2<<2
	ar = aq
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bT == 0 {
		E = X
		goto c
	}
	as = X + 1
	at = ar + -1
	if at != 0 {
		X = as
		Y = Y + 4
		ar = at
		goto aa
	}
	Z = as
Z:
	if uint32(l2+1) < 3 {
		goto i
	}
	r = Z
	s = b + 72 + Z<<2
ab:
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if bU == 0 {
		E = r
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bV != 0 {
		goto ac
	}
	E = r + 1
	goto c
I:
	bR = m.G1
	bS = Fn5653(m, l3, al, b+56, b+72, l2, G, bR+44913)
	a = m.M
	if bS < 0 {
		goto f
	}
	goto w
r:
	if l2 != 2 {
		goto K
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto i
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	bM = m.G1
	bN = Fn5653(m, l3, al, b+56, b+72, l2, G, bM+44913)
	a = m.M
	if bN < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto w
J:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto s
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bW == 0 {
		goto L
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bX == 0 {
		goto M
	}
	au = r + 4
	if au != 2 {
		r = au
		s = s + 16
		goto ab
	}
	goto i
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		F = q
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		F = q
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bE
	if bE != 0 {
		F = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	F = q
	goto h
n:
	bx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bx {
		goto x
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = by
	if by != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if v == 0 {
		q = w
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		q = w
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bA
	if bA != 0 {
		q = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = w
	goto d
e:
	bw = m.G1
	Fn5516(m, bw+44873, C, bw+2659)
	a = m.M
	v = A
	w = 0
	D = B
	goto n
y:
	A = bu
	B = c
	C = bv
	goto e
b:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if h == 0 {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto o
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	A = o
	B = n
	C = p
	goto e
N:
	aA = m.G1
	Fn5516(m, aA+44873, 2618, aA+2659)
	a = m.M
	q = aa
	goto d
P:
	I = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if I == 0 {
		bu = 0
		bv = 2619
		goto y
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b0)+112))
	if ay != 0 {
		aB = -1
		f = I
		ab = ay
		goto R
	}
	az = 0
	n = c
	o = az
	j = I
	h = az
	p = 2619
	goto b
p:
	bu = e
	bv = 2624
	goto y
A:
	n = a2
	o = e
	j = a3
	h = a4
	p = a5
	goto b
j:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aK = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[240])))
	ag = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[241])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, b7, ag, b8)
	a = m.M
	if y == 0 {
		goto ah
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		k = y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
	k = y
C:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cd = m.G22
	if cc == cd {
		goto ai
	}
	z = k
	aS = -2147483647
	t = 0
	aT = b + 60
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	i = Fn5509(m, z, aT, aS)
	a = m.M
	if t == 0 {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	if i == 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	ce = m.Env.PyObject_Size(m, i)
	a = m.M
	switch ce + 1 {
	case 0:
		A = e
		B = i
		C = 2625
		goto e
	default:
	case 2:
		goto ak
	}
	J = m.Env.PyDict_New(m)
	a = m.M
	if J != 0 {
		goto al
	}
	A = e
	B = i
	C = 2627
	goto e
S:
	aG = m.T0[ab].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aG != 0 {
		d = aG
		l = g
		goto U
	}
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto j
	}
	b4 = m.G27
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = Fn5540(m, aH, b5)
	a = m.M
	if b6 != 0 {
		goto am
	}
	a2 = c
	a3 = f
	a4 = 0
	a5 = 2619
	goto A
t:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
	af = ae
	goto u
T:
	if aC <= g {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f+16+g<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aE {
		af = ad
		goto u
	}
	ae = ad
	aF = aE
	goto t
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
ah:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto an
	}
	b9 = m.G17
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aM, ca)
	a = m.M
	if cb == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aN = Fn5519(m, ag)
	a = m.M
	if aN == 0 {
		goto p
	}
	k = aN
	goto C
ai:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aO {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aO + 1
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aP + 1
ap:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto F
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	z = ah
	aS = 2
	t = ai
	aT = b + 56
	goto aj
ak:
	a0 = 0
	a1 = Fn5647(m, i, a0, a0)
	a = m.M
	if a1 != 0 {
		v = e
		w = a1
		D = i
		goto n
	}
	A = e
	B = i
	C = 2626
	goto e
al:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[242])))
	ch = m.Env.PyDict_SetItem(m, J, cg, i)
	a = m.M
	if !(ch <= -1) {
		v = e
		w = J
		D = i
		goto n
	}
	a2 = i
	a3 = J
	a4 = 0
	a5 = 2627
	goto A
V:
	aj = 0
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[242])))
	a9 = m.Env.PySequence_Contains(m, d, ck)
	a = m.M
	if a9 < aj {
		n = c
		o = d
		j = f
		h = aj
		p = a8
		goto b
	}
	if a9 != 1 {
		goto W
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
aq:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = m.G10
	cm = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[242])))
	if bb == cl {
		goto ar
	}
	cn = m.G38
	if bb != cn {
		goto as
	}
ar:
	co = Fn5674(m, d, bc)
	a = m.M
	u = co
at:
	bd = 2621
	if u != 0 {
		goto au
	}
	n = c
	o = d
	j = f
	h = c
	p = bd
	goto b
as:
	cp = m.Env.PyObject_GetItem(m, d, bc)
	a = m.M
	u = cp
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	K = m.Env.PyObject_VectorcallMethod(m, cr, b+56, int32(-2147483646), int32(0))
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	if K == 0 {
		n = c
		o = d
		j = f
		h = aj
		p = bd
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		e = d
		g = l
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		e = d
		g = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	e = d
	g = l
	goto a
X:
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	bn = 0
	N = m.Env.PyObject_VectorcallMethod(m, cx, b+56, int32(-2147483646), bn)
	a = m.M
	if N != 0 {
		goto av
	}
	n = c
	o = d
	j = f
	h = bn
	p = 2623
	goto b
v:
	bm = 0
	cv = m.Env.PyList_Append(m, c, d)
	a = m.M
	if bm <= cv {
		e = d
		g = l
		goto a
	}
	n = c
	o = d
	j = f
	h = bm
	p = 2623
	goto b
av:
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		e = d
		g = l
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bp
	if bp != 0 {
		e = d
		g = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	e = d
	g = l
	goto a
}
func Fn6578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, b, aj, bN, G, ak, R, al, S, am, bO, bP, T, an, U, ao int32
	var H, bQ, bR, bS, bT, bU, ap, V, W, aq, bV, ar, as, X, t, u int32
	var bW, bX, bY, bZ, at, b0, au, k, g, b1, av, b2, b3, i, aw, ax int32
	var I, ay, az, aA, aB, aC, b4, Y, b5, w, aD, aE, b6, b7, b8, aF int32
	var aG, aH, h, b9, aI, ca, aJ, cb, cc, c, aK, aL, aM, J, cd, ce int32
	var d, aN, aO, aP, aQ, aR, Z, cf, cg, l, aS, ch, ci, j, aT, aU int32
	var aV, aW, aX, aY, aa, aZ, a0, cj, ck, e, a1, a2, ab, a3, ac, cl int32
	var cm, n, a4, cn, co, x, a5, a6, a7, a8, a9, ba, cp, cq, ad, ae int32
	var bb, bc, bd, be, bf, v, bg, y, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, af, ag, K, z, ah, bq, br, ai, A, B, C, D, bs, bt, o int32
	var p, q, r, bu, bv, bw, bx, by, bz, bA, bB, f, bC, s, L, bD int32
	var bE, N, bF, bG, E, O, cr, cs, ct, P, bH, bI, Q, bJ, bK, bL int32
	var F int32
	var cu int64
	_, _ = bS, ct
	bM = m.G0
	b = bM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aj = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	cu = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cu
	if l3 == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto c
	}
	if G == 0 {
		goto o
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto p
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 83556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 21106
	bQ = m.G13
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, H+104387, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bJ {
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bK
	if bK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	bL = m.G1
	Fn6406(m, bL+83203, 1888, bL+1553)
	a = m.M
	F = 0
e:
	m.G0 = b + 80
	return F
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		goto d
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 83556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 21106
	cr = m.G13
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, O+104387, b+32)
	a = m.M
	goto c
N:
	E = t + 2
	goto b
O:
	E = t + 3
	goto b
f:
	b0 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[247])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if av == 0 {
		goto P
	}
	b2 = m.T0[av].(func(*base.Module, int32, int32) int32)(m, g, au)
	a = m.M
	i = b2
Q:
	aw = 1889
	if i == 0 {
		f = aw
		goto a
	}
	ax = m.Env.PyObject_IsInstance(m, k, i)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if ax == -1 {
		goto R
	}
	if 1073741823 < I {
		goto q
	}
	ay = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if ax != 0 {
		goto S
	}
	az = m.G11
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		s = az
		goto h
	}
	aB = m.G11
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	s = aB
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		F = s
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bF {
		F = s
		goto e
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bG
	if bG != 0 {
		F = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	F = s
	goto e
r:
	ap = (2 - l2) & 3
	if ap == 0 {
		X = l2
		goto T
	}
	V = l2
	W = b + 56 + l2<<2
	aq = ap
U:
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	if bV == 0 {
		E = V
		goto b
	}
	ar = V + 1
	as = aq + -1
	if as != 0 {
		V = ar
		W = W + 4
		aq = as
		goto U
	}
	X = ar
T:
	if uint32(l2+1) < 3 {
		goto f
	}
	t = X
	u = b + 56 + X<<2
V:
	bW = *(*int32)(unsafe.Add(a, uint32(u)))
	if bW == 0 {
		E = t
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if bX != 0 {
		goto W
	}
	E = t + 1
	goto b
K:
	bT = m.G1
	bU = Fn6510(m, l3, ak, b+64, b+56, l2, G, bT+83556)
	a = m.M
	if bU < 0 {
		goto c
	}
	goto r
o:
	if l2 != 2 {
		goto M
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto f
p:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	bO = m.G1
	bP = Fn6510(m, l3, ak, b+64, b+56, l2, G, bO+83556)
	a = m.M
	if bP < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
L:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto p
W:
	bY = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if bY == 0 {
		goto N
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if bZ == 0 {
		goto O
	}
	at = t + 4
	if at != 2 {
		t = at
		u = u + 16
		goto V
	}
	goto f
P:
	b3 = m.Env.PyObject_GetAttr(m, g, au)
	a = m.M
	i = b3
	goto Q
a:
	bC = m.G1
	Fn6406(m, bC+83203, f, bC+1553)
	a = m.M
	s = 0
	goto h
s:
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	f = bB
	goto a
j:
	b9 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[248])))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aJ == 0 {
		goto ab
	}
	cb = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, h, aI)
	a = m.M
	c = cb
ac:
	if c != 0 {
		goto ad
	}
	af = h
	ag = 1893
t:
	K = af
	z = 0
	ah = ag
ae:
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		goto u
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	ai = 0
	if c == ai {
		o = z
		p = z
		q = ai
		r = ah
		goto k
	}
	A = z
	B = z
	C = ai
	D = ah
v:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		o = A
		p = B
		q = C
		r = D
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		o = A
		p = B
		q = C
		r = D
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = A
	p = B
	q = C
	r = D
k:
	if o == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if q == 0 {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto m
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	if p == 0 {
		f = r
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		f = r
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		f = r
		goto a
	}
	bA = p
	bB = r
	goto s
R:
	if 1073741823 < I {
		f = aw
		goto a
	}
	aG = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	aH = 1889
	if aG != 0 {
		f = aH
		goto a
	}
	bA = i
	bB = aH
	goto s
S:
	aC = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[249])))
	Y = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[250])))
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, b4, Y, b5)
	a = m.M
	if w == 0 {
		goto af
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		h = w
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aD + 1
	h = w
	goto j
af:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto w
	}
	b6 = m.G17
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aE, b7)
	a = m.M
	if b8 != 0 {
		goto ag
	}
	f = 1893
	goto a
w:
	aF = Fn6409(m, Y)
	a = m.M
	if aF != 0 {
		h = aF
		goto j
	}
	f = 1893
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
ab:
	cc = m.Env.PyObject_GetAttr(m, h, aI)
	a = m.M
	c = cc
	goto ac
ad:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aM + 1
ah:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = m.Env.PyObject_VectorcallMethod(m, ce, b+64, int32(-2147483647), J)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aP = 1894
	if d == 0 {
		aQ = 0
		A = aQ
		B = J
		C = aQ
		D = aP
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aR + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Z = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	l = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[254])))
	if l == 0 {
		aa = d
		goto aj
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aS + 1
ak:
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[255])))
	j = m.Env.PyObject_VectorcallMethod(m, ci, b+64, int32(-2147483646), l)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if j != 0 {
		goto al
	}
	aa = 0
aj:
	A = aa
	B = J
	C = aa
	D = aP
	goto v
al:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ + 1
am:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	e = m.Env.PyObject_VectorcallMethod(m, ck, b+64, int32(-2147483647), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	ab = 1895
	if e == 0 {
		af = j
		ag = ab
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a3 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ac = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cm
	n = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[254])))
	if n == 0 {
		K = j
		z = e
		ah = ab
		goto ae
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a4 + 1
ao:
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[255])))
	x = m.Env.PyObject_VectorcallMethod(m, co, b+64, int32(-2147483646), n)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if x == 0 {
		af = j
		ag = ab
		goto t
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = m.G22
	if cp == cq {
		goto ap
	}
	bf = b + 68
	v = 0
	bg = -2147483646
	y = c
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	bh = Fn6392(m, y, bf, bg)
	a = m.M
	if v == 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	if bj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	if bh != 0 {
		s = bh
		goto h
	}
	f = 1893
	goto a
ap:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bb {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bb + 1
ar:
	bc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bc {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bc + 1
as:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bf = b + 64
	v = ae
	bg = 3
	y = ad
	goto aq
}
func Fn7724(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bL, d, W, F, X, bM, Y, Z, u, bN, bO, aa, ab, ac, ad, ae int32
	var b, H, af, ag, bP, I, bQ, v, ah, ai, bR, bS, bT, aj, f, bU int32
	var bV, bW, bX, J, K, ak, al, am, an, q, w, ao, ap, bY, bZ, aq int32
	var ar, as, at, au, av, aw, b0, L, b1, x, ax, ay, b2, b3, b4, az int32
	var aA, b5, b6, b7, aB, aC, aD, h, b8, b9, N, O, aE, aF, aG, aH int32
	var r, y, aI, aJ, aK, g, aL, aM, aN, aO, aP, e, aQ, ca, cb, cc int32
	var aR, cd, ce, cf, aS, cg, ch, ci, z, cj, ck, cl, cm, s, A, cn int32
	var co, P, Q, aT, aU, aV, aW, B, t, aX, aY, aZ, c, a0, a1, a2 int32
	var a3, a4, a5, cp, a6, a7, cq, a8, cr, cs, a9, ba, ct, bb, R, cu int32
	var bc, cv, cw, k, cx, bd, cy, be, cz, cA, bf, bg, bh, cB, bi, S int32
	var cC, bj, cD, cE, l, cF, bk, cG, bl, cH, cI, bm, bn, bo, cJ, bp int32
	var T, cK, bq, cL, cM, n, cN, br, cO, bs, cP, cQ, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, C, D, bD, bE, o, bF, cR, U, G, bG int32
	var i, j, bH, V, p, E, bI, bJ int32
	var bK int64
	_, _ = bN, b7
	bL = m.G0
	d = bL - 16
	m.G0 = d
	W = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[256])))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[257])))
	if X < 1 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bM != 16 {
		goto l
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[257]))) = Z
	u = *(*int32)(unsafe.Add(a, uint32(Y+863700+Z<<2)+1108))
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(u))) = bK
	bN = m.Env.PyObject_Init(m, u, F)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	b = u
D:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
E:
	ag = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[258])))
	I = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[259])))
	bQ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bP, I, bQ)
	a = m.M
	if v == 0 {
		goto F
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		f = v
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ah + 1
	f = v
m:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if bV == 0 {
		goto G
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bX = m.G22
	if bW == bX {
		goto H
	}
	q = 0
	w = f
	ao = d + 8
	ap = -2147483646
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	bY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bZ
	aq = 0
	ar = Fn7646(m, w, ao, ap, aq)
	a = m.M
	if q == aq {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if ar != 0 {
		goto J
	}
	i = 36
	j = b
a:
	bH = m.G1
	Fn7649(m, bH+47999, i, bH+1729)
	a = m.M
	V = j
o:
	p = V
	E = 0
d:
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	m.G0 = d + 16
	return E
l:
	bO = *(*int32)(unsafe.Add(a, uint32(F)+152))
	aa = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, F, 0)
	a = m.M
	if aa != 0 {
		b = aa
		goto D
	}
	ab = 35
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		i = ab
		j = ac
		goto a
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	i = ab
	j = ae
	goto a
F:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto q
	}
	bR = m.G17
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, ai, bS)
	a = m.M
	if bT != 0 {
		goto K
	}
	i = 36
	j = b
	goto a
q:
	aj = Fn7652(m, I)
	a = m.M
	if aj != 0 {
		f = aj
		goto m
	}
	i = 36
	j = b
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
f:
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b9 = m.G22
	if b8 == b9 {
		goto L
	}
	r = 0
	y = h
	aI = d + 8
	aJ = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	aK = 0
	g = Fn7646(m, y, aI, aJ, aK)
	a = m.M
	if r == aK {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto r
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	aP = 38
	if g == 0 {
		i = aP
		j = b
		goto a
	}
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto c
	}
	aQ = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[261])))
	cb = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[262])))
	cc = m.Env.PyDict_SetItem(m, e, ca, cb)
	a = m.M
	if cc < 0 {
		goto c
	}
	aR = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[263])))
	ce = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[262])))
	cf = m.Env.PyDict_SetItem(m, e, cd, ce)
	a = m.M
	if cf < 0 {
		goto c
	}
	aS = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[264])))
	ch = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[262])))
	ci = m.Env.PyDict_SetItem(m, e, cg, ch)
	a = m.M
	if ci < 0 {
		goto c
	}
	z = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[265])))
	ck = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[266])))
	cl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[258])))
	cm = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[267])))
	s = Fn7645(m, z+756176, cj, b, ck, cl, cm)
	a = m.M
	if s == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = e
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	if A == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	cn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	co = m.G22
	if cn == co {
		goto N
	}
	B = g
	t = 0
	aX = d + 8
	aY = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	aZ = 0
	c = Fn7646(m, B, aX, aY, aZ)
	a = m.M
	if t == aZ {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto s
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto t
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if c == 0 {
		i = aP
		j = b
		goto a
	}
	cp = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[268])))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cq)+76))
	if a8 == 0 {
		goto P
	}
	cr = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, a6, a7)
	a = m.M
	a9 = cr
Q:
	ba = 0
	if ba <= a9 {
		goto R
	}
	o = 42
b:
	bF = m.G1
	Fn7649(m, bF+47999, o, bF+1729)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	U = cR
	G = ba
S:
	if 1073741823 < U {
		p = b
		E = G
		goto d
	}
	bG = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	if bG != 0 {
		p = b
		E = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = b
	E = G
	goto d
G:
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA + 44866
	b5 = m.G14
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, aA+50000, d)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aD = m.G1
	Fn7649(m, aD+47999, 36, aD+1729)
	a = m.M
	V = b
	goto o
H:
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
T:
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al + 1
U:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	q = K
	w = J
	ao = d + 4
	ap = 3
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	aw = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[258])))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[260])))
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b0, L, b1)
	a = m.M
	if x == 0 {
		goto V
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		h = x
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
	h = x
	goto f
V:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto w
	}
	b2 = m.G17
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, ay, b3)
	a = m.M
	if b4 != 0 {
		goto W
	}
	i = 38
	j = b
	goto a
w:
	az = Fn7652(m, L)
	a = m.M
	if az != 0 {
		h = az
		goto f
	}
	i = 38
	j = b
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
L:
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aE + 1
X:
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aF {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aF + 1
Y:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	r = O
	y = N
	aI = d + 4
	aJ = 2
	goto M
j:
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bD {
		o = D
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		o = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = D
	goto b
c:
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto y
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if e == 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bA {
		goto k
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bB
	if bB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	bC = m.G1
	Fn7649(m, bC+47999, 38, bC+1729)
	a = m.M
	V = b
	goto o
N:
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aT {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aT + 1
Z:
	aU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aU {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aU + 1
aa:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	B = P
	t = Q
	aX = d + 4
	aY = 2
	goto O
P:
	cs = m.Env.PyObject_SetAttr(m, c, a6, a7)
	a = m.M
	a9 = cs
	goto Q
R:
	ct = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[269])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if bc == 0 {
		goto ab
	}
	cv = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, R, bb)
	a = m.M
	k = cv
ac:
	if k != 0 {
		goto ad
	}
	o = 43
	goto b
ab:
	cw = m.Env.PyObject_GetAttr(m, R, bb)
	a = m.M
	k = cw
	goto ac
ad:
	cx = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[270])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cy)+76))
	if be == 0 {
		goto ae
	}
	cz = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, k)
	a = m.M
	bf = cz
af:
	if 0 <= bf {
		goto ag
	}
	C = k
	D = 43
	goto j
ae:
	cA = m.Env.PyObject_SetAttr(m, c, bd, k)
	a = m.M
	bf = cA
	goto af
ag:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	cB = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[271])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if bj == 0 {
		goto ah
	}
	cD = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, S, bi)
	a = m.M
	l = cD
ai:
	if l != 0 {
		goto aj
	}
	o = 44
	goto b
ah:
	cE = m.Env.PyObject_GetAttr(m, S, bi)
	a = m.M
	l = cE
	goto ai
aj:
	cF = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[271])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cG)+76))
	if bl == 0 {
		goto ak
	}
	cH = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, c, bk, l)
	a = m.M
	bm = cH
al:
	if 0 <= bm {
		goto am
	}
	C = l
	D = 44
	goto j
ak:
	cI = m.Env.PyObject_SetAttr(m, c, bk, l)
	a = m.M
	bm = cI
	goto al
am:
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bn {
		goto B
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bo
	if bo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	cJ = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[272])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bq == 0 {
		goto an
	}
	cL = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, T, bp)
	a = m.M
	n = cL
ao:
	if n != 0 {
		goto ap
	}
	o = 45
	goto b
an:
	cM = m.Env.PyObject_GetAttr(m, T, bp)
	a = m.M
	n = cM
	goto ao
ap:
	cN = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[272])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(cO)+76))
	if bs == 0 {
		goto aq
	}
	cP = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, c, br, n)
	a = m.M
	bt = cP
ar:
	if 0 <= bt {
		goto as
	}
	C = n
	D = 45
	goto j
aq:
	cQ = m.Env.PyObject_SetAttr(m, c, br, n)
	a = m.M
	bt = cQ
	goto ar
as:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bu {
		goto C
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(bw <= 1073741823) {
		p = b
		E = c
		goto d
	}
	bx = bw + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	U = bx
	G = c
	goto S
}
func Fn7774(m *base.Module) int32 {
	a := m.M
	var ak, b, D, c, u, al, am, an, ao, ap, E, v, aq, ar, as, at int32
	var au, F, w, av, aw, ax, ay, az, G, k, aA, aB, aC, aD, aE, aF int32
	var aG, aH, H, f, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, I, i, aV, aW, aX, aY, aZ, J, a0, a1, a2, a3, K, l, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, L, q, bc, bd, be, bf, bg, bh, bi int32
	var N, r, bj, bk, bl, bm, bn, bo, O, s, bp, bq, br, bs, bt, bu int32
	var P, x, bv, bw, bx, by, bz, Q, n, bA, bB, bC, bD, bE, bF, bG int32
	var R, d, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, S, j, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var T, o, b9, ca, cb, U, cc, cd, ce, cf, V, e, cg, ch, ci, cj int32
	var ck, W, cl, cm, cn, co, cp, X, cq, cr, cs, ct, Y, y, cu, cv int32
	var cw, cx, cy, Z, t, cz, cA, cB, cC, cD, cE, aa, g, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, ab, z, cS, cT, cU, cV int32
	var cW, ac, h, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, ad int32
	var p, c9, da, db, dc, dd, de, df, dg, ae, af, ag, B, ah, C, ai int32
	var aj, A int32
	var dh, di, dj, dk int64
	ak = m.G0
	b = ak - 160
	m.G0 = b
	D = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		A = D
		goto b
	}
	u = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	an = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[275])))
	ao = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[276])))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[277])))
	E = Fn7796(m, b+92, b+96, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[278]))) = E
	if E == 0 {
		goto a
	}
	v = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[275])))
	at = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[276])))
	au = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[281])))
	F = Fn7796(m, b+88, b+96, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[282]))) = F
	if F == 0 {
		goto a
	}
	w = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[275])))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[276])))
	az = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[285])))
	G = Fn7796(m, b+84, b+96, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[286]))) = G
	if G == 0 {
		goto a
	}
	k = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	dh = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dh
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[275])))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[293])))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[294])))
	H = Fn7796(m, b+80, b+96, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[295]))) = H
	if H == 0 {
		goto a
	}
	f = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	di = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = di
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[275])))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[304])))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[305])))
	I = Fn7796(m, b+76, b+96, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[306]))) = I
	if I == 0 {
		goto a
	}
	i = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	J = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[275])))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[313])))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[314])))
	K = Fn7796(m, b+72, b+96, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[315]))) = K
	if K == 0 {
		goto a
	}
	l = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[275])))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[317])))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[318])))
	L = Fn7796(m, b+68, b+96, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[319]))) = L
	if L == 0 {
		goto a
	}
	q = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[275])))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[323])))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[324])))
	N = Fn7796(m, b+64, b+96, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[325]))) = N
	if N == 0 {
		goto a
	}
	r = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[275])))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[293])))
	bo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[327])))
	O = Fn7796(m, b+60, b+96, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[328]))) = O
	if O == 0 {
		goto a
	}
	s = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[275])))
	bt = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[331])))
	bu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[332])))
	P = Fn7796(m, b+56, b+96, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[333]))) = P
	if P == 0 {
		goto a
	}
	x = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[275])))
	by = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[335])))
	bz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[336])))
	Q = Fn7796(m, b+52, b+96, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[337]))) = Q
	if Q == 0 {
		goto a
	}
	n = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	dj = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = dj
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[275])))
	bF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[293])))
	bG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[342])))
	R = Fn7796(m, b+48, b+96, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[343]))) = R
	if R == 0 {
		goto a
	}
	d = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[275])))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[331])))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[356])))
	S = Fn7796(m, b+44, b+96, bW, bX, bY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[357]))) = S
	if S == 0 {
		goto a
	}
	j = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[275])))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[362])))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[363])))
	T = Fn7796(m, b+40, b+96, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[364]))) = T
	if T == 0 {
		goto a
	}
	o = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cb
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	cc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[275])))
	ce = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[366])))
	cf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[367])))
	V = Fn7796(m, b+36, b+96, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[368]))) = V
	if V == 0 {
		goto a
	}
	e = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ck
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = W
	dk = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dk
	co = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cp
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	cq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[275])))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[377])))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[378])))
	Y = Fn7796(m, b+32, b+96, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[379]))) = Y
	if Y == 0 {
		goto a
	}
	y = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[275])))
	cx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[335])))
	cy = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[381])))
	Z = Fn7796(m, b+28, b+96, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[382]))) = Z
	if Z == 0 {
		goto a
	}
	t = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[275])))
	cD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[293])))
	cE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[385])))
	aa = Fn7796(m, b+24, b+96, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[386]))) = aa
	if aa == 0 {
		goto a
	}
	g = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[275])))
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[331])))
	cR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[392])))
	ab = Fn7796(m, b+20, b+96, cP, cQ, cR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[393]))) = ab
	if ab == 0 {
		goto a
	}
	z = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[275])))
	cV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[335])))
	cW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[395])))
	ac = Fn7796(m, b+16, b+96, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[396]))) = ac
	if ac == 0 {
		goto a
	}
	h = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[275])))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[401])))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[402])))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c8
	ad = Fn7796(m, b+12, b+96, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[404]))) = ad
	if ad == 0 {
		goto a
	}
	p = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = da
	db = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[275])))
	df = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[408])))
	dg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[409])))
	ae = Fn7796(m, b+8, b+96, de, df, dg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[410]))) = ae
	if ae == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		A = 0
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	B = 0
	if ag == B {
		aj = B
		goto c
	}
	A = B
b:
	m.G0 = b + 160
	return A
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = aj
	goto b
a:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		A = D
		goto b
	}
	C = -1
	ai = ah + C
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		A = C
		goto b
	}
	aj = C
	goto c
}
func Fn8847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, b9, b, ay, az, Z, aa, aA, ab, aB, ac, aC, ad, ca, cb, aD int32
	var cc, aE, cd, aF, ae, aG, G, aH, af, ce, H, cf, cg, ch, I, aI int32
	var aJ, J, aK, aL, K, aM, ag, ah, ai, aN, ci, aO, cj, aP, aj, L int32
	var aQ, h, i, ck, aR, p, cl, aS, cm, v, cn, aT, aU, aV, co, cp int32
	var cq, N, aW, aX, O, aY, aZ, a0, cr, c, ak, a1, a2, q, a3, a4 int32
	var cs, ct, n, a5, a6, a7, a8, a9, ba, al, cu, bb, bc, bd, cv, am int32
	var cw, A, be, bf, cx, cy, cz, cA, cB, bg, bh, bi, an, bj, bk, k int32
	var cC, cD, ao, ap, bl, bm, bn, bo, bp, o, r, bq, cE, s, br, d int32
	var bs, bt, bu, bv, bw, bx, cF, cG, by, cH, bz, cI, cJ, l, cK, j int32
	var bA, bB, cL, bC, bD, bE, bF, bG, cM, cN, bH, cO, bI, bJ, bK, bL int32
	var bM, aq, ar, as, at, bN, au, av, bO, aw, ax, bP, bQ, bR, bS, bT int32
	var bU, bV, w, x, y, z, P, Q, R, S, bW, bX, e, f, g, bY int32
	var T, U, V, B, C, D, bZ, b0, t, u, b1, b2, W, b3, b4, X int32
	var b5, b6, Y, b7, b8, E int32
	var cP, cQ int64
	_, _, _ = ch, cn, cq
	F = 0
	b9 = m.G0
	b = b9 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ay = m.G1
	cP = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[411])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[412])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	az = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == F {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto f
	}
	if Z == 0 {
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
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 70777
	cn = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto N
	}
	aT = v + 4536
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	if l2 < 1 {
		goto P
	}
	aU = 3
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	if l2 < 1 {
		goto R
	}
	aV = v + 21106
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	co = m.G13
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, v+104387, b)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	a0 = m.G1
	Fn8637(m, a0+70700, 682, a0+2181)
	a = m.M
	E = 0
d:
	m.G0 = b + 96
	return E
s:
	ak = 684
	if c != 0 {
		goto T
	}
	a1 = 0
	e = a1
	f = a1
	g = ak
a:
	bY = m.G1
	Fn8637(m, bY+70700, g, bY+2181)
	a = m.M
	T = e
	U = f
	V = 0
t:
	if U == 0 {
		t = T
		u = V
		goto i
	}
	B = T
	C = U
	D = V
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bZ {
		t = B
		u = D
		goto i
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b0
	if b0 != 0 {
		t = B
		u = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = B
	u = D
i:
	if t == 0 {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b1 {
		goto j
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b2
	if b2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if W == 0 {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b3 {
		goto k
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b4
	if b4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X == 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b5 {
		goto l
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b6
	if b6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		E = u
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b7 {
		E = u
		goto d
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b8
	if b8 != 0 {
		E = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	E = u
	goto d
U:
	cr = m.Env.PyObject_GetAttr(m, p, aR)
	a = m.M
	c = cr
	goto s
e:
	ck = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[413])))
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cl = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aS == 0 {
		goto U
	}
	cm = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, p, aR)
	a = m.M
	c = cm
	goto s
o:
	switch l2 + -1 {
	case 0:
		ag = 0
		ah = F
		goto v
	case 1:
		aL = F
		goto w
	case 2:
		goto V
	default:
		goto M
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
p:
	ad = 0
	ca = m.G1
	cb = Fn8768(m, l3, l1+l2<<2, b+80, ad, b+64, l2, Z, ca+70777, ad)
	a = m.M
	if cb < ad {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aD != 0 {
		ae = aD
		goto W
	}
	cc = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aE {
		goto X
	}
	cd = m.G12
	*(*int32)(unsafe.Add(a, uint32(cd))) = aE + 1
X:
	aF = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	ae = aF
W:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aG != 0 {
		af = aG
		goto Y
	}
	G = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aH {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aH + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	af = G
Y:
	if l2 != 0 {
		h = ae
		i = af
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ce != 0 {
		h = ae
		i = af
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 70777
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 104795
	cf = m.G13
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, H+104387, b+32)
	a = m.M
	goto f
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	goto p
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	goto q
L:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	goto r
v:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aN {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aN + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	if ag != 0 {
		aj = ag
		goto ae
	}
	ci = m.G12
	aO = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aO {
		goto af
	}
	cj = m.G12
	*(*int32)(unsafe.Add(a, uint32(cj))) = aO + 1
af:
	aP = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	aj = aP
ae:
	if ah != 0 {
		h = aj
		i = ah
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aQ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	h = aj
	i = L
	goto e
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aM + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	ag = K
	ah = aL
	goto v
V:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aK + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	aL = J
	goto w
N:
	aT = v + 5039
	goto O
P:
	aU = 1
	goto Q
R:
	aV = v + 104795
	goto S
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
aj:
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if q == 0 {
		goto ak
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a3 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = h
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a4 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	n = m.Env.PyObject_VectorcallMethod(m, ct, b+80, int32(-2147483646), int32(0))
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto y
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto z
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	al = 0
	if n != 0 {
		goto an
	}
	e = al
	f = 0
	g = ak
	goto a
A:
	bW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bW {
		e = P
		f = Q
		g = S
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bX
	if bX != 0 {
		e = P
		f = Q
		g = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	e = P
	f = Q
	g = S
	goto a
b:
	if y == 0 {
		e = w
		f = x
		g = z
		goto a
	}
	P = w
	Q = x
	R = y
	S = z
	goto A
B:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	w = bR
	x = bT
	y = bU
	z = bV
	goto b
C:
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bP
	bQ = 0
	if bP != 0 {
		w = bQ
		x = av
		y = aw
		z = ax
		goto b
	}
	bR = bQ
	bS = au
	bT = av
	bU = aw
	bV = ax
	goto B
D:
	bN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bN <= 1073741823 {
		au = aq
		av = ar
		bO = bN
		aw = as
		ax = at
		goto C
	}
	w = 0
	x = ar
	y = as
	z = at
	goto b
m:
	cC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cD = m.G22
	if cC == cD {
		goto ao
	}
	bp = b + 80 | 4
	o = 0
	r = k
	bq = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	cE = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[415])))
	if s == 0 {
		goto aq
	}
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < br {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = br + 1
ar:
	d = m.Env.PyObject_Vectorcall(m, r, bp, bq, s)
	a = m.M
	if o == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bw {
		goto F
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bx
	if bx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	cF = m.G5
	if d != 0 {
		goto as
	}
	e = 0
	f = cF
	g = 687
	goto a
ak:
	bh = 0
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		e = bh
		f = bh
		g = ak
		goto a
	}
	an = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an == 0 {
		goto at
	}
	bj = 0
	au = c
	av = bj
	bO = an
	aw = bj
	ax = 684
	goto C
an:
	cu = m.G5
	if n == cu {
		goto au
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if bc <= 1073741823 {
		goto av
	}
	T = bb
	U = n
	V = n
	goto t
au:
	bd = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[416])))
	am = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[417])))
	cw = *(*int32)(unsafe.Add(a, uint32(am)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cv, am, cw)
	a = m.M
	if A == 0 {
		goto aw
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		k = A
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = be + 1
	k = A
	goto m
av:
	*(*int32)(unsafe.Add(a, uint32(n))) = bc + 1
	T = bb
	U = n
	V = n
	goto t
aw:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto G
	}
	cx = m.G17
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.G5
	cA = m.Env.PyErr_GivenExceptionMatches(m, bf, cy)
	a = m.M
	if cA != 0 {
		goto ax
	}
	e = al
	f = cz
	g = 687
	goto a
G:
	cB = m.G5
	bg = Fn8640(m, am)
	a = m.M
	if bg != 0 {
		k = bg
		goto m
	}
	e = al
	f = cB
	g = 687
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
at:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bk = 0
	aq = c
	ar = bk
	as = bk
	at = 684
	goto D
ao:
	ao = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bl {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bl + 1
ay:
	bm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bm {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bm + 1
az:
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto H
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bp = b + 80
	o = ap
	r = ao
	bq = 2
	goto ap
aq:
	bL = m.G5
	bM = 687
	if o != 0 {
		aq = o
		ar = bL
		as = r
		at = bM
		goto D
	}
	P = 0
	Q = bL
	R = r
	S = bM
	goto A
as:
	cG = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[413])))
	cH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if bz == 0 {
		goto aA
	}
	cI = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, p, by)
	a = m.M
	l = cI
aB:
	cK = m.G5
	if l != 0 {
		goto aC
	}
	e = d
	f = cK
	g = 688
	goto a
aA:
	cJ = m.Env.PyObject_GetAttr(m, p, by)
	a = m.M
	l = cJ
	goto aB
aC:
	j = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if j == 0 {
		goto I
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bA + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = h
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bB + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = i
	cL = m.Env.PyObject_SetItem(m, l, j, d)
	a = m.M
	if cL < 0 {
		goto I
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto K
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	cM = m.G5
	if bG <= 1073741823 {
		goto aF
	}
	B = d
	C = cM
	D = d
	goto u
I:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	cO = m.G5
	if bH <= 1073741823 {
		goto aG
	}
	w = d
	x = cO
	y = j
	z = 688
	goto b
aF:
	*(*int32)(unsafe.Add(a, uint32(d))) = bG + 1
	cN = m.G5
	B = d
	C = cN
	D = d
	goto u
aG:
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	bJ = 688
	bK = m.G5
	if bI != 0 {
		w = d
		x = bK
		y = j
		z = bJ
		goto b
	}
	bR = d
	bS = l
	bT = bK
	bU = j
	bV = bJ
	goto B
}
