//go:build !arm64 && !amd64

package p71

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70"
	"math"
	"unsafe"
)

func Fn140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var j, n, z, A, as, B, C, X, D, at, bq, au, br, Y, bs, av int32
	var aw, o, p, E, ax, bt, ay, bu, Z, bv, az, aA, q, r, s, aa int32
	var aB, F, G, ab, aC, bw, aD, bx, ac, by, aE, aF, t, H, u, v int32
	var aG, aH, bz, I, bA, bB, aI, ad, bC, aJ, bD, bE, w, aK, ae, af int32
	var aL, bF, J, bG, bH, bI, aM, aN, bJ, bK, aO, aP, bL, bM, x, k int32
	var ag, aQ, ah, bN, bO, aR, bP, bQ, aS, aT, aU, l, ai, bR, bS, aV int32
	var aj, K, aW, L, bT, aX, N, O, bU, aY, P, ak, al, aZ, a0, a1 int32
	var bV, a2, am, bW, c, bX, a3, a4, a5, a6, a7, bY, bZ, b0, e, an int32
	var b1, ao, a8, a9, b2, b3, b4, Q, ap, b5, b6, ba, b7, f, b8, b int32
	var bb, aq, b9, bc, R, bd, ca, cb, y, cc, be, bf, S, bg, T, bh int32
	var bi, U, cd, ce, d, V, cf, cg, ch, ci, bj, bk, bl, bm, bn, cj int32
	var ck, g, ar, bo, cl, i, bp, h int32
	var W int64
	_, _, _, _, _, _ = bs, bv, by, bC, bJ, bQ
	j = 0
	if l1 == j {
		ao = j
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n < 1 {
		goto j
	}
	z = 0
	if n == 1 {
		aB = z
		F = z
		G = z
		ab = z
		goto v
	}
	A = 0
	as = A
	B = A
	C = A
	X = A
	D = l1 + 12
w:
	at = *(*int32)(unsafe.Add(a, uint32(D+-4)))
	bq = *(*int32)(unsafe.Add(a, uint32(at)))
	switch bq + -21 {
	case 0:
		o = B
		p = C
		E = X
		goto k
	case 1:
		goto x
	default:
	}
	o = B
	p = C
	E = 1
k:
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	bt = *(*int32)(unsafe.Add(a, uint32(ax)))
	switch bt + -21 {
	case 0:
		q = o
		r = p
		s = E
		goto l
	case 1:
		goto y
	default:
	}
	q = o
	r = p
	s = 1
l:
	aa = as + 2
	if n&2147483646 != aa {
		as = aa
		B = q
		C = r
		X = s
		D = D + 8
		goto w
	}
	if n&1 == 0 {
		t = q
		H = r
		u = s
		goto c
	}
	aB = aa
	F = q
	G = r
	ab = s
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1+8+aB<<2)))
	bw = *(*int32)(unsafe.Add(a, uint32(aC)))
	switch bw + -21 {
	case 0:
		t = F
		H = G
		u = ab
		goto c
	case 1:
		goto z
	default:
	}
	t = F
	H = G
	u = 1
c:
	if H|u == 0 {
		goto m
	}
	if t == 0 {
		goto m
	}
	v = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = 16837214
	bz = m.G0
	I = bz - 16
	m.G0 = I
	bA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bA == v {
		goto A
	}
	bB = Fn4117(m)
	a = m.M
	if bB != 0 {
		goto n
	}
A:
	aI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aI != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = v
	ad = 0
	bC = Fn89(m, l0, aG, ad, ad, ad, -1, aH, v)
	a = m.M
n:
	m.G0 = I + 16
	return 0
a:
	return h
C:
	bo = Fn141(m, l0, l1)
	a = m.M
	if bo != 0 {
		goto D
	}
	return 0
i:
	a8 = 8
	a9 = l1 + a8
	b2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+a8)))
	b4 = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	if ap == b4 {
		goto E
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2]))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3]))) = b6 + -1
	f = ap
F:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(f))) = W
	*(*int32)(unsafe.Add(a, uint32(f+28))) = 127
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(f+32))) = uint8(b8)
	b = f
G:
	if b == 0 {
		h = j
		goto a
	}
	if ao < 1 {
		goto o
	}
	bb = ao
	aq = a9
H:
	b9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	bc = 4
	R = *(*int32)(unsafe.Add(a, uint32(b9+bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(R+bc)))
	if bd != 20225472 {
		goto I
	}
	ca = Fn3003(m, b, R)
	a = m.M
	S = ca
d:
	if S != 0 {
		goto J
	}
	bg = bb + -1
	if bg == 0 {
		goto o
	}
	bb = bg
	aq = aq + 4
	goto H
j:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = b1
	goto i
x:
	au = 4
	br = *(*int32)(unsafe.Add(a, uint32(at+au)))
	Y = *(*int32)(unsafe.Add(a, uint32(br+au)))
	bs = base.B2i32(Y == 20154224)
	if Y == 20154224 {
		goto K
	}
	av = B
L:
	if Y == 20154224 {
		goto M
	}
	aw = 1
N:
	o = av
	p = aw
	E = X
	goto k
K:
	av = 1
	goto L
M:
	aw = C
	goto N
y:
	ay = 4
	bu = *(*int32)(unsafe.Add(a, uint32(ax+ay)))
	Z = *(*int32)(unsafe.Add(a, uint32(bu+ay)))
	bv = base.B2i32(Z == 20154224)
	if Z == 20154224 {
		goto O
	}
	az = o
P:
	if Z == 20154224 {
		goto Q
	}
	aA = 1
R:
	q = az
	r = aA
	s = E
	goto l
O:
	az = 1
	goto P
Q:
	aA = p
	goto R
z:
	aD = 4
	bx = *(*int32)(unsafe.Add(a, uint32(aC+aD)))
	ac = *(*int32)(unsafe.Add(a, uint32(bx+aD)))
	by = base.B2i32(ac == 20154224)
	if ac == 20154224 {
		goto S
	}
	aE = F
T:
	if ac == 20154224 {
		goto U
	}
	aF = 1
V:
	t = aE
	H = aF
	u = ab
	goto c
S:
	aE = 1
	goto T
U:
	aF = G
	goto V
m:
	if u != 0 {
		goto C
	}
	if n != 1 {
		goto W
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	return bK
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if aJ != 0 {
		w = aJ
		goto X
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+(aI+-1)<<2)))
	w = bE
X:
	aK = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if aK != -1 {
		goto Y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af != aL {
		goto Z
	}
	J = 0
e:
	bG = *(*int32)(unsafe.Add(a, uint32(w+24)))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = v
	bH = *(*int32)(unsafe.Add(a, uint32(w+12)))
	bI = *(*int32)(unsafe.Add(a, uint32(w+20)))
	aM = bG + 1
	if aM != 0 {
		goto aa
	}
	aN = -1
ab:
	bJ = Fn89(m, l0, aG, bH, J, bI, aN, aH, v)
	a = m.M
	goto n
Y:
	J = aK + 1
	goto e
Z:
	if aL == 0 {
		J = af - 0
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ae+2708)))
	J = af - bF
	goto e
aa:
	aN = aM
	goto ab
W:
	if t == 0 {
		goto j
	}
	aO = 8
	aP = l1 + aO
	bL = *(*int32)(unsafe.Add(a, uint32(aP)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+aO)))
	x = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k < 1 {
		aU = x
		goto p
	}
	ag = aP
	aQ = k
	ah = 0
ac:
	bN = *(*int32)(unsafe.Add(a, uint32(ag)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	if aR <= ah^2147483647 {
		goto ad
	}
	bP = *(*int32)(unsafe.Add(a, _consts[4]))
	bQ = Fn1132(m, bP)
	a = m.M
	return 0
p:
	l = Fn743(m, aU, 0)
	a = m.M
	if l == 0 {
		h = x
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l+256)))
	if ai == 0 {
		aV = l
		goto q
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l+264)))
	if bR == 0 {
		goto ae
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ai+20)))
	aj = bS
af:
	if k < 1 {
		goto b
	}
	if k == 1 {
		aZ = aj
		a0 = 0
		goto ag
	}
	K = aj
	aW = 0
	L = l1 + 12
ah:
	bT = *(*int32)(unsafe.Add(a, uint32(L+-4)))
	aX = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	N = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	if N < 1 {
		O = K
		goto ai
	}
	if N == 0 {
		goto aj
	}
	base.MemoryCopy(m, K, aX+16, N)
aj:
	O = K + N
ai:
	bU = *(*int32)(unsafe.Add(a, uint32(L)))
	aY = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	P = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	if P < 1 {
		ak = O
		goto ak
	}
	if P == 0 {
		goto al
	}
	base.MemoryCopy(m, O, aY+16, P)
al:
	ak = O + P
ak:
	al = aW + 2
	if k&2147483646 != al {
		K = ak
		aW = al
		L = L + 8
		goto ah
	}
	if k&1 == 0 {
		goto b
	}
	aZ = ak
	a0 = al
ag:
	a1 = 8
	bV = *(*int32)(unsafe.Add(a, uint32(l1+a1+a0<<2)))
	a2 = *(*int32)(unsafe.Add(a, uint32(bV+4)))
	am = *(*int32)(unsafe.Add(a, uint32(a2+a1)))
	if am < 1 {
		goto b
	}
	if am == 0 {
		goto b
	}
	base.MemoryCopy(m, aZ, a2+16, am)
b:
	bW = *(*int32)(unsafe.Add(a, uint32(l+260)))
	c = Fn744(m, l, bW)
	a = m.M
	if c == 0 {
		h = x
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l6+8)))
	a3 = Fn1567(m, bX, c)
	a = m.M
	if a3 < 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto f
	}
	Fn2144(m, c)
	a = m.M
f:
	if -1 < a3 {
		goto am
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		h = x
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		h = x
		goto a
	}
	Fn2144(m, c)
	a = m.M
	return 0
an:
	aU = aS
	goto p
ad:
	aS = aR + ah
	aT = aQ + -1
	if aT != 0 {
		ag = ag + 4
		aQ = aT
		ah = aS
		goto ac
	}
	goto an
q:
	aj = aV
	goto af
ae:
	aV = ai + 16
	goto q
am:
	bY = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c != 0 {
		goto ao
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, b0, 16794695)
	a = m.M
	an = bZ
r:
	return an
ao:
	e = Fn4698(m, bY, 36)
	a = m.M
	if e == 0 {
		an = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 22
	*(*int32)(unsafe.Add(a, uint32(e+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(e+28))) = l4
	*(*int32)(unsafe.Add(a, uint32(e+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(e+20))) = l2
	*(*int32)(unsafe.Add(a, uint32(e+8))) = bM
	*(*int32)(unsafe.Add(a, uint32(e+4))) = c
	an = e
	goto r
E:
	ba = Fn2362(m, 36)
	a = m.M
	if ba != 0 {
		f = ba
		goto F
	}
	b7 = Fn4137(m)
	a = m.M
	b = b7
	goto G
o:
	d = Fn3011(m, b)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	cf = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	if cf != 0 {
		goto ap
	}
	cg = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cg
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3]))) = 1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2]))) = b
aq:
	if d == 0 {
		h = j
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+8)))
	bj = Fn1567(m, ci, d)
	a = m.M
	if bj < 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto g
	}
	Fn2144(m, d)
	a = m.M
g:
	if -1 < bj {
		goto ar
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		h = j
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		h = j
		goto a
	}
	Fn2144(m, d)
	a = m.M
	return 0
J:
	if b == 0 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bi
	if bi != 0 {
		goto h
	}
	Fn2144(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	cd = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[3])))
	if cd != 0 {
		goto as
	}
	ce = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ce
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[3]))) = 1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2]))) = b
at:
	return 0
I:
	if bd == 20189268 {
		cb = Fn1684(m, b, R, 10, 0)
		a = m.M
		S = cb
		goto d
	}
	y = Fn2152(m, R)
	a = m.M
	if y == 0 {
		S = -1
		goto d
	}
	cc = Fn3003(m, b, y)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bf
	if bf != 0 {
		goto t
	}
	Fn2144(m, y)
	a = m.M
t:
	S = cc
	goto d
s:
	goto at
as:
	Fn2365(m, b)
	a = m.M
	goto s
ap:
	Fn2365(m, b)
	a = m.M
	goto aq
ar:
	if d != 0 {
		goto au
	}
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ck, 16794695)
	a = m.M
	ar = cj
u:
	return ar
au:
	g = Fn4698(m, l6, 36)
	a = m.M
	if g == 0 {
		ar = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 22
	*(*int32)(unsafe.Add(a, uint32(g+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(g+28))) = l4
	*(*int32)(unsafe.Add(a, uint32(g+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(g+20))) = l2
	*(*int32)(unsafe.Add(a, uint32(g+8))) = b3
	*(*int32)(unsafe.Add(a, uint32(g+4))) = d
	ar = g
	goto u
D:
	cl = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn4698(m, cl, 36)
	a = m.M
	if i == 0 {
		goto av
	}
	bp = 20
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	*(*int32)(unsafe.Add(a, uint32(i+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(i+28))) = l4
	*(*int32)(unsafe.Add(a, uint32(i+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(i+bp))) = l2
	*(*int32)(unsafe.Add(a, uint32(i+4))) = bo
av:
	h = i
	goto a
}
func Fn149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ab, a8, v, J, d, K, ac, w, ad, a9, ae, ba, af, L, ag, bb int32
	var ah, bc, ai, x, N, O, aj, ak, al, bd, am, be, an, s, t, h int32
	var ao, ap, bf, y, aq, bg, bh, bi, bj, bk, z, bl, ar, bm, as, bn int32
	var bo, P, bp, Q, l, bq, k, at, au, av, aw, R, ax, n, e, br int32
	var A, bs, bt, bu, bv, ay, bw, az, aA, bx, by, o, bz, b, bA, bB int32
	var bC, bD, bE, bF, B, bG, C, bH, aB, D, bI, S, p, aC, aD, aE int32
	var aF, T, aG, aH, aI, U, aJ, aK, bJ, u, aL, V, aM, aN, bK, aO int32
	var aP, f, bL, bM, bN, aQ, aR, aS, aT, aU, aV, bO, bP, bQ, bR, bS int32
	var bT, bU, i, q, aW, aX, bV, bW, W, E, aY, g, bX, bY, X, bZ int32
	var Y, r, b0, j, aZ, a0, F, a1, G, a2, H, b1, a3, b2, Z, b3 int32
	var a4, b4, aa, a5, a6, I, b5, a7, c int32
	_, _, _, _, _, _, _, _, _ = bk, bo, bp, bq, bw, bL, bY, bZ, b0
	ab = 0
	a8 = m.G0
	v = a8 - 16
	m.G0 = v
	if l2 != 0 {
		goto n
	}
	J = 0
	s = J
	t = J
	h = J
d:
	ao = 4
	ap = *(*int32)(unsafe.Add(a, uint32(l1+ao)))
	bf = m.G0
	y = bf - 16
	m.G0 = y
	aq = *(*int32)(unsafe.Add(a, uint32(ap+ao)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aq+87))))
	if bg&8 != 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[6]))
	bk = Fn4103(m, bj, 16944285, y)
	a = m.M
	z = bi
p:
	m.G0 = y + 16
	if z == 0 {
		c = ab
		goto a
	}
	bl = Fn12682(m, z, 16978969)
	a = m.M
	ar = z + bl
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bm != 0 {
		goto q
	}
	as = 0
r:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(h) < 1073741825 {
		goto s
	}
	bo = Fn4137(m)
	a = m.M
	k = 0
f:
	if k == 0 {
		c = ab
		goto a
	}
	at = 0
	if s == at {
		g = at
		goto t
	}
	au = 8
	av = k + au
	aw = l0 + 20
	R = l2 + au
	ax = t
	n = 0
u:
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	switch br + -20 {
	case 0:
		goto v
	default:
		W = e
	case 2:
		goto w
	}
i:
	*(*int32)(unsafe.Add(a, uint32(av+n<<2))) = W
	E = n + 1
j:
	aY = ax + -1
	if aY != 0 {
		R = R + 4
		ax = aY
		n = E
		goto u
	}
	g = E
t:
	if g != h {
		goto x
	}
	c = k
a:
	m.G0 = v + 16
	return c
n:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(1 <= d) {
		s = 0
		t = d
		h = d
		goto d
	}
	if d == 1 {
		O = d
		aj = 0
		goto k
	}
	K = d
	ac = 0
	w = l2 + 12
y:
	ad = *(*int32)(unsafe.Add(a, uint32(w+-4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a9 != 20 {
		L = K
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	if ae != 0 {
		goto A
	}
	af = -1
B:
	L = af + K
z:
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	bb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bb != 20 {
		x = L
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if ah != 0 {
		goto D
	}
	ai = -1
E:
	x = ai + L
C:
	N = ac + 2
	if d&2147483646 != N {
		K = x
		ac = N
		w = w + 8
		goto y
	}
	if d&1 != 0 {
		O = x
		aj = N
		goto k
	}
	s = 1
	t = d
	h = x
	goto d
k:
	ak = 1
	al = *(*int32)(unsafe.Add(a, uint32(l2+8+aj<<2)))
	bd = *(*int32)(unsafe.Add(a, uint32(al)))
	if bd != 20 {
		s = ak
		t = d
		h = O
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if am != 0 {
		goto F
	}
	an = -1
G:
	s = ak
	t = d
	h = an + O
	goto d
A:
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = ba + -1
	goto B
D:
	bc = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bc + -1
	goto E
F:
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	an = be + -1
	goto G
o:
	z = ap + 16
	goto p
q:
	as = ar
	goto r
s:
	if h != 0 {
		goto H
	}
	P = 0
I:
	if !(uint32(P) < 4294967284) {
		bp = Fn4137(m)
		a = m.M
		k = 0
		goto f
	}
	Q = P + 12
	l = Fn4698(m, bn, Q)
	a = m.M
	if l != 0 {
		goto J
	}
	bq = Fn4137(m)
	a = m.M
	k = 0
	goto f
H:
	P = h<<2 + -4
	goto I
J:
	if Q == 0 {
		goto K
	}
	base.MemoryFill(m, l, int32(0), Q)
K:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = l + 8
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	k = l
	goto f
w:
	o = 0
	bz = *(*int32)(unsafe.Add(a, uint32(e+4)))
	b = Fn3114(m, bz, o)
	a = m.M
	if b == 0 {
		c = o
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch bA + -123 {
	case 0:
		goto L
	default:
	case 2:
		goto M
	}
e:
	if b&3 == 0 {
		p = b
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bF != 0 {
		goto N
	}
	aL = b - b
O:
	V = aL
l:
	if as != 0 {
		aP = 1
		goto P
	}
	aM = 92
	aN = Fn12678(m, b, aM)
	a = m.M
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if bK == aM {
		goto Q
	}
	aO = 0
R:
	aP = base.B2i32(aO == 0)
P:
	f = Fn440(m, l0, aP, b, V, l3)
	a = m.M
	if f != 0 {
		goto S
	}
	bL = Fn91(m, l0, e)
	a = m.M
	c = o
	goto a
v:
	A = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if A == 0 {
		goto T
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if bs == 2 {
		goto U
	}
T:
	bt = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bt
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[7]))
	if l4 != 0 {
		goto V
	}
	ay = 16957256
W:
	bw = Fn4103(m, bv, ay, v)
	a = m.M
	c = bu
	goto a
U:
	az = 2
	aA = av + n<<(uint(az)%32)
	bx = *(*int32)(unsafe.Add(a, uint32(A+8)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(A+12)))
	*(*int32)(unsafe.Add(a, uint32(aA+4))) = by
	E = n + az
	goto j
V:
	ay = 16957186
	goto W
M:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bD != 125 {
		goto e
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bE != 0 {
		goto e
	}
	V = 1
	goto l
L:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bB != 123 {
		goto e
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bC != 0 {
		goto e
	}
	V = 1
	goto l
c:
	aL = u - b
	goto O
b:
	aC = p + -5
	aD = p + -4
X:
	aE = 4
	aF = aC + aE
	T = aD + aE
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	aH = -2139062144
	if (16843008-aG|aG)&aH == aH {
		aC = aF
		aD = T
		goto X
	}
	aI = aF
	U = T
Y:
	aJ = 1
	aK = aI + aJ
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bJ != 0 {
		aI = aK
		U = U + aJ
		goto Y
	}
	u = aK
	goto c
N:
	B = b + 1
	if B&3 == 0 {
		p = B
		goto b
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bG == 0 {
		u = B
		goto c
	}
	C = b + 2
	if C&3 == 0 {
		p = C
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bH == 0 {
		u = C
		goto c
	}
	aB = 3
	D = b + aB
	if D&aB == 0 {
		p = D
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bI == 0 {
		u = D
		goto c
	}
	S = b + 4
	if S&3 != 0 {
		u = S
		goto c
	}
	p = S
	goto b
Q:
	aO = aN
	goto R
S:
	bM = *(*int32)(unsafe.Add(a, uint32(aw)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+8)))
	aQ = Fn1567(m, bN, f)
	a = m.M
	if aQ < 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto g
	}
	Fn2144(m, f)
	a = m.M
g:
	if -1 < aQ {
		goto Z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		c = o
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		c = o
		goto a
	}
	Fn2144(m, f)
	a = m.M
	c = o
	goto a
Z:
	aV = 0
	bO = *(*int32)(unsafe.Add(a, uint32(e+20)))
	bP = *(*int32)(unsafe.Add(a, uint32(e+24)))
	bQ = *(*int32)(unsafe.Add(a, uint32(e+28)))
	bR = *(*int32)(unsafe.Add(a, uint32(e+32)))
	bS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if f != 0 {
		goto aa
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bU, 16794695)
	a = m.M
	q = bT
m:
	if q == 0 {
		c = aV
		goto a
	}
	aW = 4
	aX = *(*int32)(unsafe.Add(a, uint32(q+aW)))
	bV = *(*int32)(unsafe.Add(a, uint32(aX+aW)))
	if bV != 20225472 {
		W = q
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	if bW == 0 {
		E = n
		goto j
	}
	W = q
	goto i
aa:
	i = Fn4698(m, bS, 36)
	a = m.M
	if i == 0 {
		q = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 22
	*(*int32)(unsafe.Add(a, uint32(i+32))) = bR
	*(*int32)(unsafe.Add(a, uint32(i+28))) = bQ
	*(*int32)(unsafe.Add(a, uint32(i+24))) = bP
	*(*int32)(unsafe.Add(a, uint32(i+20))) = bO
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aV
	*(*int32)(unsafe.Add(a, uint32(i+4))) = f
	q = i
	goto m
x:
	bX = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(g) < 1073741825 {
		goto ab
	}
	bY = Fn4137(m)
	a = m.M
	j = 0
h:
	if j == 0 {
		c = 0
		goto a
	}
	if g < 1 {
		c = j
		goto a
	}
	aZ = g & 3
	if uint32(g) < 4 {
		a5 = 0
		goto ac
	}
	a0 = 0
	F = a0
	a1 = a0
ad:
	G = j + F
	a2 = 8
	H = k + F
	b1 = *(*int32)(unsafe.Add(a, uint32(H+a2)))
	*(*int32)(unsafe.Add(a, uint32(G+a2))) = b1
	a3 = 12
	b2 = *(*int32)(unsafe.Add(a, uint32(H+a3)))
	*(*int32)(unsafe.Add(a, uint32(G+a3))) = b2
	Z = 16
	b3 = *(*int32)(unsafe.Add(a, uint32(H+Z)))
	*(*int32)(unsafe.Add(a, uint32(G+Z))) = b3
	a4 = 20
	b4 = *(*int32)(unsafe.Add(a, uint32(H+a4)))
	*(*int32)(unsafe.Add(a, uint32(G+a4))) = b4
	aa = a1 + 4
	if g&2147483644 != aa {
		F = F + Z
		a1 = aa
		goto ad
	}
	if aZ == 0 {
		c = j
		goto a
	}
	a5 = aa
ac:
	a6 = aZ
	I = a5<<2 + 8
ae:
	b5 = *(*int32)(unsafe.Add(a, uint32(k+I)))
	*(*int32)(unsafe.Add(a, uint32(j+I))) = b5
	a7 = a6 + -1
	if a7 != 0 {
		a6 = a7
		I = I + 4
		goto ae
	}
	c = j
	goto a
ab:
	if g != 0 {
		goto af
	}
	X = 0
ag:
	if !(uint32(X) < 4294967284) {
		bZ = Fn4137(m)
		a = m.M
		j = 0
		goto h
	}
	Y = X + 12
	r = Fn4698(m, bX, Y)
	a = m.M
	if r != 0 {
		goto ah
	}
	b0 = Fn4137(m)
	a = m.M
	j = 0
	goto h
af:
	X = g<<2 + -4
	goto ag
ah:
	if Y == 0 {
		goto ai
	}
	base.MemoryFill(m, r, int32(0), Y)
ai:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = r + 8
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	j = r
	goto h
}
func Fn993(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bR, bS, b, w, as, x, y, at, au, av, z, aw, bT, ax, A, B int32
	var C, ay, D, E, az, aA, aB, F, aC, bU, aD, G, H, aE, d, h int32
	var I, aF, J, K, aG, aH, aI, L, aJ, bV, aK, N, O, aL, aM, aN int32
	var bW, bX, P, bY, aO, aP, Q, R, aQ, aR, aS, bZ, S, aT, T, U int32
	var aU, aV, aW, V, aX, b0, aY, W, X, Y, aZ, Z, aa, a0, a1, a2 int32
	var ab, a3, b1, a4, ac, ad, a5, a6, a7, b2, b3, ae, b4, a8, a9, af int32
	var ag, ba, b5, b6, b7, b8, r, ah, b9, ca, s, cb, cc, bb, j, cd int32
	var k int32
	var ce, cf, cg, ch, ci, cj, bc, bd, ck, cl int64
	var c, ai, e, be, aj, bf, ak, bg, bh, bi, bj, al, bk, bl, bm, t float64
	var am, p, bn, bo, cm, u, bp, bq, an, br, bs, bt, bu, bv, bw, bx float64
	var by, bz, bA, bB, bC, i, f, ao, g, ap, bD, bE, bF, bG, bH, bI float64
	var q, aq, v, l, bJ, bK, bL, bM, n, o, bN, bO, ar, cn, co, bP float64
	var bQ, cp, cq float64
	bR = 0
	bS = m.G0
	b = bS - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	*(*int32)(unsafe.Add(a, _consts[8])) = bR
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if w == 20158236 {
		goto B
	}
	as = 20158236
	x = *(*int32)(unsafe.Add(a, uint32(w+172)))
	if x != 0 {
		goto C
	}
	y = w
D:
	if y != as {
		goto E
	}
	B = 1
l:
	if B == 0 {
		goto F
	}
B:
	ce = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cf
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if C == 20158236 {
		goto G
	}
	ay = 20158236
	D = *(*int32)(unsafe.Add(a, uint32(C+172)))
	if D != 0 {
		goto H
	}
	E = C
I:
	if E != ay {
		goto J
	}
	H = 1
m:
	if H == 0 {
		goto K
	}
G:
	aE = 16
	cg = *(*int64)(unsafe.Add(a, uint32(l0+aE)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cj
	d = b + 48
	h = b + aE
	c = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(c, float64(0)) != 0 {
		goto L
	}
	ai = c
M:
	e = *(*float64)(unsafe.Add(a, uint32(b)+8))
	be = base.F64_neg(e)
	if base.F64_lt(e, float64(0)) != 0 {
		goto N
	}
	aj = e
O:
	if base.F64_ge(ai, aj) == 0 {
		goto P
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto Q
	}
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = bc
	*(*int32)(unsafe.Add(a, _consts[8])) = 18
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bc
d:
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[8]))
	if b6 != 18 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, b7, 16875756)
	a = m.M
	k = b5
b:
	m.G0 = b + 80
	return k
S:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = cd
	goto b
F:
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if S == 20158236 {
		goto n
	}
	aT = 20158236
	T = *(*int32)(unsafe.Add(a, uint32(S+172)))
	if T != 0 {
		goto T
	}
	U = S
U:
	if U != aT {
		goto V
	}
	X = 1
o:
	if X != 0 {
		goto n
	}
	k = 20199428
	goto b
e:
	B = A
	goto l
C:
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if av < 1 {
		A = au
		goto e
	}
	z = x + 16
	aw = av
W:
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if bT == as {
		goto X
	}
	ax = aw + -1
	if ax == 0 {
		A = au
		goto e
	}
	z = z + 4
	aw = ax
	goto W
Y:
	A = 0
	goto e
E:
	at = *(*int32)(unsafe.Add(a, uint32(y+128)))
	if at != 0 {
		y = at
		goto D
	}
	goto Y
X:
	B = 1
	goto l
K:
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if I == 20182860 {
		goto Z
	}
	aF = 20182860
	J = *(*int32)(unsafe.Add(a, uint32(I+172)))
	if J != 0 {
		goto aa
	}
	K = I
ab:
	if K != aF {
		goto ac
	}
	O = 1
p:
	if O == 0 {
		goto ad
	}
Z:
	aQ = l0 + 8
ae:
	i = *(*float64)(unsafe.Add(a, uint32(aQ)))
	f = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_lt(f, float64(0)) != 0 {
		goto af
	}
	ao = f
ag:
	g = *(*float64)(unsafe.Add(a, uint32(b)+40))
	if base.F64_lt(g, float64(0)) != 0 {
		goto ah
	}
	ap = g
ai:
	if base.F64_ge(ao, ap) == 0 {
		goto aj
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 18
	bD = float64(0)
	n = bD
	o = bD
c:
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = n
	goto d
f:
	H = G
	goto m
H:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if aB < 1 {
		G = aA
		goto f
	}
	F = D + 16
	aC = aB
al:
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	if bU == ay {
		goto am
	}
	aD = aC + -1
	if aD == 0 {
		G = aA
		goto f
	}
	F = F + 4
	aC = aD
	goto al
an:
	G = 0
	goto f
J:
	az = *(*int32)(unsafe.Add(a, uint32(E+128)))
	if az != 0 {
		E = az
		goto I
	}
	goto an
am:
	H = 1
	goto m
ao:
	bw = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if base.F64_eq(base.F64_abs(bw), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ap
	}
	bx = float64(0)
aq:
	by = base.F64_copysign(bx, bw)
	if base.F64_eq(bn, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ar
	}
	bz = float64(0)
as:
	bA = base.F64_copysign(bz, p)
	bB = math.Float64frombits(uint64(0x7ff0000000000000))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_mul(base.F64_add(base.F64_mul(by, c), base.F64_mul(bA, be)), bB)
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_mul(base.F64_add(base.F64_mul(bA, c), base.F64_mul(e, by)), bB)
	goto d
a:
	goto d
q:
	p = *(*float64)(unsafe.Add(a, uint32(h)))
	bn = base.F64_abs(p)
	if base.F64_eq(bn, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto at
	}
	bo = base.F64_abs(c)
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		u = bo
		goto r
	}
	cm = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if base.F64_eq(base.F64_abs(cm), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto s
	}
	u = bo
r:
	bp = math.Float64frombits(uint64(0x7ff0000000000000))
	bq = base.F64_abs(e)
	if base.F64_ne(u, bp)&base.F64_ne(bq, bp) != 0 {
		goto a
	}
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(p)<<1) {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(an)<<1) {
		goto a
	}
	if base.F64_ne(u, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto au
	}
	br = float64(1)
av:
	bs = base.F64_copysign(br, c)
	if base.F64_ne(bq, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aw
	}
	bt = float64(1)
ax:
	bu = base.F64_copysign(bt, e)
	bv = float64(0)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_mul(base.F64_sub(base.F64_mul(an, bs), base.F64_mul(p, bu)), bv)
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_mul(base.F64_add(base.F64_mul(p, bs), base.F64_mul(bu, an)), bv)
	goto a
t:
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = t
	if base.F64_eq(am, am) != 0 {
		goto a
	}
	if base.F64_eq(t, t) != 0 {
		goto a
	}
	goto q
Q:
	bj = *(*float64)(unsafe.Add(a, uint32(h)+8))
	al = base.F64_div(e, c)
	bk = *(*float64)(unsafe.Add(a, uint32(h)))
	bl = base.F64_add(base.F64_mul(e, al), c)
	bm = base.F64_div(base.F64_add(base.F64_mul(bj, al), bk), bl)
	*(*float64)(unsafe.Add(a, uint32(d))) = bm
	t = base.F64_div(base.F64_sub(bj, base.F64_mul(bk, al)), bl)
	am = bm
	goto t
P:
	if base.F64_ge(aj, ai) == 0 {
		goto ay
	}
	bf = *(*float64)(unsafe.Add(a, uint32(h)))
	ak = base.F64_div(c, e)
	bg = *(*float64)(unsafe.Add(a, uint32(h)+8))
	bh = base.F64_add(base.F64_mul(c, ak), e)
	bi = base.F64_div(base.F64_add(base.F64_mul(bf, ak), bg), bh)
	*(*float64)(unsafe.Add(a, uint32(d))) = bi
	t = base.F64_div(base.F64_sub(base.F64_mul(bg, ak), bf), bh)
	am = bi
	goto t
L:
	ai = base.F64_neg(c)
	goto M
N:
	aj = be
	goto O
ay:
	bd = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(d))) = bd
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bd
	goto q
u:
	u = base.F64_abs(c)
	goto r
s:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto ao
	}
	goto u
at:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto u
	}
	goto s
au:
	br = float64(0)
	goto av
aw:
	bt = float64(0)
	goto ax
ap:
	bx = float64(1)
	goto aq
ar:
	bz = float64(1)
	goto as
az:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = bZ
	goto b
ad:
	aL = b + 48
	aM = b + 76
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	bW = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW+87))))
	if bX&1 == 0 {
		goto aA
	}
	bC = Fn1696(m, aN)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(aL))) = bC
	P = 0
	if base.F64_ne(bC, float64(-1)) != 0 {
		R = P
		goto v
	}
	bY = Fn4117(m)
	a = m.M
	if bY != 0 {
		Q = P
		goto g
	}
	R = P
v:
	if R < 0 {
		goto az
	}
	aQ = aL
	goto ae
h:
	O = N
	goto p
aa:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if aI < 1 {
		N = aH
		goto h
	}
	L = J + 16
	aJ = aI
aB:
	bV = *(*int32)(unsafe.Add(a, uint32(L)))
	if bV == aF {
		goto aC
	}
	aK = aJ + -1
	if aK == 0 {
		N = aH
		goto h
	}
	L = L + 4
	aJ = aK
	goto aB
aD:
	N = 0
	goto h
ac:
	aG = *(*int32)(unsafe.Add(a, uint32(K+128)))
	if aG != 0 {
		K = aG
		goto ab
	}
	goto aD
aC:
	O = 1
	goto p
g:
	*(*int32)(unsafe.Add(a, uint32(aM))) = Q
	R = -1
	goto v
aA:
	aO = 20199428
	aP = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < aP {
		Q = aO
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = aP + 1
	Q = aO
	goto g
w:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		n = v
		o = l
		goto c
	}
	if base.F64_eq(l, l) != 0 {
		n = v
		o = l
		goto c
	}
	bJ = math.Float64frombits(uint64(0x7ff0000000000000))
	aR = base.F64_eq(base.F64_abs(g), bJ)
	aS = base.F64_eq(base.F64_abs(f), bJ)
	if aS != 0 {
		goto aE
	}
	if aR == 0 {
		n = v
		o = l
		goto c
	}
aE:
	if aR != 0 {
		goto aF
	}
	bK = float64(0)
aG:
	bL = float64(0)
	if aS != 0 {
		goto aH
	}
	bM = bL
aI:
	n = base.F64_mul(base.F64_mul(i, base.F64_copysign(bM, f)), float64(0))
	o = base.F64_mul(base.F64_mul(base.F64_copysign(bK, g), base.F64_neg(i)), bL)
	goto c
x:
	if base.F64_eq(q, q) != 0 {
		n = q
		o = aq
		goto c
	}
	v = q
	l = aq
	goto w
aj:
	bG = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_ge(ap, ao) == 0 {
		v = bG
		l = bG
		goto w
	}
	bH = base.F64_div(f, g)
	bI = base.F64_add(base.F64_mul(f, bH), g)
	q = base.F64_div(base.F64_mul(i, bH), bI)
	aq = base.F64_div(base.F64_neg(i), bI)
	goto x
af:
	ao = base.F64_neg(f)
	goto ag
ah:
	ap = base.F64_neg(g)
	goto ai
ak:
	bE = base.F64_div(g, f)
	bF = base.F64_add(base.F64_mul(g, bE), f)
	q = base.F64_div(i, bF)
	aq = base.F64_div(base.F64_mul(bE, base.F64_neg(i)), bF)
	goto x
aF:
	bK = float64(1)
	goto aG
aH:
	bM = float64(1)
	goto aI
n:
	ck = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cl
	Y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if Y == 20182860 {
		goto aJ
	}
	aZ = 20182860
	Z = *(*int32)(unsafe.Add(a, uint32(Y+172)))
	if Z != 0 {
		goto aK
	}
	aa = Y
aL:
	if aa != aZ {
		goto aM
	}
	ad = 1
y:
	if ad == 0 {
		goto aN
	}
aJ:
	ba = l1 + 8
aO:
	bO = float64(0)
	ar = *(*float64)(unsafe.Add(a, uint32(ba)))
	if base.F64_eq(ar, bO) != 0 {
		goto aP
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+56))
	co = *(*float64)(unsafe.Add(a, uint32(b)+48))
	bP = base.F64_div(co, ar)
	bQ = base.F64_div(cn, ar)
aQ:
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = bP
	goto d
i:
	X = W
	goto o
T:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if aW < 1 {
		W = aV
		goto i
	}
	V = T + 16
	aX = aW
aR:
	b0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if b0 == aT {
		goto aS
	}
	aY = aX + -1
	if aY == 0 {
		W = aV
		goto i
	}
	V = V + 4
	aX = aY
	goto aR
aT:
	W = 0
	goto i
V:
	aU = *(*int32)(unsafe.Add(a, uint32(U+128)))
	if aU != 0 {
		U = aU
		goto U
	}
	goto aT
aS:
	X = 1
	goto o
aN:
	a5 = b + 32
	a6 = b + 72
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	b2 = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2+87))))
	if b3&1 == 0 {
		goto aU
	}
	bN = Fn1696(m, a7)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(a5))) = bN
	ae = 0
	if base.F64_ne(bN, float64(-1)) != 0 {
		ag = ae
		goto z
	}
	b4 = Fn4117(m)
	a = m.M
	if b4 != 0 {
		af = ae
		goto j
	}
	ag = ae
z:
	if ag < 0 {
		goto S
	}
	ba = a5
	goto aO
k:
	ad = ac
	goto y
aK:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if a2 < 1 {
		ac = a1
		goto k
	}
	ab = Z + 16
	a3 = a2
aV:
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b1 == aZ {
		goto aW
	}
	a4 = a3 + -1
	if a4 == 0 {
		ac = a1
		goto k
	}
	ab = ab + 4
	a3 = a4
	goto aV
aX:
	ac = 0
	goto k
aM:
	a0 = *(*int32)(unsafe.Add(a, uint32(aa+128)))
	if a0 != 0 {
		aa = a0
		goto aL
	}
	goto aX
aW:
	ad = 1
	goto y
j:
	*(*int32)(unsafe.Add(a, uint32(a6))) = af
	ag = -1
	goto z
aU:
	a8 = 20199428
	a9 = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < a9 {
		af = a8
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = a9 + 1
	af = a8
	goto j
aP:
	*(*int32)(unsafe.Add(a, _consts[8])) = 18
	bP = bO
	bQ = float64(0)
	goto aQ
R:
	cp = *(*float64)(unsafe.Add(a, uint32(b)+56))
	cq = *(*float64)(unsafe.Add(a, uint32(b)+48))
	b8 = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[11])))
	if ah == b8 {
		goto aY
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[11]))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[12]))) = ca + -1
	j = ah
A:
	Fn2197(m, j)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j+16))) = cp
	*(*float64)(unsafe.Add(a, uint32(j+8))) = cq
	k = j
	goto b
aY:
	s = Fn2372(m, 24)
	a = m.M
	if s == 0 {
		cb = *(*int32)(unsafe.Add(a, _consts[4]))
		cc = Fn1132(m, cb)
		a = m.M
		k = cc
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 20158236
	bb = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < bb {
		j = s
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = bb + 1
	j = s
	goto A
}
func Fn1377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, b, P, aQ, ab, ac, ad, aR, t, aS, aT, aU, aV, aW, aX, Q int32
	var u, l, ae, af, R, ag, ah, ai, aj, h, aY, ak, i, al, aZ, am int32
	var an, ao, a0, a1, a2, a3, ap, n, aq, ar, e, as, a4, at, a5, au int32
	var a6, v, S, a7, a8, w, a9, ba, av, o, bb, x, T, bc, bd, y int32
	var be, bf, aw, p, j, bg, bh, bi, ax, U, ay, bj, bk, k, q, bl int32
	var az, bm, bn, z, bo, bp, bq, aA, br, bs, bt, bu, A, V, bv, bw int32
	var B, bx, by, aB, r, C, W, D, E, bz, aC, bA, bB, F, X, bC int32
	var bD, G, bE, bF, aD, s, c int32
	var bG, f, g, H, I, aE, J, aF, aG, Y, K, L, N, aH, O, aI float64
	var aJ, Z, d, aK, aL, bH, bI, aa, bJ, aM float64
	var aN, aO int64
	_, _, _ = bh, bk, bp
	aP = m.G0
	b = aP - 144
	m.G0 = b
	if uint32(l2) < 2 {
		goto r
	}
	P = 0
	aQ = Fn4245(m, 16966793, l2, P, 1)
	a = m.M
	if aQ == P {
		c = P
		goto a
	}
r:
	if 0 < l2 {
		goto s
	}
	bG = Fn1341(m, l0)
	a = m.M
	g = bG
t:
	aN = base.I64_reinterpret_f64(g)
	ac = base.I32_wrap_i64(int64(uint64(aN)>>52)) & 2047
	if 1074 < uint32(ac) {
		aG = g
		goto e
	}
	if 1021 < uint32(ac) {
		goto u
	}
	Y = base.F64_mul(g, float64(0))
v:
	if base.F64_ne(base.F64_abs(base.F64_sub(g, Y)), float64(0.5)) != 0 {
		d = Y
		goto w
	}
	K = base.F64_mul(g, float64(0.5))
	aO = base.I64_reinterpret_f64(K)
	ad = base.I32_wrap_i64(int64(uint64(aO)>>52)) & 2047
	if 1074 < uint32(ad) {
		aJ = K
		goto f
	}
	if 1021 < uint32(ad) {
		goto x
	}
	Z = base.F64_mul(K, float64(0))
y:
	d = base.F64_add(Z, Z)
w:
	aR = m.G0
	t = aR - 16
	m.G0 = t
	aK = base.F64_abs(d)
	if base.F64_lt(aK, float64(2.147483648e+09)) == 0 {
		goto z
	}
	aS = Fn1648(m, base.I32_trunc_sat_f64_s(d))
	a = m.M
	h = aS
b:
	m.G0 = t + 16
	c = h
a:
	m.G0 = b + 144
	return c
A:
	aY = m.G0
	ak = aY - 16
	m.G0 = ak
	i = Fn507(m, ab)
	a = m.M
	if i != 0 {
		goto B
	}
	e = -1
c:
	m.G0 = ak + 16
	if e != -1 {
		goto C
	}
	as = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[4]))
	at = *(*int32)(unsafe.Add(a, uint32(a4+88)))
	if at == as {
		au = as
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = a5
D:
	if au != 0 {
		c = 0
		goto a
	}
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto g
	}
E:
	bB = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	if X == bB {
		goto F
	}
	bC = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14]))) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15]))) = bD + -1
	s = X
h:
	Fn2197(m, s)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s+8))) = f
	c = s
	goto a
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn1341(m, l0)
	a = m.M
	if ab != 20198636 {
		goto A
	}
	g = f
	goto t
e:
	Y = aG
	goto v
u:
	H = base.F64_abs(g)
	I = base.F64_sub(base.F64_add(base.F64_add(H, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), H)
	if base.F64_gt(I, float64(0.5)) == 0 {
		goto G
	}
	J = base.F64_add(base.F64_add(H, I), float64(-1))
i:
	if aN < 0 {
		goto H
	}
	aF = J
I:
	aG = aF
	goto e
G:
	aE = base.F64_add(H, I)
	if base.F64_le(I, float64(-0.5)) == 0 {
		J = aE
		goto i
	}
	J = base.F64_add(aE, float64(1))
	goto i
H:
	aF = base.F64_neg(J)
	goto I
f:
	Z = aJ
	goto y
x:
	L = base.F64_abs(K)
	N = base.F64_sub(base.F64_add(base.F64_add(L, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), L)
	if base.F64_gt(N, float64(0.5)) == 0 {
		goto J
	}
	O = base.F64_add(base.F64_add(L, N), float64(-1))
j:
	if aO < 0 {
		goto K
	}
	aI = O
L:
	aJ = aI
	goto f
J:
	aH = base.F64_add(L, N)
	if base.F64_le(N, float64(-0.5)) == 0 {
		O = aH
		goto j
	}
	O = base.F64_add(aH, float64(1))
	goto j
K:
	aI = base.F64_neg(O)
	goto L
z:
	if base.F64_ne(aK, math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		aT = 0
		aU = *(*int32)(unsafe.Add(a, _consts[16]))
		Fn4116(m, aU, 16870035)
		a = m.M
		h = aT
		goto b
	}
	if base.F64_eq(d, d) == 0 {
		aV = 0
		aW = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, aW, 16870076)
		a = m.M
		h = aV
		goto b
	}
	if base.F64_lt(d, float64(0)) != 0 {
		goto M
	}
	aL = d
N:
	bH = Fn12581(m, aL, t+12)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Q = aX + -1
	u = base.I32_div_s(Q, int32(30))
	l = Fn1646(m, u+1)
	a = m.M
	if l != 0 {
		goto O
	}
	h = 0
	goto b
M:
	aL = base.F64_neg(d)
	goto N
O:
	if Q < -29 {
		goto P
	}
	ae = 2
	bI = Fn12583(m, bH, Q-u*30+1)
	a = m.M
	aa = bI
	af = u + ae
	R = u<<(uint(ae)%32) + l + 12
Q:
	ag = base.I32_trunc_sat_f64_u(aa)
	*(*int32)(unsafe.Add(a, uint32(R))) = ag
	bJ = Fn12583(m, base.F64_sub(aa, base.F64_convert_i32_u(ag)), 30)
	a = m.M
	ah = af + -1
	if 1 < ah {
		aa = bJ
		af = ah
		R = R + -4
		goto Q
	}
P:
	if base.F64_lt(d, float64(0)) == 0 {
		h = l
		goto b
	}
	ai = l + 8
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 2 - aj&3 | aj&-8
	h = l
	goto b
g:
	j = Fn5214(m, f, 3, e, b+28, b+24, b+140)
	a = m.M
	if j != 0 {
		goto R
	}
	bg = *(*int32)(unsafe.Add(a, _consts[4]))
	bh = Fn1132(m, bg)
	a = m.M
	c = 0
	goto a
C:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(f)<<1) {
		goto E
	}
	if e < 324 {
		goto S
	}
	a6 = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14])))
	if S == a6 {
		goto T
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14]))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15]))) = a8 + -1
	o = S
k:
	Fn2197(m, o)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o+8))) = f
	c = o
	goto a
B:
	al = Fn1656(m, i)
	a = m.M
	if al != -1 {
		n = al
		goto l
	}
	aZ = 0
	am = *(*int32)(unsafe.Add(a, _consts[4]))
	an = *(*int32)(unsafe.Add(a, uint32(am+88)))
	if an == aZ {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if ao == 0 {
		goto d
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[16]))
	a2 = Fn4118(m, ao, a1)
	a = m.M
	if a2 == a0 {
		goto d
	}
	Fn4109(m, am)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a3&3 == 2 {
		goto U
	}
	ap = 2147483647
V:
	n = ap
l:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		e = n
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		e = n
		goto c
	}
	Fn2144(m, i)
	a = m.M
	e = n
	goto c
d:
	n = -1
	goto l
U:
	ap = -2147483648
	goto V
S:
	if -309 < e {
		goto g
	}
	bb = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	if T == bb {
		goto W
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14]))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15]))) = bd + -1
	p = T
m:
	Fn2197(m, p)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(p+8))) = base.F64_copysign(float64(0), f)
	c = p
	goto a
T:
	w = Fn2372(m, 16)
	a = m.M
	if w == 0 {
		a9 = *(*int32)(unsafe.Add(a, _consts[4]))
		ba = Fn1132(m, a9)
		a = m.M
		c = ba
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 20182860
	av = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < av {
		o = w
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = av + 1
	o = w
	goto k
W:
	y = Fn2372(m, 16)
	a = m.M
	if y == 0 {
		be = *(*int32)(unsafe.Add(a, _consts[4]))
		bf = Fn1132(m, be)
		a = m.M
		c = bf
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 20182860
	aw = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < aw {
		p = y
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = aw + 1
	p = y
	goto m
R:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ax = bi - j
	U = ax + 8
	if 101 <= U {
		goto X
	}
	k = b + 32
	q = 100
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bl != 0 {
		goto Z
	}
	az = 17063712
aa:
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm - ax
	bn = m.G0
	z = bn - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = b
	if 2147483646 < uint32(q) {
		goto ab
	}
	bo = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bp = Fn12661(m, k, q, 16956592, bo)
	a = m.M
	if q == 0 {
		goto ac
	}
ab:
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(k+q+-1))) = uint8(bq)
ac:
	m.G0 = z + 16
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = aA
	aM = Fn5202(m, k, aA)
	a = m.M
	br = *(*int32)(unsafe.Add(a, _consts[8]))
	if br != 68 {
		goto n
	}
	if base.F64_ge(base.F64_abs(aM), float64(1)) == 0 {
		goto n
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, bt, 16791383)
	a = m.M
	C = bs
o:
	if k == b+32 {
		W = C
		goto p
	}
	Fn2365(m, k)
	a = m.M
	W = C
p:
	D = j + -4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	*(*int32)(unsafe.Add(a, uint32(j+4))) = int32(1) << (uint(E) % 32)
	if E < 8 {
		goto ad
	}
	Fn2365(m, D)
	a = m.M
ae:
	c = W
	goto a
X:
	ay = Fn2362(m, U)
	a = m.M
	if ay != 0 {
		k = ay
		q = U
		goto Y
	}
	bj = *(*int32)(unsafe.Add(a, _consts[4]))
	bk = Fn1132(m, bj)
	a = m.M
	W = 0
	goto p
Z:
	az = 17022560
	goto aa
n:
	bu = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[14])))
	if V == bu {
		goto af
	}
	bv = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[14]))) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15]))) = bw + -1
	r = V
q:
	Fn2197(m, r)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(r+8))) = aM
	C = r
	goto o
af:
	B = Fn2372(m, 16)
	a = m.M
	if B == 0 {
		bx = *(*int32)(unsafe.Add(a, _consts[4]))
		by = Fn1132(m, bx)
		a = m.M
		C = by
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 20182860
	aB = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < aB {
		r = B
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = aB + 1
	r = B
	goto q
ad:
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = bz + E<<2
	bA = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[18]))) = D
	goto ae
F:
	G = Fn2372(m, 16)
	a = m.M
	if G == 0 {
		bE = *(*int32)(unsafe.Add(a, _consts[4]))
		bF = Fn1132(m, bE)
		a = m.M
		c = bF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 20182860
	aD = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < aD {
		s = G
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = aD + 1
	s = G
	goto h
}
func Fn1710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, ba, s, bb, t, l, b, ad, bc, bd, be, ae, bf, af, ag, ah int32
	var ai, bg, bh, bi, bj, u, v, bk, bl, aj, n, bm, ak, N, f, al int32
	var am, w, bn, bo, bp, bq, x, y, br, bs, an, o, bt, ao, O, c int32
	var z, ap, aq, P, ar, Q, as, at, R, A, bu, au, av, aw, ax, ay int32
	var az, aA, bv, bw, e, bx, aB, aC, by, aD, S, bz, bA, bB, B, C int32
	var bC, bD, p, bE, aE, D, T, aF, aG, U, E, V, j, aH, aI, aJ int32
	var F, aK, aL, aM, q, bF, g, aN, W, bG, bH, bI, G, H, bJ, bK int32
	var r, bL, aO, I, X, aP, aQ, Y, J, Z, k, aR, aS, bM, aT, aU int32
	var aV, aW, K, aX, aa, aY, d, bN int32
	var aZ, a0, bO, a1, a2, a3, h, a4, a5, ab, a6, i, a7, a8, ac, a9 int64
	_, _, _, _, _, _ = bi, bm, bp, bt, bE, bL
	L = l1 + 8
	ba = *(*int32)(unsafe.Add(a, uint32(L)))
	s = int32(uint32(ba) >> 3)
	if s == 0 {
		bb = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4116(m, bb, 16875756)
		a = m.M
		return -1
	}
	t = l0 + 8
	l = *(*int32)(unsafe.Add(a, uint32(t)))
	b = int32(uint32(l) >> 3)
	if uint32(b) < uint32(s) {
		goto q
	}
	if b != s {
		goto f
	}
	ad = b << 2
	bc = *(*int32)(unsafe.Add(a, uint32(t+ad)))
	bd = *(*int32)(unsafe.Add(a, uint32(L+ad)))
	if uint32(bd) <= uint32(bc) {
		goto f
	}
q:
	be = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if be != 20189268 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae <= 1073741823 {
		goto s
	}
	w = l0
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 20252432
	return 0
f:
	if s != 1 {
		goto u
	}
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(l1+12))))
	if b < 536870909 {
		goto v
	}
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, bo, 16870112)
	a = m.M
	c = bn
g:
	if c != 0 {
		goto w
	}
	return -1
r:
	if 15 < uint32(l) {
		goto x
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	af = l & 3
	ag = bf * (1 - af)
	if uint32(ag+-1025) < 4294966266 {
		ai = af
		goto h
	}
	ah = ag<<4 + 20252432
	*(*int32)(unsafe.Add(a, uint32(l3))) = ah
	if ah != 0 {
		goto t
	}
	return -1
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae + 1
	w = l0
	goto d
h:
	if b < 536870909 {
		goto y
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, bh, 16870112)
	a = m.M
	f = bg
i:
	if f != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	return -1
x:
	ai = l & 3
	goto h
z:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = ai | l&-8
	al = b << 2
	if al == 0 {
		w = f
		goto d
	}
	am = 12
	base.MemoryCopy(m, f+am, l0+am, al)
	w = f
	goto d
y:
	bi = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto j
	}
	bj = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[19])))
	if v == bj {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[19]))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[20]))) = bl + -1
	Fn2197(m, v)
	a = m.M
	N = v
A:
	*(*int32)(unsafe.Add(a, uint32(N+8))) = b<<3 | base.B2i32(b == 0)
	f = N
	goto i
j:
	if 1 < uint32(b) {
		goto B
	}
	aj = 1
C:
	n = Fn2372(m, aj<<2+12)
	a = m.M
	if n == 0 {
		bm = Fn4137(m)
		a = m.M
		f = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20189268
	ak = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < ak {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = ak + 1
D:
	Fn2197(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 1
	N = n
	goto A
B:
	aj = b
	goto C
e:
	bN = Fn1662(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = bN
	return 0
a:
	return d
k:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	aB = 3
	aC = 2
	by = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.B2i32(bx&aB == aC) == base.B2i32(by&aB == aC) {
		goto E
	}
	aD = e + 8
	S = *(*int32)(unsafe.Add(a, uint32(aD)))
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if bz != 1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 2 - S&3 | S&-8
E:
	q = e
G:
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	if bF&3 != 2 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	aN = *(*int32)(unsafe.Add(a, uint32(g+8)))
	W = aN & 3
	if W == 1 {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if bG != 1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 2 - W | aN&-8
l:
	bM = *(*int32)(unsafe.Add(a, uint32(l3)))
	aT = bM
I:
	if aT != 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto m
	}
	Fn2144(m, q)
	a = m.M
m:
	aW = -1
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K == 0 {
		d = aW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aX {
		d = aW
		goto a
	}
	aa = -1
	aY = aX + aa
	*(*int32)(unsafe.Add(a, uint32(K))) = aY
	if aY != 0 {
		d = aa
		goto a
	}
	Fn2144(m, K)
	a = m.M
	d = aa
	goto a
u:
	aA = Fn1707(m, l0, l1, l3)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(l3)))
	bw = Fn1662(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = bw
	if aA != 0 {
		e = aA
		goto k
	}
	return -1
w:
	z = b<<2 + 8
	ap = b + 1
	a0 = 0
J:
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(l0+z))))
	a1 = a0<<30 | bO
	a2 = base.I64_div_u_s(a1, aZ)
	*(*uint32)(unsafe.Add(a, uint32(c+z))) = uint32(a2)
	a3 = a1 - a2*aZ
	aq = ap + -1
	if 1 < uint32(aq) {
		z = z + -4
		ap = aq
		a0 = a3
		goto J
	}
	P = c + 8
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = int32(uint32(ar) >> 3)
	if Q == 0 {
		goto n
	}
	as = 3
	at = Q << 2
	R = Q<<(uint(as)%32) | ar&as
	A = 0
K:
	bu = *(*int32)(unsafe.Add(a, uint32(P+at+A)))
	if bu != 0 {
		goto L
	}
	au = A + -4
	if at+au != 0 {
		R = R + -8
		A = au
		goto K
	}
	av = 1
M:
	*(*int32)(unsafe.Add(a, uint32(P))) = av
n:
	aw = Fn1648(m, base.I32_wrap_i64(a3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = aw
	if aw != 0 {
		e = c
		goto k
	}
	ax = -1
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		d = ax
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		d = ax
		goto a
	}
	Fn2144(m, c)
	a = m.M
	return -1
v:
	bp = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto o
	}
	bq = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[19])))
	if y == bq {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[19]))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[20]))) = bs + -1
	Fn2197(m, y)
	a = m.M
	O = y
N:
	*(*int32)(unsafe.Add(a, uint32(O+8))) = b<<3 | base.B2i32(b == 0)
	c = O
	goto g
o:
	if 1 < uint32(b) {
		goto O
	}
	an = 1
P:
	o = Fn2372(m, an<<2+12)
	a = m.M
	if o == 0 {
		bt = Fn4137(m)
		a = m.M
		c = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 20189268
	ao = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = ao + 1
Q:
	Fn2197(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 1
	O = o
	goto N
O:
	an = b
	goto P
L:
	if A == 0 {
		goto n
	}
	av = R
	goto M
F:
	bA = *(*int32)(unsafe.Add(a, uint32(e+12)))
	h = 0 - base.I64_extend_i32_s(bA*(1-S&3))
	if 1029 < uint64(h+5) {
		goto R
	}
	j = base.I32_wrap_i64(h)<<4 + 20252432
b:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto p
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto p
	}
	Fn2144(m, e)
	a = m.M
p:
	if j != 0 {
		q = j
		goto G
	}
	aJ = -1
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	if F == 0 {
		d = aJ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aK {
		d = aJ
		goto a
	}
	aL = -1
	aM = aK + aL
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		d = aL
		goto a
	}
	Fn2144(m, F)
	a = m.M
	return -1
R:
	if uint64(h+-1073741824) < 18446744071562067969 {
		goto S
	}
	bB = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[19])))
	if C == bB {
		goto T
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[19]))) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[20]))) = bD + -1
	Fn2197(m, C)
	a = m.M
	D = C
U:
	T = base.I32_wrap_i64(h)
	aF = T >> 31
	*(*int32)(unsafe.Add(a, uint32(D+12))) = T ^ aF - aF
	aG = 8
	*(*int32)(unsafe.Add(a, uint32(D+aG))) = int32(uint32(T)>>30)&2 | aG
	j = D
	goto b
S:
	a4 = h >> 63
	a5 = h ^ a4 - a4
	if uint64(a5) < 1152921504606846976 {
		goto V
	}
	U = 3
W:
	E = Fn1646(m, U)
	a = m.M
	if E != 0 {
		goto X
	}
	j = 0
	goto b
T:
	p = Fn2372(m, 16)
	a = m.M
	if p == 0 {
		bE = Fn4137(m)
		a = m.M
		j = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20189268
	aE = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < aE {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = aE + 1
Y:
	Fn2197(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 1
	D = p
	goto U
X:
	*(*int32)(unsafe.Add(a, uint32(E+8))) = U<<3 | base.I32_wrap_i64(int64(uint64(h)>>62))&2
	V = E + 12
	ab = a5
Z:
	*(*int32)(unsafe.Add(a, uint32(V))) = base.I32_wrap_i64(ab) & 1073741823
	a6 = int64(uint64(ab) >> 30)
	if a6 != 0 {
		V = V + 4
		ab = a6
		goto Z
	}
	j = E
	goto b
V:
	U = 2
	goto W
H:
	bH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	i = 0 - base.I64_extend_i32_s(bH*(1-W))
	if 1029 < uint64(i+5) {
		goto aa
	}
	k = base.I32_wrap_i64(i)<<4 + 20252432
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		aT = k
		goto I
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto l
	}
	Fn2144(m, g)
	a = m.M
	goto l
aa:
	if uint64(i+-1073741824) < 18446744071562067969 {
		goto ab
	}
	bI = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[19])))
	if H == bI {
		goto ac
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[19]))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[20]))) = bK + -1
	Fn2197(m, H)
	a = m.M
	I = H
ad:
	X = base.I32_wrap_i64(i)
	aP = X >> 31
	*(*int32)(unsafe.Add(a, uint32(I+12))) = X ^ aP - aP
	aQ = 8
	*(*int32)(unsafe.Add(a, uint32(I+aQ))) = int32(uint32(X)>>30)&2 | aQ
	k = I
	goto c
ab:
	a7 = i >> 63
	a8 = i ^ a7 - a7
	if uint64(a8) < 1152921504606846976 {
		goto ae
	}
	Y = 3
af:
	J = Fn1646(m, Y)
	a = m.M
	if J != 0 {
		goto ag
	}
	k = 0
	goto c
ac:
	r = Fn2372(m, 16)
	a = m.M
	if r == 0 {
		bL = Fn4137(m)
		a = m.M
		k = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 20189268
	aO = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < aO {
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = aO + 1
ah:
	Fn2197(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+8))) = 1
	I = r
	goto ad
ag:
	*(*int32)(unsafe.Add(a, uint32(J+8))) = Y<<3 | base.I32_wrap_i64(int64(uint64(i)>>62))&2
	Z = J + 12
	ac = a8
ai:
	*(*int32)(unsafe.Add(a, uint32(Z))) = base.I32_wrap_i64(ac) & 1073741823
	a9 = int64(uint64(ac) >> 30)
	if a9 != 0 {
		Z = Z + 4
		ac = a9
		goto ai
	}
	k = J
	goto c
ae:
	Y = 2
	goto af
}
func Fn2048(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ah, x, g, ai, aj, ak, y, al, z, am, an, ao, d, l, n, ap int32
	var h, aq, ar, t, as, i, at, A, e, au, B, u, av, j, aw, ax int32
	var v, ay, k, az, C, o, p, D, aA, aB, aC, q, E, aD, aE, aF int32
	var aG, F, G, aH, b, r, w, H, aI, aJ, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, aK, aL, ac int32
	var c, ad, aM, ae, aN, aO, f, af, ag, s int32
	_ = ak
	ah = m.G0
	x = 16
	g = ah - x
	m.G0 = g
	ai = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if aj&x != 0 {
		goto q
	}
	ak = Fn4136(m)
	a = m.M
	d = 0
l:
	if d != 0 {
		goto r
	}
	s = -1
i:
	m.G0 = g + 16
	return s
r:
	l = -1
	n = d + 16
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	h = n + base.B2i32(ap == 64)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch aq + -63 {
	case 0, 3, 35, 36:
		i = 1
		goto b
	default:
		e = l
	case 9, 38, 41:
		goto s
	case 10, 13, 15, 17, 39, 42, 45, 47:
		goto t
	case 18, 37, 50:
		goto u
	case 27:
		goto v
	}
j:
	if -1 < e {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, au, 17050413)
	a = m.M
	f = l
g:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		s = f
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		s = f
		goto i
	}
	Fn2144(m, d)
	a = m.M
	s = f
	goto i
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if y&64 == 0 {
		goto x
	}
	if y&32 == 0 {
		goto y
	}
	z = l1 + 20
z:
	am = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	an = Fn740(m, z, am)
	a = m.M
	d = an
	goto l
x:
	ao = Fn3099(m, l1, 0, 128)
	a = m.M
	d = ao
	goto l
y:
	al = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	z = al
	goto z
w:
	B = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	u = -1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	j = B + base.B2i32(av == 64)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch aw + -63 {
	case 0, 3, 35, 36:
		k = 1
		goto c
	default:
		o = u
	case 9, 38, 41:
		goto A
	case 10, 13, 15, 17, 39, 42, 45, 47:
		goto B
	case 18, 37, 50:
		goto C
	case 27:
		goto D
	}
k:
	if o < 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch D + -98 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	if D != 66 {
		goto d
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if aA != 0 {
		goto d
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	G = base.I32_div_s(F, e)
	if F-G*e == 0 {
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aH, 16906943)
	a = m.M
	f = -1
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = h
	e = A
	goto j
b:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if at != 0 {
		e = l
		goto j
	}
	A = i
	goto m
v:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	switch ar + -100 {
	case 0:
		goto H
	default:
		e = l
		goto j
	case 2:
		t = 8
		goto n
	}
u:
	i = 8
	goto b
t:
	i = 4
	goto b
s:
	i = 2
	goto b
n:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if as == 0 {
		A = t
		goto m
	}
	i = t
	goto b
H:
	t = 16
	goto n
d:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch E + -98 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	if E != 66 {
		goto h
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if aE != 0 {
		goto h
	}
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = j
	o = C
	goto k
c:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if az != 0 {
		o = u
		goto k
	}
	C = k
	goto o
D:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	switch ax + -100 {
	case 0:
		goto K
	default:
		o = u
		goto k
	case 2:
		v = 8
		goto p
	}
C:
	k = 8
	goto c
B:
	k = 4
	goto c
A:
	k = 2
	goto c
p:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if ay == 0 {
		C = v
		goto o
	}
	k = v
	goto c
K:
	v = 16
	goto p
E:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if aC == 0 {
		goto e
	}
	goto d
F:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if aB == 0 {
		goto e
	}
	goto d
h:
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aG, 16808878)
	a = m.M
	f = -1
	goto g
J:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if aF == 0 {
		goto e
	}
	goto h
I:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if aD != 0 {
		goto h
	}
	goto e
G:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	r = n + base.B2i32(b == 64)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if w == 0 {
		goto f
	}
	if w != 90 {
		goto L
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	if H == 0 {
		goto f
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	if aI != 0 {
		goto f
	}
	switch H + -100 {
	case 0:
		goto M
	default:
	case 2:
		goto N
	}
f:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = aK
	aL = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, aL, 16862596)
	a = m.M
	f = -1
	goto g
a:
	ad = l0 + 40
	*(*int32)(unsafe.Add(a, uint32(ad))) = e
	aM = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = G
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = 1
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(l0+64))) = ae
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 6
	aN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	f = ae
	goto g
O:
	if b == 64 {
		goto P
	}
	ac = 16961547
Q:
	c = ac
	goto a
R:
	if b == 64 {
		goto S
	}
	ab = 16984587
T:
	c = ab
	goto a
U:
	if b == 64 {
		goto V
	}
	aa = 16997009
W:
	c = aa
	goto a
M:
	if b == 64 {
		goto X
	}
	Z = 16956202
Y:
	c = Z
	goto a
N:
	if b == 64 {
		goto Z
	}
	Y = 16906749
aa:
	c = Y
	goto a
L:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	if aJ != 0 {
		goto f
	}
	switch w + -63 {
	case 0:
		goto U
	default:
		goto f
	case 3:
		goto ab
	case 9:
		goto ac
	case 10:
		goto ad
	case 13:
		goto ae
	case 15:
		goto af
	case 17:
		goto R
	case 18:
		goto ag
	case 35:
		goto ah
	case 36:
		goto O
	case 37:
		goto ai
	case 38:
	case 39:
		goto aj
	case 41:
		goto ak
	case 42:
		goto al
	case 45:
		goto am
	case 47:
		goto an
	case 50:
		goto ao
	}
	if b == 64 {
		goto ap
	}
	X = 16936906
aq:
	c = X
	goto a
ai:
	if b == 64 {
		goto ar
	}
	W = 16958648
as:
	c = W
	goto a
aj:
	if b == 64 {
		goto at
	}
	V = 16906845
au:
	c = V
	goto a
af:
	if b == 64 {
		goto av
	}
	U = 16985870
aw:
	c = U
	goto a
an:
	if b == 64 {
		goto ax
	}
	T = 16890720
ay:
	c = T
	goto a
ag:
	if b == 64 {
		goto az
	}
	S = 16984011
aA:
	c = S
	goto a
ao:
	if b == 64 {
		goto aB
	}
	R = 16873117
aC:
	c = R
	goto a
ae:
	if b == 64 {
		goto aD
	}
	Q = 16987098
aE:
	c = Q
	goto a
am:
	if b == 64 {
		goto aF
	}
	P = 16895336
aG:
	c = P
	goto a
ad:
	if b == 64 {
		goto aH
	}
	O = 16987851
aI:
	c = O
	goto a
al:
	if b == 64 {
		goto aJ
	}
	N = 16898522
aK:
	c = N
	goto a
ac:
	if b == 64 {
		goto aL
	}
	L = 16988174
aM:
	c = L
	goto a
ak:
	if b == 64 {
		goto aN
	}
	K = 16899831
aO:
	c = K
	goto a
ab:
	if b == 64 {
		goto aP
	}
	J = 16993976
aQ:
	c = J
	goto a
ah:
	if b == 64 {
		goto aR
	}
	I = 16961912
aS:
	c = I
	goto a
aR:
	I = 16961892
	goto aS
aP:
	J = 16993672
	goto aQ
aN:
	K = 16899794
	goto aO
aL:
	L = 16988134
	goto aM
aJ:
	N = 16898133
	goto aK
aH:
	O = 16987812
	goto aI
aF:
	P = 16895335
	goto aG
aD:
	Q = 16987097
	goto aE
aB:
	R = 16873113
	goto aC
az:
	S = 16984010
	goto aA
ax:
	T = 16890707
	goto ay
av:
	U = 16985798
	goto aw
at:
	V = 16906844
	goto au
ar:
	W = 16956211
	goto as
ap:
	X = 16936905
	goto aq
Z:
	Y = 16906748
	goto aa
X:
	Z = 16956201
	goto Y
V:
	aa = 16995430
	goto W
S:
	ab = 16984583
	goto T
P:
	ac = 16960489
	goto Q
}
func Fn2237(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, P, Q, a1, R, S, T, k, U, l, a2, V, c, W, X, e int32
	var r, Y, s, Z, t, a3, aa, a4, ab, a5, a6, ac, u, v, ad, ae int32
	var a7, a8, af, ag, ah, w, ai, a9, n, o, x, g, aj, ba, ak, al int32
	var am, an, bb, ao, bc, bd, ap, be, bf, aq, y, ar, bg, z, A, as int32
	var bh, B, at, bi, bj, au, bk, av, C, aw, D, ax, ay, az, E, bl int32
	var aA, h, bm, aB, aC, bn, aD, p, aE, bo, bp, aF, aG, aH, aI, bq int32
	var aJ, F, aK, G, aL, aM, aN, H, br, aO, i, bs, aP, aQ, I, b int32
	var d, f, j, bt, aR, J, K, aS, aT, aU, L, N, O, aV, aW, aX int32
	var bu, aY, aZ, bv, bw, a0 int32
	_, _, _, _ = a7, a8, bm, bs
	q = l0 + 4
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = l0 + 8
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(a1) <= uint32(P) {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	S = *(*int32)(unsafe.Add(a, _consts[23]))
	T = l0 + 20
	k = P
	U = R & 31
	l = int32(uint32(R) >> 5)
p:
	if uint32(k) < uint32(S) {
		V = k
		goto q
	}
	a2 = base.I32_rem_u_s(k, S)
	V = a2
q:
	c = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[24])))
	if c == 0 {
		goto a
	}
	W = c + 32
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(X) <= uint32(l) {
		goto a
	}
	e = c + 68
	r = l << 5
	Y = U
	s = l
	Z = X
	t = 0
r:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+100)))
	aa = *(*int32)(unsafe.Add(a, uint32(a3+s<<2)))
	if aa == 0 {
		z = Z
		A = t
		goto d
	}
	if t&1 != 0 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[25]))
	if a4 != 0 {
		goto s
	}
	Fn2216(m, 20205924)
	a = m.M
s:
	ab = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[26]))
	if a5 == ab {
		n = ab
		goto f
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if a6 != 1 {
		goto t
	}
	ac = 10000
	u = 0
u:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v != 0 {
		goto v
	}
	ad = 1
w:
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if v == 0 {
		goto e
	}
	ae = u + -1
	if uint32(u) < 2 {
		goto x
	}
	a7 = Fn12314(m)
	a = m.M
y:
	if uint32(ae) < 100 {
		goto z
	}
	af = 100
A:
	ag = ac + -1
	if ag != 0 {
		ac = ag
		u = af
		goto u
	}
	Fn2215(m, 21, 17058115, 0)
	a = m.M
e:
	n = 1
f:
	o = Y
B:
	if int32(uint32(aa)>>(uint(o)%32))&1 == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	g = r + o
	aj = 0
	ba = *(*int32)(unsafe.Add(a, uint32(c+100)))
	ak = int32(uint32(g) >> 5)
	al = ba + ak<<2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = am & base.I32_rotl(int32(-2), g)
	an = int32(1) << (uint(g) % 32)
	if am&an == aj {
		aq = aj
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ao = bb + g<<22
	bc = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	if bc == x {
		goto C
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+100)))
	ap = bd + ak<<2
	be = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = int32(int64(be) | int64(an))
	y = 0
D:
	if y == 0 {
		goto g
	}
	if n == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
E:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = g + 1
	return y
c:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
	if bj != 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if bk != 1 {
		goto F
	}
	av = au + 12
	C = 0
	aw = 10000
G:
	D = *(*int32)(unsafe.Add(a, uint32(av)))
	if D != 0 {
		goto H
	}
	ax = 1
I:
	*(*int32)(unsafe.Add(a, uint32(av))) = ax
	if D == 0 {
		goto J
	}
	ay = C + -1
	if uint32(C) < 2 {
		goto K
	}
	az = Fn12373(m)
	a = m.M
	if az != 0 {
		goto L
	}
j:
	if uint32(ay) < 100 {
		goto M
	}
	aB = 100
N:
	aC = aw + -1
	if aC != 0 {
		C = aB
		aw = aC
		goto G
	}
	Fn2215(m, 21, 17058115, 0)
	a = m.M
J:
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+21))) = uint8(bn)
i:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aG != 0 {
		goto O
	}
	return 0
a:
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	B = bh + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	at = 0
	bi = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(B) < uint32(bi) {
		k = B
		U = at
		l = at
		goto p
	}
	goto c
P:
	if A&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto a
d:
	as = s + 1
	if uint32(as) < uint32(z) {
		r = r + 32
		Y = 0
		s = as
		Z = z
		t = A
		goto r
	}
	goto P
t:
	ah = 1
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w != 0 {
		goto Q
	}
	ai = ah
R:
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if w == 0 {
		n = ah
		goto f
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if a9 != 1 {
		goto a
	}
	Fn2215(m, 21, 16896353, 0)
	a = m.M
	goto a
v:
	ad = v
	goto w
x:
	a8 = Fn12334(m, 0)
	a = m.M
	goto y
z:
	af = ae
	goto A
Q:
	ai = w
	goto R
S:
	bg = *(*int32)(unsafe.Add(a, uint32(W)))
	z = bg
	A = n
	goto d
g:
	ar = o + 1
	if ar != 32 {
		o = ar
		goto B
	}
	goto S
h:
	y = aq
	goto D
C:
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bf + -1
	aq = ao
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(a0+8))) = 0
	return b
l:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu + aY
	aZ = d + 4
	bv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bv + aY
	bw = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	a0 = bw
	goto k
b:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = N
	aV = L
	aW = O
	goto l
m:
	return aU
F:
	aD = au + 12
	p = *(*int32)(unsafe.Add(a, uint32(aD)))
	if p != 0 {
		goto T
	}
	aE = 1
U:
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	bo = base.B2i32(p == 0)
	*(*uint8)(unsafe.Add(a, uint32(l0+21))) = uint8(bo)
	if p == 0 {
		goto i
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if bp != 1 {
		aU = 0
		goto m
	}
	aF = 0
	Fn2215(m, 21, 16896451, aF)
	a = m.M
	return aF
H:
	ax = D
	goto I
K:
	E = 0
	bl = m.G0
	aA = 16
	h = bl - aA
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(E)
	bm = Fn12325(m, 20130276, E, h, E)
	a = m.M
	m.G0 = h + aA
	goto j
L:
	*(*int32)(unsafe.Add(a, _consts[8])) = az
	goto j
M:
	aB = ay
	goto N
T:
	aE = p
	goto U
O:
	aH = l0 + 16
	aI = aG
V:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI + -1
	bq = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = bq + 8
	F = 0
	aK = 10000
W:
	G = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if G != 0 {
		goto X
	}
	aL = 1
Y:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL
	if G == 0 {
		goto Z
	}
	aM = F + -1
	if uint32(F) < 2 {
		goto aa
	}
	aN = Fn12373(m)
	a = m.M
	if aN != 0 {
		goto ab
	}
n:
	if uint32(aM) < 100 {
		goto ac
	}
	aP = 100
ad:
	aQ = aK + -1
	if aQ != 0 {
		F = aP
		aK = aQ
		goto W
	}
	Fn2215(m, 21, 17058115, 0)
	a = m.M
Z:
	I = *(*int32)(unsafe.Add(a, uint32(aH)))
	b = *(*int32)(unsafe.Add(a, uint32(I+16)))
	if b == 0 {
		a0 = I
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+28)))
	f = *(*int32)(unsafe.Add(a, uint32(b+96)))
	j = *(*int32)(unsafe.Add(a, uint32(b+100)))
	if f|j != 0 {
		goto ae
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if bt != b {
		goto af
	}
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aR
	L = b + 100
	N = aR
	O = b + 96
	goto b
ag:
	aU = aS
	goto m
X:
	aL = G
	goto Y
aa:
	H = 0
	br = m.G0
	aO = 16
	i = br - aO
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(H)
	bs = Fn12325(m, 20130276, H, i, H)
	a = m.M
	m.G0 = i + aO
	goto n
ab:
	*(*int32)(unsafe.Add(a, _consts[8])) = aN
	goto n
ac:
	aP = aM
	goto ad
af:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(I+8))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aT != 0 {
		aI = aT
		goto V
	}
	goto ag
ae:
	J = b + 100
	K = b + 96
	if j != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d+16))) = f
	if f == 0 {
		L = J
		N = 0
		O = K
		goto b
	}
o:
	*(*int32)(unsafe.Add(a, uint32(f+100))) = j
	aV = J
	aW = K
	goto l
ah:
	*(*int32)(unsafe.Add(a, uint32(j+96))) = f
	if f == 0 {
		L = J
		N = j
		O = K
		goto b
	}
	goto o
	goto o
}
func Fn2260(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aW, b, aX, aY, aZ, a0, a1, a2, a3, C, a4, ac, ad, ae, a5, a6 int32
	var a7, a8, af, t, a9, ba, bb, bc, H, bd, I, ag, be, bf, bg, bh int32
	var ah, ai, bi, g, c, j, d, J, p, k, bj, u, bk, aj, ak, al int32
	var am, an, v, K, L, bl, ao, ap, w, N, aq, O, e, x, ar, as int32
	var f, P, at, bm, Q, bn, y, D, bo, au, bp, av, R, z, S, E int32
	var T, A, U, aw, ax, bq, ay, az, V, W, aA, aB, aC, br, X, Y int32
	var Z, aD, bs, bt, bu, bv, bw, bx, by, F, bz, aE, aF, aG, bA, bB int32
	var bC, bD, aH, B, bE, bF, bG, aI, q, h, l, r, n, aJ, aa, bH int32
	var o int32
	var aK, aL, aM, bI, bJ, bK, bL, bM, G, aN, i, ab, aO, aP, bN, aQ int64
	var aR, aS, bO, bP, bQ, bR, bS, aT, aU, aV, s int64
	_, _, _, _, _, _, _, _, _ = aZ, a7, a9, bd, bf, bm, bt, bC, bE
	aW = m.G0
	b = aW - 16
	m.G0 = b
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if (aX^-1)&1 != 0 {
		o = b
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[28]))
	if aY != 0 {
		goto e
	}
	Fn2216(m, 20205644)
	a = m.M
e:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[29]))
	a1 = *(*int32)(unsafe.Add(a, _consts[30]))
	if a1 != 0 {
		goto f
	}
	Fn2216(m, 20205824)
	a = m.M
f:
	a2 = *(*int32)(unsafe.Add(a, _consts[31]))
	if a2*a0 < 1 {
		o = b
		goto a
	}
	a3 = m.G0
	C = a3 - 16
	m.G0 = C
	a4 = *(*int32)(unsafe.Add(a, _consts[32]))
	ac = Fn12342(m, a4, 1, C+8)
	a = m.M
	if ac == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = ac
	ae = -1
h:
	m.G0 = C + 16
	if ae != 0 {
		goto i
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a6 = base.I32_div_s(a5, int32(1000000))
	G = bJ*1000 + base.I64_extend_i32_s(a6)
j:
	if l0 != 0 {
		goto k
	}
	aN = *(*int64)(unsafe.Add(a, _consts[33]))
	if aN == 0 {
		o = b
		goto a
	}
	if G < aN {
		o = b
		goto a
	}
k:
	bc = 0
	H = *(*int32)(unsafe.Add(a, _consts[23]))
	if H == bc {
		o = b
		goto a
	}
	bd = 0
	I = *(*int32)(unsafe.Add(a, _consts[34]))
	if I != 0 {
		goto l
	}
	ag = 1
m:
	*(*int32)(unsafe.Add(a, _consts[34])) = ag
	if I != 0 {
		o = b
		goto a
	}
	be = *(*int32)(unsafe.Add(a, _consts[28]))
	if be != 0 {
		goto n
	}
	Fn2216(m, 20205644)
	a = m.M
n:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[29]))
	bh = *(*int32)(unsafe.Add(a, _consts[30]))
	if bh != 0 {
		goto o
	}
	Fn2216(m, 20205824)
	a = m.M
o:
	if l1 != 0 {
		goto p
	}
	ah = 2
q:
	ai = 0
	bi = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, _consts[33])) = G + base.I64_extend_i32_s(bi*bg)
	g = l0
	c = b
	i = G
	j = H
	d = ah
	J = ai
	p = ai
r:
	k = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[24])))
	if k == 0 {
		q = g
		h = c
		s = i
		l = j
		r = d
		n = p
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if bj != 0 {
		q = g
		h = c
		s = i
		l = j
		r = d
		n = p
		goto b
	}
	u = k + 80
	ab = *(*int64)(unsafe.Add(a, uint32(u)))
	if g != 0 {
		goto s
	}
	if ab == 0 {
		q = g
		h = c
		s = i
		l = j
		r = d
		n = p
		goto b
	}
	if i < ab {
		aI = d
		goto t
	}
s:
	aO = *(*int64)(unsafe.Add(a, uint32(u)))
	if aO == ab {
		goto u
	}
	aP = aO
v:
	*(*int64)(unsafe.Add(a, uint32(u))) = aP
	bk = 0
	bN = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, _consts[35])) = bN + 1
	aj = k + 32
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == bk {
		q = g
		h = c
		s = i
		l = j
		r = d
		n = p
		goto b
	}
	al = 0
	am = k + 96
	an = ak
	v = al
	K = 1
	L = al
w:
	bl = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = v << 2
	ap = *(*int32)(unsafe.Add(a, uint32(bl+ao)))
	if ap == 0 {
		X = an
		Y = K
		Z = L
		goto x
	}
	w = k + 104 + v&134217727<<2
	N = K
	aq = L
	O = ap
	e = 0
y:
	x = 0
z:
	if int32(uint32(O)>>(uint(e+x)%32))&1 == 0 {
		goto A
	}
	ar = x + 1
	if e+ar != 32 {
		x = ar
		goto z
	}
	as = 32 - e
B:
	f = as
C:
	P = -1
	at = int32(int64(P<<(uint(f)%32))^int64(P)) << (uint(e) % 32)
	bm = base.B2i32(31 < uint32(f))
	if 31 < uint32(f) {
		goto D
	}
	Q = at
E:
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	y = bn
F:
	if y&Q != 0 {
		goto G
	}
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	bo = base.B2i32(D == y)
	if D == y {
		goto H
	}
	au = D
I:
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if bo == 0 {
		y = D
		goto F
	}
	bp = *(*int32)(unsafe.Add(a, uint32(am)))
	av = *(*int32)(unsafe.Add(a, uint32(bp+ao)))
	R = f + e
	if uint32(R) <= uint32(e) {
		ax = 0
		goto J
	}
	z = e
	S = 0
K:
	E = 0
L:
	if int32(uint32(av)>>(uint(z+E)%32))&1 == 0 {
		A = E
		goto M
	}
	T = E + 1
	if uint32(z+T) < uint32(R) {
		E = T
		goto L
	}
	A = T
M:
	if A == 0 {
		U = S
		goto N
	}
	Fn2261(m, k, z+v<<5, A)
	a = m.M
	U = base.B2i32(A == f) | S
N:
	aw = z + A + 1
	if uint32(aw) < uint32(R) {
		z = aw
		S = U
		goto K
	}
	ax = U & N
J:
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 31 < uint32(f) {
		goto O
	}
	ay = int32(int64(at) ^ int64(int32(-1)))
P:
	*(*int32)(unsafe.Add(a, uint32(w))) = bq & ay
	V = ax
	W = 1
	aA = av
	aB = f
Q:
	aC = e + aB + 1
	if uint32(aC) < 32 {
		N = V
		aq = W
		O = aA
		e = aC
		goto y
	}
	br = *(*int32)(unsafe.Add(a, uint32(aj)))
	X = br
	Y = V
	Z = W
x:
	aD = v + 1
	if uint32(aD) < uint32(X) {
		an = X
		v = aD
		K = Y
		L = Z
		goto w
	}
	if Y&1 != 0 {
		goto R
	}
	bs = *(*int32)(unsafe.Add(a, _consts[28]))
	if bs != 0 {
		goto S
	}
	Fn2216(m, 20205644)
	a = m.M
S:
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[29]))
	bv = *(*int32)(unsafe.Add(a, _consts[30]))
	if bv != 0 {
		goto T
	}
	Fn2216(m, 20205824)
	a = m.M
T:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[31]))
	by = m.G0
	F = by - 16
	m.G0 = F
	bz = *(*int32)(unsafe.Add(a, _consts[32]))
	aE = Fn12342(m, bz, 1, F+8)
	a = m.M
	if aE == bw {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = aE
	aG = -1
V:
	m.G0 = F + 16
	if aG != 0 {
		goto W
	}
	bP = *(*int64)(unsafe.Add(a, uint32(c)))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = base.I32_div_s(bA, int32(1000000))
	aT = bP*1000 + base.I64_extend_i32_s(bB)
X:
	aU = *(*int64)(unsafe.Add(a, uint32(u)))
	if aU == 0 {
		goto Y
	}
	aV = aU
Z:
	*(*int64)(unsafe.Add(a, uint32(u))) = aV
R:
	if Z&1 == 0 {
		q = g
		h = c
		s = i
		l = j
		r = d
		n = p
		goto b
	}
	if uint32(d) < 2 {
		aa = c
		goto c
	}
	aI = d + -1
t:
	q = g
	h = c
	s = i
	l = j
	r = aI
	n = 1
b:
	aJ = J + 1
	if aJ != l {
		g = q
		c = h
		i = s
		j = l
		d = r
		J = aJ
		p = n
		goto r
	}
	if n&1 != 0 {
		aa = h
		goto c
	}
	*(*int64)(unsafe.Add(a, _consts[33])) = 0
	aa = h
c:
	bH = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = bH
	o = aa
a:
	m.G0 = o + 16
	return
i:
	a7 = 0
	a8 = m.G0
	af = 16
	t = a8 - af
	m.G0 = t
	a9 = Fn12324(m, 20130272, t)
	a = m.M
	bK = *(*int64)(unsafe.Add(a, _consts[36]))
	bL = *(*int64)(unsafe.Add(a, uint32(t)))
	ba = *(*int32)(unsafe.Add(a, _consts[37]))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+8))
	m.G0 = t + af
	bM = base.I64_div_s(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(bL-bK), float64(1e+09)), base.F64_convert_i32_s(ba)), base.F64_convert_i32_s(bb))), int64(1000000))
	G = bM
	goto j
g:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	aK = *(*int64)(unsafe.Add(a, uint32(C)+8))
	aL = 1000000000
	aM = base.I64_div_u_s(aK, aL)
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	bI = aK - aM*aL
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(bI)
	ae = ad
	goto h
l:
	ag = I
	goto m
p:
	ah = H
	goto q
u:
	aP = 0
	goto v
d:
	V = N
	W = aq
	aA = O
	aB = 0
	goto Q
A:
	if x == 0 {
		goto d
	}
	as = x
	goto B
D:
	Q = P
	goto E
G:
	az = f + -1
	if az != 0 {
		f = az
		goto C
	}
	goto d
H:
	au = y | Q
	goto I
O:
	ay = 0
	goto P
W:
	bC = 0
	bD = m.G0
	aH = 16
	B = bD - aH
	m.G0 = B
	bE = Fn12324(m, 20130272, B)
	a = m.M
	bQ = *(*int64)(unsafe.Add(a, _consts[36]))
	bR = *(*int64)(unsafe.Add(a, uint32(B)))
	bF = *(*int32)(unsafe.Add(a, _consts[37]))
	bG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	m.G0 = B + aH
	bS = base.I64_div_s(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(bR-bQ), float64(1e+09)), base.F64_convert_i32_s(bF)), base.F64_convert_i32_s(bG))), int64(1000000))
	aT = bS
	goto X
U:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF
	aQ = *(*int64)(unsafe.Add(a, uint32(F)+8))
	aR = 1000000000
	aS = base.I64_div_u_s(aQ, aR)
	*(*int64)(unsafe.Add(a, uint32(c))) = aS
	bO = aQ - aS*aR
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(bO)
	aG = aF
	goto V
Y:
	aV = aT + base.I64_extend_i32_s(bx*bu)
	goto Z
}
func Fn2261(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a6, Y, c, f, e, Z, b, aa, ab, a7, w, ac, x, y, z, o int32
	var p, ad, A, ae, af, ag, ah, B, ai, a8, aj, ak, C, D, al, i int32
	var am, an, a9, ba, bb, bc, ao, ap, aq, E, q, bd, ar, as, at, au int32
	var av, r, be, aw, bf, bg, bh, bi, bj, bk, bl, bm, bn, ax, ay, F int32
	var az, aA, bo, aB, G, aC, aD, bp, g, aE, bq, br, bs, bt, aF, bu int32
	var bv, bw, bx, aG, aH, H, aI, d, I, n, aJ, by, aK, aL, J, K int32
	var bz, L, aM, N, O, h, aN, j, aO, aP, P, aQ, aR, Q, aS, k int32
	var aT, aU, aV, s, aW, bA, bB, R, bC, S, aX, aY, T, aZ, a0, U int32
	var a1, l, a2, a3, a4, t, bD, V, bE, W, X, a5, bF int32
	var bG, bH, bI, bJ, bK, bL, u, v int64
	_ = bj
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	Y = 22
	c = a6 + l1<<(uint(Y)%32)
	f = int32(uint32(l1) >> 5)
	e = l2 << (uint(Y) % 32)
	Z = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	b = l1 & 31
	aa = b + l2
	if 32 < uint32(aa) {
		goto m
	}
	if uint32(l2) <= 31 {
		goto n
	}
	r = -1
e:
	be = *(*int32)(unsafe.Add(a, uint32(Z+f<<2)))
	if be&r != r {
		goto d
	}
f:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[28]))
	if bg != 0 {
		goto o
	}
	Fn2216(m, 20205644)
	a = m.M
o:
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[29]))
	if bi < bh {
		g = bf
		goto a
	}
	bj = 0
	bG = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, _consts[38])) = bG + 1
	bH = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, _consts[39])) = bH + base.I64_extend_i32_u(e)
	bk = *(*int32)(unsafe.Add(a, _consts[40]))
	if bk != 0 {
		goto p
	}
	Fn2216(m, 20205444)
	a = m.M
p:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[41]))
	if bm == bl {
		goto g
	}
	bn = Fn2247(m)
	a = m.M
	if bn != 0 {
		goto g
	}
	ax = 1
	if c == 0 {
		g = ax
		goto a
	}
	if e == 0 {
		g = ax
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if ay != 0 {
		goto q
	}
	F = -4096
r:
	if ay != 0 {
		goto s
	}
	az = 4096
t:
	aE = base.B2i32(F&(c+e)-(c+az+-1)&F < 1)
u:
	d = aE
b:
	I = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if 32 < uint32(aa) {
		goto v
	}
	if 31 < uint32(l2) {
		goto w
	}
	n = -1
	aJ = I + f<<2
	by = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if l2 != 0 {
		goto x
	}
	aK = n
y:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = by & aK
	if d == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if l2 == 0 {
		W = aL
		X = n
		goto h
	}
	J = -1
	W = aL
	X = int32(int64(int32(int64(J<<(uint(l2)%32))^int64(J))<<(uint(b)%32)) ^ int64(J))
h:
	a5 = W + f<<2
	bF = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = bF & X
c:
	return
d:
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[28]))
	if br != 0 {
		goto z
	}
	Fn2216(m, 20205644)
	a = m.M
z:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[29]))
	if bt < bs {
		d = bq
		goto b
	}
	aF = 0
	bK = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, _consts[38])) = bK + 1
	bL = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, _consts[39])) = bL + base.I64_extend_i32_u(e)
	bu = *(*int32)(unsafe.Add(a, _consts[40]))
	if bu != 0 {
		goto A
	}
	Fn2216(m, 20205444)
	a = m.M
A:
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[41]))
	if bw == bv {
		d = aF
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if (bx^-1)&1 != 0 {
		d = aF
		goto b
	}
	aG = 1
	if e == 0 {
		d = aG
		goto b
	}
	if c == 0 {
		d = aG
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if aH != 0 {
		goto B
	}
	H = -4096
C:
	if aH != 0 {
		goto D
	}
	aI = 4096
E:
	d = base.B2i32(H&(c+e)-(c+aI+-1)&H < 1)
	goto b
i:
	if aw&1 == 0 {
		goto d
	}
	goto f
F:
	av = -1
	r = int32(int64(av<<(uint(l2)%32))^int64(av)) << (uint(b) % 32)
	goto e
m:
	ab = Z + f<<2
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	w = -1
	ac = 32 - b
	if b != 0 {
		goto G
	}
	x = w
H:
	y = base.B2i32(a7&x == x)
	z = ab + 4
	o = l2 - ac
	p = int32(uint32(o) >> 5)
	if p == 0 {
		E = z
		q = y
		goto j
	}
	ad = p & 3
	if ad == 0 {
		C = z
		D = y
		al = p
		goto I
	}
	A = z
	ae = y
	af = p
	ag = ad
J:
	ah = A + 4
	B = -1
	ai = af + B
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	aj = base.B2i32(a8 == B) & ae
	ak = ag + B
	if ak != 0 {
		A = ah
		ae = aj
		af = ai
		ag = ak
		goto J
	}
	C = ah
	D = aj
	al = ai
I:
	if uint32(o) < 128 {
		E = C
		q = D
		goto j
	}
	i = C
	am = D
	an = al
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	ba = *(*int32)(unsafe.Add(a, uint32(i+8)))
	bb = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = base.B2i32(a9&ba&bb&bc == -1) & am
	ap = i + 16
	aq = an + -4
	if aq != 0 {
		i = ap
		am = ao
		an = aq
		goto K
	}
	E = ap
	q = ao
j:
	if o&31 == 0 {
		aw = q
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	ar = -1
	as = int32(int64(ar<<(uint(o)%32)) ^ int64(ar))
	at = bd & as
	au = base.B2i32(at == as) & q
	if at == 0 {
		aw = au
		goto i
	}
	if au != 0 {
		goto f
	}
	goto d
n:
	if l2 != 0 {
		goto F
	}
	r = 0
	goto e
G:
	x = int32(int64(w<<(uint(ac)%32))^int64(w)) << (uint(b) % 32)
	goto H
a:
	aE = g
	goto u
g:
	aA = 0
	if c == 0 {
		g = aA
		goto a
	}
	if e == 0 {
		g = aA
		goto a
	}
	bo = 0
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if aB != 0 {
		goto L
	}
	G = -4096
M:
	if aB != 0 {
		goto N
	}
	aC = 4096
O:
	aD = G&(c+e) - (c+aC+-1)&G
	if aD < 1 {
		g = bo
		goto a
	}
	bp = 0
	bI = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, _consts[43])) = bI + base.I64_extend_i32_u(aD)
	bJ = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, _consts[44])) = bJ + 1
	g = bp
	goto a
q:
	F = -65536
	goto r
s:
	az = 65536
	goto t
L:
	G = -65536
	goto M
N:
	aC = 65536
	goto O
B:
	H = -65536
	goto C
D:
	aI = 65536
	goto E
w:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(I+f<<2))) = V
	if d == V {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	W = bE
	X = V
	goto h
v:
	K = I + f<<2
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	L = -1
	aM = 32 - b
	if b != 0 {
		goto P
	}
	N = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(K))) = bz & N
	O = K + 4
	h = l2 - aM
	aN = h & 31
	j = int32(uint32(h) >> 5)
	if j == 0 {
		s = O
		goto k
	}
	aO = j & 7
	if aO != 0 {
		goto R
	}
	Q = O
	aS = j
S:
	if uint32(h) < 256 {
		s = Q
		goto k
	}
	k = Q
	aT = aS
T:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = u
	*(*int64)(unsafe.Add(a, uint32(k+8))) = u
	*(*int64)(unsafe.Add(a, uint32(k+16))) = u
	*(*int64)(unsafe.Add(a, uint32(k+24))) = u
	aU = k + 32
	aV = aT + -8
	if aV != 0 {
		k = aU
		aT = aV
		goto T
	}
	s = aU
k:
	aW = int32(-1) << (uint(h) % 32)
	if aN == 0 {
		goto U
	}
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bA & aW
U:
	if d == 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	R = bB + f<<2
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bC & N
	S = R + 4
	if j == 0 {
		t = S
		goto l
	}
	aX = j & 7
	if aX == 0 {
		U = S
		a1 = j
		goto V
	}
	aY = aX
	T = S
W:
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	aZ = T + 4
	a0 = aY + -1
	if a0 != 0 {
		aY = a0
		T = aZ
		goto W
	}
	U = aZ
	a1 = int32(uint32(h)>>5) & 134217720
V:
	if uint32(h) < 256 {
		t = U
		goto l
	}
	l = U
	a2 = a1
X:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = v
	*(*int64)(unsafe.Add(a, uint32(l+8))) = v
	*(*int64)(unsafe.Add(a, uint32(l+16))) = v
	*(*int64)(unsafe.Add(a, uint32(l+24))) = v
	a3 = l + 32
	a4 = a2 + -8
	if a4 != 0 {
		l = a3
		a2 = a4
		goto X
	}
	t = a3
l:
	if aN == 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bD & aW
	return
x:
	aK = int32(int64(int32(int64(n<<(uint(l2)%32))^int64(n))<<(uint(b)%32)) ^ int64(n))
	goto y
P:
	N = int32(int64(int32(int64(L<<(uint(aM)%32))^int64(L))<<(uint(b)%32)) ^ int64(L))
	goto Q
R:
	aP = aO
	P = O
Y:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	aQ = P + 4
	aR = aP + -1
	if aR != 0 {
		aP = aR
		P = aQ
		goto Y
	}
	Q = aQ
	aS = int32(uint32(h)>>5) & 134217720
	goto S
}
func Fn2684(m *base.Module, l0 int32) {
	a := m.M
	var at, b, v, au, av, aw, p, q, r, w, ax, ay, x, s, y, z int32
	var A, B, C, t, az, D, E, F, G, aA, H, aB, I, aC, aD, J int32
	var aE, aF, K, aG, aH, aI, L, c, N, O, d, P, Q, e, R, S int32
	var f, T, U, g, V, W, h, X, Y, aJ, aK, aL, Z, u, aa, ab int32
	var aM, ac, ad, i, ae, af, ag, j, ah, ai, aj, aN, k, ak, al, l int32
	var am, an, n, ao, ap, aq, o, ar, as, aO, aP, aQ int32
	at = m.G0
	b = at - 16
	m.G0 = b
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+204))))
	if v == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < au {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
p:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	p = v
	q = av
	r = aw + 5692
q:
	if p&1 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if w == 0 {
		goto l
	}
	ax = m.T0[w].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if !(-1 < ax) {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
		*(*int32)(unsafe.Add(a, uint32(b))) = q
		ay = m.G0
		x = 16
		s = ay - x
		m.G0 = s
		*(*int32)(unsafe.Add(a, uint32(s)+12)) = b
		Fn4120(m, 16981885, b, 0)
		a = m.M
		m.G0 = s + x
	}
l:
	y = 1
	z = int32(uint32(p) >> (uint(y) % 32))
	if z != 0 {
		p = z
		q = q + y
		r = r + 4
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < A {
		goto m
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	if B != 0 {
		goto m
	}
o:
	C = -4
	t = l0 + C
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	D = az & C
	E = l0 + -8
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F
	G = F + 4
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aA&3 | D
	H = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = H
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	I = aB + 3824
	aC = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aC + -1
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aD & 1
	J = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	if J == H {
		goto b
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[4]))
	K = aF + 88
	aG = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aE
	Fn2681(m, l0, J)
	a = m.M
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	L = aI + 88
	c = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aG
	if c == aH {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	Fn3367(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	if d == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	if e == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	if f == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if g == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto f
	}
	Fn2144(m, g)
	a = m.M
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0+176)))
	if h == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto g
	}
	Fn2144(m, h)
	a = m.M
g:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if aJ&2 == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	Z = aL + -1
	u = aK + Z*28
	aa = u + 91548
	if 10 < uint32(Z) {
		goto s
	}
	ab = u + 97240
t:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[45])))
	if aM == l0 {
		goto u
	}
	ac = ab
v:
	ad = ac + 20
	i = *(*int32)(unsafe.Add(a, uint32(ad)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af == 0 {
		aj = i
		goto n
	}
a:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	Fn2365(m, aN)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(l0+432)))
	if k == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto h
	}
	Fn2144(m, k)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0+440)))
	if l == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto i
	}
	Fn2144(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0+436)))
	if n == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto j
	}
	Fn2144(m, n)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	if aq != 0 {
		Fn1777(m, aq)
		a = m.M
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if o == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto k
	}
	Fn2144(m, o)
	a = m.M
k:
	aO = *(*int32)(unsafe.Add(a, uint32(l0+452)))
	Fn2365(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+456))) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+160)))
	m.T0[aQ].(func(*base.Module, int32))(m, l0)
	a = m.M
m:
	m.G0 = b + 16
	return
n:
	Fn2144(m, aj)
	a = m.M
	goto a
r:
	ag = l0 + 180
	j = *(*int32)(unsafe.Add(a, uint32(ag)))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto a
	}
	aj = j
	goto n
s:
	ab = aa
	goto t
u:
	ac = aa
	goto v
}
func Fn3057(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, ad, ae, af, I, ag, ah, ai, J, o, u, v, w, h, aN, c int32
	var aO, aj, ak, aP, aQ, aR, aS, aT, aU, d, x, al, am, aV, an, aW int32
	var ao, K, y, i, aX, g, p, ap, aY, aZ, a0, a1, aq, ar, as, L int32
	var N, O, a2, a3, a4, a5, P, z, A, Q, q, B, r, R, C, at int32
	var au, S, D, av, aw, T, ax, s, j, ay, U, az, aA, aB, V, t int32
	var E, F, G, k, a6, a7, a8, e, a9, aC, aD, ba, bb, W, bc, bd int32
	var be, bf, b, X, aE, aF, bg, aG, aH, bh, Y, l, n, bi, aI, bj int32
	var aJ, bk, bl, aK, Z, aa, aL, ab, ac, bm, aM, H int32
	switch l1 {
	case 0:
		H = 20275416
		goto d
	case 1:
		goto j
	default:
	}
	ao = 1
	K = l1 << (uint(ao) % 32)
	y = l0 + K
	i = l0 + l1&2147483644<<(uint(ao)%32)
	aX = base.B2i32(uint32(i) <= uint32(l0))
	if aX == 0 {
		goto k
	}
	q = l0
	B = -128
	r = 127
e:
	if uint32(y) <= uint32(q) {
		s = r
		goto c
	}
	R = q
	C = B
	at = r
l:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if C&au == 0 {
		aw = C
		T = at
		goto m
	}
	S = C
n:
	if S != -128 {
		goto o
	}
	D = -256
	av = 255
p:
	if D&au != 0 {
		S = D
		goto n
	}
	aw = D
	T = av
m:
	ax = R + 2
	if uint32(y) <= uint32(ax) {
		s = T
		goto c
	}
	R = ax
	C = aw
	at = T
	goto l
d:
	return H
j:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if 255 < uint32(f) {
		goto q
	}
	if uint32(f) < 128 {
		goto r
	}
	ad = f<<5 + 20301252
s:
	return ad
q:
	ae = 1
	if 128 <= uint32(f) {
		goto t
	}
	af = 1
	o = 20
	u = af
	v = 0
	w = 64
	h = af
f:
	if uint32(ae) < uint32(int32(uint32(o^2147483647)>>(uint(base.I32_ctz(h))%32))) {
		goto u
	}
	aN = Fn4137(m)
	a = m.M
	d = aN
b:
	if d != 0 {
		goto v
	}
	return 0
r:
	ad = f*24 + 20302276
	goto s
v:
	x = *(*int32)(unsafe.Add(a, uint32(d+16)))
	al = x & 32
	if x&28 != 8 {
		goto w
	}
	if al == 0 {
		goto x
	}
	if x&64 != 0 {
		goto y
	}
	am = 28
z:
	*(*uint16)(unsafe.Add(a, uint32(d+am))) = uint16(f)
	return d
A:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aU, 16786321)
	a = m.M
	d = aT
	goto b
t:
	I = 28
	if !(256 <= uint32(f)) {
		ag = 1
		ah = 0
		o = I
		u = ag
		v = ah
		w = ah
		h = ag
		goto f
	}
	if !(65536 <= uint32(f)) {
		ai = 0
		o = I
		u = ai
		v = 1
		w = ai
		h = 2
		goto f
	}
	if 1114112 <= uint32(f) {
		goto A
	}
	J = 0
	o = I
	u = J
	v = J
	w = J
	h = 4
	goto f
u:
	c = Fn2372(m, o+h*2)
	a = m.M
	if c == 0 {
		aO = Fn4137(m)
		a = m.M
		d = aO
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20225472
	aj = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741823 < aj {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = aj + 1
B:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ae
	ak = c + 16
	aP = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aP&-256 | h<<2 | w | 32
	if !(127 < uint32(f)) {
		aQ = 0
		*(*uint8)(unsafe.Add(a, uint32(c+21))) = uint8(aQ)
		d = c
		goto b
	}
	if u != 0 {
		aR = 0
		*(*uint8)(unsafe.Add(a, uint32(c+29))) = uint8(aR)
		*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
		d = c
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
	if v != 0 {
		aS = 0
		*(*uint16)(unsafe.Add(a, uint32(c+30))) = uint16(aS)
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 0
	d = c
	goto b
w:
	if al == 0 {
		goto C
	}
	if x&64 != 0 {
		goto D
	}
	an = 28
E:
	*(*int32)(unsafe.Add(a, uint32(d+an))) = f
	return d
x:
	aV = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*uint16)(unsafe.Add(a, uint32(aV))) = uint16(f)
	return d
y:
	am = 20
	goto z
C:
	aW = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = f
	return d
D:
	an = 20
	goto E
c:
	j = s & 65535
	if l1 != 0 {
		goto F
	}
	b = 20275416
a:
	if b != 0 {
		goto G
	}
	return 0
h:
	s = 65535
	goto c
k:
	g = l0
	p = -128
	ap = 127
H:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(g+4))))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(g+6))))
	aq = aY | aZ | a0 | a1
	if aq&p&65535 == 0 {
		P = g
		z = p
		A = ap
		goto i
	}
	if p == -128 {
		goto I
	}
	if p == -256 {
		goto h
	}
	ar = 65535
	as = -65536
	L = g + 8
	if uint32(i) <= uint32(L) {
		q = L
		B = as
		r = ar
		goto e
	}
	P = L
	z = as
	A = ar
i:
	Q = P + 8
	if uint32(Q) < uint32(i) {
		g = Q
		p = z
		ap = A
		goto H
	}
	q = Q
	B = z
	r = A
	goto e
I:
	N = 65535
	if 256 <= uint32(aq&N) {
		s = N
		goto c
	}
	O = g + 8
	if !(uint32(O) < uint32(i)) {
		q = O
		B = -256
		r = 255
		goto e
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(g+10))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(g+8))))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(g+12))))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(g+14))))
	if 256 <= uint32(a2|a3|a4|a5) {
		s = N
		goto c
	}
	P = O
	z = -256
	A = 255
	goto i
o:
	if S == -256 {
		goto h
	}
	D = -65536
	av = 65535
	goto p
G:
	X = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aE = X & 32
	if uint32(j) < 256 {
		goto J
	}
	if aE == 0 {
		goto K
	}
	if X&64 != 0 {
		goto L
	}
	aF = 28
M:
	aG = b + aF
N:
	if K == 0 {
		H = b
		goto d
	}
	base.MemoryCopy(m, aG, l0, K)
	return b
F:
	if 128 <= uint32(j) {
		goto O
	}
	ay = 1
	t = 20
	E = ay
	F = 0
	G = 64
	k = ay
g:
	if -1 < l1 {
		goto P
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, a7, 16786371)
	a = m.M
	b = a6
	goto a
Q:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bf, 16786321)
	a = m.M
	b = be
	goto a
O:
	U = 28
	if !(256 <= uint32(j)) {
		az = 1
		aA = 0
		t = U
		E = az
		F = aA
		G = aA
		k = az
		goto g
	}
	if !(65536 <= uint32(j)) {
		aB = 0
		t = U
		E = aB
		F = 1
		G = aB
		k = 2
		goto g
	}
	if 1114112 <= uint32(j) {
		goto Q
	}
	V = 0
	t = U
	E = V
	F = V
	G = V
	k = 4
	goto g
P:
	if !(uint32(l1) < uint32(int32(uint32(t^2147483647)>>(uint(base.I32_ctz(k))%32)))) {
		a8 = Fn4137(m)
		a = m.M
		b = a8
		goto a
	}
	e = Fn2372(m, t+k*(l1+1))
	a = m.M
	if e == 0 {
		a9 = Fn4137(m)
		a = m.M
		b = a9
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20225472
	aC = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741823 < aC {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = aC + 1
R:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l1
	aD = e + 16
	ba = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = ba&-256 | k<<2 | G | 32
	if !(127 < uint32(j)) {
		bb = 0
		*(*uint8)(unsafe.Add(a, uint32(e+20+l1))) = uint8(bb)
		b = e
		goto a
	}
	W = e + 28
	if E != 0 {
		bc = 0
		*(*uint8)(unsafe.Add(a, uint32(W+l1))) = uint8(bc)
		*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
		b = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
	if F != 0 {
		bd = 0
		*(*uint16)(unsafe.Add(a, uint32(W+l1<<1))) = uint16(bd)
		b = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W+l1<<2))) = 0
	b = e
	goto a
J:
	if aE == 0 {
		goto S
	}
	if X&64 != 0 {
		goto T
	}
	aH = 28
U:
	Y = b + aH
V:
	if uint32(i) <= uint32(l0) {
		aa = l0
		aL = Y
		goto W
	}
	l = l0
	n = Y
X:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(bi)
	aI = 2
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l+aI))))
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(bj)
	aJ = 4
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l+aJ))))
	*(*uint8)(unsafe.Add(a, uint32(n+aI))) = uint8(bk)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(bl)
	aK = n + aJ
	Z = l + 8
	if uint32(Z) < uint32(i) {
		l = Z
		n = aK
		goto X
	}
	aa = Z
	aL = aK
W:
	if uint32(y) <= uint32(aa) {
		H = b
		goto d
	}
	ab = aa
	ac = aL
Y:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bm)
	aM = ab + 2
	if uint32(aM) < uint32(y) {
		ab = aM
		ac = ac + 1
		goto Y
	}
	H = b
	goto d
K:
	bg = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aG = bg
	goto N
L:
	aF = 20
	goto M
S:
	bh = *(*int32)(unsafe.Add(a, uint32(b+28)))
	Y = bh
	goto V
T:
	aH = 20
	goto U
}
func Fn3082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, bo, b, f, ak, i, bp, bq, al, br, am, bs, an, ao, bt, bu int32
	var bv, g, bw, ap, aq, bx, by, r, z, bz, d, T, ar, bA, s, A int32
	var t, as, at, au, av, U, j, aw, V, B, ax, ay, az, aA, W, X int32
	var bB, aB, aC, aD, C, Y, Z, bC, aE, aF, aa, h, ab, bD, aG, bE int32
	var aH, bF, aI, bG, aJ, k, D, u, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, bH, aT, aU, bI, aV, bJ, ac, bK, bL, bM, l, E, o, F, ad int32
	var G, v, bN, bO, ae, af, aW, aX, aY, bP, bQ, bR, bS, bT, bU, bV int32
	var aZ, ag, p, w, a0, bW, bX, bY, H, q, n, bZ, b0, a1, a2, a3 int32
	var b1, a4, b2, a5, b3, b4, b5, b6, x, I, J, K, b7, L, a6, a7 int32
	var N, a8, a9, ah, c, ai, ba, bb, b8, bc, b9, ca, bd, be, bf, bg int32
	var cb, O, bh, P, bi, bj, Q, bk, bl, y, R, bm, bn, e int32
	var S int64
	aj = 0
	bo = m.G0
	b = bo - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	f = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	switch l1 {
	case 0:
		e = 20275416
		goto a
	case 1:
		goto u
	default:
	}
	if l1 != 0 {
		goto v
	}
	r = 20275416
d:
	z = r
w:
	if z != 0 {
		goto x
	}
	e = 0
a:
	m.G0 = b + 64
	return e
o:
	if T&32 == 0 {
		goto y
	}
	if T&64 != 0 {
		goto z
	}
	ar = 28
A:
	s = d + ar
B:
	if (s|l0)&3 != 0 {
		goto C
	}
	if uint32(l0+4) <= uint32(f) {
		goto D
	}
	U = s
	j = l0
p:
	if uint32(f) <= uint32(j) {
		W = j
		goto q
	}
	aw = f - j
	V = U
	B = j
	ax = aw
E:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	if ay < 0 {
		W = B
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(ay)
	az = 1
	aA = ax + -1
	if aA != 0 {
		V = V + az
		B = B + az
		ax = aA
		goto E
	}
	W = j + aw
q:
	D = W - l0
F:
	if D == l1 {
		e = d
		goto a
	}
	u = b + 8
	S = 0
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = S
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = S
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = S
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	aK = d + 16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL&64 != 0 {
		aQ = 127
		goto G
	}
	aM = 2
	aN = int32(uint32(aL)>>(uint(aM)%32)) & 7
	if aN == aM {
		goto H
	}
	aO = 1114111
I:
	if aN == 1 {
		goto J
	}
	aP = aO
K:
	aQ = aP
G:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aR&32 == 0 {
		goto L
	}
	if aR&64 != 0 {
		goto M
	}
	aS = 28
N:
	aT = d + aS
O:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aT
	aU = 16
	bI = *(*int32)(unsafe.Add(a, uint32(d+aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aV
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aV
	*(*int32)(unsafe.Add(a, uint32(b+aU))) = int32(uint32(bI)>>2) & 7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ac = bJ + D
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	bK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(bK) <= uint32(ac) {
		goto P
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = ac
	E = bL
	o = bM
	F = 0
Q:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	G = base.I32_extend8_s(ad)
	if G < 0 {
		goto R
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch E + -1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(o+v<<2))) = ad
	ae = l
	af = v
r:
	aW = 1
	aX = ae + aW
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af + aW
	x = aX
	I = E
	J = o
	K = F
f:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(x) < uint32(b7) {
		l = x
		E = I
		o = J
		F = K
		goto Q
	}
P:
	L = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if L == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a7
	if a7 != 0 {
		goto g
	}
	Fn2144(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if N == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a9
	if a9 != 0 {
		goto h
	}
	Fn2144(m, N)
	a = m.M
h:
	ah = b + 8
	c = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if ai != 0 {
		goto U
	}
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto i
	}
	Fn2144(m, c)
	a = m.M
i:
	b8 = Fn3036(m)
	a = m.M
	O = b8
j:
	e = O
	goto a
u:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if -1 < ak {
		goto V
	}
	i = Fn2372(m, 22)
	a = m.M
	if i != 0 {
		goto W
	}
	bp = *(*int32)(unsafe.Add(a, _consts[4]))
	bq = Fn1132(m, bp)
	a = m.M
	z = bq
	goto w
V:
	e = ak*24 + 20302276
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20225472
	al = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = al + 1
X:
	Fn2197(m, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i+8))) = -4294967295
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(i+21))) = uint8(br)
	am = i + 16
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bs&-256 | 100
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	d = i
	T = an
	goto o
v:
	ao = 1
	if !(-1 < l1) {
		bt = 0
		bu = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, bu, 16786371)
		a = m.M
		r = bt
		goto d
	}
	if !(uint32(l1) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(ao))%32)))) {
		bv = Fn4137(m)
		a = m.M
		r = bv
		goto d
	}
	g = Fn2372(m, 20+ao*(l1+1))
	a = m.M
	if g == 0 {
		bw = Fn4137(m)
		a = m.M
		r = bw
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20225472
	ap = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = ap + 1
Y:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = l1
	aq = g + 16
	bx = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bx&-256 | 4 | 64 | 32
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(g+20+l1))) = uint8(by)
	r = g
	goto d
x:
	bz = *(*int32)(unsafe.Add(a, uint32(z+16)))
	d = z
	T = bz
	goto o
y:
	bA = *(*int32)(unsafe.Add(a, uint32(d+28)))
	s = bA
	goto B
z:
	ar = 20
	goto A
C:
	X = f - l0
	if X < 4 {
		h = l0
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = bB & -2139062144
	if aB == 0 {
		goto Z
	}
	k = int32(uint32(base.I32_ctz(aB)+-7) >> 3)
e:
	if k == 0 {
		goto aa
	}
	base.MemoryCopy(m, s, l0, k)
aa:
	D = k
	goto F
D:
	A = s
	t = l0
ab:
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if as&-2139062144 == 0 {
		goto ac
	}
	U = A
	j = t
	goto p
ad:
	U = au
	j = av
	goto p
ac:
	*(*int32)(unsafe.Add(a, uint32(A))) = as
	at = 4
	au = A + at
	av = t + at
	if uint32(t+8) <= uint32(f) {
		A = au
		t = av
		goto ab
	}
	goto ad
k:
	ab = 0
	switch f - h {
	case 0:
		k = X
		goto e
	case 1:
		aI = ab
		goto ae
	case 2:
		aH = ab
		goto af
	case 3:
		aG = ab
		goto ag
	default:
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	aG = bD << 24
ag:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	aH = bE<<16 | aG
af:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	aI = bF<<8 | aH
ae:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aJ = (aI | bG) & -2139062144
	if aJ == 0 {
		k = X
		goto e
	}
	k = h - l0 + int32(uint32(base.I32_ctz(aJ)+-7)>>3)
	goto e
Z:
	aC = -4
	aD = f + aC
	C = (l0 + 4) & aC
	if uint32(aD) < uint32(C) {
		h = C
		goto k
	}
	Y = C
	Z = C - l0
ah:
	bC = *(*int32)(unsafe.Add(a, uint32(Y)))
	aE = bC & -2139062144
	if aE == 0 {
		goto ai
	}
	k = int32(uint32(base.I32_ctz(aE)+-7)>>3) + Z
	goto e
aj:
	h = aa
	goto k
ai:
	aF = 4
	aa = Y + aF
	if uint32(aa) <= uint32(aD) {
		Y = aa
		Z = Z + aF
		goto ah
	}
	goto aj
H:
	aO = 65535
	goto I
J:
	aP = 255
	goto K
L:
	bH = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aT = bH
	goto O
M:
	aS = 20
	goto N
s:
	bh = b + 8
	P = *(*int32)(unsafe.Add(a, uint32(bh)))
	if P == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bj
	if bj != 0 {
		goto l
	}
	Fn2144(m, P)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Q == 0 {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bl
	if bl != 0 {
		goto m
	}
	Fn2144(m, Q)
	a = m.M
m:
	y = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if R == y {
		e = y
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bm {
		e = y
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bn
	if bn != 0 {
		e = y
		goto a
	}
	Fn2144(m, R)
	a = m.M
	e = y
	goto a
R:
	if F != 0 {
		w = F
		goto ak
	}
	aY = 1
	if l2 == 0 {
		ag = aY
		goto n
	}
	bP = Fn12679(m, l2, 16798100)
	a = m.M
	if bP == 0 {
		ag = aY
		goto n
	}
	bQ = Fn12679(m, l2, 16918738)
	a = m.M
	if bQ != 0 {
		goto al
	}
	p = 2
b:
	w = p
ak:
	switch w + -2 {
	case 0, 1:
		goto am
	case 2:
		goto an
	default:
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a5 = l - b2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(b))) = a5 + 1
	b3 = Fn3087(m, l2, b+48, 16897990, 17038089, b+56, b+52, b+4, b, b+44, b+60, b+8)
	a = m.M
	if b3 != 0 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = b4
	I = b6
	J = b5
	K = w
	goto f
T:
	*(*uint16)(unsafe.Add(a, uint32(o+v<<1))) = uint16(G)
	ae = l
	af = v
	goto r
S:
	*(*uint8)(unsafe.Add(a, uint32(o+v))) = uint8(G)
	bN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ae = bN
	af = bO
	goto r
n:
	p = ag
	goto b
al:
	bR = Fn12679(m, l2, 16936858)
	a = m.M
	if bR == 0 {
		p = 3
		goto b
	}
	bS = Fn12679(m, l2, 16916140)
	a = m.M
	if bS == 0 {
		p = 4
		goto b
	}
	bT = Fn12679(m, l2, 16936819)
	a = m.M
	if bT == 0 {
		p = 5
		goto b
	}
	bU = Fn12679(m, l2, 16809078)
	a = m.M
	if bU == 0 {
		p = 6
		goto b
	}
	bV = Fn12679(m, l2, 16936836)
	a = m.M
	if bV != 0 {
		goto ao
	}
	aZ = 7
ap:
	ag = aZ
	goto n
ao:
	aZ = 8
	goto ap
an:
	a4 = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	x = a4
	I = E
	J = o
	K = 4
	goto f
am:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 1 < a0 {
		H = a0
		goto aq
	}
	bW = *(*int32)(unsafe.Add(a, _consts[47]))
	bX = Fn2996(m, b+8, 0, bW)
	a = m.M
	if bX < 0 {
		goto s
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = bY
aq:
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w != 3 {
		goto ar
	}
	switch H + -1 {
	case 0:
		goto as
	case 1:
		goto at
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(n+q<<2))) = 65533
c:
	a2 = 1
	a3 = l + a2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b1 + a2
	x = a3
	I = H
	J = n
	K = w
	goto f
ar:
	a1 = ad | 56320
	switch H + -1 {
	case 0:
		goto au
	case 1:
		goto av
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(n+q<<2))) = a1
	goto c
at:
	b0 = 65533
	*(*uint16)(unsafe.Add(a, uint32(n+q<<1))) = uint16(b0)
	goto c
as:
	bZ = 253
	*(*uint8)(unsafe.Add(a, uint32(n+q))) = uint8(bZ)
	goto c
av:
	*(*uint16)(unsafe.Add(a, uint32(n+q<<1))) = uint16(a1)
	goto c
au:
	*(*uint8)(unsafe.Add(a, uint32(n+q))) = uint8(G)
	goto c
U:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = bc
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+41))))
	if b9 != bc {
		O = c
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ca != ai {
		goto aw
	}
	bg = c
ax:
	cb = Fn3040(m, bg)
	a = m.M
	O = cb
	goto j
aw:
	bd = Fn3041(m, c, ai)
	a = m.M
	if bd != 0 {
		bg = bd
		goto ax
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto t
	}
	Fn2144(m, c)
	a = m.M
t:
	O = 0
	goto j
}
func Fn3144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, b, az, g, aA, x, P, aB, e, y, c, Q, z, aC, j, aD int32
	var aE, aF, A, aG, aH, aI, R, B, C, aJ, aK, D, S, E, aL, T int32
	var U, n, F, V, aM, aN, W, h, X, Y, aO, Z, aa, ab, o, aP int32
	var ac, d, aQ, ad, aR, ae, p, q, aS, af, aT, ag, ah, k, ai, aU int32
	var aV, G, aW, H, aj, i, I, aX, aY, J, aZ, ak, K, a0, al, a1 int32
	var L, a2, a3, N, a4, a5, O, am, an, r, ao, ap, s, aq, ar, a6 int32
	var a7, t, u, as, at, v, a8, a9, au, av, l, w, aw, ax, f int32
	ay = m.G0
	b = ay - 32
	m.G0 = b
	if l1 != 0 {
		goto r
	}
	az = Fn3099(m, l0, l2, 256)
	a = m.M
	f = az
a:
	m.G0 = b + 32
	return f
r:
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g == 0 {
		aA = *(*int32)(unsafe.Add(a, _consts[48]))
		f = aA
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if x&32 == 0 {
		goto s
	}
	if x&64 != 0 {
		goto t
	}
	P = 28
u:
	e = l0 + P
v:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	c = Fn743(m, g, y)
	a = m.M
	if c != 0 {
		goto w
	}
c:
	l = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if w == l {
		f = l
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		f = l
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		f = l
		goto a
	}
	Fn2144(m, w)
	a = m.M
	f = l
	goto a
s:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	e = aB
	goto v
t:
	P = 20
	goto u
w:
	Q = int32(uint32(x)>>2) & 7
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	aC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aC == 20226272 {
		goto x
	}
	if g < 1 {
		goto g
	}
	j = 0
y:
	switch Q + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e+j<<2)))
	A = aF
k:
	aG = Fn3145(m, A, l1, c, b+16)
	a = m.M
	switch aG + -1 {
	case 0:
		goto B
	case 1:
		goto d
	default:
	}
	R = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	B = R
C:
	if B < g {
		j = B
		goto y
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto h
	}
	Fn2144(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto i
	}
	Fn2144(m, s)
	a = m.M
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a7 = Fn744(m, c, a6)
	a = m.M
	f = a7
	goto a
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if u == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto j
	}
	Fn2144(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[49])))
	if a8 != 0 {
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[49]))) = 1
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[50]))) = c
E:
	if t == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto c
	}
	Fn2144(m, t)
	a = m.M
	goto c
x:
	C = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if C == 0 {
		D = c
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if aJ == 0 {
		goto F
	}
	aK = *(*int32)(unsafe.Add(a, uint32(C+20)))
	D = aK
m:
	if g < 1 {
		goto g
	}
	S = l1 + 48
	E = c + 260
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	T = c + 256
	U = c + 264
	n = 0
	F = aL
	V = D
G:
	switch Q + -1 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+n<<2)))
	if 65535 < uint32(W) {
		goto e
	}
	h = W
n:
	if h != 0 {
		goto J
	}
	aa = 0
K:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = ab + 1
	if o <= F {
		ak = F
		K = V
		goto L
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+260)))
	ac = aP << 1
	if ac < o {
		goto M
	}
	d = ac
N:
	if -1 < d {
		goto O
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aQ, 17003519)
	a = m.M
	i = -1
b:
	if i != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(T)))
	if I == 0 {
		J = c
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(U)))
	if aX == 0 {
		goto P
	}
	aY = *(*int32)(unsafe.Add(a, uint32(I+20)))
	J = aY
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	ak = aZ
	K = J
L:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*uint8)(unsafe.Add(a, uint32(K+ab))) = uint8(aa)
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	O = al
	am = ak
	an = K
Q:
	if O < g {
		n = O
		F = am
		V = an
		goto G
	}
	goto g
A:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(e+j<<1))))
	A = aE
	goto k
z:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e+j))))
	A = aD
	goto k
B:
	aH = Fn3146(m, l0, b+20, l1, b+24, b+12, b+28, l2, c, b+16)
	a = m.M
	if aH != 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = aI
	goto C
F:
	D = C + 16
	goto m
e:
	a1 = Fn3146(m, l0, b+20, l1, b+24, b+12, b+28, l2, c, b+16)
	a = m.M
	if a1 != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(T)))
	if L == 0 {
		N = c
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if a2 == 0 {
		goto R
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(L+20)))
	N = a3
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = a5
	am = a4
	an = N
	goto Q
I:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(e+n<<1))))
	h = aN
	goto n
H:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e+n))))
	h = aM
	goto n
J:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1+8+int32(uint32(h)>>11)))))
	if X == 255 {
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(S+X<<4+int32(uint32(h)>>7)&15))))
	if Y == 255 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(S+aO<<4+Y<<7+h&127))))
	if Z == 0 {
		goto e
	}
	aa = Z
	goto K
M:
	d = o
	goto N
O:
	ad = c + 260
	aR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if d <= aR {
		goto f
	}
	ae = 256
	p = c + ae
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		af = ae
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q+8)))
	af = aS
S:
	if d <= af {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+268)))
	if aT == 0 {
		k = d
		goto T
	}
	ag = int32(uint32(d) >> 2)
	if uint32(ag^2147483647) < uint32(d) {
		goto U
	}
	ah = ag
V:
	k = ah + d
T:
	ai = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if q == 0 {
		goto W
	}
	if ai == 0 {
		goto X
	}
	aU = Fn643(m, q, k)
	a = m.M
	if aU != 0 {
		i = -1
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(ad))) = d
	i = 0
	goto b
U:
	ah = 0
	goto V
W:
	if ai == 0 {
		goto Y
	}
	G = Fn640(m, 0, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	if G != 0 {
		goto Z
	}
	i = -1
	goto b
X:
	aV = Fn779(m, p, k)
	a = m.M
	if aV == 0 {
		goto f
	}
	i = -1
	goto b
q:
	base.MemoryCopy(m, aj, c, int32(256))
	goto f
Y:
	H = Fn740(m, 0, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	if H != 0 {
		goto aa
	}
	i = -1
	goto b
Z:
	aW = *(*int32)(unsafe.Add(a, uint32(G+20)))
	aj = aW
	goto q
aa:
	aj = H + 16
	goto q
P:
	J = I + 16
	goto o
R:
	N = L + 16
	goto p
l:
	goto E
D:
	Fn2365(m, c)
	a = m.M
	goto l
}
func Fn4188(m *base.Module, l0 int32) {
	a := m.M
	var E, b, aI, v, e, w, F, j, f, x, G, k, aJ, aK, H, aL int32
	var I, J, K, y, z, L, g, A, N, l, O, P, h, aM, aN, Q int32
	var aO, B, R, S, d, T, aP, aQ, U, aR, V, aS, aT, W, aU, X int32
	var aV, aW, Y, i, aX, Z, aY, aZ, c, a0, aa, ab, ac, ad, a1, ae int32
	var n, af, ag, a2, a3, ah, o, ai, aj, p, ak, a4, a5, al, q, am int32
	var an, r, a6, ao, ap, aq, ar, as, a7, at, a8, au, av, aw, ax, C int32
	var ay, D, s, a9, az, aA, t, aB, aC, aD, u, aE, ba, aF, aG int32
	var bb, bc, aH int64
	E = l0 + 24
	b = *(*int32)(unsafe.Add(a, uint32(E)))
	if b == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if aI == 1 {
		goto p
	}
	v = b + 40
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 1 {
		j = e
		goto c
	}
	if e&3 != 1 {
		j = e
		goto c
	}
	w = e & -4
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		j = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
	j = w
c:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 1 {
		k = f
		goto d
	}
	if f&3 != 1 {
		k = f
		goto d
	}
	x = f & -4
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		k = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
	k = x
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b+79))) = uint8(aJ)
	bb = *(*int64)(unsafe.Add(a, uint32(l0+12)))
	*(*int64)(unsafe.Add(a, uint32(b+52))) = bb
	aK = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(b+60))) = aK
	bc = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	*(*int64)(unsafe.Add(a, uint32(b+64))) = bc
	H = b + 80
	aL = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	I = l0 + 40
	J = aL - I
	*(*int32)(unsafe.Add(a, uint32(b+72))) = H + J
	K = J >> 2
	if K < 1 {
		goto q
	}
	y = H
	z = I
	L = K
r:
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	if g == 1 {
		l = g
		goto e
	}
	if g&3 != 1 {
		l = g
		goto e
	}
	A = g & -4
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		l = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
	l = A
e:
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	O = 4
	P = L + -1
	if P != 0 {
		y = y + O
		z = z + O
		L = P
		goto r
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	if h&1 != 0 {
		goto s
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aM + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = h
	aN = 2
	*(*uint8)(unsafe.Add(a, uint32(b+78))) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = v
	Q = b + 68
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	B = h & -2
	R = *(*int32)(unsafe.Add(a, uint32(B+120)))
	if uint32(B+R<<1+128) <= uint32(aO) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = B + R<<1 + 130
t:
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if S == 0 {
		goto k
	}
	d = S
u:
	T = int32(*(*int8)(unsafe.Add(a, uint32(d+38))))
	if 2 < T {
		goto v
	}
	if T == 1 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	U = aQ & -2
	aR = *(*int32)(unsafe.Add(a, uint32(U+120)))
	if uint32(U+aR<<1+128) <= uint32(aP) {
		goto l
	}
v:
	V = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if V != 0 {
		d = V
		goto u
	}
k:
	r = b + -8
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a6 != 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+3836)))
	aq = ap + 4
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = r
	as = b + -4
	a7 = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar | a7&3
	at = ao + 3824
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq))) = r
w:
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	if av == 0 {
		aG = b
		goto m
	}
a:
	return
m:
	Fn2144(m, aG)
	a = m.M
	goto a
j:
	aw = l0 + 32
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	C = l0 + 40
	*(*int32)(unsafe.Add(a, uint32(aw))) = C
	if uint32(ax) <= uint32(C) {
		goto x
	}
	ay = ax
y:
	D = ay + -4
	s = *(*int32)(unsafe.Add(a, uint32(D)))
	if s&1 != 0 {
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	az = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto n
	}
	Fn2144(m, s)
	a = m.M
n:
	if uint32(C) < uint32(D) {
		ay = D
		goto y
	}
x:
	aA = l0 + 20
	t = *(*int32)(unsafe.Add(a, uint32(aA)))
	if t == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto f
	}
	Fn2144(m, t)
	a = m.M
f:
	aD = l0 + 8
	u = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	if u&aE != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	aF = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto a
	}
	aG = u
	goto m
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Fn2144(m, b)
	a = m.M
	goto j
l:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[4]))
	W = aT + 88
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aS
	X = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if X != 0 {
		p = X
		goto o
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = aW + 88
	i = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aV
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = aX & -2
	aY = *(*int32)(unsafe.Add(a, uint32(Z+40)))
	aZ = *(*int32)(unsafe.Add(a, uint32(Z+48)))
	c = Fn4222(m, 20184124, aY+aZ)
	a = m.M
	if c == 0 {
		goto z
	}
	a0 = 1
	*(*uint16)(unsafe.Add(a, uint32(c+24))) = uint16(a0)
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aa
	*(*int32)(unsafe.Add(a, uint32(c+36))) = aa
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(c+28))) = aH
	*(*int64)(unsafe.Add(a, uint32(c+16))) = aH
z:
	if c != 0 {
		goto A
	}
	if i == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto g
	}
	Fn2144(m, i)
	a = m.M
g:
	ad = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = a1 + 88
	n = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	if n == ad {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
b:
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[4]))
	al = a5 + 88
	q = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aU
	if q == a4 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto h
	}
	Fn2144(m, q)
	a = m.M
h:
	goto k
o:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ak + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = p
	goto b
A:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = a3 + 88
	o = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = i
	if o == a2 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto i
	}
	Fn2144(m, o)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(d+24))) = c
	*(*int32)(unsafe.Add(a, uint32(c+12))) = d
	p = c
	goto o
}
func Fn4401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, bZ, b, g, U, V, b0, i, W, b1, b2, b3, ap, aq, n, b4 int32
	var ar, as, b5, at, b6, au, av, b7, aw, ax, ay, b8, u, az, aA, aB int32
	var D, E, X, F, o, b9, ca, v, p, cb, G, Y, cc, j, Z, cd int32
	var ce, cf, aC, aD, q, cg, aE, aF, ch, aG, ci, aH, aI, cj, aJ, aK int32
	var aL, ck, w, aM, aN, aO, H, I, aa, ab, aP, ac, cl, k, ad, cm int32
	var cn, co, aQ, aR, r, cp, aS, aT, cq, aU, cr, aV, aW, cs, aX, aY int32
	var aZ, ct, x, a0, a1, a2, J, K, ae, cu, cv, s, a3, cw, cx, d int32
	var a4, cy, af, cz, cA, cB, a5, cC, cD, ag, a6, cE, a7, cF, a8, a9 int32
	var ba, cG, cH, c, cI, cJ, bb, cK, cL, f, cM, cN, y, bc, bd, be int32
	var bf, bg, cO, bh, cP, cQ, bi, bj, l, cR, cS, cT, cU, bk, bl, cV int32
	var cW, bm, L, bn, bo, N, bp, bq, cX, z, br, cY, ah, ai, bs, bt int32
	var A, aj, O, bu, bv, bw, cZ, c0, bx, c1, by, c2, bz, c3, bA, P int32
	var bB, bC, ak, c4, c5, c6, bD, bE, c7, al, Q, c8, B, am, c9, da int32
	var db, dc, dd, bF, bG, t, de, bH, bI, df, bJ, dg, bK, bL, dh, bM int32
	var bN, bO, di, C, bP, bQ, h, bR, bS, e, R, bT, bU, S, bV, bW int32
	var an, bX, bY, T int32
	_, _, _, _, _, _, _ = b7, cj, cs, cO, cR, cU, dh
	ao = 0
	bZ = m.G0
	b = bZ - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l3))) = ao
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = 20280032
	V = b + 24
	b0 = m.G0
	i = b0 - 16
	m.G0 = i
	W = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if W == 20193232 {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(W+84)))
	if b1&536870912 != 0 {
		goto i
	}
	b2 = Fn2627(m, W, 20193232)
	a = m.M
	if b2 != 0 {
		goto i
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	X = -1
A:
	m.G0 = i + 16
	if X < 1 {
		T = ao
		goto j
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9+87))))
	if ca&16 == F {
		e = F
		goto a
	}
	v = 0
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	cb = *(*int32)(unsafe.Add(a, uint32(p+8)))
	G = *(*int32)(unsafe.Add(a, uint32(cb+3892)))
	if G == v {
		e = v
		goto a
	}
	Y = b + 20
	cc = m.G0
	j = cc - 16
	m.G0 = j
	Z = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if Z == 20193232 {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Z+84)))
	if cd&536870912 != 0 {
		goto k
	}
	ce = Fn2627(m, Z, 20193232)
	a = m.M
	if ce != 0 {
		goto k
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	aa = -1
B:
	m.G0 = j + 16
	if aa < 1 {
		e = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aP = 16
	ac = b + aP
	cl = m.G0
	k = cl - aP
	m.G0 = k
	ad = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if ad == 20193232 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ad+84)))
	if cm&536870912 != 0 {
		goto l
	}
	cn = Fn2627(m, ad, 20193232)
	a = m.M
	if cn != 0 {
		goto l
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ae = -1
C:
	m.G0 = k + 16
	if ae < 1 {
		e = v
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	cv = m.G0
	s = cv - 48
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b
	a3 = s + 12
	Fn2994(m, a3)
	a = m.M
	cw = Fn3065(m, a3, 16970236, b)
	a = m.M
	if -1 < cw {
		goto L
	}
	Fn2998(m, s+12)
	a = m.M
	d = 0
M:
	m.G0 = s + 48
	if d == 0 {
		e = v
		goto a
	}
	if l2 != 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a4 == 20198636 {
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	if cy != 0 {
		goto N
	}
	af = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if af == 20193232 {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(af+84)))
	if cz&536870912 != 0 {
		goto n
	}
	cA = Fn2627(m, af, 20193232)
	a = m.M
	if cA != 0 {
		goto n
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	a5 = -1
O:
	if a5 != 0 {
		goto m
	}
N:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cD = Fn1548(m, p, cC, d)
	a = m.M
	c = cD
D:
	if c != 0 {
		goto P
	}
Q:
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[4]))
	bb = cJ + 88
	cK = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = cI
	cL = *(*int32)(unsafe.Add(a, uint32(p+8)))
	f = *(*int32)(unsafe.Add(a, uint32(cL+3848)))
	if f != 0 {
		goto R
	}
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[22]))
	y = Fn3052(m, 16844668)
	a = m.M
	if y == cM {
		goto b
	}
	Fn4107(m, p, cN, y)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bd
	if bd != 0 {
		goto b
	}
	Fn2144(m, y)
	a = m.M
b:
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[4]))
	bm = cW + 88
	L = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = cK
	if L == cV {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bo
	if bo != 0 {
		goto o
	}
	Fn2144(m, L)
	a = m.M
o:
	Fn4355(m, p)
	a = m.M
	h = 0
c:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		e = h
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		e = h
		goto a
	}
	Fn2144(m, d)
	a = m.M
	e = h
a:
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if R == 0 {
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bT {
		goto p
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bU
	if bU != 0 {
		goto p
	}
	Fn2144(m, R)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if S == 0 {
		goto q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto q
	}
	Fn2144(m, S)
	a = m.M
q:
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bX {
		T = e
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bY
	if bY != 0 {
		T = e
		goto j
	}
	Fn2144(m, an)
	a = m.M
	T = e
j:
	m.G0 = b + 32
	return T
i:
	b3 = *(*int32)(unsafe.Add(a, _consts[51]))
	if b3 != 20225472 {
		goto S
	}
	ap = *(*int32)(unsafe.Add(a, _consts[52]))
	if ap != -1 {
		ay = ap
		goto E
	}
S:
	aq = Fn2165(m, U)
	a = m.M
	if aq != -1 {
		ay = aq
		goto E
	}
	n = Fn4125(m)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	if b4 == ar {
		goto T
	}
	Fn4105(m, n)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	X = -1
	goto A
E:
	b8 = Fn1781(m, g, U, ay, i+12)
	a = m.M
	if b8 != -3 {
		goto U
	}
	D = 0
	E = -1
s:
	*(*int32)(unsafe.Add(a, uint32(V))) = D
	X = E
	goto A
T:
	as = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if as != 20193232 {
		goto V
	}
	au = 17036955
	av = ar
W:
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	b7 = Fn4103(m, av, au, i)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto r
	}
	Fn2144(m, n)
	a = m.M
	goto r
V:
	b5 = Fn2627(m, as, 20193232)
	a = m.M
	if b5 != 0 {
		goto X
	}
	at = 17036996
Y:
	b6 = *(*int32)(unsafe.Add(a, _consts[6]))
	au = at
	av = b6
	goto W
X:
	at = 17036955
	goto Y
U:
	u = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if u == 0 {
		az = 0
		D = az
		E = az
		goto s
	}
	aA = 1
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		D = u
		E = aA
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aB + 1
	D = u
	E = aA
	goto s
k:
	cf = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cf != 20225472 {
		goto Z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if aC != -1 {
		aL = aC
		goto F
	}
Z:
	aD = Fn2165(m, o)
	a = m.M
	if aD != -1 {
		aL = aD
		goto F
	}
	q = Fn4125(m)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aE = *(*int32)(unsafe.Add(a, _consts[6]))
	if cg == aE {
		goto aa
	}
	Fn4105(m, q)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	aa = -1
	goto B
F:
	ck = Fn1781(m, G, o, aL, j+12)
	a = m.M
	if ck != -3 {
		goto ab
	}
	H = 0
	I = -1
u:
	*(*int32)(unsafe.Add(a, uint32(Y))) = H
	aa = I
	goto B
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if aF != 20193232 {
		goto ac
	}
	aH = 17036955
	aI = aE
ad:
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	cj = Fn4103(m, aI, aH, j)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto t
	}
	Fn2144(m, q)
	a = m.M
	goto t
ac:
	ch = Fn2627(m, aF, 20193232)
	a = m.M
	if ch != 0 {
		goto ae
	}
	aG = 17036996
af:
	ci = *(*int32)(unsafe.Add(a, _consts[6]))
	aH = aG
	aI = ci
	goto ad
ae:
	aG = 17036955
	goto af
ab:
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if w == 0 {
		aM = 0
		H = aM
		I = aM
		goto u
	}
	aN = 1
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		H = w
		I = aN
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aO + 1
	H = w
	I = aN
	goto u
l:
	co = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if co != 20225472 {
		goto ag
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if aQ != -1 {
		aZ = aQ
		goto G
	}
ag:
	aR = Fn2165(m, l1)
	a = m.M
	if aR != -1 {
		aZ = aR
		goto G
	}
	r = Fn4125(m)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aS = *(*int32)(unsafe.Add(a, _consts[6]))
	if cp == aS {
		goto ah
	}
	Fn4105(m, r)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ae = -1
	goto C
G:
	ct = Fn1781(m, ab, l1, aZ, k+12)
	a = m.M
	if ct != -3 {
		goto ai
	}
	J = 0
	K = -1
w:
	*(*int32)(unsafe.Add(a, uint32(ac))) = J
	ae = K
	goto C
ah:
	aT = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if aT != 20193232 {
		goto aj
	}
	aV = 17036955
	aW = aS
ak:
	*(*int32)(unsafe.Add(a, uint32(k))) = l1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	cs = Fn4103(m, aW, aV, k)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto v
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto v
	}
	Fn2144(m, r)
	a = m.M
	goto v
aj:
	cq = Fn2627(m, aT, 20193232)
	a = m.M
	if cq != 0 {
		goto al
	}
	aU = 17036996
am:
	cr = *(*int32)(unsafe.Add(a, _consts[6]))
	aV = aU
	aW = cr
	goto ak
al:
	aU = 17036955
	goto am
ai:
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if x == 0 {
		a0 = 0
		J = a0
		K = a0
		goto w
	}
	a1 = 1
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		J = x
		K = a1
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a2 + 1
	J = x
	K = a1
	goto w
L:
	cx = Fn3011(m, s+12)
	a = m.M
	d = cx
	goto M
P:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	if c == 20198636 {
		goto d
	}
	bp = Fn2158(m, c, 20281556, b+28)
	a = m.M
	if bp < 1 {
		aj = bp
		goto an
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cX = m.G0
	z = cX - 16
	m.G0 = z
	if bq != 0 {
		goto ao
	}
	A = 0
e:
	m.G0 = z + 16
	aj = A
an:
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if O == 0 {
		goto x
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto x
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto x
	}
	Fn2144(m, O)
	a = m.M
x:
	if -1 < aj {
		goto ap
	}
	bw = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[53]))
	c0 = *(*int32)(unsafe.Add(a, _consts[4]))
	bx = *(*int32)(unsafe.Add(a, uint32(c0+88)))
	if bx == bw {
		by = bw
		goto aq
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	by = c1
aq:
	c2 = Fn4118(m, by, cZ)
	a = m.M
	if c2 == 0 {
		goto d
	}
	bz = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[4]))
	bA = c3 + 88
	P = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz
	if P == bz {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		goto f
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		goto f
	}
	Fn2144(m, P)
	a = m.M
f:
	ak = *(*int32)(unsafe.Add(a, uint32(g+4)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ak+87))))
	if c4&32 != 0 {
		goto ar
	}
	if ak == 20193232 {
		goto as
	}
	c5 = Fn2627(m, ak, 20193232)
	a = m.M
	if c5 == 0 {
		goto at
	}
as:
	c6 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, c6, 16792923)
	a = m.M
	al = -1
H:
	if al < 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c8 = m.G0
	B = c8 - 16
	m.G0 = B
	am = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if c9&32 != 0 {
		goto au
	}
	if am == 20193232 {
		goto av
	}
	da = Fn2627(m, am, 20193232)
	a = m.M
	if da == 0 {
		goto aw
	}
av:
	db = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, db, 16879578)
	a = m.M
	C = -1
g:
	m.G0 = B + 16
	if C <= -1 {
		goto d
	}
	h = c
	goto c
m:
	ag = Fn4353(m, d)
	a = m.M
	if ag != 0 {
		goto ax
	}
	a6 = 0
	cE = *(*int32)(unsafe.Add(a, _consts[4]))
	a7 = *(*int32)(unsafe.Add(a, uint32(cE+88)))
	if a7 == a6 {
		a8 = a6
		goto ay
	}
	cF = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	a8 = cF
ay:
	if a8 == 0 {
		goto h
	}
	goto Q
n:
	cB = Fn1831(m, g, 20278440)
	a = m.M
	a5 = cB
	goto O
h:
	cG = *(*int32)(unsafe.Add(a, uint32(p+8)))
	cH = Fn4399(m, cG, d, 20282788)
	a = m.M
	c = cH
	goto D
ax:
	if ag != 20198636 {
		c = ag
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < a9 {
		goto h
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, _consts[54])) = ba
	if ba != 0 {
		goto h
	}
	Fn2144(m, 20198636)
	a = m.M
	goto h
R:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = be + 1
az:
	bf = b + 28
	bg = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bg == 20190240 {
		goto aA
	}
	if bg != 20193232 {
		goto aB
	}
aA:
	cO = Fn1799(m, f, d, bf)
	a = m.M
y:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto I
	}
	Fn2144(m, f)
	a = m.M
I:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if l == 0 {
		goto J
	}
	if l == 20198636 {
		goto J
	}
	cR = Fn1816(m, g, l1, 1822, l)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cU = Fn1839(m, cS, l1, cT, 0, 1)
	a = m.M
aC:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
	goto b
aB:
	bh = Fn504(m, f, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh
	if bh != 0 {
		goto y
	}
	cP = *(*int32)(unsafe.Add(a, _consts[55]))
	cQ = Fn4122(m, cP)
	a = m.M
	if cQ == 0 {
		goto y
	}
	Fn4127(m)
	a = m.M
	goto y
J:
	if l == 0 {
		goto b
	}
	goto aC
d:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		h = N
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		h = N
		goto c
	}
	Fn2144(m, c)
	a = m.M
	h = N
	goto c
ao:
	br = Fn2158(m, bq, 20282980, z+12)
	a = m.M
	if br < 1 {
		A = br
		goto e
	}
	cY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ah = Fn2163(m, cY)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bs {
		A = ah
		goto e
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bt
	if bt != 0 {
		A = ah
		goto e
	}
	Fn2144(m, ai)
	a = m.M
	A = ah
	goto e
ap:
	if aj == 0 {
		goto f
	}
	h = c
	goto c
ar:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bD {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bD + 1
aD:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bE + 1
aE:
	c7 = Fn1792(m, g, l1, c)
	a = m.M
	al = c7
	goto H
at:
	Fn4147(m, 16960634, 2799)
	a = m.M
	al = -1
	goto H
au:
	dc = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if dc != 0 {
		goto aF
	}
	C = 0
	goto g
aw:
	Fn4147(m, 16960634, 3288)
	a = m.M
	C = -1
	goto g
aF:
	dd = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if dd != 20225472 {
		goto aG
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if bF != -1 {
		bO = bF
		goto K
	}
aG:
	bG = Fn2165(m, l1)
	a = m.M
	if bG != -1 {
		bO = bG
		goto K
	}
	t = Fn4125(m)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(t+4)))
	bH = *(*int32)(unsafe.Add(a, _consts[6]))
	if de == bH {
		goto aH
	}
	Fn4105(m, t)
	a = m.M
z:
	C = -1
	goto g
K:
	di = Fn1821(m, Q, l1, bO, 0)
	a = m.M
	C = di
	goto g
aH:
	bI = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if bI != 20193232 {
		goto aI
	}
	bK = 17036955
	bL = bH
aJ:
	*(*int32)(unsafe.Add(a, uint32(B))) = l1
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = t
	dh = Fn4103(m, bL, bK, B)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto z
	}
	Fn2144(m, t)
	a = m.M
	goto z
aI:
	df = Fn2627(m, bI, 20193232)
	a = m.M
	if df != 0 {
		goto aK
	}
	bJ = 17036996
aL:
	dg = *(*int32)(unsafe.Add(a, _consts[6]))
	bK = bJ
	bL = dg
	goto aJ
aK:
	bJ = 17036955
	goto aL
}
func Fn4612(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, z, d, T, aP, U, V, W, X, n, aQ, f, A, Y, B, Z int32
	var aa, C, ab, ac, aR, D, ad, aS, o, ae, p, aT, aU, q, g, E int32
	var af, ag, ah, ai, aj, r, aV, h, F, ak, G, al, am, H, an, ao int32
	var aW, I, ap, aX, s, aq, t, ar, aY, aZ, a0, b, c, as, at, au int32
	var av, u, a1, i, J, aw, K, ax, ay, L, az, aA, a2, N, aB, a3 int32
	var v, aC, w, aD, aE, a4, a5, a6, e, j, aF, aG, aH, aI, x, a7 int32
	var k, O, aJ, P, aK, aL, Q, aM, aN, a8, R, aO, a9, S, ba, y int32
	var bb int32
	_, _, _, _ = aS, aX, a3, a9
	l = l0
	z = l1 + 16
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	T = l1 + 20
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	if d == aP {
		goto m
	}
	p = d
k:
	*(*int32)(unsafe.Add(a, uint32(z))) = p + 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(l)
	aT = *(*int32)(unsafe.Add(a, uint32(T)))
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	q = aT
	g = aU
n:
	if g != q {
		t = g
		goto b
	}
	if q != 0 {
		E = q
		af = g
		goto l
	}
	b = 0
	c = g
c:
	if c != b {
		w = c
		goto d
	}
	if b != 0 {
		goto o
	}
	e = 0
	j = c
e:
	if j != e {
		y = j
		goto f
	}
	if e == 0 {
		goto a
	}
	aF = l1 + 24
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = e - aG
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aI != 0 {
		goto p
	}
	x = l1 + 12
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	k = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	if 16777216 < k {
		goto q
	}
	O = k + 1024
r:
	aJ = 1
	if aJ < O {
		goto s
	}
	P = aJ
t:
	if P <= k^2147483647 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = 3
	return
v:
	*(*int64)(unsafe.Add(a, uint32(l1+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = 0
	return
w:
	*(*int64)(unsafe.Add(a, uint32(l1+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = 0
	return
a:
	return
b:
	ar = l1 + 16
	*(*int32)(unsafe.Add(a, uint32(ar))) = t + 1
	aY = int32(uint32(l) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	b = aZ
	c = a0
	goto c
l:
	ag = l1 + 24
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = E - ah
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aj != 0 {
		goto x
	}
	r = l1 + 12
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	h = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	if 16777216 < h {
		goto y
	}
	F = h + 1024
z:
	ak = 1
	if ak < F {
		goto A
	}
	G = ak
B:
	if G <= h^2147483647 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = 3
	b = E
	c = af
	goto c
D:
	*(*int64)(unsafe.Add(a, uint32(l1+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = 0
	return
m:
	if d == 0 {
		goto a
	}
	U = l1 + 24
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = d - V
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if X != 0 {
		goto E
	}
	n = l1 + 12
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	f = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	if 16777216 < f {
		goto F
	}
	A = f + 1024
G:
	Y = 1
	if Y < A {
		goto H
	}
	B = Y
I:
	if B <= f^2147483647 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = 3
	E = d
	af = d
	goto l
E:
	ad = 1
	aS = Fn12646(m, V, ad, W, X)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = o
	ae = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if ae-o < ad {
		q = ae
		g = o
		goto n
	}
	p = o
	goto k
J:
	Z = B + f
	aa = Fn779(m, n, Z)
	a = m.M
	if -1 < aa {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ac
	if ac != 0 {
		goto g
	}
	Fn2144(m, C)
	a = m.M
g:
	if aa != 0 {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	D = aR + 16
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = D
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = D + Z
	p = D + W
	goto k
F:
	A = int32(uint32(f) >> 3)
	goto G
H:
	B = A
	goto I
x:
	ap = 1
	aX = Fn12646(m, ah, ap, ai, aj)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = s
	aq = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if aq-s < ap {
		b = aq
		c = s
		goto c
	}
	t = s
	goto b
C:
	al = G + h
	am = Fn779(m, r, al)
	a = m.M
	if -1 < am {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ao
	if ao != 0 {
		goto h
	}
	Fn2144(m, H)
	a = m.M
h:
	if am != 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	I = aW + 16
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = I
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = I + al
	t = I + ai
	goto b
y:
	F = int32(uint32(h) >> 3)
	goto z
A:
	G = F
	goto B
d:
	aD = 16
	aE = l1 + aD
	*(*int32)(unsafe.Add(a, uint32(aE))) = w + 1
	a4 = int32(uint32(l) >> (uint(aD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	e = a5
	j = a6
	goto e
o:
	as = l1 + 24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = b - at
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if av != 0 {
		goto K
	}
	u = l1 + 12
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	i = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	if 16777216 < i {
		goto L
	}
	J = i + 1024
M:
	aw = 1
	if aw < J {
		goto N
	}
	K = aw
O:
	if K <= i^2147483647 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = 3
	e = b
	j = c
	goto e
K:
	aB = 1
	a3 = Fn12646(m, at, aB, au, av)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = v
	aC = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if aC-v < aB {
		e = aC
		j = v
		goto e
	}
	w = v
	goto d
P:
	ax = K + i
	ay = Fn779(m, u, ax)
	a = m.M
	if -1 < ay {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aA
	if aA != 0 {
		goto i
	}
	Fn2144(m, L)
	a = m.M
i:
	if ay != 0 {
		goto v
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	N = a2 + 16
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = N
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = N + ax
	w = N + au
	goto d
L:
	J = int32(uint32(i) >> 3)
	goto M
N:
	K = J
	goto O
f:
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = y + 1
	bb = int32(uint32(l) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bb)
	goto a
p:
	aO = 1
	a9 = Fn12646(m, aG, aO, aH, aI)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = S
	ba = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if ba-S < aO {
		goto a
	}
	y = S
	goto f
u:
	aK = P + k
	aL = Fn779(m, x, aK)
	a = m.M
	if -1 < aL {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN
	if aN != 0 {
		goto j
	}
	Fn2144(m, Q)
	a = m.M
j:
	if aL == 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(l1+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = 0
	return
q:
	O = int32(uint32(k) >> 3)
	goto r
s:
	P = O
	goto t
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	R = a8 + 16
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = R
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = R + aK
	y = R + aH
	goto f
}
func Fn4839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aa, br, c, H, ab, ac, I, ad, ae, bs, bt, bu, bv, bw, J, af int32
	var bx, y, by, bz, bA, p, h, bB, bC, bD, bE, bF, K, ag, bG, z int32
	var bH, bI, bJ, q, r, L, N, bK, bL, ah, s, A, bM, ai, aj, ak int32
	var al, am, j, an, ao, bN, ap, aq, ar, bO, as, bP, B, g, at, bQ int32
	var k, au, bR, bS, C, av, aw, ax, ay, az, bT, l, aA, bU, bV, aB int32
	var t, d, aC, D, aD, u, bW, aE, aF, aG, bX, aH, aI, aJ, n, bY int32
	var aK, bZ, b0, aL, b1, e, E, aM, aN, v, aO, aP, O, i, w, aQ int32
	var aR, P, x, Q, aS, aT, o, aU, aV, aW, aX, aY, f, aZ, a0, R int32
	var a1, a2, b2, b3, a3, a4, a5, a6, a7, a8, a9, b4, b5, S, ba, b6 int32
	var T, b7, F, bb, bc, bd, be, bf, bg, b8, bh, U, b9, V, bi, bj int32
	var W, bk, bl, X, ca, cb, cc, cd, bm, bn, bo, ce, cf, cg, ch, Y int32
	var G, bp, bq, Z, b int32
	_, _ = bu, bD
	aa = 0
	br = m.G0
	c = br - 64
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	if l6 == aa {
		d = l1
		goto c
	}
	if l7 == 0 {
		goto y
	}
	ab = 8
	ac = *(*int32)(unsafe.Add(a, uint32(H+ab)))
	I = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[56]))) = I + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1+ab)))
	if ad < 2 {
		goto j
	}
	ae = 0
	bs = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs+87))))
	if bt&16 != 0 {
		goto z
	}
	bu = Fn4136(m)
	a = m.M
	p = -1
d:
	if p != 60 {
		goto j
	}
	h = ad + -1
	bB = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB+87))))
	if bC&16 != 0 {
		goto A
	}
	bD = Fn4136(m)
	a = m.M
	q = -1
e:
	if q != 62 {
		goto j
	}
	r = 1
	L = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if h < L {
		goto B
	}
	N = L
C:
	if -1 < N {
		goto D
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn4116(m, bL, 16929449)
	a = m.M
	g = bK
f:
	if g != 0 {
		goto E
	}
	b = 0
a:
	m.G0 = c + 64
	return b
c:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aC
	if l2 == aC {
		aJ = aa
		goto F
	}
	D = 0
	aD = c + 60
	u = Fn3052(m, 16966629)
	a = m.M
	if u != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aG = -1
H:
	if aG < 0 {
		goto I
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aJ = bX
F:
	n = Fn3957(m, l0, d, l4, -1, l5, aJ)
	a = m.M
	if n != 0 {
		goto J
	}
	e = 0
K:
	E = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if E == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aN
	if aN != 0 {
		goto k
	}
	Fn2144(m, E)
	a = m.M
k:
	if e != 0 {
		goto L
	}
	v = 0
	if l6 == v {
		b = v
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		b = v
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		b = v
		goto a
	}
	Fn2144(m, d)
	a = m.M
	b = v
	goto a
g:
	if t != 0 {
		d = t
		goto c
	}
	b = 0
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l1
	ay = 48
	az = c + ay
	bT = m.G0
	l = bT - ay
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = az
	aA = l + 12
	Fn2994(m, aA)
	a = m.M
	bU = Fn3065(m, aA, 16937102, az)
	a = m.M
	if -1 < bU {
		goto M
	}
	Fn2998(m, l+12)
	a = m.M
	aB = 0
N:
	m.G0 = l + 48
	t = aB
	goto g
y:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ax {
		d = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax + 1
	d = l1
	goto c
z:
	bv = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(ae < bv) {
		bw = *(*int32)(unsafe.Add(a, _consts[57]))
		Fn4116(m, bw, 16929449)
		a = m.M
		p = -1
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if J&32 == 0 {
		goto O
	}
	if J&64 != 0 {
		goto P
	}
	af = 28
Q:
	y = l1 + af
R:
	switch int32(uint32(J)>>2)&7 + -1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	bA = *(*int32)(unsafe.Add(a, uint32(y+0)))
	p = bA
	goto d
O:
	bx = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	y = bx
	goto R
P:
	af = 20
	goto Q
T:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(y+0))))
	p = bz
	goto d
S:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(y+ae))))
	p = by
	goto d
A:
	if h < 0 {
		goto U
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if h < bE {
		goto V
	}
U:
	bF = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn4116(m, bF, 16929449)
	a = m.M
	q = -1
	goto e
V:
	K = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if K&32 == 0 {
		goto W
	}
	if K&64 != 0 {
		goto X
	}
	ag = 28
Y:
	z = l1 + ag
Z:
	switch int32(uint32(K)>>2)&7 + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(z+h<<2)))
	q = bJ
	goto e
W:
	bG = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	z = bG
	goto Z
X:
	ag = 20
	goto Y
ab:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(z+h<<1))))
	q = bI
	goto e
aa:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(z+h))))
	q = bH
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	at = c + 32
	bQ = m.G0
	k = bQ - 48
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = at
	au = k + 12
	Fn2994(m, au)
	a = m.M
	bR = Fn3065(m, au, 16998390, at)
	a = m.M
	if -1 < bR {
		goto ac
	}
	Fn2998(m, k+12)
	a = m.M
	C = 0
ad:
	m.G0 = k + 48
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		t = C
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		t = C
		goto g
	}
	Fn2144(m, g)
	a = m.M
	t = C
	goto g
D:
	ah = 20275416
	if h < r {
		B = ah
		goto h
	}
	if L <= r {
		B = ah
		goto h
	}
	s = N - r
	A = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if A&64 == 0 {
		goto ae
	}
	if A&32 == 0 {
		goto af
	}
	ai = l1 + 20
ag:
	aj = ai + r
	if s != 1 {
		goto ah
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	al = ak & 255
	if ak < 0 {
		goto ai
	}
	am = al*24 + 20302276
aj:
	g = am
	goto f
B:
	N = h
	goto C
h:
	g = B
	goto f
ae:
	aq = l1 + 28
	ar = int32(uint32(A)>>2) & 7
	if A&32 != 0 {
		as = aq
		goto ak
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = bO
ak:
	bP = Fn3056(m, ar, as+ar*r, s)
	a = m.M
	B = bP
	goto h
af:
	bM = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ai = bM
	goto ag
ah:
	j = Fn3042(m, s, 127)
	a = m.M
	if j != 0 {
		goto al
	}
	g = 0
	goto f
ai:
	am = al<<5 + 20301252
	goto aj
al:
	an = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if an&32 == 0 {
		goto am
	}
	if an&64 != 0 {
		goto an
	}
	ao = 28
ao:
	ap = j + ao
ap:
	if s == 0 {
		B = j
		goto h
	}
	base.MemoryCopy(m, ap, aj, s)
	g = j
	goto f
am:
	bN = *(*int32)(unsafe.Add(a, uint32(j+28)))
	ap = bN
	goto ap
an:
	ao = 20
	goto ao
ac:
	bS = Fn3011(m, k+12)
	a = m.M
	C = bS
	goto ad
M:
	bV = Fn3011(m, l+12)
	a = m.M
	aB = bV
	goto N
I:
	if l6 == 0 {
		b = D
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		b = D
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		b = D
		goto a
	}
	Fn2144(m, d)
	a = m.M
	b = D
	goto a
G:
	bW = Fn1799(m, l2, u, aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto o
	}
	Fn2144(m, u)
	a = m.M
o:
	aG = bW
	goto H
J:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = 0
	bZ = Fn3958(m, n, l0)
	a = m.M
	if bZ < aK {
		aL = aK
		goto aq
	}
	b0 = Fn3954(m, n, base.B2i32(bY != 3))
	a = m.M
	aL = b0
aq:
	b1 = *(*int32)(unsafe.Add(a, uint32(n+48)))
	if b1 == 0 {
		goto ar
	}
	Fn3921(m, n)
	a = m.M
ar:
	Fn3959(m, n)
	a = m.M
	e = aL
	goto K
L:
	if l6 == 0 {
		goto i
	}
	O = 0
	i = Fn3052(m, 16928674)
	a = m.M
	if i == O {
		f = O
		goto b
	}
	w = Fn3052(m, 16934483)
	a = m.M
	if w != 0 {
		goto as
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		f = O
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	P = 0
	if aR == P {
		aY = P
		goto p
	}
	f = P
b:
	if f != 0 {
		goto at
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto q
	}
	Fn2144(m, e)
	a = m.M
q:
	R = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		b = R
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		b = R
		goto a
	}
	Fn2144(m, d)
	a = m.M
	b = R
	goto a
l:
	Fn2144(m, e)
	a = m.M
	b = Z
	goto a
au:
	if l2 == 0 {
		goto av
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if X == 20193232 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(X+84)))
	if ca&536870912 != 0 {
		goto m
	}
	cb = Fn2627(m, X, 20193232)
	a = m.M
	if cb != 0 {
		goto m
	}
av:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, cd, 16798207)
	a = m.M
	G = cc
aw:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		b = G
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		b = G
		goto a
	}
	Z = G
	goto l
ax:
	W = 0
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		b = W
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl == 0 {
		Z = W
		goto l
	}
	b = W
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	b8 = m.G0
	bh = 16
	U = b8 - bh
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = c
	b9 = Fn5018(m, H, 16959899, 16985065, c)
	a = m.M
	m.G0 = U + bh
	if -1 < b9 {
		goto au
	}
	V = 0
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		b = V
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj == 0 {
		Z = V
		goto l
	}
	b = V
	goto a
at:
	if f != 0 {
		goto ay
	}
	a3 = 0
az:
	if a3 != 0 {
		goto aA
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto r
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto r
	}
	Fn2144(m, e)
	a = m.M
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto s
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto s
	}
	Fn2144(m, d)
	a = m.M
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto t
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto t
	}
	Fn2144(m, f)
	a = m.M
t:
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, b5, 16927673)
	a = m.M
	b = b4
	goto a
p:
	Fn2144(m, i)
	a = m.M
	f = aY
	goto b
as:
	x = Fn4396(m, i)
	a = m.M
	if x != 0 {
		goto aB
	}
	o = 0
n:
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto u
	}
	Fn2144(m, w)
	a = m.M
u:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		f = o
		goto b
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		f = o
		goto b
	}
	aY = o
	goto p
aB:
	Q = Fn2167(m, x, w)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		o = Q
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		o = Q
		goto n
	}
	Fn2144(m, x)
	a = m.M
	o = Q
	goto n
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	S = 16
	ba = c + S
	b6 = m.G0
	T = b6 - S
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ba
	b7 = *(*int32)(unsafe.Add(a, _consts[4]))
	F = Fn868(m, b7, f, 16984727, ba)
	a = m.M
	m.G0 = T + S
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto v
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto v
	}
	Fn2144(m, d)
	a = m.M
v:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto w
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto w
	}
	Fn2144(m, f)
	a = m.M
w:
	if F == 0 {
		goto ax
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
	Fn2144(m, F)
	a = m.M
	goto i
ay:
	b2 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+64)))
	a3 = base.B2i32(b3 != 0)
	goto az
m:
	bm = 0
	bn = Fn1856(m, l2, 16964884)
	a = m.M
	if bn < bm {
		Y = bm
		goto x
	}
	if bn != 0 {
		goto aC
	}
	bo = 0
	ce = *(*int32)(unsafe.Add(a, uint32(H+8)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+3844)))
	cg = Fn1870(m, l2, 16964884, cf)
	a = m.M
	if cg < bo {
		Y = bo
		goto x
	}
aC:
	ch = Fn3726(m, e, l2, l3)
	a = m.M
	Y = ch
x:
	G = Y
	goto aw
}
func Fn4961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b5, k, b, b6, b7, t, ar, as, D, E, b8, b9, at, l, au, av int32
	var aw, ax, Y, ay, ca, az, cb, Z, cc, F, G, cd, ce, aA, i, aB int32
	var aC, aD, aE, aF, aa, aG, cf, aH, cg, ab, H, aI, aJ, I, aK, aL int32
	var J, aM, aN, ac, K, aO, aP, L, aQ, aR, N, aS, aT, aU, ch, ci int32
	var O, aV, aW, P, aX, aY, Q, aZ, a0, c, a1, cj, ck, a2, u, a3 int32
	var cl, R, cm, a4, S, a5, cn, co, cp, cq, cr, ad, a6, v, ae, cs int32
	var ct, cu, cv, j, a7, a8, a9, cw, cx, n, w, cy, ba, cz, bb, cA int32
	var bc, bd, cB, be, x, cC, bf, cD, cE, cF, bg, af, cG, cH, bh, cI int32
	var T, cJ, bi, ag, cK, cL, bj, cM, cN, cO, cP, bk, o, q, bl, cQ int32
	var cR, cS, y, bm, bn, bo, cT, z, cU, cV, cW, bp, p, r, bq, cX int32
	var cY, cZ, A, br, bs, bt, c0, B, c1, c2, c3, ah, e, bu, bv, bw int32
	var bx, ai, by, c4, bz, c5, d, aj, f, bA, bB, bC, bD, ak, bE, c6 int32
	var bF, c7, h, bG, bH, al, g, bI, bJ, bK, bL, am, bM, c8, bN, c9 int32
	var s, bO, bP, bQ, bR, da, bS, an, bT, bU, bV, bW, bX, bY, ao, ap int32
	var aq, U, bZ, b0, V, b1, b2, W, b3, b4, C int32
	var X int64
	_ = b7
	b5 = m.G0
	k = b5 - 32
	m.G0 = k
	b = Fn2362(m, 36)
	a = m.M
	if b != 0 {
		goto E
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[4]))
	b7 = Fn1132(m, b6)
	a = m.M
F:
	C = 0
d:
	m.G0 = k + 32
	return C
E:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	ar = b + 12
	*(*int32)(unsafe.Add(a, uint32(ar))) = t
	as = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[58])))
	if E == as {
		goto G
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[58]))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[59]))) = b9 + -1
	Fn2197(m, E)
	a = m.M
	l = E
H:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	av = *(*int32)(unsafe.Add(a, uint32(au+3836)))
	aw = av + 4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	Y = l + -8
	*(*int32)(unsafe.Add(a, uint32(ax))) = Y
	ay = l + -4
	ca = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax | ca&3
	*(*int32)(unsafe.Add(a, uint32(l+16))) = t
	*(*int32)(unsafe.Add(a, uint32(l+8))) = t
	az = au + 3824
	cb = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = cb + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = av
	*(*int32)(unsafe.Add(a, uint32(aw))) = Y
	Z = l
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = Z
	if Z == 0 {
		goto J
	}
	cc = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[60])))
	if G == cc {
		goto K
	}
	cd = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[60]))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[61]))) = ce + -1
	Fn2197(m, G)
	a = m.M
	i = G
L:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+3836)))
	aE = aD + 4
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aa = i + -8
	*(*int32)(unsafe.Add(a, uint32(aF))) = aa
	aG = i + -4
	cf = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF | cf&3
	*(*int32)(unsafe.Add(a, uint32(i+28))) = aB
	*(*int32)(unsafe.Add(a, uint32(i+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(i+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aB
	aH = aC + 3824
	cg = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = cg + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aD
	*(*int32)(unsafe.Add(a, uint32(aE))) = aa
	ab = i
M:
	*(*int32)(unsafe.Add(a, uint32(ar))) = ab
	if ab != 0 {
		goto N
	}
J:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aJ
	if aJ != 0 {
		goto i
	}
	Fn2144(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if I == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aL
	if aL != 0 {
		goto j
	}
	Fn2144(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if J == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aN
	if aN != 0 {
		goto k
	}
	Fn2144(m, J)
	a = m.M
k:
	Fn2365(m, b)
	a = m.M
	C = t
	goto d
O:
	Z = as
	goto I
G:
	at = Fn4220(m, 20187664)
	a = m.M
	if at == 0 {
		goto O
	}
	l = at
	goto H
N:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+4))) = ac
	if l1 != 0 {
		goto P
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aP
	if aP != 0 {
		goto l
	}
	Fn2144(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if L == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aR
	if aR != 0 {
		goto m
	}
	Fn2144(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if N == 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aT
	if aT != 0 {
		goto n
	}
	Fn2144(m, N)
	a = m.M
n:
	Fn2365(m, b)
	a = m.M
	C = ac
	goto d
K:
	aA = Fn4220(m, 20190240)
	a = m.M
	if aA != 0 {
		i = aA
		goto L
	}
	Fn1777(m, 20193444)
	a = m.M
	ab = 0
	goto M
P:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aU {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aU + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[4]))
	if ci != 0 {
		goto R
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aV {
		goto o
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aW
	if aW != 0 {
		goto o
	}
	Fn2144(m, O)
	a = m.M
o:
	P = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if P == 0 {
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aX {
		goto p
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aY
	if aY != 0 {
		goto p
	}
	Fn2144(m, P)
	a = m.M
p:
	Q = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if Q == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a0
	if a0 != 0 {
		goto q
	}
	Fn2144(m, Q)
	a = m.M
q:
	Fn2365(m, b)
	a = m.M
	C = ch
	goto d
R:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(k))) = X
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = X
	c = Fn4963(m, b, 20301012, 2, l0, k)
	a = m.M
	if c == 0 {
		goto a
	}
	a1 = 0
	cj = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ck = Fn1567(m, cj, c)
	a = m.M
	if ck < a1 {
		j = a1
		goto b
	}
	a2 = b + 4
	u = *(*int32)(unsafe.Add(a, uint32(a2)))
	if u == 0 {
		goto r
	}
	a3 = 64
	cl = *(*int32)(unsafe.Add(a, uint32(u+a3)))
	*(*int32)(unsafe.Add(a, uint32(c+a3))) = cl
	R = *(*int32)(unsafe.Add(a, uint32(u+36)))
	if R == 0 {
		goto r
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if cm == 1 {
		goto r
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a4 + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c+36))) = R
r:
	*(*int32)(unsafe.Add(a, uint32(a2))) = c
	S = 1
	a5 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	cn = *(*int32)(unsafe.Add(a, uint32(b+32)))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+3)))
	if co&S == 0 {
		goto T
	}
	if a5 == 3 {
		j = S
		goto b
	}
T:
	if a5 != 2 {
		goto U
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = cp
U:
	if u == 0 {
		j = S
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(u+28)))
	cr = Fn1567(m, cq, c)
	a = m.M
	if -1 < cr {
		j = S
		goto b
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b+4))) = ad
	a6 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	v = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	if v == ad {
		j = ad
		goto b
	}
	ae = 0
	cs = Fn1573(m, a6, v+-1, v, ae)
	a = m.M
	if v == 1 {
		j = ae
		goto b
	}
	if cs < 0 {
		j = ae
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+12)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+v<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = cv
	j = 0
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto v
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto v
	}
	Fn2144(m, c)
	a = m.M
v:
	if j == 0 {
		goto a
	}
	a9 = b + 4
	cw = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch cx + -1 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	default:
	}
c:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(a9))) = bp
	p = *(*int32)(unsafe.Add(a, uint32(b+16)))
	r = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if r == bp {
		goto w
	}
	bq = r + -1
	cX = *(*int32)(unsafe.Add(a, uint32(p+4)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cX+87))))
	if cY&2 != 0 {
		goto Z
	}
	Fn4147(m, 16960581, 1095)
	a = m.M
	B = -1
e:
	if B < 0 {
		goto a
	}
	if r == 1 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+12)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+r<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = c3
w:
	ah = 0
	e = Fn2624(m, 20213584, ah)
	a = m.M
	if e == ah {
		d = ah
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(e+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(e+20))) = e + 32
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 0
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+3836)))
	bw = bv + 4
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ai = e + -8
	*(*int32)(unsafe.Add(a, uint32(bx))) = ai
	by = e + -4
	c4 = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bx | c4&3
	bz = bu + 3824
	c5 = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bv
	*(*int32)(unsafe.Add(a, uint32(bw))) = ai
	d = e
aa:
	if d == 0 {
		goto a
	}
	aj = 0
	f = Fn2624(m, 20213584, aj)
	a = m.M
	if f == aj {
		h = aj
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(f+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(f+20))) = f + 32
	*(*int32)(unsafe.Add(a, uint32(f+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(f+8))) = 0
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+3836)))
	bC = bB + 4
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ak = f + -8
	*(*int32)(unsafe.Add(a, uint32(bD))) = ak
	bE = f + -4
	c6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD | c6&3
	bF = bA + 3824
	c7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = c7 + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bB
	*(*int32)(unsafe.Add(a, uint32(bC))) = ak
	h = f
ab:
	if h != 0 {
		goto ac
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		goto a
	}
	ao = 0
	ap = d
x:
	Fn2144(m, ap)
	a = m.M
	aq = ao
y:
	if aq != 0 {
		C = b
		goto d
	}
a:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U == 0 {
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bZ {
		goto s
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b0
	if b0 != 0 {
		goto s
	}
	Fn2144(m, U)
	a = m.M
s:
	V = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if V == 0 {
		goto t
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b1 {
		goto t
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b2
	if b2 != 0 {
		goto t
	}
	Fn2144(m, V)
	a = m.M
t:
	W = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if W == 0 {
		goto u
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b3 {
		goto u
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b4
	if b4 != 0 {
		goto u
	}
	Fn2144(m, W)
	a = m.M
u:
	Fn2365(m, b)
	a = m.M
	goto F
f:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b+4))) = bk
	o = *(*int32)(unsafe.Add(a, uint32(b+16)))
	q = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if q == bk {
		goto a
	}
	bl = q + -1
	cQ = *(*int32)(unsafe.Add(a, uint32(o+4)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+87))))
	if cR&2 != 0 {
		goto ad
	}
	Fn4147(m, 16960581, 1095)
	a = m.M
	z = -1
g:
	if q == 1 {
		goto a
	}
	if z < 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU+12)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+q<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = cW
	goto a
X:
	cO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cP = Fn4966(m, b, cO)
	a = m.M
	if cP != 0 {
		goto c
	}
	goto f
Y:
	cN = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, cN, 16843829)
	a = m.M
	goto f
W:
	T = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if T == 0 {
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if cJ < 1 {
		goto c
	}
	bi = 0
	ag = T + 8
ae:
	cK = *(*int32)(unsafe.Add(a, uint32(ag)))
	cL = Fn4965(m, b, cK)
	a = m.M
	if cL == 0 {
		goto f
	}
	bj = bi + 1
	cM = *(*int32)(unsafe.Add(a, uint32(T)))
	if cM <= bj {
		goto c
	}
	bi = bj
	ag = ag + 4
	goto ae
V:
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = 0
	if n == w {
		x = w
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(n)))
	if cy == 0 {
		x = w
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n+8)))
	cz = *(*int32)(unsafe.Add(a, uint32(ba)))
	if cz != 25 {
		x = w
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	cA = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cA != 22 {
		x = w
		goto h
	}
	bc = 4
	bd = *(*int32)(unsafe.Add(a, uint32(bb+bc)))
	cB = *(*int32)(unsafe.Add(a, uint32(bd+bc)))
	if cB == 20225472 {
		goto af
	}
	be = 0
ag:
	x = be
h:
	if x == 0 {
		goto ah
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bf = cC + 60
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	cE = cD | 256
	*(*uint16)(unsafe.Add(a, uint32(bf))) = uint16(cE)
ah:
	if n == 0 {
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	if cF < 1 {
		goto c
	}
	bg = 0
	af = n + 8
ai:
	cG = *(*int32)(unsafe.Add(a, uint32(af)))
	cH = Fn4965(m, b, cG)
	a = m.M
	if cH == 0 {
		goto f
	}
	bh = bg + 1
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if cI <= bh {
		goto c
	}
	bg = bh
	af = af + 4
	goto ai
af:
	be = bd
	goto ag
ad:
	if o != 0 {
		goto aj
	}
	cS = *(*int32)(unsafe.Add(a, uint32(o+8)))
	y = Fn1569(m, o, 0, cS)
	a = m.M
	if y != 0 {
		goto ak
	}
	z = -1
	goto g
z:
	z = bm
	goto g
aj:
	cT = Fn1574(m, o, bl, q, 0)
	a = m.M
	z = cT
	goto g
ak:
	bm = Fn1574(m, o, bl, q, y)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		goto z
	}
	Fn2144(m, y)
	a = m.M
	z = bm
	goto g
Z:
	if p != 0 {
		goto al
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(p+8)))
	A = Fn1569(m, p, 0, cZ)
	a = m.M
	if A != 0 {
		goto am
	}
	B = -1
	goto e
A:
	B = br
	goto e
al:
	c0 = Fn1574(m, p, bq, r, 0)
	a = m.M
	B = c0
	goto e
am:
	br = Fn1574(m, p, bq, r, A)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto A
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto A
	}
	Fn2144(m, A)
	a = m.M
	B = br
	goto e
ac:
	al = 0
	g = Fn2624(m, 20213584, al)
	a = m.M
	if g == al {
		s = al
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(g+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(g+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(g+20))) = g + 32
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(g+8))) = 0
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+3836)))
	bK = bJ + 4
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	am = g + -8
	*(*int32)(unsafe.Add(a, uint32(bL))) = am
	bM = g + -4
	c8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL | c8&3
	bN = bI + 3824
	c9 = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = bJ
	*(*int32)(unsafe.Add(a, uint32(bK))) = am
	s = g
an:
	if s != 0 {
		goto ao
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bO {
		goto B
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	if bP != 0 {
		goto B
	}
	Fn2144(m, d)
	a = m.M
B:
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bQ {
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bR
	if bR != 0 {
		goto a
	}
	ao = 0
	ap = h
	goto x
ao:
	da = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bS = 0
	an = Fn4967(m, da, bS, d, h, s, bS)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto C
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		goto C
	}
	Fn2144(m, d)
	a = m.M
C:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto D
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto D
	}
	Fn2144(m, h)
	a = m.M
D:
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		aq = an
		goto y
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		aq = an
		goto y
	}
	ao = an
	ap = s
	goto x
}
func Fn5293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, aW, b, aX, ab, ac, n, ad, t, u, aY, aZ, ae, af, ag, a0 int32
	var v, a1, a2, a3, w, ah, a4, ai, a5, aj, J, a6, a7, x, a8, a9 int32
	var ba, K, ak, bb, al, bc, am, y, z, an, bd, be, bf, g, bg, bh int32
	var c, L, bi, bj, ao, ap, aq, ar, o, bk, bl, bm, bn, N, bo, bp int32
	var O, bq, br, bs, as, at, j, bt, au, A, B, bu, av, bv, aw, ax int32
	var p, ay, bw, bx, P, by, Q, az, k, R, bz, bA, aA, aB, S, aC int32
	var T, bB, bC, C, D, aD, aE, f, U, bD, aF, bE, h, aG, E, F int32
	var bF, aH, bG, aI, aJ, q, aK, bH, bI, V, bJ, W, aL, i, X, bK int32
	var bL, aM, aN, Y, bM, aO, bN, aP, r, bO, aQ, bP, aR, bQ, e, Z int32
	var bR, bS, G, bT, bU, bV, bW, aS, aT, bX, bY, bZ, d, H, aU, aV int32
	var I, b0, b1, l, b2 int32
	var s int64
	_, _, _, _, _, _, _, _, _, _, _ = be, bm, bp, br, bt, bD, bS, bU, bV, bX, bZ
	aa = 0
	aW = m.G0
	b = aW - 160
	m.G0 = b
	if l3 == aa {
		ab = aa
		goto w
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	ab = aX
w:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	ac = l2 + -1
	if l3 != 0 {
		goto l
	}
	if l1 == 0 {
		goto l
	}
	if uint32(ac) < 3 {
		t = l1
		goto x
	}
l:
	n = 0
	ad = Fn4244(m, l1, l2, n, l3, 20430984, 1, 3, n, n, b+92)
	a = m.M
	if ad == n {
		l = n
		goto c
	}
	t = ad
x:
	u = 0
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	aZ = Fn516(m, aY, b+48, u)
	a = m.M
	if aZ != 0 {
		l = u
		goto c
	}
	ae = 15
	af = ac + ab
	if af != 0 {
		goto y
	}
	y = ae
	z = -1
h:
	an = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if an == 20198044 {
		goto m
	}
	bd = Fn2627(m, an, 20198044)
	a = m.M
	if bd != 0 {
		goto m
	}
	be = Fn4136(m)
	a = m.M
	g = 0
z:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c = Fn743(m, 32768, 0)
	a = m.M
	if c != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = -1
	d = 0
a:
	if d == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+256)))
	if H == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto i
	}
	Fn2144(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[49])))
	if b0 != 0 {
		goto B
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[49]))) = 1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[50]))) = d
C:
	l = 0
c:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b2 == 0 {
		goto D
	}
	Fn515(m, b+48)
	a = m.M
D:
	m.G0 = b + 160
	return l
y:
	ag = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if ag == 0 {
		J = -1
		goto E
	}
	a0 = m.G0
	v = a0 - 16
	m.G0 = v
	a1 = Fn1653(m, ag, v+12)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if a2 == 0 {
		w = a1
		goto F
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, a3, 16791302)
	a = m.M
	w = -1
F:
	m.G0 = v + 16
	if w != -1 {
		goto G
	}
	ah = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = *(*int32)(unsafe.Add(a, uint32(a4+88)))
	if ai == ah {
		aj = ah
		goto H
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	aj = a5
H:
	if aj != 0 {
		l = u
		goto c
	}
G:
	if af == 1 {
		y = ae
		z = w
		goto h
	}
	J = w
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(t+8)))
	a7 = m.G0
	x = a7 - 16
	m.G0 = x
	a8 = Fn1653(m, a6, x+12)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if a9 == 0 {
		K = a8
		goto I
	}
	ba = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, ba, 16791302)
	a = m.M
	K = -1
I:
	m.G0 = x + 16
	if K != -1 {
		y = K
		z = J
		goto h
	}
	ak = 0
	bb = *(*int32)(unsafe.Add(a, _consts[4]))
	al = *(*int32)(unsafe.Add(a, uint32(bb+88)))
	if al == ak {
		am = ak
		goto J
	}
	bc = *(*int32)(unsafe.Add(a, uint32(al+4)))
	am = bc
J:
	if am != 0 {
		l = u
		goto c
	}
	y = -1
	z = J
	goto h
m:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = bf
	goto z
A:
	L = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if L == 0 {
		ao = c
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if bi == 0 {
		goto K
	}
	bj = *(*int32)(unsafe.Add(a, uint32(L+20)))
	ap = bj
L:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 32768
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 2127
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2128
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	ar = 8
	o = Fn8078(m, b+104, z, ar, y, ar, aq, 17002206, 56)
	a = m.M
	switch o + 4 {
	case 0:
		goto M
	default:
	case 2:
		goto N
	case 4:
		goto O
	}
	bm = Fn8079(m, b+104)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if o == -6 {
		goto P
	}
	N = bn
Q:
	if N != 0 {
		O = N
		goto j
	}
	switch o + 5 {
	case 0:
		O = 16892430
		goto j
	default:
	case 2:
		goto R
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16962484
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	bp = Fn4103(m, bo, 16859088, b)
	a = m.M
	d = c
	goto a
o:
	ap = ao
	goto L
K:
	ao = L + 16
	goto o
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	bs = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bs == 0 {
		goto S
	}
	S = 32768
	aC = 1
T:
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4764(m, T)
	a = m.M
	bB = Fn8084(m, b+104, 4)
	a = m.M
	if T != 0 {
		goto U
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bl = *(*int32)(unsafe.Add(a, uint32(g+12)))
	Fn4116(m, bl, 16893737)
	a = m.M
	d = c
	goto a
M:
	bk = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn4116(m, bk, 16962470)
	a = m.M
	d = c
	goto a
j:
	bq = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16962484
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	br = Fn4103(m, bq, 16855065, b+16)
	a = m.M
	d = c
	goto a
P:
	N = 16899531
	goto Q
R:
	O = 16962193
	goto j
k:
	bY = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn4116(m, bY, 17512544)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = -1
	bZ = Fn8079(m, b+104)
	a = m.M
	d = c
	goto a
S:
	as = 65536
	at = *(*int32)(unsafe.Add(a, uint32(c+260)))
	if at^2147483647 < as {
		goto V
	}
	j = at + as
	au = 256
	A = c + au
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		av = au
		goto W
	}
	bu = *(*int32)(unsafe.Add(a, uint32(B+8)))
	av = bu
W:
	if j <= av {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+268)))
	if bv == 0 {
		p = j
		goto X
	}
	aw = base.I32_div_s(j, int32(4))
	if aw^2147483647 < j {
		goto Y
	}
	ax = aw
Z:
	p = ax + j
X:
	ay = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if B == 0 {
		goto aa
	}
	if ay == 0 {
		goto ab
	}
	bw = Fn643(m, B, p)
	a = m.M
	if bw == 0 {
		goto e
	}
	k = -1
d:
	if k != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if R == 0 {
		aA = c
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if bz == 0 {
		goto ac
	}
	bA = *(*int32)(unsafe.Add(a, uint32(R+20)))
	aB = bA
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 65536
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aB + 32768
	S = 98304
	aC = 2
	goto T
ae:
	k = 0
	goto d
V:
	bt = Fn4137(m)
	a = m.M
	k = -1
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c+260))) = j
	goto ae
Y:
	ax = 0
	goto Z
aa:
	if ay == 0 {
		goto af
	}
	P = Fn640(m, 0, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = P
	if P != 0 {
		goto ag
	}
	k = -1
	goto d
ab:
	bx = Fn779(m, A, p)
	a = m.M
	if bx == 0 {
		goto e
	}
	k = -1
	goto d
q:
	base.MemoryCopy(m, az, c, int32(256))
	goto e
af:
	Q = Fn740(m, 0, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = Q
	if Q != 0 {
		goto ah
	}
	k = -1
	goto d
ag:
	by = *(*int32)(unsafe.Add(a, uint32(P+20)))
	az = by
	goto q
ah:
	az = Q + 16
	goto q
p:
	aB = aA
	goto ad
ac:
	aA = R + 16
	goto p
ai:
	if bB == -2 {
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bC != 0 {
		aP = S
		goto s
	}
	C = S
	D = aC
aj:
	aD = 16
	if uint32(D) < uint32(aD) {
		goto ak
	}
	aE = aD
al:
	f = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[63])))
	if C^2147483647 < f {
		goto k
	}
	if f == 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+260)))
	if f < 0 {
		goto am
	}
	if U^2147483647 < f {
		goto an
	}
	h = U + f
ao:
	aG = 256
	E = c + aG
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 0 {
		aH = aG
		goto ap
	}
	bF = *(*int32)(unsafe.Add(a, uint32(F+8)))
	aH = bF
ap:
	if h <= aH {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+268)))
	if bG == 0 {
		q = h
		goto aq
	}
	aI = base.I32_div_s(h, int32(4))
	if aI^2147483647 < h {
		goto ar
	}
	aJ = aI
as:
	q = aJ + h
aq:
	aK = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if F == 0 {
		goto at
	}
	if aK == 0 {
		goto au
	}
	bH = Fn643(m, F, q)
	a = m.M
	if bH == 0 {
		goto f
	}
	i = -1
b:
	if i != 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if X == 0 {
		aM = c
		goto u
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if bK == 0 {
		goto av
	}
	bL = *(*int32)(unsafe.Add(a, uint32(X+20)))
	aN = bL
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aN + C
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4764(m, Y)
	a = m.M
	bM = Fn8084(m, b+104, 4)
	a = m.M
	if Y != 0 {
		goto ax
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn4781(m, T)
	a = m.M
	goto ai
r:
	bV = Fn8079(m, b+104)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 16962484
	aS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aS != 0 {
		goto ay
	}
	aT = 16914299
az:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aT
	bX = Fn4103(m, bW, 16855065, b+32)
	a = m.M
	d = c
	goto a
s:
	r = Fn8079(m, b+104)
	a = m.M
	if r != 0 {
		goto aA
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aQ = Fn744(m, c, aP-bO)
	a = m.M
	if aQ != 0 {
		l = aQ
		goto c
	}
	d = 0
	goto a
aB:
	aP = aO
	goto s
ak:
	aE = D
	goto al
t:
	i = 0
	goto b
am:
	aF = U + f
	if -1 < aF {
		h = aF
		goto ao
	}
	bE = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bE, 16907595)
	a = m.M
	i = -1
	goto b
an:
	bD = Fn4137(m)
	a = m.M
	i = -1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c+260))) = h
	goto t
ar:
	aJ = 0
	goto as
at:
	if aK == 0 {
		goto aC
	}
	V = Fn640(m, 0, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = V
	if V != 0 {
		goto aD
	}
	i = -1
	goto b
au:
	bI = Fn779(m, E, q)
	a = m.M
	if bI == 0 {
		goto f
	}
	i = -1
	goto b
v:
	base.MemoryCopy(m, aL, c, int32(256))
	goto f
aC:
	W = Fn740(m, 0, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = W
	if W != 0 {
		goto aE
	}
	i = -1
	goto b
aD:
	bJ = *(*int32)(unsafe.Add(a, uint32(V+20)))
	aL = bJ
	goto v
aE:
	aL = W + 16
	goto v
u:
	aN = aM
	goto aw
av:
	aM = X + 16
	goto u
aF:
	if bM == -2 {
		goto r
	}
	aO = f + C
	bN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bN == 0 {
		C = aO
		D = D + 1
		goto aj
	}
	goto aB
ax:
	Fn4781(m, Y)
	a = m.M
	goto aF
aA:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aR = 16887352
	bQ = m.G0
	e = bQ - 32
	m.G0 = e
	if r == -6 {
		goto aG
	}
	Z = bP
aH:
	if Z != 0 {
		G = Z
		goto g
	}
	switch r + 5 {
	case 0:
		G = 16892430
		goto g
	default:
	case 2:
		goto aI
	case 3:
		goto aJ
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	bS = Fn4103(m, bR, 16859088, e)
	a = m.M
aK:
	m.G0 = e + 32
	d = c
	goto a
g:
	bT = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	bU = Fn4103(m, bT, 16855065, e+16)
	a = m.M
	goto aK
aG:
	Z = 16899531
	goto aH
aJ:
	G = 16914299
	goto g
aI:
	G = 16962193
	goto g
ay:
	aT = aS
	goto az
n:
	goto C
B:
	Fn2365(m, d)
	a = m.M
	goto n
}
func Fn5318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, c, i, ag, p, x, y, j, J, z, A, K, ah, q, ai, aj int32
	var ak, r, B, al, L, am, N, O, an, k, s, ao, t, ap, P, Q int32
	var aq, ar, as, at, au, n, C, av, b, R, aw, S, T, f, ax, ay int32
	var o, az, U, u, aA, V, D, g, aB, aC, h, aD, E, aE, F, aF int32
	var aG, aH, aI, e, l, aJ, G, v, aK, aL, aM, aN, W, X, Y, Z int32
	var aO, aP, aa, ab, aQ, aR, aS, H, aT, aU, w, aV, aW, I, ac, ad int32
	var ae, d int32
	_, _, _, _, _ = at, aL, aN, aU, aW
	af = m.G0
	c = af - 112
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	x = l1 + 16
	y = ag + i
e:
	j = 0
	J = Fn4244(m, x, i, l2, j, 20432080, j, 2, j, j, c+60)
	a = m.M
	if J == j {
		d = j
		goto a
	}
	z = J
	A = y
n:
	if A != 0 {
		goto o
	}
	k = 0
	s = 15
f:
	ao = m.G0
	t = ao - 16
	m.G0 = t
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if ap&2 != 0 {
		goto p
	}
	Q = 16917258
q:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	at = Fn4103(m, as, Q, t)
	a = m.M
	n = ar
r:
	m.G0 = t + 16
	C = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[av].(func(*base.Module, int32, int32) int32)(m, l0, C)
	a = m.M
	if b == C {
		d = C
		goto a
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b+84))) = R
	aw = 256
	*(*uint16)(unsafe.Add(a, uint32(b+89))) = uint16(aw)
	*(*int64)(unsafe.Add(a, uint32(b+76))) = 0
	if k == R {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = S + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	T = b + 64
	*(*int32)(unsafe.Add(a, uint32(T))) = k
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 2127
	*(*int32)(unsafe.Add(a, uint32(b+40))) = 2128
	f = b + 8
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	ax = *(*int32)(unsafe.Add(a, _consts[48]))
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(b+68))) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(b+72))) = ax
	o = Fn8094(m, f, s, 17002206, 56)
	a = m.M
	switch o + 4 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	case 4:
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if o == -6 {
		goto v
	}
	H = aS
w:
	if H != 0 {
		w = H
		goto c
	}
	switch o + 5 {
	case 0:
		w = 16892430
		goto c
	default:
	case 2:
		goto x
	case 3:
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16799680
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	aU = Fn4103(m, aT, 16859088, c)
	a = m.M
z:
	I = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		d = I
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		d = I
		goto a
	}
	ae = I
A:
	Fn2144(m, b)
	a = m.M
	d = ae
a:
	m.G0 = c + 112
	return d
m:
	p = l1 + 16
	if p == 0 {
		x = p
		y = i
		goto e
	}
	if 3 <= uint32(i) {
		x = p
		y = i
		goto e
	}
	z = p
	A = i
	goto n
o:
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if K != 0 {
		goto B
	}
	O = 15
C:
	an = *(*int32)(unsafe.Add(a, uint32(z+4)))
	k = an
	s = O
	goto f
B:
	ah = m.G0
	q = ah - 16
	m.G0 = q
	ai = Fn1653(m, K, q+12)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aj == 0 {
		r = ai
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, ak, 16791302)
	a = m.M
	r = -1
D:
	m.G0 = q + 16
	if r != -1 {
		goto E
	}
	B = 0
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	L = *(*int32)(unsafe.Add(a, uint32(al+88)))
	if L == B {
		N = B
		goto F
	}
	am = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = am
F:
	if N != 0 {
		d = B
		goto a
	}
E:
	if A == 1 {
		k = 0
		s = r
		goto f
	}
	O = r
	goto C
G:
	au = *(*int32)(unsafe.Add(a, uint32(P+12)))
	n = au
	goto r
p:
	P = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if P != 0 {
		goto G
	}
	Q = 16923433
	goto q
s:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn4116(m, aR, 16799633)
	a = m.M
	d = aQ
	goto a
t:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aP, 16878069)
	a = m.M
	d = aO
	goto a
u:
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(b+88))) = uint8(az)
	if !(s <= -1) {
		d = b
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == 0 {
		d = b
		goto a
	}
	u = 0
	aA = Fn516(m, U, c+68, u)
	a = m.M
	if aA == -1 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+68))
	D = *(*int32)(unsafe.Add(a, uint32(c)+76))
	g = -2
	if f == 0 {
		e = g
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aB == 0 {
		e = g
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if aC == 0 {
		e = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if h == 0 {
		e = g
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if aD != f {
		e = g
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 31 < uint32(E+-16180) {
		e = g
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aE == 0 {
		goto H
	}
	if E == 16190 {
		goto k
	}
	e = g
b:
	l = e
I:
	Fn515(m, c+68)
	a = m.M
	if l == 0 {
		goto J
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if l == -6 {
		goto K
	}
	G = aJ
L:
	if G != 0 {
		v = G
		goto d
	}
	switch l + 5 {
	case 0:
		v = 16892430
		goto d
	default:
	case 2:
		goto M
	case 3:
		goto N
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16798153
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	aN = Fn4103(m, aM, 16859088, c+32)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		d = u
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X == 0 {
		ae = u
		goto A
	}
	d = u
	goto a
l:
	aI = Fn8096(m, f, V+D, D)
	a = m.M
	if aI == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16210
	l = -4
	goto I
k:
	F = 0
	aF = Fn8073(m, F, F, F)
	a = m.M
	aG = Fn8073(m, aF, V, D)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if aG != aH {
		e = -3
		goto b
	}
	goto l
H:
	if E != 16190 {
		goto l
	}
	goto k
O:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	e = 0
	goto b
J:
	d = b
	goto a
d:
	aK = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 16798153
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	aL = Fn4103(m, aK, 16855065, c+48)
	a = m.M
	goto j
K:
	G = 16899531
	goto L
N:
	v = 16914299
	goto d
M:
	v = 16962193
	goto d
c:
	aV = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 16799680
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	aW = Fn4103(m, aV, 16855065, c+16)
	a = m.M
	goto z
v:
	H = 16899531
	goto w
y:
	w = 16914299
	goto c
x:
	w = 16962193
	goto c
}
func Fn5364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, c, aO, x, R, q, ad, r, S, s, T, aP, d, ae, y, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, z, t, U, af int32
	var a3, A, a4, a5, a6, B, ag, a7, ah, a8, ai, V, aj, a9, ba, C int32
	var bb, bc, bd, W, ak, be, al, bf, am, g, h, an, bg, bh, ao, D int32
	var ap, bi, k, bj, bk, bl, X, bm, bn, bo, Y, bp, bq, aq, ar, br int32
	var bs, bt, bu, bv, bw, bx, as, f, by, bz, bA, at, E, au, bB, Z int32
	var F, bC, av, b, bD, G, bE, aa, H, bF, aw, e, bG, bH, u, bI int32
	var ax, bJ, I, bK, ay, az, bL, bM, n, bN, l, bO, bP, aA, aB, bQ int32
	var aC, aD, bR, o, J, bS, v, bT, bU, K, bV, aE, bW, aF, bX, bY int32
	var bZ, b0, aG, aH, i, b1, b2, aI, b3, aJ, b4, b5, L, N, ab, O int32
	var b6, aK, b7, w, b8, b9, P, ca, aL, cb, cc, p, cd, aM, j int32
	var ce, cf, ac, Q, cg, ch, ci, cj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aV, aX, a2, bh, bm, bu, bx, bz, bC, bF, bG, bI, bK, bT, bV, bY
	_, _, _, _, _ = b2, b6, b8, ca, cc
	aN = m.G0
	c = aN - 64
	m.G0 = c
	if l3 == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	R = l2 + aO + -2
h:
	q = 0
	ad = Fn4244(m, l1, l2, q, l3, 20434328, 2, 4, q, q, c+32)
	a = m.M
	if ad == q {
		j = q
		goto a
	}
	r = ad
	S = R
p:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	T = 0
	ce = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ce
	cf = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cf
	aP = m.G0
	d = aP - 64
	m.G0 = d
	ae = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if ae != 0 {
		goto q
	}
	y = 16992139
r:
	aQ = Fn559(m, s)
	a = m.M
	if aQ == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 0
	ac = Fn1673(m, s, d+60)
	a = m.M
	if ac != -1 {
		goto t
	}
	aR = Fn4117(m)
	a = m.M
	if aR != 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if aS != 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d+32))) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 9223372036854775807
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[16]))
	aV = Fn4103(m, aU, 16981156, d+16)
	a = m.M
	z = aT
d:
	m.G0 = d + 64
	if z == 0 {
		j = T
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(c)+56))
	t = *(*int32)(unsafe.Add(a, uint32(r+4)))
	U = -1
	if S == 0 {
		g = U
		h = U
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if af == 0 {
		V = -1
		goto u
	}
	a3 = m.G0
	A = a3 - 16
	m.G0 = A
	a4 = Fn1653(m, af, A+12)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if a5 == 0 {
		B = a4
		goto v
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, a6, 16791302)
	a = m.M
	B = -1
v:
	m.G0 = A + 16
	if B != -1 {
		goto w
	}
	ag = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = *(*int32)(unsafe.Add(a, uint32(a7+88)))
	if ah == ag {
		ai = ag
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = a8
x:
	if ai != 0 {
		j = T
		goto a
	}
w:
	if S == 1 {
		g = -1
		h = B
		goto e
	}
	V = B
u:
	aj = 12
	a9 = *(*int32)(unsafe.Add(a, uint32(r+aj)))
	ba = m.G0
	C = ba - 16
	m.G0 = C
	bb = Fn1653(m, a9, C+aj)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bc == 0 {
		W = bb
		goto y
	}
	bd = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, bd, 16791302)
	a = m.M
	W = -1
y:
	m.G0 = C + 16
	if W != -1 {
		g = W
		h = V
		goto e
	}
	ak = 0
	be = *(*int32)(unsafe.Add(a, _consts[4]))
	al = *(*int32)(unsafe.Add(a, uint32(be+88)))
	if al == ak {
		am = ak
		goto z
	}
	bf = *(*int32)(unsafe.Add(a, uint32(al+4)))
	am = bf
z:
	if am != 0 {
		j = T
		goto a
	}
	g = -1
	h = V
e:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = -1
	if -1 < g|h {
		aq = U
		goto A
	}
	an = 0
	bg = *(*int32)(unsafe.Add(a, _consts[66]))
	bh = Fn5125(m, bg, 1)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, _consts[67]))
	if ao == an {
		goto B
	}
	D = ao
C:
	cg = *(*int64)(unsafe.Add(a, uint32(D+8)))
	if cg == Q {
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	if ap != 0 {
		D = ap
		goto C
	}
B:
	bi = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn5124(m, bi)
	a = m.M
	Y = -14
k:
	bp = Fn5359(m, Y, l0, Q)
	a = m.M
	if bp != 0 {
		j = an
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aq = bq
A:
	if h < 0 {
		ar = aq
		goto E
	}
	if 3 <= uint32(h+-1) {
		goto F
	}
	ar = h
E:
	if 0 <= g {
		goto G
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+48))
	as = br
H:
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	if f != 0 {
		goto I
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 64
	return j
o:
	x = l2 + -2
	if l1 == 0 {
		R = x
		goto h
	}
	if uint32(x) < 3 {
		r = l1
		S = x
		goto p
	}
	R = x
	goto h
q:
	y = ae
	goto r
s:
	aY = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aZ
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[6]))
	a2 = Fn4103(m, a1, 16855829, d)
	a = m.M
	z = a0
	goto d
J:
	*(*int64)(unsafe.Add(a, uint32(c+56))) = ac
	z = 1
	goto d
i:
	z = 0
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = s
	aW = *(*int32)(unsafe.Add(a, _consts[5]))
	aX = Fn4103(m, aW, 16980872, d+48)
	a = m.M
	goto i
t:
	if -1 < ac {
		goto J
	}
	goto j
D:
	k = *(*int32)(unsafe.Add(a, uint32(D+20)))
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bj + 1
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn5124(m, bl)
	a = m.M
	ch = *(*int64)(unsafe.Add(a, uint32(k+28)))
	*(*int64)(unsafe.Add(a, uint32(c+48))) = ch
	X = *(*int32)(unsafe.Add(a, _consts[66]))
	if X != bk {
		bm = Fn5125(m, X, 1)
		a = m.M
		bn = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = bn + -1
		Fn5124(m, X)
		a = m.M
		Y = 0
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bo + -1
	Y = 0
	goto k
F:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[5]))
	bx = Fn4103(m, bw, 16957022, c+16)
	a = m.M
	j = bv
	goto a
G:
	if uint32(g) < 2 {
		as = g
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[5]))
	bu = Fn4103(m, bt, 16957093, c)
	a = m.M
	j = bs
	goto a
I:
	by = *(*int32)(unsafe.Add(a, _consts[66]))
	bz = Fn4595(m, by, -1, 0)
	a = m.M
	bA = 0
	at = *(*int32)(unsafe.Add(a, _consts[67]))
	if at == bA {
		goto K
	}
	E = at
L:
	ci = *(*int64)(unsafe.Add(a, uint32(E+8)))
	if ci == Q {
		goto M
	}
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if au != 0 {
		E = au
		goto L
	}
K:
	bB = 0
	Z = *(*int32)(unsafe.Add(a, _consts[66]))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bC = base.B2i32(F == 1)
	if F == 1 {
		goto N
	}
	av = F
O:
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(av)
	if F == 1 {
		goto P
	}
	Fn4611(m, Z)
	a = m.M
P:
	p = -14
b:
	cd = Fn5359(m, p, l0, Q)
	a = m.M
	if cd != 0 {
		goto Q
	}
	aM = 20198636
R:
	j = aM
	goto a
M:
	b = *(*int32)(unsafe.Add(a, uint32(E+20)))
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bD + G
	bE = 0
	aa = *(*int32)(unsafe.Add(a, _consts[66]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bF = base.B2i32(H == G)
	if H == G {
		goto S
	}
	aw = H
T:
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aw)
	if H == G {
		goto U
	}
	Fn4611(m, aa)
	a = m.M
U:
	e = Fn2359(m, 1, 24)
	a = m.M
	if e != 0 {
		goto V
	}
	bG = Fn4137(m)
	a = m.M
V:
	if e != 0 {
		goto W
	}
	bH = 0
	u = *(*int32)(unsafe.Add(a, _consts[66]))
	if u == bH {
		goto X
	}
	bI = Fn4595(m, u, -1, 0)
	a = m.M
	ax = -1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ + ax
	I = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	bK = base.B2i32(I == 1)
	if I == 1 {
		goto Y
	}
	ay = I
Z:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ay)
	if I == 1 {
		goto aa
	}
	Fn4611(m, u)
	a = m.M
aa:
	p = ax
	goto b
N:
	av = bB
	goto O
S:
	aw = bE
	goto T
W:
	switch as {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
	bR = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, f, bR, 16878099)
	a = m.M
ad:
	o = -1
c:
	J = o
f:
	if J == 0 {
		goto ae
	}
	bS = 0
	v = *(*int32)(unsafe.Add(a, _consts[66]))
	if v == bS {
		goto af
	}
	bT = Fn4595(m, v, -1, 0)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bU + -1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bV = base.B2i32(K == 1)
	if K == 1 {
		goto ag
	}
	aE = K
ah:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aE)
	if K == 1 {
		goto l
	}
	Fn4611(m, v)
	a = m.M
l:
	Fn2361(m, e)
	a = m.M
	p = -1
	goto b
X:
	az = -1
	bL = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bL + az
	p = az
	goto b
Y:
	ay = 0
	goto Z
ae:
	aF = b + 4
	bX = *(*int32)(unsafe.Add(a, uint32(aF)))
	bY = Fn4595(m, bX, -1, 0)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if bZ != 0 {
		goto ai
	}
	L = -14
	N = 0
g:
	ab = *(*int32)(unsafe.Add(a, uint32(aF)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	b6 = base.B2i32(O == 1)
	if O == 1 {
		goto aj
	}
	aK = O
ak:
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aK)
	if O == 1 {
		goto al
	}
	Fn4611(m, ab)
	a = m.M
al:
	b7 = 0
	w = *(*int32)(unsafe.Add(a, _consts[66]))
	if w == b7 {
		goto am
	}
	b8 = Fn4595(m, w, -1, 0)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b9 + -1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ca = base.B2i32(P == 1)
	if P == 1 {
		goto an
	}
	aL = P
ao:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aL)
	if P == 1 {
		goto m
	}
	Fn4611(m, w)
	a = m.M
m:
	if N != 0 {
		p = 0
		goto b
	}
	cc = Fn4035(m, e, 0)
	a = m.M
	Fn2361(m, e)
	a = m.M
	p = L
	goto b
ac:
	n = 0
	bN = Fn4034(m, f, t, 1, e)
	a = m.M
	if bN == n {
		o = n
		goto c
	}
	l = Fn4110(m, f)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if bO != 20184656 {
		goto n
	}
	bP = Fn4027(m, f, t, e)
	a = m.M
	if bP != 0 {
		goto ap
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		o = n
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		o = n
		goto c
	}
	Fn2144(m, l)
	a = m.M
	J = 0
	goto f
ab:
	bM = Fn4034(m, f, t, 0, e)
	a = m.M
	J = bM
	goto f
n:
	bQ = Fn4037(m, f, t, e)
	a = m.M
	if bQ != 0 {
		goto aq
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		o = n
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		o = n
		goto c
	}
	Fn2144(m, l)
	a = m.M
	J = 0
	goto f
ap:
	Fn4109(m, f)
	a = m.M
	goto n
aq:
	Fn4100(m, f, l)
	a = m.M
	goto ad
af:
	bW = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bW + -1
	goto l
ag:
	aE = 0
	goto ah
ai:
	b0 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aG = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if aG < 1 {
		goto ar
	}
	aH = aG
as:
	if !(b0 < aH) {
		L = -22
		N = 0
		goto g
	}
	i = Fn2358(m, 24)
	a = m.M
	if i != 0 {
		goto at
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[4]))
	b2 = Fn1132(m, b1)
	a = m.M
	L = -1
	N = 0
	goto g
ar:
	aH = 2147483647
	goto as
at:
	cj = *(*int64)(unsafe.Add(a, uint32(e+8)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(i))) = cj
	aI = b + 16
	b3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = b3 + 1
	aJ = b + 20
	b4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if b4 != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i
av:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	L = 0
	N = 1
	goto g
au:
	b5 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	*(*int32)(unsafe.Add(a, uint32(b5+16))) = i
	goto av
aj:
	aK = 0
	goto ak
am:
	cb = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cb + -1
	goto m
an:
	aL = 0
	goto ao
Q:
	aM = 0
	goto R
}
func Fn5445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, n, L, aF, o, aG, r, aH, N, O, s, P, Q, aI, t, aJ int32
	var R, aK, aL, aM, aN, u, v, S, i, w, x, T, U, V, y, W int32
	var aO, X, z, A, aP, j, B, C, D, Y, Z, aa, E, ab, aQ, ac int32
	var F, G, ad, H, h, ae, af, ag, ah, aR, ai, aj, aS, aT, ak, k int32
	var aU, l, d, al, am, aV, p, aW, aX, b, aY, aZ, e, an, ao, ap int32
	var aq, ar, as, at, au, I, J, a0, av, aw, ax, ay, a1, g, az, aA int32
	var aB, aC, f, q, aD, aE, c int32
	_ = aN
	K = l0 + 4
	n = *(*int32)(unsafe.Add(a, uint32(K)))
	L = 20434968
	aF = m.G0
	o = aF - 16
	m.G0 = o
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(n+85))))
	if aG&2 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(n+448)))
	if r == 0 {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r+44)))
	if aH == L {
		u = r
		goto k
	}
v:
	N = *(*int32)(unsafe.Add(a, uint32(n+172)))
	O = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if O < 2 {
		goto j
	}
	s = N + 20
	P = O + -1
w:
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Q+85))))
	if aI&2 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(Q+448)))
	if t == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t+44)))
	if aJ == L {
		u = t
		goto k
	}
l:
	R = P + -1
	if R != 0 {
		s = s + 4
		P = R
		goto w
	}
j:
	aK = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[6]))
	aN = Fn4103(m, aM, 16923199, o)
	a = m.M
	u = aL
k:
	m.G0 = o + 16
	v = *(*int32)(unsafe.Add(a, uint32(K)))
	S = *(*int32)(unsafe.Add(a, uint32(u+12)))
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	if v == i {
		j = i
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(v+172)))
	if w != 0 {
		goto x
	}
	x = v
y:
	if x != i {
		goto z
	}
	A = 1
n:
	if A != 0 {
		goto A
	}
	return 20199428
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if B == j {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(B+172)))
	if C != 0 {
		goto B
	}
	D = B
C:
	if D != j {
		goto D
	}
	G = 1
p:
	if G != 0 {
		goto o
	}
	return 20199428
A:
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	j = aP
	goto m
h:
	A = z
	goto n
x:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if V < 1 {
		z = U
		goto h
	}
	y = w + 16
	W = V
E:
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if aO == i {
		goto F
	}
	X = W + -1
	if X == 0 {
		z = U
		goto h
	}
	y = y + 4
	W = X
	goto E
G:
	z = base.B2i32(i == 20217688)
	goto h
z:
	T = *(*int32)(unsafe.Add(a, uint32(x+128)))
	if T != 0 {
		x = T
		goto y
	}
	goto G
F:
	A = 1
	goto n
o:
	ad = 8
	H = *(*int32)(unsafe.Add(a, uint32(l1+ad)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+ad)))
	if l2&-2 != 2 {
		goto q
	}
	if h == H {
		goto q
	}
	if l2 != 2 {
		goto H
	}
	ae = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741823 < ae {
		c = 20150632
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = ae + 1
	return 20150632
i:
	G = F
	goto p
B:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if aa < 1 {
		F = Z
		goto i
	}
	E = C + 16
	ab = aa
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if aQ == j {
		goto J
	}
	ac = ab + -1
	if ac == 0 {
		F = Z
		goto i
	}
	E = E + 4
	ab = ac
	goto I
K:
	F = base.B2i32(j == 20217688)
	goto i
D:
	Y = *(*int32)(unsafe.Add(a, uint32(D+128)))
	if Y != 0 {
		D = Y
		goto C
	}
	goto K
J:
	G = 1
	goto p
a:
	return c
q:
	ag = 20
	ah = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1+ag)))
	if ah != aR {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	if ai == 0 {
		goto r
	}
	aj = 12
	aS = *(*int32)(unsafe.Add(a, uint32(l0+aj)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1+aj)))
	if h < H {
		goto L
	}
	ak = H
M:
	k = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, aS, aT, ak)
	a = m.M
	if k != 0 {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = aU
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	switch l2 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto d
	case 3:
		goto b
	case 4:
		goto Q
	case 5:
		goto R
	default:
		c = 0
		goto a
	}
H:
	af = *(*int32)(unsafe.Add(a, _consts[69]))
	if 1073741823 < af {
		c = 20150616
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = af + 1
	return 20150616
r:
	if h < 1 {
		f = h
		goto f
	}
	am = l1 + 8
	aV = *(*int32)(unsafe.Add(a, uint32(am)))
	if aV < 1 {
		f = h
		goto f
	}
	p = 0
S:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	b = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, l0, p)
	a = m.M
	if b != 0 {
		goto T
	}
	return 0
N:
	l = 20150616
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto e
	case 3:
		d = l
		goto c
	case 4:
		goto W
	case 5:
		goto X
	default:
		c = 0
		goto a
	}
L:
	ak = h
	goto M
c:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al <= 1073741823 {
		goto Y
	}
	return d
e:
	d = 20150632
	goto c
V:
	if k < 1 {
		d = l
		goto c
	}
	goto e
X:
	if k < 0 {
		goto e
	}
	d = l
	goto c
W:
	if k < 1 {
		goto e
	}
	d = l
	goto c
U:
	if -1 < k {
		goto e
	}
	d = l
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
	return d
Z:
	switch l2 + -2 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	a1 = Fn2159(m, b, e, l2)
	a = m.M
	g = a1
g:
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	if aA != 0 {
		goto s
	}
	Fn2144(m, b)
	a = m.M
s:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		c = g
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		c = g
		goto a
	}
	Fn2144(m, e)
	a = m.M
	c = g
	goto a
T:
	aY = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	e = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, l1, p)
	a = m.M
	if e != 0 {
		goto ac
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if an <= 1073741823 {
		goto ad
	}
	return 0
ac:
	ap = Fn2162(m, b, e, 2)
	a = m.M
	if ap == 0 {
		goto Z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar != 0 {
		goto t
	}
	Fn2144(m, b)
	a = m.M
t:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto u
	}
	Fn2144(m, e)
	a = m.M
u:
	au = 0
	if ap < au {
		c = au
		goto a
	}
	I = p + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if J <= I {
		f = J
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a0 <= I {
		f = J
		goto f
	}
	p = I
	goto S
ad:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		return 0
	}
	Fn2144(m, b)
	a = m.M
	return 0
ab:
	ax = 20150616
	ay = *(*int32)(unsafe.Add(a, _consts[69]))
	if 1073741823 < ay {
		g = ax
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = ay + 1
	g = ax
	goto g
aa:
	av = 20150632
	aw = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741823 < aw {
		g = av
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = aw + 1
	g = av
	goto g
d:
	aE = *(*int32)(unsafe.Add(a, _consts[69]))
	if 1073741823 < aE {
		c = 20150616
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = aE + 1
	return 20150616
b:
	aD = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741823 < aD {
		c = 20150632
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = aD + 1
	return 20150632
O:
	if f < q {
		goto d
	}
	goto b
P:
	if q < f {
		goto b
	}
	goto d
R:
	if q <= f {
		goto d
	}
	goto b
Q:
	if q < f {
		goto d
	}
	goto b
	goto b
}
func Fn5608(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bz, b, bA, bB, bC, ab, bD, D, ac, d, ad, bE, E, ae, F, G int32
	var af, ag, ah, H, ai, bF, aj, I, J, ak, al, f, s, bG, am, an int32
	var K, L, ao, ap, aq, N, ar, bH, as, O, P, bI, t, at, bJ, bK int32
	var Q, bL, bM, bN, p, bO, bP, au, av, bQ, bR, bS, q, aw, bT, ax int32
	var u, ay, az, bU, aA, aB, bV, bW, aC, bX, i, R, bY, bZ, v, b0 int32
	var w, x, aD, g, aE, aF, aG, aH, aI, aJ, b1, aK, y, aL, aM, b2 int32
	var b3, b4, b5, aN, aO, b6, j, aP, b7, b8, aQ, b9, ca, aR, cb, k int32
	var aS, cc, cd, aT, c, aU, S, aV, ce, aW, cf, aX, cg, T, ch, ci int32
	var aY, cj, l, aZ, ck, cl, z, a0, a1, a2, a3, cm, cn, co, n, a4 int32
	var cp, cq, a5, h, a6, cr, a7, A, a8, a9, ba, cs, U, bb, ct, V int32
	var cu, bc, bd, be, bf, r, bg, W, cv, bh, bi, cw, o, bj, bk, X int32
	var bl, cx, cy, cz, Y, bm, e, bn, bo, cA, Z, cB, bp, bq, br, bs int32
	var bt, bu, cC, bv, cD, cE, cF, bw, B, bx, by int32
	var C, aa, cG int64
	_, _ = bK, b0
	bz = m.G0
	b = bz - 64
	m.G0 = b
	bA = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if bA != 0 {
		goto d
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = bC + 88
	bD = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bB
	D = l0 + 8
	ac = Fn5617(m, D, l1)
	a = m.M
	if ac != 0 {
		r = ac
		goto n
	}
	d = Fn2362(m, 48)
	a = m.M
	if d != 0 {
		goto z
	}
	ad = l0 + 20
	bE = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bE | 256
e:
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[4]))
	bw = cF + 88
	B = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bD
	if B == cE {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bx {
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = by
	if by != 0 {
		goto d
	}
	Fn2144(m, B)
	a = m.M
d:
	m.G0 = b + 64
	return
n:
	bg = l0 + 16
	W = *(*int32)(unsafe.Add(a, uint32(bg)))
	if W == 0 {
		goto A
	}
	cv = *(*int32)(unsafe.Add(a, uint32(W+16)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = cv
	o = W
B:
	*(*int64)(unsafe.Add(a, uint32(o+8))) = 0
	bj = 20
	*(*int32)(unsafe.Add(a, uint32(o+bj))) = r
	bk = l0 + 12
	X = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = X
	bl = r + 40
	cx = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = cx + 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = o
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bj))))
	if cy&2 == 0 {
		goto f
	}
	if X == 0 {
		goto f
	}
	cz = *(*int32)(unsafe.Add(a, uint32(X+20)))
	Y = cz + 44
	bm = Fn5617(m, Y, r)
	a = m.M
	if bm != 0 {
		bt = bm
		goto C
	}
	e = Fn2362(m, 48)
	a = m.M
	if e == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(e+16))) = aa
	*(*int64)(unsafe.Add(a, uint32(e+24))) = aa
	*(*int64)(unsafe.Add(a, uint32(e+32))) = aa
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(e+40))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bo == bn {
		bs = Y
		goto E
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = bo
F:
	cB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(cA) < uint32(cB) {
		goto G
	}
	bp = 8
H:
	bq = Z + bp
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if br != 0 {
		Z = br
		goto F
	}
	bs = bq
E:
	*(*int64)(unsafe.Add(a, uint32(e+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(bs))) = e
	bt = e
C:
	bu = bt + 40
	cC = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = cC + 1
f:
	cG = Fn5614(m, l0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(o))) = cG
	goto e
z:
	E = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if E == 20197256 {
		goto o
	}
	ae = 20197256
	F = *(*int32)(unsafe.Add(a, uint32(E+172)))
	if F != 0 {
		goto I
	}
	G = E
J:
	if G != ae {
		goto K
	}
	J = 1
p:
	if J != 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ak {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak + 1
L:
	U = l2
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	C = 0
	*(*int64)(unsafe.Add(a, uint32(d+16))) = C
	*(*int32)(unsafe.Add(a, uint32(d+12))) = U
	*(*int64)(unsafe.Add(a, uint32(d+24))) = C
	*(*int64)(unsafe.Add(a, uint32(d+32))) = C
	*(*int64)(unsafe.Add(a, uint32(d+40))) = C
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if bb == 0 {
		bf = D
		goto M
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	V = bb
N:
	cu = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(ct) < uint32(cu) {
		goto O
	}
	bc = 8
P:
	bd = V + bc
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if be != 0 {
		V = be
		goto N
	}
	bf = bd
M:
	*(*int64)(unsafe.Add(a, uint32(d+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(bf))) = d
	r = d
	goto n
o:
	al = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if al != 0 {
		goto Q
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if f == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if bG&16 == 0 {
		goto R
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		c = f
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
	c = f
r:
	aU = 16835801
	S = 0
	aV = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aV&64 == S {
		T = S
		goto s
	}
	ce = Fn12685(m, aU)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ce != aW {
		T = S
		goto s
	}
	if aV&32 == 0 {
		goto S
	}
	aX = c + 20
T:
	cg = Fn12675(m, aX, aU, aW)
	a = m.M
	T = base.B2i32(cg == 0)
s:
	if T != 0 {
		goto U
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	aY = b + 16
	cj = m.G0
	l = cj - 48
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aY
	aZ = l + 12
	Fn2994(m, aZ)
	a = m.M
	ck = Fn3065(m, aZ, 16997341, aY)
	a = m.M
	if -1 < ck {
		goto V
	}
	Fn2998(m, l+12)
	a = m.M
	z = 0
W:
	m.G0 = l + 48
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		h = z
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		h = z
		goto b
	}
	Fn2144(m, c)
	a = m.M
	h = z
b:
	if h != 0 {
		U = h
		goto q
	}
	a6 = 0
	cr = *(*int32)(unsafe.Add(a, _consts[4]))
	a7 = cr + 88
	A = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6
	if A == a6 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto g
	}
	Fn2144(m, A)
	a = m.M
g:
	Fn2365(m, d)
	a = m.M
	ba = l0 + 20
	cs = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = cs | 256
	goto e
h:
	J = I
	goto p
I:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if ah < 1 {
		I = ag
		goto h
	}
	H = F + 16
	ai = ah
X:
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if bF == ae {
		goto Y
	}
	aj = ai + -1
	if aj == 0 {
		I = ag
		goto h
	}
	H = H + 4
	ai = aj
	goto X
Z:
	I = 0
	goto h
K:
	af = *(*int32)(unsafe.Add(a, uint32(G+128)))
	if af != 0 {
		G = af
		goto J
	}
	goto Z
Y:
	J = 1
	goto p
a:
	cm = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cn
	co = m.G0
	n = co - 48
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b
	a4 = n + 12
	Fn2994(m, a4)
	a = m.M
	cp = Fn3065(m, a4, 16997336, b)
	a = m.M
	if -1 < cp {
		goto aa
	}
	Fn2998(m, n+12)
	a = m.M
	a5 = 0
ab:
	m.G0 = n + 48
	h = a5
	goto b
Q:
	bU = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	aA = *(*int32)(unsafe.Add(a, uint32(bU)))
	aB = Fn12685(m, aA)
	a = m.M
	if -1 < aB {
		goto ac
	}
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, bW, 16900328)
	a = m.M
	i = bV
ad:
	R = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if i == 0 {
		goto t
	}
	bY = *(*int32)(unsafe.Add(a, uint32(al+4)))
	bZ = m.G0
	v = bZ - 16
	m.G0 = v
	b0 = Fn2629(m, bY, i, v+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w == 1 {
		g = 0
		goto i
	}
	if w&1 != 0 {
		goto ae
	}
	g = w
i:
	m.G0 = v + 16
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto u
	}
	Fn2144(m, i)
	a = m.M
u:
	if g == 0 {
		goto t
	}
	aG = Fn2153(m, g)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto v
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto v
	}
	Fn2144(m, g)
	a = m.M
v:
	if aG != 0 {
		U = aG
		goto q
	}
t:
	aJ = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[4]))
	aK = b1 + 88
	y = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ
	if y == aJ {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto j
	}
	Fn2144(m, y)
	a = m.M
j:
	if R == 0 {
		goto w
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2+87))))
	if b3&16 == 0 {
		goto w
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	aN = 48
	aO = b + aN
	b6 = m.G0
	j = b6 - aN
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aO
	aP = j + 12
	Fn2994(m, aP)
	a = m.M
	b7 = Fn3065(m, aP, 16997349, aO)
	a = m.M
	if -1 < b7 {
		goto af
	}
	Fn2998(m, j+12)
	a = m.M
	aQ = 0
ag:
	m.G0 = j + 48
	h = aQ
	goto b
R:
	if s == 20198044 {
		goto ah
	}
	an = 20198044
	K = *(*int32)(unsafe.Add(a, uint32(s+172)))
	if K != 0 {
		goto ai
	}
	L = s
aj:
	if L != an {
		goto ak
	}
	P = 1
x:
	if P == 0 {
		goto a
	}
ah:
	bI = m.G0
	t = bI - 16
	m.G0 = t
	at = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if at == 20198044 {
		goto y
	}
	bJ = Fn2627(m, at, 20198044)
	a = m.M
	if bJ != 0 {
		goto y
	}
	bK = Fn4136(m)
	a = m.M
	q = 0
k:
	m.G0 = t + 16
	if q != 0 {
		c = q
		goto r
	}
	aw = 0
	bT = *(*int32)(unsafe.Add(a, _consts[4]))
	ax = bT + 88
	u = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	if u == aw {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto l
	}
	Fn2144(m, u)
	a = m.M
l:
	goto a
m:
	P = O
	goto x
ai:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if aq < 1 {
		O = ap
		goto m
	}
	N = K + 16
	ar = aq
al:
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	if bH == an {
		goto am
	}
	as = ar + -1
	if as == 0 {
		O = ap
		goto m
	}
	N = N + 4
	ar = as
	goto al
an:
	O = 0
	goto m
ak:
	ao = *(*int32)(unsafe.Add(a, uint32(L+128)))
	if ao != 0 {
		L = ao
		goto aj
	}
	goto an
am:
	P = 1
	goto x
y:
	Q = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if Q == 0 {
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL+87))))
	if bM&32 == 0 {
		goto c
	}
	bN = Fn1799(m, Q, 20280032, t+12)
	a = m.M
	if bN < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(p+4)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO+87))))
	if bP&16 != 0 {
		q = p
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto c
	}
	Fn2144(m, p)
	a = m.M
c:
	bQ = Fn4117(m)
	a = m.M
	if bQ != 0 {
		q = 0
		goto k
	}
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bS, 16922882)
	a = m.M
	q = bR
	goto k
ac:
	aC = 0
	bX = Fn3050(m, aA, aB, 1, aC, aC)
	a = m.M
	i = bX
	goto ad
ae:
	x = w & -2
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		g = x
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aD + 1
	g = x
	goto i
w:
	b9 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ca
	aR = b + 32
	cb = m.G0
	k = cb - 48
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aR
	aS = k + 12
	Fn2994(m, aS)
	a = m.M
	cc = Fn3065(m, aS, 16997396, aR)
	a = m.M
	if -1 < cc {
		goto ao
	}
	Fn2998(m, k+12)
	a = m.M
	aT = 0
ap:
	m.G0 = k + 48
	h = aT
	goto b
af:
	b8 = Fn3011(m, j+12)
	a = m.M
	aQ = b8
	goto ag
ao:
	cd = Fn3011(m, k+12)
	a = m.M
	aT = cd
	goto ap
U:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
S:
	cf = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aX = cf
	goto T
V:
	cl = Fn3011(m, l+12)
	a = m.M
	z = cl
	goto W
aa:
	cq = Fn3011(m, n+12)
	a = m.M
	a5 = cq
	goto ab
O:
	bc = 4
	goto P
A:
	bh = Fn2362(m, 24)
	a = m.M
	if bh != 0 {
		o = bh
		goto B
	}
	bi = l0 + 20
	cw = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = cw | 256
	goto e
D:
	bv = l0 + 20
	cD = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = cD | 256
	goto f
G:
	bp = 4
	goto H
}
func Fn6303(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, az, aA, aB, b, c, w, x, y, d, z, A, B, e, C, D int32
	var E, f, F, G, H, g, I, J, K, h, L, N, O, i, P, Q int32
	var R, j, S, T, U, k, V, W, X, l, Y, Z, aa, n, ab, ac int32
	var ad, o, ae, af, ag, p, ah, ai, aj, q, ak, al, am, r, an, ao int32
	var ap, s, aq, ar, as, t, at, au, av, u, aw, ax, ay int32
	_ = aA
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if v == 20198044 {
		goto s
	}
	az = Fn2627(m, v, 20198044)
	a = m.M
	if az != 0 {
		goto s
	}
	aA = Fn4136(m)
	a = m.M
	b = 0
t:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
a:
	y = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
b:
	B = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
c:
	E = b + 12
	f = *(*int32)(unsafe.Add(a, uint32(E)))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
d:
	H = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
e:
	K = b + 28
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto f
	}
	Fn2144(m, h)
	a = m.M
f:
	O = b + 32
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	if i == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto g
	}
	Fn2144(m, i)
	a = m.M
g:
	R = b + 40
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	if j == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto h
	}
	Fn2144(m, j)
	a = m.M
h:
	U = b + 36
	k = *(*int32)(unsafe.Add(a, uint32(U)))
	if k == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto i
	}
	Fn2144(m, k)
	a = m.M
i:
	X = b + 44
	l = *(*int32)(unsafe.Add(a, uint32(X)))
	if l == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto j
	}
	Fn2144(m, l)
	a = m.M
j:
	aa = b + 24
	n = *(*int32)(unsafe.Add(a, uint32(aa)))
	if n == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto k
	}
	Fn2144(m, n)
	a = m.M
k:
	ad = b + 20
	o = *(*int32)(unsafe.Add(a, uint32(ad)))
	if o == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto l
	}
	Fn2144(m, o)
	a = m.M
l:
	ag = b + 48
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	if p == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto m
	}
	Fn2144(m, p)
	a = m.M
m:
	aj = b + 52
	q = *(*int32)(unsafe.Add(a, uint32(aj)))
	if q == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto n
	}
	Fn2144(m, q)
	a = m.M
n:
	am = b + 56
	r = *(*int32)(unsafe.Add(a, uint32(am)))
	if r == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto o
	}
	Fn2144(m, r)
	a = m.M
o:
	ap = b + 60
	s = *(*int32)(unsafe.Add(a, uint32(ap)))
	if s == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto p
	}
	Fn2144(m, s)
	a = m.M
p:
	as = b + 64
	t = *(*int32)(unsafe.Add(a, uint32(as)))
	if t == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto q
	}
	Fn2144(m, t)
	a = m.M
q:
	av = b + 68
	u = *(*int32)(unsafe.Add(a, uint32(av)))
	if u == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto r
	}
	Fn2144(m, u)
	a = m.M
r:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b+72))) = ay
	return ay
s:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = aB
	goto t
}
func Fn6687(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, a7, q, b, T, d, F, U, G, H, V, W, B, a8, a9, ba int32
	var bb, X, C, bc, bd, be, bf, Y, r, bg, Z, aa, I, J, h, ab int32
	var ac, ad, ae, K, af, bh, ag, bi, L, ah, N, bj, f, D, bk, bl int32
	var bm, s, t, bn, ai, aj, l, ak, al, am, u, bo, an, ao, n, ap int32
	var aq, ar, v, bp, as, at, j, au, av, aw, ax, w, bq, ay, az, g int32
	var aA, aB, aC, aD, aE, x, br, aF, aG, o, aH, aI, aJ, y, bs, aK int32
	var aL, p, aM, aN, aO, z, bt, aP, aQ, k, A, aR, aS, aT, bu, aU int32
	var O, i, aV, aW, aX, aY, P, aZ, bv, a0, bw, Q, a1, a2, R, e int32
	var a3, S, a4, a5, a6, c int32
	E = 0
	a7 = m.G0
	q = a7 - 16
	m.G0 = q
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	T = Fn2642(m, E, 20465000, E, l0, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+4))) = T
	d = -1
	if T == 0 {
		c = d
		goto a
	}
	F = 0
	U = Fn2642(m, F, 20465020, F, l0, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U == 0 {
		c = d
		goto a
	}
	G = 0
	H = Fn2642(m, G, 20465040, G, l0, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = H
	if H == 0 {
		c = d
		goto a
	}
	V = 0
	W = Fn2642(m, V, 20465060, V, l0, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = W
	if W == 0 {
		c = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+8)))
	a8 = Fn2608(m, B)
	a = m.M
	if a8 != 0 {
		goto d
	}
	a9 = Fn2678(m, B)
	a = m.M
	if 0 <= a9 {
		goto d
	}
	X = -1
u:
	if X < 0 {
		c = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bc = Fn2608(m, C)
	a = m.M
	if bc != 0 {
		goto e
	}
	bd = Fn2678(m, C)
	a = m.M
	if 0 <= bd {
		goto e
	}
	Y = -1
v:
	if Y < 0 {
		c = d
		goto a
	}
	r = Fn3052(m, 16876244)
	a = m.M
	if r != 0 {
		goto w
	}
	I = 0
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = I
	if I == 0 {
		c = d
		goto a
	}
	J = 0
	h = Fn2624(m, 20213584, J)
	a = m.M
	if h == J {
		L = J
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(h+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(h+20))) = h + 32
	*(*int32)(unsafe.Add(a, uint32(h+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(h+8))) = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+3836)))
	ad = ac + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	K = h + -8
	*(*int32)(unsafe.Add(a, uint32(ae))) = K
	af = h + -4
	bh = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae | bh&3
	ag = ab + 3824
	bi = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bi + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = K
	L = h
y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = L
	if L == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 16787351
	ah = 17027309
	N = 0
	bj = m.G0
	f = bj - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ah
	D = Fn4648(m, ah, N)
	a = m.M
	if D < N {
		s = N
		goto c
	}
	if D != 0 {
		goto z
	}
	s = 20198636
c:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b+20))) = s
	if s == 0 {
		c = d
		goto a
	}
	t = Fn3052(m, 16805013)
	a = m.M
	if t != 0 {
		goto A
	}
	l = 0
B:
	if l == 0 {
		c = d
		goto a
	}
	ak = Fn2166(m, l, 16784227)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+36))) = ak
	if ak == 0 {
		e = l
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto f
	}
	Fn2144(m, l)
	a = m.M
f:
	u = Fn3052(m, 16842788)
	a = m.M
	if u != 0 {
		goto C
	}
	n = 0
D:
	if n == 0 {
		c = d
		goto a
	}
	ap = Fn2166(m, n, 16860376)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+40))) = ap
	if ap == 0 {
		e = n
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto g
	}
	Fn2144(m, n)
	a = m.M
g:
	v = Fn3052(m, 16834915)
	a = m.M
	if v != 0 {
		goto E
	}
	j = 0
F:
	if j == 0 {
		c = d
		goto a
	}
	au = Fn2166(m, j, 16863570)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+48))) = au
	if au == 0 {
		e = j
		goto b
	}
	av = Fn2166(m, j, 16864054)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+44))) = av
	if av == 0 {
		e = j
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto h
	}
	Fn2144(m, j)
	a = m.M
h:
	w = Fn3052(m, 16837595)
	a = m.M
	if w != 0 {
		goto G
	}
	g = 0
H:
	if g == 0 {
		c = d
		goto a
	}
	aA = Fn2166(m, g, 16860365)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+60))) = aA
	if aA == 0 {
		e = g
		goto b
	}
	aB = Fn2166(m, g, 16896849)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+52))) = aB
	if aB == 0 {
		e = g
		goto b
	}
	aC = Fn2166(m, g, 16896831)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+56))) = aC
	if aC == 0 {
		e = g
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto i
	}
	Fn2144(m, g)
	a = m.M
i:
	x = Fn3052(m, 16843904)
	a = m.M
	if x != 0 {
		goto I
	}
	o = 0
J:
	if o == 0 {
		c = d
		goto a
	}
	aH = Fn2166(m, o, 16920154)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aH
	if aH == 0 {
		e = o
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		goto j
	}
	Fn2144(m, o)
	a = m.M
j:
	y = Fn3052(m, 16897477)
	a = m.M
	if y != 0 {
		goto K
	}
	p = 0
L:
	if p == 0 {
		c = d
		goto a
	}
	aM = Fn2166(m, p, 16896865)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+68))) = aM
	if aM == 0 {
		e = p
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aO
	if aO != 0 {
		goto k
	}
	Fn2144(m, p)
	a = m.M
k:
	z = Fn3052(m, 16906045)
	a = m.M
	if z != 0 {
		goto M
	}
	k = 0
N:
	if k == 0 {
		c = d
		goto a
	}
	A = Fn2166(m, k, 16797919)
	a = m.M
	if A == 0 {
		e = k
		goto b
	}
	aR = Fn849(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		aU = aR
		goto O
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	if aT != 0 {
		goto P
	}
	Fn2144(m, A)
	a = m.M
P:
	bu = *(*int32)(unsafe.Add(a, uint32(b+24)))
	aU = bu
O:
	if aU == 0 {
		e = k
		goto b
	}
	O = 0
	i = Fn2624(m, 20213584, O)
	a = m.M
	if i == O {
		Q = O
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(i+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(i+20))) = i + 32
	*(*int32)(unsafe.Add(a, uint32(i+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(i+8))) = 0
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+3836)))
	aX = aW + 4
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	P = i + -8
	*(*int32)(unsafe.Add(a, uint32(aY))) = P
	aZ = i + -4
	bv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY | bv&3
	a0 = aV + 3824
	bw = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = bw + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aW
	*(*int32)(unsafe.Add(a, uint32(aX))) = P
	Q = i
Q:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = Q
	if Q == 0 {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 20463864
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		c = 0
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	R = 0
	if a2 == R {
		a5 = k
		a6 = R
		goto l
	}
	c = R
a:
	m.G0 = q + 16
	return c
d:
	ba = Fn2619(m, B)
	a = m.M
	bb = Fn4654(m, l0, ba, B)
	a = m.M
	X = bb
	goto u
e:
	be = Fn2619(m, C)
	a = m.M
	bf = Fn4654(m, l0, be, C)
	a = m.M
	Y = bf
	goto v
w:
	bg = Fn4396(m, r)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		goto m
	}
	Fn2144(m, r)
	a = m.M
m:
	I = bg
	goto x
z:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bk
	if D == 1 {
		bl = Fn4649(m, f+8, f+4)
		a = m.M
		s = bl
		goto c
	}
	bm = Fn4650(m, f+8, f+4, 0, D)
	a = m.M
	s = bm
	goto c
A:
	bn = Fn4396(m, t)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto n
	}
	Fn2144(m, t)
	a = m.M
n:
	l = bn
	goto B
l:
	Fn2144(m, a5)
	a = m.M
	c = a6
	goto a
b:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		c = d
		goto a
	}
	S = -1
	a4 = a3 + S
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		c = S
		goto a
	}
	a5 = e
	a6 = S
	goto l
C:
	bo = Fn4396(m, u)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto o
	}
	Fn2144(m, u)
	a = m.M
o:
	n = bo
	goto D
E:
	bp = Fn4396(m, v)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto p
	}
	Fn2144(m, v)
	a = m.M
p:
	j = bp
	goto F
G:
	bq = Fn4396(m, w)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto q
	}
	Fn2144(m, w)
	a = m.M
q:
	g = bq
	goto H
I:
	br = Fn4396(m, x)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto r
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto r
	}
	Fn2144(m, x)
	a = m.M
r:
	o = br
	goto J
K:
	bs = Fn4396(m, y)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto s
	}
	Fn2144(m, y)
	a = m.M
s:
	p = bs
	goto L
M:
	bt = Fn4396(m, z)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto t
	}
	Fn2144(m, z)
	a = m.M
t:
	k = bt
	goto N
}
func Fn7406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ck, L, cl, aL, cm, cn, N, co, cp, cq, s, aM, cr, aN, cs, aO int32
	var aP, ct, cu, t, cv, aQ, cw, cx, cy, cz, cA, cB, u, aj, aR, aS int32
	var v, aT, cC, cD, cE, O, aU, cF, P, cG, ak, cH, aV, aW, al, aX int32
	var aY, cI, am, cJ, aZ, cK, cL, cM, cN, an, a0, cO, cP, Q, cQ, R int32
	var w, a1, a2, cR, a3, a4, a5, x, cS, a6, cT, S, n, a7, cU, cV int32
	var cW, cX, cY, cZ, c0, a8, a9, ba, c1, bb, c2, bc, c3, c4, o, c5 int32
	var y, c6, bd, be, c7, c8, c9, da, db, T, U, dc, dd, z, de, bf int32
	var V, ao, bg, bh, ap, W, aq, A, df, dg, dh, p, di, dj, dk, dl int32
	var dm, dn, do, bi, bj, bk, dp, dq, bl, bm, dr, bn, ar, ds, as, dt int32
	var du, dv, at, dw, dx, bo, dy, dz, q, dA, bp, bq, au, dB, br, av int32
	var dC, dD, B, aw, dE, bs, bt, bu, dF, c, bv, bw, dG, e, f, C int32
	var bx, by, dH, D, bz, bA, bB, bC, dI, bD, bE, dJ, dK, dL, dM, dN int32
	var dO, g, h, E, bF, bG, dP, F, bH, bI, bJ, bK, dQ, bL, bM, dR int32
	var dS, dT, bN, dU, X, Y, dV, dW, G, dX, bO, Z, ax, bP, bQ, ay int32
	var aa, az, r, dY, ab, bR, aA, ac, dZ, bS, aB, bT, d0, b int32
	var bU, d1, bV, bW, H, i, bX, ad, aC, ae, aD, bY, af, aE, bZ, b0 int64
	var b1, I, j, b2, b3, aF, b4, d2, b5, b6, b7, b8, b9, ca, aG, cb int64
	var d3, d4, cc, aH, d5, cd, J, ag, aI, k, d6, ce, d7, cf, cg, d8 int64
	var ah, K, ai, aJ, l, d, ch, ci, aK, cj int64
	_, _, _, _, _, _, _, _, _, _, _, _ = cB, cN, c0, c9, de, dm, dp, dw, dL, dT, dX, dZ
	ck = m.G0
	L = ck - 16
	m.G0 = L
	if uint32(l2+-1) < 2 {
		goto r
	}
	cl = Fn4245(m, 16895867, l2, 1, 2)
	a = m.M
	if cl != 0 {
		goto r
	}
	b = 0
a:
	m.G0 = L + 16
	return b
r:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		goto M
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cn = m.G0
	N = cn - 16
	m.G0 = N
	co = Fn1653(m, cm, N+12)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if cp == 0 {
		s = co
		goto N
	}
	cq = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, cq, 16791302)
	a = m.M
	s = -1
N:
	m.G0 = N + 16
	if s != -1 {
		goto O
	}
	aM = 0
	cr = *(*int32)(unsafe.Add(a, _consts[4]))
	aN = *(*int32)(unsafe.Add(a, uint32(cr+88)))
	if aN == aM {
		aO = aM
		goto P
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	aO = cs
P:
	if aO == 0 {
		goto Q
	}
	b = 0
	goto a
l:
	aB = 0
	bT = *(*int32)(unsafe.Add(a, _consts[5]))
	d0 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d0 == aB {
		goto R
	}
	Fn4116(m, bT, 16954067)
	a = m.M
	b = aB
	goto a
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aU = 20482280
	cF = m.G0
	P = cF - 16
	m.G0 = P
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(O+85))))
	if cG&2 == 0 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(O+448)))
	if ak == 0 {
		goto S
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ak+44)))
	if cH == aU {
		an = ak
		goto u
	}
S:
	aV = *(*int32)(unsafe.Add(a, uint32(O+172)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	if aW < 2 {
		goto t
	}
	al = aV + 20
	aX = aW + -1
T:
	aY = *(*int32)(unsafe.Add(a, uint32(al)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aY+85))))
	if cI&2 == 0 {
		goto v
	}
	am = *(*int32)(unsafe.Add(a, uint32(aY+448)))
	if am == 0 {
		goto v
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(am+44)))
	if cJ == aU {
		an = am
		goto u
	}
v:
	aZ = aX + -1
	if aZ != 0 {
		al = al + 4
		aX = aZ
		goto T
	}
t:
	cK = *(*int32)(unsafe.Add(a, uint32(O+12)))
	*(*int32)(unsafe.Add(a, uint32(P))) = cK
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[6]))
	cN = Fn4103(m, cM, 16923199, P)
	a = m.M
	an = cL
u:
	m.G0 = P + 16
	a0 = 12
	cO = *(*int32)(unsafe.Add(a, uint32(an+a0)))
	cP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Q = 0
	cQ = m.G0
	R = cQ - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cP
	w = Fn873(m, 20298592, R+a0, -2147483647, Q)
	a = m.M
	if w == Q {
		x = Q
		goto f
	}
	if w == 20150616 {
		goto U
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto w
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto w
	}
	Fn2144(m, w)
	a = m.M
w:
	cR = *(*int32)(unsafe.Add(a, uint32(cO+4)))
	Fn4116(m, cR, 17015509)
	a = m.M
	x = Q
f:
	m.G0 = R + 16
	if x != 0 {
		goto V
	}
	b = 0
	goto a
x:
	cC = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if cC == 0 {
		goto y
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if bU == -1 {
		goto y
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	if base.I32_wrap_i64(bU-d1) != 0 {
		goto s
	}
y:
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cE, 16925764)
	a = m.M
	b = cD
	goto a
g:
	aT = 0
	if v < aT {
		b = aT
		goto a
	}
	if v == 0 {
		goto s
	}
	goto x
W:
	u = Fn2167(m, aQ, 20286236)
	a = m.M
	if u != 0 {
		goto X
	}
	b = 0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(L))) = s
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[5]))
	cB = Fn4103(m, cA, 16947952, L)
	a = m.M
	b = cz
	goto a
Q:
	cy = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cy < 1 {
		goto l
	}
	goto z
A:
	cv = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if cv == 0 {
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cw = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if cw == 0 {
		goto W
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	v = int32(uint32(cx) >> 31)
	goto g
O:
	cu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cu < 1 {
		goto l
	}
	if 3 <= uint32(s) {
		goto z
	}
	t = s
	goto A
M:
	aP = 0
	ct = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aP < ct {
		t = aP
		goto A
	}
	goto l
X:
	aj = Fn2163(m, u)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		v = aj
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		v = aj
		goto g
	}
	Fn2144(m, u)
	a = m.M
	v = aj
	goto g
V:
	cS = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
	cT = m.G0
	S = cT - 16
	m.G0 = S
	n = Fn507(m, aL)
	a = m.M
	if n != 0 {
		goto Y
	}
	i = -1
m:
	m.G0 = S + 16
	if i != -1 {
		goto Z
	}
	ba = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[4]))
	bb = *(*int32)(unsafe.Add(a, uint32(c1+88)))
	if bb == ba {
		bc = ba
		goto aa
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	bc = c2
aa:
	if bc != 0 {
		b = cS
		goto a
	}
Z:
	if t == 2 {
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c3 == 0 {
		goto b
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if bX != -1 {
		aD = bX
		goto ab
	}
	c4 = m.G0
	o = c4 - 16
	m.G0 = o
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c5
	y = Fn873(m, 20300532, o+12, -2147483647, 0)
	a = m.M
	if y != 0 {
		goto ac
	}
	ae = -1
n:
	m.G0 = o + 16
	da = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if da == 0 {
		goto b
	}
	aD = ae
ab:
	bY = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if bY == -1 {
		goto b
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	aE = bY - af
	if aE < 1 {
		goto b
	}
	if t != 0 {
		I = i
		goto ad
	}
	bZ = 0
	b0 = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	if b0 < bZ {
		goto ae
	}
	b1 = b0 - af
af:
	I = i - aD + b1
ad:
	if aE < I {
		goto b
	}
	if I < 0-af {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = I + af
	j = I + (aD - aE)
	if -1 < j {
		goto ag
	}
	b = base.I32_wrap_i64(int64(0))<<4 + 20252432
	goto a
U:
	a3 = *(*int32)(unsafe.Add(a, _consts[69]))
	if !(a3 <= 1073741823) {
		x = 20150616
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, _consts[69])) = a4
	if a4 != 0 {
		x = 20150616
		goto f
	}
	a5 = 20150616
	Fn2144(m, a5)
	a = m.M
	x = a5
	goto f
Y:
	bV = Fn1671(m, n)
	a = m.M
	if bV != -1 {
		H = bV
		goto B
	}
	a7 = Fn4117(m)
	a = m.M
	if a7 == 0 {
		goto o
	}
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[16]))
	cW = Fn4118(m, a7, cV)
	a = m.M
	if cW == cU {
		goto o
	}
	Fn4127(m)
	a = m.M
	if a6 != 0 {
		goto ah
	}
	cX = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if cX&3 == 2 {
		goto ai
	}
	bW = 9223372036854775807
aj:
	H = bW
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		i = H
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		i = H
		goto m
	}
	Fn2144(m, n)
	a = m.M
	i = H
	goto m
o:
	H = -1
	goto B
ah:
	cY = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+12)))
	*(*int32)(unsafe.Add(a, uint32(S))) = cZ
	c0 = Fn4103(m, a6, 16871064, S)
	a = m.M
	goto o
ai:
	bW = int64(-9223372036854775807 - 1)
	goto aj
b:
	df = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	d2 = Fn4870(m, 0)
	a = m.M
	dg = Fn4595(m, df, d2, 0)
	a = m.M
	if dg != 0 {
		goto ak
	}
	dh = m.G0
	p = dh - 32
	m.G0 = p
	di = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	dj = Fn5115(m)
	a = m.M
	if di != dj {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = l0
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[22]))
	dm = Fn4103(m, dl, 16983070, p)
	a = m.M
	ar = dk
C:
	m.G0 = p + 32
	if ar == 0 {
		b = 0
		goto a
	}
ak:
	ds = m.G0
	as = ds - 16
	m.G0 = as
	dt = *(*int32)(unsafe.Add(a, _consts[70]))
	if dt != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = 1
	du = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if du != 0 {
		goto am
	}
	dv = 1
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(dv)
am:
	at = 20244208
	dw = Fn12477(m, at)
	a = m.M
	dx = Fn12478(m, at, 20130272)
	a = m.M
	if dx != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = at
D:
	bo = Fn12488(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bo
	m.G0 = as + 16
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = bo
	dy = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if dy == 0 {
		goto h
	}
	dz = m.G0
	q = dz - 16
	m.G0 = q
	dA = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if dA == 0 {
		goto i
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if b5 == -1 {
		goto i
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	if b6 == b5 {
		goto i
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	b8 = 0
	bp = l0 + 64
	b9 = *(*int64)(unsafe.Add(a, uint32(bp)))
	if b9 < b8 {
		goto an
	}
	ca = b9 - b7
ao:
	aG = b7 - b6 + ca
	if aG == 0 {
		goto E
	}
	cb = 0
	d3 = Fn7388(m, l0, cb-aG, 1)
	a = m.M
	if cb <= d3 {
		goto ap
	}
	c = 0
c:
	m.G0 = q + 16
	if c != 0 {
		goto aq
	}
	ab = 0
p:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = bR
	aA = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	dZ = base.B2i32(ac == 1)
	if ac == 1 {
		goto ar
	}
	bS = ac
as:
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bS)
	if ac == 1 {
		goto at
	}
	Fn4611(m, aA)
	a = m.M
at:
	b = ab
	goto a
ac:
	c6 = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = Fn7260(m, y, c6)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto F
	}
	Fn2144(m, y)
	a = m.M
F:
	aC = -1
	if aC < ad {
		goto au
	}
	c7 = Fn4117(m)
	a = m.M
	if c7 != 0 {
		ae = aC
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = ad
	c8 = *(*int32)(unsafe.Add(a, _consts[73]))
	c9 = Fn4103(m, c8, 16945270, o)
	a = m.M
	ae = aC
	goto n
au:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = ad
	ae = ad
	goto n
ae:
	b1 = bZ
	goto af
ag:
	if 1029 < uint64(j+5) {
		goto av
	}
	A = base.I32_wrap_i64(j)<<4 + 20252432
j:
	b = A
	goto a
av:
	if 2147483646 < uint64(j+1073741823) {
		goto aw
	}
	db = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[19])))
	if U == db {
		goto ax
	}
	dc = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[19]))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[20]))) = dd + -1
	Fn2197(m, U)
	a = m.M
	V = U
ay:
	ao = base.I32_wrap_i64(j)
	bg = ao >> 31
	*(*int32)(unsafe.Add(a, uint32(V+12))) = ao ^ bg - bg
	bh = 8
	*(*int32)(unsafe.Add(a, uint32(V+bh))) = int32(uint32(ao)>>30)&2 | bh
	A = V
	goto j
aw:
	b2 = j >> 63
	b3 = j ^ b2 - b2
	if uint64(b3) < 1152921504606846976 {
		goto az
	}
	ap = 3
aA:
	W = Fn1646(m, ap)
	a = m.M
	if W != 0 {
		goto aB
	}
	A = 0
	goto j
ax:
	z = Fn2372(m, 16)
	a = m.M
	if z == 0 {
		de = Fn4137(m)
		a = m.M
		A = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = 20189268
	bf = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < bf {
		goto aC
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = bf + 1
aC:
	Fn2197(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z+8))) = 1
	V = z
	goto ay
aB:
	*(*int32)(unsafe.Add(a, uint32(W+8))) = ap<<3 | base.I32_wrap_i64(int64(uint64(j)>>62))&2
	aq = W + 12
	aF = b3
aD:
	*(*int32)(unsafe.Add(a, uint32(aq))) = base.I32_wrap_i64(aF) & 1073741823
	b4 = int64(uint64(aF) >> 30)
	if b4 != 0 {
		aq = aq + 4
		aF = b4
		goto aD
	}
	A = W
	goto j
az:
	ap = 2
	goto aA
al:
	dn = *(*int32)(unsafe.Add(a, _consts[1]))
	do = Fn4735(m, dn)
	a = m.M
	bi = Fn4272(m)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if do == 0 {
		bk = 1
		dp = Fn5125(m, bj, bk)
		a = m.M
		Fn4273(m, bi)
		a = m.M
		ar = bk
		goto C
	}
	dq = Fn5123(m, bj, 1000000, 0)
	a = m.M
	Fn4273(m, bi)
	a = m.M
	bl = 1
	if dq == bl {
		ar = bl
		goto C
	}
	bm = Fn2154(m, l0)
	a = m.M
	if bm == 0 {
		bn = 16998440
		goto aE
	}
	dr = Fn3115(m, bm)
	a = m.M
	bn = dr
aE:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bn
	Fn4738(m, 16782082, 16846685, p+16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if t == 1 {
		goto aF
	}
	dG = m.G0
	e = dG - 32
	m.G0 = e
	J = -1
	f = Fn1669(m, i)
	a = m.M
	if f == 0 {
		k = J
		goto d
	}
	C = Fn1648(m, t)
	a = m.M
	if C != 0 {
		goto aG
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		k = J
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		k = J
		goto d
	}
	Fn2144(m, f)
	a = m.M
	k = J
d:
	m.G0 = e + 32
	d = k
aH:
	bN = 0
	if d == -1 {
		ab = bN
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l0+64))) = -1
	if 1029 < uint64(d+5) {
		goto aI
	}
	r = base.I32_wrap_i64(d)<<4 + 20252432
k:
	if r == 0 {
		ab = bN
		goto p
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if dY == 0 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = -1
aJ:
	ab = r
	goto p
aq:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto h
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	c = 20198636
	goto c
E:
	au = l0 + 80
aK:
	cc = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	aH = *(*int64)(unsafe.Add(a, uint32(au)))
	if cc <= aH {
		goto i
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	br = Fn7389(m, l0, dB+base.I32_wrap_i64(aH), base.I32_wrap_i64(cc-aH))
	a = m.M
	switch br + 2 {
	case 0:
		goto aL
	case 1:
		c = 0
		goto c
	default:
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(au)))
	cd = d5 + base.I64_extend_i32_u(br)
	*(*int64)(unsafe.Add(a, uint32(bp))) = cd
	*(*int64)(unsafe.Add(a, uint32(au))) = cd
	bu = 0
	dF = Fn6923(m)
	a = m.M
	if bu <= dF {
		goto aK
	}
	c = bu
	goto c
an:
	ca = b8
	goto ao
ap:
	bq = l0 + 64
	d4 = *(*int64)(unsafe.Add(a, uint32(bq)))
	*(*int64)(unsafe.Add(a, uint32(bq))) = d4 - aG
	goto E
aL:
	Fn4127(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 16904159
	av = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = av
	dC = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(q))) = dC
	dD = *(*int32)(unsafe.Add(a, _consts[74]))
	B = Fn867(m, dD, 16876901, q)
	a = m.M
	if B == av {
		c = av
		goto c
	}
	aw = 0
	dE = *(*int32)(unsafe.Add(a, _consts[74]))
	Fn4111(m, dE, B)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bs {
		c = aw
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bt
	if bt != 0 {
		c = aw
		goto c
	}
	Fn2144(m, B)
	a = m.M
	c = aw
	goto c
aF:
	dM = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if dM == 0 {
		goto aM
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if d6 != -1 {
		goto aN
	}
aM:
	ce = 0
	dN = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if dN == 0 {
		ah = ce
		goto q
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if d7 == -1 {
		ah = ce
		goto q
	}
aN:
	cf = 0
	cg = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	if cg < cf {
		ah = cf
		goto q
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	ah = d8 - cg
q:
	dO = m.G0
	g = dO - 32
	m.G0 = g
	K = -1
	h = Fn1669(m, ah+i)
	a = m.M
	if h == 0 {
		l = K
		goto e
	}
	E = Fn1648(m, 1)
	a = m.M
	if E != 0 {
		goto aO
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		l = K
		goto e
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bG
	if bG != 0 {
		l = K
		goto e
	}
	Fn2144(m, h)
	a = m.M
	l = K
e:
	m.G0 = g + 32
	d = l
	goto aH
aG:
	dH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	D = Fn874(m, dH, 20298564, e+16)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto G
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		goto G
	}
	Fn2144(m, f)
	a = m.M
G:
	bB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bB {
		goto H
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bC
	if bC != 0 {
		goto H
	}
	Fn2144(m, C)
	a = m.M
H:
	if D == 0 {
		k = J
		goto d
	}
	dI = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = Fn7260(m, D, dI)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bD {
		goto I
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bE
	if bE != 0 {
		goto I
	}
	Fn2144(m, D)
	a = m.M
I:
	aI = -1
	if aI < ag {
		goto aP
	}
	dJ = Fn4117(m)
	a = m.M
	if dJ != 0 {
		k = aI
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = ag
	dK = *(*int32)(unsafe.Add(a, _consts[73]))
	dL = Fn4103(m, dK, 16945270, e)
	a = m.M
	k = aI
	goto d
aP:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = ag
	k = ag
	goto d
aO:
	dP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	F = Fn874(m, dP, 20298564, g+16)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto J
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		goto J
	}
	Fn2144(m, h)
	a = m.M
J:
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		goto K
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bK
	if bK != 0 {
		goto K
	}
	Fn2144(m, E)
	a = m.M
K:
	if F == 0 {
		l = K
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = Fn7260(m, F, dQ)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bM
	if bM != 0 {
		goto L
	}
	Fn2144(m, F)
	a = m.M
L:
	aJ = -1
	if aJ < ai {
		goto aQ
	}
	dR = Fn4117(m)
	a = m.M
	if dR != 0 {
		l = aJ
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = ai
	dS = *(*int32)(unsafe.Add(a, _consts[73]))
	dT = Fn4103(m, dS, 16945270, g)
	a = m.M
	l = aJ
	goto e
aQ:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = ai
	l = ai
	goto e
aI:
	if 2147483646 < uint64(d+1073741823) {
		goto aR
	}
	dU = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[19])))
	if Y == dU {
		goto aS
	}
	dV = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[19]))) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[20]))) = dW + -1
	Fn2197(m, Y)
	a = m.M
	Z = Y
aT:
	ax = base.I32_wrap_i64(d)
	bP = ax >> 31
	*(*int32)(unsafe.Add(a, uint32(Z+12))) = ax ^ bP - bP
	bQ = 8
	*(*int32)(unsafe.Add(a, uint32(Z+bQ))) = int32(uint32(ax)>>30)&2 | bQ
	r = Z
	goto k
aR:
	ch = d >> 63
	ci = d ^ ch - ch
	if uint64(ci) < 1152921504606846976 {
		goto aU
	}
	ay = 3
aV:
	aa = Fn1646(m, ay)
	a = m.M
	if aa != 0 {
		goto aW
	}
	r = 0
	goto k
aS:
	G = Fn2372(m, 16)
	a = m.M
	if G == 0 {
		dX = Fn4137(m)
		a = m.M
		r = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 20189268
	bO = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < bO {
		goto aX
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = bO + 1
aX:
	Fn2197(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G+8))) = 1
	Z = G
	goto aT
aW:
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = ay<<3 | base.I32_wrap_i64(int64(uint64(d)>>62))&2
	az = aa + 12
	aK = ci
aY:
	*(*int32)(unsafe.Add(a, uint32(az))) = base.I32_wrap_i64(aK) & 1073741823
	cj = int64(uint64(aK) >> 30)
	if cj != 0 {
		az = az + 4
		aK = cj
		goto aY
	}
	r = aa
	goto k
aU:
	ay = 2
	goto aV
ar:
	bS = bR
	goto as
R:
	Fn4116(m, bT, 16801249)
	a = m.M
	b = aB
	goto a
}
func Fn7846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, b, F, aB, z, r, j, aC, d, aD, aE, A, aF, G, H, aG int32
	var I, J, K, s, L, N, n, aH, O, g, P, aI, aJ, Q, aK, R int32
	var aL, S, aM, T, t, U, V, aN, k, B, aO, aP, aQ, aR, W, X int32
	var l, aS, Y, aT, Z, C, aa, ab, aU, i, ac, ad, ae, af, ag, f int32
	var u, aV, v, D, aW, o, aX, aY, E, ah, ai, p, w, aZ, aj, a0 int32
	var ak, al, am, a1, an, x, h, ao, ap, a2, aq, ar, as, at, a3, q int32
	var au, av, c, aw, ax, y, ay, az, e int32
	var a4, a5 int64
	_ = aT
	aA = m.G0
	b = aA - 16
	m.G0 = b
	if l2 == 2 {
		goto h
	}
	F = 2
	aB = Fn4245(m, 16896693, l2, F, F)
	a = m.M
	if aB != 0 {
		goto h
	}
	e = 0
a:
	m.G0 = b + 16
	return e
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	aC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = Fn2167(m, r, 20282204)
	a = m.M
	if d == j {
		e = j
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == aE {
		goto o
	}
	A = 0
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aF, 16917519)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		e = A
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		e = A
		goto a
	}
	Fn2144(m, d)
	a = m.M
	e = A
	goto a
o:
	aG = Fn2158(m, z, 20277432, b+4)
	a = m.M
	if -1 < aG {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		e = j
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		e = j
		goto a
	}
	Fn2144(m, d)
	a = m.M
	e = j
	goto a
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if K != 0 {
		N = K
		goto q
	}
	s = *(*int32)(unsafe.Add(a, uint32(z+4)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < L {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	N = s
q:
	n = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if n == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if aH == 0 {
		goto c
	}
	O = 0
	g = Fn3353(m, 20228184, N, O)
	a = m.M
	if g != 0 {
		goto s
	}
	P = 0
	aI = *(*int32)(unsafe.Add(a, _consts[6]))
	aJ = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = *(*int32)(unsafe.Add(a, uint32(aJ+88)))
	if Q == P {
		R = P
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = aK
t:
	aL = Fn4118(m, R, aI)
	a = m.M
	if aL == 0 {
		c = O
		goto b
	}
	S = 0
	aM = *(*int32)(unsafe.Add(a, _consts[4]))
	T = aM + 88
	t = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	if t == S {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	if V != 0 {
		goto c
	}
	Fn2144(m, t)
	a = m.M
c:
	f = *(*int32)(unsafe.Add(a, uint32(z+4)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != u {
		goto u
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(d+24)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	a5 = *(*int64)(unsafe.Add(a, uint32(aV+8)))
	if a4 != a5 {
		aj = u
		goto v
	}
	v = 0
	D = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if D == v {
		p = v
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if aW == 0 {
		p = v
		goto d
	}
	o = Fn3363(m, u, 0)
	a = m.M
	if o != 0 {
		goto w
	}
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	aY = Fn4122(m, aX)
	a = m.M
	if aY != 0 {
		goto x
	}
	w = -1
i:
	if w < 0 {
		c = v
		goto b
	}
	if w != 0 {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = aZ
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	a0 = Fn873(m, 20281688, b+8, -2147483646, 0)
	a = m.M
	c = a0
b:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto j
	}
	Fn2144(m, d)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y == 0 {
		e = c
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		e = c
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = az
	if az != 0 {
		e = c
		goto a
	}
	Fn2144(m, y)
	a = m.M
	e = c
	goto a
s:
	aN = m.G0
	k = aN - 16
	m.G0 = k
	B = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if B == 20213584 {
		goto f
	}
	if B == 20214160 {
		goto f
	}
	aO = Fn2627(m, B, 20213584)
	a = m.M
	if aO != 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aQ = Fn2627(m, aP, 20214160)
	a = m.M
	if aQ != 0 {
		goto f
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	i = -1
e:
	m.G0 = k + 16
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto k
	}
	Fn2144(m, g)
	a = m.M
k:
	ae = 0
	if i < ae {
		c = ae
		goto b
	}
	if i == 0 {
		goto c
	}
	af = 20150616
	ag = *(*int32)(unsafe.Add(a, _consts[69]))
	if 1073741823 < ag {
		c = af
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = ag + 1
	c = af
	goto b
f:
	aR = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aR != 20225472 {
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if W != -1 {
		ab = W
		goto l
	}
z:
	X = Fn2165(m, g)
	a = m.M
	if X != -1 {
		ab = X
		goto l
	}
	l = Fn4125(m)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(l+4)))
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	if aS == Y {
		goto A
	}
	Fn4105(m, l)
	a = m.M
	i = -1
	goto e
l:
	aU = Fn2442(m, n, g, ab, k+12)
	a = m.M
	i = aU
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	aT = Fn4103(m, Y, 17037031, k)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		i = -1
		goto e
	}
	C = -1
	aa = Z + C
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		i = C
		goto e
	}
	Fn2144(m, l)
	a = m.M
	i = C
	goto e
u:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		an = u
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = a1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	x = 0
	h = Fn873(m, 20281688, b+8, -2147483646, x)
	a = m.M
	if h != 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		c = x
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		c = x
		goto b
	}
	Fn2144(m, f)
	a = m.M
	c = x
	goto b
y:
	ak = 20150632
	al = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741823 < al {
		c = ak
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = al + 1
	c = ak
	goto b
d:
	w = p
	goto i
w:
	E = Fn2466(m, D, o)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		p = E
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		p = E
		goto d
	}
	Fn2144(m, o)
	a = m.M
	p = E
	goto d
x:
	Fn4127(m)
	a = m.M
	w = 0
	goto i
C:
	a2 = Fn2163(m, h)
	a = m.M
	switch a2 + 1 {
	default:
	case 1:
		goto D
	case 2:
		q = h
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if aq <= 1073741823 {
		goto E
	}
	q = 0
g:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto m
	}
	Fn2144(m, f)
	a = m.M
m:
	c = q
	goto b
D:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto n
	}
	Fn2144(m, h)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	a3 = Fn873(m, 20281688, b+8, -2147483646, 0)
	a = m.M
	q = a3
	goto g
E:
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		q = 0
		goto g
	}
	Fn2144(m, h)
	a = m.M
	q = 0
	goto g
}
func Fn7876(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aU, b, J, aV, aW, aX, aY, K, aZ, i, L, a0, a1, a2, a3, a4 int32
	var a5, N, O, a6, a7, P, c, Q, R, a8, S, a9, ba, T, bb, bc int32
	var bd, be, r, j, bf, bg, bh, bi, s, U, V, h, W, X, g, Y int32
	var Z, bj, bk, bl, bm, t, u, aa, ab, v, ac, ad, bn, ae, af, k int32
	var ag, ah, bo, ai, d, bp, l, n, bq, br, aj, e, ak, al, am, an int32
	var ao, w, ap, bs, aq, bt, x, bu, bv, bw, y, o, ar, as, at, au int32
	var z, av, bx, aw, by, ax, A, ay, bz, p, B, C, az, aA, D, aB int32
	var aC, E, F, aD, aE, aF, aG, G, bA, aH, aI, aJ, H, bB, aK, aL int32
	var aM, q, bC, aN, aO, I, aP, aQ, aR, bD, bE, bF, aS, aT, f int32
	aU = m.G0
	b = aU - 32
	m.G0 = b
	J = 4
	aV = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+87))))
	if aW&J != 0 {
		goto l
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aY, 16914325)
	a = m.M
	f = aX
a:
	m.G0 = b + 32
	return f
l:
	K = 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + K
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	aZ = m.G0
	i = aZ - K
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	L = 4
	a0 = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+87))))
	if a1&L != 0 {
		goto m
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, a3, 16924329)
	a = m.M
	N = a2
n:
	m.G0 = i + 16
	if N == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if O != 0 {
		goto o
	}
	P = 0
p:
	if P == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Q = 4
	R = *(*int32)(unsafe.Add(a, uint32(c+Q)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(R+87))))
	if a8&Q == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if S == 20198636 {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(S+4)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9+87))))
	if ba&32 == 0 {
		goto b
	}
q:
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if T == 20198636 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(T+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+87))))
	if bc&32 != 0 {
		goto f
	}
b:
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, be, 16914325)
	a = m.M
	f = bd
	goto a
f:
	r = 0
	j = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if j == r {
		k = r
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+j<<2+12)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if bf != bg {
		goto r
	}
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bi, 16947741)
	a = m.M
	f = bh
	goto a
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a5 = Fn4230(m, l1, l1+16, a4, 16984726, i+12, 0)
	a = m.M
	N = a5
	goto n
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+64)))
	P = base.B2i32(a7 != 0)
	goto p
c:
	if R == 20216096 {
		goto s
	}
	ag = Fn570(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	ai = ag
t:
	if ai != 0 {
		goto g
	}
	f = 0
	goto a
r:
	s = j + -1
	if s < 1 {
		k = r
		goto c
	}
	U = 3
	V = s & U
	h = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	W = 0
	if uint32(j+-2) < uint32(U) {
		aa = W
		ab = W
		goto u
	}
	X = 0
	g = c + 28
	Y = X
	Z = X
v:
	bj = *(*int32)(unsafe.Add(a, uint32(g+-12)))
	bk = *(*int32)(unsafe.Add(a, uint32(g+-8)))
	bl = *(*int32)(unsafe.Add(a, uint32(g+-4)))
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	t = Y + base.B2i32(bj == h) + base.B2i32(bk == h) + base.B2i32(bl == h) + base.B2i32(bm == h)
	u = Z + 4
	if s&2147483644 != u {
		g = g + 16
		Y = t
		Z = u
		goto v
	}
	if V == 0 {
		k = t
		goto c
	}
	aa = t
	ab = u
u:
	v = ab<<2 + c + 16
	ac = aa
	ad = V
w:
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	ae = ac + base.B2i32(bn == h)
	af = ad + -1
	if af != 0 {
		v = v + 4
		ac = ae
		ad = af
		goto w
	}
	k = ae
	goto c
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d != 20198636 {
		goto x
	}
	bp = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[60])))
	if n == bp {
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[60]))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[61]))) = br + -1
	Fn2197(m, n)
	a = m.M
	e = n
z:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	am = *(*int32)(unsafe.Add(a, uint32(al+3836)))
	an = am + 4
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	w = e + -8
	*(*int32)(unsafe.Add(a, uint32(ao))) = w
	ap = e + -4
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao | bs&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = ak
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ak
	aq = al + 3824
	bt = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bt + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	*(*int32)(unsafe.Add(a, uint32(an))) = w
	x = e
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	p = x
d:
	if p != 0 {
		goto B
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < az {
		f = B
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aA
	if aA != 0 {
		f = B
		goto a
	}
	Fn2144(m, C)
	a = m.M
	f = B
	goto a
s:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
	bo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ai = bo
	goto t
x:
	bu = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bu == 20190240 {
		goto C
	}
	if d == 0 {
		goto D
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv+87))))
	if bw&32 != 0 {
		goto E
	}
D:
	Fn4147(m, 16960634, 4552)
	a = m.M
	A = 0
F:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	p = A
	goto d
y:
	aj = Fn4220(m, 20190240)
	a = m.M
	if aj != 0 {
		e = aj
		goto z
	}
	Fn1777(m, 20193444)
	a = m.M
	x = 0
	goto A
C:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		p = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
	bz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = bz
	goto d
E:
	y = 0
	o = Fn1844(m, d, y)
	a = m.M
	if o == y {
		ax = y
		goto G
	}
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+3836)))
	at = as + 4
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	z = o + -8
	*(*int32)(unsafe.Add(a, uint32(au))) = z
	av = o + -4
	bx = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = au | bx&3
	aw = ar + 3824
	by = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = by + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = as
	*(*int32)(unsafe.Add(a, uint32(at))) = z
	ax = o
G:
	A = ax
	goto F
B:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if D != 20198636 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
h:
	aC = l0 + 8
	E = *(*int32)(unsafe.Add(a, uint32(aC)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aD {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aD + 1
I:
	*(*int32)(unsafe.Add(a, uint32(aC))) = F
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aF
	if aF != 0 {
		goto i
	}
	Fn2144(m, E)
	a = m.M
i:
	aG = l0 + 12
	G = *(*int32)(unsafe.Add(a, uint32(aG)))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bA
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aI
	if aI != 0 {
		goto j
	}
	Fn2144(m, G)
	a = m.M
j:
	aJ = l0 + 16
	H = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bB
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aL
	if aL != 0 {
		goto k
	}
	Fn2144(m, H)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = k
	aM = l0 + 20
	q = *(*int32)(unsafe.Add(a, uint32(aM)))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bC
	if q == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto e
	}
	Fn2144(m, q)
	a = m.M
e:
	I = 0
	aP = 8
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aR+85))))
	if bD&aP == I {
		aS = I
		goto J
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aR+28)))
	bF = *(*int32)(unsafe.Add(a, uint32(aQ+bE)))
	aS = bF
J:
	if aS != 0 {
		goto K
	}
	aT = I
L:
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = aT
	f = 20198636
	goto a
H:
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aB + 1
	goto h
K:
	aT = 4263
	goto L
}
func Fn8163(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, l, w, x, k, v, y, z, A, G, H, B, C int32
	var j, I, J, K, L, N, O, P, Q, D, n, c, d, e, f, g int64
	var h, i, o, p, q, r, s, t, u int64
	_ = H
	E = m.G0
	b = E - 320
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int64)(unsafe.Add(a, uint32(l)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	base.MemoryFill(m, b+64, int32(0), int32(256))
	D = j & 127
	w = base.I32_wrap_i64(D)
	if D == 0 {
		x = 128
	} else {
		x = w
	}
	if j != 0 {
		k = x
	} else {
		k = w
	}
	if k == 0 {
	} else {
		v = k & 127
		if v != 0 {
			y = v
		} else {
			y = 128
		}
		if k != 0 {
			z = y
		} else {
			z = v
		}
		base.MemoryCopy(m, b+64, F+k-z, k)
	}
	A = b + 64
	G = 128
	*(*uint8)(unsafe.Add(a, uint32(A+k))) = uint8(G)
	H = base.B2i32(111 < uint32(k))
	if 111 < uint32(k) {
		B = 240
	} else {
		B = 112
	}
	*(*int64)(unsafe.Add(a, uint32(A+B))) = (int64(uint64((j-base.I64_extend_i32_u(k))&(j^-1))>>60)&8 | int64(uint64(j)>>61)) << 56
	if 111 < uint32(k) {
		C = 248
	} else {
		C = 120
	}
	*(*int64)(unsafe.Add(a, uint32(b+64+C))) = j<<59 | j<<43&71776119061217280 | (j<<27&280375465082880 | j<<11&1095216660480) | (int64(uint64(j)>>5)&4278190080 | int64(uint64(j)>>21)&16711680 | (int64(uint64(j)>>37)&65280 | int64(uint64(j<<3)>>56)))
	Fn8143(m, b+64, b)
	a = m.M
	if uint32(k) < 112 {
	} else {
		Fn8143(m, b+192, b)
		a = m.M
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = n<<(uint(c)%64) | n&d<<(uint(e)%64) | (n&f<<(uint(g)%64) | n&h<<(uint(i)%64)) | (int64(uint64(n)>>(uint(i)%64))&h | int64(uint64(n)>>(uint(g)%64))&f | (int64(uint64(n)>>(uint(e)%64))&d | int64(uint64(n)>>(uint(c)%64))))
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = o<<(uint(c)%64) | o&d<<(uint(e)%64) | (o&f<<(uint(g)%64) | o&h<<(uint(i)%64)) | (int64(uint64(o)>>(uint(i)%64))&h | int64(uint64(o)>>(uint(g)%64))&f | (int64(uint64(o)>>(uint(e)%64))&d | int64(uint64(o)>>(uint(c)%64))))
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = q<<(uint(c)%64) | q&d<<(uint(e)%64) | (q&f<<(uint(g)%64) | q&h<<(uint(i)%64)) | (int64(uint64(q)>>(uint(i)%64))&h | int64(uint64(q)>>(uint(g)%64))&f | (int64(uint64(q)>>(uint(e)%64))&d | int64(uint64(q)>>(uint(c)%64))))
	r = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = r<<(uint(c)%64) | r&d<<(uint(e)%64) | (r&f<<(uint(g)%64) | r&h<<(uint(i)%64)) | (int64(uint64(r)>>(uint(i)%64))&h | int64(uint64(r)>>(uint(g)%64))&f | (int64(uint64(r)>>(uint(e)%64))&d | int64(uint64(r)>>(uint(c)%64))))
	s = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = s<<(uint(c)%64) | s&d<<(uint(e)%64) | (s&f<<(uint(g)%64) | s&h<<(uint(i)%64)) | (int64(uint64(s)>>(uint(i)%64))&h | int64(uint64(s)>>(uint(g)%64))&f | (int64(uint64(s)>>(uint(e)%64))&d | int64(uint64(s)>>(uint(c)%64))))
	t = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = t<<(uint(c)%64) | t&d<<(uint(e)%64) | (t&f<<(uint(g)%64) | t&h<<(uint(i)%64)) | (int64(uint64(t)>>(uint(i)%64))&h | int64(uint64(t)>>(uint(g)%64))&f | (int64(uint64(t)>>(uint(e)%64))&d | int64(uint64(t)>>(uint(c)%64))))
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = u<<(uint(c)%64) | u&d<<(uint(e)%64) | (u&f<<(uint(g)%64) | u&h<<(uint(i)%64)) | (int64(uint64(u)>>(uint(i)%64))&h | int64(uint64(u)>>(uint(g)%64))&f | (int64(uint64(u)>>(uint(e)%64))&d | int64(uint64(u)>>(uint(c)%64))))
	m.G0 = b + 320
	return
}
func Fn8228(m *base.Module, l0 int32) int32 {
	a := m.M
	var al, c, C, d, am, B, D, e, an, f, T, ao, E, g, ap, h int32
	var U, aq, F, i, ar, j, V, as, G, k, at, l, W, au, H, n int32
	var av, o, X, aw, I, p, ax, q, Y, ay, J, r, az, s, Z, aA int32
	var K, t, aB, u, aa, aC, L, v, aD, w, ab, aE, N, x, aF, y int32
	var ac, aG, aH, O, ad, aI, P, aJ, Q, z, aK, A, ae, aL, aM, af int32
	var aN, ag, R, aO, aP, aQ, ah, S, aR, b int32
	var ai, aj, ak int64
	_, _, _ = aJ, aO, aR
	al = m.G0
	c = al - 48
	m.G0 = c
	switch l0 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	case 8:
		goto w
	case 9:
		goto x
	case 10:
		goto y
	case 11:
		goto z
	case 12:
		goto A
	case 13:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 576
	*(*int32)(unsafe.Add(a, uint32(c))) = 16961410
	aP = *(*int32)(unsafe.Add(a, _consts[75]))
	aQ = m.G0
	ah = 16
	S = aQ - ah
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = c
	aR = Fn12717(m, aP, 17055801, c)
	a = m.M
	m.G0 = S + ah
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 48
	return b
b:
	b = 0
	goto a
C:
	Fn12726(m, d)
	a = m.M
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 16994798
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 568
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16961410
	aM = *(*int32)(unsafe.Add(a, _consts[75]))
	af = c + 32
	aN = m.G0
	ag = 16
	R = aN - ag
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = af
	aO = Fn12717(m, aM, 17054609, af)
	a = m.M
	m.G0 = R + ag
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Q = base.I32_wrap_i64(base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(int32(8)))
	z = Fn12723(m, Q)
	a = m.M
	if z == 0 {
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(z+-4))))
	if aK&3 == 0 {
		goto c
	}
	if Q == 0 {
		goto c
	}
	base.MemoryFill(m, z, int32(0), Q)
c:
	if z == 0 {
		b = 0
		goto a
	}
	A = Fn12723(m, 8)
	a = m.M
	if A == 0 {
		goto D
	}
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+3)) = uint8(ae)
	*(*uint16)(unsafe.Add(a, uint32(A)+1)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z
	aL = 12
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aL)
	b = A
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16994798
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 505
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16961410
	aH = *(*int32)(unsafe.Add(a, _consts[75]))
	O = 16
	ad = c + O
	aI = m.G0
	P = aI - O
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ad
	aJ = Fn12717(m, aH, 17054609, ad)
	a = m.M
	m.G0 = P + O
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	N = base.I32_wrap_i64(base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(int32(4)))
	x = Fn12723(m, N)
	a = m.M
	if x == 0 {
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(x+-4))))
	if aF&3 == 0 {
		goto d
	}
	if N == 0 {
		goto d
	}
	base.MemoryFill(m, x, int32(0), N)
d:
	if x == 0 {
		b = 0
		goto a
	}
	y = Fn12723(m, 8)
	a = m.M
	if y == 0 {
		goto E
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+3)) = uint8(ac)
	*(*uint16)(unsafe.Add(a, uint32(y)+1)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x
	aG = 10
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aG)
	b = y
	goto a
x:
	L = base.I32_wrap_i64(base.I64_extend_i32_u(int32(25)) * base.I64_extend_i32_u(int32(8)))
	v = Fn12723(m, L)
	a = m.M
	if v == 0 {
		goto e
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(v+-4))))
	if aD&3 == 0 {
		goto e
	}
	if L == 0 {
		goto e
	}
	base.MemoryFill(m, v, int32(0), L)
e:
	if v == 0 {
		b = 0
		goto a
	}
	w = Fn12723(m, 8)
	a = m.M
	if w == 0 {
		goto F
	}
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+3)) = uint8(ab)
	*(*uint16)(unsafe.Add(a, uint32(w)+1)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = v
	aE = 9
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aE)
	b = w
	goto a
w:
	K = base.I32_wrap_i64(base.I64_extend_i32_u(int32(25)) * base.I64_extend_i32_u(int32(8)))
	t = Fn12723(m, K)
	a = m.M
	if t == 0 {
		goto f
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(t+-4))))
	if aB&3 == 0 {
		goto f
	}
	if K == 0 {
		goto f
	}
	base.MemoryFill(m, t, int32(0), K)
f:
	if t == 0 {
		b = 0
		goto a
	}
	u = Fn12723(m, 8)
	a = m.M
	if u == 0 {
		goto G
	}
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+3)) = uint8(aa)
	*(*uint16)(unsafe.Add(a, uint32(u)+1)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t
	aC = 8
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aC)
	b = u
	goto a
v:
	J = base.I32_wrap_i64(base.I64_extend_i32_u(int32(25)) * base.I64_extend_i32_u(int32(8)))
	r = Fn12723(m, J)
	a = m.M
	if r == 0 {
		goto g
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r+-4))))
	if az&3 == 0 {
		goto g
	}
	if J == 0 {
		goto g
	}
	base.MemoryFill(m, r, int32(0), J)
g:
	if r == 0 {
		b = 0
		goto a
	}
	s = Fn12723(m, 8)
	a = m.M
	if s == 0 {
		goto H
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+3)) = uint8(Z)
	*(*uint16)(unsafe.Add(a, uint32(s)+1)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = r
	aA = 7
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aA)
	b = s
	goto a
u:
	I = base.I32_wrap_i64(base.I64_extend_i32_u(int32(25)) * base.I64_extend_i32_u(int32(8)))
	p = Fn12723(m, I)
	a = m.M
	if p == 0 {
		goto h
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p+-4))))
	if ax&3 == 0 {
		goto h
	}
	if I == 0 {
		goto h
	}
	base.MemoryFill(m, p, int32(0), I)
h:
	if p == 0 {
		b = 0
		goto a
	}
	q = Fn12723(m, 8)
	a = m.M
	if q == 0 {
		goto I
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+3)) = uint8(Y)
	*(*uint16)(unsafe.Add(a, uint32(q)+1)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p
	ay = 6
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ay)
	b = q
	goto a
t:
	ak = base.I64_extend_i32_u(int32(8))
	H = base.I32_wrap_i64(ak * ak)
	n = Fn12723(m, H)
	a = m.M
	if n == 0 {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n+-4))))
	if av&3 == 0 {
		goto i
	}
	if H == 0 {
		goto i
	}
	base.MemoryFill(m, n, int32(0), H)
i:
	if n == 0 {
		b = 0
		goto a
	}
	o = Fn12723(m, 8)
	a = m.M
	if o == 0 {
		goto J
	}
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+3)) = uint8(X)
	*(*uint16)(unsafe.Add(a, uint32(o)+1)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n
	aw = 5
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aw)
	b = o
	goto a
s:
	aj = base.I64_extend_i32_u(int32(8))
	G = base.I32_wrap_i64(aj * aj)
	k = Fn12723(m, G)
	a = m.M
	if k == 0 {
		goto j
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k+-4))))
	if at&3 == 0 {
		goto j
	}
	if G == 0 {
		goto j
	}
	base.MemoryFill(m, k, int32(0), G)
j:
	if k == 0 {
		b = 0
		goto a
	}
	l = Fn12723(m, 8)
	a = m.M
	if l == 0 {
		goto K
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+3)) = uint8(W)
	*(*uint16)(unsafe.Add(a, uint32(l)+1)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	au = 4
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(au)
	b = l
	goto a
r:
	F = base.I32_wrap_i64(base.I64_extend_i32_u(int32(8)) * base.I64_extend_i32_u(int32(4)))
	i = Fn12723(m, F)
	a = m.M
	if i == 0 {
		goto k
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i+-4))))
	if ar&3 == 0 {
		goto k
	}
	if F == 0 {
		goto k
	}
	base.MemoryFill(m, i, int32(0), F)
k:
	if i == 0 {
		b = 0
		goto a
	}
	j = Fn12723(m, 8)
	a = m.M
	if j == 0 {
		goto L
	}
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(V)
	*(*uint16)(unsafe.Add(a, uint32(j)+1)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i
	as = 3
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(as)
	b = j
	goto a
q:
	E = base.I32_wrap_i64(base.I64_extend_i32_u(int32(8)) * base.I64_extend_i32_u(int32(4)))
	g = Fn12723(m, E)
	a = m.M
	if g == 0 {
		goto l
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g+-4))))
	if ap&3 == 0 {
		goto l
	}
	if E == 0 {
		goto l
	}
	base.MemoryFill(m, g, int32(0), E)
l:
	if g == 0 {
		b = 0
		goto a
	}
	h = Fn12723(m, 8)
	a = m.M
	if h == 0 {
		goto M
	}
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(U)
	*(*uint16)(unsafe.Add(a, uint32(h)+1)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	aq = 2
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aq)
	b = h
	goto a
p:
	D = base.I32_wrap_i64(base.I64_extend_i32_u(int32(5)) * base.I64_extend_i32_u(int32(4)))
	e = Fn12723(m, D)
	a = m.M
	if e == 0 {
		goto m
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e+-4))))
	if an&3 == 0 {
		goto m
	}
	if D == 0 {
		goto m
	}
	base.MemoryFill(m, e, int32(0), D)
m:
	if e == 0 {
		b = 0
		goto a
	}
	f = Fn12723(m, 8)
	a = m.M
	if f == 0 {
		goto N
	}
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(T)
	*(*uint16)(unsafe.Add(a, uint32(f)+1)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ao)
	b = f
	goto a
o:
	ai = base.I64_extend_i32_u(int32(4))
	C = base.I32_wrap_i64(ai * ai)
	d = Fn12723(m, C)
	a = m.M
	if d == 0 {
		goto n
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d+-4))))
	if am&3 == 0 {
		goto n
	}
	if C == 0 {
		goto n
	}
	base.MemoryFill(m, d, int32(0), C)
n:
	if d == 0 {
		b = 0
		goto a
	}
	B = Fn12723(m, 8)
	a = m.M
	if B == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	b = B
	goto a
N:
	Fn12726(m, e)
	a = m.M
	goto b
M:
	Fn12726(m, g)
	a = m.M
	goto b
L:
	Fn12726(m, i)
	a = m.M
	goto b
K:
	Fn12726(m, k)
	a = m.M
	goto b
J:
	Fn12726(m, n)
	a = m.M
	goto b
I:
	Fn12726(m, p)
	a = m.M
	goto b
H:
	Fn12726(m, r)
	a = m.M
	goto b
G:
	Fn12726(m, t)
	a = m.M
	goto b
F:
	Fn12726(m, v)
	a = m.M
	goto b
E:
	Fn12726(m, x)
	a = m.M
	goto b
D:
	Fn12726(m, z)
	a = m.M
	goto b
	goto b
}
func Fn8483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, i, g, j, l, U, V, W, X, u, Y, v, w, x, y, h int32
	var o, c, p, Z, aa, ab, ac, z, ad, A, e, B, C, ae, D, E int32
	var af, F, G, f, H, d, q, I, ag, ah, ai, aj, J, n, ak, al int32
	var k, K, L, N, am, O, P, an, Q, R, ao, S, r, s, ap, aq int32
	var ar, t, b int32
	T = m.G0
	i = T - 16
	m.G0 = i
	g = -1
	j = l2 - l1
	if j < 2 {
		b = g
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if l == 0 {
		goto s
	}
	switch l + -216 {
	case 0, 1, 2, 3:
		goto l
	case 4, 5, 6, 7:
		goto e
	default:
	case 39:
		goto t
	}
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[76]))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	Y = *(*int32)(unsafe.Add(a, uint32(X<<5|int32(uint32(u)>>3)&28)+uint32(_consts[77])))
	if int32(uint32(Y)>>(uint(u)%32))&1 == 0 {
		goto e
	}
u:
	v = 2
	w = l1 + v
	x = l2 - w
	if x < v {
		b = g
		goto a
	}
	y = l0 + 72
	h = 0
	o = x
v:
	c = l1 + h
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	switch p + -216 {
	case 0, 1, 2, 3:
		goto n
	case 4, 5, 6, 7:
		goto h
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto i
	case 39:
		goto w
	default:
	}
	if p == 0 {
		goto x
	}
i:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[78]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	ad = *(*int32)(unsafe.Add(a, uint32(ac<<5|int32(uint32(z)>>3)&28)+uint32(_consts[77])))
	if int32(uint32(ad)>>(uint(z)%32))&1 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 2
b:
	b = 0
a:
	m.G0 = i + 16
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	goto b
y:
	if j != 2 {
		goto e
	}
	b = -2
	goto a
l:
	if 4 <= uint32(j) {
		goto e
	}
	b = -2
	goto a
t:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 253 < uint32(W) {
		goto e
	}
	goto m
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0+U+72))))
	switch V + -5 {
	default:
		goto e
	case 1:
		goto y
	case 2:
		goto l
	case 17, 19:
		goto u
	case 24:
		goto m
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	goto b
z:
	L = c + 2
	N = i + 12
	*(*int32)(unsafe.Add(a, uint32(N))) = 11
	if L-l1 != 6 {
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if am != 0 {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if O != 120 {
		goto A
	}
	P = 0
B:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if an != 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if Q == 109 {
		R = P
		goto C
	}
	if Q != 77 {
		goto c
	}
	R = 1
C:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if ao != 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if S == 108 {
		goto D
	}
	if S != 76 {
		goto c
	}
	r = 0
p:
	if r != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
	goto b
h:
	t = c + 2
	goto j
F:
	e = 11
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	if l != 0 {
		f = e
		goto d
	}
	if h != 4 {
		f = e
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if B != 120 {
		goto G
	}
	C = 0
H:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if ae != 0 {
		f = e
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if D == 109 {
		E = C
		goto I
	}
	if D != 77 {
		f = e
		goto d
	}
	E = 1
I:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if af != 0 {
		f = e
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if F == 76 {
		goto q
	}
	if F != 108 {
		f = e
		goto d
	}
	if E != 0 {
		goto q
	}
	G = 12
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	f = G
d:
	H = j - h + -4
	if H < 2 {
		b = g
		goto a
	}
	d = c + 4
	q = H
J:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	switch I + -216 {
	case 0, 1, 2, 3:
		goto r
	case 4, 5, 6, 7:
		goto f
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto k
	case 39:
		goto K
	default:
	}
	if I != 0 {
		goto k
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(y+ah))))
	switch ai {
	case 0, 1, 8:
		goto f
	default:
	case 6:
		goto L
	case 7:
		goto r
	case 15:
		goto M
	}
k:
	k = d + 2
g:
	K = l2 - k
	if 1 < K {
		d = k
		q = K
		goto J
	}
	b = g
	goto a
n:
	if 4 <= uint32(o) {
		goto N
	}
	b = -2
	goto a
O:
	if j+-4 != h {
		goto P
	}
	b = -2
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 2
	goto b
o:
	A = o + -2
	if 1 < A {
		h = h + 2
		o = A
		goto v
	}
	b = g
	goto a
x:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y+aa))))
	switch ab + -5 {
	case 0:
		goto Q
	case 1:
		goto O
	case 2:
		goto n
	default:
		goto h
	case 4, 5, 16:
		goto F
	case 10:
		goto z
	case 17, 19, 20, 21, 22:
		goto o
	case 24:
		goto i
	}
w:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if uint32(Z) <= 253 {
		goto i
	}
	goto h
P:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 2
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 2
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 2
	goto b
G:
	if B != 88 {
		f = e
		goto d
	}
	C = 1
	goto H
M:
	J = 2
	n = d + J
	if l2-n < J {
		b = g
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	if ak != 0 {
		k = n
		goto g
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if al != 62 {
		k = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = d + 4
	b = f
	goto a
R:
	k = d + 4
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	goto b
r:
	if 4 <= uint32(q) {
		goto S
	}
	b = -2
	goto a
K:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 253 < uint32(ag) {
		goto f
	}
	goto k
L:
	if q == 2 {
		b = -2
		goto a
	}
	k = d + 3
	goto g
S:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	if aj&252 == 220 {
		goto R
	}
	goto f
E:
	if j-h+-4 < 2 {
		b = g
		goto a
	}
	s = c + 4
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	if ap != 0 {
		t = s
		goto j
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aq != 62 {
		t = s
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 6
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b = ar
	goto a
c:
	r = 1
	goto p
A:
	if O != 88 {
		goto c
	}
	P = 1
	goto B
D:
	if R != 0 {
		r = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 12
	goto c
}
func Fn8987(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a4, b, n, q, a5, i, ab, ac, a6, A, a7, a8, a9, ba, ad, B int32
	var U, ae, af, ag, bb, V, ah, bc, k, d, C, l, g, ai, bd, c int32
	var D, w, be, E, bf, bg, j, aj, ak, bh, F, bi, bj, bk, bl, al int32
	var G, W, am, an, ao, X, bm, o, Y, bn, bo, bp, ap, aq, r, bq int32
	var ar, as, br, at, bs, au, av, bt, aw, ax, ay, bu, x, az, aA, aB int32
	var H, I, J, bv, bw, aC, K, bx, by, bz, bA, s, aD, aE, bB, bC int32
	var bD, bE, bF, aF, bG, aG, e, bH, t, L, aH, aI, N, bI, bJ, aJ int32
	var O, bK, bL, bM, bN, u, aK, aL, bO, bP, bQ, bR, aM, bS, aN, f int32
	var bT, v, P, aO, bU, h, bV, bW, y, bX, Q, aP, aQ, aR, p, z int32
	var R, bY, bZ, b0, S, aS, aT, aU, Z, aV, aW, aX, aY, aZ, a0, b1 int32
	var aa, a1, a2, a3, T int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int64
	_ = bt
	a4 = m.G0
	b = a4 - 160
	m.G0 = b
	n = b + 112
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = m.G0
	i = a5 - 64
	m.G0 = i
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 1
C:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac
	a6 = Fn2158(m, l2, q, i+12)
	a = m.M
	switch a6 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	A = Fn4125(m)
	a = m.M
	if A == 0 {
		goto F
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a8 = *(*int32)(unsafe.Add(a, _consts[79]))
	if a8 == 2 {
		goto G
	}
	Fn8564(m, i+63)
	a = m.M
G:
	a9 = *(*int32)(unsafe.Add(a, _consts[80]))
	if a7 != a9 {
		goto H
	}
	Fn8570(m, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ag = 1
	bb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bb != ag {
		goto J
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	T = ag
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 160
	return
c:
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto l
	}
	Fn2144(m, q)
	a = m.M
l:
	m.G0 = i + 64
	goto I
m:
	B = i + 24
	b2 = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = b5
	U = 1
	goto c
F:
	Fn8566(m, i+24)
	a = m.M
	goto m
H:
	Fn8565(m, i+24, A)
	a = m.M
	goto m
D:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ad
	U = ad
	goto c
E:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ba
	U = ac
	goto c
J:
	V = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if V == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		a2 = V
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = b + 8
	d = b + 120
	C = b + 48
	l = bc
	g = V
	ai = ah << 4
K:
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	if bd != 0 {
		goto L
	}
	c = *(*int32)(unsafe.Add(a, uint32(l+4)))
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if D == 20190240 {
		goto M
	}
	w = *(*int32)(unsafe.Add(a, _consts[81]))
	if 1073741823 < w {
		E = D
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = w + 1
	if w == 1073741823 {
		E = D
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = w
	if w != 0 {
		E = D
		goto d
	}
	Fn2144(m, 20190240)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	E = be
d:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if bf&32 != 0 {
		goto N
	}
	bg = m.G0
	j = bg - 64
	m.G0 = j
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
O:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ak
	bh = Fn2158(m, g, c, j+12)
	a = m.M
	switch bh {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	F = Fn4125(m)
	a = m.M
	if F == 0 {
		goto R
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bj = *(*int32)(unsafe.Add(a, _consts[79]))
	if bj == 2 {
		goto S
	}
	Fn8564(m, j+63)
	a = m.M
S:
	bk = *(*int32)(unsafe.Add(a, _consts[80]))
	if bi != bk {
		goto T
	}
	Fn8570(m, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a3
	T = a3
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a2
	T = 0
	goto b
p:
	a2 = aa
	goto o
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto q
	}
	Fn2144(m, g)
	a = m.M
q:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b1 == 0 {
		goto U
	}
	cI = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cL
	T = 1
	goto b
e:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
r:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto s
	}
	Fn2144(m, c)
	a = m.M
s:
	if N != 0 {
		goto V
	}
	Fn8816(m, b+40)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto a
W:
	Fn8570(m, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bU = m.G0
	h = bU - 96
	m.G0 = h
	bV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+87)))
	if bW&16 != 0 {
		Z = 0
		goto t
	}
	y = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741823 < y {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = y + 1
	if y == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = y
	if y != 0 {
		goto f
	}
	Fn2144(m, 20225472)
	a = m.M
f:
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	switch bX {
	default:
	case 1:
		goto X
	case 2:
		goto Y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aP {
		p = Q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aP + 1
	p = Q
g:
	z = Fn504(m, g, p)
	a = m.M
	if z == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	aS = 0
aa:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto u
	}
	Fn2144(m, p)
	a = m.M
u:
	if z != 0 {
		Z = z
		goto t
	}
	Fn8816(m, h+8)
	a = m.M
	Z = z
t:
	m.G0 = h + 96
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	goto a
N:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
ab:
	N = Fn504(m, g, c)
	a = m.M
	if N == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	goto r
M:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	X = b + 80
	bm = m.G0
	o = bm - 16
	m.G0 = o
	Y = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if Y == 20193232 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Y+84)))
	if bn&536870912 != 0 {
		goto h
	}
	bo = Fn2627(m, Y, 20193232)
	a = m.M
	if bo != 0 {
		goto h
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	J = -1
v:
	m.G0 = o + 16
	if J < 0 {
		goto ae
	}
	if J != 0 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto w
	}
	Fn2144(m, c)
	a = m.M
w:
	m.G0 = j + 64
	goto a
x:
	G = j + 24
	ca = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cd
	W = 1
	goto i
R:
	Fn8566(m, j+24)
	a = m.M
	goto x
T:
	Fn8565(m, j+24, F)
	a = m.M
	goto x
P:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	W = al
	goto i
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	W = ak
	goto i
y:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(k))) = cp
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto e
ag:
	t = b + 40
	L = Fn12722(m, 8)
	a = m.M
	if L != 0 {
		goto ah
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aF = 0
	bG = m.G0
	aG = 48
	e = bG - aG
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aF)
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bH)
	Fn11411(m, e+36, e+47)
	a = m.M
	ce = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = ch
	m.G0 = e + aG
	ci = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cl
	goto y
af:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto e
ae:
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = bw + 88
	K = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bv
	if K == 0 {
		goto ag
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)+4))
	by = *(*int32)(unsafe.Add(a, _consts[79]))
	if by == 2 {
		goto aj
	}
	bz = 0
	bA = m.G0
	s = bA - 16
	m.G0 = s
	aD = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = bz
	aE = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b + 159
	bB = *(*int32)(unsafe.Add(a, _consts[79]))
	if bB != 2 {
		goto ak
	}
	Fn4273(m, aE)
	a = m.M
	bC = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = aD
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if bD == bC {
		goto z
	}
	Fn8563(m)
	a = m.M
z:
	m.G0 = s + 16
aj:
	bE = *(*int32)(unsafe.Add(a, _consts[80]))
	if bx != bE {
		goto ai
	}
	Fn8570(m, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bp = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bp != 20225472 {
		goto al
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ap != -1 {
		ay = ap
		goto A
	}
al:
	aq = Fn2165(m, c)
	a = m.M
	if aq != -1 {
		ay = aq
		goto A
	}
	r = Fn4125(m)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(r+4)))
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	if bq == ar {
		goto am
	}
	Fn4105(m, r)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	J = -1
	goto v
A:
	bu = Fn1781(m, g, c, ay, o+12)
	a = m.M
	if bu != -3 {
		goto an
	}
	H = 0
	I = -1
k:
	*(*int32)(unsafe.Add(a, uint32(X))) = H
	J = I
	goto v
am:
	as = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if as != 20193232 {
		goto ao
	}
	au = 17036955
	av = ar
ap:
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = r
	bt = Fn4103(m, av, au, o)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto j
	}
	Fn2144(m, r)
	a = m.M
	goto j
ao:
	br = Fn2627(m, as, 20193232)
	a = m.M
	if br != 0 {
		goto aq
	}
	at = 17036996
ar:
	bs = *(*int32)(unsafe.Add(a, _consts[6]))
	au = at
	av = bs
	goto ap
aq:
	at = 17036955
	goto ar
an:
	x = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if x == 0 {
		az = 0
		H = az
		I = az
		goto k
	}
	aA = 1
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		H = x
		I = aA
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aB + 1
	H = x
	I = aA
	goto k
ak:
	Fn11406(m, s+4)
	a = m.M
	goto z
ah:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(L))) = 19765396
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+28)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aH)
	goto y
ac:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[4]))
	aJ = bJ + 88
	O = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bI
	if O == 0 {
		goto as
	}
	bK = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bL = *(*int32)(unsafe.Add(a, _consts[79]))
	if bL == 2 {
		goto at
	}
	bM = 0
	bN = m.G0
	u = bN - 16
	m.G0 = u
	aK = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = bM
	aL = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b + 159
	bO = *(*int32)(unsafe.Add(a, _consts[79]))
	if bO != 2 {
		goto au
	}
	Fn4273(m, aL)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = aK
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if bQ == bP {
		goto B
	}
	Fn8563(m)
	a = m.M
B:
	m.G0 = u + 16
at:
	bR = *(*int32)(unsafe.Add(a, _consts[80]))
	if bK == bR {
		goto W
	}
	aM = 0
	bS = m.G0
	aN = 48
	f = bS - aN
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aM)
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(bT)
	Fn11411(m, f+36, f+47)
	a = m.M
	cq = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = ct
	m.G0 = f + aN
	cu = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cx
av:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(C))) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	goto r
as:
	v = b + 80
	P = Fn12722(m, 8)
	a = m.M
	if P != 0 {
		goto aw
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn11406(m, u+4)
	a = m.M
	goto B
aw:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(P))) = 19765396
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+28)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aO)
	goto av
ax:
	Fn8570(m, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cD = int64(*(*uint32)(unsafe.Add(a, uint32(l)+4)))
	aR = Fn1669(m, 0-cD)
	a = m.M
	if aR == 0 {
		goto ay
	}
	p = aR
	goto g
X:
	cC = int64(*(*uint32)(unsafe.Add(a, uint32(l)+4)))
	aQ = Fn1650(m, cC)
	a = m.M
	if aQ != 0 {
		p = aQ
		goto g
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	R = Fn4125(m)
	a = m.M
	if R == 0 {
		goto az
	}
	bY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bZ = *(*int32)(unsafe.Add(a, _consts[79]))
	if bZ == 2 {
		goto aA
	}
	Fn8564(m, h+95)
	a = m.M
aA:
	b0 = *(*int32)(unsafe.Add(a, _consts[80]))
	if bY == b0 {
		goto ax
	}
	Fn8565(m, h+56, R)
	a = m.M
aB:
	S = h + 56
	cE = *(*int64)(unsafe.Add(a, uint32(S)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cH
	aS = 1
	goto aa
az:
	Fn8566(m, h+56)
	a = m.M
	goto aB
U:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aa == 0 {
		goto n
	}
	a1 = ai + -16
	if a1 != 0 {
		l = l + 16
		g = aa
		ai = a1
		goto K
	}
	goto p
	goto p
}
func Fn9146(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aI, aJ, b, aK, aL, O, aM, aN, i, P, Q, aO, aP, aQ, aR, R int32
	var aS, aT, f, aU, aV, S, v, aW, aX, aY, aZ, k, T, U, a0, a1 int32
	var a2, a3, w, V, a4, W, c, a5, a6, g, a7, a8, X, x, a9, ba int32
	var bb, bc, l, Y, Z, bd, be, bf, bg, y, aa, bh, ab, d, bi, ac int32
	var n, bj, o, ad, z, bk, bl, bm, A, ae, af, ag, bn, bo, bp, bq int32
	var br, bs, ah, bt, bu, j, ai, aj, bv, bw, bx, by, ak, bz, h, bA int32
	var bB, al, B, bC, bD, bE, bF, p, am, an, bG, bH, bI, bJ, C, ao int32
	var bK, ap, e, bL, q, D, aq, bM, E, r, bN, s, ar, F, bO, bP int32
	var bQ, G, as, at, bR, bS, au, av, aw, ax, ay, az, N, aA, aB, H int32
	var bT, aC, aD, t, I, aE, J, bU, u, K, aF, bV, L, aG, aH int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int64
	_, _ = aI, bq
	aI = 0
	aJ = m.G0
	b = aJ - 272
	m.G0 = b
	bW = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bW
	aK = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 271
	if aK == 2 {
		R = 20507412
		goto l
	}
	aL = 20507408
	O = b + 8
	aM = 0
	aN = m.G0
	i = aN - 32
	m.G0 = i
	P = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = aM
	Q = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = P
	aO = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aO
	bX = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bX
	aP = *(*int32)(unsafe.Add(a, _consts[85]))
	if aP != 2 {
		goto m
	}
	Fn4273(m, Q)
	a = m.M
	aQ = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = P
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if aR == aQ {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = i + 32
	R = 20507412
l:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	f = Fn2167(m, aS, aT)
	a = m.M
	if f != 0 {
		goto n
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[4]))
	S = aV + 88
	v = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aU
	if v == 0 {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aX = *(*int32)(unsafe.Add(a, _consts[79]))
	if aX == 2 {
		goto p
	}
	aY = 0
	aZ = m.G0
	k = aZ - 16
	m.G0 = k
	T = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = aY
	U = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b + 271
	a0 = *(*int32)(unsafe.Add(a, _consts[79]))
	if a0 != 2 {
		goto q
	}
	Fn4273(m, U)
	a = m.M
	a1 = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = T
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if a2 == a1 {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = k + 16
p:
	a3 = *(*int32)(unsafe.Add(a, _consts[80]))
	if aW == a3 {
		goto r
	}
	w = b + 136
	V = 0
	a4 = m.G0
	W = 48
	c = a4 - W
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(V)
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(a5)
	Fn11411(m, c+36, c+47)
	a = m.M
	bY = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = b1
	m.G0 = c + W
s:
	bV = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bV)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = b + 136
	cA = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cD
	Fn8816(m, b+8)
	a = m.M
a:
	m.G0 = b + 272
	return
m:
	Fn8670(m, aL, i+8)
	a = m.M
	goto e
g:
	Fn2144(m, f)
	a = m.M
	goto a
b:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto a
	}
	goto g
t:
	Fn8570(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8570(m, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	u = b + 136
	K = Fn12722(m, 8)
	a = m.M
	if K != 0 {
		goto v
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = Fn862(m, f, a6)
	a = m.M
	if g != 0 {
		goto w
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[4]))
	X = a8 + 88
	x = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = a7
	if x == 0 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ba = *(*int32)(unsafe.Add(a, _consts[79]))
	if ba == 2 {
		goto y
	}
	bb = 0
	bc = m.G0
	l = bc - 16
	m.G0 = l
	Y = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = bb
	Z = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b + 271
	bd = *(*int32)(unsafe.Add(a, _consts[79]))
	if bd != 2 {
		goto z
	}
	Fn4273(m, Z)
	a = m.M
	be = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = Y
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if bf == be {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = l + 16
y:
	bg = *(*int32)(unsafe.Add(a, _consts[80]))
	if a9 == bg {
		goto u
	}
	y = b + 176
	aa = 0
	bh = m.G0
	ab = 48
	d = bh - ab
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aa)
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bi)
	Fn11411(m, d+36, d+47)
	a = m.M
	b2 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(y))) = b5
	m.G0 = d + ab
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	J = b + 176
	cw = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cz
	Fn8816(m, b+8)
	a = m.M
	bU = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bU)
	goto b
q:
	Fn11406(m, k+4)
	a = m.M
	goto f
x:
	t = b + 176
	I = Fn12722(m, 8)
	a = m.M
	if I != 0 {
		goto B
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ac = 48
	n = b + ac
	bj = m.G0
	o = bj - ac
	m.G0 = o
	ad = Fn2163(m, g)
	a = m.M
	if -1 < ad {
		goto C
	}
	z = Fn4125(m)
	a = m.M
	if z == 0 {
		goto D
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bl = *(*int32)(unsafe.Add(a, _consts[79]))
	if bl == 2 {
		goto E
	}
	Fn8564(m, o+47)
	a = m.M
E:
	bm = *(*int32)(unsafe.Add(a, _consts[80]))
	if bk == bm {
		goto F
	}
	Fn8565(m, o+8, z)
	a = m.M
G:
	A = o + 8
	b6 = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = b9
	af = 1
H:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(af)
	m.G0 = o + 48
	ag = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if bn != ag {
		goto I
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cd
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bo)
c:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto i
	}
	Fn2144(m, g)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az == 0 {
		goto g
	}
	goto a
z:
	Fn11406(m, l+4)
	a = m.M
	goto h
F:
	Fn8570(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(base.B2i32(ad != ae))
	af = ae
	goto H
D:
	Fn8566(m, o+8)
	a = m.M
	goto G
d:
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bT)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(H)
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
	goto b
J:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		H = N
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		H = N
		goto d
	}
	Fn2144(m, h)
	a = m.M
	H = N
	goto d
I:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if bp != 0 {
		H = ag
		goto d
	}
	bq = 0
	ce = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ce
	br = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b + 271
	if br == 2 {
		ak = 20507428
		goto K
	}
	bs = 20507424
	ah = b + 212
	bt = 0
	bu = m.G0
	j = bu - 32
	m.G0 = j
	ai = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = bt
	aj = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ai
	bv = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bv
	cf = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cf
	bw = *(*int32)(unsafe.Add(a, _consts[87]))
	if bw != 2 {
		goto L
	}
	Fn4273(m, aj)
	a = m.M
	bx = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = ai
	by = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if by == bx {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = j + 32
	ak = 20507428
K:
	bz = *(*int32)(unsafe.Add(a, uint32(ak)))
	h = Fn862(m, f, bz)
	a = m.M
	if h != 0 {
		goto M
	}
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[4]))
	al = bB + 88
	B = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bA
	if B == 0 {
		goto N
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bD = *(*int32)(unsafe.Add(a, _consts[79]))
	if bD == 2 {
		goto O
	}
	bE = 0
	bF = m.G0
	p = bF - 16
	m.G0 = p
	am = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = bE
	an = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b + 271
	bG = *(*int32)(unsafe.Add(a, _consts[79]))
	if bG != 2 {
		goto P
	}
	Fn4273(m, an)
	a = m.M
	bH = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = am
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if bI == bH {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = p + 16
O:
	bJ = *(*int32)(unsafe.Add(a, _consts[80]))
	if bC == bJ {
		goto t
	}
	C = b + 232
	ao = 0
	bK = m.G0
	ap = 48
	e = bK - ap
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(ao)
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bL)
	Fn11411(m, e+36, e+47)
	a = m.M
	cg = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(C))) = cj
	m.G0 = e + ap
Q:
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bM)
	E = b + 232
	ck = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cn
	goto c
L:
	Fn8670(m, bs, j+8)
	a = m.M
	goto j
M:
	r = b + 88
	bN = m.G0
	s = bN - 48
	m.G0 = s
	ar = Fn2163(m, h)
	a = m.M
	if -1 < ar {
		goto R
	}
	F = Fn4125(m)
	a = m.M
	if F == 0 {
		goto S
	}
	bO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bP = *(*int32)(unsafe.Add(a, _consts[79]))
	if bP == 2 {
		goto T
	}
	Fn8564(m, s+47)
	a = m.M
T:
	bQ = *(*int32)(unsafe.Add(a, _consts[80]))
	if bO == bQ {
		goto U
	}
	Fn8565(m, s+8, F)
	a = m.M
V:
	G = s + 8
	co = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = cr
	at = 1
W:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(at)
	m.G0 = s + 48
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if bR != 1 {
		goto J
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bS)
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
	goto c
N:
	q = b + 232
	D = Fn12722(m, 8)
	a = m.M
	if D != 0 {
		goto X
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn11406(m, p+4)
	a = m.M
	goto k
X:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(D))) = 19765396
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+28)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aq)
	goto Q
U:
	Fn8570(m, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(base.B2i32(ar != as))
	at = as
	goto W
S:
	Fn8566(m, s+8)
	a = m.M
	goto V
B:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(I))) = 19765396
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+28)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aE)
	goto A
v:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(K))) = 19765396
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+28)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aF)
	goto s
}
func Fn9229(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aA, b, aB, aC, aD, T, U, aE, aF, f, V, W, aG, aH, aI, aJ int32
	var X, Y, aK, F, aL, aM, aN, Z, aO, aP, aa, v, aQ, aR, aS, aT int32
	var j, ab, ac, aU, aV, aW, aX, w, ad, aY, ae, d, aZ, x, af, a0 int32
	var k, G, ag, a1, a2, a3, ah, ai, a4, a5, a6, a7, a8, g, aj, ak int32
	var a9, ba, bb, bc, al, y, bd, be, bf, bg, bh, am, bi, bj, bk, bl int32
	var bm, e, h, an, bn, H, z, bo, bp, bq, A, I, J, K, L, N int32
	var O, ao, ap, B, br, bs, aq, bt, bu, C, bv, D, E, l, ar, as int32
	var P, Q, n, o, p, q, r, s, t, bw, bx, R, at, by, c, bz int32
	var bA, bB, au, bC, bD, bE, bF, i, av, bG, bH, bI, aw, ax, bJ, ay int32
	var az, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, S, bZ, u int64
	var b0, b1, b2, b3, b4, b5, b6, b7 int64
	_, _, _ = aB, a4, bz
	aA = m.G0
	b = aA - 128
	m.G0 = b
	if l1 == 0 {
		goto g
	}
	aB = 0
	bM = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bM
	aC = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 127
	if aC == 2 {
		X = 20504012
		goto n
	}
	aD = 20504008
	T = 32
	U = b + T
	aE = 0
	aF = m.G0
	f = aF - T
	m.G0 = f
	V = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = aE
	W = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = V
	aG = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aG
	bN = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bN
	aH = *(*int32)(unsafe.Add(a, _consts[89]))
	if aH != 2 {
		goto o
	}
	Fn4273(m, W)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = V
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if aJ == aI {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = f + 32
	X = 20504012
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(X)))
	F = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if F == 20193232 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F+84)))
	if aL&536870912 != 0 {
		goto d
	}
	aM = Fn2627(m, F, 20193232)
	a = m.M
	if aM != 0 {
		goto d
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	Z = -1
p:
	switch Z {
	case 0:
		goto b
	case 1:
		goto q
	default:
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = aP + 88
	v = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aO
	if v == 0 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aR = *(*int32)(unsafe.Add(a, _consts[79]))
	if aR == 2 {
		goto s
	}
	aS = 0
	aT = m.G0
	j = aT - 16
	m.G0 = j
	ab = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = aS
	ac = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 127
	aU = *(*int32)(unsafe.Add(a, _consts[79]))
	if aU != 2 {
		goto t
	}
	Fn4273(m, ac)
	a = m.M
	aV = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = ab
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if aW == aV {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = j + 16
s:
	aX = *(*int32)(unsafe.Add(a, _consts[80]))
	if aQ == aX {
		goto u
	}
	w = b + 40
	ad = 0
	aY = m.G0
	ae = 48
	d = aY - ae
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ad)
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aZ)
	Fn11411(m, d+36, d+47)
	a = m.M
	bO = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = bR
	m.G0 = d + ae
	bS = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a0 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if G == 0 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if ag == 0 {
		goto x
	}
	m.T0[ag].(func(*base.Module, int32))(m, G)
	a = m.M
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a1 != 0 {
		Fn12726(m, G)
		a = m.M
	}
b:
	a4 = 0
	bW = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bW
	a5 = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 127
	if a5 == 2 {
		al = 20514308
		goto y
	}
	a6 = 20514304
	a7 = 0
	a8 = m.G0
	g = a8 - 32
	m.G0 = g
	aj = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = a7
	ak = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aj
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a9
	bX = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bX
	ba = *(*int32)(unsafe.Add(a, _consts[91]))
	if ba != 2 {
		goto z
	}
	Fn4273(m, ak)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = aj
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if bc == bb {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = g + 32
	al = 20514308
y:
	y = b + 109
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(al)))
	Fn9339(m, b+32, bd, be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bf == 0 {
		goto A
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+69)))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(bg)
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(bh)
	am = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	n = am
	o = bk
	p = int32(uint32(am) >> 8)
	q = bi
	r = bj
	s = bl
	u = bY
	t = bm
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+37)) = uint16(bw)
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p<<8 | n&255
	at = 1
B:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(at)
C:
	m.G0 = b + 128
	return
q:
	by = m.G0
	c = by - 64
	m.G0 = c
	if l1 == 0 {
		goto D
	}
	bz = 0
	b0 = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b0
	bA = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 63
	if bA == 2 {
		au = 20514676
		goto E
	}
	bB = Fn8648(m, 20514672, c+4)
	a = m.M
	au = bB
E:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(au)))
	Fn9339(m, c+16, bC, bD)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bE == 0 {
		goto F
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b4
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bF)
a:
	m.G0 = c + 64
	goto C
G:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(R)
	at = 0
	goto B
g:
	R = 0
	goto e
o:
	Fn8670(m, aD, f+8)
	a = m.M
	goto h
d:
	aN = Fn1831(m, Y, aK)
	a = m.M
	Z = aN
	goto p
r:
	x = Fn12722(m, 8)
	a = m.M
	if x != 0 {
		goto H
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn11406(m, j+4)
	a = m.M
	goto i
H:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(x))) = 19765396
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(af)
	goto v
w:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[82]))
	if !(a2 < a3) {
		Fn8601(m, k)
		a = m.M
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto b
	}
	Fn2144(m, k)
	a = m.M
	goto b
z:
	Fn8670(m, a6, g+8)
	a = m.M
	goto j
A:
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	h = Fn3114(m, e, b+32)
	a = m.M
	if h != 0 {
		goto I
	}
	an = b + 80
	bn = m.G0
	H = bn - 16
	m.G0 = H
	z = Fn4125(m)
	a = m.M
	if z == 0 {
		goto J
	}
	bo = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bp = *(*int32)(unsafe.Add(a, _consts[79]))
	if bp == 2 {
		goto K
	}
	Fn8564(m, H+15)
	a = m.M
K:
	bq = *(*int32)(unsafe.Add(a, _consts[80]))
	if bo == bq {
		goto L
	}
	Fn8565(m, an, z)
	a = m.M
M:
	m.G0 = H + 16
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	I = int32(uint32(A) >> 8)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	S = *(*int64)(unsafe.Add(a, uint32(b)+88))
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		n = A
		o = L
		p = I
		q = J
		r = K
		s = N
		u = S
		t = O
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		n = A
		o = L
		p = I
		q = J
		r = K
		s = N
		u = S
		t = O
		goto c
	}
	Fn2144(m, e)
	a = m.M
	n = A
	o = L
	p = I
	q = J
	r = K
	s = N
	u = S
	t = O
	goto c
I:
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch B + -5 {
	case 0:
		goto N
	default:
	case 2:
		goto O
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+116)
	Fn8591(m, b+32, 17052008, b)
	a = m.M
	C = Fn12723(m, 12)
	a = m.M
	if C == 0 {
		goto G
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bv
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(C))) = bZ
	D = h
	E = C
	l = 1
l:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto m
	}
	Fn2144(m, e)
	a = m.M
	if l == 0 {
		R = D
		goto e
	}
	P = 0
	n = P
	o = E
	p = P
	q = P
	r = 19578024
	s = 1
	u = 0
	t = l
	goto c
L:
	Fn8570(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8566(m, an)
	a = m.M
	goto M
N:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if bt^1634692198|(bu^116) != 0 {
		goto k
	}
	D = 1
	E = B
	l = 0
	goto l
O:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	bs = *(*int32)(unsafe.Add(a, uint32(h+3)))
	if br^946828137|(bs^825243192) != 0 {
		goto k
	}
	aq = 0
	D = aq
	E = B
	l = aq
	goto l
m:
	if l == 0 {
		R = D
		goto e
	}
	Q = 0
	n = Q
	o = E
	p = Q
	q = Q
	r = 19578024
	s = 1
	u = 0
	t = l
	goto c
D:
	bL = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bL)
	goto a
F:
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if i == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	av = Fn3114(m, i, c+4)
	a = m.M
	if av != 0 {
		goto Q
	}
	Fn8616(m, c+24)
	a = m.M
	b5 = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b7
	bG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bH
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax == 0 {
		goto f
	}
	goto a
P:
	bK = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bK)
	goto a
f:
	Fn2144(m, i)
	a = m.M
	goto a
Q:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn8700(m, l0, av, bJ)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn9332(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, g, c, j, A, B, C, k, D, l, E, F, G, H, n int32
	var o, p, I, J, K, L, N, q, O, e, h, r, d, s, P, Q int32
	var t, u, R, S, T, U, V, v, w, W, X, Y, Z, aa, f, x int32
	var i, ab, ac, ad, ae, y int32
	var af, ag, ah, ai int64
	z = m.G0
	b = z - 96
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = 1
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	k = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 20106744, j)
	a = m.M
	if g != 0 {
		if k != 0 {
			e = j
		} else {
			D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if D&128 == 0 {
				*(*int32)(unsafe.Add(a, uint32(b)+92)) = 19611464
				*(*int32)(unsafe.Add(a, uint32(b)+84)) = 19612888
				*(*int32)(unsafe.Add(a, uint32(b)+76)) = 19610552
				*(*int32)(unsafe.Add(a, uint32(b)+68)) = 19613248
				*(*int32)(unsafe.Add(a, uint32(b)+60)) = 19613232
				*(*int32)(unsafe.Add(a, uint32(b)+52)) = 19610520
				*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
				*(*int32)(unsafe.Add(a, uint32(b)+80)) = c + 32
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = c + 33
				*(*int32)(unsafe.Add(a, uint32(b)+64)) = c + 12
				*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + 20
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + 16
				*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 28
				q = 6
				O = Fn9323(m, l1, 19613316, 8, 19613268, q, b+48, q)
				a = m.M
				e = O
			} else {
				l = 1
				E = *(*int32)(unsafe.Add(a, uint32(l1)))
				F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				G = *(*int32)(unsafe.Add(a, uint32(F)+12))
				H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, 19775650, l)
				a = m.M
				if H != 0 {
					e = l
				} else {
					af = *(*int64)(unsafe.Add(a, uint32(l1)))
					n = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(n)
					*(*int64)(unsafe.Add(a, uint32(b)+12)) = af
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
					ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+36)) = ag
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
					o = 12
					*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + o
					*(*int32)(unsafe.Add(a, uint32(b)+92)) = 19611464
					*(*int32)(unsafe.Add(a, uint32(b)+84)) = 19612888
					*(*int32)(unsafe.Add(a, uint32(b)+76)) = 19610552
					*(*int32)(unsafe.Add(a, uint32(b)+68)) = 19613248
					*(*int32)(unsafe.Add(a, uint32(b)+60)) = 19613232
					*(*int32)(unsafe.Add(a, uint32(b)+52)) = 19610520
					*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
					*(*int32)(unsafe.Add(a, uint32(b)+80)) = c + 32
					*(*int32)(unsafe.Add(a, uint32(b)+72)) = c + 33
					*(*int32)(unsafe.Add(a, uint32(b)+64)) = c + o
					*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + 20
					*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + 16
					*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 44
					p = 6
					I = Fn9323(m, b+28, 19613316, 8, 19613268, p, b+48, p)
					a = m.M
					if I != 0 {
						e = n
					} else {
						J = *(*int32)(unsafe.Add(a, uint32(b)+28))
						K = *(*int32)(unsafe.Add(a, uint32(b)+32))
						L = *(*int32)(unsafe.Add(a, uint32(K)+12))
						N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 19630309, 2)
						a = m.M
						e = N
					}
				}
			}
		}
		if g == 1 {
			i = e
		} else {
			h = 0
			r = e
			for {
				if r&1 == 0 {
					d = c + h
					s = d + 36
					P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if P&128 == 0 {
						S = *(*int32)(unsafe.Add(a, uint32(l1)))
						T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						U = *(*int32)(unsafe.Add(a, uint32(T)+12))
						V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, 19774836, 2)
						a = m.M
						if V != 0 {
							f = 1
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+92)) = 19611464
							*(*int32)(unsafe.Add(a, uint32(b)+84)) = 19612888
							*(*int32)(unsafe.Add(a, uint32(b)+76)) = 19610552
							*(*int32)(unsafe.Add(a, uint32(b)+68)) = 19613248
							*(*int32)(unsafe.Add(a, uint32(b)+60)) = 19613232
							*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
							*(*int32)(unsafe.Add(a, uint32(b)+52)) = 19610520
							*(*int32)(unsafe.Add(a, uint32(b)+80)) = d + 68
							*(*int32)(unsafe.Add(a, uint32(b)+72)) = d + 69
							v = 48
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = d + v
							*(*int32)(unsafe.Add(a, uint32(b)+48)) = d + 56
							*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + 52
							*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 28
							w = 6
							W = Fn9323(m, l1, 19613316, 8, 19613268, w, b+v, w)
							a = m.M
							f = W
						}
					} else {
						ah = *(*int64)(unsafe.Add(a, uint32(l1)))
						Q = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(Q)
						*(*int64)(unsafe.Add(a, uint32(b)+12)) = ah
						*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
						ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+36)) = ai
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
						*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
						*(*int32)(unsafe.Add(a, uint32(b)+92)) = 19611464
						*(*int32)(unsafe.Add(a, uint32(b)+84)) = 19612888
						*(*int32)(unsafe.Add(a, uint32(b)+80)) = d + 68
						*(*int32)(unsafe.Add(a, uint32(b)+76)) = 19610552
						*(*int32)(unsafe.Add(a, uint32(b)+72)) = d + 69
						*(*int32)(unsafe.Add(a, uint32(b)+68)) = 19613248
						t = 48
						*(*int32)(unsafe.Add(a, uint32(b)+64)) = d + t
						*(*int32)(unsafe.Add(a, uint32(b)+60)) = 19613232
						*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
						*(*int32)(unsafe.Add(a, uint32(b)+52)) = 19610520
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = d + 56
						*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + 52
						*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 44
						u = 6
						R = Fn9323(m, b+28, 19613316, 8, 19613268, u, b+t, u)
						a = m.M
						if R == 0 {
							X = *(*int32)(unsafe.Add(a, uint32(b)+28))
							Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
							Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
							aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, 19630309, 2)
							a = m.M
							f = aa
						} else {
							f = 1
						}
					}
				} else {
					f = 1
				}
				x = h + 36
				if g*36+-36 != x {
					h = x
					r = f
					continue
				}
				break
				break
			}
			i = f
		}
	} else {
		i = k
	}
	if i != 0 {
		y = 1
	} else {
		ab = *(*int32)(unsafe.Add(a, uint32(l1)))
		ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
		ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, 20106745, 1)
		a = m.M
		y = ae
	}
	m.G0 = b + 96
	return y
}
func Fn9610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, b, ay, t, j, az, h, u, O, P, aA, Q, R, v, w, aB int32
	var aC, aD, aE, aF, x, aG, aH, aI, aJ, aK, aL, k, aM, aN, aO, aP int32
	var y, aQ, aR, aS, e, S, f, T, aT, z, U, V, W, g, aU, A int32
	var l, aV, i, B, X, Y, aW, Z, aa, C, D, aX, aY, aZ, a0, a1 int32
	var E, a2, a3, a4, a5, ab, a6, ac, n, F, o, a7, ad, a8, c, a9 int32
	var ba, bb, ae, bc, d, bd, be, G, H, bf, I, bg, bh, bi, bj, bk int32
	var J, K, bl, L, bm, bn, bo, bp, bq, br, p, q, af, ag, ah, ai int32
	var aj, ak, al, am, N, an, ao, r, s, ap, aq, ar, as, at, au, av int32
	var aw int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	_ = aN
	ax = m.G0
	b = ax - 112
	m.G0 = b
	ay = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay != t {
		x = t
		goto g
	}
	j = 1
	az = m.G0
	h = az - 16
	m.G0 = h
	u = j + t
	if uint32(j) <= uint32(u) {
		goto p
	}
	O = 0
	Fn8633(m, O, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aH = 123
	*(*uint8)(unsafe.Add(a, uint32(aG+x))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = x + 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(l3)<<32 | 256
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if aI == 3 {
		goto h
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	switch aJ {
	default:
	case 2:
		goto q
	case 3:
		goto h
	}
	aK = 0
	aL = 2
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(aL)
	k = Fn12722(m, 112)
	a = m.M
	if k == aK {
		goto r
	}
	aM = 32
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(aM)
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	aN = 0
	aO = 3
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(aO)
	*(*int32)(unsafe.Add(a, _consts[95])) = k
h:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
c:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aR = Fn1785(m, aQ, b+16|4, b+80, b+40, y)
	a = m.M
	if aR == 0 {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aS + -1
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
t:
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	Fn8830(m, b+40, b+32, l2)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aT != 1 {
		goto v
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	Fn9002(m, l0, b+80)
	a = m.M
b:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto i
	}
	Fn2144(m, f)
	a = m.M
i:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto j
	}
	Fn2144(m, e)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ao
	if ao != 0 {
		goto d
	}
	Fn2144(m, N)
	a = m.M
d:
	m.G0 = b + 112
	return
w:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = aF
	goto g
p:
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Q = 8
	R = P << 1
	if uint32(u) < uint32(R) {
		goto x
	}
	v = u
y:
	if uint32(v) < uint32(Q) {
		goto z
	}
	w = v
A:
	Fn8635(m, h+4, P, aA, w, j, j)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aB != 1 {
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, aC, aD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	v = R
	goto y
z:
	w = Q
	goto A
B:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aE
	m.G0 = h + 16
	goto w
q:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8594(m, 19779544, 81, 19615888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto k
	}
	Fn2144(m, f)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
	goto c
D:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = ab
	s = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = ac
	if s == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto e
	}
	Fn2144(m, s)
	a = m.M
e:
	if r == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto a
	}
	Fn2144(m, r)
	a = m.M
	goto a
v:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a4 != 1 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = a6
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = a5
	n = b + 40
	F = 8
	o = b + F
	a7 = *(*int32)(unsafe.Add(a, _consts[95]))
	ad = a7 + F
	a8 = m.G0
	c = a8 - 80
	m.G0 = c
	Fn9148(m, c+F, ad, b+32, l2)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a9 != 1 {
		goto E
	}
	bx = *(*int64)(unsafe.Add(a, uint32(c)+16))
	by = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bA
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bx
	Fn9002(m, n, c+48)
	a = m.M
l:
	m.G0 = c + 80
	bq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bq == -1 {
		goto D
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = br
	bC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
	p = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = ab
	q = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = ac
	if q == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto f
	}
	Fn2144(m, q)
	a = m.M
f:
	if p == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto b
	}
	Fn2144(m, p)
	a = m.M
	goto b
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = V
	if V != 0 {
		goto m
	}
	Fn2144(m, z)
	a = m.M
m:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if W&1 != 0 {
		goto C
	}
	if W&65280 == 0 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aU != A {
		E = A
		goto o
	}
	l = 1
	aV = m.G0
	i = aV - 16
	m.G0 = i
	B = l + A
	if uint32(l) <= uint32(B) {
		goto F
	}
	X = 0
	Fn8633(m, X, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = 125
	*(*uint8)(unsafe.Add(a, uint32(a2+E))) = uint8(a3)
	goto n
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = a1
	goto o
F:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Z = 8
	aa = Y << 1
	if uint32(B) < uint32(aa) {
		goto H
	}
	C = B
I:
	if uint32(C) < uint32(Z) {
		goto J
	}
	D = C
K:
	Fn8635(m, i+4, Y, aW, D, l, l)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aX != 1 {
		goto L
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, aY, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	C = aa
	goto I
J:
	D = Z
	goto K
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a0
	m.G0 = i + 16
	goto G
M:
	Fn8672(m, 19779544, 40, 19580732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ba == 1 {
		goto M
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if bd == 1 {
		goto N
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if be != G {
		I = G
		goto O
	}
	H = 1
	Fn8631(m, d, G, H, H, H)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = bf
O:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I + 1
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = 44
	*(*uint8)(unsafe.Add(a, uint32(bg+I))) = uint8(bh)
N:
	bi = 2
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(bi)
	Fn9052(m, c+8, d, ae, bb)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bj != -1 {
		goto P
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bk != J {
		L = J
		goto Q
	}
	K = 1
	Fn8631(m, d, J, K, K, K)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = bl
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L + 1
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = 58
	*(*uint8)(unsafe.Add(a, uint32(bm+L))) = uint8(bn)
	Fn8996(m, c+8, ad, b+36, d, l2)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bo == -1 {
		goto R
	}
P:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bp
	bB = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = bB
S:
	if 4294967293 < uint32(bc+-1) {
		goto l
	}
	Fn12725(m, ae)
	a = m.M
	goto l
R:
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	goto S
}
func Fn9611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var av, b, aw, t, j, ax, g, u, L, N, ay, O, P, v, w, az int32
	var aA, aB, aC, aD, x, aE, aF, aG, aH, aI, aJ, k, aK, aL, aM, aN int32
	var l, Q, f, aO, y, R, S, T, e, aP, z, n, aQ, h, A, U int32
	var V, aR, W, X, B, C, aS, aT, aU, aV, aW, D, aX, aY, i, aZ int32
	var a0, a1, Y, a2, Z, o, a3, aa, ab, a4, c, a5, a6, a7, ac, a8 int32
	var d, a9, ba, E, F, bb, G, bc, bd, be, bf, bg, H, I, bh, J int32
	var bi, bj, bk, bl, bm, bn, p, q, ad, ae, af, ag, ah, ai, aj, ak int32
	var r, s, al, am, an, ao, ap, aq, ar, as, K, at, au int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	_ = aL
	av = m.G0
	b = av - 144
	m.G0 = b
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw != t {
		x = t
		goto h
	}
	j = 1
	ax = m.G0
	g = ax - 16
	m.G0 = g
	u = j + t
	if uint32(j) <= uint32(u) {
		goto p
	}
	L = 0
	Fn8633(m, L, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aF = 123
	*(*uint8)(unsafe.Add(a, uint32(aE+x))) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = x + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(l3)<<32 | 256
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if aG == 3 {
		goto i
	}
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	switch aH {
	default:
	case 2:
		goto q
	case 3:
		goto i
	}
	aI = 0
	aJ = 2
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(aJ)
	k = Fn12722(m, 112)
	a = m.M
	if k == aI {
		goto r
	}
	aK = 32
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	aL = 0
	aM = 3
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(aM)
	*(*int32)(unsafe.Add(a, _consts[95])) = k
i:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	l = b + 36
c:
	Fn8847(m, b+24, b+8)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Q == 2 {
		goto s
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if Q&1 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aO = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	bp = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = br
	Fn9002(m, l0, b+72)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < at {
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = au
	if au != 0 {
		goto e
	}
	Fn2144(m, K)
	a = m.M
e:
	m.G0 = b + 144
	return
u:
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = aD
	goto h
p:
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	O = 8
	P = N << 1
	if uint32(u) < uint32(P) {
		goto v
	}
	v = u
w:
	if uint32(v) < uint32(O) {
		goto x
	}
	w = v
y:
	Fn8635(m, g+4, N, ay, w, j, j)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if az != 1 {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, aA, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	v = P
	goto w
x:
	w = O
	goto y
z:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aC
	m.G0 = g + 16
	goto u
q:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8594(m, 19779544, 81, 19615888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	Fn8830(m, b+72, b+64, l2)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aZ != 1 {
		goto B
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+80))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	Fn9002(m, l0, b+112)
	a = m.M
b:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto j
	}
	Fn2144(m, f)
	a = m.M
j:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
	goto d
s:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = S
	if S != 0 {
		goto k
	}
	Fn2144(m, y)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T&1 != 0 {
		goto A
	}
	if T&65280 == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aP != z {
		D = z
		goto m
	}
	n = 1
	aQ = m.G0
	h = aQ - 16
	m.G0 = h
	A = n + z
	if uint32(n) <= uint32(A) {
		goto C
	}
	U = 0
	Fn8633(m, U, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D + 1
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = 125
	*(*uint8)(unsafe.Add(a, uint32(aX+D))) = uint8(aY)
	goto l
D:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = aW
	goto m
C:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = 8
	X = V << 1
	if uint32(A) < uint32(X) {
		goto E
	}
	B = A
F:
	if uint32(B) < uint32(W) {
		goto G
	}
	C = B
H:
	Fn8635(m, h+4, V, aR, C, n, n)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aS != 1 {
		goto I
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, aT, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	B = X
	goto F
G:
	C = W
	goto H
I:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aV
	m.G0 = h + 16
	goto D
a:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto n
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto n
	}
	Fn2144(m, f)
	a = m.M
n:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
	goto c
J:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = Y
	s = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = Z
	if s == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto f
	}
	Fn2144(m, s)
	a = m.M
f:
	if r == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto a
	}
	Fn2144(m, r)
	a = m.M
	goto a
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a0 != 1 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = a2
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = a1
	o = b + 72
	a3 = *(*int32)(unsafe.Add(a, _consts[95]))
	aa = 8
	ab = a3 + aa
	a4 = m.G0
	c = a4 - 80
	m.G0 = c
	Fn9148(m, c+aa, ab, b+64, l2)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5 != 1 {
		goto K
	}
	bw = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bx = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bz
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bw
	Fn9002(m, o, c+48)
	a = m.M
o:
	m.G0 = c + 80
	bm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bm == -1 {
		goto J
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bn
	bB = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bB
	p = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = Y
	q = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = Z
	if q == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto g
	}
	Fn2144(m, q)
	a = m.M
g:
	if p == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto b
	}
	Fn2144(m, p)
	a = m.M
	goto b
L:
	Fn8672(m, 19779544, 40, 19580732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a6 == 1 {
		goto L
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if a9 == 1 {
		goto M
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ba != E {
		G = E
		goto N
	}
	F = 1
	Fn8631(m, d, E, F, F, F)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = bb
N:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G + 1
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = 44
	*(*uint8)(unsafe.Add(a, uint32(bc+G))) = uint8(bd)
M:
	be = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(be)
	Fn9052(m, c+8, d, ac, a7)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bf != -1 {
		goto O
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bg != H {
		J = H
		goto P
	}
	I = 1
	Fn8631(m, d, H, I, I, I)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = bh
P:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J + 1
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = 58
	*(*uint8)(unsafe.Add(a, uint32(bi+J))) = uint8(bj)
	Fn8996(m, c+8, ab, b+68, d, l2)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bk == -1 {
		goto Q
	}
O:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bl
	bA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = bA
R:
	if 4294967293 < uint32(a8+-1) {
		goto o
	}
	Fn12725(m, ac)
	a = m.M
	goto o
Q:
	*(*int32)(unsafe.Add(a, uint32(o))) = -1
	goto R
}
func Fn9617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, b, ay, t, j, az, h, u, O, P, aA, Q, R, v, w, aB int32
	var aC, aD, aE, aF, x, aG, aH, aI, aJ, aK, aL, k, aM, aN, aO, aP int32
	var y, aQ, aR, aS, e, S, f, T, aT, z, U, V, W, g, aU, A int32
	var l, aV, i, B, X, Y, aW, Z, aa, C, D, aX, aY, aZ, a0, a1 int32
	var E, a2, a3, a4, a5, ab, a6, ac, n, F, o, a7, ad, a8, c, a9 int32
	var ba, bb, ae, bc, d, bd, be, G, H, bf, I, bg, bh, bi, bj, bk int32
	var J, K, bl, L, bm, bn, bo, bp, bq, br, p, q, af, ag, ah, ai int32
	var aj, ak, al, am, N, an, ao, r, s, ap, aq, ar, as, at, au, av int32
	var aw int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	_ = aN
	ax = m.G0
	b = ax - 112
	m.G0 = b
	ay = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay != t {
		x = t
		goto g
	}
	j = 1
	az = m.G0
	h = az - 16
	m.G0 = h
	u = j + t
	if uint32(j) <= uint32(u) {
		goto p
	}
	O = 0
	Fn8633(m, O, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aH = 123
	*(*uint8)(unsafe.Add(a, uint32(aG+x))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = x + 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(l3)<<32 | 256
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if aI == 3 {
		goto h
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	switch aJ {
	default:
	case 2:
		goto q
	case 3:
		goto h
	}
	aK = 0
	aL = 2
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(aL)
	k = Fn12722(m, 112)
	a = m.M
	if k == aK {
		goto r
	}
	aM = 32
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(aM)
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	aN = 0
	aO = 3
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(aO)
	*(*int32)(unsafe.Add(a, _consts[95])) = k
h:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
c:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aR = Fn1785(m, aQ, b+16|4, b+80, b+40, y)
	a = m.M
	if aR == 0 {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aS + -1
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
t:
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	Fn8830(m, b+40, b+32, l2)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aT != 1 {
		goto v
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	Fn9002(m, l0, b+80)
	a = m.M
b:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto i
	}
	Fn2144(m, f)
	a = m.M
i:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto j
	}
	Fn2144(m, e)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ao
	if ao != 0 {
		goto d
	}
	Fn2144(m, N)
	a = m.M
d:
	m.G0 = b + 112
	return
w:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = aF
	goto g
p:
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Q = 8
	R = P << 1
	if uint32(u) < uint32(R) {
		goto x
	}
	v = u
y:
	if uint32(v) < uint32(Q) {
		goto z
	}
	w = v
A:
	Fn8635(m, h+4, P, aA, w, j, j)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aB != 1 {
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, aC, aD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	v = R
	goto y
z:
	w = Q
	goto A
B:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aE
	m.G0 = h + 16
	goto w
q:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8594(m, 19779544, 81, 19615888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto k
	}
	Fn2144(m, f)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
	goto c
D:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = ab
	s = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = ac
	if s == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto e
	}
	Fn2144(m, s)
	a = m.M
e:
	if r == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto a
	}
	Fn2144(m, r)
	a = m.M
	goto a
v:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a4 != 1 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = a6
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = a5
	n = b + 40
	F = 8
	o = b + F
	a7 = *(*int32)(unsafe.Add(a, _consts[95]))
	ad = a7 + F
	a8 = m.G0
	c = a8 - 80
	m.G0 = c
	Fn9148(m, c+F, ad, b+32, l2)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a9 != 1 {
		goto E
	}
	bx = *(*int64)(unsafe.Add(a, uint32(c)+16))
	by = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bA
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bx
	Fn9002(m, n, c+48)
	a = m.M
l:
	m.G0 = c + 80
	bq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bq == -1 {
		goto D
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = br
	bC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
	p = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = ab
	q = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = ac
	if q == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto f
	}
	Fn2144(m, q)
	a = m.M
f:
	if p == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto b
	}
	Fn2144(m, p)
	a = m.M
	goto b
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = V
	if V != 0 {
		goto m
	}
	Fn2144(m, z)
	a = m.M
m:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if W&1 != 0 {
		goto C
	}
	if W&65280 == 0 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aU != A {
		E = A
		goto o
	}
	l = 1
	aV = m.G0
	i = aV - 16
	m.G0 = i
	B = l + A
	if uint32(l) <= uint32(B) {
		goto F
	}
	X = 0
	Fn8633(m, X, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = 125
	*(*uint8)(unsafe.Add(a, uint32(a2+E))) = uint8(a3)
	goto n
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = a1
	goto o
F:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Z = 8
	aa = Y << 1
	if uint32(B) < uint32(aa) {
		goto H
	}
	C = B
I:
	if uint32(C) < uint32(Z) {
		goto J
	}
	D = C
K:
	Fn8635(m, i+4, Y, aW, D, l, l)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aX != 1 {
		goto L
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, aY, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	C = aa
	goto I
J:
	D = Z
	goto K
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a0
	m.G0 = i + 16
	goto G
M:
	Fn8672(m, 19779544, 40, 19580732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ba == 1 {
		goto M
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if bd == 1 {
		goto N
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if be != G {
		I = G
		goto O
	}
	H = 1
	Fn8631(m, d, G, H, H, H)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = bf
O:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I + 1
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = 44
	*(*uint8)(unsafe.Add(a, uint32(bg+I))) = uint8(bh)
N:
	bi = 2
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(bi)
	Fn9023(m, c+8, d, ae, bb)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bj != -1 {
		goto P
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bk != J {
		L = J
		goto Q
	}
	K = 1
	Fn8631(m, d, J, K, K, K)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = bl
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L + 1
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = 58
	*(*uint8)(unsafe.Add(a, uint32(bm+L))) = uint8(bn)
	Fn8994(m, c+8, ad, b+36, d, l2)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bo == -1 {
		goto R
	}
P:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bp
	bB = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = bB
S:
	if 4294967293 < uint32(bc+-1) {
		goto l
	}
	Fn12725(m, ae)
	a = m.M
	goto l
R:
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	goto S
}
func Fn9618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var av, b, aw, t, j, ax, g, u, L, N, ay, O, P, v, w, az int32
	var aA, aB, aC, aD, x, aE, aF, aG, aH, aI, aJ, k, aK, aL, aM, aN int32
	var l, Q, f, aO, y, R, S, T, e, aP, z, n, aQ, h, A, U int32
	var V, aR, W, X, B, C, aS, aT, aU, aV, aW, D, aX, aY, i, aZ int32
	var a0, a1, Y, a2, Z, o, a3, aa, ab, a4, c, a5, a6, a7, ac, a8 int32
	var d, a9, ba, E, F, bb, G, bc, bd, be, bf, bg, H, I, bh, J int32
	var bi, bj, bk, bl, bm, bn, p, q, ad, ae, af, ag, ah, ai, aj, ak int32
	var r, s, al, am, an, ao, ap, aq, ar, as, K, at, au int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	_ = aL
	av = m.G0
	b = av - 144
	m.G0 = b
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw != t {
		x = t
		goto h
	}
	j = 1
	ax = m.G0
	g = ax - 16
	m.G0 = g
	u = j + t
	if uint32(j) <= uint32(u) {
		goto p
	}
	L = 0
	Fn8633(m, L, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aF = 123
	*(*uint8)(unsafe.Add(a, uint32(aE+x))) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = x + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(l3)<<32 | 256
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if aG == 3 {
		goto i
	}
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	switch aH {
	default:
	case 2:
		goto q
	case 3:
		goto i
	}
	aI = 0
	aJ = 2
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(aJ)
	k = Fn12722(m, 112)
	a = m.M
	if k == aI {
		goto r
	}
	aK = 32
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	aL = 0
	aM = 3
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(aM)
	*(*int32)(unsafe.Add(a, _consts[95])) = k
i:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	l = b + 36
c:
	Fn8847(m, b+24, b+8)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Q == 2 {
		goto s
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if Q&1 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aO = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	bp = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = br
	Fn9002(m, l0, b+72)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < at {
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = au
	if au != 0 {
		goto e
	}
	Fn2144(m, K)
	a = m.M
e:
	m.G0 = b + 144
	return
u:
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = aD
	goto h
p:
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	O = 8
	P = N << 1
	if uint32(u) < uint32(P) {
		goto v
	}
	v = u
w:
	if uint32(v) < uint32(O) {
		goto x
	}
	w = v
y:
	Fn8635(m, g+4, N, ay, w, j, j)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if az != 1 {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, aA, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	v = P
	goto w
x:
	w = O
	goto y
z:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aC
	m.G0 = g + 16
	goto u
q:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8594(m, 19779544, 81, 19615888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	Fn8830(m, b+72, b+64, l2)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aZ != 1 {
		goto B
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+80))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	Fn9002(m, l0, b+112)
	a = m.M
b:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto j
	}
	Fn2144(m, f)
	a = m.M
j:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
	goto d
s:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = S
	if S != 0 {
		goto k
	}
	Fn2144(m, y)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T&1 != 0 {
		goto A
	}
	if T&65280 == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aP != z {
		D = z
		goto m
	}
	n = 1
	aQ = m.G0
	h = aQ - 16
	m.G0 = h
	A = n + z
	if uint32(n) <= uint32(A) {
		goto C
	}
	U = 0
	Fn8633(m, U, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D + 1
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = 125
	*(*uint8)(unsafe.Add(a, uint32(aX+D))) = uint8(aY)
	goto l
D:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = aW
	goto m
C:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = 8
	X = V << 1
	if uint32(A) < uint32(X) {
		goto E
	}
	B = A
F:
	if uint32(B) < uint32(W) {
		goto G
	}
	C = B
H:
	Fn8635(m, h+4, V, aR, C, n, n)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aS != 1 {
		goto I
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, aT, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	B = X
	goto F
G:
	C = W
	goto H
I:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aV
	m.G0 = h + 16
	goto D
a:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto n
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto n
	}
	Fn2144(m, f)
	a = m.M
n:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
	goto c
J:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = Y
	s = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = Z
	if s == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto f
	}
	Fn2144(m, s)
	a = m.M
f:
	if r == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto a
	}
	Fn2144(m, r)
	a = m.M
	goto a
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a0 != 1 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = a2
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = a1
	o = b + 72
	a3 = *(*int32)(unsafe.Add(a, _consts[95]))
	aa = 8
	ab = a3 + aa
	a4 = m.G0
	c = a4 - 80
	m.G0 = c
	Fn9148(m, c+aa, ab, b+64, l2)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5 != 1 {
		goto K
	}
	bw = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bx = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bz
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bw
	Fn9002(m, o, c+48)
	a = m.M
o:
	m.G0 = c + 80
	bm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bm == -1 {
		goto J
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bn
	bB = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bB
	p = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = Y
	q = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = Z
	if q == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto g
	}
	Fn2144(m, q)
	a = m.M
g:
	if p == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto b
	}
	Fn2144(m, p)
	a = m.M
	goto b
L:
	Fn8672(m, 19779544, 40, 19580732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a6 == 1 {
		goto L
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if a9 == 1 {
		goto M
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ba != E {
		G = E
		goto N
	}
	F = 1
	Fn8631(m, d, E, F, F, F)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = bb
N:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G + 1
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = 44
	*(*uint8)(unsafe.Add(a, uint32(bc+G))) = uint8(bd)
M:
	be = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(be)
	Fn9023(m, c+8, d, ac, a7)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bf != -1 {
		goto O
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bg != H {
		J = H
		goto P
	}
	I = 1
	Fn8631(m, d, H, I, I, I)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = bh
P:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J + 1
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = 58
	*(*uint8)(unsafe.Add(a, uint32(bi+J))) = uint8(bj)
	Fn8994(m, c+8, ab, b+68, d, l2)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bk == -1 {
		goto Q
	}
O:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bl
	bA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = bA
R:
	if 4294967293 < uint32(a8+-1) {
		goto o
	}
	Fn12725(m, ac)
	a = m.M
	goto o
Q:
	*(*int32)(unsafe.Add(a, uint32(o))) = -1
	goto R
}
func Fn9636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b, n, i, Z, o, aa, j, g, p, ab, k, ac, h, y, q int32
	var r, z, A, B, s, C, ad, D, t, u, l, E, ae, F, af, G int32
	var H, I, ag, ah, v, ai, e, c, J, K, aj, ak, w, al, am, f int32
	var x, an, ao, d, L, N, ap int32
	var aq, ar, as, at, O, P, Q, R, S, au, av, aw, ax, ay, az, aA int64
	var T, U, V, W, X int64
	_ = ap
	Y = m.G0
	b = Y - 128
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n == 20154224 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, _consts[96]))
	if 1073741823 < i {
		o = n
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = i + 1
	if i == 1073741823 {
		o = n
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = i
	if i != 0 {
		o = n
		goto c
	}
	Fn2144(m, 20154224)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = Z
c:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if aa&8 != 0 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, _consts[96]))
	if 1073741824 <= j {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = j + 1
	if j == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = j
	if j != 0 {
		goto d
	}
	Fn2144(m, 20154224)
	a = m.M
d:
	if l2 != 0 {
		goto b
	}
	g = b + 40 | 4
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if ab&16 != 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741824 <= k {
		h = p
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = k + 1
	if k == 1073741823 {
		h = p
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = k
	if k != 0 {
		h = p
		goto e
	}
	Fn2144(m, 20225472)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = ac
e:
	if h == 20152128 {
		goto h
	}
	y = 20152128
	q = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if q != 0 {
		goto m
	}
	r = h
n:
	if r != y {
		goto o
	}
	u = 1
i:
	if u != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, _consts[97]))
	if l < 1073741824 {
		goto p
	}
b:
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < L {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + 1
r:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	N = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	aA = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aA
	ap = 0
	T = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = T
	U = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = U
	V = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = V
	W = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = W
	X = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
a:
	m.G0 = b + 128
	return
q:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ao
	az = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = az
	goto a
h:
	am = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4294967296
	goto f
p:
	*(*int32)(unsafe.Add(a, _consts[97])) = l + 1
	if l == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = l
	if l != 0 {
		goto b
	}
	Fn2144(m, 20152128)
	a = m.M
	goto b
l:
	Fn9641(m, b+80, l1)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == -1 {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ag
	aq = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	goto a
k:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < F {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = F + 1
u:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967297
	goto a
j:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
v:
	ae = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967297
	goto a
g:
	u = t
	goto i
m:
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if B < 1 {
		t = A
		goto g
	}
	s = q + 16
	C = B
w:
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if ad == y {
		goto x
	}
	D = C + -1
	if D == 0 {
		t = A
		goto g
	}
	s = s + 4
	C = D
	goto w
y:
	t = 0
	goto g
o:
	z = *(*int32)(unsafe.Add(a, uint32(r+128)))
	if z != 0 {
		r = z
		goto n
	}
	goto y
x:
	u = 1
	goto i
t:
	Fn9642(m, b, l3, H, G)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if ah == -1 {
		goto z
	}
	v = b + 40
	ai = m.G0
	e = ai - 48
	m.G0 = e
	c = Fn12722(m, 72)
	a = m.M
	if c == 0 {
		goto A
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	K = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	at = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = at
	O = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = S
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(v))) = 4294967296
	m.G0 = e + 48
	au = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = au
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	w = b + 56
	av = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ax
	goto a
z:
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = al
	ay = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(g))) = ay
	goto f
A:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	x = Fn12723(m, f)
	a = m.M
	if x == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == 0 {
		goto D
	}
	base.MemoryCopy(m, x, am, f)
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	goto f
C:
	Fn8571(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, g, e, l, f, s, h, t, u, v, w, x, y, z, A int32
	var d, B, C, D, E, F, G, H, I, J, K, j, L, N, O, P int32
	var Q, n, o, R, S, T, U, V, p, q, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, i, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, c int32
	var k, aF int64
	r = m.G0
	b = r - 64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l)+12))
	s = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, 19610900, 24)
	a = m.M
	if s == 0 {
		goto d
	}
	c = 1
a:
	m.G0 = b + 64
	return c
d:
	h = g + 12
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if t&128 != 0 {
		goto e
	}
	u = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, 19630303, 3)
	a = m.M
	if u == 0 {
		goto f
	}
	c = 1
	goto a
b:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if Y&128 != 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, 19774836, 2)
	a = m.M
	if ac == 0 {
		goto h
	}
	c = 1
	goto a
e:
	A = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, 19630306, 3)
	a = m.M
	if A == 0 {
		goto i
	}
	c = 1
	goto a
f:
	v = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, 19610604, 9)
	a = m.M
	if v != 0 {
		c = 1
		goto a
	}
	w = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, 19776222, 2)
	a = m.M
	if w != 0 {
		c = 1
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	y = Fn9327(m, l1, 20102547, 4, b+48, 4839)
	a = m.M
	if y == 0 {
		goto b
	}
	c = 1
	goto a
j:
	z = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, 20102543, 4)
	a = m.M
	if z == 0 {
		goto b
	}
	c = 1
	goto a
i:
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	B = Fn9216(m, b, 19610604, 9)
	a = m.M
	if B != 0 {
		c = d
		goto a
	}
	C = Fn9216(m, b, 19776222, 2)
	a = m.M
	if C != 0 {
		c = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if D == 0 {
		goto k
	}
	E = Fn9216(m, b, 20102547, 4)
	a = m.M
	if E != 0 {
		c = d
		goto a
	}
	if k&8388608 != 0 {
		goto l
	}
	F = Fn9216(m, b, 19630311, 1)
	a = m.M
	if F != 0 {
		c = d
		goto a
	}
	G = Fn9808(m, h, b+16)
	a = m.M
	if G != 0 {
		c = d
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = H
	o = I
m:
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, o, 19775928, 1)
	a = m.M
	if S != 0 {
		c = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = T
	q = U
n:
	W = *(*int32)(unsafe.Add(a, uint32(p)+12))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, q, 19630309, 2)
	a = m.M
	if X == 0 {
		goto b
	}
	c = 1
	goto a
k:
	V = Fn9216(m, b, 20102543, 4)
	a = m.M
	if V != 0 {
		c = d
		goto a
	}
	p = 19630584
	q = b
	goto n
l:
	J = Fn9216(m, b, 19630312, 2)
	a = m.M
	if J != 0 {
		c = d
		goto a
	}
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(K)
	j = 19630584
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 47
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 32
	L = Fn9808(m, h, b+48)
	a = m.M
	if L != 0 {
		c = d
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+48))
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, 19630309, 2)
	a = m.M
	if Q != 0 {
		c = d
		goto a
	}
	n = j
	o = b
	goto m
c:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aw&128 != 0 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, 19630533, 2)
	a = m.M
	c = aA
	goto a
p:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = Fn9162(m, ar, as, at, au)
	a = m.M
	if av != 0 {
		c = 1
		goto a
	}
	goto c
g:
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 16
	al = Fn9216(m, b+48, 20110390, 4)
	a = m.M
	if al != 0 {
		c = i
		goto a
	}
	am = Fn9216(m, b+48, 19776222, 2)
	a = m.M
	if am != 0 {
		c = i
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = Fn9162(m, an, ao, b+48, 19630584)
	a = m.M
	if ap != 0 {
		c = i
		goto a
	}
	aq = Fn9216(m, b+48, 19630309, 2)
	a = m.M
	if aq == 0 {
		goto c
	}
	c = 1
	goto a
h:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, 20110390, 4)
	a = m.M
	if ag != 0 {
		c = 1
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ah, 19776222, 2)
	a = m.M
	if ak == 0 {
		goto p
	}
	c = 1
	goto a
o:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, aB, 19774971, 1)
	a = m.M
	c = aE
	goto a
}
func Fn9866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, g, e, l, f, s, h, t, u, v, w, x, y, z, A int32
	var d, B, C, D, E, F, G, H, I, J, K, j, L, N, O, P int32
	var Q, n, o, R, S, T, U, V, p, q, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, i, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, c int32
	var k, aF int64
	r = m.G0
	b = r - 64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l)+12))
	s = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, 19611013, 13)
	a = m.M
	if s == 0 {
		goto d
	}
	c = 1
a:
	m.G0 = b + 64
	return c
d:
	h = g + 12
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if t&128 != 0 {
		goto e
	}
	u = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, 19630303, 3)
	a = m.M
	if u == 0 {
		goto f
	}
	c = 1
	goto a
b:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if Y&128 != 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, 19774836, 2)
	a = m.M
	if ac == 0 {
		goto h
	}
	c = 1
	goto a
e:
	A = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, 19630306, 3)
	a = m.M
	if A == 0 {
		goto i
	}
	c = 1
	goto a
f:
	v = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, 19610604, 9)
	a = m.M
	if v != 0 {
		c = 1
		goto a
	}
	w = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, 19776222, 2)
	a = m.M
	if w != 0 {
		c = 1
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	y = Fn9327(m, l1, 20102547, 4, b+48, 4839)
	a = m.M
	if y == 0 {
		goto b
	}
	c = 1
	goto a
j:
	z = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, 20102543, 4)
	a = m.M
	if z == 0 {
		goto b
	}
	c = 1
	goto a
i:
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	B = Fn9216(m, b, 19610604, 9)
	a = m.M
	if B != 0 {
		c = d
		goto a
	}
	C = Fn9216(m, b, 19776222, 2)
	a = m.M
	if C != 0 {
		c = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if D == 0 {
		goto k
	}
	E = Fn9216(m, b, 20102547, 4)
	a = m.M
	if E != 0 {
		c = d
		goto a
	}
	if k&8388608 != 0 {
		goto l
	}
	F = Fn9216(m, b, 19630311, 1)
	a = m.M
	if F != 0 {
		c = d
		goto a
	}
	G = Fn9808(m, h, b+16)
	a = m.M
	if G != 0 {
		c = d
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = H
	o = I
m:
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, o, 19775928, 1)
	a = m.M
	if S != 0 {
		c = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = T
	q = U
n:
	W = *(*int32)(unsafe.Add(a, uint32(p)+12))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, q, 19630309, 2)
	a = m.M
	if X == 0 {
		goto b
	}
	c = 1
	goto a
k:
	V = Fn9216(m, b, 20102543, 4)
	a = m.M
	if V != 0 {
		c = d
		goto a
	}
	p = 19630584
	q = b
	goto n
l:
	J = Fn9216(m, b, 19630312, 2)
	a = m.M
	if J != 0 {
		c = d
		goto a
	}
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(K)
	j = 19630584
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 47
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 32
	L = Fn9808(m, h, b+48)
	a = m.M
	if L != 0 {
		c = d
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+48))
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, 19630309, 2)
	a = m.M
	if Q != 0 {
		c = d
		goto a
	}
	n = j
	o = b
	goto m
c:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aw&128 != 0 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, 19630533, 2)
	a = m.M
	c = aA
	goto a
p:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = Fn9162(m, ar, as, at, au)
	a = m.M
	if av != 0 {
		c = 1
		goto a
	}
	goto c
g:
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 16
	al = Fn9216(m, b+48, 20110390, 4)
	a = m.M
	if al != 0 {
		c = i
		goto a
	}
	am = Fn9216(m, b+48, 19776222, 2)
	a = m.M
	if am != 0 {
		c = i
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = Fn9162(m, an, ao, b+48, 19630584)
	a = m.M
	if ap != 0 {
		c = i
		goto a
	}
	aq = Fn9216(m, b+48, 19630309, 2)
	a = m.M
	if aq == 0 {
		goto c
	}
	c = 1
	goto a
h:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, 20110390, 4)
	a = m.M
	if ag != 0 {
		c = 1
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ah, 19776222, 2)
	a = m.M
	if ak == 0 {
		goto p
	}
	c = 1
	goto a
o:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, aB, 19774971, 1)
	a = m.M
	c = aE
	goto a
}
func Fn10113(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aI, aJ, b, aK, aL, L, aM, aN, j, N, O, aO, aP, aQ, aR, P int32
	var f, aS, aT, Q, aU, c, R, s, aV, t, aW, aX, aY, u, aZ, S int32
	var T, U, a0, V, r, a1, a2, W, g, a3, a4, X, v, a5, a6, a7 int32
	var a8, n, Y, Z, a9, ba, bb, bc, w, aa, bd, ab, d, be, bf, x int32
	var ac, ad, ae, af, bg, ag, k, bh, bi, ah, y, bj, bk, bl, bm, o int32
	var ai, aj, bn, bo, bp, bq, z, ak, br, al, e, bs, p, A, am, B int32
	var an, ao, ap, bt, H, C, bu, bv, bw, aq, bx, by, ar, as, q, D int32
	var at, E, bz, i, bA, bB, au, av, F, aw, ax, ay, I, l, G, J int32
	var K, bC, az, aA, bD, aB, aC, bE, h, aD, aE, aF, aG int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int64
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int64
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, aH int64
	_ = aI
	aI = 0
	aJ = m.G0
	b = aJ - 224
	m.G0 = b
	bF = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bF
	aK = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 223
	if aK == 2 {
		P = 20506996
		goto k
	}
	aL = 20506992
	L = b + 56
	aM = 0
	aN = m.G0
	j = aN - 32
	m.G0 = j
	N = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = aM
	O = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = N
	aO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aO
	bG = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bG
	aP = *(*int32)(unsafe.Add(a, _consts[104]))
	if aP != 2 {
		goto l
	}
	Fn4273(m, O)
	a = m.M
	aQ = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = N
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if aR == aQ {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = j + 32
	P = 20506996
k:
	f = b + 176
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = 0
	aU = m.G0
	c = aU - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Q
	R = Fn1799(m, aS, aT, c+44)
	a = m.M
	if R < Q {
		goto m
	}
	if R == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn8810(m, c, s)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV == 0 {
		goto o
	}
	bH = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bK
	S = 1
p:
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	if U != 0 {
		goto b
	}
	Fn2144(m, s)
	a = m.M
b:
	m.G0 = c + 96
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if a0 != 1 {
		goto q
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bT
a:
	m.G0 = b + 224
	return
l:
	Fn8670(m, aL, j+8)
	a = m.M
	goto e
r:
	Fn8570(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aZ
	bP = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = bP
	S = 0
	goto p
n:
	*(*int64)(unsafe.Add(a, uint32(f))) = -4294967296
	goto b
m:
	t = Fn4125(m)
	a = m.M
	if t == 0 {
		goto s
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aX = *(*int32)(unsafe.Add(a, _consts[79]))
	if aX == 2 {
		goto t
	}
	Fn8564(m, c+95)
	a = m.M
t:
	aY = *(*int32)(unsafe.Add(a, _consts[80]))
	if aW == aY {
		goto r
	}
	Fn8565(m, c+56, t)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	u = c + 56
	bL = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bO
	goto b
s:
	Fn8566(m, c+56)
	a = m.M
	goto u
q:
	V = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if V != -1 {
		bU = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if a2 < 0 {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, _consts[105]))
	if 1073741823 < W {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = W + 1
w:
	g = Fn2153(m, r)
	a = m.M
	if g != 0 {
		goto x
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[4]))
	X = a4 + 88
	v = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = a3
	if v == 0 {
		goto y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a6 = *(*int32)(unsafe.Add(a, _consts[79]))
	if a6 == 2 {
		goto z
	}
	a7 = 0
	a8 = m.G0
	n = a8 - 16
	m.G0 = n
	Y = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = a7
	Z = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b + 223
	a9 = *(*int32)(unsafe.Add(a, _consts[79]))
	if a9 != 2 {
		goto A
	}
	Fn4273(m, Z)
	a = m.M
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = Y
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if bb == ba {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = n + 16
z:
	bc = *(*int32)(unsafe.Add(a, _consts[80]))
	if a5 == bc {
		goto B
	}
	w = b + 104
	aa = 0
	bd = m.G0
	ab = 48
	d = bd - ab
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aa)
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(be)
	Fn11411(m, d+36, d+47)
	a = m.M
	bV = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = bY
	m.G0 = d + ab
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	E = b + 104
	cc = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cf
c:
	aD = *(*int32)(unsafe.Add(a, _consts[105]))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, _consts[105])) = aE
	if aE != 0 {
		goto a
	}
	Fn2144(m, 20217284)
	a = m.M
	goto a
d:
	aF = *(*int32)(unsafe.Add(a, _consts[105]))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, _consts[105])) = aG
	if aG != 0 {
		goto a
	}
	Fn2144(m, 20217284)
	a = m.M
	goto a
D:
	bE = m.G0
	h = bE - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 223
	aH = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aH)%64) | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aH)%64) | base.I64_extend_i32_u(h)
	Fn8594(m, 16780435, h+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn8570(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bz = m.G0
	i = bz - 48
	m.G0 = i
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+87)))
	if bB&16 != 0 {
		goto F
	}
	au = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741823 < au {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = au + 1
G:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = av + 1
H:
	F = Fn12722(m, 8)
	a = m.M
	if F == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aw)
	K = ax
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	m.G0 = i + 48
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	if bC != 1 {
		goto J
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
	goto c
y:
	q = b + 104
	D = Fn12722(m, 8)
	a = m.M
	if D != 0 {
		goto K
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(r+85))))
	if bf&2 == 0 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(r+440)))
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ac {
		ag = x
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ac + 1
	k = x
M:
	if k != 0 {
		goto N
	}
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = bi + 88
	y = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bh
	if y == 0 {
		goto O
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bk = *(*int32)(unsafe.Add(a, _consts[79]))
	if bk == 2 {
		goto P
	}
	bl = 0
	bm = m.G0
	o = bm - 16
	m.G0 = o
	ai = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = bl
	aj = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b + 223
	bn = *(*int32)(unsafe.Add(a, _consts[79]))
	if bn != 2 {
		goto Q
	}
	Fn4273(m, aj)
	a = m.M
	bo = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = ai
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if bp == bo {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = o + 16
P:
	bq = *(*int32)(unsafe.Add(a, _consts[80]))
	if bj == bq {
		goto E
	}
	z = b + 144
	ak = 0
	br = m.G0
	al = 48
	e = br - al
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(ak)
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bs)
	Fn11411(m, e+36, e+47)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(z))) = b2
	m.G0 = e + al
R:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	B = b + 144
	b3 = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	goto a
A:
	Fn11406(m, n+4)
	a = m.M
	goto f
N:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4294967296
	ao = Fn2152(m, k)
	a = m.M
	if ao != 0 {
		goto S
	}
	ap = b + 184
	bt = m.G0
	H = bt - 16
	m.G0 = H
	C = Fn4125(m)
	a = m.M
	if C == 0 {
		goto T
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bv = *(*int32)(unsafe.Add(a, _consts[79]))
	if bv == 2 {
		goto U
	}
	Fn8564(m, H+15)
	a = m.M
U:
	bw = *(*int32)(unsafe.Add(a, _consts[80]))
	if bu == bw {
		goto V
	}
	Fn8565(m, ap, C)
	a = m.M
W:
	m.G0 = H + 16
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	aq = 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	bx = Fn8801(m, k, b+56, b+44, 19618064)
	a = m.M
	if bx != 0 {
		goto D
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = by
	cb = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto a
	}
	Fn2144(m, k)
	a = m.M
	goto a
h:
	k = ag
	goto M
L:
	ad = *(*int32)(unsafe.Add(a, uint32(r+12)))
	ae = Fn12692(m, ad, 46)
	a = m.M
	if ae != 0 {
		goto Y
	}
	af = ad
Z:
	bg = Fn3052(m, af)
	a = m.M
	ag = bg
	goto h
Y:
	af = ae + 1
	goto Z
O:
	p = b + 144
	A = Fn12722(m, 8)
	a = m.M
	if A != 0 {
		goto aa
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn11406(m, o+4)
	a = m.M
	goto i
aa:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(A))) = 19765396
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+28)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(am)
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	aq = an
	goto X
V:
	Fn8570(m, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn8566(m, ap)
	a = m.M
	goto W
K:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(D))) = 19765396
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+28)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(at)
	goto C
ab:
	Fn8633(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 0
	ay = Fn3114(m, g, i+44)
	a = m.M
	if ay == 0 {
		Fn8616(m, i+8)
		a = m.M
		cg = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = cg
		I = i + 16
		ch = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = ch
		ci = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = ci
		cj = *(*int64)(unsafe.Add(a, uint32(I)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = cj
		K = 1
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if l != 0 {
		goto ac
	}
	J = 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	K = 0
	goto g
ac:
	G = Fn12722(m, l)
	a = m.M
	if G == 0 {
		goto ab
	}
	if l == 0 {
		J = G
		goto j
	}
	base.MemoryCopy(m, G, ay, l)
	J = G
	goto j
J:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bD
	co = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
	goto d
}
func Fn10341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, c, g, h, f, b, l, d, e, i, n, o, p, q, r, j int32
	k = m.G0
	c = k - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 < g {
		goto c
	}
	h = 44
d:
	switch h {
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
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	case 16:
		goto t
	case 17:
		goto u
	case 18:
		goto v
	case 19:
		goto w
	case 20:
		goto x
	case 21:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 25:
		goto C
	case 26:
		goto D
	case 27:
		goto E
	case 28:
		goto F
	case 29:
		goto G
	case 30:
		goto H
	case 31:
		goto I
	case 32:
		goto J
	case 33:
		goto K
	case 34:
		goto L
	case 35:
		goto M
	case 36:
		goto N
	case 37:
		goto O
	case 38:
		goto P
	case 39:
		goto Q
	case 40:
		goto R
	case 41:
		goto S
	case 42:
		goto T
	case 43:
		goto U
	case 44:
		goto V
	case 45:
		goto W
	case 46:
		goto X
	case 47:
		goto Y
	case 48:
		goto Z
	case 49:
		goto aa
	case 50:
		goto ab
	case 51:
		goto ac
	case 52:
		goto ad
	case 53:
		goto ae
	case 54:
		goto af
	case 55:
		goto ag
	case 56:
		goto ah
	case 57:
		goto ai
	case 58:
		goto aj
	case 59:
		goto ak
	case 60:
		goto al
	case 61:
		goto am
	case 62:
		goto an
	case 63:
		goto ao
	case 64:
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
a:
	m.G0 = c + 32
	return
ap:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ao:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
an:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 31
	f = c + 12
	b = *(*int32)(unsafe.Add(a, uint32(l1+4)+4))
	if b == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	d = l
aq:
	if d == 0 {
		goto b
	}
	if d <= -1 {
		goto ar
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == d {
		goto as
	}
	i = e
at:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if e != d {
		d = e
		goto aq
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if n != 3 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn10341(m, l0, o+8, p, q, r)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = j + -1
	if j != 1 {
		goto au
	}
	Fn9754(m, b)
	a = m.M
au:
	goto a
al:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ak:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
aj:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ai:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ah:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ag:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
af:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ae:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ad:
	Fn10628(m, l0, l1+4, l2, l3, l4)
	a = m.M
	goto a
ac:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ab:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
aa:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
Z:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
Y:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
X:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
W:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
V:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
U:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
T:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
S:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
R:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
Q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
P:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
O:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
N:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
M:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
L:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
K:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
J:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
I:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
H:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
F:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
E:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
D:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
B:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
A:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
y:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
c:
	h = g + -3
	goto d
b:
	Fn8624(m, 19581608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8928(m, 19600292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	i = d + 1
	goto at
}
func Fn10351(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aF, b, z, A, J, K, L, aG, q, d, p, N, O, B, C, aH int32
	var e, P, D, aI, aJ, Q, R, aK, c, S, aL, E, T, U, aM, r int32
	var aN, V, W, X, Y, Z, aa, ab, F, ac, aO, aP, aQ, h, aR, aS int32
	var ad, s, aT, aU, aV, aW, j, ae, af, aX, aY, aZ, a0, ag, a1, ah int32
	var f, a2, a3, a4, a5, ai, a6, a7, i, aj, ak, a8, a9, ba, bb, al int32
	var bc, bd, t, be, u, am, an, bf, bg, ao, v, bh, bi, bj, bk, k int32
	var ap, aq, bl, bm, bn, bo, ar, bp, as, g, bq, l, w, at, br, n int32
	var G, au, bs, bt, bu, av, aw, bv, ax, ay, o, x, az, aA, aB, bw int32
	var bx, y, H, aC, aD, aE, by, I int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	_ = a3
	aF = m.G0
	b = aF - 160
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(A) < uint32(K) {
		goto m
	}
	L = K
n:
	if uint32(z) < uint32(L) {
		goto o
	}
	I = -2
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 160
	return
p:
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = b + 48
	d = b + 120
	p = b | 4
	N = z
	O = A
	B = J
	C = z << 2
r:
	aH = *(*int32)(unsafe.Add(a, uint32(B)+12))
	e = *(*int32)(unsafe.Add(a, uint32(aH+C)))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
s:
	D = N + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = D
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+87)))
	if aJ&16 != 0 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741824 <= Q {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = Q + 1
u:
	R = 20225472
	aK = m.G0
	c = aK - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 28
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 56
	aL = Fn9156(m, c+16, c+40)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = U
	if U != 0 {
		goto e
	}
	Fn2144(m, E)
	a = m.M
e:
	if aL != 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	bz = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bz
	r = Fn12722(m, 12)
	a = m.M
	if r == 0 {
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aN
	bA = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(r))) = bA
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	W = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto f
	}
	Fn2144(m, e)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, _consts[46])) = aa
	if aa != 0 {
		goto g
	}
	Fn2144(m, R)
	a = m.M
g:
	m.G0 = c + 64
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if ab == -2 {
		y = O
		H = B
		goto h
	}
	aE = ab
y:
	by = *(*int32)(unsafe.Add(a, uint32(p)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = by
	bX = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b0
	I = aE
	goto d
m:
	L = A
	goto n
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	aE = -1
	goto y
A:
	I = -2
	goto d
h:
	aC = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(y) < uint32(aC) {
		goto B
	}
	aD = aC
C:
	if uint32(D) < uint32(aD) {
		N = D
		O = y
		B = H
		C = C + 4
		goto r
	}
	goto A
t:
	Fn8802(m, b+112, e)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aO == 0 {
		goto D
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aP == 95 {
		goto E
	}
D:
	if !(ac < 1) {
		Fn12726(m, F)
		a = m.M
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	h = Fn2167(m, aQ, e)
	a = m.M
	if h != 0 {
		goto F
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[4]))
	ad = aS + 88
	s = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aR
	if s == 0 {
		goto G
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aU = *(*int32)(unsafe.Add(a, _consts[79]))
	if aU == 2 {
		goto H
	}
	aV = 0
	aW = m.G0
	j = aW - 16
	m.G0 = j
	ae = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = aV
	af = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 159
	aX = *(*int32)(unsafe.Add(a, _consts[79]))
	if aX != 2 {
		goto I
	}
	Fn4273(m, af)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = ae
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if aZ == aY {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = j + 16
H:
	a0 = *(*int32)(unsafe.Add(a, _consts[80]))
	if aT == a0 {
		goto q
	}
	ag = 0
	a1 = m.G0
	ah = 48
	f = a1 - ah
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(ag)
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(a2)
	Fn11411(m, f+36, f+47)
	a = m.M
	bB = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = bE
	m.G0 = f + ah
	bF = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
J:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(q))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Fn8816(m, b+40)
	a = m.M
b:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto j
	}
	Fn2144(m, e)
	a = m.M
j:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = bx
	H = bw
	goto h
x:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8600(m, 20089860, 55, c+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	o = b + 80
	x = Fn12722(m, 8)
	a = m.M
	if x != 0 {
		goto K
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	a3 = 0
	bJ = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bJ
	a4 = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 159
	if a4 == 2 {
		al = 20504044
		goto L
	}
	a5 = 20504040
	ai = b + 112
	a6 = 0
	a7 = m.G0
	i = a7 - 32
	m.G0 = i
	aj = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = a6
	ak = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aj
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a8
	bK = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bK
	a9 = *(*int32)(unsafe.Add(a, _consts[107]))
	if a9 != 2 {
		goto M
	}
	Fn4273(m, ak)
	a = m.M
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = aj
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if bb == ba {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = i + 32
	al = 20504044
L:
	bc = *(*int32)(unsafe.Add(a, uint32(al)))
	bd = m.G0
	t = bd - 16
	m.G0 = t
	be = Fn2158(m, h, bc, t+12)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an != 0 {
		goto c
	}
	Fn2144(m, u)
	a = m.M
c:
	m.G0 = t + 16
	switch be {
	case 0:
		goto a
	case 1:
		goto N
	default:
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[4]))
	ao = bg + 88
	v = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bf
	if v == 0 {
		goto O
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bi = *(*int32)(unsafe.Add(a, _consts[79]))
	if bi == 2 {
		goto P
	}
	bj = 0
	bk = m.G0
	k = bk - 16
	m.G0 = k
	ap = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = bj
	aq = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b + 159
	bl = *(*int32)(unsafe.Add(a, _consts[79]))
	if bl != 2 {
		goto Q
	}
	Fn4273(m, aq)
	a = m.M
	bm = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = ap
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if bn == bm {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = k + 16
P:
	bo = *(*int32)(unsafe.Add(a, _consts[80]))
	if bh == bo {
		goto p
	}
	ar = 0
	bp = m.G0
	as = 48
	g = bp - as
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(ar)
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(bq)
	Fn11411(m, g+36, g+47)
	a = m.M
	bL = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = bO
	m.G0 = g + as
	bP = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
R:
	br = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if br == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto S
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if au == 0 {
		goto T
	}
	m.T0[au].(func(*base.Module, int32))(m, G)
	a = m.M
T:
	bs = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bs != 0 {
		Fn12726(m, G)
		a = m.M
	}
a:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto b
	}
	Fn2144(m, h)
	a = m.M
	goto b
E:
	if ac < 1 {
		goto b
	}
	Fn12726(m, F)
	a = m.M
	goto b
I:
	Fn11406(m, j+4)
	a = m.M
	goto i
M:
	Fn8670(m, a5, i+8)
	a = m.M
	goto k
N:
	bv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bv != 20184656 {
		goto z
	}
	goto a
O:
	l = b + 80
	w = Fn12722(m, 8)
	a = m.M
	if w != 0 {
		goto U
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn11406(m, k+4)
	a = m.M
	goto l
U:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(w))) = 19765396
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(at)
	goto R
S:
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[82]))
	if !(bt < bu) {
		Fn8601(m, n)
		a = m.M
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto a
	}
	Fn2144(m, n)
	a = m.M
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(x))) = 19765396
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+28)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(az)
	goto J
B:
	aD = y
	goto C
}
func Fn10463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, b, B, i, k, l, n, o, C, D, j, E, h, p, q, F int32
	var G, H, f, r, s, I, c, d, g, t, u, v, J, e int32
	var K, L, N, O, w, x, y, P, Q, R, S, T, U, V, W, X int64
	var Y, z int64
	_ = E
	A = m.G0
	b = A - 192
	m.G0 = b
	if l2 == 0 {
		goto c
	}
	B = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(B)
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 19578308
	if l4 != 0 {
		goto d
	}
	k = i
e:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b
	Fn10485(m, b+56, b+128, l1, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 2 {
		goto f
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int64)(unsafe.Add(a, uint32(b)+64))
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	switch D {
	case 0:
		c = 19578332
		d = 9
		goto a
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 10:
		goto p
	default:
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
b:
	m.G0 = b + 192
	return
q:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	J = m.G0
	e = J - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 191
	z = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(z)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(z)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8571(m, 1, 14)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < t {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = t + 1
v:
	u = -1
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = u
	v = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = -2147483550
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	if o == v {
		goto b
	}
	Fn12726(m, n)
	a = m.M
	goto b
p:
	c = 19578707
	d = 40
	goto a
o:
	c = 19578671
	d = 36
	goto a
n:
	c = 19578642
	d = 29
	goto a
m:
	c = 19578587
	d = 55
	goto a
l:
	c = 19578569
	d = 18
	goto a
k:
	c = 19578529
	d = 40
	goto a
j:
	c = 19578506
	d = 23
	goto a
i:
	c = 19578495
	d = 11
	goto a
h:
	c = 19578407
	d = 88
	goto a
g:
	c = 19578341
	d = 66
	goto a
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 4294967296
	G = Fn10471(m, F, b+152)
	a = m.M
	if G != 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = H
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < r {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = r + 1
w:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	s = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = S
	I = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
c:
	j = Fn12723(m, 14)
	a = m.M
	if j == 0 {
		goto u
	}
	E = 0
	P = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(j)+6)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(j))) = Q
	h = Fn12723(m, 72)
	a = m.M
	if h == 0 {
		goto t
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < p {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = p + 1
x:
	q = -1
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = 14
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 62277025889
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
d:
	k = b + 148
	goto e
}
func Fn10522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aj, b, ak, al, am, an, i, w, ao, ap, C, j, aq, ar, as, at int32
	var d, D, E, au, av, aw, ax, k, F, ay, G, c, az, l, H, n int32
	var aA, aB, I, x, J, o, y, K, z, A, L, e, p, N, aC, B int32
	var q, O, aD, aE, aF, r, aG, s, aH, P, Q, f, aI, aJ, R, S int32
	var g, aK, aL, T, U, h, aM, aN, V, W, aO, aP, aQ, aR, X, Y int32
	var t, u, v, aS, Z, aa int32
	var ab, ac, ad, ae, aT, aU, aV, aW, aX, aY, aZ, a0, af, ag, ah, ai int64
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj int64
	aj = m.G0
	b = aj - 256
	m.G0 = b
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if ak != 0 {
		goto o
	}
	Fn10563(m, b+208, l3)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if al == 0 {
		goto p
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = ae
	aT = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = ad
	aU = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = ac
	aV = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = ab
	aW = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aW
	am = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = am
a:
	m.G0 = b + 256
	return
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = v
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn10267(m, l0, aS+8, b+208, l4)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	if aa != 0 {
		goto a
	}
	Fn2144(m, v)
	a = m.M
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	goto i
j:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = be
	Fn10570(m, b+128, b+208, l3)
	a = m.M
	bf = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	u = b + 136
	bg = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bj
	goto a
e:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto k
	}
	Fn2144(m, i)
	a = m.M
k:
	if w != 0 {
		goto q
	}
	t = b + 176
	a7 = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	goto j
f:
	q = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if q == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(aD)
	Fn10563(m, b+208, l3)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if aE != 1 {
		goto r
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = ai
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = ah
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = ag
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = af
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a4
	aF = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aF
	r = b + 52
	aG = 0
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	aH = *(*int32)(unsafe.Add(a, _consts[82]))
	if aG < aH {
		goto s
	}
	Fn8601(m, s)
	a = m.M
g:
	f = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if f == 0 {
		goto b
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[82]))
	if aI < aJ {
		goto t
	}
	Fn8601(m, f)
	a = m.M
b:
	g = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if g == 0 {
		goto c
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[82]))
	if aK < aL {
		goto u
	}
	Fn8601(m, g)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if h == 0 {
		goto d
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[82]))
	if aM < aN {
		goto v
	}
	Fn8601(m, h)
	a = m.M
w:
	goto a
x:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	B = aC
	goto f
z:
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	e = b + 176
	p = Fn12722(m, 8)
	a = m.M
	if p != 0 {
		goto B
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	l = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if l == 0 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if H < 1073741824 {
		x = l
		J = H
		goto m
	}
	o = l
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
D:
	z = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if z != 0 {
		goto E
	}
	B = 0
	goto f
p:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = *(*int32)(unsafe.Add(a, uint32(b)+212))
	w = Fn862(m, an, i)
	a = m.M
	if w != 0 {
		goto e
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	C = ap + 88
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ao
	if j == 0 {
		goto A
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ar = *(*int32)(unsafe.Add(a, _consts[79]))
	if ar == 2 {
		goto F
	}
	as = 0
	at = m.G0
	d = at - 16
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = as
	E = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b + 255
	au = *(*int32)(unsafe.Add(a, _consts[79]))
	if au != 2 {
		goto G
	}
	Fn4273(m, E)
	a = m.M
	av = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = D
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if aw == av {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = d + 16
F:
	ax = *(*int32)(unsafe.Add(a, _consts[80]))
	if aq == ax {
		goto x
	}
	k = b + 176
	F = 0
	ay = m.G0
	G = 48
	c = ay - G
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(F)
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(az)
	Fn11411(m, c+36, c+47)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = a0
	m.G0 = c + G
	goto e
G:
	Fn11406(m, d+4)
	a = m.M
	goto n
m:
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
	o = x
	goto h
C:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if n == 0 {
		o = 0
		goto h
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[82]))
	if aB <= aA {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		o = n
		goto h
	}
	x = n
	J = I
	goto m
E:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if L < 1073741824 {
		goto y
	}
	B = A
	goto f
B:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(p))) = 19765396
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(N)
	goto e
r:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = a6
	aO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10416(m, b+8, aQ, b+72)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aR == 0 {
		goto i
	}
	goto j
s:
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Q
	if Q != 0 {
		goto g
	}
	Fn2144(m, s)
	a = m.M
	goto g
t:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
	goto b
u:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
	goto c
d:
	goto w
v:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto d
	}
	Fn2144(m, h)
	a = m.M
	goto d
}
func Fn10591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, c, g, h, f, b, l, d, e, i, n, o, p, q, r, j int32
	k = m.G0
	c = k - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 < g {
		goto c
	}
	h = 44
d:
	switch h {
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
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	case 16:
		goto t
	case 17:
		goto u
	case 18:
		goto v
	case 19:
		goto w
	case 20:
		goto x
	case 21:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 25:
		goto C
	case 26:
		goto D
	case 27:
		goto E
	case 28:
		goto F
	case 29:
		goto G
	case 30:
		goto H
	case 31:
		goto I
	case 32:
		goto J
	case 33:
		goto K
	case 34:
		goto L
	case 35:
		goto M
	case 36:
		goto N
	case 37:
		goto O
	case 38:
		goto P
	case 39:
		goto Q
	case 40:
		goto R
	case 41:
		goto S
	case 42:
		goto T
	case 43:
		goto U
	case 44:
		goto V
	case 45:
		goto W
	case 46:
		goto X
	case 47:
		goto Y
	case 48:
		goto Z
	case 49:
		goto aa
	case 50:
		goto ab
	case 51:
		goto ac
	case 52:
		goto ad
	case 53:
		goto ae
	case 54:
		goto af
	case 55:
		goto ag
	case 56:
		goto ah
	case 57:
		goto ai
	case 58:
		goto aj
	case 59:
		goto ak
	case 60:
		goto al
	case 61:
		goto am
	case 62:
		goto an
	case 63:
		goto ao
	case 64:
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
a:
	m.G0 = c + 32
	return
ap:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ao:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
an:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 31
	f = c + 12
	b = *(*int32)(unsafe.Add(a, uint32(l1+4)+4))
	if b == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	d = l
aq:
	if d == 0 {
		goto b
	}
	if d <= -1 {
		goto ar
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == d {
		goto as
	}
	i = e
at:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if e != d {
		d = e
		goto aq
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if n != 3 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn10591(m, l0, o+8, p, q, r)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = j + -1
	if j != 1 {
		goto au
	}
	Fn9754(m, b)
	a = m.M
au:
	goto a
al:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ak:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
aj:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ai:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ah:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ag:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
af:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ae:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ad:
	Fn10456(m, l0, l1+4, l2, l3, l4)
	a = m.M
	goto a
ac:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ab:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
aa:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
Z:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
Y:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
X:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
W:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
V:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
U:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
T:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
S:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
R:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
Q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
P:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
O:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
N:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
M:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
L:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
K:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
J:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
I:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
H:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
F:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
E:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
D:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
B:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
A:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
y:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
c:
	h = g + -3
	goto d
b:
	Fn8624(m, 19581608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8928(m, 19600292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	i = d + 1
	goto at
}
func Fn10609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ax, b, ay, l, T, U, V, W, az, aA, n, aB, x, c, X, Y int32
	var aC, aD, o, aE, p, q, y, Z, i, aa, aF, z, A, B, C, ab int32
	var D, ac, ad, aG, aH, aI, E, d, ae, af, aJ, aK, r, aL, s, t int32
	var F, ag, j, ah, aM, G, H, I, J, ai, K, aj, ak, aN, f, g int32
	var L, e, al, am, aO, aP, u, aQ, v, w, N, an, k, ao, aR, O int32
	var P, Q, R, ap, S, aq, ar, as, aS, h int32
	var aT, aU, aV, aW, at, au, av, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, a8, a9, aw int64
	var ba, bb, bc float64
	_ = aB
	ax = m.G0
	b = ax - 272
	m.G0 = b
	if l2 == 0 {
		goto o
	}
	ay = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ay)
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 19578748
	if l4 != 0 {
		goto p
	}
	T = l
q:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b + 8
	Fn10485(m, b+64, b+136, l1, l2)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 2 {
		goto r
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+72))
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	at = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	switch aA {
	case 0:
		f = 19578332
		g = 9
		goto a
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
		goto x
	case 7:
		goto y
	case 8:
		goto z
	case 9:
		goto A
	case 10:
		goto B
	default:
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
e:
	m.G0 = b + 272
	return
C:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aS = m.G0
	h = aS - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 271
	aw = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aw)%64) | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aw)%64) | base.I64_extend_i32_u(h)
	Fn8594(m, 16780435, h+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8571(m, 1, 14)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	L = Fn12723(m, 72)
	a = m.M
	if L == 0 {
		goto C
	}
	e = b + 64
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	if al < 0 {
		goto H
	}
	am = 3
I:
	switch am {
	default:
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
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483648
b:
	ar = b + 176
	Fn10560(m, ar, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -1
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = -2147483550
	base.MemoryCopy(m, L, ar, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	if W == as {
		goto e
	}
	Fn12726(m, V)
	a = m.M
	goto e
B:
	f = 19578707
	g = 40
	goto a
A:
	f = 19578671
	g = 36
	goto a
z:
	f = 19578642
	g = 29
	goto a
y:
	f = 19578587
	g = 55
	goto a
x:
	f = 19578569
	g = 18
	goto a
w:
	f = 19578529
	g = 40
	goto a
v:
	f = 19578506
	g = 23
	goto a
u:
	f = 19578495
	g = 11
	goto a
t:
	f = 19578407
	g = 88
	goto a
s:
	f = 19578341
	g = 66
	goto a
r:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4294967296
	aH = Fn10471(m, aG, b+176)
	a = m.M
	if aH != 0 {
		goto E
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aI
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	E = Fn12723(m, 72)
	a = m.M
	if E == 0 {
		goto D
	}
	d = b + 248
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ae < 0 {
		goto Q
	}
	af = 3
R:
	switch af {
	default:
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	case 4:
		goto V
	case 5:
		goto W
	case 6:
		goto X
	case 7:
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
c:
	ak = b + 176
	Fn10560(m, ak, b+248)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = a2
	aN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aN
	base.MemoryCopy(m, E, ak, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto e
o:
	n = Fn12723(m, 14)
	a = m.M
	if n == 0 {
		goto G
	}
	aB = 0
	aX = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(n)+6)) = aX
	aY = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(n))) = aY
	x = Fn12723(m, 72)
	a = m.M
	if x == 0 {
		goto F
	}
	c = b + 64
	X = *(*int32)(unsafe.Add(a, uint32(l3)))
	if X < 0 {
		goto Z
	}
	Y = 3
aa:
	switch Y {
	default:
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	case 6:
		goto ag
	case 7:
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
d:
	ad = b + 176
	Fn10560(m, ad, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = 14
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 62277025889
	base.MemoryCopy(m, x, ad, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto e
p:
	T = b + 156
	goto q
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	goto d
f:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn8633(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn8633(m, 4, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	D = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ac + 1
	if ac < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	goto d
ag:
	C = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
	if 0 <= ab {
		goto ai
	}
	goto f
af:
	Z = -1
	i = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if aF != Z {
		goto al
	}
	A = aa
	B = Z
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	ba = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ba
	goto d
ad:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o != 0 {
		goto am
	}
	y = 4
h:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	goto d
ac:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aZ
	goto d
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(aC)
	goto d
Z:
	Y = X ^ -2147483648
	goto aa
am:
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	p = o << 2
	q = Fn12722(m, p)
	a = m.M
	if q == 0 {
		goto ak
	}
	if p == 0 {
		y = q
		goto h
	}
	base.MemoryCopy(m, q, aE, p)
	y = q
	goto h
al:
	if i == 0 {
		A = 1
		B = 0
		goto g
	}
	z = Fn12722(m, i)
	a = m.M
	if z == 0 {
		goto aj
	}
	if i == 0 {
		goto an
	}
	base.MemoryCopy(m, z, aa, i)
an:
	A = z
	B = i
	goto g
ao:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	goto c
i:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn8633(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn8633(m, 4, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	K = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
	if aj < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	goto c
X:
	J = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
	if 0 <= ai {
		goto ao
	}
	goto i
W:
	ag = -1
	j = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if aM != ag {
		goto ar
	}
	H = ah
	I = ag
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	bb = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = bb
	goto c
U:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r != 0 {
		goto as
	}
	F = 4
k:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a1
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(aJ)
	goto c
Q:
	af = ae ^ -2147483648
	goto R
as:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	s = r << 2
	t = Fn12722(m, s)
	a = m.M
	if t == 0 {
		goto aq
	}
	if s == 0 {
		F = t
		goto k
	}
	base.MemoryCopy(m, t, aL, s)
	F = t
	goto k
ar:
	if j == 0 {
		H = 1
		I = 0
		goto j
	}
	G = Fn12722(m, j)
	a = m.M
	if G == 0 {
		goto ap
	}
	if j == 0 {
		goto at
	}
	base.MemoryCopy(m, G, ah, j)
at:
	H = G
	I = j
	goto j
au:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = R
	goto b
l:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn8633(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn8633(m, 4, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	S = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
	if aq < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	goto b
O:
	R = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
	if 0 <= ap {
		goto au
	}
	goto l
N:
	an = -1
	k = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if aR != an {
		goto ax
	}
	P = ao
	Q = an
m:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483644
	bc = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bc
	goto b
L:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u != 0 {
		goto ay
	}
	N = 4
n:
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483646
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a9
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483647
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(aO)
	goto b
H:
	am = al ^ -2147483648
	goto I
ay:
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	v = u << 2
	w = Fn12722(m, v)
	a = m.M
	if w == 0 {
		goto aw
	}
	if v == 0 {
		N = w
		goto n
	}
	base.MemoryCopy(m, w, aQ, v)
	N = w
	goto n
ax:
	if k == 0 {
		P = 1
		Q = 0
		goto m
	}
	O = Fn12722(m, k)
	a = m.M
	if O == 0 {
		goto av
	}
	if k == 0 {
		goto az
	}
	base.MemoryCopy(m, O, ao, k)
az:
	P = O
	Q = k
	goto m
}
func Fn10690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ao, b, ap, I, J, aq, ar, as, r, at, K, B, L, au, N, C int32
	var O, P, Q, i, av, s, D, d, t, E, aw, ax, R, ay, az, aA int32
	var f, aB, u, aC, aD, S, v, aE, aF, aG, aH, k, T, U, aI, aJ int32
	var aK, aL, w, V, aM, W, c, aN, l, x, X, y, aO, g, Y, Z int32
	var aa, h, n, ab, aP, aQ, aR, aS, ac, aT, o, ad, aU, ae, af, ag int32
	var ah, aV, p, F, aW, j, aX, z, G, ai, q, e, A, H, aj, ak int32
	var aY, aZ, a0, al, am int32
	var a1, a2, a3, a4, a5, a6, a7, a8, an, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, bi, bj, bk, bl int64
	ao = m.G0
	b = ao - 128
	m.G0 = b
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if I == 2 {
		goto n
	}
	J = I
o:
	if J&1 == 0 {
		goto p
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	if aq&255 == 0 {
		goto q
	}
p:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 254 <= uint32((ar+-1)&255) {
		goto r
	}
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(as)
r:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	at = *(*int32)(unsafe.Add(a, uint32(r)+64))
	if at == 0 {
		goto b
	}
	K = Fn10597(m, r+64, l2, l3)
	a = m.M
	if K == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(r)+120))
	if uint32(L) <= uint32(B) {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)+116))
	N = au + B<<2
	C = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		Q = C
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(N)))
	if P == 0 {
		goto b
	}
	Q = P
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
a:
	m.G0 = b + 128
	return
u:
	Fn8571(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
e:
	if u != 0 {
		goto v
	}
	h = b + 8
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
w:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if aP == 3 {
		goto x
	}
	aQ = Fn8991(m, h)
	a = m.M
	ac = aQ
y:
	aT = *(*int32)(unsafe.Add(a, uint32(ac)))
	o = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
z:
	aU = Fn4118(m, o, n)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto f
	}
	Fn2144(m, o)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto g
	}
	Fn2144(m, n)
	a = m.M
g:
	if aU != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	a9 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bg
	aV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aV
	goto a
B:
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aO = m.G0
	g = aO - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	an = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = an | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = an | base.I64_extend_i32_u(g+12)
	Fn8594(m, 16778292, g+16, 19575956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8571(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if -1 < l3 {
		goto G
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ax, 16907809)
	a = m.M
	f = aw
c:
	if f == 0 {
		goto C
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = Fn862(m, aB, f)
	a = m.M
	if u == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	Y = 0
	goto d
q:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if i != 0 {
		goto I
	}
	D = 1
h:
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto E
	}
	if l3 == 0 {
		E = 1
		goto i
	}
	t = Fn12723(m, l3)
	a = m.M
	if t == 0 {
		goto D
	}
	if l3 == 0 {
		E = t
		goto i
	}
	base.MemoryCopy(m, t, l2, l3)
	E = t
i:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
n:
	J = ap
	goto o
I:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = Fn12723(m, i)
	a = m.M
	if s == 0 {
		goto F
	}
	if i == 0 {
		D = s
		goto h
	}
	base.MemoryCopy(m, s, av, i)
	D = s
	goto h
G:
	if l2 != 0 {
		R = 0
		ay = Fn3050(m, l2, l3, 1, R, R)
		a = m.M
		f = ay
		goto c
	}
	if l3 == 0 {
		f = 20275416
		goto c
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aA, 16907861)
	a = m.M
	f = az
	goto c
H:
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	S = aD + 88
	v = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aC
	if v == 0 {
		goto J
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aF = *(*int32)(unsafe.Add(a, _consts[79]))
	if aF == 2 {
		goto K
	}
	aG = 0
	aH = m.G0
	k = aH - 16
	m.G0 = k
	T = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = aG
	U = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b + 127
	aI = *(*int32)(unsafe.Add(a, _consts[79]))
	if aI != 2 {
		goto L
	}
	Fn4273(m, U)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = T
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if aK == aJ {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = k + 16
K:
	aL = *(*int32)(unsafe.Add(a, _consts[80]))
	if aE == aL {
		goto B
	}
	w = b + 88
	V = 0
	aM = m.G0
	W = 48
	c = aM - W
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(V)
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aN)
	Fn11411(m, c+36, c+47)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = a4
	m.G0 = c + W
M:
	y = b + 88
	a5 = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	Y = 1
	goto d
J:
	l = b + 88
	x = Fn12722(m, 8)
	a = m.M
	if x != 0 {
		goto N
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn11406(m, k+4)
	a = m.M
	goto j
N:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(x))) = 19765396
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(X)
	goto M
A:
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 0 {
		goto O
	}
	G = 1
k:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2147483613
	q = b + 40
	e = Fn12722(m, 72)
	a = m.M
	if e == ai {
		goto P
	}
	if l3 == 0 {
		H = 1
		goto l
	}
	A = Fn12722(m, l3)
	a = m.M
	if A == 0 {
		goto Q
	}
	if l3 == 0 {
		H = A
		goto l
	}
	base.MemoryCopy(m, A, l2, l3)
	H = A
l:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = -1
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	bh = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bl
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if aW == 0 {
		goto a
	}
	if F == 0 {
		goto R
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if ak == 0 {
		goto S
	}
	m.T0[ak].(func(*base.Module, int32))(m, F)
	a = m.M
S:
	aY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aY == 0 {
		goto a
	}
	Fn12726(m, F)
	a = m.M
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	goto a
m:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aR != 1 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aS != 0 {
		goto m
	}
	ac = b + 32
	goto y
O:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = Fn12723(m, j)
	a = m.M
	if z == 0 {
		goto u
	}
	if j == 0 {
		G = z
		goto k
	}
	base.MemoryCopy(m, z, aX, j)
	G = z
	goto k
Q:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[82]))
	if !(aZ < a0) {
		Fn8601(m, p)
		a = m.M
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto a
	}
	Fn2144(m, p)
	a = m.M
	goto a
}
func Fn10741(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, d, c, C, U, V, h, n, o, p, D, g, q, r, E int32
	var W, i, s, X, Y, Z, aa, ab, F, j, ac, f, t, G, ad, H int32
	var u, ae, af, ag, ah, ai, aj, ak, k, v, al, am, w, x, an, ao int32
	var I, J, l, y, K, L, N, O, z, A, P, ap, aq, B, ar, as int32
	var at, au, av, aw, ax, ay, e, az, aA, Q, R int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, S int64
	_, _, _, _ = X, al, an, aA
	T = m.G0
	b = T - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto g
	}
	if d != 1 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if U == 1 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = c << 2
	n = Fn12723(m, h)
	a = m.M
	if n != 0 {
		goto j
	}
	Fn8571(m, 4, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 96
	return
k:
	Fn8571(m, 4, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	R = 4
	Fn11121(m, R, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8571(m, 4, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8571(m, 4, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aA = 0
	Q = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	S = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Q
	goto a
f:
	ay = m.G0
	e = ay - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 51
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19762028
	az = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19762056
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	I = *(*int32)(unsafe.Add(a, uint32(o+d<<2+-4)))
	J = base.I32_clz(I)
	if J != 0 {
		goto p
	}
	l = c << 2
	y = Fn12723(m, l)
	a = m.M
	if y == 0 {
		goto k
	}
	if l == 0 {
		goto q
	}
	base.MemoryCopy(m, y, p, l)
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Fn11388(m, l0, b+56, o, d)
	a = m.M
	goto a
b:
	w = Fn12723(m, 4)
	a = m.M
	if w == 0 {
		goto l
	}
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	an = 0
	aG = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aG
	ao = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ao
	goto a
r:
	k = c << 2
	v = Fn12723(m, k)
	a = m.M
	if v == 0 {
		goto m
	}
	if k == 0 {
		goto s
	}
	base.MemoryCopy(m, v, p, k)
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am
	aF = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	goto a
j:
	if h == 0 {
		goto t
	}
	base.MemoryCopy(m, n, V, h)
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	Fn11376(m, b, b+56, Z)
	a = m.M
	aa = 0
	aC = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	ab = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if F == aa {
		goto c
	}
	j = b + 40
	ac = m.G0
	f = ac - 16
	m.G0 = f
	t = 4
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	H = G << 1
	if uint32(t) < uint32(H) {
		goto u
	}
	u = t
v:
	Fn11364(m, f+t, G, ad, u)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ae != 1 {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, af, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = c << 2
	s = Fn12723(m, i)
	a = m.M
	if s == 0 {
		goto n
	}
	if i == 0 {
		goto x
	}
	base.MemoryCopy(m, s, W, i)
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	X = 0
	aB = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aB
	Y = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Y
	goto a
h:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == d {
		goto y
	}
	E = base.B2i32(uint32(d) < uint32(c)) - base.B2i32(uint32(c) < uint32(d))
z:
	switch E & 255 {
	case 0:
		goto b
	case 1:
		goto o
	default:
		goto r
	}
y:
	D = -4
	g = d << 2
A:
	if g == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p+D+g)))
	r = *(*int32)(unsafe.Add(a, uint32(o+D+g)))
	if q == r {
		g = g + -4
		goto A
	}
	E = base.B2i32(uint32(r) < uint32(q)) - base.B2i32(uint32(q) < uint32(r))
	goto z
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aj
	aD = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aE
	ak = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ak
	goto a
B:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(ai))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	goto c
u:
	u = H
	goto v
w:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ah
	m.G0 = f + 16
	goto B
p:
	K = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	L = b + 16
	N = b + 56
	O = 0
	z = base.B2i32(I == O)
	A = J & 31
	Fn11368(m, L, N, z, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	Fn11368(m, b+28, N, z, A)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn11388(m, b+72, L, P, ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aq != O {
		Fn12726(m, P)
		a = m.M
	}
	B = b + 84
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ar == -1 {
		goto C
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if as != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aH = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
e:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aw
	aI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aJ
	ax = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ax
	goto a
d:
	Fn11387(m, b+56, B, z, A)
	a = m.M
	goto e
C:
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	av = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if av != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 17179869184
	goto e
}
func Fn10915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, b, B, i, k, l, n, o, C, D, j, E, h, p, q, F int32
	var G, H, f, r, s, I, c, d, g, t, u, v, J, e int32
	var K, L, N, O, w, x, y, P, Q, R, S, T, U, V, W, X int64
	var Y, z int64
	_ = E
	A = m.G0
	b = A - 192
	m.G0 = b
	if l2 == 0 {
		goto c
	}
	B = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(B)
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 19578772
	if l4 != 0 {
		goto d
	}
	k = i
e:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b
	Fn10485(m, b+56, b+128, l1, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 2 {
		goto f
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int64)(unsafe.Add(a, uint32(b)+64))
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	switch D {
	case 0:
		c = 19578332
		d = 9
		goto a
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 10:
		goto p
	default:
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
b:
	m.G0 = b + 192
	return
q:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	J = m.G0
	e = J - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 191
	z = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(z)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(z)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8571(m, 1, 14)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < t {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = t + 1
v:
	u = -1
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = u
	v = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = -2147483550
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	if o == v {
		goto b
	}
	Fn12726(m, n)
	a = m.M
	goto b
p:
	c = 19578707
	d = 40
	goto a
o:
	c = 19578671
	d = 36
	goto a
n:
	c = 19578642
	d = 29
	goto a
m:
	c = 19578587
	d = 55
	goto a
l:
	c = 19578569
	d = 18
	goto a
k:
	c = 19578529
	d = 40
	goto a
j:
	c = 19578506
	d = 23
	goto a
i:
	c = 19578495
	d = 11
	goto a
h:
	c = 19578407
	d = 88
	goto a
g:
	c = 19578341
	d = 66
	goto a
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 4294967296
	G = Fn10471(m, F, b+152)
	a = m.M
	if G != 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = H
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < r {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = r + 1
w:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	s = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = S
	I = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
c:
	j = Fn12723(m, 14)
	a = m.M
	if j == 0 {
		goto u
	}
	E = 0
	P = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(j)+6)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(j))) = Q
	h = Fn12723(m, 72)
	a = m.M
	if h == 0 {
		goto t
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < p {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = p + 1
x:
	q = -1
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = 14
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 62277025889
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
d:
	k = b + 148
	goto e
}
func Fn11347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bA, b, aT, aU, ay, aV, aW, aX, an, ao, x, aY, bB, aZ, az, a0 int32
	var bC, a1, aA, a2, bD, a3, aB, a4, bE, a5, aC, a6, bF, A, aR, a7 int32
	var bG, B, bH, bI, a8, bJ, bK, bL, ap, a9, bM, bN, bO, o, bP, ba int32
	var bb, bQ, bR, c, bS, bc, aD, bT, bU, bV, bW, bX, bd, be, bY, aE int32
	var bZ, b0, b1, bf, b2, b3, b4, aq, C, bg, b5, b6, bh, b7, b8, b9 int32
	var ar, bi, ca, cb, cc, p, cd, bj, bk, ce, cf, d, cg, bl, aF, ch int32
	var ci, cj, ck, cl, bm, bn, cm, aG, cn, co, cp, bo, cq, cr, cs, as int32
	var f, bp, aH, bq, br, y int32
	var ct, bs, cu, cv, aS, bt, bu, cw, cx, cy, cz, aI, aJ, at, au, D int64
	var E, F, G, H, I, J, av, aw, q, cA, cB, cC, g, K, L, N int64
	var O, P, Q, R, cD, cE, h, r, cF, bv, cG, i, S, T, U, V int64
	var W, X, Y, bw, cH, j, s, bx, by, cI, k, Z, aa, ab, ac, ad int64
	var ae, af, cJ, l, t, bz, z, ax, aK, aL, aM, aN, aO, aP, aQ, u int64
	var n, ag, ah, ai, aj, ak, al, am, e, v, w, cK, cL, cM, cN, cO int64
	_, _ = bX, cl
	bA = m.G0
	b = bA - 32
	m.G0 = b
	ct = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ct
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	cu = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = cv
	aS = (bs + base.I64_extend_i32_u(l2)) * 6364136223846793005
	if 8 < uint32(l2) {
		goto r
	}
	if 1 < uint32(l2) {
		goto s
	}
	bt = 0
	if l2 != 1 {
		aI = bt
		aJ = bt
		goto g
	}
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aI = bu
	aJ = bu
g:
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	au = at ^ aI
	D = 56
	E = 65280
	F = 40
	G = 16711680
	H = 24
	I = 4278190080
	J = 8
	av = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aw = av ^ aJ
	q = (au<<(uint(D)%64) | au&E<<(uint(F)%64) | (au&G<<(uint(H)%64) | au&I<<(uint(J)%64)) | (int64(uint64(at)>>(uint(J)%64))&I | int64(uint64(at)>>(uint(H)%64))&G | (int64(uint64(at)>>(uint(F)%64))&E | int64(uint64(at)>>(uint(D)%64))))) * (aw ^ -1)
	cA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	z = base.I64_rotl(q<<(uint(D)%64)|q&E<<(uint(F)%64)|(q&G<<(uint(H)%64)|q&I<<(uint(J)%64))|(int64(uint64(q)>>(uint(J)%64))&I|int64(uint64(q)>>(uint(H)%64))&G|(int64(uint64(q)>>(uint(F)%64))&E|int64(uint64(q)>>(uint(D)%64))))^(cA+aS)^(aw<<(uint(D)%64)|aw&E<<(uint(F)%64)|(aw&G<<(uint(H)%64)|aw&I<<(uint(J)%64))|(int64(uint64(av)>>(uint(J)%64))&I|int64(uint64(av)>>(uint(H)%64))&G|(int64(uint64(av)>>(uint(F)%64))&E|int64(uint64(av)>>(uint(D)%64)))))*au, int64(23))
n:
	ax = z ^ 255
	aK = 56
	aL = 65280
	aM = 40
	aN = 16711680
	aO = 24
	aP = 4278190080
	aQ = 8
	u = (ax<<(uint(aK)%64) | ax&aL<<(uint(aM)%64) | (ax&aN<<(uint(aO)%64) | ax&aP<<(uint(aQ)%64)) | (int64(uint64(z)>>(uint(aQ)%64))&aP | int64(uint64(z)>>(uint(aO)%64))&aN | (int64(uint64(z)>>(uint(aM)%64))&aL | int64(uint64(z)>>(uint(aK)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u<<(uint(aK)%64) | u&aL<<(uint(aM)%64) | (u&aN<<(uint(aO)%64) | u&aP<<(uint(aQ)%64)) | (int64(uint64(u)>>(uint(aQ)%64))&aP | int64(uint64(u)>>(uint(aO)%64))&aN | (int64(uint64(u)>>(uint(aM)%64))&aL | int64(uint64(u)>>(uint(aK)%64)))) ^ ax*3278503208170049880
	an = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ag = 56
	ah = 65280
	ai = 40
	aj = 16711680
	ak = 24
	al = 4278190080
	am = 8
	e = *(*int64)(unsafe.Add(a, uint32(b)+16))
	v = (e<<(uint(ag)%64) | e&ah<<(uint(ai)%64) | (e&aj<<(uint(ak)%64) | e&al<<(uint(am)%64)) | (int64(uint64(e)>>(uint(am)%64))&al | int64(uint64(e)>>(uint(ak)%64))&aj | (int64(uint64(e)>>(uint(ai)%64))&ah | int64(uint64(e)>>(uint(ag)%64))))) * (n ^ -1)
	w = base.I64_rotl((n<<(uint(ag)%64)|n&ah<<(uint(ai)%64)|(n&aj<<(uint(ak)%64)|n&al<<(uint(am)%64))|(int64(uint64(n)>>(uint(am)%64))&al|int64(uint64(n)>>(uint(ak)%64))&aj|(int64(uint64(n)>>(uint(ai)%64))&ah|int64(uint64(n)>>(uint(ag)%64)))))*e^(v<<(uint(ag)%64)|v&ah<<(uint(ai)%64)|(v&aj<<(uint(ak)%64)|v&al<<(uint(am)%64))|(int64(uint64(v)>>(uint(am)%64))&al|int64(uint64(v)>>(uint(ak)%64))&aj|(int64(uint64(v)>>(uint(ai)%64))&ah|int64(uint64(v)>>(uint(ag)%64))))), e)
	ao = base.I32_wrap_i64(w) & 16383
	x = an + ao<<4
	aY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aY == 0 {
		B = x
		goto c
	}
	cK = *(*int64)(unsafe.Add(a, uint32(x)))
	if cK != w {
		goto o
	}
	bB = Fn3171(m, aY, l1, l2)
	a = m.M
	if bB != 1 {
		goto o
	}
	A = x
d:
	aR = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < a7 {
		y = aR
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = a7 + 1
	bG = *(*int32)(unsafe.Add(a, uint32(A)+8))
	y = bG
a:
	m.G0 = b + 32
	return y
r:
	if 16 < uint32(l2) {
		goto t
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)))
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = cB ^ cC
	K = 56
	L = 65280
	N = 40
	O = 16711680
	P = 24
	Q = 4278190080
	R = 8
	cD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cE = *(*int64)(unsafe.Add(a, uint32(l1+l2+-8)))
	h = cD ^ cE
	r = (g<<(uint(K)%64) | g&L<<(uint(N)%64) | (g&O<<(uint(P)%64) | g&Q<<(uint(R)%64)) | (int64(uint64(g)>>(uint(R)%64))&Q | int64(uint64(g)>>(uint(P)%64))&O | (int64(uint64(g)>>(uint(N)%64))&L | int64(uint64(g)>>(uint(K)%64))))) * (h ^ -1)
	cF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	z = base.I64_rotl(r<<(uint(K)%64)|r&L<<(uint(N)%64)|(r&O<<(uint(P)%64)|r&Q<<(uint(R)%64))|(int64(uint64(r)>>(uint(R)%64))&Q|int64(uint64(r)>>(uint(P)%64))&O|(int64(uint64(r)>>(uint(N)%64))&L|int64(uint64(r)>>(uint(K)%64))))^(cF+aS)^(h<<(uint(K)%64)|h&L<<(uint(N)%64)|(h&O<<(uint(P)%64)|h&Q<<(uint(R)%64))|(int64(uint64(h)>>(uint(R)%64))&Q|int64(uint64(h)>>(uint(P)%64))&O|(int64(uint64(h)>>(uint(N)%64))&L|int64(uint64(h)>>(uint(K)%64)))))*g, int64(23))
	goto n
s:
	aT = l1 + l2
	if !(3 < uint32(l2)) {
		cw = int64(*(*uint8)(unsafe.Add(a, uint32(aT+-1))))
		cx = int64(*(*uint16)(unsafe.Add(a, uint32(l1))))
		aI = cx
		aJ = cw
		goto g
	}
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(aT+-4))))
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aI = cz
	aJ = cy
	goto g
t:
	bv = *(*int64)(unsafe.Add(a, uint32(b)))
	aU = l1 + l2 + -16
	cG = *(*int64)(unsafe.Add(a, uint32(aU)))
	i = bv ^ cG
	S = 56
	T = 65280
	U = 40
	V = 16711680
	W = 24
	X = 4278190080
	Y = 8
	bw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cH = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	j = bw ^ cH
	s = (i<<(uint(S)%64) | i&T<<(uint(U)%64) | (i&V<<(uint(W)%64) | i&X<<(uint(Y)%64)) | (int64(uint64(i)>>(uint(Y)%64))&X | int64(uint64(i)>>(uint(W)%64))&V | (int64(uint64(i)>>(uint(U)%64))&T | int64(uint64(i)>>(uint(S)%64))))) * (j ^ -1)
	bx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ay = l1
	aV = l2
	by = base.I64_rotl(s<<(uint(S)%64)|s&T<<(uint(U)%64)|(s&V<<(uint(W)%64)|s&X<<(uint(Y)%64))|(int64(uint64(s)>>(uint(Y)%64))&X|int64(uint64(s)>>(uint(W)%64))&V|(int64(uint64(s)>>(uint(U)%64))&T|int64(uint64(s)>>(uint(S)%64))))^(bx+aS)^(j<<(uint(S)%64)|j&T<<(uint(U)%64)|(j&V<<(uint(W)%64)|j&X<<(uint(Y)%64))|(int64(uint64(j)>>(uint(Y)%64))&X|int64(uint64(j)>>(uint(W)%64))&V|(int64(uint64(j)>>(uint(U)%64))&T|int64(uint64(j)>>(uint(S)%64)))))*i, int64(23))
u:
	cI = *(*int64)(unsafe.Add(a, uint32(ay)))
	k = bv ^ cI
	Z = 56
	aa = 65280
	ab = 40
	ac = 16711680
	ad = 24
	ae = 4278190080
	af = 8
	cJ = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	l = bw ^ cJ
	t = (k<<(uint(Z)%64) | k&aa<<(uint(ab)%64) | (k&ac<<(uint(ad)%64) | k&ae<<(uint(af)%64)) | (int64(uint64(k)>>(uint(af)%64))&ae | int64(uint64(k)>>(uint(ad)%64))&ac | (int64(uint64(k)>>(uint(ab)%64))&aa | int64(uint64(k)>>(uint(Z)%64))))) * (l ^ -1)
	bz = base.I64_rotl(t<<(uint(Z)%64)|t&aa<<(uint(ab)%64)|(t&ac<<(uint(ad)%64)|t&ae<<(uint(af)%64))|(int64(uint64(t)>>(uint(af)%64))&ae|int64(uint64(t)>>(uint(ad)%64))&ac|(int64(uint64(t)>>(uint(ab)%64))&aa|int64(uint64(t)>>(uint(Z)%64))))^(by+bx)^(l<<(uint(Z)%64)|l&aa<<(uint(ab)%64)|(l&ac<<(uint(ad)%64)|l&ae<<(uint(af)%64))|(int64(uint64(l)>>(uint(af)%64))&ae|int64(uint64(l)>>(uint(ad)%64))&ac|(int64(uint64(l)>>(uint(ab)%64))&aa|int64(uint64(l)>>(uint(Z)%64)))))*k, int64(23))
	aW = 16
	aX = aV + -16
	if uint32(aW) < uint32(aX) {
		ay = ay + aW
		aV = aX
		by = bz
		goto u
	}
	z = bz
	goto n
b:
	if l3 != 0 {
		goto v
	}
	if -1 < l2 {
		goto w
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, b6, 16907809)
	a = m.M
	ar = b5
h:
	if ar != 0 {
		f = ar
		goto i
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l3 != 0 {
		goto x
	}
	if -1 < l2 {
		goto y
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bI, 16907809)
	a = m.M
	ap = bH
j:
	if ap != 0 {
		C = ap
		goto k
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aZ = ao + 1
	if aZ == 16384 {
		goto b
	}
	az = an + aZ<<4
	a0 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if a0 == 0 {
		B = az
		goto c
	}
	cL = *(*int64)(unsafe.Add(a, uint32(az)))
	if cL != w {
		goto z
	}
	bC = Fn3171(m, a0, l1, l2)
	a = m.M
	if bC == 1 {
		A = az
		goto d
	}
z:
	a1 = ao + 2
	if a1 == 16384 {
		goto b
	}
	aA = an + a1<<4
	a2 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if a2 == 0 {
		B = aA
		goto c
	}
	cM = *(*int64)(unsafe.Add(a, uint32(aA)))
	if cM != w {
		goto A
	}
	bD = Fn3171(m, a2, l1, l2)
	a = m.M
	if bD == 1 {
		A = aA
		goto d
	}
A:
	a3 = ao + 3
	if a3 == 16384 {
		goto b
	}
	aB = an + a3<<4
	a4 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if a4 == 0 {
		B = aB
		goto c
	}
	cN = *(*int64)(unsafe.Add(a, uint32(aB)))
	if cN != w {
		goto B
	}
	bE = Fn3171(m, a4, l1, l2)
	a = m.M
	if bE == 1 {
		A = aB
		goto d
	}
B:
	a5 = ao + 4
	if a5 == 16384 {
		goto b
	}
	aC = an + a5<<4
	a6 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if a6 == 0 {
		B = aC
		goto c
	}
	cO = *(*int64)(unsafe.Add(a, uint32(aC)))
	if cO != w {
		goto b
	}
	bF = Fn3171(m, a6, l1, l2)
	a = m.M
	if bF != 1 {
		goto b
	}
	A = aC
	goto d
k:
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bg + 1
C:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(B))) = w
	y = C
	goto a
x:
	if uint32(l2) < 2 {
		goto D
	}
	if l2 != 0 {
		goto E
	}
	c = 20275416
e:
	if c == 0 {
		goto F
	}
	bS = m.G0
	bc = 16
	aD = bS - bc
	m.G0 = aD
	bT = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+87))))
	if bU&bc != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = c
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[6]))
	bX = Fn4103(m, bW, 16977036, aD)
	a = m.M
	aE = bV
p:
	m.G0 = aD + 16
	if l2 == 0 {
		goto H
	}
	base.MemoryCopy(m, aE, l1, l2)
H:
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aE+l2))) = uint8(bZ)
	C = c
	goto k
y:
	if l1 != 0 {
		a8 = 0
		bJ = Fn3050(m, l1, l2, 1, a8, a8)
		a = m.M
		ap = bJ
		goto j
	}
	if l2 == 0 {
		ap = 20275416
		goto j
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bL, 16907861)
	a = m.M
	ap = bK
	goto j
F:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if -1 < l2 {
		goto I
	}
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, b1, 16907809)
	a = m.M
	aq = b0
l:
	if aq != 0 {
		C = aq
		goto k
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	a9 = 1
	if !(-1 < l2) {
		bM = 0
		bN = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, bN, 16786371)
		a = m.M
		c = bM
		goto e
	}
	if !(uint32(l2) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(a9))%32)))) {
		bO = Fn4137(m)
		a = m.M
		c = bO
		goto e
	}
	o = Fn2372(m, 20+a9*(l2+1))
	a = m.M
	if o == 0 {
		bP = Fn4137(m)
		a = m.M
		c = bP
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 20225472
	ba = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741823 < ba {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = ba + 1
J:
	Fn2197(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(o+8))) = l2
	bb = o + 16
	bQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bQ&-256 | 4 | 64 | 32
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(o+20+l2))) = uint8(bR)
	c = o
	goto e
G:
	bd = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bd&32 == 0 {
		goto K
	}
	if bd&64 != 0 {
		goto L
	}
	be = 28
M:
	aE = c + be
	goto p
K:
	bY = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aE = bY
	goto p
L:
	be = 20
	goto M
I:
	if l1 != 0 {
		bf = 0
		b2 = Fn3050(m, l1, l2, 1, bf, bf)
		a = m.M
		aq = b2
		goto l
	}
	if l2 == 0 {
		aq = 20275416
		goto l
	}
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, b4, 16907861)
	a = m.M
	aq = b3
	goto l
i:
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bp + 1
N:
	*(*int64)(unsafe.Add(a, uint32(x))) = w
	aH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	if aH == 0 {
		y = f
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bq {
		y = f
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = br
	if br != 0 {
		y = f
		goto a
	}
	Fn2144(m, aH)
	a = m.M
	y = f
	goto a
v:
	if uint32(l2) < 2 {
		goto O
	}
	if l2 != 0 {
		goto P
	}
	d = 20275416
f:
	if d == 0 {
		goto Q
	}
	cg = m.G0
	bl = 16
	aF = cg - bl
	m.G0 = aF
	ch = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch+87))))
	if ci&bl != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = d
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[6]))
	cl = Fn4103(m, ck, 16977036, aF)
	a = m.M
	aG = cj
q:
	m.G0 = aF + 16
	if l2 == 0 {
		goto S
	}
	base.MemoryCopy(m, aG, l1, l2)
S:
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(aG+l2))) = uint8(cn)
	f = d
	goto i
w:
	if l1 != 0 {
		bh = 0
		b7 = Fn3050(m, l1, l2, 1, bh, bh)
		a = m.M
		ar = b7
		goto h
	}
	if l2 == 0 {
		ar = 20275416
		goto h
	}
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, b9, 16907861)
	a = m.M
	ar = b8
	goto h
Q:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if -1 < l2 {
		goto T
	}
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, cp, 16907809)
	a = m.M
	as = co
m:
	if as != 0 {
		f = as
		goto i
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bi = 1
	if !(-1 < l2) {
		ca = 0
		cb = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, cb, 16786371)
		a = m.M
		d = ca
		goto f
	}
	if !(uint32(l2) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(bi))%32)))) {
		cc = Fn4137(m)
		a = m.M
		d = cc
		goto f
	}
	p = Fn2372(m, 20+bi*(l2+1))
	a = m.M
	if p == 0 {
		cd = Fn4137(m)
		a = m.M
		d = cd
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20225472
	bj = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741823 < bj {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = bj + 1
U:
	Fn2197(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(p+8))) = l2
	bk = p + 16
	ce = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ce&-256 | 4 | 64 | 32
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(p+20+l2))) = uint8(cf)
	d = p
	goto f
R:
	bm = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if bm&32 == 0 {
		goto V
	}
	if bm&64 != 0 {
		goto W
	}
	bn = 28
X:
	aG = d + bn
	goto q
V:
	cm = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aG = cm
	goto q
W:
	bn = 20
	goto X
T:
	if l1 != 0 {
		bo = 0
		cq = Fn3050(m, l1, l2, 1, bo, bo)
		a = m.M
		as = cq
		goto m
	}
	if l2 == 0 {
		as = 20275416
		goto m
	}
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, cs, 16907861)
	a = m.M
	as = cr
	goto m
}
func Fn12104(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, b, c, u, g, f, n, h, i, J, K, L, N, v, o, p int32
	var w, O, q, P, Q, R, S, T, U, V, d, x, s, y, W, r int32
	var X, Y, Z, aa, ab, ac, ad, ae, e, z, af, ag, A, B, ah, C int32
	var ai, aj, ak, j, D, t, al, E, am, an, ao, ap, aq, k, F, l int32
	var ar, G int32
	var H, as, at int64
	I = m.G0
	b = I - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 19631682, u)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J != u {
		if h != 0 {
			af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			ag = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ag)
			as = *(*int64)(unsafe.Add(a, uint32(i)))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
			A = af & 8388608
			if n != 0 {
				j = 1
			} else {
				if A == 0 {
					ak = Fn12112(m, b+16, c, g)
					a = m.M
					j = ak
				} else {
					B = 1
					ah = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 19775650, B)
					a = m.M
					if ah != 0 {
						j = B
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
						*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
						C = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(C)
						*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 13
						ai = Fn12112(m, b+16, b+32, 19630584)
						a = m.M
						if ai != 0 {
							j = C
						} else {
							aj = Fn9216(m, b+32, 19630309, 2)
							a = m.M
							j = aj
						}
					}
				}
			}
			if h == 1 {
				l = j
			} else {
				D = j
				t = i + 8
				for {
					al = 0
					*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(al)
					at = *(*int64)(unsafe.Add(a, uint32(t)))
					*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
					E = 1
					if D&E != 0 {
						k = E
					} else {
						if A != 0 {
							*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
							*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
							ao = 1
							*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(ao)
							*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 13
							ap = Fn12112(m, b+16, b+32, 19630584)
							a = m.M
							if ap == 0 {
								aq = Fn9216(m, b+32, 19630309, 2)
								a = m.M
								k = aq
							} else {
								k = 1
							}
						} else {
							am = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 19774836, 2)
							a = m.M
							if am != 0 {
								k = 1
							} else {
								an = Fn12112(m, b+16, c, g)
								a = m.M
								k = an
							}
						}
					}
					F = t + 8
					if F != i+h<<3 {
						D = k
						t = F
						continue
					}
					break
					break
				}
				l = k
			}
		} else {
			l = n
		}
	} else {
		if h != 0 {
			H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
			K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			L = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(L)
			N = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
			*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(N)
			v = K & 8388608
			o = b + 15
			p = b + 14
			if n != 0 {
				d = 1
			} else {
				if v == 0 {
					T = Fn12097(m, p, l1)
					a = m.M
					if T != 0 {
						d = 1
					} else {
						U = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 20089803, 3)
						a = m.M
						if U != 0 {
							d = 1
						} else {
							V = Fn12097(m, o, l1)
							a = m.M
							d = V
						}
					}
				} else {
					w = 1
					O = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 19775650, w)
					a = m.M
					if O != 0 {
						d = w
					} else {
						q = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(q)
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
						*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
						*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
						*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
						*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
						P = Fn12097(m, p, b+32)
						a = m.M
						if P != 0 {
							d = q
						} else {
							Q = Fn9216(m, b+16, 20089803, 3)
							a = m.M
							if Q != 0 {
								d = q
							} else {
								R = Fn12097(m, o, b+32)
								a = m.M
								if R != 0 {
									d = q
								} else {
									S = Fn9216(m, b+16, 19630309, 2)
									a = m.M
									d = S
								}
							}
						}
					}
				}
			}
			if h == 1 {
				l = d
			} else {
				x = d
				s = i + 2
				for {
					y = 0
					*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(y)
					W = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
					*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(W)
					if x&1 == y {
						if v == 0 {
							ab = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 19774836, 2)
							a = m.M
							if ab == 0 {
								ac = Fn12097(m, p, l1)
								a = m.M
								if ac == 0 {
									ad = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 20089803, 3)
									a = m.M
									if ad != 0 {
										e = 1
									} else {
										ae = Fn12097(m, o, l1)
										a = m.M
										e = ae
									}
								} else {
									e = 1
								}
							} else {
								e = 1
							}
						} else {
							r = 1
							*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(r)
							*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
							*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
							*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
							*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
							*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
							*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
							X = Fn12097(m, p, b+32)
							a = m.M
							if X != 0 {
								e = r
							} else {
								Y = Fn9216(m, b+16, 20089803, 3)
								a = m.M
								if Y != 0 {
									e = r
								} else {
									Z = Fn12097(m, o, b+32)
									a = m.M
									if Z != 0 {
										e = r
									} else {
										aa = Fn9216(m, b+16, 19630309, 2)
										a = m.M
										e = aa
									}
								}
							}
						}
					} else {
						e = 1
					}
					z = s + 2
					if z != i+h<<1 {
						x = e
						s = z
						continue
					}
					break
					break
				}
				l = e
			}
		} else {
			l = n
		}
	}
	if l != 0 {
		G = 1
	} else {
		ar = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 19774971, 1)
		a = m.M
		G = ar
	}
	m.G0 = b + 48
	return G
}
func Fn12563(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var ah, c, q, d, r, i, s, t, u, b int32
	var e int64
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K float64
	var L, N, O, P, Q, R, S, T, f, h, U, j, V, g, W, k float64
	var X, l, Y, Z, n, o, p, aa, ab, ac, ad, ae, af, ai, ag, aj float64
	var ak float64
	ah = m.G0
	c = ah - 48
	m.G0 = c
	e = base.I64_reinterpret_f64(l0)
	q = base.I32_wrap_i64(int64(uint64(e) >> 32))
	d = q & 2147483647
	if 1074752122 < uint32(d) {
		goto d
	}
	if q&1048575 == 598523 {
		goto b
	}
	if 1073928572 < uint32(d) {
		goto e
	}
	if e < 0 {
		goto f
	}
	v = base.F64_add(l0, float64(-1.5707963267341256))
	w = float64(-6.077100506506192e-11)
	x = base.F64_add(v, w)
	*(*float64)(unsafe.Add(a, uint32(l1))) = x
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(v, x), w)
	b = 1
a:
	m.G0 = c + 48
	return b
g:
	if uint32(d) < 2146435072 {
		goto h
	}
	aa = base.F64_sub(l0, l0)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aa
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = aa
	b = 0
	goto a
b:
	f = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
	h = base.F64_add(l0, base.F64_mul(f, float64(-1.5707963267341256)))
	U = base.F64_mul(f, float64(6.077100506506192e-11))
	j = base.F64_sub(h, U)
	*(*float64)(unsafe.Add(a, uint32(l1))) = j
	r = int32(uint32(d) >> 20)
	if r-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(j))>>52))&2047 < 17 {
		n = j
		o = h
		p = U
		goto c
	}
	V = base.F64_mul(f, float64(6.077100506303966e-11))
	g = base.F64_sub(h, V)
	W = base.F64_sub(base.F64_mul(f, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(h, g), V))
	k = base.F64_sub(g, W)
	*(*float64)(unsafe.Add(a, uint32(l1))) = k
	if 50 <= r-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(k))>>52))&2047 {
		goto i
	}
	n = k
	o = g
	p = W
c:
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(o, n), p)
	b = base.I32_trunc_sat_f64_s(f)
	goto a
d:
	if 1075594811 < uint32(d) {
		goto j
	}
	if 1075183036 < uint32(d) {
		goto k
	}
	if d == 1074977148 {
		goto b
	}
	if e < 0 {
		goto l
	}
	H = base.F64_add(l0, float64(-4.712388980202377))
	I = float64(-1.8231301519518578e-10)
	J = base.F64_add(H, I)
	*(*float64)(unsafe.Add(a, uint32(l1))) = J
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(H, J), I)
	b = 3
	goto a
e:
	if e < 0 {
		goto m
	}
	B = base.F64_add(l0, float64(-3.1415926534682512))
	C = float64(-1.2154201013012384e-10)
	D = base.F64_add(B, C)
	*(*float64)(unsafe.Add(a, uint32(l1))) = D
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(B, D), C)
	b = 2
	goto a
f:
	y = base.F64_add(l0, float64(1.5707963267341256))
	z = float64(6.077100506506192e-11)
	A = base.F64_add(y, z)
	*(*float64)(unsafe.Add(a, uint32(l1))) = A
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(y, A), z)
	b = -1
	goto a
m:
	E = base.F64_add(l0, float64(3.1415926534682512))
	F = float64(1.2154201013012384e-10)
	G = base.F64_add(E, F)
	*(*float64)(unsafe.Add(a, uint32(l1))) = G
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(E, G), F)
	b = -2
	goto a
j:
	if 1094263290 < uint32(d) {
		goto g
	}
	goto b
k:
	if d == 1075388923 {
		goto b
	}
	if e < 0 {
		goto n
	}
	O = base.F64_add(l0, float64(-6.2831853069365025))
	P = float64(-2.430840202602477e-10)
	Q = base.F64_add(O, P)
	*(*float64)(unsafe.Add(a, uint32(l1))) = Q
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(O, Q), P)
	b = 4
	goto a
l:
	K = base.F64_add(l0, float64(4.712388980202377))
	L = float64(1.8231301519518578e-10)
	N = base.F64_add(K, L)
	*(*float64)(unsafe.Add(a, uint32(l1))) = N
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(K, N), L)
	b = -3
	goto a
n:
	R = base.F64_add(l0, float64(6.2831853069365025))
	S = float64(2.430840202602477e-10)
	T = base.F64_add(R, S)
	*(*float64)(unsafe.Add(a, uint32(l1))) = T
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(R, T), S)
	b = -4
	goto a
i:
	X = base.F64_mul(f, float64(2.0222662487111665e-21))
	l = base.F64_sub(g, X)
	Y = base.F64_sub(base.F64_mul(f, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(g, l), X))
	Z = base.F64_sub(l, Y)
	*(*float64)(unsafe.Add(a, uint32(l1))) = Z
	n = Z
	o = l
	p = Y
	goto c
h:
	ab = base.F64_reinterpret_i64(e&4503599627370495 | 4710765210229538816)
	ac = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(ab))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = ac
	ad = float64(1.6777216e+07)
	ae = base.F64_mul(base.F64_sub(ab, ac), ad)
	af = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(ae))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = af
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_mul(base.F64_sub(ae, af), ad)
	i = c + 32
	s = 4
o:
	t = s + -1
	ai = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_eq(ai, float64(0)) != 0 {
		i = i + -8
		s = t
		goto o
	}
	u = Fn12562(m, c+16, c, int32(uint32(d)>>20)+-1046, t, 1)
	a = m.M
	ag = *(*float64)(unsafe.Add(a, uint32(c)))
	if !(-1 < e) {
		*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(ag)
		aj = *(*float64)(unsafe.Add(a, uint32(c)+8))
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(aj)
		b = 0 - u
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l1))) = ag
	ak = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = ak
	b = u
	goto a
}
