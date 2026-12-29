//go:build !arm64 && !amd64

package p79

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78"
	"unsafe"
)

func Fn441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bf, b, bg, f, bh, P, Q, R, bi, g, S, bj, bk, T, U int32
	var V, bl, h, W, bm, bn, X, c, t, k, bo, Y, u, Z, v, aa int32
	var ab, ac, ad, bp, w, ae, af, ag, ah, x, y, i, ai, aj, ak, bq int32
	var al, am, br, an, ao, bs, ap, aq, bt, z, ar, as, A, l, at, au int32
	var av, B, aw, bu, n, ax, bv, bw, bx, by, bz, ay, az, bA, o, aA int32
	var bB, bC, bD, bE, bF, aB, C, aC, p, D, E, F, aD, aE, aF, bG int32
	var q, aG, bH, bI, bJ, bK, bL, aH, G, e, j, H, aI, bM, bN, I int32
	var aJ, aK, bO, bP, aL, aM, r, bQ, bR, aN, aO, J, aP, bS, aQ, bT int32
	var aR, bU, aS, bV, aT, s, aU, aV, aW, aX, aY, bW, K, aZ, a0, a1 int32
	var a2, bX, a3, a4, bY, L, a5, a6, a7, a8, bZ, N, a9, ba, bb, bc int32
	var bd, be, d int32
	_, _, _, _, _, _ = bz, bE, bK, bR, bX, bZ
	O = 0
	bf = m.G0
	b = bf - 64
	m.G0 = b
	bg = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bg != 0 {
		d = O
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	bh = *(*int32)(unsafe.Add(a, uint32(l3)))
	P = bh + -60
	if 4 < uint32(P) {
		goto c
	}
	if P == 2 {
		goto c
	}
	switch f + -123 {
	case 0, 2:
		d = O
		goto a
	default:
	}
c:
	Q = f & 252
	if Q != 52 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	R = b + 32
	bi = m.G0
	g = bi - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	S = g + 12
	Fn2994(m, S)
	a = m.M
	bj = Fn3065(m, S, 17008785, R)
	a = m.M
	if -1 < bj {
		goto j
	}
	Fn2998(m, g+12)
	a = m.M
	T = 0
k:
	m.G0 = g + 48
	c = T
l:
	if c != 0 {
		goto m
	}
	d = -1
a:
	m.G0 = b + 64
	return d
i:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	U = 48
	V = b + U
	bl = m.G0
	h = bl - U
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = V
	W = h + 12
	Fn2994(m, W)
	a = m.M
	bm = Fn3065(m, W, 17009029, V)
	a = m.M
	if -1 < bm {
		goto n
	}
	Fn2998(m, h+12)
	a = m.M
	X = 0
o:
	m.G0 = h + 48
	c = X
	goto l
j:
	bk = Fn3011(m, g+12)
	a = m.M
	T = bk
	goto k
n:
	bn = Fn3011(m, h+12)
	a = m.M
	X = bn
	goto o
m:
	t = *(*int32)(unsafe.Add(a, uint32(l3+16)))
	k = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if 11 < bo {
		goto p
	}
	Y = 20162852
q:
	u = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(l1) < uint32(l2) {
		goto r
	}
	at = t
	au = k
s:
	av = 4
	B = l3 + av
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	bu = m.G0
	n = bu - 16
	m.G0 = n
	ax = *(*int32)(unsafe.Add(a, uint32(aw+av)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ax+87))))
	if bv&8 != 0 {
		goto t
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = Fn4103(m, by, 16944285, n)
	a = m.M
	ay = bx
u:
	m.G0 = n + 16
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	bA = m.G0
	o = bA - 16
	m.G0 = o
	aA = *(*int32)(unsafe.Add(a, uint32(az+4)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+87))))
	if bB&8 != 0 {
		goto v
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = Fn4103(m, bD, 16944285, o)
	a = m.M
	aB = -1
w:
	m.G0 = o + 16
	if 1 <= aB {
		goto x
	}
	G = 0
d:
	e = G + at
	j = au
y:
	H = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	bM = *(*int32)(unsafe.Add(a, uint32(aI+2284)))
	bN = *(*int32)(unsafe.Add(a, uint32(aI+2288)))
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if I == H {
		goto z
	}
	aJ = I + 8
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK != 0 {
		goto A
	}
z:
	bO = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bO, 16865825)
	a = m.M
	J = -1
e:
	if -1 < J {
		goto B
	}
	aP = 0
	bS = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*int32)(unsafe.Add(a, uint32(bS+88)))
	if aQ == aP {
		aR = aP
		goto C
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	aR = bT
C:
	bU = Fn4118(m, aR, u)
	a = m.M
	if bU == 0 {
		goto f
	}
	aS = 0
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = bV + 88
	s = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	if s == aS {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto b
	}
	Fn2144(m, s)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = l3
	aW = e + 1
	aX = e + -1
	aY = *(*int32)(unsafe.Add(a, _consts[3]))
	if Q != 52 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	bW = m.G0
	K = bW - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = b
	aZ = -5
	if aX == aZ {
		goto E
	}
	a0 = e + 0
F:
	a1 = -5
	if aW == a1 {
		goto G
	}
	a2 = e + 2
H:
	bX = Fn89(m, l0, aY, j, a0, j, a2, 17008929, b)
	a = m.M
	m.G0 = K + 16
f:
	N = -1
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		d = N
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba == 0 {
		be = N
		goto g
	}
	d = N
	goto a
p:
	Y = 20162860
	goto q
r:
	Z = (l2 - l1) & 3
	if Z != 0 {
		goto I
	}
	ah = l1
	x = t
	y = k
J:
	if 4294967292 < uint32(l1-l2) {
		A = x
		l = y
		goto K
	}
	i = ah
	ai = x
	aj = y
L:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bq = base.B2i32(ak == 10)
	if ak == 10 {
		goto M
	}
	al = ai + 4
N:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	br = base.B2i32(am == 10)
	if am == 10 {
		goto O
	}
	an = al
P:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	bs = base.B2i32(ao == 10)
	if ao == 10 {
		goto Q
	}
	ap = an
R:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	bt = base.B2i32(aq == 10)
	if aq == 10 {
		goto S
	}
	z = ap
T:
	ar = aj + bq + br + bs + bt
	as = i + 4
	if as != l2 {
		i = as
		ai = z
		aj = ar
		goto L
	}
	A = z
	l = ar
K:
	if l != k {
		e = A
		j = l
		goto y
	}
	at = A
	au = l
	goto s
I:
	v = l1
	aa = t
	ab = k
	ac = Z
U:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bp = base.B2i32(ad == 10)
	if ad == 10 {
		goto V
	}
	w = aa + 1
W:
	ae = v + 1
	af = ab + bp
	ag = ac + -1
	if ag != 0 {
		v = ae
		aa = w
		ab = af
		ac = ag
		goto U
	}
	ah = ae
	x = w
	y = af
	goto J
V:
	w = 0
	goto W
M:
	al = 3
	goto N
O:
	an = 2
	goto P
Q:
	ap = 1
	goto R
S:
	z = 0
	goto T
t:
	ay = aw + 16
	goto u
x:
	C = 0
	aC = C
	p = C
	D = C
X:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(ay+D))))
	switch E + -34 {
	case 0, 5:
		goto Y
	default:
		G = p
		goto d
	}
v:
	bF = *(*int32)(unsafe.Add(a, uint32(az+8)))
	aB = bF
	goto w
Z:
	G = aD
	goto d
Y:
	if p != 0 {
		goto aa
	}
	F = E
ab:
	aD = p + base.B2i32(E == F&255)
	aE = D + 1
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	bG = m.G0
	q = bG - 16
	m.G0 = q
	aG = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+87))))
	if bH&8 != 0 {
		goto ac
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	bK = Fn4103(m, bJ, 16944285, q)
	a = m.M
	aH = -1
ad:
	m.G0 = q + 16
	if aE < aH {
		aC = F
		p = aD
		D = aE
		goto X
	}
	goto Z
aa:
	F = aC
	goto ab
ac:
	bL = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	aH = bL
	goto ad
g:
	Fn2144(m, c)
	a = m.M
	d = be
	goto a
B:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		d = H
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	bd = 0
	if bc != 0 {
		d = bd
		goto a
	}
	be = bd
	goto g
A:
	bP = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4606(m, aK+5576)
	a = m.M
	if u != 0 {
		goto ae
	}
	aL = bP
af:
	aM = 0
	r = Fn3420(m, I, aL, c, bM, j, bN, H, aM, aM)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bR = Fn4609(m, bQ+5576)
	a = m.M
	if r != 0 {
		goto ag
	}
	J = -1
	goto e
ae:
	aL = u
	goto af
ag:
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aO
	if aO != 0 {
		goto h
	}
	Fn2144(m, r)
	a = m.M
h:
	J = 0
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	a3 = 16
	a4 = b + a3
	bY = m.G0
	L = bY - a3
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = a4
	a5 = -5
	if aX == a5 {
		goto ah
	}
	a6 = e + 0
ai:
	a7 = -5
	if aW == a7 {
		goto aj
	}
	a8 = e + 2
ak:
	bZ = Fn89(m, l0, aY, j, a6, j, a8, 17009163, a4)
	a = m.M
	m.G0 = L + 16
	goto f
E:
	a0 = aZ
	goto F
G:
	a2 = a1
	goto H
ah:
	a6 = a5
	goto ai
aj:
	a8 = a7
	goto ak
}
func Fn561(m *base.Module, l0 int32) int32 {
	a := m.M
	var bK, d, aj, ak, al, bL, am, bM, x, an, ao, p, ap, O, aq, c int32
	var ar, bN, P, bO, bP, as, at, Q, au, av, bQ, R, y, S, bR, aw int32
	var ax, I, ay, az, q, aA, aB, J, aC, aD, z, bS, aE, aF, aG, aH int32
	var K, aI, aJ, A, aK, aL, bT, h, bU, B, bV, aM, aN, aO, aP, L int32
	var aQ, aR, C, aS, aT, aU, aV, T, bW, g, e, aW, n, aX, aY, aZ int32
	var bX, a0, a1, a2, a3, a4, a5, a6, bY, bZ, b0, D, a7, U, V, a8 int32
	var a9, b1, j, r, ba, bb, bc, bd, be, E, W, b2, b3, bf, bg, s int32
	var bh, X, Y, bi, bj, bk, Z, bl, b4, bm, aa, ab, ac, ad, bn, bo int32
	var b5, k, t, bp, bq, br, bs, bt, F, ae, b6, b7, bu, bv, u, b8 int32
	var N, i, b9, ca, cb, cc, cd, o, bw, ce, bx, G, af, f, by, ag int32
	var ah, bz, bA, cf, l, v, bB, bC, bD, bE, bF, H, ai, cg, ch, bG int32
	var bH, w, bI, bJ, ci, cj, ck, cl, b int32
	_, _, _, _, _, _ = bP, b0, b3, b7, ch, cl
	bK = m.G0
	d = bK - 96
	m.G0 = d
	if l0 != 0 {
		goto A
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+88)))
	if al == aj {
		goto B
	}
	bL = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if bL != 0 {
		b = aj
		goto a
	}
B:
	am = 0
	bM = *(*int32)(unsafe.Add(a, _consts[5]))
	x = Fn3052(m, 16920368)
	a = m.M
	if x == am {
		goto i
	}
	Fn4107(m, ak, bM, x)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ao
	if ao != 0 {
		goto i
	}
	Fn2144(m, x)
	a = m.M
i:
	b = am
a:
	m.G0 = d + 96
	return b
A:
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p != 20189268 {
		goto C
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ap {
		b = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ap + 1
	b = l0
	goto a
C:
	O = *(*int32)(unsafe.Add(a, uint32(p+48)))
	if O == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(O+64)))
	if aq == 0 {
		goto D
	}
	c = m.T0[aq].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ar != 20189268 {
		goto E
	}
	b = c
	goto a
f:
	b = 0
	goto a
q:
	aU = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if aU&268435456 == 0 {
		goto F
	}
	aV = 10
	T = 0
	bW = m.G0
	g = bW - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = T
	e = Fn3150(m, l0)
	a = m.M
	if e == T {
		D = T
		goto g
	}
	aW = Fn3114(m, e, g+8)
	a = m.M
	n = Fn1686(m, aW, g+12, aV)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aX == 0 {
		goto r
	}
	if n != 0 {
		goto G
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ == 0 {
		a4 = e
		goto s
	}
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[6]))
	b0 = Fn4103(m, bZ, 16979875, g)
	a = m.M
	D = bY
g:
	m.G0 = g + 16
	b = D
	goto a
D:
	bT = *(*int32)(unsafe.Add(a, uint32(O+132)))
	if bT == 0 {
		goto q
	}
	h = Fn507(m, l0)
	a = m.M
	if h == 0 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bU != 20189268 {
		goto H
	}
	b = h
	goto a
E:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ar+87))))
	if bN&1 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	P = 0
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	bP = Fn4103(m, bO, 16973160, d+16)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		b = P
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		b = P
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = P
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = c
	Q = 0
	au = *(*int32)(unsafe.Add(a, _consts[7]))
	av = d + 32
	bQ = m.G0
	R = bQ - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = av
	y = Fn3064(m, 17010489, av)
	a = m.M
	if y != 0 {
		goto J
	}
	J = -1
j:
	m.G0 = R + 16
	if J == 0 {
		goto K
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		b = Q
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		b = Q
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = Q
	goto a
K:
	z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(z) {
		goto L
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aE = z & 3
	aF = bS * (1 - aE)
	if uint32(aF+-1025) < 4294966266 {
		aG = aE
		goto t
	}
	A = aF<<4 + 20252432
u:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		b = A
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		b = A
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = A
	goto a
J:
	S = 0
	bR = *(*int32)(unsafe.Add(a, _consts[4]))
	if au != 0 {
		goto M
	}
	aw = bR
N:
	ax = 0
	I = Fn3416(m, y, aw, 1, ax, ax)
	a = m.M
	if I != 0 {
		goto O
	}
	q = -1
k:
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		J = q
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		J = q
		goto j
	}
	Fn2144(m, y)
	a = m.M
	J = q
	goto j
O:
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		q = S
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = az
	if az != 0 {
		q = S
		goto k
	}
	Fn2144(m, I)
	a = m.M
	q = S
	goto k
M:
	aw = au
	goto N
t:
	aH = int32(uint32(z) >> 3)
	K = Fn1646(m, aH)
	a = m.M
	if K != 0 {
		goto P
	}
	A = 0
	goto u
L:
	aG = z & 3
	goto t
P:
	*(*int32)(unsafe.Add(a, uint32(K+8))) = aG | z&-8
	aI = aH << 2
	if aI == 0 {
		goto Q
	}
	aJ = 12
	base.MemoryCopy(m, K+aJ, c+aJ, aI)
Q:
	A = K
	goto u
H:
	B = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if 15 < uint32(B) {
		goto R
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aM = B & 3
	aN = bV * (1 - aM)
	if uint32(aN+-1025) < 4294966266 {
		aO = aM
		goto v
	}
	C = aN<<4 + 20252432
w:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		b = C
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		b = C
		goto a
	}
	Fn2144(m, h)
	a = m.M
	b = C
	goto a
v:
	aP = int32(uint32(B) >> 3)
	L = Fn1646(m, aP)
	a = m.M
	if L != 0 {
		goto S
	}
	C = 0
	goto w
R:
	aO = B & 3
	goto v
S:
	*(*int32)(unsafe.Add(a, uint32(L+8))) = aO | B&-8
	aQ = aP << 2
	if aQ == 0 {
		goto T
	}
	aR = 12
	base.MemoryCopy(m, L+aR, h+aR, aQ)
T:
	C = L
	goto w
F:
	if aU&134217728 == 0 {
		goto U
	}
	a7 = 16
	U = l0 + a7
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a8 = 10
	a9 = 0
	b1 = m.G0
	j = b1 - a7
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a9
	r = Fn1686(m, U, j+12, a8)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ba == a9 {
		s = r
		goto b
	}
	if r == 0 {
		goto l
	}
	if ba == U+V {
		s = r
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bc
	if bc != 0 {
		goto l
	}
	Fn2144(m, r)
	a = m.M
l:
	bd = 200
	if V < bd {
		goto V
	}
	be = bd
W:
	E = Fn740(m, U, be)
	a = m.M
	if E != 0 {
		goto X
	}
	s = 0
b:
	m.G0 = j + 16
	b = s
	goto a
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		D = n
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		D = n
		goto g
	}
	Fn2144(m, e)
	a = m.M
	D = n
	goto g
s:
	Fn2144(m, a4)
	a = m.M
	goto h
G:
	bX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aX == aW+bX {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto x
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto x
	}
	Fn2144(m, e)
	a = m.M
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto h
	}
	a4 = n
	goto s
U:
	if p == 20152128 {
		goto Y
	}
	bh = 20152128
	X = *(*int32)(unsafe.Add(a, uint32(p+172)))
	if X != 0 {
		goto Z
	}
	Y = p
aa:
	if Y != bh {
		goto ab
	}
	ab = 1
y:
	if ab == 0 {
		goto ac
	}
Y:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bn = 10
	bo = 0
	b5 = m.G0
	k = b5 - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bo
	t = Fn1686(m, ac, k+12, bn)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bp == bo {
		u = t
		goto c
	}
	if t == 0 {
		goto m
	}
	if bp == ac+ad {
		u = t
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto m
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto m
	}
	Fn2144(m, t)
	a = m.M
m:
	bs = 200
	if ad < bs {
		goto ad
	}
	bt = bs
ae:
	F = Fn740(m, ac, bt)
	a = m.M
	if F != 0 {
		goto af
	}
	u = 0
c:
	m.G0 = k + 16
	b = u
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = E
	W = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[6]))
	b3 = Fn4103(m, b2, 16979875, j)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		s = W
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	if bg != 0 {
		s = W
		goto b
	}
	Fn2144(m, E)
	a = m.M
	s = W
	goto b
V:
	be = V
	goto W
ac:
	b8 = Fn516(m, l0, d+52, 0)
	a = m.M
	if b8 != 0 {
		goto ag
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+52))
	i = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if -1 < i {
		goto ah
	}
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ca, 16907759)
	a = m.M
	f = b9
d:
	if f != 0 {
		goto ai
	}
	Fn515(m, d+52)
	a = m.M
	goto f
n:
	ab = aa
	goto y
Z:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if bk < 1 {
		aa = bj
		goto n
	}
	Z = X + 16
	bl = bk
aj:
	b4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if b4 == bh {
		goto ak
	}
	bm = bl + -1
	if bm == 0 {
		aa = bj
		goto n
	}
	Z = Z + 4
	bl = bm
	goto aj
al:
	aa = 0
	goto n
ab:
	bi = *(*int32)(unsafe.Add(a, uint32(Y+128)))
	if bi != 0 {
		Y = bi
		goto aa
	}
	goto al
ak:
	ab = 1
	goto y
af:
	*(*int32)(unsafe.Add(a, uint32(k))) = bn
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = F
	ae = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[6]))
	b7 = Fn4103(m, b6, 16979875, k)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bu {
		u = ae
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bv
	if bv != 0 {
		u = ae
		goto c
	}
	Fn2144(m, F)
	a = m.M
	u = ae
	goto c
ad:
	bt = ad
	goto ae
ag:
	ci = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	cl = Fn4103(m, ck, 17043974, d)
	a = m.M
	goto f
ai:
	by = 16
	ag = f + by
	ah = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bz = 10
	bA = 0
	cf = m.G0
	l = cf - by
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bA
	v = Fn1686(m, ag, l+12, bz)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bB == bA {
		w = v
		goto e
	}
	if v == 0 {
		goto o
	}
	if bB == ag+ah {
		w = v
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto o
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		goto o
	}
	Fn2144(m, v)
	a = m.M
o:
	bE = 200
	if ah < bE {
		goto am
	}
	bF = bE
an:
	H = Fn740(m, ag, bF)
	a = m.M
	if H != 0 {
		goto ao
	}
	w = 0
e:
	m.G0 = l + 16
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto z
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ != 0 {
		goto z
	}
	Fn2144(m, f)
	a = m.M
z:
	Fn515(m, d+52)
	a = m.M
	b = w
	goto a
ah:
	if N == 0 {
		goto ap
	}
	if i == 1 {
		cb = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
		f = cb*24 + 20268852
		goto d
	}
ap:
	if i == 0 {
		f = 20268832
		goto d
	}
	if !(uint32(i) < 2147483631) {
		cc = 0
		cd = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, cd, 16928966)
		a = m.M
		f = cc
		goto d
	}
	o = Fn2372(m, i+17)
	a = m.M
	if o == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 20154224
	bw = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < bw {
		goto ar
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = bw + 1
ar:
	Fn2197(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(o+8))) = i
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(o+i+16))) = uint8(ce)
	G = o
as:
	if N == 0 {
		af = G
		goto p
	}
	if i == 0 {
		af = G
		goto p
	}
	base.MemoryCopy(m, G+16, N, i)
	f = G
	goto d
p:
	f = af
	goto d
aq:
	bx = Fn4137(m)
	a = m.M
	if bx != 0 {
		G = bx
		goto as
	}
	af = 0
	goto p
ao:
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = H
	ai = 0
	cg = *(*int32)(unsafe.Add(a, _consts[6]))
	ch = Fn4103(m, cg, 16979875, l)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		w = ai
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		w = ai
		goto e
	}
	Fn2144(m, H)
	a = m.M
	w = ai
	goto e
am:
	bF = ah
	goto an
}
func Fn873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, e, C, am, an, h, ao, D, l, ap, E, t, F, d, aq int32
	var u, G, H, I, J, ar, as, K, at, f, n, au, v, av, aw, w int32
	var L, o, N, O, i, P, Q, ax, R, S, ay, az, x, T, aA, y int32
	var aB, U, V, aC, aD, W, aE, g, p, aF, z, aG, X, aH, A, Y int32
	var q, Z, aa, j, ab, ac, aI, ad, ae, aJ, aK, af, aL, ag, B, aM int32
	var c, r, aN, ah, s, aO, ai, aj, ak, k int32
	al = m.G0
	b = al - 64
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am | C
	an = Fn2179(m, e, b+60, l0, b+56)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if -1 < an {
		goto n
	}
	if h&1 != 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	D = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto g
	}
	Fn2144(m, h)
	a = m.M
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if l&1 != 0 {
		k = 0
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	E = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	t = 0
	if E == t {
		aj = t
		ak = l
		goto h
	}
	k = t
b:
	m.G0 = b + 64
	return k
h:
	Fn2144(m, ak)
	a = m.M
	k = aj
	goto b
n:
	F = -2
	d = h & F
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	u = aq & F
	if u != 0 {
		goto o
	}
	G = l2 + -1
	H = 4
	I = l1 + H
	J = *(*int32)(unsafe.Add(a, uint32(d+H)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(J+85))))
	if ar&8 == 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(J+28)))
	K = *(*int32)(unsafe.Add(a, uint32(d+as)))
	if K != 0 {
		goto q
	}
p:
	at = Fn850(m, e, d, I, G&2147483647, l3)
	a = m.M
	c = at
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r&1 != 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	ah = aN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto i
	}
	Fn2144(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s&1 != 0 {
		k = c
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		k = c
		goto b
	}
	aj = c
	ak = s
	goto h
o:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aB != u {
		goto r
	}
	U = l2 & 2147483647
	V = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(V+85))))
	if aC&8 == 0 {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(V+28)))
	W = *(*int32)(unsafe.Add(a, uint32(d+aD)))
	if W != 0 {
		goto t
	}
s:
	aE = Fn850(m, e, d, l1, U, l3)
	a = m.M
	c = aE
	goto a
q:
	f = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, I, G, l3)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if f != 0 {
		goto u
	}
	if n == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if au == 0 {
		goto j
	}
	c = 0
	goto a
u:
	if n == 0 {
		c = f
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if ax == 0 {
		c = f
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto k
	}
	Fn2144(m, f)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[5]))
	x = 16
	T = b + x
	aA = m.G0
	y = aA - x
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = T
	Fn4134(m, e, az, 16797469, T)
	a = m.M
	m.G0 = y + x
	c = ay
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	v = 0
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	aw = m.G0
	w = aw - 16
	m.G0 = w
	L = e + 88
	o = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b
	if o == v {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	if O != 0 {
		goto c
	}
	Fn2144(m, o)
	a = m.M
c:
	i = Fn3064(m, 16878702, b)
	a = m.M
	if i == 0 {
		goto d
	}
	Fn4107(m, e, av, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
d:
	m.G0 = w + 16
	c = v
	goto a
r:
	aM = Fn872(m, e, d, u, l1+4, l2+-1, l3)
	a = m.M
	c = aM
	goto a
t:
	g = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l1, U, l3)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if g != 0 {
		goto v
	}
	if p == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if aF == 0 {
		goto l
	}
	c = 0
	goto a
v:
	if p == 0 {
		c = g
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if aI == 0 {
		c = g
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto m
	}
	Fn2144(m, g)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	af = b + 48
	aL = m.G0
	ag = 16
	B = aL - ag
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = af
	Fn4134(m, e, aK, 16797469, af)
	a = m.M
	m.G0 = B + ag
	c = aJ
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	z = 0
	aG = *(*int32)(unsafe.Add(a, _consts[5]))
	X = b + 32
	aH = m.G0
	A = aH - 16
	m.G0 = A
	Y = e + 88
	q = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = z
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = X
	if q == z {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto e
	}
	Fn2144(m, q)
	a = m.M
e:
	j = Fn3064(m, 16878702, X)
	a = m.M
	if j == 0 {
		goto f
	}
	Fn4107(m, e, aG, j)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto f
	}
	Fn2144(m, j)
	a = m.M
f:
	m.G0 = A + 16
	c = z
	goto a
}
func Fn1137(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, d int32
	c = -552
c:
	b = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	e = Fn4809(m)
	a = m.M
	f = Fn2717(m, l0, b, 1, base.B2i32(l0 == e))
	a = m.M
	if 0 <= f {
		goto d
	}
	return -1
a:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if g != 377 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+148)))
	if h != 378 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+200))) = 379
b:
	d = c + 8
	if d != 0 {
		c = d
		goto c
	}
	goto a
	goto a
}
func Fn1414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, af, t, b, u, E, F, j, v, G, ag, ah, H, ai, w, I int32
	var J, c, k, K, aj, L, ak, al, f, am, N, an, l, n, O, x int32
	var y, P, z, Q, o, h, R, S, p, A, ao, T, ap, U, aq, V int32
	var ar, W, as, d, q, at, X, au, Y, av, aw, g, ax, Z, ay, r int32
	var aa, az, B, C, D, ab, ac, i, s, ad, e int32
	ae = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = Fn2165(m, l1)
	a = m.M
	if t == -1 {
		return -2
	}
	b = af & -2
	u = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if u < 1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+72)))
	if l2 != 0 {
		goto l
	}
	F = 0
	j = F
	v = E + 16
	G = F
m:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if ag != l1 {
		w = G
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+76)))
	H = 16
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+j+H))))
	if ai&H == 0 {
		e = j
		goto a
	}
	w = 1
n:
	I = j + 1
	if u != I {
		j = I
		v = v + 4
		G = w
		goto m
	}
	S = w
o:
	if S&1 != 0 {
		goto b
	}
	if l2 != 0 {
		goto p
	}
	p = 0
	A = 16
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b+72)))
	T = *(*int32)(unsafe.Add(a, uint32(ao+A)))
	ap = Fn2165(m, T)
	a = m.M
	if ap != t {
		goto d
	}
	U = Fn2162(m, T, l1, 2)
	a = m.M
	if 0 <= U {
		goto r
	}
	return -2
a:
	return e
e:
	if l3 == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	return d
g:
	ac = ab + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	i = D
	s = ac
	goto e
h:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		i = g
		s = C
		goto e
	}
	D = g
	ab = C
	goto g
t:
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if B < 1073741824 {
		D = r
		ab = B
		goto g
	}
	i = r
	s = B
	goto e
b:
	return -1
l:
	J = 0
	c = J
	k = 40
	K = J
u:
	aj = *(*int32)(unsafe.Add(a, uint32(E+k+-24)))
	if aj != l1 {
		n = K
		goto i
	}
	L = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+k)))
	f = al & -2
	if f == 0 {
		n = L
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(b+76)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(am+c+16))))
	if N == 128 {
		goto v
	}
	if N&64 == 0 {
		goto j
	}
v:
	an = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if an != 20155656 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if l != 0 {
		goto w
	}
	n = L
i:
	O = c + 1
	if u == O {
		S = n
		goto o
	}
	c = O
	k = k + 4
	K = n
	goto u
f:
	if l3 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	return c
k:
	Q = P + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
	o = Q
	h = z
	goto f
j:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		o = y
		h = f
		goto f
	}
	P = y
	z = f
	goto k
w:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if x < 1073741824 {
		P = x
		z = l
		goto k
	}
	o = x
	h = l
	goto f
x:
	if 1073741823 < o {
		e = c
		goto a
	}
	R = o + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		e = c
		goto a
	}
	Fn2144(m, h)
	a = m.M
	return c
p:
	d = 0
	q = 40
y:
	at = *(*int32)(unsafe.Add(a, uint32(b+72)))
	X = *(*int32)(unsafe.Add(a, uint32(at+q+-24)))
	au = Fn2165(m, X)
	a = m.M
	if au != t {
		goto c
	}
	Y = Fn2162(m, X, l1, 2)
	a = m.M
	if 0 <= Y {
		goto z
	}
	return -2
d:
	W = p + 1
	as = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if W < as {
		p = W
		A = A + 4
		goto q
	}
	goto b
r:
	if U == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b+76)))
	V = 16
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+p+V))))
	if ar&V == 0 {
		e = p
		goto a
	}
	goto d
c:
	aa = d + 1
	az = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if aa < az {
		d = aa
		q = q + 4
		goto y
	}
	goto b
z:
	if Y == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+q)))
	g = aw & -2
	if g == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+76)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(ax+d+16))))
	if Z == 128 {
		goto A
	}
	if Z&64 == 0 {
		goto h
	}
A:
	ay = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ay != 20155656 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if r != 0 {
		goto t
	}
	goto c
s:
	if 1073741823 < s {
		e = d
		goto a
	}
	ad = s + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		e = d
		goto a
	}
	Fn2144(m, i)
	a = m.M
	e = d
	goto a
}
func Fn1442(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, aB, G, c, q, r, s, aC, d, t, aD, aE, aF, H, I, e int32
	var aG, J, K, aH, L, aI, N, O, aJ, P, Q, R, aK, h, S, T int32
	var U, i, j, u, V, W, v, X, Y, aL, aM, Z, aa, b, ab, aN int32
	var k, ac, ad, w, ae, aO, af, ag, x, ah, aP, ai, y, aj, z, ak int32
	var A, al, aQ, am, l, an, n, ao, o, ap, aq, B, p, ar, as, at int32
	var C, au, aR, aS, av, aT, aw, D, E, ax, aU, aV, aW, aX, ay, F int32
	var az, f int32
	var aA int64
	_ = aJ
	g = 0
	aB = m.G0
	G = 16
	c = aB - G
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = 20280032
	s = c + 12
	aC = m.G0
	d = aC - G
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if t == 20193232 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if aD&536870912 != 0 {
		goto b
	}
	aE = Fn2627(m, t, 20193232)
	a = m.M
	if aE != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	u = -1
e:
	m.G0 = d + 16
	if u < 0 {
		f = g
		goto a
	}
	V = 20184656
	W = 0
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	X = *(*int32)(unsafe.Add(a, _consts[14]))
	if v&4 == W {
		aa = X
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, _consts[15]))
	aL = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	aM = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	Z = aL + aM
	aa = X + Z<<2 + (Z+3)&-4 + 4
k:
	b = Fn4221(m, aa, (int32(uint32(v)>>14)&1+base.B2i32(v&24 != W))<<3)
	a = m.M
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = V
	ab = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < ab {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = ab + 1
l:
	Fn2197(m, b)
	a = m.M
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if aN&4 == 0 {
		goto f
	}
	Fn1893(m, b, V)
	a = m.M
f:
	if b != 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		f = g
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		f = g
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		f = g
		goto a
	}
	Fn2144(m, k)
	a = m.M
	f = g
a:
	m.G0 = c + 16
	return f
b:
	aF = *(*int32)(unsafe.Add(a, _consts[11]))
	if aF != 20225472 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, _consts[12]))
	if H != -1 {
		R = H
		goto g
	}
n:
	I = Fn2165(m, r)
	a = m.M
	if I != -1 {
		R = I
		goto g
	}
	e = Fn4125(m)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(e+4)))
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if aG == J {
		goto o
	}
	Fn4105(m, e)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	u = -1
	goto e
g:
	aK = Fn1781(m, q, r, R, d+12)
	a = m.M
	if aK != -3 {
		goto p
	}
	i = 0
	j = -1
d:
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	u = j
	goto e
o:
	K = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if K != 20193232 {
		goto q
	}
	N = 17036955
	O = J
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	aJ = Fn4103(m, O, N, d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
	goto c
q:
	aH = Fn2627(m, K, 20193232)
	a = m.M
	if aH != 0 {
		goto s
	}
	L = 17036996
t:
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	N = L
	O = aI
	goto r
s:
	L = 17036955
	goto t
p:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h == 0 {
		S = 0
		i = S
		j = S
		goto d
	}
	T = 1
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		i = h
		j = T
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
	i = h
	j = T
	goto d
m:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ae {
		af = w
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ae + 1
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = aO
u:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = af
	ag = l0 + 4
	x = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ah {
		ai = x
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ah + 1
	aP = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = aP
v:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = ai
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aj {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aj + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ak + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	al = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < al {
		am = A
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = al + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	am = aQ
y:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = am
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if l == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if n == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ao + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if o == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = o
	aq = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < aq {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = aq + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = 20198636
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b+56))) = aA
	*(*int64)(unsafe.Add(a, uint32(b+44))) = aA
	B = 0
	p = *(*int32)(unsafe.Add(a, _consts[18]))
	ar = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	as = ar + 4
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	C = b + -8
	*(*int32)(unsafe.Add(a, uint32(at))) = C
	au = b + -4
	aR = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at | aR&3
	*(*int32)(unsafe.Add(a, uint32(b+72))) = B
	*(*int32)(unsafe.Add(a, uint32(b+68))) = 626
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = aS
	*(*int32)(unsafe.Add(a, uint32(b+64))) = B
	av = p + 3824
	aT = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aT + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ar
	*(*int32)(unsafe.Add(a, uint32(as))) = C
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[19]))))
	if aw == B {
		goto A
	}
	D = aw
	E = p + 4464
B:
	if D&1 == 0 {
		goto C
	}
	ax = 0
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, ax, b, ax)
	a = m.M
	if !(-1 < aV) {
		aW = *(*int32)(unsafe.Add(a, uint32(b+20)))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = aW
		*(*int32)(unsafe.Add(a, uint32(c))) = 16990247
		aX = m.G0
		ay = 16
		F = aX - ay
		m.G0 = F
		*(*int32)(unsafe.Add(a, uint32(F)+12)) = c
		Fn4120(m, 16875422, c, 0)
		a = m.M
		m.G0 = F + ay
	}
C:
	az = int32(uint32(D)>>1) & 127
	if az != 0 {
		D = az
		E = E + 4
		goto B
	}
A:
	f = b
	goto a
}
func Fn1815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, c, A, l, g, n, B, C, D, E, F, G, H, o, I, f int32
	var J, K, L, N, O, P, Q, R, p, S, T, U, V, W, X, Y int32
	var Z, q, aa, b, ab, ar, d, ac, ad, r, s, i, j, as, t, u int32
	var ae, v, af, at, w, x, y, ag, ah, ai, au, aj, ak, av, aw, ax int32
	var h, ay, al, az, am, aA, z, aB, k, an, ao, ap, aq int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	c = e + 20
	A = -1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	g = int32(int64(A<<(uint(l)%32)) ^ int64(A))
	if 7 < uint32(l) {
		goto f
	}
	n = l1 & g
	B = int32(*(*int8)(unsafe.Add(a, uint32(c+n))))
	if l2 != B {
		goto g
	}
	b = n
a:
	ab = l0 + 8
	ar = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ar + -1
	d = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if d == 0 {
		goto h
	}
	ac = 0
	ad = 2
	*(*int32)(unsafe.Add(a, uint32(d+l2<<(uint(ad)%32)+4))) = ac
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	i = ac
i:
	j = i + 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d+r<<(uint(ad)%32)+i+4))))
	if l2 != as {
		i = j
		goto i
	}
	t = i + 0
	u = s + -1
	if u <= t {
		goto c
	}
	ae = s - j
	if ae&3 == 0 {
		x = t
		goto j
	}
	v = 0
k:
	af = d + r<<2 + j + v
	at = int32(*(*uint8)(unsafe.Add(a, uint32(af+4))))
	*(*uint8)(unsafe.Add(a, uint32(af+3))) = uint8(at)
	w = v + 1
	if (t^-1+s)&3 != w {
		v = w
		goto k
	}
	x = j + w + -1
j:
	if uint32(ae+-1) < 3 {
		goto c
	}
	y = d + r<<2
	ag = u
l:
	ah = y + x
	ai = 4
	au = *(*int32)(unsafe.Add(a, uint32(ah+5)))
	*(*int32)(unsafe.Add(a, uint32(ah+ai))) = au
	aj = ag + -4
	if x != aj {
		y = y + ai
		ag = aj
		goto l
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(u)
b:
	ap = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = aq
	if aq != 0 {
		goto d
	}
	Fn2144(m, l3)
	a = m.M
d:
	return
f:
	f = l1 & g
	if 15 < uint32(l) {
		goto m
	}
	J = int32(*(*int16)(unsafe.Add(a, uint32(c+f<<1))))
	if l2 != J {
		goto n
	}
	b = f
	goto a
g:
	C = l1
	D = n
	E = B
o:
	F = -1
	if E == F {
		b = F
		goto a
	}
	G = 5
	H = int32(uint32(C) >> (uint(G) % 32))
	o = (D*G + H + 1) & g
	I = int32(*(*int8)(unsafe.Add(a, uint32(c+o))))
	if l2 != I {
		C = H
		D = o
		E = I
		goto o
	}
	b = o
	goto a
m:
	T = *(*int32)(unsafe.Add(a, uint32(c+f<<2)))
	if T != l2 {
		goto p
	}
	b = f
	goto a
n:
	K = l1
	L = f
	N = J
q:
	O = -1
	if N == O {
		b = O
		goto a
	}
	P = 5
	Q = int32(uint32(K) >> (uint(P) % 32))
	R = 1
	p = (L*P + Q + R) & g
	S = int32(*(*int16)(unsafe.Add(a, uint32(c+p<<(uint(R)%32)))))
	if l2 != S {
		K = Q
		L = p
		N = S
		goto q
	}
	b = p
	goto a
p:
	U = l1
	V = f
	W = T
r:
	X = -1
	if W == X {
		b = X
		goto a
	}
	Y = 5
	Z = int32(uint32(U) >> (uint(Y) % 32))
	q = (V*Y + Z + 1) & g
	aa = *(*int32)(unsafe.Add(a, uint32(c+q<<2)))
	if aa != l2 {
		U = Z
		V = q
		W = aa
		goto r
	}
	b = q
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	if 7 < uint32(ak) {
		goto s
	}
	av = 254
	*(*uint8)(unsafe.Add(a, uint32(c+b))) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	h = aw
e:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	al = int32(int64(h)+int64(int32(1)<<(uint(ay)%32))) + 20
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	if az == 0 {
		goto t
	}
	am = al + l2<<3
	aA = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(am))) = 0
	k = aA
u:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto b
	}
	Fn2144(m, k)
	a = m.M
	goto b
s:
	if !(15 < uint32(ak)) {
		ax = 65534
		*(*uint16)(unsafe.Add(a, uint32(c+b<<1))) = uint16(ax)
		h = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+b<<2))) = -2
	h = e
	goto e
t:
	z = al + l2*12
	*(*int32)(unsafe.Add(a, uint32(z+8))) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(z+4)))
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	k = aB
	goto u
}
func Fn1860(m *base.Module, l0 int32) int32 {
	a := m.M
	var at, c8, c, au, bp, av, c9, bq, aw, da, U, ax, db, ay, br, dc int32
	var bs, dd, z, az, bt, bu, de, df, bv, dg, bw, bx, dh, by, A, di int32
	var dj, aA, dk, aB, V, dl, bz, dm, bA, bB, dn, do, bC, dp, bD, aC int32
	var dq, dr, ds, W, aD, dt, du, bE, dv, e, bF, dw, X, bG, bH, Y int32
	var dx, dy, dz, b, B, dA, dB, bI, dC, dD, r, aE, dE, dF, aF, bJ int32
	var bK, bL, bM, bN, aG, dG, dH, h, aH, aI, dI, bO, dJ, bP, dK, bQ int32
	var bR, dL, dM, C, Z, aJ, dN, bS, dO, aa, aK, bT, bU, dP, ab, aL int32
	var bV, bW, dQ, aM, aN, aO, o, bX, g, bY, k, bZ, dR, dS, dT, D int32
	var dU, b0, b1, ac, E, dV, dW, b2, dX, dY, s, aP, dZ, d0, aQ, b3 int32
	var F, d1, d2, b4, d3, d4, t, aR, d5, d6, aS, b5, d7, d8, d9, G int32
	var ea, b6, b7, ad, b8, b9, ca, cb, cc, cd, ce, cf, aT, eb, ec, i int32
	var aU, aV, ed, cg, ee, ch, ef, ci, cj, eg, eh, H, ae, aW, ei, ck int32
	var ej, af, aX, cl, cm, ek, ag, aY, cn, co, el, aZ, a0, a1, p, cp int32
	var f, cq, l, cr, I, em, en, cs, eo, ep, u, a2, eq, er, a3, ct int32
	var J, es, et, cu, eu, ev, v, a4, ew, ex, a5, cv, ey, ez, eA, K int32
	var eB, cw, cx, ah, L, eC, eD, cy, eE, eF, w, a6, eG, eH, a7, cz int32
	var N, eI, eJ, cA, eK, eL, x, a8, eM, eN, a9, cB, eO, eP, eQ, O int32
	var eR, cC, cD, ai, cE, cF, cG, cH, cI, cJ, cK, cL, ba, eS, eT, j int32
	var bb, bc, eU, cM, eV, cN, eW, cO, cP, eX, eY, P, aj, bd, eZ, cQ int32
	var e0, ak, be, cR, cS, e1, al, bf, cT, cU, e2, bg, bh, bi, q, cV int32
	var Q, e3, e4, cW, e5, e6, y, bj, e7, e8, bk, cX, e9, d, fa, cY int32
	var R, fb, fc, bl, fd, bm, am, fe, cZ, ff, an, c0, c1, ao, fg, fh int32
	var c2, c3, S, ap, c4, c5, fi, c6, T, fj, fk, bn, fl, bo, aq, fm int32
	var c7, fn, fo, ar, fp, fq, n int32
	var as int64
	_, _, _ = dm, ff, fn
	at = 0
	c8 = m.G0
	c = c8 - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	au = Fn4796(m)
	a = m.M
	if au != 0 {
		goto Y
	}
	az = 0
Z:
	if az == 0 {
		goto aa
	}
	if az < 1 {
		n = at
		goto b
	}
	bt = 16781238
	bu = Fn12685(m, bt)
	a = m.M
	if -1 < bu {
		goto ab
	}
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, df, 16900328)
	a = m.M
	bw = de
ac:
	n = bw
b:
	m.G0 = c + 16
	return n
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bx != 0 {
		goto ad
	}
	dh = Fn4125(m)
	a = m.M
	by = Fn4796(m)
	a = m.M
	if by == 0 {
		goto c
	}
	A = Fn1801(m, by, 20276392)
	a = m.M
	if A == 0 {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(A+4)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di+87))))
	if dj&2 == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if aA+-1 < 0 {
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(A+12)))
	aB = aA<<2 + dk + -4
	V = aA
ae:
	dl = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dl == l0 {
		goto af
	}
	bz = V + -1
	if bz < 1 {
		goto c
	}
	aB = aB + -4
	V = bz
	goto ae
Y:
	bp = Fn1801(m, au, 20276392)
	a = m.M
	if bp != 0 {
		U = bp
		goto ag
	}
	av = -1
	c9 = Fn4117(m)
	a = m.M
	if c9 != 0 {
		z = av
		goto i
	}
	bq = 0
	aw = Fn1558(m, bq)
	a = m.M
	if aw == bq {
		z = av
		goto i
	}
	da = Fn1804(m, au, 20276392, aw)
	a = m.M
	if da < 0 {
		z = av
		goto i
	}
	U = aw
ag:
	ax = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if ax+-1 < 0 {
		goto ah
	}
	db = *(*int32)(unsafe.Add(a, uint32(U+12)))
	ay = ax<<2 + db + -4
	br = ax
ai:
	dc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dc == l0 {
		z = 1
		goto i
	}
	bs = br + -1
	if 1 <= bs {
		ay = ay + -4
		br = bs
		goto ai
	}
ah:
	dd = Fn1567(m, U, l0)
	a = m.M
	z = dd >> 31
i:
	az = z
	goto Z
ab:
	bv = 0
	dg = Fn3050(m, bt, bu, 1, bv, bv)
	a = m.M
	bw = dg
	goto ac
ad:
	aC = bx * 6
	if -1 < aC {
		goto aj
	}
	dq = 0
	dr = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, dr, 16908126)
	a = m.M
	b = dq
j:
	if b != 0 {
		goto ak
	}
	d = 0
a:
	fa = Fn4125(m)
	a = m.M
	cY = Fn4796(m)
	a = m.M
	if cY == 0 {
		goto d
	}
	R = Fn1801(m, cY, 20276392)
	a = m.M
	if R == 0 {
		goto d
	}
	fb = *(*int32)(unsafe.Add(a, uint32(R+4)))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(fb+87))))
	if fc&2 == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if bl+-1 < 0 {
		goto d
	}
	fd = *(*int32)(unsafe.Add(a, uint32(R+12)))
	bm = bl<<2 + fd + -4
	am = bl
al:
	fe = *(*int32)(unsafe.Add(a, uint32(bm)))
	if fe == l0 {
		goto am
	}
	cZ = am + -1
	if cZ < 1 {
		goto d
	}
	bm = bm + -4
	am = cZ
	goto al
an:
	bA = 16781171
	bB = Fn12685(m, bA)
	a = m.M
	if -1 < bB {
		goto ao
	}
	dn = 0
	do = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, do, 16900328)
	a = m.M
	bD = dn
ap:
	n = bD
	goto b
c:
	Fn4105(m, dh)
	a = m.M
	goto an
af:
	dm = Fn1573(m, A, V+-1, V, 0)
	a = m.M
	goto c
ao:
	bC = 0
	dp = Fn3050(m, bA, bB, 1, bC, bC)
	a = m.M
	bD = dp
	goto ap
aq:
	fi = Fn4125(m)
	a = m.M
	c6 = Fn4796(m)
	a = m.M
	if c6 == 0 {
		goto e
	}
	T = Fn1801(m, c6, 20276392)
	a = m.M
	if T == 0 {
		goto e
	}
	fj = *(*int32)(unsafe.Add(a, uint32(T+4)))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj+87))))
	if fk&2 == 0 {
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if bn+-1 < 0 {
		goto e
	}
	fl = *(*int32)(unsafe.Add(a, uint32(T+12)))
	bo = bn<<2 + fl + -4
	aq = bn
ar:
	fm = *(*int32)(unsafe.Add(a, uint32(bo)))
	if fm == l0 {
		goto as
	}
	c7 = aq + -1
	if c7 < 1 {
		goto e
	}
	bo = bo + -4
	aq = c7
	goto ar
ak:
	B = 123
	dA = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(dA) < uint32(B) {
		goto at
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bI = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < dB-bI {
		r = bI
		goto u
	}
at:
	dC = Fn2996(m, b, 1, B)
	a = m.M
	if 0 <= dC {
		goto au
	}
	bJ = -1
av:
	if bJ < 0 {
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	bK = 4
	bL = c + bK
	bM = c + 12
	bN = c + 8
	aG = *(*int32)(unsafe.Add(a, uint32(l0+bK)))
	if aG == 20193232 {
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aG+84)))
	if dG&536870912 != 0 {
		goto k
	}
	dH = Fn2627(m, aG, 20193232)
	a = m.M
	if dH != 0 {
		goto k
	}
	bX = 0
aw:
	if bX == 0 {
		goto v
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bY + 1
ax:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bZ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ + 1
ay:
	if g != 0 {
		goto az
	}
	dR = Fn3006(m, b, 16998968, 6)
	a = m.M
	ac = dR
l:
	if ac < 0 {
		d = g
		goto a
	}
	E = 58
	dV = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(dV) < uint32(E) {
		goto aA
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b+16)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < dW-b2 {
		s = b2
		goto w
	}
aA:
	dX = Fn2996(m, b, 1, E)
	a = m.M
	if 0 <= dX {
		goto aB
	}
	b3 = -1
aC:
	if b3 < 0 {
		d = g
		goto a
	}
	F = 32
	d1 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(d1) < uint32(F) {
		goto aD
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < d2-b4 {
		t = b4
		goto x
	}
aD:
	d3 = Fn2996(m, b, 1, F)
	a = m.M
	if 0 <= d3 {
		goto aE
	}
	b5 = -1
aF:
	if b5 < 0 {
		d = g
		goto a
	}
	if k != 0 {
		goto aG
	}
	d7 = Fn3006(m, b, 16998968, 6)
	a = m.M
	ad = d7
m:
	if ad < 0 {
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b8 {
		goto y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b9
	if b9 != 0 {
		goto y
	}
	Fn2144(m, g)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cb
	if cb != 0 {
		goto z
	}
	Fn2144(m, k)
	a = m.M
z:
	cc = 4
	cd = c + cc
	ce = c + 12
	cf = c + 8
	aT = *(*int32)(unsafe.Add(a, uint32(l0+cc)))
	if aT == 20193232 {
		goto n
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aT+84)))
	if eb&536870912 != 0 {
		goto n
	}
	ec = Fn2627(m, aT, 20193232)
	a = m.M
	if ec != 0 {
		goto n
	}
	cp = 0
aH:
	if cp == 0 {
		goto v
	}
aI:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cq {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cq + 1
aJ:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cr {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cr + 1
aK:
	I = 44
	em = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(em) < uint32(I) {
		goto aL
	}
	en = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cs = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < en-cs {
		u = cs
		goto A
	}
aL:
	eo = Fn2996(m, b, 1, I)
	a = m.M
	if 0 <= eo {
		goto aM
	}
	ct = -1
aN:
	if ct < 0 {
		d = f
		goto a
	}
	J = 32
	es = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(es) < uint32(J) {
		goto aO
	}
	et = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cu = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < et-cu {
		v = cu
		goto B
	}
aO:
	eu = Fn2996(m, b, 1, J)
	a = m.M
	if 0 <= eu {
		goto aP
	}
	cv = -1
aQ:
	if cv < 0 {
		d = f
		goto a
	}
	if f != 0 {
		goto aR
	}
	ey = Fn3006(m, b, 16998968, 6)
	a = m.M
	ah = ey
o:
	if ah < 0 {
		d = f
		goto a
	}
	L = 58
	eC = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(eC) < uint32(L) {
		goto aS
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cy = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < eD-cy {
		w = cy
		goto C
	}
aS:
	eE = Fn2996(m, b, 1, L)
	a = m.M
	if 0 <= eE {
		goto aT
	}
	cz = -1
aU:
	if cz < 0 {
		d = f
		goto a
	}
	N = 32
	eI = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(eI) < uint32(N) {
		goto aV
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cA = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < eJ-cA {
		x = cA
		goto D
	}
aV:
	eK = Fn2996(m, b, 1, N)
	a = m.M
	if 0 <= eK {
		goto aW
	}
	cB = -1
aX:
	if cB < 0 {
		d = f
		goto a
	}
	if l != 0 {
		goto aY
	}
	eO = Fn3006(m, b, 16998968, 6)
	a = m.M
	ai = eO
p:
	if ai < 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cE {
		goto E
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cF
	if cF != 0 {
		goto E
	}
	Fn2144(m, f)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cG {
		goto F
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cH
	if cH != 0 {
		goto F
	}
	Fn2144(m, l)
	a = m.M
F:
	cI = 4
	cJ = c + cI
	cK = c + 12
	cL = c + 8
	ba = *(*int32)(unsafe.Add(a, uint32(l0+cI)))
	if ba == 20193232 {
		goto q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ba+84)))
	if eS&536870912 != 0 {
		goto q
	}
	eT = Fn2627(m, ba, 20193232)
	a = m.M
	if eT != 0 {
		goto q
	}
	cV = 0
aZ:
	if cV != 0 {
		goto aI
	}
v:
	Q = 125
	e3 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(e3) < uint32(Q) {
		goto a0
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cW = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < e4-cW {
		y = cW
		goto G
	}
a0:
	e5 = Fn2996(m, b, 1, Q)
	a = m.M
	if 0 <= e5 {
		goto a1
	}
	cX = -1
a2:
	if -1 < cX {
		goto aq
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = e9
	goto a
aj:
	ds = 0
	W = *(*int32)(unsafe.Add(a, _consts[18]))
	aD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[20])))
	if aD == ds {
		goto a3
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[20]))) = dt
	du = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[21]))) = du + -1
	e = aD
a4:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = as
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bF
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(e))) = as
	*(*int32)(unsafe.Add(a, uint32(e+28))) = 127
	if aC == bF {
		goto H
	}
	dw = Fn2996(m, e, aC, 127)
	a = m.M
	if -1 < dw {
		goto H
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if X == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bG {
		goto r
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bH
	if bH != 0 {
		goto r
	}
	Fn2144(m, X)
	a = m.M
r:
	Y = *(*int32)(unsafe.Add(a, _consts[18]))
	dx = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[21])))
	if dx != 0 {
		goto a5
	}
	dy = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(e))) = dy
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[21]))) = 1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[20]))) = e
	b = 0
	goto j
a3:
	bE = Fn2362(m, 36)
	a = m.M
	if bE != 0 {
		e = bE
		goto a4
	}
	dv = Fn4137(m)
	a = m.M
	b = dv
	goto j
H:
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(e+32))) = uint8(dz)
	b = e
	goto j
a5:
	Fn2365(m, e)
	a = m.M
	b = 0
	goto j
u:
	aE = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dE = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch dE + -1 {
	case 0:
		goto a6
	case 1:
		goto a7
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aE+r<<2))) = B
	aF = r
I:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aF + 1
	bJ = 0
	goto av
au:
	dD = *(*int32)(unsafe.Add(a, uint32(b+20)))
	r = dD
	goto u
a7:
	*(*uint16)(unsafe.Add(a, uint32(aE+r<<1))) = uint16(B)
	aF = r
	goto I
a6:
	*(*uint8)(unsafe.Add(a, uint32(aE+r))) = uint8(B)
	dF = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aF = dF
	goto I
k:
	h = *(*int32)(unsafe.Add(a, uint32(bL)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if aH == 0 {
		goto a8
	}
	aI = 0
	if h < aI {
		o = aI
		goto f
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if dI <= h {
		o = aI
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bO+5))))
	bP = aH + 4
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	bQ = 2
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bP+dK<<(uint(bQ)%32)+h))))
	dL = *(*int32)(unsafe.Add(a, uint32(int32(int64(bO)+int64(int32(1)<<(uint(dJ)%32)))+bR<<3+20)))
	dM = *(*int32)(unsafe.Add(a, uint32(bP+bR<<(uint(bQ)%32))))
	aM = h
	aN = dM
	aO = dL
J:
	*(*int32)(unsafe.Add(a, uint32(bL))) = aM + 1
	if bM == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = aO
a9:
	if bN == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = aN
ba:
	o = 1
f:
	bX = o
	goto aw
a8:
	C = 0
	if h < C {
		o = C
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	aJ = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	if aJ <= h {
		o = C
		goto f
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(Z+5))))
	bS = int32(int64(Z)+int64(int32(1)<<(uint(dN)%32))) + 20
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(Z+6))))
	if dO == 0 {
		goto bb
	}
	aa = bS + h<<3
	aK = h
bc:
	bT = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if bT != 0 {
		goto bd
	}
	bU = aK + 1
	if aJ != bU {
		aa = aa + 8
		aK = bU
		goto bc
	}
	o = C
	goto f
bb:
	ab = bS + h*12
	aL = h
be:
	bV = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if bV != 0 {
		goto bf
	}
	bW = aL + 1
	if aJ != bW {
		ab = ab + 12
		aL = bW
		goto be
	}
	o = C
	goto f
bd:
	dP = *(*int32)(unsafe.Add(a, uint32(aa)))
	aM = aK
	aN = bT
	aO = dP
	goto J
bf:
	dQ = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	aM = aL
	aN = bV
	aO = dQ
	goto J
az:
	dS = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if dS == 20189268 {
		dT = Fn1684(m, b, g, 10, 0)
		a = m.M
		ac = dT
		goto l
	}
	D = Fn2153(m, g)
	a = m.M
	if D == 0 {
		ac = -1
		goto l
	}
	dU = Fn3003(m, b, D)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b0 {
		goto K
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b1
	if b1 != 0 {
		goto K
	}
	Fn2144(m, D)
	a = m.M
K:
	ac = dU
	goto l
w:
	aP = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dZ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch dZ + -1 {
	case 0:
		goto bg
	case 1:
		goto bh
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aP+s<<2))) = E
	aQ = s
L:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aQ + 1
	b3 = 0
	goto aC
aB:
	dY = *(*int32)(unsafe.Add(a, uint32(b+20)))
	s = dY
	goto w
bh:
	*(*uint16)(unsafe.Add(a, uint32(aP+s<<1))) = uint16(E)
	aQ = s
	goto L
bg:
	*(*uint8)(unsafe.Add(a, uint32(aP+s))) = uint8(E)
	d0 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aQ = d0
	goto L
x:
	aR = *(*int32)(unsafe.Add(a, uint32(b+4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch d5 + -1 {
	case 0:
		goto bi
	case 1:
		goto bj
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aR+t<<2))) = F
	aS = t
M:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aS + 1
	b5 = 0
	goto aF
aE:
	d4 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	t = d4
	goto x
bj:
	*(*uint16)(unsafe.Add(a, uint32(aR+t<<1))) = uint16(F)
	aS = t
	goto M
bi:
	*(*uint8)(unsafe.Add(a, uint32(aR+t))) = uint8(F)
	d6 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aS = d6
	goto M
aG:
	d8 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if d8 == 20189268 {
		d9 = Fn1684(m, b, k, 10, 0)
		a = m.M
		ad = d9
		goto m
	}
	G = Fn2153(m, k)
	a = m.M
	if G == 0 {
		ad = -1
		goto m
	}
	ea = Fn3003(m, b, G)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b6 {
		goto N
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b7
	if b7 != 0 {
		goto N
	}
	Fn2144(m, G)
	a = m.M
N:
	ad = ea
	goto m
n:
	i = *(*int32)(unsafe.Add(a, uint32(cd)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if aU == 0 {
		goto bk
	}
	aV = 0
	if i < aV {
		p = aV
		goto g
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ed <= i {
		p = aV
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(cg+5))))
	ch = aU + 4
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	ci = 2
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ch+ef<<(uint(ci)%32)+i))))
	eg = *(*int32)(unsafe.Add(a, uint32(int32(int64(cg)+int64(int32(1)<<(uint(ee)%32)))+cj<<3+20)))
	eh = *(*int32)(unsafe.Add(a, uint32(ch+cj<<(uint(ci)%32))))
	aZ = i
	a0 = eh
	a1 = eg
O:
	*(*int32)(unsafe.Add(a, uint32(cd))) = aZ + 1
	if ce == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = a1
bl:
	if cf == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = a0
bm:
	p = 1
g:
	cp = p
	goto aH
bk:
	H = 0
	if i < H {
		p = H
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	aW = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	if aW <= i {
		p = H
		goto g
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(ae+5))))
	ck = int32(int64(ae)+int64(int32(1)<<(uint(ei)%32))) + 20
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ae+6))))
	if ej == 0 {
		goto bn
	}
	af = ck + i<<3
	aX = i
bo:
	cl = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if cl != 0 {
		goto bp
	}
	cm = aX + 1
	if aW != cm {
		af = af + 8
		aX = cm
		goto bo
	}
	p = H
	goto g
bn:
	ag = ck + i*12
	aY = i
bq:
	cn = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if cn != 0 {
		goto br
	}
	co = aY + 1
	if aW != co {
		ag = ag + 12
		aY = co
		goto bq
	}
	p = H
	goto g
bp:
	ek = *(*int32)(unsafe.Add(a, uint32(af)))
	aZ = aX
	a0 = cl
	a1 = ek
	goto O
br:
	el = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	aZ = aY
	a0 = cn
	a1 = el
	goto O
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	eq = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch eq + -1 {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a2+u<<2))) = I
	a3 = u
P:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = a3 + 1
	ct = 0
	goto aN
aM:
	ep = *(*int32)(unsafe.Add(a, uint32(b+20)))
	u = ep
	goto A
bt:
	*(*uint16)(unsafe.Add(a, uint32(a2+u<<1))) = uint16(I)
	a3 = u
	goto P
bs:
	*(*uint8)(unsafe.Add(a, uint32(a2+u))) = uint8(I)
	er = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a3 = er
	goto P
B:
	a4 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ew = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch ew + -1 {
	case 0:
		goto bu
	case 1:
		goto bv
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a4+v<<2))) = J
	a5 = v
Q:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = a5 + 1
	cv = 0
	goto aQ
aP:
	ev = *(*int32)(unsafe.Add(a, uint32(b+20)))
	v = ev
	goto B
bv:
	*(*uint16)(unsafe.Add(a, uint32(a4+v<<1))) = uint16(J)
	a5 = v
	goto Q
bu:
	*(*uint8)(unsafe.Add(a, uint32(a4+v))) = uint8(J)
	ex = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a5 = ex
	goto Q
aR:
	ez = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ez == 20189268 {
		eA = Fn1684(m, b, f, 10, 0)
		a = m.M
		ah = eA
		goto o
	}
	K = Fn2153(m, f)
	a = m.M
	if K == 0 {
		ah = -1
		goto o
	}
	eB = Fn3003(m, b, K)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cw {
		goto R
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cx
	if cx != 0 {
		goto R
	}
	Fn2144(m, K)
	a = m.M
R:
	ah = eB
	goto o
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	eG = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch eG + -1 {
	case 0:
		goto bw
	case 1:
		goto bx
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a6+w<<2))) = L
	a7 = w
S:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = a7 + 1
	cz = 0
	goto aU
aT:
	eF = *(*int32)(unsafe.Add(a, uint32(b+20)))
	w = eF
	goto C
bx:
	*(*uint16)(unsafe.Add(a, uint32(a6+w<<1))) = uint16(L)
	a7 = w
	goto S
bw:
	*(*uint8)(unsafe.Add(a, uint32(a6+w))) = uint8(L)
	eH = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a7 = eH
	goto S
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	eM = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch eM + -1 {
	case 0:
		goto by
	case 1:
		goto bz
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a8+x<<2))) = N
	a9 = x
T:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = a9 + 1
	cB = 0
	goto aX
aW:
	eL = *(*int32)(unsafe.Add(a, uint32(b+20)))
	x = eL
	goto D
bz:
	*(*uint16)(unsafe.Add(a, uint32(a8+x<<1))) = uint16(N)
	a9 = x
	goto T
by:
	*(*uint8)(unsafe.Add(a, uint32(a8+x))) = uint8(N)
	eN = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a9 = eN
	goto T
aY:
	eP = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if eP == 20189268 {
		eQ = Fn1684(m, b, l, 10, 0)
		a = m.M
		ai = eQ
		goto p
	}
	O = Fn2153(m, l)
	a = m.M
	if O == 0 {
		ai = -1
		goto p
	}
	eR = Fn3003(m, b, O)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cC {
		goto U
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cD
	if cD != 0 {
		goto U
	}
	Fn2144(m, O)
	a = m.M
U:
	ai = eR
	goto p
q:
	j = *(*int32)(unsafe.Add(a, uint32(cJ)))
	bb = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if bb == 0 {
		goto bA
	}
	bc = 0
	if j < bc {
		q = bc
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if eU <= j {
		q = bc
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(cM+5))))
	cN = bb + 4
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	cO = 2
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cN+eW<<(uint(cO)%32)+j))))
	eX = *(*int32)(unsafe.Add(a, uint32(int32(int64(cM)+int64(int32(1)<<(uint(eV)%32)))+cP<<3+20)))
	eY = *(*int32)(unsafe.Add(a, uint32(cN+cP<<(uint(cO)%32))))
	bg = j
	bh = eY
	bi = eX
V:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = bg + 1
	if cK == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = bi
bB:
	if cL == 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = bh
bC:
	q = 1
h:
	cV = q
	goto aZ
bA:
	P = 0
	if j < P {
		q = P
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bd = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	if bd <= j {
		q = P
		goto h
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aj+5))))
	cQ = int32(int64(aj)+int64(int32(1)<<(uint(eZ)%32))) + 20
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+6))))
	if e0 == 0 {
		goto bD
	}
	ak = cQ + j<<3
	be = j
bE:
	cR = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if cR != 0 {
		goto bF
	}
	cS = be + 1
	if bd != cS {
		ak = ak + 8
		be = cS
		goto bE
	}
	q = P
	goto h
bD:
	al = cQ + j*12
	bf = j
bG:
	cT = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if cT != 0 {
		goto bH
	}
	cU = bf + 1
	if bd != cU {
		al = al + 12
		bf = cU
		goto bG
	}
	q = P
	goto h
bF:
	e1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	bg = be
	bh = cR
	bi = e1
	goto V
bH:
	e2 = *(*int32)(unsafe.Add(a, uint32(al+4)))
	bg = bf
	bh = cT
	bi = e2
	goto V
G:
	bj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	e7 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch e7 + -1 {
	case 0:
		goto bI
	case 1:
		goto bJ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bj+y<<2))) = Q
	bk = y
W:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bk + 1
	cX = 0
	goto a2
a1:
	e6 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	y = e6
	goto G
bJ:
	*(*uint16)(unsafe.Add(a, uint32(bj+y<<1))) = uint16(Q)
	bk = y
	goto W
bI:
	*(*uint8)(unsafe.Add(a, uint32(bj+y))) = uint8(Q)
	e8 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bk = e8
	goto W
bK:
	if b == 0 {
		goto X
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if an == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c0 {
		goto s
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c1
	if c1 != 0 {
		goto s
	}
	Fn2144(m, an)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, _consts[18]))
	fg = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[21])))
	if fg != 0 {
		goto bL
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fh
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[21]))) = 1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[20]))) = b
bM:
	if d == 0 {
		goto t
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c2 {
		goto t
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c3
	if c3 != 0 {
		goto t
	}
	Fn2144(m, d)
	a = m.M
t:
	S = 0
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap == S {
		n = S
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c4 {
		n = S
		goto b
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c5
	if c5 != 0 {
		n = S
		goto b
	}
	Fn2144(m, ap)
	a = m.M
	n = S
	goto b
d:
	Fn4105(m, fa)
	a = m.M
	goto bK
am:
	ff = Fn1573(m, R, am+-1, am, 0)
	a = m.M
	goto d
X:
	goto bM
bL:
	Fn2365(m, b)
	a = m.M
	goto X
bN:
	fo = Fn3011(m, b)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[18]))
	fp = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[21])))
	if fp != 0 {
		goto bO
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fq
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[21]))) = 1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[20]))) = b
bP:
	n = fo
	goto b
e:
	Fn4105(m, fi)
	a = m.M
	goto bN
as:
	fn = Fn1573(m, T, aq+-1, aq, 0)
	a = m.M
	goto e
bO:
	Fn2365(m, b)
	a = m.M
	goto bP
}
func Fn1877(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, v, ak, al, am, an, n, b, f, o, ao, w, ap, x, y, aq int32
	var ar, as, p, z, at, A, B, h, q, C, D, E, F, i, r, G int32
	var H, I, J, K, j, k, c, L, N, au, O, P, d, Q, R, S int32
	var T, e, av, s, U, t, V, W, X, Y, Z, aa, ab, l, aw, ac int32
	var ad, ae, af, ag, ax, ah, ay, ai, aj, az, u int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g == 0 {
		return 0
	}
	v = l0 + 12
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	al = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ak != al {
		am = 0
		an = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, an, 16881432)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(v))) = -1
		return am
	}
	n = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if b < n {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(g+24)))
	o = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if o == 0 {
		goto g
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	w = o + 4
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	x = 2
	y = int32(*(*uint8)(unsafe.Add(a, uint32(w+ap<<(uint(x)%32)+b))))
	aq = *(*int32)(unsafe.Add(a, uint32(w+y<<(uint(x)%32))))
	j = b
	k = int32(int64(f)+int64(int32(1)<<(uint(ao)%32))) + y<<3 + 20
	c = aq
b:
	L = l0 + 24
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, au, 16885478)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		u = n
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		u = n
		goto c
	}
	Fn2144(m, g)
	a = m.M
	return 0
c:
	return u
h:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = -1
	*(*int32)(unsafe.Add(a, uint32(L))) = N + Q
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = j + Q
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if R != 20191148 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if S <= 1073741823 {
		goto j
	}
	return d
g:
	ar = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if ar <= b {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	p = int32(1) << (uint(as) % 32)
	z = int32(int64(f)+int64(p)) + 20
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	if at == 0 {
		goto k
	}
	A = z + b<<3
	B = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if B != 0 {
		j = b
		k = A
		c = B
		goto b
	}
	if b == 0 {
		goto a
	}
	h = int32(int64(p)+int64(b<<3)) + f + 12
	q = b + 1
l:
	C = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if C != 0 {
		goto m
	}
	D = q + -1
	if D < 2 {
		goto a
	}
	h = h + -8
	q = D
	goto l
k:
	E = z + b*12
	F = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if F != 0 {
		I = b
		J = E
		K = F
		goto d
	}
	if b == 0 {
		goto a
	}
	i = int32(int64(p)+int64(b*12)) + f + 8
	r = b + 1
n:
	G = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if G != 0 {
		goto o
	}
	H = r + -1
	if H < 2 {
		goto a
	}
	i = i + -12
	r = H
	goto n
m:
	j = q + -2
	k = h
	c = C
	goto b
d:
	j = I
	k = J + 4
	c = K
	goto b
o:
	I = r + -2
	J = i
	K = G
	goto d
i:
	if R != 20191572 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T <= 1073741823 {
		goto q
	}
	return c
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
	return d
p:
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if av != 1 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+20)))
	U = e + 16
	t = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
s:
	*(*int32)(unsafe.Add(a, uint32(U))) = d
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
t:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = c
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
u:
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	if Z != 0 {
		goto e
	}
	Fn2144(m, t)
	a = m.M
e:
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	if ab != 0 {
		goto f
	}
	Fn2144(m, s)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	l = e + -8
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if aw != 0 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, _consts[18]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3836)))
	ae = ad + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = l
	ag = e + -4
	ax = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | ax&3
	ah = ac + 3824
	ay = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ay + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = l
v:
	return e
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
	return c
r:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
w:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
x:
	az = Fn2574(m, d, c)
	a = m.M
	u = az
	goto c
}
func Fn1880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bA, l, w, ag, x, y, ah, ai, aj, z, ak, bB, al, A, B, C int32
	var am, D, E, an, ao, ap, F, aq, bC, ar, G, p, as, at, c, j int32
	var au, bD, n, av, bE, aw, bF, d, q, ax, bG, bH, bI, ay, bJ, o int32
	var bK, az, H, r, bL, aA, bM, aB, I, s, bN, aC, t, bO, aD, k int32
	var bP, u, aE, J, K, aF, aG, aH, L, aI, bQ, aJ, N, O, P, aK int32
	var Q, R, aL, aM, aN, S, aO, bR, aP, T, U, aQ, bS, v, bT, aR int32
	var aS, aT, V, g, h, aU, aV, aW, aX, W, aY, bU, aZ, bV, b, i int32
	var a0, a1, X, a2, Y, Z, a3, a4, a5, aa, a6, bW, a7, ab, ac, a8 int32
	var a9, ba, f, bb, bc, bX, bY, bd, bZ, b0, b1, b2, b3, be, bf, bg int32
	var bh, ad, bi, b4, bj, b5, b6, ae, bk, bl, bm, bn, bo, bp, b7, bq int32
	var b8, br, bs, bt, bu, bv, bw, bx, af, by, bz, e int32
	_ = bT
	bA = m.G0
	l = bA - 16
	m.G0 = l
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if w != 20192056 {
		goto z
	}
	c = l1
	j = l0
d:
	au = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if au != 0 {
		goto A
	}
	n = 0
B:
	av = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if av != 20213584 {
		u = av
		goto k
	}
	bE = Fn501(m, c)
	a = m.M
	if bE < n {
		goto C
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(l))) = j
	bF = m.G0
	d = bF - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if c == aw {
		goto D
	}
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c | ay
	bJ = Fn2179(m, q, d+12, 20292216, d+8)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if -1 < bJ {
		goto E
	}
	if o&1 != 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	az = bK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto l
	}
	Fn2144(m, o)
	a = m.M
l:
	H = 0
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r&1 != 0 {
		k = H
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = bL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		k = H
		goto b
	}
	Fn2144(m, r)
	a = m.M
	k = H
b:
	m.G0 = d + 16
	e = k
a:
	m.G0 = l + 16
	return e
z:
	ag = 20192056
	x = *(*int32)(unsafe.Add(a, uint32(w+172)))
	if x != 0 {
		goto F
	}
	y = w
G:
	if y != ag {
		goto H
	}
	B = 1
m:
	if B != 0 {
		c = l1
		j = l0
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if C != 20192368 {
		goto I
	}
	c = l1
	j = l0
	goto d
e:
	B = A
	goto m
F:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if aj < 1 {
		A = ai
		goto e
	}
	z = x + 16
	ak = aj
J:
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if bB == ag {
		goto K
	}
	al = ak + -1
	if al == 0 {
		A = ai
		goto e
	}
	z = z + 4
	ak = al
	goto J
L:
	A = 0
	goto e
H:
	ah = *(*int32)(unsafe.Add(a, uint32(y+128)))
	if ah != 0 {
		y = ah
		goto G
	}
	goto L
K:
	B = 1
	goto m
I:
	am = 20192368
	D = *(*int32)(unsafe.Add(a, uint32(C+172)))
	if D != 0 {
		goto M
	}
	E = C
N:
	if E != am {
		goto O
	}
	p = 1
n:
	if p != 0 {
		goto P
	}
	as = l1
Q:
	if p != 0 {
		goto R
	}
	at = l0
S:
	c = at
	j = as
	goto d
f:
	p = G
	goto n
M:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if ap < 1 {
		G = ao
		goto f
	}
	F = D + 16
	aq = ap
T:
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if bC == am {
		goto U
	}
	ar = aq + -1
	if ar == 0 {
		G = ao
		goto f
	}
	F = F + 4
	aq = ar
	goto T
V:
	G = 0
	goto f
O:
	an = *(*int32)(unsafe.Add(a, uint32(E+128)))
	if an != 0 {
		E = an
		goto N
	}
	goto V
U:
	p = 1
	goto n
P:
	as = l0
	goto Q
R:
	at = l1
	goto S
A:
	bD = *(*int32)(unsafe.Add(a, uint32(au+8)))
	n = bD
	goto B
k:
	if u == 20192056 {
		goto c
	}
	aE = 20192056
	J = *(*int32)(unsafe.Add(a, uint32(u+172)))
	if J != 0 {
		goto W
	}
	K = u
X:
	if K != aE {
		goto Y
	}
	O = 1
o:
	if O != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if P == 20192368 {
		goto c
	}
	aK = 20192368
	Q = *(*int32)(unsafe.Add(a, uint32(P+172)))
	if Q != 0 {
		goto Z
	}
	R = P
aa:
	if R != aK {
		goto ab
	}
	U = 1
p:
	if U != 0 {
		goto c
	}
	aT = c
	V = j
ac:
	g = 0
	h = Fn2624(m, 20213584, g)
	a = m.M
	if h == g {
		b = g
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(h+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(h+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(h+20))) = h + 32
	*(*int32)(unsafe.Add(a, uint32(h+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(h+8))) = 0
	aU = *(*int32)(unsafe.Add(a, _consts[18]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+3836)))
	aW = aV + 4
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	W = h + -8
	*(*int32)(unsafe.Add(a, uint32(aX))) = W
	aY = h + -4
	bU = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX | bU&3
	aZ = aU + 3824
	bV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bV + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = aV
	*(*int32)(unsafe.Add(a, uint32(aW))) = W
	b = h
ad:
	if b == 0 {
		e = g
		goto a
	}
	i = Fn571(m, aT)
	a = m.M
	if i != 0 {
		goto ae
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a0 {
		e = g
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	if a1 != 0 {
		e = g
		goto a
	}
	Fn2144(m, b)
	a = m.M
	e = g
	goto a
C:
	bP = *(*int32)(unsafe.Add(a, uint32(c+4)))
	u = bP
	goto k
D:
	ax = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if ax == 0 {
		goto af
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if bG != 0 {
		k = 0
		goto b
	}
af:
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, q, bI, 16920368)
	a = m.M
	k = bH
	goto b
E:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	aB = -2
	I = Fn875(m, q, bM&aB, o&aB, l)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s&1 != 0 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	aC = bN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto q
	}
	Fn2144(m, s)
	a = m.M
q:
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t&1 != 0 {
		k = I
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = bO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		k = I
		goto b
	}
	Fn2144(m, t)
	a = m.M
	k = I
	goto b
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aQ != 0 {
		goto ag
	}
	v = 0
ah:
	bT = base.B2i32(n < v)
	if n < v {
		goto ai
	}
	aR = j
aj:
	if n < v {
		goto ak
	}
	aS = c
al:
	aT = aS
	V = aR
	goto ac
g:
	O = N
	goto o
W:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if aH < 1 {
		N = aG
		goto g
	}
	L = J + 16
	aI = aH
am:
	bQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if bQ == aE {
		goto an
	}
	aJ = aI + -1
	if aJ == 0 {
		N = aG
		goto g
	}
	L = L + 4
	aI = aJ
	goto am
ao:
	N = 0
	goto g
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(K+128)))
	if aF != 0 {
		K = aF
		goto X
	}
	goto ao
an:
	O = 1
	goto o
h:
	U = T
	goto p
Z:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if aN < 1 {
		T = aM
		goto h
	}
	S = Q + 16
	aO = aN
ap:
	bR = *(*int32)(unsafe.Add(a, uint32(S)))
	if bR == aK {
		goto aq
	}
	aP = aO + -1
	if aP == 0 {
		T = aM
		goto h
	}
	S = S + 4
	aO = aP
	goto ap
ar:
	T = 0
	goto h
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(R+128)))
	if aL != 0 {
		R = aL
		goto aa
	}
	goto ar
aq:
	U = 1
	goto p
ag:
	bS = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	v = bS
	goto ah
ai:
	aR = c
	goto aj
ak:
	aS = j
	goto al
ae:
	X = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if X != 20192056 {
		goto as
	}
	a9 = 797
at:
	ba = Fn572(m, i)
	a = m.M
	if ba == 0 {
		goto au
	}
	f = ba
av:
	bb = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, V, f)
	a = m.M
	if bb < 0 {
		goto r
	}
	if bb == 0 {
		goto aw
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bc == 20213584 {
		goto ax
	}
	bX = Fn2627(m, bc, 20213584)
	a = m.M
	if bX == 0 {
		goto ay
	}
ax:
	bY = Fn2470(m, b, f)
	a = m.M
	ae = bY
s:
	if ae != 0 {
		goto r
	}
aw:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto t
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto t
	}
	Fn2144(m, f)
	a = m.M
t:
	bm = Fn572(m, i)
	a = m.M
	if bm != 0 {
		f = bm
		goto av
	}
au:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto u
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto u
	}
	Fn2144(m, i)
	a = m.M
u:
	bp = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = *(*int32)(unsafe.Add(a, uint32(b7+88)))
	if bq == bp {
		br = bp
		goto az
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	br = b8
az:
	if br != 0 {
		goto aA
	}
	e = b
	goto a
as:
	a2 = 20192056
	Y = *(*int32)(unsafe.Add(a, uint32(X+172)))
	if Y != 0 {
		goto aB
	}
	Z = X
aC:
	if Z != a2 {
		goto aD
	}
	ac = 1
v:
	if ac != 0 {
		goto aE
	}
	a8 = 798
aF:
	a9 = a8
	goto at
i:
	ac = ab
	goto v
aB:
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	if a5 < 1 {
		ab = a4
		goto i
	}
	aa = Y + 16
	a6 = a5
aG:
	bW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bW == a2 {
		goto aH
	}
	a7 = a6 + -1
	if a7 == 0 {
		ab = a4
		goto i
	}
	aa = aa + 4
	a6 = a7
	goto aG
aI:
	ab = 0
	goto i
aD:
	a3 = *(*int32)(unsafe.Add(a, uint32(Z+128)))
	if a3 != 0 {
		Z = a3
		goto aC
	}
	goto aI
aH:
	ac = 1
	goto v
aE:
	a8 = 797
	goto aF
r:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto w
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto w
	}
	Fn2144(m, i)
	a = m.M
w:
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bw {
		goto x
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	if bx != 0 {
		goto x
	}
	Fn2144(m, b)
	a = m.M
x:
	af = 0
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		e = af
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		e = af
		goto a
	}
	Fn2144(m, f)
	a = m.M
	e = af
	goto a
ay:
	bd = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bd == 20214160 {
		goto aJ
	}
	bZ = Fn2627(m, bd, 20214160)
	a = m.M
	if bZ == 0 {
		goto y
	}
aJ:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b0 != 1 {
		goto y
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if b1 != 20214160 {
		goto j
	}
	b2 = Fn4225(m, b)
	a = m.M
	if b2 != 0 {
		goto j
	}
	b3 = Fn4225(m, f)
	a = m.M
	if b3 == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, _consts[18]))
	bf = *(*int32)(unsafe.Add(a, uint32(be+3836)))
	bg = bf + 4
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ad = b + -8
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad
	bi = b + -4
	b4 = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh | b4&3
	bj = be + 3824
	b5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bf
	*(*int32)(unsafe.Add(a, uint32(bg))) = ad
j:
	b6 = Fn2470(m, b, f)
	a = m.M
	ae = b6
	goto s
y:
	Fn4147(m, 16960608, 3121)
	a = m.M
	ae = -1
	goto s
aA:
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bs {
		e = g
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	if bt != 0 {
		e = g
		goto a
	}
	Fn2144(m, b)
	a = m.M
	e = g
	goto a
}
func Fn2219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, d, e, f, g, j, c int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	d = l2 - i
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0+26))))
	if e == 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l0+32)))
		if g == 0 {
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
			*(*int32)(unsafe.Add(a, uint32(b))) = l2
			Fn2215(m, 21, 17058397, b)
			a = m.M
			c = 0
		} else {
			j = base.I32_rem_u_s(d, g)
			c = j
		}
	} else {
		f = -1
		c = d & int32(int64(f<<(uint(e)%32))^int64(f))
	}
	Fn2222(m, l0, l1, l2-c, l2)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn2222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var by, bz, bA, bB, bC, bD, bE, B, ad, ae, af, ag, ah, bF, C, D int32
	var ai, aj, ak, al, am, bG, E, F, an, ao, ap, aq, ar, bH, as, bI int32
	var at, bJ, au, G, H, av, aw, bK, bL, ax, ay, bM, I, az, bN, bO int32
	var bP, bQ, bR, bS, bT, q, r, bU, bV, s, bW, J, K, aA, bX, bY int32
	var aB, bZ, aC, b0, b1, aD, b2, b3, L, aE, aF, aG, b4, aH, b5, N int32
	var b6, b7, c, g, aI, b8, b, d, b9, ca, aJ, cb, aK, cc, aL, aM int32
	var aN, aO, cd, aP, ce, cf, h, O, aQ, aR, aS, aT, aU, i, P, Q int32
	var cg, ch, ci, aV, cj, ck, aW, cl, R, t, aX, cm, aY, cn, aZ, co int32
	var cp, S, cq, j, a0, cr, cs, k, ct, cu, a1, a2, a3, a4, cv, T int32
	var U, a5, cw, a6, cx, a7, cy, cz, l, cA, a8, a9, ba, bb, cB, V int32
	var cC, cD, W, bc, cE, f, bd, cF, cG, cH, n, cI, be, bf, bg, bh int32
	var cJ, X, bi, bj, bk, Y, bl, bm, Z, bn, bo, cK, o, cL, e, bp int32
	var p, cM, bq, u, cN, br, bs, aa, cO, v, w, bt, ab, cP, x, y int32
	var bu, bv, bw int32
	var cQ, ac, cR, z, A, bx, cS, cT, cU int64
	_, _, _, _, _, _, _, _, _, _, _, _ = bD, bI, bJ, bK, bL, bM, bQ, bR, bS, cq, cK, cM
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[22]))
	if bz == by {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1+120)))
	if bA != 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, _consts[23]))
	if bB == 17113984 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, _consts[24]))
	if bC != 0 {
		goto p
	}
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = 1
	*(*int32)(unsafe.Add(a, _consts[25])) = 20203648
	Fn2284(m, 20203740)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, _consts[26]))
	B = bE
q:
	if 0 < B {
		ae = B
		goto r
	}
	Fn2236(m, 20203740)
	a = m.M
	ad = 16
	*(*int32)(unsafe.Add(a, _consts[26])) = ad
	ae = ad
r:
	af = (16 - ae) << 2
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[27])))
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[27]))) = ah
	bF = *(*int32)(unsafe.Add(a, _consts[26]))
	C = bF + -1
	*(*int32)(unsafe.Add(a, _consts[26])) = C
	if ag == ah {
		B = C
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = ag
	D = C
s:
	if 0 < D {
		aj = D
		goto t
	}
	Fn2236(m, 20203740)
	a = m.M
	ai = 16
	*(*int32)(unsafe.Add(a, _consts[26])) = ai
	aj = ai
t:
	ak = (16 - aj) << 2
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[27])))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[27]))) = am
	bG = *(*int32)(unsafe.Add(a, _consts[26]))
	E = bG + -1
	*(*int32)(unsafe.Add(a, _consts[26])) = E
	if al == am {
		D = E
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = al
	F = E
u:
	if 0 < F {
		ao = F
		goto v
	}
	Fn2236(m, 20203740)
	a = m.M
	an = 16
	*(*int32)(unsafe.Add(a, _consts[26])) = an
	ao = an
v:
	ap = (16 - ao) << 2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[27])))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[27]))) = ar
	bH = *(*int32)(unsafe.Add(a, _consts[26]))
	as = bH + -1
	*(*int32)(unsafe.Add(a, _consts[26])) = as
	if aq == ar {
		F = as
		goto u
	}
	bI = 0
	*(*int64)(unsafe.Add(a, _consts[29])) = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = aq
p:
	at = *(*int32)(unsafe.Add(a, _consts[31]))
	if at == 1 {
		goto f
	}
	if at == 20203648 {
		goto f
	}
	bJ = 20517112
	au = 10000
	G = 0
w:
	H = *(*int32)(unsafe.Add(a, _consts[32]))
	if H != 0 {
		goto x
	}
	av = 1
y:
	*(*int32)(unsafe.Add(a, _consts[32])) = av
	if H == 0 {
		goto z
	}
	aw = G + -1
	if uint32(G) < 2 {
		goto A
	}
	bK = Fn12314(m)
	a = m.M
B:
	if uint32(aw) < 100 {
		goto C
	}
	ax = 100
D:
	ay = au + -1
	if ay != 0 {
		au = ay
		G = ax
		goto w
	}
	Fn2215(m, 21, 17058115, 0)
	a = m.M
z:
	bM = 0
	I = *(*int32)(unsafe.Add(a, _consts[31]))
	if I != 0 {
		goto E
	}
	az = 20203648
F:
	*(*int32)(unsafe.Add(a, _consts[31])) = az
	if I != 0 {
		goto G
	}
	Fn2281(m)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(bN) < 2 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = 1
G:
	bO = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = bO
f:
	bP = Fn2282(m)
	a = m.M
	if bP != 0 {
		goto H
	}
	bQ = 0
	cQ = *(*int64)(unsafe.Add(a, _consts[33]))
	ac = cQ + 1
	*(*int64)(unsafe.Add(a, _consts[33])) = ac
	cR = *(*int64)(unsafe.Add(a, _consts[34]))
	z = cR
I:
	if ac <= z {
		goto J
	}
	bR = 0
	A = *(*int64)(unsafe.Add(a, _consts[34]))
	if A == z {
		goto K
	}
	bx = A
L:
	*(*int64)(unsafe.Add(a, _consts[34])) = bx
	if A != z {
		z = A
		goto I
	}
J:
	bS = 0
	cS = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, _consts[35])) = cS + 1
	bT = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = bT + 1
H:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[23]))
	bU = *(*int32)(unsafe.Add(a, uint32(l1+120)))
	if bU != 0 {
		c = q
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	bW = *(*int32)(unsafe.Add(a, uint32(s+472)))
	if bV != bW {
		c = q
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(r+12)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aA != 6 {
		goto M
	}
	if K == J {
		goto g
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if base.B2i32(J == 0)&(bX^1) != 0 {
		goto g
	}
	c = q
a:
	if c == 0 {
		goto c
	}
	if l3 == 0 {
		goto d
	}
	g = (l3 + -1) & -4194304
	if g == 0 {
		goto d
	}
	aI = g + int32(uint32(l3-g)>>15)*60
	b8 = *(*int32)(unsafe.Add(a, uint32(aI+128)))
	b = aI - b8
	d = b + 124
	b9 = *(*int32)(unsafe.Add(a, uint32(g+120)))
	if b9 != 20203648 {
		goto N
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if ca != 0 {
		goto O
	}
	aJ = b + 144
	cb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cb
	*(*int32)(unsafe.Add(a, uint32(aJ))) = l3
	aK = b + 148
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	aL = cc + -1
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(aL)
	if aL&65535 != 0 {
		goto d
	}
	aM = b + 138
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	aO = aN & 253
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(aO)
	cd = *(*int32)(unsafe.Add(a, uint32(b+168)))
	if aN&1 != 0 {
		i = 74
		goto e
	}
	aP = 73
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b+132))))
	if ce&4 != 0 {
		i = aP
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b+156)))
	h = cf + 3
	O = int32(uint32(h) >> 2)
	if 19 < uint32(h) {
		goto P
	}
	aQ = 1
	if 7 < uint32(h) {
		goto Q
	}
	aR = aQ
R:
	i = aR
e:
	P = cd + i*12
	Q = P + 712
	cg = *(*int32)(unsafe.Add(a, uint32(P+720)))
	if 32768 < uint32(cg) {
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(P+716)))
	if ch != d {
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ci != d {
		goto h
	}
	aV = b + 139
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	ck = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if uint32(ck) < 4097 {
		goto S
	}
	aW = 8
T:
	cl = cj&1 | aW
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(cl)
	bw = 168
	R = *(*int32)(unsafe.Add(a, uint32(b+bw)))
	t = base.I32_div_s(Q-R+-712, int32(12))
	aX = R + bw
	cm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if uint32(cm) <= uint32(t) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = t
U:
	aY = R + 172
	cn = *(*int32)(unsafe.Add(a, uint32(aY)))
	if uint32(t) <= uint32(cn) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = t
i:
	return
d:
	return
c:
	cC = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	if cC != 1 {
		goto b
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1+20))))
	if cD != 1 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	W = (l2 + -1) & -4194304
	if W == 0 {
		goto b
	}
	bc = W + int32(uint32(l2-W)>>15)*60
	cE = *(*int32)(unsafe.Add(a, uint32(bc+128)))
	f = bc - cE
	bd = f + 124
	if bd == 0 {
		goto b
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(f+138))))
	if cF&2 != 0 {
		goto V
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f+156)))
	Y = cG
W:
	if uint32(Y) < 5 {
		goto b
	}
	bl = l2 + 4
	if bl == 0 {
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if bm != 0 {
		goto X
	}
	Z = -4096
Y:
	if bm != 0 {
		goto Z
	}
	bn = 4096
aa:
	bo = Z&(l2+Y) - (bl+bn+-1)&Z
	if bo < 1 {
		goto b
	}
	cK = 0
	cT = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, _consts[38])) = cT + base.I64_extend_i32_u(bo)
	cU = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, _consts[39])) = cU + 1
b:
	o = l0 + 40
	cL = *(*int32)(unsafe.Add(a, uint32(o)))
	e = cL
ab:
	bp = e & 3
	if bp != 0 {
		goto ac
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	cM = base.B2i32(p == e)
	if p == e {
		goto ad
	}
	bq = p
ae:
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if p == e {
		goto af
	}
	bv = p
ag:
	e = bv
	goto ab
x:
	av = H
	goto y
A:
	bL = Fn12334(m, 0)
	a = m.M
	goto B
C:
	ax = aw
	goto D
E:
	az = I
	goto F
K:
	bx = ac
	goto L
g:
	bY = 0
	aB = *(*int32)(unsafe.Add(a, _consts[40]))
	if aB < 1 {
		goto ah
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(s+452)))
	if uint32(aB) <= uint32(bZ) {
		c = bY
		goto a
	}
ah:
	if aA != 6 {
		goto ai
	}
	aC = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(s+468)))
	b1 = *(*int32)(unsafe.Add(a, uint32(s+452)))
	if uint32(b1) < uint32(b0<<1) {
		c = aC
		goto a
	}
	if K < 1 {
		goto aj
	}
	aD = K + -1
ak:
	b2 = *(*int32)(unsafe.Add(a, uint32(aD<<2)+uint32(_consts[41])))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+100)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = b3 + int32(uint32(L)>>3)&536870908
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF & base.I32_rotl(int32(-2), L)
	if int32(uint32(aF)>>(uint(L)%32))&1 == 0 {
		c = aC
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(l1+120))) = 20203648
al:
	N = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(r)))
	b7 = Fn2308(m, l1, r, N, N, b6+20)
	a = m.M
	c = base.B2i32(b7 != N)
	goto a
M:
	if J != 0 {
		c = q
		goto a
	}
	goto g
ai:
	aH = 0
	b5 = Fn2234(m, l1, 1)
	a = m.M
	if b5 == aH {
		c = aH
		goto a
	}
	goto al
aj:
	aD = 132
	goto ak
N:
	cz = m.G0
	l = cz - 16
	m.G0 = l
	cA = *(*int32)(unsafe.Add(a, uint32(b+160)))
	a8 = l3 - cA
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+150))))
	if a9 == 0 {
		goto am
	}
	ba = -1
	V = a8 & int32(int64(ba<<(uint(a9)%32))^int64(ba))
k:
	Fn2222(m, d, g, l3-V, l3)
	a = m.M
	m.G0 = l + 16
	return
O:
	cs = m.G0
	k = cs - 16
	m.G0 = k
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if ct&2 == 0 {
		U = l3
		goto an
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b+160)))
	a1 = l3 - cu
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+150))))
	if a2 == 0 {
		goto ao
	}
	a3 = -1
	T = a1 & int32(int64(a3<<(uint(a2)%32))^int64(a3))
l:
	U = l3 - T
an:
	a5 = b + 144
	cw = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cw
	*(*int32)(unsafe.Add(a, uint32(a5))) = U
	a6 = b + 148
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	a7 = cx + -1
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(a7)
	if a7&65535 != 0 {
		goto ap
	}
	Fn2220(m, d)
	a = m.M
m:
	m.G0 = k + 16
	return
P:
	if 32771 < uint32(h) {
		i = aP
		goto e
	}
	if uint32(h) < 68 {
		goto aq
	}
	aS = O
ar:
	aT = aS + -1
	aU = base.I32_clz(aT)
	i = int32(uint32(aT)>>(uint(29-aU)%32))&3 - aU<<2 + 121
	goto e
Q:
	aR = (O + aQ) & 14
	goto R
aq:
	aS = (O + 3) & 60
	goto ar
j:
	goto i
h:
	*(*uint8)(unsafe.Add(a, uint32(b+138))) = uint8(aO)
	aZ = b + 168
	co = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	Fn2273(m, Q, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	S = cp + 20
	cq = Fn2274(m, d, S)
	a = m.M
	j = (b + 123) & -4194304
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if a0 != 0 {
		goto as
	}
	Fn2275(m, j, S)
	a = m.M
	goto i
S:
	aW = 32
	goto T
as:
	cr = *(*int32)(unsafe.Add(a, uint32(j+80)))
	if a0 == cr {
		Fn2276(m, j, S)
		a = m.M
		goto i
	}
	Fn2277(m, j, 0)
	a = m.M
	goto j
ao:
	a4 = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if a4 != 0 {
		cv = base.I32_rem_u_s(a1, a4)
		T = cv
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k))) = l3
	Fn2215(m, 21, 17058397, k)
	a = m.M
	T = 0
	goto l
ap:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if cy&1 == 0 {
		goto m
	}
	Fn2221(m, d)
	a = m.M
	goto m
am:
	bb = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if bb != 0 {
		cB = base.I32_rem_u_s(a8, bb)
		V = cB
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l))) = l3
	Fn2215(m, 21, 17058397, l)
	a = m.M
	V = 0
	goto k
V:
	cH = m.G0
	n = cH - 16
	m.G0 = n
	cI = *(*int32)(unsafe.Add(a, uint32(f+160)))
	be = l2 - cI
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(f+150))))
	if bf == 0 {
		goto at
	}
	bg = -1
	X = be & int32(int64(bg<<(uint(bf)%32))^int64(bg))
n:
	bi = *(*int32)(unsafe.Add(a, uint32(f+156)))
	m.G0 = n + 16
	bj = bi - X
	if uint32(bi) < uint32(bj) {
		goto au
	}
	bk = bj
av:
	Y = bk
	goto W
at:
	bh = *(*int32)(unsafe.Add(a, uint32(f+156)))
	if bh != 0 {
		cJ = base.I32_rem_u_s(be, bh)
		X = cJ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(n))) = l2
	Fn2215(m, 21, 17058397, n)
	a = m.M
	X = 0
	goto n
au:
	bk = 0
	goto av
X:
	Z = -65536
	goto Y
Z:
	bn = 65536
	goto aa
o:
	goto d
af:
	bs = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if bs == 0 {
		goto aw
	}
	aa = bs + 4
	cO = *(*int32)(unsafe.Add(a, uint32(aa)))
	v = cO
ax:
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	w = *(*int32)(unsafe.Add(a, uint32(aa)))
	if w == v {
		goto ay
	}
	bt = w
az:
	*(*int32)(unsafe.Add(a, uint32(aa))) = bt
	if w != v {
		v = w
		goto ax
	}
aw:
	ab = l0 + 40
	cP = *(*int32)(unsafe.Add(a, uint32(ab)))
	x = cP
aA:
	y = *(*int32)(unsafe.Add(a, uint32(ab)))
	if y == x {
		goto aB
	}
	bu = y
aC:
	*(*int32)(unsafe.Add(a, uint32(ab))) = bu
	if y != x {
		x = y
		goto aA
	}
	goto o
ac:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e & -4
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	cN = base.B2i32(u == e)
	if u == e {
		goto aD
	}
	br = u
aE:
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	if cN == 0 {
		bv = u
		goto ag
	}
	goto o
ad:
	bq = e | 1
	goto ae
aD:
	br = bp | l2
	goto aE
ay:
	bt = l2
	goto az
aB:
	bu = x&-4 | 2
	goto aC
}
func Fn2270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Z, aH, aI, aJ, K, aa, aK, d, ab, ac, ad, o, p, e, aL, q int32
	var bG, aM, aN, ae, aO, aP, aQ, b, aR, aS, aT, j, af, ag, ah, r int32
	var k, s, aU, L, bH, aV, aW, aX, aY, ai, N, aZ, aj, bI, a0, t int32
	var a1, u, a2, ak, a3, O, bJ, v, P, a4, c, al, a5, bK, w, Q int32
	var bL, a6, a7, am, an, ao, ap, a8, bM, R, S, a9, ba, bb, bc, bd int32
	var f, aq, be, T, ar, as, at, U, x, g, bf, y, bN, bg, au, bh int32
	var bi, bj, bk, av, bl, V, aw, ax, ay, z, A, h, bm, bn, B, bO int32
	var bo, az, bp, bq, br, bs, bt, aA, bu, W, aB, aC, aD, C, D, i int32
	var bv, E, bP, bw, bx, aE, by, bz, bA, bB, aF, bC, F, G, l, aG int32
	var H, bQ, bD, X, Y, bR, bE, bF, I, J, n int32
	_, _, _, _, _ = bG, bN, bO, bP, bQ
	if uint32(l3) < 3 {
		goto m
	}
	if l1 == 0 {
		goto f
	}
	Z = -1
	aH = int32(int64(Z<<(uint(l3)%32)) ^ int64(Z))
	if 31 < uint32(l3) {
		goto n
	}
	aI = aH
o:
	if l3 == 32 {
		goto p
	}
	aJ = aH
q:
	K = 32 - l3
	aa = l2
	aK = 0
r:
	if uint32(aa) < uint32(l1) {
		goto s
	}
	d = 0
t:
	if 32 < uint32(l3) {
		goto d
	}
	ab = l0 + d<<2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == -1 {
		goto d
	}
	ad = base.I32_ctz(ac ^ -1)
	if uint32(K) < uint32(ad) {
		goto d
	}
	o = ad
	p = aJ << (uint(ad) % 32)
	e = ac
u:
	aL = p & e
	if aL != 0 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(ab)))
	bG = base.B2i32(q == e)
	if q == e {
		goto w
	}
	aM = q
x:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aM
	if q == e {
		goto y
	}
	ae = o
	aO = p
	aP = q
z:
	if uint32(ae) <= uint32(K) {
		o = ae
		p = aO
		e = aP
		goto u
	}
d:
	aQ = d << 2
	b = l0 + aQ
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	aS = base.I32_clz(aR)
	if aS == 0 {
		goto a
	}
	aT = aR
	j = aS
	af = 0
A:
	if uint32(j) < uint32(l3) {
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if ag == -1 {
		goto a
	}
	ah = base.I32_ctz(ag ^ -1)
	if uint32(K) < uint32(ah) {
		goto a
	}
	r = aI << (uint(ah) % 32)
	k = ag
	s = ah
C:
	aU = r & k
	if aU != 0 {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	bH = base.B2i32(L == k)
	if L == k {
		goto E
	}
	aV = L
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	if bH == 0 {
		aX = r
		aY = L
		ai = s
		goto g
	}
	a7 = s
G:
	*(*int32)(unsafe.Add(a, uint32(l4))) = a7 + d<<5
	return 1
m:
	if l1 != 0 {
		goto H
	}
	n = 0
b:
	return n
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = o + d<<5
	return 1
f:
	return 0
n:
	aI = Z
	goto o
p:
	aJ = -1
	goto q
s:
	d = aa
	goto t
v:
	aN = 32 - (o + base.I32_clz(aL))
	ae = aN + o
	aO = p << (uint(aN) % 32)
	aP = e
	goto z
w:
	aM = p | e
	goto x
a:
	bc = 1
	bd = aK + bc
	if bd != l1 {
		aa = d + bc
		aK = bd
		goto r
	}
	goto f
e:
	an = am + -4
	if uint32(an) <= uint32(b) {
		a8 = an
		goto I
	}
	ao = an
J:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = ao + -4
	if uint32(b) < uint32(ap) {
		ao = ap
		goto J
	}
	a8 = ap
I:
	if a8 != b {
		goto K
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)))
	R = bM
L:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S == R {
		goto M
	}
	a9 = S
N:
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	if S != R {
		R = S
		goto L
	}
K:
	if af == 3 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	bb = base.I32_clz(ba)
	if bb != 0 {
		aT = ba
		j = bb
		af = af + 1
		goto A
	}
	goto a
B:
	if uint32(l1-d) <= uint32(int32(uint32(l3+31-j)>>5)) {
		goto a
	}
	N = j
	aZ = b
O:
	aj = aZ + 4
	bI = *(*int32)(unsafe.Add(a, uint32(aj)))
	a0 = 32
	if uint32(l3) < uint32(N+a0) {
		goto P
	}
	t = a0
Q:
	if uint32(t) <= 31 {
		goto R
	}
	u = -1
h:
	if u&bI != 0 {
		goto a
	}
	a2 = t + N
	if uint32(a2) < uint32(l3) {
		N = a2
		aZ = aj
		goto O
	}
	ak = -1
	a3 = 32 - j
	if aT != 0 {
		goto S
	}
	O = ak
T:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	v = bJ
U:
	if v&O == 0 {
		goto V
	}
	am = b
	goto e
g:
	if uint32(ai) <= uint32(K) {
		r = aX
		k = aY
		s = ai
		goto C
	}
	goto a
D:
	aW = 32 - (s + base.I32_clz(aU))
	aX = r << (uint(aW) % 32)
	aY = k
	ai = aW + s
	goto g
E:
	aV = r | k
	goto F
R:
	if t != 0 {
		goto W
	}
	u = 0
	goto h
P:
	t = l3 - N
	goto Q
W:
	a1 = -1
	u = int32(int64(a1<<(uint(t)%32)) ^ int64(a1))
	goto h
S:
	O = int32(int64(ak<<(uint(j)%32))^int64(ak)) << (uint(a3) % 32)
	goto T
X:
	c = l0 + 4 + aQ
Y:
	if uint32(aj) <= uint32(c) {
		goto Z
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al != 0 {
		goto aa
	}
	a5 = -1
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if al == 0 {
		c = c + 4
		goto Y
	}
	am = c
	goto e
V:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if P == v {
		goto ac
	}
	a4 = P
ad:
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	if P != v {
		v = P
		goto U
	}
	goto X
ac:
	a4 = v | O
	goto ad
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	w = bK
ae:
	if w&u != 0 {
		am = c
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	bL = base.B2i32(Q == w)
	if Q == w {
		goto af
	}
	a6 = Q
ag:
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if bL == 0 {
		w = Q
		goto ae
	}
	a7 = a3
	goto G
aa:
	a5 = al
	goto ab
af:
	a6 = w | u
	goto ag
M:
	a9 = R & (O ^ -1)
	goto N
H:
	f = 32 - l3
	if l3 != 1 {
		goto ah
	}
	aq = l2
	be = 0
ai:
	if uint32(aq) < uint32(l1) {
		goto aj
	}
	T = 0
ak:
	ar = l0 + T<<2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == -1 {
		goto i
	}
	at = base.I32_ctz(as ^ -1)
	if uint32(f) < uint32(at) {
		goto i
	}
	U = at
	x = int32(1) << (uint(at) % 32)
	g = as
al:
	if x&g == 0 {
		goto am
	}
	bf = 1
	au = U + bf
	bh = x << (uint(bf) % 32)
	bi = g
an:
	if uint32(au) <= uint32(f) {
		U = au
		x = bh
		g = bi
		goto al
	}
i:
	bj = 1
	bk = be + bj
	if bk != l1 {
		aq = T + bj
		be = bk
		goto ai
	}
	n = 0
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = I + J<<5
	n = 1
	goto b
ah:
	if uint32(l3) < 32 {
		goto ao
	}
	av = l2
	bl = 0
ap:
	if uint32(av) < uint32(l1) {
		goto aq
	}
	V = 0
ar:
	aw = l0 + V<<2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == -1 {
		goto j
	}
	ay = base.I32_ctz(ax ^ -1)
	if uint32(f) < uint32(ay) {
		goto j
	}
	z = ay
	A = int32(-1) << (uint(ay) % 32)
	h = ax
as:
	bm = A & h
	if bm == 0 {
		goto at
	}
	bn = 32 - (z + base.I32_clz(bm))
	az = bn + z
	bp = A << (uint(bn) % 32)
	bq = h
au:
	if uint32(az) <= uint32(f) {
		z = az
		A = bp
		h = bq
		goto as
	}
j:
	br = 1
	bs = bl + br
	if bs != l1 {
		av = V + br
		bl = bs
		goto ap
	}
	n = 0
	goto b
aj:
	T = aq
	goto ak
am:
	y = *(*int32)(unsafe.Add(a, uint32(ar)))
	bN = base.B2i32(y == g)
	if y == g {
		goto av
	}
	bg = y
aw:
	*(*int32)(unsafe.Add(a, uint32(ar))) = bg
	if y == g {
		I = U
		J = T
		goto c
	}
	au = U
	bh = x
	bi = y
	goto an
av:
	bg = x | g
	goto aw
ao:
	if l3 == 0 {
		goto ax
	}
	bt = -1
	aA = l2
	bu = 0
ay:
	if uint32(aA) < uint32(l1) {
		goto az
	}
	W = 0
aA:
	aB = l0 + W<<2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC == -1 {
		goto k
	}
	aD = base.I32_ctz(aC ^ -1)
	if uint32(f) < uint32(aD) {
		goto k
	}
	C = aD
	D = int32(int64(bt<<(uint(l3)%32))^int64(bt)) << (uint(aD) % 32)
	i = aC
aB:
	bv = D & i
	if bv != 0 {
		goto aC
	}
	E = *(*int32)(unsafe.Add(a, uint32(aB)))
	bP = base.B2i32(E == i)
	if E == i {
		goto aD
	}
	bw = E
aE:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bw
	if E == i {
		I = C
		J = W
		goto c
	}
	aE = C
	by = D
	bz = E
aF:
	if uint32(aE) <= uint32(f) {
		C = aE
		D = by
		i = bz
		goto aB
	}
k:
	bA = 1
	bB = bu + bA
	if bB != l1 {
		aA = W + bA
		bu = bB
		goto ay
	}
	n = 0
	goto b
aq:
	V = av
	goto ar
at:
	B = *(*int32)(unsafe.Add(a, uint32(aw)))
	bO = base.B2i32(B == h)
	if B == h {
		goto aG
	}
	bo = B
aH:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bo
	if B == h {
		I = z
		J = V
		goto c
	}
	az = z
	bp = A
	bq = B
	goto au
aG:
	bo = A | h
	goto aH
ax:
	aF = l2
	bC = l1
aI:
	if uint32(aF) < uint32(l1) {
		goto aJ
	}
	F = 0
aK:
	G = l0 + F<<2
	l = *(*int32)(unsafe.Add(a, uint32(G)))
	if l == -1 {
		goto l
	}
	aG = base.I32_ctz(l ^ -1)
	if uint32(f) < uint32(aG) {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	bQ = base.B2i32(H == l)
	if H == l {
		goto aL
	}
	bD = H
aM:
	*(*int32)(unsafe.Add(a, uint32(G))) = bD
	if H == l {
		I = aG
		J = F
		goto c
	}
	X = H
aN:
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	bR = base.B2i32(Y == X)
	if Y == X {
		goto aO
	}
	bE = Y
aP:
	*(*int32)(unsafe.Add(a, uint32(G))) = bE
	if bR == 0 {
		X = Y
		goto aN
	}
	I = aG
	J = F
	goto c
az:
	W = aA
	goto aA
aC:
	bx = 32 - (C + base.I32_clz(bv))
	aE = bx + C
	by = D << (uint(bx) % 32)
	bz = i
	goto aF
aD:
	bw = D | i
	goto aE
aQ:
	n = 0
	goto b
l:
	bF = bC + -1
	if bF != 0 {
		aF = F + 1
		bC = bF
		goto aI
	}
	goto aQ
aJ:
	F = aF
	goto aK
aL:
	bD = l
	goto aM
aO:
	bE = X
	goto aP
}
func Fn2717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, at, au, i, av, G, p, H, j, aw, I, J, K, ax, ay, L int32
	var q, r, N, az, s, k, t, l, aA, O, P, Q, e, b, aB, R int32
	var S, T, U, V, W, X, f, u, v, Y, Z, w, aa, x, ab, aC int32
	var ac, y, aD, ad, ae, c, af, g, ag, aE, aF, aG, aH, aI, z, n int32
	var aJ, ah, A, aK, B, ai, aj, ak, al, am, C, an, aL, D, E, ao int32
	var aM, aN, ap, o, aO, aq, ar, h, d, aP, as int32
	var aQ, aR, aS int64
	_, _, _, _, _, _, _ = av, az, aA, aB, aM, aO, aP
	if l3 == 0 {
		goto h
	}
	F = l1 + 84
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = at | 258
	au = *(*int32)(unsafe.Add(a, uint32(l1+192)))
	if au != 0 {
		goto i
	}
j:
	i = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(i) <= 131070 {
		goto k
	}
	j = 0
l:
	aw = 0
	I = *(*int32)(unsafe.Add(a, _consts[18]))
	J = *(*int32)(unsafe.Add(a, uint32(l1+192)))
	if J == aw {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(I+J&4095<<2)+uint32(_consts[43]))) = 0
m:
	if j == 0 {
		goto n
	}
	K = l1 + 206
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	ay = ax + 1
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(I+j&4095<<2)+uint32(_consts[43]))) = l1
n:
	*(*int32)(unsafe.Add(a, uint32(l1+192))) = j
i:
	if l2 == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	f = L
	u = 91548
	v = L + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l1+180))) = v
	if l2 != 0 {
		goto p
	}
	Y = f + 203
q:
	Z = 4
	w = Y << (uint(Z) % 32)
	aR = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[45]))) = aR + 1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[46]))) = l1
	aa = l0 + u + f*28
	*(*int32)(unsafe.Add(a, uint32(aa+Z))) = l2
	*(*int32)(unsafe.Add(a, uint32(aa))) = l1
	if l2 == 0 {
		goto c
	}
	x = 91544
d:
	ab = l0 + x
	aC = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC + ac
	y = Fn2667(m, l1, l3, ac)
	a = m.M
	if -1 < y {
		goto a
	}
	aD = Fn2607(m, l0, l1)
	a = m.M
	ad = aD + 24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae == 0 {
		goto r
	}
	c = ae
s:
	af = c + 8
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	if g == 20198636 {
		B = c
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(ag+84)))
	if -1 < aE {
		goto e
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g+84))))
	if aF&2 == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, _consts[18]))
	aH = Fn2607(m, aG, g)
	a = m.M
	z = aH + 24
u:
	n = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aJ != c {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = n
v:
	*(*int32)(unsafe.Add(a, uint32(af))) = 20198636
	ah = c + 20
	A = *(*int32)(unsafe.Add(a, uint32(ah)))
	if A == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A+24))) = n
w:
	if n == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n+20))) = A
x:
	*(*int64)(unsafe.Add(a, uint32(ah))) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	B = aK
t:
	if B != 0 {
		c = B
		goto s
	}
r:
	if l2 != 0 {
		goto y
	}
	ai = 97240
z:
	aj = l1 + 180
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l0+ai+al*28))) = 0
	if l2 != 0 {
		goto A
	}
	am = ak + 202
B:
	C = am << 4
	aS = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[45]))) = aS + -1
	if l3 == 0 {
		goto C
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[46]))) = an
	*(*int32)(unsafe.Add(a, uint32(aj))) = an
C:
	if l2 == 0 {
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44]))) = aL + -1
	return y
c:
	x = 97232
	goto d
h:
	S = *(*int32)(unsafe.Add(a, uint32(l1+180)))
	T = S + -1
	if l2 != 0 {
		goto E
	}
	U = S + 202
F:
	V = U << 4
	aQ = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[45]))) = aQ + 1
	if l2 != 0 {
		goto G
	}
	W = 97240
H:
	X = l0 + W + T*28
	*(*int32)(unsafe.Add(a, uint32(X+4))) = l2
	*(*int32)(unsafe.Add(a, uint32(X))) = l1
	if l2 == 0 {
		goto c
	}
	x = 91544
	goto d
I:
	j = G
	goto l
k:
	av = 5888
	G = i + 1
	p = *(*int32)(unsafe.Add(a, _consts[42]))
	if p == i {
		goto J
	}
	H = p
K:
	*(*int32)(unsafe.Add(a, _consts[42])) = H
	if p != i {
		goto j
	}
	goto I
J:
	H = G
	goto K
o:
	q = l0 + 97520
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[47]))))
	if r != 0 {
		goto L
	}
	N = 1
M:
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[47]))) = uint8(N)
	if r != 0 {
		az = Fn4595(m, q, -1, 1)
		a = m.M
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48])))
	k = 1
	t = s + k
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48]))) = t
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[47]))))
	aA = base.B2i32(l == k)
	if l == k {
		goto N
	}
	O = l
O:
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[47]))) = uint8(O)
	P = 97240
	if l == k {
		f = s
		u = P
		v = t
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[47]))))
	if Q&1 == 0 {
		goto f
	}
	e = Q
P:
	if e&2 == 0 {
		goto Q
	}
	Fn4674(m, q, 1904, q)
	a = m.M
R:
	f = s
	u = P
	v = t
	goto b
L:
	N = r
	goto M
N:
	O = 0
	goto O
f:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	goto f
Q:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[47]))))
	aB = base.B2i32(b == e&255)
	if b == e&255 {
		goto T
	}
	R = b
U:
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[47]))) = uint8(R)
	if b == e&255 {
		goto R
	}
	if b&1 != 0 {
		e = b
		goto P
	}
	goto S
T:
	R = 0
	goto U
E:
	U = T
	goto F
G:
	W = 91548
	goto H
p:
	Y = f
	goto q
a:
	return y
e:
	aI = *(*int32)(unsafe.Add(a, uint32(ag+104)))
	z = g + aI
	goto u
y:
	ai = 91548
	goto z
A:
	am = al
	goto B
D:
	D = l0 + 97520
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[47]))))
	if E != 0 {
		goto V
	}
	ao = 1
W:
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[47]))) = uint8(ao)
	if E != 0 {
		aM = Fn4595(m, D, -1, 1)
		a = m.M
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49])))
	ap = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = ap
	if ap != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48]))) = 0
X:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[47]))))
	aO = base.B2i32(o == 1)
	if o == 1 {
		goto Y
	}
	aq = o
Z:
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[47]))) = uint8(aq)
	if o == 1 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[47]))))
	if ar&1 == 0 {
		goto g
	}
	h = ar
aa:
	if h&2 == 0 {
		goto ab
	}
	Fn4674(m, D, 1904, D)
	a = m.M
ac:
	goto a
V:
	ao = E
	goto W
Y:
	aq = 0
	goto Z
g:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	goto g
ab:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[47]))))
	aP = base.B2i32(d == h&255)
	if d == h&255 {
		goto ae
	}
	as = d
af:
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[47]))) = uint8(as)
	if d == h&255 {
		goto ac
	}
	if d&1 != 0 {
		h = d
		goto aa
	}
	goto ad
ae:
	as = 0
	goto af
}
func Fn2769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bn, u, U, bo, bp, bq, br, bs, V, v, W, X, bt, Y, Z, b int32
	var aa, k, w, bu, bv, bw, ab, ac, ad, x, ae, y, af, bx, z, by int32
	var bz, bA, ag, ah, bB, A, B, bC, l, C, bD, bE, bF, bG, bH, ai int32
	var aj, d, bI, ak, al, bJ, am, bK, an, ao, bL, ap, aq, ar, bM, e int32
	var bN, D, as, at, bO, E, bP, bQ, bR, au, av, bS, F, G, bT, n int32
	var H, bU, bV, bW, bX, bY, aw, ax, f, bZ, ay, az, b0, aA, b1, aB int32
	var aC, b2, aD, aE, aF, b3, g, b4, I, aG, aH, aI, aJ, aK, J, aL int32
	var K, b5, o, L, b6, b7, b8, b9, ca, aM, aN, h, cb, aO, aP, cc int32
	var aQ, cd, aR, aS, ce, aT, aU, aV, cf, p, N, aW, aX, O, aY, P int32
	var cg, q, Q, ch, ci, cj, ck, cl, aZ, a0, i, cm, a1, a2, cn, a3 int32
	var co, a4, a5, cp, a6, a7, a8, cq, r, cr, R, a9, ba, S, cs, s int32
	var T, ct, cu, cv, cw, cx, bb, bc, j, cy, bd, be, cz, bf, cA, bg int32
	var bh, cB, bi, bj, bk, cC, t, cD, bl, bm, c int32
	_, _, _, _, _, _ = bq, bL, b2, ce, cp, cB
	bn = m.G0
	u = bn - 16
	m.G0 = u
	U = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if U&256 == 0 {
		goto x
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = Fn4103(m, bp, 17047087, u)
	a = m.M
	c = -1
a:
	m.G0 = u + 16
	return c
x:
	if U&2 == 0 {
		goto y
	}
	br = *(*int32)(unsafe.Add(a, _consts[18]))
	bs = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	V = bs + -1
	v = br + V*28
	W = v + 91548
	if 10 < uint32(V) {
		goto z
	}
	X = v + 97240
A:
	bt = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[50])))
	if bt == l0 {
		goto B
	}
	Y = X
C:
	Z = Y + 16
D:
	b = *(*int32)(unsafe.Add(a, uint32(Z)))
	if b == 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 1
n:
	k = Fn3052(m, 16964801)
	a = m.M
	if k != 0 {
		goto E
	}
	x = -1
F:
	if -1 < x {
		goto G
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		c = -1
		goto a
	}
	y = -1
	af = ae + y
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		c = y
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = y
	goto a
y:
	Z = l0 + 132
	goto D
z:
	X = W
	goto A
B:
	Y = W
	goto C
G:
	if x == 0 {
		goto H
	}
	if l1 == 0 {
		goto I
	}
	bx = 20276988
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if by&32 != 0 {
		goto J
	}
	if z == 20193232 {
		goto K
	}
	bz = Fn2627(m, z, 20193232)
	a = m.M
	if bz == 0 {
		goto L
	}
K:
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bA, 16792923)
	a = m.M
	A = -1
o:
	aI = A
M:
	aJ = -1
	if aJ < aI {
		goto N
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aK {
		c = aJ
		goto a
	}
	J = -1
	aL = aK + J
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	if aL != 0 {
		c = J
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = J
	goto a
E:
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if w == 20193232 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(w+84)))
	if bu&536870912 != 0 {
		goto g
	}
	bv = Fn2627(m, w, 20193232)
	a = m.M
	if bv != 0 {
		goto g
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	ab = -1
O:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto p
	}
	Fn2144(m, k)
	a = m.M
p:
	x = ab
	goto F
g:
	bw = Fn1831(m, b, k)
	a = m.M
	ab = bw
	goto O
h:
	aW = -1
	if aW < N {
		goto P
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aX {
		c = aW
		goto a
	}
	O = -1
	aY = aX + O
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	if aY != 0 {
		c = O
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = O
	goto a
H:
	if l1 == 0 {
		goto Q
	}
	bO = 20277024
	E = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if bP&32 != 0 {
		goto R
	}
	if E == 20193232 {
		goto S
	}
	bQ = Fn2627(m, E, 20193232)
	a = m.M
	if bQ == 0 {
		goto T
	}
S:
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bR, 16792923)
	a = m.M
	F = -1
q:
	N = F
	goto h
I:
	B = 20276988
	bC = m.G0
	l = bC - 16
	m.G0 = l
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if bD&32 != 0 {
		goto U
	}
	if C == 20193232 {
		goto V
	}
	bE = Fn2627(m, C, 20193232)
	a = m.M
	if bE == 0 {
		goto W
	}
V:
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bF, 16879578)
	a = m.M
	e = -1
b:
	m.G0 = l + 16
	if e != 0 {
		aI = e
		goto M
	}
	bN = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4116(m, bN, 16964801)
	a = m.M
	D = -1
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		c = D
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		c = D
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = D
	goto a
J:
	ag = *(*int32)(unsafe.Add(a, _consts[52]))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = ag + 1
X:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ah {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah + 1
Y:
	bB = Fn1792(m, b, bx, l1)
	a = m.M
	A = bB
	goto o
L:
	Fn4147(m, 16960634, 2799)
	a = m.M
	A = -1
	goto o
U:
	bG = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if bG != 0 {
		goto Z
	}
	e = 0
	goto b
W:
	Fn4147(m, 16960634, 3288)
	a = m.M
	e = -1
	goto b
Z:
	bH = *(*int32)(unsafe.Add(a, _consts[53]))
	if bH != 20225472 {
		goto aa
	}
	ai = *(*int32)(unsafe.Add(a, _consts[54]))
	if ai != -1 {
		ar = ai
		goto r
	}
aa:
	aj = Fn2165(m, B)
	a = m.M
	if aj != -1 {
		ar = aj
		goto r
	}
	d = Fn4125(m)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if bI == ak {
		goto ab
	}
	Fn4105(m, d)
	a = m.M
i:
	e = -1
	goto b
r:
	bM = Fn1821(m, b, B, ar, 0)
	a = m.M
	e = bM
	goto b
ab:
	al = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if al != 20193232 {
		goto ac
	}
	an = 17036955
	ao = ak
ad:
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	bL = Fn4103(m, ao, an, l)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto i
	}
	Fn2144(m, d)
	a = m.M
	goto i
ac:
	bJ = Fn2627(m, al, 20193232)
	a = m.M
	if bJ != 0 {
		goto ae
	}
	am = 17036996
af:
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	an = am
	ao = bK
	goto ad
ae:
	am = 17036955
	goto af
Q:
	G = 20277024
	bT = m.G0
	n = bT - 16
	m.G0 = n
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if bU&32 != 0 {
		goto ag
	}
	if H == 20193232 {
		goto ah
	}
	bV = Fn2627(m, H, 20193232)
	a = m.M
	if bV == 0 {
		goto ai
	}
ah:
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bW, 16879578)
	a = m.M
	g = -1
c:
	m.G0 = n + 16
	if g != 0 {
		N = g
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4116(m, b4, 16964801)
	a = m.M
	I = -1
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		c = I
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		c = I
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = I
	goto a
R:
	au = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < au {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = au + 1
aj:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = av + 1
ak:
	bS = Fn1792(m, b, bO, l1)
	a = m.M
	F = bS
	goto q
T:
	Fn4147(m, 16960634, 2799)
	a = m.M
	F = -1
	goto q
ag:
	bX = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if bX != 0 {
		goto al
	}
	g = 0
	goto c
ai:
	Fn4147(m, 16960634, 3288)
	a = m.M
	g = -1
	goto c
al:
	bY = *(*int32)(unsafe.Add(a, _consts[56]))
	if bY != 20225472 {
		goto am
	}
	aw = *(*int32)(unsafe.Add(a, _consts[57]))
	if aw != -1 {
		aF = aw
		goto s
	}
am:
	ax = Fn2165(m, G)
	a = m.M
	if ax != -1 {
		aF = ax
		goto s
	}
	f = Fn4125(m)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if bZ == ay {
		goto an
	}
	Fn4105(m, f)
	a = m.M
j:
	g = -1
	goto c
s:
	b3 = Fn1821(m, b, G, aF, 0)
	a = m.M
	g = b3
	goto c
an:
	az = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if az != 20193232 {
		goto ao
	}
	aB = 17036955
	aC = ay
ap:
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	b2 = Fn4103(m, aC, aB, n)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto j
	}
	Fn2144(m, f)
	a = m.M
	goto j
ao:
	b0 = Fn2627(m, az, 20193232)
	a = m.M
	if b0 != 0 {
		goto aq
	}
	aA = 17036996
ar:
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = aA
	aC = b1
	goto ap
aq:
	aA = 17036955
	goto ar
N:
	K = 20277024
	b5 = m.G0
	o = b5 - 16
	m.G0 = o
	L = *(*int32)(unsafe.Add(a, uint32(b+4)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if b6&32 != 0 {
		goto as
	}
	if L == 20193232 {
		goto at
	}
	b7 = Fn2627(m, L, 20193232)
	a = m.M
	if b7 == 0 {
		goto au
	}
at:
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, b8, 16879578)
	a = m.M
	p = -1
d:
	m.G0 = o + 16
	N = p
	goto h
as:
	b9 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if b9 != 0 {
		goto av
	}
	p = 0
	goto d
au:
	Fn4147(m, 16960634, 3288)
	a = m.M
	p = -1
	goto d
av:
	ca = *(*int32)(unsafe.Add(a, _consts[56]))
	if ca != 20225472 {
		goto aw
	}
	aM = *(*int32)(unsafe.Add(a, _consts[57]))
	if aM != -1 {
		aV = aM
		goto t
	}
aw:
	aN = Fn2165(m, K)
	a = m.M
	if aN != -1 {
		aV = aN
		goto t
	}
	h = Fn4125(m)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	if cb == aO {
		goto ax
	}
	Fn4105(m, h)
	a = m.M
k:
	p = -1
	goto d
t:
	cf = Fn1821(m, b, K, aV, 0)
	a = m.M
	p = cf
	goto d
ax:
	aP = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aP != 20193232 {
		goto ay
	}
	aR = 17036955
	aS = aO
az:
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h
	ce = Fn4103(m, aS, aR, o)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto k
	}
	Fn2144(m, h)
	a = m.M
	goto k
ay:
	cc = Fn2627(m, aP, 20193232)
	a = m.M
	if cc != 0 {
		goto aA
	}
	aQ = 17036996
aB:
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = aQ
	aS = cd
	goto az
aA:
	aQ = 17036955
	goto aB
P:
	P = 20276948
	cg = m.G0
	q = cg - 16
	m.G0 = q
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if ch&32 != 0 {
		goto aC
	}
	if Q == 20193232 {
		goto aD
	}
	ci = Fn2627(m, Q, 20193232)
	a = m.M
	if ci == 0 {
		goto aE
	}
aD:
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, cj, 16879578)
	a = m.M
	r = -1
e:
	m.G0 = q + 16
	if -1 < r {
		goto aF
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if cr == 0 {
		goto aG
	}
	Fn2618(m, l0)
	a = m.M
aG:
	R = -1
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a9 {
		c = R
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	if ba != 0 {
		c = R
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = R
	goto a
aF:
	S = 20276912
	cs = m.G0
	s = cs - 16
	m.G0 = s
	T = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if ct&32 != 0 {
		goto aH
	}
	if T == 20193232 {
		goto aI
	}
	cu = Fn2627(m, T, 20193232)
	a = m.M
	if cu == 0 {
		goto aJ
	}
aI:
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, cv, 16879578)
	a = m.M
	t = -1
f:
	m.G0 = s + 16
	cD = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if cD == 0 {
		goto aK
	}
	Fn2618(m, l0)
	a = m.M
aK:
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bl {
		goto u
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	if bm != 0 {
		goto u
	}
	Fn2144(m, b)
	a = m.M
u:
	c = t >> 31
	goto a
aC:
	ck = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ck != 0 {
		goto aL
	}
	r = 0
	goto e
aE:
	Fn4147(m, 16960634, 3288)
	a = m.M
	r = -1
	goto e
aL:
	cl = *(*int32)(unsafe.Add(a, _consts[58]))
	if cl != 20225472 {
		goto aM
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[59]))
	if aZ != -1 {
		a8 = aZ
		goto v
	}
aM:
	a0 = Fn2165(m, P)
	a = m.M
	if a0 != -1 {
		a8 = a0
		goto v
	}
	i = Fn4125(m)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(i+4)))
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if cm == a1 {
		goto aN
	}
	Fn4105(m, i)
	a = m.M
l:
	r = -1
	goto e
v:
	cq = Fn1821(m, b, P, a8, 0)
	a = m.M
	r = cq
	goto e
aN:
	a2 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if a2 != 20193232 {
		goto aO
	}
	a4 = 17036955
	a5 = a1
aP:
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	cp = Fn4103(m, a5, a4, q)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto l
	}
	Fn2144(m, i)
	a = m.M
	goto l
aO:
	cn = Fn2627(m, a2, 20193232)
	a = m.M
	if cn != 0 {
		goto aQ
	}
	a3 = 17036996
aR:
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = a3
	a5 = co
	goto aP
aQ:
	a3 = 17036955
	goto aR
aH:
	cw = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if cw != 0 {
		goto aS
	}
	t = 0
	goto f
aJ:
	Fn4147(m, 16960634, 3288)
	a = m.M
	t = -1
	goto f
aS:
	cx = *(*int32)(unsafe.Add(a, _consts[60]))
	if cx != 20225472 {
		goto aT
	}
	bb = *(*int32)(unsafe.Add(a, _consts[61]))
	if bb != -1 {
		bk = bb
		goto w
	}
aT:
	bc = Fn2165(m, S)
	a = m.M
	if bc != -1 {
		bk = bc
		goto w
	}
	j = Fn4125(m)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	if cy == bd {
		goto aU
	}
	Fn4105(m, j)
	a = m.M
m:
	t = -1
	goto f
w:
	cC = Fn1821(m, b, S, bk, 0)
	a = m.M
	t = cC
	goto f
aU:
	be = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if be != 20193232 {
		goto aV
	}
	bg = 17036955
	bh = bd
aW:
	*(*int32)(unsafe.Add(a, uint32(s))) = S
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
	cB = Fn4103(m, bh, bg, s)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		goto m
	}
	Fn2144(m, j)
	a = m.M
	goto m
aV:
	cz = Fn2627(m, be, 20193232)
	a = m.M
	if cz != 0 {
		goto aX
	}
	bf = 17036996
aY:
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = bf
	bh = cA
	goto aW
aX:
	bf = 17036955
	goto aY
}
func Fn2979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cv, c, cw, l, av, aw, ax, ay, az, Q, cx, cy, aA, cz, cA, cB int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, cC, aL, aM, cD, cE, aN int32
	var aO, aP, cF, aQ, cG, cH, aR, aS, cI, aT, cJ, aU, R, d, n, aV int32
	var aW, aX, aY, aZ, S, cK, cL, a0, cM, cN, cO, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, cP, bb, bc, cQ, cR, bd, be, bf, cS, bg, cT int32
	var cU, bh, bi, cV, bj, cW, bk, s, bl, bm, o, cX, T, bn, cY, cZ int32
	var c0, c1, c2, c3, U, c4, t, u, v, p, bo, bp, bq, br, bs, V int32
	var c5, c6, bt, c7, c8, c9, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var da, bE, bF, db, dc, bG, bH, bI, dd, bJ, de, df, bK, bL, dg, bM int32
	var dh, bN, W, bO, e, bP, i, di, k, D, E, X, bQ, bR, w, bS int32
	var bT, bU, bV, bW, bX, bY, dj, bZ, b0, b1, b2, b3, Y, b4, Z, dk int32
	var aa, ab, j, ac, q, x, y, b5, dl, ad, dm, b6, b7, r, z, dn int32
	var do, dp, dq, ae, b8, F, G, af, ag, ah, b9, ca, ai, H, cb, aj int32
	var cc, I, ak, cd, ce, J, cf, f, A, dr, ds, dt, du, cg, al, am int32
	var ch, ci, an, dv, dw, dx, dy, K, ao, L, ap, B, C, N, cj, aq int32
	var O, ck, ar, cl, P, as, cm, cn, h, g, co, dz, at, cp, dA, dB int32
	var cq, dC, au, dD, dE, dF, dG, cr, dH, dI, dJ, cs, dK, ct, dL, dM int32
	var dN, dO, cu, dP, b int32
	_, _ = dK, dP
	cv = m.G0
	c = cv - 48
	m.G0 = c
	if l3 != l4 {
		goto y
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if cw != 20225472 {
		goto z
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l != 0 {
		goto A
	}
	R = 0
g:
	b = R
a:
	m.G0 = c + 48
	return b
y:
	o = -1
	cX = Fn2980(m, l1, l2, l3, l4, c+8, 115, 60)
	a = m.M
	if cX == 0 {
		b = o
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if T != 115 {
		goto B
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bn == 0 {
		goto C
	}
	if bn != 32 {
		goto D
	}
	cY = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cY, 16869464)
	a = m.M
	b = o
	goto a
z:
	d = Fn2152(m, l1)
	a = m.M
	if d != 0 {
		goto E
	}
	b = -1
	goto a
A:
	av = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if av&64 != 0 {
		Q = 127
		goto F
	}
	aw = 2
	ax = int32(uint32(av)>>(uint(aw)%32)) & 7
	if ax == aw {
		goto G
	}
	ay = 1114111
H:
	if ax == 1 {
		goto I
	}
	az = ay
J:
	Q = az
F:
	cx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(cx) < uint32(Q) {
		goto K
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if l <= cy-aA {
		aR = aA
		goto h
	}
K:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cz != 0 {
		goto i
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+32))))
	if cA != 0 {
		goto i
	}
	cB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+33))) = uint8(cB)
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aB {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aB + 1
L:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aC = l1 + 16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD&64 != 0 {
		aI = 127
		goto M
	}
	aE = 2
	aF = int32(uint32(aD)>>(uint(aE)%32)) & 7
	if aF == aE {
		goto N
	}
	aG = 1114111
O:
	if aF == 1 {
		goto P
	}
	aH = aG
Q:
	aI = aH
M:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aJ&32 == 0 {
		goto R
	}
	if aJ&64 != 0 {
		goto S
	}
	aK = 28
T:
	aL = l1 + aK
U:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = aL
	aM = 0
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if cD != 0 {
		aN = aM
		aO = aM
		goto V
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aN = int32(uint32(cE)>>2) & 7
	aO = l
V:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = aO
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aN
	aP = l0 + 20
	cF = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = cF + l
	R = 0
	goto g
G:
	ay = 65535
	goto H
I:
	az = 255
	goto J
j:
	R = aU
	goto g
h:
	aS = 0
	cI = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3044(m, cI, aR, l1, aS, l)
	a = m.M
	aT = l0 + 20
	cJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cJ + l
	aU = aS
	goto j
i:
	aQ = -1
	cG = Fn2996(m, l0, l, Q)
	a = m.M
	if cG == aQ {
		aU = aQ
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aR = cH
	goto h
N:
	aG = 65535
	goto O
P:
	aH = 255
	goto Q
R:
	cC = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aL = cC
	goto U
S:
	aK = 20
	goto T
E:
	n = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if n != 0 {
		goto W
	}
	s = 0
k:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		b = s
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		b = s
		goto a
	}
	Fn2144(m, d)
	a = m.M
	b = s
	goto a
W:
	aV = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if aV&64 != 0 {
		S = 127
		goto X
	}
	aW = 2
	aX = int32(uint32(aV)>>(uint(aW)%32)) & 7
	if aX == aW {
		goto Y
	}
	aY = 1114111
Z:
	if aX == 1 {
		goto aa
	}
	aZ = aY
ab:
	S = aZ
X:
	cK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(cK) < uint32(S) {
		goto ac
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if n <= cL-a0 {
		bh = a0
		goto l
	}
ac:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cM != 0 {
		goto m
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+32))))
	if cN != 0 {
		goto m
	}
	cO = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+33))) = uint8(cO)
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a1 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	a2 = d + 16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3&64 != 0 {
		a8 = 127
		goto ae
	}
	a4 = 2
	a5 = int32(uint32(a3)>>(uint(a4)%32)) & 7
	if a5 == a4 {
		goto af
	}
	a6 = 1114111
ag:
	if a5 == 1 {
		goto ah
	}
	a7 = a6
ai:
	a8 = a7
ae:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a9&32 == 0 {
		goto aj
	}
	if a9&64 != 0 {
		goto ak
	}
	ba = 28
al:
	bb = d + ba
am:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = bb
	bc = 0
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if cQ != 0 {
		bd = bc
		be = bc
		goto an
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bd = int32(uint32(cR)>>2) & 7
	be = n
an:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = be
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bd
	bf = l0 + 20
	cS = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cS + n
	s = 0
	goto k
Y:
	aY = 65535
	goto Z
aa:
	aZ = 255
	goto ab
n:
	s = bk
	goto k
l:
	bi = 0
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3044(m, cV, bh, d, bi, n)
	a = m.M
	bj = l0 + 20
	cW = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cW + n
	bk = bi
	goto n
m:
	bg = -1
	cT = Fn2996(m, l0, n, S)
	a = m.M
	if cT == bg {
		bk = bg
		goto n
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bh = cU
	goto l
af:
	a6 = 65535
	goto ag
ah:
	a7 = 255
	goto ai
aj:
	cP = *(*int32)(unsafe.Add(a, uint32(d+28)))
	bb = cP
	goto am
ak:
	ba = 20
	goto al
B:
	dM = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	dO = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(T+-33) < 95 {
		goto ao
	}
	cu = 17044872
ap:
	dP = Fn4103(m, dO, cu, c)
	a = m.M
	b = o
	goto a
C:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if c0 == 0 {
		goto aq
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, c1, 16869509)
	a = m.M
	b = o
	goto a
D:
	cZ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cZ, 16869420)
	a = m.M
	b = o
	goto a
aq:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if c2 != 0 {
		c3 = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, c3, 16869575)
		a = m.M
		b = o
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U == 61 {
		c4 = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, c4, 16869367)
		a = m.M
		b = o
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+36))
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if v == -1 {
		goto ar
	}
	if t < v {
		goto o
	}
ar:
	if u == -1 {
		goto as
	}
	if u < t {
		goto o
	}
as:
	p = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if p != 0 {
		goto at
	}
	W = 0
p:
	b = W
	goto a
o:
	if t < u {
		goto au
	}
	bO = u
av:
	if u < 0 {
		goto aw
	}
	e = bO
ax:
	if v < e {
		goto ay
	}
	bP = v
az:
	if v < 0 {
		goto aA
	}
	i = bP
aB:
	if U == 94 {
		goto aC
	}
	if U != 62 {
		goto aD
	}
	k = i - e
q:
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(E) < uint32(D) {
		goto aE
	}
	X = E
aF:
	bQ = k + e
	if i != bQ {
		goto aG
	}
	bR = D
aH:
	if k != 0 {
		goto aI
	}
	w = bR
aJ:
	bS = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if bS&64 != 0 {
		bX = 127
		goto aK
	}
	bT = 2
	bU = int32(uint32(bS)>>(uint(bT)%32)) & 7
	if bU == bT {
		goto aL
	}
	bV = 1114111
aM:
	if bU == 1 {
		goto aN
	}
	bW = bV
aO:
	bX = bW
aK:
	if uint32(bX) <= uint32(w) {
		at = w
		cp = D
		goto aP
	}
	bY = 0
	dj = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if e != dj {
		goto aQ
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if bZ&64 == 0 {
		goto aR
	}
	g = 127
c:
	if uint32(g) < uint32(w) {
		goto aS
	}
	co = g
aT:
	dz = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	at = co
	cp = dz
aP:
	if uint32(cp) < uint32(at) {
		goto aU
	}
	if i == 0 {
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	dB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if dA-dB < i {
		goto r
	}
d:
	au = i - bQ
	if k == 0 {
		goto aV
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)))
	dE = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Fn3164(m, dD, dE, k, E)
	a = m.M
aV:
	if au == 0 {
		goto aW
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0)))
	dG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Fn3164(m, dF, k+e+dG, au, E)
	a = m.M
aW:
	cr = l0 + 20
	dH = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = dH + k
	if e != 0 {
		dI = *(*int32)(unsafe.Add(a, uint32(l0)))
		dJ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		cs = 0
		dK = Fn3043(m, dI, dJ, l1, cs, e, cs)
		a = m.M
	}
	ct = l0 + 20
	dL = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = au + e + dL
	b = 0
	goto a
at:
	bo = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if bo&64 != 0 {
		V = 127
		goto aX
	}
	bp = 2
	bq = int32(uint32(bo)>>(uint(bp)%32)) & 7
	if bq == bp {
		goto aY
	}
	br = 1114111
aZ:
	if bq == 1 {
		goto a0
	}
	bs = br
a1:
	V = bs
aX:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(c5) < uint32(V) {
		goto a2
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if p <= c6-bt {
		bK = bt
		goto s
	}
a2:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c7 != 0 {
		goto t
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+32))))
	if c8 != 0 {
		goto t
	}
	c9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+33))) = uint8(c9)
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bu {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bu + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	bv = l1 + 16
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw&64 != 0 {
		bB = 127
		goto a4
	}
	bx = 2
	by = int32(uint32(bw)>>(uint(bx)%32)) & 7
	if by == bx {
		goto a5
	}
	bz = 1114111
a6:
	if by == 1 {
		goto a7
	}
	bA = bz
a8:
	bB = bA
a4:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bC&32 == 0 {
		goto a9
	}
	if bC&64 != 0 {
		goto ba
	}
	bD = 28
bb:
	bE = l1 + bD
bc:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = bE
	bF = 0
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if db != 0 {
		bG = bF
		bH = bF
		goto bd
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	bG = int32(uint32(dc)>>2) & 7
	bH = p
bd:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = bH
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bG
	bI = l0 + 20
	dd = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = dd + p
	W = 0
	goto p
aY:
	br = 65535
	goto aZ
a0:
	bs = 255
	goto a1
u:
	W = bN
	goto p
s:
	bL = 0
	dg = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3044(m, dg, bK, l1, bL, p)
	a = m.M
	bM = l0 + 20
	dh = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = dh + p
	bN = bL
	goto u
t:
	bJ = -1
	de = Fn2996(m, l0, p, V)
	a = m.M
	if de == bJ {
		bN = bJ
		goto u
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bK = df
	goto s
a5:
	bz = 65535
	goto a6
a7:
	bA = 255
	goto a8
a9:
	da = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bE = da
	goto bc
ba:
	bD = 20
	goto bb
au:
	bO = t
	goto av
aw:
	e = t
	goto ax
ay:
	bP = e
	goto az
aA:
	i = e
	goto aB
aD:
	k = 0
	goto q
aC:
	di = base.I32_div_s(i-e, int32(2))
	k = di
	goto q
aE:
	X = D
	goto aF
aG:
	bR = X
	goto aH
aI:
	w = X
	goto aJ
aL:
	bV = 65535
	goto aM
aN:
	bW = 255
	goto aO
aQ:
	if bY != e {
		goto be
	}
	g = 127
	goto c
aR:
	b0 = 2
	b1 = int32(uint32(bZ)>>(uint(b0)%32)) & 7
	if b1 == b0 {
		goto bf
	}
	b2 = 1114111
bg:
	if b1 == 1 {
		goto bh
	}
	b3 = b2
bi:
	g = b3
	goto c
bf:
	b2 = 65535
	goto bg
bh:
	b3 = 255
	goto bi
be:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if Y&64 != 0 {
		g = 127
		goto c
	}
	b4 = l1 + 28
	Z = int32(uint32(Y)>>2) & 7
	if Y&32 != 0 {
		aa = b4
		goto bj
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b4)))
	aa = dk
bj:
	ab = Z * bY
	j = aa + ab
	ac = Z * e
	q = aa + ac
	switch Z + -1 {
	default:
	case 1:
		goto bk
	case 2:
		goto bl
	case 3:
		goto bm
	}
	x = j
bn:
	if uint32(x) < uint32(q) {
		goto bo
	}
	g = 127
	goto c
b:
	g = h
	goto c
bk:
	J = j + (ac-ab)&-8
	if uint32(j) < uint32(J) {
		goto bp
	}
	B = 127
	C = j
	N = -128
e:
	if uint32(q) <= uint32(C) {
		h = B
		goto b
	}
	cj = B
	aq = C
	O = N
bq:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if O&ck == 0 {
		as = cj
		cm = O
		goto v
	}
	ar = O
br:
	if ar != -128 {
		goto bs
	}
	cl = 255
	P = -256
bt:
	if P&ck == 0 {
		as = cl
		cm = P
		goto v
	}
	ar = P
	goto br
bm:
	b6 = j + (ac-ab)&-16
	if uint32(j) < uint32(b6) {
		goto bu
	}
	ag = 127
	ah = j
	b9 = -128
bv:
	if uint32(q) <= uint32(ah) {
		h = ag
		goto b
	}
	ca = ag
	ai = ah
	H = b9
bw:
	cb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cb&H == 0 {
		ak = ca
		cd = H
		goto w
	}
	aj = H
bx:
	if aj != -128 {
		goto by
	}
	cc = 255
	I = -256
bz:
	if I&cb == 0 {
		ak = cc
		cd = I
		goto w
	}
	aj = I
	goto bx
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	if x&3 == 0 {
		goto bA
	}
	ad = x
bB:
	dm = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	if -1 < dm {
		x = ad + 1
		goto bn
	}
	h = 255
	goto b
bA:
	y = x
bC:
	b5 = y + 4
	if uint32(q) < uint32(b5) {
		goto bD
	}
	dl = *(*int32)(unsafe.Add(a, uint32(y)))
	if dl&-2139062144 == 0 {
		y = b5
		goto bC
	}
	g = 255
	goto c
bD:
	if y != q {
		ad = y
		goto bB
	}
	g = 127
	goto c
bu:
	b7 = 127
	r = j
	z = -128
bE:
	dn = *(*int32)(unsafe.Add(a, uint32(r+4)))
	do = *(*int32)(unsafe.Add(a, uint32(r)))
	dp = *(*int32)(unsafe.Add(a, uint32(r+8)))
	dq = *(*int32)(unsafe.Add(a, uint32(r+12)))
	ae = dn | do | dp | dq
	if ae&z == 0 {
		F = b7
		G = z
		goto x
	}
	b8 = 1114111
	if z == -128 {
		goto bF
	}
	if z == -65536 {
		h = b8
		goto b
	}
bG:
	if 65536 <= uint32(ae) {
		h = b8
		goto b
	}
	F = 65535
	G = -65536
x:
	af = r + 16
	if uint32(af) < uint32(b6) {
		b7 = F
		r = af
		z = G
		goto bE
	}
	ag = F
	ah = af
	b9 = G
	goto bv
bF:
	if 256 <= uint32(ae) {
		goto bG
	}
	F = 255
	G = -256
	goto x
w:
	ce = ai + 4
	if uint32(q) <= uint32(ce) {
		h = ak
		goto b
	}
	ca = ak
	ai = ce
	H = cd
	goto bw
bH:
	h = 1114111
	goto b
by:
	if aj == -65536 {
		goto bH
	}
	cc = 65535
	I = -65536
	goto bz
bp:
	cf = 127
	f = j
	A = -128
bI:
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(f+2))))
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(f+4))))
	du = int32(*(*uint16)(unsafe.Add(a, uint32(f+6))))
	cg = dr | ds | dt | du
	if cg&A&65535 == 0 {
		K = cf
		ao = f
		L = A
		goto f
	}
	if A == -128 {
		goto bJ
	}
	if A != -256 {
		goto bK
	}
	g = 65535
	goto c
bL:
	B = K
	C = ap
	N = L
	goto e
f:
	ap = ao + 8
	if uint32(ap) < uint32(J) {
		cf = K
		f = ap
		A = L
		goto bI
	}
	goto bL
bM:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(f+10))))
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(f+8))))
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(f+12))))
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(f+14))))
	if 256 <= uint32(dv|dw|dx|dy) {
		h = al
		goto b
	}
	K = 255
	ao = am
	L = -256
	goto f
bK:
	ch = 65535
	ci = -65536
	an = f + 8
	if uint32(J) <= uint32(an) {
		B = ch
		C = an
		N = ci
		goto e
	}
	K = ch
	ao = an
	L = ci
	goto f
bJ:
	al = 65535
	if 256 <= uint32(cg&al) {
		h = al
		goto b
	}
	am = f + 8
	if uint32(am) < uint32(J) {
		goto bM
	}
	B = 255
	C = am
	N = -256
	goto e
bN:
	h = as
	goto b
v:
	cn = aq + 2
	if uint32(cn) < uint32(q) {
		cj = as
		aq = cn
		O = cm
		goto bq
	}
	goto bN
bO:
	g = 65535
	goto c
bs:
	if ar == -256 {
		goto bO
	}
	cl = 65535
	P = -65536
	goto bt
aS:
	co = w
	goto aT
r:
	cq = -1
	dC = Fn2996(m, l0, i, at)
	a = m.M
	if dC == cq {
		b = cq
		goto a
	}
	goto d
aU:
	if i == 0 {
		goto d
	}
	goto r
ao:
	cu = 17044927
	goto ap
}
func Fn3111(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aI, C, N, W, X, e, aJ, Y, n, s, aK, o, aL, aM, aN, aO int32
	var Z, aP, aQ, j, aa, aR, aS, aT, aU, aV, aW, aX, ab, O, p, aY int32
	var c, aZ, a0, a1, a2, a3, ac, a4, t, a5, u, a6, ad, ae, a7, a8 int32
	var a9, ba, bb, bc, bd, k, D, af, ag, be, bf, P, bg, bh, ah, ai int32
	var i, Q, aj, bi, b, d, E, bj, ak, al, bk, v, am, an, w, bl int32
	var x, ao, ap, y, bm, z, aq, ar, as, A, bn, at, l, f, g, bo int32
	var F, R, bp, au, av, aw, S, T, G, q, r, H, ax, bq, ay, U int32
	var az, I, br, aA, aB, aC, J, aD, bs, aE, V, K, bt, aF, B, L int32
	var bu, aG, aH, h int32
	_, _, _ = a6, a9, bh
	aI = m.G0
	C = aI - 16
	m.G0 = C
	if l0 != 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = X
	if X != 0 {
		goto j
	}
	Fn2144(m, N)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	h = 1
a:
	m.G0 = C + 16
	return h
p:
	e = Fn6806(m, l0)
	a = m.M
	if e == 0 {
		h = 0
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(aJ+84)))
	if Y&268435456 == 0 {
		goto q
	}
	i = e
r:
	Q = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if Q&32 == 0 {
		goto s
	}
	if Q&64 != 0 {
		goto t
	}
	aj = 28
u:
	b = i + aj
v:
	d = *(*int32)(unsafe.Add(a, uint32(i+8)))
	switch int32(uint32(Q)>>2)&7 + -1 {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	}
	if 15 < d {
		goto z
	}
	if uint32(b+d) <= uint32(b) {
		goto b
	}
	E = 0
A:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b+E))))
	if bj == 0 {
		B = E
		goto e
	}
	ak = E + 1
	if d != ak {
		E = ak
		goto A
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	h = 131072
	goto a
q:
	if Y&134217728 == 0 {
		goto B
	}
	n = e + 16
	s = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aK = 0
	o = *(*int32)(unsafe.Add(a, _consts[18]))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62])))
	if aL == aK {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64])))
	aO = Fn3050(m, n, s, aM, aN, 0)
	a = m.M
	D = aO
k:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto l
	}
	Fn2144(m, e)
	a = m.M
l:
	if D != 0 {
		i = D
		goto r
	}
	h = 0
	goto a
B:
	be = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+12)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bf
	P = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = Fn4103(m, bg, 16850972, C)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		h = P
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		h = P
		goto a
	}
	Fn2144(m, e)
	a = m.M
	h = P
	goto a
C:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	if Z != 0 {
		aP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64])))
		aQ = Fn3079(m, n, s, Z, aP)
		a = m.M
		D = aQ
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[66])))
	aa = 1
	if j == 0 {
		O = aa
		goto h
	}
	aR = Fn12698(m, j, 17243816)
	a = m.M
	if aR == 0 {
		O = aa
		goto h
	}
	aS = Fn12698(m, j, 17243844)
	a = m.M
	if aS != 0 {
		goto D
	}
	p = 2
f:
	aY = m.G0
	c = aY - 48
	m.G0 = c
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(n+s))))
	if aZ != 0 {
		goto E
	}
	a0 = Fn12685(m, n)
	a = m.M
	if s == a0 {
		goto F
	}
E:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, a2, 16912549)
	a = m.M
	k = a1
d:
	m.G0 = c + 48
	D = k
	goto k
h:
	p = O
	goto f
D:
	aT = Fn12698(m, j, 17243908)
	a = m.M
	if aT == 0 {
		p = 3
		goto f
	}
	aU = Fn12698(m, j, 17243940)
	a = m.M
	if aU == 0 {
		p = 4
		goto f
	}
	aV = Fn12698(m, j, 17243968)
	a = m.M
	if aV == 0 {
		p = 5
		goto f
	}
	aW = Fn12698(m, j, 17244036)
	a = m.M
	if aW == 0 {
		p = 6
		goto f
	}
	aX = Fn12698(m, j, 17244092)
	a = m.M
	if aX != 0 {
		goto G
	}
	ab = 7
H:
	O = ab
	goto h
G:
	ab = 8
	goto H
F:
	a3 = Fn5224(m, n, c+44, c+40, c+36, 0, p)
	a = m.M
	switch a3 + 3 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	case 3:
		goto K
	}
	a9 = Fn4137(m)
	a = m.M
	k = 0
	goto d
K:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bc = Fn3047(m, ba, bb)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn2361(m, bd)
	a = m.M
	k = bc
	goto d
I:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, a8, 16868445)
	a = m.M
	k = a7
	goto d
J:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ac + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = a4
	*(*int32)(unsafe.Add(a, uint32(c))) = 16928606
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	t = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[67]))
	u = Fn867(m, a5, 16835669, c)
	a = m.M
	if u == t {
		k = t
		goto d
	}
	a6 = Fn3806(m, u)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		k = t
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	if ae != 0 {
		k = t
		goto d
	}
	Fn2144(m, u)
	a = m.M
	k = t
	goto d
s:
	bi = *(*int32)(unsafe.Add(a, uint32(i+28)))
	b = bi
	goto v
t:
	aj = 20
	goto u
e:
	L = 0
	if B < L {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bu, 16867040)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		h = L
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		h = L
		goto a
	}
	Fn2144(m, i)
	a = m.M
	h = L
	goto a
y:
	if 15 < d {
		goto L
	}
	aB = b + d<<2
	if uint32(aB) <= uint32(b) {
		goto b
	}
	K = 0
M:
	bt = *(*int32)(unsafe.Add(a, uint32(b+K)))
	if bt == 0 {
		goto N
	}
	aF = K + 4
	if uint32(aB) <= uint32(b+aF) {
		goto b
	}
	K = aF
	goto M
x:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	az = b + d<<1
	if uint32(az) <= uint32(b) {
		goto b
	}
	I = 0
O:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(b+I))))
	if br != 0 {
		goto P
	}
	B = I >> 1
	goto e
z:
	al = 0
	if b&3 == al {
		goto m
	}
	if d == 0 {
		goto m
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bk != 0 {
		goto Q
	}
	q = b
	r = d
g:
	H = q
	ax = r
R:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bq != 0 {
		goto S
	}
	U = H
T:
	if U == 0 {
		goto b
	}
	B = U - b
	goto e
i:
	U = 0
	goto T
c:
	if l == 0 {
		goto i
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bo == 0 {
		T = f
		G = g
		goto n
	}
	if uint32(g) < 4 {
		T = f
		G = g
		goto n
	}
	F = f
	R = g
U:
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	au = bp ^ 0
	av = -2139062144
	if (16843008-au|au)&av != av {
		q = F
		r = R
		goto g
	}
	aw = F + 4
	S = R + -4
	if 3 < uint32(S) {
		F = aw
		R = S
		goto U
	}
	T = aw
	G = S
n:
	if G == 0 {
		goto i
	}
	q = T
	r = G
	goto g
m:
	l = base.B2i32(d != al)
	f = b
	g = d
	goto c
Q:
	v = d + -1
	am = 0
	an = base.B2i32(v != am)
	w = b + 1
	if w&3 == am {
		l = an
		f = w
		g = v
		goto c
	}
	if v == 0 {
		l = an
		f = w
		g = v
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bl == 0 {
		q = w
		r = v
		goto g
	}
	x = d + -2
	ao = 0
	ap = base.B2i32(x != ao)
	y = b + 2
	if y&3 == ao {
		l = ap
		f = y
		g = x
		goto c
	}
	if x == 0 {
		l = ap
		f = y
		g = x
		goto c
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bm == 0 {
		q = y
		r = x
		goto g
	}
	z = d + -3
	aq = 0
	ar = base.B2i32(z != aq)
	as = 3
	A = b + as
	if A&as == aq {
		l = ar
		f = A
		g = z
		goto c
	}
	if z == 0 {
		l = ar
		f = A
		g = z
		goto c
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bn == 0 {
		q = A
		r = z
		goto g
	}
	at = d + -4
	l = base.B2i32(at != 0)
	f = b + 4
	g = at
	goto c
S:
	ay = ax + -1
	if ay != 0 {
		H = H + 1
		ax = ay
		goto R
	}
	goto i
P:
	aA = I + 2
	if uint32(b+aA) < uint32(az) {
		I = aA
		goto O
	}
	goto b
L:
	aC = 0
	if d == aC {
		goto o
	}
	J = b
	aD = d
V:
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if bs != aC {
		goto W
	}
	V = J
X:
	if V == 0 {
		goto b
	}
	B = (V - b) >> 2
	goto e
o:
	V = 0
	goto X
W:
	aE = aD + -1
	if aE != 0 {
		J = J + 4
		aD = aE
		goto V
	}
	goto o
N:
	B = K >> 2
	goto e
}
func Fn3255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bY, b, aw, v, S, i, y, bZ, b0, ax, ay, b1, T, c, az, j int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, aA, aB, U, cb, k, aC, aD int32
	var aE, z, aF, aG, aH, aI, V, aJ, aK, W, X, aL, cc, aM, aN, f int32
	var s, aO, A, B, aP, aQ, Y, aR, aS, Z, aT, aU, C, aV, aa, aW int32
	var aX, ab, aY, D, aZ, a0, w, ac, l, E, cd, ce, a1, a2, cf, ad int32
	var d, a3, n, cg, ch, ci, cj, ck, cl, cm, cn, co, a4, a5, ae, cp int32
	var o, a6, a7, a8, F, a9, ba, bb, bc, af, bd, be, ag, ah, bf, cq int32
	var bg, bh, g, t, bi, G, H, bj, bk, ai, bl, bm, aj, bn, bo, I int32
	var bp, ak, bq, br, al, bs, J, bt, bu, x, am, p, K, cr, cs, bv int32
	var bw, ct, an, e, bx, q, cu, cv, cw, cx, cy, cz, cA, cB, cC, by int32
	var bz, ao, cD, r, bA, bB, bC, L, bD, bE, bF, bG, ap, bH, bI, aq int32
	var ar, bJ, cE, bK, bL, h, u, bM, N, O, bN, bO, as, bP, bQ, at int32
	var bR, bS, P, bT, au, bU, bV, av, bW, Q, bX, R int32
	var cF, cG, cH, cI, cJ, cK int64
	bY = m.G0
	b = bY - 16
	m.G0 = b
	if 1 <= l2 {
		goto n
	}
	R = 0
d:
	m.G0 = b + 16
	return R
n:
	switch l0 + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	bu = 0
	x = bu
	am = bu
q:
	p = *(*int32)(unsafe.Add(a, uint32(l1+am<<2)))
	K = b + 4
	if 1114111 < uint32(p) {
		bv = 0
		goto r
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>6)&67108862)+uint32(_consts[68]))))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(cr<<8|p&127<<1)+uint32(_consts[69]))))
	bv = cs
r:
	bw = bv << 4
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[70]))))
	if ct&64 == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[71])))
	e = int32(uint32(an)>>20) & 7
	if e == 0 {
		goto e
	}
	bx = 2
	q = an&65535<<(uint(bx)%32) + an>>24<<(uint(bx)%32)
	cu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(K))) = cu
	if e == 1 {
		h = e
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = cv
	if e == 2 {
		h = e
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = cw
	if e == 3 {
		h = e
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = cx
	if e == 4 {
		h = e
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = cy
	if e == 5 {
		h = e
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = cz
	if e == 6 {
		h = e
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = cA
	u = e
f:
	if u < 1 {
		Q = x
		goto g
	}
	if u == 1 {
		au = x
		bU = 0
		goto s
	}
	bM = 0
	N = l3 + x<<2
	O = b + 4
	bN = bM
t:
	bO = *(*int32)(unsafe.Add(a, uint32(l4)))
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(as) < uint32(bO) {
		goto u
	}
	bP = as
v:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bP
	*(*int32)(unsafe.Add(a, uint32(N))) = as
	bQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	at = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if uint32(at) < uint32(bQ) {
		goto w
	}
	bR = at
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bR
	*(*int32)(unsafe.Add(a, uint32(N+4))) = at
	bS = 8
	P = bN + -2
	if bM-u&2147483646 != P {
		N = N + bS
		O = O + bS
		bN = P
		goto t
	}
	bT = x - P
	if u&1 == 0 {
		Q = bT
		goto g
	}
	au = bT
	bU = 0 - P
s:
	bV = *(*int32)(unsafe.Add(a, uint32(l4)))
	av = *(*int32)(unsafe.Add(a, uint32(b+4+bU<<2)))
	if uint32(av) < uint32(bV) {
		goto y
	}
	bW = av
z:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bW
	*(*int32)(unsafe.Add(a, uint32(l3+au<<2))) = av
	Q = au + 1
g:
	bX = am + 1
	if bX != l2 {
		x = Q
		am = bX
		goto q
	}
	R = Q
	goto d
p:
	a0 = 0
	w = a0
	ac = a0
A:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1+ac<<1))))
	E = b + 4
	if 1114111 < uint32(l) {
		a1 = 0
		goto B
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&67108862)+uint32(_consts[68]))))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(cd<<8|l&127<<1)+uint32(_consts[69]))))
	a1 = ce
B:
	a2 = a1 << 4
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[70]))))
	if cf&64 == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[71])))
	d = int32(uint32(ad)>>20) & 7
	if d == 0 {
		goto h
	}
	a3 = 2
	n = ad&65535<<(uint(a3)%32) + ad>>24<<(uint(a3)%32)
	cg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(E))) = cg
	if d == 1 {
		g = d
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = ch
	if d == 2 {
		g = d
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = ci
	if d == 3 {
		g = d
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = cj
	if d == 4 {
		g = d
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ck
	if d == 5 {
		g = d
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = cl
	if d == 6 {
		g = d
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = cm
	t = d
i:
	if t < 1 {
		J = w
		goto j
	}
	if t == 1 {
		ak = w
		bq = 0
		goto C
	}
	bi = 0
	G = l3 + w<<2
	H = b + 4
	bj = bi
D:
	bk = *(*int32)(unsafe.Add(a, uint32(l4)))
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(ai) < uint32(bk) {
		goto E
	}
	bl = ai
F:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bl
	*(*int32)(unsafe.Add(a, uint32(G))) = ai
	bm = *(*int32)(unsafe.Add(a, uint32(l4)))
	aj = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if uint32(aj) < uint32(bm) {
		goto G
	}
	bn = aj
H:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bn
	*(*int32)(unsafe.Add(a, uint32(G+4))) = aj
	bo = 8
	I = bj + -2
	if bi-t&2147483646 != I {
		G = G + bo
		H = H + bo
		bj = I
		goto D
	}
	bp = w - I
	if t&1 == 0 {
		J = bp
		goto j
	}
	ak = bp
	bq = 0 - I
C:
	br = *(*int32)(unsafe.Add(a, uint32(l4)))
	al = *(*int32)(unsafe.Add(a, uint32(b+4+bq<<2)))
	if uint32(al) < uint32(br) {
		goto I
	}
	bs = al
J:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bs
	*(*int32)(unsafe.Add(a, uint32(l3+ak<<2))) = al
	J = ak + 1
j:
	bt = ac + 1
	if bt != l2 {
		w = J
		ac = bt
		goto A
	}
	R = J
	goto d
o:
	aw = 0
	v = aw
	S = aw
K:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1+S))))
	y = b + 4
	if 1114111 < uint32(i) {
		ax = 0
		goto L
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&67108862)+uint32(_consts[68]))))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ<<8|i&127<<1)+uint32(_consts[69]))))
	ax = b0
L:
	ay = ax << 4
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[70]))))
	if b1&64 == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[71])))
	c = int32(uint32(T)>>20) & 7
	if c == 0 {
		goto k
	}
	az = 2
	j = T&65535<<(uint(az)%32) + T>>24<<(uint(az)%32)
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(y))) = b2
	if c == 1 {
		f = c
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = b3
	if c == 2 {
		f = c
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = b4
	if c == 3 {
		f = c
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b5
	if c == 4 {
		f = c
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b6
	if c == 5 {
		f = c
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b7
	if c == 6 {
		f = c
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b8
	s = c
l:
	if s < 1 {
		D = v
		goto m
	}
	if s == 1 {
		aa = v
		aW = 0
		goto M
	}
	aO = 0
	A = l3 + v<<2
	B = b + 4
	aP = aO
N:
	aQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(Y) < uint32(aQ) {
		goto O
	}
	aR = Y
P:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aR
	*(*int32)(unsafe.Add(a, uint32(A))) = Y
	aS = *(*int32)(unsafe.Add(a, uint32(l4)))
	Z = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if uint32(Z) < uint32(aS) {
		goto Q
	}
	aT = Z
R:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aT
	*(*int32)(unsafe.Add(a, uint32(A+4))) = Z
	aU = 8
	C = aP + -2
	if aO-s&2147483646 != C {
		A = A + aU
		B = B + aU
		aP = C
		goto N
	}
	aV = v - C
	if s&1 == 0 {
		D = aV
		goto m
	}
	aa = aV
	aW = 0 - C
M:
	aX = *(*int32)(unsafe.Add(a, uint32(l4)))
	ab = *(*int32)(unsafe.Add(a, uint32(b+4+aW<<2)))
	if uint32(ab) < uint32(aX) {
		goto S
	}
	aY = ab
T:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aY
	*(*int32)(unsafe.Add(a, uint32(l3+aa<<2))) = ab
	D = aa + 1
m:
	aZ = S + 1
	if aZ != l2 {
		v = D
		S = aZ
		goto K
	}
	R = D
	goto d
U:
	*(*int32)(unsafe.Add(a, uint32(y))) = U + i
	s = 1
	goto l
c:
	s = f
	goto l
k:
	if 1114111 < uint32(i) {
		aA = 0
		goto V
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&67108862)+uint32(_consts[68]))))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b9<<8|i&127<<1)+uint32(_consts[69]))))
	aA = ca
V:
	aB = aA << 4
	U = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[71])))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[70]))))
	if cb&64 == 0 {
		goto U
	}
	k = U >> 24
	if k < 1 {
		f = k
		goto c
	}
	aC = k & 3
	aD = U & 65535 << 2
	if uint32(k) < 4 {
		aJ = 0
		goto W
	}
	aE = 0
	z = aE
	aF = aE
X:
	aG = y + z
	aH = aD + 17144256 + z
	cF = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = cF
	aI = 8
	cG = *(*int64)(unsafe.Add(a, uint32(aH+aI)))
	*(*int64)(unsafe.Add(a, uint32(aG+aI))) = cG
	V = aF + 4
	if k&2147483644 != V {
		z = z + 16
		aF = V
		goto X
	}
	if aC == 0 {
		f = k
		goto c
	}
	aJ = V
W:
	aK = aJ << 2
	W = aK + aD + 17144256
	X = y + aK
	aL = aC
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = cc
	aM = 4
	aN = aL + -1
	if aN != 0 {
		W = W + aM
		X = X + aM
		aL = aN
		goto Y
	}
	f = k
	goto c
O:
	aR = aQ
	goto P
Q:
	aT = aS
	goto R
S:
	aY = aX
	goto T
Z:
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + l
	t = 1
	goto i
b:
	t = g
	goto i
h:
	if 1114111 < uint32(l) {
		a4 = 0
		goto aa
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&67108862)+uint32(_consts[68]))))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(cn<<8|l&127<<1)+uint32(_consts[69]))))
	a4 = co
aa:
	a5 = a4 << 4
	ae = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[71])))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[70]))))
	if cp&64 == 0 {
		goto Z
	}
	o = ae >> 24
	if o < 1 {
		g = o
		goto b
	}
	a6 = o & 3
	a7 = ae & 65535 << 2
	if uint32(o) < 4 {
		bd = 0
		goto ab
	}
	a8 = 0
	F = a8
	a9 = a8
ac:
	ba = E + F
	bb = a7 + 17144256 + F
	cH = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(ba))) = cH
	bc = 8
	cI = *(*int64)(unsafe.Add(a, uint32(bb+bc)))
	*(*int64)(unsafe.Add(a, uint32(ba+bc))) = cI
	af = a9 + 4
	if o&2147483644 != af {
		F = F + 16
		a9 = af
		goto ac
	}
	if a6 == 0 {
		g = o
		goto b
	}
	bd = af
ab:
	be = bd << 2
	ag = be + a7 + 17144256
	ah = E + be
	bf = a6
ad:
	cq = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = cq
	bg = 4
	bh = bf + -1
	if bh != 0 {
		ag = ag + bg
		ah = ah + bg
		bf = bh
		goto ad
	}
	g = o
	goto b
E:
	bl = bk
	goto F
G:
	bn = bm
	goto H
I:
	bs = br
	goto J
ae:
	*(*int32)(unsafe.Add(a, uint32(K))) = ao + p
	u = 1
	goto f
a:
	u = h
	goto f
e:
	if 1114111 < uint32(p) {
		by = 0
		goto af
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>6)&67108862)+uint32(_consts[68]))))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(cB<<8|p&127<<1)+uint32(_consts[69]))))
	by = cC
af:
	bz = by << 4
	ao = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[71])))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[70]))))
	if cD&64 == 0 {
		goto ae
	}
	r = ao >> 24
	if r < 1 {
		h = r
		goto a
	}
	bA = r & 3
	bB = ao & 65535 << 2
	if uint32(r) < 4 {
		bH = 0
		goto ag
	}
	bC = 0
	L = bC
	bD = bC
ah:
	bE = K + L
	bF = bB + 17144256 + L
	cJ = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(bE))) = cJ
	bG = 8
	cK = *(*int64)(unsafe.Add(a, uint32(bF+bG)))
	*(*int64)(unsafe.Add(a, uint32(bE+bG))) = cK
	ap = bD + 4
	if r&2147483644 != ap {
		L = L + 16
		bD = ap
		goto ah
	}
	if bA == 0 {
		h = r
		goto a
	}
	bH = ap
ag:
	bI = bH << 2
	aq = bI + bB + 17144256
	ar = K + bI
	bJ = bA
ai:
	cE = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = cE
	bK = 4
	bL = bJ + -1
	if bL != 0 {
		aq = aq + bK
		ar = ar + bK
		bJ = bL
		goto ai
	}
	h = r
	goto a
u:
	bP = bO
	goto v
w:
	bR = bQ
	goto x
y:
	bW = bV
	goto z
}
func Fn3612(m *base.Module, l0 int32) int32 {
	a := m.M
	var aE, b, S, aF, k, T, c, h, i, aG, aH, aI, j, aJ, U, V int32
	var aK, aL, aM, W, aN, aO, aP, aQ, l, d, n, X, aR, Y, aS, Z int32
	var aT, o, p, q, aa, aU, ab, aV, ac, aW, r, s, t, ad, aX, ae int32
	var aY, af, aZ, u, v, a0, a1, a2, ag, a3, w, e, x, ah, a4, ai int32
	var a5, aj, a6, y, z, A, ak, a7, al, a8, am, a9, B, C, D, an int32
	var ba, ao, bb, ap, bc, E, F, bd, be, bf, aq, G, f, H, ar, bg int32
	var as, bh, at, bi, I, J, K, au, bj, av, bk, aw, bl, L, N, O int32
	var ax, bm, ay, bn, az, bo, P, Q, bp, bq, br, aA, aB, R, bs, aC int32
	var aD, bt, g int32
	_, _, _, _, _, _ = aI, aM, aP, a2, bf, br
	aE = m.G0
	b = aE - 96
	m.G0 = b
	if l0 != 0 {
		goto t
	}
	g = 1
a:
	m.G0 = b + 96
	return g
t:
	S = 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aF < S {
		g = S
		goto a
	}
	k = l0 + 8
	T = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+16)))
	i = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if h <= i {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	aI = Fn4103(m, aH, 16946347, b)
	a = m.M
	g = aG
	goto a
w:
	g = aC
	goto a
b:
	aC = 1
	aD = T + aC
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aD < bt {
		k = k + 4
		T = aD
		goto u
	}
	goto w
v:
	j = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if -1 < h {
		goto d
	}
	if i == h {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+28)))
	V = aJ
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[6]))
	aM = Fn4103(m, aL, 16946279, b+80)
	a = m.M
	g = aK
	goto a
e:
	if i != h {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if j <= W {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	aP = Fn4103(m, aO, 16930043, b+16)
	a = m.M
	g = aN
	goto a
d:
	if -1 < j {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if j == U {
		goto e
	}
	V = U
	goto x
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aQ + -1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
		goto b
	}
c:
	bs = Fn3611(m, R, 1)
	a = m.M
	if bs != 0 {
		goto b
	}
	g = 0
	goto a
g:
	aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aB == 0 {
		goto b
	}
	R = aB
	goto c
A:
	G = 16920033
	f = *(*int32)(unsafe.Add(a, uint32(c+4)))
	H = 0
	ar = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if ar&64 == H {
		I = H
		goto h
	}
	bg = Fn12685(m, G)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bg != as {
		I = H
		goto h
	}
	if ar&32 == 0 {
		goto B
	}
	at = f + 20
C:
	bi = Fn12675(m, at, G, as)
	a = m.M
	I = base.B2i32(bi == 0)
h:
	if I != 0 {
		Q = G
		goto i
	}
	J = 16909273
	K = 0
	au = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if au&64 == K {
		L = K
		goto j
	}
	bj = Fn12685(m, J)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bj != av {
		L = K
		goto j
	}
	if au&32 == 0 {
		goto D
	}
	aw = f + 20
E:
	bl = Fn12675(m, aw, J, av)
	a = m.M
	L = base.B2i32(bl == 0)
j:
	if L != 0 {
		Q = J
		goto i
	}
	N = 16915469
	O = 0
	ax = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if ax&64 == O {
		P = O
		goto k
	}
	bm = Fn12685(m, N)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bm != ay {
		P = O
		goto k
	}
	if ax&32 == 0 {
		goto F
	}
	az = f + 20
G:
	bo = Fn12675(m, az, N, ay)
	a = m.M
	P = base.B2i32(bo == 0)
k:
	if P == 0 {
		goto H
	}
	Q = N
i:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[6]))
	br = Fn4103(m, bq, 16794648, b+64)
	a = m.M
	g = bp
	goto a
z:
	w = 16920033
	e = *(*int32)(unsafe.Add(a, uint32(c+4)))
	x = 0
	ah = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if ah&64 == x {
		y = x
		goto l
	}
	a4 = Fn12685(m, w)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a4 != ai {
		y = x
		goto l
	}
	if ah&32 == 0 {
		goto I
	}
	aj = e + 20
J:
	a6 = Fn12675(m, aj, w, ai)
	a = m.M
	y = base.B2i32(a6 == 0)
l:
	if y != 0 {
		F = w
		goto m
	}
	z = 16909273
	A = 0
	ak = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if ak&64 == A {
		B = A
		goto n
	}
	a7 = Fn12685(m, z)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a7 != al {
		B = A
		goto n
	}
	if ak&32 == 0 {
		goto K
	}
	am = e + 20
L:
	a9 = Fn12675(m, am, z, al)
	a = m.M
	B = base.B2i32(a9 == 0)
n:
	if B != 0 {
		F = z
		goto m
	}
	C = 16915469
	D = 0
	an = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if an&64 == D {
		E = D
		goto o
	}
	ba = Fn12685(m, C)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ba != ao {
		E = D
		goto o
	}
	if an&32 == 0 {
		goto M
	}
	ap = e + 20
N:
	bc = Fn12675(m, ap, C, ao)
	a = m.M
	E = base.B2i32(bc == 0)
o:
	if E == 0 {
		goto O
	}
	F = C
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[6]))
	bf = Fn4103(m, be, 16794648, b+48)
	a = m.M
	g = bd
	goto a
y:
	l = 16920033
	d = *(*int32)(unsafe.Add(a, uint32(c+4)))
	n = 0
	X = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if X&64 == n {
		o = n
		goto p
	}
	aR = Fn12685(m, l)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aR != Y {
		o = n
		goto p
	}
	if X&32 == 0 {
		goto P
	}
	Z = d + 20
Q:
	aT = Fn12675(m, Z, l, Y)
	a = m.M
	o = base.B2i32(aT == 0)
p:
	if o != 0 {
		v = l
		goto q
	}
	p = 16909273
	q = 0
	aa = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if aa&64 == q {
		r = q
		goto r
	}
	aU = Fn12685(m, p)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aU != ab {
		r = q
		goto r
	}
	if aa&32 == 0 {
		goto R
	}
	ac = d + 20
S:
	aW = Fn12675(m, ac, p, ab)
	a = m.M
	r = base.B2i32(aW == 0)
r:
	if r != 0 {
		v = p
		goto q
	}
	s = 16915469
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if ad&64 == t {
		u = t
		goto s
	}
	aX = Fn12685(m, s)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aX != ae {
		u = t
		goto s
	}
	if ad&32 == 0 {
		goto T
	}
	af = d + 20
U:
	aZ = Fn12675(m, af, s, ae)
	a = m.M
	u = base.B2i32(aZ == 0)
s:
	if u == 0 {
		goto V
	}
	v = s
q:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[6]))
	a2 = Fn4103(m, a1, 16794648, b+32)
	a = m.M
	g = a0
	goto a
V:
	ag = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ag == 0 {
		goto g
	}
	a3 = Fn3611(m, ag, 1)
	a = m.M
	if a3 != 0 {
		goto g
	}
	g = 0
	goto a
P:
	aS = *(*int32)(unsafe.Add(a, uint32(d+28)))
	Z = aS
	goto Q
R:
	aV = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ac = aV
	goto S
T:
	aY = *(*int32)(unsafe.Add(a, uint32(d+28)))
	af = aY
	goto U
O:
	aq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aq != 0 {
		R = aq
		goto c
	}
	goto b
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(e+28)))
	aj = a5
	goto J
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(e+28)))
	am = a8
	goto L
M:
	bb = *(*int32)(unsafe.Add(a, uint32(e+28)))
	ap = bb
	goto N
H:
	aA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aA == 0 {
		goto b
	}
	R = aA
	goto c
B:
	bh = *(*int32)(unsafe.Add(a, uint32(f+28)))
	at = bh
	goto C
D:
	bk = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aw = bk
	goto E
F:
	bn = *(*int32)(unsafe.Add(a, uint32(f+28)))
	az = bn
	goto G
}
func Fn3892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bs, b, D, bt, o, bu, s, t, bv, bw, af, i, ag, E, ah, ai int32
	var aj, u, bx, by, F, ak, al, am, an, ao, ap, G, aq, bz, ar, bA int32
	var j, bB, bC, bD, bE, bF, p, bG, bH, bI, as, at, H, bJ, I, au int32
	var bK, av, k, aw, J, K, bL, bM, ax, bN, ay, az, v, L, aA, aB int32
	var aC, bO, bP, bQ, bR, aD, bS, bT, aE, bU, bV, bW, bX, bY, w, aF int32
	var d, N, bZ, aG, aH, b0, O, b1, b2, b3, b4, b5, b6, b7, b8, aI int32
	var aJ, aK, b9, P, ca, aL, cb, cc, cd, aM, aN, ce, aO, l, aP, Q int32
	var R, cf, cg, aQ, ch, aR, aS, x, S, ci, cj, ck, y, aT, e, T int32
	var cl, aU, aV, cm, U, cn, co, cp, cq, cr, cs, ct, cu, aW, aX, aY int32
	var aZ, cv, cw, cx, cy, z, a0, f, V, cz, a1, a2, cA, W, cB, cC int32
	var cD, cE, cF, cG, cH, cI, a3, a4, a5, cJ, X, cK, cL, cM, cN, q int32
	var Y, a6, cO, n, a7, Z, cP, cQ, a8, cR, a9, ba, A, aa, cS, cT int32
	var cU, B, bb, g, ab, cV, bc, bd, cW, ac, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, be, bf, bg, bh, r, c5, c6, c7, C, bi, h, ad, c8, bj int32
	var bk, c9, ae, da, db, dc, dd, de, df, dg, dh, bl, bm, bn, di, dj int32
	var dk, dl, dm, bo, bp, bq, br, c int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int64
	var dD, dE, dF int64
	bs = m.G0
	b = bs - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 20252448
	D = 1
	bt = m.G0
	o = bt - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b + 80
	bu = 0
	s = *(*int32)(unsafe.Add(a, _consts[18]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[79])))
	if t == bu {
		goto z
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[79]))) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[80]))) = bw + -1
	Fn2197(m, t)
	a = m.M
	i = t
A:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	ag = D
	E = i + 16
	ah = 0
B:
	ai = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ai + 4
	aj = 1
	u = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah&aj != 0 {
		F = aj
		goto C
	}
	bx = *(*int32)(unsafe.Add(a, uint32(u+4)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx+85))))
	F = int32(uint32(by&64) >> 6)
C:
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ak + 1
D:
	*(*int32)(unsafe.Add(a, uint32(E))) = u
	al = ag + -1
	if al != 0 {
		ag = al
		E = E + 4
		ah = F
		goto B
	}
	if F == 0 {
		j = i
		goto g
	}
	am = *(*int32)(unsafe.Add(a, _consts[18]))
	an = *(*int32)(unsafe.Add(a, uint32(am+3836)))
	ao = an + 4
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	G = i + -8
	*(*int32)(unsafe.Add(a, uint32(ap))) = G
	aq = i + -4
	bz = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap | bz&3
	ar = am + 3824
	bA = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bA + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = an
	*(*int32)(unsafe.Add(a, uint32(ao))) = G
	j = i
g:
	m.G0 = o + 16
	bB = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	bC = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bD = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bE = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bB
	if j != 0 {
		goto E
	}
	c = -1
a:
	m.G0 = b + 144
	return c
F:
	j = 0
	goto g
z:
	af = Fn4222(m, 20216096, D)
	a = m.M
	if af != 0 {
		i = af
		goto A
	}
	goto F
E:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	p = Fn3916(m, bF, j, 1)
	a = m.M
	if p != 0 {
		goto G
	}
	H = -1
H:
	if H < 0 {
		aA = D
		goto I
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	I = *(*int32)(unsafe.Add(a, uint32(bJ+28)))
	dn = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = do
	au = b + 64
	bK = m.G0
	av = 16
	k = bK - av
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 429496729644
	aw = I + 8
	dp = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(k))) = dp
	J = -1
	K = I + av
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	bM = Fn3828(m, k, bL+1)
	a = m.M
	if bM == J {
		L = J
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	bN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(I+12))) = bN
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = az
	if az == 0 {
		L = J
		goto h
	}
	v = ax + ay*44
	*(*int32)(unsafe.Add(a, uint32(v))) = 81
	*(*int32)(unsafe.Add(a, uint32(v+4))) = H
	dq = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(v+8))) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(v+16))) = dr
	L = 0
h:
	m.G0 = k + 16
	aA = base.B2i32(L == -1)
I:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto i
	}
	Fn2144(m, j)
	a = m.M
i:
	if aA != 0 {
		c = -1
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bR
	ds = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dt
	aD = -1
	bS = Fn3860(m, l0, b+48, l3, l2)
	a = m.M
	if bS == aD {
		c = aD
		goto a
	}
	if l4 == 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bT != 25 {
		goto j
	}
	aE = -1
	bU = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bV = Fn3830(m, l0, bU)
	a = m.M
	if aE < bV {
		goto J
	}
	bW = Fn4125(m)
	a = m.M
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if bX != 1 {
		d = 0
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	w = *(*int32)(unsafe.Add(a, uint32(bY+28)))
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		d = w
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aF + 1
	d = w
k:
	N = l0 + 48
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn3919(m, bZ)
	a = m.M
	aG = l0 + 52
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	O = b0 + -1
	if O < 0 {
		goto K
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+O<<2)))
	b3 = Fn880(m, b2, 16795467)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N))) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	b5 = Fn513(m, b4, O)
	a = m.M
	if -1 < b5 {
		goto L
	}
	Fn4119(m, 16891908, 0)
	a = m.M
L:
	if d == 0 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+28)))
	b8 = Fn4546(m, b7, d)
	a = m.M
	if -1 < b8 {
		goto l
	}
	Fn4119(m, 16935205, 0)
	a = m.M
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
b:
	Fn4105(m, bW)
	a = m.M
	c = aE
	goto a
G:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+728)))
	bI = Fn3914(m, bH, p)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto m
	}
	Fn2144(m, p)
	a = m.M
m:
	H = bI
	goto H
n:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	X = *(*int32)(unsafe.Add(a, uint32(cJ+28)))
	cK = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	cL = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	cM = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	cN = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cK
	dz = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dA
	q = -1
	Y = 16
	a6 = b + Y
	cO = m.G0
	n = cO - Y
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 429496729644
	a7 = X + 8
	dB = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(n))) = dB
	Z = X + Y
	cP = *(*int32)(unsafe.Add(a, uint32(Z)))
	cQ = Fn3828(m, n, cP+1)
	a = m.M
	if cQ == q {
		aa = q
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	cR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(X+12))) = cR
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	ba = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ba
	if ba == 0 {
		aa = q
		goto o
	}
	A = a8 + a9*44
	*(*int32)(unsafe.Add(a, uint32(A))) = 33
	*(*int32)(unsafe.Add(a, uint32(A+4))) = 0
	dC = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(A+8))) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	*(*int64)(unsafe.Add(a, uint32(A+16))) = dD
	aa = 0
o:
	m.G0 = n + 16
	if -1 < aa {
		goto M
	}
	cS = Fn4125(m)
	a = m.M
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if cT != 1 {
		g = 0
		goto p
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	B = *(*int32)(unsafe.Add(a, uint32(cU+28)))
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		g = B
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bb + 1
	g = B
p:
	ab = l0 + 48
	cV = *(*int32)(unsafe.Add(a, uint32(ab)))
	Fn3919(m, cV)
	a = m.M
	bc = l0 + 52
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	cW = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	ac = cW + -1
	if ac < 0 {
		goto N
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+ac<<2)))
	cZ = Fn880(m, cY, 16795467)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab))) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	c1 = Fn513(m, c0, ac)
	a = m.M
	if -1 < c1 {
		goto O
	}
	Fn4119(m, 16891908, 0)
	a = m.M
O:
	if g == 0 {
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+28)))
	c4 = Fn4546(m, c3, g)
	a = m.M
	if -1 < c4 {
		goto q
	}
	Fn4119(m, 16935205, 0)
	a = m.M
q:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
c:
	Fn4105(m, cS)
	a = m.M
	c = q
	goto a
j:
	aZ = -1
	cv = Fn3830(m, l0, l1)
	a = m.M
	if aZ < cv {
		goto n
	}
	cw = Fn4125(m)
	a = m.M
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if cx != 1 {
		f = 0
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	z = *(*int32)(unsafe.Add(a, uint32(cy+28)))
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		f = z
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a0 + 1
	f = z
r:
	V = l0 + 48
	cz = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn3919(m, cz)
	a = m.M
	a1 = l0 + 52
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	cA = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	W = cA + -1
	if W < 0 {
		goto P
	}
	cB = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+W<<2)))
	cD = Fn880(m, cC, 16795467)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(a1)))
	cF = Fn513(m, cE, W)
	a = m.M
	if -1 < cF {
		goto Q
	}
	Fn4119(m, 16891908, 0)
	a = m.M
Q:
	if f == 0 {
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG+28)))
	cI = Fn4546(m, cH, f)
	a = m.M
	if -1 < cI {
		goto s
	}
	Fn4119(m, 16935205, 0)
	a = m.M
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
d:
	Fn4105(m, cw)
	a = m.M
	c = aZ
	goto a
J:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	P = *(*int32)(unsafe.Add(a, uint32(b9+28)))
	ca = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aL = 32
	cb = *(*int32)(unsafe.Add(a, uint32(l1+aL)))
	cc = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	cd = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ca
	du = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dv
	aM = 1
	aN = b + aL
	ce = m.G0
	aO = 16
	l = ce - aO
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 429496729644
	aP = P + 8
	dw = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(l))) = dw
	Q = -1
	R = P + aO
	cf = *(*int32)(unsafe.Add(a, uint32(R)))
	cg = Fn3828(m, l, cf+aM)
	a = m.M
	if cg == Q {
		S = Q
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	ch = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(P+12))) = ch
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = aS
	if aS == 0 {
		S = Q
		goto t
	}
	x = aQ + aR*44
	*(*int32)(unsafe.Add(a, uint32(x))) = 118
	*(*int32)(unsafe.Add(a, uint32(x+4))) = aM
	dx = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(x+8))) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(x+16))) = dy
	S = 0
t:
	m.G0 = l + 16
	if -1 < S {
		goto n
	}
	ci = Fn4125(m)
	a = m.M
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if cj != 1 {
		e = 0
		goto u
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	y = *(*int32)(unsafe.Add(a, uint32(ck+28)))
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		e = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aT + 1
	e = y
u:
	T = l0 + 48
	cl = *(*int32)(unsafe.Add(a, uint32(T)))
	Fn3919(m, cl)
	a = m.M
	aU = l0 + 52
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	cm = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	U = cm + -1
	if U < 0 {
		goto R
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+U<<2)))
	cp = Fn880(m, co, 16795467)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T))) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(aU)))
	cr = Fn513(m, cq, U)
	a = m.M
	if -1 < cr {
		goto S
	}
	Fn4119(m, 16891908, 0)
	a = m.M
S:
	if e == 0 {
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+28)))
	cu = Fn4546(m, ct, e)
	a = m.M
	if -1 < cu {
		goto v
	}
	Fn4119(m, 16935205, 0)
	a = m.M
v:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
e:
	Fn4105(m, ci)
	a = m.M
	c = -1
	goto a
K:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = aI
	if d == aI {
		goto b
	}
	goto l
R:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = aW
	if e == aW {
		goto e
	}
	goto v
P:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = a3
	if f == a3 {
		goto d
	}
	goto s
M:
	bh = 1
	r = Fn3954(m, l0, bh)
	a = m.M
	c5 = Fn4125(m)
	a = m.M
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if c6 != bh {
		h = 0
		goto w
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	C = *(*int32)(unsafe.Add(a, uint32(c7+28)))
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		h = C
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bi + 1
	h = C
w:
	ad = l0 + 48
	c8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	Fn3919(m, c8)
	a = m.M
	bj = l0 + 52
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	ae = c9 + -1
	if ae < 0 {
		goto T
	}
	da = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	db = *(*int32)(unsafe.Add(a, uint32(da+ae<<2)))
	dc = Fn880(m, db, 16795467)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(bj)))
	de = Fn513(m, dd, ae)
	a = m.M
	if -1 < de {
		goto U
	}
	Fn4119(m, 16891908, 0)
	a = m.M
U:
	if h == 0 {
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dg = *(*int32)(unsafe.Add(a, uint32(df+28)))
	dh = Fn4546(m, dg, h)
	a = m.M
	if -1 < dh {
		goto x
	}
	Fn4119(m, 16935205, 0)
	a = m.M
x:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto f
	}
	Fn2144(m, h)
	a = m.M
f:
	Fn4105(m, c5)
	a = m.M
	if r == 0 {
		c = q
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dl
	dE = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = dF
	dm = Fn3870(m, l0, b, r, 1)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto y
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto y
	}
	Fn2144(m, r)
	a = m.M
y:
	bq = -1
	if dm == bq {
		goto V
	}
	br = 0
W:
	c = br
	goto a
N:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = be
	if g == be {
		goto c
	}
	goto q
T:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = bl
	if h == bl {
		goto f
	}
	goto x
V:
	br = bq
	goto W
}
func Fn4736(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var dE, b, c, dF, dG, bI, u, bJ, bK, bL, bM, ao, dH, dI, d, ap int32
	var aq, dJ, bN, dK, bO, dL, bP, bQ, dM, dN, x, J, ar, dO, bR, dP int32
	var K, as, bS, bT, dQ, L, at, bU, bV, dR, au, av, aw, l, bW, bX int32
	var dS, dT, dU, y, bY, bZ, b0, ax, dV, dW, e, ay, az, dX, b1, dY int32
	var b2, dZ, b3, b4, d0, d1, z, N, aA, d2, b5, d3, O, aB, b6, b7 int32
	var d4, P, aC, b8, b9, d5, aD, aE, aF, n, ca, cb, Q, aG, cc, aH int32
	var aI, cd, ce, cf, aJ, cg, d6, ch, aK, aL, ci, f, cj, ck, cl, aM int32
	var d7, d8, g, aN, aO, d9, cm, ea, cn, eb, co, cp, ec, ed, A, R int32
	var aP, ee, cq, ef, S, aQ, cr, cs, eg, T, aR, ct, cu, eh, aS, aT int32
	var aU, o, cv, cw, cx, aV, ei, ej, ek, U, cy, el, em, en, eo, ep int32
	var V, aW, aX, eq, er, es, W, cz, et, X, aY, aZ, a0, cA, cB, eu int32
	var a1, B, ev, ew, a2, p, ex, v, ey, ez, eA, eB, eC, eD, eE, eF int32
	var eG, a3, w, eH, eI, eJ, eK, eL, eM, a4, cC, eN, Y, eO, eP, eQ int32
	var C, eR, eS, eT, eU, eV, eW, eX, cD, cE, cF, cG, cH, a5, eY, eZ int32
	var h, a6, a7, e0, cI, e1, cJ, e2, cK, cL, e3, e4, D, Z, a8, e5 int32
	var cM, e6, aa, a9, cN, cO, e7, ab, ba, cP, cQ, e8, bb, bc, bd, q int32
	var cR, cS, cT, cU, be, e9, fa, i, bf, bg, fb, cV, fc, cW, fd, cX int32
	var cY, fe, ff, E, ac, bh, fg, cZ, fh, ad, bi, c0, c1, fi, ae, bj int32
	var c2, c3, fj, bk, bl, bm, r, c4, c5, c6, bn, fk, fl, fm, af, c7 int32
	var fn, fo, fp, fq, fr, ag, c8, c9, da, bo, fs, ft, j, bp, bq, fu int32
	var db, fv, dc, fw, dd, de, fx, fy, F, ah, br, fz, df, fA, ai, bs int32
	var dg, dh, fB, aj, bt, di, dj, fC, bu, bv, bw, s, dk, fD, fE, fF int32
	var fG, fH, fI, fJ, dl, dm, dn, do, dp, bx, fK, fL, k, by, bz, fM int32
	var dq, fN, dr, fO, ds, dt, fP, fQ, G, ak, bA, fR, du, fS, al, bB int32
	var dv, dw, fT, am, bC, dx, dy, fU, bD, bE, bF, t, dz, H, fV, fW int32
	var fX, dA, fY, I, an, bG, dB, dC, dD, fZ, bH, f0, f1, f2, f3, f4 int32
	var f5, f6 int32
	_, _, _, _ = eB, eF, eK, f0
	dE = m.G0
	b = dE - 32
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+3848)))
	if c == 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+87))))
	if dG&32 == 0 {
		goto a
	}
	bI = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1+3840)))
	if u == bI {
		f = bI
		goto i
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bJ
	bK = b + 28
	bL = b + 24
	bM = b + 20
	ao = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if ao == 20193232 {
		goto n
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ao+84)))
	if dH&536870912 != 0 {
		goto n
	}
	dI = Fn2627(m, ao, 20193232)
	a = m.M
	if dI != 0 {
		goto n
	}
	bW = 0
R:
	if bW == 0 {
		f = bJ
		goto i
	}
S:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(bX+4)))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS+87))))
	if dT&16 == 0 {
		goto T
	}
	dU = Fn3169(m, bX, 16844485)
	a = m.M
	if dU == 0 {
		goto U
	}
T:
	y = *(*int32)(unsafe.Add(a, uint32(l1+3840)))
	bY = b + 28
	bZ = b + 24
	b0 = b + 20
	ax = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if ax == 20193232 {
		goto o
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ax+84)))
	if dV&536870912 != 0 {
		goto o
	}
	dW = Fn2627(m, ax, 20193232)
	a = m.M
	if dW != 0 {
		goto o
	}
	ca = 0
V:
	if ca != 0 {
		goto S
	}
	f = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	cj = b + 28
	ck = b + 24
	cl = b + 20
	aM = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aM == 20193232 {
		goto p
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aM+84)))
	if d7&536870912 != 0 {
		goto p
	}
	d8 = Fn2627(m, aM, 20193232)
	a = m.M
	if d8 != 0 {
		goto p
	}
	cv = 0
W:
	if cv == 0 {
		goto a
	}
	if f == 0 {
		goto X
	}
	cw = 0
	cx = cw
	aV = cw
y:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ej = *(*int32)(unsafe.Add(a, uint32(ei+4)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej+87))))
	if ek&16 == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if cy == 20198044 {
		goto z
	}
	el = Fn2627(m, cy, 20198044)
	a = m.M
	if el != 0 {
		goto z
	}
	V = 0
q:
	if V == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
r:
	aW = b + 16
	aX = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aX == 20213584 {
		goto k
	}
	if aX == 20214160 {
		goto k
	}
	eq = Fn2627(m, aX, 20213584)
	a = m.M
	if eq != 0 {
		goto k
	}
	er = *(*int32)(unsafe.Add(a, uint32(f+4)))
	es = Fn2627(m, er, 20214160)
	a = m.M
	if es != 0 {
		goto k
	}
	Fn4147(m, 16960608, 3131)
	a = m.M
	a1 = -1
A:
	if a1 == 0 {
		goto Y
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(B+4)))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ev+87))))
	if ew&16 == 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = *(*int32)(unsafe.Add(a, uint32(B+8)))
	ex = m.G0
	v = ex - 32
	m.G0 = v
	ey = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey+87))))
	if ez&16 != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	eA = *(*int32)(unsafe.Add(a, _consts[0]))
	eB = Fn4103(m, eA, 16974082, v)
	a = m.M
	a3 = -1
B:
	m.G0 = v + 32
	if a3 != 1 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eH = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if eH == p {
		goto j
	}
	eI = *(*int32)(unsafe.Add(a, uint32(w+4)))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(eI+87))))
	if eJ&16 != 0 {
		goto aa
	}
	eK = Fn4136(m)
	a = m.M
	C = -1
l:
	if C == 46 {
		goto j
	}
	goto r
a:
	m.G0 = b + 32
	return
n:
	d = *(*int32)(unsafe.Add(a, uint32(bK)))
	ap = *(*int32)(unsafe.Add(a, uint32(u+28)))
	if ap == 0 {
		goto ab
	}
	aq = 0
	if d < aq {
		l = aq
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if dJ <= d {
		l = aq
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(u+24)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bN+5))))
	bO = ap + 4
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bP = 2
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bO+dL<<(uint(bP)%32)+d))))
	dM = *(*int32)(unsafe.Add(a, uint32(int32(int64(bN)+int64(int32(1)<<(uint(dK)%32)))+bQ<<3+20)))
	dN = *(*int32)(unsafe.Add(a, uint32(bO+bQ<<(uint(bP)%32))))
	au = d
	av = dN
	aw = dM
C:
	*(*int32)(unsafe.Add(a, uint32(bK))) = au + 1
	if bL == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = aw
ac:
	if bM == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = av
ad:
	l = 1
b:
	bW = l
	goto R
ab:
	x = 0
	if d < x {
		l = x
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(u+24)))
	ar = *(*int32)(unsafe.Add(a, uint32(J+16)))
	if ar <= d {
		l = x
		goto b
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(J+5))))
	bR = int32(int64(J)+int64(int32(1)<<(uint(dO)%32))) + 20
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(J+6))))
	if dP == 0 {
		goto ae
	}
	K = bR + d<<3
	as = d
af:
	bS = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if bS != 0 {
		goto ag
	}
	bT = as + 1
	if ar != bT {
		K = K + 8
		as = bT
		goto af
	}
	l = x
	goto b
ae:
	L = bR + d*12
	at = d
ah:
	bU = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if bU != 0 {
		goto ai
	}
	bV = at + 1
	if ar != bV {
		L = L + 12
		at = bV
		goto ah
	}
	l = x
	goto b
ag:
	dQ = *(*int32)(unsafe.Add(a, uint32(K)))
	au = as
	av = bS
	aw = dQ
	goto C
ai:
	dR = *(*int32)(unsafe.Add(a, uint32(L+4)))
	au = at
	av = bU
	aw = dR
	goto C
U:
	cb = 0
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Q == cb {
		f = cb
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if aG != 20214160 {
		goto aj
	}
	f = Q
	goto i
o:
	e = *(*int32)(unsafe.Add(a, uint32(bY)))
	ay = *(*int32)(unsafe.Add(a, uint32(y+28)))
	if ay == 0 {
		goto ak
	}
	az = 0
	if e < az {
		n = az
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if dX <= e {
		n = az
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(y+24)))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(b1+5))))
	b2 = ay + 4
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	b3 = 2
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b2+dZ<<(uint(b3)%32)+e))))
	d0 = *(*int32)(unsafe.Add(a, uint32(int32(int64(b1)+int64(int32(1)<<(uint(dY)%32)))+b4<<3+20)))
	d1 = *(*int32)(unsafe.Add(a, uint32(b2+b4<<(uint(b3)%32))))
	aD = e
	aE = d1
	aF = d0
D:
	*(*int32)(unsafe.Add(a, uint32(bY))) = aD + 1
	if bZ == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aF
al:
	if b0 == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = aE
am:
	n = 1
c:
	ca = n
	goto V
ak:
	z = 0
	if e < z {
		n = z
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(y+24)))
	aA = *(*int32)(unsafe.Add(a, uint32(N+16)))
	if aA <= e {
		n = z
		goto c
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(N+5))))
	b5 = int32(int64(N)+int64(int32(1)<<(uint(d2)%32))) + 20
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(N+6))))
	if d3 == 0 {
		goto an
	}
	O = b5 + e<<3
	aB = e
ao:
	b6 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if b6 != 0 {
		goto ap
	}
	b7 = aB + 1
	if aA != b7 {
		O = O + 8
		aB = b7
		goto ao
	}
	n = z
	goto c
an:
	P = b5 + e*12
	aC = e
aq:
	b8 = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if b8 != 0 {
		goto ar
	}
	b9 = aC + 1
	if aA != b9 {
		P = P + 12
		aC = b9
		goto aq
	}
	n = z
	goto c
ap:
	d4 = *(*int32)(unsafe.Add(a, uint32(O)))
	aD = aB
	aE = b6
	aF = d4
	goto D
ar:
	d5 = *(*int32)(unsafe.Add(a, uint32(P+4)))
	aD = aC
	aE = b8
	aF = d5
	goto D
aj:
	cc = 20214160
	aH = *(*int32)(unsafe.Add(a, uint32(aG+172)))
	if aH != 0 {
		goto as
	}
	aI = aG
at:
	if aI != cc {
		goto au
	}
	aL = 1
E:
	if aL != 0 {
		goto av
	}
	ci = 0
aw:
	f = ci
	goto i
s:
	aL = aK
	goto E
as:
	ce = 0
	cf = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	if cf < 1 {
		aK = ce
		goto s
	}
	aJ = aH + 16
	cg = cf
ax:
	d6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if d6 == cc {
		goto ay
	}
	ch = cg + -1
	if ch == 0 {
		aK = ce
		goto s
	}
	aJ = aJ + 4
	cg = ch
	goto ax
az:
	aK = 0
	goto s
au:
	cd = *(*int32)(unsafe.Add(a, uint32(aI+128)))
	if cd != 0 {
		aI = cd
		goto at
	}
	goto az
ay:
	aL = 1
	goto E
av:
	ci = Q
	goto aw
p:
	g = *(*int32)(unsafe.Add(a, uint32(cj)))
	aN = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if aN == 0 {
		goto aA
	}
	aO = 0
	if g < aO {
		o = aO
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if d9 <= g {
		o = aO
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(cm+5))))
	cn = aN + 4
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	co = 2
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(cn+eb<<(uint(co)%32)+g))))
	ec = *(*int32)(unsafe.Add(a, uint32(int32(int64(cm)+int64(int32(1)<<(uint(ea)%32)))+cp<<3+20)))
	ed = *(*int32)(unsafe.Add(a, uint32(cn+cp<<(uint(co)%32))))
	aS = g
	aT = ed
	aU = ec
F:
	*(*int32)(unsafe.Add(a, uint32(cj))) = aS + 1
	if ck == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = aU
aB:
	if cl == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = aT
aC:
	o = 1
d:
	cv = o
	goto W
aA:
	A = 0
	if g < A {
		o = A
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aP = *(*int32)(unsafe.Add(a, uint32(R+16)))
	if aP <= g {
		o = A
		goto d
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(R+5))))
	cq = int32(int64(R)+int64(int32(1)<<(uint(ee)%32))) + 20
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(R+6))))
	if ef == 0 {
		goto aD
	}
	S = cq + g<<3
	aQ = g
aE:
	cr = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if cr != 0 {
		goto aF
	}
	cs = aQ + 1
	if aP != cs {
		S = S + 8
		aQ = cs
		goto aE
	}
	o = A
	goto d
aD:
	T = cq + g*12
	aR = g
aG:
	ct = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if ct != 0 {
		goto aH
	}
	cu = aR + 1
	if aP != cu {
		T = T + 12
		aR = cu
		goto aG
	}
	o = A
	goto d
aF:
	eg = *(*int32)(unsafe.Add(a, uint32(S)))
	aS = aQ
	aT = cr
	aU = eg
	goto F
aH:
	eh = *(*int32)(unsafe.Add(a, uint32(T+4)))
	aS = aR
	aT = ct
	aU = eh
	goto F
m:
	if H == 0 {
		goto a
	}
aI:
	fV = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = fV
	fW = Fn12336(m, l0, 17052954, 9)
	a = m.M
	if -1 < fW {
		goto aJ
	}
	fX = *(*int32)(unsafe.Add(a, _consts[81]))
	if fX == 27 {
		goto aI
	}
aJ:
	dA = 0
	fY = m.G0
	I = fY - 16
	m.G0 = I
	*(*uint8)(unsafe.Add(a, uint32(I)+15)) = uint8(dA)
	an = H
	bG = dA
aK:
	dB = 9
	dC = 10
	dD = base.I32_div_u_s(an, dC)
	fZ = an - dD*dC | 48
	*(*uint8)(unsafe.Add(a, uint32(I+5+bG+dB))) = uint8(fZ)
	bH = bG + -1
	if uint32(dB) < uint32(an) {
		an = dD
		bG = bH
		goto aK
	}
	f0 = Fn5242(m, l0, I+5+bH+10, 0-bH)
	a = m.M
	m.G0 = I + 16
aL:
	f1 = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = f1
	f2 = Fn12336(m, l0, 17041889, 1)
	a = m.M
	if -1 < f2 {
		goto G
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[81]))
	if f3 == 27 {
		goto aL
	}
G:
	f4 = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = f4
	f5 = Fn12336(m, l0, 17063705, 1)
	a = m.M
	if -1 < f5 {
		goto aM
	}
	f6 = *(*int32)(unsafe.Add(a, _consts[81]))
	if f6 == 27 {
		goto G
	}
aM:
	goto a
X:
	c5 = 0
	c6 = c5
	bn = c5
H:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fl = *(*int32)(unsafe.Add(a, uint32(fk+4)))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl+87))))
	if fm&16 == 0 {
		goto aN
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if c7 == 20198044 {
		goto I
	}
	fn = Fn2627(m, c7, 20198044)
	a = m.M
	if fn != 0 {
		goto I
	}
	ag = 0
t:
	if ag != 0 {
		goto aO
	}
aN:
	c8 = b + 28
	c9 = b + 24
	da = b + 20
	bo = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bo == 20193232 {
		goto u
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bo+84)))
	if fs&536870912 != 0 {
		goto u
	}
	ft = Fn2627(m, bo, 20193232)
	a = m.M
	if ft != 0 {
		goto u
	}
	dk = 0
aP:
	if dk != 0 {
		goto H
	}
	H = bn
	goto m
j:
	cS = b + 28
	cT = b + 24
	cU = b + 20
	be = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if be == 20193232 {
		goto v
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(be+84)))
	if e9&536870912 != 0 {
		goto v
	}
	fa = Fn2627(m, be, 20193232)
	a = m.M
	if fa != 0 {
		goto v
	}
	c4 = 0
aQ:
	if c4 != 0 {
		goto y
	}
	H = aV
	goto m
z:
	em = *(*int32)(unsafe.Add(a, uint32(U+48)))
	if em != 0 {
		V = 1
		goto q
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(U+24))))
	if en != 1 {
		V = 0
		goto q
	}
	eo = *(*int32)(unsafe.Add(a, uint32(U+44)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo+32)))
	V = base.B2i32(ep != 0)
	goto q
Y:
	if cx&1 != 0 {
		goto J
	}
aR:
	eR = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = eR
	eS = Fn12336(m, l0, 17052822, 20)
	a = m.M
	if -1 < eS {
		goto K
	}
	eT = *(*int32)(unsafe.Add(a, _consts[81]))
	if eT == 27 {
		goto aR
	}
K:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn5144(m, l0, eX)
	a = m.M
	cD = 1
	cE = aV + cD
	cF = b + 28
	cG = b + 24
	cH = b + 20
	a5 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if a5 == 20193232 {
		goto w
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a5+84)))
	if eY&536870912 != 0 {
		goto w
	}
	eZ = Fn2627(m, a5, 20193232)
	a = m.M
	if eZ != 0 {
		goto w
	}
	cR = 0
aS:
	if cR != 0 {
		cx = cD
		aV = cE
		goto y
	}
	H = cE
	goto m
k:
	W = *(*int32)(unsafe.Add(a, uint32(aW)))
	cz = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if cz < W {
		cA = W
		goto aT
	}
	et = *(*int32)(unsafe.Add(a, uint32(f+20)))
	X = et + W<<3
	aY = W
aU:
	aZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if aZ == 0 {
		goto aV
	}
	if aZ != 20214372 {
		goto aW
	}
aV:
	a0 = aY + 1
	if a0 <= cz {
		X = X + 8
		aY = a0
		goto aU
	}
	cA = a0
aT:
	*(*int32)(unsafe.Add(a, uint32(aW))) = cA + 1
	a1 = 0
	goto A
aW:
	cB = 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + cB
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aZ
	eu = *(*int32)(unsafe.Add(a, uint32(X+4)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = eu
	a1 = cB
	goto A
Z:
	eC = *(*int32)(unsafe.Add(a, uint32(B+4)))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(eC+87))))
	if eD&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(v)+16)) = B
		eE = *(*int32)(unsafe.Add(a, _consts[0]))
		eF = Fn4103(m, eE, 16974082, v+16)
		a = m.M
		a3 = -1
		goto B
	}
	eG = Fn3161(m, a2, B, 0, p, -1)
	a = m.M
	a3 = eG
	goto B
aa:
	if p < 0 {
		goto aX
	}
	eL = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if p < eL {
		goto aY
	}
aX:
	eM = *(*int32)(unsafe.Add(a, _consts[82]))
	Fn4116(m, eM, 16929449)
	a = m.M
	C = -1
	goto l
aY:
	a4 = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if a4&32 == 0 {
		goto aZ
	}
	if a4&64 != 0 {
		goto a0
	}
	cC = 28
a1:
	Y = w + cC
a2:
	switch int32(uint32(a4)>>2)&7 + -1 {
	case 0:
		goto a3
	case 1:
		goto a4
	default:
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(Y+p<<2)))
	C = eQ
	goto l
aZ:
	eN = *(*int32)(unsafe.Add(a, uint32(w+28)))
	Y = eN
	goto a2
a0:
	cC = 20
	goto a1
a4:
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(Y+p<<1))))
	C = eP
	goto l
a3:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(Y+p))))
	C = eO
	goto l
J:
	eU = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = eU
	eV = Fn12336(m, l0, 17053331, 2)
	a = m.M
	if -1 < eV {
		goto a5
	}
	eW = *(*int32)(unsafe.Add(a, _consts[81]))
	if eW == 27 {
		goto J
	}
a5:
	goto K
w:
	h = *(*int32)(unsafe.Add(a, uint32(cF)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if a6 == 0 {
		goto a6
	}
	a7 = 0
	if h < a7 {
		q = a7
		goto e
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if e0 <= h {
		q = a7
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c+24)))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(cI+5))))
	cJ = a6 + 4
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	cK = 2
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+e2<<(uint(cK)%32)+h))))
	e3 = *(*int32)(unsafe.Add(a, uint32(int32(int64(cI)+int64(int32(1)<<(uint(e1)%32)))+cL<<3+20)))
	e4 = *(*int32)(unsafe.Add(a, uint32(cJ+cL<<(uint(cK)%32))))
	bb = h
	bc = e4
	bd = e3
L:
	*(*int32)(unsafe.Add(a, uint32(cF))) = bb + 1
	if cG == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = bd
a7:
	if cH == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = bc
a8:
	q = 1
e:
	cR = q
	goto aS
a6:
	D = 0
	if h < D {
		q = D
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+24)))
	a8 = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	if a8 <= h {
		q = D
		goto e
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+5))))
	cM = int32(int64(Z)+int64(int32(1)<<(uint(e5)%32))) + 20
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+6))))
	if e6 == 0 {
		goto a9
	}
	aa = cM + h<<3
	a9 = h
ba:
	cN = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if cN != 0 {
		goto bb
	}
	cO = a9 + 1
	if a8 != cO {
		aa = aa + 8
		a9 = cO
		goto ba
	}
	q = D
	goto e
a9:
	ab = cM + h*12
	ba = h
bc:
	cP = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if cP != 0 {
		goto bd
	}
	cQ = ba + 1
	if a8 != cQ {
		ab = ab + 12
		ba = cQ
		goto bc
	}
	q = D
	goto e
bb:
	e7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	bb = a9
	bc = cN
	bd = e7
	goto L
bd:
	e8 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	bb = ba
	bc = cP
	bd = e8
	goto L
v:
	i = *(*int32)(unsafe.Add(a, uint32(cS)))
	bf = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if bf == 0 {
		goto be
	}
	bg = 0
	if i < bg {
		r = bg
		goto f
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if fb <= i {
		r = bg
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c+24)))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(cV+5))))
	cW = bf + 4
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	cX = 2
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cW+fd<<(uint(cX)%32)+i))))
	fe = *(*int32)(unsafe.Add(a, uint32(int32(int64(cV)+int64(int32(1)<<(uint(fc)%32)))+cY<<3+20)))
	ff = *(*int32)(unsafe.Add(a, uint32(cW+cY<<(uint(cX)%32))))
	bk = i
	bl = ff
	bm = fe
M:
	*(*int32)(unsafe.Add(a, uint32(cS))) = bk + 1
	if cT == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = bm
bf:
	if cU == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = bl
bg:
	r = 1
f:
	c4 = r
	goto aQ
be:
	E = 0
	if i < E {
		r = E
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+24)))
	bh = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	if bh <= i {
		r = E
		goto f
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ac+5))))
	cZ = int32(int64(ac)+int64(int32(1)<<(uint(fg)%32))) + 20
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(ac+6))))
	if fh == 0 {
		goto bh
	}
	ad = cZ + i<<3
	bi = i
bi:
	c0 = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	if c0 != 0 {
		goto bj
	}
	c1 = bi + 1
	if bh != c1 {
		ad = ad + 8
		bi = c1
		goto bi
	}
	r = E
	goto f
bh:
	ae = cZ + i*12
	bj = i
bk:
	c2 = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if c2 != 0 {
		goto bl
	}
	c3 = bj + 1
	if bh != c3 {
		ae = ae + 12
		bj = c3
		goto bk
	}
	r = E
	goto f
bj:
	fi = *(*int32)(unsafe.Add(a, uint32(ad)))
	bk = bi
	bl = c0
	bm = fi
	goto M
bl:
	fj = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	bk = bj
	bl = c2
	bm = fj
	goto M
bm:
	H = dm
	goto m
aO:
	if c6&1 == 0 {
		goto N
	}
bn:
	fD = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = fD
	fE = Fn12336(m, l0, 17053331, 2)
	a = m.M
	if -1 < fE {
		goto O
	}
	fF = *(*int32)(unsafe.Add(a, _consts[81]))
	if fF == 27 {
		goto bn
	}
O:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn5144(m, l0, fJ)
	a = m.M
	dl = 1
	dm = bn + dl
	dn = b + 28
	do = b + 24
	dp = b + 20
	bx = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bx == 20193232 {
		goto x
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bx+84)))
	if fK&536870912 != 0 {
		goto x
	}
	fL = Fn2627(m, bx, 20193232)
	a = m.M
	if fL != 0 {
		goto x
	}
	dz = 0
bo:
	if dz != 0 {
		c6 = dl
		bn = dm
		goto H
	}
	goto bm
I:
	fo = *(*int32)(unsafe.Add(a, uint32(af+48)))
	if fo != 0 {
		ag = 1
		goto t
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(af+24))))
	if fp != 1 {
		ag = 0
		goto t
	}
	fq = *(*int32)(unsafe.Add(a, uint32(af+44)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq+32)))
	ag = base.B2i32(fr != 0)
	goto t
u:
	j = *(*int32)(unsafe.Add(a, uint32(c8)))
	bp = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if bp == 0 {
		goto bp
	}
	bq = 0
	if j < bq {
		s = bq
		goto g
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if fu <= j {
		s = bq
		goto g
	}
	db = *(*int32)(unsafe.Add(a, uint32(c+24)))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(db+5))))
	dc = bp + 4
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	dd = 2
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dc+fw<<(uint(dd)%32)+j))))
	fx = *(*int32)(unsafe.Add(a, uint32(int32(int64(db)+int64(int32(1)<<(uint(fv)%32)))+de<<3+20)))
	fy = *(*int32)(unsafe.Add(a, uint32(dc+de<<(uint(dd)%32))))
	bu = j
	bv = fy
	bw = fx
P:
	*(*int32)(unsafe.Add(a, uint32(c8))) = bu + 1
	if c9 == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = bw
bq:
	if da == 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = bv
br:
	s = 1
g:
	dk = s
	goto aP
bp:
	F = 0
	if j < F {
		s = F
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+24)))
	br = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	if br <= j {
		s = F
		goto g
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(ah+5))))
	df = int32(int64(ah)+int64(int32(1)<<(uint(fz)%32))) + 20
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(ah+6))))
	if fA == 0 {
		goto bs
	}
	ai = df + j<<3
	bs = j
bt:
	dg = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if dg != 0 {
		goto bu
	}
	dh = bs + 1
	if br != dh {
		ai = ai + 8
		bs = dh
		goto bt
	}
	s = F
	goto g
bs:
	aj = df + j*12
	bt = j
bv:
	di = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if di != 0 {
		goto bw
	}
	dj = bt + 1
	if br != dj {
		aj = aj + 12
		bt = dj
		goto bv
	}
	s = F
	goto g
bu:
	fB = *(*int32)(unsafe.Add(a, uint32(ai)))
	bu = bs
	bv = dg
	bw = fB
	goto P
bw:
	fC = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	bu = bt
	bv = di
	bw = fC
	goto P
N:
	fG = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = fG
	fH = Fn12336(m, l0, 17052822, 20)
	a = m.M
	if -1 < fH {
		goto bx
	}
	fI = *(*int32)(unsafe.Add(a, _consts[81]))
	if fI == 27 {
		goto N
	}
bx:
	goto O
x:
	k = *(*int32)(unsafe.Add(a, uint32(dn)))
	by = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if by == 0 {
		goto by
	}
	bz = 0
	if k < bz {
		t = bz
		goto h
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if fM <= k {
		t = bz
		goto h
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c+24)))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(dq+5))))
	dr = by + 4
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	ds = 2
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(dr+fO<<(uint(ds)%32)+k))))
	fP = *(*int32)(unsafe.Add(a, uint32(int32(int64(dq)+int64(int32(1)<<(uint(fN)%32)))+dt<<3+20)))
	fQ = *(*int32)(unsafe.Add(a, uint32(dr+dt<<(uint(ds)%32))))
	bD = k
	bE = fQ
	bF = fP
Q:
	*(*int32)(unsafe.Add(a, uint32(dn))) = bD + 1
	if do == 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = bF
bz:
	if dp == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = bE
bA:
	t = 1
h:
	dz = t
	goto bo
by:
	G = 0
	if k < G {
		t = G
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+24)))
	bA = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	if bA <= k {
		t = G
		goto h
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(ak+5))))
	du = int32(int64(ak)+int64(int32(1)<<(uint(fR)%32))) + 20
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(ak+6))))
	if fS == 0 {
		goto bB
	}
	al = du + k<<3
	bB = k
bC:
	dv = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if dv != 0 {
		goto bD
	}
	dw = bB + 1
	if bA != dw {
		al = al + 8
		bB = dw
		goto bC
	}
	t = G
	goto h
bB:
	am = du + k*12
	bC = k
bE:
	dx = *(*int32)(unsafe.Add(a, uint32(am+8)))
	if dx != 0 {
		goto bF
	}
	dy = bC + 1
	if bA != dy {
		am = am + 12
		bC = dy
		goto bE
	}
	t = G
	goto h
bD:
	fT = *(*int32)(unsafe.Add(a, uint32(al)))
	bD = bB
	bE = dv
	bF = fT
	goto Q
bF:
	fU = *(*int32)(unsafe.Add(a, uint32(am+4)))
	bD = bC
	bE = dx
	bF = fU
	goto Q
}
func Fn4744(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, b, e, ac, ad, i, ae, j, af, ag, ah, k, ai, l, n, o int32
	var p, aj, q, ak, al, am, an, ao, r, ap, s, t, u, v, aq, w int32
	var ar, h, f, as, at, au, x, y, av, z, aw, ax, A, ay, B, C int32
	var D, E, az, F, aA, aB, aC, g, G, H, aD, I, aE, aF, J, K int32
	var aG, aH, aI, aJ, L, aK, N, aL, aM, d, c, O, P, Q, aN, R int32
	var S, aO, T, aP, aQ, U, aR int32
	var V, aS, aT, aU, aV, W, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var X, a6, a7, a8, a9, Y, ba, bb, Z, bc, bd, be, bf, aa int64
	ab = m.G0
	b = ab - 32
	m.G0 = b
	e = -480
j:
	if e == -48 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	ad = Fn2718(m, l1, ac)
	a = m.M
	if ad < 0 {
		goto l
	}
k:
	i = e + 4
	if i != 0 {
		e = i
		goto j
	}
	ae = Fn2608(m, 20217688)
	a = m.M
	j = Fn1801(m, ae, 20280696)
	a = m.M
	if j != 0 {
		goto e
	}
	af = Fn4117(m)
	a = m.M
	if af == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16800231
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16843689
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
c:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	aT = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aT
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai
a:
	m.G0 = b + 32
	return
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16917470
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16843689
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[84]))) = j
	ag = Fn2900(m, l1)
	a = m.M
	if !(-1 < ag) {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16843639
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16843689
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		goto c
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	goto c
m:
	l = 0
	n = Fn2542(m, l1, 20516072, 20189480, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	o = 31
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(n) >> (uint(o) % 32))
	p = n >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p & 16917305
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p & 16843752
	aU = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = q
		aV = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aV
		ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak
		goto a
	}
	al = Fn2718(m, l1, 20226272)
	a = m.M
	if al < 0 {
		goto d
	}
	am = Fn2718(m, l1, 20227008)
	a = m.M
	if am < 0 {
		goto d
	}
	an = Fn2718(m, l1, 20227220)
	a = m.M
	if an < 0 {
		goto d
	}
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(b))) = W
n:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	aX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aX
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ap
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16843574
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16843792
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto n
o:
	s = 0
	t = Fn2542(m, l1, 20515860, 20183072, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	u = 31
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(t) >> (uint(u) % 32))
	v = t >> (uint(u) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v & 16917330
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v & 16843670
	aY = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = w
		aZ = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aZ
		ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ar
		goto a
	}
	h = -552
p:
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	as = Fn2718(m, l1, f)
	a = m.M
	if 0 <= as {
		goto q
	}
	y = -1
r:
	if !(-1 < y) {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16917416
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16842991
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	Fn1140(m, b, l1)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw
	goto a
t:
	y = 0
	goto r
q:
	at = *(*int32)(unsafe.Add(a, uint32(f+156)))
	if at != 377 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+148)))
	if au != 378 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f+200))) = 379
f:
	x = h + 8
	if x != 0 {
		h = x
		goto p
	}
	goto t
s:
	Fn1141(m, b, l1)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = A
		a3 = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a3
		ay = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ay
		goto a
	}
	B = 0
	C = Fn2542(m, l1, 20536832, 20234624, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	D = 31
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(C) >> (uint(D) % 32))
	E = C >> (uint(D) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E & 16917192
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E & 16843708
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = F
		a5 = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a5
		aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aA
		goto a
	}
	aB = Fn2608(m, 20233756)
	a = m.M
	aC = Fn1870(m, aB, 16988364, 20309500)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[85]))
	if aC == 0 {
		goto u
	}
	if 1073741823 < g {
		goto g
	}
	G = g + -1
	*(*int32)(unsafe.Add(a, _consts[85])) = G
	if G != 0 {
		goto g
	}
	Fn2144(m, 20309500)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16843374
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16795551
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
v:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a7
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aE
	goto a
u:
	if 1073741823 < g {
		goto h
	}
	H = g + -1
	*(*int32)(unsafe.Add(a, _consts[85])) = H
	if H != 0 {
		goto h
	}
	Fn2144(m, 20309500)
	a = m.M
h:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	goto v
w:
	aF = 0
	J = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[87])) = J
	K = J + 92
	a8 = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, _consts[88])) = a8
	aG = Fn2718(m, l1, 20234200)
	a = m.M
	if aG < aF {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[89]))) = 20234200
	a9 = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, _consts[90])) = a9
	aH = Fn2718(m, l1, 20234412)
	a = m.M
	if -1 < aH {
		goto y
	}
x:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91])))
	if aI == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91]))) = 0
	Fn2682(m, l1, 20234412)
	a = m.M
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[89])))
	if aJ == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[89]))) = 0
	Fn2682(m, l1, 20234200)
	a = m.M
A:
	L = 0
	Fn4848(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16843399
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16843813
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
B:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	bb = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bb
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aL
	goto a
y:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91]))) = 20234412
	goto B
C:
	aM = m.G0
	d = aM - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 16959930
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16887441
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16887225
	*(*int32)(unsafe.Add(a, uint32(d))) = 16912140
	c = Fn4647(m, 17024860, d)
	a = m.M
	if c == 0 {
		goto b
	}
	O = Fn2608(m, 20185956)
	a = m.M
	if O != 0 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16843495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16843725
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
E:
	m.G0 = d + 16
	bc = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	bd = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bd
	aP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aP
	goto a
D:
	aN = Fn1870(m, O, 16964969, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto i
	}
	Fn2144(m, c)
	a = m.M
i:
	if aN < 0 {
		goto b
	}
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	goto E
F:
	Fn6952(m, b, l1)
	a = m.M
	be = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aQ
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = U
		bf = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bf
		aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aR
		goto a
	}
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto a
}
func Fn4747(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ar, s, g, c, as, at, au, G, t, H, av, aw, n, ax, I, J int32
	var h, ay, az, aA, K, u, L, k, l, aB, aC, aD, i, aE, aF, N int32
	var aG, D, aH, aI, aJ, O, P, o, aK, aL, aM, Q, v, R, S, aN int32
	var aO, aP, j, aQ, aR, T, aS, E, aT, aU, aV, U, V, p, aW, aX int32
	var aY, W, w, X, q, aZ, a0, b, r, Y, x, Z, aa, ab, ac, ad int32
	var ae, y, af, ag, a1, a2, ah, ai, aj, a3, F, a4, a5, a6, z, ak int32
	var al, am, an, d, e, f, ao, ap, aq, A, B, C int32
	_, _, _, _, _, _ = aF, aI, aJ, aR, aU, aV
	ar = m.G0
	s = ar - 144
	m.G0 = s
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	c = *(*int32)(unsafe.Add(a, _consts[92]))
	as = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if -1 < as {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+56))
	t = at
f:
	if -1 < t {
		H = t
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 8
	H = -1
s:
	av = Fn12319(m, H, s)
	a = m.M
	if av != 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aw&61440 != 16384 {
		goto g
	}
	aq = 16909448
t:
	A = 1
	B = aq
	C = 16836332
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = s + 144
	return
g:
	n = Fn3052(m, 16876252)
	a = m.M
	if n != 0 {
		goto u
	}
	h = 0
v:
	if h != 0 {
		goto w
	}
	aq = 16836349
	goto t
r:
	au = Fn12614(m, c)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if au == 0 {
		t = G
		goto f
	}
	Fn12615(m, c)
	a = m.M
	t = G
	goto f
w:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if -1 < ay {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+56))
	u = az
h:
	if -1 < u {
		L = u
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 8
	L = -1
y:
	k = 16836332
	l = 16836349
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	i = Fn4753(m, aB, h, L, 0, 16998179, aC, aD)
	a = m.M
	if i != 0 {
		goto z
	}
	d = 1
	e = l
	f = k
a:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		A = d
		B = e
		C = f
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		A = d
		B = e
		C = f
		goto c
	}
	Fn2144(m, h)
	a = m.M
	A = d
	B = e
	C = f
	goto c
u:
	ax = Fn4396(m, n)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto i
	}
	Fn2144(m, n)
	a = m.M
i:
	h = ax
	goto v
x:
	aA = Fn12614(m, c)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aA == 0 {
		u = K
		goto h
	}
	Fn12615(m, c)
	a = m.M
	u = K
	goto h
z:
	aE = *(*int32)(unsafe.Add(a, _consts[18]))
	aF = Fn5013(m, aE, 16965614, i)
	a = m.M
	N = 20299824
	aG = *(*int32)(unsafe.Add(a, _consts[18]))
	D = *(*int32)(unsafe.Add(a, uint32(aG+3840)))
	if D != 0 {
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aH, 16922840)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto k
	}
	Fn2144(m, i)
	a = m.M
k:
	o = *(*int32)(unsafe.Add(a, _consts[96]))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+68))
	if -1 < aK {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)+56))
	v = aL
l:
	if -1 < v {
		R = v
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 8
	R = -1
C:
	S = 1
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	j = Fn4753(m, aN, h, R, S, 16997089, aO, aP)
	a = m.M
	if j == 0 {
		d = S
		e = l
		f = k
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[18]))
	aR = Fn5013(m, aQ, 16963936, j)
	a = m.M
	T = 20299852
	aS = *(*int32)(unsafe.Add(a, _consts[18]))
	E = *(*int32)(unsafe.Add(a, uint32(aS+3840)))
	if E != 0 {
		goto D
	}
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aT, 16922840)
	a = m.M
m:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto n
	}
	Fn2144(m, j)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, _consts[97]))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if -1 < aW {
		goto E
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)+56))
	w = aX
o:
	if -1 < w {
		X = w
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 8
	X = -1
F:
	q = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	b = Fn4753(m, aZ, h, X, q, 16997417, a0, 17302668)
	a = m.M
	if b == 0 {
		d = q
		e = l
		f = k
		goto a
	}
	r = Fn2166(m, b, 16905009)
	a = m.M
	if r == 0 {
		goto d
	}
	Y = Fn3114(m, r, 0)
	a = m.M
	if Y == 0 {
		goto b
	}
	x = Fn3792(m, Y)
	a = m.M
	if x == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aa
	if aa != 0 {
		goto b
	}
	Fn2144(m, x)
	a = m.M
b:
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto d
	}
	Fn2144(m, r)
	a = m.M
d:
	ad = 0
	ae = l1 + 88
	y = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	if y == ad {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ag
	if ag != 0 {
		goto e
	}
	Fn2144(m, y)
	a = m.M
e:
	a1 = *(*int32)(unsafe.Add(a, _consts[18]))
	a2 = Fn5013(m, a1, 16965245, b)
	a = m.M
	if -1 < a2 {
		goto G
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		d = q
		e = l
		f = k
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		d = q
		e = l
		f = k
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = q
	e = l
	f = k
	goto a
A:
	if i == 0 {
		aI = Fn1822(m, D, N, 0)
		a = m.M
		goto j
	}
	aJ = Fn1807(m, D, N, i)
	a = m.M
	goto j
B:
	aM = Fn12614(m, o)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(o)+56))
	if aM == 0 {
		v = Q
		goto l
	}
	Fn12615(m, o)
	a = m.M
	v = Q
	goto l
D:
	if j == 0 {
		aU = Fn1822(m, E, T, 0)
		a = m.M
		goto m
	}
	aV = Fn1807(m, E, T, j)
	a = m.M
	goto m
E:
	aY = Fn12614(m, p)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(p)+56))
	if aY == 0 {
		w = W
		goto o
	}
	Fn12615(m, p)
	a = m.M
	w = W
	goto o
G:
	aj = 20299796
	a3 = *(*int32)(unsafe.Add(a, _consts[18]))
	F = *(*int32)(unsafe.Add(a, uint32(a3+3840)))
	if F != 0 {
		goto H
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, a4, 16922840)
	a = m.M
	z = -1
p:
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al != 0 {
		goto q
	}
	Fn2144(m, b)
	a = m.M
q:
	am = 31
	an = z >> (uint(am) % 32)
	d = int32(uint32(z) >> (uint(am) % 32))
	e = an & 16836349
	f = an & 16836332
	goto a
I:
	z = a6
	goto p
H:
	if b == 0 {
		a5 = Fn1822(m, F, aj, 0)
		a = m.M
		z = a5 >> 31
		goto p
	}
	a6 = Fn1807(m, F, aj, b)
	a = m.M
	goto I
}
func Fn4910(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ar, h, f, A, d, as, at, au, B, s, C, D, av, E, aw, ax int32
	var F, ay, az, G, H, aA, j, aB, k, l, I, b, aC, aD, n, aE int32
	var i, o, J, e, K, L, p, g, N, aF, O, P, aG, Q, R, S int32
	var T, aH, U, c, V, W, X, Y, t, q, u, v, Z, aa, ab, w int32
	var ac, aI, ad, x, y, aJ, aK, aL, aM, ae, aN, aO, aP, aQ, aR, af int32
	var ag, aS, aT, ah, r, aU, aV, aW, ai, z, aj, ak, al, aX, am, an int32
	var aY, aZ, ao, a0, a1, ap, aq int32
	_ = aE
	ar = m.G0
	h = ar - 16
	m.G0 = h
	f = l0 & -2
	A = f + 4
	d = *(*int32)(unsafe.Add(a, uint32(A)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d+84))))
	if as&2 == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, _consts[18]))
	au = *(*int32)(unsafe.Add(a, uint32(d+180)))
	B = au + -1
	s = at + B*28
	C = s + 91548
	if 10 < uint32(B) {
		goto p
	}
	D = s + 97240
q:
	av = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[50])))
	if av == d {
		goto r
	}
	E = D
s:
	aw = *(*int32)(unsafe.Add(a, uint32(E+16)))
	F = aw
t:
	if F == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	if ay == 20198044 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if az != 231 {
		goto c
	}
	G = 12
	H = h + G
	aA = m.G0
	j = aA - 16
	m.G0 = j
	aB = Fn2629(m, d, l2, j+G)
	a = m.M
	if H == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aB
u:
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k == 1 {
		b = 0
		goto e
	}
	if k&1 != 0 {
		goto v
	}
	b = k
e:
	m.G0 = j + 16
	aC = Fn3169(m, l2, 16964689)
	a = m.M
	if aC != 0 {
		goto j
	}
	aD = m.G0
	n = aD - 16
	m.G0 = n
	aE = Fn2629(m, 20217688, l2, n+12)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if i == 1 {
		goto k
	}
	if i&1 == 0 {
		goto w
	}
	o = i & -2
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		e = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
	e = o
l:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		p = e
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		p = e
		goto f
	}
	Fn2144(m, e)
	a = m.M
	p = e
f:
	m.G0 = n + 16
	if b != p {
		goto j
	}
	c = 11
a:
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if V == 0 {
		goto b
	}
	switch c + -3 {
	case 0:
		goto x
	default:
	case 7:
		goto y
	}
b:
	if b == 0 {
		goto c
	}
g:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
c:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[98]))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(aZ)
	ao = l1 + 2
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0&7<<1)+uint32(_consts[99]))))
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(a1)
d:
	m.G0 = h + 16
	return
m:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
	goto d
o:
	ax = *(*int32)(unsafe.Add(a, uint32(d+132)))
	F = ax
	goto t
p:
	D = C
	goto q
r:
	E = C
	goto s
v:
	l = k & -2
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		b = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
	b = l
	goto e
j:
	if b != 0 {
		goto z
	}
	c = 10
	goto a
k:
	p = 0
	goto f
w:
	if i != 0 {
		e = i
		goto l
	}
	goto k
z:
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	N = *(*int32)(unsafe.Add(a, uint32(g+84)))
	if N&256 == 0 {
		c = 9
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+140)))
	if aF == 0 {
		goto A
	}
	if g != 20159212 {
		goto B
	}
	O = 3
	P = 4
	aG = *(*int32)(unsafe.Add(a, uint32(b+20)))
	Q = *(*int32)(unsafe.Add(a, uint32(aG+P)))
	if Q == 6 {
		goto C
	}
	R = P
D:
	if Q == 16 {
		goto E
	}
	S = R
F:
	c = S
	goto a
A:
	aH = *(*int32)(unsafe.Add(a, uint32(g+136)))
	if aH != 0 {
		goto G
	}
	c = 8
	goto a
B:
	if g == 20161212 {
		goto H
	}
	T = 0
I:
	c = T
	goto a
C:
	R = O
	goto D
E:
	S = O
	goto F
H:
	T = 2
	goto I
G:
	if N&131072 != 0 {
		c = 1
		goto a
	}
	if g == 20158932 {
		c = 6
		goto a
	}
	if g == 20185076 {
		goto J
	}
	U = 5
K:
	c = U
	goto a
J:
	U = 7
	goto K
y:
	ae = *(*int32)(unsafe.Add(a, uint32(d+84)))
	if ae&16 == 0 {
		goto b
	}
	if ae&4 == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+16)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f+aO+3))))
	if aP == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	if aQ != 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+444)))
	af = Fn1780(m, aR, l2)
	a = m.M
	if af == -1 {
		goto b
	}
	ag = 4
	aS = *(*int32)(unsafe.Add(a, uint32(f+ag)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+16)))
	ah = af<<2 + aT + ag
	if 65536 <= uint32(ah) {
		goto b
	}
	ak = 205
	al = ah
L:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = V
	*(*uint16)(unsafe.Add(a, uint32(l1+8))) = uint16(al)
	aX = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(aX)
	if b != 0 {
		goto m
	}
	goto d
x:
	W = *(*int32)(unsafe.Add(a, uint32(b+20)))
	X = 8
	Y = *(*int32)(unsafe.Add(a, uint32(W+X)))
	t = *(*int32)(unsafe.Add(a, uint32(f+4)))
	q = *(*int32)(unsafe.Add(a, uint32(b+X)))
	if t == q {
		goto M
	}
	u = *(*int32)(unsafe.Add(a, uint32(t+172)))
	if u != 0 {
		goto N
	}
	v = t
O:
	if v != q {
		goto P
	}
	y = 1
n:
	if y == 0 {
		goto g
	}
M:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(W+12))))
	if aJ&17 != 0 {
		goto g
	}
	if 65535 < uint32(Y) {
		goto g
	}
	aK = 206
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(aK)
	*(*uint16)(unsafe.Add(a, uint32(l1+8))) = uint16(Y)
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = aL
	aM = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(aM)
	goto m
i:
	y = x
	goto n
N:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if ab < 1 {
		x = aa
		goto i
	}
	w = u + 16
	ac = ab
Q:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if aI == q {
		goto R
	}
	ad = ac + -1
	if ad == 0 {
		x = aa
		goto i
	}
	w = w + 4
	ac = ad
	goto Q
S:
	x = base.B2i32(q == 20217688)
	goto i
P:
	Z = *(*int32)(unsafe.Add(a, uint32(v+128)))
	if Z != 0 {
		v = Z
		goto O
	}
	goto S
R:
	y = 1
	goto n
h:
	r = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	if r == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if aU != 20190240 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r+28)))
	if aV != 0 {
		goto b
	}
	aW = m.G0
	ai = 16
	z = aW - ai
	m.G0 = z
	aj = Fn1794(m, r, l2, z+12)
	a = m.M
	m.G0 = z + ai
	if 65536 <= uint32(aj) {
		goto b
	}
	ak = 207
	al = aj
	goto L
}
func Fn5147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, o, w, e, c, h, i, x, y, L, f, g, j, z, s, A int32
	var B, d, p, N, O, P, Q, R, S, C, k, D, l, E, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, F, ae, t, u, q, r, af int32
	var n, v, G, H, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, I int32
	var J, b int32
	_ = W
	K = m.G0
	o = K - 16
	m.G0 = o
	if l2 != 0 {
		e = l2
		goto l
	}
	w = *(*int32)(unsafe.Add(a, _consts[100]))
	if w == 0 {
		goto m
	}
	e = w
l:
	c = 16954323
	if uint32(e) < 256 {
		b = c
		goto a
	}
	if e == -842150451 {
		b = c
		goto a
	}
	if e == -572662307 {
		b = c
		goto a
	}
	if e == -33686019 {
		b = c
		goto a
	}
	if 4294967039 < uint32(e) {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(h) < 256 {
		b = c
		goto a
	}
	if h == -842150451 {
		b = c
		goto a
	}
	if h == -572662307 {
		b = c
		goto a
	}
	if h == -33686019 {
		b = c
		goto a
	}
	if 4294967039 < uint32(h) {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+108)))
	if -2 < i {
		goto n
	}
	if i == -842150451 {
		b = c
		goto a
	}
	if i == -572662307 {
		b = c
		goto a
	}
	if i != -33686019 {
		goto e
	}
	b = c
a:
	m.G0 = o + 16
	return b
c:
	j = 16954307
	if uint32(f) < 256 {
		b = j
		goto a
	}
	if f == -842150451 {
		b = j
		goto a
	}
	if f == -572662307 {
		b = j
		goto a
	}
	if f == -33686019 {
		b = j
		goto a
	}
	if 4294967039 < uint32(f) {
		b = j
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f+3696)))
	if z != 0 {
		goto o
	}
	b = 16914514
	goto a
e:
	if l1 != 0 {
		f = l1
		g = e
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(e+8)))
	f = L
	g = e
	goto c
n:
	if uint32(i+1) < 2 {
		b = c
		goto a
	}
	goto e
m:
	x = 0
	if l1 != 0 {
		f = l1
		g = x
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[101]))
	if y != 0 {
		f = y
		g = x
		goto c
	}
	b = 16914188
	goto a
o:
	s = 0
	if s < l3 {
		goto p
	}
	A = s
q:
	if l3 != 0 {
		goto r
	}
	B = 100
s:
	d = z
	p = s
t:
	if p == 0 {
		goto f
	}
u:
	N = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = N
	O = Fn12336(m, l0, 17063705, 1)
	a = m.M
	if -1 < O {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, _consts[81]))
	if P == 27 {
		goto u
	}
f:
	if p != B {
		goto v
	}
w:
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = Q
	R = Fn12336(m, l0, 17057846, 4)
	a = m.M
	if -1 < R {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, _consts[81]))
	if S == 27 {
		goto w
	}
x:
	b = 0
	goto a
p:
	A = l3
	goto q
r:
	B = A
	goto s
y:
	b = I
	goto a
v:
	if uint32(d) < 256 {
		goto b
	}
	if d == -842150451 {
		goto b
	}
	if d == -572662307 {
		goto b
	}
	if d == -33686019 {
		goto b
	}
	if 4294967039 < uint32(d) {
		goto b
	}
	C = d + 8
	k = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(k) < 256 {
		goto b
	}
	if k == -842150451 {
		goto b
	}
	if k == -572662307 {
		goto b
	}
	if k == -33686019 {
		goto b
	}
	if 4294967039 < uint32(k) {
		goto b
	}
	D = d + 108
	l = *(*int32)(unsafe.Add(a, uint32(D)))
	if -2 < l {
		goto z
	}
	if l == -842150451 {
		goto b
	}
	if l == -572662307 {
		goto b
	}
	if l == -33686019 {
		goto b
	}
A:
	W = base.B2i32(d != g)
	if d != g {
		goto g
	}
B:
	X = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = X
	Y = Fn12336(m, l0, 16785725, 17)
	a = m.M
	if -1 < Y {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[81]))
	if Z == 27 {
		goto B
	}
h:
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(F)
	ae = *(*int32)(unsafe.Add(a, _consts[102]))
	t = F
	u = o + 15
	q = ad
i:
	r = u + -1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+q&15))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(af)
	n = t + 1
	v = int32(uint32(q) >> 4)
	if v != 0 {
		t = n
		u = r
		q = v
		goto i
	}
	if n < 8 {
		t = n
		u = r
		q = v
		goto i
	}
	G = 2147483647
	if uint32(n) < uint32(G) {
		goto C
	}
	H = G
j:
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = ag
	ah = Fn12336(m, l0, r, H)
	a = m.M
	if -1 < ah {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, _consts[81]))
	if ai == 27 {
		goto j
	}
k:
	aj = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = aj
	ak = Fn12336(m, l0, 17056732, 27)
	a = m.M
	if -1 < ak {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, _consts[81]))
	if al == 27 {
		goto k
	}
D:
	if d != g {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	an = *(*int32)(unsafe.Add(a, uint32(am+3808)))
	if an == 0 {
		goto d
	}
E:
	ao = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = ao
	ap = Fn12336(m, l0, 17055295, 21)
	a = m.M
	if -1 < ap {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, _consts[81]))
	if aq == 27 {
		goto E
	}
d:
	I = 0
	Fn5146(m, l0, d, I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if J != 0 {
		d = J
		p = p + 1
		goto t
	}
	goto y
b:
	T = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = T
	U = Fn12336(m, l0, 17056308, 21)
	a = m.M
	if -1 < U {
		goto F
	}
	V = *(*int32)(unsafe.Add(a, _consts[81]))
	if V == 27 {
		goto b
	}
F:
	b = 0
	goto a
z:
	E = 1
	if uint32(E) < uint32(l+E) {
		goto A
	}
	goto b
g:
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = aa
	ab = Fn12336(m, l0, 16785743, 9)
	a = m.M
	if -1 < ab {
		goto G
	}
	ac = *(*int32)(unsafe.Add(a, _consts[81]))
	if ac == 27 {
		goto g
	}
G:
	goto h
C:
	H = n
	goto j
}
func Fn5192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a5, c, aB, aC, x, h, d, a6, aD, aE, P, y, Q, R, S, z int32
	var aF, i, j, T, A, U, V, W, B, aG, k, l, X, C, Y, Z int32
	var aa, D, aH, n, o, g, f, e, a7, aI, a8, a9, ba, bb, ab, ac int32
	var E, ad, ae, af, F, aJ, p, q, aK, aL, ag, G, ah, ai, aj, H int32
	var aM, r, s, aN, ak, I, al, am, an, J, aO, t, u, aP, ao, K int32
	var ap, aq, ar, L, aQ, v, w, aR, bc, bd, be, bf, bg, bh, as, aS int32
	var bi, at, bj, N, bk, aT, bl, O, aU, bm, bn, bo, bp, bq, aV, au int32
	var br, bs, bt, bu, aW, aX, av, aw, aY, bv, ax, aZ, bw, bx, by, a0 int32
	var bz, a1, ay, bA, bB, bC, bD, az, a2, bE, bF, bG, a3, bH, a4, aA int32
	var bI, bJ, bK, b int32
	_, _, _, _, _, _, _, _, _ = bb, be, bj, br, bs, bA, bD, bI, bJ
	a5 = m.G0
	c = a5 - 64
	m.G0 = c
	aB = *(*int32)(unsafe.Add(a, _consts[103]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC != 0 {
		g = aB
		f = aC
		goto j
	}
	x = -1
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	if l0 <= h {
		b = x
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+h<<2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a6 != 45 {
		b = x
		goto a
	}
	aD = d + 4
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE == 0 {
		b = x
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[105]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y == 0 {
		i = P
		j = y
		goto c
	}
	if y != P {
		i = P
		j = y
		goto c
	}
	Q = d + 4
	R = 17503552
l:
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	z = *(*int32)(unsafe.Add(a, uint32(Q)))
	if z == 0 {
		i = S
		j = z
		goto c
	}
	aF = 4
	if z == S {
		Q = Q + aF
		R = R + aF
		goto l
	}
	i = S
	j = z
c:
	if base.B2i32(i < j)-base.B2i32(j < i) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = h + 1
	b = x
a:
	m.G0 = c + 64
	return b
j:
	e = g + 4
	*(*int32)(unsafe.Add(a, _consts[103])) = e
	if f != 45 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a7 != 0 {
		goto o
	}
	aI = -1
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[106]))
	if a9 == a8 {
		b = aI
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, _consts[97]))
	bb = Fn12646(m, 17054815, 21, 1, ba)
	a = m.M
	b = aI
	goto a
m:
	T = *(*int32)(unsafe.Add(a, _consts[107]))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A == 0 {
		k = T
		l = A
		goto d
	}
	if A != T {
		k = T
		l = A
		goto d
	}
	U = d + 4
	V = 17503564
p:
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	B = *(*int32)(unsafe.Add(a, uint32(U)))
	if B == 0 {
		k = W
		l = B
		goto d
	}
	aG = 4
	if B == W {
		U = U + aG
		V = V + aG
		goto p
	}
	k = W
	l = B
d:
	if base.B2i32(k < l)-base.B2i32(l < k) == 0 {
		*(*int32)(unsafe.Add(a, _consts[104])) = h + 1
		b = 104
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[108]))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C == 0 {
		n = X
		o = C
		goto e
	}
	if C != X {
		n = X
		o = C
		goto e
	}
	Y = d + 4
	Z = 17503592
q:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	D = *(*int32)(unsafe.Add(a, uint32(Y)))
	if D == 0 {
		n = aa
		o = D
		goto e
	}
	aH = 4
	if D == aa {
		Y = Y + aH
		Z = Z + aH
		goto q
	}
	n = aa
	o = D
e:
	*(*int32)(unsafe.Add(a, _consts[104])) = h + 1
	if base.B2i32(n < o)-base.B2i32(o < n) != 0 {
		g = aD
		f = aE
		goto j
	}
	b = 86
	goto a
n:
	aW = 17503692
	if f == 0 {
		goto r
	}
	aX = 17503688
s:
	av = aX + 4
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw == 0 {
		goto t
	}
	if aw != f {
		aX = av
		goto s
	}
t:
	if aw != 0 {
		goto u
	}
	aY = 0
v:
	ax = aY
w:
	if ax != 0 {
		goto x
	}
	aZ = 95
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[106]))
	if bx == bw {
		b = aZ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = base.I32_extend8_s(f)
	by = *(*int32)(unsafe.Add(a, _consts[97]))
	a0 = c + 32
	bz = m.G0
	a1 = 16
	ay = bz - a1
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = a0
	bA = Fn12717(m, by, 17055872, a0)
	a = m.M
	m.G0 = ay + a1
	b = aZ
	goto a
o:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, _consts[109]))
	if E == ab {
		p = ac
		q = E
		goto f
	}
	if E != ac {
		p = ac
		q = E
		goto f
	}
	ad = 17503808
	ae = g + 8
y:
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	F = *(*int32)(unsafe.Add(a, uint32(ad)))
	if F == 0 {
		p = af
		q = F
		goto f
	}
	aJ = 4
	if F == af {
		ad = ad + aJ
		ae = ae + aJ
		goto y
	}
	p = af
	q = F
f:
	aK = base.B2i32(p < q) - base.B2i32(q < p)
	if aK == 0 {
		N = ab
		goto b
	}
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aL
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, _consts[110]))
	if G == 0 {
		r = ag
		s = G
		goto g
	}
	if G != ag {
		r = ag
		s = G
		goto g
	}
	ah = 17503896
	ai = g + 8
z:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	H = *(*int32)(unsafe.Add(a, uint32(ah)))
	if H == 0 {
		r = aj
		s = H
		goto g
	}
	aM = 4
	if H == aj {
		ah = ah + aM
		ai = ai + aM
		goto z
	}
	r = aj
	s = H
g:
	if base.B2i32(r < s)-base.B2i32(s < r) == 0 {
		N = aL
		goto b
	}
	aN = 2
	*(*int32)(unsafe.Add(a, uint32(l2))) = aN
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, _consts[111]))
	if I == 0 {
		t = ak
		u = I
		goto h
	}
	if I != ak {
		t = ak
		u = I
		goto h
	}
	al = 17503932
	am = g + 8
A:
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	J = *(*int32)(unsafe.Add(a, uint32(al)))
	if J == 0 {
		t = an
		u = J
		goto h
	}
	aO = 4
	if J == an {
		al = al + aO
		am = am + aO
		goto A
	}
	t = an
	u = J
h:
	if base.B2i32(t < u)-base.B2i32(u < t) == 0 {
		N = aN
		goto b
	}
	aP = 3
	*(*int32)(unsafe.Add(a, uint32(l2))) = aP
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, _consts[112]))
	if K == 0 {
		v = ao
		w = K
		goto i
	}
	if K != ao {
		v = ao
		w = K
		goto i
	}
	ap = 17503968
	aq = g + 8
B:
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	L = *(*int32)(unsafe.Add(a, uint32(ap)))
	if L == 0 {
		v = ar
		w = L
		goto i
	}
	aQ = 4
	if L == ar {
		ap = ap + aQ
		aq = aq + aQ
		goto B
	}
	v = ar
	w = L
i:
	if base.B2i32(v < w)-base.B2i32(w < v) == 0 {
		N = aP
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 4
	aR = 95
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[106]))
	if bd == bc {
		b = aR
		goto a
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[104]))
	bg = *(*int32)(unsafe.Add(a, uint32(l1+bf<<2+-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bg
	bh = *(*int32)(unsafe.Add(a, _consts[97]))
	as = 16
	aS = c + as
	bi = m.G0
	at = bi - as
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = aS
	bj = Fn12717(m, bh, 17054053, aS)
	a = m.M
	m.G0 = at + as
	b = aR
	goto a
b:
	bk = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = 17503544
	aT = N * 12
	if aK != bk {
		bl = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[113])))
		b = bl
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[104]))
	if O < l0 {
		goto C
	}
	aU = 95
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[106]))
	if bn == bm {
		b = aU
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1+O<<2+-4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	bp = *(*int32)(unsafe.Add(a, _consts[97]))
	bq = m.G0
	aV = 16
	au = bq - aV
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = c
	br = Fn12717(m, bp, 17053960, c)
	a = m.M
	m.G0 = au + aV
	b = aU
	goto a
C:
	bs = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = O + 1
	bt = *(*int32)(unsafe.Add(a, uint32(l1+O<<2)))
	*(*int32)(unsafe.Add(a, _consts[114])) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[113])))
	b = bu
	goto a
x:
	bB = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if bB != 58 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	if bC == 0 {
		goto D
	}
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = 17503544
	*(*int32)(unsafe.Add(a, _consts[114])) = e
k:
	b = f
	goto a
r:
	bv = Fn12700(m, aW)
	a = m.M
	ax = aW + bv<<2
	goto w
u:
	aY = av
	goto v
D:
	az = *(*int32)(unsafe.Add(a, _consts[104]))
	if az < l0 {
		goto E
	}
	a2 = 95
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[106]))
	if bF == bE {
		b = a2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = base.I32_extend8_s(f)
	bG = *(*int32)(unsafe.Add(a, _consts[97]))
	a3 = c + 48
	bH = m.G0
	a4 = 16
	aA = bH - a4
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = a3
	bI = Fn12717(m, bG, 17054837, a3)
	a = m.M
	m.G0 = aA + a4
	b = a2
	goto a
E:
	bJ = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = az + 1
	bK = *(*int32)(unsafe.Add(a, uint32(l1+az<<2)))
	*(*int32)(unsafe.Add(a, _consts[114])) = bK
	goto k
}
func Fn5277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, ak, b, al, l, am, w, n, an, ao, ap, aq, ar, o, as, at int32
	var au, av, aw, p, ax, ay, az, aA, H, r, s, aB, aC, I, j, J int32
	var K, L, N, x, O, aD, P, aE, c, Q, R, y, aF, g, t, aG int32
	var aH, aI, d, aJ, aK, S, aL, T, z, aM, aN, A, U, V, W, X int32
	var B, aO, h, u, aP, aQ, aR, e, aS, aT, Y, aU, Z, C, aV, aW int32
	var D, aa, ab, ac, ad, E, aX, i, v, aY, aZ, a0, f, a1, a2, ae int32
	var a3, af, F, a4, a5, G, ag, ah, ai, aj, q int32
	var a6, a7, a8 float64
	k = 0
	ak = m.G0
	b = ak - 144
	m.G0 = b
	al = *(*int32)(unsafe.Add(a, _consts[18]))
	l = *(*int32)(unsafe.Add(a, uint32(al+3804)))
	am = int32(*(*int8)(unsafe.Add(a, uint32(l+528))))
	w = 48
	n = l + am*w
	a6 = *(*float64)(unsafe.Add(a, uint32(n)+32))
	an = *(*int32)(unsafe.Add(a, uint32(n)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(l+832))))
	o = l + ar*w
	a7 = *(*float64)(unsafe.Add(a, uint32(o+720)))
	as = *(*int32)(unsafe.Add(a, uint32(o+716)))
	at = *(*int32)(unsafe.Add(a, uint32(o+712)))
	au = *(*int32)(unsafe.Add(a, uint32(o+708)))
	av = *(*int32)(unsafe.Add(a, uint32(o+704)))
	aw = int32(*(*int8)(unsafe.Add(a, uint32(l+680))))
	p = l + aw*w
	a8 = *(*float64)(unsafe.Add(a, uint32(p+568)))
	ax = *(*int32)(unsafe.Add(a, uint32(p+564)))
	ay = *(*int32)(unsafe.Add(a, uint32(p+560)))
	az = *(*int32)(unsafe.Add(a, uint32(p+556)))
	aA = *(*int32)(unsafe.Add(a, uint32(p+552)))
	H = 0
	r = *(*int32)(unsafe.Add(a, _consts[18]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[115])))
	if s == H {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[115]))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[116]))) = aC + -1
	Fn2197(m, s)
	a = m.M
	j = s
p:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = 0
	J = *(*int32)(unsafe.Add(a, _consts[18]))
	K = *(*int32)(unsafe.Add(a, uint32(J+3836)))
	L = K + 4
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	x = j + -8
	*(*int32)(unsafe.Add(a, uint32(N))) = x
	O = j + -4
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N | aD&3
	*(*int32)(unsafe.Add(a, uint32(j+16))) = k
	*(*int32)(unsafe.Add(a, uint32(j+8))) = k
	P = J + 3824
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aE + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = K
	*(*int32)(unsafe.Add(a, uint32(L))) = x
	c = j
q:
	if c == 0 {
		q = k
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b+136))) = a6
	*(*int32)(unsafe.Add(a, uint32(b+128))) = 16881351
	*(*int32)(unsafe.Add(a, uint32(b+124))) = an
	*(*int32)(unsafe.Add(a, uint32(b+120))) = 16842194
	*(*int32)(unsafe.Add(a, uint32(b+116))) = ao
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 16927203
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 16950123
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 16835174
	Q = 16781189
	R = b + 96
	y = 0
	aF = m.G0
	g = aF - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Q
	t = Fn4648(m, Q, y)
	a = m.M
	if t < y {
		d = y
		goto c
	}
	if t != 0 {
		goto r
	}
	d = 20198636
c:
	m.G0 = g + 16
	if d == 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+84)))
	if aK&33554432 == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
s:
	aL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	T = c + 8
	z = *(*int32)(unsafe.Add(a, uint32(T)))
	if aL <= z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = z + 1
	aM = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aM+z<<2))) = d
	A = 0
g:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto h
	}
	Fn2144(m, d)
	a = m.M
h:
	if A != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b+88))) = a8
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 16881351
	*(*int32)(unsafe.Add(a, uint32(b+76))) = ax
	*(*int32)(unsafe.Add(a, uint32(b+72))) = 16842194
	*(*int32)(unsafe.Add(a, uint32(b+68))) = ay
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 16927203
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 16950123
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16835174
	W = 16781189
	X = b + 48
	B = 0
	aO = m.G0
	h = aO - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	u = Fn4648(m, W, B)
	a = m.M
	if u < B {
		e = B
		goto d
	}
	if u != 0 {
		goto u
	}
	e = 20198636
d:
	m.G0 = h + 16
	if e == 0 {
		goto a
	}
	if e == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+84)))
	if aT&33554432 == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
v:
	aU = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Z = c + 8
	C = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aU <= C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = C + 1
	aV = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aV+C<<2))) = e
	D = 0
j:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto k
	}
	Fn2144(m, e)
	a = m.M
k:
	if D != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b+40))) = a7
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 16881351
	*(*int32)(unsafe.Add(a, uint32(b+28))) = as
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 16842194
	*(*int32)(unsafe.Add(a, uint32(b+20))) = at
	ac = 16
	*(*int32)(unsafe.Add(a, uint32(b+ac))) = 16927203
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16950123
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(b))) = 16835174
	ad = 16781189
	E = 0
	aX = m.G0
	i = aX - ac
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ad
	v = Fn4648(m, ad, E)
	a = m.M
	if v < E {
		f = E
		goto e
	}
	if v != 0 {
		goto x
	}
	f = 20198636
e:
	m.G0 = i + 16
	if f == 0 {
		goto a
	}
	if f == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+84)))
	if a2&33554432 == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	af = c + 8
	F = *(*int32)(unsafe.Add(a, uint32(af)))
	if a3 <= F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = F + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(a4+F<<2))) = f
	G = 0
m:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto n
	}
	Fn2144(m, f)
	a = m.M
n:
	if G != 0 {
		goto a
	}
	q = c
b:
	m.G0 = b + 144
	return q
A:
	c = H
	goto q
o:
	I = Fn4220(m, 20187664)
	a = m.M
	if I == 0 {
		goto A
	}
	j = I
	goto p
a:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		q = k
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		q = k
		goto b
	}
	Fn2144(m, c)
	a = m.M
	q = k
	goto b
r:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aG
	if t == 1 {
		aH = Fn4649(m, g+8, g+4)
		a = m.M
		d = aH
		goto c
	}
	aI = Fn4650(m, g+8, g+4, 0, t)
	a = m.M
	d = aI
	goto c
f:
	Fn4147(m, 16960581, 569)
	a = m.M
	A = -1
	goto g
t:
	aN = Fn1566(m, c, d)
	a = m.M
	A = aN
	goto g
u:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aP
	if u == 1 {
		aQ = Fn4649(m, h+8, h+4)
		a = m.M
		e = aQ
		goto d
	}
	aR = Fn4650(m, h+8, h+4, 0, u)
	a = m.M
	e = aR
	goto d
i:
	Fn4147(m, 16960581, 569)
	a = m.M
	D = -1
	goto j
w:
	aW = Fn1566(m, c, e)
	a = m.M
	D = aW
	goto j
x:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aY
	if v == 1 {
		aZ = Fn4649(m, i+8, i+4)
		a = m.M
		f = aZ
		goto e
	}
	a0 = Fn4650(m, i+8, i+4, 0, v)
	a = m.M
	f = a0
	goto e
l:
	Fn4147(m, 16960581, 569)
	a = m.M
	G = -1
	goto m
z:
	a5 = Fn1566(m, c, f)
	a = m.M
	G = a5
	goto m
}
func Fn5455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bh, X, d, s, Y, bi, t, bj, C, bk, Z, aa, D, ab, ac, bl int32
	var E, bm, ad, bn, bo, bp, bq, F, ae, br, af, bs, ag, bt, ah, bu int32
	var u, o, ai, bv, G, aj, ak, bw, bx, by, bz, al, bA, bB, bC, r int32
	var am, an, k, ao, bD, ap, bE, aq, bF, bG, bH, ar, b, as, at, v int32
	var au, bI, H, bJ, I, av, aw, bK, ax, bL, bM, ay, J, az, p, w int32
	var K, l, L, aA, aB, x, N, O, q, y, bN, bO, c, aC, bP, bQ int32
	var z, f, P, aD, aE, aF, aG, bR, bS, aH, aI, bT, bU, aJ, Q, R int32
	var bV, j, bW, aK, A, bX, bY, n, bZ, aL, b0, b1, aM, aN, b2, S int32
	var e, aO, aP, aQ, aR, b3, aS, g, aT, aU, b4, b5, b6, aV, aW, aX int32
	var B, T, aY, aZ, a0, a1, b7, b8, b9, ca, a2, cb, cc, cd, a3, U int32
	var a4, a5, a6, ce, cf, i, a7, a8, a9, ba, V, bb, cg, bc, ch, ci int32
	var cj, bd, be, W, bf, ck, cl, cm, cn, co, h int32
	var bg int64
	_, _, _ = bq, bC, b7
	bh = m.G0
	X = 16
	d = bh - X
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = 20434968
	bi = m.G0
	t = bi - X
	m.G0 = t
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(s+85))))
	if bj&2 == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(s+448)))
	if C == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C+44)))
	if bk == Y {
		F = C
		goto h
	}
r:
	Z = *(*int32)(unsafe.Add(a, uint32(s+172)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if aa < 2 {
		goto g
	}
	D = Z + 20
	ab = aa + -1
s:
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ac+85))))
	if bl&2 == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(ac+448)))
	if E == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E+44)))
	if bm == Y {
		F = E
		goto h
	}
i:
	ad = ab + -1
	if ad != 0 {
		D = D + 4
		ab = ad
		goto s
	}
g:
	bn = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bn
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = Fn4103(m, bp, 16923199, t)
	a = m.M
	F = bo
h:
	m.G0 = t + 16
	ae = *(*int32)(unsafe.Add(a, uint32(F+12)))
	br = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	af = *(*int32)(unsafe.Add(a, uint32(br+48)))
	if af != 0 {
		goto t
	}
	ag = 0
u:
	if ag == 0 {
		goto v
	}
	bt = 0
	ah = *(*int32)(unsafe.Add(a, _consts[82]))
	bu = m.G0
	u = bu - 16
	m.G0 = u
	o = Fn507(m, l1)
	a = m.M
	if o != 0 {
		goto w
	}
	k = -1
e:
	m.G0 = u + 16
	if k != -1 {
		goto x
	}
	ao = 0
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = *(*int32)(unsafe.Add(a, uint32(bD+88)))
	if ap == ao {
		aq = ao
		goto y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = bE
y:
	if aq != 0 {
		h = bt
		goto a
	}
z:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	be = bd + k
	if be < 0 {
		goto A
	}
	W = be
	bf = bd
B:
	if W < bf {
		goto C
	}
A:
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[82]))
	Fn4116(m, cl, 16929262)
	a = m.M
	h = ck
a:
	m.G0 = d + 16
	return h
C:
	cm = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+8)))
	co = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	h = co
	goto a
v:
	bG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bG != 20214992 {
		goto D
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ar = 4
	b = *(*int32)(unsafe.Add(a, uint32(bH+ar)))
	as = d + 12
	at = d + 8
	v = d + ar
	au = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if au != 20198636 {
		goto E
	}
	I = 1
F:
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	av = I
G:
	aw = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aw != 20198636 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = av >> 31 & 2147483647
I:
	ax = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ax != 20198636 {
		goto J
	}
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bL>>31 ^ 2147483647
K:
	J = 0
j:
	if J < 0 {
		h = 0
		goto a
	}
	az = 8
	p = *(*int32)(unsafe.Add(a, uint32(l0+az)))
	w = d + 12
	K = d + az
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if -1 < L {
		goto L
	}
	aA = L + p
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if -1 < aA {
		goto k
	}
	aB = l >> 31
M:
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
k:
	x = *(*int32)(unsafe.Add(a, uint32(K)))
	if -1 < x {
		goto N
	}
	N = x + p
	*(*int32)(unsafe.Add(a, uint32(K))) = N
	if -1 < N {
		q = N
		goto l
	}
	O = l >> 31
O:
	*(*int32)(unsafe.Add(a, uint32(K))) = O
	q = O
l:
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	if -1 < l {
		goto P
	}
	if q < y {
		goto Q
	}
	c = 0
f:
	if 0 < c {
		goto R
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bP = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	bQ = base.I32_div_s(int32(2147483647), bP)
	if bQ < 0 {
		goto S
	}
	z = 0
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	P = *(*int32)(unsafe.Add(a, uint32(f+84)))
	aD = 1
	aE = int32(uint32(P)>>14)&aD + base.B2i32(P&24 != z)
	aF = 3
	aG = aE << (uint(aF) % 32)
	bR = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bS = *(*int32)(unsafe.Add(a, uint32(f+20)))
	aH = (bR + bS*aD + aF) & -4
	if P&4 == z {
		Q = aH
		goto T
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f+444)))
	bT = *(*int32)(unsafe.Add(a, uint32(aI+16)))
	bU = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	aJ = bT + bU
	Q = aH + aJ<<2 + (aJ+3)&-4 + 4
T:
	R = Fn2372(m, Q+aG)
	a = m.M
	if R != 0 {
		goto U
	}
	bV = Fn4137(m)
	a = m.M
	n = bV
V:
	if n == 0 {
		h = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(n+20))) = aC
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(n+24))) = bg
	*(*int64)(unsafe.Add(a, uint32(n+8))) = bg
	i = n
b:
	a7 = *(*int32)(unsafe.Add(a, _consts[18]))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+3836)))
	a9 = a8 + 4
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	V = i + -8
	*(*int32)(unsafe.Add(a, uint32(ba))) = V
	bb = i + -4
	cg = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba | cg&3
	bc = a7 + 3824
	ch = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ch + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = a8
	*(*int32)(unsafe.Add(a, uint32(a9))) = V
	h = i
	goto a
t:
	bs = *(*int32)(unsafe.Add(a, uint32(af+132)))
	ag = base.B2i32(bs != 0)
	goto u
x:
	if k < 0 {
		goto z
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	W = k
	bf = bF
	goto B
w:
	ai = Fn1656(m, o)
	a = m.M
	if ai != -1 {
		r = ai
		goto m
	}
	bv = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*int32)(unsafe.Add(a, uint32(G+88)))
	if aj == bv {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if ak == 0 {
		goto c
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[8]))
	by = Fn4118(m, ak, bx)
	a = m.M
	if by == bw {
		goto c
	}
	Fn4109(m, G)
	a = m.M
	if ah != 0 {
		goto W
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bz&3 == 2 {
		goto X
	}
	al = 2147483647
Y:
	r = al
m:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		k = r
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		k = r
		goto e
	}
	Fn2144(m, o)
	a = m.M
	k = r
	goto e
c:
	r = -1
	goto m
W:
	bA = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bB
	bC = Fn4108(m, G, ah, 16871016, u)
	a = m.M
	goto c
X:
	al = -2147483648
	goto Y
D:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, cj, 16811424)
	a = m.M
	h = ci
	goto a
n:
	J = ay
	goto j
E:
	bI = Fn3784(m, au, v)
	a = m.M
	if bI == 0 {
		ay = -1
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if H == -2147483648 {
		I = -2147483647
		goto F
	}
	if H != 0 {
		av = H
		goto G
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bJ, 16875844)
	a = m.M
	J = -1
	goto j
o:
	ay = -1
	goto n
H:
	bK = Fn3784(m, aw, as)
	a = m.M
	if bK == 0 {
		goto o
	}
	goto I
J:
	bM = Fn3784(m, ax, at)
	a = m.M
	if bM != 0 {
		goto K
	}
	goto o
R:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if -1 < c {
		goto Z
	}
	Fn4147(m, 16961284, 807)
	a = m.M
	g = 0
p:
	if b0 != 1 {
		goto aa
	}
	if g != 0 {
		goto ab
	}
	h = 0
	goto a
L:
	if L < p {
		goto k
	}
	aB = l>>31 + p
	goto M
N:
	if x < p {
		q = x
		goto l
	}
	O = l>>31 + p
	goto O
P:
	if y < q {
		goto ac
	}
	c = 0
	goto f
Q:
	bN = base.I32_div_s(y+(q^-1), 0-l)
	c = bN + 1
	goto f
ac:
	bO = base.I32_div_s(q+(y^-1), l)
	c = bO + 1
	goto f
S:
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = Fn1132(m, bZ)
	a = m.M
	if aL != 0 {
		i = aL
		goto b
	}
	h = 0
	goto a
U:
	if aE == 0 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(R))) = 0
ad:
	j = R + aG
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(f+85))))
	if bW&64 == 0 {
		goto ae
	}
	Fn4218(m, j)
	a = m.M
ae:
	aK = Q + -8
	if aK == 0 {
		goto af
	}
	base.MemoryFill(m, j+8, int32(0), aK)
af:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = f
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	bX = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if bX != 0 {
		goto ag
	}
	if 1073741823 < A {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
ah:
	Fn2197(m, j)
	a = m.M
ai:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	if bY&4 == 0 {
		goto aj
	}
	Fn1893(m, j, f)
	a = m.M
aj:
	n = j
	goto V
ag:
	if 1073741823 < A {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
ak:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = z
	goto ai
Z:
	aN = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	b2 = base.I32_div_s(int32(2147483647), aN)
	if b2 < c {
		goto d
	}
	S = 0
	e = Fn2624(m, b1, S)
	a = m.M
	if e == S {
		aS = S
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+16))) = c
	*(*int32)(unsafe.Add(a, uint32(e+20))) = aM
	*(*int32)(unsafe.Add(a, uint32(e+8))) = c
	if c != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
am:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = 0
	g = e
	goto p
q:
	g = aS
	goto p
d:
	b3 = Fn4137(m)
	a = m.M
	aS = b3
	goto q
al:
	aO = aN * c
	if -1 < aO {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
	goto d
an:
	aP = Fn2362(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aP
	if aP != 0 {
		goto am
	}
	goto ao
aa:
	if g != 0 {
		goto ap
	}
	h = 0
	goto a
ab:
	aT = c * b
	if aT == 0 {
		i = g
		goto b
	}
	aU = 12
	b4 = *(*int32)(unsafe.Add(a, uint32(g+aU)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+aU)))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, b4, b5+b6*b, aT)
	i = g
	goto b
ap:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 1 {
		a4 = aV
		a5 = 0
		goto aq
	}
	aW = 1
	aX = 0
	B = aX
	T = aV
	aY = aX
ar:
	aZ = 12
	a0 = l0 + aZ
	a1 = g + aZ
	b7 = base.B2i32(b == 0)
	if b == 0 {
		goto as
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	base.MemoryCopy(m, b8+B, b9+T*b, b)
as:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = ca + T
	if b == 0 {
		goto at
	}
	cb = *(*int32)(unsafe.Add(a, uint32(a1)))
	cc = *(*int32)(unsafe.Add(a, uint32(a0)))
	base.MemoryCopy(m, cb+b+B, cc+a2*b, b)
at:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = cd + a2
	U = aY + 2
	if c&2147483646 != U {
		B = B + b<<(uint(aW)%32)
		T = a3
		aY = U
		goto ar
	}
	if c&aW == 0 {
		i = g
		goto b
	}
	a4 = a3
	a5 = U
aq:
	if b == 0 {
		i = g
		goto b
	}
	a6 = 12
	ce = *(*int32)(unsafe.Add(a, uint32(g+a6)))
	cf = *(*int32)(unsafe.Add(a, uint32(l0+a6)))
	base.MemoryCopy(m, ce+a5*b, cf+a4*b, b)
	i = g
	goto b
}
func Fn6314(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, H, I, p, J, q, K, aB, aC, aD, L, aE, N, d, s, t int32
	var u, aF, O, aG, v, g, aH, w, j, k, P, Q, R, S, e, T int32
	var x, U, V, aI, y, W, aJ, aK, X, Y, b, z, A, aL, Z, aM int32
	var B, aN, C, aa, ab, ac, ad, aO, ae, aP, aQ, af, ag, ah, ai, aR int32
	var aS, aj, aT, ak, al, am, an, D, h, aU, E, l, n, ao, ap, aq int32
	var ar, f, as, F, r, c, at, au, G, av, aw, ax, ay, az, o, aA int32
	_ = aS
	i = l0 + 12
	H = l0 + 20
	I = l0 + 16
	p = l0 + 8
	J = l0 + 28
a:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if q != 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(H)))
	if K != 0 {
		goto t
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[117]))
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4107(m, aD, aC, aB)
	a = m.M
	return 0
e:
	Fn2144(m, aA)
	a = m.M
	goto a
b:
	return o
f:
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto g
	}
	Fn2144(m, r)
	a = m.M
g:
	G = 0
	if c == G {
		o = G
		goto b
	}
	if c != 20198636 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, _consts[17])) = aw
	if aw != 0 {
		goto a
	}
	Fn2144(m, 20198636)
	a = m.M
	goto a
h:
	A = *(*int32)(unsafe.Add(a, uint32(I)))
	if A <= z {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	C = z
	aa = aL
w:
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
	ab = aa + C<<3
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 1
x:
	*(*int32)(unsafe.Add(a, uint32(ab))) = b
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = ad
	aO = *(*int32)(unsafe.Add(a, uint32(J)))
	if aO == ad {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ae == 20198636 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+87))))
	if aQ&16 != 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		goto a
	}
	aA = b
	goto e
s:
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	N = aE + q<<3
	d = *(*int32)(unsafe.Add(a, uint32(N+-8)))
	s = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if s == 0 {
		goto z
	}
	t = N + -4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	aF = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if u < aF {
		goto A
	}
z:
	O = q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(J)))
	if aG == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if v&1 == 0 {
		e = v
		goto c
	}
	g = v & -2
	aH = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aH == 20187664 {
		goto B
	}
	e = g
c:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
C:
	x = e
k:
	r = d
	c = x
	goto f
t:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = L
	b = K
	z = L
	goto h
A:
	aI = *(*int32)(unsafe.Add(a, uint32(s+12)))
	y = *(*int32)(unsafe.Add(a, uint32(aI+u<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < W {
		X = q
		Y = u
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = W + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	X = aJ
	Y = aK
D:
	*(*int32)(unsafe.Add(a, uint32(t))) = Y + 1
	b = y
	z = X
	goto h
j:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto a
	}
	aA = d
	goto e
B:
	w = 0
	j = Fn2208(m, 7)
	a = m.M
	if j == w {
		x = w
		goto k
	}
	k = Fn3162(m, j, g)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto l
	}
	Fn2144(m, j)
	a = m.M
l:
	if k == 0 {
		x = w
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d+16))) = k
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		e = k
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		e = k
		goto c
	}
	Fn2144(m, g)
	a = m.M
	e = k
	goto c
i:
	D = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if D&1 == 0 {
		f = D
		goto d
	}
	h = D & -2
	aU = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aU == 20187664 {
		goto E
	}
	f = h
d:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = as + 1
F:
	F = f
m:
	r = b
	c = F
	goto f
y:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aj == 20198636 {
		o = b
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ak = Fn2162(m, aT, aj, 2)
	a = m.M
	if 0 < ak {
		o = b
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		goto n
	}
	Fn2144(m, b)
	a = m.M
n:
	an = 0
	if an <= ak {
		goto a
	}
	o = an
	goto b
o:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		goto p
	}
	Fn2144(m, b)
	a = m.M
p:
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = Fn1132(m, aR)
	a = m.M
	return 0
v:
	Z = A << 1
	if 268435455 < uint32(Z) {
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	B = Fn2364(m, aM, A<<4)
	a = m.M
	if B == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	C = aN
	aa = B
	goto w
E:
	E = 0
	l = Fn2208(m, 7)
	a = m.M
	if l == E {
		F = E
		goto m
	}
	n = Fn3162(m, l, h)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto q
	}
	Fn2144(m, l)
	a = m.M
q:
	if n == 0 {
		F = E
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = n
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		f = n
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		f = n
		goto d
	}
	Fn2144(m, h)
	a = m.M
	f = n
	goto d
u:
	ax = Fn2163(m, c)
	a = m.M
	if !(ax <= 0) {
		return c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto r
	}
	Fn2144(m, c)
	a = m.M
r:
	if -1 < ax {
		goto a
	}
	o = G
	goto b
}
func Fn6340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, b, l, Q, aN, n, R, aO, aP, aQ, aR, aS, aT, S, o, p int32
	var aU, T, w, x, U, V, W, y, X, aV, Y, z, A, B, aW, aX int32
	var q, Z, aY, aa, f, ab, ac, ad, ae, C, af, aZ, ag, a0, D, a1 int32
	var a2, a3, a4, E, i, ah, F, ai, j, a5, d, a6, r, G, a7, a8 int32
	var aj, ak, a9, ba, H, al, am, h, an, ao, ap, bb, aq, s, bc, t int32
	var ar, as, at, e, g, bd, be, I, au, bf, k, av, u, aw, ax, ay int32
	var v, J, az, aA, aB, aC, aD, bg, K, aE, aF, L, aG, aH, bh, N int32
	var aI, aJ, bi, bj, O, aK, P, aL, c int32
	_, _, _, _ = aX, aY, ba, bj
	aM = m.G0
	b = aM - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	l = -1
	Q = 16
	aN = m.G0
	n = aN - Q
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b + Q
	R = 4
	aO = *(*int32)(unsafe.Add(a, uint32(l1+R)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+87))))
	if aP&R != 0 {
		goto p
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aR, 16924329)
	a = m.M
	S = aQ
q:
	m.G0 = n + 16
	if S == 0 {
		c = l
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if p == 20193232 {
		q = o
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if aU&536870912 != 0 {
		q = o
		goto d
	}
	T = 20193232
	w = *(*int32)(unsafe.Add(a, uint32(p+172)))
	if w != 0 {
		goto r
	}
	x = p
s:
	if x != T {
		goto t
	}
	A = 1
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = Fn4103(m, aW, 16973332, b)
	a = m.M
	c = l
a:
	m.G0 = b + 32
	return c
p:
	aS = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aT = Fn4230(m, l1, l1+16, aS, 16794326, n+12, 0)
	a = m.M
	S = aT
	goto q
v:
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = Fn1132(m, bi)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aK {
		c = -1
		goto a
	}
	P = -1
	aL = aK + P
	*(*int32)(unsafe.Add(a, uint32(O))) = aL
	if aL != 0 {
		c = P
		goto a
	}
	Fn2144(m, O)
	a = m.M
	c = P
	goto a
c:
	ay = l0 + 8
	v = *(*int32)(unsafe.Add(a, uint32(ay)))
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < az {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = az + 1
w:
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if v == 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto e
	}
	Fn2144(m, v)
	a = m.M
e:
	aC = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < aC {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = aC + 1
x:
	aD = l0 + 12
	bg = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 20198636
	K = bg & -2
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aF
	if aF != 0 {
		goto l
	}
	Fn2144(m, K)
	a = m.M
l:
	L = 0
	aG = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < aG {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = aG + 1
y:
	aH = l0 + 16
	bh = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 20198636
	N = bh & -2
	aI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aI {
		c = L
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aJ
	if aJ != 0 {
		c = L
		goto a
	}
	Fn2144(m, N)
	a = m.M
	c = L
	goto a
f:
	bd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bd != 20190240 {
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if be == 0 {
		u = g
		goto A
	}
z:
	I = Fn2362(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = I
	if I == 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		k = I
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = au + 1
	bf = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = bf
B:
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k+12))) = k + 16
	*(*int64)(unsafe.Add(a, uint32(k+4))) = 17179869184
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if av == 0 {
		goto c
	}
	u = av
A:
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto c
	}
	Fn2144(m, u)
	a = m.M
	goto c
C:
	if i == 0 {
		goto c
	}
	g = i
	goto f
j:
	if l2 == 0 {
		goto c
	}
	j = 0
	a5 = m.G0
	d = a5 - 16
	m.G0 = d
	a6 = Fn1823(m, l2, 16961615, d+12)
	a = m.M
	if a6 < j {
		e = j
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r == 0 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if G == 20193232 {
		h = r
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G+84)))
	if a7&536870912 != 0 {
		h = r
		goto g
	}
	a8 = Fn2627(m, G, 20193232)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a8 != 0 {
		h = aj
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	ak = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = Fn4103(m, a9, 16973229, d)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		e = ak
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = am
	if am == 0 {
		at = H
		goto m
	}
	e = ak
b:
	m.G0 = d + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e != 0 {
		g = e
		goto f
	}
	c = l
	goto a
d:
	Z = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if Z == 20193232 {
		goto E
	}
	aY = Fn2627(m, Z, 20193232)
	a = m.M
E:
	aa = 0
	f = Fn1844(m, q, aa)
	a = m.M
	if f == aa {
		goto F
	}
	ab = *(*int32)(unsafe.Add(a, _consts[18]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+3836)))
	ad = ac + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	C = f + -8
	*(*int32)(unsafe.Add(a, uint32(ae))) = C
	af = f + -4
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae | aZ&3
	ag = ab + 3824
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = C
F:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		c = l
		goto a
	}
	if l2 == 0 {
		g = f
		goto f
	}
	if f == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if l2 == 0 {
		goto G
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D+84)))
	if a1&536870912 != 0 {
		goto H
	}
G:
	if D == 20193232 {
		goto I
	}
	a2 = Fn2627(m, D, 20193232)
	a = m.M
	if a2 == 0 {
		goto n
	}
I:
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, a3, 16792923)
	a = m.M
	E = -1
o:
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if -1 < E {
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		c = -1
		goto a
	}
	F = -1
	ai = ah + F
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		c = F
		goto a
	}
	Fn2144(m, i)
	a = m.M
	c = F
	goto a
h:
	A = z
	goto k
r:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if W < 1 {
		z = V
		goto h
	}
	y = w + 16
	X = W
J:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if aV == T {
		goto K
	}
	Y = X + -1
	if Y == 0 {
		z = V
		goto h
	}
	y = y + 4
	X = Y
	goto J
L:
	z = 0
	goto h
t:
	U = *(*int32)(unsafe.Add(a, uint32(x+128)))
	if U != 0 {
		x = U
		goto s
	}
	goto L
K:
	A = 1
	goto k
u:
	if B == 0 {
		goto j
	}
	q = B
	goto d
H:
	a4 = Fn1825(m, f, l2, 1, 0)
	a = m.M
	E = a4
	goto o
n:
	Fn4147(m, 16960634, 4369)
	a = m.M
	E = -1
	goto o
m:
	Fn2144(m, at)
	a = m.M
	e = 0
	goto b
i:
	if s == 0 {
		e = j
		goto b
	}
	bc = Fn1840(m, s, l2)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bc <= -1 {
		goto M
	}
	e = t
	goto b
D:
	aq = Fn1776(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	s = aq
	goto i
g:
	an = Fn1847(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		s = an
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto N
	}
	Fn2144(m, h)
	a = m.M
N:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = bb
	goto i
M:
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		e = j
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		e = j
		goto b
	}
	at = t
	goto m
}
func Fn6382(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, af, ag, ah, r, b, s, t, u, c, v, w, x, d, y int32
	var z, A, e, B, C, D, f, E, F, G, g, H, I, J, h, K int32
	var L, N, i, O, P, Q, j, R, S, T, k, U, V, W, l, X int32
	var Y, Z, n, aa, ab, ac, o, ad, ae int32
	p = l0 + 8
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		af = *(*int32)(unsafe.Add(a, uint32(l0+60)))
		ag = *(*int32)(unsafe.Add(a, uint32(af+72)))
		ah = *(*int32)(unsafe.Add(a, uint32(ag+44)))
		m.T0[ah].(func(*base.Module, int32))(m, q)
		a = m.M
	}
	r = l0 + 64
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = 0
		s = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = t
			if t != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	u = l0 + 56
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = w
			if w != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	x = l0 + 48
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = z
			if z != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	A = l0 + 44
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(A))) = 0
		B = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = C
			if C != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	D = l0 + 40
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(D))) = 0
		E = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = F
			if F != 0 {
			} else {
				Fn2144(m, f)
				a = m.M
			}
		}
	}
	G = l0 + 36
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(G))) = 0
		H = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = I
			if I != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	J = l0 + 32
	h = *(*int32)(unsafe.Add(a, uint32(J)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(J))) = 0
		K = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = L
			if L != 0 {
			} else {
				Fn2144(m, h)
				a = m.M
			}
		}
	}
	N = l0 + 24
	i = *(*int32)(unsafe.Add(a, uint32(N)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(N))) = 0
		O = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < O {
		} else {
			P = O + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = P
			if P != 0 {
			} else {
				Fn2144(m, i)
				a = m.M
			}
		}
	}
	Q = l0 + 28
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(Q))) = 0
		R = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < R {
		} else {
			S = R + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = S
			if S != 0 {
			} else {
				Fn2144(m, j)
				a = m.M
			}
		}
	}
	T = l0 + 52
	k = *(*int32)(unsafe.Add(a, uint32(T)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(T))) = 0
		U = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < U {
		} else {
			V = U + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = V
			if V != 0 {
			} else {
				Fn2144(m, k)
				a = m.M
			}
		}
	}
	W = l0 + 12
	l = *(*int32)(unsafe.Add(a, uint32(W)))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(W))) = 0
		X = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < X {
		} else {
			Y = X + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = Y
			if Y != 0 {
			} else {
				Fn2144(m, l)
				a = m.M
			}
		}
	}
	Z = l0 + 16
	n = *(*int32)(unsafe.Add(a, uint32(Z)))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(Z))) = 0
		aa = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < aa {
		} else {
			ab = aa + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = ab
			if ab != 0 {
			} else {
				Fn2144(m, n)
				a = m.M
			}
		}
	}
	ac = l0 + 20
	o = *(*int32)(unsafe.Add(a, uint32(ac)))
	if o == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ac))) = 0
		ad = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < ad {
		} else {
			ae = ad + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = ae
			if ae != 0 {
			} else {
				Fn2144(m, o)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, b, k, i, l, n, y, z, A, o, B, al, C, p, q, D int32
	var r, E, F, G, H, e, f, I, am, an, ao, g, J, K, L, N int32
	var O, P, Q, R, j, S, s, T, U, c, V, W, X, t, Y, Z int32
	var ap, aa, ab, ac, aq, ar, as, h, ad, ae, af, ag, ah, u, v, ai int32
	var aj, w, x, d int32
	ak = m.G0
	b = ak - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k == i {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if l != 0 {
		goto l
	}
	n = k
m:
	if n != i {
		goto n
	}
	q = 1
f:
	if q == 0 {
		goto g
	}
k:
	D = l1 + 80
	r = *(*int32)(unsafe.Add(a, uint32(D)))
	if r == 0 {
		goto g
	}
	E = l1 + 84
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = r
	*(*int32)(unsafe.Add(a, uint32(r+4))) = F
	G = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = G
	*(*int32)(unsafe.Add(a, uint32(E))) = G
g:
	H = l1 + 12
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	if e == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(H))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	am = Fn873(m, 20285736, b, -2147483645, 0)
	a = m.M
	g = am
p:
	if g == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
b:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
i:
	if f == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	if g != 0 {
		goto h
	}
	Q = -1
	R = l1 + 20
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	if j == 0 {
		d = Q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		d = Q
		goto a
	}
	s = -1
	T = S + s
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T == 0 {
		w = s
		x = j
		goto d
	}
	d = s
a:
	m.G0 = b + 16
	return d
e:
	q = p
	goto f
l:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if A < 1 {
		p = z
		goto e
	}
	o = l + 16
	B = A
q:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if al == i {
		goto r
	}
	C = B + -1
	if C == 0 {
		p = z
		goto e
	}
	o = o + 4
	B = C
	goto q
s:
	p = base.B2i32(i == 20217688)
	goto e
n:
	y = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if y != 0 {
		n = y
		goto m
	}
	goto s
r:
	q = 1
	goto f
d:
	Fn2144(m, x)
	a = m.M
	d = w
	goto a
h:
	U = l1 + 20
	c = *(*int32)(unsafe.Add(a, uint32(U)))
	if c != 0 {
		goto t
	}
	d = 0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	an = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ao = Fn873(m, 20285736, b, -2147483645, an)
	a = m.M
	g = ao
	goto p
t:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	W = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if W < 1 {
		goto u
	}
	X = 20285736
	t = 0
	Y = W
v:
	Z = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aa = *(*int32)(unsafe.Add(a, uint32(ap+t)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+20)))
	if ac != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aq = Fn873(m, X, b, -2147483645, 0)
	a = m.M
	h = aq
x:
	if h == 0 {
		goto y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto j
	}
	Fn2144(m, h)
	a = m.M
j:
	af = Y + -1
	if af != 0 {
		t = t + 4
		Y = af
		goto v
	}
u:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		d = V
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	u = 0
	if ah == u {
		w = u
		x = c
		goto d
	}
	d = u
	goto a
y:
	v = -1
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		d = v
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		d = v
		goto a
	}
	w = v
	x = c
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	ar = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	as = Fn873(m, X, b, -2147483645, ar)
	a = m.M
	h = as
	goto x
}
func Fn6954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var e, f, h, j, k, l, g, n, I, b, v, J, K, L, w, N int32
	var O, P, x, Q, y, R, S, i, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, o, z, p, q, A, B int32
	var C, r, D, al, E, s, t, am, an, ao, ap, aq, ar, c, u, as int32
	var F, at, au, G, H, d int32
	_, _, _, _, _, _, _, _, _ = L, P, V, Y, ab, ae, ah, ak, aq
	e = l0
	f = l1
	h = l2
	j = l3
	k = l4
	l = l5
	g = l6
	n = l8
	I = m.G0
	b = I - 144
	m.G0 = b
	v = -10000
	if uint32(v) < uint32(e+v) {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 42945377992705
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = Fn4103(m, K, 16956848, b)
	a = m.M
	d = J
a:
	m.G0 = b + 144
	return d
g:
	w = -13
	if !(uint32(w) < uint32(f+w)) {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[6]))
		P = Fn4103(m, O, 16956879, b+16)
		a = m.M
		d = N
		goto a
	}
	if f != 2 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	x = e & 65535
	Q = base.I32_rem_u_s(x, int32(400))
	y = 29
	R = base.I32_rem_u_s(x, int32(100))
	if R != 0 {
		i = y
		goto d
	}
	if Q == 0 {
		i = y
		goto d
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[118])))
	i = S
d:
	if h < 1 {
		goto h
	}
	if h <= i {
		goto i
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	V = Fn4103(m, U, 16898352, b+32)
	a = m.M
	d = T
	goto a
i:
	if !(uint32(j) < 24) {
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
		W = 0
		X = *(*int32)(unsafe.Add(a, _consts[6]))
		Y = Fn4103(m, X, 16898287, b+48)
		a = m.M
		d = W
		goto a
	}
	if !(uint32(k) < 60) {
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
		Z = 0
		aa = *(*int32)(unsafe.Add(a, _consts[6]))
		ab = Fn4103(m, aa, 16898223, b+64)
		a = m.M
		d = Z
		goto a
	}
	if !(uint32(l) < 60) {
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
		ac = 0
		ad = *(*int32)(unsafe.Add(a, _consts[6]))
		ae = Fn4103(m, ad, 16898255, b+80)
		a = m.M
		d = ac
		goto a
	}
	if !(uint32(g) < 1000000) {
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
		af = 0
		ag = *(*int32)(unsafe.Add(a, _consts[6]))
		ah = Fn4103(m, ag, 16898182, b+96)
		a = m.M
		d = af
		goto a
	}
	if !(uint32(n) < 2) {
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
		ai = 0
		aj = *(*int32)(unsafe.Add(a, _consts[6]))
		ak = Fn4103(m, aj, 16898317, b+112)
		a = m.M
		d = ai
		goto a
	}
	if l7 == 20198636 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	if o == 20474464 {
		goto e
	}
	z = 20474464
	p = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if p != 0 {
		goto j
	}
	q = o
k:
	if q != z {
		goto l
	}
	t = 1
f:
	if t == 0 {
		am = *(*int32)(unsafe.Add(a, uint32(l7+4)))
		an = *(*int32)(unsafe.Add(a, uint32(am+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
		ao = 0
		ap = *(*int32)(unsafe.Add(a, _consts[0]))
		aq = Fn4103(m, ap, 17046881, b+128)
		a = m.M
		d = ao
		goto a
	}
e:
	ar = *(*int32)(unsafe.Add(a, uint32(l9+152)))
	c = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, l9, base.B2i32(l7 != 20198636))
	a = m.M
	if c != 0 {
		goto m
	}
	d = 0
	goto a
b:
	t = s
	goto f
j:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if C < 1 {
		s = B
		goto b
	}
	r = p + 16
	D = C
n:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == z {
		goto o
	}
	E = D + -1
	if E == 0 {
		s = B
		goto b
	}
	r = r + 4
	D = E
	goto n
p:
	s = 0
	goto b
l:
	A = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if A != 0 {
		q = A
		goto k
	}
	goto p
o:
	t = 1
	goto f
m:
	*(*uint8)(unsafe.Add(a, uint32(c+22))) = uint8(g)
	u = 8
	as = int32(uint32(g) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c+21))) = uint8(as)
	F = 16
	at = int32(uint32(g) >> (uint(F) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c+20))) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(c+19))) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c+18))) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c+17))) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c+F))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c+15))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c+14))) = uint8(e)
	au = int32(uint32(e) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c+13))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(c+u))) = -1
	G = 20198636
	*(*uint8)(unsafe.Add(a, uint32(c+12))) = uint8(base.B2i32(l7 != G))
	if l7 == G {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < H {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = H + 1
r:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l7
q:
	*(*uint8)(unsafe.Add(a, uint32(c+23))) = uint8(n)
	d = c
	goto a
}
func Fn7190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, n, J, aK, o, aL, q, aM, K, L, r, N, O, aN, s, aO int32
	var P, aP, aQ, aR, aS, t, u, Q, j, v, w, R, S, T, x, U int32
	var aT, V, y, z, aU, k, A, B, C, W, X, Y, D, Z, aV, aa int32
	var E, F, ab, ac, ad, l, f, b, ae, aW, af, aX, ag, G, g, d int32
	var ah, H, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, p, at, au int32
	var av, aw, ax, ay, az, h, e, i, aA, aB, aY, aC, aZ, aD, c, aE int32
	var aF, aG, aH, aI, aJ int32
	_ = aS
	I = l0 + 4
	n = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 20480516
	aK = m.G0
	o = aK - 16
	m.G0 = o
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(n+85))))
	if aL&2 == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(n+448)))
	if q == 0 {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q+44)))
	if aM == J {
		t = q
		goto g
	}
t:
	K = *(*int32)(unsafe.Add(a, uint32(n+172)))
	L = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if L < 2 {
		goto f
	}
	r = K + 20
	N = L + -1
u:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(O+85))))
	if aN&2 == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(O+448)))
	if s == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s+44)))
	if aO == J {
		t = s
		goto g
	}
h:
	P = N + -1
	if P != 0 {
		r = r + 4
		N = P
		goto u
	}
f:
	aP = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = Fn4103(m, aR, 16923199, o)
	a = m.M
	t = aQ
g:
	m.G0 = o + 16
	u = *(*int32)(unsafe.Add(a, uint32(I)))
	Q = *(*int32)(unsafe.Add(a, uint32(t+12)))
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	if u == j {
		k = j
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(u+172)))
	if v != 0 {
		goto v
	}
	w = u
w:
	if w != j {
		goto x
	}
	z = 1
j:
	if z != 0 {
		goto y
	}
	return 20199428
i:
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if A == k {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(A+172)))
	if B != 0 {
		goto z
	}
	C = A
A:
	if C != k {
		goto B
	}
	F = 1
l:
	if F != 0 {
		goto k
	}
	return 20199428
y:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	k = aU
	goto i
c:
	z = y
	goto j
v:
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if T < 1 {
		y = S
		goto c
	}
	x = v + 16
	U = T
C:
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if aT == j {
		goto D
	}
	V = U + -1
	if V == 0 {
		y = S
		goto c
	}
	x = x + 4
	U = V
	goto C
E:
	y = base.B2i32(j == 20217688)
	goto c
x:
	R = *(*int32)(unsafe.Add(a, uint32(w+128)))
	if R != 0 {
		w = R
		goto w
	}
	goto E
D:
	z = 1
	goto j
k:
	ab = 8
	ac = *(*int32)(unsafe.Add(a, uint32(l1+ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0+ab)))
	switch l2 + -2 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
m:
	l = Fn571(m, l0)
	a = m.M
	if l != 0 {
		goto H
	}
	return 0
d:
	F = E
	goto l
z:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if Y < 1 {
		E = X
		goto d
	}
	D = B + 16
	Z = Y
I:
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if aV == k {
		goto J
	}
	aa = Z + -1
	if aa == 0 {
		E = X
		goto d
	}
	D = D + 4
	Z = aa
	goto I
K:
	E = base.B2i32(k == 20217688)
	goto d
B:
	W = *(*int32)(unsafe.Add(a, uint32(C+128)))
	if W != 0 {
		C = W
		goto A
	}
	goto K
J:
	F = 1
	goto l
G:
	if l0 != l1 {
		goto L
	}
	return 20150632
F:
	if l0 == l1 {
		return 20150616
	}
	if ad == ac {
		goto m
	}
	return 20150632
L:
	if ad == ac {
		goto m
	}
	return 20150616
H:
	f = Fn571(m, l1)
	a = m.M
	if f != 0 {
		goto n
	}
	c = -1
a:
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto o
	}
	Fn2144(m, l)
	a = m.M
o:
	if f == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
e:
	if c != 0 {
		goto M
	}
	aI = 20150632
N:
	if c == 1 {
		goto O
	}
	aJ = aI
P:
	return aJ
n:
	b = Fn572(m, l)
	a = m.M
	if b != 0 {
		goto Q
	}
	ae = 0
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*int32)(unsafe.Add(a, uint32(aW+88)))
	if af == ae {
		ag = ae
		goto R
	}
	aX = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = aX
R:
	if ag == 0 {
		goto S
	}
	c = -1
	goto a
b:
	aA = -1
	aB = 0
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = *(*int32)(unsafe.Add(a, uint32(aY+88)))
	if aC == aB {
		aD = aB
		goto T
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	aD = aZ
T:
	if aD != 0 {
		c = aA
		goto a
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto Z
	default:
		c = aA
		goto a
	}
p:
	Fn2144(m, ax)
	a = m.M
	h = base.B2i32(b == 0)
	e = ay
	i = az
	goto b
aa:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if au <= 1073741823 {
		goto ab
	}
	h = G
	e = g
	i = 0
	goto b
ac:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq <= 1073741823 {
		goto ad
	}
	ar = 0
	h = ar
	e = ar
	i = 1
	goto b
ae:
	c = -1
	goto a
Q:
	d = Fn572(m, f)
	a = m.M
	if d == 0 {
		goto ac
	}
	ah = Fn2162(m, b, d, 2)
	a = m.M
	if ah != 0 {
		goto af
	}
	H = Fn2162(m, b, d, l2)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		goto q
	}
	Fn2144(m, b)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		c = H
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		c = H
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = H
	goto a
S:
	G = 1
	g = Fn572(m, f)
	a = m.M
	if g != 0 {
		goto aa
	}
	h = G
	e = 0
	i = 1
	goto b
af:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto r
	}
	Fn2144(m, b)
	a = m.M
r:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto s
	}
	Fn2144(m, d)
	a = m.M
s:
	if 0 <= ah {
		goto n
	}
	goto ae
ad:
	as = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	p = 0
	at = 1
	if as == p {
		ax = b
		ay = p
		az = at
		goto p
	}
	h = p
	e = p
	i = at
	goto b
ab:
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	aw = 0
	if av != 0 {
		h = G
		e = g
		i = aw
		goto b
	}
	ax = g
	ay = g
	az = aw
	goto p
Z:
	c = i
	goto a
Y:
	c = base.B2i32(b != 0)
	goto a
X:
	c = base.B2i32(b != e)
	goto a
W:
	c = base.B2i32(b == e)
	goto a
V:
	c = h
	goto a
U:
	c = base.B2i32(e != 0)
	goto a
M:
	aI = 0
	goto N
O:
	aJ = 20150616
	goto P
}
func Fn7409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aV, g, h, N, O, aW, P, aX, aY, Q, aZ, a0, R, a1, a2, l int32
	var A, S, T, n, U, a3, a4, a5, a6, a7, a8, a9, V, ba, bb, bc int32
	var i, bd, be, bf, bg, bh, bi, bj, W, X, Y, bk, bl, Z, aa, bm int32
	var ab, B, ac, bn, C, bo, bp, bq, D, br, bs, ad, bt, j, bu, ae int32
	var af, E, bv, ag, F, bw, bx, o, G, by, ah, ai, aj, bz, b, ak int32
	var al, bA, bB, bC, d, e, p, am, an, bD, q, ao, ap, aq, ar, bE int32
	var as, at, bF, bG, bH, bI, au, av, aw, bJ, ax, ay, bK, k, bL, r int32
	var bM, az, aA, bN, bO, bP, aB, bQ, aC, t, aD, aE, u, aF, H, v int32
	var bR, aG, c int32
	var aH, bS, bT, aI, aJ, aK, aL, aM, aN, I, aO, bU, bV, aP, J, bW int64
	var aQ, bX, aR, bY, aS, aT, bZ, w, s, x, K, f, aU, y, L, z int64
	_, _, _, _, _, _ = bh, bk, br, bH, bP, bR
	aV = m.G0
	g = aV - 16
	m.G0 = g
	if l2 == 0 {
		goto j
	}
	if 1 < uint32(l3) {
		goto j
	}
	if l4 == 0 {
		O = l2
		goto v
	}
j:
	h = 0
	N = Fn4244(m, l2, l3, h, l4, 20486112, h, 1, h, h, g+4)
	a = m.M
	if N == h {
		c = h
		goto a
	}
	O = N
v:
	if 1 <= l3 {
		goto w
	}
	P = 20198636
x:
	aX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < aX {
		goto y
	}
	aY = 0
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aZ == aY {
		goto z
	}
	Fn4116(m, Q, 16954067)
	a = m.M
	c = 0
a:
	m.G0 = g + 16
	return c
w:
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aW
	goto x
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if a0 == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if a1 == 0 {
		goto B
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(R+8)))
	n = int32(uint32(a2) >> 31)
f:
	U = 0
	if n < U {
		c = U
		goto a
	}
	if n == 0 {
		goto k
	}
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if a3 == 0 {
		goto l
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if aH == -1 {
		goto l
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	if base.I32_wrap_i64(aH-bS) != 0 {
		goto k
	}
l:
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, a5, 16925825)
	a = m.M
	c = a4
	goto a
z:
	Fn4116(m, Q, 16801249)
	a = m.M
	c = 0
	goto a
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if a6 != 0 {
		goto C
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	Fn4116(m, a9, 16915039)
	a = m.M
	c = 0
	goto a
B:
	l = Fn2167(m, R, 20286236)
	a = m.M
	if l == 0 {
		c = 0
		goto a
	}
	A = Fn2163(m, l)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		n = A
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		n = A
		goto f
	}
	Fn2144(m, l)
	a = m.M
	n = A
	goto f
C:
	V = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	bT = Fn4870(m, 0)
	a = m.M
	bb = Fn4595(m, ba, bT, 0)
	a = m.M
	if bb != 0 {
		goto D
	}
	bc = m.G0
	i = bc - 32
	m.G0 = i
	bd = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	be = Fn5115(m)
	a = m.M
	if bd != be {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l0
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[2]))
	bh = Fn4103(m, bg, 16983070, i)
	a = m.M
	B = bf
m:
	m.G0 = i + 32
	if B == 0 {
		c = 0
		goto a
	}
D:
	ac = l0 + 100
	bn = m.G0
	C = bn - 16
	m.G0 = C
	bo = *(*int32)(unsafe.Add(a, _consts[119]))
	if bo != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = 1
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if bp != 0 {
		goto F
	}
	bq = 1
	*(*uint8)(unsafe.Add(a, _consts[120])) = uint8(bq)
F:
	D = 20244208
	br = Fn12477(m, D)
	a = m.M
	bs = Fn12478(m, D, 20130272)
	a = m.M
	if bs != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = D
n:
	ad = Fn12488(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ad
	m.G0 = C + 16
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	bt = m.G0
	j = bt - 16
	m.G0 = j
	bu = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if bu == 0 {
		goto d
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if aI == -1 {
		goto d
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	if aJ == aI {
		goto d
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	aL = 0
	ae = l0 + 64
	aM = *(*int64)(unsafe.Add(a, uint32(ae)))
	if aM < aL {
		goto G
	}
	aN = aM - aK
H:
	I = aK - aJ + aN
	if I == 0 {
		goto o
	}
	aO = 0
	bU = Fn7388(m, l0, aO-I, 1)
	a = m.M
	if aO <= bU {
		goto I
	}
	b = 0
b:
	m.G0 = j + 16
	if b == 0 {
		u = V
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al != 0 {
		goto p
	}
	Fn2144(m, b)
	a = m.M
p:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if bA == 0 {
		goto J
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if bX != -1 {
		goto K
	}
	aR = 0
	bB = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if bB == 0 {
		w = aR
		goto h
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if bY == -1 {
		w = aR
		goto h
	}
K:
	aS = 0
	aT = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	if aT < aS {
		w = aS
		goto h
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	w = bZ - aT
h:
	bC = m.G0
	d = bC - 32
	m.G0 = d
	s = -1
	e = Fn1669(m, w)
	a = m.M
	if e == 0 {
		f = s
		goto c
	}
	p = Fn1648(m, 1)
	a = m.M
	if p != 0 {
		goto L
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		f = s
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		f = s
		goto c
	}
	Fn2144(m, e)
	a = m.M
	f = s
c:
	m.G0 = d + 32
	aU = -1
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = aU
	if f == aU {
		u = V
		goto g
	}
J:
	bI = 0
	au = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, _consts[17])) = av
	if av != 0 {
		goto q
	}
	Fn2144(m, 20198636)
	a = m.M
q:
	aw = 8
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+aw)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bJ
	ax = 0
	ay = Fn873(m, 20301188, g+aw, -2147483646, ax)
	a = m.M
	if ay == ax {
		u = bI
		goto g
	}
	bK = m.G0
	k = bK - 16
	m.G0 = k
	bL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bL
	r = Fn873(m, 20300532, k+12, -2147483647, 0)
	a = m.M
	if r != 0 {
		goto M
	}
	z = -1
i:
	m.G0 = k + 16
	if z != -1 {
		goto e
	}
	aB = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = bQ + 88
	t = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	if t == aB {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto e
	}
	Fn2144(m, t)
	a = m.M
e:
	u = ay
g:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = aF
	H = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bR = base.B2i32(v == 1)
	if v == 1 {
		goto N
	}
	aG = v
O:
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(aG)
	if v == 1 {
		goto P
	}
	Fn4611(m, H)
	a = m.M
P:
	c = u
	goto a
E:
	bi = *(*int32)(unsafe.Add(a, _consts[18]))
	bj = Fn4735(m, bi)
	a = m.M
	W = Fn4272(m)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if bj == 0 {
		Y = 1
		bk = Fn5125(m, X, Y)
		a = m.M
		Fn4273(m, W)
		a = m.M
		B = Y
		goto m
	}
	bl = Fn5123(m, X, 1000000, 0)
	a = m.M
	Fn4273(m, W)
	a = m.M
	Z = 1
	if bl == Z {
		B = Z
		goto m
	}
	aa = Fn2154(m, l0)
	a = m.M
	if aa == 0 {
		ab = 16998440
		goto Q
	}
	bm = Fn3115(m, aa)
	a = m.M
	ab = bm
Q:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ab
	Fn4738(m, 16782082, 16846685, i+16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	b = 20198636
	goto b
o:
	E = l0 + 80
R:
	aP = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	J = *(*int64)(unsafe.Add(a, uint32(E)))
	if aP <= J {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ag = Fn7389(m, l0, bv+base.I32_wrap_i64(J), base.I32_wrap_i64(aP-J))
	a = m.M
	switch ag + 2 {
	case 0:
		goto S
	case 1:
		b = 0
		goto b
	default:
	}
	bW = *(*int64)(unsafe.Add(a, uint32(E)))
	aQ = bW + base.I64_extend_i32_u(ag)
	*(*int64)(unsafe.Add(a, uint32(ae))) = aQ
	*(*int64)(unsafe.Add(a, uint32(E))) = aQ
	aj = 0
	bz = Fn6923(m)
	a = m.M
	if aj <= bz {
		goto R
	}
	b = aj
	goto b
G:
	aN = aL
	goto H
I:
	af = l0 + 64
	bV = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(af))) = bV - I
	goto o
S:
	Fn4127(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 16904159
	F = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = F
	bw = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	bx = *(*int32)(unsafe.Add(a, _consts[122]))
	o = Fn867(m, bx, 16876901, j)
	a = m.M
	if o == F {
		b = F
		goto b
	}
	G = 0
	by = *(*int32)(unsafe.Add(a, _consts[122]))
	Fn4111(m, by, o)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		b = G
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		b = G
		goto b
	}
	Fn2144(m, o)
	a = m.M
	b = G
	goto b
L:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	q = Fn874(m, bD, 20298564, d+16)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto r
	}
	Fn2144(m, e)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto s
	}
	Fn2144(m, p)
	a = m.M
s:
	if q == 0 {
		f = s
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, _consts[6]))
	x = Fn7260(m, q, bE)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto t
	}
	Fn2144(m, q)
	a = m.M
t:
	K = -1
	if K < x {
		goto T
	}
	bF = Fn4117(m)
	a = m.M
	if bF != 0 {
		f = K
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	bG = *(*int32)(unsafe.Add(a, _consts[123]))
	bH = Fn4103(m, bG, 16945270, d)
	a = m.M
	f = K
	goto c
T:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = x
	f = x
	goto c
M:
	bM = *(*int32)(unsafe.Add(a, _consts[6]))
	y = Fn7260(m, r, bM)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto u
	}
	Fn2144(m, r)
	a = m.M
u:
	L = -1
	if L < y {
		goto U
	}
	bN = Fn4117(m)
	a = m.M
	if bN != 0 {
		z = L
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = y
	bO = *(*int32)(unsafe.Add(a, _consts[123]))
	bP = Fn4103(m, bO, 16945270, k)
	a = m.M
	z = L
	goto i
U:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = y
	z = y
	goto i
N:
	aG = aF
	goto O
}
func Fn7611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var av, f, J, j, K, L, p, aw, k, ax, ay, az, aA, aB, aC, N int32
	var l, O, P, q, aD, Q, r, R, aE, aF, aG, s, e, c, g, aH int32
	var aI, aJ, aK, n, o, aL, aM, S, T, t, h, U, V, W, X, Y int32
	var u, Z, aN, aa, aO, b, ab, v, w, x, ac, aP, ad, y, ae, af int32
	var ag, ah, z, ai, aj, A, ak, B, C, D, E, al, am, F, an, ao int32
	var ap, G, aq, H, ar, as, aQ, i, I, at, au, d int32
	var aR int64
	_ = aI
	av = m.G0
	f = av - 32
	m.G0 = f
	J = 1
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = J
	if l2 == 0 {
		r = J
		goto d
	}
	j = 0
	aR = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aR
	K = 20309452
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 28
	L = 16
	p = f + L
	aw = m.G0
	k = aw - L
	m.G0 = k
	ax = *(*int32)(unsafe.Add(a, _consts[125]))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+87))))
	if ay&4 == 0 {
		goto b
	}
	if l2 == 0 {
		goto k
	}
	if p == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+84)))
	if aA&536870912 == 0 {
		goto b
	}
l:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f
	aB = *(*int32)(unsafe.Add(a, _consts[126]))
	aC = Fn4235(m, 20309468, aB, l2, 0, 16798065, p, k+12)
	a = m.M
	N = aC
m:
	m.G0 = k + 16
	l = *(*int32)(unsafe.Add(a, _consts[127]))
	if N != 0 {
		goto n
	}
	if 1073741823 < l {
		d = j
		goto a
	}
	O = l + -1
	*(*int32)(unsafe.Add(a, _consts[127])) = O
	if O != 0 {
		d = j
		goto a
	}
	Fn2144(m, K)
	a = m.M
	d = j
a:
	m.G0 = f + 32
	return d
e:
	c = e * s
	if 536870911 < uint32(c) {
		goto o
	}
	g = Fn2362(m, c<<2)
	a = m.M
	if g != 0 {
		goto p
	}
o:
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = Fn1132(m, aH)
	a = m.M
	d = 0
	goto a
d:
	R = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aE = base.I32_div_u_s(int32(536870911), r)
	if uint32(R) <= uint32(aE) {
		s = r
		e = R
		goto e
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aG, 16928913)
	a = m.M
	d = aF
	goto a
b:
	Fn4147(m, 16961155, 1435)
	a = m.M
	N = 0
	goto m
k:
	if p != 0 {
		goto l
	}
	goto b
n:
	if 1073741823 < l {
		goto f
	}
	P = l + -1
	*(*int32)(unsafe.Add(a, _consts[127])) = P
	if P != 0 {
		goto f
	}
	Fn2144(m, K)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if !(-1 < q) {
		aD = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, aD, 16908581)
		a = m.M
		d = j
		goto a
	}
	if q != 0 {
		r = q
		goto d
	}
	Q = 0
	s = Q
	e = Q
	goto e
p:
	if c != 0 {
		goto q
	}
	b = 20309452
c:
	if b == 0 {
		goto r
	}
	if e == 0 {
		goto s
	}
	ab = 16
	v = g
	w = l1 + ab
	x = b + ab
	ac = e
t:
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	ad = Fn570(m, aP)
	a = m.M
	if ad == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = ad
	y = 4
	ae = ac + -1
	if ae != 0 {
		v = v + y
		w = w + y
		x = x + y
		ac = ae
		goto t
	}
s:
	if c <= e {
		goto h
	}
	af = 1
	ag = e * (af - s)
	if ag&af == 0 {
		A = e
		goto u
	}
	ah = b + 16
	z = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ai {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ai + 1
v:
	aj = e << 2
	*(*int32)(unsafe.Add(a, uint32(g+aj))) = 0
	*(*int32)(unsafe.Add(a, uint32(ah+aj))) = z
	A = e + 1
u:
	if ag == -1 {
		goto h
	}
	ak = 2
	B = A << (uint(ak) % 32)
	C = g
	D = b
	E = b - e<<(uint(ak)%32)
	al = c - A
w:
	am = E + B
	F = *(*int32)(unsafe.Add(a, uint32(am+16)))
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < an {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = an + 1
x:
	ao = D + B
	*(*int32)(unsafe.Add(a, uint32(ao+16))) = F
	ap = C + B
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	G = *(*int32)(unsafe.Add(a, uint32(am+20)))
	aq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aq {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aq + 1
y:
	*(*int32)(unsafe.Add(a, uint32(ap+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(ao+20))) = G
	H = 8
	ar = al + -2
	if ar != 0 {
		C = C + H
		D = D + H
		E = E + H
		al = ar
		goto w
	}
h:
	as = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	i = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, l0, as)
	a = m.M
	if i == as {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(i+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+12))) = g
	*(*int32)(unsafe.Add(a, uint32(i+8))) = b
	d = i
	goto a
r:
	Fn2365(m, g)
	a = m.M
	d = 0
	goto a
q:
	if !(-1 < c) {
		Fn4147(m, 16960884, 40)
		a = m.M
		b = 0
		goto c
	}
	if 20 < uint32(c) {
		goto z
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[18]))
	n = aK + c<<3
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128])))
	if o == aJ {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129]))) = aM + -1
	Fn2197(m, o)
	a = m.M
	t = o
A:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = -1
	h = t
B:
	U = c << 2
	if U == 0 {
		goto C
	}
	base.MemoryFill(m, h+16, int32(0), U)
C:
	V = *(*int32)(unsafe.Add(a, _consts[18]))
	W = *(*int32)(unsafe.Add(a, uint32(V+3836)))
	X = W + 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	u = h + -8
	*(*int32)(unsafe.Add(a, uint32(Y))) = u
	Z = h + -4
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y | aN&3
	aa = V + 3824
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	*(*int32)(unsafe.Add(a, uint32(X))) = u
	b = h
	goto c
j:
	b = 0
	goto c
D:
	T = Fn4137(m)
	a = m.M
	if T != 0 {
		h = T
		goto B
	}
	goto j
i:
	S = Fn4222(m, 20216096, c)
	a = m.M
	if S != 0 {
		t = S
		goto A
	}
	goto j
z:
	if 536870907 < uint32(c) {
		goto D
	}
	goto i
g:
	Fn2365(m, g)
	a = m.M
	I = 0
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		d = I
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		d = I
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = I
	goto a
}
func Fn7806(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, ah, d, ai, j, aj, ak, al, am, an, h, f, ao, k, ap, aq int32
	var ar, as, at, i, l, e, n, b, au, o, p, q, r, av, s, t int32
	var u, aw, v, w, x, y, ax, z, A, B, C, ay, D, E, F, G int32
	var az, H, I, J, K, aA, aB, L, N, O, P, aC, Q, R, S, T int32
	var aD, U, V, W, X, Y, aE, aF, Z, aa, ab, ac, aG, ad, ae, af int32
	var ag, c int32
	_, _ = an, at
	g = 0
	ah = m.G0
	d = ah - 32
	m.G0 = d
	ai = Fn2608(m, l0)
	a = m.M
	j = Fn1801(m, ai, 20294820)
	a = m.M
	if j != 0 {
		goto d
	}
	aj = Fn4117(m)
	a = m.M
	if aj != 0 {
		b = 0
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 20294820
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	an = Fn4103(m, am, 16858998, d)
	a = m.M
	b = al
b:
	m.G0 = d + 32
	if b == 0 {
		c = g
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	o = Fn1648(m, au+1900)
	a = m.M
	if o != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		c = g
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		c = g
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
a:
	return c
d:
	h = 0
	f = Fn1656(m, j)
	a = m.M
	if f < h {
		b = h
		goto b
	}
	ao = Fn2608(m, l0)
	a = m.M
	k = Fn1801(m, ao, 20294852)
	a = m.M
	if k != 0 {
		goto f
	}
	ap = Fn4117(m)
	a = m.M
	if ap != 0 {
		b = h
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 20294852
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aq
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	at = Fn4103(m, as, 16858998, d+16)
	a = m.M
	b = ar
	goto b
f:
	i = 0
	l = Fn1656(m, k)
	a = m.M
	if l < i {
		b = i
		goto b
	}
	e = Fn4222(m, l0, f)
	a = m.M
	if e == 0 {
		b = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	if f == 0 {
		goto c
	}
	n = f << 2
	if n == 0 {
		goto c
	}
	base.MemoryFill(m, e+16, int32(0), n)
c:
	b = e
	goto b
e:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = o
	av = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	s = Fn1648(m, av+1)
	a = m.M
	if s != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		c = r
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		c = r
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = s
	aw = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	v = Fn1648(m, aw)
	a = m.M
	if v != 0 {
		goto h
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		c = w
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		c = w
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = v
	ax = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	z = Fn1648(m, ax)
	a = m.M
	if z != 0 {
		goto i
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		c = A
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		c = A
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = z
	ay = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	D = Fn1648(m, ay)
	a = m.M
	if D != 0 {
		goto j
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		c = E
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		c = E
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = D
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = Fn1648(m, az)
	a = m.M
	if H != 0 {
		goto k
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = I
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = I
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = H
	aA = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aB = base.I32_rem_s(aA+6, int32(7))
	L = Fn1648(m, aB)
	a = m.M
	if L != 0 {
		goto l
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		c = N
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		c = N
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = L
	aC = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	Q = Fn1648(m, aC+1)
	a = m.M
	if Q != 0 {
		goto m
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		c = R
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		c = R
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = Q
	aD = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	U = Fn1648(m, aD)
	a = m.M
	if U != 0 {
		goto n
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		c = V
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		c = V
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	Y = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	aE = Fn12685(m, Y)
	a = m.M
	aF = Fn3039(m, 16918738)
	a = m.M
	Z = Fn3105(m, Y, aE, aF, 1)
	a = m.M
	if Z != 0 {
		goto o
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		c = aa
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		c = aa
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = Z
	aG = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	ad = Fn1648(m, aG)
	a = m.M
	if ad != 0 {
		goto p
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		c = ae
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		c = ae
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = ad
	c = b
	goto a
}
func Fn7891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, aE, e, o, i, G, H, I, J, K, L, f, aF, aG, j int32
	var k, aH, aI, N, O, p, g, P, Q, R, S, T, q, U, aJ, V int32
	var aK, c, W, X, Y, r, Z, aa, s, t, ab, aL, u, ac, v, l int32
	var ad, ae, af, ag, aM, n, ah, w, ai, x, aj, ak, al, am, aN, h int32
	var an, ao, ap, aq, y, ar, as, z, aO, A, at, aP, aQ, au, B, av int32
	var C, aw, ax, ay, aR, D, aS, E, az, aA, aT, aB, aC, F, d int32
	aD = m.G0
	b = aD - 16
	m.G0 = b
	if l2 != 0 {
		goto h
	}
	e = 0
i:
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l3|e != 0 {
		goto j
	}
	if o != 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	G = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if G == 20225472 {
		goto k
	}
	if G != 20189268 {
		goto c
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if H < 1073741824 {
		aC = H
		F = i
		goto d
	}
	d = i
a:
	m.G0 = b + 16
	return d
h:
	aE = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	e = aE
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(F))) = aC + 1
	d = F
	goto a
c:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= aB {
		d = l1
		goto a
	}
	aC = aB
	F = l1
	goto d
j:
	I = 0
	J = 1
	if e != 0 {
		goto l
	}
	K = I
m:
	if l3 != 0 {
		goto n
	}
	L = 0
o:
	f = o + K + L
	if f != 0 {
		goto p
	}
	c = 20309452
b:
	if c == 0 {
		d = I
		goto a
	}
	W = l1 + 8
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1 <= X {
		goto q
	}
	l = 0
r:
	if e == 0 {
		h = l
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ad {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad + 1
s:
	ae = c + l<<2
	*(*int32)(unsafe.Add(a, uint32(ae+16))) = l0
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	ag = l + 1
	aM = Fn1785(m, l2, b+4, b+12, b+8, af)
	a = m.M
	if aM == 0 {
		h = ag
		goto e
	}
	n = ae + 20
	ah = ag
t:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ai {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ai + 1
u:
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aj + 1
v:
	ak = 4
	*(*int32)(unsafe.Add(a, uint32(n+ak))) = x
	al = ah + 2
	am = 8
	aN = Fn1785(m, l2, b+ak, b+12, b+am, 0)
	a = m.M
	if aN != 0 {
		n = n + am
		ah = al
		goto t
	}
	h = al
e:
	if l3 != 0 {
		goto w
	}
	d = c
	goto a
l:
	K = e<<(uint(J)%32) | J
	goto m
n:
	L = o + e
	goto o
p:
	if !(-1 < f) {
		Fn4147(m, 16960884, 40)
		a = m.M
		c = 0
		goto b
	}
	if 20 < uint32(f) {
		goto x
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[18]))
	j = aG + f<<3
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[128])))
	if k == aF {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[128]))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129]))) = aI + -1
	Fn2197(m, k)
	a = m.M
	p = k
y:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = -1
	g = p
z:
	P = f << 2
	if P == 0 {
		goto A
	}
	base.MemoryFill(m, g+16, int32(0), P)
A:
	Q = *(*int32)(unsafe.Add(a, _consts[18]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+3836)))
	S = R + 4
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	q = g + -8
	*(*int32)(unsafe.Add(a, uint32(T))) = q
	U = g + -4
	aJ = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T | aJ&3
	V = Q + 3824
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aK + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = q
	c = g
	goto b
g:
	c = 0
	goto b
B:
	O = Fn4137(m)
	a = m.M
	if O != 0 {
		g = O
		goto z
	}
	goto g
f:
	N = Fn4222(m, 20216096, f)
	a = m.M
	if N != 0 {
		p = N
		goto y
	}
	goto g
x:
	if 536870907 < uint32(f) {
		goto B
	}
	goto f
q:
	Y = 16
	r = c + Y
	Z = 0
	aa = X
	s = l1 + Y
C:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ab {
		u = aa
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ab + 1
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	u = aL
D:
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	ac = 4
	v = Z + 1
	if v < u {
		r = r + ac
		Z = v
		aa = u
		s = s + ac
		goto C
	}
	l = v
	goto r
w:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	ao = l1 + 8
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap < 1 {
		ax = h
		goto E
	}
	aq = 16
	y = an
	ar = h
	as = ap
	z = h<<2 + c + aq
F:
	aO = *(*int32)(unsafe.Add(a, uint32(l1+aq+y<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < at {
		au = y
		B = as
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = at + 1
	aP = *(*int32)(unsafe.Add(a, uint32(ao)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = aQ
	B = aP
G:
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	av = 1
	C = au + av
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	aw = ar + av
	if C < B {
		y = C
		ar = aw
		as = B
		z = z + 4
		goto F
	}
	ax = aw
E:
	if e == 0 {
		d = c
		goto a
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	aR = Fn1785(m, l2, b+4, b+12, b+8, ay)
	a = m.M
	if aR == 0 {
		d = c
		goto a
	}
	D = ax<<2 + c + 16
H:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < az {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = az + 1
I:
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	aA = 4
	aT = Fn1785(m, l2, b+aA, b+12, b+8, 0)
	a = m.M
	if aT != 0 {
		D = D + aA
		goto H
	}
	d = c
	goto a
}
func Fn8215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f3, b, eO, db, f4, s, eG, eP, cB, f5, eQ, eH, eR, eI, eS, f6 int32
	var eT, cC, dc, dd, eU, eV, de, f7, f8, f9, eW, eX, ga, gb, gc, eY int32
	var eZ, gd, ge, gf, e0, e1, gg, gh, gi, e2, df, dg, e3, e4, dh, gj int32
	var gk, gl, e5, e6, gm, gn, gp, e7, e8, gq, gr, gs, e9, fa, gt, gu int32
	var gv, fb, gw, fc, gx, fd, a4, gy, fe, cD, i, gz, j, gA, p, gB int32
	var gC, c, ff, cE, a5, t, eJ, gD, di, z, cF, dj, gE, cG, A, dk int32
	var gF, dl, B, dm, gG, dn, C, cH, do, gH, D, cI, dp, gI, E, dq int32
	var gJ, F, dr, gK, G, ds, gL, H, dt, gM, I, du, gN, J, dv, gO int32
	var a6, dw, gP, a7, dx, gQ, K, dy, gR, f, fg, L, dz, gS, fh, a8 int32
	var gT, dA, N, gU, dB, O, gV, dC, P, gW, Q, gX, R, gY, S, gZ int32
	var T, g0, U, g1, V, g2, W, g3, X, g4, Y, g5, Z, g6, aa, g7 int32
	var cJ, g8, cK, g9, fi, cL, ha, dD, cM, hb, fj, a9, hc, dE, ba, hd int32
	var bb, he, bc, hf, bd, hg, be, hh, bf, hi, bg, hj, bh, hk, bi, hl int32
	var bj, hm, bk, hn, bl, ho, bm, hp, dF, bn, hq, dG, bo, hr, dH, bp int32
	var hs, dI, bq, ht, br, hu, bs, hv, bt, hw, bu, hx, bv, hy, bw, hz int32
	var bx, hA, by, hB, bz, hC, cN, hD, dJ, hE, fk, fl, fm, fn, fo, eK int32
	var fp, fq, fr, fs, dK, k, hF, l, hG, q, hH, hI, d, ft, cO, bA int32
	var u, eL, hJ, dL, ab, cP, dM, hK, cQ, ac, dN, hL, dO, ad, dP, hM int32
	var dQ, ae, cR, dR, hN, af, cS, dS, hO, ag, dT, hP, ah, dU, hQ, ai int32
	var dV, hR, aj, dW, hS, ak, dX, hT, al, dY, hU, bB, dZ, hV, bC, d0 int32
	var hW, am, d1, hX, g, fu, an, d2, hY, fv, bD, hZ, d3, ao, h0, d4 int32
	var ap, h1, d5, aq, h2, ar, h3, as, h4, at, h5, au, h6, av, h7, aw int32
	var h8, ax, h9, ay, ia, az, ib, aA, ic, aB, id, cT, ie, cU, ig, fw int32
	var cV, ih, d6, cW, ii, fx, bE, ij, d7, bF, ik, bG, il, bH, im, bI int32
	var in, bJ, io, bK, ip, bL, iq, bM, ir, bN, is, bO, it, bP, iu, bQ int32
	var iv, bR, iw, d8, bS, ix, d9, bT, iy, ea, bU, iz, eb, bV, iA, bW int32
	var iB, bX, iC, bY, iD, bZ, iE, b0, iF, b1, iG, b2, iH, b3, iI, b4 int32
	var iJ, cX, iK, ec, iL, fy, fz, fA, fB, fC, fD, fE, fF, cY, fG, iM int32
	var fH, b5, ed, fI, iN, fJ, cZ, iO, iP, iQ, iR, n, iS, o, iT, r int32
	var iU, iV, e, fK, c0, b6, v, eM, iW, ee, aC, c1, ef, iX, c2, aD int32
	var eg, iY, eh, aE, ei, iZ, ej, aF, c3, ek, i0, aG, c4, el, i1, aH int32
	var em, i2, aI, en, i3, aJ, eo, i4, aK, ep, i5, aL, eq, i6, aM, er int32
	var i7, b7, es, i8, b8, et, i9, aN, eu, ja, h, fL, aO, ev, jb, fM int32
	var b9, jc, ew, aP, jd, ex, aQ, je, ey, aR, jf, aS, jg, aT, jh, aU int32
	var ji, aV, jj, aW, jk, aX, jl, aY, jm, aZ, jn, a0, jo, a1, jp, a2 int32
	var jq, c5, jr, c6, js, fN, c7, jt, ez, c8, ju, fO, ca, jv, eA, cb int32
	var jw, cc, jx, cd, jy, ce, jz, cf, jA, cg, jB, ch, jC, ci, jD, cj int32
	var jE, ck, jF, cl, jG, cm, jH, cn, jI, eB, co, jJ, eC, cp, jK, eD int32
	var cq, jL, eE, cr, jM, cs, jN, ct, jO, cu, jP, cv, jQ, cw, jR, cx int32
	var jS, cy, jT, cz, jU, cA, jV, c9, jW, eF, jX, fP, fQ, fR, fS, fT int32
	var eN, fU, jY, fV, a3, jZ, fW, da, j0, fX, j1, fY, j2, fZ, j3 int32
	var w, j4, j5, j6, j7, x, y, j8, j9, f0, f1, f2 int64
	_ = gw
	f3 = m.G0
	b = f3 - 208
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	if 64 < uint32(l2) {
		eO = 144
		db = 0
		f4 = m.G0
		s = f4 - eO
		m.G0 = s
		j4 = *(*int64)(unsafe.Add(a, _consts[130]))
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = j4
		j5 = *(*int64)(unsafe.Add(a, _consts[131]))
		*(*int64)(unsafe.Add(a, uint32(s))) = j5
		eG = 6
		eP = int32(uint32(l2) >> (uint(eG) % 32))
		cB = l2 & 63
		f5 = base.B2i32(cB == db)
		eQ = eP - f5&base.B2i32(eP != db)
		Fn8114(m, s, l1, eQ)
		a = m.M
		eH = eQ << (uint(eG) % 32)
		eR = l1 + eH
		eI = l2 - eH
		Fn8114(m, s, eR, int32(uint32(eI)>>(uint(eG)%32)))
		a = m.M
		base.MemoryFill(m, s+16, db, int32(128))
		if cB == db {
		} else {
			base.MemoryCopy(m, s+16, eR+eI&-64, cB)
		}
		eS = s + 16 + cB
		f6 = 128
		*(*uint8)(unsafe.Add(a, uint32(eS))) = uint8(f6)
		eT = eS + 1
		cC = (55 - l2) & 63
		if cC == 0 {
		} else {
			if cC == 0 {
			} else {
				base.MemoryFill(m, eT, int32(0), cC)
			}
		}
		*(*int64)(unsafe.Add(a, uint32(eT+cC))) = (base.I64_extend_i32_u(eI) + base.I64_extend_i32_u(eH)) << 3
		Fn8114(m, s, s+16, int32(uint32(cB+cC+9)>>6))
		a = m.M
		j6 = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(b+eO))) = j6
		j7 = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(b+152))) = j7
		m.G0 = s + 144
	} else {
		if l2 == 0 {
		} else {
			base.MemoryCopy(m, b+144, l1, l2)
		}
	}
	x = 3906369333256140342
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	dc = -64
	for {
		dd = b + 80 + dc
		eU = 64
		eV = dd + eU
		de = b + 144 + dc
		f7 = int32(*(*uint8)(unsafe.Add(a, uint32(de+eU))))
		f8 = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
		f9 = f7 ^ f8
		*(*uint8)(unsafe.Add(a, uint32(eV))) = uint8(f9)
		eW = 65
		eX = dd + eW
		ga = int32(*(*uint8)(unsafe.Add(a, uint32(de+eW))))
		gb = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
		gc = ga ^ gb
		*(*uint8)(unsafe.Add(a, uint32(eX))) = uint8(gc)
		eY = 66
		eZ = dd + eY
		gd = int32(*(*uint8)(unsafe.Add(a, uint32(de+eY))))
		ge = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
		gf = gd ^ ge
		*(*uint8)(unsafe.Add(a, uint32(eZ))) = uint8(gf)
		e0 = 67
		e1 = dd + e0
		gg = int32(*(*uint8)(unsafe.Add(a, uint32(de+e0))))
		gh = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
		gi = gg ^ gh
		*(*uint8)(unsafe.Add(a, uint32(e1))) = uint8(gi)
		e2 = dc + 4
		if e2 != 0 {
			dc = e2
			continue
		}
		break
		break
	}
	y = 6655295901103053916
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	df = -64
	for {
		dg = b + 16 + df
		e3 = 64
		e4 = dg + e3
		dh = b + 144 + df
		gj = int32(*(*uint8)(unsafe.Add(a, uint32(dh+e3))))
		gk = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
		gl = gj ^ gk
		*(*uint8)(unsafe.Add(a, uint32(e4))) = uint8(gl)
		e5 = 65
		e6 = dg + e5
		gm = int32(*(*uint8)(unsafe.Add(a, uint32(dh+e5))))
		gn = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
		gp = gm ^ gn
		*(*uint8)(unsafe.Add(a, uint32(e6))) = uint8(gp)
		e7 = 66
		e8 = dg + e7
		gq = int32(*(*uint8)(unsafe.Add(a, uint32(dh+e7))))
		gr = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
		gs = gq ^ gr
		*(*uint8)(unsafe.Add(a, uint32(e8))) = uint8(gs)
		e9 = 67
		fa = dg + e9
		gt = int32(*(*uint8)(unsafe.Add(a, uint32(dh+e9))))
		gu = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
		gv = gt ^ gu
		*(*uint8)(unsafe.Add(a, uint32(fa))) = uint8(gv)
		fb = df + 4
		if fb != 0 {
			df = fb
			continue
		}
		break
		break
	}
	gw = 0
	j8 = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j8
	j9 = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(b))) = j9
	if l4 != 0 {
		i = b + 12
		gz = *(*int32)(unsafe.Add(a, uint32(i)))
		j = b + 8
		gA = *(*int32)(unsafe.Add(a, uint32(j)))
		p = b + 4
		gB = *(*int32)(unsafe.Add(a, uint32(p)))
		gC = *(*int32)(unsafe.Add(a, uint32(b)))
		c = b + 80
		ff = 1
		cE = gz
		a5 = gA
		t = gB
		eJ = gC
		for {
			gD = *(*int32)(unsafe.Add(a, uint32(c)))
			di = 7
			z = base.I32_rotl(eJ+gD+((a5^cE)&t^cE)+-680876936, di) + t
			*(*int32)(unsafe.Add(a, uint32(b))) = z
			cF = 4
			dj = c + cF
			gE = *(*int32)(unsafe.Add(a, uint32(dj)))
			cG = 12
			A = base.I32_rotl(cE+gE+((t^a5)&z^a5)+-389564586, cG) + z
			*(*int32)(unsafe.Add(a, uint32(i))) = A
			dk = c + 8
			gF = *(*int32)(unsafe.Add(a, uint32(dk)))
			dl = 17
			B = base.I32_rotl(a5+gF+((z^t)&A^t)+606105819, dl) + A
			*(*int32)(unsafe.Add(a, uint32(j))) = B
			dm = c + cG
			gG = *(*int32)(unsafe.Add(a, uint32(dm)))
			dn = 22
			C = base.I32_rotl(t+gG+((A^z)&B^z)+-1044525330, dn) + B
			*(*int32)(unsafe.Add(a, uint32(p))) = C
			cH = 16
			do = c + cH
			gH = *(*int32)(unsafe.Add(a, uint32(do)))
			D = base.I32_rotl(z+gH+((B^A)&C^A)+-176418897, di) + C
			*(*int32)(unsafe.Add(a, uint32(b))) = D
			cI = 20
			dp = c + cI
			gI = *(*int32)(unsafe.Add(a, uint32(dp)))
			E = base.I32_rotl(A+gI+((C^B)&D^B)+1200080426, cG) + D
			*(*int32)(unsafe.Add(a, uint32(i))) = E
			dq = c + 24
			gJ = *(*int32)(unsafe.Add(a, uint32(dq)))
			F = base.I32_rotl(gJ+B+((D^C)&E^C)+-1473231341, dl) + E
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			dr = c + 28
			gK = *(*int32)(unsafe.Add(a, uint32(dr)))
			G = base.I32_rotl(gK+C+((E^D)&F^D)+-45705983, dn) + F
			*(*int32)(unsafe.Add(a, uint32(p))) = G
			ds = c + 32
			gL = *(*int32)(unsafe.Add(a, uint32(ds)))
			H = base.I32_rotl(gL+D+((F^E)&G^E)+1770035416, di) + G
			*(*int32)(unsafe.Add(a, uint32(b))) = H
			dt = c + 36
			gM = *(*int32)(unsafe.Add(a, uint32(dt)))
			I = base.I32_rotl(gM+E+((G^F)&H^F)+-1958414417, cG) + H
			*(*int32)(unsafe.Add(a, uint32(i))) = I
			du = c + 40
			gN = *(*int32)(unsafe.Add(a, uint32(du)))
			J = base.I32_rotl(gN+F+((H^G)&I^G)+-42063, dl) + I
			*(*int32)(unsafe.Add(a, uint32(j))) = J
			dv = c + 44
			gO = *(*int32)(unsafe.Add(a, uint32(dv)))
			a6 = base.I32_rotl(gO+G+((I^H)&J^H)+-1990404162, dn) + J
			*(*int32)(unsafe.Add(a, uint32(p))) = a6
			dw = c + 48
			gP = *(*int32)(unsafe.Add(a, uint32(dw)))
			a7 = base.I32_rotl(gP+H+((J^I)&a6^I)+1804603682, di) + a6
			*(*int32)(unsafe.Add(a, uint32(b))) = a7
			dx = c + 52
			gQ = *(*int32)(unsafe.Add(a, uint32(dx)))
			K = base.I32_rotl(gQ+I+((a6^J)&a7^J)+-40341101, cG) + a7
			*(*int32)(unsafe.Add(a, uint32(i))) = K
			dy = c + 56
			gR = *(*int32)(unsafe.Add(a, uint32(dy)))
			f = -1
			fg = K ^ f
			L = base.I32_rotl(gR+J+(K&a7|a6&fg)+-1502002290, dl) + K
			*(*int32)(unsafe.Add(a, uint32(j))) = L
			dz = c + 60
			gS = *(*int32)(unsafe.Add(a, uint32(dz)))
			fh = L ^ f
			a8 = base.I32_rotl(gS+a6+(L&K|a7&fh)+1236535329, dn) + L
			*(*int32)(unsafe.Add(a, uint32(p))) = a8
			gT = *(*int32)(unsafe.Add(a, uint32(dj)))
			dA = 5
			N = base.I32_rotl(gT+a7+(a8&K|L&fg)+-165796510, dA) + a8
			*(*int32)(unsafe.Add(a, uint32(b))) = N
			gU = *(*int32)(unsafe.Add(a, uint32(dq)))
			dB = 9
			O = base.I32_rotl(gU+K+(N&L|a8&fh)+-1069501632, dB) + N
			*(*int32)(unsafe.Add(a, uint32(i))) = O
			gV = *(*int32)(unsafe.Add(a, uint32(dv)))
			dC = 14
			P = base.I32_rotl(gV+L+((O^N)&a8^N)+643717713, dC) + O
			*(*int32)(unsafe.Add(a, uint32(j))) = P
			gW = *(*int32)(unsafe.Add(a, uint32(c)))
			Q = base.I32_rotl(gW+a8+((P^O)&N^O)+-373897302, cI) + P
			*(*int32)(unsafe.Add(a, uint32(p))) = Q
			gX = *(*int32)(unsafe.Add(a, uint32(dp)))
			R = base.I32_rotl(gX+N+((Q^P)&O^P)+-701558691, dA) + Q
			*(*int32)(unsafe.Add(a, uint32(b))) = R
			gY = *(*int32)(unsafe.Add(a, uint32(du)))
			S = base.I32_rotl(gY+O+((R^Q)&P^Q)+38016083, dB) + R
			*(*int32)(unsafe.Add(a, uint32(i))) = S
			gZ = *(*int32)(unsafe.Add(a, uint32(dz)))
			T = base.I32_rotl(gZ+P+((S^R)&Q^R)+-660478335, dC) + S
			*(*int32)(unsafe.Add(a, uint32(j))) = T
			g0 = *(*int32)(unsafe.Add(a, uint32(do)))
			U = base.I32_rotl(g0+Q+((T^S)&R^S)+-405537848, cI) + T
			*(*int32)(unsafe.Add(a, uint32(p))) = U
			g1 = *(*int32)(unsafe.Add(a, uint32(dt)))
			V = base.I32_rotl(g1+R+((U^T)&S^T)+568446438, dA) + U
			*(*int32)(unsafe.Add(a, uint32(b))) = V
			g2 = *(*int32)(unsafe.Add(a, uint32(dy)))
			W = base.I32_rotl(g2+S+((V^U)&T^U)+-1019803690, dB) + V
			*(*int32)(unsafe.Add(a, uint32(i))) = W
			g3 = *(*int32)(unsafe.Add(a, uint32(dm)))
			X = base.I32_rotl(g3+T+((W^V)&U^V)+-187363961, dC) + W
			*(*int32)(unsafe.Add(a, uint32(j))) = X
			g4 = *(*int32)(unsafe.Add(a, uint32(ds)))
			Y = base.I32_rotl(g4+U+((X^W)&V^W)+1163531501, cI) + X
			*(*int32)(unsafe.Add(a, uint32(p))) = Y
			g5 = *(*int32)(unsafe.Add(a, uint32(dx)))
			Z = base.I32_rotl(g5+V+((Y^X)&W^X)+-1444681467, dA) + Y
			*(*int32)(unsafe.Add(a, uint32(b))) = Z
			g6 = *(*int32)(unsafe.Add(a, uint32(dk)))
			aa = base.I32_rotl(g6+W+((Z^Y)&X^Y)+-51403784, dB) + Z
			*(*int32)(unsafe.Add(a, uint32(i))) = aa
			g7 = *(*int32)(unsafe.Add(a, uint32(dr)))
			cJ = base.I32_rotl(g7+X+((aa^Z)&Y^Z)+1735328473, dC) + aa
			*(*int32)(unsafe.Add(a, uint32(j))) = cJ
			g8 = *(*int32)(unsafe.Add(a, uint32(dw)))
			cK = base.I32_rotl(g8+Y+((cJ^aa)&Z^aa)+-1926607734, cI) + cJ
			*(*int32)(unsafe.Add(a, uint32(p))) = cK
			g9 = *(*int32)(unsafe.Add(a, uint32(dp)))
			fi = cK ^ cJ
			cL = base.I32_rotl(g9+Z+(fi^aa)+-378558, cF) + cK
			*(*int32)(unsafe.Add(a, uint32(b))) = cL
			ha = *(*int32)(unsafe.Add(a, uint32(ds)))
			dD = 11
			cM = base.I32_rotl(ha+aa+(cL^fi)+-2022574463, dD) + cL
			*(*int32)(unsafe.Add(a, uint32(i))) = cM
			hb = *(*int32)(unsafe.Add(a, uint32(dv)))
			fj = cM ^ cL
			a9 = base.I32_rotl(hb+cJ+(fj^cK)+1839030562, cH) + cM
			*(*int32)(unsafe.Add(a, uint32(j))) = a9
			hc = *(*int32)(unsafe.Add(a, uint32(dy)))
			dE = 23
			ba = base.I32_rotl(hc+cK+(fj^a9)+-35309556, dE) + a9
			*(*int32)(unsafe.Add(a, uint32(p))) = ba
			hd = *(*int32)(unsafe.Add(a, uint32(dj)))
			bb = base.I32_rotl(hd+cL+(a9^cM^ba)+-1530992060, cF) + ba
			*(*int32)(unsafe.Add(a, uint32(b))) = bb
			he = *(*int32)(unsafe.Add(a, uint32(do)))
			bc = base.I32_rotl(he+cM+(ba^a9^bb)+1272893353, dD) + bb
			*(*int32)(unsafe.Add(a, uint32(i))) = bc
			hf = *(*int32)(unsafe.Add(a, uint32(dr)))
			bd = base.I32_rotl(hf+a9+(bb^ba^bc)+-155497632, cH) + bc
			*(*int32)(unsafe.Add(a, uint32(j))) = bd
			hg = *(*int32)(unsafe.Add(a, uint32(du)))
			be = base.I32_rotl(hg+ba+(bc^bb^bd)+-1094730640, dE) + bd
			*(*int32)(unsafe.Add(a, uint32(p))) = be
			hh = *(*int32)(unsafe.Add(a, uint32(dx)))
			bf = base.I32_rotl(hh+bb+(bd^bc^be)+681279174, cF) + be
			*(*int32)(unsafe.Add(a, uint32(b))) = bf
			hi = *(*int32)(unsafe.Add(a, uint32(c)))
			bg = base.I32_rotl(hi+bc+(be^bd^bf)+-358537222, dD) + bf
			*(*int32)(unsafe.Add(a, uint32(i))) = bg
			hj = *(*int32)(unsafe.Add(a, uint32(dm)))
			bh = base.I32_rotl(hj+bd+(bf^be^bg)+-722521979, cH) + bg
			*(*int32)(unsafe.Add(a, uint32(j))) = bh
			hk = *(*int32)(unsafe.Add(a, uint32(dq)))
			bi = base.I32_rotl(hk+be+(bg^bf^bh)+76029189, dE) + bh
			*(*int32)(unsafe.Add(a, uint32(p))) = bi
			hl = *(*int32)(unsafe.Add(a, uint32(dt)))
			bj = base.I32_rotl(hl+bf+(bh^bg^bi)+-640364487, cF) + bi
			*(*int32)(unsafe.Add(a, uint32(b))) = bj
			hm = *(*int32)(unsafe.Add(a, uint32(dw)))
			bk = base.I32_rotl(hm+bg+(bi^bh^bj)+-421815835, dD) + bj
			*(*int32)(unsafe.Add(a, uint32(i))) = bk
			hn = *(*int32)(unsafe.Add(a, uint32(dz)))
			bl = base.I32_rotl(hn+bh+(bj^bi^bk)+530742520, cH) + bk
			*(*int32)(unsafe.Add(a, uint32(j))) = bl
			ho = *(*int32)(unsafe.Add(a, uint32(dk)))
			bm = base.I32_rotl(ho+bi+(bk^bj^bl)+-995338651, dE) + bl
			*(*int32)(unsafe.Add(a, uint32(p))) = bm
			hp = *(*int32)(unsafe.Add(a, uint32(c)))
			dF = 6
			bn = base.I32_rotl(hp+bj+(bm|(bk^f)^bl)+-198630844, dF) + bm
			*(*int32)(unsafe.Add(a, uint32(b))) = bn
			hq = *(*int32)(unsafe.Add(a, uint32(dr)))
			dG = 10
			bo = base.I32_rotl(hq+bk+(bn|(bl^f)^bm)+1126891415, dG) + bn
			*(*int32)(unsafe.Add(a, uint32(i))) = bo
			hr = *(*int32)(unsafe.Add(a, uint32(dy)))
			dH = 15
			bp = base.I32_rotl(hr+bl+(bo|(bm^f)^bn)+-1416354905, dH) + bo
			*(*int32)(unsafe.Add(a, uint32(j))) = bp
			hs = *(*int32)(unsafe.Add(a, uint32(dp)))
			dI = 21
			bq = base.I32_rotl(hs+bm+(bp|(bn^f)^bo)+-57434055, dI) + bp
			*(*int32)(unsafe.Add(a, uint32(p))) = bq
			ht = *(*int32)(unsafe.Add(a, uint32(dw)))
			br = base.I32_rotl(ht+bn+(bq|(bo^f)^bp)+1700485571, dF) + bq
			*(*int32)(unsafe.Add(a, uint32(b))) = br
			hu = *(*int32)(unsafe.Add(a, uint32(dm)))
			bs = base.I32_rotl(hu+bo+(br|(bp^f)^bq)+-1894986606, dG) + br
			*(*int32)(unsafe.Add(a, uint32(i))) = bs
			hv = *(*int32)(unsafe.Add(a, uint32(du)))
			bt = base.I32_rotl(hv+bp+(bs|(bq^f)^br)+-1051523, dH) + bs
			*(*int32)(unsafe.Add(a, uint32(j))) = bt
			hw = *(*int32)(unsafe.Add(a, uint32(dj)))
			bu = base.I32_rotl(hw+bq+(bt|(br^f)^bs)+-2054922799, dI) + bt
			*(*int32)(unsafe.Add(a, uint32(p))) = bu
			hx = *(*int32)(unsafe.Add(a, uint32(ds)))
			bv = base.I32_rotl(hx+br+(bu|(bs^f)^bt)+1873313359, dF) + bu
			*(*int32)(unsafe.Add(a, uint32(b))) = bv
			hy = *(*int32)(unsafe.Add(a, uint32(dz)))
			bw = base.I32_rotl(hy+bs+(bv|(bt^f)^bu)+-30611744, dG) + bv
			*(*int32)(unsafe.Add(a, uint32(i))) = bw
			hz = *(*int32)(unsafe.Add(a, uint32(dq)))
			bx = base.I32_rotl(hz+bt+(bw|(bu^f)^bv)+-1560198380, dH) + bw
			*(*int32)(unsafe.Add(a, uint32(j))) = bx
			hA = *(*int32)(unsafe.Add(a, uint32(dx)))
			by = base.I32_rotl(hA+bu+(bx|(bv^f)^bw)+1309151649, dI) + bx
			*(*int32)(unsafe.Add(a, uint32(p))) = by
			hB = *(*int32)(unsafe.Add(a, uint32(do)))
			bz = base.I32_rotl(hB+bv+(by|(bw^f)^bx)+-145523070, dF) + by
			*(*int32)(unsafe.Add(a, uint32(b))) = bz
			hC = *(*int32)(unsafe.Add(a, uint32(dv)))
			cN = base.I32_rotl(hC+bw+(bz|(bx^f)^by)+-1120210379, dG) + bz
			*(*int32)(unsafe.Add(a, uint32(i))) = cN
			hD = *(*int32)(unsafe.Add(a, uint32(dk)))
			dJ = base.I32_rotl(hD+bx+(cN|(by^f)^bz)+718787259, dH) + cN
			*(*int32)(unsafe.Add(a, uint32(j))) = dJ
			hE = *(*int32)(unsafe.Add(a, uint32(dt)))
			fk = cN + cE
			*(*int32)(unsafe.Add(a, uint32(i))) = fk
			fl = dJ + a5
			*(*int32)(unsafe.Add(a, uint32(j))) = fl
			fm = bz + eJ
			*(*int32)(unsafe.Add(a, uint32(b))) = fm
			fn = dJ + t + base.I32_rotl(hE+by+(dJ|(bz^f)^cN)+-343485551, dI)
			*(*int32)(unsafe.Add(a, uint32(p))) = fn
			fo = ff + f
			if fo != 0 {
				c = c + 64
				ff = fo
				cE = fk
				a5 = fl
				t = fn
				eJ = fm
				continue
			}
			break
			break
		}
		eK = int32(uint32(l4) >> 6)
		fp = eK + -1
		fq = 0
		fr = l4 & 63
		fs = base.B2i32(eK != fq) & base.B2i32(fr == fq)
		if fs != 0 {
			dK = fp
		} else {
			dK = eK
		}
		if dK == 0 {
		} else {
			k = b + 12
			hF = *(*int32)(unsafe.Add(a, uint32(k)))
			l = b + 8
			hG = *(*int32)(unsafe.Add(a, uint32(l)))
			q = b + 4
			hH = *(*int32)(unsafe.Add(a, uint32(q)))
			hI = *(*int32)(unsafe.Add(a, uint32(b)))
			d = l3
			ft = dK
			cO = hF
			bA = hG
			u = hH
			eL = hI
			for {
				hJ = *(*int32)(unsafe.Add(a, uint32(d)))
				dL = 7
				ab = base.I32_rotl(eL+hJ+((bA^cO)&u^cO)+-680876936, dL) + u
				*(*int32)(unsafe.Add(a, uint32(b))) = ab
				cP = 4
				dM = d + cP
				hK = *(*int32)(unsafe.Add(a, uint32(dM)))
				cQ = 12
				ac = base.I32_rotl(cO+hK+((u^bA)&ab^bA)+-389564586, cQ) + ab
				*(*int32)(unsafe.Add(a, uint32(k))) = ac
				dN = d + 8
				hL = *(*int32)(unsafe.Add(a, uint32(dN)))
				dO = 17
				ad = base.I32_rotl(bA+hL+((ab^u)&ac^u)+606105819, dO) + ac
				*(*int32)(unsafe.Add(a, uint32(l))) = ad
				dP = d + cQ
				hM = *(*int32)(unsafe.Add(a, uint32(dP)))
				dQ = 22
				ae = base.I32_rotl(u+hM+((ac^ab)&ad^ab)+-1044525330, dQ) + ad
				*(*int32)(unsafe.Add(a, uint32(q))) = ae
				cR = 16
				dR = d + cR
				hN = *(*int32)(unsafe.Add(a, uint32(dR)))
				af = base.I32_rotl(ab+hN+((ad^ac)&ae^ac)+-176418897, dL) + ae
				*(*int32)(unsafe.Add(a, uint32(b))) = af
				cS = 20
				dS = d + cS
				hO = *(*int32)(unsafe.Add(a, uint32(dS)))
				ag = base.I32_rotl(ac+hO+((ae^ad)&af^ad)+1200080426, cQ) + af
				*(*int32)(unsafe.Add(a, uint32(k))) = ag
				dT = d + 24
				hP = *(*int32)(unsafe.Add(a, uint32(dT)))
				ah = base.I32_rotl(hP+ad+((af^ae)&ag^ae)+-1473231341, dO) + ag
				*(*int32)(unsafe.Add(a, uint32(l))) = ah
				dU = d + 28
				hQ = *(*int32)(unsafe.Add(a, uint32(dU)))
				ai = base.I32_rotl(hQ+ae+((ag^af)&ah^af)+-45705983, dQ) + ah
				*(*int32)(unsafe.Add(a, uint32(q))) = ai
				dV = d + 32
				hR = *(*int32)(unsafe.Add(a, uint32(dV)))
				aj = base.I32_rotl(hR+af+((ah^ag)&ai^ag)+1770035416, dL) + ai
				*(*int32)(unsafe.Add(a, uint32(b))) = aj
				dW = d + 36
				hS = *(*int32)(unsafe.Add(a, uint32(dW)))
				ak = base.I32_rotl(hS+ag+((ai^ah)&aj^ah)+-1958414417, cQ) + aj
				*(*int32)(unsafe.Add(a, uint32(k))) = ak
				dX = d + 40
				hT = *(*int32)(unsafe.Add(a, uint32(dX)))
				al = base.I32_rotl(hT+ah+((aj^ai)&ak^ai)+-42063, dO) + ak
				*(*int32)(unsafe.Add(a, uint32(l))) = al
				dY = d + 44
				hU = *(*int32)(unsafe.Add(a, uint32(dY)))
				bB = base.I32_rotl(hU+ai+((ak^aj)&al^aj)+-1990404162, dQ) + al
				*(*int32)(unsafe.Add(a, uint32(q))) = bB
				dZ = d + 48
				hV = *(*int32)(unsafe.Add(a, uint32(dZ)))
				bC = base.I32_rotl(hV+aj+((al^ak)&bB^ak)+1804603682, dL) + bB
				*(*int32)(unsafe.Add(a, uint32(b))) = bC
				d0 = d + 52
				hW = *(*int32)(unsafe.Add(a, uint32(d0)))
				am = base.I32_rotl(hW+ak+((bB^al)&bC^al)+-40341101, cQ) + bC
				*(*int32)(unsafe.Add(a, uint32(k))) = am
				d1 = d + 56
				hX = *(*int32)(unsafe.Add(a, uint32(d1)))
				g = -1
				fu = am ^ g
				an = base.I32_rotl(hX+al+(am&bC|bB&fu)+-1502002290, dO) + am
				*(*int32)(unsafe.Add(a, uint32(l))) = an
				d2 = d + 60
				hY = *(*int32)(unsafe.Add(a, uint32(d2)))
				fv = an ^ g
				bD = base.I32_rotl(hY+bB+(an&am|bC&fv)+1236535329, dQ) + an
				*(*int32)(unsafe.Add(a, uint32(q))) = bD
				hZ = *(*int32)(unsafe.Add(a, uint32(dM)))
				d3 = 5
				ao = base.I32_rotl(hZ+bC+(bD&am|an&fu)+-165796510, d3) + bD
				*(*int32)(unsafe.Add(a, uint32(b))) = ao
				h0 = *(*int32)(unsafe.Add(a, uint32(dT)))
				d4 = 9
				ap = base.I32_rotl(h0+am+(ao&an|bD&fv)+-1069501632, d4) + ao
				*(*int32)(unsafe.Add(a, uint32(k))) = ap
				h1 = *(*int32)(unsafe.Add(a, uint32(dY)))
				d5 = 14
				aq = base.I32_rotl(h1+an+((ap^ao)&bD^ao)+643717713, d5) + ap
				*(*int32)(unsafe.Add(a, uint32(l))) = aq
				h2 = *(*int32)(unsafe.Add(a, uint32(d)))
				ar = base.I32_rotl(h2+bD+((aq^ap)&ao^ap)+-373897302, cS) + aq
				*(*int32)(unsafe.Add(a, uint32(q))) = ar
				h3 = *(*int32)(unsafe.Add(a, uint32(dS)))
				as = base.I32_rotl(h3+ao+((ar^aq)&ap^aq)+-701558691, d3) + ar
				*(*int32)(unsafe.Add(a, uint32(b))) = as
				h4 = *(*int32)(unsafe.Add(a, uint32(dX)))
				at = base.I32_rotl(h4+ap+((as^ar)&aq^ar)+38016083, d4) + as
				*(*int32)(unsafe.Add(a, uint32(k))) = at
				h5 = *(*int32)(unsafe.Add(a, uint32(d2)))
				au = base.I32_rotl(h5+aq+((at^as)&ar^as)+-660478335, d5) + at
				*(*int32)(unsafe.Add(a, uint32(l))) = au
				h6 = *(*int32)(unsafe.Add(a, uint32(dR)))
				av = base.I32_rotl(h6+ar+((au^at)&as^at)+-405537848, cS) + au
				*(*int32)(unsafe.Add(a, uint32(q))) = av
				h7 = *(*int32)(unsafe.Add(a, uint32(dW)))
				aw = base.I32_rotl(h7+as+((av^au)&at^au)+568446438, d3) + av
				*(*int32)(unsafe.Add(a, uint32(b))) = aw
				h8 = *(*int32)(unsafe.Add(a, uint32(d1)))
				ax = base.I32_rotl(h8+at+((aw^av)&au^av)+-1019803690, d4) + aw
				*(*int32)(unsafe.Add(a, uint32(k))) = ax
				h9 = *(*int32)(unsafe.Add(a, uint32(dP)))
				ay = base.I32_rotl(h9+au+((ax^aw)&av^aw)+-187363961, d5) + ax
				*(*int32)(unsafe.Add(a, uint32(l))) = ay
				ia = *(*int32)(unsafe.Add(a, uint32(dV)))
				az = base.I32_rotl(ia+av+((ay^ax)&aw^ax)+1163531501, cS) + ay
				*(*int32)(unsafe.Add(a, uint32(q))) = az
				ib = *(*int32)(unsafe.Add(a, uint32(d0)))
				aA = base.I32_rotl(ib+aw+((az^ay)&ax^ay)+-1444681467, d3) + az
				*(*int32)(unsafe.Add(a, uint32(b))) = aA
				ic = *(*int32)(unsafe.Add(a, uint32(dN)))
				aB = base.I32_rotl(ic+ax+((aA^az)&ay^az)+-51403784, d4) + aA
				*(*int32)(unsafe.Add(a, uint32(k))) = aB
				id = *(*int32)(unsafe.Add(a, uint32(dU)))
				cT = base.I32_rotl(id+ay+((aB^aA)&az^aA)+1735328473, d5) + aB
				*(*int32)(unsafe.Add(a, uint32(l))) = cT
				ie = *(*int32)(unsafe.Add(a, uint32(dZ)))
				cU = base.I32_rotl(ie+az+((cT^aB)&aA^aB)+-1926607734, cS) + cT
				*(*int32)(unsafe.Add(a, uint32(q))) = cU
				ig = *(*int32)(unsafe.Add(a, uint32(dS)))
				fw = cU ^ cT
				cV = base.I32_rotl(ig+aA+(fw^aB)+-378558, cP) + cU
				*(*int32)(unsafe.Add(a, uint32(b))) = cV
				ih = *(*int32)(unsafe.Add(a, uint32(dV)))
				d6 = 11
				cW = base.I32_rotl(ih+aB+(cV^fw)+-2022574463, d6) + cV
				*(*int32)(unsafe.Add(a, uint32(k))) = cW
				ii = *(*int32)(unsafe.Add(a, uint32(dY)))
				fx = cW ^ cV
				bE = base.I32_rotl(ii+cT+(fx^cU)+1839030562, cR) + cW
				*(*int32)(unsafe.Add(a, uint32(l))) = bE
				ij = *(*int32)(unsafe.Add(a, uint32(d1)))
				d7 = 23
				bF = base.I32_rotl(ij+cU+(fx^bE)+-35309556, d7) + bE
				*(*int32)(unsafe.Add(a, uint32(q))) = bF
				ik = *(*int32)(unsafe.Add(a, uint32(dM)))
				bG = base.I32_rotl(ik+cV+(bE^cW^bF)+-1530992060, cP) + bF
				*(*int32)(unsafe.Add(a, uint32(b))) = bG
				il = *(*int32)(unsafe.Add(a, uint32(dR)))
				bH = base.I32_rotl(il+cW+(bF^bE^bG)+1272893353, d6) + bG
				*(*int32)(unsafe.Add(a, uint32(k))) = bH
				im = *(*int32)(unsafe.Add(a, uint32(dU)))
				bI = base.I32_rotl(im+bE+(bG^bF^bH)+-155497632, cR) + bH
				*(*int32)(unsafe.Add(a, uint32(l))) = bI
				in = *(*int32)(unsafe.Add(a, uint32(dX)))
				bJ = base.I32_rotl(in+bF+(bH^bG^bI)+-1094730640, d7) + bI
				*(*int32)(unsafe.Add(a, uint32(q))) = bJ
				io = *(*int32)(unsafe.Add(a, uint32(d0)))
				bK = base.I32_rotl(io+bG+(bI^bH^bJ)+681279174, cP) + bJ
				*(*int32)(unsafe.Add(a, uint32(b))) = bK
				ip = *(*int32)(unsafe.Add(a, uint32(d)))
				bL = base.I32_rotl(ip+bH+(bJ^bI^bK)+-358537222, d6) + bK
				*(*int32)(unsafe.Add(a, uint32(k))) = bL
				iq = *(*int32)(unsafe.Add(a, uint32(dP)))
				bM = base.I32_rotl(iq+bI+(bK^bJ^bL)+-722521979, cR) + bL
				*(*int32)(unsafe.Add(a, uint32(l))) = bM
				ir = *(*int32)(unsafe.Add(a, uint32(dT)))
				bN = base.I32_rotl(ir+bJ+(bL^bK^bM)+76029189, d7) + bM
				*(*int32)(unsafe.Add(a, uint32(q))) = bN
				is = *(*int32)(unsafe.Add(a, uint32(dW)))
				bO = base.I32_rotl(is+bK+(bM^bL^bN)+-640364487, cP) + bN
				*(*int32)(unsafe.Add(a, uint32(b))) = bO
				it = *(*int32)(unsafe.Add(a, uint32(dZ)))
				bP = base.I32_rotl(it+bL+(bN^bM^bO)+-421815835, d6) + bO
				*(*int32)(unsafe.Add(a, uint32(k))) = bP
				iu = *(*int32)(unsafe.Add(a, uint32(d2)))
				bQ = base.I32_rotl(iu+bM+(bO^bN^bP)+530742520, cR) + bP
				*(*int32)(unsafe.Add(a, uint32(l))) = bQ
				iv = *(*int32)(unsafe.Add(a, uint32(dN)))
				bR = base.I32_rotl(iv+bN+(bP^bO^bQ)+-995338651, d7) + bQ
				*(*int32)(unsafe.Add(a, uint32(q))) = bR
				iw = *(*int32)(unsafe.Add(a, uint32(d)))
				d8 = 6
				bS = base.I32_rotl(iw+bO+(bR|(bP^g)^bQ)+-198630844, d8) + bR
				*(*int32)(unsafe.Add(a, uint32(b))) = bS
				ix = *(*int32)(unsafe.Add(a, uint32(dU)))
				d9 = 10
				bT = base.I32_rotl(ix+bP+(bS|(bQ^g)^bR)+1126891415, d9) + bS
				*(*int32)(unsafe.Add(a, uint32(k))) = bT
				iy = *(*int32)(unsafe.Add(a, uint32(d1)))
				ea = 15
				bU = base.I32_rotl(iy+bQ+(bT|(bR^g)^bS)+-1416354905, ea) + bT
				*(*int32)(unsafe.Add(a, uint32(l))) = bU
				iz = *(*int32)(unsafe.Add(a, uint32(dS)))
				eb = 21
				bV = base.I32_rotl(iz+bR+(bU|(bS^g)^bT)+-57434055, eb) + bU
				*(*int32)(unsafe.Add(a, uint32(q))) = bV
				iA = *(*int32)(unsafe.Add(a, uint32(dZ)))
				bW = base.I32_rotl(iA+bS+(bV|(bT^g)^bU)+1700485571, d8) + bV
				*(*int32)(unsafe.Add(a, uint32(b))) = bW
				iB = *(*int32)(unsafe.Add(a, uint32(dP)))
				bX = base.I32_rotl(iB+bT+(bW|(bU^g)^bV)+-1894986606, d9) + bW
				*(*int32)(unsafe.Add(a, uint32(k))) = bX
				iC = *(*int32)(unsafe.Add(a, uint32(dX)))
				bY = base.I32_rotl(iC+bU+(bX|(bV^g)^bW)+-1051523, ea) + bX
				*(*int32)(unsafe.Add(a, uint32(l))) = bY
				iD = *(*int32)(unsafe.Add(a, uint32(dM)))
				bZ = base.I32_rotl(iD+bV+(bY|(bW^g)^bX)+-2054922799, eb) + bY
				*(*int32)(unsafe.Add(a, uint32(q))) = bZ
				iE = *(*int32)(unsafe.Add(a, uint32(dV)))
				b0 = base.I32_rotl(iE+bW+(bZ|(bX^g)^bY)+1873313359, d8) + bZ
				*(*int32)(unsafe.Add(a, uint32(b))) = b0
				iF = *(*int32)(unsafe.Add(a, uint32(d2)))
				b1 = base.I32_rotl(iF+bX+(b0|(bY^g)^bZ)+-30611744, d9) + b0
				*(*int32)(unsafe.Add(a, uint32(k))) = b1
				iG = *(*int32)(unsafe.Add(a, uint32(dT)))
				b2 = base.I32_rotl(iG+bY+(b1|(bZ^g)^b0)+-1560198380, ea) + b1
				*(*int32)(unsafe.Add(a, uint32(l))) = b2
				iH = *(*int32)(unsafe.Add(a, uint32(d0)))
				b3 = base.I32_rotl(iH+bZ+(b2|(b0^g)^b1)+1309151649, eb) + b2
				*(*int32)(unsafe.Add(a, uint32(q))) = b3
				iI = *(*int32)(unsafe.Add(a, uint32(dR)))
				b4 = base.I32_rotl(iI+b0+(b3|(b1^g)^b2)+-145523070, d8) + b3
				*(*int32)(unsafe.Add(a, uint32(b))) = b4
				iJ = *(*int32)(unsafe.Add(a, uint32(dY)))
				cX = base.I32_rotl(iJ+b1+(b4|(b2^g)^b3)+-1120210379, d9) + b4
				*(*int32)(unsafe.Add(a, uint32(k))) = cX
				iK = *(*int32)(unsafe.Add(a, uint32(dN)))
				ec = base.I32_rotl(iK+b2+(cX|(b3^g)^b4)+718787259, ea) + cX
				*(*int32)(unsafe.Add(a, uint32(l))) = ec
				iL = *(*int32)(unsafe.Add(a, uint32(dW)))
				fy = cX + cO
				*(*int32)(unsafe.Add(a, uint32(k))) = fy
				fz = ec + bA
				*(*int32)(unsafe.Add(a, uint32(l))) = fz
				fA = b4 + eL
				*(*int32)(unsafe.Add(a, uint32(b))) = fA
				fB = ec + u + base.I32_rotl(iL+b3+(ec|(b4^g)^cX)+-343485551, eb)
				*(*int32)(unsafe.Add(a, uint32(q))) = fB
				fC = ft + g
				if fC != 0 {
					d = d + 64
					ft = fC
					cO = fy
					bA = fz
					u = fB
					eL = fA
					continue
				}
				break
				break
			}
		}
		fD = 6
		fE = dK << (uint(fD) % 32)
		fF = l3 + fE
		if fs != 0 {
			cY = l4 - fp<<(uint(fD)%32)
		} else {
			cY = fr
		}
		fG = 0
		iM = m.G0
		fH = 128
		b5 = iM - fH
		m.G0 = b5
		Fn8114(m, b, fF, int32(uint32(cY)>>6))
		a = m.M
		base.MemoryFill(m, b5, fG, fH)
		ed = cY & 63
		if ed == fG {
		} else {
			base.MemoryCopy(m, b5, fF+cY&-64, ed)
		}
		fI = b5 + ed
		iN = 128
		*(*uint8)(unsafe.Add(a, uint32(fI))) = uint8(iN)
		fJ = fI + 1
		f1 = base.I64_extend_i32_u(fE) + 64 + base.I64_extend_i32_u(cY)
		cZ = (55 - base.I32_wrap_i64(f1)) & 63
		if cZ == 0 {
		} else {
			if cZ == 0 {
			} else {
				base.MemoryFill(m, fJ, int32(0), cZ)
			}
		}
		*(*int64)(unsafe.Add(a, uint32(fJ+cZ))) = f1 << 3
		Fn8114(m, b, b5, int32(uint32(ed+cZ+9)>>6))
		a = m.M
		m.G0 = b5 + 128
	} else {
		fc = 0
		gx = m.G0
		fd = 128
		a4 = gx - fd
		m.G0 = a4
		Fn8114(m, b, b+80, 1)
		a = m.M
		base.MemoryFill(m, a4, fc, fd)
		gy = 128
		*(*uint8)(unsafe.Add(a, uint32(a4+fc))) = uint8(gy)
		fe = a4 + 1
		f0 = 0 + base.I64_extend_i32_u(int32(64))
		cD = (55 - base.I32_wrap_i64(f0)) & 63
		if cD == 0 {
		} else {
			if cD == 0 {
			} else {
				base.MemoryFill(m, fe, int32(0), cD)
			}
		}
		*(*int64)(unsafe.Add(a, uint32(fe+cD))) = f0 << 3
		Fn8114(m, b, a4, int32(uint32(cD+9)>>6))
		a = m.M
		m.G0 = a4 + 128
	}
	iO = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b+80))) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(b+84))) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(b+88))) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(b+92))) = iR
	*(*int64)(unsafe.Add(a, uint32(b))) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 1167088121787636990
	n = b + 12
	iS = *(*int32)(unsafe.Add(a, uint32(n)))
	o = b + 8
	iT = *(*int32)(unsafe.Add(a, uint32(o)))
	r = b + 4
	iU = *(*int32)(unsafe.Add(a, uint32(r)))
	iV = *(*int32)(unsafe.Add(a, uint32(b)))
	e = b + 16
	fK = 1
	c0 = iS
	b6 = iT
	v = iU
	eM = iV
	for {
		iW = *(*int32)(unsafe.Add(a, uint32(e)))
		ee = 7
		aC = base.I32_rotl(eM+iW+((b6^c0)&v^c0)+-680876936, ee) + v
		*(*int32)(unsafe.Add(a, uint32(b))) = aC
		c1 = 4
		ef = e + c1
		iX = *(*int32)(unsafe.Add(a, uint32(ef)))
		c2 = 12
		aD = base.I32_rotl(c0+iX+((v^b6)&aC^b6)+-389564586, c2) + aC
		*(*int32)(unsafe.Add(a, uint32(n))) = aD
		eg = e + 8
		iY = *(*int32)(unsafe.Add(a, uint32(eg)))
		eh = 17
		aE = base.I32_rotl(b6+iY+((aC^v)&aD^v)+606105819, eh) + aD
		*(*int32)(unsafe.Add(a, uint32(o))) = aE
		ei = e + c2
		iZ = *(*int32)(unsafe.Add(a, uint32(ei)))
		ej = 22
		aF = base.I32_rotl(v+iZ+((aD^aC)&aE^aC)+-1044525330, ej) + aE
		*(*int32)(unsafe.Add(a, uint32(r))) = aF
		c3 = 16
		ek = e + c3
		i0 = *(*int32)(unsafe.Add(a, uint32(ek)))
		aG = base.I32_rotl(aC+i0+((aE^aD)&aF^aD)+-176418897, ee) + aF
		*(*int32)(unsafe.Add(a, uint32(b))) = aG
		c4 = 20
		el = e + c4
		i1 = *(*int32)(unsafe.Add(a, uint32(el)))
		aH = base.I32_rotl(aD+i1+((aF^aE)&aG^aE)+1200080426, c2) + aG
		*(*int32)(unsafe.Add(a, uint32(n))) = aH
		em = e + 24
		i2 = *(*int32)(unsafe.Add(a, uint32(em)))
		aI = base.I32_rotl(i2+aE+((aG^aF)&aH^aF)+-1473231341, eh) + aH
		*(*int32)(unsafe.Add(a, uint32(o))) = aI
		en = e + 28
		i3 = *(*int32)(unsafe.Add(a, uint32(en)))
		aJ = base.I32_rotl(i3+aF+((aH^aG)&aI^aG)+-45705983, ej) + aI
		*(*int32)(unsafe.Add(a, uint32(r))) = aJ
		eo = e + 32
		i4 = *(*int32)(unsafe.Add(a, uint32(eo)))
		aK = base.I32_rotl(i4+aG+((aI^aH)&aJ^aH)+1770035416, ee) + aJ
		*(*int32)(unsafe.Add(a, uint32(b))) = aK
		ep = e + 36
		i5 = *(*int32)(unsafe.Add(a, uint32(ep)))
		aL = base.I32_rotl(i5+aH+((aJ^aI)&aK^aI)+-1958414417, c2) + aK
		*(*int32)(unsafe.Add(a, uint32(n))) = aL
		eq = e + 40
		i6 = *(*int32)(unsafe.Add(a, uint32(eq)))
		aM = base.I32_rotl(i6+aI+((aK^aJ)&aL^aJ)+-42063, eh) + aL
		*(*int32)(unsafe.Add(a, uint32(o))) = aM
		er = e + 44
		i7 = *(*int32)(unsafe.Add(a, uint32(er)))
		b7 = base.I32_rotl(i7+aJ+((aL^aK)&aM^aK)+-1990404162, ej) + aM
		*(*int32)(unsafe.Add(a, uint32(r))) = b7
		es = e + 48
		i8 = *(*int32)(unsafe.Add(a, uint32(es)))
		b8 = base.I32_rotl(i8+aK+((aM^aL)&b7^aL)+1804603682, ee) + b7
		*(*int32)(unsafe.Add(a, uint32(b))) = b8
		et = e + 52
		i9 = *(*int32)(unsafe.Add(a, uint32(et)))
		aN = base.I32_rotl(i9+aL+((b7^aM)&b8^aM)+-40341101, c2) + b8
		*(*int32)(unsafe.Add(a, uint32(n))) = aN
		eu = e + 56
		ja = *(*int32)(unsafe.Add(a, uint32(eu)))
		h = -1
		fL = aN ^ h
		aO = base.I32_rotl(ja+aM+(aN&b8|b7&fL)+-1502002290, eh) + aN
		*(*int32)(unsafe.Add(a, uint32(o))) = aO
		ev = e + 60
		jb = *(*int32)(unsafe.Add(a, uint32(ev)))
		fM = aO ^ h
		b9 = base.I32_rotl(jb+b7+(aO&aN|b8&fM)+1236535329, ej) + aO
		*(*int32)(unsafe.Add(a, uint32(r))) = b9
		jc = *(*int32)(unsafe.Add(a, uint32(ef)))
		ew = 5
		aP = base.I32_rotl(jc+b8+(b9&aN|aO&fL)+-165796510, ew) + b9
		*(*int32)(unsafe.Add(a, uint32(b))) = aP
		jd = *(*int32)(unsafe.Add(a, uint32(em)))
		ex = 9
		aQ = base.I32_rotl(jd+aN+(aP&aO|b9&fM)+-1069501632, ex) + aP
		*(*int32)(unsafe.Add(a, uint32(n))) = aQ
		je = *(*int32)(unsafe.Add(a, uint32(er)))
		ey = 14
		aR = base.I32_rotl(je+aO+((aQ^aP)&b9^aP)+643717713, ey) + aQ
		*(*int32)(unsafe.Add(a, uint32(o))) = aR
		jf = *(*int32)(unsafe.Add(a, uint32(e)))
		aS = base.I32_rotl(jf+b9+((aR^aQ)&aP^aQ)+-373897302, c4) + aR
		*(*int32)(unsafe.Add(a, uint32(r))) = aS
		jg = *(*int32)(unsafe.Add(a, uint32(el)))
		aT = base.I32_rotl(jg+aP+((aS^aR)&aQ^aR)+-701558691, ew) + aS
		*(*int32)(unsafe.Add(a, uint32(b))) = aT
		jh = *(*int32)(unsafe.Add(a, uint32(eq)))
		aU = base.I32_rotl(jh+aQ+((aT^aS)&aR^aS)+38016083, ex) + aT
		*(*int32)(unsafe.Add(a, uint32(n))) = aU
		ji = *(*int32)(unsafe.Add(a, uint32(ev)))
		aV = base.I32_rotl(ji+aR+((aU^aT)&aS^aT)+-660478335, ey) + aU
		*(*int32)(unsafe.Add(a, uint32(o))) = aV
		jj = *(*int32)(unsafe.Add(a, uint32(ek)))
		aW = base.I32_rotl(jj+aS+((aV^aU)&aT^aU)+-405537848, c4) + aV
		*(*int32)(unsafe.Add(a, uint32(r))) = aW
		jk = *(*int32)(unsafe.Add(a, uint32(ep)))
		aX = base.I32_rotl(jk+aT+((aW^aV)&aU^aV)+568446438, ew) + aW
		*(*int32)(unsafe.Add(a, uint32(b))) = aX
		jl = *(*int32)(unsafe.Add(a, uint32(eu)))
		aY = base.I32_rotl(jl+aU+((aX^aW)&aV^aW)+-1019803690, ex) + aX
		*(*int32)(unsafe.Add(a, uint32(n))) = aY
		jm = *(*int32)(unsafe.Add(a, uint32(ei)))
		aZ = base.I32_rotl(jm+aV+((aY^aX)&aW^aX)+-187363961, ey) + aY
		*(*int32)(unsafe.Add(a, uint32(o))) = aZ
		jn = *(*int32)(unsafe.Add(a, uint32(eo)))
		a0 = base.I32_rotl(jn+aW+((aZ^aY)&aX^aY)+1163531501, c4) + aZ
		*(*int32)(unsafe.Add(a, uint32(r))) = a0
		jo = *(*int32)(unsafe.Add(a, uint32(et)))
		a1 = base.I32_rotl(jo+aX+((a0^aZ)&aY^aZ)+-1444681467, ew) + a0
		*(*int32)(unsafe.Add(a, uint32(b))) = a1
		jp = *(*int32)(unsafe.Add(a, uint32(eg)))
		a2 = base.I32_rotl(jp+aY+((a1^a0)&aZ^a0)+-51403784, ex) + a1
		*(*int32)(unsafe.Add(a, uint32(n))) = a2
		jq = *(*int32)(unsafe.Add(a, uint32(en)))
		c5 = base.I32_rotl(jq+aZ+((a2^a1)&a0^a1)+1735328473, ey) + a2
		*(*int32)(unsafe.Add(a, uint32(o))) = c5
		jr = *(*int32)(unsafe.Add(a, uint32(es)))
		c6 = base.I32_rotl(jr+a0+((c5^a2)&a1^a2)+-1926607734, c4) + c5
		*(*int32)(unsafe.Add(a, uint32(r))) = c6
		js = *(*int32)(unsafe.Add(a, uint32(el)))
		fN = c6 ^ c5
		c7 = base.I32_rotl(js+a1+(fN^a2)+-378558, c1) + c6
		*(*int32)(unsafe.Add(a, uint32(b))) = c7
		jt = *(*int32)(unsafe.Add(a, uint32(eo)))
		ez = 11
		c8 = base.I32_rotl(jt+a2+(c7^fN)+-2022574463, ez) + c7
		*(*int32)(unsafe.Add(a, uint32(n))) = c8
		ju = *(*int32)(unsafe.Add(a, uint32(er)))
		fO = c8 ^ c7
		ca = base.I32_rotl(ju+c5+(fO^c6)+1839030562, c3) + c8
		*(*int32)(unsafe.Add(a, uint32(o))) = ca
		jv = *(*int32)(unsafe.Add(a, uint32(eu)))
		eA = 23
		cb = base.I32_rotl(jv+c6+(fO^ca)+-35309556, eA) + ca
		*(*int32)(unsafe.Add(a, uint32(r))) = cb
		jw = *(*int32)(unsafe.Add(a, uint32(ef)))
		cc = base.I32_rotl(jw+c7+(ca^c8^cb)+-1530992060, c1) + cb
		*(*int32)(unsafe.Add(a, uint32(b))) = cc
		jx = *(*int32)(unsafe.Add(a, uint32(ek)))
		cd = base.I32_rotl(jx+c8+(cb^ca^cc)+1272893353, ez) + cc
		*(*int32)(unsafe.Add(a, uint32(n))) = cd
		jy = *(*int32)(unsafe.Add(a, uint32(en)))
		ce = base.I32_rotl(jy+ca+(cc^cb^cd)+-155497632, c3) + cd
		*(*int32)(unsafe.Add(a, uint32(o))) = ce
		jz = *(*int32)(unsafe.Add(a, uint32(eq)))
		cf = base.I32_rotl(jz+cb+(cd^cc^ce)+-1094730640, eA) + ce
		*(*int32)(unsafe.Add(a, uint32(r))) = cf
		jA = *(*int32)(unsafe.Add(a, uint32(et)))
		cg = base.I32_rotl(jA+cc+(ce^cd^cf)+681279174, c1) + cf
		*(*int32)(unsafe.Add(a, uint32(b))) = cg
		jB = *(*int32)(unsafe.Add(a, uint32(e)))
		ch = base.I32_rotl(jB+cd+(cf^ce^cg)+-358537222, ez) + cg
		*(*int32)(unsafe.Add(a, uint32(n))) = ch
		jC = *(*int32)(unsafe.Add(a, uint32(ei)))
		ci = base.I32_rotl(jC+ce+(cg^cf^ch)+-722521979, c3) + ch
		*(*int32)(unsafe.Add(a, uint32(o))) = ci
		jD = *(*int32)(unsafe.Add(a, uint32(em)))
		cj = base.I32_rotl(jD+cf+(ch^cg^ci)+76029189, eA) + ci
		*(*int32)(unsafe.Add(a, uint32(r))) = cj
		jE = *(*int32)(unsafe.Add(a, uint32(ep)))
		ck = base.I32_rotl(jE+cg+(ci^ch^cj)+-640364487, c1) + cj
		*(*int32)(unsafe.Add(a, uint32(b))) = ck
		jF = *(*int32)(unsafe.Add(a, uint32(es)))
		cl = base.I32_rotl(jF+ch+(cj^ci^ck)+-421815835, ez) + ck
		*(*int32)(unsafe.Add(a, uint32(n))) = cl
		jG = *(*int32)(unsafe.Add(a, uint32(ev)))
		cm = base.I32_rotl(jG+ci+(ck^cj^cl)+530742520, c3) + cl
		*(*int32)(unsafe.Add(a, uint32(o))) = cm
		jH = *(*int32)(unsafe.Add(a, uint32(eg)))
		cn = base.I32_rotl(jH+cj+(cl^ck^cm)+-995338651, eA) + cm
		*(*int32)(unsafe.Add(a, uint32(r))) = cn
		jI = *(*int32)(unsafe.Add(a, uint32(e)))
		eB = 6
		co = base.I32_rotl(jI+ck+(cn|(cl^h)^cm)+-198630844, eB) + cn
		*(*int32)(unsafe.Add(a, uint32(b))) = co
		jJ = *(*int32)(unsafe.Add(a, uint32(en)))
		eC = 10
		cp = base.I32_rotl(jJ+cl+(co|(cm^h)^cn)+1126891415, eC) + co
		*(*int32)(unsafe.Add(a, uint32(n))) = cp
		jK = *(*int32)(unsafe.Add(a, uint32(eu)))
		eD = 15
		cq = base.I32_rotl(jK+cm+(cp|(cn^h)^co)+-1416354905, eD) + cp
		*(*int32)(unsafe.Add(a, uint32(o))) = cq
		jL = *(*int32)(unsafe.Add(a, uint32(el)))
		eE = 21
		cr = base.I32_rotl(jL+cn+(cq|(co^h)^cp)+-57434055, eE) + cq
		*(*int32)(unsafe.Add(a, uint32(r))) = cr
		jM = *(*int32)(unsafe.Add(a, uint32(es)))
		cs = base.I32_rotl(jM+co+(cr|(cp^h)^cq)+1700485571, eB) + cr
		*(*int32)(unsafe.Add(a, uint32(b))) = cs
		jN = *(*int32)(unsafe.Add(a, uint32(ei)))
		ct = base.I32_rotl(jN+cp+(cs|(cq^h)^cr)+-1894986606, eC) + cs
		*(*int32)(unsafe.Add(a, uint32(n))) = ct
		jO = *(*int32)(unsafe.Add(a, uint32(eq)))
		cu = base.I32_rotl(jO+cq+(ct|(cr^h)^cs)+-1051523, eD) + ct
		*(*int32)(unsafe.Add(a, uint32(o))) = cu
		jP = *(*int32)(unsafe.Add(a, uint32(ef)))
		cv = base.I32_rotl(jP+cr+(cu|(cs^h)^ct)+-2054922799, eE) + cu
		*(*int32)(unsafe.Add(a, uint32(r))) = cv
		jQ = *(*int32)(unsafe.Add(a, uint32(eo)))
		cw = base.I32_rotl(jQ+cs+(cv|(ct^h)^cu)+1873313359, eB) + cv
		*(*int32)(unsafe.Add(a, uint32(b))) = cw
		jR = *(*int32)(unsafe.Add(a, uint32(ev)))
		cx = base.I32_rotl(jR+ct+(cw|(cu^h)^cv)+-30611744, eC) + cw
		*(*int32)(unsafe.Add(a, uint32(n))) = cx
		jS = *(*int32)(unsafe.Add(a, uint32(em)))
		cy = base.I32_rotl(jS+cu+(cx|(cv^h)^cw)+-1560198380, eD) + cx
		*(*int32)(unsafe.Add(a, uint32(o))) = cy
		jT = *(*int32)(unsafe.Add(a, uint32(et)))
		cz = base.I32_rotl(jT+cv+(cy|(cw^h)^cx)+1309151649, eE) + cy
		*(*int32)(unsafe.Add(a, uint32(r))) = cz
		jU = *(*int32)(unsafe.Add(a, uint32(ek)))
		cA = base.I32_rotl(jU+cw+(cz|(cx^h)^cy)+-145523070, eB) + cz
		*(*int32)(unsafe.Add(a, uint32(b))) = cA
		jV = *(*int32)(unsafe.Add(a, uint32(er)))
		c9 = base.I32_rotl(jV+cx+(cA|(cy^h)^cz)+-1120210379, eC) + cA
		*(*int32)(unsafe.Add(a, uint32(n))) = c9
		jW = *(*int32)(unsafe.Add(a, uint32(eg)))
		eF = base.I32_rotl(jW+cy+(c9|(cz^h)^cA)+718787259, eD) + c9
		*(*int32)(unsafe.Add(a, uint32(o))) = eF
		jX = *(*int32)(unsafe.Add(a, uint32(ep)))
		fP = c9 + c0
		*(*int32)(unsafe.Add(a, uint32(n))) = fP
		fQ = eF + b6
		*(*int32)(unsafe.Add(a, uint32(o))) = fQ
		fR = cA + eM
		*(*int32)(unsafe.Add(a, uint32(b))) = fR
		fS = eF + v + base.I32_rotl(jX+cz+(eF|(cA^h)^c9)+-343485551, eE)
		*(*int32)(unsafe.Add(a, uint32(r))) = fS
		fT = fK + h
		if fT != 0 {
			e = e + 64
			fK = fT
			c0 = fP
			b6 = fQ
			v = fS
			eM = fR
			continue
		}
		break
		break
	}
	eN = 16
	fU = 0
	jY = m.G0
	fV = 128
	a3 = jY - fV
	m.G0 = a3
	Fn8114(m, b, b+80, fU)
	a = m.M
	base.MemoryFill(m, a3, fU, fV)
	base.MemoryCopy(m, a3, b+80, eN)
	jZ = 128
	*(*uint8)(unsafe.Add(a, uint32(a3+eN))) = uint8(jZ)
	fW = a3 + 17
	f2 = 64 + base.I64_extend_i32_u(eN)
	da = (55 - base.I32_wrap_i64(f2)) & 63
	if da == 0 {
	} else {
		if da == 0 {
		} else {
			base.MemoryFill(m, fW, int32(0), da)
		}
	}
	*(*int64)(unsafe.Add(a, uint32(fW+da))) = f2 << 3
	Fn8114(m, b, a3, int32(uint32(da+25)>>6))
	a = m.M
	m.G0 = a3 + 128
	j0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j0
	fX = 4
	j1 = *(*int32)(unsafe.Add(a, uint32(b+fX)))
	*(*int32)(unsafe.Add(a, uint32(l0+fX))) = j1
	fY = 8
	j2 = *(*int32)(unsafe.Add(a, uint32(b+fY)))
	*(*int32)(unsafe.Add(a, uint32(l0+fY))) = j2
	fZ = 12
	j3 = *(*int32)(unsafe.Add(a, uint32(b+fZ)))
	*(*int32)(unsafe.Add(a, uint32(l0+fZ))) = j3
	m.G0 = b + 208
	return
}
func Fn8220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bl, b, ai, Q, R, aj, ak, S, bm, bn, bo, al, am, bp, bq, br int32
	var an, ao, bs, bt, bu, ap, aq, bv, bw, bx, ar, T, U, as, at, V int32
	var by, bz, bA, au, av, bB, bC, bD, aw, ax, bE, bF, bG, ay, az, bH int32
	var bI, bJ, aA, aB, aC, aD, bK, aE, r, bL, aF, ad, aG, ae, aH, aI int32
	var aJ, aK, aL, aM, af, aN, aO, ag, aP, P, aQ, aR, aS, bM, aT, s int32
	var bN, W, bO, aU, aV, w, aW, ah, aX, aY, bP, aZ, x, bQ int32
	var a0, a1, X, t, a2, Y, a3, a4, a5, a6, a7, a8, Z, u, a9, aa int64
	var ba, bb, bc, bd, y, z, A, B, C, D, E, F, c, d, e, f int64
	var g, h, i, be, bf, ab, v, bg, ac, bh, bi, bj, bk, G, H, I int64
	var J, K, L, N, O, j, k, l, n, o, p, q int64
	_ = bO
	bl = m.G0
	b = bl - 544
	m.G0 = b
	ai = 128
	base.MemoryFill(m, b+416, int32(0), ai)
	if uint32(ai) < uint32(l2) {
		Fn8165(m, b+416, l1, l2)
		a = m.M
	} else {
		if l2 == 0 {
		} else {
			base.MemoryCopy(m, b+416, l1, l2)
		}
	}
	base.MemoryFill(m, b+288, int32(54), int32(128))
	Q = -128
	for {
		R = b + 288 + Q
		aj = 128
		ak = R + aj
		S = b + 416 + Q
		bm = int32(*(*uint8)(unsafe.Add(a, uint32(S+aj))))
		bn = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
		bo = bm ^ bn
		*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(bo)
		al = 129
		am = R + al
		bp = int32(*(*uint8)(unsafe.Add(a, uint32(S+al))))
		bq = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
		br = bp ^ bq
		*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(br)
		an = 130
		ao = R + an
		bs = int32(*(*uint8)(unsafe.Add(a, uint32(S+an))))
		bt = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
		bu = bs ^ bt
		*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(bu)
		ap = 131
		aq = R + ap
		bv = int32(*(*uint8)(unsafe.Add(a, uint32(S+ap))))
		bw = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
		bx = bv ^ bw
		*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bx)
		ar = Q + 4
		if ar != 0 {
			Q = ar
			continue
		}
		break
		break
	}
	base.MemoryFill(m, b+160, int32(92), int32(128))
	T = -128
	for {
		U = b + 160 + T
		as = 128
		at = U + as
		V = b + 416 + T
		by = int32(*(*uint8)(unsafe.Add(a, uint32(V+as))))
		bz = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
		bA = by ^ bz
		*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bA)
		au = 129
		av = U + au
		bB = int32(*(*uint8)(unsafe.Add(a, uint32(V+au))))
		bC = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
		bD = bB ^ bC
		*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(bD)
		aw = 130
		ax = U + aw
		bE = int32(*(*uint8)(unsafe.Add(a, uint32(V+aw))))
		bF = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
		bG = bE ^ bF
		*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(bG)
		ay = 131
		az = U + ay
		bH = int32(*(*uint8)(unsafe.Add(a, uint32(V+ay))))
		bI = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
		bJ = bH ^ bI
		*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(bJ)
		aA = T + 4
		if aA != 0 {
			T = aA
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 7640891576956012808
	if l4 != 0 {
		aF = 1
		ad = b + 288
		for {
			Fn8143(m, ad, b+96)
			a = m.M
			aG = aF + -1
			if aG != 0 {
				aF = aG
				ad = ad + 128
				continue
			}
			break
			break
		}
		ae = int32(uint32(l4) >> 7)
		aH = ae + -1
		aI = 0
		aJ = l4 & 127
		aK = base.B2i32(ae != aI) & base.B2i32(aJ == aI)
		if aK != 0 {
			aL = aH
		} else {
			aL = ae
		}
		aM = 7
		af = aL << (uint(aM) % 32)
		aN = int32(uint32(af) >> (uint(aM) % 32))
		if aN == 0 {
		} else {
			aO = aN
			ag = l3
			for {
				Fn8143(m, ag, b+96)
				a = m.M
				aP = aO + -1
				if aP != 0 {
					aO = aP
					ag = ag + 128
					continue
				}
				break
				break
			}
		}
		a7 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
		if aK != 0 {
			P = l4 - aH<<7
		} else {
			P = aJ
		}
		a8 = base.I64_extend_i32_u(af) + base.I64_extend_i32_u(P) + 128
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
		aQ = b + 32
		aR = b + 96
		aS = 0
		bM = m.G0
		aT = 256
		s = bM - aT
		m.G0 = s
		base.MemoryFill(m, s, aS, aT)
		Z = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
		u = *(*int64)(unsafe.Add(a, uint32(aQ)))
		if P == aS {
		} else {
			base.MemoryCopy(m, s, l3+af, P)
		}
		bN = 128
		*(*uint8)(unsafe.Add(a, uint32(s+P))) = uint8(bN)
		W = P + -112
		bO = base.B2i32(uint32(W) < 4294967167)
		if uint32(W) < 4294967167 {
			aU = 240
		} else {
			aU = 112
		}
		a9 = Z << 3
		aa = a9 | int64(uint64(u)>>61)
		ba = 56
		bb = 65280
		bc = 16711680
		bd = 4278190080
		*(*int64)(unsafe.Add(a, uint32(s+aU))) = aa<<(uint(ba)%64) | aa&bb<<40 | (aa&bc<<24 | aa&bd<<8) | (int64(uint64(Z)>>5)&bd | int64(uint64(Z)>>21)&bc | (int64(uint64(Z)>>37)&bb | int64(uint64(a9)>>(uint(ba)%64))))
		if uint32(W) < 4294967167 {
			aV = 248
		} else {
			aV = 120
		}
		*(*int64)(unsafe.Add(a, uint32(s+aV))) = u<<59 | u<<43&71776119061217280 | (u<<27&280375465082880 | u<<11&1095216660480) | (int64(uint64(u)>>5)&4278190080 | int64(uint64(u)>>21)&16711680 | (int64(uint64(u)>>37)&65280 | int64(uint64(u<<3)>>56)))
		Fn8143(m, s, aR)
		a = m.M
		if 4294967166 < uint32(W) {
		} else {
			Fn8143(m, s+128, aR)
			a = m.M
		}
		m.G0 = s + 256
	} else {
		a0 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
		a1 = 128
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
		aB = b + 16
		aC = 128
		aD = b + 96
		bK = m.G0
		aE = 256
		r = bK - aE
		m.G0 = r
		base.MemoryFill(m, r, int32(0), aE)
		X = *(*int64)(unsafe.Add(a, uint32(aB)+8))
		t = *(*int64)(unsafe.Add(a, uint32(aB)))
		base.MemoryCopy(m, r, b+288, aC)
		bL = 128
		*(*uint8)(unsafe.Add(a, uint32(r+aC))) = uint8(bL)
		a2 = X << 3
		Y = a2 | int64(uint64(t)>>61)
		a3 = 56
		a4 = 65280
		a5 = 16711680
		a6 = 4278190080
		*(*int64)(unsafe.Add(a, uint32(r+240))) = Y<<(uint(a3)%64) | Y&a4<<40 | (Y&a5<<24 | Y&a6<<8) | (int64(uint64(X)>>5)&a6 | int64(uint64(X)>>21)&a5 | (int64(uint64(X)>>37)&a4 | int64(uint64(a2)>>(uint(a3)%64))))
		*(*int64)(unsafe.Add(a, uint32(r+248))) = t<<59 | t<<43&71776119061217280 | (t<<27&280375465082880 | t<<11&1095216660480) | (int64(uint64(t)>>5)&4278190080 | int64(uint64(t)>>21)&16711680 | (int64(uint64(t)>>37)&65280 | int64(uint64(t<<3)>>56)))
		Fn8143(m, r, aD)
		a = m.M
		Fn8143(m, r+128, aD)
		a = m.M
		m.G0 = r + 256
	}
	w = b + 288
	y = *(*int64)(unsafe.Add(a, uint32(b+104)))
	z = *(*int64)(unsafe.Add(a, uint32(b+112)))
	A = *(*int64)(unsafe.Add(a, uint32(b+120)))
	B = *(*int64)(unsafe.Add(a, uint32(b+128)))
	C = *(*int64)(unsafe.Add(a, uint32(b+136)))
	D = *(*int64)(unsafe.Add(a, uint32(b+144)))
	E = *(*int64)(unsafe.Add(a, uint32(b+152)))
	F = *(*int64)(unsafe.Add(a, uint32(b+96)))
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	*(*int64)(unsafe.Add(a, uint32(w))) = F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(w)+56)) = E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = D<<(uint(c)%64) | D&d<<(uint(e)%64) | (D&f<<(uint(g)%64) | D&h<<(uint(i)%64)) | (int64(uint64(D)>>(uint(i)%64))&h | int64(uint64(D)>>(uint(g)%64))&f | (int64(uint64(D)>>(uint(e)%64))&d | int64(uint64(D)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = C<<(uint(c)%64) | C&d<<(uint(e)%64) | (C&f<<(uint(g)%64) | C&h<<(uint(i)%64)) | (int64(uint64(C)>>(uint(i)%64))&h | int64(uint64(C)>>(uint(g)%64))&f | (int64(uint64(C)>>(uint(e)%64))&d | int64(uint64(C)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = B<<(uint(c)%64) | B&d<<(uint(e)%64) | (B&f<<(uint(g)%64) | B&h<<(uint(i)%64)) | (int64(uint64(B)>>(uint(i)%64))&h | int64(uint64(B)>>(uint(g)%64))&f | (int64(uint64(B)>>(uint(e)%64))&d | int64(uint64(B)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = A<<(uint(c)%64) | A&d<<(uint(e)%64) | (A&f<<(uint(g)%64) | A&h<<(uint(i)%64)) | (int64(uint64(A)>>(uint(i)%64))&h | int64(uint64(A)>>(uint(g)%64))&f | (int64(uint64(A)>>(uint(e)%64))&d | int64(uint64(A)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = z<<(uint(c)%64) | z&d<<(uint(e)%64) | (z&f<<(uint(g)%64) | z&h<<(uint(i)%64)) | (int64(uint64(z)>>(uint(i)%64))&h | int64(uint64(z)>>(uint(g)%64))&f | (int64(uint64(z)>>(uint(e)%64))&d | int64(uint64(z)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = y<<(uint(c)%64) | y&d<<(uint(e)%64) | (y&f<<(uint(g)%64) | y&h<<(uint(i)%64)) | (int64(uint64(y)>>(uint(i)%64))&h | int64(uint64(y)>>(uint(g)%64))&f | (int64(uint64(y)>>(uint(e)%64))&d | int64(uint64(y)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b+96))) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(b+152))) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(b+144))) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(b+136))) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(b+128))) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(b+120))) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(b+112))) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(b+104))) = -4942790177534073029
	aW = 1
	ah = b + 160
	for {
		Fn8143(m, ah, b+96)
		a = m.M
		aX = aW + -1
		if aX != 0 {
			aW = aX
			ah = ah + 128
			continue
		}
		break
		break
	}
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	bf = 192
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	aY = 64
	bP = m.G0
	aZ = 256
	x = bP - aZ
	m.G0 = x
	base.MemoryFill(m, x, int32(0), aZ)
	ab = *(*int64)(unsafe.Add(a, uint32(b)+8))
	v = *(*int64)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, x, b+288, aY)
	bQ = 128
	*(*uint8)(unsafe.Add(a, uint32(x+aY))) = uint8(bQ)
	bg = ab << 3
	ac = bg | int64(uint64(v)>>61)
	bh = 56
	bi = 65280
	bj = 16711680
	bk = 4278190080
	*(*int64)(unsafe.Add(a, uint32(x+112))) = ac<<(uint(bh)%64) | ac&bi<<40 | (ac&bj<<24 | ac&bk<<8) | (int64(uint64(ab)>>5)&bk | int64(uint64(ab)>>21)&bj | (int64(uint64(ab)>>37)&bi | int64(uint64(bg)>>(uint(bh)%64))))
	*(*int64)(unsafe.Add(a, uint32(x+120))) = v<<59 | v<<43&71776119061217280 | (v<<27&280375465082880 | v<<11&1095216660480) | (int64(uint64(v)>>5)&4278190080 | int64(uint64(v)>>21)&16711680 | (int64(uint64(v)>>37)&65280 | int64(uint64(v<<3)>>56)))
	Fn8143(m, x, b+96)
	a = m.M
	m.G0 = x + 256
	G = *(*int64)(unsafe.Add(a, uint32(b+104)))
	H = *(*int64)(unsafe.Add(a, uint32(b+112)))
	I = *(*int64)(unsafe.Add(a, uint32(b+120)))
	J = *(*int64)(unsafe.Add(a, uint32(b+128)))
	K = *(*int64)(unsafe.Add(a, uint32(b+136)))
	L = *(*int64)(unsafe.Add(a, uint32(b+144)))
	N = *(*int64)(unsafe.Add(a, uint32(b+152)))
	O = *(*int64)(unsafe.Add(a, uint32(b+96)))
	j = 56
	k = 65280
	l = 40
	n = 16711680
	o = 24
	p = 4278190080
	q = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = O<<(uint(j)%64) | O&k<<(uint(l)%64) | (O&n<<(uint(o)%64) | O&p<<(uint(q)%64)) | (int64(uint64(O)>>(uint(q)%64))&p | int64(uint64(O)>>(uint(o)%64))&n | (int64(uint64(O)>>(uint(l)%64))&k | int64(uint64(O)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = N<<(uint(j)%64) | N&k<<(uint(l)%64) | (N&n<<(uint(o)%64) | N&p<<(uint(q)%64)) | (int64(uint64(N)>>(uint(q)%64))&p | int64(uint64(N)>>(uint(o)%64))&n | (int64(uint64(N)>>(uint(l)%64))&k | int64(uint64(N)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = L<<(uint(j)%64) | L&k<<(uint(l)%64) | (L&n<<(uint(o)%64) | L&p<<(uint(q)%64)) | (int64(uint64(L)>>(uint(q)%64))&p | int64(uint64(L)>>(uint(o)%64))&n | (int64(uint64(L)>>(uint(l)%64))&k | int64(uint64(L)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = K<<(uint(j)%64) | K&k<<(uint(l)%64) | (K&n<<(uint(o)%64) | K&p<<(uint(q)%64)) | (int64(uint64(K)>>(uint(q)%64))&p | int64(uint64(K)>>(uint(o)%64))&n | (int64(uint64(K)>>(uint(l)%64))&k | int64(uint64(K)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = J<<(uint(j)%64) | J&k<<(uint(l)%64) | (J&n<<(uint(o)%64) | J&p<<(uint(q)%64)) | (int64(uint64(J)>>(uint(q)%64))&p | int64(uint64(J)>>(uint(o)%64))&n | (int64(uint64(J)>>(uint(l)%64))&k | int64(uint64(J)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = I<<(uint(j)%64) | I&k<<(uint(l)%64) | (I&n<<(uint(o)%64) | I&p<<(uint(q)%64)) | (int64(uint64(I)>>(uint(q)%64))&p | int64(uint64(I)>>(uint(o)%64))&n | (int64(uint64(I)>>(uint(l)%64))&k | int64(uint64(I)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H<<(uint(j)%64) | H&k<<(uint(l)%64) | (H&n<<(uint(o)%64) | H&p<<(uint(q)%64)) | (int64(uint64(H)>>(uint(q)%64))&p | int64(uint64(H)>>(uint(o)%64))&n | (int64(uint64(H)>>(uint(l)%64))&k | int64(uint64(H)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G<<(uint(j)%64) | G&k<<(uint(l)%64) | (G&n<<(uint(o)%64) | G&p<<(uint(q)%64)) | (int64(uint64(G)>>(uint(q)%64))&p | int64(uint64(G)>>(uint(o)%64))&n | (int64(uint64(G)>>(uint(l)%64))&k | int64(uint64(G)>>(uint(j)%64))))
	m.G0 = b + 544
	return
}
func Fn8332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, j, b, h, e, w, P, Q, R, o, S, T, U, V, W, X int32
	var Y, p, Z, x, y, aa, ab, ac, q, k, d, l, i, ad, ae, af int32
	var ag, r, ah, ai, aj, ak, z, al, A, am, B, f, n, C, D, E int32
	var F, g, G, H, s, an, ao, I, ap, J, K, aq, ar, as, t, u int32
	var L, at, v, au, N, av, c int32
	O = m.G0
	j = O - 16
	m.G0 = j
	b = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	h = b + 80
	e = b + 92
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if w != P {
		o = w
		goto e
	}
	Q = Fn8251(m, h)
	a = m.M
	if Q != 0 {
		goto h
	}
	c = 0
a:
	m.G0 = j + 16
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l2
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if T != 0 {
		goto f
	}
	U = Fn8251(m, h)
	a = m.M
	if U == 0 {
		goto i
	}
f:
	V = *(*int32)(unsafe.Add(a, uint32(b+88)))
	W = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	X = m.T0[W].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, j+12, l3, e, V)
	a = m.M
	if uint32(X) < 2 {
		goto j
	}
	Y = Fn8251(m, h)
	a = m.M
	if Y != 0 {
		goto f
	}
i:
	c = 0
	goto a
h:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	o = R
	goto e
j:
	p = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if Z == p {
		c = p
		goto a
	}
	x = b + 92
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if y != aa {
		q = y
		goto k
	}
	ab = Fn8251(m, h)
	a = m.M
	if ab == 0 {
		c = p
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	q = ac
k:
	*(*int32)(unsafe.Add(a, uint32(x))) = q + 1
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(k)
	d = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if d == k {
		c = k
		goto a
	}
	l = d + 1
	i = Fn8252(m, l0, b+40, l, 12)
	a = m.M
	if i == 0 {
		c = k
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if ad == l {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b+96)))
	*(*int32)(unsafe.Add(a, uint32(b+92))) = ae
b:
	c = i
	goto a
l:
	af = *(*int32)(unsafe.Add(a, uint32(b+92)))
	*(*int32)(unsafe.Add(a, uint32(b+96))) = af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0+252))))
	if ag == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if r == 0 {
		goto b
	}
	if r != 120 {
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if ah != 109 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	if ai != 108 {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if aj != 110 {
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	if ak != 115 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	if z == 0 {
		goto m
	}
	if z == 58 {
		goto n
	}
c:
	B = r
	f = 0
o:
	if B&255 == 58 {
		g = f
		goto d
	}
	n = d + f
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if C != 58 {
		goto p
	}
	g = f + 1
d:
	G = 0
q:
	H = *(*int32)(unsafe.Add(a, uint32(b+88)))
	s = *(*int32)(unsafe.Add(a, uint32(b+92)))
	an = base.B2i32(uint32(g) <= uint32(H-s))
	if uint32(g) <= uint32(H-s) {
		goto r
	}
	ao = Fn8251(m, h)
	a = m.M
	if ao != 0 {
		goto q
	}
s:
	if an == 0 {
		c = G
		goto a
	}
	J = b + 92
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	aq = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if K != aq {
		t = K
		goto t
	}
	ar = Fn8251(m, h)
	a = m.M
	if ar == 0 {
		c = G
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	t = as
t:
	*(*int32)(unsafe.Add(a, uint32(J))) = t + 1
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(u)
	L = b + 96
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	v = Fn8252(m, l0, b+60, at, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+4))) = v
	if v == u {
		c = u
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if au != N {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+92)))
	*(*int32)(unsafe.Add(a, uint32(b+96))) = av
	goto b
g:
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(i+9))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(i+4))) = A
	goto b
n:
	al = Fn8252(m, l0, b+60, d+7, 8)
	a = m.M
	A = al
	goto g
m:
	A = b + 152
	goto g
v:
	g = f + 3
	goto d
w:
	g = f + 2
	goto d
p:
	if C == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n+3))))
	if D == 0 {
		goto b
	}
	if D == 58 {
		goto w
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n+4))))
	if E == 0 {
		goto b
	}
	if f == 2147483644 {
		c = 0
		goto a
	}
	if E == 58 {
		goto v
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n+5))))
	if F == 0 {
		goto b
	}
	B = F
	f = f + 4
	goto o
r:
	if g == 0 {
		goto x
	}
	base.MemoryCopy(m, s, l, g)
x:
	I = b + 92
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ap + g
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	goto b
}
func Fn8488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, d, l, J, K, L, N, o, O, p, q, r, s, h, P, t int32
	var i, Q, u, R, S, v, w, f, x, T, U, y, z, A, V, B int32
	var C, g, D, W, X, E, F, G, e, j, n, Y, Z, aa, ab, H int32
	var ac, I, b, c int32
	k = l2 - l1
	if !(2 <= k) {
		return -1
	}
	d = 0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	switch l + -216 {
	case 0, 1, 2, 3:
		goto d
	case 4, 5, 6, 7:
		b = l1
		c = d
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto b
	case 39:
		goto h
	default:
	}
	if l != 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+K+72))))
	switch L + -6 {
	case 0:
		goto i
	case 1:
		goto d
	default:
		b = l1
		c = d
	case 13:
		goto j
	case 16, 18:
		goto e
	case 23:
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	return c
k:
	e = q
	j = r
l:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	switch n + -216 {
	case 0, 1, 2, 3:
		goto f
	case 4, 5, 6, 7:
		b = e
		c = d
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto c
	case 39:
		goto m
	default:
	}
	if n != 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+Z))))
	switch aa + -6 {
	case 0:
		goto n
	case 1:
		goto f
	default:
		b = e
		c = d
		goto a
	case 12:
		goto o
	case 16, 18, 19, 20, 21:
		goto g
	case 23:
		goto c
	}
j:
	s = 2
	h = l1 + s
	if s <= l2-h {
		goto p
	}
	return -1
d:
	if 4 <= uint32(k) {
		b = l1
		c = d
		goto a
	}
	return -2
i:
	if k != 2 {
		b = l1
		c = d
		goto a
	}
	return -2
e:
	p = 2
	q = l1 + p
	r = l2 - q
	if p <= r {
		goto k
	}
	return -1
b:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[134]))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	O = *(*int32)(unsafe.Add(a, uint32(N<<5|int32(uint32(o)>>3)&28)+uint32(_consts[135])))
	if int32(uint32(O)>>(uint(o)%32))&1 == 0 {
		b = l1
		c = d
		goto a
	}
	goto e
h:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(J) <= 253 {
		goto b
	}
	b = l1
	c = d
	goto a
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if P != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = h
		return 0
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if t != 120 {
		goto q
	}
	i = l1 + 4
	if 2 <= l2-i {
		goto r
	}
	return -1
q:
	A = l0 + 72
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A+t))))
	if V == 25 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	return 0
r:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if Q != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = i
		return 0
	}
	u = l0 + 72
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(u+R))))
	if S&254 != 24 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = i
		return 0
	}
	v = l1 + 6
	w = l2 - v
	if !(2 <= w) {
		return -1
	}
	f = v
	x = w
t:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if T != 0 {
		b = f
		c = d
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(u+U))))
	if uint32(y+-24) < 2 {
		goto u
	}
	if y != 18 {
		b = f
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 2
	return 10
v:
	return -1
u:
	z = x + -2
	if 1 < z {
		f = f + 2
		x = z
		goto t
	}
	goto v
s:
	B = l1 + 4
	C = l2 - B
	if !(2 <= C) {
		return -1
	}
	g = B
	D = C
w:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if W != 0 {
		b = g
		c = d
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(A+X))))
	if E != 25 {
		goto x
	}
	F = 2
	G = D + -2
	if F <= G {
		g = g + F
		D = G
		goto w
	}
	return -1
x:
	if E != 18 {
		b = g
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 2
	return 10
o:
	b = e + 2
	c = 9
	goto a
f:
	if 4 <= uint32(j) {
		b = e
		c = d
		goto a
	}
	return -2
n:
	if j != 2 {
		b = e
		c = d
		goto a
	}
	return -2
y:
	return -1
g:
	I = j + -2
	if 1 < I {
		e = e + 2
		j = I
		goto l
	}
	goto y
c:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[136]))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ac = *(*int32)(unsafe.Add(a, uint32(ab<<5|int32(uint32(H)>>3)&28)+uint32(_consts[135])))
	if int32(uint32(ac)>>(uint(H)%32))&1 == 0 {
		b = e
		c = d
		goto a
	}
	goto g
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(Y) <= 253 {
		goto c
	}
	b = e
	c = d
	goto a
}
func Fn8516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, d, l, L, N, O, P, o, p, Q, q, r, s, t, h, R int32
	var u, i, S, v, T, U, w, x, f, y, V, W, z, A, B, X int32
	var C, D, g, E, Y, Z, F, G, H, e, j, n, aa, ab, ac, ad int32
	var I, J, ae, K, b, c int32
	k = l2 - l1
	if !(2 <= k) {
		return -1
	}
	d = 0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch l + -216 {
	case 0, 1, 2, 3:
		goto d
	case 4, 5, 6, 7:
		b = l1
		c = d
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto b
	case 39:
		goto h
	default:
	}
	if l != 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0+N+72))))
	switch O + -6 {
	case 0:
		goto i
	case 1:
		goto d
	default:
		b = l1
		c = d
	case 13:
		goto j
	case 16, 18:
		goto e
	case 23:
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	return c
k:
	e = r
	j = s
l:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch n + -216 {
	case 0, 1, 2, 3:
		goto f
	case 4, 5, 6, 7:
		b = e
		c = d
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto c
	case 39:
		goto m
	default:
	}
	if n != 0 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+ab))))
	switch ac + -6 {
	case 0:
		goto n
	case 1:
		goto f
	default:
		b = e
		c = d
		goto a
	case 12:
		goto o
	case 16, 18, 19, 20, 21:
		goto g
	case 23:
		goto c
	}
j:
	t = 2
	h = l1 + t
	if t <= l2-h {
		goto p
	}
	return -1
d:
	if 4 <= uint32(k) {
		b = l1
		c = d
		goto a
	}
	return -2
i:
	if k != 2 {
		b = l1
		c = d
		goto a
	}
	return -2
e:
	q = 2
	r = l1 + q
	s = l2 - r
	if q <= s {
		goto k
	}
	return -1
b:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[134]))))
	o = 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	Q = *(*int32)(unsafe.Add(a, uint32(P<<5|int32(uint32(p)>>3)&28)+uint32(_consts[135])))
	if int32(uint32(Q)>>(uint(p)%32))&o == 0 {
		b = l1
		c = d
		goto a
	}
	goto e
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if uint32(L) <= 253 {
		goto b
	}
	b = l1
	c = d
	goto a
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if R != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = h
		return 0
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if u != 120 {
		goto q
	}
	i = l1 + 4
	if 2 <= l2-i {
		goto r
	}
	return -1
q:
	B = l0 + 72
	X = int32(*(*uint8)(unsafe.Add(a, uint32(B+u))))
	if X == 25 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	return 0
r:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if S != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = i
		return 0
	}
	v = l0 + 72
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v+T))))
	if U&254 != 24 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = i
		return 0
	}
	w = l1 + 6
	x = l2 - w
	if !(2 <= x) {
		return -1
	}
	f = w
	y = x
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if V != 0 {
		b = f
		c = d
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(v+W))))
	if uint32(z+-24) < 2 {
		goto u
	}
	if z != 18 {
		b = f
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 2
	return 10
v:
	return -1
u:
	A = y + -2
	if 1 < A {
		f = f + 2
		y = A
		goto t
	}
	goto v
s:
	C = l1 + 4
	D = l2 - C
	if !(2 <= D) {
		return -1
	}
	g = C
	E = D
w:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Y != 0 {
		b = g
		c = d
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(B+Z))))
	if F != 25 {
		goto x
	}
	G = 2
	H = E + -2
	if G <= H {
		g = g + G
		E = H
		goto w
	}
	return -1
x:
	if F != 18 {
		b = g
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 2
	return 10
o:
	b = e + 2
	c = 9
	goto a
f:
	if 4 <= uint32(j) {
		b = e
		c = d
		goto a
	}
	return -2
n:
	if j != 2 {
		b = e
		c = d
		goto a
	}
	return -2
y:
	return -1
g:
	K = j + -2
	if 1 < K {
		e = e + 2
		j = K
		goto l
	}
	goto y
c:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[136]))))
	I = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e+I))))
	ae = *(*int32)(unsafe.Add(a, uint32(ad<<5|int32(uint32(J)>>3)&28)+uint32(_consts[135])))
	if int32(uint32(ae)>>(uint(J)%32))&I == 0 {
		b = e
		c = d
		goto a
	}
	goto g
m:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if uint32(aa) <= 253 {
		goto c
	}
	b = e
	c = d
	goto a
}
func Fn8832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var T, b, U, V, e, W, X, Y, w, x, j, Z, k, aa, f, ab int32
	var l, ac, ad, ae, n, y, z, A, B, af, u, o, C, ag, g, D int32
	var ah, ai, E, aj, ak, al, d, v, am, an, ao, F, G, ap, p, aq int32
	var ar, H, q, as, at, au, av, h, I, J, aw, ax, ay, az, r, K int32
	var aA, L, c, aB, i, s, N, O, P, Q, R, t int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, S, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8 int64
	T = m.G0
	b = T - 96
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l6)+168))
	if U == -2147483647 {
		goto k
	}
	Fn8828(m, b+8, l3, l2, l6)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V == 0 {
		goto l
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 96
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
k:
	Fn9148(m, b+8, l3, l2, l6)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if af != 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8828(m, b+8, l5, l4, l6)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ag != 1 {
		goto n
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	if 4294967293 < uint32(C+-1) {
		goto a
	}
	Fn12726(m, o)
	a = m.M
	goto a
l:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8828(m, b+8, l5, l4, l6)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if W != 1 {
		goto o
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[137]))
	if X < Y {
		goto p
	}
	Fn8601(m, e)
	a = m.M
	goto a
o:
	j = b + 8
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = m.G0
	f = aa - 48
	m.G0 = f
	ab = Fn1807(m, Z, e, k)
	a = m.M
	if -1 < ab {
		S = 0
		goto q
	}
	l = Fn4125(m)
	a = m.M
	if l == 0 {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ad = *(*int32)(unsafe.Add(a, _consts[138]))
	if ad == 2 {
		goto s
	}
	Fn8564(m, f+47)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, _consts[139]))
	if ac == ae {
		goto t
	}
	Fn8565(m, f+8, l)
	a = m.M
u:
	n = f + 8
	aK = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aN
	S = 1
q:
	*(*int64)(unsafe.Add(a, uint32(j))) = S
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
e:
	m.G0 = f + 48
	aO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if aO != 1 {
		goto c
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
p:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
t:
	Fn8570(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8566(m, f+8)
	a = m.M
	goto u
m:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	goto a
n:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if -1 < u {
		goto v
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ai, 16907809)
	a = m.M
	d = ah
b:
	if d == 0 {
		goto w
	}
	if !(C < 1) {
		Fn12726(m, o)
		a = m.M
	}
	v = *(*int32)(unsafe.Add(a, uint32(D+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if am&32 != 0 {
		goto x
	}
	if v == 20193232 {
		goto y
	}
	an = Fn2627(m, v, 20193232)
	a = m.M
	if an == 0 {
		goto z
	}
y:
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ao, 16792923)
	a = m.M
	p = -1
f:
	if -1 < p {
		goto g
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	H = ar + 88
	q = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aq
	if q == 0 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)+4))
	at = *(*int32)(unsafe.Add(a, _consts[138]))
	if at == 2 {
		goto B
	}
	au = 0
	av = m.G0
	h = av - 16
	m.G0 = h
	I = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = au
	J = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b + 95
	aw = *(*int32)(unsafe.Add(a, _consts[138]))
	if aw != 2 {
		goto C
	}
	Fn4273(m, J)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = I
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if ay == ax {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = h + 16
B:
	az = *(*int32)(unsafe.Add(a, _consts[139]))
	if as == az {
		goto D
	}
	r = b + 56
	K = 0
	aA = m.G0
	L = 48
	c = aA - L
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(K)
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aB)
	Fn11411(m, c+36, c+47)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = a0
	m.G0 = c + L
g:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto i
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto i
	}
	Fn2144(m, g)
	a = m.M
i:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto j
	}
	Fn2144(m, d)
	a = m.M
j:
	if -1 < p {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	t = b + 56
	a1 = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	goto a
D:
	Fn8570(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if o != 0 {
		E = 0
		aj = Fn3050(m, o, u, 1, E, E)
		a = m.M
		d = aj
		goto b
	}
	if u == 0 {
		d = 20275416
		goto b
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, al, 16907861)
	a = m.M
	d = ak
	goto b
x:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
E:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
F:
	ap = Fn1792(m, D, d, g)
	a = m.M
	p = ap
	goto f
z:
	Fn4147(m, 16960634, 2799)
	a = m.M
	p = -1
	goto f
A:
	i = b + 56
	s = Fn12722(m, 8)
	a = m.M
	if s != 0 {
		goto G
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn11406(m, h+4)
	a = m.M
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(s))) = 19765396
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(N)
	goto g
}
func Fn8855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a8, b, a9, ba, bb, z, k, bc, c, A, ae, af, bd, ag, ah, B int32
	var C, be, bf, bg, bh, bi, D, ai, bj, bk, l, bl, n, bm, d, E int32
	var aj, ak, bn, al, am, F, G, bo, bp, bq, br, bs, H, bt, bu, j int32
	var an, bv, ao, bw, g, o, ap, aq, ar, as, bx, at, by, I, p, bz int32
	var e, J, au, av, bA, aw, ax, K, L, bB, bC, bD, bE, bF, N, bG int32
	var bH, bI, bJ, ay, O, h, bK, q, az, bL, r, bM, P, bN, aA, aB int32
	var s, Q, aC, t, R, aD, bO, aE, aF, S, bP, u, v, aG, aH, T int32
	var aI, aJ, aK, aL, aM, aN, aO, bQ, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var U, i, bR, w, aX, bS, x, bT, V, bU, aY, y, bV, W, aZ, bW int32
	var X, bX, bY, Y, a0, a1, bZ, f, Z, a2, a3, b0, a4, a5, aa, ab int32
	var b1, b2, b3, b4, b5, ac, b6, b7, a6, b8, b9, ad int32
	var a7, ca int64
	a8 = m.G0
	b = a8 - 64
	m.G0 = b
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if a9 != 1 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = ba
l:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bl != l {
		H = l
		goto d
	}
	n = 1
	bm = m.G0
	d = bm - 16
	m.G0 = d
	E = n + l
	if uint32(n) <= uint32(E) {
		goto m
	}
	aj = 0
	Fn8633(m, aj, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bb != z {
		D = z
		goto e
	}
	k = 1
	bc = m.G0
	c = bc - 16
	m.G0 = c
	A = k + z
	if uint32(k) <= uint32(A) {
		goto n
	}
	ae = 0
	Fn8633(m, ae, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = D + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = 45
	*(*uint8)(unsafe.Add(a, uint32(bj+D))) = uint8(bk)
	l = ai
	goto l
o:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = bi
	goto e
n:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = 8
	ah = af << 1
	if uint32(A) < uint32(ah) {
		goto p
	}
	B = A
q:
	if uint32(B) < uint32(ag) {
		goto r
	}
	C = B
s:
	Fn8635(m, c+4, af, bd, C, k, k)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if be != 1 {
		goto t
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, bf, bg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	B = ah
	goto q
r:
	C = ag
	goto s
t:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bh
	m.G0 = c + 16
	goto o
d:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = 80
	*(*uint8)(unsafe.Add(a, uint32(bt+H))) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto f
	}
	an = base.I32_div_u_s(j, int32(365))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	if uint32(j) <= 364 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(b+48)
	bv = Fn8682(m, l1, 19618064, 16968915, b+32)
	a = m.M
	if bv != 0 {
		goto a
	}
u:
	ao = j - an*365
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	if ao == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(b+56)
	bw = Fn8682(m, l1, 19618064, 16993001, b+32)
	a = m.M
	if bw != 0 {
		goto a
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g|o == 0 {
		goto b
	}
	ap = 3600
	aq = base.I32_div_u_s(g, ap)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	ar = g - aq*ap
	as = 60
	bx = base.I32_div_u_s(ar&65535, as)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bx
	at = base.I32_rem_u_s(g, as)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if by != I {
		N = I
		goto g
	}
	p = 1
	bz = m.G0
	e = bz - 16
	m.G0 = e
	J = p + I
	if uint32(p) <= uint32(J) {
		goto v
	}
	au = 0
	Fn8633(m, au, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = bs
	goto d
m:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = 8
	am = ak << 1
	if uint32(E) < uint32(am) {
		goto x
	}
	F = E
y:
	if uint32(F) < uint32(al) {
		goto z
	}
	G = F
A:
	Fn8635(m, d+4, ak, bn, G, n, n)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bo != 1 {
		goto B
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, bp, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	F = am
	goto y
z:
	G = al
	goto A
B:
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = br
	m.G0 = d + 16
	goto w
c:
	m.G0 = b + 64
	return ad
a:
	ad = 1
	goto c
b:
	if g|j|o != 0 {
		ad = 0
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 < uint32(bY-Y) {
		ac = Y
		goto h
	}
	a0 = 3
	a1 = 1
	bZ = m.G0
	f = bZ - 16
	m.G0 = f
	Z = a0 + Y
	if uint32(a0) <= uint32(Z) {
		goto C
	}
	a2 = 0
	Fn8633(m, a2, a2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N + 1
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = 84
	*(*uint8)(unsafe.Add(a, uint32(bG+N))) = uint8(bH)
	if uint32(g) <= 3599 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(b+20)
	bI = Fn8682(m, l1, 19618064, 16988172, b+32)
	a = m.M
	if bI != 0 {
		goto a
	}
D:
	if uint32(ar) < 60 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(b+24)
	bJ = Fn8682(m, l1, 19618064, 16986136, b+32)
	a = m.M
	if bJ != 0 {
		goto a
	}
E:
	if at|o == 0 {
		goto b
	}
	a7 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7 | base.I64_extend_i32_u(b+28)
	ay = 16780778
	O = b + 32
	if O&1 == 0 {
		goto F
	}
	h = int32(uint32(O) >> 1)
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(h) <= uint32(bK-q) {
		goto G
	}
	az = 1
	Fn8631(m, l1, q, h, az, az)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = bL
H:
	if h == 0 {
		P = r
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, bM+r, ay, h)
	P = r
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P + h
	aA = 0
I:
	if aA != 0 {
		goto a
	}
	if o == 0 {
		goto J
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7 | base.I64_extend_i32_u(l0+8)
	s = b + 32
	Q = b + 56
	aC = 1
	if Q&aC == aB {
		goto K
	}
	t = int32(uint32(Q) >> 1)
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(6-R) < uint32(t) {
		aD = aC
		goto L
	}
	if t == 0 {
		goto M
	}
	base.MemoryCopy(m, s+R+4, int32(20102502), t)
M:
	*(*int32)(unsafe.Add(a, uint32(s))) = R + t
	aD = 0
L:
	aE = aD
N:
	if aE != 0 {
		goto a
	}
	aF = b + 8
	S = b + 36
	bP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	u = bP
O:
	if u != 0 {
		goto P
	}
	aV = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aF))) = S
	ca = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+48)
	aW = 16777398
	U = b + 56
	if U&1 == 0 {
		goto R
	}
	i = int32(uint32(U) >> 1)
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(i) <= uint32(bR-w) {
		goto S
	}
	aX = 1
	Fn8631(m, l1, w, i, aX, aX)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = bS
T:
	if i == 0 {
		V = x
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, bT+x, aW, i)
	V = x
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V + i
	aY = 0
U:
	if aY != 0 {
		goto a
	}
J:
	y = 1
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(y) <= uint32(bV-W) {
		goto V
	}
	aZ = 1
	Fn8631(m, l1, W, y, aZ, aZ)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = bW
W:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, bX+X, int32(20102510), y)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X + y
	goto b
X:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = bF
	goto g
v:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = 8
	ax = av << 1
	if uint32(J) < uint32(ax) {
		goto Y
	}
	K = J
Z:
	if uint32(K) < uint32(aw) {
		goto aa
	}
	L = K
ab:
	Fn8635(m, e+4, av, bA, L, p, p)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bB != 1 {
		goto ac
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, bC, bD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	K = ax
	goto Z
aa:
	L = aw
	goto ab
ac:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bE
	m.G0 = e + 16
	goto X
F:
	bN = Fn8682(m, l1, 19618064, ay, O)
	a = m.M
	aA = bN
	goto I
G:
	if h == 0 {
		P = q
		goto i
	}
	r = q
	goto H
K:
	bO = Fn8682(m, s, 20102808, 20102502, Q)
	a = m.M
	aE = bO
	goto N
ad:
	aV = u
	goto Q
P:
	v = S + u
	aG = -1
	aH = v + aG
	T = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	if aG < T {
		aT = aH
		aU = T
		goto ae
	}
	aI = v + -2
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	aK = base.I32_extend8_s(aJ)
	if aK < -64 {
		goto af
	}
	aR = aI
	aS = aJ & 31
ag:
	aT = aR
	aU = aS<<6 | T&63
ae:
	if aU == 48 {
		u = aT - S
		goto O
	}
	goto ad
af:
	aL = v + -3
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aN = base.I32_extend8_s(aM)
	if aN < -64 {
		goto ah
	}
	aP = aL
	aQ = aM & 15
ai:
	aR = aP
	aS = aQ<<6 | aK&63
	goto ag
ah:
	aO = v + -4
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aP = aO
	aQ = bQ&7<<6 | aN&63
	goto ai
R:
	bU = Fn8682(m, l1, 19618064, aW, U)
	a = m.M
	aY = bU
	goto U
S:
	if i == 0 {
		V = w
		goto j
	}
	x = w
	goto T
V:
	X = W
	goto W
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ac + 3
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = b7 + ac
	b8 = int32(*(*uint16)(unsafe.Add(a, _consts[141])))
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(b8)
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	*(*uint8)(unsafe.Add(a, uint32(a6)+2)) = uint8(b9)
	ad = b6
	goto c
aj:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = b5
	goto h
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = 8
	a5 = a3 << 1
	if uint32(Z) < uint32(a5) {
		goto ak
	}
	aa = Z
al:
	if uint32(aa) < uint32(a4) {
		goto am
	}
	ab = aa
an:
	Fn8635(m, f+4, a3, b0, ab, a1, a1)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if b1 != 1 {
		goto ao
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, b2, b3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	aa = a5
	goto al
am:
	ab = a4
	goto an
ao:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b4
	m.G0 = f + 16
	goto aj
}
func Fn8932(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, c, b, A, q, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, h, i, P, Q, R, S, j, k, T, U, V, W, X, l int32
	var r, Y, n, s, Z, o, t, u, d, aa, ab, f, g, v, ac, ad int32
	var ae, w, af, ag, x, ah, ai, p, e, y int32
	z = m.G0
	c = z - 32
	m.G0 = c
	b = l0
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch A {
	default:
	case 1:
		goto i
	case 2, 5, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 20, 21, 22, 23, 24, 25, 26, 29, 30, 31, 32, 33, 34, 36, 37, 40, 42, 46, 47:
		e = 0
		goto a
	case 3:
		goto j
	case 4:
		goto k
	case 6:
		goto l
	case 7, 27, 28, 45, 48:
		goto c
	case 18, 19:
		goto m
	case 35:
		goto n
	case 38:
		goto o
	case 39:
		goto p
	case 41:
		goto q
	case 43:
		goto r
	case 44:
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if q == 0 {
		goto t
	}
	B = Fn8932(m, q+8)
	a = m.M
	if B != 0 {
		goto c
	}
t:
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = C
u:
	b = y + 8
	goto b
a:
	m.G0 = c + 32
	return e & 1
e:
	if p != 0 {
		y = p
		goto u
	}
	e = 0
	goto a
v:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+17))))
	e = ai
	goto a
c:
	e = 1
	goto a
s:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if X == 3 {
		goto v
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if l != 0 {
		goto w
	}
	r = 1
x:
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(r)
	if l != 0 {
		x = 17063712
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if Y == 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 17
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 31
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 12
	n = b + 16
	s = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32(s) < 2 {
		goto y
	}
	switch s + -2 {
	default:
	case 1:
		goto h
	}
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = W
	goto e
q:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = V
	goto e
p:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = S
	k = R << 2
z:
	if k != 0 {
		goto A
	}
	e = 0
	goto a
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = O
	i = N << 2
B:
	if i != 0 {
		goto C
	}
	e = 0
	goto a
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b = L + 8
	goto b
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b = K + 8
	goto b
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b = J + 8
	goto b
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b = I + 8
	goto b
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+64))
	b = H + 8
	goto b
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = Fn8932(m, D+8)
	a = m.M
	if E != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b = F + 8
	goto b
C:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = Fn8932(m, P+8)
	a = m.M
	if Q == 0 {
		h = h + 4
		i = i + -4
		goto B
	}
	e = 1
	goto a
A:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	U = Fn8932(m, T+8)
	a = m.M
	if U == 0 {
		j = j + 4
		k = k + -4
		goto z
	}
	e = 1
	goto a
w:
	r = l
	goto x
f:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	e = ah
	goto a
g:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(ag)
	x = b + 17
	goto f
d:
	Fn8624(m, 19581788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn8928(m, 19600292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn8624(m, 19763432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto g
y:
	Z = 2
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(Z)
	o = *(*int32)(unsafe.Add(a, uint32(c+24)))
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	if t == u {
		goto E
	}
	d = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if d == -1 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	f = ab
F:
	if f == 0 {
		goto d
	}
	if f <= -1 {
		goto D
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == f {
		goto G
	}
	v = g
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if g != f {
		f = g
		goto F
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if ac != 3 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = Fn8932(m, ad+8)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + -1
	if w != 1 {
		goto I
	}
	Fn8927(m, d)
	a = m.M
I:
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ae)
	af = 3
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(af)
	goto h
G:
	v = f + 1
	goto H
}
func Fn8938(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aW, b, V, h, c, W, aX, aY, d, aZ, X, a0, a1, a2, Y, Z int32
	var a3, a4, C, a5, D, aa, q, ab, ac, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, E, bf, bg, bh, ad, k, bi, bj, ae, F, y, G, H, af int32
	var ag, ah, I, ai, bk, aj, J, K, bl, bm, ak, l, bn, bo, al, z int32
	var r, bp, bq, br, e, am, bs, bt, an, ao, L, ap, A, bu, bv, aq int32
	var ar, as, bw, at, s, bx, by, au, av, bz, bA, t, bB, bC, aw, ax int32
	var N, bD, bE, i, O, ay, bF, az, P, bG, bH, bI, bJ, bK, u, bL int32
	var n, aA, bM, f, aB, bN, bO, aC, aD, Q, aE, B, bP, bQ, aF, aG int32
	var aH, bR, aI, v, bS, bT, aJ, aK, bU, bV, w, bW, bX, aL, aM, R int32
	var bY, bZ, j, S, aN, b0, aO, T, b1, b2, b3, b4, b5, x, b6, aP int32
	var aQ, aR, aS, b7, o, aT, b8, p, b9, g int32
	var U, aU, ca, cb, cc, cd, ce, cf, cg, ch, ci, aV int64
	aW = m.G0
	b = aW - 80
	m.G0 = b
	if l2 == 0 {
		goto u
	}
	V = b + 12
	h = l0 + 144
	c = l1
	W = l2 << 5
v:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c+28))))
	if aX == 3 {
		goto w
	}
	aY = m.G0
	d = aY - 16
	m.G0 = d
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(X)
	if aZ != X {
		goto l
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = a0
	a2 = Fn4272(m)
	a = m.M
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(Y)
	if Y == Z {
		goto x
	}
	Fn4273(m, a2)
	a = m.M
	a3 = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = a1
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if a4 == a3 {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	U = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if U == 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = U
	C = *(*int32)(unsafe.Add(a, _consts[143]))
	if 2 < uint32(C) {
		goto z
	}
	a5 = Fn11390(m, C)
	a = m.M
	q = a5
A:
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + -1
	aU = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if ab != 1 {
		goto B
	}
	Fn11391(m, q)
	a = m.M
B:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aU
	if U == aU {
		goto C
	}
y:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ac)
	a6 = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = ac
	a7 = Fn4272(m)
	a = m.M
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if a8 == 3 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	Fn11404(m, c+28, d+8)
	a = m.M
D:
	Fn4273(m, a7)
	a = m.M
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = a6
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if ba == a9 {
		goto E
	}
	Fn8563(m)
	a = m.M
E:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bb != 1 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bc != 0 {
		goto m
	}
	m.G0 = d + 16
	E = c + 24
F:
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if bg == 3 {
		ae = 20514912
		goto G
	}
	bh = m.G0
	ad = 16
	k = bh - ad
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 19606848
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	Fn8573(m, b+8, 20514872, 4618, 19579947, 36, k+4)
	a = m.M
	m.G0 = k + ad
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bi != 0 {
		goto H
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ae = bj
G:
	F = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)))
	if F == y {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(F+172)))
	if G != 0 {
		goto I
	}
	H = F
J:
	if H != y {
		goto K
	}
	K = 1
o:
	if K != 0 {
		goto n
	}
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if bl == 3 {
		al = 20514912
		goto L
	}
	bm = m.G0
	ak = 16
	l = bm - ak
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 19606848
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	Fn8573(m, b+8, 20514872, 4618, 19579947, 36, l+4)
	a = m.M
	m.G0 = l + ak
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bn != 0 {
		goto M
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = bo
L:
	z = *(*int32)(unsafe.Add(a, uint32(al)))
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741824 <= r {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = r + 1
	if r == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = r
	if r != 0 {
		goto f
	}
	Fn2144(m, z)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 48
	bp = Fn8814(m, c, b+60)
	a = m.M
	if bp != 0 {
		goto N
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bq
	ca = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(V))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+156)))
	if br != 0 {
		goto O
	}
	e = b + 8
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 2 {
		goto g
	}
	if am != 0 {
		goto P
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bs == 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = bt
Q:
	Fn12725(m, at)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if s == 0 {
		goto b
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[137]))
	if bx < by {
		goto R
	}
	Fn8601(m, s)
	a = m.M
b:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bz < 1 {
		goto S
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn12725(m, bA)
	a = m.M
S:
	t = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if t == 0 {
		goto c
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[137]))
	if bB < bC {
		goto T
	}
	Fn8601(m, t)
	a = m.M
a:
	aR = W + -32
	if aR != 0 {
		c = c + 32
		W = aR
		goto v
	}
u:
	m.G0 = b + 80
	return
N:
	b9 = m.G0
	g = b9 - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 79
	aV = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aV)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aV)%64) | base.I64_extend_i32_u(g)
	Fn8594(m, 16780435, g+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aT = 16
	b8 = m.G0
	p = b8 - aT
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 36
	*(*int32)(unsafe.Add(a, uint32(p))) = 19579947
	Fn11408(m, b+aT)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(p)
	Fn8594(m, 16963262, p+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aS = 16
	b7 = m.G0
	o = b7 - aS
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 36
	*(*int32)(unsafe.Add(a, uint32(o))) = 19579947
	Fn11408(m, b+aS)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(o)
	Fn8594(m, 16963262, o+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bd = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bd != 1 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if be != 0 {
		goto p
	}
	E = c + 24
	goto F
m:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn11405(m, d, d+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10203(m, d+8, 17063712, 20103702, 20103736)
	a = m.M
	goto q
z:
	D = C + -8
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
	if aa <= -1 {
		goto q
	}
	q = D
	goto A
n:
	n = *(*int32)(unsafe.Add(a, uint32(E)))
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aA + 1
U:
	Fn8902(m, b+8, n+36)
	a = m.M
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+156)))
	if bM != 0 {
		goto V
	}
	f = b + 8
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if aB == 2 {
		goto h
	}
	if aB != 0 {
		goto W
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bN == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aI = bO
X:
	Fn12725(m, aI)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if v == 0 {
		goto d
	}
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[137]))
	if bS < bT {
		goto Y
	}
	Fn8601(m, v)
	a = m.M
d:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bU < 1 {
		goto Z
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Fn12725(m, bV)
	a = m.M
Z:
	w = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if w == 0 {
		goto e
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[137]))
	if bW < bX {
		goto aa
	}
	Fn8601(m, w)
	a = m.M
r:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto a
	}
	Fn2144(m, n)
	a = m.M
	goto a
i:
	K = J
	goto o
I:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if ah < 1 {
		J = ag
		goto i
	}
	I = G + 16
	ai = ah
ab:
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if bk == y {
		goto ac
	}
	aj = ai + -1
	if aj == 0 {
		J = ag
		goto i
	}
	I = I + 4
	ai = aj
	goto ab
ad:
	J = base.B2i32(y == 20217688)
	goto i
K:
	af = *(*int32)(unsafe.Add(a, uint32(H+128)))
	if af != 0 {
		H = af
		goto J
	}
	goto ad
ac:
	K = 1
	goto o
O:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if N != bD {
		goto s
	}
	bE = m.G0
	i = bE - 16
	m.G0 = i
	O = 4
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	az = ay << 1
	if uint32(O) < uint32(az) {
		goto ae
	}
	P = O
af:
	Fn8635(m, i+O, ay, bF, P, 4, 36)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bG != 1 {
		goto ag
	}
	bH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, bH, bI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ao == 0 {
		goto ah
	}
	L = an
	ap = ao
ai:
	A = *(*int32)(unsafe.Add(a, uint32(L)))
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[137]))
	if bu < bv {
		goto aj
	}
	Fn8601(m, A)
	a = m.M
j:
	as = ap + -1
	if as != 0 {
		L = L + 4
		ap = as
		goto ai
	}
ah:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bw == 0 {
		goto g
	}
	at = an
	goto Q
aj:
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	if ar != 0 {
		goto j
	}
	Fn2144(m, A)
	a = m.M
	goto j
R:
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto b
	}
	Fn2144(m, s)
	a = m.M
	goto b
c:
	goto a
T:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto c
	}
	Fn2144(m, t)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = N + 1
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	u = bK + N*36
	cb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = ce
	bL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = bL
	goto a
ae:
	P = az
	goto af
ag:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bJ
	m.G0 = i + 16
	goto s
V:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if R != bY {
		goto t
	}
	bZ = m.G0
	j = bZ - 16
	m.G0 = j
	S = 4
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aO = aN << 1
	if uint32(S) < uint32(aO) {
		goto ak
	}
	T = S
al:
	Fn8635(m, j+S, aN, b0, T, 4, 36)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if b1 != 1 {
		goto am
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, b2, b3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aD == 0 {
		goto an
	}
	Q = aC
	aE = aD
ao:
	B = *(*int32)(unsafe.Add(a, uint32(Q)))
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[137]))
	if bP < bQ {
		goto ap
	}
	Fn8601(m, B)
	a = m.M
k:
	aH = aE + -1
	if aH != 0 {
		Q = Q + 4
		aE = aH
		goto ao
	}
an:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bR == 0 {
		goto h
	}
	aI = aC
	goto X
ap:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		goto k
	}
	Fn2144(m, B)
	a = m.M
	goto k
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto d
	}
	Fn2144(m, v)
	a = m.M
	goto d
e:
	goto r
aa:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto e
	}
	Fn2144(m, w)
	a = m.M
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = R + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	x = b5 + R*36
	cf = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = ci
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = b6
	goto r
ak:
	T = aO
	goto al
am:
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b4
	m.G0 = j + 16
	goto t
}
func Fn8990(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, r, f, h, i, b, s, t, d, e, j, u, v, w, k, l int32
	var n, o, p, q, x, y, c, z int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(g) < 2 {
		goto f
	}
	switch g + -2 {
	default:
	case 1:
		goto c
	}
	y = m.G0
	c = y - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19763090
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19764604
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8672(m, 19631636, 43, 19581788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8594(m, 19623988, 41, 19600292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8672(m, 19631636, 43, 19763432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
f:
	r = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(r)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	if h == i {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == -1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	d = t
i:
	if d == 0 {
		goto a
	}
	if d <= -1 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == d {
		goto j
	}
	j = e
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if e != d {
		d = e
		goto i
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if u != 3 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = Fn8932(m, v+8)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = k + -1
	if k != 1 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if uint32(l) < 2 {
		goto b
	}
	switch l + -2 {
	default:
	case 1:
		goto l
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = d + 1
	goto k
d:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(w)
	x = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(x)
	goto c
b:
	if b == -1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + -1
	if q != 1 {
		goto e
	}
	Fn12725(m, b)
	a = m.M
e:
	goto d
l:
	n = b + 8
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p + -1
	if p != 1 {
		goto b
	}
	Fn8865(m, n)
	a = m.M
	goto b
}
func Fn8995(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aJ, b, aK, r, c, k, L, p, aL, g, N, O, aM, aN, P, x int32
	var Q, aO, l, aP, F, R, y, aQ, aR, S, aS, i, aT, T, d, U int32
	var aU, aV, V, W, G, X, z, aW, aX, Y, Z, aa, aY, ab, s, aZ int32
	var a0, ac, ad, a1, a2, t, a3, a4, ae, af, A, a5, ag, n, B, H int32
	var u, ah, I, q, a6, h, ai, aj, a7, a8, ak, C, al, a9, o, ba int32
	var J, am, D, bb, bc, an, bd, j, be, ao, e, ap, bf, bg, aq, ar int32
	var K, as, E, bh, bi, at, au, av, bj, aw, v, bk, bl, ax, ay, bm int32
	var bn, w, bo, bp, az, aA, bq, f, br, bs, bt, bu int32
	var aB, bv, bw, bx, by, bz, bA, aC, aD, aE, bB, bC, bD, bE, bF, bG int64
	var bH, aF, aG, aH, bI, bJ, aI int64
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4294967296
	aB = base.I64_extend_i32_u(int32(4631)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB | base.I64_extend_i32_u(l1)
	aK = Fn8682(m, b+24, 19618064, 16780778, b+8)
	a = m.M
	if aK != 0 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	bv = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(r) < 40 {
		goto r
	}
	bw = *(*int64)(unsafe.Add(a, uint32(c)))
	bx = *(*int64)(unsafe.Add(a, uint32(c+8)))
	by = *(*int64)(unsafe.Add(a, uint32(c+16)))
	bz = *(*int64)(unsafe.Add(a, uint32(c+24)))
	bA = *(*int64)(unsafe.Add(a, uint32(c+32)))
	if base.B2i32(bw^8389750239997747039|(bx^7809639168884302697)|(by^6155980239376841321|(bz^7310577382458942830))|(bA^6872323111394563684) == 0) == 0 {
		goto n
	}
	k = r + -40
	if k != 0 {
		goto s
	}
	L = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	p = b + 24
	aL = m.G0
	g = aL - 32
	m.G0 = g
	N = Fn8818(m)
	a = m.M
	Fn8799(m, g+4, p)
	a = m.M
	if N == L {
		goto t
	}
	Fn4821(m, N)
	a = m.M
t:
	O = -1
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[137]))
	P = aN + O
	*(*int32)(unsafe.Add(a, _consts[137])) = P
	x = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if x == aM {
		goto f
	}
	if 0 < P {
		goto u
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if br != 0 {
		bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
		Fn12726(m, bs)
		a = m.M
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bt != 0 {
		bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		Fn12726(m, bu)
		a = m.M
	}
	m.G0 = b + 80
	return
v:
	Fn8571(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8571(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bq = m.G0
	f = bq - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(f))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 79
	aI = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aI)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aI)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	I = Fn12723(m, k)
	a = m.M
	if I == 0 {
		goto v
	}
	if k == 0 {
		goto z
	}
	base.MemoryCopy(m, I, c+40, k)
z:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	q = b + 24
	a6 = m.G0
	h = a6 - 32
	m.G0 = h
	ai = Fn8818(m)
	a = m.M
	Fn8799(m, h+4, q)
	a = m.M
	if ai == 2 {
		goto A
	}
	Fn4821(m, ai)
	a = m.M
A:
	aj = -1
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[137]))
	ak = a8 + aj
	*(*int32)(unsafe.Add(a, _consts[137])) = ak
	C = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if C == a7 {
		goto g
	}
	if 0 < ak {
		goto B
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	n = r + -30
	if n != 0 {
		goto D
	}
	H = 1
o:
	u = Fn12723(m, 12)
	a = m.M
	if u == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19577732
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ah)
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB | base.I64_extend_i32_u(b+8)
	Fn8591(m, b+64, 16780362, b+24)
	a = m.M
	A = Fn12723(m, 12)
	a = m.M
	if A == 0 {
		goto y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = a5
	bH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(A))) = bH
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19577732
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ag)
	goto a
n:
	bD = *(*int64)(unsafe.Add(a, uint32(c)))
	bE = *(*int64)(unsafe.Add(a, uint32(c+8)))
	bF = *(*int64)(unsafe.Add(a, uint32(c+16)))
	bG = *(*int64)(unsafe.Add(a, uint32(c+22)))
	if bD^8389750239997747039|(bE^7809639168884302697)|(bF^5003058734769994345|(bG^6872337379377694062)) == 0 {
		goto C
	}
	goto p
r:
	if uint32(r) < 30 {
		goto p
	}
	goto n
E:
	d = b + 24
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U == 2 {
		goto h
	}
	if U != 0 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aU == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = aV
G:
	Fn12725(m, ab)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if s == 0 {
		goto b
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[137]))
	if aZ < a0 {
		goto H
	}
	Fn8601(m, s)
	a = m.M
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a1 < 1 {
		goto I
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn12725(m, a2)
	a = m.M
I:
	t = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if t == 0 {
		goto c
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[137]))
	if a3 < a4 {
		goto J
	}
	Fn8601(m, t)
	a = m.M
K:
	goto a
f:
	aO = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aO != -1 {
		goto L
	}
	R = O
	aE = aC
M:
	y = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if y == 0 {
		goto i
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[137]))
	if aQ < aR {
		goto N
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
	goto f
i:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aS
	bB = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bB
	i = Fn12722(m, 32)
	a = m.M
	if i == 0 {
		goto O
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aT
	bC = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = bC
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19591168
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(T)
	m.G0 = g + 32
	goto E
P:
	Fn8633(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	l = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if l != 0 {
		goto Q
	}
	aD = 1
R:
	R = l
	aE = base.I64_extend_i32_u(l)<<32 | aD
	goto M
Q:
	aP = *(*int32)(unsafe.Add(a, uint32(p)+20))
	F = Fn12722(m, l)
	a = m.M
	if F == 0 {
		goto P
	}
	if l == 0 {
		goto S
	}
	base.MemoryCopy(m, F, aP, l)
S:
	aD = base.I64_extend_i32_u(F)
	goto R
N:
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
	goto i
O:
	Fn8571(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if W == 0 {
		goto T
	}
	G = V
	X = W
U:
	z = *(*int32)(unsafe.Add(a, uint32(G)))
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[137]))
	if aW < aX {
		goto V
	}
	Fn8601(m, z)
	a = m.M
j:
	aa = X + -1
	if aa != 0 {
		G = G + 4
		X = aa
		goto U
	}
T:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aY == 0 {
		goto h
	}
	ab = V
	goto G
V:
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = Z
	if Z != 0 {
		goto j
	}
	Fn2144(m, z)
	a = m.M
	goto j
H:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto b
	}
	Fn2144(m, s)
	a = m.M
	goto b
c:
	goto K
J:
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto c
	}
	Fn2144(m, t)
	a = m.M
	goto c
D:
	B = Fn12723(m, n)
	a = m.M
	if B == 0 {
		goto x
	}
	if n == 0 {
		H = B
		goto o
	}
	base.MemoryCopy(m, B, c+30, n)
	H = B
	goto o
W:
	e = b + 24
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap == 2 {
		goto k
	}
	if ap != 0 {
		goto X
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bf == 0 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = bg
Y:
	Fn12725(m, aw)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if v == 0 {
		goto d
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[137]))
	if bk < bl {
		goto Z
	}
	Fn8601(m, v)
	a = m.M
d:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bm < 1 {
		goto aa
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn12725(m, bn)
	a = m.M
aa:
	w = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if w == 0 {
		goto e
	}
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[137]))
	if bo < bp {
		goto ab
	}
	Fn8601(m, w)
	a = m.M
ac:
	goto a
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if a9 != -1 {
		goto ad
	}
	am = aj
	aH = aF
ae:
	D = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if D == 0 {
		goto l
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[137]))
	if bb < bc {
		goto af
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < al {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = al + 1
	goto g
l:
	bd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = bd
	bI = *(*int64)(unsafe.Add(a, uint32(h)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bI
	j = Fn12722(m, 32)
	a = m.M
	if j == 0 {
		goto ag
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = be
	bJ = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = bJ
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = am
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19591168
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ao)
	m.G0 = h + 32
	goto W
ah:
	Fn8633(m, 1, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	o = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if o != 0 {
		goto ai
	}
	aG = 1
aj:
	am = o
	aH = base.I64_extend_i32_u(o)<<32 | aG
	goto ae
ai:
	ba = *(*int32)(unsafe.Add(a, uint32(q)+20))
	J = Fn12722(m, o)
	a = m.M
	if J == 0 {
		goto ah
	}
	if o == 0 {
		goto ak
	}
	base.MemoryCopy(m, J, ba, o)
ak:
	aG = base.I64_extend_i32_u(J)
	goto aj
af:
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < an {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = an + 1
	goto l
ag:
	Fn8571(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ar == 0 {
		goto al
	}
	K = aq
	as = ar
am:
	E = *(*int32)(unsafe.Add(a, uint32(K)))
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[137]))
	if bh < bi {
		goto an
	}
	Fn8601(m, E)
	a = m.M
m:
	av = as + -1
	if av != 0 {
		K = K + 4
		as = av
		goto am
	}
al:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bj == 0 {
		goto k
	}
	aw = aq
	goto Y
an:
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = au
	if au != 0 {
		goto m
	}
	Fn2144(m, E)
	a = m.M
	goto m
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto d
	}
	Fn2144(m, v)
	a = m.M
	goto d
e:
	goto ac
ab:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto e
	}
	Fn2144(m, w)
	a = m.M
	goto e
}
func Fn9173(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, ar, b, D, as, K, o, at, q, L, au, N, av, O, P, aw int32
	var Q, v, ax, ay, az, w, E, aA, aB, aC, R, p, S, aD, r, T int32
	var aE, U, aF, V, W, aG, X, x, aH, aI, aJ, y, F, aK, aL, z int32
	var s, Y, aM, aN, Z, aa, aO, G, ab, aP, aQ, H, t, aR, aS, ac int32
	var c, g, aT, d, ad, aU, aV, A, aW, aX, I, u, aY, aZ, ae, e int32
	var h, a0, f, af, a1, a2, B, a3, a4, C, a5, i, a6, j, a7, k int32
	var a8, l, a9, n int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, ag, ah, ai int64
	var bn, aj, ak, al, bo, bp, bq, br, bs, am, bt, bu, bv, bw, an, ao int64
	var ap, aq int64
	_, _ = av, aF
	J = 0
	ar = m.G0
	b = ar - 128
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = *(*int32)(unsafe.Add(a, uint32(D)+4))
	K = 48
	o = b + K
	at = m.G0
	q = at - K
	m.G0 = q
	L = *(*int32)(unsafe.Add(a, _consts[145]))
	if L == J {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = L
	E = J
e:
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	m.G0 = q + 48
	aA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aA == 1 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if as == aC {
		goto l
	}
	R = 48
	p = b + R
	S = 0
	aD = m.G0
	r = aD - R
	m.G0 = r
	T = *(*int32)(unsafe.Add(a, _consts[145]))
	if T == S {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = T
	F = S
f:
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	m.G0 = r + 48
	aK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aK == 1 {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	z = *(*int32)(unsafe.Add(a, uint32(aL)))
	s = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < s {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = s + 1
	if s == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = s
	if s != 0 {
		goto c
	}
	Fn2144(m, z)
	a = m.M
c:
	Fn8852(m, b+8, l2)
	a = m.M
	Y = 1
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if aM != Y {
		goto g
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	C = Y
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 128
	return
j:
	au = *(*int32)(unsafe.Add(a, _consts[145]))
	if au != 0 {
		goto h
	}
	N = Fn882(m, 16987679, 1)
	a = m.M
	if N == 0 {
		goto h
	}
	av = 0
	O = *(*int32)(unsafe.Add(a, _consts[145]))
	if O != 0 {
		goto o
	}
	P = N
p:
	*(*int32)(unsafe.Add(a, _consts[145])) = P
h:
	aw = 0
	Q = *(*int32)(unsafe.Add(a, _consts[145]))
	if Q == aw {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Q
	E = 0
	goto e
o:
	P = O
	goto p
q:
	v = Fn4125(m)
	a = m.M
	if v == 0 {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ay = *(*int32)(unsafe.Add(a, _consts[138]))
	if ay == 2 {
		goto s
	}
	Fn8564(m, q+47)
	a = m.M
s:
	az = *(*int32)(unsafe.Add(a, _consts[139]))
	if ax == az {
		goto t
	}
	Fn8565(m, q+8, v)
	a = m.M
u:
	w = q + 8
	ba = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bd
	E = 1
	goto e
t:
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8566(m, q+8)
	a = m.M
	goto u
v:
	a9 = m.G0
	n = a9 - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(n))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 127
	aq = 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aq)%64) | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aq)%64) | base.I64_extend_i32_u(n)
	Fn8594(m, 16780435, n+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	a8 = m.G0
	l = a8 - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(l))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 127
	ap = 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ap)%64) | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ap)%64) | base.I64_extend_i32_u(l)
	Fn8594(m, 16780435, l+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a7 = m.G0
	k = a7 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(k))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 127
	ao = 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ao)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ao)%64) | base.I64_extend_i32_u(k)
	Fn8594(m, 16780435, k+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	a6 = m.G0
	j = a6 - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(j))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 88
	an = 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(an)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(an)%64) | base.I64_extend_i32_u(j)
	Fn8594(m, 16780435, j+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	a5 = m.G0
	i = a5 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(i))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 88
	am = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(am)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(am)%64) | base.I64_extend_i32_u(i)
	Fn8594(m, 16780435, i+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+10))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	switch l1 & 255 {
	default:
	case 1:
		goto y
	case 2:
		goto z
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 88
	aP = Fn8849(m, b+4, b+48)
	a = m.M
	if aP != 0 {
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aQ
	bm = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bm
	C = ab
	goto d
l:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(D)+15)))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aN)
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(D)+13)))
	aa = 8
	aO = Z<<(uint(aa)%32) | int32(uint32(Z)>>(uint(aa)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(aO)
	goto g
m:
	aE = *(*int32)(unsafe.Add(a, _consts[145]))
	if aE != 0 {
		goto i
	}
	U = Fn882(m, 16987679, 1)
	a = m.M
	if U == 0 {
		goto i
	}
	aF = 0
	V = *(*int32)(unsafe.Add(a, _consts[145]))
	if V != 0 {
		goto A
	}
	W = U
B:
	*(*int32)(unsafe.Add(a, _consts[145])) = W
i:
	aG = 0
	X = *(*int32)(unsafe.Add(a, _consts[145]))
	if X == aG {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = X
	F = 0
	goto f
A:
	W = V
	goto B
C:
	x = Fn4125(m)
	a = m.M
	if x == 0 {
		goto D
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aI = *(*int32)(unsafe.Add(a, _consts[138]))
	if aI == 2 {
		goto E
	}
	Fn8564(m, r+47)
	a = m.M
E:
	aJ = *(*int32)(unsafe.Add(a, _consts[139]))
	if aH == aJ {
		goto F
	}
	Fn8565(m, r+8, x)
	a = m.M
G:
	y = r + 8
	be = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bh
	F = 1
	goto f
F:
	Fn8570(m, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn8566(m, r+8)
	a = m.M
	goto G
z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	I = b + 48
	u = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	aY = base.I32_rem_u_s(u, int32(100))
	if aY == 0 {
		goto H
	}
	ae = u & 3
I:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	h = base.B2i32(ae == 0)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	switch a0 + -1 {
	case 0:
		f = e
		goto a
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	case 5:
		goto N
	case 6:
		goto O
	case 7:
		goto P
	case 8:
		goto Q
	case 9:
		goto R
	case 10:
		goto S
	default:
	}
	f = h + e + 334
a:
	aj = base.I64_extend_i32_u(u)
	if u != 0 {
		goto T
	}
	al = 0
U:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 88
	a3 = Fn9185(m, b+48, base.F64_convert_i64_s(((aj*365+base.I64_extend_i32_u(f+-1)&65535+al)*86400+-62167219200)*1000), B, B)
	a = m.M
	if a3 != 0 {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a4
	bo = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bo
	C = B
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	H = b + 48
	t = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aR = base.I32_rem_u_s(t, int32(100))
	if aR == 0 {
		goto V
	}
	ac = t & 3
W:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(H)+3)))
	g = base.B2i32(ac == 0)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	switch aT + -1 {
	case 0:
		d = c
		goto b
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto ab
	case 6:
		goto ac
	case 7:
		goto ad
	case 8:
		goto ae
	case 9:
		goto af
	case 10:
		goto ag
	default:
	}
	d = g + c + 334
b:
	ag = base.I64_extend_i32_u(t)
	if t != 0 {
		goto ah
	}
	ai = 0
ai:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 88
	aW = Fn9185(m, b+48, base.F64_convert_i64_s((ag*365+base.I64_extend_i32_u(d+-1)&65535+ai)*86400+-62167219200), A, A)
	a = m.M
	if aW != 0 {
		goto w
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aX
	bn = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bn
	C = A
	goto d
V:
	aS = base.I32_rem_u_s(t, int32(400))
	ac = aS
	goto W
ag:
	d = g + c + 304
	goto b
af:
	d = g + c + 273
	goto b
ae:
	d = g + c + 243
	goto b
ad:
	d = g + c + 212
	goto b
ac:
	d = g + c + 181
	goto b
ab:
	d = g + c + 151
	goto b
aa:
	d = g + c + 120
	goto b
Z:
	d = g + c + 90
	goto b
Y:
	d = g + c + 59
	goto b
X:
	d = c + 31
	goto b
ah:
	ah = ag + -1
	ad = base.I32_wrap_i64(ah) & 65535
	aU = base.I32_div_u_s(ad, int32(100))
	aV = base.I32_div_u_s(ad, int32(400))
	ai = int64(uint64(ah)>>2) - base.I64_extend_i32_u(aU) + base.I64_extend_i32_u(aV) + 1
	goto ai
H:
	aZ = base.I32_rem_u_s(u, int32(400))
	ae = aZ
	goto I
S:
	f = h + e + 304
	goto a
R:
	f = h + e + 273
	goto a
Q:
	f = h + e + 243
	goto a
P:
	f = h + e + 212
	goto a
O:
	f = h + e + 181
	goto a
N:
	f = h + e + 151
	goto a
M:
	f = h + e + 120
	goto a
L:
	f = h + e + 90
	goto a
K:
	f = h + e + 59
	goto a
J:
	f = e + 31
	goto a
T:
	ak = aj + -1
	af = base.I32_wrap_i64(ak) & 65535
	a1 = base.I32_div_u_s(af, int32(100))
	a2 = base.I32_div_u_s(af, int32(400))
	al = int64(uint64(ak)>>2) - base.I64_extend_i32_u(a1) + base.I64_extend_i32_u(a2) + 1
	goto U
}
func Fn9489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, b, q, e, L, N, o, i, f, O, g, j, k, P, Q, R int32
	var l, r, s, S, t, c, T, U, u, v, n, w, x, y, z, V int32
	var W, X, A, B, C, D, E, F, Y, d, Z, h, p, G, aa, ab int32
	var ac, H, I, ad, J int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	K = m.G0
	b = K - 96
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = b + 16
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+84))
	o = N & 67108864
	if o != 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, _consts[147]))
	if i < 1073741824 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
j:
	c = l1
c:
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+87)))
	if U&32 != 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, _consts[146]))
	if 1073741823 < u {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = u + 1
l:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
m:
	n = Fn12723(m, 8)
	a = m.M
	if n == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	x = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
d:
	if o != 0 {
		goto e
	}
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Y != 1 {
		goto o
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int64)(unsafe.Add(a, uint32(d)))
	if am == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if Z == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+32))
	p = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if p == 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if G == 0 {
		goto q
	}
	m.T0[G].(func(*base.Module, int32))(m, p)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aa != 0 {
		Fn12726(m, p)
		a = m.M
	}
b:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	an = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aq
	J = 0
r:
	m.G0 = b + 96
	return J
f:
	Fn2144(m, l1)
	a = m.M
	goto a
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	if F != 0 {
		goto a
	}
	goto f
i:
	*(*int32)(unsafe.Add(a, _consts[147])) = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	if i == 1073741823 {
		c = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = i
	if i != 0 {
		c = l1
		goto c
	}
	Fn2144(m, 20216096)
	a = m.M
	goto j
h:
	f = b + 56
	O = m.G0
	g = O - 48
	m.G0 = g
	j = Fn2569(m, l1, 0)
	a = m.M
	if j != 0 {
		goto s
	}
	k = Fn4125(m)
	a = m.M
	if k == 0 {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Q = *(*int32)(unsafe.Add(a, _consts[138]))
	if Q == 2 {
		goto u
	}
	Fn8564(m, g+47)
	a = m.M
u:
	R = *(*int32)(unsafe.Add(a, _consts[139]))
	if P == R {
		goto v
	}
	Fn8565(m, g+8, k)
	a = m.M
w:
	l = g + 8
	ae = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	s = 1
x:
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	m.G0 = g + 48
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S != 1 {
		goto y
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(e))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto e
v:
	Fn8570(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
z:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	s = 0
	goto x
t:
	Fn8566(m, g+8)
	a = m.M
	goto w
y:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	c = t
	goto c
n:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Fn9226(m, b+8, b+52, W, X)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto g
	}
	Fn2144(m, c)
	a = m.M
g:
	if o == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	if D != 0 {
		goto a
	}
	goto f
o:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = ad
	goto r
p:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[137]))
	if !(ab < ac) {
		Fn8601(m, h)
		a = m.M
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
	Fn2144(m, h)
	a = m.M
	goto b
}
func Fn9690(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, b, S, T, i, U, j, V, W, t, u, e, v, X, w, q int32
	var Y, x, y, z, Z, aa, A, k, ab, ac, ad, ae, g, B, C, af int32
	var ag, ah, ai, D, aj, f, l, r, n, E, ak, F, c, al, am, h int32
	var s, G, an, ao, ap, H, I, aq, ar, J, K, as, at, au, av, aw int32
	var L, ax, o, N, O, ay, d int32
	var az, P, p, aA, aB, aC, aD, aE, aF, Q int64
	R = m.G0
	b = R - 80
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if T&16 != 0 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, _consts[148]))
	if 1073741823 < i {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = i + 1
	if i == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = i
	if i != 0 {
		goto c
	}
	Fn2144(m, 20225472)
	a = m.M
c:
	U = m.G0
	j = U - 16
	m.G0 = j
	if l1 != 0 {
		goto m
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	p = -1
e:
	m.G0 = j + 16
	if p != -1 {
		goto f
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	A = aa + 88
	k = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Z
	if k == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ac = *(*int32)(unsafe.Add(a, _consts[138]))
	if ac == 2 {
		goto n
	}
	ad = 0
	ae = m.G0
	g = ae - 16
	m.G0 = g
	B = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = ad
	C = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b + 79
	af = *(*int32)(unsafe.Add(a, _consts[138]))
	if af != 2 {
		goto o
	}
	Fn4273(m, C)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = B
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if ah == ag {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = g + 16
n:
	ai = *(*int32)(unsafe.Add(a, _consts[139]))
	if ab != ai {
		goto p
	}
	Fn8570(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 80
	return
h:
	ay = m.G0
	d = ay - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 79
	Q = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(Q)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(Q)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	if O != 0 {
		goto a
	}
	Fn2144(m, o)
	a = m.M
	goto a
q:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aF
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	switch ax + 1 {
	case 0:
		o = L
		goto i
	case 1:
		goto a
	default:
	}
	Fn12726(m, L)
	a = m.M
	goto a
r:
	Fn8571(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	goto a
p:
	n = b + 32
	E = 0
	ak = m.G0
	F = 48
	c = ak - F
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(E)
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(al)
	Fn11411(m, c+36, c+47)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = aD
	m.G0 = c + F
	am = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if am == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if G == 0 {
		goto t
	}
	m.T0[G].(func(*base.Module, int32))(m, s)
	a = m.M
t:
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if an != 0 {
		Fn12726(m, s)
		a = m.M
	}
b:
	Fn8725(m, b, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq == -1 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4644))<<32 | base.I64_extend_i32_u(b+64)
	ar = Fn8682(m, b+12, 19618064, 16780778, b+24)
	a = m.M
	if ar == 0 {
		goto q
	}
	goto h
l:
	Fn8802(m, b+24, l1)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if f == 0 {
		r = 1
		goto j
	}
	l = Fn12723(m, f)
	a = m.M
	if l == 0 {
		goto r
	}
	if f == 0 {
		r = l
		goto j
	}
	base.MemoryCopy(m, l, D, f)
	r = l
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if aj < 1 {
		goto a
	}
	Fn12726(m, D)
	a = m.M
	goto a
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V+84)))
	t = W & 16777216
	if t != 0 {
		e = l1
		goto k
	}
	u = Fn507(m, l1)
	a = m.M
	if u != 0 {
		e = u
		goto k
	}
	p = -1
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 15 < uint32(v) {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_s(X * (1 - v&3))
	x = 0
w:
	if t != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
d:
	az = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if x != 0 {
		goto x
	}
	P = az
y:
	p = P
	goto e
v:
	w = 8
	q = 1
	Y = Fn1664(m, e, j+w, w, q, q, q)
	a = m.M
	x = int32(uint32(Y) >> 31)
	goto w
x:
	P = -1
	goto y
o:
	Fn11406(m, g+4)
	a = m.M
	goto g
s:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[137]))
	if !(ao < ap) {
		Fn8601(m, h)
		a = m.M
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
	Fn2144(m, h)
	a = m.M
	goto b
u:
	J = b + 24
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8802(m, J, K)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(int32(4645))<<32 | base.I64_extend_i32_u(J)
	as = Fn8682(m, b+12, 19618064, 16780778, b+64)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if !(at < 1) {
		au = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn12726(m, au)
		a = m.M
	}
	if as != 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = av
	aE = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	o = K
	goto i
}
func Fn9841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, p, c, e, q, r, s, t, u, v, j, b, w, f, x, k int32
	var l, n, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, o, P, Q, R, S, g, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, h, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var d int32
	var aG, aH int64
	i = 0
	p = m.G0
	c = p - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, 19616225, 16)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	u = Fn8678(m, c+8, 19613937, 6, e+24, 4838)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if v == i {
		goto c
	}
	d = 1
a:
	m.G0 = c + 32
	return d
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if w&128 != 0 {
		goto d
	}
	f = 1
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	k = j & f
	if k != 0 {
		goto e
	}
	l = 19630303
f:
	if k != 0 {
		goto g
	}
	n = 3
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, l, n)
	a = m.M
	if A != 0 {
		d = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19615527, 13)
	a = m.M
	if E != 0 {
		d = f
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 19776222, 2)
	a = m.M
	if I != 0 {
		d = f
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = Fn9162(m, J, K, L, N)
	a = m.M
	if O != 0 {
		d = f
		goto a
	}
i:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if Z&128 != 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, aa, 19774836, 2)
	a = m.M
	if ad == 0 {
		goto k
	}
	d = 1
	goto a
d:
	o = 1
	if j&o != 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19630306, 3)
	a = m.M
	if S != 0 {
		d = o
		goto a
	}
l:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(g)
	aG = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	T = Fn9216(m, c+16, 19615527, 13)
	a = m.M
	if T != 0 {
		d = g
		goto a
	}
	U = Fn9216(m, c+16, 19776222, 2)
	a = m.M
	if U != 0 {
		d = g
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = Fn9162(m, V, W, c+16, 19630584)
	a = m.M
	if X != 0 {
		d = g
		goto a
	}
	Y = Fn9216(m, c+16, 19630309, 2)
	a = m.M
	if Y == 0 {
		goto i
	}
	d = 1
	goto a
e:
	l = 19774836
	goto f
g:
	n = 2
	goto h
b:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if ax&128 != 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, ay, 19630533, 2)
	a = m.M
	d = aB
	goto a
n:
	as = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = *(*int32)(unsafe.Add(a, uint32(e)+20))
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = Fn9162(m, as, at, au, av)
	a = m.M
	if aw != 0 {
		d = 1
		goto a
	}
	goto b
j:
	aH = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aH
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	am = Fn9216(m, c+16, 20110390, 4)
	a = m.M
	if am != 0 {
		d = h
		goto a
	}
	an = Fn9216(m, c+16, 19776222, 2)
	a = m.M
	if an != 0 {
		d = h
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aq = Fn9162(m, ao, ap, c+16, 19630584)
	a = m.M
	if aq != 0 {
		d = h
		goto a
	}
	ar = Fn9216(m, c+16, 19630309, 2)
	a = m.M
	if ar == 0 {
		goto b
	}
	d = 1
	goto a
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, ae, 20110390, 4)
	a = m.M
	if ah != 0 {
		d = 1
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, 19776222, 2)
	a = m.M
	if al == 0 {
		goto n
	}
	d = 1
	goto a
m:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, aC, 19774971, 1)
	a = m.M
	d = aF
	goto a
}
func Fn9856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, p, c, e, q, r, s, t, u, v, j, b, w, f, x, k int32
	var l, n, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, o, P, Q, R, S, g, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, h, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var d int32
	var aG, aH int64
	i = 0
	p = m.G0
	c = p - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, 19610648, 19)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	u = Fn8678(m, c+8, 19591489, 5, e+24, 4687)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if v == i {
		goto c
	}
	d = 1
a:
	m.G0 = c + 32
	return d
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if w&128 != 0 {
		goto d
	}
	f = 1
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	k = j & f
	if k != 0 {
		goto e
	}
	l = 19630303
f:
	if k != 0 {
		goto g
	}
	n = 3
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, l, n)
	a = m.M
	if A != 0 {
		d = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19610667, 10)
	a = m.M
	if E != 0 {
		d = f
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 19776222, 2)
	a = m.M
	if I != 0 {
		d = f
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = Fn9162(m, J, K, L, N)
	a = m.M
	if O != 0 {
		d = f
		goto a
	}
i:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if Z&128 != 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, aa, 19774836, 2)
	a = m.M
	if ad == 0 {
		goto k
	}
	d = 1
	goto a
d:
	o = 1
	if j&o != 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19630306, 3)
	a = m.M
	if S != 0 {
		d = o
		goto a
	}
l:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(g)
	aG = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	T = Fn9216(m, c+16, 19610667, 10)
	a = m.M
	if T != 0 {
		d = g
		goto a
	}
	U = Fn9216(m, c+16, 19776222, 2)
	a = m.M
	if U != 0 {
		d = g
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = Fn9162(m, V, W, c+16, 19630584)
	a = m.M
	if X != 0 {
		d = g
		goto a
	}
	Y = Fn9216(m, c+16, 19630309, 2)
	a = m.M
	if Y == 0 {
		goto i
	}
	d = 1
	goto a
e:
	l = 19774836
	goto f
g:
	n = 2
	goto h
b:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if ax&128 != 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, ay, 19630533, 2)
	a = m.M
	d = aB
	goto a
n:
	as = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = *(*int32)(unsafe.Add(a, uint32(e)+20))
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = Fn9162(m, as, at, au, av)
	a = m.M
	if aw != 0 {
		d = 1
		goto a
	}
	goto b
j:
	aH = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aH
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	am = Fn9216(m, c+16, 20110390, 4)
	a = m.M
	if am != 0 {
		d = h
		goto a
	}
	an = Fn9216(m, c+16, 19776222, 2)
	a = m.M
	if an != 0 {
		d = h
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aq = Fn9162(m, ao, ap, c+16, 19630584)
	a = m.M
	if aq != 0 {
		d = h
		goto a
	}
	ar = Fn9216(m, c+16, 19630309, 2)
	a = m.M
	if ar == 0 {
		goto b
	}
	d = 1
	goto a
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, ae, 20110390, 4)
	a = m.M
	if ah != 0 {
		d = 1
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, 19776222, 2)
	a = m.M
	if al == 0 {
		goto n
	}
	d = 1
	goto a
m:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, aC, 19774971, 1)
	a = m.M
	d = aF
	goto a
}
func Fn9857(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, p, c, e, q, r, s, t, u, v, j, b, w, f, x, k int32
	var l, n, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, o, P, Q, R, S, g, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, h, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var d int32
	var aG, aH int64
	i = 0
	p = m.G0
	c = p - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, 19610696, 19)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	u = Fn8678(m, c+8, 19591489, 5, e+24, 4687)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if v == i {
		goto c
	}
	d = 1
a:
	m.G0 = c + 32
	return d
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if w&128 != 0 {
		goto d
	}
	f = 1
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	k = j & f
	if k != 0 {
		goto e
	}
	l = 19630303
f:
	if k != 0 {
		goto g
	}
	n = 3
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, l, n)
	a = m.M
	if A != 0 {
		d = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19610667, 10)
	a = m.M
	if E != 0 {
		d = f
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 19776222, 2)
	a = m.M
	if I != 0 {
		d = f
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = Fn9162(m, J, K, L, N)
	a = m.M
	if O != 0 {
		d = f
		goto a
	}
i:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if Z&128 != 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, aa, 19774836, 2)
	a = m.M
	if ad == 0 {
		goto k
	}
	d = 1
	goto a
d:
	o = 1
	if j&o != 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19630306, 3)
	a = m.M
	if S != 0 {
		d = o
		goto a
	}
l:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(g)
	aG = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	T = Fn9216(m, c+16, 19610667, 10)
	a = m.M
	if T != 0 {
		d = g
		goto a
	}
	U = Fn9216(m, c+16, 19776222, 2)
	a = m.M
	if U != 0 {
		d = g
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = Fn9162(m, V, W, c+16, 19630584)
	a = m.M
	if X != 0 {
		d = g
		goto a
	}
	Y = Fn9216(m, c+16, 19630309, 2)
	a = m.M
	if Y == 0 {
		goto i
	}
	d = 1
	goto a
e:
	l = 19774836
	goto f
g:
	n = 2
	goto h
b:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if ax&128 != 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, ay, 19630533, 2)
	a = m.M
	d = aB
	goto a
n:
	as = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = *(*int32)(unsafe.Add(a, uint32(e)+20))
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = Fn9162(m, as, at, au, av)
	a = m.M
	if aw != 0 {
		d = 1
		goto a
	}
	goto b
j:
	aH = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aH
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	am = Fn9216(m, c+16, 20110390, 4)
	a = m.M
	if am != 0 {
		d = h
		goto a
	}
	an = Fn9216(m, c+16, 19776222, 2)
	a = m.M
	if an != 0 {
		d = h
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aq = Fn9162(m, ao, ap, c+16, 19630584)
	a = m.M
	if aq != 0 {
		d = h
		goto a
	}
	ar = Fn9216(m, c+16, 19630309, 2)
	a = m.M
	if ar == 0 {
		goto b
	}
	d = 1
	goto a
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, ae, 20110390, 4)
	a = m.M
	if ah != 0 {
		d = 1
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, 19776222, 2)
	a = m.M
	if al == 0 {
		goto n
	}
	d = 1
	goto a
m:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, aC, 19774971, 1)
	a = m.M
	d = aF
	goto a
}
func Fn10038(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, U, b, V, W, w, X, Y, g, x, y, Z, aa, ab, ac, o int32
	var z, e, ad, A, ae, d, af, B, p, ag, ah, ai, q, h, n, aj int32
	var i, ak, al, am, an, ao, C, r, ap, aq, ar, as, j, D, E, at int32
	var au, av, aw, s, F, ax, G, c, ay, k, t, H, az, l, v, I int32
	var aA, aB, aC, J, K, u, L, N, aD, O, f, P, Q int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, R, S int64
	var aS, aT, aU, aV, aW, aX, aY int64
	_ = T
	T = 0
	U = m.G0
	b = U - 176
	m.G0 = b
	aE = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aE
	V = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 175
	if V == 2 {
		o = 20508532
		goto f
	}
	W = 20508528
	w = b + 8
	X = 0
	Y = m.G0
	g = Y - 32
	m.G0 = g
	x = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = X
	y = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = x
	Z = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Z
	aF = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aF
	aa = *(*int32)(unsafe.Add(a, _consts[150]))
	if aa != 2 {
		goto g
	}
	Fn4273(m, y)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = x
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if ac == ab {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = g + 32
	o = 20508532
f:
	z = 8
	e = b + z
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = 0
	ae = m.G0
	d = ae - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	B = Fn1799(m, ad, af, d+z)
	a = m.M
	if B < A {
		goto h
	}
	if B != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(d+4)
	Fn9433(m, b+16, 16780778, d+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
a:
	m.G0 = d + 64
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aj != 1 {
		goto j
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	m.G0 = b + 176
	return
g:
	Fn8670(m, W, g+8)
	a = m.M
	goto d
k:
	Fn8570(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if n < 1073741824 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	goto a
h:
	p = Fn4125(m)
	a = m.M
	if p == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ah = *(*int32)(unsafe.Add(a, _consts[138]))
	if ah == 2 {
		goto n
	}
	Fn8564(m, d+63)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, _consts[139]))
	if ag == ai {
		goto k
	}
	Fn8565(m, d+24, p)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	q = d + 24
	aG = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aJ
	goto a
m:
	Fn8566(m, d+24)
	a = m.M
	goto o
l:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	if n == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	if n != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	am = Fn586(m, al, ak, i)
	a = m.M
	if -1 < am {
		goto p
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	C = ao + 88
	r = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = an
	if r == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aq = *(*int32)(unsafe.Add(a, _consts[138]))
	if aq == 2 {
		goto r
	}
	ar = 0
	as = m.G0
	j = as - 16
	m.G0 = j
	D = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = ar
	E = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 175
	at = *(*int32)(unsafe.Add(a, _consts[138]))
	if at != 2 {
		goto s
	}
	Fn4273(m, E)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = D
	av = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if av == au {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = j + 16
r:
	aw = *(*int32)(unsafe.Add(a, _consts[139]))
	if ap == aw {
		goto t
	}
	s = b + 136
	F = 0
	ax = m.G0
	G = 48
	c = ax - G
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(F)
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ay)
	Fn11411(m, c+36, c+47)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = aR
	m.G0 = c + G
u:
	az = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if az == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+160))
	v = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if v == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if I == 0 {
		goto w
	}
	m.T0[I].(func(*base.Module, int32))(m, v)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aA != 0 {
		Fn12726(m, v)
		a = m.M
	}
b:
	u = Fn12723(m, 8)
	a = m.M
	if u == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 57
	*(*int32)(unsafe.Add(a, uint32(u))) = 19607704
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u
	N = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
y:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
	goto c
z:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8570(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10113(m, b+88, l1, b+4)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aD != 0 {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	R = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	S = 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4631))<<(uint(S)%64) | base.I64_extend_i32_u(b+48)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<(uint(S)%64) | base.I64_extend_i32_u(int32(19607696))
	Fn8591(m, b+76, 16968084, b+8)
	a = m.M
	f = Fn12723(m, 112)
	a = m.M
	if f == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 50
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	aS = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = aU
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto c
q:
	k = b + 136
	t = Fn12722(m, 8)
	a = m.M
	if t != 0 {
		goto B
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn11406(m, j+4)
	a = m.M
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(t))) = 19765396
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(H)
	goto u
v:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[137]))
	if !(aB < aC) {
		Fn8601(m, l)
		a = m.M
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
	goto b
A:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto y
}
func Fn10078(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var O, j, b, c, d, e, f, g, h, n, i, k, o, x, y, u int64
	var z, p, P, v, Q int64
	var R, S, q, l, A, r, B, C, w, D, t, E, F, T, G, s int32
	var H, U, I, V, J, K, L, N int32
	_ = S
	O = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	j = O ^ l1
	b = 56
	c = 65280
	d = 40
	e = 16711680
	f = 24
	g = 4278190080
	h = 8
	n = (j<<(uint(b)%64) | j&c<<(uint(d)%64) | (j&e<<(uint(f)%64) | j&g<<(uint(h)%64)) | (int64(uint64(j)>>(uint(h)%64))&g | int64(uint64(j)>>(uint(f)%64))&e | (int64(uint64(j)>>(uint(d)%64))&c | int64(uint64(j)>>(uint(b)%64))))) * -6364136223846793006
	i = n<<(uint(b)%64) | n&c<<(uint(d)%64) | (n&e<<(uint(f)%64) | n&g<<(uint(h)%64)) | (int64(uint64(n)>>(uint(h)%64))&g | int64(uint64(n)>>(uint(f)%64))&e | (int64(uint64(n)>>(uint(d)%64))&c | int64(uint64(n)>>(uint(b)%64)))) ^ j*3278503208170049880
	k = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	o = (i<<(uint(b)%64) | i&c<<(uint(d)%64) | (i&e<<(uint(f)%64) | i&g<<(uint(h)%64)) | (int64(uint64(i)>>(uint(h)%64))&g | int64(uint64(i)>>(uint(f)%64))&e | (int64(uint64(i)>>(uint(d)%64))&c | int64(uint64(i)>>(uint(b)%64))))) * (k ^ -1)
	x = base.I64_rotl(o<<(uint(b)%64)|o&c<<(uint(d)%64)|(o&e<<(uint(f)%64)|o&g<<(uint(h)%64))|(int64(uint64(o)>>(uint(h)%64))&g|int64(uint64(o)>>(uint(f)%64))&e|(int64(uint64(o)>>(uint(d)%64))&c|int64(uint64(o)>>(uint(b)%64))))^i*(k<<(uint(b)%64)|k&c<<(uint(d)%64)|(k&e<<(uint(f)%64)|k&g<<(uint(h)%64))|(int64(uint64(k)>>(uint(h)%64))&g|int64(uint64(k)>>(uint(f)%64))&e|(int64(uint64(k)>>(uint(d)%64))&c|int64(uint64(k)>>(uint(b)%64))))), i)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if R != 0 {
		goto b
	}
	S = Fn10179(m, l0, l0+16)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int64(uint64(x) >> 25)
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = 0
	r = q & base.I32_wrap_i64(x)
	B = A
	C = A
	w = 0
c:
	u = *(*int64)(unsafe.Add(a, uint32(l+r)))
	z = u ^ y&127*72340172838076673
	p = (z ^ -1) & (z + -72340172838076673) & -9187201950435737472
d:
	if p == 0 {
		goto e
	}
	D = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(p)))>>3) + r) & q
	P = *(*int64)(unsafe.Add(a, uint32(l-D<<4+-16)))
	if l1 != P {
		p = (p + -1) & p
		goto d
	}
	J = 0 - D
f:
	*(*int32)(unsafe.Add(a, uint32(l+J<<4+-8))) = l2
	return
a:
	N = C + 8
	r = (N + r) & q
	B = K
	C = N
	w = L
	goto c
g:
	K = 0
	L = w
	goto a
e:
	v = u & -9187201950435737472
	if B == 1 {
		t = w
		goto h
	}
	if v == 0 {
		goto g
	}
	t = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(v)))>>3) + r) & q
h:
	if v&(u<<1) == 0 {
		K = 1
		L = t
		goto a
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(l+t))))
	if E < 0 {
		G = E
		s = t
		goto i
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l)))
	F = int32(uint32(base.I32_wrap_i64(base.I64_ctz(Q&-9187201950435737472))) >> 3)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l+F))))
	G = T
	s = F
i:
	H = base.I32_wrap_i64(y) & 127
	*(*uint8)(unsafe.Add(a, uint32(l+s))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(l+(s+-8)&q+8))) = uint8(H)
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U - G&I
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V + I
	*(*int64)(unsafe.Add(a, uint32(l-s<<4+-16))) = l1
	J = 0 - s
	goto f
}
func Fn10303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, b, A, c, n, o, B, ag, C, v, ah, ai, aj, ak, q, D int32
	var w, E, F, G, h, al, r, x, f, H, I, J, am, j, K, s int32
	var an, ao, ap, t, L, N, O, aq, d, k, P, ar, as, at, au, Q int32
	var av, l, R, aw, S, T, U, V, ax, y, ay, i, u, z, W, X int32
	var p, az, g, e, Y, Z, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aa, ab, ac, ad, ae, aS, aT, aU, aV int64
	af = m.G0
	b = af - 112
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = o + 1
	if o == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
b:
	if n != A {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= B {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
a:
	m.G0 = b + 112
	return
j:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if C == 2 {
		goto l
	}
	v = C
m:
	if v&1 == 0 {
		goto n
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if ah&255 == 0 {
		goto o
	}
n:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 254 <= uint32((ai+-1)&255) {
		goto p
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aj)
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn10426(m, b+72, ak, l2, v&1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D != -1 {
		goto q
	}
	if q == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741824 <= E {
		G = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if F == 0 {
		goto c
	}
	G = F
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	goto a
s:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
q:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	goto a
t:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8571(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
v:
	am = m.G0
	j = am - 48
	m.G0 = j
	K = Fn862(m, A, c)
	a = m.M
	if K == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	L = 0
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
d:
	m.G0 = j + 48
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq != 1 {
		goto s
	}
	d = b + 8
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
y:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if ar == 3 {
		goto z
	}
	as = Fn8991(m, d)
	a = m.M
	Q = as
A:
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	l = *(*int32)(unsafe.Add(a, uint32(av)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
B:
	aw = Fn4118(m, l, k)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto e
	}
	Fn2144(m, l)
	a = m.M
e:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto f
	}
	Fn2144(m, k)
	a = m.M
f:
	if aw != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aF = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aM
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ax
	goto a
o:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h != 0 {
		goto D
	}
	x = 1
g:
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
E:
	I = -1
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
l:
	v = ag
	goto m
D:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = Fn12723(m, h)
	a = m.M
	if r == 0 {
		goto u
	}
	if h == 0 {
		x = r
		goto g
	}
	base.MemoryCopy(m, r, al, h)
	x = r
	goto g
w:
	s = Fn4125(m)
	a = m.M
	if s == 0 {
		goto F
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ao = *(*int32)(unsafe.Add(a, _consts[138]))
	if ao == 2 {
		goto G
	}
	Fn8564(m, j+47)
	a = m.M
G:
	ap = *(*int32)(unsafe.Add(a, _consts[139]))
	if an == ap {
		goto H
	}
	Fn8565(m, j+8, s)
	a = m.M
I:
	t = j + 8
	aB = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	L = 1
	goto x
H:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8566(m, j+8)
	a = m.M
	goto I
C:
	aN = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	y = b + 72 | 4
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 0 {
		goto J
	}
	z = 1
h:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483613
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	X = 72
	p = b + X
	az = m.G0
	g = az - 48
	m.G0 = g
	e = Fn12722(m, X)
	a = m.M
	if e == W {
		goto K
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	Z = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	aR = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aR
	aa = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ae
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ae
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = g + 48
	Fn9035(m, b+40)
	a = m.M
	goto a
i:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if at != 1 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if au != 0 {
		goto i
	}
	Q = b + 32
	goto A
M:
	Fn8633(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	u = Fn12722(m, i)
	a = m.M
	if u == 0 {
		goto M
	}
	if i == 0 {
		z = u
		goto h
	}
	base.MemoryCopy(m, u, ay, i)
	z = u
	goto h
K:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, b, G, c, q, r, H, ay, I, A, az, aA, aB, g, t, aC int32
	var d, aD, aE, J, h, u, K, L, N, aF, aG, O, P, Q, R, S int32
	var B, T, aH, U, V, v, W, C, X, Y, Z, k, aI, w, D, i int32
	var aa, ab, ac, aJ, n, ad, x, aK, aL, aM, y, ae, af, ag, aN, e int32
	var o, ah, aO, aP, aQ, aR, ai, aS, p, aj, aT, ak, al, am, an, aU int32
	var E, aV, l, z, F, ao, ap, s, aW, j, f, aq, ar, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, as, at, au, av, aw, bi, bj, bk, bl int64
	ax = m.G0
	b = ax - 112
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < r {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	if r == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	Fn2144(m, q)
	a = m.M
d:
	if q != G {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= H {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
b:
	m.G0 = b + 112
	return
m:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if I == 2 {
		goto o
	}
	A = I
p:
	if A&1 == 0 {
		goto q
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if az&255 == 0 {
		goto r
	}
q:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 254 <= uint32((aA+-1)&255) {
		goto s
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aB)
s:
	g = b + 72
	t = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aC = m.G0
	d = aC - 80
	m.G0 = d
	aD = *(*int32)(unsafe.Add(a, uint32(t)+64))
	if aD == 0 {
		goto a
	}
	Fn10343(m, d, l2, A&1, 0)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE != -1 {
		goto t
	}
	J = t + 64
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u != -2 {
		goto u
	}
	Fn9641(m, d+40, h)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(d)+48))
	L = *(*int32)(unsafe.Add(a, uint32(d)+44))
	N = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if N == -1 {
		goto v
	}
	aY = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = a0
	aF = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(g))) = N
w:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	m.G0 = d + 80
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W != -1 {
		goto x
	}
	if v == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741824 <= X {
		Z = C
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if Y == 0 {
		goto e
	}
	Z = Y
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	goto b
z:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
x:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	goto b
A:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8571(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
C:
	aJ = m.G0
	n = aJ - 48
	m.G0 = n
	ad = Fn862(m, G, c)
	a = m.M
	if ad == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	ae = 0
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto f
	}
	Fn2144(m, c)
	a = m.M
f:
	m.G0 = n + 48
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	if aN != 1 {
		goto z
	}
	e = b + 8
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
F:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if aO == 3 {
		goto G
	}
	aP = Fn8991(m, e)
	a = m.M
	ai = aP
H:
	aS = *(*int32)(unsafe.Add(a, uint32(ai)))
	p = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + 1
I:
	aT = Fn4118(m, p, o)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto g
	}
	Fn2144(m, p)
	a = m.M
g:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto h
	}
	Fn2144(m, o)
	a = m.M
h:
	if aT != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	a5 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bc
	aU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aU
	goto b
r:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if k != 0 {
		goto K
	}
	D = 1
i:
	i = Fn12723(m, 72)
	a = m.M
	if i == 0 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
L:
	ab = -1
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
o:
	A = ay
	goto p
j:
	B = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(t)+120))
	if uint32(B) < uint32(T) {
		goto M
	}
	Fn8611(m, B, T, 19575956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967295
	goto c
t:
	Fn9637(m, d)
	a = m.M
	goto a
v:
	P = Fn10597(m, J, L, K)
	a = m.M
	if P != 0 {
		S = P
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
u:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = Fn10597(m, J, h, aG)
	a = m.M
	if O != 0 {
		S = O
		goto j
	}
	if u < 1 {
		goto a
	}
	Fn12725(m, h)
	a = m.M
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	aH = *(*int32)(unsafe.Add(a, uint32(t)+116))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aH + B<<2
	if u == -2 {
		goto w
	}
	if u < 1 {
		goto c
	}
	Fn12725(m, h)
	a = m.M
	goto c
K:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = Fn12723(m, k)
	a = m.M
	if w == 0 {
		goto B
	}
	if k == 0 {
		D = w
		goto i
	}
	base.MemoryCopy(m, w, aI, k)
	D = w
	goto i
D:
	x = Fn4125(m)
	a = m.M
	if x == 0 {
		goto N
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aL = *(*int32)(unsafe.Add(a, _consts[138]))
	if aL == 2 {
		goto O
	}
	Fn8564(m, n+47)
	a = m.M
O:
	aM = *(*int32)(unsafe.Add(a, _consts[139]))
	if aK == aM {
		goto P
	}
	Fn8565(m, n+8, x)
	a = m.M
Q:
	y = n + 8
	a1 = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	ae = 1
	goto E
P:
	Fn8570(m, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8566(m, n+8)
	a = m.M
	goto Q
J:
	bd = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	E = b + 72 | 4
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != 0 {
		goto R
	}
	F = 1
k:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483613
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = 72
	s = b + ap
	aW = m.G0
	j = aW - 48
	m.G0 = j
	f = Fn12722(m, ap)
	a = m.M
	if f == ao {
		goto S
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
T:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	ar = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	bh = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bh
	as = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = aw
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = aw
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = av
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = j + 48
	Fn9035(m, b+40)
	a = m.M
	goto b
l:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aQ != 1 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aR != 0 {
		goto l
	}
	ai = b + 32
	goto H
U:
	Fn8633(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	z = Fn12722(m, l)
	a = m.M
	if z == 0 {
		goto U
	}
	if l == 0 {
		F = z
		goto k
	}
	base.MemoryCopy(m, z, aV, l)
	F = z
	goto k
S:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, b, aa, ab, ac, ad, ae, af, ag, ah, ai, i, z, A, aj, e int32
	var j, B, C, ak, D, E, k, l, al, am, an, ao, ap, n, aq, ar int32
	var F, as, at, au, o, G, H, av, f, p, I, J, aw, K, L, q int32
	var r, ax, ay, az, aA, aB, s, aC, aD, t, aE, u, N, O, aF, g int32
	var v, P, Q, aG, R, S, w, x, aH, aI, aJ, aK, aL, y, aM, aN int32
	var T, aO, h, aP, aQ, d, U, aR, aS, c int32
	var V, aT, aU, aV, aW, aX, aY, aZ, W, X, Y int64
	Z = m.G0
	b = Z - 48
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch aa {
	default:
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	V = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4630))<<(uint(V)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4748))<<(uint(V)%64) | base.I64_extend_i32_u(b+12)
	ad = Fn8682(m, l1, 19618064, 16778202, b+16)
	a = m.M
	c = ad
a:
	m.G0 = b + 48
	return c
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 12
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 17179869188
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 17179869192
	if uint32(h) < 5 {
		goto m
	}
	aQ = m.G0
	d = aQ - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	W = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = W | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = W | base.I64_extend_i32_u(d+12)
	Fn8594(m, 16778292, d+16, 20108084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + 4
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4899))<<32 | base.I64_extend_i32_u(b+44)
	aO = Fn8682(m, l1, 19618064, 16780069, b+16)
	a = m.M
	c = aO
	goto a
k:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 14 < uint32(aE-u) {
		y = u
		goto b
	}
	N = 15
	O = 1
	aF = m.G0
	g = aF - 16
	m.G0 = g
	v = N + u
	if uint32(N) <= uint32(v) {
		goto n
	}
	P = 0
	Fn8633(m, P, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 21 < uint32(au-o) {
		s = o
		goto c
	}
	G = 22
	H = 1
	av = m.G0
	f = av - 16
	m.G0 = f
	p = G + o
	if uint32(G) <= uint32(p) {
		goto o
	}
	I = 0
	Fn8633(m, I, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(b+44)
	at = Fn8682(m, l1, 19618064, 16778921, b+16)
	a = m.M
	c = at
	goto a
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 13 < uint32(ai-i) {
		n = i
		goto d
	}
	z = 14
	A = 1
	aj = m.G0
	e = aj - 16
	m.G0 = e
	j = z + i
	if uint32(z) <= uint32(j) {
		goto p
	}
	B = 0
	Fn8633(m, B, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(b+44)
	ah = Fn8682(m, l1, 19618064, 16778990, b+16)
	a = m.M
	c = ah
	goto a
e:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(b+44)
	af = Fn8682(m, l1, 19618064, 16778946, b+16)
	a = m.M
	c = af
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n + 14
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = ar + n
	aT = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(F))) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(F)+6)) = aU
	c = aq
	goto a
q:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = ap
	goto d
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = 8
	E = C << 1
	if uint32(j) < uint32(E) {
		goto r
	}
	k = j
s:
	if uint32(k) < uint32(D) {
		goto t
	}
	l = k
u:
	Fn8635(m, e+4, C, ak, l, A, A)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if al != 1 {
		goto v
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, am, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	k = E
	goto s
t:
	l = D
	goto u
v:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ao
	m.G0 = e + 16
	goto q
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s + 22
	aC = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = aD + s
	aV = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(t))) = aV
	aW = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(t)+14)) = aX
	c = aC
	goto a
w:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = aB
	goto c
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = 8
	L = J << 1
	if uint32(p) < uint32(L) {
		goto x
	}
	q = p
y:
	if uint32(q) < uint32(K) {
		goto z
	}
	r = q
A:
	Fn8635(m, f+4, J, aw, r, H, H)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ax != 1 {
		goto B
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, ay, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	q = L
	goto y
z:
	r = K
	goto A
B:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aA
	m.G0 = f + 16
	goto w
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y + 15
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = aN + y
	aY = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(T))) = aY
	aZ = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(T)+7)) = aZ
	c = aM
	goto a
C:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = aL
	goto b
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = 8
	S = Q << 1
	if uint32(v) < uint32(S) {
		goto D
	}
	w = v
E:
	if uint32(w) < uint32(R) {
		goto F
	}
	x = w
G:
	Fn8635(m, g+4, Q, aG, x, O, O)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aH != 1 {
		goto H
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, aI, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	w = S
	goto E
F:
	x = R
	goto G
H:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aK
	m.G0 = g + 16
	goto C
m:
	U = b + 16
	aR = *(*int32)(unsafe.Add(a, uint32(U+h<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR
	X = 32
	Y = base.I64_extend_i32_u(int32(4630)) << (uint(X) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4664))<<(uint(X)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y | base.I64_extend_i32_u(b+8)
	aS = Fn8682(m, l1, 19618064, 16779032, U)
	a = m.M
	c = aS
	goto a
}
func Fn10491(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, d, C, i, q, j, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, e, R, k, l, h, n, u, S, g, T, v, r, b int32
	var o, w, f, U, p, s, V, W, X, Y, Z, aa, c, ab, ac, x int32
	var y, z, ad int32
	var ae, af, ag, ah, A, B, ai, aj int64
	t = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if d != 0 {
		goto d
	}
	q = 1
b:
	j = 3
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+28)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if Q == j {
		goto e
	}
	l = 0
	h = t
	n = t
a:
	u = -1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if S != u {
		goto f
	}
	z = u
	B = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = P
	*(*uint16)(unsafe.Add(a, uint32(l0)+30)) = uint16(J)
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = aj
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+68)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = z
	*(*uint8)(unsafe.Add(a, uint32(l0)+88)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = h
	return
h:
	Fn8571(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8571(m, 4, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8571(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	i = Fn12723(m, d)
	a = m.M
	if i == 0 {
		goto k
	}
	if d == 0 {
		q = i
		goto b
	}
	base.MemoryCopy(m, i, C, d)
	q = i
	goto b
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	if e == 0 {
		l = j
		h = 0
		n = 1
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1+76)))
	k = Fn12723(m, e)
	a = m.M
	if k == 0 {
		goto j
	}
	if e == 0 {
		l = j
		h = e
		n = k
		goto a
	}
	base.MemoryCopy(m, k, R, e)
	l = j
	h = e
	n = k
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if g != 0 {
		goto l
	}
	A = 4
m:
	z = g
	B = base.I64_extend_i32_u(g)<<32 | A
	goto g
l:
	T = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	v = g * 72
	r = Fn12723(m, v)
	a = m.M
	if r == 0 {
		goto i
	}
	b = T
	o = 0
	w = g
n:
	if g*72 == o {
		goto o
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if f != 0 {
		goto p
	}
	s = 1
c:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+32))
	af = *(*int64)(unsafe.Add(a, uint32(b)+40))
	V = *(*int32)(unsafe.Add(a, uint32(b)+48))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b)+30)))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = r + o
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	*(*int32)(unsafe.Add(a, uint32(c+4))) = aa
	*(*int32)(unsafe.Add(a, uint32(c+8))) = Z
	*(*int32)(unsafe.Add(a, uint32(c+12))) = Y
	*(*int32)(unsafe.Add(a, uint32(c+16))) = f
	*(*int32)(unsafe.Add(a, uint32(c+20))) = s
	*(*int32)(unsafe.Add(a, uint32(c+24))) = f
	*(*uint16)(unsafe.Add(a, uint32(c+28))) = uint16(X)
	*(*uint16)(unsafe.Add(a, uint32(c+30))) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(c+48))) = V
	*(*int64)(unsafe.Add(a, uint32(c+40))) = af
	*(*int64)(unsafe.Add(a, uint32(c+32))) = ae
	ag = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(c+52))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(c+60))) = ah
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	*(*uint8)(unsafe.Add(a, uint32(c+68))) = uint8(ac)
	x = 72
	y = w + -1
	if y != 0 {
		b = b + x
		o = o + x
		w = y
		goto n
	}
o:
	A = base.I64_extend_i32_u(r)
	goto m
p:
	U = *(*int32)(unsafe.Add(a, uint32(b+20)))
	p = Fn12723(m, f)
	a = m.M
	if p == 0 {
		goto h
	}
	if f == 0 {
		s = p
		goto c
	}
	base.MemoryCopy(m, p, U, f)
	s = p
	goto c
}
func Fn10694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ac, b, L, j, ad, ae, g, af, d, q, z, ag, ah, A, h, e int32
	var l, N, ai, O, P, aj, ak, Q, r, al, am, an, ao, n, R, S int32
	var ap, aq, ar, as, s, T, at, U, c, au, o, t, V, u, av, B int32
	var aw, C, ax, D, E, W, ay, az, aA, aB, aC, k, X, aD, Y, p int32
	var F, i, G, H, Z, I, J, v, K, f, w, x, y, aa, ab int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, aW, aX, aY int64
	ac = m.G0
	b = ac - 96
	m.G0 = b
	L = 8
	j = b + L
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	ae = m.G0
	g = ae - 48
	m.G0 = g
	Fn9642(m, g+L, ad, l2, l3)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if af == -1 {
		goto l
	}
	d = Fn12722(m, 72)
	a = m.M
	if d == 0 {
		goto m
	}
	if l3 == 0 {
		z = 1
		goto e
	}
	q = Fn12722(m, l3)
	a = m.M
	if q == 0 {
		goto n
	}
	if l3 == 0 {
		z = q
		goto e
	}
	base.MemoryCopy(m, q, l2, l3)
	z = q
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	aE = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967296
o:
	m.G0 = g + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N == -1 {
		goto p
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+33))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(l0)+17)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
a:
	m.G0 = b + 96
	return
n:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ag
	aJ = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = aJ
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	goto o
p:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch ai {
	default:
	case 1:
		goto q
	case 2:
		O = A
		goto f
	}
g:
	if l != -2 {
		B = h
		goto h
	}
	P = Fn501(m, e)
	a = m.M
	if -1 < P {
		B = P
		goto h
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = ak + 88
	r = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj
	if r == 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)+4))
	am = *(*int32)(unsafe.Add(a, _consts[138]))
	if am == 2 {
		goto s
	}
	an = 0
	ao = m.G0
	n = ao - 16
	m.G0 = n
	R = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = an
	S = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b + 95
	ap = *(*int32)(unsafe.Add(a, _consts[138]))
	if ap != 2 {
		goto t
	}
	Fn4273(m, S)
	a = m.M
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = R
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if ar == aq {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = n + 16
s:
	as = *(*int32)(unsafe.Add(a, _consts[139]))
	if al == as {
		goto u
	}
	s = b + 56
	T = 0
	at = m.G0
	U = 48
	c = at - U
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(T)
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(au)
	Fn11411(m, c+36, c+47)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = aQ
	m.G0 = c + U
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	u = b + 56
	aR = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aY
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = av
w:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
f:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(O)
	goto g
q:
	if A&255 != 0 {
		goto g
	}
	O = 0
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if l == -2 {
		goto w
	}
	if l < 1 {
		goto a
	}
	Fn12726(m, e)
	a = m.M
	goto a
j:
	if l3 == 0 {
		f = I
		w = J
		x = v
		y = K
		goto c
	}
	base.MemoryCopy(m, v, l2, l3)
	f = I
	w = J
	x = v
	y = K
	goto c
x:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8570(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aw != 1 {
		goto B
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(B) < uint32(C) {
		goto C
	}
B:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ax == 0 {
		goto D
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(D) < uint32(B) {
		goto E
	}
D:
	if l != -2 {
		goto F
	}
	G = e
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	goto a
r:
	o = b + 56
	t = Fn12722(m, 8)
	a = m.M
	if t != 0 {
		goto G
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn11406(m, n+4)
	a = m.M
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(t))) = 19765396
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+28)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(V)
	goto v
E:
	H = Fn12723(m, 72)
	a = m.M
	if H == 0 {
		goto x
	}
	if l3 != 0 {
		goto H
	}
	f = H
	w = -2147483592
	x = 1
	y = D
	goto c
F:
	if -1 < h {
		goto I
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, az, 16907759)
	a = m.M
	i = ay
b:
	if i == 0 {
		goto y
	}
	if l < 1 {
		G = i
		goto k
	}
	Fn12726(m, e)
	a = m.M
	G = i
	goto k
C:
	E = Fn12723(m, 72)
	a = m.M
	if E == 0 {
		goto A
	}
	if l3 == 0 {
		f = E
		w = -2147483593
		x = 1
		y = C
		goto c
	}
	W = Fn12723(m, l3)
	a = m.M
	if W == 0 {
		goto z
	}
	I = E
	J = -2147483593
	v = W
	K = C
	goto j
I:
	if e == 0 {
		goto J
	}
	if h == 1 {
		aA = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		i = aA*24 + 20268852
		goto b
	}
J:
	if h == 0 {
		i = 20268832
		goto b
	}
	if !(uint32(h) < 2147483631) {
		aB = 0
		aC = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, aC, 16928966)
		a = m.M
		i = aB
		goto b
	}
	k = Fn2372(m, h+17)
	a = m.M
	if k == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20154224
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = X + 1
L:
	Fn2197(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(k+8))) = h
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(k+h+16))) = uint8(aD)
	p = k
M:
	if e == 0 {
		F = p
		goto d
	}
	if h == 0 {
		F = p
		goto d
	}
	base.MemoryCopy(m, p+16, e, h)
	i = p
	goto b
d:
	i = F
	goto b
K:
	Y = Fn4137(m)
	a = m.M
	if Y != 0 {
		p = Y
		goto M
	}
	F = 0
	goto d
H:
	Z = Fn12723(m, l3)
	a = m.M
	if Z != 0 {
		I = H
		J = -2147483592
		v = Z
		K = D
		goto j
	}
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10779(m *base.Module, l0 int32) int32 {
	a := m.M
	var aa, b, u, ab, ac, ad, v, ae, af, f, w, x, ag, ah, ai, aj int32
	var y, ak, e, al, am, z, n, an, ao, ap, aq, h, A, B, ar, as int32
	var at, au, o, C, av, D, c, aw, ax, ay, E, F, G, H, I, J int32
	var K, L, k, az, N, O, aA, s, p, aB, aC, aD, g, aE, i, t int32
	var P, aF, aG, aH, Q, R, d, S, T, j, q, U, r, V, W, X int32
	var Y, Z, l int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	_ = ab
	aa = m.G0
	b = aa - 112
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < u {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
h:
	ab = 0
	aI = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	ac = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 111
	if ac == 2 {
		y = 20507668
		goto i
	}
	ad = 20507664
	v = b + 52
	ae = 0
	af = m.G0
	f = af - 32
	m.G0 = f
	w = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = ae
	x = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	ag = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ag
	aJ = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aJ
	ah = *(*int32)(unsafe.Add(a, _consts[159]))
	if ah != 2 {
		goto j
	}
	Fn4273(m, x)
	a = m.M
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = w
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if aj == ai {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = f + 32
	y = 20507668
i:
	ak = *(*int32)(unsafe.Add(a, uint32(y)))
	e = Fn2167(m, l0, ak)
	a = m.M
	if e != 0 {
		goto k
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	z = am + 88
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if n == 0 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ao = *(*int32)(unsafe.Add(a, _consts[138]))
	if ao == 2 {
		goto m
	}
	ap = 0
	aq = m.G0
	h = aq - 16
	m.G0 = h
	A = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = ap
	B = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b + 111
	ar = *(*int32)(unsafe.Add(a, _consts[138]))
	if ar != 2 {
		goto n
	}
	Fn4273(m, B)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = A
	at = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if at == as {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = h + 16
m:
	au = *(*int32)(unsafe.Add(a, _consts[139]))
	if an == au {
		goto o
	}
	o = b + 72
	C = 0
	av = m.G0
	D = 48
	c = av - D
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(C)
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aw)
	Fn11411(m, c+36, c+47)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = aN
	m.G0 = c + D
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = b + 72
	aS = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	Fn8816(m, b+8)
	a = m.M
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < V {
		l = 0
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	X = 0
	if W != 0 {
		l = X
		goto b
	}
	Y = l0
	Z = X
q:
	Fn2144(m, Y)
	a = m.M
	l = Z
b:
	m.G0 = b + 112
	return l
j:
	Fn8670(m, ad, f+8)
	a = m.M
	goto d
o:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	j = b + 72
	q = Fn12722(m, 8)
	a = m.M
	if q != 0 {
		goto r
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+87)))
	if ay&16 != 0 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, _consts[148]))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = E + 1
t:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	Fn2144(m, e)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, _consts[148]))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, _consts[148])) = I
	if I != 0 {
		goto c
	}
	Fn2144(m, 20225472)
	a = m.M
	goto c
n:
	Fn11406(m, h+4)
	a = m.M
	goto e
s:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	if K != 0 {
		goto g
	}
	Fn2144(m, l0)
	a = m.M
g:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	k = Fn3114(m, e, b+52)
	a = m.M
	if k == L {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	switch az + -8 {
	case 0:
		goto v
	default:
		d = 1
	case 3:
		goto w
	}
a:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		l = d
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		l = d
		goto b
	}
	Y = e
	Z = d
	goto q
u:
	N = 16
	O = b + N
	aA = m.G0
	s = aA - N
	m.G0 = s
	p = Fn4125(m)
	a = m.M
	if p == 0 {
		goto x
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aC = *(*int32)(unsafe.Add(a, _consts[138]))
	if aC == 2 {
		goto y
	}
	Fn8564(m, s+15)
	a = m.M
y:
	aD = *(*int32)(unsafe.Add(a, _consts[139]))
	if aB == aD {
		goto z
	}
	Fn8565(m, O, p)
	a = m.M
A:
	m.G0 = s + 16
	g = 1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aE == 0 {
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if t == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if P == 0 {
		goto C
	}
	m.T0[P].(func(*base.Module, int32))(m, t)
	a = m.M
C:
	aF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aF == 0 {
		d = g
		goto a
	}
	Fn12726(m, t)
	a = m.M
	d = g
	goto a
w:
	aQ = *(*int64)(unsafe.Add(a, uint32(k)))
	aR = *(*int64)(unsafe.Add(a, uint32(k+3)))
	d = base.B2i32(aQ^7598807758542761827|(aR^8317708060514805100) != 0)
	goto a
v:
	aO = *(*int64)(unsafe.Add(a, uint32(k)))
	if aO == 8317701510555858274 {
		d = 0
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(k)))
	d = base.B2i32(aP != 7308613718931431780)
	goto a
z:
	Fn8570(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8566(m, O)
	a = m.M
	goto A
B:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[137]))
	if !(aG < aH) {
		Fn8601(m, i)
		a = m.M
		d = g
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		d = g
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		d = g
		goto a
	}
	Fn2144(m, i)
	a = m.M
	d = g
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(q))) = 19765396
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(U)
	goto p
}
func Fn10920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, b, t, ae, af, ag, ah, n, u, A, ai, B, C, D, E, F int32
	var G, aj, v, w, H, I, J, ak, f, c, al, K, k, am, an, L int32
	var N, o, O, P, x, Q, ao, R, ap, aq, ar, as, S, T, y, d int32
	var at, au, U, g, V, p, W, av, aw, ax, X, q, Y, ay, az, aA int32
	var h, aB, aC, aD, aE, z, aF, e, aG, aH, aI, aJ, r, i, l, aK int32
	var aL, Z, s, aa, ab, aM, j, aN, aO, ac, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	_, _ = ai, aP
	ad = m.G0
	b = ad - 176
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, _consts[137]))
	if t <= -1 {
		goto g
	}
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = t + 1
	af = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if af == ae {
		goto h
	}
	ag = 0
	ah = m.G0
	n = ah - 16
	m.G0 = n
	u = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if u == 1 {
		goto i
	}
	A = u
j:
	*(*uint8)(unsafe.Add(a, _consts[140])) = uint8(A)
	if u != 1 {
		goto b
	}
	ai = 0
	B = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	C = 1
	*(*uint8)(unsafe.Add(a, _consts[160])) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(B)
	if B == C {
		goto k
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[161]))
	if E == D {
		goto l
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[162]))
	aj = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, _consts[163])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[161])) = F
	*(*uint8)(unsafe.Add(a, _consts[160])) = uint8(F)
	v = D
m:
	w = *(*int32)(unsafe.Add(a, uint32(G+v)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = I
	if I != 0 {
		goto e
	}
	Fn2144(m, w)
	a = m.M
e:
	J = v + 4
	if E<<2 != J {
		v = J
		goto m
	}
	if aj == 0 {
		goto b
	}
	Fn12725(m, G)
	a = m.M
b:
	m.G0 = n + 16
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn8609(m, b+136, 19592756, l1, l2, b+8, 2)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if aR == 1 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto n
	}
	c = b + 136
	al = m.G0
	K = 16
	k = al - K
	m.G0 = k
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if an&K != 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, _consts[148]))
	if 1073741823 < L {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = L + 1
p:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
q:
	o = Fn12722(m, 8)
	a = m.M
	if o == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	P = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c))) = P
s:
	m.G0 = k + 16
	ap = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ap == 0 {
		goto t
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	Fn8641(m, b+64, 19589395, 10, b+16)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	as = *(*int32)(unsafe.Add(a, uint32(b)+80))
	r = as
	i = aq
	l = ar
c:
	if r != 1 {
		goto u
	}
	if l != 0 {
		goto v
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = aL + 88
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = i
	if s == aK {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	if ab != 0 {
		goto a
	}
	Fn2144(m, s)
	a = m.M
a:
	ac = 0
w:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = aQ + -1
	m.G0 = b + 176
	return ac
f:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	r = aJ
	i = aH
	l = aI
	goto c
n:
	aF = m.G0
	e = aF - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19759420
	aG = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aE = m.G0
	z = aE - 16
	m.G0 = z
	if t != -1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, z+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	A = ag
	goto j
l:
	ak = 0
	*(*uint8)(unsafe.Add(a, _consts[160])) = uint8(ak)
	goto b
k:
	Fn10203(m, n+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = x
	Q = Fn3114(m, f, k+12)
	a = m.M
	if Q == x {
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	R = x
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	goto s
y:
	Fn8616(m, b+144)
	a = m.M
	R = 1
	goto z
t:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == y {
		q = y
		goto d
	}
	if d == 20198636 {
		q = 0
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if au&32 != 0 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, _consts[146]))
	if 1073741823 < U {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = U + 1
B:
	g = b + 136
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
C:
	p = Fn12722(m, 8)
	a = m.M
	if p != 0 {
		goto D
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	Fn9689(m, b+136, T, S, q)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if Y == -1 {
		goto f
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+140))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+160))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn8599(m, b+136, az, l0)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aA != 0 {
		goto E
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = a4
	ac = h
	goto w
A:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
F:
	q = d
	goto d
G:
	Fn8641(m, b+104, 19592732, 7, b+136)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+120))
	r = ax
	i = av
	l = aw
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(W)
	goto G
E:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn9357(m, b+16)
	a = m.M
	r = aD
	i = aB
	l = aC
	goto c
x:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aN = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(i+12)))
	Fn8567(m, l, aN, aO)
	a = m.M
	goto a
u:
	aM = m.G0
	j = aM - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(j))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(j)
	Fn8594(m, 16780778, j+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11206(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, E, bo, aa, F, bp, ab, ac, bq, ad, h, ae, G, d, b, af int32
	var e, br, ag, i, j, bs, k, H, ah, l, I, n, bt, ai, bu, aj int32
	var bv, ak, al, J, o, K, L, bw, am, N, bx, an, ao, by, ap, p int32
	var aq, O, f, c, ar, g, bz, as, q, r, bA, s, P, at, t, Q int32
	var au, u, bB, av, bC, aw, bD, ax, ay, R, az, S, T, bE, aA, aB int32
	var v, w, bF, aC, aD, aE, aF, aG, aH, aI, U, V, bG, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, x, y, bH, aR, aS, aT, aU, aV, aW, aX, W int32
	var X, bI, aY, aZ, a0, a1, a2, a3, a4, a5, z, A, bJ, a6, a7, a8 int32
	var a9, ba, bb, bc, Y, Z, bK, bd, be, bf, bg, bh, bi, bj, bk, B int32
	var C, bL, bl, bm, bn int32
	_, _, _, _, _, _, _, _, _, _, _, _ = bo, br, bs, bt, bw, bz, bA, bB, bF, bH, bJ, bL
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	bo = base.B2i32(uint32(D) < uint32(E))
	if uint32(D) < uint32(E) {
		goto a
	}
	aa = 12
b:
	F = l0 + aa
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = 24
	ac = int32(uint32(bp) >> (uint(ab) % 32))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = int32(uint32(bq) >> (uint(ab) % 32))
	h = l0 + base.B2i32(uint32(ad) <= uint32(ac))<<2
	if uint32(D) < uint32(E) {
		goto c
	}
	ae = 8
d:
	G = l0 + ae
	d = *(*int32)(unsafe.Add(a, uint32(G)))
	b = 24
	af = l0 + base.B2i32(uint32(ac) < uint32(ad))<<2
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	br = base.B2i32(uint32(int32(uint32(d)>>(uint(b)%32))) < uint32(int32(uint32(e)>>(uint(b)%32))))
	if uint32(int32(uint32(d)>>(uint(b)%32))) < uint32(int32(uint32(e)>>(uint(b)%32))) {
		goto e
	}
	ag = G
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(F)+3)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	bs = base.B2i32(uint32(i) < uint32(j))
	if uint32(i) < uint32(j) {
		goto g
	}
	k = ag
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	if uint32(i) < uint32(j) {
		goto i
	}
	ah = h
j:
	if uint32(int32(uint32(d)>>(uint(b)%32))) < uint32(int32(uint32(e)>>(uint(b)%32))) {
		goto k
	}
	l = ah
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if uint32(int32(uint32(d)>>(uint(b)%32))) < uint32(int32(uint32(e)>>(uint(b)%32))) {
		goto m
	}
	n = e
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	bt = base.B2i32(uint32(H) < uint32(I))
	if uint32(H) < uint32(I) {
		goto o
	}
	ai = l
p:
	bu = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bu
	if uint32(H) < uint32(I) {
		goto q
	}
	aj = k
r:
	bv = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bv
	ak = l2 + 12
	if uint32(i) < uint32(j) {
		goto s
	}
	al = F
t:
	J = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = J
	o = l0 + 16
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+31)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	bw = base.B2i32(uint32(K) < uint32(L))
	if uint32(K) < uint32(L) {
		goto u
	}
	am = 12
v:
	N = o + am
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	an = 24
	ao = int32(uint32(bx) >> (uint(an) % 32))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = int32(uint32(by) >> (uint(an) % 32))
	p = o + base.B2i32(uint32(ap) <= uint32(ao))<<2
	if uint32(K) < uint32(L) {
		goto w
	}
	aq = 8
x:
	O = o + aq
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	c = 24
	ar = o + base.B2i32(uint32(ao) < uint32(ap))<<2
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	bz = base.B2i32(uint32(int32(uint32(f)>>(uint(c)%32))) < uint32(int32(uint32(g)>>(uint(c)%32))))
	if uint32(int32(uint32(f)>>(uint(c)%32))) < uint32(int32(uint32(g)>>(uint(c)%32))) {
		goto y
	}
	as = O
z:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(N)+3)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	bA = base.B2i32(uint32(q) < uint32(r))
	if uint32(q) < uint32(r) {
		goto A
	}
	s = as
B:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	if uint32(q) < uint32(r) {
		goto C
	}
	at = p
D:
	if uint32(int32(uint32(f)>>(uint(c)%32))) < uint32(int32(uint32(g)>>(uint(c)%32))) {
		goto E
	}
	t = at
F:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	au = l2 + 16
	if uint32(int32(uint32(f)>>(uint(c)%32))) < uint32(int32(uint32(g)>>(uint(c)%32))) {
		goto G
	}
	u = g
H:
	*(*int32)(unsafe.Add(a, uint32(au))) = u
	bB = base.B2i32(uint32(P) < uint32(Q))
	if uint32(P) < uint32(Q) {
		goto I
	}
	av = t
J:
	bC = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = bC
	if uint32(P) < uint32(Q) {
		goto K
	}
	aw = s
L:
	bD = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = bD
	ax = l2 + 28
	if uint32(q) < uint32(r) {
		goto M
	}
	ay = N
N:
	R = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = R
	az = 24
	S = int32(uint32(u) >> (uint(az) % 32))
	T = int32(uint32(n) >> (uint(az) % 32))
	bE = base.B2i32(uint32(S) < uint32(T))
	if uint32(S) < uint32(T) {
		goto O
	}
	aA = n
P:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aA
	aB = 24
	v = int32(uint32(R) >> (uint(aB) % 32))
	w = int32(uint32(J) >> (uint(aB) % 32))
	bF = base.B2i32(uint32(v) < uint32(w))
	if uint32(v) < uint32(w) {
		goto Q
	}
	aC = R
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aC
	aD = 2
	aE = au + bE<<(uint(aD)%32)
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = l2 + base.B2i32(uint32(T) <= uint32(S))<<(uint(aD)%32)
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = 24
	U = int32(uint32(aF) >> (uint(aI) % 32))
	V = int32(uint32(aH) >> (uint(aI) % 32))
	bG = base.B2i32(uint32(U) < uint32(V))
	if uint32(U) < uint32(V) {
		goto S
	}
	aJ = aH
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aJ
	if uint32(v) < uint32(w) {
		goto U
	}
	aK = 0
V:
	aL = ak + aK
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(w) <= uint32(v) {
		goto W
	}
	aN = 0
X:
	aO = ax + aN
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = 24
	x = int32(uint32(aP) >> (uint(aQ) % 32))
	y = int32(uint32(aM) >> (uint(aQ) % 32))
	bH = base.B2i32(uint32(x) < uint32(y))
	if uint32(x) < uint32(y) {
		goto Y
	}
	aR = aP
Z:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = aR
	aS = 2
	aT = aE + bG<<(uint(aS)%32)
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = aG + base.B2i32(uint32(V) <= uint32(U))<<(uint(aS)%32)
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = 24
	W = int32(uint32(aU) >> (uint(aX) % 32))
	X = int32(uint32(aW) >> (uint(aX) % 32))
	bI = base.B2i32(uint32(W) < uint32(X))
	if uint32(W) < uint32(X) {
		goto aa
	}
	aY = aW
ab:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aY
	if uint32(x) < uint32(y) {
		goto ac
	}
	aZ = 0
ad:
	a0 = aL + aZ
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(y) <= uint32(x) {
		goto ae
	}
	a2 = 0
af:
	a3 = aO + a2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = 24
	z = int32(uint32(a4) >> (uint(a5) % 32))
	A = int32(uint32(a1) >> (uint(a5) % 32))
	bJ = base.B2i32(uint32(z) < uint32(A))
	if uint32(z) < uint32(A) {
		goto ag
	}
	a6 = a4
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a6
	a7 = 2
	a8 = aT + bI<<(uint(a7)%32)
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = aV + base.B2i32(uint32(X) <= uint32(W))<<(uint(a7)%32)
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = 24
	Y = int32(uint32(a9) >> (uint(bc) % 32))
	Z = int32(uint32(bb) >> (uint(bc) % 32))
	bK = base.B2i32(uint32(Y) < uint32(Z))
	if uint32(Y) < uint32(Z) {
		goto ai
	}
	bd = bb
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bd
	if uint32(z) < uint32(A) {
		goto ak
	}
	be = 0
al:
	bf = a0 + be
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if uint32(A) <= uint32(z) {
		goto am
	}
	bh = 0
an:
	bi = a3 + bh
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = 24
	B = int32(uint32(bj) >> (uint(bk) % 32))
	C = int32(uint32(bg) >> (uint(bk) % 32))
	bL = base.B2i32(uint32(B) < uint32(C))
	if uint32(B) < uint32(C) {
		goto ao
	}
	bl = bj
ap:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = bl
	if uint32(B) < uint32(C) {
		goto aq
	}
	bm = 0
ar:
	if ba+base.B2i32(uint32(Z) <= uint32(Y))<<2 != bf+bm+4 {
		goto as
	}
	if uint32(C) <= uint32(B) {
		goto at
	}
	bn = 0
au:
	if a8+bK<<2 == bi+bn+4 {
		goto av
	}
as:
	Fn8594(m, 19639664, 153, 19639740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aa = 8
	goto b
c:
	ae = 12
	goto d
e:
	ag = h
	goto f
g:
	k = F
	goto h
i:
	ah = G
	goto j
k:
	l = af
	goto l
m:
	n = d
	goto n
o:
	ai = k
	goto p
q:
	aj = l
	goto r
s:
	al = h
	goto t
u:
	am = 8
	goto v
w:
	aq = 12
	goto x
y:
	as = p
	goto z
A:
	s = N
	goto B
C:
	at = O
	goto D
E:
	t = ar
	goto F
G:
	u = f
	goto H
I:
	av = s
	goto J
K:
	aw = t
	goto L
M:
	ay = p
	goto N
O:
	aA = u
	goto P
Q:
	aC = J
	goto R
S:
	aJ = aF
	goto T
U:
	aK = -4
	goto V
W:
	aN = -4
	goto X
Y:
	aR = aM
	goto Z
aa:
	aY = aU
	goto ab
ac:
	aZ = -4
	goto ad
ae:
	a2 = -4
	goto af
ag:
	a6 = a1
	goto ah
ai:
	bd = a9
	goto aj
ak:
	be = -4
	goto al
am:
	bh = -4
	goto an
ao:
	bl = bg
	goto ap
av:
	return
aq:
	bm = -4
	goto ar
at:
	bn = -4
	goto au
}
func Fn11309(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aq, b, ar, i, as, z, A, c, B, j, k, at, au, C, e, D int32
	var E, F, av, G, H, I, J, K, p, L, aw, N, ax, d, O, P int32
	var h, Q, ay, q, R, S, az, l, aA, aB, r, aC, T, aD, U, V int32
	var W, g, X, aE, n, aF, aG, s, aH, aI, Y, aJ, aK, Z, aL, t int32
	var aa, o, ab, aM, aN, ac, ad, ae, u, v, af, w, ag, ah, ai, aO int32
	var aP, f, aj, ak, x, al, y, am, an, ao int32
	var aQ, aR, aS, aT, aU, ap int64
	_ = as
	aq = m.G0
	b = aq - 64
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	as = base.B2i32(8 < uint32(i))
	if 8 < uint32(i) {
		goto h
	}
	z = 36
i:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l1+z))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	if 8 < uint32(i) {
		goto j
	}
	c = i
k:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 63
	if c < 0 {
		goto l
	}
	if -1 < c {
		goto m
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	d = 0
a:
	if d == 0 {
		goto n
	}
	if c == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 8 < uint32(O) {
		goto p
	}
	if c == 1 {
		r = 0
		goto q
	}
	P = 0
	h = P
	Q = P
r:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = 8
	R = b + q + h
	S = 4
	az = *(*int32)(unsafe.Add(a, uint32(R+S)))
	*(*int32)(unsafe.Add(a, uint32(ay+h))) = az
	l = Q + 2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(R+q)))
	*(*int32)(unsafe.Add(a, uint32(aA+h+S))) = aB
	if c&2147483646 != l {
		h = h + q
		Q = l
		goto r
	}
	if c&1 == 0 {
		goto s
	}
	r = l
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 1
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = r << 2
	aD = *(*int32)(unsafe.Add(a, uint32(b+8|4+T)))
	*(*int32)(unsafe.Add(a, uint32(aC+T))) = aD
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	ae = b + 8 | 4
	u = O
t:
	if u == 0 {
		goto b
	}
	v = ae
	af = u
u:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ah
	if ah != 0 {
		goto c
	}
	Fn2144(m, w)
	a = m.M
c:
	ai = af + -1
	if ai != 0 {
		v = v + 4
		af = ai
		goto u
	}
b:
	m.G0 = b + 64
	return
h:
	z = 4
	goto i
j:
	c = ar
	goto k
d:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ak == 0 {
		goto v
	}
	x = aj
	al = ak
w:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = an
	if an != 0 {
		goto e
	}
	Fn2144(m, y)
	a = m.M
e:
	ao = al + -1
	if ao != 0 {
		x = x + 4
		al = ao
		goto w
	}
v:
	Fn12726(m, aj)
	a = m.M
	goto b
n:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aO = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(aO)
	aP = m.G0
	f = aP - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 67
	*(*int32)(unsafe.Add(a, uint32(f))) = 19759228
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19759212
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 62
	ap = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ap)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ap)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+16, 19759920)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	B = 0
	j = *(*int32)(unsafe.Add(a, _consts[18]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	if k == B {
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115]))) = at
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116]))) = au + -1
	Fn2197(m, k)
	a = m.M
	e = k
y:
	if c != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
A:
	H = *(*int32)(unsafe.Add(a, _consts[18]))
	I = *(*int32)(unsafe.Add(a, uint32(H+3836)))
	J = I + 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	p = e + -8
	*(*int32)(unsafe.Add(a, uint32(K))) = p
	L = e + -4
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K | aw&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = c
	*(*int32)(unsafe.Add(a, uint32(e+8))) = c
	N = H + 3824
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = I
	*(*int32)(unsafe.Add(a, uint32(J))) = p
	d = e
	goto a
f:
	d = G
	goto a
x:
	C = Fn4220(m, 20187664)
	a = m.M
	if C == 0 {
		G = B
		goto f
	}
	e = C
	goto y
z:
	D = Fn2363(m, c, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = D
	if D != 0 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto g
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto g
	}
	Fn2144(m, e)
	a = m.M
g:
	av = Fn4137(m)
	a = m.M
	G = av
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 8 < uint32(ad) {
		goto d
	}
	ae = b + 8 | 4
	u = ad
	goto t
p:
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	V = c & 3
	if uint32(c) < 4 {
		aa = 0
		goto B
	}
	W = 0
	g = W
	X = W
C:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = U + g
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(aE+g))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = 4
	aH = *(*int32)(unsafe.Add(a, uint32(n+s)))
	*(*int32)(unsafe.Add(a, uint32(aG+g+s))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = 8
	aJ = *(*int32)(unsafe.Add(a, uint32(n+Y)))
	*(*int32)(unsafe.Add(a, uint32(aI+g+Y))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = 12
	aL = *(*int32)(unsafe.Add(a, uint32(n+Z)))
	*(*int32)(unsafe.Add(a, uint32(aK+g+Z))) = aL
	t = X + s
	if c&2147483644 != t {
		g = g + 16
		X = t
		goto C
	}
	if V == 0 {
		goto D
	}
	aa = t
B:
	o = aa << 2
	ab = V
E:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(U+o)))
	*(*int32)(unsafe.Add(a, uint32(aM+o))) = aN
	ac = ab + -1
	if ac != 0 {
		o = o + 4
		ab = ac
		goto E
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	goto d
}
func Fn11370(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, b, g, h, k, ad, l, n, y, z, A, d, e, Q, i, B int32
	var C, R, o, p, D, S, T, ae, q, r, E, F, G, H, U, V int32
	var W, I, J, K, L, X, Y, f, Z, j, af, c, s, N, t, u int32
	var O, aa, ab, v, ag, w, x, P int32
	var ah, ai, aj, ak int64
	_ = ae
	ac = m.G0
	b = ac - 32
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if h != 1 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 0 {
		goto k
	}
	y = 4
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(g)
a:
	m.G0 = b + 32
	return
j:
	switch g {
	default:
	case 1:
		goto l
	case 2:
		goto m
	}
	if h != 0 {
		goto c
	}
n:
	X = b + 8
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	af = m.G0
	c = af - 16
	m.G0 = c
	if uint32(j) <= uint32(f) {
		goto o
	}
	s = j << 2
	N = Fn12722(m, s)
	a = m.M
	if N == 0 {
		goto p
	}
	if s == 0 {
		goto q
	}
	base.MemoryCopy(m, N, Z, s)
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	Fn11378(m, X, c+4, Y, f)
	a = m.M
r:
	m.G0 = c + 16
	ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa
	if aa != 0 {
		goto s
	}
	ab = 1
t:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ab)
	goto a
u:
	Fn8571(m, 4, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = k << 2
	n = Fn12723(m, l)
	a = m.M
	if n == 0 {
		goto u
	}
	if l == 0 {
		y = n
		goto b
	}
	base.MemoryCopy(m, n, ad, l)
	y = n
	goto b
l:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v != 0 {
		goto v
	}
	P = 4
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(h)
	goto a
w:
	Fn8571(m, 4, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8571(m, 4, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == e {
		goto y
	}
	R = base.B2i32(uint32(e) < uint32(d)) - base.B2i32(uint32(d) < uint32(e))
z:
	switch R & 255 {
	case 0:
		goto e
	case 1:
		goto A
	default:
	}
	if e != 0 {
		goto B
	}
	D = 4
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn11379(m, b+20, A, d)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	if S != 0 {
		goto C
	}
	T = 1
D:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(T)
	goto a
m:
	if h != 0 {
		goto n
	}
	goto c
A:
	if d != 0 {
		goto E
	}
	E = 4
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn11379(m, b+20, z, e)
	a = m.M
	F = 1
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if g == F {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if U != 0 {
		goto G
	}
	V = 1
H:
	I = H
	J = V
	K = U
	L = G
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(J)
	goto a
e:
	ae = 0
	ai = *(*int64)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[165]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto a
y:
	Q = -4
	i = d << 2
I:
	if i == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(A+Q+i)))
	C = *(*int32)(unsafe.Add(a, uint32(z+Q+i)))
	if B == C {
		i = i + -4
		goto I
	}
	R = base.B2i32(uint32(C) < uint32(B)) - base.B2i32(uint32(B) < uint32(C))
	goto z
B:
	o = e << 2
	p = Fn12723(m, o)
	a = m.M
	if p == 0 {
		goto x
	}
	if o == 0 {
		D = p
		goto f
	}
	base.MemoryCopy(m, p, z, o)
	D = p
	goto f
C:
	T = h
	goto D
E:
	q = d << 2
	r = Fn12723(m, q)
	a = m.M
	if r == 0 {
		goto w
	}
	if q == 0 {
		E = r
		goto g
	}
	base.MemoryCopy(m, r, A, q)
	E = r
	goto g
F:
	if uint32(H) < 4 {
		I = H
		J = F
		K = 0
		L = G
		goto h
	}
	Fn12726(m, G)
	a = m.M
	W = 0
	I = W
	J = F
	K = W
	L = 4
	goto h
G:
	V = g
	goto H
J:
	Fn8633(m, 4, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8633(m, 4, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if f != 0 {
		goto K
	}
	O = 4
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	Fn11378(m, X, c+4, Z, j)
	a = m.M
	goto r
K:
	t = f << 2
	u = Fn12722(m, t)
	a = m.M
	if u == 0 {
		goto J
	}
	if t == 0 {
		O = u
		goto i
	}
	base.MemoryCopy(m, u, Y, t)
	O = u
	goto i
s:
	ab = g
	goto t
L:
	Fn8571(m, 4, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	w = v << 2
	x = Fn12723(m, w)
	a = m.M
	if x == 0 {
		goto L
	}
	if w == 0 {
		P = x
		goto d
	}
	base.MemoryCopy(m, x, ag, w)
	P = x
	goto d
}
func Fn11567(m *base.Module, l0 int32) {
	a := m.M
	var a6, b, d, a7, a8, I, n, R, as, J, a9, q, A, S, ba, g int32
	var bb, K, B, bc, at, T, bd, au, be, e, av, bf, bg, r, aw, s int32
	var ax, U, bh, ay, az, aA, V, aB, W, h, X, bi, bj, bk, t, C int32
	var Y, bl, i, bm, L, D, bn, aC, Z, bo, aD, bp, N, bq, u, aE int32
	var v, aF, aa, br, aG, aH, aI, ab, aJ, ac, j, ad, bs, bt, bu, E int32
	var aK, bv, w, F, ae, bw, k, bx, O, G, by, aL, af, bz, aM, bA int32
	var c, x, aN, y, aO, ag, bB, aP, aQ, aR, ah, aS, ai, l, aj, bC int32
	var bD, bE, aT, z, bF, P, aU, bG, o, ak, aV, aW, bH, aX, aY, al int32
	var am, bI, bJ, bK, bL, bM, an, f, ao, aZ, bN, a0, a1, bO, bP, bQ int32
	var a2, bR, bS, bT, bU, bV, ap, bW, bX, p, aq, a3, bY, a4, ar, bZ int32
	var b0, b1, b2, b3, H, b4, a5, b5, b6, Q, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int64
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+100)))
	if a7 != 1 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a8 == I {
		goto c
	}
	n = d + 80
	R = b + 44
	as = b + 84
	J = d + 4
y:
	a9 = m.G0
	q = a9 - 16
	m.G0 = q
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(ba)+80))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g
	if g == 0 {
		goto g
	}
	if uint32(g) < uint32(A) {
		goto z
	}
	if g == A {
		goto g
	}
A:
	Fn8634(m, S, A, g, A, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 96
	return
r:
	b7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b7 != I {
		goto y
	}
	goto c
a:
	bk = m.G0
	t = bk - 16
	m.G0 = t
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(bl)+80))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	if i == 0 {
		goto h
	}
	if uint32(i) < uint32(C) {
		goto B
	}
	if i == C {
		goto h
	}
C:
	Fn8634(m, Y, C, i, C, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+80))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aw == s {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)+88))
	U = *(*int32)(unsafe.Add(a, uint32(r)+84))
	bh = Fn11568(m, l0)
	a = m.M
	if bh != 10 {
		goto D
	}
	if U == -1 {
		goto E
	}
	ay = 1
	az = ay
	aA = U + ay
F:
	V = Fn11568(m, l0)
	a = m.M
	if 128 <= uint32(V) {
		goto G
	}
	W = 1
s:
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = az
	*(*int32)(unsafe.Add(a, uint32(r)+84)) = aA
	h = W + aw
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = h
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto i
	}
	if uint32(h) < uint32(s) {
		goto H
	}
	if h == s {
		goto i
	}
I:
	Fn8634(m, X, s, h, s, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if uint32(e+-9) < 5 {
		goto b
	}
	if e == 32 {
		goto b
	}
	if uint32(e) < 133 {
		goto a
	}
	av = int32(uint32(e) >> 8)
	switch av + -22 {
	case 0:
		goto K
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto a
	case 10:
		goto L
	case 26:
		goto M
	default:
	}
	if av != 0 {
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e&255)+uint32(_consts[166]))))
	if bg&1 != 0 {
		goto b
	}
	goto a
g:
	if g == A {
		goto N
	}
	K = S + g
	B = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if B <= -1 {
		goto O
	}
	e = B & 255
j:
	m.G0 = q + 16
	goto J
z:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(S+g))))
	if bb < -64 {
		goto A
	}
	goto g
P:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(K)+3)))
	e = au<<6 | be&63 | T<<18&1835008
	goto j
N:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(q+4)
	Fn8594(m, 16778016, q+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	at = bc & 63
	T = B & 31
	if !(4294967263 < uint32(B)) {
		e = T<<6 | at
		goto j
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	au = at<<6 | bd&63
	if 4294967280 <= uint32(B) {
		goto P
	}
	e = au | T<<12
	goto j
K:
	if e != 5760 {
		goto a
	}
	goto b
L:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e&255)+uint32(_consts[166]))))
	if bf&2 == 0 {
		goto a
	}
	goto b
M:
	if e != 12288 {
		goto a
	}
	goto b
d:
	goto r
E:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if ax != -1 {
		az = ax + 1
		aA = U
		goto F
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if !(2048 <= uint32(V)) {
		W = 2
		goto s
	}
	if uint32(V) < 65536 {
		goto Q
	}
	aB = 4
R:
	W = aB
	goto s
Q:
	aB = 3
	goto R
i:
	if h == s {
		goto d
	}
	bj = int32(*(*int8)(unsafe.Add(a, uint32(X+h))))
	if -1 < bj {
		goto d
	}
	goto d
H:
	bi = int32(*(*int8)(unsafe.Add(a, uint32(X+h))))
	if bi < -64 {
		goto I
	}
	goto i
S:
	if N != 35 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bq
	b8 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967296
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = *(*int32)(unsafe.Add(a, uint32(u)+80))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aE == v {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)+88))
	aa = *(*int32)(unsafe.Add(a, uint32(u)+84))
	br = Fn11568(m, l0)
	a = m.M
	if br != 10 {
		goto T
	}
	if aa == -1 {
		goto U
	}
	aG = 1
	aH = aG
	aI = aa + aG
V:
	ab = Fn11568(m, l0)
	a = m.M
	if 128 <= uint32(ab) {
		goto W
	}
	ac = 1
t:
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = aH
	*(*int32)(unsafe.Add(a, uint32(u)+84)) = aI
	j = ac + aE
	*(*int32)(unsafe.Add(a, uint32(u)+80)) = j
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto k
	}
	if uint32(j) < uint32(v) {
		goto X
	}
	if j == v {
		goto k
	}
Y:
	Fn8634(m, ad, v, j, v, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if i == C {
		goto Z
	}
	L = Y + i
	D = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if D <= -1 {
		goto aa
	}
	N = D & 255
l:
	m.G0 = t + 16
	goto S
B:
	bm = int32(*(*int8)(unsafe.Add(a, uint32(Y+i))))
	if bm < -64 {
		goto C
	}
	goto h
ab:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(L)+3)))
	N = aD<<6 | bp&63 | Z<<18&1835008
	goto l
Z:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(t+4)
	Fn8594(m, 16778016, t+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	aC = bn & 63
	Z = D & 31
	if !(4294967263 < uint32(D)) {
		N = Z<<6 | aC
		goto l
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	aD = aC<<6 | bo&63
	if 4294967280 <= uint32(D) {
		goto ab
	}
	N = aD | Z<<12
	goto l
ac:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if bu == I {
		goto m
	}
	E = 0
	aK = 1
ad:
	bv = m.G0
	w = bv - 16
	m.G0 = w
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(bw)+80))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	if k == 0 {
		goto n
	}
	if uint32(k) < uint32(F) {
		goto ae
	}
	if k == F {
		goto n
	}
af:
	Fn8634(m, ae, F, k, F, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto ac
U:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if aF != -1 {
		aH = aF + 1
		aI = aa
		goto V
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if !(2048 <= uint32(ab)) {
		ac = 2
		goto t
	}
	if uint32(ab) < 65536 {
		goto ag
	}
	aJ = 4
ah:
	ac = aJ
	goto t
ag:
	aJ = 3
	goto ah
k:
	if j == v {
		goto e
	}
	bt = int32(*(*int8)(unsafe.Add(a, uint32(ad+j))))
	if -1 < bt {
		goto e
	}
	goto e
X:
	bs = int32(*(*int8)(unsafe.Add(a, uint32(ad+j))))
	if bs < -64 {
		goto Y
	}
	goto k
m:
	b9 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(as))) = b9
	bS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bS
	ca = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(R))) = ca
	bT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	cb = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cd
	bU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if bV != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != bW {
		goto u
	}
	bX = m.G0
	p = bX - 16
	m.G0 = p
	aq = 4
	a3 = *(*int32)(unsafe.Add(a, uint32(J)))
	bY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	a4 = a3 << 1
	if uint32(aq) < uint32(a4) {
		goto aj
	}
	ar = aq
ak:
	Fn12063(m, p+aq, a3, bY, ar, 4, 36)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bZ != 1 {
		goto al
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, b0, b1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	goto m
an:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(x)+80))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aN == y {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)+88))
	ag = *(*int32)(unsafe.Add(a, uint32(x)+84))
	bB = Fn11568(m, l0)
	a = m.M
	if bB != 10 {
		goto ao
	}
	if ag == -1 {
		goto ap
	}
	aP = 1
	aQ = aP
	aR = ag + aP
aq:
	ah = Fn11568(m, l0)
	a = m.M
	if 128 <= uint32(ah) {
		goto ar
	}
	ai = 1
v:
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = aQ
	*(*int32)(unsafe.Add(a, uint32(x)+84)) = aR
	l = ai + aN
	*(*int32)(unsafe.Add(a, uint32(x)+80)) = l
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		goto o
	}
	if uint32(l) < uint32(y) {
		goto as
	}
	if l == y {
		goto o
	}
at:
	Fn8634(m, aj, y, l, y, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if k == F {
		goto au
	}
	O = ae + k
	G = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	if G <= -1 {
		goto av
	}
	c = G & 255
p:
	m.G0 = w + 16
	goto an
ae:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(ae+k))))
	if bx < -64 {
		goto af
	}
	goto n
aw:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(O)+3)))
	c = aM<<6 | bA&63 | af<<18&1835008
	goto p
au:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(w+4)
	Fn8594(m, 16778016, w+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	aL = by & 63
	af = G & 31
	if !(4294967263 < uint32(G)) {
		c = af<<6 | aL
		goto p
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	aM = aL<<6 | bz&63
	if 4294967280 <= uint32(G) {
		goto aw
	}
	c = aM | af<<12
	goto p
ax:
	if c == 10 {
		goto m
	}
	bE = base.B2i32(uint32(c) < 128)
	if bE == 0 {
		goto ay
	}
	z = 1
w:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(z) <= uint32(bF-E) {
		an = aK
		goto x
	}
	P = b + 20
	aU = 1
	bG = m.G0
	o = bG - 16
	m.G0 = o
	ak = z + E
	if uint32(z) <= uint32(ak) {
		goto az
	}
	aV = 0
	Fn8633(m, aV, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto ax
ap:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if aO != -1 {
		aQ = aO + 1
		aR = ag
		goto aq
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if !(2048 <= uint32(ah)) {
		ai = 2
		goto v
	}
	if uint32(ah) < 65536 {
		goto aA
	}
	aS = 4
aB:
	ai = aS
	goto v
aA:
	aS = 3
	goto aB
o:
	if l == y {
		goto f
	}
	bD = int32(*(*int8)(unsafe.Add(a, uint32(aj+l))))
	if -1 < bD {
		goto f
	}
	goto f
as:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(aj+l))))
	if bC < -64 {
		goto at
	}
	goto o
ay:
	if !(2048 <= uint32(c)) {
		z = 2
		goto w
	}
	if uint32(c) < 65536 {
		goto aC
	}
	aT = 4
aD:
	z = aT
	goto w
aC:
	aT = 3
	goto aD
x:
	f = an + E
	if uint32(c) < 128 {
		goto aE
	}
	ao = c&63 | -128
	aZ = int32(uint32(c) >> 6)
	if 2048 <= uint32(c) {
		goto aF
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ao)
	bN = aZ | 192
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bN)
q:
	a2 = z + E
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if bR != I {
		E = a2
		aK = an
		goto ad
	}
	goto am
aG:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	an = bM
	goto x
az:
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	bH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aX = 8
	aY = aW << 1
	if uint32(ak) < uint32(aY) {
		goto aH
	}
	al = ak
aI:
	if uint32(al) < uint32(aX) {
		goto aJ
	}
	am = al
aK:
	Fn12063(m, o+4, aW, bH, am, aU, aU)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bI != 1 {
		goto aL
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, bJ, bK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	al = aY
	goto aI
aJ:
	am = aX
	goto aK
aL:
	bL = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = am
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bL
	m.G0 = o + 16
	goto aG
aE:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(c)
	goto q
aF:
	a0 = int32(uint32(c) >> 12)
	a1 = aZ&63 | -128
	if !(65535 < uint32(c)) {
		*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(ao)
		*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(a1)
		bO = a0 | 224
		*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bO)
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(a1)
	bP = a0&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bP)
	bQ = int32(uint32(c)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bQ)
	goto q
ai:
	b6 = m.G0
	Q = b6 - 16
	m.G0 = Q
	*(*int64)(unsafe.Add(a, uint32(Q))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(Q+15)
	Fn8594(m, 16780778, Q, 19779460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = b3 + ap*36
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = b4
	ce = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(H))) = ch
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap + a5
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 + a5
	goto r
aj:
	ar = a4
	goto ak
al:
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = ar
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = b2
	m.G0 = p + 16
	goto u
}
func Fn11740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, b, d, r, k, t, Y, Z, l, C, n, o, aa, u, ab, ac int32
	var D, E, v, ad, p, g, F, w, h, G, H, s, ae, I, J, K int32
	var L, N, x, y, i, O, P, af, Q, ag, ah, e int32
	var R, S, T, U, f, c, z, V, A, W, q, j, B int64
	_ = aa
	X = m.G0
	b = X - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+255)))
	if t == 255 {
		goto i
	}
	Y = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775916, 12)
	a = m.M
	if Y == 0 {
		goto j
	}
	e = 1
a:
	m.G0 = b + 32
	return e
j:
	l = t + 2
	C = 8
	R = 32
	S = base.I64_extend_i32_u(int32(4971)) << (uint(R) % 64)
	T = base.I64_extend_i32_u(b + 12)
	U = S | base.I64_extend_i32_u(b+C)
	n = 0
k:
	o = n + 1
	aa = base.B2i32(o == l)
	if o == l {
		u = t<<(uint(C)%32) + 256
		goto l
	}
	if uint32(l) <= uint32(n) {
		goto m
	}
	u = n
l:
	if n == 0 {
		goto c
	}
	ab = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, d, 19774836, 2)
	a = m.M
	if ab == 0 {
		goto c
	}
	e = 1
	goto a
i:
	Z = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775929, 25)
	a = m.M
	e = Z
	goto a
n:
	e = v
	goto a
c:
	D = u & 255
	if o == l {
		goto o
	}
	E = D
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4637))<<(uint(R)%64) | T
	v = 1
	ad = Fn8682(m, d, r, 16968403, b+16)
	a = m.M
	if ad != 0 {
		e = v
		goto a
	}
	f = 2
	p = 0
d:
	if o == l {
		goto q
	}
	c = f
	g = p
e:
	F = 256
	if uint32(F) < uint32(g) {
		goto r
	}
	w = F
s:
	h = g
t:
	if w != h {
		goto u
	}
	G = 257
	if uint32(g) < uint32(G) {
		goto v
	}
	H = w
w:
	q = c
	x = H
f:
	j = q
	B = q&-256 | 2
	y = x
	i = base.I32_wrap_i64(int64(uint64(q) >> 32))
x:
	if j&255 == 2 {
		goto y
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(j)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	O = 255
	if base.I32_wrap_i64(j)&O != i&O {
		goto g
	}
	if i&1 == 0 {
		goto z
	}
	if base.I32_wrap_i64(int64(uint64(j)>>16))&65535 == int32(uint32(i)>>16) {
		goto b
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S | T
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	ah = Fn8682(m, d, r, 16777402, b+16)
	a = m.M
	if ah == 0 {
		f = B
		p = y
		goto d
	}
	goto n
m:
	ac = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	e = ac
	goto a
o:
	E = int32(uint32(u) >> 8)
	goto p
h:
	j = V
	B = W | A<<40 + A<<8
	y = L
	i = N
	goto x
q:
	if uint32(p) <= 256 {
		goto A
	}
	q = f
	x = p
	goto f
r:
	w = g
	goto s
B:
	z = base.I64_extend_i32_u(h)
	if c&255 == 2 {
		goto C
	}
	I = base.I32_wrap_i64(int64(uint64(c) >> 32))
	if I&1 != 0 {
		goto D
	}
	J = base.I32_wrap_i64(int64(uint64(c)>>40)) & 255
E:
	if J+1 == h&255 {
		goto F
	}
	V = c
	L = s
	N = I
	A = z
	W = 0
	goto h
u:
	s = h + 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0+h))))
	if ae != D {
		h = s
		goto t
	}
	goto B
v:
	H = G
	goto w
F:
	c = z<<40 | c&4294967295
	g = s
	goto e
C:
	c = z * 1099511628032
	g = s
	goto e
D:
	J = base.I32_wrap_i64(int64(uint64(c) >> 48))
	goto E
A:
	K = 257
	if f&255 == 2 {
		q = 72057598349672449
		x = K
		goto f
	}
	V = f
	L = K
	N = base.I32_wrap_i64(int64(uint64(f) >> 32))
	A = 65536
	W = 4294967297
	goto h
y:
	Q = 1
	ag = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, d, 20106745, Q)
	a = m.M
	if ag == 0 {
		n = o
		goto k
	}
	e = Q
	goto a
b:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	af = Fn8682(m, d, r, 16780778, b+16)
	a = m.M
	if af == 0 {
		f = B
		p = y
		goto d
	}
	e = v
	goto a
z:
	P = 255
	if base.I32_wrap_i64(int64(uint64(j)>>8))&P != int32(uint32(i)>>8)&P {
		goto g
	}
	goto b
	goto b
}
func Fn11798(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, p, q, f, r, i, C, D, j, E, c, s, k, t, g int32
	var u, v, F, G, H, I, J, l, n, d, w, o, x, h, y, K int32
	var L, N, O, P, z, A, Q, e int32
	var R int64
	B = m.G0
	b = B - 144
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(r)+12))
	C = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, 19775288, 10)
	a = m.M
	if C != 0 {
		e = q
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if D&128 != 0 {
		goto b
	}
	j = 1
	E = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630311, j)
	a = m.M
	if E != 0 {
		e = j
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 19767000
	s = 19775332
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c + 49
	k = 19775300
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 19775180
	t = 44
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c + t
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c + 48
	g = 19775316
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	u = 28
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c + u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + 50
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + u
	v = 12
	F = Fn9323(m, l1, 19775624, 11, 19775528, v, b+t, v)
	a = m.M
	if F != 0 {
		e = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	z = G
	A = I
c:
	Q = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, z, 19775928, 1)
	a = m.M
	e = Q
a:
	m.G0 = b + 144
	return e
b:
	J = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630312, 2)
	a = m.M
	if J != 0 {
		e = q
		goto a
	}
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	n = 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + n
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 19767000
	w = 19775332
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d + 49
	o = 19775300
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 19775180
	x = 44
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d + x
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d + 48
	h = 19775316
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d + 40
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	y = 28
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d + y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + 50
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 140
	K = Fn9323(m, b+y, 19775624, 11, 19775528, n, b+x, n)
	a = m.M
	if K != 0 {
		e = l
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, 19630309, 2)
	a = m.M
	if P != 0 {
		e = l
		goto a
	}
	z = f
	A = i
	goto c
}
func Fn12082(m *base.Module, l0 int32) {
	a := m.M
	var av, n, b, aw, ax, f, w, Q, ay, R, x, az, aA, aB, aC, S int32
	var aD, y, z, T, U, aE, aF, g, A, V, aG, W, B, aH, aI, aJ int32
	var aK, aL, C, X, Y, D, o, Z, E, t, p, k, aa, ab, ac, aM int32
	var c, q, r, aN, d, F, ad, s, ae, af, aO, aP, h, G, ag, aQ int32
	var ah, H, aR, aS, aT, aU, aV, u, ai, v, i, I, J, aj, ak, aW int32
	var aX, j, K, al, aY, am, L, aZ, a0, a1, a2, a3, N, an, a4, e int32
	var O, l, ao, ap, P, aq, ar, a5, a6 int32
	var as, at, au int64
	av = m.G0
	n = av - 16
	m.G0 = n
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aw != 0 {
		goto b
	}
	ax = m.G0
	f = ax - 16
	m.G0 = f
	w = 4
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = Q << 1
	if uint32(w) < uint32(R) {
		goto k
	}
	x = w
l:
	Fn12063(m, f+w, Q, ay, x, 4, 8)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if az != 1 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, aA, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = n + 16
	return
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		goto n
	}
	D = y
	o = b
o:
	if b == 1 {
		v = D
		i = o
		goto c
	}
	Z = 0
	E = D
	t = Z
	p = Z
p:
	k = o + p
	if uint32(k) <= uint32(p) {
		goto q
	}
	aa = E + t
	ab = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if ab == 55295 {
		q = 57344
		goto d
	}
	ac = ab + 1
	if 4293855231 < uint32(ac^55296+-1114112) {
		q = ac
		goto d
	}
	Fn8672(m, 19631636, 43, 20089728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(aD))) = 4785070309113856
	goto a
k:
	x = R
	goto l
m:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aC
	m.G0 = f + 16
	goto b
n:
	if z == 57344 {
		U = 55295
		goto e
	}
	T = z + -1
	if 4293855231 < uint32(T^55296+-1114112) {
		U = T
		goto e
	}
	Fn8672(m, 19631636, 43, 20089696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != aE {
		C = y
		goto f
	}
	aF = m.G0
	g = aF - 16
	m.G0 = g
	A = 4
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = V << 1
	if uint32(A) < uint32(W) {
		goto r
	}
	B = A
s:
	Fn12063(m, g+A, V, aG, B, 4, 8)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aH != 1 {
		goto t
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, aI, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	X = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = C + b<<3
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	D = C
	o = X
	goto o
u:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = aL
	goto f
r:
	B = W
	goto s
t:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aK
	m.G0 = g + 16
	goto u
c:
	I = b + -1
	if uint32(i) <= uint32(I) {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(v+I<<3+4)))
	if 1114111 <= uint32(J) {
		O = v
		l = i
		goto g
	}
	if J == 55295 {
		ak = 57344
		goto w
	}
	aj = J + 1
	if uint32(aj^55296+-1114112) <= 4293855231 {
		goto x
	}
	ak = aj
w:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != aW {
		N = v
		goto h
	}
	aX = m.G0
	j = aX - 16
	m.G0 = j
	K = 4
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = al << 1
	if uint32(K) < uint32(am) {
		goto y
	}
	L = K
z:
	Fn12063(m, j+K, al, aY, L, 4, 8)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aZ != 1 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, a0, a1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	v = u
	i = o + r
	goto c
C:
	Fn8672(m, 19631636, 43, 20089696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn8672(m, 19631636, 43, 20089712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = p + 1
	if uint32(r) < uint32(k) {
		goto E
	}
	aN = m.G0
	d = aN - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	at = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = at | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = at | base.I64_extend_i32_u(d+12)
	Fn8594(m, 16778292, d+16, 19779188)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aM = m.G0
	c = aM - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	as = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = as | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = as | base.I64_extend_i32_u(c+12)
	Fn8594(m, 16778292, c+16, 19779172)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	F = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if F == 57344 {
		s = 55295
		goto F
	}
	if F == 0 {
		goto G
	}
	ad = F + -1
	if uint32(ad^55296+-1114112) < 4293855232 {
		goto C
	}
	s = ad
F:
	if uint32(s) < uint32(q) {
		goto H
	}
	ae = s
I:
	if uint32(q) < uint32(s) {
		goto J
	}
	af = s
K:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != aO {
		u = E
		goto i
	}
	aP = m.G0
	h = aP - 16
	m.G0 = h
	G = 4
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = ag << 1
	if uint32(G) < uint32(ah) {
		goto L
	}
	H = G
M:
	Fn12063(m, h+G, ag, aQ, H, 4, 8)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aR != 1 {
		goto N
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, aS, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	goto D
H:
	ae = q
	goto I
J:
	af = q
	goto K
i:
	ai = u + o<<3 + t
	*(*int32)(unsafe.Add(a, uint32(ai))) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k + 1
	*(*int32)(unsafe.Add(a, uint32(ai+4))) = ae
	if b+-1 == r {
		goto B
	}
	E = u
	t = t + 8
	p = r
	goto p
O:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = aV
	goto i
L:
	H = ah
	goto M
N:
	aU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aU
	m.G0 = h + 16
	goto O
g:
	if uint32(l) < uint32(b) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	if l == b {
		goto a
	}
	ao = l - b
	ap = ao << 3
	if ap == 0 {
		goto Q
	}
	base.MemoryCopy(m, O, O+b<<3, ap)
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ao
	goto a
x:
	Fn8672(m, 19631636, 43, 20089728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a4 = m.G0
	e = a4 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	au = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = au | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = au | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19779156)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	an = N + i<<3
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(an))) = ak
	O = N
	l = i + 1
	goto g
R:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = a3
	goto h
y:
	L = am
	goto z
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a2
	m.G0 = j + 16
	goto R
P:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	P = n + 4
	aq = 19778612
	ar = *(*int32)(unsafe.Add(a, uint32(P)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if a5 != 1 {
		goto S
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Fn8618(m, ar, a6, l, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn8618(m, 0, ar, l, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch b {
	default:
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		g = *(*int32)(unsafe.Add(a, uint32(f)+12))
		h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, d, e)
		a = m.M
		return h
	case 1:
		i = Fn9132(m, l0+4, l1)
		a = m.M
		return i
	case 2:
		j = *(*int32)(unsafe.Add(a, uint32(l1)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		l = *(*int32)(unsafe.Add(a, uint32(k)+12))
		n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, 20090680, 24)
		a = m.M
		return n
	case 3:
		o = *(*int32)(unsafe.Add(a, uint32(l1)))
		p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		q = *(*int32)(unsafe.Add(a, uint32(p)+12))
		r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, 20090704, 27)
		a = m.M
		return r
	case 4:
		s = *(*int32)(unsafe.Add(a, uint32(l1)))
		t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		u = *(*int32)(unsafe.Add(a, uint32(t)+12))
		v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, 20090731, 26)
		a = m.M
		return v
	case 5:
		w = *(*int32)(unsafe.Add(a, uint32(l1)))
		x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		y = *(*int32)(unsafe.Add(a, uint32(x)+12))
		z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 20090757, 25)
		a = m.M
		return z
	case 6:
		A = *(*int32)(unsafe.Add(a, uint32(l1)))
		B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		C = *(*int32)(unsafe.Add(a, uint32(B)+12))
		D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 20090782, 12)
		a = m.M
		return D
	case 7:
		E = *(*int32)(unsafe.Add(a, uint32(l1)))
		F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		G = *(*int32)(unsafe.Add(a, uint32(F)+12))
		H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, 20090794, 19)
		a = m.M
		return H
	case 8:
		I = *(*int32)(unsafe.Add(a, uint32(l1)))
		J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		K = *(*int32)(unsafe.Add(a, uint32(J)+12))
		L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, 20090813, 19)
		a = m.M
		return L
	case 9:
		N = *(*int32)(unsafe.Add(a, uint32(l1)))
		O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		P = *(*int32)(unsafe.Add(a, uint32(O)+12))
		Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, 20090832, 14)
		a = m.M
		return Q
	case 10:
		R = *(*int32)(unsafe.Add(a, uint32(l1)))
		S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		T = *(*int32)(unsafe.Add(a, uint32(S)+12))
		U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 20090846, 14)
		a = m.M
		return U
	case 11:
		V = *(*int32)(unsafe.Add(a, uint32(l1)))
		W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		X = *(*int32)(unsafe.Add(a, uint32(W)+12))
		Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, 20090860, 12)
		a = m.M
		return Y
	case 12:
		Z = *(*int32)(unsafe.Add(a, uint32(l1)))
		aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
		ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, 20090872, 14)
		a = m.M
		return ac
	case 13:
		ad = *(*int32)(unsafe.Add(a, uint32(l1)))
		ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
		ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, 20090886, 14)
		a = m.M
		return ag
	case 14:
		ah = *(*int32)(unsafe.Add(a, uint32(l1)))
		ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
		ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ah, 20090900, 19)
		a = m.M
		return ak
	case 15:
		al = *(*int32)(unsafe.Add(a, uint32(l1)))
		am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		an = *(*int32)(unsafe.Add(a, uint32(am)+12))
		ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, 20090919, 26)
		a = m.M
		return ao
	case 16:
		ap = *(*int32)(unsafe.Add(a, uint32(l1)))
		aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
		as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, ap, 20090945, 62)
		a = m.M
		return as
	case 17:
		at = *(*int32)(unsafe.Add(a, uint32(l1)))
		au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		av = *(*int32)(unsafe.Add(a, uint32(au)+12))
		aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, at, 20091007, 20)
		a = m.M
		return aw
	case 18:
		ax = *(*int32)(unsafe.Add(a, uint32(l1)))
		ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
		aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, 20091027, 52)
		a = m.M
		return aA
	case 19:
		aB = *(*int32)(unsafe.Add(a, uint32(l1)))
		aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
		aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, aB, 20091079, 44)
		a = m.M
		return aE
	case 20:
		aF = *(*int32)(unsafe.Add(a, uint32(l1)))
		aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
		aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, aF, 20091123, 36)
		a = m.M
		return aI
	case 21:
		aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
		aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
		aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, aJ, 20091159, 14)
		a = m.M
		return aM
	case 22:
		aN = *(*int32)(unsafe.Add(a, uint32(l1)))
		aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
		aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, aN, 20091173, 19)
		a = m.M
		return aQ
	case 23:
		aR = *(*int32)(unsafe.Add(a, uint32(l1)))
		aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
		aU = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, aR, 20091192, 28)
		a = m.M
		return aU
	case 24:
		aV = *(*int32)(unsafe.Add(a, uint32(l1)))
		aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aX = *(*int32)(unsafe.Add(a, uint32(aW)+12))
		aY = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, aV, 20091220, 24)
		a = m.M
		return aY
	}
}
func Fn12199(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bz, b, F, bA, c, bB, e, G, B, ar, l, H, f, bC, I, bD int32
	var n, as, J, bE, at, bF, bG, au, bH, bI, o, K, av, aw, L, bJ int32
	var bK, N, ax, bL, bM, bN, i, p, q, d, bO, g, O, C, ay, r int32
	var P, h, bP, Q, bQ, s, az, R, bR, aA, bS, bT, aB, bU, bV, t int32
	var S, aC, aD, T, bW, bX, U, aE, bY, bZ, b0, j, aF, aG, b1, aH int32
	var V, aI, aJ, W, aK, b2, aL, aM, aN, X, b3, aO, aP, u, Y, aQ int32
	var Z, aR, b4, aS, aT, aU, aa, b5, aV, aW, ab, aX, aY, b6, aZ, a0 int32
	var a1, D, ac, ad, b7, a2, a3, ae, b8, a4, a5, b9, ca, cb int32
	var v, af, ag, w, a6, ah, a7, a8, a9, ba, cc, ai, bb, aj, bc, bd int64
	var be, x, ak, al, y, bf, am, bg, bh, bi, bj, cd, an, bk, ao, bl int64
	var bm, bn, k, z, E, bo, A, bp, ap, bq, br, bs, bt, ce, bu, bv int64
	var bw, bx, by, aq, cf int64
	_, _ = bC, bP
	bz = m.G0
	b = bz - 64
	m.G0 = b
	F = Fn12723(m, 16)
	a = m.M
	if F == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 16
	if l2 != 0 {
		goto k
	}
	bA = 45
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(bA)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	c = b + 52
	bB = m.G0
	e = bB - 16
	m.G0 = e
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(B) <= uint32(G) {
		goto l
	}
	ar = 1
	l = G + ar
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = int32(*(*int8)(unsafe.Add(a, uint32(H+G))))
	bC = base.B2i32(-1 < f)
	if -1 < f {
		goto m
	}
	I = 2
n:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(I) <= uint32(bD-n) {
		goto o
	}
	Fn12192(m, c, n, I)
	a = m.M
o:
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = as + n
	if -1 < f {
		goto p
	}
	bE = f & 191
	*(*uint8)(unsafe.Add(a, uint32(J)+1)) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 2
	at = 192
	bF = int32(uint32(f&at)>>6) | at
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bF)
q:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 13
	bN = Fn12198(m, l1, e+4)
	a = m.M
	i = bN
c:
	m.G0 = e + 16
	if i != 0 {
		aF = i
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	switch q {
	case 0:
		goto a
	case 1:
		goto r
	default:
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aH = b1
s:
	switch aH&255 + -43 {
	case 0:
		goto t
	default:
		u = q
		Y = p
	case 2:
		goto u
	}
v:
	if uint32(u) < 16 {
		goto w
	}
	aQ = u
	Z = Y
	x = 0
x:
	aR = b + 16
	ak = 10
	al = 0
	y = 32
	bf = int64(uint64(x) >> (uint(y) % 64))
	am = 4294967295
	bg = x & am
	bh = ak * bg
	bi = int64(uint64(bh)>>(uint(y)%64)) + ak*bf
	bj = bi&am + al*bg
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = al*x + x>>63*ak + al*bf + int64(uint64(bi)>>(uint(y)%64)) + int64(uint64(bj)>>(uint(y)%64))
	*(*int64)(unsafe.Add(a, uint32(aR))) = bj<<(uint(y)%64) | bh&am
	cd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	an = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if cd != an>>63 {
		goto a
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aS = b4 + -48
	if 9 < uint32(aS) {
		goto a
	}
	bk = base.I64_extend_i32_u(aS)
	ao = an + bk
	if base.B2i32(bk < 0)^base.B2i32(ao < an) != 0 {
		goto a
	}
	aT = aQ + -1
	if aT != 0 {
		aQ = aT
		Z = Z + 1
		x = ao
		goto x
	}
	k = ao
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
i:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ca != 0 {
		cb = *(*int32)(unsafe.Add(a, uint32(b)+56))
		Fn12726(m, cb)
		a = m.M
	}
y:
	m.G0 = b + 64
	return
a:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b9
	cf = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto y
j:
	Fn8571(m, 1, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	switch aX {
	case 0:
		goto a
	case 1:
		goto A
	default:
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aZ = b6
B:
	a0 = base.B2i32(aZ&255 == 43)
	a1 = ab + a0
	D = aX - a0
	if uint32(D) < 17 {
		goto C
	}
	ac = D
	ad = a1
	z = 0
D:
	if ac == 0 {
		aq = z
		goto e
	}
	E = 0
	bo = 10
	A = 32
	bp = int64(uint64(z) >> (uint(A) % 64))
	ap = 4294967295
	bq = z & ap
	br = bo * bq
	bs = int64(uint64(br)>>(uint(A)%64)) + bo*bp
	bt = bs&ap + E*bq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E*z + E + E*bp + int64(uint64(bs)>>(uint(A)%64)) + int64(uint64(bt)>>(uint(A)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt<<(uint(A)%64) | br&ap
	ce = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if ce != 0 {
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	a2 = b7 + -48
	if 9 < uint32(a2) {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)))
	bv = bu + base.I64_extend_i32_u(a2)
	if uint64(bu) <= uint64(bv) {
		ac = ac + -1
		ad = ad + 1
		z = bv
		goto D
	}
	goto a
r:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch aG + -43 {
	case 0, 2:
		goto a
	default:
		aH = aG
		goto s
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aF
	goto i
k:
	d = b + 52
	bO = m.G0
	g = bO - 16
	m.G0 = g
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(C) <= uint32(O) {
		goto E
	}
	ay = 1
	r = O + ay
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = r
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = int32(*(*int8)(unsafe.Add(a, uint32(P+O))))
	bP = base.B2i32(-1 < h)
	if -1 < h {
		goto F
	}
	Q = 2
G:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(Q) <= uint32(bQ-s) {
		goto H
	}
	Fn12192(m, d, s, Q)
	a = m.M
H:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = az + s
	if -1 < h {
		goto I
	}
	bR = h & 191
	*(*uint8)(unsafe.Add(a, uint32(R)+1)) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s + 2
	aA = 192
	bS = int32(uint32(h&aA)>>6) | aA
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(bS)
J:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 13
	b0 = Fn12198(m, l1, g+4)
	a = m.M
	j = b0
d:
	m.G0 = g + 16
	if j == 0 {
		goto z
	}
	aF = j
	goto h
p:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(f)
	au = n + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au
	if f != 48 {
		goto K
	}
	if uint32(B) <= uint32(l) {
		goto L
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(H+l))))
	if uint32((bH+-48)&255) < 10 {
		goto M
	}
L:
	bI = Fn12201(m, l1, c)
	a = m.M
	i = bI
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	bG = Fn12198(m, l1, e+4)
	a = m.M
	i = bG
	goto c
m:
	I = ar
	goto n
f:
	bM = Fn12201(m, l1, c)
	a = m.M
	i = bM
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 13
	bL = Fn12195(m, l1, e+4)
	a = m.M
	i = bL
	goto c
K:
	if 8 < uint32((f+-49)&255) {
		goto q
	}
	if uint32(B) <= uint32(l) {
		goto f
	}
	o = au
	K = l
	av = as
N:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(H+K))))
	if 10 <= uint32((aw+-48)&255) {
		goto f
	}
	L = K + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = L
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != bJ {
		N = av
		goto O
	}
	Fn12192(m, c, o, 1)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = bK
O:
	ax = o + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ax
	*(*uint8)(unsafe.Add(a, uint32(N+o))) = uint8(aw)
	if B != L {
		o = ax
		K = L
		av = N
		goto N
	}
	goto f
I:
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(h)
	aB = s + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aB
	if h != 48 {
		goto P
	}
	if uint32(C) <= uint32(r) {
		goto Q
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(P+r))))
	if uint32((bU+-48)&255) < 10 {
		goto R
	}
Q:
	bV = Fn12201(m, l1, d)
	a = m.M
	j = bV
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 5
	bT = Fn12198(m, l1, g+4)
	a = m.M
	j = bT
	goto d
F:
	Q = ay
	goto G
g:
	bZ = Fn12201(m, l1, d)
	a = m.M
	j = bZ
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 13
	bY = Fn12195(m, l1, g+4)
	a = m.M
	j = bY
	goto d
P:
	if 8 < uint32((h+-49)&255) {
		goto J
	}
	if uint32(C) <= uint32(r) {
		goto g
	}
	t = aB
	S = r
	aC = az
S:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(P+S))))
	if 10 <= uint32((aD+-48)&255) {
		goto g
	}
	T = S + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = T
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if t != bW {
		U = aC
		goto T
	}
	Fn12192(m, d, t, 1)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = bX
T:
	aE = t + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aE
	*(*uint8)(unsafe.Add(a, uint32(U+t))) = uint8(aD)
	if C != T {
		t = aE
		S = T
		aC = U
		goto S
	}
	goto g
t:
	u = q + -1
	Y = p + 1
	goto v
u:
	V = q + -1
	aI = p + 1
	if uint32(q) < 17 {
		goto U
	}
	aJ = V
	W = aI
	v = 0
V:
	aK = b + 32
	af = 10
	ag = 0
	w = 32
	a6 = int64(uint64(v) >> (uint(w) % 64))
	ah = 4294967295
	a7 = v & ah
	a8 = af * a7
	a9 = int64(uint64(a8)>>(uint(w)%64)) + af*a6
	ba = a9&ah + ag*a7
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = ag*v + v>>63*af + ag*a6 + int64(uint64(a9)>>(uint(w)%64)) + int64(uint64(ba)>>(uint(w)%64))
	*(*int64)(unsafe.Add(a, uint32(aK))) = ba<<(uint(w)%64) | a8&ah
	cc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if cc != ai>>63 {
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aL = b2 + -48
	if 9 < uint32(aL) {
		goto a
	}
	bb = base.I64_extend_i32_u(aL)
	aj = ai - bb
	if base.B2i32(ai < bb)^base.B2i32(aj < 0) != 0 {
		goto a
	}
	aM = aJ + -1
	if aM != 0 {
		aJ = aM
		W = W + 1
		v = aj
		goto V
	}
	k = aj
	goto b
U:
	bc = 0
	if V == 0 {
		k = bc
		goto b
	}
	aN = V
	X = aI
	bd = bc
W:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aO = b3 + -48
	if 9 < uint32(aO) {
		goto a
	}
	be = bd*10 - base.I64_extend_i32_u(aO)
	aP = aN + -1
	if aP != 0 {
		aN = aP
		X = X + 1
		bd = be
		goto W
	}
	k = be
	goto b
w:
	bl = 0
	if u == 0 {
		k = bl
		goto b
	}
	aU = u
	aa = Y
	bm = bl
X:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aV = b5 + -48
	if 9 < uint32(aV) {
		goto a
	}
	bn = bm*10 + base.I64_extend_i32_u(aV)
	aW = aU + -1
	if aW != 0 {
		aU = aW
		aa = aa + 1
		bm = bn
		goto X
	}
	k = bn
	goto b
A:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	switch aY + -43 {
	case 0, 2:
		goto a
	default:
		aZ = aY
		goto B
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto i
C:
	bw = 0
	if D == 0 {
		aq = bw
		goto e
	}
	a3 = D
	ae = a1
	bx = bw
Y:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	a4 = b8 + -48
	if 9 < uint32(a4) {
		goto a
	}
	by = bx*10 + base.I64_extend_i32_u(a4)
	a5 = a3 + -1
	if a5 != 0 {
		a3 = a5
		ae = ae + 1
		bx = by
		goto Y
	}
	aq = by
	goto e
}
func Fn12307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, w, x, y, k, z, f, l, n, o, d, A, B int32
	var p, q, r, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, s, ab, ac, ad, i int32
	var j, c, ae, g, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, h, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, e int32
	var aH, aI int64
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 20110381, 5)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	k = Fn8678(m, b+8, 20110386, 4, l0, 4868)
	a = m.M
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if z != 0 {
		goto a
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	l = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[167])))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[168]))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if A&128 != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	p = o & 1
	if p != 0 {
		goto f
	}
	q = 19630303
g:
	if p != 0 {
		goto h
	}
	r = 3
i:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, q, r)
	a = m.M
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 20110390, 4)
	a = m.M
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 19776222, 2)
	a = m.M
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[169])))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[170]))))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = Fn9162(m, l, n, Q, R)
	a = m.M
	if S == 0 {
		i = O
		j = P
		goto c
	}
a:
	e = 1
b:
	m.G0 = b + 32
	return e
c:
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if ae&128 != 0 {
		goto j
	}
	g = 1
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, af, 19774836, 2)
	a = m.M
	if ai != 0 {
		e = g
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, aj, 20110394, 7)
	a = m.M
	if am != 0 {
		e = g
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, an, 19776222, 2)
	a = m.M
	if aq != 0 {
		e = g
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = Fn9162(m, i, j, ar, as)
	a = m.M
	if at == 0 {
		goto d
	}
	e = g
	goto b
e:
	if o&1 != 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 19630306, 3)
	a = m.M
	if W != 0 {
		goto a
	}
k:
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(X)
	aH = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	Y = Fn9216(m, b+16, 20110390, 4)
	a = m.M
	if Y != 0 {
		goto a
	}
	Z = Fn9216(m, b+16, 19776222, 2)
	a = m.M
	if Z != 0 {
		goto a
	}
	aa = Fn9162(m, l, n, b+16, 19630584)
	a = m.M
	if aa != 0 {
		goto a
	}
	s = 2
	ab = *(*int32)(unsafe.Add(a, uint32(f<<(uint(s)%32))+uint32(_consts[169])))
	ac = Fn9216(m, b+16, 19630309, s)
	a = m.M
	if ac != 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[170]))))
	i = ab
	j = ad
	goto c
f:
	q = 19774836
	goto g
h:
	r = 2
	goto i
d:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if ay&128 != 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, az, 19630533, 2)
	a = m.M
	e = aC
	goto b
j:
	aI = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	au = Fn9216(m, b+16, 20110394, 7)
	a = m.M
	if au != 0 {
		e = h
		goto b
	}
	av = Fn9216(m, b+16, 19776222, 2)
	a = m.M
	if av != 0 {
		e = h
		goto b
	}
	aw = Fn9162(m, i, j, b+16, 19630584)
	a = m.M
	if aw != 0 {
		e = h
		goto b
	}
	ax = Fn9216(m, b+16, 19630309, 2)
	a = m.M
	if ax != 0 {
		goto a
	}
	goto d
l:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, aD, 19774971, 1)
	a = m.M
	e = aG
	goto b
}
func Fn12549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, p, ao, q, K, bv, bw, L, ap, N, O, bx, aq, by, ar, g int32
	var r, as, h, at, s, P, bz, bA, Q, au, R, S, bB, av, bC, aw int32
	var i, t, ax, ay, az, u, aA, v, T, bD, bE, U, aB, V, W, bF int32
	var aC, bG, aD, j, w, aE, k, f, X, c, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, b, x, Y, l, bn, bH, n, bI, d, Z int32
	var y, aa, ab, ac, z, bo, A, B, ad, C, ae, af, ag, D, bp, E int32
	var F, ah, bJ, bK, bq, o, ai, G, aj, ak, al, H, br, I, J, bs int32
	var e, bL, bt, bM, bN, bu, am int32
	var bO int64
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if an != 0 {
		k = l1
		f = an
		goto e
	}
	p = 16986634
	Fn12408(m)
	a = m.M
	ao = Fn12678(m, p, 61)
	a = m.M
	if ao != p {
		goto m
	}
	r = 0
n:
	if r == 0 {
		goto o
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if as != 0 {
		k = r
		f = as
		goto e
	}
o:
	h = l0*12 + 20133104
	Fn12408(m)
	a = m.M
	at = Fn12678(m, h, 61)
	a = m.M
	if at != h {
		goto p
	}
	t = 0
q:
	if t == 0 {
		goto r
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ax != 0 {
		k = t
		f = ax
		goto e
	}
r:
	ay = 67
	az = 16999572
	u = 16988757
	Fn12408(m)
	a = m.M
	aA = Fn12678(m, u, 61)
	a = m.M
	if aA != u {
		goto s
	}
	w = 0
t:
	if w == 0 {
		X = ay
		c = az
		goto j
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aE == 0 {
		X = ay
		c = az
		goto j
	}
	k = w
	f = aE
e:
	if f == 47 {
		x = k
		Y = f
		l = 0
		goto u
	}
	X = f
	c = k
j:
	aF = 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aG == 0 {
		b = aF
		goto a
	}
	if aG == 47 {
		b = aF
		goto a
	}
	aH = 2
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if aI == 0 {
		b = aH
		goto a
	}
	if aI == 47 {
		b = aH
		goto a
	}
	aJ = 3
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if aK == 0 {
		b = aJ
		goto a
	}
	if aK == 47 {
		b = aJ
		goto a
	}
	aL = 4
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aM == 0 {
		b = aL
		goto a
	}
	if aM == 47 {
		b = aL
		goto a
	}
	aN = 5
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if aO == 0 {
		b = aN
		goto a
	}
	if aO == 47 {
		b = aN
		goto a
	}
	aP = 6
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if aQ == 0 {
		b = aP
		goto a
	}
	if aQ == 47 {
		b = aP
		goto a
	}
	aR = 7
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if aS == 0 {
		b = aR
		goto a
	}
	if aS == 47 {
		b = aR
		goto a
	}
	aT = 8
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aU == 0 {
		b = aT
		goto a
	}
	if aU == 47 {
		b = aT
		goto a
	}
	aV = 9
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aW == 0 {
		b = aV
		goto a
	}
	if aW == 47 {
		b = aV
		goto a
	}
	aX = 10
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if aY == 0 {
		b = aX
		goto a
	}
	if aY == 47 {
		b = aX
		goto a
	}
	aZ = 11
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if a0 == 0 {
		b = aZ
		goto a
	}
	if a0 == 47 {
		b = aZ
		goto a
	}
	a1 = 12
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if a2 == 0 {
		b = a1
		goto a
	}
	if a2 == 47 {
		b = a1
		goto a
	}
	a3 = 13
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if a4 == 0 {
		b = a3
		goto a
	}
	if a4 == 47 {
		b = a3
		goto a
	}
	a5 = 14
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if a6 == 0 {
		b = a5
		goto a
	}
	if a6 == 47 {
		b = a5
		goto a
	}
	a7 = 15
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if a8 == 0 {
		b = a7
		goto a
	}
	if a8 == 47 {
		b = a7
		goto a
	}
	a9 = 16
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ba == 0 {
		b = a9
		goto a
	}
	if ba == 47 {
		b = a9
		goto a
	}
	bb = 17
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if bc == 0 {
		b = bb
		goto a
	}
	if bc == 47 {
		b = bb
		goto a
	}
	bd = 18
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if be == 0 {
		b = bd
		goto a
	}
	if be == 47 {
		b = bd
		goto a
	}
	bf = 19
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if bg == 0 {
		b = bf
		goto a
	}
	if bg == 47 {
		b = bf
		goto a
	}
	bh = 20
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if bi == 0 {
		b = bh
		goto a
	}
	if bi == 47 {
		b = bh
		goto a
	}
	bj = 21
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if bk == 0 {
		b = bj
		goto a
	}
	if bk == 47 {
		b = bj
		goto a
	}
	bl = 22
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if bm == 0 {
		b = bl
		goto a
	}
	if bm == 47 {
		b = bl
		goto a
	}
	b = 23
a:
	x = c
	Y = X
	l = b
u:
	bn = 16999572
	if Y == 46 {
		n = bn
		goto k
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(x+l))))
	if bH != 0 {
		n = bn
		goto k
	}
	if Y != 67 {
		d = x
		goto v
	}
	n = x
k:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if bI == 0 {
		ah = n
		goto l
	}
	d = n
v:
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if y == 0 {
		A = Z
		B = y
		goto f
	}
	if y != Z&255 {
		A = Z
		B = y
		goto f
	}
	aa = d + 1
	ab = 16999573
w:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if z == 0 {
		A = ac
		B = z
		goto f
	}
	bo = 1
	if z == ac&255 {
		aa = aa + bo
		ab = ab + bo
		goto w
	}
	A = ac
	B = z
f:
	if B-A&255 == 0 {
		ah = d
		goto l
	}
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[172])))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if C == 0 {
		E = ad
		F = C
		goto g
	}
	if C != ad&255 {
		E = ad
		F = C
		goto g
	}
	ae = d + 1
	af = 16968949
x:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if D == 0 {
		E = ag
		F = D
		goto g
	}
	bp = 1
	if D == ag&255 {
		ae = ae + bp
		af = af + bp
		goto x
	}
	E = ag
	F = D
g:
	if F-E&255 != 0 {
		goto y
	}
	ah = d
l:
	if l0 != 0 {
		goto z
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	if bJ == 46 {
		am = 20133060
		goto h
	}
z:
	return 0
m:
	q = 0
	K = ao - p
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[173]))))
	if bv != 0 {
		g = q
		goto b
	}
	bw = 0
	L = *(*int32)(unsafe.Add(a, _consts[174]))
	if L == bw {
		g = q
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if ap == 0 {
		g = q
		goto b
	}
	N = ap
	O = L + 4
A:
	bx = Fn12687(m, p, N, K)
	a = m.M
	if bx != 0 {
		goto B
	}
	aq = N + K
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if by == 61 {
		goto C
	}
B:
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if ar != 0 {
		N = ar
		O = O + 4
		goto A
	}
	g = q
b:
	r = g
	goto n
C:
	g = aq + 1
	goto b
p:
	s = 0
	P = at - h
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(h+P))))
	if bz != 0 {
		i = s
		goto c
	}
	bA = 0
	Q = *(*int32)(unsafe.Add(a, _consts[174]))
	if Q == bA {
		i = s
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if au == 0 {
		i = s
		goto c
	}
	R = au
	S = Q + 4
D:
	bB = Fn12687(m, h, R, P)
	a = m.M
	if bB != 0 {
		goto E
	}
	av = R + P
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bC == 61 {
		goto F
	}
E:
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	if aw != 0 {
		R = aw
		S = S + 4
		goto D
	}
	i = s
c:
	t = i
	goto q
F:
	i = av + 1
	goto c
s:
	v = 0
	T = aA - u
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[175]))))
	if bD != 0 {
		j = v
		goto d
	}
	bE = 0
	U = *(*int32)(unsafe.Add(a, _consts[174]))
	if U == bE {
		j = v
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if aB == 0 {
		j = v
		goto d
	}
	V = aB
	W = U + 4
G:
	bF = Fn12687(m, u, V, T)
	a = m.M
	if bF != 0 {
		goto H
	}
	aC = V + T
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bG == 61 {
		goto I
	}
H:
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if aD != 0 {
		V = aD
		W = W + 4
		goto G
	}
	j = v
d:
	w = j
	goto t
I:
	j = aC + 1
	goto d
h:
	return am
y:
	bK = 0
	bq = *(*int32)(unsafe.Add(a, _consts[176]))
	if bq == bK {
		goto J
	}
	o = bq
K:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if G == 0 {
		I = ai
		J = G
		goto i
	}
	if G != ai&255 {
		I = ai
		J = G
		goto i
	}
	aj = d + 1
	ak = o + 9
L:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if H == 0 {
		I = al
		J = H
		goto i
	}
	br = 1
	if H == al&255 {
		aj = aj + br
		ak = ak + br
		goto L
	}
	I = al
	J = H
i:
	if J-I&255 == 0 {
		am = o
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if bs != 0 {
		o = bs
		goto K
	}
J:
	e = Fn12723(m, 36)
	a = m.M
	if e == 0 {
		goto M
	}
	bL = 0
	bO = *(*int64)(unsafe.Add(a, _consts[177]))
	*(*int64)(unsafe.Add(a, uint32(e))) = bO
	bt = e + 8
	if l == bL {
		goto N
	}
	base.MemoryCopy(m, bt, d, l)
N:
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(bt+l))) = uint8(bM)
	bN = *(*int32)(unsafe.Add(a, _consts[176]))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bN
	*(*int32)(unsafe.Add(a, _consts[176])) = e
M:
	if l0|e != 0 {
		goto O
	}
	bu = 20133060
P:
	am = bu
	goto h
O:
	bu = e
	goto P
}
