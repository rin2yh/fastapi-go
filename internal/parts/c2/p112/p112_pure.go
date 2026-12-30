//go:build !arm64 && !amd64

package p112

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p111"
	"unsafe"
)

func Fn698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, c, aE, g, k, q, L, aF, aG, r, N, s, t, u, O int32
	var P, v, w, Q, aH, R, S, aI, aJ, x, T, y, U, aK, V, aL int32
	var aM, aN, aO, W, aP, aQ, aR, aS, X, aT, aU, aV, aW, Y, aX, aY int32
	var aZ, a0, Z, a1, a2, a3, a4, aa, a5, a6, a7, a8, ab, a9, ba, bb int32
	var bc, ac, bd, be, bf, bg, ad, bh, bi, bj, bk, ae, bl, bm, af, ag int32
	var z, A, bn, ah, ai, B, d, e, bo, bp, bq, br, aj, C, ak, bs int32
	var f, bt, al, am, bu, an, bv, bw, ao, D, bx, by, ap, l, bz, bA int32
	var bB, bC, bD, E, bE, bF, aq, bG, bH, F, bI, bJ, ar, bK, bL, G int32
	var bM, bN, as, bO, bP, H, bQ, bR, at, bS, bT, I, bU, bV, bW, bX int32
	var au, bY, J, n, av, aw, bZ, ax, h, o, b0, b1, b2, i, K, p int32
	var ay, az, aA, aB, aC int32
	var j, b3, b4, b5, b6, b7 int64
	_, _ = bB, b2
	aD = m.G0
	b = aD - 160
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	c = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	b3 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == 0 {
		goto f
	}
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < g {
		i = g
		goto b
	}
	if k == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 10321
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 122704
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, l+122245, b)
	a = m.M
	i = 0
b:
	K = i
m:
	p = *(*int32)(unsafe.Add(a, uint32(b+112+K)))
	if p == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	aA = K + 4
	if aA != 40 {
		K = aA
		goto m
	}
	aB = m.G1
	Fn646(m, aB+10285, 159, aB+3939)
	a = m.M
	aC = 0
n:
	m.G0 = b + 160
	return aC
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 10321
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122704
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, o+122245, b+32)
	a = m.M
	i = g
	goto b
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
c:
	bX = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < au {
		goto q
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = au + 1
q:
	J = 0
r:
	n = *(*int32)(unsafe.Add(a, uint32(b+112+J)))
	if n == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	bZ = m.G5
	ax = J + 4
	if ax != 40 {
		J = ax
		goto r
	}
	aC = bZ
	goto n
h:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	if 1073741823 < E {
		goto s
	}
	bF = m.G5
	aq = E + 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq
	F = aq
t:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bI
	if 1073741823 < F {
		goto u
	}
	bJ = m.G5
	ar = F + 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ar
	G = ar
v:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bM
	if 1073741823 < G {
		goto w
	}
	bN = m.G5
	as = G + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = as
	H = as
x:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bQ
	if 1073741823 < H {
		goto y
	}
	bR = m.G5
	at = H + 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = at
	I = at
z:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bU
	if 1073741823 < I {
		goto A
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = I + 1
A:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bW
	goto c
i:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	E = bD
	goto h
f:
	if l2 != 1 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ak {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ak + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	bs = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	if f < 1073741824 {
		goto C
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
D:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	D = bu
E:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx
	if 1073741823 < D {
		goto i
	}
	by = m.G5
	ap = D + 1
	*(*int32)(unsafe.Add(a, uint32(by))) = ap
	E = ap
	goto h
g:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if aG&4 == 0 {
		goto F
	}
	r = l2 << 2
	N = l1 + r
	s = b + 64 + r
	t = 0
G:
	u = t << 2
	O = *(*int32)(unsafe.Add(a, uint32(l3+16+u)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if P == 0 {
		goto H
	}
	v = b + 112 + r
	w = s + 4
	Q = P
I:
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aH == O {
		goto J
	}
	R = 4
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if S != 0 {
		v = v + R
		w = w + R
		Q = S
		goto I
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aI = m.G1
	aJ = Fn693(m, O, b+64, s, b+156, aI+10321)
	a = m.M
	switch aJ + 1 {
	case 0:
		i = g
		goto b
	default:
	case 2:
		goto K
	}
j:
	V = t + 1
	if V != k {
		t = V
		goto G
	}
L:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aN != 0 {
		goto M
	}
	aO = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < W {
		goto N
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = W + 1
N:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
M:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aR != 0 {
		goto O
	}
	aS = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < X {
		goto P
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = X + 1
P:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
O:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aV != 0 {
		goto Q
	}
	aW = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Y {
		goto R
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = Y + 1
R:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aZ != 0 {
		goto S
	}
	a0 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Z {
		goto T
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z + 1
T:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a2
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a3 != 0 {
		goto U
	}
	a4 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < aa {
		goto V
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = aa + 1
V:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a7 != 0 {
		goto W
	}
	a8 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ab {
		goto X
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab + 1
X:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
W:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bb != 0 {
		goto Y
	}
	bc = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ac {
		goto Z
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac + 1
Z:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
Y:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bf != 0 {
		goto aa
	}
	bg = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ad {
		goto ab
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad + 1
ab:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bi
aa:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bj != 0 {
		goto ac
	}
	bk = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ae {
		goto ad
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae + 1
ad:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bm
ac:
	if 0 < l2 {
		goto c
	}
	af = (1 - l2) & 3
	if af == 0 {
		B = l2
		goto ae
	}
	ag = af
	z = l2
	A = b + 112 + l2<<2
af:
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if bn == 0 {
		h = z
		goto a
	}
	ah = z + 1
	ai = ag + -1
	if ai != 0 {
		ag = ai
		z = ah
		A = A + 4
		goto af
	}
	B = ah
ae:
	if uint32(l2+2) < 3 {
		goto c
	}
	d = B
	e = b + 112 + B<<2
ag:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if bo == 0 {
		h = d
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bp != 0 {
		goto ah
	}
	h = d + 1
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < L {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	goto g
F:
	aL = m.G1
	aM = Fn694(m, l3, b+64, b+112, l2, k, aL+10321, 1)
	a = m.M
	if aM < 0 {
		i = g
		goto b
	}
	goto L
K:
	y = *(*int32)(unsafe.Add(a, uint32(N+u)))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
aj:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+aK<<2))) = y
	goto j
J:
	x = *(*int32)(unsafe.Add(a, uint32(N+u)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < T {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = T + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(v))) = x
	goto j
ah:
	bq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bq == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if br == 0 {
		goto p
	}
	aj = d + 4
	if aj != 1 {
		d = aj
		e = e + 16
		goto ag
	}
	goto c
al:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	if f < 1073741822 {
		goto am
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	goto i
C:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	if f != 1073741823 {
		goto al
	}
	goto D
am:
	bw = m.G5
	ao = f + 3
	*(*int32)(unsafe.Add(a, uint32(bw))) = ao
	D = ao
	goto E
s:
	bG = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	F = bH
	goto t
u:
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	G = bL
	goto v
w:
	bO = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	H = bP
	goto x
y:
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	I = bT
	goto z
}
func Fn702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, c, aE, g, k, q, L, aF, aG, r, N, s, t, u, O int32
	var P, v, w, Q, aH, R, S, aI, aJ, x, T, y, U, aK, V, aL int32
	var aM, aN, aO, W, aP, aQ, aR, aS, X, aT, aU, aV, aW, Y, aX, aY int32
	var aZ, a0, Z, a1, a2, a3, a4, aa, a5, a6, a7, a8, ab, a9, ba, bb int32
	var bc, ac, bd, be, bf, bg, ad, bh, bi, bj, bk, ae, bl, bm, af, ag int32
	var z, A, bn, ah, ai, B, d, e, bo, bp, bq, br, aj, C, ak, bs int32
	var f, bt, al, am, bu, an, bv, bw, ao, D, bx, by, ap, l, bz, bA int32
	var bB, bC, bD, E, bE, bF, aq, bG, bH, F, bI, bJ, ar, bK, bL, G int32
	var bM, bN, as, bO, bP, H, bQ, bR, at, bS, bT, I, bU, bV, bW, bX int32
	var au, bY, J, n, av, aw, bZ, ax, h, o, b0, b1, b2, i, K, p int32
	var ay, az, aA, aB, aC int32
	var j, b3, b4, b5, b6, b7 int64
	_, _ = bB, b2
	aD = m.G0
	b = aD - 160
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	c = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	b3 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == 0 {
		goto f
	}
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < g {
		i = g
		goto b
	}
	if k == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 10321
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 122704
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, l+122245, b)
	a = m.M
	i = 0
b:
	K = i
m:
	p = *(*int32)(unsafe.Add(a, uint32(b+112+K)))
	if p == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	aA = K + 4
	if aA != 40 {
		K = aA
		goto m
	}
	aB = m.G1
	Fn646(m, aB+10240, 225, aB+3939)
	a = m.M
	aC = 0
n:
	m.G0 = b + 160
	return aC
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 10321
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122704
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, o+122245, b+32)
	a = m.M
	i = g
	goto b
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
c:
	bX = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < au {
		goto q
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = au + 1
q:
	J = 0
r:
	n = *(*int32)(unsafe.Add(a, uint32(b+112+J)))
	if n == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	bZ = m.G5
	ax = J + 4
	if ax != 40 {
		J = ax
		goto r
	}
	aC = bZ
	goto n
h:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	if 1073741823 < E {
		goto s
	}
	bF = m.G5
	aq = E + 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq
	F = aq
t:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bI
	if 1073741823 < F {
		goto u
	}
	bJ = m.G5
	ar = F + 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ar
	G = ar
v:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bM
	if 1073741823 < G {
		goto w
	}
	bN = m.G5
	as = G + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = as
	H = as
x:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bQ
	if 1073741823 < H {
		goto y
	}
	bR = m.G5
	at = H + 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = at
	I = at
z:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bU
	if 1073741823 < I {
		goto A
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = I + 1
A:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bW
	goto c
i:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	E = bD
	goto h
f:
	if l2 != 1 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ak {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ak + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	bs = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	if f < 1073741824 {
		goto C
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
D:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	D = bu
E:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx
	if 1073741823 < D {
		goto i
	}
	by = m.G5
	ap = D + 1
	*(*int32)(unsafe.Add(a, uint32(by))) = ap
	E = ap
	goto h
g:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if aG&4 == 0 {
		goto F
	}
	r = l2 << 2
	N = l1 + r
	s = b + 64 + r
	t = 0
G:
	u = t << 2
	O = *(*int32)(unsafe.Add(a, uint32(l3+16+u)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if P == 0 {
		goto H
	}
	v = b + 112 + r
	w = s + 4
	Q = P
I:
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aH == O {
		goto J
	}
	R = 4
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if S != 0 {
		v = v + R
		w = w + R
		Q = S
		goto I
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aI = m.G1
	aJ = Fn693(m, O, b+64, s, b+156, aI+10321)
	a = m.M
	switch aJ + 1 {
	case 0:
		i = g
		goto b
	default:
	case 2:
		goto K
	}
j:
	V = t + 1
	if V != k {
		t = V
		goto G
	}
L:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aN != 0 {
		goto M
	}
	aO = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < W {
		goto N
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = W + 1
N:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
M:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aR != 0 {
		goto O
	}
	aS = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < X {
		goto P
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = X + 1
P:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
O:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aV != 0 {
		goto Q
	}
	aW = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Y {
		goto R
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = Y + 1
R:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aZ != 0 {
		goto S
	}
	a0 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Z {
		goto T
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z + 1
T:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a2
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a3 != 0 {
		goto U
	}
	a4 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < aa {
		goto V
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = aa + 1
V:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a7 != 0 {
		goto W
	}
	a8 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ab {
		goto X
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab + 1
X:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
W:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bb != 0 {
		goto Y
	}
	bc = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ac {
		goto Z
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac + 1
Z:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
Y:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bf != 0 {
		goto aa
	}
	bg = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ad {
		goto ab
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad + 1
ab:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bi
aa:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bj != 0 {
		goto ac
	}
	bk = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ae {
		goto ad
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae + 1
ad:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bm
ac:
	if 0 < l2 {
		goto c
	}
	af = (1 - l2) & 3
	if af == 0 {
		B = l2
		goto ae
	}
	ag = af
	z = l2
	A = b + 112 + l2<<2
af:
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if bn == 0 {
		h = z
		goto a
	}
	ah = z + 1
	ai = ag + -1
	if ai != 0 {
		ag = ai
		z = ah
		A = A + 4
		goto af
	}
	B = ah
ae:
	if uint32(l2+2) < 3 {
		goto c
	}
	d = B
	e = b + 112 + B<<2
ag:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if bo == 0 {
		h = d
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bp != 0 {
		goto ah
	}
	h = d + 1
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < L {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	goto g
F:
	aL = m.G1
	aM = Fn694(m, l3, b+64, b+112, l2, k, aL+10321, 1)
	a = m.M
	if aM < 0 {
		i = g
		goto b
	}
	goto L
K:
	y = *(*int32)(unsafe.Add(a, uint32(N+u)))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
aj:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+aK<<2))) = y
	goto j
J:
	x = *(*int32)(unsafe.Add(a, uint32(N+u)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < T {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = T + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(v))) = x
	goto j
ah:
	bq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bq == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if br == 0 {
		goto p
	}
	aj = d + 4
	if aj != 1 {
		d = aj
		e = e + 16
		goto ag
	}
	goto c
al:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	if f < 1073741822 {
		goto am
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	goto i
C:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	if f != 1073741823 {
		goto al
	}
	goto D
am:
	bw = m.G5
	ao = f + 3
	*(*int32)(unsafe.Add(a, uint32(bw))) = ao
	D = ao
	goto E
s:
	bG = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	F = bH
	goto t
u:
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	G = bL
	goto v
w:
	bO = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	H = bP
	goto x
y:
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	I = bT
	goto z
}
func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, c, aE, g, k, q, L, aF, aG, r, N, s, t, u, O int32
	var P, v, w, Q, aH, R, S, aI, aJ, x, T, y, U, aK, V, aL int32
	var aM, aN, aO, W, aP, aQ, aR, aS, X, aT, aU, aV, aW, Y, aX, aY int32
	var aZ, a0, Z, a1, a2, a3, a4, aa, a5, a6, a7, a8, ab, a9, ba, bb int32
	var bc, ac, bd, be, bf, bg, ad, bh, bi, bj, bk, ae, bl, bm, af, ag int32
	var z, A, bn, ah, ai, B, d, e, bo, bp, bq, br, aj, C, ak, bs int32
	var f, bt, al, am, bu, an, bv, bw, ao, D, bx, by, ap, l, bz, bA int32
	var bB, bC, bD, E, bE, bF, aq, bG, bH, F, bI, bJ, ar, bK, bL, G int32
	var bM, bN, as, bO, bP, H, bQ, bR, at, bS, bT, I, bU, bV, bW, bX int32
	var au, bY, J, n, av, aw, bZ, ax, h, o, b0, b1, b2, i, K, p int32
	var ay, az, aA, aB, aC int32
	var j, b3, b4, b5, b6, b7 int64
	_, _ = bB, b2
	aD = m.G0
	b = aD - 160
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	c = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	b3 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == 0 {
		goto f
	}
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < g {
		i = g
		goto b
	}
	if k == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 10321
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 122704
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, l+122245, b)
	a = m.M
	i = 0
b:
	K = i
m:
	p = *(*int32)(unsafe.Add(a, uint32(b+112+K)))
	if p == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	aA = K + 4
	if aA != 40 {
		K = aA
		goto m
	}
	aB = m.G1
	Fn646(m, aB+10194, 306, aB+3939)
	a = m.M
	aC = 0
n:
	m.G0 = b + 160
	return aC
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 10321
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122704
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, o+122245, b+32)
	a = m.M
	i = g
	goto b
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
c:
	bX = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < au {
		goto q
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = au + 1
q:
	J = 0
r:
	n = *(*int32)(unsafe.Add(a, uint32(b+112+J)))
	if n == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	bZ = m.G5
	ax = J + 4
	if ax != 40 {
		J = ax
		goto r
	}
	aC = bZ
	goto n
h:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	if 1073741823 < E {
		goto s
	}
	bF = m.G5
	aq = E + 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq
	F = aq
t:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bI
	if 1073741823 < F {
		goto u
	}
	bJ = m.G5
	ar = F + 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ar
	G = ar
v:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bM
	if 1073741823 < G {
		goto w
	}
	bN = m.G5
	as = G + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = as
	H = as
x:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bQ
	if 1073741823 < H {
		goto y
	}
	bR = m.G5
	at = H + 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = at
	I = at
z:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bU
	if 1073741823 < I {
		goto A
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = I + 1
A:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bW
	goto c
i:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	E = bD
	goto h
f:
	if l2 != 1 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ak {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ak + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	bs = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	if f < 1073741824 {
		goto C
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
D:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	D = bu
E:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx
	if 1073741823 < D {
		goto i
	}
	by = m.G5
	ap = D + 1
	*(*int32)(unsafe.Add(a, uint32(by))) = ap
	E = ap
	goto h
g:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if aG&4 == 0 {
		goto F
	}
	r = l2 << 2
	N = l1 + r
	s = b + 64 + r
	t = 0
G:
	u = t << 2
	O = *(*int32)(unsafe.Add(a, uint32(l3+16+u)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if P == 0 {
		goto H
	}
	v = b + 112 + r
	w = s + 4
	Q = P
I:
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aH == O {
		goto J
	}
	R = 4
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if S != 0 {
		v = v + R
		w = w + R
		Q = S
		goto I
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aI = m.G1
	aJ = Fn693(m, O, b+64, s, b+156, aI+10321)
	a = m.M
	switch aJ + 1 {
	case 0:
		i = g
		goto b
	default:
	case 2:
		goto K
	}
j:
	V = t + 1
	if V != k {
		t = V
		goto G
	}
L:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aN != 0 {
		goto M
	}
	aO = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < W {
		goto N
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = W + 1
N:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
M:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aR != 0 {
		goto O
	}
	aS = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < X {
		goto P
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = X + 1
P:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
O:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aV != 0 {
		goto Q
	}
	aW = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Y {
		goto R
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = Y + 1
R:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aZ != 0 {
		goto S
	}
	a0 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Z {
		goto T
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z + 1
T:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a2
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a3 != 0 {
		goto U
	}
	a4 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < aa {
		goto V
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = aa + 1
V:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a7 != 0 {
		goto W
	}
	a8 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ab {
		goto X
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab + 1
X:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
W:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bb != 0 {
		goto Y
	}
	bc = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ac {
		goto Z
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac + 1
Z:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
Y:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bf != 0 {
		goto aa
	}
	bg = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ad {
		goto ab
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad + 1
ab:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bi
aa:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bj != 0 {
		goto ac
	}
	bk = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ae {
		goto ad
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae + 1
ad:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bm
ac:
	if 0 < l2 {
		goto c
	}
	af = (1 - l2) & 3
	if af == 0 {
		B = l2
		goto ae
	}
	ag = af
	z = l2
	A = b + 112 + l2<<2
af:
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if bn == 0 {
		h = z
		goto a
	}
	ah = z + 1
	ai = ag + -1
	if ai != 0 {
		ag = ai
		z = ah
		A = A + 4
		goto af
	}
	B = ah
ae:
	if uint32(l2+2) < 3 {
		goto c
	}
	d = B
	e = b + 112 + B<<2
ag:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if bo == 0 {
		h = d
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bp != 0 {
		goto ah
	}
	h = d + 1
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < L {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	goto g
F:
	aL = m.G1
	aM = Fn694(m, l3, b+64, b+112, l2, k, aL+10321, 1)
	a = m.M
	if aM < 0 {
		i = g
		goto b
	}
	goto L
K:
	y = *(*int32)(unsafe.Add(a, uint32(N+u)))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
aj:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+aK<<2))) = y
	goto j
J:
	x = *(*int32)(unsafe.Add(a, uint32(N+u)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < T {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = T + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(v))) = x
	goto j
ah:
	bq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bq == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if br == 0 {
		goto p
	}
	aj = d + 4
	if aj != 1 {
		d = aj
		e = e + 16
		goto ag
	}
	goto c
al:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	if f < 1073741822 {
		goto am
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	goto i
C:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	if f != 1073741823 {
		goto al
	}
	goto D
am:
	bw = m.G5
	ao = f + 3
	*(*int32)(unsafe.Add(a, uint32(bw))) = ao
	D = ao
	goto E
s:
	bG = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	F = bH
	goto t
u:
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	G = bL
	goto v
w:
	bO = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	H = bP
	goto x
y:
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	I = bT
	goto z
}
func Fn1079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, aZ, b, a0, I, J, ab, a1, a2, k, x, a3, a4, a5, y, ac int32
	var h, a6, ad, a7, ae, a8, z, a9, ba, bb, af, ag, bc, c, q, K int32
	var bd, ah, ai, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, A, L int32
	var bp, N, B, aj, d, bq, ak, br, al, bs, bt, e, O, P, bu, am int32
	var an, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, C, ao, bG, Q int32
	var D, ap, g, bH, aq, bI, ar, bJ, bK, f, as, R, bL, at, au, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, E, bX, S, F, av, i int32
	var s, bY, bZ, b0, b1, aw, b2, b3, b4, ax, ay, T, U, V, W, az int32
	var aA, aB, X, b5, j, G, aC, aD, b6, aE, aF, aG, r, Y, t, u int32
	var Z, aH, b7, aI, aJ, aK, b8, aL, aM, aN, aO, aP, aQ, aR, aS, b9 int32
	var ca, cb, aT, aU, l, n, o, p, aV, v, H, aW, aX, aY, w int32
	var cc int64
	_, _ = a5, bb
	aa = 0
	aZ = m.G0
	b = aZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	a0 = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cc
	if l3 == aa {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto a
	}
	if I == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 122704
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, z+122245, b)
	a = m.M
a:
	aY = m.G1
	Fn1025(m, aY+96819, 50, aY+2848)
	a = m.M
	w = 0
c:
	m.G0 = b + 96
	return w
l:
	q = 0
	if c == q {
		l = q
		n = q
		o = q
		p = q
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G26
	if K != bd {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah <= 1073741823 {
		goto A
	}
	d = c
e:
	bq = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[7])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if al == 0 {
		goto B
	}
	bs = m.T0[al].(func(*base.Module, int32, int32) int32)(m, h, ak)
	a = m.M
	e = bs
C:
	if e != 0 {
		goto D
	}
	O = 0
	l = O
	n = O
	o = O
	p = d
b:
	Fn1013(m, l)
	a = m.M
	Fn1013(m, p)
	a = m.M
	Fn1013(m, o)
	a = m.M
	Fn1013(m, n)
	a = m.M
	aV = m.G1
	Fn1025(m, aV+96819, 51, aV+2848)
	a = m.M
	v = q
E:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		w = v
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aW {
		w = v
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aX
	if aX != 0 {
		w = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	w = v
	goto c
F:
	bc = m.Env.PyObject_GetAttr(m, h, ad)
	a = m.M
	c = bc
	goto l
G:
	if k == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
f:
	a6 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[8])))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if ae == 0 {
		goto F
	}
	a8 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, h, ad)
	a = m.M
	c = a8
	goto l
j:
	if l2 != 1 {
		goto y
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	h = y
	goto f
k:
	a1 = m.G1
	a2 = Fn1065(m, l3, l1+l2<<2, b+64, b+60, l2, I, a1+97689)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a2 < 0 {
		goto G
	}
	if l2 != 0 {
		h = k
		goto f
	}
	if k != 0 {
		h = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 122704
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, x+122245, b+32)
	a = m.M
	goto a
x:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto k
m:
	if 1073741823 < N {
		d = B
		goto e
	}
	aj = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		d = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = B
	goto e
z:
	be = m.G24
	if K != be {
		goto J
	}
	bf = m.G24
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+44))
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = bh
n:
	if A != 0 {
		goto K
	}
	L = 0
	l = c
	n = L
	o = L
	p = L
	goto b
A:
	ai = ah + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	N = ai
	B = c
	goto m
J:
	bi = m.G25
	if K == bi {
		bj = m.G25
		bk = *(*int32)(unsafe.Add(a, uint32(bj)+44))
		bl = m.T0[bk].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		A = bl
		goto n
	}
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[9])))
	bo = m.Env.PyObject_Format(m, c, bn)
	a = m.M
	A = bo
	goto n
K:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	N = bp
	B = A
	goto m
B:
	bt = m.Env.PyObject_GetAttr(m, h, ak)
	a = m.M
	e = bt
	goto C
D:
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bu = m.G26
	if P != bu {
		goto L
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am <= 1073741823 {
		goto M
	}
	g = e
g:
	bH = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[10])))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if ar == 0 {
		goto N
	}
	bJ = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, h, aq)
	a = m.M
	f = bJ
O:
	if f != 0 {
		goto P
	}
	as = 0
	l = as
	n = as
	o = g
	p = d
	goto b
o:
	if 1073741823 < Q {
		g = D
		goto g
	}
	ap = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		g = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = D
	goto g
L:
	bv = m.G24
	if P != bv {
		goto Q
	}
	bw = m.G24
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+44))
	by = m.T0[bx].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	C = by
p:
	if C != 0 {
		goto R
	}
	ao = 0
	l = e
	n = ao
	o = ao
	p = d
	goto b
M:
	an = am + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	Q = an
	D = e
	goto o
Q:
	bz = m.G25
	if P == bz {
		bA = m.G25
		bB = *(*int32)(unsafe.Add(a, uint32(bA)+44))
		bC = m.T0[bB].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		C = bC
		goto p
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[9])))
	bF = m.Env.PyObject_Format(m, e, bE)
	a = m.M
	C = bF
	goto p
R:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = bG
	D = C
	goto o
N:
	bK = m.Env.PyObject_GetAttr(m, h, aq)
	a = m.M
	f = bK
	goto O
P:
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = m.G26
	if R != bL {
		goto S
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at <= 1073741823 {
		goto T
	}
	i = f
h:
	s = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = b2 + b3 + b4 + 42
	ay = *(*int32)(unsafe.Add(a, uint32(g)+16))
	T = 25
	U = 31
	V = 2
	W = 7
	az = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aA = ay<<(uint(T)%32)>>(uint(U)%32) + int32(uint32(ay)>>(uint(V)%32))&W | (aw<<(uint(T)%32)>>(uint(U)%32) + int32(uint32(aw)>>(uint(V)%32))&W) | (az<<(uint(T)%32)>>(uint(U)%32) + int32(uint32(az)>>(uint(V)%32))&W)
	aB = 4
	if aA < aB {
		goto U
	}
	X = aB
V:
	b5 = *(*int32)(unsafe.Add(a, uint32(s+167024+X<<2)))
	j = m.Env.PyUnicode_New(m, ax, b5)
	a = m.M
	if j == 0 {
		goto d
	}
	G = X >> 1
	aC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aC&32 == 0 {
		goto W
	}
	if aC&64 != 0 {
		goto X
	}
	aD = 28
Y:
	aE = j + aD
Z:
	aF = int32(base.Ui32(int32(2147483647)) >> (uint(G) % 32))
	if aF < ax {
		goto q
	}
	aG = 0
	r = aG
	Y = aG
aa:
	t = *(*int32)(unsafe.Add(a, uint32(b+64+Y)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u == 0 {
		aL = r
		goto ab
	}
	if aF-u < r {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if Z&32 == 0 {
		goto ac
	}
	if Z&64 != 0 {
		goto ad
	}
	aH = 28
ae:
	aI = t + aH
af:
	if int32(uint32(Z)>>2)&7 != int32(1)<<(uint(G)%32) {
		goto ag
	}
	aJ = u << (uint(G) % 32)
	if aJ == 0 {
		goto i
	}
	base.MemoryCopy(m, int32(int64(aE)+int64(r<<(uint(G)%32))), aI, aJ)
i:
	aL = u + r
ab:
	aM = Y + 4
	if aM != 28 {
		r = aL
		Y = aM
		goto aa
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto r
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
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
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	v = j
	goto E
u:
	if 1073741823 < S {
		i = F
		goto h
	}
	av = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		i = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = F
	goto h
S:
	bM = m.G24
	if R != bM {
		goto ah
	}
	bN = m.G24
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+44))
	bP = m.T0[bO].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	E = bP
v:
	if E != 0 {
		goto ai
	}
	l = f
	n = 0
	o = g
	p = d
	goto b
T:
	au = at + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	S = au
	F = f
	goto u
ah:
	bQ = m.G25
	if R == bQ {
		bR = m.G25
		bS = *(*int32)(unsafe.Add(a, uint32(bR)+44))
		bT = m.T0[bS].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		E = bT
		goto v
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[9])))
	bW = m.Env.PyObject_Format(m, f, bV)
	a = m.M
	E = bW
	goto v
ai:
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	S = bX
	F = E
	goto u
d:
	l = 0
	n = i
	o = g
	p = d
	goto b
U:
	X = aA
	goto V
W:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	aE = b6
	goto Z
X:
	aD = 20
	goto Y
w:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto d
q:
	b9 = m.G1
	ca = m.G34
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	m.Env.PyErr_SetString(m, cb, b9+54868)
	a = m.M
	goto w
ac:
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	aI = b7
	goto af
ad:
	aH = 20
	goto ae
ag:
	aK = 0
	b8 = m.Env.PyUnicode_CopyCharacters(m, j, r, t, aK, u)
	a = m.M
	if b8 < aK {
		goto w
	}
	goto i
	goto i
}
func Fn2242(m *base.Module, l0 int32) int32 {
	a := m.M
	var a2, d, a3, S, a4, a5, a6, T, U, r, z, V, W, X, Y, Z int32
	var aa, A, a7, a8, a9, ba, B, ab, C, ac, bb, ad, D, bc, ae, bd int32
	var af, ag, ah, ai, E, aj, ak, F, s, G, H, al, be, am, an, t int32
	var bf, u, bg, ao, ap, aq, ar, I, as, J, bh, bi, bj, at, bk, bl int32
	var au, l, av, aw, ax, ay, bm, bn, az, bo, bp, bq, br, K, bs, bt int32
	var bu, bv, L, bw, bx, aA, by, bz, i, aB, bA, g, bB, aC, bC, bD int32
	var h, aD, bE, aE, j, bF, bG, bH, aF, aG, aH, aI, e, aJ, N, aK int32
	var bI, bJ, bK, aL, bL, bM, bN, v, bO, bP, bQ, bR, f, bS, n, aM int32
	var bT, bU, bV, aN, aO, k, aP, bW, bX, bY, aQ, aR, O, P, w, x int32
	var o, aS, aT, p, q, aU, aV, aW, b, c, bZ, aX, b0, b1, Q, aY int32
	var y, b2, aZ, a0, b3, b4, b5, b6, b7, b8, a1, R int32
	_, _ = bb, bS
	a2 = m.G0
	d = a2 - 256
	m.G0 = d
	a3 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[15])))
	if S == 0 {
		goto o
	}
	if S != l0 {
		goto p
	}
	R = 0
h:
	m.G0 = d + 256
	return R
o:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < T {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = T + 1
q:
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[15]))) = l0
	r = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[16]))) = r
	z = 0
	if r != 0 {
		goto r
	}
	b = z
	c = 1
a:
	bZ = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[15])))
	if aX == 0 {
		goto s
	}
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[16])))
	if b^1|base.B2i32(b1 == 0) != 0 {
		y = aX
		goto t
	}
	Q = m.G1
	Fn2249(m, Q+21453, c, Q+1909)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[15])))
	if aY == 0 {
		goto b
	}
	y = aY
t:
	b2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[15]))) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
b:
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[15])))
	if b8 != 0 {
		goto u
	}
	a1 = -1
v:
	R = a1
	goto h
p:
	a4 = m.G1
	a5 = m.G6
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.Env.PyErr_SetString(m, a6, a4+117792)
	a = m.M
	R = -1
	goto h
r:
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = V + 1
w:
	W = m.G1
	X = m.Env.PyImport_AddModuleRef(m, W+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[17]))) = X
	if X == 0 {
		b = z
		c = 1
		goto a
	}
	Y = m.G1
	Z = m.Env.PyImport_AddModuleRef(m, Y+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[18]))) = Z
	if Z == 0 {
		b = z
		c = 1
		goto a
	}
	aa = 0
	A = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[17])))
	a9 = m.Env.PyObject_SetAttrString(m, a7, A+93996, a8)
	a = m.M
	if !(aa <= a9) {
		b = aa
		c = 1
		goto a
	}
	ba = m.G7
	B = *(*int32)(unsafe.Add(a, uint32(ba)))
	if B&-65536 == 51314688 {
		goto x
	}
	ab = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(B) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(B)>>(uint(ab)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C + 21458
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C + 53884
	ac = d + 48
	bb = m.Env.PyOS_snprintf(m, ac, int32(200), C+71310, d+ab)
	a = m.M
	ad = 1
	D = 0
	bc = m.Env.PyErr_WarnEx(m, D, ac, ad)
	a = m.M
	if bc < D {
		b = D
		c = ad
		goto a
	}
x:
	ae = 0
	bd = m.G1
	af = m.Env.PyTuple_New(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[19]))) = af
	if af == 0 {
		b = ae
		c = 1
		goto a
	}
	ag = 0
	ah = m.G1
	ai = m.Env.PyBytes_FromStringAndSize(m, ah+122704, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[20]))) = ai
	if ai == 0 {
		b = ag
		c = 1
		goto a
	}
	E = 0
	aj = m.G1
	ak = m.Env.PyUnicode_FromStringAndSize(m, aj+122704, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[21]))) = ak
	if ak == E {
		b = E
		c = 1
		goto a
	}
	F = 0
	s = F
	G = F
	H = F
y:
	al = m.G1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(al+214656+s))))
	am = be & 63
	an = 0
	t = m.Env.PyUnicode_DecodeUTF8(m, al+214768+G, am, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = t
	if t == an {
		u = t
		goto i
	}
	if uint32(H) < 4 {
		u = t
		goto i
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(d)+48))
	u = bf
i:
	if u != 0 {
		goto z
	}
	b = 0
	c = 1
	goto a
A:
	aq = m.G1
	ar = m.Env.PyBytes_FromStringAndSize(m, aq+214768+ao, int32(36))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[22]))) = ar
	I = 0
	as = 1
	if ar == I {
		b = I
		c = as
		goto a
	}
	J = 68
B:
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh+914756+J)))
	bj = m.Env.PyObject_Hash(m, bi)
	a = m.M
	if bj == -1 {
		b = I
		c = as
		goto a
	}
	at = J + 4
	if at != 176 {
		J = at
		goto B
	}
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk != 0 {
		goto c
	}
	bl = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	au = 1
	l = m.Env.PyTuple_Pack(m, au, d)
	a = m.M
	if l == 0 {
		goto C
	}
	av = m.G1
	aw = Fn2243(m, 0, av+762704, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[23]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		az = aw
		goto D
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[23])))
	az = bn
D:
	if az != 0 {
		goto j
	}
C:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto j
	}
	b = 1
	c = au
	goto a
z:
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(bg+914756+s+68))) = u
	ao = G + am
	ap = H + 1
	if ap != 26 {
		s = s + 4
		G = ao
		H = ap
		goto y
	}
	goto A
c:
	aW = 1
	b = aW
	c = aW
	goto a
j:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp != 0 {
		goto c
	}
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[24])))
	if br == 0 {
		goto F
	}
	K = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[15])))
	bt = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[25])))
	bu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[26])))
	bv = m.Env.PyObject_SetAttr(m, bs, bt, bu)
	a = m.M
	if bv < 0 {
		goto c
	}
F:
	L = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if L == 0 {
		goto c
	}
	bw = m.G1
	bx = m.Env.PyDict_GetItemString(m, L, bw+21458)
	a = m.M
	if bx != 0 {
		goto G
	}
	aA = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[15])))
	bz = m.Env.PyDict_SetItemString(m, L, aA+21458, by)
	a = m.M
	if bz < 0 {
		goto c
	}
G:
	i = m.G1
	aB = m.G9
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = aB
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28]))) = aB
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29]))) = i + 914924
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30]))) = i + 914892
	bA = Fn2244(m)
	a = m.M
	if bA < 0 {
		goto c
	}
	g = 1
	bB = Fn2245(m)
	a = m.M
	if !(0 <= bB) {
		b = g
		c = 1
		goto a
	}
	aC = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[32])))
	h = Fn2246(m, bD, d+48)
	a = m.M
	if h == 0 {
		b = g
		c = 4
		goto a
	}
	aD = 4
	bE = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[31])))
	j = Fn2247(m, h, aE)
	a = m.M
	if j == 0 {
		O = aD
		P = h
		goto d
	}
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[16])))
	bH = m.Env.PyDict_SetItem(m, bG, aE, j)
	a = m.M
	if bH < 0 {
		w = j
		x = aD
		o = h
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto H
	}
	b = g
	c = 7
	goto a
f:
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		b = g
		c = q
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		b = g
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b = g
	c = q
	goto a
e:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if w == 0 {
		b = g
		c = x
		goto a
	}
	p = w
	q = x
	goto f
d:
	w = 0
	x = O
	o = P
	goto e
H:
	aJ = 0
	N = 7
	aK = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[33])))
	bJ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[31])))
	bK = m.Env.PyDict_SetItem(m, e, bI, bJ)
	a = m.M
	if bK < aJ {
		w = aJ
		x = N
		o = e
		goto e
	}
	aL = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[34])))
	bM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[35])))
	bN = m.Env.PyDict_SetItem(m, e, bL, bM)
	a = m.M
	if bN < 0 {
		O = N
		P = e
		goto d
	}
	v = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[36])))
	bP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[37])))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16])))
	bR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[38])))
	f = Fn2248(m, bO, bP, bQ, bR)
	a = m.M
	if f == 0 {
		O = N
		P = e
		goto d
	}
	bS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = e
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
	if n == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	aM = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[16])))
	bU = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[36])))
	bV = m.Env.PyDict_SetItem(m, bT, bU, f)
	a = m.M
	if !(0 <= bV) {
		p = f
		q = 7
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		goto c
	}
	aP = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[16])))
	bX = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[39])))
	bY = m.Env.PyDict_SetItem(m, bW, bX, k)
	a = m.M
	if !(0 <= bY) {
		p = k
		q = 1
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
s:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 != 0 {
		goto b
	}
	b4 = m.G1
	b5 = m.G3
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+21453)
	a = m.M
	goto b
u:
	a1 = 0
	goto v
}
func Fn2969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bs, b, bt, L, N, ag, O, bu, bv, n, z, bw, bx, by, A int32
	var ah, k, o, bz, P, p, bA, ai, Q, B, bB, bC, bD, aj, ak, al int32
	var R, am, bE, C, d, e, an, bF, S, bG, t, ao, ap, bH, bI, bJ int32
	var aq, f, ar, as, bK, bL, i, at, au, bM, av, bN, aw, bO, bP, s int32
	var ax, ay, bQ, bR, u, v, az, aA, T, U, aB, aC, D, E, l, q int32
	var aD, w, aE, aF, aG, aH, aI, aJ, aK, F, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, bS, c, bT, r, bU, j, bV, bW, bX, x, V int32
	var W, aW, aX, X, Y, aY, Z, bY, aa, aZ, bZ, a0, ab, a1, ac, ad int32
	var a2, a3, ae, a4, b0, g, G, b1, b2, a5, H, a6, a7, a8, b3, a9 int32
	var b4, ba, I, bb, bc, bd, be, b5, bf, b6, bg, b7, b8, bh, J, bi int32
	var bj, bk, bl, bm, bn, bo, h, K, bp, bq, br, y int32
	var b9 int64
	_, _ = by, bD
	af = 0
	bs = m.G0
	b = bs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bt = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	if l3 == af {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 66471
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 122704
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, B+122245, b)
	a = m.M
d:
	br = m.G1
	Fn2709(m, br+66458, 923, br+4148)
	a = m.M
	y = 0
e:
	m.G0 = b + 64
	return y
u:
	an = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[41])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[42])))
	bG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bF, S, bG)
	a = m.M
	if t == 0 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		f = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	f = t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
G:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	i = m.Env.PyObject_VectorcallMethod(m, bL, b+56, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	bM = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[44])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aw == 0 {
		goto H
	}
	bO = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, av)
	a = m.M
	s = bO
I:
	if s == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G27
	if bQ == bR {
		goto J
	}
	D = -2147483647
	E = b + 60
	l = 0
	q = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	aD = 0
	w = Fn2720(m, q, E, D, aD)
	a = m.M
	if l == aD {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if w == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = C
	if F == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		h = w
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		h = w
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		h = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = w
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		y = h
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		y = h
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		y = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = h
	goto e
K:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
L:
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
M:
	bE = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	C = p
	d = R
	e = bE
	goto u
N:
	if n == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
j:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(o)+92))
	P = bz
O:
	p = *(*int32)(unsafe.Add(a, uint32(P)))
	if p == 0 {
		goto P
	}
	bA = m.G5
	if p != bA {
		goto K
	}
P:
	ai = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ai != 0 {
		P = ai
		goto O
	}
	Q = 0
	C = Q
	d = Q
	e = Q
	goto u
s:
	if l2 != 1 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	k = A
	goto j
t:
	O = 0
	bu = m.G1
	bv = Fn2835(m, l3, l1+l2<<2, b+56, O, b+52, l2, L, bu+66471, O)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bv < O {
		goto N
	}
	if l2 != 0 {
		k = n
		goto j
	}
	if n != 0 {
		k = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 66471
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 122704
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, z+122245, b+32)
	a = m.M
	goto d
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto t
c:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if aV != 0 {
		goto S
	}
	c = 0
T:
	bT = m.G51
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = m.G17
	if c == r {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	if c == j {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if -1 < bW {
		goto B
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if bX&64 == 0 {
		goto B
	}
	if r == 0 {
		goto U
	}
	x = 1
	if c == r {
		g = x
		goto a
	}
	if c == j {
		g = x
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if V != 0 {
		goto V
	}
	W = c
W:
	if W == 0 {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if aW != r {
		W = aW
		goto W
	}
	g = x
a:
	G = g
l:
	a5 = G
Y:
	if a5 == 0 {
		goto Z
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = a6
	if H == a6 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	b3 = m.G21
	a9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < a9 {
		goto aa
	}
	b4 = m.G21
	*(*int32)(unsafe.Add(a, uint32(b4))) = a9 + 1
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+92))
	I = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = C
	if I == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	b5 = m.G21
	if e == 0 {
		h = b5
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = m.G21
	if 1073741823 < bf {
		h = b6
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	b7 = m.G21
	if bg != 0 {
		h = b7
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b8 = m.G21
	h = b8
	goto b
F:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto ab
	}
	bH = m.G13
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ap, bI)
	a = m.M
	if bJ == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aq = Fn2728(m, S)
	a = m.M
	if aq == 0 {
		goto c
	}
	f = aq
	goto v
x:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if i == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
H:
	bP = m.Env.PyObject_GetAttr(m, i, av)
	a = m.M
	s = bP
	goto I
J:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
ad:
	T = 2
	U = b + 56
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = T
	E = U
	l = v
	q = u
	goto f
S:
	bS = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	c = bS
	goto T
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = C
	if J == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bo = m.G1
	Fn2709(m, bo+66458, 928, bo+4148)
	a = m.M
	h = 0
	goto b
B:
	b1 = m.Env.PyErr_GivenExceptionMatches(m, c, r)
	a = m.M
	if b1 != 0 {
		goto k
	}
	b2 = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	a5 = b2
	goto Y
U:
	a0 = 1
	if c == j {
		g = a0
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ab == 0 {
		goto ae
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if 1 <= a1 {
		goto af
	}
	G = 0
	goto l
X:
	bY = m.G15
	if r == bY {
		g = x
		goto a
	}
	aa = c
ag:
	if aa == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aZ != j {
		aa = aZ
		goto ag
	}
	g = x
	goto a
V:
	aX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if !(1 <= aX) {
		G = 0
		goto l
	}
	X = V + 16
	Y = aX + -1
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = base.B2i32(aY == r) | base.B2i32(aY == j)
	if Z != 0 {
		g = Z
		goto a
	}
	if Y != 0 {
		X = X + 4
		Y = Y + -1
		goto ai
	}
	g = Z
	goto a
ah:
	bZ = m.G15
	G = base.B2i32(j == bZ)
	goto l
ae:
	ae = c
aj:
	if ae == 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if a4 != j {
		ae = a4
		goto aj
	}
	g = a0
	goto a
af:
	ac = ab + 16
	ad = a1 + -1
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a3 = base.B2i32(a2 == j)
	if a2 == j {
		g = a3
		goto a
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad + -1
		goto al
	}
	g = a3
	goto a
ak:
	b0 = m.G15
	g = base.B2i32(j == b0)
	goto a
}
func Fn2970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bs, b, bt, L, N, ag, O, bu, bv, n, z, bw, bx, by, A int32
	var ah, k, o, bz, P, p, bA, ai, Q, B, bB, bC, bD, aj, ak, al int32
	var R, am, bE, C, d, e, an, bF, S, bG, t, ao, ap, bH, bI, bJ int32
	var aq, f, ar, as, bK, bL, i, at, au, bM, av, bN, aw, bO, bP, s int32
	var ax, ay, bQ, bR, u, v, az, aA, T, U, aB, aC, D, E, l, q int32
	var aD, w, aE, aF, aG, aH, aI, aJ, aK, F, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, bS, c, bT, r, bU, j, bV, bW, bX, x, V int32
	var W, aW, aX, X, Y, aY, Z, bY, aa, aZ, bZ, a0, ab, a1, ac, ad int32
	var a2, a3, ae, a4, b0, g, G, b1, b2, a5, H, a6, a7, a8, b3, a9 int32
	var b4, ba, I, bb, bc, bd, be, b5, bf, b6, bg, b7, b8, bh, J, bi int32
	var bj, bk, bl, bm, bn, bo, h, K, bp, bq, br, y int32
	var b9 int64
	_, _ = by, bD
	af = 0
	bs = m.G0
	b = bs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bt = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	if l3 == af {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 46411
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 122704
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, B+122245, b)
	a = m.M
d:
	br = m.G1
	Fn2709(m, br+46398, 932, br+4148)
	a = m.M
	y = 0
e:
	m.G0 = b + 64
	return y
u:
	an = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[41])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[45])))
	bG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bF, S, bG)
	a = m.M
	if t == 0 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		f = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	f = t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
G:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	i = m.Env.PyObject_VectorcallMethod(m, bL, b+56, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	bM = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[44])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aw == 0 {
		goto H
	}
	bO = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, av)
	a = m.M
	s = bO
I:
	if s == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G27
	if bQ == bR {
		goto J
	}
	D = -2147483647
	E = b + 60
	l = 0
	q = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	aD = 0
	w = Fn2720(m, q, E, D, aD)
	a = m.M
	if l == aD {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if w == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = C
	if F == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		h = w
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		h = w
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		h = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = w
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		y = h
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		y = h
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		y = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = h
	goto e
K:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
L:
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
M:
	bE = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	C = p
	d = R
	e = bE
	goto u
N:
	if n == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
j:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(o)+92))
	P = bz
O:
	p = *(*int32)(unsafe.Add(a, uint32(P)))
	if p == 0 {
		goto P
	}
	bA = m.G5
	if p != bA {
		goto K
	}
P:
	ai = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ai != 0 {
		P = ai
		goto O
	}
	Q = 0
	C = Q
	d = Q
	e = Q
	goto u
s:
	if l2 != 1 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	k = A
	goto j
t:
	O = 0
	bu = m.G1
	bv = Fn2835(m, l3, l1+l2<<2, b+56, O, b+52, l2, L, bu+46411, O)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bv < O {
		goto N
	}
	if l2 != 0 {
		k = n
		goto j
	}
	if n != 0 {
		k = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 46411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 122704
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, z+122245, b+32)
	a = m.M
	goto d
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto t
c:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if aV != 0 {
		goto S
	}
	c = 0
T:
	bT = m.G51
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = m.G17
	if c == r {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	if c == j {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if -1 < bW {
		goto B
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if bX&64 == 0 {
		goto B
	}
	if r == 0 {
		goto U
	}
	x = 1
	if c == r {
		g = x
		goto a
	}
	if c == j {
		g = x
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if V != 0 {
		goto V
	}
	W = c
W:
	if W == 0 {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if aW != r {
		W = aW
		goto W
	}
	g = x
a:
	G = g
l:
	a5 = G
Y:
	if a5 == 0 {
		goto Z
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = a6
	if H == a6 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	b3 = m.G21
	a9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < a9 {
		goto aa
	}
	b4 = m.G21
	*(*int32)(unsafe.Add(a, uint32(b4))) = a9 + 1
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+92))
	I = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = C
	if I == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	b5 = m.G21
	if e == 0 {
		h = b5
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = m.G21
	if 1073741823 < bf {
		h = b6
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	b7 = m.G21
	if bg != 0 {
		h = b7
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b8 = m.G21
	h = b8
	goto b
F:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto ab
	}
	bH = m.G13
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ap, bI)
	a = m.M
	if bJ == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aq = Fn2728(m, S)
	a = m.M
	if aq == 0 {
		goto c
	}
	f = aq
	goto v
x:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if i == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
H:
	bP = m.Env.PyObject_GetAttr(m, i, av)
	a = m.M
	s = bP
	goto I
J:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
ad:
	T = 2
	U = b + 56
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = T
	E = U
	l = v
	q = u
	goto f
S:
	bS = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	c = bS
	goto T
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = C
	if J == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bo = m.G1
	Fn2709(m, bo+46398, 937, bo+4148)
	a = m.M
	h = 0
	goto b
B:
	b1 = m.Env.PyErr_GivenExceptionMatches(m, c, r)
	a = m.M
	if b1 != 0 {
		goto k
	}
	b2 = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	a5 = b2
	goto Y
U:
	a0 = 1
	if c == j {
		g = a0
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ab == 0 {
		goto ae
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if 1 <= a1 {
		goto af
	}
	G = 0
	goto l
X:
	bY = m.G15
	if r == bY {
		g = x
		goto a
	}
	aa = c
ag:
	if aa == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aZ != j {
		aa = aZ
		goto ag
	}
	g = x
	goto a
V:
	aX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if !(1 <= aX) {
		G = 0
		goto l
	}
	X = V + 16
	Y = aX + -1
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = base.B2i32(aY == r) | base.B2i32(aY == j)
	if Z != 0 {
		g = Z
		goto a
	}
	if Y != 0 {
		X = X + 4
		Y = Y + -1
		goto ai
	}
	g = Z
	goto a
ah:
	bZ = m.G15
	G = base.B2i32(j == bZ)
	goto l
ae:
	ae = c
aj:
	if ae == 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if a4 != j {
		ae = a4
		goto aj
	}
	g = a0
	goto a
af:
	ac = ab + 16
	ad = a1 + -1
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a3 = base.B2i32(a2 == j)
	if a2 == j {
		g = a3
		goto a
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad + -1
		goto al
	}
	g = a3
	goto a
ak:
	b0 = m.G15
	g = base.B2i32(j == b0)
	goto a
}
func Fn2971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bs, b, bt, L, N, ag, O, bu, bv, n, z, bw, bx, by, A int32
	var ah, k, o, bz, P, p, bA, ai, Q, B, bB, bC, bD, aj, ak, al int32
	var R, am, bE, C, d, e, an, bF, S, bG, t, ao, ap, bH, bI, bJ int32
	var aq, f, ar, as, bK, bL, i, at, au, bM, av, bN, aw, bO, bP, s int32
	var ax, ay, bQ, bR, u, v, az, aA, T, U, aB, aC, D, E, l, q int32
	var aD, w, aE, aF, aG, aH, aI, aJ, aK, F, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, bS, c, bT, r, bU, j, bV, bW, bX, x, V int32
	var W, aW, aX, X, Y, aY, Z, bY, aa, aZ, bZ, a0, ab, a1, ac, ad int32
	var a2, a3, ae, a4, b0, g, G, b1, b2, a5, H, a6, a7, a8, b3, a9 int32
	var b4, ba, I, bb, bc, bd, be, b5, bf, b6, bg, b7, b8, bh, J, bi int32
	var bj, bk, bl, bm, bn, bo, h, K, bp, bq, br, y int32
	var b9 int64
	_, _ = by, bD
	af = 0
	bs = m.G0
	b = bs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bt = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	if l3 == af {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 11184
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 122704
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, B+122245, b)
	a = m.M
d:
	br = m.G1
	Fn2709(m, br+11171, 941, br+4148)
	a = m.M
	y = 0
e:
	m.G0 = b + 64
	return y
u:
	an = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[41])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[46])))
	bG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bF, S, bG)
	a = m.M
	if t == 0 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		f = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	f = t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
G:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	i = m.Env.PyObject_VectorcallMethod(m, bL, b+56, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	bM = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[44])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aw == 0 {
		goto H
	}
	bO = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, av)
	a = m.M
	s = bO
I:
	if s == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G27
	if bQ == bR {
		goto J
	}
	D = -2147483647
	E = b + 60
	l = 0
	q = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	aD = 0
	w = Fn2720(m, q, E, D, aD)
	a = m.M
	if l == aD {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if w == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = C
	if F == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		h = w
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		h = w
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		h = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = w
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		y = h
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		y = h
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		y = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = h
	goto e
K:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
L:
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
M:
	bE = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	C = p
	d = R
	e = bE
	goto u
N:
	if n == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
j:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(o)+92))
	P = bz
O:
	p = *(*int32)(unsafe.Add(a, uint32(P)))
	if p == 0 {
		goto P
	}
	bA = m.G5
	if p != bA {
		goto K
	}
P:
	ai = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ai != 0 {
		P = ai
		goto O
	}
	Q = 0
	C = Q
	d = Q
	e = Q
	goto u
s:
	if l2 != 1 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	k = A
	goto j
t:
	O = 0
	bu = m.G1
	bv = Fn2835(m, l3, l1+l2<<2, b+56, O, b+52, l2, L, bu+11184, O)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bv < O {
		goto N
	}
	if l2 != 0 {
		k = n
		goto j
	}
	if n != 0 {
		k = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 11184
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 122704
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, z+122245, b+32)
	a = m.M
	goto d
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto t
c:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if aV != 0 {
		goto S
	}
	c = 0
T:
	bT = m.G51
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = m.G17
	if c == r {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	if c == j {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if -1 < bW {
		goto B
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if bX&64 == 0 {
		goto B
	}
	if r == 0 {
		goto U
	}
	x = 1
	if c == r {
		g = x
		goto a
	}
	if c == j {
		g = x
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if V != 0 {
		goto V
	}
	W = c
W:
	if W == 0 {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if aW != r {
		W = aW
		goto W
	}
	g = x
a:
	G = g
l:
	a5 = G
Y:
	if a5 == 0 {
		goto Z
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = a6
	if H == a6 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	b3 = m.G21
	a9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < a9 {
		goto aa
	}
	b4 = m.G21
	*(*int32)(unsafe.Add(a, uint32(b4))) = a9 + 1
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+92))
	I = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = C
	if I == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	b5 = m.G21
	if e == 0 {
		h = b5
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = m.G21
	if 1073741823 < bf {
		h = b6
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	b7 = m.G21
	if bg != 0 {
		h = b7
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b8 = m.G21
	h = b8
	goto b
F:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto ab
	}
	bH = m.G13
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ap, bI)
	a = m.M
	if bJ == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aq = Fn2728(m, S)
	a = m.M
	if aq == 0 {
		goto c
	}
	f = aq
	goto v
x:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if i == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
H:
	bP = m.Env.PyObject_GetAttr(m, i, av)
	a = m.M
	s = bP
	goto I
J:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
ad:
	T = 2
	U = b + 56
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = T
	E = U
	l = v
	q = u
	goto f
S:
	bS = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	c = bS
	goto T
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = C
	if J == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bo = m.G1
	Fn2709(m, bo+11171, 946, bo+4148)
	a = m.M
	h = 0
	goto b
B:
	b1 = m.Env.PyErr_GivenExceptionMatches(m, c, r)
	a = m.M
	if b1 != 0 {
		goto k
	}
	b2 = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	a5 = b2
	goto Y
U:
	a0 = 1
	if c == j {
		g = a0
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ab == 0 {
		goto ae
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if 1 <= a1 {
		goto af
	}
	G = 0
	goto l
X:
	bY = m.G15
	if r == bY {
		g = x
		goto a
	}
	aa = c
ag:
	if aa == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aZ != j {
		aa = aZ
		goto ag
	}
	g = x
	goto a
V:
	aX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if !(1 <= aX) {
		G = 0
		goto l
	}
	X = V + 16
	Y = aX + -1
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = base.B2i32(aY == r) | base.B2i32(aY == j)
	if Z != 0 {
		g = Z
		goto a
	}
	if Y != 0 {
		X = X + 4
		Y = Y + -1
		goto ai
	}
	g = Z
	goto a
ah:
	bZ = m.G15
	G = base.B2i32(j == bZ)
	goto l
ae:
	ae = c
aj:
	if ae == 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if a4 != j {
		ae = a4
		goto aj
	}
	g = a0
	goto a
af:
	ac = ab + 16
	ad = a1 + -1
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a3 = base.B2i32(a2 == j)
	if a2 == j {
		g = a3
		goto a
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad + -1
		goto al
	}
	g = a3
	goto a
ak:
	b0 = m.G15
	g = base.B2i32(j == b0)
	goto a
}
func Fn3019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, b, T, a9, r, U, B, V, C, W, D, ba, bb, E, X, F int32
	var Y, s, bc, bd, be, G, bf, bg, Z, H, I, aa, bh, ab, ac, J int32
	var i, j, bi, bj, bk, bl, ad, bm, ae, bn, af, K, bo, ag, bp, bq int32
	var c, ah, ai, L, br, aj, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, t, ak, al, bD, bE, g, N, am, an, ao, ap, bF, O, bG, k int32
	var aq, ar, bH, bI, bJ, as, f, P, bK, bL, l, bM, bN, Q, R, at int32
	var au, av, aw, n, ax, ay, bO, az, o, u, aA, aB, aC, aD, aE, aF int32
	var p, aG, aH, aI, aJ, aK, aL, aM, S, aN, aO, aP, aQ, aR, d, e int32
	var h, v, aS, aT, aU, aV, aW, aX, aY, w, aZ, a0, x, a1, a2, q int32
	var y, bP, bQ, bR, z, a3, a4, A, a5, a6, a7 int32
	var bS int64
	_, _ = be, bR
	a8 = m.G0
	b = a8 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	bS = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto m
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 45399
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27185
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, s+122245, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	a7 = m.G1
	Fn2709(m, a7+45386, 1433, a7+4148)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 45399
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27185
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, y+122245, b+32)
	a = m.M
	goto c
C:
	q = i + 2
	goto b
D:
	q = i + 3
	goto b
f:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	bn = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[49])))
	K = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ag == ae {
		goto E
	}
	bp = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, K, af)
	a = m.M
	c = bp
F:
	ah = 1439
	ai = 0
	if c != 0 {
		goto G
	}
	d = ai
	e = 0
	h = ah
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if v == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	if d == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aW = m.G1
	Fn2709(m, aW+45386, h, aW+4148)
	a = m.M
	if e == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
o:
	Z = (2 - l2) & 3
	if Z == 0 {
		J = l2
		goto H
	}
	H = l2
	I = b + 80 + l2<<2
	aa = Z
I:
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if bh == 0 {
		q = H
		goto b
	}
	ab = H + 1
	ac = aa + -1
	if ac != 0 {
		H = ab
		I = I + 4
		aa = ac
		goto I
	}
	J = ab
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = J
	j = b + 80 + J<<2
J:
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if bi == 0 {
		q = i
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bj != 0 {
		goto K
	}
	q = i + 1
	goto b
z:
	G = 0
	bf = m.G1
	bg = Fn2835(m, l3, U, b+64, G, b+80, l2, r, bf+45399, G)
	a = m.M
	if bg < G {
		goto c
	}
	goto o
m:
	if l2 != 2 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto f
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = 0
	ba = m.G1
	bb = Fn2835(m, l3, U, b+64, D, b+80, l2, r, ba+45399, D)
	a = m.M
	if bb < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
K:
	bk = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bk == 0 {
		goto C
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bl == 0 {
		goto D
	}
	ad = i + 4
	if ad != 2 {
		i = ad
		j = j + 16
		goto J
	}
	goto f
E:
	bq = m.Env.PyObject_GetAttr(m, K, af)
	a = m.M
	c = bq
	goto F
G:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G26
	if L != br {
		goto P
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
R:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[50])))
	g = Fn2919(m, b+92, bE)
	a = m.M
	if g != 0 {
		goto S
	}
	d = ai
	e = 0
	h = ah
	goto a
q:
	d = 0
	e = g
	h = 1440
	goto a
r:
	d = 0
	e = aQ
	h = aR
	goto a
s:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aQ = aO
	aR = aP
	goto r
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ < 1073741824 {
		goto U
	}
	aK = m.G1
	Fn2709(m, aK+45386, 1439, aK+4148)
	a = m.M
	goto g
P:
	bs = m.G24
	if L != bs {
		goto V
	}
	bt = m.G24
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+44))
	bv = m.T0[bu].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = bv
t:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	if t == 0 {
		goto T
	}
	goto R
V:
	bw = m.G25
	if L == bw {
		bx = m.G25
		by = *(*int32)(unsafe.Add(a, uint32(bx)+44))
		bz = m.T0[by].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = bz
		goto t
	}
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[51])))
	bC = m.Env.PyObject_Format(m, c, bB)
	a = m.M
	t = bC
	goto t
S:
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	ap = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[41])))
	O = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[52])))
	bG = *(*int32)(unsafe.Add(a, uint32(O)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bF, O, bG)
	a = m.M
	if k == ao {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		f = k
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aq + 1
	f = k
v:
	P = 1440
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[53])))
	l = m.Env.PyUnicode_Concat(m, g, bL)
	a = m.M
	if l == 0 {
		d = f
		e = g
		h = P
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bN = m.G27
	if bM == bN {
		goto X
	}
	n = f
	ax = b + 68
	ay = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	az = 0
	o = Fn2720(m, n, ax, ay, az)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if u == az {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if o == 0 {
		aQ = g
		aR = P
		goto r
	}
	p = 0
	Fn2757(m, o, p, p, p)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		d = p
		e = g
		h = P
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	aI = 1440
	if aH == 0 {
		aN = o
		aO = g
		aP = aI
		goto s
	}
	d = p
	e = g
	h = aI
	goto a
W:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto Z
	}
	bH = m.G13
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ar, bI)
	a = m.M
	if bJ == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	as = Fn2728(m, O)
	a = m.M
	if as == 0 {
		goto q
	}
	f = as
	goto v
X:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
aa:
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
ab:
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
	n = R
	ax = b + 64
	ay = 2
	goto Y
U:
	aL = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	aM = 1439
	S = 0
	if aL != 0 {
		d = S
		e = S
		h = aM
		goto a
	}
	aN = c
	aO = S
	aP = aM
	goto s
}
func Fn3651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aZ, b, a0, z, A, J, a1, a2, i, t, a3, a4, a5, u, K int32
	var d, L, a6, B, a7, k, N, v, a8, a9, ba, O, P, Q, bb, bc int32
	var bd, R, f, S, T, be, bf, U, l, V, W, bg, bh, C, D, X int32
	var Y, Z, aa, n, ab, j, ac, bi, bj, c, ad, ae, af, ag, ah, ai int32
	var aj, bk, bl, ak, bm, E, al, am, F, bn, bo, bp, bq, an, br, bs int32
	var bt, G, ao, ap, H, o, aq, ar, e, as, at, bu, au, p, bv, bw int32
	var av, aw, ax, ay, az, aA, bx, aB, by, bz, bA, aC, w, q, aD, aE int32
	var aF, aG, aH, h, aI, bB, bC, x, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var r, aR, aS, aT, aU, aV, g, y, aW, aX, aY, s int32
	var bD int64
	_, _, _, _, _ = a5, ba, bq, bt, bA
	I = 0
	aZ = m.G0
	b = aZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	a0 = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bD
	if l3 == I {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 112867
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + 122704
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+122245, b+48)
	a = m.M
a:
	aY = m.G1
	Fn3370(m, aY+112849, 1684, aY+3301)
	a = m.M
	s = 0
e:
	m.G0 = b + 128
	return s
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		s = g
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		s = g
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		s = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = g
	goto e
f:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aV = m.G1
	Fn3370(m, aV+112849, 1685, aV+3301)
	a = m.M
	g = 0
	goto b
c:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	x = m.Env.PyObject_VectorcallMethod(m, bC, b+112, int32(-2147483646), int32(0))
	a = m.M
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
	if x == 0 {
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	aN = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		r = aN
		goto p
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	r = aP
p:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		g = r
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		g = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = r
	goto b
q:
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if q == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aH = m.G1
	Fn3370(m, aH+112849, 1685, aH+3301)
	a = m.M
	g = 0
	goto b
d:
	aC = m.G1
	Fn3370(m, aC+112849, 1685, aC+3301)
	a = m.M
	g = 0
	goto b
h:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
G:
	T = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	U = 0
	l = m.Env.PyObject_VectorcallMethod(m, bf, b+112, int32(-2147483646), U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if l == 0 {
		w = f
		q = U
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = m.G27
	if bg == bh {
		goto H
	}
	n = f
	ab = b + 116
	j = 0
	ac = -2147483646
I:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	c = Fn3379(m, n, ab, ac)
	a = m.M
	if j == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if c == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = m.G29
	if aj == bk {
		goto J
	}
	bl = m.G28
	if aj != bl {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ak != 1 {
		F = ak
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(bm)))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if al <= 1073741823 {
		ap = al
		H = E
		goto w
	}
	o = E
x:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		h = o
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar == 0 {
		ax = o
		ay = c
		goto y
	}
	h = o
	goto c
L:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto M
	}
	bb = m.G13
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, Q, bc)
	a = m.M
	if bd == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	R = Fn3383(m, B)
	a = m.M
	if R == 0 {
		goto d
	}
	f = R
	goto h
N:
	if i == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	L = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[55])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[56])))
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a6, B, a7)
	a = m.M
	if k == 0 {
		goto L
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		f = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	f = k
	goto h
k:
	if l2 != 1 {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	d = u
	goto j
l:
	a1 = m.G1
	a2 = Fn3462(m, l3, l1+l2<<2, b+112, b+108, l2, z, a1+112867)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a2 < 0 {
		goto N
	}
	if l2 != 0 {
		d = i
		goto j
	}
	if i != 0 {
		d = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t + 112867
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t + 122704
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+122245, b+80)
	a = m.M
	goto a
C:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto l
H:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
R:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto z
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	n = C
	ab = b + 112
	j = D
	ac = 3
	goto I
S:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto A
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	bx = Fn3511(m)
	a = m.M
	if bx != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 27185
	by = m.G17
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, aB+52540, b+32)
	a = m.M
	goto d
y:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	h = ax
	goto c
K:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto B
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	p = m.T0[au].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if p == 0 {
		goto S
	}
	bv = m.T0[au].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bw = Fn3516(m, bv, 1)
	a = m.M
	if bw < 0 {
		w = p
		q = e
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		h = p
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		h = p
		goto c
	}
	ax = p
	ay = e
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(H))) = ap + 1
	o = H
	goto x
T:
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= ao {
		o = G
		goto x
	}
	ap = ao
	H = G
	goto w
v:
	if F < 2 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	bn = m.G1
	bo = m.G17
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, bn+122329, b)
	a = m.M
	goto f
J:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am == 1 {
		goto T
	}
	F = am
	goto v
U:
	if F < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an + 27185
	br = m.G17
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, an+52540, b+16)
	a = m.M
	goto f
F:
	aQ = m.G1
	Fn3370(m, aQ+112849, 1686, aQ+3301)
	a = m.M
	r = 0
	goto p
}
func Fn3652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aZ, b, a0, z, A, J, a1, a2, i, t, a3, a4, a5, u, K int32
	var d, L, a6, B, a7, k, N, v, a8, a9, ba, O, P, Q, bb, bc int32
	var bd, R, f, S, T, be, bf, U, l, V, W, bg, bh, C, D, X int32
	var Y, Z, aa, n, ab, j, ac, bi, bj, c, ad, ae, af, ag, ah, ai int32
	var aj, bk, bl, ak, bm, E, al, am, F, bn, bo, bp, bq, an, br, bs int32
	var bt, G, ao, ap, H, o, aq, ar, e, as, at, bu, au, p, bv, bw int32
	var av, aw, ax, ay, az, aA, bx, aB, by, bz, bA, aC, w, q, aD, aE int32
	var aF, aG, aH, h, aI, bB, bC, x, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var r, aR, aS, aT, aU, aV, g, y, aW, aX, aY, s int32
	var bD int64
	_, _, _, _, _ = a5, ba, bq, bt, bA
	I = 0
	aZ = m.G0
	b = aZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	a0 = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bD
	if l3 == I {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 111040
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + 122704
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+122245, b+48)
	a = m.M
a:
	aY = m.G1
	Fn3370(m, aY+111022, 1689, aY+3301)
	a = m.M
	s = 0
e:
	m.G0 = b + 128
	return s
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		s = g
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		s = g
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		s = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = g
	goto e
f:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aV = m.G1
	Fn3370(m, aV+111022, 1690, aV+3301)
	a = m.M
	g = 0
	goto b
c:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	x = m.Env.PyObject_VectorcallMethod(m, bC, b+112, int32(-2147483646), int32(0))
	a = m.M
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
	if x == 0 {
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	aN = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		r = aN
		goto p
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	r = aP
p:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		g = r
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		g = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = r
	goto b
q:
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if q == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aH = m.G1
	Fn3370(m, aH+111022, 1690, aH+3301)
	a = m.M
	g = 0
	goto b
d:
	aC = m.G1
	Fn3370(m, aC+111022, 1690, aC+3301)
	a = m.M
	g = 0
	goto b
h:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
G:
	T = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	U = 0
	l = m.Env.PyObject_VectorcallMethod(m, bf, b+112, int32(-2147483646), U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if l == 0 {
		w = f
		q = U
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = m.G27
	if bg == bh {
		goto H
	}
	n = f
	ab = b + 116
	j = 0
	ac = -2147483646
I:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	c = Fn3379(m, n, ab, ac)
	a = m.M
	if j == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if c == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = m.G29
	if aj == bk {
		goto J
	}
	bl = m.G28
	if aj != bl {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ak != 1 {
		F = ak
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(bm)))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if al <= 1073741823 {
		ap = al
		H = E
		goto w
	}
	o = E
x:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		h = o
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar == 0 {
		ax = o
		ay = c
		goto y
	}
	h = o
	goto c
L:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto M
	}
	bb = m.G13
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, Q, bc)
	a = m.M
	if bd == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	R = Fn3383(m, B)
	a = m.M
	if R == 0 {
		goto d
	}
	f = R
	goto h
N:
	if i == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	L = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[55])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[56])))
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a6, B, a7)
	a = m.M
	if k == 0 {
		goto L
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		f = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	f = k
	goto h
k:
	if l2 != 1 {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	d = u
	goto j
l:
	a1 = m.G1
	a2 = Fn3462(m, l3, l1+l2<<2, b+112, b+108, l2, z, a1+111040)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a2 < 0 {
		goto N
	}
	if l2 != 0 {
		d = i
		goto j
	}
	if i != 0 {
		d = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t + 111040
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t + 122704
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+122245, b+80)
	a = m.M
	goto a
C:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto l
H:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
R:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto z
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	n = C
	ab = b + 112
	j = D
	ac = 3
	goto I
S:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto A
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	bx = Fn3511(m)
	a = m.M
	if bx != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 27185
	by = m.G17
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, aB+52540, b+32)
	a = m.M
	goto d
y:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	h = ax
	goto c
K:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto B
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	p = m.T0[au].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if p == 0 {
		goto S
	}
	bv = m.T0[au].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bw = Fn3516(m, bv, 1)
	a = m.M
	if bw < 0 {
		w = p
		q = e
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		h = p
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		h = p
		goto c
	}
	ax = p
	ay = e
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(H))) = ap + 1
	o = H
	goto x
T:
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= ao {
		o = G
		goto x
	}
	ap = ao
	H = G
	goto w
v:
	if F < 2 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	bn = m.G1
	bo = m.G17
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, bn+122329, b)
	a = m.M
	goto f
J:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am == 1 {
		goto T
	}
	F = am
	goto v
U:
	if F < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an + 27185
	br = m.G17
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, an+52540, b+16)
	a = m.M
	goto f
F:
	aQ = m.G1
	Fn3370(m, aQ+111022, 1691, aQ+3301)
	a = m.M
	r = 0
	goto p
}
func Fn4419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aS, b, aT, C, D, K, aU, aV, h, u, aW, aX, aY, v, L int32
	var d, N, aZ, E, a0, o, O, w, a1, a2, a3, P, Q, R, a4, a5 int32
	var a6, S, T, e, a7, a8, x, i, U, V, W, X, a9, ba, Y, bb int32
	var F, bc, Z, j, p, q, aa, ab, ac, l, ad, ae, af, ag, ah, ai int32
	var bd, be, aj, ak, al, am, bf, G, bg, r, an, ao, bh, bi, bj, ap int32
	var aq, ar, y, as, at, au, g, bk, bl, H, I, av, aw, ax, ay, s int32
	var az, n, aA, f, aB, aC, aD, aE, bm, bn, bo, bp, aF, aG, aH, aI int32
	var bq, br, aJ, aK, z, A, aL, aM, aN, aO, c, aP, k, B, aQ, aR int32
	var t int32
	var bs int64
	_, _ = aY, a3
	J = 0
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	aT = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == J {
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
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 60389
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 122704
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, w+122245, b)
	a = m.M
b:
	T = m.G1
	Fn4266(m, T+60358, 762, T+1361)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		t = k
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		t = k
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		t = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = k
	goto c
a:
	aP = m.G1
	Fn4266(m, aP+60358, c, aP+1361)
	a = m.M
	k = 0
	goto d
e:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a8 = m.G27
	if a7 != a8 {
		goto C
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
D:
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = V + 1
E:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	a9 = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	ba = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[66])))
	if Y == 0 {
		goto F
	}
	j = Y
	p = x
	q = i
	aa = b + 64
	ab = 2
G:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ac + 1
H:
	l = m.Env.PyObject_Vectorcall(m, p, aa, ab, j)
	a = m.M
	if q == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if l != 0 {
		goto I
	}
	c = 772
	goto a
J:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto o
	}
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, R, a5)
	a = m.M
	if a6 != 0 {
		goto K
	}
	c = 772
	goto a
L:
	if h == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
g:
	N = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[64])))
	E = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[65])))
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, E, a0)
	a = m.M
	if o == 0 {
		goto J
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		e = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = O + 1
	e = o
	goto e
j:
	if l2 != 1 {
		goto B
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	d = v
	goto g
k:
	aU = m.G1
	aV = Fn4368(m, l3, l1+l2<<2, b+64, b+60, l2, C, aU+60389)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aV < 0 {
		goto L
	}
	if l2 != 0 {
		d = h
		goto g
	}
	if h != 0 {
		d = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 60389
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 122704
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, u+122245, b+32)
	a = m.M
	goto b
A:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto k
o:
	S = Fn4269(m, E)
	a = m.M
	if S != 0 {
		e = S
		goto e
	}
	c = 772
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
p:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	c = aN
	goto a
q:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		c = z
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		c = z
		goto a
	}
	aN = z
	aO = A
	goto p
r:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		k = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aK + 1
	k = d
	goto d
h:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bl = m.G27
	if bk == bl {
		goto O
	}
	s = g
	az = b + 68
	n = 0
	aA = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	f = Fn4260(m, s, az, aA)
	a = m.M
	if n == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if f != 0 {
		goto Q
	}
	c = 773
	goto a
t:
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if as <= 1073741823 {
		goto R
	}
	c = 772
	goto a
F:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	y = x
	goto t
C:
	bb = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	bc = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[66])))
	if Z == F {
		y = e
		goto t
	}
	j = Z
	p = e
	q = F
	aa = b + 68
	ab = -2147483647
	goto G
I:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[67])))
	aj = m.Env.PyObject_IsInstance(m, l, be)
	a = m.M
	if aj == -1 {
		z = 771
		A = l
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto v
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if aj != 0 {
		goto r
	}
	am = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[64])))
	G = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[68])))
	bg = *(*int32)(unsafe.Add(a, uint32(G)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bf, G, bg)
	a = m.M
	if r == 0 {
		goto S
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		g = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	g = r
	goto h
S:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto w
	}
	bh = m.G13
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_GivenExceptionMatches(m, ao, bi)
	a = m.M
	if bj != 0 {
		goto T
	}
	c = 773
	goto a
w:
	ap = Fn4269(m, G)
	a = m.M
	if ap != 0 {
		g = ap
		goto h
	}
	c = 773
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
R:
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = at
	au = 772
	if at != 0 {
		c = au
		goto a
	}
	aN = au
	aO = y
	goto p
O:
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = av + 1
U:
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aw {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aw + 1
V:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	s = H
	az = b + 64
	n = I
	aA = 2
	goto P
Q:
	bm = m.G22
	if f == bm {
		goto y
	}
	bn = m.G21
	if f == bn {
		goto y
	}
	bo = m.G5
	if f != bo {
		goto W
	}
y:
	bp = m.G22
	aG = base.B2i32(f == bp)
X:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if aG == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[67])))
	aJ = Fn4260(m, br, b+68, -2147483647)
	a = m.M
	if aJ != 0 {
		k = aJ
		goto d
	}
	c = 774
	goto a
W:
	aF = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aF {
		aG = aF
		goto X
	}
	z = 773
	A = f
	goto q
}
func Fn6072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a5, b, a6, H, I, Y, a7, a8, o, y, a9, ba, bb, z, Z int32
	var J, K, bc, bd, be, bf, aa, bg, ab, bh, A, bi, bj, bk, ac, ad int32
	var f, ae, L, bl, bm, af, B, c, ag, p, bn, N, q, bo, ah, O int32
	var ai, P, aj, bp, u, j, k, ak, bq, Q, br, v, al, am, bs, bt int32
	var bu, an, R, S, l, bv, ao, bw, ap, bx, by, e, aq, ar, as, at int32
	var au, av, aw, bz, bA, bB, bC, d, ax, ay, bD, az, bE, aA, bF, bG int32
	var r, aB, aC, aD, C, T, aE, aF, aG, aH, aI, aJ, w, aK, bH, bI int32
	var bJ, bK, aL, aM, s, aN, aO, U, aP, aQ, V, aR, aS, D, aT, aU int32
	var g, n, E, aV, aW, F, aX, aY, aZ, W, h, i, a0, a1, t, G int32
	var a2, a3, a4, x int32
	var bL int64
	_, _ = bb, bk
	X = 0
	a5 = m.G0
	b = a5 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	a6 = m.G1
	bL = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	if l3 == X {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto c
	}
	if H == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 56366
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 122704
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, A+122245, b)
	a = m.M
c:
	a4 = m.G1
	Fn5991(m, a4+56330, 50, a4+1799)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		x = t
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		x = t
		goto e
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		x = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = t
	goto e
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		t = i
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		t = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = i
	goto f
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if F == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	aZ = m.G1
	Fn5991(m, aZ+56330, n, aZ+1799)
	a = m.M
	W = 0
	if g == W {
		t = W
		goto f
	}
	h = g
	i = W
	goto b
d:
	Fn5973(m, w)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	bH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5973(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bI = m.G39
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = Fn6074(m, p, bJ)
	a = m.M
	if bK != 0 {
		goto B
	}
	Fn6075(m, p, j, u, k)
	a = m.M
	g = c
	n = 59
	goto a
o:
	bv = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[70])))
	bw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ap == 0 {
		goto C
	}
	bx = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l, ao)
	a = m.M
	e = bx
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if e == 0 {
		w = l
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+52))
	av = *(*int32)(unsafe.Add(a, uint32(at)+56))
	if av == as {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw == 0 {
		goto q
	}
	bz = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	d = bz
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	if d != 0 {
		goto E
	}
	w = 0
	goto d
F:
	g = f
	n = 57
	goto a
s:
	if ag == 0 {
		goto G
	}
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(p)+92))
	N = bn
H:
	q = *(*int32)(unsafe.Add(a, uint32(N)))
	if q == 0 {
		goto I
	}
	bo = m.G5
	if q != bo {
		goto J
	}
I:
	ah = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ah != 0 {
		N = ah
		goto H
	}
	O = 0
	u = O
	j = O
	k = O
K:
	ak = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[71])))
	Q = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[72])))
	br = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bq, Q, br)
	a = m.M
	if v == 0 {
		goto L
	}
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = al + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	l = v
	goto o
N:
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	if f != 0 {
		goto O
	}
	g = K
	n = 56
	goto a
P:
	if o == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
i:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[73])))
	be = m.Env.PyObject_GetOptionalAttr(m, J, bd, b+56)
	a = m.M
	if be != 0 {
		goto N
	}
	bf = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < aa {
		goto Q
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = aa + 1
Q:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	bh = m.G5
	c = bh
	ag = ab
	goto s
m:
	if l2 != 1 {
		goto A
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	J = z
	goto i
n:
	a7 = m.G1
	a8 = Fn6073(m, l3, l1+l2<<2, b+56, b+64, l2, H, a7+56366)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a8 < 0 {
		goto P
	}
	if l2 != 0 {
		J = o
		goto i
	}
	if o != 0 {
		J = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 56366
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 122704
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+122245, b+32)
	a = m.M
	goto c
z:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	goto n
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ae = m.G22
	L = base.B2i32(f == ae)
	if f == ae {
		B = L
		goto j
	}
	bl = m.G21
	if f == bl {
		B = L
		goto j
	}
	bm = m.G5
	if f == bm {
		B = L
		goto j
	}
	af = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if af < 0 {
		goto F
	}
	B = af
j:
	c = f
	ag = B
	goto s
G:
	S = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	if S != 0 {
		goto T
	}
	g = c
	n = 63
	goto a
J:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ai + 1
U:
	P = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
V:
	bp = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	u = q
	j = P
	k = bp
	goto K
L:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto t
	}
	bs = m.G13
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, am, bt)
	a = m.M
	if bu != 0 {
		goto W
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	w = an
	goto d
t:
	R = Fn5993(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	if R != 0 {
		l = R
		goto o
	}
	w = 0
	goto d
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	h = c
	i = S
	goto b
C:
	by = m.Env.PyObject_GetAttr(m, l, ao)
	a = m.M
	e = by
	goto D
q:
	if au == 0 {
		goto X
	}
	bA = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if bA != 0 {
		bB = Fn5994(m, e, c)
		a = m.M
		d = bB
		goto r
	}
X:
	bC = Fn5995(m, e, c)
	a = m.M
	d = bC
	goto r
E:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	bD = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[74])))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aA == 0 {
		goto Y
	}
	bF = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, az)
	a = m.M
	r = bF
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	if r == 0 {
		w = d
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(p)+92))
	C = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = u
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	if C == T {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if k == 0 {
		h = c
		i = r
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		h = c
		i = r
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		h = c
		i = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = c
	i = r
	goto b
Y:
	bG = m.Env.PyObject_GetAttr(m, d, az)
	a = m.M
	r = bG
	goto Z
B:
	aL = m.G1
	Fn5991(m, aL+56330, 59, aL+1799)
	a = m.M
	Fn6076(m, p, b+72, b+76, b+68)
	a = m.M
	aM = m.Env.PyDict_New(m)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aM == 0 {
		goto aa
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn6075(m, p, j, u, k)
	a = m.M
	h = c
	i = aM
	goto b
aa:
	Fn6075(m, p, j, u, k)
	a = m.M
	D = 62
	if s == 0 {
		g = c
		n = D
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		g = c
		n = D
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	if aU != 0 {
		g = c
		n = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = c
	n = D
	goto a
}
func Fn6251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bJ, d, b, bK, bL, am, bM, bN, bO, r, an, ao, bP, bQ, e, ap int32
	var aq, ar, bR, bS, as, at, au, H, bT, av, bU, I, J, K, V, aw int32
	var ax, ay, az, aA, aB, bV, bW, A, s, h, t, i, bX, bY, aC, bZ int32
	var W, aD, X, aE, Y, aF, Z, aG, aH, b0, b1, b2, u, aI, aJ, aK int32
	var aL, aM, aa, c, ab, g, aN, b3, b4, aO, aP, L, aQ, b5, aR, ac int32
	var aS, aT, B, b6, b7, b8, b9, aU, aV, ca, cb, cc, N, aW, ad, aX int32
	var aY, ae, aZ, C, D, a0, a1, f, a2, a3, cd, af, j, E, ce, cf int32
	var a4, a5, a6, a7, a8, F, G, O, a9, ba, P, bb, bc, cg, ch, ag int32
	var bd, ci, be, Q, bf, bg, R, ah, bh, cj, bi, ai, bj, ck, bk, S int32
	var bl, bm, bn, bo, bp, bq, br, cl, bs, bt, cm, cn, co, k, l, aj int32
	var ak, bu, bv, n, o, p, bw, bx, by, bz, v, w, x, y, z, bA int32
	var bB, bC, bD, bE, bF, bG, bH, q, al, cp, bI, T, U int32
	_, _, _ = b9, cc, co
	bJ = m.G0
	d = bJ - 48
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bK {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
		U = 0
	}
h:
	m.G0 = d + 48
	return U
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6139(m, l0)
	a = m.M
	U = T
	goto h
a:
	al = 0
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cp == al {
		T = al
		goto d
	}
	bI = m.G1
	Fn6240(m)
	a = m.M
	Fn6125(m, bI+96494, q, bI+2338)
	a = m.M
	T = al
	goto d
i:
	if w == 0 {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto j
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	if bB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	if x == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if z == 0 {
		q = v
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		q = v
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bH
	if bH != 0 {
		q = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = v
	goto a
q:
	v = bw
	w = bx
	x = by
	y = bz
	z = 0
	goto i
b:
	bw = n
	bx = o
	by = p
	bz = 0
	goto q
c:
	aj = 77
	ak = 0
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		n = aj
		o = l
		p = ak
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		n = aj
		o = l
		p = ak
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = aj
	o = l
	p = ak
	goto b
r:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = m.G29
	if aN == b3 {
		goto J
	}
	b4 = m.G28
	if aN != b4 {
		goto K
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO != 2 {
		B = aO
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aQ {
		aR = aP
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = b5
L:
	ac = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aS <= 1073741823 {
		aY = L
		ae = ac
		aZ = aS
		goto t
	}
	C = L
	D = ac
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		F = C
		G = D
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 == 0 {
		a6 = c
		a7 = C
		a8 = D
		goto v
	}
	F = C
	G = D
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	if O == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	if P == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ch = m.G5
	if cg != ch {
		goto M
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bd {
		be = ag
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bd + 1
	ci = *(*int32)(unsafe.Add(a, uint32(b)+8))
	be = ci
N:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bf {
		goto o
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bg
	if bg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	U = be
	goto h
f:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		T = aK
		goto d
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	T = aM
	goto d
O:
	aG = m.T0[s].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aG != 0 {
		aa = A
		c = aG
		ab = s
		g = h
		goto r
	}
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		u = h
		goto f
	}
	b0 = m.G18
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = Fn6151(m, aH, b1)
	a = m.M
	if b2 != 0 {
		goto P
	}
	n = 77
	o = h
	p = 0
	goto b
x:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bY = m.G28
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bX != bY {
		goto Q
	}
	if aC <= t {
		u = i
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	W = *(*int32)(unsafe.Add(a, uint32(bZ+t<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if aD < 1073741824 {
		Y = W
		aF = aD
		goto y
	}
	Z = W
z:
	aa = t + 1
	c = Z
	ab = 0
	g = i
	goto r
g:
	if s != 0 {
		goto O
	}
	t = A
	i = h
	goto x
A:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = bW
	s = bV
	h = aB
	goto g
I:
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	if l2 != 0 {
		aB = az
		goto A
	}
	n = 81
	o = az
	p = aA
	goto b
H:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	if l2 != 0 {
		aB = ax
		goto A
	}
	n = 79
	o = ax
	p = ay
	goto b
G:
	bL = m.G5
	if l2 == bL {
		goto R
	}
	am = 75
	if l2 == 0 {
		q = am
		goto a
	}
	bM = m.G1
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.Env.PyErr_SetString(m, bO, bM+36199)
	a = m.M
	q = am
	goto a
R:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
S:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ao
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = r
	e = m.Env.PyObject_VectorcallMethod(m, bQ, d+40, int32(-2147483647), ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto B
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	if e == 0 {
		q = 77
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bR = m.G28
	if ar == bR {
		goto T
	}
	bS = m.G29
	if ar != bS {
		goto U
	}
T:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as <= 1073741823 {
		goto V
	}
	t = 0
	i = e
	goto x
C:
	if 1073741823 < V {
		A = I
		s = J
		h = K
		goto g
	}
	aw = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		A = I
		s = J
		h = K
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	A = I
	s = J
	h = K
	goto g
U:
	H = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if H != 0 {
		goto W
	}
	k = e
	l = 0
	goto c
V:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	au = 0
	I = au
	J = au
	K = e
	V = at
	goto C
W:
	bT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bT)+112))
	if av == 0 {
		k = e
		l = H
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	I = -1
	J = av
	K = H
	V = bU
	goto C
y:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
	Z = Y
	goto z
Q:
	if aC <= t {
		u = i
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(i+t<<2+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aE {
		Z = X
		goto z
	}
	Y = X
	aF = aE
	goto y
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	u = h
	goto f
D:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bq = 77
	br = 0
	cl = Fn6239(m)
	a = m.M
	if cl != 0 {
		bw = bq
		bx = g
		by = j
		bz = br
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bn
	bs = m.G1
	if j != 0 {
		goto X
	}
	bt = 27185
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bs + bt
	cm = m.G17
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, bs+52540, d+32)
	a = m.M
	v = bq
	w = g
	x = j
	y = br
	z = 0
	goto i
v:
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	F = a7
	G = a8
	goto e
K:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f == 0 {
		k = c
		l = g
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	af = *(*int32)(unsafe.Add(a, uint32(cd)+112))
	j = m.T0[af].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if j != 0 {
		goto Z
	}
	bn = 0
	goto D
t:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aZ + 1
	C = aY
	D = ae
	goto u
aa:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
ab:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741824 <= aX {
		C = N
		D = ad
		goto u
	}
	aY = N
	ae = ad
	aZ = aX
	goto t
s:
	if B < 3 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	b6 = m.G1
	b7 = m.G17
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, b6+122329, d)
	a = m.M
	k = c
	l = g
	goto c
J:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aT == 2 {
		goto aa
	}
	B = aT
	goto s
ac:
	if B < 0 {
		k = c
		l = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	aU = m.G1
	if B != 0 {
		goto ad
	}
	aV = 27185
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aU + aV
	ca = m.G17
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, aU+52540, d+16)
	a = m.M
	k = c
	l = g
	goto c
ad:
	aV = 122704
	goto ae
Z:
	E = m.T0[af].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if E == 0 {
		bn = 1
		goto D
	}
	ce = m.T0[af].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cf = Fn6238(m, ce)
	a = m.M
	if !(0 <= cf) {
		v = 77
		w = g
		x = j
		y = E
		z = f
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		F = j
		G = E
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		F = j
		G = E
		goto e
	}
	a6 = f
	a7 = j
	a8 = E
	goto v
M:
	R = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if R == 0 {
		n = 81
		o = g
		p = 0
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bh {
		bi = ah
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bh + 1
	cj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bi = cj
af:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bi
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bj {
		bk = ai
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bj + 1
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bk = ck
ag:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	U = R
	goto h
X:
	bt = 122704
	goto Y
}
func Fn7434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a7, b, H, a8, a9, ba, T, bb, p, U, bc, bd, c, u, V, W int32
	var X, be, bf, v, w, Y, Z, I, J, aa, ab, z, h, A, i, ac int32
	var f, ad, ae, af, ag, bg, bh, bi, bj, ah, ai, aj, ak, B, bk, bl int32
	var e, bm, al, bn, am, bo, bp, d, K, L, an, N, bq, ao, ap, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, C, bC, O, D, aq, g int32
	var ar, bD, bE, bF, as, q, at, au, bG, bH, P, Q, av, aw, ax, ay int32
	var az, E, r, aA, aB, bI, j, aC, x, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, R, aM, bJ, bK, bL, bM, aN, bN, aO, bO, bP, aP, aQ, k int32
	var l, n, s, F, aR, aS, aT, aU, aV, aW, aX, aY, aZ, o, a0, G int32
	var a1, a2, a3, a4, S, t, a5, a6, y int32
	_ = bL
	a7 = m.G0
	b = a7 - 32
	m.G0 = b
	H = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[77])))
	T = 1
	bb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[78])))
	p = Fn7361(m, ba, b+20, T, bb, T)
	a = m.M
	if p != 0 {
		goto z
	}
	U = m.G1
	Fn7373(m, U+41670, 1282, U+3081)
	a = m.M
	y = 0
b:
	m.G0 = b + 32
	return y
z:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[76])))
	c = Fn7362(m, p, bd)
	a = m.M
	if c != 0 {
		goto A
	}
	G = p
	a1 = 1282
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	a4 = m.G1
	Fn7373(m, a4+41670, a1, a4+3081)
	a = m.M
	S = 0
	if c == S {
		y = S
		goto b
	}
	t = S
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		y = t
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		y = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = t
	goto b
A:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	if u == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
C:
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = m.G27
	if be == bf {
		goto D
	}
	z = b + 24
	h = 0
	A = -2147483647
	i = c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	ac = 0
	f = Fn7371(m, i, z, A, ac)
	a = m.M
	if h == ac {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if f != 0 {
		goto E
	}
	o = 1284
a:
	a0 = m.G1
	Fn7373(m, a0+41670, o, a0+3081)
	a = m.M
o:
	t = 0
	goto c
D:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
F:
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
G:
	I = 2
	J = b + 20
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		z = J
		h = w
		A = I
		i = v
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		z = J
		h = w
		A = I
		i = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = J
	h = w
	A = I
	i = v
	goto e
E:
	bg = m.G22
	if f == bg {
		goto p
	}
	bh = m.G21
	if f == bh {
		goto p
	}
	bi = m.G5
	if f != bi {
		goto H
	}
p:
	bj = m.G22
	ai = base.B2i32(f == bj)
I:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if ai == 0 {
		goto J
	}
	B = 1285
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[80])))
	e = Fn7363(m, bl)
	a = m.M
	if e == 0 {
		o = B
		goto a
	}
	bm = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[81])))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if am == 0 {
		goto K
	}
	bo = m.T0[am].(func(*base.Module, int32, int32) int32)(m, l1, al)
	a = m.M
	d = bo
L:
	K = 0
	L = 1286
	if d != 0 {
		goto M
	}
	an = 0
	k = an
	l = an
	n = K
	s = e
	F = L
g:
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto r
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if n == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if k == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aZ = m.G1
	Fn7373(m, aZ+41670, F, aZ+3081)
	a = m.M
	goto o
H:
	ah = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ah {
		ai = ah
		goto I
	}
	G = f
	a1 = 1284
	goto B
N:
	k = q
	l = 0
	n = E
	s = r
	F = 1285
	goto g
J:
	R = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if R != 0 {
		goto O
	}
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 55852
	bJ = m.G11
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, aM+61685, b)
	a = m.M
	o = 1289
	goto a
K:
	bp = m.Env.PyObject_GetAttr(m, l1, al)
	a = m.M
	d = bp
	goto L
M:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bq = m.G26
	if N != bq {
		goto P
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao <= 1073741823 {
		goto Q
	}
	g = d
k:
	ar = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	bF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	q = Fn7435(m, b+20, bF+54, as<<25>>31+int32(uint32(as)>>2)&7)
	a = m.M
	if q != 0 {
		goto R
	}
	k = 0
	l = g
	n = K
	s = e
	F = L
	goto g
s:
	if 1073741823 < O {
		g = D
		goto k
	}
	aq = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		g = D
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = D
	goto k
P:
	br = m.G24
	if N != br {
		goto S
	}
	bs = m.G24
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+44))
	bu = m.T0[bt].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	C = bu
t:
	if C != 0 {
		goto T
	}
	k = d
	l = 0
	n = K
	s = e
	F = L
	goto g
Q:
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	O = ap
	D = d
	goto s
S:
	bv = m.G25
	if N == bv {
		bw = m.G25
		bx = *(*int32)(unsafe.Add(a, uint32(bw)+44))
		by = m.T0[bx].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		C = by
		goto t
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[84])))
	bB = m.Env.PyObject_Format(m, d, bA)
	a = m.M
	C = bB
	goto t
T:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	O = bC
	D = C
	goto s
R:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G27
	if bG == bH {
		goto U
	}
	az = b + 12
	E = 0
	r = e
	aA = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	aB = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bI
	j = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[86])))
	if j == 0 {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aC + 1
W:
	x = m.Env.PyObject_Vectorcall(m, r, az, aA, j)
	a = m.M
	Fn7354(m, E)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if x != 0 {
		goto X
	}
	aJ = m.G1
	Fn7373(m, aJ+41670, 1285, aJ+3081)
	a = m.M
	goto o
U:
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = av + 1
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	az = b + 8
	E = Q
	r = P
	aA = 2
	goto V
X:
	Fn7433(m, x)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		o = B
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		o = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = B
	goto a
O:
	bM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[79])))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(bN)+76))
	if aO == 0 {
		goto aa
	}
	bO = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, l1, aN, R)
	a = m.M
	aP = bO
ab:
	if 0 <= aP {
		goto ac
	}
	o = 1289
	goto a
aa:
	bP = m.Env.PyObject_SetAttr(m, l1, aN, R)
	a = m.M
	aP = bP
	goto ab
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aQ {
		t = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aQ + 1
	t = l1
	goto c
}
func Fn7757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, a7, b, aa, s, ab, E, ac, F, ad, G, ae, H, a8, a9, I int32
	var af, J, ag, K, ah, t, ba, bb, bc, L, bd, be, ai, aj, N, O int32
	var bf, P, Q, j, k, bg, bh, bi, bj, ak, bk, al, bl, bm, R, bn int32
	var am, bo, bp, d, an, bq, S, br, l, ao, ap, aq, bs, bt, bu, T int32
	var bv, U, n, ar, as, at, au, av, aw, bw, bx, by, bz, ax, bA, bB int32
	var ay, c, az, bC, aA, bD, o, p, aB, aC, V, W, aD, aE, e, i int32
	var u, v, aF, w, aG, aH, aI, aJ, aK, aL, aM, aN, aO, X, Y, aP int32
	var f, g, aQ, aR, aS, aT, h, x, aU, aV, y, aW, aX, z, aY, aZ int32
	var q, A, bE, bF, bG, B, a0, a1, C, a2, a3, D, a4, a5, a6, r int32
	var bH, bI int64
	_, _ = bc, bG
	Z = 0
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aa = m.G1
	bH = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	if l3 == Z {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto p
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 103556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27185
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, t+122245, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	a6 = m.G1
	Fn7562(m, a6+103444, 1600, a6+2283)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 103556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27185
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, A+122245, b+32)
	a = m.M
	goto b
D:
	q = k + 2
	goto a
E:
	q = k + 3
	goto a
F:
	q = l2 + O
	goto a
e:
	bk = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[89])))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if am == 0 {
		goto G
	}
	bo = m.T0[am].(func(*base.Module, int32, int32) int32)(m, R, al)
	a = m.M
	d = bo
H:
	if d == 0 {
		goto I
	}
	an = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[90])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[91])))
	br = *(*int32)(unsafe.Add(a, uint32(S)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bq, S, br)
	a = m.M
	if l == 0 {
		goto J
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if ao < 1073741824 {
		goto K
	}
	if d == l {
		goto k
	}
s:
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[92])))
	by = m.Env.PyObject_GetOptionalAttr(m, d, bx, b+64)
	a = m.M
	if by != 0 {
		goto L
	}
	bz = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ax {
		goto M
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = ax + 1
M:
	bB = m.G5
	c = bB
N:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(az)+64))
	if bC == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
O:
	bD = m.G27
	if az == bD {
		goto P
	}
	e = 0
	i = c
	u = b + 68
	v = -2147483646
l:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aF = 0
	w = Fn7547(m, i, u, v, aF)
	a = m.M
	if e == aF {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if w != 0 {
		goto Q
	}
	X = 1607
	Y = c
u:
	aP = m.G1
	Fn7562(m, aP+103444, X, aP+2283)
	a = m.M
	f = 0
	g = Y
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if g == 0 {
		h = f
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		h = f
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		h = f
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = f
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		r = h
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		r = h
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		r = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = h
	goto d
w:
	ai = 3
	aj = l2 & ai
	if aj == ai {
		Q = l2
		goto R
	}
	N = b + 80 + l2<<2
	O = 0
S:
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if bf == 0 {
		goto F
	}
	P = O + 1
	if aj^P != 3 {
		N = N + 4
		O = P
		goto S
	}
	Q = l2 + P
R:
	if uint32(l2) < 3 {
		goto e
	}
	j = b + 80 + Q<<2
	k = Q
T:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if bg == 0 {
		q = k
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bh != 0 {
		goto U
	}
	q = k + 1
	goto a
A:
	L = 0
	bd = m.G1
	be = Fn7687(m, l3, ab, b+64, L, b+80, l2, s, bd+103556, L)
	a = m.M
	if be < L {
		goto b
	}
	goto w
p:
	if l2 != 3 {
		goto C
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto e
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = 0
	a8 = m.G1
	a9 = Fn7687(m, l3, ab, b+64, H, b+80, l2, s, a8+103556, H)
	a = m.M
	if a9 < H {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto w
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto q
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto r
U:
	bi = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bi == 0 {
		goto D
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bj == 0 {
		goto E
	}
	ak = k + 4
	if ak != 3 {
		j = j + 16
		k = ak
		goto T
	}
	goto e
G:
	bp = m.Env.PyObject_GetAttr(m, R, al)
	a = m.M
	d = bp
	goto H
x:
	X = 1603
	Y = 0
	goto u
I:
	aw = m.G1
	Fn7562(m, aw+103444, 1602, aw+2283)
	a = m.M
	h = 0
	goto h
k:
	as = 0
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		f = at
		g = as
		goto g
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	f = av
	g = as
	goto g
y:
	if 1073741823 < U {
		goto z
	}
	ar = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	if d != n {
		goto s
	}
	goto k
J:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto ab
	}
	bs = m.G13
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, aq, bt)
	a = m.M
	if bu == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	T = Fn7565(m, S)
	a = m.M
	if T == 0 {
		goto x
	}
	bv = *(*int32)(unsafe.Add(a, uint32(T)))
	U = bv
	n = T
	goto y
K:
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	U = ap
	n = l
	goto y
z:
	if d != n {
		goto s
	}
	goto k
L:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ay != 0 {
		c = ay
		goto N
	}
	X = 1605
	Y = 0
	goto u
f:
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		f = aM
		g = c
		goto g
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	f = aO
	g = c
	goto g
P:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aB + 1
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aC + 1
ad:
	V = 3
	W = b + 64
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		e = p
		i = o
		u = W
		v = V
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		e = p
		i = o
		u = W
		v = V
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = p
	i = o
	u = W
	v = V
	goto l
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto f
}
func Fn7774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, a0, b, a1, G, H, O, I, a2, a3, n, A, a4, a5, a6, B int32
	var P, g, a7, J, Q, a8, a9, d, ba, bb, bc, C, bd, be, bf, R int32
	var S, bg, T, bh, U, bi, bj, l, V, W, D, bk, bl, X, Y, s int32
	var Z, aa, ab, ac, ad, bm, K, bn, t, ae, af, bo, bp, bq, ag, ah int32
	var ai, aj, o, ak, al, am, br, an, bs, ao, bt, bu, p, ap, E, bv int32
	var bw, aq, ar, u, as, at, au, av, aw, c, ax, ay, bx, by, e, az int32
	var aA, bz, bA, bB, bC, aB, aC, q, aD, aE, aF, bD, bE, h, aG, aH int32
	var bF, bG, bH, bI, aI, aJ, aK, aL, bJ, bK, v, aM, aN, aO, w, x int32
	var y, aP, aQ, aR, aS, aT, f, i, aU, L, j, k, aV, aW, r, F int32
	var aX, aY, aZ, z int32
	var bL int64
	_, _ = a6, bf
	N = 0
	a0 = m.G0
	b = a0 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	a1 = m.G1
	bL = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	if l3 == N {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto c
	}
	if G == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 59144
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 122704
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, C+122245, b)
	a = m.M
c:
	aZ = m.G1
	Fn7562(m, aZ+59128, 1827, aZ+2283)
	a = m.M
	z = 0
e:
	m.G0 = b + 64
	return z
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if F == 0 {
		z = r
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		z = r
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY != 0 {
		z = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	z = r
	goto e
b:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		r = k
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		r = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	r = k
	goto f
a:
	aU = m.G1
	Fn7562(m, aU+59128, i, aU+2283)
	a = m.M
	L = 0
	if f == L {
		r = L
		goto f
	}
	j = f
	k = L
	goto b
l:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	f = aR
	i = aT
	goto a
g:
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		f = w
		i = y
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		f = w
		i = y
		goto a
	}
	aR = w
	aS = x
	aT = y
	goto l
d:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
D:
	ay = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, by, b+56, int32(-2147483646), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	bz = m.G22
	if e == bz {
		goto o
	}
	bA = m.G21
	if e == bA {
		goto o
	}
	bB = m.G5
	if e != bB {
		goto E
	}
o:
	bC = m.G22
	aC = base.B2i32(e == bC)
F:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if aC == 0 {
		goto G
	}
	if 1073741823 < q {
		goto p
	}
	aD = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
H:
	aF = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, bE, b+56, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if h == 0 {
		goto n
	}
	bF = m.G22
	if h == bF {
		goto r
	}
	bG = m.G21
	if h == bG {
		goto r
	}
	bH = m.G5
	if h != bH {
		goto I
	}
r:
	bI = m.G22
	aJ = base.B2i32(h == bI)
J:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	bJ = m.G22
	bK = m.G21
	if aJ != 0 {
		goto K
	}
	v = bJ
L:
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if aM <= 1073741823 {
		goto M
	}
	j = c
	k = v
	goto b
t:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = aw
	goto d
h:
	ak = m.Env.PyObject_IsInstance(m, g, o)
	a = m.M
	if ak != -1 {
		goto N
	}
	w = d
	x = o
	y = 1833
	goto g
O:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		f = d
		i = V
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	aj = 1832
	if ai != 0 {
		f = d
		i = aj
		goto a
	}
	aR = d
	aS = l
	aT = aj
	goto l
P:
	ad = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[90])))
	K = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[96])))
	bn = *(*int32)(unsafe.Add(a, uint32(K)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bm, K, bn)
	a = m.M
	if t == 0 {
		goto Q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		o = t
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 1
	o = t
	goto h
R:
	bg = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[102])))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if U == 0 {
		goto S
	}
	bi = m.T0[U].(func(*base.Module, int32, int32) int32)(m, g, T)
	a = m.M
	l = bi
T:
	V = 1832
	if l == 0 {
		f = d
		i = V
		goto a
	}
	W = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[94])))
	bk = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[98])))
	bl = m.Env.PyObject_GetOptionalAttr(m, l, bk, b+56)
	a = m.M
	if bl != 0 {
		goto U
	}
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		s = D
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
	s = D
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto v
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		c = s
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac == 0 {
		aw = s
		goto t
	}
	c = s
	goto d
V:
	if n == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
i:
	a7 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[94])))
	Q = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Q {
		d = J
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Q + 1
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[94])))
	d = a9
W:
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[95])))
	bc = m.Env.PyObject_IsInstance(m, g, bb)
	a = m.M
	switch bc + 1 {
	case 0:
		f = d
		i = 1831
		goto a
	case 1:
		goto P
	default:
		goto R
	}
j:
	if l2 != 1 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	g = B
	goto i
k:
	I = 0
	a2 = m.G1
	a3 = Fn7687(m, l3, l1+l2<<2, b+56, I, b+52, l2, G, a2+59144, I)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a3 < I {
		goto V
	}
	if l2 != 0 {
		g = n
		goto i
	}
	if n != 0 {
		g = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 59144
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 122704
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, A+122245, b+32)
	a = m.M
	goto c
B:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < O {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = O + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	goto k
S:
	bj = m.Env.PyObject_GetAttr(m, g, T)
	a = m.M
	l = bj
	goto T
U:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto O
	}
	s = Y
	goto u
Q:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto w
	}
	bo = m.G13
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, af, bp)
	a = m.M
	if bq != 0 {
		goto Z
	}
	f = d
	i = 1833
	goto a
w:
	ag = Fn7565(m, K)
	a = m.M
	if ag != 0 {
		o = ag
		goto h
	}
	f = d
	i = 1833
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
N:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if ak == 0 {
		c = d
		goto d
	}
	br = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[97])))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ao == 0 {
		goto aa
	}
	bt = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, g, an)
	a = m.M
	p = bt
ab:
	if p != 0 {
		goto ac
	}
	f = d
	i = 1834
	goto a
aa:
	bu = m.Env.PyObject_GetAttr(m, g, an)
	a = m.M
	p = bu
	goto ab
ac:
	ap = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[94])))
	bv = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[98])))
	bw = m.Env.PyObject_GetOptionalAttr(m, p, bv, b+56)
	a = m.M
	if bw != 0 {
		goto ad
	}
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aq {
		u = E
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aq + 1
	u = E
y:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto z
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		c = u
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		c = u
		goto d
	}
	aw = u
	goto t
ad:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar != 0 {
		u = ar
		goto y
	}
	w = d
	x = p
	y = 1834
	goto g
A:
	w = c
	x = aO
	y = 1836
	goto g
n:
	aN = m.G1
	Fn7562(m, aN+59128, 1836, aN+2283)
	a = m.M
	j = c
	k = 0
	goto b
E:
	aB = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aB < 0 {
		aO = e
		goto A
	}
	aC = aB
	goto F
I:
	aI = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aI < 0 {
		aO = h
		goto A
	}
	aJ = aI
	goto J
G:
	if !(q <= 1073741823) {
		j = c
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	if q == 1073741823 {
		j = c
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		j = c
		k = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	k = e
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(v))) = aM + 1
	j = c
	k = v
	goto b
K:
	v = bK
	goto L
}
func Fn8555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, b, R, d, S, f, F, T, G, bf, bg, U, bh, H, bi, r int32
	var V, y, bj, bk, bl, W, X, bm, bn, bo, Y, g, bp, bq, I, J int32
	var Z, aa, ab, ac, s, ad, q, ae, c, af, ag, ah, ai, aj, br, bs int32
	var ak, al, z, am, bt, an, K, ao, ap, t, bu, bv, bw, bx, aq, ar int32
	var by, bz, bA, A, as, L, at, au, N, av, u, v, aw, ax, e, ay int32
	var az, bB, O, h, n, bC, bD, aA, aB, aC, aD, aE, i, j, aF, bE int32
	var bF, w, x, aG, aH, P, Q, aI, aJ, B, k, o, C, D, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, bG, aZ, a0 int32
	var bH, bI, bJ, a1, p, a2, a3, a4, a5, a6, a7, a8, a9, l, ba, bb int32
	var bc, bd, E int32
	_, _, _, _ = bl, bx, bA, bJ
	be = m.G0
	b = be - 80
	m.G0 = b
	if l3 == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto n
	}
	if R == 0 {
		goto m
	}
	Fn8550(m, l3)
	a = m.M
n:
	W = m.G1
	Fn8389(m, W+59761, 1170, W+1881)
	a = m.M
	E = 0
f:
	m.G0 = b + 80
	return E
a:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto o
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		E = l
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		E = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	E = l
	goto f
b:
	l = 0
	goto a
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto p
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a9 = m.G1
	Fn8389(m, a9+59761, 1173, a9+1881)
	a = m.M
	goto b
d:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto q
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if p == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	a6 = m.G1
	Fn8389(m, a6+59761, 1173, a6+1881)
	a = m.M
	goto b
r:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bG = Fn8459(m)
	a = m.M
	if bG != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW
	aZ = m.G1
	if h != 0 {
		goto D
	}
	a0 = 27185
E:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ + a0
	bH = m.G17
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, aZ+52540, b+32)
	a = m.M
C:
	if h != 0 {
		p = 0
		goto d
	}
	a1 = m.G1
	Fn8389(m, a1+59761, 1173, a1+1881)
	a = m.M
	goto b
h:
	aV = m.G1
	Fn8389(m, aV+59761, 1173, aV+1881)
	a = m.M
	goto b
F:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		p = e
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		p = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = e
	goto d
G:
	if 1073741823 < G {
		l = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
	l = f
	goto a
i:
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bq = m.G27
	if bp == bq {
		goto H
	}
	s = g
	ad = b + 72
	q = 0
	ae = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	c = Fn8382(m, s, ad, ae)
	a = m.M
	if q == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if c == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G29
	if aj == br {
		goto J
	}
	bs = m.G28
	if aj != bs {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ak != 2 {
		t = ak
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < am {
		an = al
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = am + 1
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = bt
L:
	K = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if ao <= 1073741823 {
		au = z
		N = K
		av = ao
		goto v
	}
	u = z
	v = K
w:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		i = u
		j = v
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax == 0 {
		aC = u
		aD = c
		aE = v
		goto x
	}
	i = u
	j = v
e:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
M:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G27
	if bE == bF {
		goto N
	}
	B = b + 72
	k = 0
	o = d
	C = -2147483646
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	D = Fn8382(m, o, B, C)
	a = m.M
	if k == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	if D != 0 {
		goto O
	}
	aO = m.G1
	Fn8389(m, aO+59761, 1174, aO+1881)
	a = m.M
O:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		l = D
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		l = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = D
	goto a
P:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto Q
	}
	bm = m.G13
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, X, bn)
	a = m.M
	if bo == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	Y = Fn8392(m, H)
	a = m.M
	if Y == 0 {
		goto h
	}
	g = Y
	goto i
m:
	if l2 != 2 {
		goto R
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
S:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		G = F
		goto T
	}
	T = F + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	G = T
T:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+87)))
	if bg&16 == 0 {
		goto G
	}
	U = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[103])))
	H = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[104])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if r == 0 {
		goto P
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		g = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = V + 1
	g = r
	goto i
R:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y + 59909
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y + 27185
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, y+122245, b+48)
	a = m.M
	goto n
H:
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
U:
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
V:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto A
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	s = I
	ad = b + 68
	q = J
	ae = 2
	goto I
x:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	i = aC
	j = aE
	goto e
K:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto B
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	h = m.T0[O].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if h != 0 {
		goto W
	}
	aW = 0
	goto r
v:
	*(*int32)(unsafe.Add(a, uint32(N))) = av + 1
	u = au
	v = N
	goto w
X:
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < as {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = as + 1
Y:
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741824 <= at {
		u = A
		v = L
		goto w
	}
	au = A
	N = L
	av = at
	goto v
u:
	if t < 3 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	bu = m.G1
	bv = m.G17
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, bu+122329, b)
	a = m.M
	goto c
J:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap == 2 {
		goto X
	}
	t = ap
	goto u
Z:
	if t < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	aq = m.G1
	if t == 1 {
		goto aa
	}
	ar = 27185
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq + ar
	by = m.G17
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, aq+52540, b+16)
	a = m.M
	goto c
aa:
	ar = 122704
	goto ab
W:
	n = m.T0[O].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if n == 0 {
		aW = 1
		goto r
	}
	bC = m.T0[O].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bD = Fn8460(m, bC, 2)
	a = m.M
	if bD < 0 {
		goto F
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		i = h
		j = n
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		i = h
		j = n
		goto e
	}
	aC = h
	aD = e
	aE = n
	goto x
N:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aG + 1
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + 1
ad:
	P = 3
	Q = b + 68
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		B = Q
		k = x
		o = w
		C = P
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		B = Q
		k = x
		o = w
		C = P
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	B = Q
	k = x
	o = w
	C = P
	goto k
D:
	a0 = 122704
	goto E
}
func Fn9257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, bB, b, A, bC, i, ae, bD, bE, bF, bG, af, bH, bI, bJ, ag int32
	var bK, bL, ah, bM, ai, aj, ak, H, p, al, bN, bO, I, J, am, an int32
	var bP, B, C, D, K, L, g, ao, ap, bQ, E, bR, aq, ar, as, at int32
	var bS, N, bT, u, au, av, bU, bV, bW, aw, j, bX, bY, O, P, ax int32
	var ay, az, aA, v, r, aB, aC, bZ, aD, b0, aE, aF, aG, aH, k, b1 int32
	var b2, b3, b4, aI, aJ, aK, aL, aM, b5, aN, b6, aO, b7, aP, b8, b9 int32
	var ca, aQ, cb, aR, cc, aS, cd, ce, aT, aU, F, aV, aW, cf, w, Q int32
	var cg, c, ch, d, ci, cj, ck, cl, aX, cm, aY, R, aZ, S, T, a0 int32
	var a1, U, a2, cn, x, a3, V, W, a4, co, a5, X, s, cp, cq, cr int32
	var G, Y, a6, Z, a7, cs, a8, aa, a9, ct, ba, y, ab, cu, ac, cv int32
	var e, bb, bc, cw, bd, f, be, h, bf, bg, bh, bi, z, bj, bk, bl int32
	var bm, l, n, o, bn, bo, bp, bq, br, bs, bt, cx, cy, t, bu, bv int32
	var cz, cA, bw, bx, by, bz, q, bA int32
	_, _ = bF, bJ
	ad = 0
	bB = m.G0
	b = bB - 64
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bC != 0 {
		bA = ad
		goto D
	}
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if i != 0 {
		goto E
	}
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae + 115234
	bD = m.G41
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, ae+8717, b+16)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
d:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cf == 0 {
		goto F
	}
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if Q != 0 {
		goto G
	}
	c = 0
H:
	ch = m.G18
	d = *(*int32)(unsafe.Add(a, uint32(ch)))
	if c == d {
		e = Q
		goto I
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+84))
	if -1 < cj {
		goto j
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ck&64 == 0 {
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	if -1 < aX {
		goto q
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if cm&64 == 0 {
		goto q
	}
	aY = 1
	if c == d {
		x = aY
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if R == 0 {
		goto J
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if 1 <= aZ {
		goto K
	}
	a3 = 0
L:
	ac = a3
r:
	if ac == 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(w)+88))
	e = cv
I:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = bb
	if e != 0 {
		goto M
	}
	bc = *(*int32)(unsafe.Add(a, uint32(w)+92))
	cw = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	l = bd
	n = bb
	o = cw
f:
	if o == 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		goto k
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bt + 48312
	cx = m.G6
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	t = m.Env.PyObject_CallFunction(m, cy, bt+27185, b)
	a = m.M
	if t != 0 {
		goto N
	}
	if e == 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv == 0 {
		by = e
		goto s
	}
a:
	bz = m.G1
	Fn9173(m, bz+35496, 42, bz+2124)
	a = m.M
F:
	q = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9183(m, l0)
	a = m.M
	bA = q
D:
	m.G0 = b + 64
	return bA
E:
	bG = m.G5
	if i == bG {
		af = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 22721
		bH = m.G4
		bI = *(*int32)(unsafe.Add(a, uint32(bH)))
		bJ = m.Env.PyErr_Format(m, bI, af+122409, b+32)
		a = m.M
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bK = m.G9
	bL = m.G1
	if ag == bK {
		goto O
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[105])))
	bM = m.G33
	if ag != bM {
		goto P
	}
O:
	ai = m.Env.PyDict_Size(m, i)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		D = i
		K = 1
		L = ai
		goto t
	}
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj + ak
	D = i
	K = ak
	L = ai
t:
	if D == 0 {
		goto d
	}
	g = D
	ao = K
	ap = L
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
R:
	bQ = Fn9258(m, g, ap, b+60, 0, b+56, ao)
	a = m.M
	switch bQ + 1 {
	case 0:
		goto g
	case 1:
		goto S
	default:
	}
	E = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bR
	if E == 0 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	at = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[106])))
	N = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[107])))
	bT = *(*int32)(unsafe.Add(a, uint32(N)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bS, N, bT)
	a = m.M
	if u == as {
		goto T
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		j = u
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = au + 1
	j = u
u:
	bX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bY = m.G27
	if bX == bY {
		goto U
	}
	v = j
	r = 0
	aB = -2147483647
	aC = b + 52
V:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	bZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ
	aD = 0
	b0 = Fn9197(m, v, aC, aB, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b0
	if r == aD {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k == 0 {
		goto g
	}
	b1 = m.G22
	if k == b1 {
		goto w
	}
	b2 = m.G21
	if k == b2 {
		goto w
	}
	b3 = m.G5
	if k != b3 {
		goto W
	}
w:
	b4 = m.G22
	aJ = base.B2i32(k == b4)
X:
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	if aJ == aM {
		goto R
	}
	b5 = m.G22
	aN = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aN {
		goto Y
	}
	b6 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b6))) = aN + 1
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	b7 = m.G22
	if 1073741823 < aO {
		q = b7
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	b8 = m.G22
	if aP != 0 {
		q = b8
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b9 = m.G22
	q = b9
	goto b
y:
	g = p
	ao = H
	ap = 0
	goto Q
P:
	if ah == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	H = 0
	p = m.Env.PyObject_VectorcallMethod(m, ah, b+48, int32(-2147483647), H)
	a = m.M
	if p == H {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bN = m.G29
	if al == bN {
		goto y
	}
	bO = m.G28
	if al == bO {
		goto y
	}
	I = m.Env.PyObject_GetIter(m, p)
	a = m.M
	J = 0
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		B = I
		C = J
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		B = I
		C = J
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	B = I
	C = J
p:
	D = B
	K = 0
	L = C
	goto t
Z:
	bP = m.Env.PyObject_GetIter(m, i)
	a = m.M
	B = bP
	C = 0
	goto p
g:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
S:
	ca = m.G21
	aQ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aQ {
		goto aa
	}
	cb = m.G21
	*(*int32)(unsafe.Add(a, uint32(cb))) = aQ + 1
aa:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	cc = m.G21
	if 1073741823 < aR {
		q = cc
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	cd = m.G21
	if aS != 0 {
		q = cd
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ce = m.G21
	q = ce
	goto b
T:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto ab
	}
	bU = m.G13
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, av, bV)
	a = m.M
	if bW == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aw = Fn9175(m, N)
	a = m.M
	if aw == 0 {
		goto g
	}
	j = aw
	goto u
U:
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	P = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ax + 1
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ay + 1
ad:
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
	v = O
	r = P
	aB = 2
	aC = b + 48
	goto V
W:
	aI = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if aI < 0 {
		goto g
	}
	aJ = aI
	goto X
G:
	cg = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c = cg
	goto H
j:
	cu = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	ac = cu
	goto r
q:
	if aX&67108864 == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= V {
		goto ae
	}
	ab = 0
A:
	ac = ab
	goto r
e:
	a3 = x
	goto L
J:
	U = c
af:
	if U == 0 {
		goto ag
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(U)+128))
	if a2 != d {
		U = a2
		goto af
	}
	x = aY
	goto e
K:
	S = R + 16
	T = aZ + -1
ah:
	a0 = *(*int32)(unsafe.Add(a, uint32(S)))
	a1 = base.B2i32(a0 == d)
	if a0 == d {
		x = a1
		goto e
	}
	if T != 0 {
		S = S + 4
		T = T + -1
		goto ah
	}
	x = a1
	goto e
ag:
	cn = m.G15
	x = base.B2i32(d == cn)
	goto e
ae:
	W = d + 16
	a4 = V
ai:
	co = *(*int32)(unsafe.Add(a, uint32(W)))
	if c == co {
		goto aj
	}
	a5 = a4 + -1
	if a5 != 0 {
		W = W + 4
		a4 = a5
		goto ai
	}
	X = 0
ak:
	s = *(*int32)(unsafe.Add(a, uint32(d+16+X<<2)))
	cp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+84))
	if -1 < cq {
		goto h
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if cr&64 == 0 {
		goto h
	}
	G = 1
	if c == s {
		y = G
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if Y == 0 {
		goto al
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if a6 < 1 {
		goto h
	}
	Z = Y + 16
	a7 = a6
am:
	cs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cs == s {
		y = G
		goto i
	}
	a8 = a7 + -1
	if a8 == 0 {
		goto h
	}
	Z = Z + 4
	a7 = a8
	goto am
aj:
	ab = 1
	goto A
i:
	ab = y
	goto A
an:
	y = 0
	goto i
h:
	ba = X + 1
	if ba != V {
		X = ba
		goto ak
	}
	goto an
al:
	aa = c
ao:
	if aa == 0 {
		goto ap
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if a9 != s {
		aa = a9
		goto ao
	}
	y = G
	goto i
ap:
	ct = m.G15
	if s == ct {
		y = G
		goto i
	}
	goto h
M:
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = be + 1
aq:
	h = m.Env.PyException_GetTraceback(m, e)
	a = m.M
	if h == 0 {
		goto B
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bf + 1
B:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bg + 1
ar:
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bh + 1
as:
	bi = *(*int32)(unsafe.Add(a, uint32(w)+92))
	z = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = e
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto C
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	if h == 0 {
		l = 0
		n = f
		o = z
		goto f
	}
at:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		l = h
		n = f
		o = z
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		l = h
		n = f
		o = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = h
	n = f
	o = z
	goto f
C:
	if h != 0 {
		goto at
	}
	l = 0
	n = f
	o = z
	goto f
s:
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	goto a
N:
	m.Env.PyException_SetCause(m, t, e)
	a = m.M
	cz = m.G6
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	m.Env.PyErr_SetObject(m, cA, t)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bw {
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bx
	if bx != 0 {
		goto a
	}
	by = t
	goto s
}
func Fn9456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, bm int32
	var bn, P, Q, al, am, an, ao, e, c, ap, aq, bo, f, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG int32
	var aH, r, aI, aJ, s, aK, aL, t, aM, aN, j, u, bp, bq, br, v int32
	var aO, aP, w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, bs, bt, bu int64
	_, _, _ = a5, bf, br
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	A = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 112286
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 27185
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+122245, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn9291(m, aY+111913, 302, aY+1402)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 112286
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 27185
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, u+122245, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 38531
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+61685, b)
	a = m.M
f:
	aD = m.G1
	Fn9291(m, aD+111913, 302, aD+1402)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 80 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 80 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn9411(m, l3, S, b+112, b+80, l2, l, a6+112286)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	a1 = m.G1
	a2 = Fn9411(m, l3, S, b+112, b+80, l2, l, a1+112286)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G27
	if bm == bn {
		goto V
	}
	e = d
	c = 0
	ap = b + 112 | 4
	aq = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bo = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[111])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 112
	aq = 3
	goto W
X:
	if c == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
}
func Fn9462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, bm int32
	var P, Q, al, am, an, ao, e, c, ap, aq, bn, f, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH int32
	var r, aI, aJ, s, aK, aL, t, aM, aN, j, u, bo, bp, bq, v, aO int32
	var aP, w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, br, bs, bt int64
	_, _, _ = a5, bf, bq
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 107833
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 27185
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+122245, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn9291(m, aY+107722, 314, aY+1402)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 107833
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 27185
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, u+122245, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 38531
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+61685, b)
	a = m.M
f:
	aD = m.G1
	Fn9291(m, aD+107722, 314, aD+1402)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 112 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 112 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn9411(m, l3, S, b+80, b+112, l2, l, a6+107833)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn9411(m, l3, S, b+80, b+112, l2, l, a1+107833)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G27
	if bl == bm {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bn = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[112])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 80
	aq = 3
	goto W
X:
	if c == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
}
func Fn9463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, bm int32
	var P, Q, al, am, an, ao, e, c, ap, aq, bn, f, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH int32
	var r, aI, aJ, s, aK, aL, t, aM, aN, j, u, bo, bp, bq, v, aO int32
	var aP, w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, br, bs, bt int64
	_, _, _ = a5, bf, bq
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 115225
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 27185
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+122245, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn9291(m, aY+115113, 316, aY+1402)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 115225
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 27185
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, u+122245, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 38531
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+61685, b)
	a = m.M
f:
	aD = m.G1
	Fn9291(m, aD+115113, 316, aD+1402)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 112 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 112 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn9411(m, l3, S, b+80, b+112, l2, l, a6+115225)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn9411(m, l3, S, b+80, b+112, l2, l, a1+115225)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G27
	if bl == bm {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bn = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[113])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 80
	aq = 3
	goto W
X:
	if c == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
}
func Fn9464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, bm int32
	var bn, P, Q, al, am, an, ao, e, c, ap, aq, bo, f, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG int32
	var aH, r, aI, aJ, s, aK, aL, t, aM, aN, j, u, bp, bq, br, v int32
	var aO, aP, w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, bs, bt, bu int64
	_, _, _ = a5, bf, br
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	A = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 114696
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 27185
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+122245, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn9291(m, aY+114584, 319, aY+1402)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 114696
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 27185
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, u+122245, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 38531
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+61685, b)
	a = m.M
f:
	aD = m.G1
	Fn9291(m, aD+114584, 319, aD+1402)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 80 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 80 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn9411(m, l3, S, b+112, b+80, l2, l, a6+114696)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	a1 = m.G1
	a2 = Fn9411(m, l3, S, b+112, b+80, l2, l, a1+114696)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G27
	if bm == bn {
		goto V
	}
	e = d
	c = 0
	ap = b + 112 | 4
	aq = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bo = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[111])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 112
	aq = 3
	goto W
X:
	if c == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
}
func Fn9466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, bm int32
	var P, Q, al, am, an, ao, e, c, ap, aq, bn, f, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH int32
	var r, aI, aJ, s, aK, aL, t, aM, aN, j, u, bo, bp, bq, v, aO int32
	var aP, w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, br, bs, bt int64
	_, _, _ = a5, bf, bq
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 113830
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 27185
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+122245, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn9291(m, aY+113716, 335, aY+1402)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 113830
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 27185
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, u+122245, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 38531
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+61685, b)
	a = m.M
f:
	aD = m.G1
	Fn9291(m, aD+113716, 335, aD+1402)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 112 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 112 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn9411(m, l3, S, b+80, b+112, l2, l, a6+113830)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn9411(m, l3, S, b+80, b+112, l2, l, a1+113830)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G27
	if bl == bm {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bn = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[111])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 80
	aq = 2
	goto W
X:
	if c == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
}
func Fn9468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a6, b, D, n, U, E, V, F, W, G, X, H, Y, I, Z int32
	var a7, a8, J, aa, K, ab, L, ac, N, ad, O, ae, o, a9, ba, bb int32
	var bc, bd, af, P, ag, Q, be, ah, ai, R, f, g, bf, bg, bh, bi int32
	var aj, ak, p, al, bj, bk, bl, am, bm, c, an, ao, bn, bo, q, d int32
	var ap, aq, ar, as, bp, at, S, bq, au, av, e, h, i, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, r, aH, aI, aJ, j, s, aK, aL int32
	var t, aM, aN, u, aO, aP, v, aQ, aR, w, aS, aT, k, x, br, bs int32
	var bt, y, aU, aV, z, aW, aX, A, aY, aZ, B, a0, a1, C, a2, a3 int32
	var a4, l int32
	var a5, bu, bv, bw int64
	_, _, _ = bb, bl, bt
	T = 0
	a6 = m.G0
	b = a6 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	D = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	if l3 == T {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto p
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 111842
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 27185
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+122245, b+16)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if A == 0 {
		goto h
	}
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
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if B == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if C == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	a4 = m.G1
	Fn9291(m, a4+111728, 339, a4+1402)
	a = m.M
	l = 0
d:
	m.G0 = b + 144
	return l
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x + 111842
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x + 27185
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, x+122245, b+48)
	a = m.M
	goto b
D:
	k = g + 2
	goto a
E:
	k = g + 3
	goto a
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if p != 0 {
		goto F
	}
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 38531
	bj = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, al+61685, b)
	a = m.M
f:
	aJ = m.G1
	Fn9291(m, aJ+111728, 339, aJ+1402)
	a = m.M
	j = 0
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if t == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if v == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w == 0 {
		l = j
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		l = j
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		l = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = j
	goto d
u:
	af = (1 - l2) & 3
	if af == 0 {
		R = l2
		goto H
	}
	P = b + 112 + l2<<2
	ag = af
	Q = l2
I:
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	if be == 0 {
		k = Q
		goto a
	}
	ah = Q + 1
	ai = ag + -1
	if ai != 0 {
		P = P + 4
		ag = ai
		Q = ah
		goto I
	}
	R = ah
H:
	if uint32(l2+-2) < 3 {
		goto e
	}
	f = b + 112 + R<<2
	g = R
J:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if bf == 0 {
		k = g
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bg != 0 {
		goto K
	}
	k = g + 1
	goto a
A:
	bc = m.G1
	bd = Fn9411(m, l3, U, b+80, b+112, l2, n, bc+111842)
	a = m.M
	if bd < 0 {
		goto b
	}
	goto u
p:
	if l2 != 5 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	goto e
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	a7 = m.G1
	a8 = Fn9411(m, l3, U, b+80, b+112, l2, n, a7+111842)
	a = m.M
	if a8 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto u
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	goto q
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	goto r
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	goto s
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	goto t
K:
	bh = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bh == 0 {
		goto D
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bi == 0 {
		goto E
	}
	aj = g + 4
	if aj != 5 {
		f = f + 16
		g = aj
		goto J
	}
	goto e
F:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		c = p
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	bm = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	c = bm
V:
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G27
	if bn != bo {
		goto W
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
X:
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aq + 1
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bp = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[114])))
	if at == 0 {
		goto Z
	}
	av = b + 80
	e = at
	h = d
	i = q
	aw = 2
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
ab:
	ay = m.Env.PyObject_Vectorcall(m, i, av, aw, e)
	a = m.M
	if h == 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if ay == 0 {
		goto f
	}
	j = ay
	goto G
y:
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto f
Z:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	r = q
	goto y
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	bq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[114])))
	if au == S {
		r = c
		goto y
	}
	av = b + 84
	e = au
	h = S
	i = c
	aw = -2147483647
	goto aa
}
func Fn9469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a6, b, D, n, U, E, V, F, W, G, X, H, Y, I, Z int32
	var a7, a8, J, aa, K, ab, L, ac, N, ad, O, ae, o, a9, ba, bb int32
	var bc, bd, af, P, ag, Q, be, ah, ai, R, f, g, bf, bg, bh, bi int32
	var aj, ak, p, al, bj, bk, bl, am, bm, c, an, ao, bn, bo, q, d int32
	var ap, aq, ar, as, bp, at, S, bq, au, av, e, h, i, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, r, aH, aI, aJ, j, s, aK, aL int32
	var t, aM, aN, u, aO, aP, v, aQ, aR, w, aS, aT, k, x, br, bs int32
	var bt, y, aU, aV, z, aW, aX, A, aY, aZ, B, a0, a1, C, a2, a3 int32
	var a4, l int32
	var a5, bu, bv, bw int64
	_, _, _ = bb, bl, bt
	T = 0
	a6 = m.G0
	b = a6 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	D = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	if l3 == T {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto p
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 111013
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 27185
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+122245, b+16)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if A == 0 {
		goto h
	}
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
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if B == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if C == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	a4 = m.G1
	Fn9291(m, a4+110899, 341, a4+1402)
	a = m.M
	l = 0
d:
	m.G0 = b + 144
	return l
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x + 111013
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x + 27185
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, x+122245, b+48)
	a = m.M
	goto b
D:
	k = g + 2
	goto a
E:
	k = g + 3
	goto a
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if p != 0 {
		goto F
	}
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 38531
	bj = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, al+61685, b)
	a = m.M
f:
	aJ = m.G1
	Fn9291(m, aJ+110899, 341, aJ+1402)
	a = m.M
	j = 0
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if t == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if v == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w == 0 {
		l = j
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		l = j
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		l = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = j
	goto d
u:
	af = (1 - l2) & 3
	if af == 0 {
		R = l2
		goto H
	}
	P = b + 112 + l2<<2
	ag = af
	Q = l2
I:
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	if be == 0 {
		k = Q
		goto a
	}
	ah = Q + 1
	ai = ag + -1
	if ai != 0 {
		P = P + 4
		ag = ai
		Q = ah
		goto I
	}
	R = ah
H:
	if uint32(l2+-2) < 3 {
		goto e
	}
	f = b + 112 + R<<2
	g = R
J:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if bf == 0 {
		k = g
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bg != 0 {
		goto K
	}
	k = g + 1
	goto a
A:
	bc = m.G1
	bd = Fn9411(m, l3, U, b+80, b+112, l2, n, bc+111013)
	a = m.M
	if bd < 0 {
		goto b
	}
	goto u
p:
	if l2 != 5 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	goto e
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	a7 = m.G1
	a8 = Fn9411(m, l3, U, b+80, b+112, l2, n, a7+111013)
	a = m.M
	if a8 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto u
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	goto q
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	goto r
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	goto s
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	goto t
K:
	bh = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bh == 0 {
		goto D
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bi == 0 {
		goto E
	}
	aj = g + 4
	if aj != 5 {
		f = f + 16
		g = aj
		goto J
	}
	goto e
F:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		c = p
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	bm = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	c = bm
V:
	an = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G27
	if bn != bo {
		goto W
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
X:
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aq + 1
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bp = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[115])))
	if at == 0 {
		goto Z
	}
	av = b + 80
	e = at
	h = d
	i = q
	aw = 2
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
ab:
	ay = m.Env.PyObject_Vectorcall(m, i, av, aw, e)
	a = m.M
	if h == 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if ay == 0 {
		goto f
	}
	j = ay
	goto G
y:
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto f
Z:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	r = q
	goto y
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	bq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[115])))
	if au == S {
		r = c
		goto y
	}
	av = b + 84
	e = au
	h = S
	i = c
	aw = -2147483647
	goto aa
}
func Fn9470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a6, b, D, n, U, E, V, F, W, G, X, H, Y, I, Z int32
	var a7, a8, J, aa, K, ab, L, ac, N, ad, O, ae, o, a9, ba, bb int32
	var bc, bd, af, P, ag, Q, be, ah, ai, R, f, g, bf, bg, bh, bi int32
	var aj, ak, p, al, bj, bk, bl, am, bm, c, an, ao, bn, bo, q, d int32
	var ap, aq, ar, as, bp, at, S, bq, au, av, e, h, i, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, r, aH, aI, aJ, j, s, aK, aL int32
	var t, aM, aN, u, aO, aP, v, aQ, aR, w, aS, aT, k, x, br, bs int32
	var bt, y, aU, aV, z, aW, aX, A, aY, aZ, B, a0, a1, C, a2, a3 int32
	var a4, l int32
	var a5, bu, bv, bw int64
	_, _, _ = bb, bl, bt
	T = 0
	a6 = m.G0
	b = a6 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	D = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	if l3 == T {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto p
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 110137
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 27185
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+122245, b+16)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if A == 0 {
		goto h
	}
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
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if B == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if C == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	a4 = m.G1
	Fn9291(m, a4+110023, 343, a4+1402)
	a = m.M
	l = 0
d:
	m.G0 = b + 144
	return l
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x + 110137
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x + 27185
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, x+122245, b+48)
	a = m.M
	goto b
D:
	k = g + 2
	goto a
E:
	k = g + 3
	goto a
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if p != 0 {
		goto F
	}
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 38531
	bj = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, al+61685, b)
	a = m.M
f:
	aJ = m.G1
	Fn9291(m, aJ+110023, 343, aJ+1402)
	a = m.M
	j = 0
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if t == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if v == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w == 0 {
		l = j
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		l = j
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		l = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = j
	goto d
u:
	af = (1 - l2) & 3
	if af == 0 {
		R = l2
		goto H
	}
	P = b + 112 + l2<<2
	ag = af
	Q = l2
I:
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	if be == 0 {
		k = Q
		goto a
	}
	ah = Q + 1
	ai = ag + -1
	if ai != 0 {
		P = P + 4
		ag = ai
		Q = ah
		goto I
	}
	R = ah
H:
	if uint32(l2+-2) < 3 {
		goto e
	}
	f = b + 112 + R<<2
	g = R
J:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if bf == 0 {
		k = g
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bg != 0 {
		goto K
	}
	k = g + 1
	goto a
A:
	bc = m.G1
	bd = Fn9411(m, l3, U, b+80, b+112, l2, n, bc+110137)
	a = m.M
	if bd < 0 {
		goto b
	}
	goto u
p:
	if l2 != 5 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	goto e
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	a7 = m.G1
	a8 = Fn9411(m, l3, U, b+80, b+112, l2, n, a7+110137)
	a = m.M
	if a8 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto u
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	goto q
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	goto r
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	goto s
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	goto t
K:
	bh = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bh == 0 {
		goto D
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bi == 0 {
		goto E
	}
	aj = g + 4
	if aj != 5 {
		f = f + 16
		g = aj
		goto J
	}
	goto e
F:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		c = p
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	bm = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	c = bm
V:
	an = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G27
	if bn != bo {
		goto W
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
X:
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aq + 1
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bp = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[116])))
	if at == 0 {
		goto Z
	}
	av = b + 80
	e = at
	h = d
	i = q
	aw = 2
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
ab:
	ay = m.Env.PyObject_Vectorcall(m, i, av, aw, e)
	a = m.M
	if h == 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if ay == 0 {
		goto f
	}
	j = ay
	goto G
y:
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto f
Z:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	r = q
	goto y
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	bq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[116])))
	if au == S {
		r = c
		goto y
	}
	av = b + 84
	e = au
	h = S
	i = c
	aw = -2147483647
	goto aa
}
func Fn9474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, bm int32
	var P, Q, al, am, an, ao, e, c, ap, aq, bn, f, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH int32
	var r, aI, aJ, s, aK, aL, t, aM, aN, j, u, bo, bp, bq, v, aO int32
	var aP, w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, br, bs, bt int64
	_, _, _ = a5, bf, bq
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 115104
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 27185
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+122245, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn9291(m, aY+114990, 352, aY+1402)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 115104
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 27185
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, u+122245, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 38531
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+61685, b)
	a = m.M
f:
	aD = m.G1
	Fn9291(m, aD+114990, 352, aD+1402)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 112 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 112 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn9411(m, l3, S, b+80, b+112, l2, l, a6+115104)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn9411(m, l3, S, b+80, b+112, l2, l, a1+115104)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G27
	if bl == bm {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bn = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[111])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 80
	aq = 2
	goto W
X:
	if c == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
}
