//go:build !arm64 && !amd64

package p28

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p27"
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
	aH = 16812600
	bz = m.G0
	I = bz - 16
	m.G0 = I
	bA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bA == v {
		goto A
	}
	bB = Fn4469(m)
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
	if bd != 19646544 {
		goto I
	}
	ca = Fn3254(m, b, R)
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
	bs = base.B2i32(Y == 19575216)
	if Y == 19575216 {
		goto K
	}
	av = B
L:
	if Y == 19575216 {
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
	bv = base.B2i32(Z == 19575216)
	if Z == 19575216 {
		goto O
	}
	az = o
P:
	if Z == 19575216 {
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
	by = base.B2i32(ac == 19575216)
	if ac == 19575216 {
		goto S
	}
	aE = F
T:
	if ac == 19575216 {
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
	bQ = Fn1228(m, bP)
	a = m.M
	return 0
p:
	l = Fn774(m, aU, 0)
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
	c = Fn776(m, l, bW)
	a = m.M
	if c == 0 {
		h = x
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l6+8)))
	a3 = Fn1701(m, bX, c)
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
	Fn2323(m, c)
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
	Fn2323(m, c)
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
	Fn4467(m, b0, 16791637)
	a = m.M
	an = bZ
r:
	return an
ao:
	e = Fn5197(m, bY, 36)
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
	ba = Fn2579(m, 36)
	a = m.M
	if ba != 0 {
		f = ba
		goto F
	}
	b7 = Fn4493(m)
	a = m.M
	b = b7
	goto G
o:
	d = Fn3264(m, b)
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
	bj = Fn1701(m, ci, d)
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
	Fn2323(m, d)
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
	Fn2323(m, d)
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
	Fn2323(m, T)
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
	if bd == 19610276 {
		cb = Fn1829(m, b, R, 10, 0)
		a = m.M
		S = cb
		goto d
	}
	y = Fn2333(m, R)
	a = m.M
	if y == 0 {
		S = -1
		goto d
	}
	cc = Fn3254(m, b, y)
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
	Fn2323(m, y)
	a = m.M
t:
	S = cc
	goto d
s:
	goto at
as:
	Fn2582(m, b)
	a = m.M
	goto s
ap:
	Fn2582(m, b)
	a = m.M
	goto aq
ar:
	if d != 0 {
		goto au
	}
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ck, 16791637)
	a = m.M
	ar = cj
u:
	return ar
au:
	g = Fn5197(m, l6, 36)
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
	i = Fn5197(m, cl, 36)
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
func Fn166(m *base.Module, l0 int32) int32 {
	a := m.M
	var T, U, k, t, V, W, bn, X, Y, Z, aa, bo, bp, ab, ac, ad int32
	var ae, bq, af, br, bs, bt, D, bu, ag, bv, ah, ai, bw, l, bx, by int32
	var aj, bz, ak, bA, al, am, E, bB, n, u, an, ao, bC, ap, aq, ar int32
	var as, bD, bE, F, at, au, o, v, av, aw, bF, ax, ay, az, aA, bG int32
	var bH, aB, w, bI, bJ, bK, aC, aD, bL, bM, bN, G, bO, aE, bP, aF int32
	var aG, aH, aI, p, H, aJ, q, r, bQ, aK, bR, aL, bS, aM, aN, s int32
	var aO, aP, aQ, bT, bU, bV, I, bW, aR, bX, aS, aT, aU, b, d, x int32
	var bY, bZ, J, b0, K, f, b1, c, aV, aW, e, aX, y, z, b2, A int32
	var b3, b4, b5, b6, aY, b7, b8, aZ, b9, L, a0, B, a1, a2, ca, cb int32
	var a3, C, cc, cd, N, ce, cf, cg, g, ch, O, a4, h, P, Q, a5 int32
	var ci, a6, cj, ck, cl, cm, cn, a7, a8, a9, co, ba, cp, cq, i, cr int32
	var bb, cs, ct, cu, R, cv, cw, cx, cy, bc, cz, cA, cB, S, cC, bd int32
	var cD, be, bf, cE, bg, cF, bh, cG, bi, cH, cI, cJ, cK, bj, cL, bk int32
	var cM, j, cN, bl, bm int32
	_, _, _, _, _, _ = bJ, bZ, b0, b1, cI, cK
	T = l0 + 88
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	if U == 4000 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	if k != 0 {
		goto t
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bp != 0 {
		j = 0
		goto a
	}
	ab = l0 + 8
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = Fn184(m, l0)
	a = m.M
	if ad == 0 {
		goto e
	}
	ae = 0
	bq = Fn68(m, ae, 5, l0, 13)
	a = m.M
	if bq == ae {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	br = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if af != br {
		D = af
		goto u
	}
	bs = Fn64(m, l0)
	a = m.M
	if bs < 0 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = bt
u:
	bu = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(bu+D<<2)))
	bv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bv != 4 {
		ah = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	ah = ag
w:
	ai = ah
x:
	if ai == 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = Fn3888(m, 1, bw)
	a = m.M
	if l == 0 {
		goto y
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l+4)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ad
y:
	if l == 0 {
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if by == 0 {
		j = l
		goto a
	}
z:
	aj = 0
	bz = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = *(*int32)(unsafe.Add(a, uint32(bz+88)))
	if ak == aj {
		al = aj
		goto A
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	al = bA
A:
	if al == 0 {
		j = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
k:
	j = 0
a:
	cN = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	bl = j
	bm = cN
B:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = bm + -1
	return bl
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bo = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bo, 16891482)
	a = m.M
	goto j
t:
	t = m.G0
	V = *(*int32)(unsafe.Add(a, uint32(k+788)))
	W = 8192
	if uint32(V+W) < uint32(t) {
		aa = 0
		goto C
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if bn != 0 {
		Y = 1
		Z = V
		goto D
	}
	Fn4007(m, k)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(k+788)))
	Y = base.B2i32(uint32(t) <= uint32(X+W))
	Z = X
D:
	aa = Y & base.B2i32(uint32(Z+-16384) <= uint32(t))
C:
	m.G0 = t
	if aa == 0 {
		goto j
	}
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	am = l0 + 88
	E = *(*int32)(unsafe.Add(a, uint32(am)))
	bB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bB != 0 {
		bl = 0
		bm = E
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = E + 1
	if E == 4000 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	if n != 0 {
		goto E
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ai = 0
	goto x
m:
	bE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bE != 0 {
		goto f
	}
	F = Fn184(m, l0)
	a = m.M
	if F == 0 {
		goto f
	}
	at = l0 + 88
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = au + 1
	if au == 4000 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	if o != 0 {
		goto F
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bD = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bD, 16891482)
	a = m.M
	goto m
E:
	u = m.G0
	an = *(*int32)(unsafe.Add(a, uint32(n+788)))
	ao = 8192
	if uint32(an+ao) < uint32(u) {
		as = 0
		goto G
	}
	bC = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if bC != 0 {
		aq = 1
		ar = an
		goto H
	}
	Fn4007(m, n)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(n+788)))
	aq = base.B2i32(uint32(u) <= uint32(ap+ao))
	ar = ap
H:
	as = aq & base.B2i32(uint32(ar+-16384) <= uint32(u))
G:
	m.G0 = u
	if as == 0 {
		goto m
	}
	goto l
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ac
	goto k
f:
	bk = l0 + 88
	cM = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = cM + -1
	goto c
o:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bH != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = Fn2579(m, 4)
	a = m.M
	if w != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bI = *(*int32)(unsafe.Add(a, _consts[4]))
	bJ = Fn1228(m, bI)
	a = m.M
b:
	bj = l0 + 88
	cL = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cL + -1
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bG = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bG, 16891482)
	a = m.M
	goto o
F:
	v = m.G0
	av = *(*int32)(unsafe.Add(a, uint32(o+788)))
	aw = 8192
	if uint32(av+aw) < uint32(v) {
		aA = 0
		goto J
	}
	bF = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if bF != 0 {
		ay = 1
		az = av
		goto K
	}
	Fn4007(m, o)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(o+788)))
	ay = base.B2i32(uint32(v) <= uint32(ax+aw))
	az = ax
K:
	aA = ay & base.B2i32(uint32(az+-16384) <= uint32(v))
J:
	m.G0 = v
	if aA == 0 {
		goto o
	}
	goto n
I:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bK != 0 {
		goto b
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aD != bL {
		G = aD
		goto L
	}
	bM = Fn64(m, l0)
	a = m.M
	if bM < 0 {
		goto M
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = bN
L:
	bO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(bO+G<<2)))
	bP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bP != 13 {
		aF = 0
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + 1
	aF = aE
N:
	aG = aF
O:
	if aG == 0 {
		b = aC
		d = w
		x = aB
		goto d
	}
	aH = Fn184(m, l0)
	a = m.M
	if aH == 0 {
		b = aC
		d = w
		x = aB
		goto d
	}
	aI = 1
	p = w
	H = 0
	aJ = aH
	q = aI
	r = aI
P:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bQ == 0 {
		goto p
	}
	aK = 0
	bR = *(*int32)(unsafe.Add(a, _consts[4]))
	aL = *(*int32)(unsafe.Add(a, uint32(bR+88)))
	if aL == aK {
		aM = aK
		goto Q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	aM = bS
Q:
	if aM == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2582(m, p)
	a = m.M
	goto b
R:
	Fn2582(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cJ = *(*int32)(unsafe.Add(a, _consts[4]))
	cK = Fn1228(m, cJ)
	a = m.M
	goto b
S:
	Fn2582(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cH = *(*int32)(unsafe.Add(a, _consts[4]))
	cI = Fn1228(m, cH)
	a = m.M
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
	bY = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto T
	}
	bZ = Fn4493(m)
	a = m.M
	c = 0
g:
	if c == 0 {
		goto R
	}
	if b < 1 {
		goto q
	}
	aV = b & 3
	if uint32(b) < 4 {
		a0 = 0
		goto U
	}
	aW = 0
	e = aW
	aX = aW
V:
	y = 4
	z = c + y
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	A = d + e
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b2+e))) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	b5 = *(*int32)(unsafe.Add(a, uint32(A+y)))
	*(*int32)(unsafe.Add(a, uint32(b4+e+y))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(z)))
	aY = 8
	b7 = *(*int32)(unsafe.Add(a, uint32(A+aY)))
	*(*int32)(unsafe.Add(a, uint32(b6+e+aY))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	aZ = 12
	b9 = *(*int32)(unsafe.Add(a, uint32(A+aZ)))
	*(*int32)(unsafe.Add(a, uint32(b8+e+aZ))) = b9
	L = aX + y
	if b&2147483644 != L {
		e = e + 16
		aX = L
		goto V
	}
	if aV == 0 {
		goto q
	}
	a0 = L
U:
	B = a0 << 2
	a1 = aV
W:
	a2 = 4
	ca = *(*int32)(unsafe.Add(a, uint32(c+a2)))
	cb = *(*int32)(unsafe.Add(a, uint32(d+B)))
	*(*int32)(unsafe.Add(a, uint32(ca+B))) = cb
	a3 = a1 + -1
	if a3 != 0 {
		B = B + a2
		a1 = a3
		goto W
	}
q:
	Fn2582(m, d)
	a = m.M
	C = l0 + 88
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = cc + -1
	if c != 0 {
		goto X
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	N = Fn3888(m, 1, cd)
	a = m.M
	if N != 0 {
		goto Y
	}
	i = 0
h:
	cr = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = cr + -1
	if i == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cs = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bb != cs {
		R = bb
		goto Z
	}
	ct = Fn64(m, l0)
	a = m.M
	if ct < 0 {
		goto aa
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = cu
Z:
	cv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+R<<2)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if cx != 13 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = R + 1
r:
	cy = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cy != 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cz = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bc != cz {
		S = bc
		goto ab
	}
	cA = Fn64(m, l0)
	a = m.M
	if cA < 0 {
		goto ac
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = cB
ab:
	cC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(cC+S<<2)))
	cD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if cD != 4 {
		be = 0
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = S + 1
	be = bd
ad:
	bf = be
ae:
	if bf == 0 {
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cE == 0 {
		j = i
		goto a
	}
	bg = 0
	cF = *(*int32)(unsafe.Add(a, _consts[4]))
	bh = *(*int32)(unsafe.Add(a, uint32(cF+88)))
	if bh == bg {
		bi = bg
		goto af
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	bi = cG
af:
	if bi == 0 {
		j = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto k
M:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aG = 0
	goto O
ag:
	b = q
	d = s
	x = aP
	goto d
p:
	if q+-1 != r {
		s = p
		aO = r
		goto ah
	}
	aN = Fn2581(m, p, r<<3)
	a = m.M
	if aN == 0 {
		goto S
	}
	s = aN
	aO = r << 1
ah:
	*(*int32)(unsafe.Add(a, uint32(s+H))) = aJ
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bT = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aQ != bT {
		I = aQ
		goto ai
	}
	bU = Fn64(m, l0)
	a = m.M
	if bU < 0 {
		goto aj
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = bV
ai:
	bW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(bW+I<<2)))
	bX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if bX != 13 {
		aS = 0
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = I + 1
	aS = aR
ak:
	aT = aS
al:
	if aT == 0 {
		b = q
		d = s
		x = aP
		goto d
	}
	aU = Fn184(m, l0)
	a = m.M
	if aU != 0 {
		p = s
		H = H + 4
		aJ = aU
		q = q + 1
		r = aO
		goto P
	}
	goto ag
aj:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aT = 0
	goto al
T:
	if b != 0 {
		goto am
	}
	J = 0
an:
	if !(uint32(J) < 4294967284) {
		b0 = Fn4493(m)
		a = m.M
		c = 0
		goto g
	}
	K = J + 12
	f = Fn5197(m, bY, K)
	a = m.M
	if f != 0 {
		goto ao
	}
	b1 = Fn4493(m)
	a = m.M
	c = 0
	goto g
am:
	J = b<<2 + -4
	goto an
ao:
	if K == 0 {
		goto ap
	}
	base.MemoryFill(m, f, int32(0), K)
ap:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	c = f
	goto g
X:
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	cg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn3888(m, cf+1, cg)
	a = m.M
	if g != 0 {
		goto aq
	}
	i = 0
	goto h
Y:
	ce = *(*int32)(unsafe.Add(a, uint32(N+4)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = F
	i = N
	goto h
aq:
	ch = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = F
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if O < 2 {
		goto s
	}
	if O == 2 {
		a8 = 1
		goto ar
	}
	a4 = O + -1
	h = 4
	P = 0
as:
	Q = 4
	a5 = g + Q
	ci = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = c + Q
	cj = *(*int32)(unsafe.Add(a, uint32(a6)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(ci+h))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(a5)))
	cm = *(*int32)(unsafe.Add(a, uint32(a6)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+h)))
	*(*int32)(unsafe.Add(a, uint32(cl+h+Q))) = cn
	a7 = P + 2
	if a4&-2 != a7 {
		h = h + 8
		P = a7
		goto as
	}
	if a4&1 == 0 {
		goto s
	}
	a8 = P + 3
ar:
	a9 = 4
	co = *(*int32)(unsafe.Add(a, uint32(g+a9)))
	ba = a8 << 2
	cp = *(*int32)(unsafe.Add(a, uint32(c+a9)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+ba+-4)))
	*(*int32)(unsafe.Add(a, uint32(co+ba))) = cq
s:
	i = g
	goto h
aa:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto r
ac:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bf = 0
	goto ae
}
func Fn456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bi, n, bj, bk, bl, bm, ag, bn, ah, bo, ai, o, aj, R, bp, bq int32
	var br, bs, b, ak, al, i, bt, v, am, an, w, bu, x, ao, ap, y int32
	var bv, z, aq, ar, as, A, bw, at, j, c, d, bx, J, S, by, au int32
	var av, aw, T, U, K, p, q, L, ax, bz, ay, az, aA, bA, aB, V int32
	var aC, bB, aD, aE, aF, aG, bC, aH, bD, bE, bF, bG, r, aI, bH, W int32
	var bI, bJ, aJ, bK, bL, aK, aL, aM, bM, B, bN, h, N, bO, bP, bQ int32
	var bR, bS, bT, aN, aO, aP, aQ, C, aR, bU, aS, bV, X, aT, aU, aV int32
	var Y, bW, bX, bY, bZ, e, aW, aX, k, b0, D, aY, aZ, E, b1, F int32
	var a0, a1, G, b2, H, a2, a3, a4, I, b3, a5, l, f, g, b4, O int32
	var Z, b5, a6, a7, a8, aa, ab, P, s, t, Q, a9, b6, ba, bb, bc int32
	var b7, bd, ac, be, b8, b9, ca, cb, cc, cd, ce, cf, cg, bf, ch, ad int32
	var ci, cj, bg, ck, ae, cl, bh, af, u, cm, cn, co, cp int32
	_ = bT
	bi = m.G0
	n = bi - 32
	m.G0 = n
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if bj != 0 {
		goto d
	}
	switch l1 + -97 {
	case 0:
		goto r
	default:
	case 4:
		goto s
	case 5:
		goto t
	case 8:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	}
e:
	if 127 < l1 {
		u = 1
		goto f
	}
	if uint32(l1&-33+-65) < 26 {
		goto m
	}
	if l1 == 95 {
		goto m
	}
	if 9 < uint32(l1+-48) {
		u = 1
		goto f
	}
m:
	bf = l0 + 4
	ch = *(*int32)(unsafe.Add(a, uint32(bf)))
	ad = ch + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ad
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(ad) < uint32(ci) {
		goto x
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cj != l1&255 {
		goto y
	}
	bg = l0 + 476
	ck = *(*int32)(unsafe.Add(a, uint32(bg)))
	ae = -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ck + ae
	*(*int32)(unsafe.Add(a, uint32(n))) = l2
	cl = m.G0
	bh = 16
	af = cl - bh
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = n
	Fn485(m, l0, 16870030, ae, ae, n)
	a = m.M
	m.G0 = af + bh
	u = 0
f:
	m.G0 = n + 32
	return u
y:
	co = *(*int32)(unsafe.Add(a, _consts[8]))
	cp = Fn9480(m, co)
	a = m.M
	Fn5228(m, cp, 1, 16849211, 16842733, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cm = *(*int32)(unsafe.Add(a, _consts[8]))
	cn = Fn9480(m, cm)
	a = m.M
	Fn5228(m, cn, 1, 16849211, 16846863, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cf = *(*int32)(unsafe.Add(a, _consts[8]))
	cg = Fn9480(m, cf)
	a = m.M
	Fn5228(m, cg, 1, 16849211, 16842733, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cd = *(*int32)(unsafe.Add(a, _consts[8]))
	ce = Fn9480(m, cd)
	a = m.M
	Fn5228(m, ce, 1, 16849211, 16846863, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cb = *(*int32)(unsafe.Add(a, _consts[8]))
	cc = Fn9480(m, cb)
	a = m.M
	Fn5228(m, cc, 1, 16849211, 16842733, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	b9 = *(*int32)(unsafe.Add(a, _consts[8]))
	ca = Fn9480(m, b9)
	a = m.M
	Fn5228(m, ca, 1, 16849211, 16846863, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	u = 1
	goto f
c:
	if r == 0 {
		goto e
	}
	if l1 == -1 {
		goto D
	}
	aI = l0 + 4
	bH = *(*int32)(unsafe.Add(a, uint32(aI)))
	W = bH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = W
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(W) < uint32(bI) {
		goto A
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bJ != l1&255 {
		goto z
	}
	aJ = l0 + 476
	bK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bK + -1
D:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = l2
	bL = 0
	aK = *(*int32)(unsafe.Add(a, _consts[9]))
	aL = 16
	aM = n + aL
	bM = m.G0
	B = bM - aL
	m.G0 = B
	bN = *(*int32)(unsafe.Add(a, uint32(l0+2752)))
	if bN != 0 {
		goto E
	}
	C = 0
i:
	m.G0 = B + 16
	if C != 0 {
		u = bL
		goto f
	}
	aR = l0 + 8
	bU = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = l0 + 4
	bV = *(*int32)(unsafe.Add(a, uint32(aS)))
	X = bV
	aT = bU
F:
	if X == aT {
		goto G
	}
	aU = l0 + 476
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if uint32(aV) < 2147483647 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 29
	goto d
v:
	bG = Fn459(m, l0, 16787358)
	a = m.M
	r = bG
	goto c
w:
	bF = Fn459(m, l0, 16848548)
	a = m.M
	r = bF
	goto c
u:
	ag = l0 + 8
	bn = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = l0 + 4
	bo = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bn
	o = bo
I:
	if o == ai {
		goto J
	}
	aj = l0 + 476
	R = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(R) < 2147483647 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 29
	goto e
t:
	bm = Fn459(m, l0, 16840240)
	a = m.M
	r = bm
	goto c
s:
	bl = Fn459(m, l0, 16891684)
	a = m.M
	r = bl
	goto c
r:
	bk = Fn459(m, l0, 16921770)
	a = m.M
	r = bk
	goto c
K:
	aD = l0 + 4
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = o + aE
	*(*int32)(unsafe.Add(a, uint32(aj))) = R + aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aG = (aF + -102) & 255
	if 13 < uint32(aG) {
		aH = 0
		goto L
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[10]))))
	aH = bC
L:
	*(*int32)(unsafe.Add(a, uint32(aD))) = o
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(o) < uint32(bD) {
		goto C
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bE != aF&255 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+476))) = R
	r = aH
	goto c
M:
	aA = 0
	bA = m.G0
	aB = 16
	V = bA - aB
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aA
	aC = -1
	Fn485(m, l0, 16816814, aC, aC, aA)
	a = m.M
	m.G0 = V + aB
	bB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = bB
	goto e
J:
	bp = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if bp != 10 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	br = m.T0[bq].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if br == 0 {
		bs = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = bs
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = b
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(ag)))
	i = al - b
	if b&3 == ak {
		goto n
	}
	if i == 0 {
		goto n
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bt != 0 {
		goto N
	}
	p = b
	q = i
g:
	L = p
	ax = q
O:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bz != 0 {
		goto P
	}
	az = L
Q:
	if az == 0 {
		ai = al
		o = b
		goto I
	}
	goto M
k:
	az = 0
	goto Q
a:
	if j == 0 {
		goto k
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bx == 0 {
		U = c
		K = d
		goto o
	}
	if uint32(d) < 4 {
		U = c
		K = d
		goto o
	}
	J = c
	S = d
R:
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	au = by ^ 0
	av = -2139062144
	if (16843008-au|au)&av != av {
		p = J
		q = S
		goto g
	}
	aw = J + 4
	T = S + -4
	if 3 < uint32(T) {
		J = aw
		S = T
		goto R
	}
	U = aw
	K = T
o:
	if K == 0 {
		goto k
	}
	p = U
	q = K
	goto g
n:
	j = base.B2i32(i != ak)
	c = b
	d = i
	goto a
N:
	v = i + -1
	am = 0
	an = base.B2i32(v != am)
	w = b + 1
	if w&3 == am {
		j = an
		c = w
		d = v
		goto a
	}
	if v == 0 {
		j = an
		c = w
		d = v
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bu == 0 {
		p = w
		q = v
		goto g
	}
	x = i + -2
	ao = 0
	ap = base.B2i32(x != ao)
	y = b + 2
	if y&3 == ao {
		j = ap
		c = y
		d = x
		goto a
	}
	if x == 0 {
		j = ap
		c = y
		d = x
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bv == 0 {
		p = y
		q = x
		goto g
	}
	z = i + -3
	aq = 0
	ar = base.B2i32(z != aq)
	as = 3
	A = b + as
	if A&as == aq {
		j = ar
		c = A
		d = z
		goto a
	}
	if z == 0 {
		j = ar
		c = A
		d = z
		goto a
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bw == 0 {
		p = A
		q = z
		goto g
	}
	at = i + -4
	j = base.B2i32(at != 0)
	c = b + 4
	d = at
	goto a
P:
	ay = ax + -1
	if ay != 0 {
		L = L + 1
		ax = ay
		goto O
	}
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aM
	h = Fn3324(m, 16870030, aM)
	a = m.M
	if h == 0 {
		goto l
	}
	N = 0
	bO = *(*int32)(unsafe.Add(a, uint32(l0+2284)))
	bP = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+2288)))
	bR = Fn3703(m, aK, h, bO, bP, bQ, N)
	a = m.M
	if -1 < bR {
		goto S
	}
	bS = Fn4474(m, aK)
	a = m.M
	if bS == 0 {
		goto T
	}
	Fn4479(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	bT = Fn484(m, l0, 16947241, B)
	a = m.M
T:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto l
	}
	Fn2323(m, h)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 17
	C = -1
	goto i
S:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		C = N
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		C = N
		goto i
	}
	Fn2323(m, h)
	a = m.M
	C = N
	goto i
U:
	bc = 0
	b7 = m.G0
	bd = 16
	ac = b7 - bd
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bc
	be = -1
	Fn485(m, l0, 16816814, be, be, bc)
	a = m.M
	m.G0 = ac + bd
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = b8
	goto d
G:
	bW = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if bW != 10 {
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	bY = m.T0[bX].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if bY != 0 {
		goto V
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = bZ
	goto d
H:
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = X + Y
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV + Y
	u = Y
	goto f
V:
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = e
	aW = 0
	aX = *(*int32)(unsafe.Add(a, uint32(aR)))
	k = aX - e
	if e&3 == aW {
		goto p
	}
	if k == 0 {
		goto p
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if b0 != 0 {
		goto W
	}
	s = e
	t = k
h:
	Q = s
	a9 = t
X:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if b6 != 0 {
		goto Y
	}
	bb = Q
Z:
	if bb == 0 {
		X = e
		aT = aX
		goto F
	}
	goto U
j:
	bb = 0
	goto Z
b:
	if l == 0 {
		goto j
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if b4 == 0 {
		ab = f
		P = g
		goto q
	}
	if uint32(g) < 4 {
		ab = f
		P = g
		goto q
	}
	O = f
	Z = g
aa:
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	a6 = b5 ^ 0
	a7 = -2139062144
	if (16843008-a6|a6)&a7 != a7 {
		s = O
		t = Z
		goto h
	}
	a8 = O + 4
	aa = Z + -4
	if 3 < uint32(aa) {
		O = a8
		Z = aa
		goto aa
	}
	ab = a8
	P = aa
q:
	if P == 0 {
		goto j
	}
	s = ab
	t = P
	goto h
p:
	l = base.B2i32(k != aW)
	f = e
	g = k
	goto b
W:
	D = k + -1
	aY = 0
	aZ = base.B2i32(D != aY)
	E = e + 1
	if E&3 == aY {
		l = aZ
		f = E
		g = D
		goto b
	}
	if D == 0 {
		l = aZ
		f = E
		g = D
		goto b
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if b1 == 0 {
		s = E
		t = D
		goto h
	}
	F = k + -2
	a0 = 0
	a1 = base.B2i32(F != a0)
	G = e + 2
	if G&3 == a0 {
		l = a1
		f = G
		g = F
		goto b
	}
	if F == 0 {
		l = a1
		f = G
		g = F
		goto b
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if b2 == 0 {
		s = G
		t = F
		goto h
	}
	H = k + -3
	a2 = 0
	a3 = base.B2i32(H != a2)
	a4 = 3
	I = e + a4
	if I&a4 == a2 {
		l = a3
		f = I
		g = H
		goto b
	}
	if H == 0 {
		l = a3
		f = I
		g = H
		goto b
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if b3 == 0 {
		s = I
		t = H
		goto h
	}
	a5 = k + -4
	l = base.B2i32(a5 != 0)
	f = e + 4
	g = a5
	goto b
Y:
	ba = a9 + -1
	if ba != 0 {
		Q = Q + 1
		a9 = ba
		goto X
	}
	goto j
	goto j
}
func Fn1075(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[11])) = bR
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if w == 19579228 {
		goto B
	}
	as = 19579228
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
	if C == 19579228 {
		goto G
	}
	ay = 19579228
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
	*(*int32)(unsafe.Add(a, _consts[11])) = 18
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bc
d:
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[11]))
	if b6 != 18 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, b7, 16851257)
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
	if S == 19579228 {
		goto n
	}
	aT = 19579228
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
	k = 19620436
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
	if I == 19603868 {
		goto Z
	}
	aF = 19603868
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
	*(*int32)(unsafe.Add(a, _consts[11])) = 18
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
	bC = Fn1841(m, aN)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(aL))) = bC
	P = 0
	if base.F64_ne(bC, float64(-1)) != 0 {
		R = P
		goto v
	}
	bY = Fn4469(m)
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
	aO = 19620436
	aP = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < aP {
		Q = aO
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = aP + 1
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
	if Y == 19603868 {
		goto aJ
	}
	aZ = 19603868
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
	bN = Fn1841(m, a7)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(a5))) = bN
	ae = 0
	if base.F64_ne(bN, float64(-1)) != 0 {
		ag = ae
		goto z
	}
	b4 = Fn4469(m)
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
	a8 = 19620436
	a9 = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < a9 {
		af = a8
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = a9 + 1
	af = a8
	goto j
aP:
	*(*int32)(unsafe.Add(a, _consts[11])) = 18
	bP = bO
	bQ = float64(0)
	goto aQ
R:
	cp = *(*float64)(unsafe.Add(a, uint32(b)+56))
	cq = *(*float64)(unsafe.Add(a, uint32(b)+48))
	b8 = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	if ah == b8 {
		goto aY
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14]))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15]))) = ca + -1
	j = ah
A:
	Fn2386(m, j)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j+16))) = cp
	*(*float64)(unsafe.Add(a, uint32(j+8))) = cq
	k = j
	goto b
aY:
	s = Fn2589(m, 24)
	a = m.M
	if s == 0 {
		cb = *(*int32)(unsafe.Add(a, _consts[4]))
		cc = Fn1228(m, cb)
		a = m.M
		k = cc
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 19579228
	bb = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < bb {
		j = s
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = bb + 1
	j = s
	goto A
}
func Fn1444(m *base.Module) int32 {
	a := m.M
	var q, ay, d, az, x, aA, aB, aC, aD, aE, r, i, aF, y, aG, aH int32
	var aI, aJ, aK, s, z, e, A, b, aL, j, t, aM, aN, k, B, aO int32
	var C, D, E, F, f, G, H, I, J, K, L, N, O, P, aP, l int32
	var u, aQ, aR, n, Q, aS, R, S, T, U, g, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, aT, o, v, aU int32
	var aV, p, aW, am, h, w, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, c int32
	_, _ = aE, aK
	q = 19926612
	ay = m.G0
	d = ay - 32
	m.G0 = d
	az = Fn2836(m, q)
	a = m.M
	x = Fn1956(m, az, 19716948)
	a = m.M
	if x != 0 {
		goto g
	}
	aA = Fn4469(m)
	a = m.M
	if aA != 0 {
		b = 0
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(d))) = 19716948
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aB
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[18]))
	aE = Fn4454(m, aD, 16834592, d)
	a = m.M
	b = aC
b:
	m.G0 = d + 32
	if b == 0 {
		return 0
	}
	aL = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	if t == aL {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19]))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21]))) = aN + -1
	f = t
c:
	Fn2386(m, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f+8))) = 9218868437227405311
	G = f
i:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = G
	I = Fn1784(m, 1024)
	a = m.M
	if I != 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = H
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = H
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
g:
	r = 0
	i = Fn1792(m, x)
	a = m.M
	if i < r {
		b = r
		goto b
	}
	aF = Fn2836(m, q)
	a = m.M
	y = Fn1956(m, aF, 19716980)
	a = m.M
	if y != 0 {
		goto k
	}
	aG = Fn4469(m)
	a = m.M
	if aG != 0 {
		b = r
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 19716980
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aH
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[18]))
	aK = Fn4454(m, aJ, 16834592, d+16)
	a = m.M
	b = aI
	goto b
k:
	s = 0
	z = Fn1792(m, y)
	a = m.M
	if z < s {
		b = s
		goto b
	}
	e = Fn4590(m, q, i)
	a = m.M
	if e == 0 {
		b = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+8))) = z
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	if i == 0 {
		goto d
	}
	A = i << 2
	if A == 0 {
		goto d
	}
	base.MemoryFill(m, e+16, int32(0), A)
d:
	b = e
	goto b
a:
	return c
h:
	k = Fn2589(m, 16)
	a = m.M
	if k == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19603868
	B = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < B {
		f = k
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = B + 1
	f = k
	goto c
l:
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	C = Fn1228(m, aO)
	a = m.M
	if C != 0 {
		G = C
		goto i
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = D
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = D
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = I
	L = Fn1784(m, 308)
	a = m.M
	if L != 0 {
		goto m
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
	Fn2323(m, b)
	a = m.M
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = L
	aP = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19])))
	if u == aP {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19]))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21]))) = aR + -1
	g = u
e:
	Fn2386(m, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g+8))) = 4503599627370496
	V = g
o:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = V
	W = Fn1784(m, -1021)
	a = m.M
	if W != 0 {
		goto p
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		c = X
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		c = X
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
n:
	n = Fn2589(m, 16)
	a = m.M
	if n == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 19603868
	Q = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < Q {
		g = n
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = Q + 1
	g = n
	goto e
q:
	aS = *(*int32)(unsafe.Add(a, _consts[4]))
	R = Fn1228(m, aS)
	a = m.M
	if R != 0 {
		V = R
		goto o
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		c = S
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		c = S
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = W
	aa = Fn1784(m, -307)
	a = m.M
	if aa != 0 {
		goto r
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		c = ab
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		c = ab
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = aa
	ae = Fn1784(m, 15)
	a = m.M
	if ae != 0 {
		goto s
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		c = af
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		c = af
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = ae
	ai = Fn1784(m, 53)
	a = m.M
	if ai != 0 {
		goto t
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		c = aj
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al != 0 {
		c = aj
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = ai
	aT = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	if v == aT {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19]))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21]))) = aV + -1
	h = v
f:
	Fn2386(m, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h+8))) = float64(2.220446049250313e-16)
	w = h
v:
	if w != 0 {
		goto w
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		c = an
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		c = an
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	aq = Fn1784(m, 2)
	a = m.M
	if aq != 0 {
		goto x
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		c = ar
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		c = ar
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
u:
	p = Fn2589(m, 16)
	a = m.M
	if p == 0 {
		aW = Fn4493(m)
		a = m.M
		w = aW
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 19603868
	am = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < am {
		h = p
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = am + 1
	h = p
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = aq
	au = Fn1784(m, 1)
	a = m.M
	if au != 0 {
		goto y
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aw {
		c = av
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	if ax != 0 {
		c = av
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
y:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = au
	c = b
	goto a
}
func Fn1855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		bb = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, bb, 16851257)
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
	if be != 19610276 {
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
	*(*int32)(unsafe.Add(a, uint32(l2))) = 19674560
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
	bo = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, bo, 16845704)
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
	ah = ag<<4 + 19674560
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
	bh = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, bh, 16845704)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23])))
	if v == bj {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23]))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24]))) = bl + -1
	Fn2386(m, v)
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
	n = Fn2589(m, aj<<2+12)
	a = m.M
	if n == 0 {
		bm = Fn4493(m)
		a = m.M
		f = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 19610276
	ak = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < ak {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = ak + 1
D:
	Fn2386(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 1
	N = n
	goto A
B:
	aj = b
	goto C
e:
	bN = Fn1803(m, q)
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
	Fn2323(m, q)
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
	Fn2323(m, K)
	a = m.M
	d = aa
	goto a
u:
	aA = Fn1852(m, l0, l1, l3)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(l3)))
	bw = Fn1803(m, bv)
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
	aw = Fn1784(m, base.I32_wrap_i64(a3))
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
	Fn2323(m, c)
	a = m.M
	return -1
v:
	bp = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto o
	}
	bq = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[23])))
	if y == bq {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[23]))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24]))) = bs + -1
	Fn2386(m, y)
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
	o = Fn2589(m, an<<2+12)
	a = m.M
	if o == 0 {
		bt = Fn4493(m)
		a = m.M
		c = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 19610276
	ao = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = ao + 1
Q:
	Fn2386(m, o)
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
	j = base.I32_wrap_i64(h)<<4 + 19674560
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
	Fn2323(m, e)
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
	Fn2323(m, F)
	a = m.M
	return -1
R:
	if uint64(h+-1073741824) < 18446744071562067969 {
		goto S
	}
	bB = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[23])))
	if C == bB {
		goto T
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[23]))) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[24]))) = bD + -1
	Fn2386(m, C)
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
	E = Fn1781(m, U)
	a = m.M
	if E != 0 {
		goto X
	}
	j = 0
	goto b
T:
	p = Fn2589(m, 16)
	a = m.M
	if p == 0 {
		bE = Fn4493(m)
		a = m.M
		j = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 19610276
	aE = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < aE {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = aE + 1
Y:
	Fn2386(m, p)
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
	k = base.I32_wrap_i64(i)<<4 + 19674560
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
	Fn2323(m, g)
	a = m.M
	goto l
aa:
	if uint64(i+-1073741824) < 18446744071562067969 {
		goto ab
	}
	bI = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[23])))
	if H == bI {
		goto ac
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[23]))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[24]))) = bK + -1
	Fn2386(m, H)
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
	J = Fn1781(m, Y)
	a = m.M
	if J != 0 {
		goto ag
	}
	k = 0
	goto c
ac:
	r = Fn2589(m, 16)
	a = m.M
	if r == 0 {
		bL = Fn4493(m)
		a = m.M
		k = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 19610276
	aO = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < aO {
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = aO + 1
ah:
	Fn2386(m, r)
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
func Fn1895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aS, i, L, N, O, P, aT, j, A, k, B, e, C, b, D, aU int32
	var Q, R, o, l, S, T, U, V, W, X, aV, Y, Z, aW, aX, d int32
	var aY, aZ, aa, E, a0, a1, a2, ab, ac, F, c, ad, ae, af, G, H int32
	var ag, a3, ah, ai, a4, a5, aj, ak, a6, I, al, am, a7, a8, f, an int32
	var ao, ap, aq, a9, g, p, q, h, ar, as, at, au, r, av, s, ba int32
	var aw, bb, t, ax, u, ay, az, aA, v, bc, bd, aB, aC, w, aD, J int32
	var x, aE, aF, aG, be, bf, aH, y, z, aI, aJ, aK, aL, aM, aN, K int32
	var aO, aP, aQ, aR, n int32
	aS = m.G0
	i = aS - 16
	m.G0 = i
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < L {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + 1
v:
	N = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = N + 1
w:
	O = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = O + 1
x:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < P {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = P + 1
y:
	aT = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aT&3 != 1 {
		goto z
	}
	g = l0
	p = l1
	q = 19674560
	h = 19674576
A:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto d
	}
	Fn2323(m, q)
	a = m.M
d:
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto e
	}
	Fn2323(m, p)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, _consts[28]))
	av = g + 8
	s = *(*int32)(unsafe.Add(a, uint32(av)))
	if 15 < uint32(r|s) {
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, _consts[29]))
	aw = 3
	bb = *(*int32)(unsafe.Add(a, uint32(g+12)))
	J = ba*(r&aw+-1) + bb*(1-s&aw)
f:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if J == 0 {
		goto C
	}
	if 1073741823 < x {
		goto g
	}
	aE = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto g
	}
	Fn2323(m, g)
	a = m.M
g:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto h
	}
	Fn2323(m, h)
	a = m.M
h:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bf, 16801800)
	a = m.M
	n = be
a:
	m.G0 = i + 16
	return n
i:
	Fn2323(m, aQ)
	a = m.M
	n = aR
	goto a
j:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto k
	}
	Fn2323(m, z)
	a = m.M
k:
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	if aL != 0 {
		goto l
	}
	Fn2323(m, b)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto m
	}
	Fn2323(m, e)
	a = m.M
m:
	K = 0
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		n = K
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		n = K
		goto a
	}
	aQ = y
	aR = K
	goto i
n:
	y = o
	z = k
	goto j
z:
	A = l0
	B = l1
	C = 19674560
	D = 19674576
	j = A
	k = B
	e = C
	b = D
D:
	aU = Fn1893(m, j, k, i+12, i+8)
	a = m.M
	if aU == -1 {
		y = k
		z = j
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto o
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto o
	}
	Fn2323(m, j)
	a = m.M
o:
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	S = 8
	T = e + S
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = l + S
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 15 < uint32(U|W) {
		goto E
	}
	X = 12
	aV = *(*int32)(unsafe.Add(a, uint32(e+X)))
	Y = 1
	Z = 3
	aW = *(*int32)(unsafe.Add(a, uint32(l+X)))
	aX = Fn1835(m, base.I64_extend_i32_s(aV*(Y-U&Z))*base.I64_extend_i32_s(aW*(Y-W&Z)))
	a = m.M
	c = aX
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto q
	}
	Fn2323(m, l)
	a = m.M
q:
	if c == 0 {
		goto n
	}
	af = 8
	G = *(*int32)(unsafe.Add(a, uint32(c+af)))
	H = *(*int32)(unsafe.Add(a, uint32(b+af)))
	if 15 < uint32(G|H) {
		goto F
	}
	ag = 12
	a3 = *(*int32)(unsafe.Add(a, uint32(b+ag)))
	ah = 1
	ai = 3
	a4 = *(*int32)(unsafe.Add(a, uint32(c+ag)))
	a5 = Fn1835(m, base.I64_extend_i32_s(a3*(ah-H&ai))-base.I64_extend_i32_s(a4*(ah-G&ai)))
	a = m.M
	f = a5
b:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto r
	}
	Fn2323(m, c)
	a = m.M
r:
	if f == 0 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq != 0 {
		goto s
	}
	Fn2323(m, b)
	a = m.M
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if a9&3 != 1 {
		A = k
		B = o
		C = f
		D = e
		j = A
		k = B
		e = C
		b = D
		goto D
	}
	g = k
	p = o
	q = f
	h = e
	goto A
E:
	d = Fn1909(m, l, e)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	aZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if (aY^aZ)&3 == 0 {
		F = d
		goto c
	}
	if d == 0 {
		F = d
		goto c
	}
	aa = d + 8
	E = *(*int32)(unsafe.Add(a, uint32(aa)))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0 != 1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = 2 - E&3 | E&-8
	c = d
	goto p
c:
	c = F
	goto p
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	a2 = Fn1835(m, 0-base.I64_extend_i32_s(a1*(1-E&3)))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto t
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto t
	}
	Fn2323(m, d)
	a = m.M
t:
	F = a2
	goto c
F:
	aj = 3
	ak = G & aj
	if H&aj != 2 {
		goto H
	}
	if ak != 2 {
		goto I
	}
	a6 = Fn1857(m, c, b)
	a = m.M
	f = a6
	goto b
H:
	if ak != 2 {
		goto J
	}
	a7 = Fn1858(m, b, c)
	a = m.M
	f = a7
	goto b
I:
	I = Fn1858(m, b, c)
	a = m.M
	if I == 0 {
		f = 0
		goto b
	}
	al = I + 8
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = 2 - am&3 | am&-8
	f = I
	goto b
J:
	a8 = Fn1857(m, b, c)
	a = m.M
	f = a8
	goto b
B:
	t = 3
	ax = s & t
	u = int32(uint32(s) >> (uint(t) % 32))
	ay = (r&t+-1)*int32(uint32(r)>>(uint(t)%32)) + (1-ax)*u
	if ay != 0 {
		J = ay
		goto f
	}
	az = 0
	if u == az {
		w = az
		goto u
	}
	aA = u + 1
	v = u << 2
K:
	bc = *(*int32)(unsafe.Add(a, uint32(av+v)))
	bd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[28])))
	aB = bc - bd
	if aB != 0 {
		w = aB
		goto u
	}
	aC = aA + -1
	if 2 <= aC {
		aA = aC
		v = v + -4
		goto K
	}
	w = 0
u:
	if ax == 2 {
		goto L
	}
	aD = w
M:
	J = aD
	goto f
L:
	aD = 0 - w
	goto M
C:
	if 1073741823 < x {
		n = h
		goto a
	}
	aH = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		n = h
		goto a
	}
	aQ = g
	aR = h
	goto i
}
func Fn2215(m *base.Module, l0 int32, l1 int32) int32 {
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
	ak = Fn4492(m)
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
	Fn4467(m, au, 17030449)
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
	Fn2323(m, d)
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
	an = Fn770(m, z, am)
	a = m.M
	d = an
	goto l
x:
	ao = Fn3363(m, l1, 0, 128)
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
	aH = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4467(m, aH, 16883179)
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
	aG = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4467(m, aG, 16806492)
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
	aL = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn4467(m, aL, 16838255)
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
	ac = 16938424
Q:
	c = ac
	goto a
R:
	if b == 64 {
		goto S
	}
	ab = 16963139
T:
	c = ab
	goto a
U:
	if b == 64 {
		goto V
	}
	aa = 16977880
W:
	c = aa
	goto a
M:
	if b == 64 {
		goto X
	}
	Z = 16932819
Y:
	c = Z
	goto a
N:
	if b == 64 {
		goto Z
	}
	Y = 16882985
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
	X = 16913623
aq:
	c = X
	goto a
ai:
	if b == 64 {
		goto ar
	}
	W = 16935499
as:
	c = W
	goto a
aj:
	if b == 64 {
		goto at
	}
	V = 16883081
au:
	c = V
	goto a
af:
	if b == 64 {
		goto av
	}
	U = 16964680
aw:
	c = U
	goto a
an:
	if b == 64 {
		goto ax
	}
	T = 16866201
ay:
	c = T
	goto a
ag:
	if b == 64 {
		goto az
	}
	S = 16962469
aA:
	c = S
	goto a
ao:
	if b == 64 {
		goto aB
	}
	R = 16848577
aC:
	c = R
	goto a
ae:
	if b == 64 {
		goto aD
	}
	Q = 16966476
aE:
	c = Q
	goto a
am:
	if b == 64 {
		goto aF
	}
	P = 16870921
aG:
	c = P
	goto a
ad:
	if b == 64 {
		goto aH
	}
	O = 16967326
aI:
	c = O
	goto a
al:
	if b == 64 {
		goto aJ
	}
	N = 16874214
aK:
	c = N
	goto a
ac:
	if b == 64 {
		goto aL
	}
	L = 16967699
aM:
	c = L
	goto a
ak:
	if b == 64 {
		goto aN
	}
	K = 16875704
aO:
	c = K
	goto a
ab:
	if b == 64 {
		goto aP
	}
	J = 16974846
aQ:
	c = J
	goto a
ah:
	if b == 64 {
		goto aR
	}
	I = 16938812
aS:
	c = I
	goto a
aR:
	I = 16938792
	goto aS
aP:
	J = 16974542
	goto aQ
aN:
	K = 16875667
	goto aO
aL:
	L = 16967663
	goto aM
aJ:
	N = 16873812
	goto aK
aH:
	O = 16967287
	goto aI
aF:
	P = 16870920
	goto aG
aD:
	Q = 16966475
	goto aE
aB:
	R = 16848573
	goto aC
az:
	S = 16962468
	goto aA
ax:
	T = 16866188
	goto ay
av:
	U = 16964608
	goto aw
at:
	V = 16883080
	goto au
ar:
	W = 16932828
	goto as
ap:
	X = 16913622
	goto aq
Z:
	Y = 16882984
	goto aa
X:
	Z = 16932818
	goto Y
V:
	aa = 16976301
	goto W
S:
	ab = 16963135
	goto T
P:
	ac = 16937340
	goto Q
}
func Fn2304(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bx, c, b, by, bz, r, bA, bB, ab, ac, G, H, bC, f, I, bD int32
	var bE, bF, ad, ae, i, bG, af, ag, bH, ah, bI, ai, aj, bJ, ak, al int32
	var am, bK, l, an, ao, ap, s, t, J, K, L, aq, N, bL, g, O int32
	var bM, bN, bO, ar, as, j, bP, at, au, bQ, av, bR, aw, ax, bS, ay int32
	var az, aA, bT, n, aB, aC, aD, u, v, P, aE, aF, aG, aH, bU, Q int32
	var R, aI, aJ, o, p, w, aK, aL, aM, aN, aO, S, T, bV, h, U int32
	var bW, bX, bY, aP, aQ, k, bZ, aR, aS, b0, aT, b1, aU, aV, b2, aW int32
	var aX, aY, b3, q, aZ, a0, a1, x, y, z, a2, a3, a4, b4, b5, a5 int32
	var b6, A, V, a6, a7, a8, a9, b7, b8, b9, ca, W, ba, bb, X, bc int32
	var bd, be, bf, cb, B, C, cc, cd, bg, d, bh, bi, bj, bk, bl, Y int32
	var bm, ce, bn, cf, bo, D, bp, bq, E, cg, Z, ch, ci, cj, br, bs int32
	var ck, aa, F, bt, bu, bv, bw, cl, e int32
	_, _, _, _, _ = bB, bJ, bS, b2, ca
	bx = m.G0
	c = bx - 16
	m.G0 = c
	b = Fn2349(m, l0, 19700032)
	a = m.M
	if b != 0 {
		goto G
	}
	e = 0
b:
	m.G0 = c + 16
	return e
G:
	by = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by+87))))
	if bz&32 != 0 {
		goto H
	}
	r = 0
	bA = *(*int32)(unsafe.Add(a, _consts[18]))
	bB = Fn4454(m, bA, 16779323, r)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		e = r
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		e = r
		goto b
	}
	Fn2323(m, b)
	a = m.M
	e = r
	goto b
H:
	G = 19699116
	H = c + 8
	bC = m.G0
	f = bC - 16
	m.G0 = f
	I = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if I == 19614240 {
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(I+84)))
	if bD&536870912 != 0 {
		goto d
	}
	bE = Fn2866(m, I, 19614240)
	a = m.M
	if bE != 0 {
		goto d
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	J = -1
o:
	m.G0 = f + 16
	if J != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = 19703684
	aq = 4
	N = c + aq
	bL = m.G0
	g = bL - 16
	m.G0 = g
	O = *(*int32)(unsafe.Add(a, uint32(K+aq)))
	if O == 19614240 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(O+84)))
	if bM&536870912 != 0 {
		goto e
	}
	bN = Fn2866(m, O, 19614240)
	a = m.M
	if bN != 0 {
		goto e
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	P = -1
p:
	m.G0 = g + 16
	if -1 < P {
		goto I
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	if aF == 0 {
		goto q
	}
a:
	e = 0
	goto b
c:
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bv {
		goto r
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	if bw != 0 {
		goto r
	}
	Fn2323(m, b)
	a = m.M
r:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = cl
	goto b
d:
	bF = *(*int32)(unsafe.Add(a, _consts[31]))
	if bF != 19646544 {
		goto J
	}
	ad = *(*int32)(unsafe.Add(a, _consts[32]))
	if ad != -1 {
		am = ad
		goto s
	}
J:
	ae = Fn2347(m, G)
	a = m.M
	if ae != -1 {
		am = ae
		goto s
	}
	i = Fn4477(m)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(i+4)))
	af = *(*int32)(unsafe.Add(a, _consts[18]))
	if bG == af {
		goto K
	}
	Fn4456(m, i)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	J = -1
	goto o
s:
	bK = Fn1934(m, b, G, am, f+12)
	a = m.M
	if bK != -3 {
		goto L
	}
	s = 0
	t = -1
g:
	*(*int32)(unsafe.Add(a, uint32(H))) = s
	J = t
	goto o
K:
	ag = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ag != 19614240 {
		goto M
	}
	ai = 17017318
	aj = af
N:
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	bJ = Fn4454(m, aj, ai, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto f
	}
	Fn2323(m, i)
	a = m.M
	goto f
M:
	bH = Fn2866(m, ag, 19614240)
	a = m.M
	if bH != 0 {
		goto O
	}
	ah = 17017359
P:
	bI = *(*int32)(unsafe.Add(a, _consts[18]))
	ai = ah
	aj = bI
	goto N
O:
	ah = 17017318
	goto P
L:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l == 0 {
		an = 0
		s = an
		t = an
		goto g
	}
	ao = 1
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		s = l
		t = ao
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ap + 1
	s = l
	t = ao
	goto g
t:
	S = 19699040
	T = c + 12
	bV = m.G0
	h = bV - 16
	m.G0 = h
	U = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if U == 19614240 {
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(U+84)))
	if bW&536870912 != 0 {
		goto h
	}
	bX = Fn2866(m, U, 19614240)
	a = m.M
	if bX != 0 {
		goto h
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	z = -1
u:
	m.G0 = h + 16
	if -1 < z {
		goto Q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a2 {
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	if a3 != 0 {
		goto a
	}
v:
	Fn2323(m, b)
	a = m.M
	e = 0
	goto b
R:
	if 1073741823 < w {
		goto w
	}
	aN = w + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto w
	}
	Fn2323(m, p)
	a = m.M
w:
	aO = base.B2i32(o != 0)
	goto t
q:
	Fn2323(m, b)
	a = m.M
	e = 0
	goto b
I:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aG != 0 {
		goto S
	}
	aO = 0
	goto t
e:
	bO = *(*int32)(unsafe.Add(a, _consts[33]))
	if bO != 19646544 {
		goto T
	}
	ar = *(*int32)(unsafe.Add(a, _consts[34]))
	if ar != -1 {
		aA = ar
		goto x
	}
T:
	as = Fn2347(m, L)
	a = m.M
	if as != -1 {
		aA = as
		goto x
	}
	j = Fn4477(m)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(j+4)))
	at = *(*int32)(unsafe.Add(a, _consts[18]))
	if bP == at {
		goto U
	}
	Fn4456(m, j)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	P = -1
	goto p
x:
	bT = Fn1934(m, K, L, aA, g+12)
	a = m.M
	if bT != -3 {
		goto V
	}
	u = 0
	v = -1
j:
	*(*int32)(unsafe.Add(a, uint32(N))) = u
	P = v
	goto p
U:
	au = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if au != 19614240 {
		goto W
	}
	aw = 17017318
	ax = at
X:
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	bS = Fn4454(m, ax, aw, g)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto i
	}
	Fn2323(m, j)
	a = m.M
	goto i
W:
	bQ = Fn2866(m, au, 19614240)
	a = m.M
	if bQ != 0 {
		goto Y
	}
	av = 17017359
Z:
	bR = *(*int32)(unsafe.Add(a, _consts[18]))
	aw = av
	ax = bR
	goto X
Y:
	av = 17017318
	goto Z
V:
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if n == 0 {
		aB = 0
		u = aB
		v = aB
		goto j
	}
	aC = 1
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		u = n
		v = aC
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aD + 1
	u = n
	v = aC
	goto j
S:
	aH = Fn2340(m, aG, 19705108, c+12)
	a = m.M
	if aH < 1 {
		o = aH
		goto k
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = Fn2345(m, bU)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aI {
		o = Q
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aJ
	if aJ != 0 {
		o = Q
		goto k
	}
	Fn2323(m, R)
	a = m.M
	o = Q
k:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if -1 < o {
		goto R
	}
	if 1073741823 < w {
		goto y
	}
	aK = w + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto y
	}
	Fn2323(m, p)
	a = m.M
y:
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aL {
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	if aM != 0 {
		goto a
	}
	goto q
z:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto l
	}
	Fn2323(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO|base.B2i32(E == 0) != 0 {
		goto c
	}
	cg = 19699116
	Z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if ch&32 != 0 {
		goto aa
	}
	if Z == 19614240 {
		goto ab
	}
	ci = Fn2866(m, Z, 19614240)
	a = m.M
	if ci == 0 {
		goto ac
	}
ab:
	cj = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4467(m, cj, 16789825)
	a = m.M
	aa = -1
A:
	if aa == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto c
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto c
	}
	Fn2323(m, F)
	a = m.M
	goto c
B:
	cb = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[35])))
	if C == cb {
		goto ad
	}
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[35]))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[36]))) = cd + -1
	Fn2386(m, C)
	a = m.M
	d = C
ae:
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+3836)))
	bk = bj + 4
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	Y = d + -8
	*(*int32)(unsafe.Add(a, uint32(bl))) = Y
	bm = d + -4
	ce = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bl | ce&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = bh
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = bh
	bn = bi + 3824
	cf = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = cf + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bj
	*(*int32)(unsafe.Add(a, uint32(bk))) = Y
	bo = d
af:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bo
	goto z
Q:
	if z != 1 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a4 != 0 {
		goto ag
	}
	a5 = 0
ah:
	if a5 == 0 {
		goto B
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = Fn903(m, b6, 19674576)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	if A != 0 {
		goto ai
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a6 {
		goto C
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = a7
	if a7 != 0 {
		goto C
	}
	Fn2323(m, V)
	a = m.M
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a8 {
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	if a9 == 0 {
		goto v
	}
	goto a
h:
	bY = *(*int32)(unsafe.Add(a, _consts[37]))
	if bY != 19646544 {
		goto aj
	}
	aP = *(*int32)(unsafe.Add(a, _consts[38]))
	if aP != -1 {
		aY = aP
		goto D
	}
aj:
	aQ = Fn2347(m, S)
	a = m.M
	if aQ != -1 {
		aY = aQ
		goto D
	}
	k = Fn4477(m)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aR = *(*int32)(unsafe.Add(a, _consts[18]))
	if bZ == aR {
		goto ak
	}
	Fn4456(m, k)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	z = -1
	goto u
D:
	b3 = Fn1934(m, b, S, aY, h+12)
	a = m.M
	if b3 != -3 {
		goto al
	}
	x = 0
	y = -1
n:
	*(*int32)(unsafe.Add(a, uint32(T))) = x
	z = y
	goto u
ak:
	aS = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aS != 19614240 {
		goto am
	}
	aU = 17017318
	aV = aR
an:
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	b2 = Fn4454(m, aV, aU, h)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto m
	}
	Fn2323(m, k)
	a = m.M
	goto m
am:
	b0 = Fn2866(m, aS, 19614240)
	a = m.M
	if b0 != 0 {
		goto ao
	}
	aT = 17017359
ap:
	b1 = *(*int32)(unsafe.Add(a, _consts[18]))
	aU = aT
	aV = b1
	goto an
ao:
	aT = 17017318
	goto ap
al:
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if q == 0 {
		aZ = 0
		x = aZ
		y = aZ
		goto n
	}
	a0 = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		x = q
		y = a0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a1 + 1
	x = q
	y = a0
	goto n
ag:
	b4 = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+64)))
	a5 = base.B2i32(b5 != 0)
	goto ah
ai:
	b7 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+87))))
	if b8&32 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	b9 = *(*int32)(unsafe.Add(a, _consts[18]))
	ca = Fn4454(m, b9, 16950764, c)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ba {
		goto E
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bb
	if bb != 0 {
		goto E
	}
	Fn2323(m, W)
	a = m.M
E:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bd
	if bd != 0 {
		goto F
	}
	Fn2323(m, X)
	a = m.M
F:
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < be {
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	if bf != 0 {
		goto a
	}
	goto v
ad:
	bg = Fn4588(m, 19611248)
	a = m.M
	if bg != 0 {
		d = bg
		goto ae
	}
	Fn1928(m, 19614452)
	a = m.M
	bo = 0
	goto af
aa:
	br = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < br {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = br + 1
aq:
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bs {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bs + 1
ar:
	ck = Fn1946(m, b, cg, E)
	a = m.M
	aa = ck
	goto A
ac:
	Fn4503(m, 16937485, 2799)
	a = m.M
	aa = -1
	goto A
}
func Fn2449(m *base.Module, l0 int32) int32 {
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
	S = *(*int32)(unsafe.Add(a, _consts[40]))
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
	c = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[41])))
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
	a4 = *(*int32)(unsafe.Add(a, _consts[42]))
	if a4 != 0 {
		goto s
	}
	Fn2428(m, 19626980)
	a = m.M
s:
	ab = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[43]))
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
	a7 = Fn9168(m)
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
	Fn2427(m, 21, 17037361, 0)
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
	az = Fn9226(m)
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
	Fn2427(m, 21, 17037361, 0)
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
	Fn2427(m, 21, 16872023, 0)
	a = m.M
	goto a
v:
	ad = v
	goto w
x:
	a8 = Fn9187(m, 0)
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
	Fn2427(m, 21, 16872121, aF)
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
	bm = Fn9178(m, 19551288, E, h, E)
	a = m.M
	m.G0 = h + aA
	goto j
L:
	*(*int32)(unsafe.Add(a, _consts[11])) = az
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
	aN = Fn9226(m)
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
	Fn2427(m, 21, 17037361, 0)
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
	bs = Fn9178(m, 19551288, H, i, H)
	a = m.M
	m.G0 = i + aO
	goto n
ab:
	*(*int32)(unsafe.Add(a, _consts[11])) = aN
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
func Fn2472(m *base.Module, l0 int32, l1 int32) {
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
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if (aX^-1)&1 != 0 {
		o = b
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[45]))
	if aY != 0 {
		goto e
	}
	Fn2428(m, 19626700)
	a = m.M
e:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[46]))
	a1 = *(*int32)(unsafe.Add(a, _consts[47]))
	if a1 != 0 {
		goto f
	}
	Fn2428(m, 19626880)
	a = m.M
f:
	a2 = *(*int32)(unsafe.Add(a, _consts[48]))
	if a2*a0 < 1 {
		o = b
		goto a
	}
	a3 = m.G0
	C = a3 - 16
	m.G0 = C
	a4 = *(*int32)(unsafe.Add(a, _consts[49]))
	ac = Fn9195(m, a4, 1, C+8)
	a = m.M
	if ac == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = ac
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
	aN = *(*int64)(unsafe.Add(a, _consts[50]))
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
	H = *(*int32)(unsafe.Add(a, _consts[40]))
	if H == bc {
		o = b
		goto a
	}
	bd = 0
	I = *(*int32)(unsafe.Add(a, _consts[51]))
	if I != 0 {
		goto l
	}
	ag = 1
m:
	*(*int32)(unsafe.Add(a, _consts[51])) = ag
	if I != 0 {
		o = b
		goto a
	}
	be = *(*int32)(unsafe.Add(a, _consts[45]))
	if be != 0 {
		goto n
	}
	Fn2428(m, 19626700)
	a = m.M
n:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[46]))
	bh = *(*int32)(unsafe.Add(a, _consts[47]))
	if bh != 0 {
		goto o
	}
	Fn2428(m, 19626880)
	a = m.M
o:
	if l1 != 0 {
		goto p
	}
	ah = 2
q:
	ai = 0
	bi = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, _consts[50])) = G + base.I64_extend_i32_s(bi*bg)
	g = l0
	c = b
	i = G
	j = H
	d = ah
	J = ai
	p = ai
r:
	k = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[41])))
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
	bN = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, _consts[52])) = bN + 1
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
	Fn2473(m, k, z+v<<5, A)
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
	bs = *(*int32)(unsafe.Add(a, _consts[45]))
	if bs != 0 {
		goto S
	}
	Fn2428(m, 19626700)
	a = m.M
S:
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[46]))
	bv = *(*int32)(unsafe.Add(a, _consts[47]))
	if bv != 0 {
		goto T
	}
	Fn2428(m, 19626880)
	a = m.M
T:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[48]))
	by = m.G0
	F = by - 16
	m.G0 = F
	bz = *(*int32)(unsafe.Add(a, _consts[49]))
	aE = Fn9195(m, bz, 1, F+8)
	a = m.M
	if aE == bw {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = aE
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
	*(*int64)(unsafe.Add(a, _consts[50])) = 0
	aa = h
c:
	bH = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = bH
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
	a9 = Fn9177(m, 19551284, t)
	a = m.M
	bK = *(*int64)(unsafe.Add(a, _consts[53]))
	bL = *(*int64)(unsafe.Add(a, uint32(t)))
	ba = *(*int32)(unsafe.Add(a, _consts[54]))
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
	bE = Fn9177(m, 19551284, B)
	a = m.M
	bQ = *(*int64)(unsafe.Add(a, _consts[53]))
	bR = *(*int64)(unsafe.Add(a, uint32(B)))
	bF = *(*int32)(unsafe.Add(a, _consts[54]))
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
func Fn2473(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bg = *(*int32)(unsafe.Add(a, _consts[45]))
	if bg != 0 {
		goto o
	}
	Fn2428(m, 19626700)
	a = m.M
o:
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[46]))
	if bi < bh {
		g = bf
		goto a
	}
	bj = 0
	bG = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, _consts[55])) = bG + 1
	bH = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, _consts[56])) = bH + base.I64_extend_i32_u(e)
	bk = *(*int32)(unsafe.Add(a, _consts[57]))
	if bk != 0 {
		goto p
	}
	Fn2428(m, 19626500)
	a = m.M
p:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[58]))
	if bm == bl {
		goto g
	}
	bn = Fn2459(m)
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
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
	br = *(*int32)(unsafe.Add(a, _consts[45]))
	if br != 0 {
		goto z
	}
	Fn2428(m, 19626700)
	a = m.M
z:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[46]))
	if bt < bs {
		d = bq
		goto b
	}
	aF = 0
	bK = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, _consts[55])) = bK + 1
	bL = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, _consts[56])) = bL + base.I64_extend_i32_u(e)
	bu = *(*int32)(unsafe.Add(a, _consts[57]))
	if bu != 0 {
		goto A
	}
	Fn2428(m, 19626500)
	a = m.M
A:
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[58]))
	if bw == bv {
		d = aF
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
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
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
	bI = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, _consts[60])) = bI + base.I64_extend_i32_u(aD)
	bJ = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, _consts[61])) = bJ + 1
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
func Fn2488(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, aI, J, c, i, aJ, K, L, N, s, t, O, j, P, u, aK int32
	var Q, aL, aM, R, aN, aO, aP, aQ, S, e, f, T, v, aR, U, V int32
	var b, g, W, X, aS, Y, Z, w, aa, ab, ac, x, ad, aT, ae, af int32
	var ag, h, ah, aU, y, ai, aV, aj, aW, z, ak, aX, al, am, an, aY int32
	var aZ, ao, a0, a1, d, ap, aq, A, B, ar, as, a2, a3, at, au, C int32
	var av, a4, aw, ax, a5, ay, az, aA, a6, a7, aB, aC, aD, aE, a8 int32
	var a9, D, ba, k, l, aF, bb, bc, E, bd, be, bf, F, bg, n, o int64
	var aG, bh, bi, G, bj, bk, bl, H, bm, p, q, aH, bn, I, bo int64
	_, _ = a2, a3
	r = l0 + 124
	aI = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	J = r + aI*60
	if uint32(J) <= uint32(r) {
		goto d
	}
	c = r
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if aJ != 0 {
		goto f
	}
	if uint32(i) < 2 {
		s = i
		goto b
	}
	K = i + -1
	L = base.I32_clz(K)
	N = L ^ 31
	if uint32(N) < 3 {
		s = i
		goto b
	}
	s = int32(uint32(K)>>(uint(29-L)%32)) | -4 + N<<2
b:
	t = l1 + s*12
	O = c + 48
	j = *(*int32)(unsafe.Add(a, uint32(O)))
	P = c + 52
	u = *(*int32)(unsafe.Add(a, uint32(P)))
	if u == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(u+48))) = j
g:
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if c != aK {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = j
h:
	if j == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j+52))) = u
i:
	Q = t + 4
	aL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if c != aL {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aM
j:
	*(*int64)(unsafe.Add(a, uint32(O))) = 0
f:
	R = c + i*60
	if uint32(R) < uint32(J) {
		c = R
		goto e
	}
d:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aN != 6 {
		S = 1
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, _consts[62]))
	if aO != 0 {
		goto l
	}
	Fn2428(m, 19626640)
	a = m.M
l:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[63]))
	S = base.B2i32(aQ != aP)
k:
	Fn2489(m, l0, S)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l1+456)))
	f = e + 376
	if uint32(f) < 19620544 {
		goto c
	}
	if 19624704 <= uint32(f) {
		goto c
	}
	T = e + 392
	a9 = *(*int64)(unsafe.Add(a, uint32(T)))
	D = a9 + 1
	*(*int64)(unsafe.Add(a, uint32(T))) = D
	v = e + 384
	ba = *(*int64)(unsafe.Add(a, uint32(v)))
	k = ba
m:
	if D <= k {
		goto n
	}
	l = *(*int64)(unsafe.Add(a, uint32(v)))
	if l == k {
		goto o
	}
	aF = l
p:
	*(*int64)(unsafe.Add(a, uint32(v))) = aF
	if l != k {
		k = l
		goto m
	}
n:
	bb = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bb + 1
	aR = *(*int32)(unsafe.Add(a, uint32(l1+456)))
	b = aR
q:
	g = b + 352
	W = base.B2i32(19620544 <= uint32(g)) & base.B2i32(uint32(g) < 19624704)
	X = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	Y = X - aS<<15
	if Y < X {
		goto r
	}
	if W == 0 {
		goto s
	}
	Z = b + 368
	bf = *(*int64)(unsafe.Add(a, uint32(Z)))
	F = bf + 1
	*(*int64)(unsafe.Add(a, uint32(Z))) = F
	w = b + 360
	bg = *(*int64)(unsafe.Add(a, uint32(w)))
	n = bg
t:
	if F <= n {
		goto u
	}
	o = *(*int64)(unsafe.Add(a, uint32(w)))
	if o == n {
		goto v
	}
	aG = o
w:
	*(*int64)(unsafe.Add(a, uint32(w))) = aG
	if o != n {
		n = o
		goto t
	}
u:
	bh = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bh + 1
	h = 1
a:
	ah = l1 + 432
	aU = *(*int32)(unsafe.Add(a, uint32(ah)))
	y = aU + h
	*(*int32)(unsafe.Add(a, uint32(ah))) = y
	ai = l1 + 436
	aV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(y) <= uint32(aV) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = y
x:
	aj = l1 + 440
	aW = *(*int32)(unsafe.Add(a, uint32(aj)))
	z = aW + Y
	*(*int32)(unsafe.Add(a, uint32(aj))) = z
	ak = l1 + 444
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(z) <= uint32(aX) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = z
y:
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = al
	am = l0 + 120
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = l0 + 76
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if aY != al {
		goto z
	}
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(aZ)
	ao = l1 + 448
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = a0 + -1
z:
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if a1 == 6 {
		goto A
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ap = d + 8
	aq = 10000
	A = 0
B:
	B = *(*int32)(unsafe.Add(a, uint32(ap)))
	if B != 0 {
		goto C
	}
	ar = 1
D:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar
	if B == 0 {
		goto E
	}
	as = A + -1
	if uint32(A) < 2 {
		goto F
	}
	a2 = Fn9168(m)
	a = m.M
G:
	if uint32(as) < 100 {
		goto H
	}
	at = 100
I:
	au = aq + -1
	if au != 0 {
		aq = au
		A = at
		goto B
	}
	Fn2427(m, 21, 17037361, 0)
	a = m.M
E:
	C = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if C == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C+96))) = l0
K:
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = C
	av = 0
	*(*int32)(unsafe.Add(a, uint32(l0+96))) = av
	*(*int32)(unsafe.Add(a, uint32(d+20))) = l0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = av
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + aw
	ax = d + 4
	a5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = a5 + aw
	return
c:
	U = e + 392
	bc = *(*int64)(unsafe.Add(a, uint32(U)))
	E = bc + 1
	*(*int64)(unsafe.Add(a, uint32(U))) = E
	V = e + 384
	bd = *(*int64)(unsafe.Add(a, uint32(V)))
	if E <= bd {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(V))) = E
L:
	be = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f))) = be + 1
	b = e
	goto q
o:
	aF = D
	goto p
r:
	if W == 0 {
		goto M
	}
	ac = b + 368
	bl = *(*int64)(unsafe.Add(a, uint32(ac)))
	H = bl + -1
	*(*int64)(unsafe.Add(a, uint32(ac))) = H
	x = b + 360
	bm = *(*int64)(unsafe.Add(a, uint32(x)))
	p = bm
N:
	ad = -1
	if H <= p {
		h = ad
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(x)))
	aT = base.B2i32(q == p)
	if q == p {
		goto O
	}
	aH = q
P:
	*(*int64)(unsafe.Add(a, uint32(x))) = aH
	if aT == 0 {
		p = q
		goto N
	}
	h = ad
	goto a
s:
	aa = b + 368
	bi = *(*int64)(unsafe.Add(a, uint32(aa)))
	G = bi + 1
	*(*int64)(unsafe.Add(a, uint32(aa))) = G
	ab = b + 360
	bj = *(*int64)(unsafe.Add(a, uint32(ab)))
	if G <= bj {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(ab))) = G
Q:
	bk = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bk + 1
	h = 1
	goto a
v:
	aG = F
	goto w
M:
	ae = b + 368
	bn = *(*int64)(unsafe.Add(a, uint32(ae)))
	I = bn + -1
	*(*int64)(unsafe.Add(a, uint32(ae))) = I
	af = -1
	ag = b + 360
	bo = *(*int64)(unsafe.Add(a, uint32(ag)))
	if I <= bo {
		h = af
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ag))) = I
	h = af
	goto a
O:
	aH = H
	goto P
A:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if az < 1 {
		goto R
	}
	aA = az + -1
S:
	a6 = *(*int32)(unsafe.Add(a, uint32(aA<<2)+uint32(_consts[41])))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+100)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = a7 + int32(uint32(aB)>>3)&536870908
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = int32(1) << (uint(aB) % 32)
	*(*int32)(unsafe.Add(a, uint32(aC))) = int32(int64(aD) | int64(aE))
	if aD&aE != 0 {
		goto T
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = a8 + 1
T:
	return
C:
	ar = B
	goto D
F:
	a3 = Fn9187(m, 0)
	a = m.M
	goto G
H:
	at = as
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l0
	goto K
R:
	aA = 132
	goto S
}
func Fn2567(m *base.Module) int32 {
	a := m.M
	var r, g, h, s, t, u, v, w, x, y, z, A, B, C, D, E int32
	var F, c, G, H, I, J, K, L, N, O, P, Q, R, S, T, U int32
	var V, W, b, X, f, Y, i, j, k, e, d, Z, l int32
	var aa, n, ab, o, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, p, aH, q, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, aZ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = r, s, t, u, v, A, C, H, J, L, R, T, X, Y, Z
	r = 968
	g = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if g != 0 {
		goto g
	}
	h = 1
h:
	*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(h)
	if g != 0 {
		s = Fn5057(m, 19666136, -1, 1)
		a = m.M
	}
	aa = *(*int64)(unsafe.Add(a, _consts[65]))
	t = 0
	n = *(*int64)(unsafe.Add(a, _consts[66]))
	u = 19666148
	ab = *(*int64)(unsafe.Add(a, _consts[67]))
	o = *(*int64)(unsafe.Add(a, _consts[68]))
	v = 19666156
	w = *(*int32)(unsafe.Add(a, _consts[69]))
	if aa^n|(ab^o)|base.I64_extend_i32_u(w^994) != 0 {
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, _consts[70]))
	ad = *(*int64)(unsafe.Add(a, _consts[71]))
	x = *(*int32)(unsafe.Add(a, _consts[72]))
	if ac^n|(ad^o)|base.I64_extend_i32_u(x^994) != 0 {
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, _consts[73]))
	y = 0
	af = *(*int64)(unsafe.Add(a, _consts[66]))
	ag = *(*int64)(unsafe.Add(a, _consts[74]))
	ah = *(*int64)(unsafe.Add(a, _consts[68]))
	z = *(*int32)(unsafe.Add(a, _consts[75]))
	if base.B2i32(ae^af|(ag^ah)|base.I64_extend_i32_u(z^994) == 0) == y {
		goto b
	}
	b = 16935662
a:
	X = 968
	f = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	Y = base.B2i32(f == 1)
	if f == 1 {
		goto i
	}
	i = f
j:
	*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(i)
	if f == 1 {
		goto c
	}
	j = 19666136
	k = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if k&1 == 0 {
		goto d
	}
	e = k
k:
	if e&2 == 0 {
		goto l
	}
	Fn5157(m, j, 1905, j)
	a = m.M
c:
	return b
g:
	h = g
	goto h
b:
	ai = *(*int64)(unsafe.Add(a, _consts[65]))
	A = 0
	aj = *(*int64)(unsafe.Add(a, _consts[76]))
	ak = *(*int64)(unsafe.Add(a, _consts[67]))
	al = *(*int64)(unsafe.Add(a, _consts[77]))
	B = *(*int32)(unsafe.Add(a, _consts[69]))
	if ai^aj|(ak^al)|base.I64_extend_i32_u(B^1006) != 0 {
		goto e
	}
	am = *(*int64)(unsafe.Add(a, _consts[70]))
	C = 0
	an = *(*int64)(unsafe.Add(a, _consts[78]))
	ao = *(*int64)(unsafe.Add(a, _consts[71]))
	ap = *(*int64)(unsafe.Add(a, _consts[79]))
	D = *(*int32)(unsafe.Add(a, _consts[72]))
	if am^an|(ao^ap)|base.I64_extend_i32_u(D^1007) != 0 {
		goto e
	}
	aq = *(*int64)(unsafe.Add(a, _consts[73]))
	E = 0
	ar = *(*int64)(unsafe.Add(a, _consts[80]))
	as = *(*int64)(unsafe.Add(a, _consts[74]))
	at = *(*int64)(unsafe.Add(a, _consts[81]))
	F = *(*int32)(unsafe.Add(a, _consts[75]))
	if base.B2i32(aq^ar|(as^at)|base.I64_extend_i32_u(F^1008) == 0) != E {
		b = 16935594
		goto a
	}
e:
	c = 0
	au = *(*int64)(unsafe.Add(a, _consts[65]))
	av = *(*int64)(unsafe.Add(a, _consts[82]))
	aw = *(*int64)(unsafe.Add(a, _consts[67]))
	ax = *(*int64)(unsafe.Add(a, _consts[83]))
	G = *(*int32)(unsafe.Add(a, _consts[69]))
	if au^av|(aw^ax)|base.I64_extend_i32_u(G^998) != 0 {
		b = c
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, _consts[70]))
	H = 0
	az = *(*int64)(unsafe.Add(a, _consts[84]))
	aA = *(*int64)(unsafe.Add(a, _consts[71]))
	aB = *(*int64)(unsafe.Add(a, _consts[85]))
	I = *(*int32)(unsafe.Add(a, _consts[72]))
	if ay^az|(aA^aB)|base.I64_extend_i32_u(I^1005) != 0 {
		b = c
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, _consts[73]))
	J = 0
	aD = *(*int64)(unsafe.Add(a, _consts[86]))
	aE = *(*int64)(unsafe.Add(a, _consts[74]))
	aF = *(*int64)(unsafe.Add(a, _consts[87]))
	K = *(*int32)(unsafe.Add(a, _consts[75]))
	if aC^aD|(aE^aF)|base.I64_extend_i32_u(K^1005) != 0 {
		b = c
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, _consts[88]))
	L = 0
	p = *(*int64)(unsafe.Add(a, _consts[66]))
	aH = *(*int64)(unsafe.Add(a, _consts[89]))
	q = *(*int64)(unsafe.Add(a, _consts[68]))
	N = *(*int32)(unsafe.Add(a, _consts[90]))
	if aG^p|(aH^q)|base.I64_extend_i32_u(N^994) != 0 {
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, _consts[91]))
	aJ = *(*int64)(unsafe.Add(a, _consts[92]))
	O = *(*int32)(unsafe.Add(a, _consts[93]))
	if aI^p|(aJ^q)|base.I64_extend_i32_u(O^994) != 0 {
		goto f
	}
	aK = *(*int64)(unsafe.Add(a, _consts[94]))
	P = 0
	aL = *(*int64)(unsafe.Add(a, _consts[66]))
	aM = *(*int64)(unsafe.Add(a, _consts[95]))
	aN = *(*int64)(unsafe.Add(a, _consts[68]))
	Q = *(*int32)(unsafe.Add(a, _consts[96]))
	if base.B2i32(aK^aL|(aM^aN)|base.I64_extend_i32_u(Q^994) == 0) != P {
		b = 16875754
		goto a
	}
f:
	aO = *(*int64)(unsafe.Add(a, _consts[88]))
	R = 0
	aP = *(*int64)(unsafe.Add(a, _consts[76]))
	aQ = *(*int64)(unsafe.Add(a, _consts[89]))
	aR = *(*int64)(unsafe.Add(a, _consts[77]))
	S = *(*int32)(unsafe.Add(a, _consts[90]))
	if aO^aP|(aQ^aR)|base.I64_extend_i32_u(S^1006) != 0 {
		b = c
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, _consts[91]))
	T = 0
	aT = *(*int64)(unsafe.Add(a, _consts[78]))
	aU = *(*int64)(unsafe.Add(a, _consts[92]))
	aV = *(*int64)(unsafe.Add(a, _consts[79]))
	U = *(*int32)(unsafe.Add(a, _consts[93]))
	if aS^aT|(aU^aV)|base.I64_extend_i32_u(U^1007) != 0 {
		b = c
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, _consts[94]))
	V = 0
	aX = *(*int64)(unsafe.Add(a, _consts[80]))
	aY = *(*int64)(unsafe.Add(a, _consts[95]))
	aZ = *(*int64)(unsafe.Add(a, _consts[81]))
	W = *(*int32)(unsafe.Add(a, _consts[96]))
	if base.B2i32(aW^aX|(aY^aZ)|base.I64_extend_i32_u(W^1008) == 0) == V {
		b = c
		goto a
	}
	b = 16875752
	goto a
i:
	i = 0
	goto j
d:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto d
l:
	d = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	Z = base.B2i32(d == e&255)
	if d == e&255 {
		goto n
	}
	l = d
o:
	*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(l)
	if d == e&255 {
		goto c
	}
	if d&1 != 0 {
		e = d
		goto k
	}
	goto m
n:
	l = 0
	goto o
}
func Fn2636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, bz, e, V, bA, bB, W, X, k, z, bC, Y, Z, aa, ab, ac int32
	var bD, O, P, ad, bE, A, ae, af, B, ag, ah, f, bF, ai, bG, aj int32
	var bH, ak, al, bI, bJ, am, an, l, C, bK, ao, ap, aq, ar, as, bL int32
	var Q, R, at, bM, D, au, av, E, aw, ax, g, bN, ay, bO, az, bP int32
	var aA, aB, bQ, bR, aC, aD, n, F, bS, aE, aF, aG, aH, aI, bT, S int32
	var T, aJ, bU, G, aK, aL, H, aM, aN, o, bV, bW, aO, bX, aP, bY int32
	var aQ, bZ, aR, I, b0, aS, aT, c, w, x, aU, aV, aW, aX, aY, aZ int32
	var a0, b1, q, a1, b2, a2, a3, a4, b3, a5, b4, b5, b6, b7, b8, d int32
	var b9, r, a6, ca, a7, a8, cb, a9, cc, cd, ce, cf, cg, h, ch, s int32
	var ba, ci, bb, bc, bd, cj, be, ck, cl, cm, cn, co, p, J, bf, bg int32
	var bh, bi, bj, bk, bl, bm, K, bn, i, cp, L, N, cq, cr, bo, U int32
	var bp, bq, t, u, v, br, bs, bt, bu, bv, bw, y, bx, by, b int32
	_, _, _ = b8, cg, co
	j = 0
	bz = m.G0
	e = bz - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	V = e + 12
	*(*int32)(unsafe.Add(a, uint32(V))) = j
	if l1 != 0 {
		goto I
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	f = -1
q:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bF != 0 {
		goto d
	}
	if f != -1 {
		goto J
	}
	ai = 0
	bG = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = *(*int32)(unsafe.Add(a, uint32(bG+88)))
	if aj == ai {
		ak = ai
		goto K
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = bH
K:
	if ak != 0 {
		b = j
		goto a
	}
J:
	al = e + 12
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	if l2 != 0 {
		goto L
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	g = -1
r:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bN != 0 {
		goto d
	}
	if g != -1 {
		goto M
	}
	ay = 0
	bO = *(*int32)(unsafe.Add(a, _consts[4]))
	az = *(*int32)(unsafe.Add(a, uint32(bO+88)))
	if az == ay {
		aA = ay
		goto N
	}
	bP = *(*int32)(unsafe.Add(a, uint32(az+4)))
	aA = bP
N:
	if aA != 0 {
		b = j
		goto a
	}
M:
	aB = e + 12
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	if l3 != 0 {
		goto O
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	o = -1
s:
	bV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bV != 0 {
		goto d
	}
	if o == -1 {
		goto P
	}
	if g <= f {
		goto t
	}
	if o < 1 {
		goto t
	}
	bW = base.I32_div_u_s(g+(f^-1), o)
	I = bW + 1
u:
	if 0 <= I {
		K = I
		goto c
	}
d:
	b0 = Fn2344(m, l3, 19674560, 4)
	a = m.M
	switch b0 + 1 {
	case 0:
		b = j
		goto a
	default:
	case 2:
		goto Q
	}
	aT = Fn571(m, l3)
	a = m.M
	if aT == 0 {
		b = j
		goto a
	}
	c = aT
	w = l2
	x = l1
v:
	aU = Fn2344(m, w, x, 5)
	a = m.M
	if aU == 0 {
		goto R
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto w
	}
	Fn2323(m, c)
	a = m.M
w:
	aX = 0
	if aU < aX {
		b = aX
		goto a
	}
	aY = 19674560
	aZ = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < aZ {
		i = aY
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = aZ + 1
	i = aY
b:
	cp = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[97])))
	if N == cp {
		goto S
	}
	cq = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[97]))) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[98]))) = cr + -1
	Fn2386(m, N)
	a = m.M
	t = N
T:
	*(*int32)(unsafe.Add(a, uint32(t+20))) = i
	*(*int32)(unsafe.Add(a, uint32(t+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(t+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(t+8))) = l1
	b = t
a:
	m.G0 = e + 16
	return b
I:
	bA = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+84)))
	W = bB & 16777216
	if W != 0 {
		k = l1
		goto x
	}
	X = Fn509(m, l1)
	a = m.M
	if X != 0 {
		k = X
		goto x
	}
	f = -1
	goto q
x:
	z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if 15 < uint32(z) {
		goto U
	}
	bC = *(*int32)(unsafe.Add(a, uint32(k+12)))
	B = bC * (1 - z&3)
e:
	if W != 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto f
	}
	Fn2323(m, k)
	a = m.M
f:
	f = B
	goto q
U:
	Y = 3
	Z = int32(uint32(z) >> (uint(Y) % 32))
	aa = z & Y
	ab = 1 - aa
	ac = Z<<2 + k
	bD = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	O = bD
	P = ac + 4
	ad = Z + -1
V:
	if 4 <= uint32(O) {
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	A = bE | O<<30
	ae = ad + -1
	if 0 < ae {
		O = A
		P = P + -4
		ad = ae
		goto V
	}
	if A < 0 {
		goto W
	}
	B = A * ab
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(V))) = ab
	B = -1
	goto e
W:
	if uint32(aa) < 2 {
		goto g
	}
	af = -2147483648
	if A == af {
		B = af
		goto e
	}
	goto g
h:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto y
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto y
	}
	Fn2323(m, c)
	a = m.M
y:
	if v == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bu
	if bu != 0 {
		goto i
	}
	Fn2323(m, v)
	a = m.M
i:
	if u == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bw
	if bw != 0 {
		goto j
	}
	Fn2323(m, u)
	a = m.M
j:
	y = 0
	if d == y {
		b = y
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		b = y
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by != 0 {
		b = y
		goto a
	}
	Fn2323(m, d)
	a = m.M
	b = y
	goto a
z:
	u = 0
	v = a0
	goto h
c:
	bn = Fn1784(m, K)
	a = m.M
	if bn == 0 {
		b = j
		goto a
	}
	i = bn
	goto b
L:
	bI = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+84)))
	am = bJ & 16777216
	if am != 0 {
		l = l2
		goto A
	}
	an = Fn509(m, l2)
	a = m.M
	if an != 0 {
		l = an
		goto A
	}
	g = -1
	goto r
A:
	C = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if 15 < uint32(C) {
		goto X
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l+12)))
	E = bK * (1 - C&3)
k:
	if am != 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto l
	}
	Fn2323(m, l)
	a = m.M
l:
	g = E
	goto r
X:
	ao = 3
	ap = int32(uint32(C) >> (uint(ao) % 32))
	aq = C & ao
	ar = 1 - aq
	as = ap<<2 + l
	bL = *(*int32)(unsafe.Add(a, uint32(as+8)))
	Q = bL
	R = as + 4
	at = ap + -1
Y:
	if 4 <= uint32(Q) {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	D = bM | Q<<30
	au = at + -1
	if 0 < au {
		Q = D
		R = R + -4
		at = au
		goto Y
	}
	if D < 0 {
		goto Z
	}
	E = D * ar
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(al))) = ar
	E = -1
	goto k
Z:
	if uint32(aq) < 2 {
		goto m
	}
	av = -2147483648
	if D == av {
		E = av
		goto k
	}
	goto m
O:
	bQ = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+84)))
	aC = bR & 16777216
	if aC != 0 {
		n = l3
		goto B
	}
	aD = Fn509(m, l3)
	a = m.M
	if aD != 0 {
		n = aD
		goto B
	}
	o = -1
	goto s
B:
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if 15 < uint32(F) {
		goto aa
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n+12)))
	H = bS * (1 - F&3)
n:
	if aC != 0 {
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto o
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto o
	}
	Fn2323(m, n)
	a = m.M
o:
	o = H
	goto s
aa:
	aE = 3
	aF = int32(uint32(F) >> (uint(aE) % 32))
	aG = F & aE
	aH = 1 - aG
	aI = aF<<2 + n
	bT = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	S = bT
	T = aI + 4
	aJ = aF + -1
ab:
	if 4 <= uint32(S) {
		goto p
	}
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	G = bU | S<<30
	aK = aJ + -1
	if 0 < aK {
		S = G
		T = T + -4
		aJ = aK
		goto ab
	}
	if G < 0 {
		goto ac
	}
	H = G * aH
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aH
	H = -1
	goto n
ac:
	if uint32(aG) < 2 {
		goto p
	}
	aL = -2147483648
	if G == aL {
		H = aL
		goto n
	}
	goto p
P:
	aP = 0
	bY = *(*int32)(unsafe.Add(a, _consts[4]))
	aQ = *(*int32)(unsafe.Add(a, uint32(bY+88)))
	if aQ == aP {
		aR = aP
		goto ad
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	aR = bZ
ad:
	if aR != 0 {
		b = j
		goto a
	}
	if f <= g {
		K = 0
		goto c
	}
	I = f - g
	goto u
t:
	aO = 0
	if f <= g {
		K = aO
		goto c
	}
	if -1 < o {
		K = aO
		goto c
	}
	bX = base.I32_div_u_s(f+(g^-1), 0-o)
	I = bX + 1
	goto u
Q:
	aS = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < aS {
		c = l3
		w = l1
		x = l2
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aS + 1
	c = l3
	w = l1
	x = l2
	goto v
R:
	a0 = 0
	b1 = m.G0
	q = b1 - 16
	m.G0 = q
	a1 = Fn540(m, x, w, 4)
	a = m.M
	if a1 != 19620436 {
		d = a1
		goto ae
	}
	b2 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, _consts[13])) = a3
	if a3 != 0 {
		goto C
	}
	Fn2323(m, 19620436)
	a = m.M
C:
	a4 = 4
	b3 = *(*int32)(unsafe.Add(a, uint32(w+a4)))
	a5 = 12
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+a5)))
	b5 = *(*int32)(unsafe.Add(a, uint32(x+a4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+a5)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 17003085
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b4
	b7 = *(*int32)(unsafe.Add(a, _consts[18]))
	b8 = Fn4454(m, b7, 17025835, q)
	a = m.M
	d = b2
ae:
	m.G0 = q + 16
	if d == 0 {
		goto z
	}
	b9 = m.G0
	r = b9 - 16
	m.G0 = r
	a6 = Fn540(m, d, 19674576, 4)
	a = m.M
	if a6 != 19620436 {
		h = a6
		goto af
	}
	ca = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < a7 {
		goto D
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, _consts[13])) = a8
	if a8 != 0 {
		goto D
	}
	Fn2323(m, 19620436)
	a = m.M
D:
	cb = *(*int32)(unsafe.Add(a, _consts[99]))
	a9 = 12
	cc = *(*int32)(unsafe.Add(a, uint32(cb+a9)))
	cd = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+a9)))
	*(*int32)(unsafe.Add(a, uint32(r))) = 17003085
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cc
	cf = *(*int32)(unsafe.Add(a, _consts[18]))
	cg = Fn4454(m, cf, 17025835, r)
	a = m.M
	h = ca
af:
	m.G0 = r + 16
	if h == 0 {
		goto z
	}
	ch = m.G0
	s = ch - 16
	m.G0 = s
	ba = Fn540(m, h, c, 116)
	a = m.M
	if ba != 19620436 {
		p = ba
		goto ag
	}
	ci = 0
	bb = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, _consts[13])) = bc
	if bc != 0 {
		goto E
	}
	Fn2323(m, 19620436)
	a = m.M
E:
	bd = 4
	cj = *(*int32)(unsafe.Add(a, uint32(c+bd)))
	be = 12
	ck = *(*int32)(unsafe.Add(a, uint32(cj+be)))
	cl = *(*int32)(unsafe.Add(a, uint32(h+bd)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+be)))
	*(*int32)(unsafe.Add(a, uint32(s))) = 16984757
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ck
	cn = *(*int32)(unsafe.Add(a, _consts[18]))
	co = Fn4454(m, cn, 17025835, s)
	a = m.M
	p = ci
ag:
	m.G0 = s + 16
	if p == 0 {
		u = h
		v = a0
		goto h
	}
	J = Fn547(m, p, 19674576)
	a = m.M
	if J == 0 {
		u = h
		v = p
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto F
	}
	Fn2323(m, p)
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
	Fn2323(m, h)
	a = m.M
G:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto H
	}
	Fn2323(m, c)
	a = m.M
H:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		i = J
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		i = J
		goto b
	}
	Fn2323(m, d)
	a = m.M
	i = J
	goto b
S:
	bo = Fn2328(m, l0)
	a = m.M
	if bo != 0 {
		t = bo
		goto T
	}
	U = 0
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		b = U
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		b = U
		goto a
	}
	Fn2323(m, i)
	a = m.M
	b = U
	goto a
}
func Fn2934(m *base.Module, l0 int32) {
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
		Fn4472(m, 16960343, b, 0)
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
	Fn2931(m, l0, J)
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
	Fn2323(m, c)
	a = m.M
b:
	Fn3649(m, l0)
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
	Fn2323(m, d)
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
	Fn2323(m, e)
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
	Fn2323(m, f)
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
	Fn2323(m, g)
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
	Fn2323(m, h)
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
	aM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[100])))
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
	Fn2582(m, aN)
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
	Fn2323(m, k)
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
	Fn2323(m, l)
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
	Fn2323(m, n)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	if aq != 0 {
		Fn1928(m, aq)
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
	Fn2323(m, o)
	a = m.M
k:
	aO = *(*int32)(unsafe.Add(a, uint32(l0+452)))
	Fn2582(m, aO)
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
	Fn2323(m, aj)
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
func Fn2962(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bn, f, c, ae, af, ag, ah, ai, bo, g, bp, bq, o, aj, br, bs int32
	var ak, F, bt, r, p, bu, e, u, bv, G, al, bw, bx, by, am, an int32
	var H, ao, bz, bA, l, q, v, bB, ap, bC, k, I, d, aq, ar, J int32
	var as, at, au, bD, bE, av, bF, w, aw, bG, bH, ax, bI, bJ, ay, K int32
	var L, n, bK, bL, az, bM, x, aA, bN, bO, aB, bP, bQ, aC, y, N int32
	var aD, aE, O, aF, bR, aG, P, aH, z, Q, bS, bT, aI, aJ, aK, b int32
	var bU, aL, aM, R, aN, aO, bV, bW, aP, S, aQ, T, bX, aR, aS, bY int32
	var bZ, b0, aT, b1, b2, b3, b4, h, aU, U, aV, b5, b6, b7, s, b8 int32
	var aW, A, b9, aX, aY, V, B, ca, W, aZ, X, a0, cb, a1, Y, a2 int32
	var a3, a4, a5, cc, cd, ce, a6, cf, a7, cg, i, a8, Z, a9, ch, ci int32
	var cj, t, ck, ba, C, cl, bb, bc, aa, D, cm, ab, bd, ac, be, cn int32
	var bf, ad, bg, bh, bi, bj, co, cp, cq, bk, cr, cs, E, bl, bm, j int32
	_, _, _, _, _, _, _, _, _, _ = bw, bx, bz, bA, bE, bT, b5, b6, ch, ci
	bn = m.G0
	f = bn - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if c == 0 {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
o:
	af = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if af == 19638356 {
		goto y
	}
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ag
	ah = 0
	ai = Fn2874(m, l0, 19716844, f+12, ag)
	a = m.M
	if ai < ah {
		q = ah
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = bo & -2
	if ai == 0 {
		goto z
	}
	bp = Fn903(m, g, l0)
	a = m.M
	q = bp
h:
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v&1 != 0 {
		k = q
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	ap = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	if ap != 0 {
		k = q
		goto i
	}
	Fn2323(m, v)
	a = m.M
	k = q
i:
	I = 0
	if k == I {
		b = I
		goto a
	}
	d = Fn590(m, k)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto p
	}
	Fn2323(m, k)
	a = m.M
p:
	if d == 0 {
		b = I
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if J != 0 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto q
	}
	Fn2323(m, d)
	a = m.M
q:
	au = 0
	bD = *(*int32)(unsafe.Add(a, _consts[18]))
	bE = Fn4454(m, bD, 16778124, au)
	a = m.M
	b = au
a:
	bU = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if c == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	if b != 0 {
		goto B
	}
	j = -1
b:
	m.G0 = f + 16
	return j
y:
	bC = Fn2997(m, l0)
	a = m.M
	k = bC
	goto i
z:
	bq = 0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = *(*int32)(unsafe.Add(a, uint32(g+4)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aj+85))))
	if br&8 == bq {
		goto C
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	ak = *(*int32)(unsafe.Add(a, uint32(g+bs)))
	if ak != 0 {
		goto D
	}
C:
	F = 0
	bt = Fn889(m, o, g, F, F, F)
	a = m.M
	q = bt
	goto h
D:
	r = 0
	p = m.T0[ak].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, r, r, r)
	a = m.M
	bu = m.G0
	e = bu - 64
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if p != 0 {
		goto E
	}
	if u == 0 {
		goto F
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if bv != 0 {
		l = 0
		goto c
	}
F:
	G = 0
	al = *(*int32)(unsafe.Add(a, _consts[101]))
	if g == G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	bw = Fn4459(m, o, al, 16854222, e+16)
	a = m.M
	l = G
c:
	m.G0 = e + 64
	q = l
	goto h
E:
	if u == 0 {
		l = p
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if by == 0 {
		l = p
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto r
	}
	Fn2323(m, p)
	a = m.M
r:
	H = 0
	ao = *(*int32)(unsafe.Add(a, _consts[101]))
	if g == H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = g
	bz = Fn4489(m, o, ao, 16794399, e+48)
	a = m.M
	l = H
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	bx = Fn4459(m, o, al, 16854176, e)
	a = m.M
	l = G
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = r
	bA = Fn4489(m, o, ao, 16794356, e+32)
	a = m.M
	l = H
	goto c
A:
	if af == 19638356 {
		b = d
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	if av != 0 {
		goto I
	}
	w = 19638760
J:
	aw = 16
	bG = *(*int32)(unsafe.Add(a, uint32(l0+aw)))
	bH = *(*int32)(unsafe.Add(a, uint32(w+aw)))
	if bG != bH {
		K = l0
		goto K
	}
	ax = 20
	bI = *(*int32)(unsafe.Add(a, uint32(l0+ax)))
	bJ = *(*int32)(unsafe.Add(a, uint32(w+ax)))
	if bI == bJ {
		goto L
	}
	ay = l0
M:
	K = ay
K:
	if 1 <= J {
		goto N
	}
	b = d
	goto a
I:
	bF = Fn2991(m, av)
	a = m.M
	w = bF
	goto J
L:
	ay = w
	goto M
N:
	L = 0
O:
	n = *(*int32)(unsafe.Add(a, uint32(d+16+L<<2)))
	bK = *(*int32)(unsafe.Add(a, uint32(n+4)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+84)))
	if bL <= -1 {
		goto P
	}
	z = 17021596
k:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	Q = 0
	bS = *(*int32)(unsafe.Add(a, _consts[18]))
	bT = Fn4454(m, bS, z, f)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		b = Q
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		b = Q
		goto a
	}
	Fn2323(m, d)
	a = m.M
	b = Q
	goto a
Q:
	b = d
	goto a
l:
	aK = L + 1
	if aK != J {
		L = aK
		goto O
	}
	goto Q
P:
	az = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if az != 0 {
		goto R
	}
	x = 19638760
S:
	aA = 16
	bN = *(*int32)(unsafe.Add(a, uint32(n+aA)))
	bO = *(*int32)(unsafe.Add(a, uint32(x+aA)))
	if bN != bO {
		y = n
		goto T
	}
	aB = 20
	bP = *(*int32)(unsafe.Add(a, uint32(n+aB)))
	bQ = *(*int32)(unsafe.Add(a, uint32(x+aB)))
	if bP == bQ {
		goto U
	}
	aC = n
V:
	y = aC
T:
	N = *(*int32)(unsafe.Add(a, uint32(K+172)))
	if N == 0 {
		goto W
	}
	aD = 17021633
	aE = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if aE < 1 {
		z = aD
		goto k
	}
	O = N + 16
	aF = aE
X:
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	if bR == y {
		goto l
	}
	aG = aF + -1
	if aG == 0 {
		z = aD
		goto k
	}
	O = O + 4
	aF = aG
	goto X
R:
	bM = Fn2991(m, az)
	a = m.M
	x = bM
	goto S
U:
	aC = x
	goto V
W:
	P = K
Y:
	if P == y {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(P+128)))
	if aH != 0 {
		P = aH
		goto Y
	}
	if y == 19638760 {
		goto l
	}
	z = 17021633
	goto k
B:
	if bU == c {
		goto Z
	}
	R = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aN {
		j = R
		goto b
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	if aO != 0 {
		j = R
		goto b
	}
	Fn2323(m, b)
	a = m.M
	j = R
	goto b
Z:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if bV&2 == 0 {
		goto s
	}
	bW = Fn4585(m, b)
	a = m.M
	if bW == 0 {
		goto t
	}
	aP = b + -8
	S = *(*int32)(unsafe.Add(a, uint32(aP)))
	if S == 0 {
		goto t
	}
	aQ = -4
	T = b + aQ
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	aR = bX & aQ
	*(*int32)(unsafe.Add(a, uint32(aR))) = S
	aS = S + 4
	bY = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bY&3 | aR
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(aP))) = bZ
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = b0 + 3824
	b1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = b1 + -1
	b2 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = b2 & 1
t:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b3 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1342177280
s:
	*(*int32)(unsafe.Add(a, uint32(l0+172))) = b
	b4 = m.G0
	h = b4 - 16
	m.G0 = h
	aU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aU == 19638356 {
		goto aa
	}
	U = 1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = U
	aV = 19716844
	b5 = Fn2868(m, aU, aV, h+12)
	a = m.M
	b6 = Fn2868(m, 19638356, aV, h+8)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	s = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if s&U != 0 {
		goto u
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto u
	}
	Fn2323(m, s)
	a = m.M
u:
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if A&1 != 0 {
		goto v
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	aX = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto v
	}
	Fn2323(m, A)
	a = m.M
v:
	if 1 < uint32(s^b7) {
		goto d
	}
aa:
	aY = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aY < 1 {
		goto f
	}
	V = 0
ab:
	B = *(*int32)(unsafe.Add(a, uint32(b+16+V<<2)))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(B+206))))
	if 29999 < uint32(ca) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if W == 0 {
		goto ac
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if aZ < 1 {
		goto d
	}
	X = W + 16
	a0 = aZ
ad:
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	if cb == B {
		goto m
	}
	a1 = a0 + -1
	if a1 == 0 {
		goto d
	}
	X = X + 4
	a0 = a1
	goto ad
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	cg = m.G0
	i = cg - 16
	m.G0 = i
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a8 == 19638356 {
		goto af
	}
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Z
	a9 = 19716844
	ch = Fn2868(m, a8, a9, i+12)
	a = m.M
	ci = Fn2868(m, 19638356, a9, i+8)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if t&Z != 0 {
		goto w
	}
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	ba = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto w
	}
	Fn2323(m, t)
	a = m.M
w:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if C&1 != 0 {
		goto x
	}
	cl = *(*int32)(unsafe.Add(a, uint32(C)))
	bb = cl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		goto x
	}
	Fn2323(m, C)
	a = m.M
x:
	if 1 < uint32(t^cj) {
		goto e
	}
af:
	bc = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	if bc < 1 {
		goto g
	}
	aa = 0
ag:
	D = *(*int32)(unsafe.Add(a, uint32(a7+16+aa<<2)))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(D+206))))
	if 29999 < uint32(cm) {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if ab == 0 {
		goto ah
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if bd < 1 {
		goto e
	}
	ac = ab + 16
	be = bd
ai:
	cn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cn == D {
		goto n
	}
	bf = be + -1
	if bf == 0 {
		goto e
	}
	ac = ac + 4
	be = bf
	goto ai
f:
	m.G0 = h + 16
	goto ae
d:
	a4 = l0 + 192
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 == 0 {
		goto aj
	}
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cd+a5&4095<<2)+uint32(_consts[102]))) = cc
aj:
	ce = 30000
	*(*uint16)(unsafe.Add(a, uint32(l0+206))) = uint16(ce)
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if cf&2 == a6 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+460))) = 0
	goto f
m:
	a3 = V + 1
	if a3 != aY {
		V = a3
		goto ab
	}
	goto f
ac:
	Y = l0
ak:
	if Y == B {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(Y+128)))
	if a2 != 0 {
		Y = a2
		goto ak
	}
	if B != 19638760 {
		goto d
	}
	goto m
al:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if cs&2 != 0 {
		goto am
	}
	Fn2854(m, l0)
	a = m.M
am:
	if l1 == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	j = 1
	goto b
g:
	m.G0 = i + 16
	goto al
e:
	bi = l0 + 192
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj == 0 {
		goto ao
	}
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cp+bj&4095<<2)+uint32(_consts[102]))) = co
ao:
	cq = 30000
	*(*uint16)(unsafe.Add(a, uint32(l0+206))) = uint16(cq)
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if cr&2 == bk {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+460))) = 0
	goto g
n:
	bh = aa + 1
	if bh != bc {
		aa = bh
		goto ag
	}
	goto g
ah:
	ad = l0
ap:
	if ad == D {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ad+128)))
	if bg != 0 {
		ad = bg
		goto ap
	}
	if D != 19638760 {
		goto e
	}
	goto n
an:
	E = 1
	if c == 0 {
		j = E
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		j = E
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		j = E
		goto b
	}
	Fn2323(m, c)
	a = m.M
	j = E
	goto b
}
func Fn3257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a4, t, a5, u, a6, R, v, a7, w, j, S, T, U, V, x, W int32
	var X, Y, y, Z, aa, a8, p, ab, b, ac, a9, ba, ad, ae, af, q int32
	var ag, ah, bb, ai, h, bc, aj, ak, al, am, an, ao, ap, aq, ar, bd int32
	var as, z, at, be, bf, bg, bh, au, bi, g, A, bj, bk, B, av, aw int32
	var ax, k, l, bl, ay, bm, C, bn, bo, az, aA, D, E, aB, aC, aD int32
	var n, o, bp, F, bq, br, bs, aE, aF, G, H, I, r, aG, aH, J int32
	var K, aI, bt, aJ, aK, aL, aM, aN, c, d, bu, aO, bv, aP, bw, bx int32
	var by, bz, bA, bB, aQ, L, N, s, aR, aS, O, P, aT, bC, aU, aV int32
	var aW, aX, aY, e, f, bD, aZ, bE, a0, bF, a1, bG, a2, bH, bI, bJ int32
	var bK, a3, i, Q int32
	if l2 != -1 {
		b = l2
		goto i
	}
	if l1&3 == 0 {
		j = l1
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a4 != 0 {
		goto j
	}
	ab = l1 - l1
k:
	b = ab
i:
	ac = 0
	if b == ac {
		Q = ac
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a9 != 0 {
		goto e
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0+32))))
	if ba != 0 {
		goto e
	}
	if b != 1 {
		goto l
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	ae = ad & 255
	if ad < 0 {
		goto m
	}
	af = ae*24 + 19724404
n:
	h = af
f:
	if h != 0 {
		goto o
	}
	return -1
c:
	ab = p - l1
	goto k
b:
	S = j + -5
	T = j + -4
p:
	U = 4
	V = S + U
	x = T + U
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = x
		goto p
	}
	Y = V
	y = x
q:
	Z = 1
	aa = Y + Z
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if a8 != 0 {
		Y = aa
		y = y + Z
		goto q
	}
	p = aa
	goto c
j:
	t = l1 + 1
	if t&3 == 0 {
		j = t
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a5 == 0 {
		p = t
		goto c
	}
	u = l1 + 2
	if u&3 == 0 {
		j = u
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a6 == 0 {
		p = u
		goto c
	}
	R = 3
	v = l1 + R
	if v&R == 0 {
		j = v
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a7 == 0 {
		p = v
		goto c
	}
	w = l1 + 4
	if w&3 != 0 {
		p = w
		goto c
	}
	j = w
	goto b
d:
	return Q
e:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(bf) < 127 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b <= bg-bh {
		goto s
	}
r:
	au = -1
	bi = Fn3247(m, l0, b, 127)
	a = m.M
	if bi == au {
		Q = au
		goto d
	}
s:
	g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch bj + -1 {
	default:
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	}
	if b == 0 {
		goto w
	}
	base.MemoryCopy(m, A+g, l1, b)
w:
	bk = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = bk
a:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = i + b
	Q = 0
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+33))) = uint8(bc)
	aj = h + 16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak&64 != 0 {
		ap = 127
		goto x
	}
	al = 2
	am = int32(uint32(ak)>>(uint(al)%32)) & 7
	if am == al {
		goto y
	}
	an = 1114111
z:
	if am == 1 {
		goto A
	}
	ao = an
B:
	ap = ao
x:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aq&32 == 0 {
		goto C
	}
	if aq&64 != 0 {
		goto D
	}
	ar = 28
E:
	as = h + ar
F:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = z
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = as
	at = l0 + 20
	be = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = be + b
	return z
l:
	q = Fn3297(m, b, 127)
	a = m.M
	if q != 0 {
		goto G
	}
	h = 0
	goto f
m:
	af = ae<<5 + 19723380
	goto n
G:
	ag = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if ag&32 == 0 {
		goto H
	}
	if ag&64 != 0 {
		goto I
	}
	ah = 28
J:
	ai = q + ah
K:
	if b == 0 {
		goto L
	}
	base.MemoryCopy(m, ai, l1, b)
L:
	h = q
	goto f
H:
	bb = *(*int32)(unsafe.Add(a, uint32(q+28)))
	ai = bb
	goto K
I:
	ah = 20
	goto J
y:
	an = 65535
	goto z
A:
	ao = 255
	goto B
C:
	bd = *(*int32)(unsafe.Add(a, uint32(h+28)))
	as = bd
	goto F
D:
	ar = 20
	goto E
g:
	if uint32(B) <= uint32(s) {
		i = g
		goto a
	}
	aR = B - L
	aS = aR & 7
	if aS != 0 {
		goto M
	}
	aX = N
	aY = s
N:
	if 4294967288 < uint32(L-B) {
		i = g
		goto a
	}
	e = aX
	f = aY
O:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bD)
	aZ = 2
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	*(*uint16)(unsafe.Add(a, uint32(e+aZ))) = uint16(bE)
	a0 = 4
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f+aZ))))
	*(*uint16)(unsafe.Add(a, uint32(e+a0))) = uint16(bF)
	a1 = 6
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	*(*uint16)(unsafe.Add(a, uint32(e+a1))) = uint16(bG)
	a2 = 8
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f+a0))))
	*(*uint16)(unsafe.Add(a, uint32(e+a2))) = uint16(bH)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	*(*uint16)(unsafe.Add(a, uint32(e+10))) = uint16(bI)
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(f+a1))))
	*(*uint16)(unsafe.Add(a, uint32(e+12))) = uint16(bJ)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	*(*uint16)(unsafe.Add(a, uint32(e+14))) = uint16(bK)
	a3 = f + a2
	if a3 != s+aR {
		e = e + 16
		f = a3
		goto O
	}
	i = g
	goto a
h:
	if uint32(E) <= uint32(r) {
		i = g
		goto a
	}
	aG = E - H
	aH = aG & 7
	if aH != 0 {
		goto P
	}
	aM = I
	aN = r
Q:
	if 4294967288 < uint32(H-E) {
		i = g
		goto a
	}
	c = aM
	d = aN
R:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	aO = 4
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	*(*int32)(unsafe.Add(a, uint32(c+aO))) = bv
	aP = 8
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	*(*int32)(unsafe.Add(a, uint32(c+aP))) = bw
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bx
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d+aO))))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = by
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = bz
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = bA
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bB
	aQ = d + aP
	if aQ != r+aG {
		c = c + 32
		d = aQ
		goto R
	}
	i = g
	goto a
u:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	E = l1 + b
	aB = A + g<<2
	aC = l1 + b&-4
	if uint32(l1) < uint32(aC) {
		goto S
	}
	H = l1
	I = aB
	r = l1
	goto h
t:
	B = l1 + b
	av = A + g<<1
	aw = l1 + b&-4
	if !(uint32(l1) < uint32(aw)) {
		L = l1
		N = av
		s = l1
		goto g
	}
	ax = l1
	k = av
	l = l1
T:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bl)
	ay = 2
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	*(*uint16)(unsafe.Add(a, uint32(k+ay))) = uint16(bm)
	C = 4
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l+ay))))
	*(*uint16)(unsafe.Add(a, uint32(k+C))) = uint16(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	*(*uint16)(unsafe.Add(a, uint32(k+6))) = uint16(bo)
	az = ax + C
	aA = k + 8
	D = l + C
	if uint32(D) < uint32(aw) {
		ax = az
		k = aA
		l = D
		goto T
	}
	L = az
	N = aA
	s = D
	goto g
S:
	aD = l1
	n = aB
	o = l1
U:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	F = 4
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	*(*int32)(unsafe.Add(a, uint32(n+F))) = bq
	br = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = br
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = bs
	aE = aD + F
	aF = n + 16
	G = o + F
	if uint32(G) < uint32(aC) {
		aD = aE
		n = aF
		o = G
		goto U
	}
	H = aE
	I = aF
	r = G
	goto h
P:
	J = I
	K = r
	aI = aH
V:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	aJ = J + 4
	aK = K + 1
	aL = aI + -1
	if aL != 0 {
		J = aJ
		K = aK
		aI = aL
		goto V
	}
	aM = aJ
	aN = aK
	goto Q
M:
	O = N
	P = s
	aT = aS
W:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(bC)
	aU = O + 2
	aV = P + 1
	aW = aT + -1
	if aW != 0 {
		O = aU
		P = aV
		aT = aW
		goto W
	}
	aX = aU
	aY = aV
	goto N
}
func Fn3318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, am, an, ao, N, ap, aq, ar, O, t, z, A, B, l, aZ, c int32
	var a0, as, at, a1, a2, a3, a4, a5, a6, d, u, au, a7, av, a8, aw int32
	var P, n, i, a9, g, v, ax, ba, bb, bc, bd, C, Q, D, be, bf int32
	var bg, bh, ay, j, R, S, bi, bj, bk, bl, E, F, T, U, w, G int32
	var x, V, H, az, aA, W, I, aB, aC, X, aD, h, aE, Y, aF, aG int32
	var aH, Z, y, J, K, L, o, bm, bn, bo, e, bp, aI, aJ, bq, br int32
	var aa, bs, bt, bu, bv, b, aK, aL, bw, ab, p, q, bx, aM, by, bz int32
	var bA, aN, ac, ad, aO, ae, af, bB, aP, ag, aQ, aR, bC, ah, r, s int32
	var bD, aS, bE, aT, bF, bG, aU, ai, aj, aV, ak, al, bH, aW, aX, bI int32
	var aY, k int32
	switch l1 {
	case 0:
		k = 19697544
		goto b
	case 1:
		goto k
	default:
	}
	aw = 2
	P = l1 << (uint(aw) % 32)
	n = l0 + P
	i = l0 + l1&1073741820<<(uint(aw)%32)
	a9 = base.B2i32(uint32(i) <= uint32(l0))
	if a9 == 0 {
		goto l
	}
	w = l0
	G = -128
	x = 127
e:
	if uint32(n) <= uint32(w) {
		h = x
		goto c
	}
	V = w
	H = G
	az = x
m:
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	if aA&H == 0 {
		aC = H
		X = az
		goto i
	}
	W = H
n:
	if W != -128 {
		goto o
	}
	I = -256
	aB = 255
p:
	if I&aA == 0 {
		aC = I
		X = aB
		goto i
	}
	W = I
	goto n
b:
	return k
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 255 < uint32(f) {
		goto q
	}
	if uint32(f) < 128 {
		goto r
	}
	am = f<<5 + 19723380
s:
	return am
q:
	an = 1
	if 128 <= uint32(f) {
		goto t
	}
	ao = 1
	t = 20
	z = ao
	A = 0
	B = 64
	l = ao
f:
	if uint32(an) < uint32(int32(uint32(t^2147483647)>>(uint(base.I32_ctz(l))%32))) {
		goto u
	}
	aZ = Fn4493(m)
	a = m.M
	d = aZ
d:
	if d != 0 {
		goto v
	}
	return 0
r:
	am = f*24 + 19724404
	goto s
v:
	u = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if u&28 != 8 {
		goto w
	}
	if u&32 == 0 {
		goto x
	}
	if u&64 != 0 {
		goto y
	}
	au = 28
z:
	*(*uint16)(unsafe.Add(a, uint32(d+au))) = uint16(f)
	return d
A:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4467(m, a6, 16782867)
	a = m.M
	d = a5
	goto d
t:
	N = 28
	if !(256 <= uint32(f)) {
		ap = 1
		aq = 0
		t = N
		z = ap
		A = aq
		B = aq
		l = ap
		goto f
	}
	if !(65536 <= uint32(f)) {
		ar = 0
		t = N
		z = ar
		A = 1
		B = ar
		l = 2
		goto f
	}
	if 1114112 <= uint32(f) {
		goto A
	}
	O = 0
	t = N
	z = O
	A = O
	B = O
	l = 4
	goto f
u:
	c = Fn2589(m, t+l*2)
	a = m.M
	if c == 0 {
		a0 = Fn4493(m)
		a = m.M
		d = a0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19646544
	as = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = as + 1
B:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = an
	at = c + 16
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = a1&-256 | l<<2 | B | 32
	if !(127 < uint32(f)) {
		a2 = 0
		*(*uint8)(unsafe.Add(a, uint32(c+21))) = uint8(a2)
		d = c
		goto d
	}
	if z != 0 {
		a3 = 0
		*(*uint8)(unsafe.Add(a, uint32(c+29))) = uint8(a3)
		*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
		d = c
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
	if A != 0 {
		a4 = 0
		*(*uint16)(unsafe.Add(a, uint32(c+30))) = uint16(a4)
		d = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 0
	d = c
	goto d
w:
	if u&32 == 0 {
		goto C
	}
	if u&64 != 0 {
		goto D
	}
	av = 28
E:
	*(*int32)(unsafe.Add(a, uint32(d+av))) = f
	return d
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*uint16)(unsafe.Add(a, uint32(a7))) = uint16(f)
	return d
y:
	au = 20
	goto z
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = f
	return d
D:
	av = 20
	goto E
c:
	if l1 != 0 {
		goto F
	}
	b = 19697544
a:
	if b != 0 {
		goto G
	}
	return 0
l:
	g = l0
	v = -128
	ax = 127
H:
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bd = *(*int32)(unsafe.Add(a, uint32(g+12)))
	C = ba | bb | bc | bd
	if C&v != 0 {
		goto I
	}
	E = v
	F = ax
	T = g
j:
	U = T + 16
	if uint32(i) <= uint32(U) {
		w = U
		G = E
		x = F
		goto e
	}
	g = U
	v = E
	ax = F
	goto H
J:
	w = S
	G = -65536
	x = 65535
	goto e
I:
	Q = 1114111
	if v == -128 {
		goto K
	}
	if v != -65536 {
		j = g
		R = C
		goto g
	}
	h = Q
	goto c
L:
	E = -256
	F = 255
	T = D
	goto j
g:
	if 65536 <= uint32(R) {
		h = Q
		goto c
	}
	S = j + 16
	if uint32(i) <= uint32(S) {
		goto J
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j+20)))
	bj = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bk = *(*int32)(unsafe.Add(a, uint32(j+24)))
	bl = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if 65536 <= uint32(bi|bj|bk|bl) {
		h = Q
		goto c
	}
	E = -65536
	F = 65535
	T = S
	goto j
K:
	if 256 <= uint32(C) {
		j = g
		R = C
		goto g
	}
	D = g + 16
	if !(uint32(D) < uint32(i)) {
		w = D
		G = -256
		x = 255
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(g+20)))
	bf = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bg = *(*int32)(unsafe.Add(a, uint32(g+24)))
	bh = *(*int32)(unsafe.Add(a, uint32(g+28)))
	ay = be | bf | bg | bh
	if uint32(ay) < 256 {
		goto L
	}
	j = D
	R = ay
	goto g
M:
	h = X
	goto c
i:
	aD = V + 4
	if uint32(aD) < uint32(n) {
		V = aD
		H = aC
		az = X
		goto m
	}
	goto M
N:
	h = 1114111
	goto c
o:
	if W == -65536 {
		goto N
	}
	I = -65536
	aB = 65535
	goto p
G:
	if 255 < uint32(h) {
		goto O
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aK&32 == 0 {
		goto P
	}
	if aK&64 != 0 {
		goto Q
	}
	aL = 28
R:
	ab = b + aL
S:
	if uint32(i) <= uint32(l0) {
		ad = l0
		aO = ab
		goto T
	}
	p = l0
	q = ab
U:
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bx)
	aM = 4
	by = *(*int32)(unsafe.Add(a, uint32(p+aM)))
	*(*uint8)(unsafe.Add(a, uint32(q+1))) = uint8(by)
	bz = *(*int32)(unsafe.Add(a, uint32(p+8)))
	*(*uint8)(unsafe.Add(a, uint32(q+2))) = uint8(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*uint8)(unsafe.Add(a, uint32(q+3))) = uint8(bA)
	aN = q + aM
	ac = p + 16
	if uint32(ac) < uint32(i) {
		p = ac
		q = aN
		goto U
	}
	ad = ac
	aO = aN
T:
	if uint32(n) <= uint32(ad) {
		k = b
		goto b
	}
	ae = ad
	af = aO
V:
	bB = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(bB)
	aP = ae + 4
	if uint32(aP) < uint32(n) {
		ae = aP
		af = af + 1
		goto V
	}
	k = b
	goto b
F:
	if 128 <= uint32(h) {
		goto W
	}
	aE = 1
	y = 20
	J = aE
	K = 0
	L = 64
	o = aE
h:
	if -1 < l1 {
		goto X
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4467(m, bn, 16782917)
	a = m.M
	b = bm
	goto a
Y:
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4467(m, bv, 16782867)
	a = m.M
	b = bu
	goto a
W:
	Y = 28
	if !(256 <= uint32(h)) {
		aF = 1
		aG = 0
		y = Y
		J = aF
		K = aG
		L = aG
		o = aF
		goto h
	}
	if !(65536 <= uint32(h)) {
		aH = 0
		y = Y
		J = aH
		K = 1
		L = aH
		o = 2
		goto h
	}
	if 1114112 <= uint32(h) {
		goto Y
	}
	Z = 0
	y = Y
	J = Z
	K = Z
	L = Z
	o = 4
	goto h
X:
	if !(uint32(l1) < uint32(int32(uint32(y^2147483647)>>(uint(base.I32_ctz(o))%32)))) {
		bo = Fn4493(m)
		a = m.M
		b = bo
		goto a
	}
	e = Fn2589(m, y+o*(l1+1))
	a = m.M
	if e == 0 {
		bp = Fn4493(m)
		a = m.M
		b = bp
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19646544
	aI = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < aI {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = aI + 1
Z:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l1
	aJ = e + 16
	bq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bq&-256 | o<<2 | L | 32
	if !(127 < uint32(h)) {
		br = 0
		*(*uint8)(unsafe.Add(a, uint32(e+20+l1))) = uint8(br)
		b = e
		goto a
	}
	aa = e + 28
	if J != 0 {
		bs = 0
		*(*uint8)(unsafe.Add(a, uint32(aa+l1))) = uint8(bs)
		*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
		b = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
	if K != 0 {
		bt = 0
		*(*uint16)(unsafe.Add(a, uint32(aa+l1<<1))) = uint16(bt)
		b = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aa+l1<<2))) = 0
	b = e
	goto a
O:
	ag = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aQ = ag & 32
	if 65535 < uint32(h) {
		goto aa
	}
	if aQ == 0 {
		goto ab
	}
	if ag&64 != 0 {
		goto ac
	}
	aR = 28
ad:
	ah = b + aR
ae:
	if uint32(i) <= uint32(l0) {
		aj = l0
		aV = ah
		goto af
	}
	r = l0
	s = ah
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bD)
	aS = 4
	bE = *(*int32)(unsafe.Add(a, uint32(r+aS)))
	*(*uint16)(unsafe.Add(a, uint32(s+2))) = uint16(bE)
	aT = 8
	bF = *(*int32)(unsafe.Add(a, uint32(r+aT)))
	*(*uint16)(unsafe.Add(a, uint32(s+aS))) = uint16(bF)
	bG = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*uint16)(unsafe.Add(a, uint32(s+6))) = uint16(bG)
	aU = s + aT
	ai = r + 16
	if uint32(ai) < uint32(i) {
		r = ai
		s = aU
		goto ag
	}
	aj = ai
	aV = aU
af:
	if uint32(n) <= uint32(aj) {
		k = b
		goto b
	}
	ak = aj
	al = aV
ah:
	bH = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(bH)
	aW = ak + 4
	if uint32(aW) < uint32(n) {
		ak = aW
		al = al + 2
		goto ah
	}
	k = b
	goto b
P:
	bw = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ab = bw
	goto S
Q:
	aL = 20
	goto R
aa:
	if aQ == 0 {
		goto ai
	}
	if ag&64 != 0 {
		goto aj
	}
	aX = 28
ak:
	aY = b + aX
al:
	if P == 0 {
		k = b
		goto b
	}
	base.MemoryCopy(m, aY, l0, P)
	k = b
	goto b
ab:
	bC = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ah = bC
	goto ae
ac:
	aR = 20
	goto ad
ai:
	bI = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aY = bI
	goto al
aj:
	aX = 20
	goto ak
}
func Fn3415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	az = Fn3363(m, l0, l2, 256)
	a = m.M
	f = az
a:
	m.G0 = b + 32
	return f
r:
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g == 0 {
		aA = *(*int32)(unsafe.Add(a, _consts[104]))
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
	c = Fn774(m, g, y)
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
	Fn2323(m, w)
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
	if aC == 19647344 {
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
	aG = Fn3416(m, A, l1, c, b+16)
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
	Fn2323(m, r)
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
	Fn2323(m, s)
	a = m.M
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a7 = Fn776(m, c, a6)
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
	Fn2323(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[105])))
	if a8 != 0 {
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[105]))) = 1
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[106]))) = c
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
	Fn2323(m, t)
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
	Fn4467(m, aQ, 16984571)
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
	aH = Fn3417(m, l0, b+20, l1, b+24, b+12, b+28, l2, c, b+16)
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
	a1 = Fn3417(m, l0, b+20, l1, b+24, b+12, b+28, l2, c, b+16)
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
	aU = Fn673(m, q, k)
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
	G = Fn670(m, 0, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	if G != 0 {
		goto Z
	}
	i = -1
	goto b
X:
	aV = Fn816(m, p, k)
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
	H = Fn770(m, 0, k)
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
	Fn2582(m, c)
	a = m.M
	goto l
}
func Fn3435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, T, U, V, l, n, f, W, X, Y, o, k, p, Z, aH, c int32
	var h, q, aa, aI, b, e, d, aJ, aK, aL, r, aM, aN, aO, s, ab int32
	var i, t, aP, aQ, aR, u, aS, aT, aU, v, ac, w, x, aV, aW, y int32
	var ad, ae, z, A, aX, aY, af, ag, ah, B, C, aZ, a0, ai, aj, ak int32
	var al, D, E, F, G, am, a1, a2, a3, H, a4, an, ao, ap, aq, ar int32
	var I, J, a5, a6, as, at, au, av, K, L, a7, a8, aw, ax, N, O int32
	var P, ay, az, aA, aB, aC, Q, aD, aE, R, S, a9, ba, aF, aG, g int32
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j < l3 {
		l = j
		goto c
	}
	if l3 <= -1 {
		goto j
	}
	l = l3
c:
	n = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	W = l - f
	X = j + l2
	if n < X {
		goto k
	}
	Y = n
l:
	if l2 < 0 {
		goto m
	}
	o = l2
n:
	if W < o {
		g = n
		goto a
	}
	k = 1
	if f == 0 {
		g = k
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if p&32 == 0 {
		goto o
	}
	if p&64 != 0 {
		goto p
	}
	Z = 28
q:
	c = l0 + Z
r:
	h = int32(uint32(p)>>2) & 7
	q = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if q&32 == 0 {
		goto s
	}
	if q&64 != 0 {
		goto t
	}
	aa = 28
u:
	b = l1 + aa
v:
	e = int32(uint32(q)>>2) & 7
	if 0 < l4 {
		goto w
	}
	d = o
x:
	switch h + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+d<<2)))
	r = aL
d:
	switch e + -1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	s = aO
e:
	if r != s {
		goto b
	}
	ab = -1
	i = f + ab
	t = d + i
	switch h + ab {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+t<<2)))
	u = aR
f:
	switch e + -1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+i<<2)))
	v = aU
g:
	if u != v {
		goto b
	}
	if h == e {
		goto G
	}
	if i < 2 {
		g = k
		goto a
	}
	switch h + -1 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	switch e + -1 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	aD = 4
	aE = f + -2
	R = d<<2 + c + aD
	S = b + aD
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if a9 != ba {
		goto b
	}
	aF = 4
	aG = aE + -1
	if aG != 0 {
		aE = aG
		R = R + aF
		S = S + aF
		goto L
	}
	g = k
a:
	return g
j:
	T = j + l3
	U = 0
	if U < T {
		goto M
	}
	V = U
N:
	l = V
	goto c
M:
	V = T
	goto N
k:
	Y = X
	goto l
m:
	o = Y
	goto n
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	c = aH
	goto r
p:
	Z = 20
	goto q
s:
	aI = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	b = aI
	goto v
t:
	aa = 20
	goto u
w:
	d = W
	goto x
z:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c+d<<1))))
	r = aK
	goto d
y:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+d))))
	r = aJ
	goto d
B:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	s = aN
	goto e
A:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	s = aM
	goto e
b:
	g = 0
	goto a
D:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+t<<1))))
	u = aQ
	goto f
C:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c+t))))
	u = aP
	goto f
F:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b+i<<1))))
	v = aT
	goto g
E:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
	v = aS
	goto g
G:
	ax = h * f
	N = 0
	if ax == N {
		Q = N
		goto h
	}
	O = c + h*d
	P = b
	ay = ax
O:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if az != aA {
		goto P
	}
	aB = 1
	aC = ay + -1
	if aC != 0 {
		O = O + aB
		P = P + aB
		ay = aC
		goto O
	}
	Q = N
h:
	return base.B2i32(Q == 0)
I:
	ak = 2
	al = 1
	D = b + 4
	E = d<<(uint(al)%32) + c + ak
	F = b + ak
	G = b + al
	am = f + -2
Q:
	switch e + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	H = a3
i:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if H != a4 {
		goto b
	}
	an = 2
	ao = 1
	ap = am + -1
	if ap != 0 {
		D = D + 4
		E = E + an
		F = F + an
		G = G + ao
		am = ap
		goto Q
	}
	g = ao
	goto a
H:
	switch e + -1 {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
	ah = f + -2
	B = d + c + 1
	C = b + 4
V:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aZ != a0 {
		goto b
	}
	ai = 1
	aj = ah + -1
	if aj != 0 {
		ah = aj
		B = B + ai
		C = C + 4
		goto V
	}
	g = ai
	goto a
U:
	ae = f + -2
	z = d + c + 1
	A = b + 2
W:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aX != aY {
		goto b
	}
	af = 1
	ag = ae + -1
	if ag != 0 {
		ae = ag
		z = z + af
		A = A + 2
		goto W
	}
	g = af
	goto a
T:
	ac = e ^ -1 + f
	w = c + (d + e)
	x = b + e
X:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aV != aW {
		goto b
	}
	y = 1
	ad = ac + -1
	if ad != 0 {
		ac = ad
		w = w + y
		x = x + y
		goto X
	}
	g = y
	goto a
R:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	H = a2
	goto i
S:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	H = a1
	goto i
K:
	au = 2
	av = f + -2
	K = d<<(uint(au)%32) + c + 4
	L = b + au
Y:
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if a7 != a8 {
		goto b
	}
	aw = av + -1
	if aw != 0 {
		av = aw
		K = K + 4
		L = L + 2
		goto Y
	}
	g = k
	goto a
J:
	aq = 2
	ar = e ^ -1 + f
	I = c + (d<<(uint(aq)%32) + e<<(uint(aq)%32))
	J = b + e
Z:
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if a5 != a6 {
		goto b
	}
	as = 1
	at = ar + -1
	if at != 0 {
		ar = at
		I = I + 4
		J = J + as
		goto Z
	}
	g = as
	goto a
P:
	Q = az - aA
	goto h
}
func Fn4142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bV, bW, b, Q, A, R, S, aE, aF, aG, T, aH, bX, aI, U, V int32
	var aJ, aK, W, X, B, bY, l, i, bZ, b0, b1, b2, b3, b4, aL, v int32
	var aM, aN, Y, C, Z, aO, aP, aa, ab, aQ, aR, aS, ac, aT, aU, p int32
	var ad, q, b5, b6, b7, b8, n, aV, b9, aW, aX, aY, g, ae, aZ, a0 int32
	var ca, D, a1, cb, cc, cd, ce, cf, a2, E, cg, af, ag, ah, ai, h int32
	var w, aj, a3, ch, a4, ci, a5, cj, a6, ck, a7, cl, a8, cm, F, a9 int32
	var ba, bb, bc, cn, co, bd, be, cp, ak, bf, bg, cq, bh, al, cr, d int32
	var G, cs, ct, cu, H, cv, am, I, an, ao, bi, bj, bk, ap, bl, cw int32
	var bm, aq, ar, bn, as, at, J, cx, o, j, cy, cz, cA, cB, cC, cD int32
	var bo, x, bp, bq, au, K, av, br, bs, aw, ax, bt, bu, bv, ay, bw int32
	var bx, r, by, L, s, cE, N, bz, bA, bB, cF, bC, bD, cG, bE, bF int32
	var cH, bG, bH, cI, c, bI, bJ, cJ, cK, t, cL, cM, bK, bL, bM, az int32
	var y, bN, z, bO, cN, aA, cO, aB, u, bP, bQ, cP, bR, cQ, cR, cS int32
	var cT, aC, k, cU, bS, bT, bU, aD, cV, e, O, cW, cX, cY, P, cZ int32
	var c0, c1, f int32
	_, _, _, _, _, _ = b0, b4, cf, cz, cD, c1
	bV = 0
	bW = m.G0
	b = bW - 64
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	A = *(*int32)(unsafe.Add(a, _consts[107]))
	if Q == A {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q+172)))
	if R != 0 {
		goto A
	}
	S = Q
B:
	if S != A {
		goto C
	}
	V = 1
l:
	if V == 0 {
		goto D
	}
z:
	aJ = 40
	aK = b + aJ
	W = b + 60
	X = b + 56
	B = b + 52
	bY = m.G0
	l = bY - 32
	m.G0 = l
	i = *(*int32)(unsafe.Add(a, uint32(l1+aJ)))
	if i != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 16799253
	bZ = *(*int32)(unsafe.Add(a, _consts[18]))
	b0 = Fn4454(m, bZ, 16793923, l)
	a = m.M
	p = -1
c:
	m.G0 = l + 32
	if p < 0 {
		f = bV
		goto a
	}
	ad = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if -1 < q {
		goto F
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4467(m, b6, 16883995)
	a = m.M
	g = b5
f:
	if g != 0 {
		goto G
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aZ {
		f = ad
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = a0
	if a0 != 0 {
		f = ad
		goto a
	}
	Fn2323(m, ae)
	a = m.M
	f = ad
a:
	m.G0 = b + 64
	return f
D:
	cv = 0
	am = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	I = *(*int32)(unsafe.Add(a, _consts[108]))
	if am == I {
		goto H
	}
	an = *(*int32)(unsafe.Add(a, uint32(am+172)))
	if an != 0 {
		goto I
	}
	ao = am
J:
	if ao != I {
		goto K
	}
	ar = 1
m:
	if ar == 0 {
		goto L
	}
H:
	bn = b + 60
	as = b + 56
	at = b + 52
	J = b + 48
	cx = m.G0
	o = cx - 32
	m.G0 = o
	j = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if j != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 16799253
	cy = *(*int32)(unsafe.Add(a, _consts[18]))
	cz = Fn4454(m, cy, 16793923, o)
	a = m.M
	r = -1
d:
	m.G0 = o + 32
	if r < 0 {
		f = cv
		goto a
	}
	by = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if s < 1 {
		c = by
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	N = L + cE
	bz = int32(*(*int8)(unsafe.Add(a, uint32(N+16))))
	if -1 < bz {
		c = by
		goto e
	}
	bA = 4
	if s < bA {
		goto N
	}
	bB = bA
O:
	cF = bz&255 | 56320
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(cF)
	bC = 1
	if s == bC {
		goto g
	}
	bD = int32(*(*int8)(unsafe.Add(a, uint32(N+17))))
	if -1 < bD {
		c = bC
		goto e
	}
	cG = bD&255 | 56320
	*(*uint16)(unsafe.Add(a, uint32(b)+42)) = uint16(cG)
	bE = 2
	if s == bE {
		goto g
	}
	bF = int32(*(*int8)(unsafe.Add(a, uint32(N+18))))
	if -1 < bF {
		c = bE
		goto e
	}
	cH = bF&255 | 56320
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(cH)
	bG = 3
	if s == bG {
		goto g
	}
	bH = int32(*(*int8)(unsafe.Add(a, uint32(N+19))))
	if -1 < bH {
		c = bG
		goto e
	}
	cI = bH&255 | 56320
	*(*uint16)(unsafe.Add(a, uint32(b)+46)) = uint16(cI)
g:
	c = bB
e:
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		goto n
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bJ
	if bJ != 0 {
		goto n
	}
	Fn2323(m, L)
	a = m.M
n:
	if c != 0 {
		goto P
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cK = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4458(m, cK, cJ, l1)
	a = m.M
	f = 0
	goto a
h:
	V = U
	goto l
A:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if aG < 1 {
		U = aF
		goto h
	}
	T = R + 16
	aH = aG
Q:
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	if bX == A {
		goto R
	}
	aI = aH + -1
	if aI == 0 {
		U = aF
		goto h
	}
	T = T + 4
	aH = aI
	goto Q
S:
	U = base.B2i32(A == 19638760)
	goto h
C:
	aE = *(*int32)(unsafe.Add(a, uint32(S+128)))
	if aE != 0 {
		S = aE
		goto B
	}
	goto S
R:
	V = 1
	goto l
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+84)))
	if b2&268435456 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(l)+20)) = 16878777
		b3 = *(*int32)(unsafe.Add(a, _consts[18]))
		b4 = Fn4454(m, b3, 16834694, l+16)
		a = m.M
		p = -1
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aL + 1
T:
	v = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if W|B == 0 {
		Z = -1
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	aN = 0
	if aN < aM {
		goto U
	}
	Y = aN
V:
	if Y < v {
		goto W
	}
	C = v - base.B2i32(v != 0)
X:
	if W == 0 {
		Z = C
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = C
	Z = C
o:
	if X|B == 0 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	aP = 1
	if aP < aO {
		goto Y
	}
	aa = aP
Z:
	if aa < v {
		goto aa
	}
	ab = v
ab:
	if X == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ab
ac:
	if B == 0 {
		goto p
	}
	aQ = ab - Z
	aR = 0
	if aR < aQ {
		goto ad
	}
	aS = aR
ae:
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
p:
	if aK == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = i
	p = 0
	goto c
U:
	Y = aM
	goto V
W:
	C = Y
	goto X
Y:
	aa = aO
	goto Z
aa:
	ab = aa
	goto ab
ad:
	aS = aQ
	goto ae
af:
	ac = 0
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		p = ac
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		p = ac
		goto c
	}
	Fn2323(m, i)
	a = m.M
	p = ac
	goto c
G:
	ca = m.G0
	D = ca - 16
	m.G0 = D
	a1 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(a1+87))))
	if cb&8 != 0 {
		goto ag
	}
	cc = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	*(*int32)(unsafe.Add(a, uint32(D))) = cc
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[18]))
	cf = Fn4454(m, ce, 16920993, D)
	a = m.M
	a2 = cd
ah:
	m.G0 = D + 16
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cg <= E {
		goto q
	}
	af = a2
	ag = E
	ah = E << 1
	ai = E << 2
ai:
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	w = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aj = w & 32
	switch int32(uint32(w)>>2)&7 + -1 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
	if aj == 0 {
		goto al
	}
	if w&64 != 0 {
		goto am
	}
	a7 = 28
an:
	a8 = h + a7
ao:
	cm = *(*int32)(unsafe.Add(a, uint32(a8+ai)))
	F = cm
r:
	if F&-128 == 56448 {
		goto ap
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto s
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto s
	}
	Fn2323(m, h)
	a = m.M
s:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto t
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	if bc != 0 {
		goto t
	}
	Fn2323(m, g)
	a = m.M
t:
	cn = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	co = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4458(m, co, cn, l1)
	a = m.M
	f = 0
	goto a
F:
	if q == 0 {
		g = 19690960
		goto f
	}
	if !(uint32(q) < 2147483631) {
		b7 = 0
		b8 = *(*int32)(unsafe.Add(a, _consts[22]))
		Fn4467(m, b8, 16905618)
		a = m.M
		g = b7
		goto f
	}
	n = Fn2589(m, q+17)
	a = m.M
	if n == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 19575216
	aV = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < aV {
		goto ar
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = aV + 1
ar:
	Fn2386(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(n+8))) = q
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(n+q+16))) = uint8(b9)
	aX = n
as:
	aY = aX
at:
	g = aY
	goto f
aq:
	aW = Fn4493(m)
	a = m.M
	if aW != 0 {
		aX = aW
		goto as
	}
	aY = 0
	goto at
ag:
	a2 = g + 16
	goto ah
q:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bf {
		goto u
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bg
	if bg != 0 {
		goto u
	}
	Fn2323(m, ak)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	cq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cq
	bh = 17010674
	al = 0
	cr = m.G0
	d = cr - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bh
	G = Fn5126(m, bh, al)
	a = m.M
	if G < al {
		H = al
		goto i
	}
	if G != 0 {
		goto au
	}
	H = 19619644
i:
	m.G0 = d + 16
	f = H
	goto a
ak:
	if aj == 0 {
		goto av
	}
	if w&64 != 0 {
		goto aw
	}
	a5 = 28
ax:
	a6 = h + a5
ay:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(a6+ah))))
	F = ck
	goto r
aj:
	if aj == 0 {
		goto az
	}
	if w&64 != 0 {
		goto aA
	}
	a3 = 28
aB:
	a4 = h + a3
aC:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(a4+ag))))
	F = ci
	goto r
az:
	ch = *(*int32)(unsafe.Add(a, uint32(h+28)))
	a4 = ch
	goto aC
aA:
	a3 = 20
	goto aB
av:
	cj = *(*int32)(unsafe.Add(a, uint32(h+28)))
	a6 = cj
	goto ay
aw:
	a5 = 20
	goto ax
al:
	cl = *(*int32)(unsafe.Add(a, uint32(h+28)))
	a8 = cl
	goto ao
am:
	a7 = 20
	goto an
ap:
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(F)
	bd = 1
	be = ag + bd
	cp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if be < cp {
		af = af + bd
		ag = be
		ah = ah + 2
		ai = ai + 4
		goto ai
	}
	goto q
au:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cs
	if G == 1 {
		ct = Fn5127(m, d+8, d+4)
		a = m.M
		H = ct
		goto i
	}
	cu = Fn5128(m, d+8, d+4, 0, G)
	a = m.M
	H = cu
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[18]))
	c1 = Fn4454(m, c0, 16872883, b+32)
	a = m.M
	f = cZ
	goto a
j:
	ar = aq
	goto m
I:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if bk < 1 {
		aq = bj
		goto j
	}
	ap = an + 16
	bl = bk
aD:
	cw = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cw == I {
		goto aE
	}
	bm = bl + -1
	if bm == 0 {
		aq = bj
		goto j
	}
	ap = ap + 4
	bl = bm
	goto aD
aF:
	aq = base.B2i32(I == 19638760)
	goto j
K:
	bi = *(*int32)(unsafe.Add(a, uint32(ao+128)))
	if bi != 0 {
		ao = bi
		goto J
	}
	goto aF
aE:
	ar = 1
	goto m
M:
	cA = *(*int32)(unsafe.Add(a, uint32(j+4)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA+84)))
	if cB&134217728 == 0 {
		*(*int32)(unsafe.Add(a, uint32(o)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(o)+20)) = 16817289
		cC = *(*int32)(unsafe.Add(a, _consts[18]))
		cD = Fn4454(m, cC, 16834694, o+16)
		a = m.M
		r = -1
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bo + 1
aG:
	x = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if as|J == 0 {
		av = -1
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	bq = 0
	if bq < bp {
		goto aH
	}
	au = bq
aI:
	if au < x {
		goto aJ
	}
	K = x - base.B2i32(x != 0)
aK:
	if as == 0 {
		av = K
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = K
	av = K
v:
	if at|J == 0 {
		goto w
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	bs = 1
	if bs < br {
		goto aL
	}
	aw = bs
aM:
	if aw < x {
		goto aN
	}
	ax = x
aO:
	if at == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ax
aP:
	if J == 0 {
		goto w
	}
	bt = ax - av
	bu = 0
	if bu < bt {
		goto aQ
	}
	bv = bu
aR:
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
w:
	if bn == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = j
	r = 0
	goto d
aH:
	au = bp
	goto aI
aJ:
	K = au
	goto aK
aL:
	aw = br
	goto aM
aN:
	ax = aw
	goto aO
aQ:
	bv = bt
	goto aR
aS:
	ay = 0
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		r = ay
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		r = ay
		goto d
	}
	Fn2323(m, j)
	a = m.M
	r = ay
	goto d
N:
	bB = s
	goto O
P:
	t = b + 40
	if -1 < c {
		goto aT
	}
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, cM, 16884468)
	a = m.M
	k = cL
b:
	if k == 0 {
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	cU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cU + c
	bS = 17010674
	bT = 16
	bU = b + bT
	aD = 0
	cV = m.G0
	e = cV - bT
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bS
	O = Fn5126(m, bS, aD)
	a = m.M
	if O < aD {
		P = aD
		goto k
	}
	if O != 0 {
		goto aU
	}
	P = 19619644
k:
	m.G0 = e + 16
	f = P
	goto a
aT:
	switch int32(1) {
	case 0:
		goto aV
	case 1:
		goto aW
	default:
	case 3:
		goto aX
	}
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4467(m, cT, 16921526)
	a = m.M
	aC = cS
x:
	k = aC
	goto b
aX:
	cR = Fn3318(m, t, c)
	a = m.M
	k = cR
	goto b
aW:
	cQ = Fn3317(m, t, c)
	a = m.M
	k = cQ
	goto b
aV:
	switch c {
	case 0:
		aC = 19697544
		goto x
	case 1:
		goto aY
	default:
	}
	az = t + c
	y = t
aZ:
	bN = 127
	if uint32(az) <= uint32(y) {
		aB = bN
		goto y
	}
	if y&3 == 0 {
		goto a0
	}
	aA = y
a1:
	cO = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	if -1 < cO {
		y = aA + 1
		goto aZ
	}
a2:
	aB = 255
y:
	u = Fn3297(m, c, aB)
	a = m.M
	if u != 0 {
		goto a3
	}
	k = 0
	goto b
aY:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	bL = bK & 255
	if bK < 0 {
		goto a4
	}
	bM = bL*24 + 19724404
a5:
	k = bM
	goto b
a4:
	bM = bL<<5 + 19723380
	goto a5
a0:
	z = y
a6:
	bO = z + 4
	if uint32(az) < uint32(bO) {
		goto a7
	}
	cN = *(*int32)(unsafe.Add(a, uint32(z)))
	if cN&-2139062144 == 0 {
		z = bO
		goto a6
	}
	goto a2
a7:
	if z == az {
		aB = bN
		goto y
	}
	aA = z
	goto a1
a3:
	bP = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if bP&32 == 0 {
		goto a8
	}
	if bP&64 != 0 {
		goto a9
	}
	bQ = 28
ba:
	bR = u + bQ
bb:
	if c == 0 {
		aC = u
		goto x
	}
	base.MemoryCopy(m, bR, t, c)
	k = u
	goto b
a8:
	cP = *(*int32)(unsafe.Add(a, uint32(u+28)))
	bR = cP
	goto bb
a9:
	bQ = 20
	goto ba
aU:
	cW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cW
	if O == 1 {
		cX = Fn5127(m, e+8, e+4)
		a = m.M
		P = cX
		goto k
	}
	cY = Fn5128(m, e+8, e+4, 0, O)
	a = m.M
	P = cY
	goto k
}
func Fn4554(m *base.Module, l0 int32) {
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
	Fn2323(m, aG)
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
	Fn2323(m, s)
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
	Fn2323(m, t)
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
	Fn2323(m, b)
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
	c = Fn4590(m, 19605132, aY+aZ)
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
	Fn2323(m, i)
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
	Fn2323(m, n)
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
	Fn2323(m, q)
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
	Fn2323(m, o)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(d+24))) = c
	*(*int32)(unsafe.Add(a, uint32(c+12))) = d
	p = c
	goto o
}
func Fn4805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	U = 19702160
	V = b + 24
	b0 = m.G0
	i = b0 - 16
	m.G0 = i
	W = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if W == 19614240 {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(W+84)))
	if b1&536870912 != 0 {
		goto i
	}
	b2 = Fn2866(m, W, 19614240)
	a = m.M
	if b2 != 0 {
		goto i
	}
	Fn4503(m, 16937485, 2568)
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
	if Z == 19614240 {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Z+84)))
	if cd&536870912 != 0 {
		goto k
	}
	ce = Fn2866(m, Z, 19614240)
	a = m.M
	if ce != 0 {
		goto k
	}
	Fn4503(m, 16937485, 2568)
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
	if ad == 19614240 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ad+84)))
	if cm&536870912 != 0 {
		goto l
	}
	cn = Fn2866(m, ad, 19614240)
	a = m.M
	if cn != 0 {
		goto l
	}
	Fn4503(m, 16937485, 2568)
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
	Fn3245(m, a3)
	a = m.M
	cw = Fn3325(m, a3, 16946424, b)
	a = m.M
	if -1 < cw {
		goto L
	}
	Fn3249(m, s+12)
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
	if a4 == 19619644 {
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	if cy != 0 {
		goto N
	}
	af = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if af == 19614240 {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(af+84)))
	if cz&536870912 != 0 {
		goto n
	}
	cA = Fn2866(m, af, 19614240)
	a = m.M
	if cA != 0 {
		goto n
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	a5 = -1
O:
	if a5 != 0 {
		goto m
	}
N:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cD = Fn1682(m, p, cC, d)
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
	cN = *(*int32)(unsafe.Add(a, _consts[30]))
	y = Fn3310(m, 16820272)
	a = m.M
	if y == cM {
		goto b
	}
	Fn4458(m, p, cN, y)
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
	Fn2323(m, y)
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
	Fn2323(m, L)
	a = m.M
o:
	Fn4743(m, p)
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
	Fn2323(m, d)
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
	Fn2323(m, R)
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
	Fn2323(m, S)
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
	Fn2323(m, an)
	a = m.M
	T = e
j:
	m.G0 = b + 32
	return T
i:
	b3 = *(*int32)(unsafe.Add(a, _consts[110]))
	if b3 != 19646544 {
		goto S
	}
	ap = *(*int32)(unsafe.Add(a, _consts[111]))
	if ap != -1 {
		ay = ap
		goto E
	}
S:
	aq = Fn2347(m, U)
	a = m.M
	if aq != -1 {
		ay = aq
		goto E
	}
	n = Fn4477(m)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ar = *(*int32)(unsafe.Add(a, _consts[18]))
	if b4 == ar {
		goto T
	}
	Fn4456(m, n)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	X = -1
	goto A
E:
	b8 = Fn1934(m, g, U, ay, i+12)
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
	if as != 19614240 {
		goto V
	}
	au = 17017318
	av = ar
W:
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	b7 = Fn4454(m, av, au, i)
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
	Fn2323(m, n)
	a = m.M
	goto r
V:
	b5 = Fn2866(m, as, 19614240)
	a = m.M
	if b5 != 0 {
		goto X
	}
	at = 17017359
Y:
	b6 = *(*int32)(unsafe.Add(a, _consts[18]))
	au = at
	av = b6
	goto W
X:
	at = 17017318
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
	if cf != 19646544 {
		goto Z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if aC != -1 {
		aL = aC
		goto F
	}
Z:
	aD = Fn2347(m, o)
	a = m.M
	if aD != -1 {
		aL = aD
		goto F
	}
	q = Fn4477(m)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aE = *(*int32)(unsafe.Add(a, _consts[18]))
	if cg == aE {
		goto aa
	}
	Fn4456(m, q)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	aa = -1
	goto B
F:
	ck = Fn1934(m, G, o, aL, j+12)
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
	if aF != 19614240 {
		goto ac
	}
	aH = 17017318
	aI = aE
ad:
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	cj = Fn4454(m, aI, aH, j)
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
	Fn2323(m, q)
	a = m.M
	goto t
ac:
	ch = Fn2866(m, aF, 19614240)
	a = m.M
	if ch != 0 {
		goto ae
	}
	aG = 17017359
af:
	ci = *(*int32)(unsafe.Add(a, _consts[18]))
	aH = aG
	aI = ci
	goto ad
ae:
	aG = 17017318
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
	if co != 19646544 {
		goto ag
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if aQ != -1 {
		aZ = aQ
		goto G
	}
ag:
	aR = Fn2347(m, l1)
	a = m.M
	if aR != -1 {
		aZ = aR
		goto G
	}
	r = Fn4477(m)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aS = *(*int32)(unsafe.Add(a, _consts[18]))
	if cp == aS {
		goto ah
	}
	Fn4456(m, r)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ae = -1
	goto C
G:
	ct = Fn1934(m, ab, l1, aZ, k+12)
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
	if aT != 19614240 {
		goto aj
	}
	aV = 17017318
	aW = aS
ak:
	*(*int32)(unsafe.Add(a, uint32(k))) = l1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	cs = Fn4454(m, aW, aV, k)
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
	Fn2323(m, r)
	a = m.M
	goto v
aj:
	cq = Fn2866(m, aT, 19614240)
	a = m.M
	if cq != 0 {
		goto al
	}
	aU = 17017359
am:
	cr = *(*int32)(unsafe.Add(a, _consts[18]))
	aV = aU
	aW = cr
	goto ak
al:
	aU = 17017318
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
	cx = Fn3264(m, s+12)
	a = m.M
	d = cx
	goto M
P:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	if c == 19619644 {
		goto d
	}
	bp = Fn2340(m, c, 19703684, b+28)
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
	Fn2323(m, O)
	a = m.M
x:
	if -1 < aj {
		goto ap
	}
	bw = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[112]))
	c0 = *(*int32)(unsafe.Add(a, _consts[4]))
	bx = *(*int32)(unsafe.Add(a, uint32(c0+88)))
	if bx == bw {
		by = bw
		goto aq
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	by = c1
aq:
	c2 = Fn4470(m, by, cZ)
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
	Fn2323(m, P)
	a = m.M
f:
	ak = *(*int32)(unsafe.Add(a, uint32(g+4)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ak+87))))
	if c4&32 != 0 {
		goto ar
	}
	if ak == 19614240 {
		goto as
	}
	c5 = Fn2866(m, ak, 19614240)
	a = m.M
	if c5 == 0 {
		goto at
	}
as:
	c6 = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4467(m, c6, 16789825)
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
	if am == 19614240 {
		goto av
	}
	da = Fn2866(m, am, 19614240)
	a = m.M
	if da == 0 {
		goto aw
	}
av:
	db = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4467(m, db, 16855102)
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
	ag = Fn4741(m, d)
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
	cB = Fn1989(m, g, 19700568)
	a = m.M
	a5 = cB
	goto O
h:
	cG = *(*int32)(unsafe.Add(a, uint32(p+8)))
	cH = Fn4803(m, cG, d, 19704916)
	a = m.M
	c = cH
	goto D
ax:
	if ag != 19619644 {
		c = ag
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[113]))
	if 1073741823 < a9 {
		goto h
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, _consts[113])) = ba
	if ba != 0 {
		goto h
	}
	Fn2323(m, 19619644)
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
	if bg == 19611248 {
		goto aA
	}
	if bg != 19614240 {
		goto aB
	}
aA:
	cO = Fn1954(m, f, d, bf)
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
	Fn2323(m, f)
	a = m.M
I:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if l == 0 {
		goto J
	}
	if l == 19619644 {
		goto J
	}
	cR = Fn1973(m, g, l1, 1823, l)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cU = Fn1998(m, cS, l1, cT, 0, 1)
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
	Fn2323(m, l)
	a = m.M
	goto b
aB:
	bh = Fn506(m, f, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh
	if bh != 0 {
		goto y
	}
	cP = *(*int32)(unsafe.Add(a, _consts[114]))
	cQ = Fn4474(m, cP)
	a = m.M
	if cQ == 0 {
		goto y
	}
	Fn4479(m)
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
	Fn2323(m, c)
	a = m.M
	h = N
	goto c
ao:
	br = Fn2340(m, bq, 19705108, z+12)
	a = m.M
	if br < 1 {
		A = br
		goto e
	}
	cY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ah = Fn2345(m, cY)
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
	Fn2323(m, ai)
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
	c7 = Fn1946(m, g, l1, c)
	a = m.M
	al = c7
	goto H
at:
	Fn4503(m, 16937485, 2799)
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
	Fn4503(m, 16937485, 3288)
	a = m.M
	C = -1
	goto g
aF:
	dd = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if dd != 19646544 {
		goto aG
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if bF != -1 {
		bO = bF
		goto K
	}
aG:
	bG = Fn2347(m, l1)
	a = m.M
	if bG != -1 {
		bO = bG
		goto K
	}
	t = Fn4477(m)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(t+4)))
	bH = *(*int32)(unsafe.Add(a, _consts[18]))
	if de == bH {
		goto aH
	}
	Fn4456(m, t)
	a = m.M
z:
	C = -1
	goto g
K:
	di = Fn1978(m, Q, l1, bO, 0)
	a = m.M
	C = di
	goto g
aH:
	bI = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if bI != 19614240 {
		goto aI
	}
	bK = 17017318
	bL = bH
aJ:
	*(*int32)(unsafe.Add(a, uint32(B))) = l1
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = t
	dh = Fn4454(m, bL, bK, B)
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
	Fn2323(m, t)
	a = m.M
	goto z
aI:
	df = Fn2866(m, bI, 19614240)
	a = m.M
	if df != 0 {
		goto aK
	}
	bJ = 17017359
aL:
	dg = *(*int32)(unsafe.Add(a, _consts[18]))
	bK = bJ
	bL = dg
	goto aJ
aK:
	bJ = 17017318
	goto aL
}
func Fn4941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ap, h, aq, i, ar, H, c, as, I, d, J, e, t, j, K, u int32
	var v, k, f, w, L, N, x, l, at, O, au, y, n, P, o, Q int32
	var R, S, av, aw, ax, ay, T, U, V, az, W, aA, z, X, aB, Y int32
	var aC, Z, aa, A, aD, aE, B, p, ab, aF, aG, q, ac, C, ad, aH int32
	var aI, aJ, aK, ae, r, af, D, ag, ah, ai, E, s, aL, aj, aM, F int32
	var G, ak, aN, al, aO, aP, aQ, am, aR, aS, aT, b, an, ao, g int32
	_ = aK
	ap = m.G0
	h = ap - 16
	m.G0 = h
	aq = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if aq == 0 {
		goto h
	}
	g = 0
b:
	m.G0 = h + 16
	return g
h:
	i = l6 + 4
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	H = -2
	c = ar & H
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	as = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = as&H + 128
	d = Fn1784(m, l4-I)
	a = m.M
	if d == 0 {
		g = -1
		goto b
	}
	J = l0 - I
	e = J >> 1
	*(*int32)(unsafe.Add(a, uint32(l6+8))) = d
	t = *(*int32)(unsafe.Add(a, uint32(c+112)))
	if 15 < l2 {
		goto i
	}
	j = l2
j:
	if 10 < j {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(t+32)))
	if K == 0 {
		goto l
	}
	u = K + e
e:
	v = 0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if k == v {
		b = v
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	w = l5 | -2147483648
	if 10 < l2 {
		goto m
	}
	L = c + J
	N = L + 128
	x = k
n:
	l = x & 255
	if 15 < uint32(l) {
		goto o
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[115]))))
	y = at
p:
	n = int32(1) << (uint(y) % 32)
	P = Fn4942(m, f, l1, i, w, base.I32_extend8_s(y), l2)
	a = m.M
	if P == 0 {
		goto f
	}
	if 0 <= P {
		goto q
	}
	b = -1
a:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		g = b
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		g = b
		goto b
	}
	Fn2323(m, d)
	a = m.M
	g = b
	goto b
k:
	u = t + j + 16
	goto e
i:
	j = 4
	goto j
l:
	u = t + j + 16
	goto e
m:
	if uint32(l2) < 16 {
		goto r
	}
	B = k
s:
	p = B & 255
	if uint32(p) < 16 {
		goto t
	}
	ab = 4
	aF = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(ab)%32)))+uint32(_consts[115]))))
	q = aF + ab
u:
	ac = Fn4942(m, f, l1, i, w, base.I32_extend8_s(q), l2)
	a = m.M
	if ac == 0 {
		goto v
	}
	C = -1
	if ac < 0 {
		b = C
		goto a
	}
	ad = l2 << 2
	aH = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[5]))
	aK = Fn4454(m, aJ, 16998060, h)
	a = m.M
	ae = f + q*76 + ad
	r = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[117])))
	if r == aI {
		b = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[117]))) = 0
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		b = C
		goto a
	}
	D = -1
	ag = af + D
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		b = D
		goto a
	}
	Fn2323(m, r)
	a = m.M
	b = D
	goto a
w:
	b = 0
	goto a
o:
	O = 4
	au = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(O)%32)))+uint32(_consts[115]))))
	y = au + O
	goto p
f:
	if l != n&255 {
		x = int32(int64(x) ^ int64(n))
		goto n
	}
	goto w
q:
	o = *(*int32)(unsafe.Add(a, uint32(c+112)))
	Q = o + 32
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == 0 {
		goto x
	}
	S = R + e
	av = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aw = av & int32(int64(n)^int64(int32(-1)))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+e))))
	if ay == 0 {
		goto g
	}
c:
	goto f
g:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if U != 253 {
		z = U
		X = N
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(o+68)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	W = V + e*az + 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	z = aA
	X = W
y:
	if z&255 != 237 {
		Z = z
		aa = X
		goto z
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o+76)))
	Y = aB + e
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	Z = aC
	aa = Y
z:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(Z&255)+uint32(_consts[118]))))
	if A == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(A)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[119]))))
	if aD == 0 {
		goto c
	}
	aE = 9
	*(*uint16)(unsafe.Add(a, uint32(L+130))) = uint16(aE)
	goto c
x:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o+l2+16))))
	if n&T != T {
		goto c
	}
	goto g
r:
	ai = c + 112
	E = k
A:
	s = E & 255
	if 15 < uint32(s) {
		goto B
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[115]))))
	F = aL
C:
	G = int32(1) << (uint(F) % 32)
	ak = Fn4942(m, f, l1, i, w, base.I32_extend8_s(F), l2)
	a = m.M
	if ak == 0 {
		goto d
	}
	if 0 <= ak {
		goto D
	}
	b = -1
	goto a
t:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[115]))))
	q = aG
	goto u
v:
	ah = int32(1) << (uint(q) % 32)
	if p != ah&255 {
		B = int32(int64(B) ^ int64(ah))
		goto s
	}
	b = v
	goto a
E:
	b = 0
	goto a
B:
	aj = 4
	aM = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(aj)%32)))+uint32(_consts[115]))))
	F = aM + aj
	goto C
d:
	if s != G&255 {
		E = int32(int64(E) ^ int64(G))
		goto A
	}
	goto E
D:
	aN = *(*int32)(unsafe.Add(a, uint32(ai)))
	al = aN + l2
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	aP = aO & int32(int64(G)^int64(int32(-1)))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	am = aQ + l2
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f+l2)+uint32(_consts[120]))))
	aT = aR | aS
	*(*uint8)(unsafe.Add(a, uint32(am+16))) = uint8(aT)
	goto d
	goto d
}
func Fn5086(m *base.Module, l0 int32, l1 int32) {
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
	aS = Fn9501(m, V, ad, W, X)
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
	aa = Fn816(m, n, Z)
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
	Fn2323(m, C)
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
	aX = Fn9501(m, ah, ap, ai, aj)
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
	am = Fn816(m, r, al)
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
	Fn2323(m, H)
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
	a3 = Fn9501(m, at, aB, au, av)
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
	ay = Fn816(m, u, ax)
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
	Fn2323(m, L)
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
	a9 = Fn9501(m, aG, aO, aH, aI)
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
	aL = Fn816(m, x, aK)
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
	Fn2323(m, Q)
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
func Fn5376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, N, w, bY, bZ, ao, ap, n, aq, b0, b1, d, x, T, b2, b3 int32
	var b4, ar, as, at, O, b5, b6, b7, b8, au, av, b9, ca, aw, cb, j int32
	var cc, u, cd, ce, cf, cg, ch, ci, cj, ck, cl, U, ax, ay, cm, az int32
	var cn, co, cp, aA, cq, cr, cs, ct, cu, cv, cw, aB, cx, cy, cz, cA int32
	var cB, cC, aC, cD, cE, cF, cG, y, aD, cH, z, A, aE, aF, cI, aG int32
	var aH, V, cJ, cK, cL, cM, aI, W, cN, f, cO, cP, cQ, cR, B, cS int32
	var aJ, aK, aL, cT, cU, cV, aM, aN, X, aO, aP, cW, cX, cY, Y, aQ int32
	var Z, aR, cZ, c0, c1, c2, c, c3, c4, c5, c6, c7, C, aS, c8, D int32
	var E, aT, aU, c9, aV, aW, aa, da, db, dc, dd, de, df, o, aX, dg int32
	var aY, aZ, a0, dh, a1, di, a2, dj, p, dk, a3, dl, q, dm, a4, dn int32
	var r, do, a5, a6, dp, a7, dq, a8, P, dr, b, ds, dt, a9, F, ba int32
	var du, G, bb, bc, ab, bd, be, bf, ac, Q, bg, bh, ad, bi, bj, bk int32
	var e, dv, bl, bm, H, dw, dx, dy, ae, dz, dA, dB, dC, bn, bo, bp int32
	var dD, dE, dF, dG, af, I, dH, dI, bq, br, k, i, bs, bt, bu, bv int32
	var bw, bx, ag, by, dJ, s, t, dK, J, dL, dM, ah, dN, bz, dO, bA int32
	var bB, ai, bC, aj, bD, bE, v, dP, l, bF, dQ, dR, bG, dS, ak, bH int32
	var bI, dT, bJ, dU, al, bK, bL, g, K, L, am, bM, bN, R, dV, dW int32
	var dX, bO, bP, h, bQ, bR, S int32
	var bS, bT, bU, bV, dY, an, bW int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b8, cg, ck, cq, cs, cx, cz, cL, cM, cY, c1, c2, c5, dc, dd, dx
	_, _, _ = dy, dN, dX
	bX = m.G0
	N = bX - 16
	m.G0 = N
	w = Fn3310(m, 16942191)
	a = m.M
	if w != 0 {
		goto P
	}
	n = 0
Q:
	if n != 0 {
		goto R
	}
	S = 0
g:
	m.G0 = N + 16
	return S
R:
	aq = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if aq == 19619052 {
		goto n
	}
	b0 = Fn2866(m, aq, 19619052)
	a = m.M
	if b0 != 0 {
		goto n
	}
	Fn4503(m, 16937706, 833)
	a = m.M
	d = 0
S:
	x = Fn3310(m, 16943106)
	a = m.M
	if x != 0 {
		goto T
	}
	O = -1
U:
	if O < 0 {
		h = 0
		goto a
	}
	if O != 0 {
		goto o
	}
	b5 = Fn2031(m, d, 16943106, l1)
	a = m.M
	if -1 < b5 {
		goto o
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[8]))
	b8 = Fn9501(m, 17035406, 40, 1, b7)
	a = m.M
	h = b6
a:
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		S = h
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
	if bR != 0 {
		S = h
		goto g
	}
	Fn2323(m, n)
	a = m.M
	S = h
	goto g
P:
	bY = *(*int32)(unsafe.Add(a, _consts[4]))
	bZ = Fn4747(m, bY, w)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	if ap != 0 {
		goto p
	}
	Fn2323(m, w)
	a = m.M
p:
	n = bZ
	goto Q
n:
	b1 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	d = b1
	goto S
T:
	T = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if T == 19614240 {
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(T+84)))
	if b2&536870912 != 0 {
		goto h
	}
	b3 = Fn2866(m, T, 19614240)
	a = m.M
	if b3 != 0 {
		goto h
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	ar = -1
V:
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		goto q
	}
	Fn2323(m, x)
	a = m.M
q:
	O = ar
	goto U
h:
	b4 = Fn1989(m, d, x)
	a = m.M
	ar = b4
	goto V
o:
	au = 16935501
	av = Fn9540(m, au)
	a = m.M
	if -1 < av {
		goto W
	}
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, ca, 16876201)
	a = m.M
	j = b9
X:
	if j != 0 {
		goto Y
	}
	g = 0
d:
	if O == 0 {
		goto Z
	}
	h = g
	goto a
Y:
	cc = m.G0
	u = cc - 32
	m.G0 = u
	cd = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd+87))))
	if ce&16 != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = l1
	cf = *(*int32)(unsafe.Add(a, _consts[18]))
	cg = Fn4454(m, cf, 16951421, u)
	a = m.M
	U = -1
r:
	m.G0 = u + 32
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto s
	}
	Fn2323(m, j)
	a = m.M
s:
	if U != 0 {
		goto ab
	}
	if l2 == 0 {
		goto e
	}
	cm = Fn9495(m, l0)
	a = m.M
	if cm != 0 {
		goto e
	}
	az = 2
	cn = Fn9494(m, N+14, 1, az, l0)
	a = m.M
	if cn == az {
		goto ac
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if co < 0 {
		goto ad
	}
	cp = Fn9469(m, l0)
	a = m.M
	aA = 0
	cq = Fn9509(m, l0, 0, aA)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cr & -33
	if cp == aA {
		goto t
	}
	Fn9470(m, l0)
	a = m.M
e:
	cB = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB+87))))
	if cC&16 == 0 {
		goto ae
	}
	aC = 16978997
	cD = Fn9540(m, aC)
	a = m.M
	cE = Fn3446(m, l1, aC, cD)
	a = m.M
	if cE != 0 {
		goto u
	}
ae:
	cF = 0
	cG = m.G0
	y = cG - 16
	m.G0 = y
	aD = -1
	cH = *(*int32)(unsafe.Add(a, _consts[1]))
	z = Fn4791(m, cH, 16847408)
	a = m.M
	if z == cF {
		V = aD
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = 16942191
	A = Fn909(m, z, 16963159, y)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		goto w
	}
	Fn2323(m, z)
	a = m.M
w:
	if A == 0 {
		V = aD
		goto v
	}
	cI = Fn2031(m, d, 16942000, A)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aH
	if aH != 0 {
		goto x
	}
	Fn2323(m, A)
	a = m.M
x:
	V = cI >> 31
v:
	m.G0 = y + 16
	if -1 < V {
		goto u
	}
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[8]))
	cL = Fn9501(m, 17035323, 42, 1, cK)
	a = m.M
	g = cJ
	goto d
W:
	aw = 0
	cb = Fn3308(m, au, av, 1, aw, aw)
	a = m.M
	j = cb
	goto X
aa:
	ch = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch+87))))
	if ci&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(u)+16)) = j
		cj = *(*int32)(unsafe.Add(a, _consts[18]))
		ck = Fn4454(m, cj, 16951421, u+16)
		a = m.M
		U = -1
		goto r
	}
	cl = Fn3435(m, l1, j, 0, 2147483647, 1)
	a = m.M
	U = cl
	goto r
b:
	dP = m.G0
	l = dP - 16
	m.G0 = l
	bF = *(*int32)(unsafe.Add(a, _consts[4]))
	dQ = Fn4461(m, bF)
	a = m.M
	dR = Fn5572(m, 19721924, l+8)
	a = m.M
	if -1 < dR {
		goto af
	}
	Fn4479(m)
	a = m.M
af:
	bG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bG == 0 {
		goto i
	}
	dS = Fn1434(m, bG)
	a = m.M
	if -1 < dS {
		goto ag
	}
	Fn4479(m)
	a = m.M
ag:
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bI
	if bI != 0 {
		goto i
	}
	Fn2323(m, ak)
	a = m.M
i:
	dT = Fn5572(m, 19721980, l+12)
	a = m.M
	if -1 < dT {
		goto ah
	}
	Fn4479(m)
	a = m.M
ah:
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bJ == 0 {
		goto j
	}
	dU = Fn1434(m, bJ)
	a = m.M
	if -1 < dU {
		goto ai
	}
	Fn4479(m)
	a = m.M
ai:
	al = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bK {
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bL
	if bL != 0 {
		goto j
	}
	Fn2323(m, al)
	a = m.M
j:
	Fn4451(m, bF, dQ)
	a = m.M
	m.G0 = l + 16
	g = v
	goto d
u:
	k = Fn2579(m, 12)
	a = m.M
	if k == 0 {
		goto aj
	}
	i = Fn2579(m, 8208)
	a = m.M
	if i != 0 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
y:
	Fn2582(m, k)
	a = m.M
aj:
	dJ = Fn4493(m)
	a = m.M
	s = dJ
al:
	if s != 0 {
		goto am
	}
	v = 0
	goto b
z:
	aI = 16938474
	W = 0
	cN = m.G0
	f = cN - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	cO = Fn5583(m, 16865454, 16873410, f+16)
	a = m.M
	if cO < W {
		c = W
		goto c
	}
	cP = Fn3376(m, l1, f+28)
	a = m.M
	if cP != 0 {
		goto an
	}
	c = 0
c:
	m.G0 = f + 32
	if c != 0 {
		goto ao
	}
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[8]))
	c5 = Fn9501(m, 17034827, 31, 1, c4)
	a = m.M
	g = c3
	goto d
A:
	cM = Fn9472(m, l0)
	a = m.M
	goto z
ab:
	if l2 == 0 {
		goto z
	}
	goto A
ac:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(N)+14)))
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if cv < 0 {
		goto ap
	}
	cw = Fn9469(m, l0)
	a = m.M
	aB = 0
	cx = Fn9509(m, l0, 0, aB)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cy & -33
	if cw == aB {
		goto B
	}
	Fn9470(m, l0)
	a = m.M
aq:
	if cu == 3666 {
		goto A
	}
	goto e
t:
	goto e
ad:
	cs = Fn9509(m, l0, 0, 0)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ct & -33
	goto t
B:
	goto aq
ap:
	cz = Fn9509(m, l0, 0, 0)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cA & -33
	goto B
ao:
	c6 = 0
	c7 = m.G0
	C = c7 - 16
	m.G0 = C
	aS = -1
	c8 = *(*int32)(unsafe.Add(a, _consts[1]))
	D = Fn4791(m, c8, 16847387)
	a = m.M
	if D == c6 {
		aa = aS
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(C))) = 16942191
	E = Fn909(m, D, 16963159, C)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	if aU != 0 {
		goto D
	}
	Fn2323(m, D)
	a = m.M
D:
	if E == 0 {
		aa = aS
		goto C
	}
	c9 = Fn2031(m, d, 16942000, E)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto E
	}
	Fn2323(m, E)
	a = m.M
E:
	aa = c9 >> 31
C:
	m.G0 = C + 16
	if -1 < aa {
		goto ar
	}
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[8]))
	dc = Fn9501(m, 17035323, 42, 1, db)
	a = m.M
	dd = Fn9472(m, c)
	a = m.M
	g = da
	goto d
an:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+28))
as:
	cR = Fn4657(m)
	a = m.M
	B = Fn9483(m, cQ+16, aI)
	a = m.M
	Fn4658(m, cR)
	a = m.M
	cS = 0
	aJ = base.B2i32(B != cS)
	aK = *(*int32)(unsafe.Add(a, _consts[11]))
	aL = aJ | base.B2i32(aK != 27)
	if aL != 0 {
		aM = aJ
		aN = aK
		goto at
	}
	cT = Fn7545(m)
	a = m.M
	if cT == 0 {
		goto as
	}
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[11]))
	aM = cU
	aN = cV
at:
	X = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aO {
		goto F
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aP
	if aP != 0 {
		goto F
	}
	Fn2323(m, X)
	a = m.M
F:
	if aL == 0 {
		c = 0
		goto c
	}
	if aM == 0 {
		cW = 0
		*(*int32)(unsafe.Add(a, _consts[11])) = aN
		cX = *(*int32)(unsafe.Add(a, _consts[121]))
		cY = Fn4494(m, cX, l1)
		a = m.M
		c = cW
		goto c
	}
	Y = 0
	aQ = Fn9480(m, B)
	a = m.M
	Z = Fn9165(m, aQ, 1, Y)
	a = m.M
	if Z < Y {
		goto G
	}
	aR = Z | 1
	if aR != Z {
		goto au
	}
	c = B
	goto c
G:
	c0 = *(*int32)(unsafe.Add(a, _consts[121]))
	c1 = Fn4497(m, c0)
	a = m.M
	c2 = Fn9472(m, B)
	a = m.M
	c = Y
	goto c
au:
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	cZ = Fn9165(m, aQ, 2, f)
	a = m.M
	if cZ <= -1 {
		goto G
	}
	c = B
	goto c
ar:
	de = *(*int32)(unsafe.Add(a, _consts[4]))
	df = m.G0
	o = df - 48
	m.G0 = o
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = bS
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = bS
	aX = Fn5094(m, 4, o+12)
	a = m.M
	if aX != 0 {
		goto av
	}
	aY = -1
aw:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if aZ == 0 {
		goto ax
	}
	Fn2582(m, aZ)
	a = m.M
ax:
	m.G0 = o + 48
	if aY == 168627794 {
		goto ay
	}
	a0 = 0
	dh = *(*int32)(unsafe.Add(a, _consts[4]))
	a1 = *(*int32)(unsafe.Add(a, uint32(dh+88)))
	if a1 == a0 {
		a2 = a0
		goto az
	}
	di = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	a2 = di
az:
	if a2 != 0 {
		goto H
	}
	H = 16902371
f:
	dw = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn4467(m, dw, H)
	a = m.M
H:
	dx = Fn9472(m, c)
	a = m.M
	v = 0
	goto b
aA:
	dy = Fn9472(m, c)
	a = m.M
	if d == 0 {
		goto aB
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae == 19614240 {
		goto k
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ae+84)))
	if dz&536870912 != 0 {
		goto k
	}
	dA = Fn2866(m, ae, 19614240)
	a = m.M
	if dA != 0 {
		goto k
	}
aB:
	dB = 0
	dC = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4467(m, dC, 16795158)
	a = m.M
	I = dB
aC:
	if l3 == 0 {
		goto I
	}
	if I == 0 {
		goto I
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l3)))
	dI = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dH | dI&33423360
I:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		v = I
		goto b
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		v = I
		goto b
	}
	Fn2323(m, e)
	a = m.M
	v = I
	goto b
ay:
	dj = m.G0
	p = dj - 48
	m.G0 = p
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = bT
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(p)+28)) = bT
	dk = Fn5094(m, 4, p+12)
	a = m.M
	if dk == 0 {
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if a3 == 0 {
		goto aD
	}
	Fn2582(m, a3)
	a = m.M
aD:
	m.G0 = p + 48
	dl = m.G0
	q = dl - 48
	m.G0 = q
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(q)+20)) = bU
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(q)+28)) = bU
	dm = Fn5094(m, 4, q+12)
	a = m.M
	if dm == 0 {
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if a4 == 0 {
		goto aE
	}
	Fn2582(m, a4)
	a = m.M
aE:
	m.G0 = q + 48
	dn = m.G0
	r = dn - 48
	m.G0 = r
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = bV
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(r)+28)) = bV
	do = Fn5094(m, 4, r+12)
	a = m.M
	if do == 0 {
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if a5 == 0 {
		goto aF
	}
	Fn2582(m, a5)
	a = m.M
aF:
	m.G0 = r + 48
	a6 = 0
	dp = *(*int32)(unsafe.Add(a, _consts[4]))
	a7 = *(*int32)(unsafe.Add(a, uint32(dp+88)))
	if a7 == a6 {
		a8 = a6
		goto aG
	}
	dq = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	a8 = dq
aG:
	if a8 != 0 {
		goto H
	}
	P = 16902342
	dr = m.G0
	b = dr - 144
	m.G0 = b
	ds = Fn9480(m, c)
	a = m.M
	dt = Fn5829(m, ds, b)
	a = m.M
	dY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if dt != 0 {
		goto aH
	}
	an = dY
aI:
	if 262143 < uint64(an+-1) {
		goto J
	}
	a9 = base.I32_wrap_i64(an)
	F = Fn2579(m, a9)
	a = m.M
	if F == 0 {
		goto J
	}
	ba = 1
	du = Fn9494(m, F, ba, a9, c)
	a = m.M
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F + du
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ba
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	bb = Fn1692(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bb
	if bb == G {
		ac = G
		goto K
	}
	bc = Fn5097(m, b)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bd {
		goto L
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = be
	if be != 0 {
		goto L
	}
	Fn2323(m, ab)
	a = m.M
L:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bf == 0 {
		ac = bc
		goto K
	}
	Fn2582(m, bf)
	a = m.M
	ac = bc
K:
	Fn2582(m, F)
	a = m.M
	e = ac
l:
	m.G0 = b + 144
	if e == 0 {
		H = P
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if dv == 19578504 {
		goto aA
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		H = P
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		H = P
		goto f
	}
	Fn2323(m, e)
	a = m.M
	H = P
	goto f
av:
	dg = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = dg
	goto aw
J:
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bW
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	bg = Fn1692(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bg
	if bg == Q {
		e = Q
		goto l
	}
	bh = Fn5097(m, b)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bi {
		goto M
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bj
	if bj != 0 {
		goto M
	}
	Fn2323(m, ad)
	a = m.M
M:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bk == 0 {
		e = bh
		goto l
	}
	Fn2582(m, bk)
	a = m.M
	e = bh
	goto l
aH:
	an = -1
	goto aI
k:
	bn = 0
	bo = Fn2017(m, d, 16941341)
	a = m.M
	if bo < bn {
		af = bn
		goto N
	}
	if bo != 0 {
		goto aJ
	}
	bp = 0
	dD = *(*int32)(unsafe.Add(a, uint32(de+8)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD+3844)))
	dF = Fn2031(m, d, 16941341, dE)
	a = m.M
	if dF < bp {
		af = bp
		goto N
	}
aJ:
	dG = Fn4013(m, e, d, d)
	a = m.M
	af = dG
N:
	I = af
	goto aC
am:
	t = 0
	dK = m.G0
	J = dK - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(J))) = 19619644
	dL = Fn5583(m, 16901738, 16963338, J)
	a = m.M
	if dL < t {
		ah = t
		goto aK
	}
	dM = Fn84(m, l0, 257, l1, t, t, t, l3, t, 0, s)
	a = m.M
	ah = dM
aK:
	m.G0 = J + 16
	if l2 == 0 {
		goto aL
	}
	dN = Fn9472(m, l0)
	a = m.M
aL:
	if ah == 0 {
		bA = t
		goto aM
	}
	bz = 0
	dO = Fn5381(m, ah, l1, d, d, l3, s, bz, bz)
	a = m.M
	bA = dO
aM:
	bB = *(*int32)(unsafe.Add(a, uint32(s)))
	if bB == 0 {
		goto aN
	}
	ai = bB
aO:
	bC = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	Fn2582(m, ai)
	a = m.M
	if bC != 0 {
		ai = bC
		goto aO
	}
aN:
	aj = *(*int32)(unsafe.Add(a, uint32(s+8)))
	bD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bE
	if bE != 0 {
		goto O
	}
	Fn2323(m, aj)
	a = m.M
O:
	Fn2582(m, s)
	a = m.M
	v = bA
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8192
	*(*int32)(unsafe.Add(a, uint32(k))) = i
	bs = i + 16
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bs
	bt = 8
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(i+bt))) = bu
	bv = 4
	*(*int32)(unsafe.Add(a, uint32(k+bv))) = i
	*(*int32)(unsafe.Add(a, uint32(i+bv))) = (i+23)&-8 - bs
	bw = Fn1692(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+bt))) = bw
	if bw != 0 {
		s = k
		goto al
	}
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if bx == 0 {
		goto y
	}
	ag = bx
aP:
	by = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	Fn2582(m, ag)
	a = m.M
	if by != 0 {
		ag = by
		goto aP
	}
	goto y
Z:
	K = 0
	L = Fn3310(m, 16943106)
	a = m.M
	if L != 0 {
		goto aQ
	}
	R = -1
m:
	if !(R <= -1) {
		h = g
		goto a
	}
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[8]))
	dX = Fn9501(m, 17035447, 43, 1, dW)
	a = m.M
	if g == dV {
		h = K
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		h = K
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		h = K
		goto a
	}
	Fn2323(m, g)
	a = m.M
	h = K
	goto a
aQ:
	am = Fn1979(m, d, L, K)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bM {
		R = am
		goto m
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bN
	if bN != 0 {
		R = am
		goto m
	}
	Fn2323(m, L)
	a = m.M
	R = am
	goto m
}
func Fn5381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	I = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[122]))) = I + 1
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
	bu = Fn4492(m)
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
	bD = Fn4492(m)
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
	bL = *(*int32)(unsafe.Add(a, _consts[123]))
	Fn4467(m, bL, 16906276)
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
	u = Fn3310(m, 16943086)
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
	n = Fn4277(m, l0, d, l4, -1, l5, aJ)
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
	Fn2323(m, E)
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
	Fn2323(m, d)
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
	Fn3245(m, aA)
	a = m.M
	bU = Fn3325(m, aA, 16913819, az)
	a = m.M
	if -1 < bU {
		goto M
	}
	Fn3249(m, l+12)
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
		bw = *(*int32)(unsafe.Add(a, _consts[123]))
		Fn4467(m, bw, 16906276)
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
	bF = *(*int32)(unsafe.Add(a, _consts[123]))
	Fn4467(m, bF, 16906276)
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
	Fn3245(m, au)
	a = m.M
	bR = Fn3325(m, au, 16979208, at)
	a = m.M
	if -1 < bR {
		goto ac
	}
	Fn3249(m, k+12)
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
	Fn2323(m, g)
	a = m.M
	t = C
	goto g
D:
	ah = 19697544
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
	am = al*24 + 19724404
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
	bP = Fn3316(m, ar, as+ar*r, s)
	a = m.M
	B = bP
	goto h
af:
	bM = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ai = bM
	goto ag
ah:
	j = Fn3297(m, s, 127)
	a = m.M
	if j != 0 {
		goto al
	}
	g = 0
	goto f
ai:
	am = al<<5 + 19723380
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
	bS = Fn3264(m, k+12)
	a = m.M
	C = bS
	goto ad
M:
	bV = Fn3264(m, l+12)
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
	Fn2323(m, d)
	a = m.M
	b = D
	goto a
G:
	bW = Fn1954(m, l2, u, aD)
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
	Fn2323(m, u)
	a = m.M
o:
	aG = bW
	goto H
J:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = 0
	bZ = Fn4278(m, n, l0)
	a = m.M
	if bZ < aK {
		aL = aK
		goto aq
	}
	b0 = Fn4274(m, n, base.B2i32(bY != 3))
	a = m.M
	aL = b0
aq:
	b1 = *(*int32)(unsafe.Add(a, uint32(n+48)))
	if b1 == 0 {
		goto ar
	}
	Fn4241(m, n)
	a = m.M
ar:
	Fn4279(m, n)
	a = m.M
	e = aL
	goto K
L:
	if l6 == 0 {
		goto i
	}
	O = 0
	i = Fn3310(m, 16905326)
	a = m.M
	if i == O {
		f = O
		goto b
	}
	w = Fn3310(m, 16911321)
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
	Fn2323(m, e)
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
	Fn2323(m, d)
	a = m.M
	b = R
	goto a
l:
	Fn2323(m, e)
	a = m.M
	b = Z
	goto a
au:
	if l2 == 0 {
		goto av
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if X == 19614240 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(X+84)))
	if ca&536870912 != 0 {
		goto m
	}
	cb = Fn2866(m, X, 19614240)
	a = m.M
	if cb != 0 {
		goto m
	}
av:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4467(m, cd, 16795158)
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
	b9 = Fn5582(m, H, 16936750, 16963679, c)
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
	Fn2323(m, e)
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
	Fn2323(m, d)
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
	Fn2323(m, f)
	a = m.M
t:
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, b5, 16904122)
	a = m.M
	b = b4
	goto a
p:
	Fn2323(m, i)
	a = m.M
	f = aY
	goto b
as:
	x = Fn4799(m, i)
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
	Fn2323(m, w)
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
	Q = Fn2349(m, x, w)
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
	Fn2323(m, x)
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
	F = Fn910(m, b7, f, 16963327, ba)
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
	Fn2323(m, d)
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
	Fn2323(m, f)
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
	Fn2323(m, F)
	a = m.M
	goto i
ay:
	b2 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+64)))
	a3 = base.B2i32(b3 != 0)
	goto az
m:
	bm = 0
	bn = Fn2017(m, l2, 16941341)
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
	cg = Fn2031(m, l2, 16941341, cf)
	a = m.M
	if cg < bo {
		Y = bo
		goto x
	}
aC:
	ch = Fn4013(m, e, l2, l3)
	a = m.M
	Y = ch
x:
	G = Y
	goto aw
}
func Fn5524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn2579(m, 36)
	a = m.M
	if b != 0 {
		goto E
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[4]))
	b7 = Fn1228(m, b6)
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
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[124])))
	if E == as {
		goto G
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[124]))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[125]))) = b9 + -1
	Fn2386(m, E)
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
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[35])))
	if G == cc {
		goto K
	}
	cd = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[35]))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[36]))) = ce + -1
	Fn2386(m, G)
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
	*(*int32)(unsafe.Add(a, uint32(i+24))) = 19614452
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
	Fn2323(m, H)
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
	Fn2323(m, I)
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
	Fn2323(m, J)
	a = m.M
k:
	Fn2582(m, b)
	a = m.M
	C = t
	goto d
O:
	Z = as
	goto I
G:
	at = Fn4588(m, 19608672)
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
	Fn2323(m, K)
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
	Fn2323(m, L)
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
	Fn2323(m, N)
	a = m.M
n:
	Fn2582(m, b)
	a = m.M
	C = ac
	goto d
K:
	aA = Fn4588(m, 19611248)
	a = m.M
	if aA != 0 {
		i = aA
		goto L
	}
	Fn1928(m, 19614452)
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
	Fn2323(m, O)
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
	Fn2323(m, P)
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
	Fn2323(m, Q)
	a = m.M
q:
	Fn2582(m, b)
	a = m.M
	C = ch
	goto d
R:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(k))) = X
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = X
	c = Fn5526(m, b, 19723140, 2, l0, k)
	a = m.M
	if c == 0 {
		goto a
	}
	a1 = 0
	cj = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ck = Fn1701(m, cj, c)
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
	cr = Fn1701(m, cq, c)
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
	cs = Fn1707(m, a6, v+-1, v, ae)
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
	Fn2323(m, c)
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
	Fn4503(m, 16937432, 1095)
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
	e = Fn2863(m, 19634640, ah)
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
	f = Fn2863(m, 19634640, aj)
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
	Fn2323(m, ap)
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
	Fn2323(m, U)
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
	Fn2323(m, V)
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
	Fn2323(m, W)
	a = m.M
u:
	Fn2582(m, b)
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
	Fn4503(m, 16937432, 1095)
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
	cP = Fn5529(m, b, cO)
	a = m.M
	if cP != 0 {
		goto c
	}
	goto f
Y:
	cN = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn4467(m, cN, 16819396)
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
	cL = Fn5528(m, b, cK)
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
	if cB == 19646544 {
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
	cH = Fn5528(m, b, cG)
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
	y = Fn1703(m, o, 0, cS)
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
	cT = Fn1708(m, o, bl, q, 0)
	a = m.M
	z = cT
	goto g
ak:
	bm = Fn1708(m, o, bl, q, y)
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
	Fn2323(m, y)
	a = m.M
	z = bm
	goto g
Z:
	if p != 0 {
		goto al
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(p+8)))
	A = Fn1703(m, p, 0, cZ)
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
	c0 = Fn1708(m, p, bq, r, 0)
	a = m.M
	B = c0
	goto e
am:
	br = Fn1708(m, p, bq, r, A)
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
	Fn2323(m, A)
	a = m.M
	B = br
	goto e
ac:
	al = 0
	g = Fn2863(m, 19634640, al)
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
	Fn2323(m, d)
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
	an = Fn5530(m, da, bS, d, h, s, bS)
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
	Fn2323(m, d)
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
	Fn2323(m, h)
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
func Fn5534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var o, ap, b, aq, ar, c, B, as, at, C, h, D, au, l, av, E int32
	var n, F, aw, ax, ay, az, aA, p, G, i, q, aB, aC, aD, aE, d int32
	var H, I, J, aF, K, aG, aH, aI, aJ, aK, aL, aM, aN, L, r, N int32
	var aO, O, aP, P, aQ, s, aR, aS, Q, R, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, S, t, T, a1, U, a2, V, a3, u, a4, a5, W, X, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, Y, v, Z, be, aa, bf, ab, bg, w int32
	var bh, bi, ac, ad, bj, bk, ae, bl, bm, bn, bo, af, x, ag, bp, ah int32
	var bq, ai, br, y, bs, bt, aj, ak, bu, bv, z, f, g, A, al, bw int32
	var bx, by, j, am, an, ao, bz, k, bA, bB, bC, e int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	o = 0
	ap = m.G0
	b = ap - 128
	m.G0 = b
	aq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+40)))
	bD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bE
	c = Fn5526(m, l0, l1, 5, l2, b+112)
	a = m.M
	if c == o {
		e = o
		goto b
	}
	B = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	at = Fn1701(m, as, c)
	a = m.M
	if at < B {
		d = B
		goto c
	}
	C = l0 + 4
	h = *(*int32)(unsafe.Add(a, uint32(C)))
	if h == 0 {
		goto e
	}
	D = 64
	au = *(*int32)(unsafe.Add(a, uint32(h+D)))
	*(*int32)(unsafe.Add(a, uint32(c+D))) = au
	l = *(*int32)(unsafe.Add(a, uint32(h+36)))
	if l == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if av == 1 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < E {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = E + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c+36))) = l
e:
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	n = 1
	F = *(*int32)(unsafe.Add(a, uint32(c+40)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+3)))
	if ax&n == 0 {
		goto o
	}
	if F == 3 {
		d = n
		goto c
	}
o:
	if F != 2 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = ay
p:
	if h == 0 {
		d = n
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aA = Fn1701(m, az, c)
	a = m.M
	if -1 < aA {
		d = n
		goto c
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = p
	G = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	i = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if i == p {
		d = p
		goto c
	}
	q = 0
	aB = Fn1707(m, G, i+-1, i, q)
	a = m.M
	if i == 1 {
		d = q
		goto c
	}
	if aB < 0 {
		d = q
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+i<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = aE
	d = 0
c:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto f
	}
	Fn2323(m, c)
	a = m.M
f:
	if d == 0 {
		e = o
		goto b
	}
	if ar != 1 {
		goto q
	}
	J = l0 + 4
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aF + 60
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	aH = aG | 128
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	bF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	aJ = Fn5532(m, l0, 19699668, 16, aI, b+96)
	a = m.M
	if aJ == 0 {
		goto a
	}
q:
	if l5 != 3 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(l6)))
	L = 16942755
	r = 0
	N = *(*int32)(unsafe.Add(a, _consts[126]))
	if N&64 == r {
		s = r
		goto h
	}
	aO = Fn9540(m, L)
	a = m.M
	O = *(*int32)(unsafe.Add(a, _consts[127]))
	if aO != O {
		s = r
		goto h
	}
	if N&32 == 0 {
		goto r
	}
	P = 19697852
s:
	aQ = Fn9530(m, P, L, O)
	a = m.M
	s = base.B2i32(aQ == 0)
h:
	if s == 0 {
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aR, 16942714)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = 1
	Fn4518(m, aS, aN, aL+Q, aM, aK+Q)
	a = m.M
a:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = z
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	g = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if g == z {
		e = z
		goto b
	}
	A = 0
	al = g + -1
	bw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw+87))))
	if bx&2 != 0 {
		goto u
	}
	Fn4503(m, 16937432, 1095)
	a = m.M
	k = -1
d:
	if g == 1 {
		e = A
		goto b
	}
	if k < 0 {
		e = A
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+12)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+g<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = bC
	e = 0
b:
	m.G0 = b + 128
	return e
g:
	if l3 == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(l6)))
	Y = 16942755
	v = 0
	Z = *(*int32)(unsafe.Add(a, _consts[128]))
	if Z&64 == v {
		w = v
		goto j
	}
	be = Fn9540(m, Y)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[129]))
	if be != aa {
		w = v
		goto j
	}
	if Z&32 == 0 {
		goto v
	}
	ab = 19697500
w:
	bg = Fn9530(m, ab, Y, aa)
	a = m.M
	w = base.B2i32(bg == 0)
j:
	if w == 0 {
		goto x
	}
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, bh, 16942714)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = 1
	Fn4518(m, bi, bd, bb+ac, bc, ba+ac)
	a = m.M
	goto a
t:
	R = l0 + 4
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	bH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	aU = Fn5532(m, l0, 19697832, 2, aT, b+80)
	a = m.M
	if aU == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(R)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	aW = Fn5532(m, l0, 19697832, 16, aV, b+64)
	a = m.M
	if aW == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(l6)))
	S = 16942755
	t = 0
	T = *(*int32)(unsafe.Add(a, _consts[130]))
	if T&64 == t {
		u = t
		goto k
	}
	a1 = Fn9540(m, S)
	a = m.M
	U = *(*int32)(unsafe.Add(a, _consts[131]))
	if a1 != U {
		u = t
		goto k
	}
	if T&32 == 0 {
		goto y
	}
	V = 19697644
z:
	a3 = Fn9530(m, V, S, U)
	a = m.M
	u = base.B2i32(a3 == 0)
k:
	if u == 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, a4, 16942714)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = 1
	Fn4518(m, a5, a0, aY+W, aZ, aX+W)
	a = m.M
	goto a
r:
	aP = *(*int32)(unsafe.Add(a, _consts[132]))
	P = aP
	goto s
A:
	X = l0 + 4
	a6 = *(*int32)(unsafe.Add(a, uint32(X)))
	bL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bM
	a7 = Fn5532(m, l0, 19697624, 2, a6, b+48)
	a = m.M
	if a7 == 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	bN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	a9 = Fn5532(m, l0, 19697624, 16, a8, b+32)
	a = m.M
	if a9 == 0 {
		goto a
	}
	goto g
y:
	a2 = *(*int32)(unsafe.Add(a, _consts[133]))
	V = a2
	goto z
i:
	ae = 1
	if l4 == 0 {
		e = ae
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(l6)))
	af = 16942755
	x = 0
	ag = *(*int32)(unsafe.Add(a, _consts[134]))
	if ag&64 == x {
		y = x
		goto l
	}
	bp = Fn9540(m, af)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, _consts[135]))
	if bp != ah {
		y = x
		goto l
	}
	if ag&32 == 0 {
		goto B
	}
	ai = 19697716
C:
	br = Fn9530(m, ai, af, ah)
	a = m.M
	y = base.B2i32(br == 0)
l:
	if y == 0 {
		goto D
	}
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, bs, 16942714)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = 1
	Fn4518(m, bt, bo, bm+aj, bn, bl+aj)
	a = m.M
	goto a
x:
	ad = 4
	bj = *(*int32)(unsafe.Add(a, uint32(l0+ad)))
	bP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	bk = Fn5532(m, l0, 19697480, ad, bj, b+16)
	a = m.M
	if bk == 0 {
		goto a
	}
	goto i
v:
	bf = *(*int32)(unsafe.Add(a, _consts[136]))
	ab = bf
	goto w
D:
	ak = 4
	bu = *(*int32)(unsafe.Add(a, uint32(l0+ak)))
	bR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bS
	bv = Fn5532(m, l0, 19697696, ak, bu, b)
	a = m.M
	if bv != 0 {
		e = ae
		goto b
	}
	goto a
B:
	bq = *(*int32)(unsafe.Add(a, _consts[137]))
	ai = bq
	goto C
u:
	if f != A {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(f+8)))
	j = Fn1703(m, f, 0, by)
	a = m.M
	if j != 0 {
		goto F
	}
	k = -1
	goto d
m:
	k = am
	goto d
E:
	bz = Fn1708(m, f, al, g, 0)
	a = m.M
	k = bz
	goto d
F:
	am = Fn1708(m, f, al, g, j)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto m
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto m
	}
	Fn2323(m, j)
	a = m.M
	k = am
	goto d
}
func Fn5536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, an, b, ao, ap, aq, x, ar, y, z, as, at, au, av, A, i int32
	var n, B, C, D, E, aw, F, ax, ay, az, aA, aB, aC, aD, aE, j int32
	var G, o, H, I, aF, J, aG, K, aH, L, aI, aJ, aK, aL, aM, p int32
	var N, k, O, q, P, Q, aN, R, aO, S, aP, T, aQ, aR, aS, aT int32
	var aU, r, U, V, aV, s, aW, W, aX, aY, aZ, a0, a1, X, a2, t int32
	var a3, Y, a4, a5, a6, a7, a8, l, Z, u, aa, ab, a9, ac, ba, ad int32
	var bb, ae, bc, bd, be, bf, bg, v, af, ag, bh, ah, bi, bj, bk, ai int32
	var d, f, aj, bl, bm, bn, g, ak, al, am, bo, h, w, bp, bq, br int32
	var c int32
	var bs, bt, bu, bv int64
	e = 0
	an = m.G0
	b = an - 64
	m.G0 = b
	ao = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	x = 40
	ar = *(*int32)(unsafe.Add(a, uint32(l1+x)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	y = l0 + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	as = *(*int32)(unsafe.Add(a, uint32(z+x)))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(z+60))))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	au = Fn5531(m, l0, 19699040, 3, l2, b+16)
	a = m.M
	if au == e {
		c = e
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	A = av + 20
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	n = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = B + 1
m:
	*(*int32)(unsafe.Add(a, uint32(A))) = n
	if i == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto c
	}
	Fn2323(m, i)
	a = m.M
c:
	if at&128 != 0 {
		goto n
	}
	if as != 1 {
		goto o
	}
n:
	E = l0 + 4
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aw + 60
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	ay = ax | 128
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aA = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	aB = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	aE = Fn5532(m, l0, 19699668, 16, aD, b)
	a = m.M
	if aE == 0 {
		c = e
		goto a
	}
o:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if G < 1 {
		goto d
	}
	o = j + 8
	H = G
	I = 0
p:
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	J = aF + 4
	aG = *(*int32)(unsafe.Add(a, uint32(J)))
	if aG == 0 {
		p = H
		goto g
	}
	K = 4
	aH = *(*int32)(unsafe.Add(a, uint32(l0+K)))
	L = aH + 52
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aJ = aI | K
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(J)))
	aL = Fn5529(m, l0, aK)
	a = m.M
	if aL != 0 {
		goto q
	}
	c = 0
a:
	m.G0 = b + 64
	return c
d:
	k = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if k == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O < 1 {
		goto e
	}
	q = k + 8
	P = O
	Q = 0
r:
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	R = aN + 4
	aO = *(*int32)(unsafe.Add(a, uint32(R)))
	if aO == 0 {
		r = P
		goto h
	}
	S = 4
	aP = *(*int32)(unsafe.Add(a, uint32(l0+S)))
	T = aP + 52
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aR = aQ | S
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(R)))
	aT = Fn5529(m, l0, aS)
	a = m.M
	if aT != 0 {
		goto s
	}
	c = 0
	goto a
g:
	N = I + 1
	if N < p {
		o = o + 4
		H = p
		I = N
		goto p
	}
	goto d
q:
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	p = aM
	goto g
e:
	V = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if V == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if aV == 0 {
		goto i
	}
	s = 4
	aW = *(*int32)(unsafe.Add(a, uint32(l0+s)))
	W = aW + 52
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aY = aX | s
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+s)))
	a1 = Fn5529(m, l0, a0)
	a = m.M
	if a1 == 0 {
		c = e
		goto a
	}
i:
	X = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if X == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if a2 == 0 {
		goto j
	}
	t = 4
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+t)))
	Y = a3 + 52
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	a5 = a4 | t
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+t)))
	a8 = Fn5529(m, l0, a7)
	a = m.M
	if a8 == 0 {
		c = e
		goto a
	}
j:
	l = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if l == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if Z < 1 {
		goto f
	}
	u = l + 8
	aa = Z
	ab = 0
t:
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	ac = a9 + 4
	ba = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ba == 0 {
		v = aa
		goto k
	}
	ad = 4
	bb = *(*int32)(unsafe.Add(a, uint32(l0+ad)))
	ae = bb + 52
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bd = bc | ad
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(ac)))
	bf = Fn5529(m, l0, be)
	a = m.M
	if bf != 0 {
		goto u
	}
	c = 0
	goto a
h:
	U = Q + 1
	if U < r {
		q = q + 4
		P = r
		Q = U
		goto r
	}
	goto e
s:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	r = aU
	goto h
f:
	if l3 == 0 {
		goto v
	}
	ag = 4
	bh = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	ah = bh + 52
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	bj = bi | ag
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bj)
	bk = Fn5529(m, l0, l3)
	a = m.M
	if bk == 0 {
		c = e
		goto a
	}
v:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = ai
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	f = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if f != 0 {
		goto w
	}
	c = 1
	goto a
k:
	af = ab + 1
	if af < v {
		u = u + 4
		aa = v
		ab = af
		goto t
	}
	goto f
u:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	v = bg
	goto k
w:
	aj = f + -1
	bl = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl+87))))
	if bm&2 != 0 {
		goto x
	}
	Fn4503(m, 16937432, 1095)
	a = m.M
	h = -1
b:
	if h < 0 {
		c = ai
		goto a
	}
	w = 1
	if f == w {
		c = w
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+f<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = br
	c = w
	goto a
x:
	if d != 0 {
		goto y
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d+8)))
	g = Fn1703(m, d, 0, bn)
	a = m.M
	if g != 0 {
		goto z
	}
	h = -1
	goto b
l:
	h = ak
	goto b
y:
	bo = Fn1708(m, d, aj, f, 0)
	a = m.M
	h = bo
	goto b
z:
	ak = Fn1708(m, d, aj, f, g)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto l
	}
	Fn2323(m, g)
	a = m.M
	h = ak
	goto b
}
func Fn5815(m *base.Module, l0 int32) {
	a := m.M
	var j, b, k, I, l, J, c, n, o, K, p, L, d, q, r, N int32
	var s, O, e, t, u, P, v, Q, f, w, x, R, y, S, g, z int32
	var A, T, B, U, h, C, D, V, E, W, i, F, G, X, H, Y int32
	j = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138]))) = j
	if b == j {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if k < 8 {
		goto i
	}
	Fn2582(m, b)
	a = m.M
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[140])))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[140]))) = n
	if c == n {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if 7 < o {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	p = K + o<<2
	L = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[139]))) = c
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[141])))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[141]))) = q
	if d == q {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if 7 < r {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	s = N + r<<2
	O = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[139]))) = d
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[142])))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[142]))) = t
	if e == t {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if 7 < u {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	v = P + u<<2
	Q = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[139]))) = e
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[143])))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[143]))) = w
	if f == w {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if 7 < x {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	y = R + x<<2
	S = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[139]))) = f
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[144])))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[144]))) = z
	if g == z {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if 7 < A {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	B = T + A<<2
	U = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[139]))) = g
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[145])))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[145]))) = C
	if h == C {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if 7 < D {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	E = V + D<<2
	W = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[139]))) = h
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[146])))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[146]))) = F
	if i == F {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if 7 < G {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	H = X + G<<2
	Y = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[139]))) = i
	return
i:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	l = I + k<<2
	J = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[139]))) = b
	goto a
j:
	Fn2582(m, c)
	a = m.M
	goto b
k:
	Fn2582(m, d)
	a = m.M
	goto c
l:
	Fn2582(m, e)
	a = m.M
	goto d
m:
	Fn2582(m, f)
	a = m.M
	goto e
n:
	Fn2582(m, g)
	a = m.M
	goto f
o:
	Fn2582(m, h)
	a = m.M
	goto g
h:
	return
p:
	Fn2582(m, i)
	a = m.M
	goto h
}
func Fn5927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aL, b, j, T, U, aM, aN, r, aO, aP, aQ, s, E, aR, V, aS int32
	var W, X, aT, t, aU, Y, Z, aV, aW, aX, aY, aZ, aa, a0, u, a1 int32
	var ab, ac, a2, a3, a4, a5, a6, ad, a7, v, k, e, F, ae, a8, af int32
	var c, G, a9, ba, ag, ah, ai, H, I, aj, ak, al, w, x, am, an int32
	var f, J, bb, ao, bc, g, ap, y, z, bd, aq, be, ar, as, n, at int32
	var bf, bg, K, bh, L, au, h, bi, N, bj, bk, av, aw, O, ax, ay int32
	var az, aA, aB, i, o, bl, P, bm, bn, A, bo, bp, bq, Q, br, bs int32
	var R, bt, bu, bv, bw, aC, aD, bx, aE, aF, by, d, B, aG, aH, C int32
	var bz, bA, S, D, bB, aI, aJ, p, l, bC, aK, q int32
	_, _, _, _, _, _, _, _, _, _, _ = aY, a5, a8, bb, bn, bp, bs, bu, by, bB, bC
	aL = m.G0
	b = aL - 80
	m.G0 = b
	if l2 == 0 {
		goto h
	}
	if 1 < uint32(l3) {
		goto h
	}
	if l4 == 0 {
		U = l2
		goto s
	}
h:
	j = 0
	T = Fn4625(m, l2, l3, j, l4, 19853596, j, 1, j, j, b+76)
	a = m.M
	if T == j {
		q = j
		goto c
	}
	U = T
s:
	if 1 <= l3 {
		goto t
	}
	X = 4
u:
	aT = m.G0
	t = aT - 16
	m.G0 = t
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if aU&2 != 0 {
		goto v
	}
	Z = 16893528
w:
	aV = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[18]))
	aY = Fn4454(m, aX, Z, t)
	a = m.M
	aa = aW
x:
	m.G0 = t + 16
	v = X
	k = aa
y:
	e = l0 + 80
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if F != 0 {
		goto z
	}
	ae = 1
A:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ae)
	if F != 0 {
		a8 = Fn5057(m, e, -1, 1)
		a = m.M
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = af
	c = Fn774(m, 32768, af)
	a = m.M
	if c != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = -1
C:
	d = 0
a:
	if d == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+256)))
	if B == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		goto f
	}
	Fn2323(m, B)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	bz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[105])))
	if bz != 0 {
		goto D
	}
	bA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[105]))) = 1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[106]))) = d
E:
	S = 0
F:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bB = base.B2i32(D == 1)
	if D == 1 {
		goto G
	}
	aI = D
H:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aI)
	if D == 1 {
		q = S
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aJ&1 == 0 {
		goto j
	}
	p = aJ
I:
	if p&2 == 0 {
		goto J
	}
	Fn5157(m, e, 1905, e)
	a = m.M
K:
	q = S
c:
	m.G0 = b + 80
	return q
L:
	a0 = m.G0
	u = a0 - 16
	m.G0 = u
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if a1&2 != 0 {
		goto M
	}
	ac = 16893528
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[18]))
	a5 = Fn4454(m, a4, ac, u)
	a = m.M
	ad = a3
O:
	m.G0 = u + 16
	if s != 0 {
		v = s
		k = ad
		goto y
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[104]))
	q = a7
	goto c
t:
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	aN = m.G0
	r = aN - 16
	m.G0 = r
	aO = Fn1789(m, aM, r+12)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aP == 0 {
		s = aO
		goto P
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, aQ, 16788227)
	a = m.M
	s = -1
P:
	m.G0 = r + 16
	if s != -1 {
		goto L
	}
	E = 0
	aR = *(*int32)(unsafe.Add(a, _consts[4]))
	V = *(*int32)(unsafe.Add(a, uint32(aR+88)))
	if V == E {
		W = E
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = aS
Q:
	if W != 0 {
		q = E
		goto c
	}
	X = -1
	goto u
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	aa = aZ
	goto x
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if Y != 0 {
		goto R
	}
	Z = 16899772
	goto w
S:
	a6 = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	ad = a6
	goto O
M:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if ab != 0 {
		goto S
	}
	ac = 16899772
	goto N
z:
	ae = F
	goto A
k:
	bx = *(*int32)(unsafe.Add(a, uint32(k+12)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16880257
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
	if aE != 0 {
		goto T
	}
	aF = 16890529
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	by = Fn4454(m, bx, 16830555, b)
	a = m.M
	d = c
	goto a
B:
	G = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if G == 0 {
		ag = c
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if a9 == 0 {
		goto V
	}
	ba = *(*int32)(unsafe.Add(a, uint32(G+20)))
	ah = ba
W:
	ai = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(ai))) = 32768
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = ah
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5281(m, H)
	a = m.M
	I = l0 + 8
	aj = Fn8711(m, I, v)
	a = m.M
	if H != 0 {
		goto X
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ah = ag
	goto W
V:
	ag = G + 16
	goto l
Y:
	if aj == -2 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ak != 0 {
		aA = ak
		aB = 32768
		i = aj
		goto m
	}
	al = l0 + 24
	w = 1
	x = 32768
Z:
	am = 16
	if uint32(w) < uint32(am) {
		goto aa
	}
	an = am
ab:
	f = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[147])))
	if x^2147483647 < f {
		goto ac
	}
	if f == 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+260)))
	if f < 0 {
		goto ad
	}
	if J^2147483647 < f {
		goto ae
	}
	g = J + f
af:
	ap = 256
	y = c + ap
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		aq = ap
		goto ag
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z+8)))
	aq = bd
ag:
	if g <= aq {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+268)))
	if be == 0 {
		n = g
		goto ah
	}
	ar = base.I32_div_s(g, int32(4))
	if ar^2147483647 < g {
		goto ai
	}
	as = ar
aj:
	n = as + g
ah:
	at = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if z == 0 {
		goto ak
	}
	if at == 0 {
		goto al
	}
	bf = Fn673(m, z, n)
	a = m.M
	if bf == 0 {
		goto d
	}
	h = -1
b:
	if h == 0 {
		goto am
	}
ac:
	bi = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bi, 17488352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = -1
	d = c
	goto a
X:
	Fn5299(m, H)
	a = m.M
	goto Y
m:
	if v != 4 {
		goto o
	}
	if i != 1 {
		goto o
	}
	o = Fn8706(m, I)
	a = m.M
	if o == 0 {
		goto an
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if o == -6 {
		goto ao
	}
	P = bl
ap:
	if P != 0 {
		A = P
		goto e
	}
	switch o + 5 {
	case 0:
		A = 16868017
		goto e
	default:
	case 2:
		goto aq
	case 3:
		goto ar
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16862897
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	bn = Fn4454(m, bm, 16834682, b+16)
	a = m.M
	d = c
	goto a
as:
	aA = az
	aB = ay
	i = ax
	goto m
am:
	N = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if N == 0 {
		av = c
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if bj == 0 {
		goto at
	}
	bk = *(*int32)(unsafe.Add(a, uint32(N+20)))
	aw = bk
au:
	*(*int32)(unsafe.Add(a, uint32(al))) = f
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = aw + x
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5281(m, O)
	a = m.M
	ax = Fn8711(m, I, v)
	a = m.M
	if O != 0 {
		goto av
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	an = w
	goto ab
n:
	h = 0
	goto b
ad:
	ao = J + f
	if -1 < ao {
		g = ao
		goto af
	}
	bc = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bc, 16883831)
	a = m.M
	h = -1
	goto b
ae:
	bb = Fn4493(m)
	a = m.M
	h = -1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c+260))) = g
	goto n
ai:
	as = 0
	goto aj
ak:
	if at == 0 {
		goto aw
	}
	K = Fn670(m, 0, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = K
	if K != 0 {
		goto ax
	}
	h = -1
	goto b
al:
	bg = Fn816(m, y, n)
	a = m.M
	if bg == 0 {
		goto d
	}
	h = -1
	goto b
q:
	base.MemoryCopy(m, au, c, int32(256))
	goto d
aw:
	L = Fn770(m, 0, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = L
	if L != 0 {
		goto ay
	}
	h = -1
	goto b
ax:
	bh = *(*int32)(unsafe.Add(a, uint32(K+20)))
	au = bh
	goto q
ay:
	au = L + 16
	goto q
p:
	aw = av
	goto au
at:
	av = N + 16
	goto p
az:
	if ax == -2 {
		goto k
	}
	ay = f + x
	az = *(*int32)(unsafe.Add(a, uint32(al)))
	if az == 0 {
		w = w + 1
		x = ay
		goto Z
	}
	goto as
av:
	Fn5299(m, O)
	a = m.M
	goto az
r:
	aD = Fn776(m, c, aB-aC)
	a = m.M
	if aD != 0 {
		S = aD
		goto F
	}
	goto C
an:
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+73))) = uint8(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	aC = bw
	goto r
o:
	switch i + 5 {
	case 0, 5:
		aC = aA
		goto r
	default:
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if i == -6 {
		goto aA
	}
	Q = bq
aB:
	if Q != 0 {
		R = Q
		goto g
	}
	switch i + 5 {
	case 0:
		R = 16868017
		goto g
	default:
	case 2:
		goto aC
	}
	br = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 16880257
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	bs = Fn4454(m, br, 16834682, b+48)
	a = m.M
	d = c
	goto a
e:
	bo = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 16862897
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	bp = Fn4454(m, bo, 16830555, b+32)
	a = m.M
	d = c
	goto a
ao:
	P = 16875404
	goto ap
ar:
	A = 16890529
	goto e
aq:
	A = 16939073
	goto e
g:
	bt = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 16880257
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bu = Fn4454(m, bt, 16830555, b+64)
	a = m.M
	d = c
	goto a
aA:
	Q = 16875404
	goto aB
aC:
	R = 16939073
	goto g
T:
	aF = aE
	goto U
i:
	goto E
D:
	Fn2582(m, d)
	a = m.M
	goto i
G:
	aI = 0
	goto H
j:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	goto j
J:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bC = base.B2i32(l == p&255)
	if l == p&255 {
		goto aE
	}
	aK = l
aF:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aK)
	if l == p&255 {
		goto K
	}
	if l&1 != 0 {
		p = l
		goto I
	}
	goto aD
aE:
	aK = 0
	goto aF
}
func Fn5936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	J = Fn4625(m, x, i, l2, j, 19854208, j, 2, j, j, c+60)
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
	Q = 16893528
q:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[18]))
	at = Fn4454(m, as, Q, t)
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
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 2129
	*(*int32)(unsafe.Add(a, uint32(b+40))) = 2130
	f = b + 8
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	ax = *(*int32)(unsafe.Add(a, _consts[104]))
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(b+68))) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(b+72))) = ax
	o = Fn8721(m, f, s, 16983231, 56)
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
		w = 16868017
		goto c
	default:
	case 2:
		goto x
	case 3:
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16796669
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	aU = Fn4454(m, aT, 16834682, c)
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
	Fn2323(m, b)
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
	ai = Fn1789(m, K, q+12)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aj == 0 {
		r = ai
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, ak, 16788227)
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
	Q = 16899772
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
	Fn2323(m, b)
	a = m.M
h:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aR, 16796622)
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
	Fn2323(m, b)
	a = m.M
i:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aP, 16853552)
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
	aA = Fn524(m, U, c+68, u)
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
	Fn519(m, c+68)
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
		v = 16868017
		goto d
	default:
	case 2:
		goto M
	case 3:
		goto N
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16795104
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	aN = Fn4454(m, aM, 16834682, c+32)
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
	aI = Fn8723(m, f, V+D, D)
	a = m.M
	if aI == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16210
	l = -4
	goto I
k:
	F = 0
	aF = Fn8700(m, F, F, F)
	a = m.M
	aG = Fn8700(m, aF, V, D)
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
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 16795104
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	aL = Fn4454(m, aK, 16830555, c+48)
	a = m.M
	goto j
K:
	G = 16875404
	goto L
N:
	v = 16890529
	goto d
M:
	v = 16939073
	goto d
c:
	aV = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 16796669
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	aW = Fn4454(m, aV, 16830555, c+16)
	a = m.M
	goto z
v:
	H = 16875404
	goto w
y:
	w = 16890529
	goto c
x:
	w = 16939073
	goto c
}
func Fn5982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = Fn4625(m, l1, l2, q, l3, 19856456, 2, 4, q, q, c+32)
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
	ce = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ce
	cf = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cf
	aP = m.G0
	d = aP - 64
	m.G0 = d
	ae = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if ae != 0 {
		goto q
	}
	y = 16972970
r:
	aQ = Fn575(m, s)
	a = m.M
	if aQ == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 0
	ac = Fn1816(m, s, d+60)
	a = m.M
	if ac != -1 {
		goto t
	}
	aR = Fn4469(m)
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
	aU = *(*int32)(unsafe.Add(a, _consts[22]))
	aV = Fn4454(m, aU, 16959614, d+16)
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
	a4 = Fn1789(m, af, A+12)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if a5 == 0 {
		B = a4
		goto v
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, a6, 16788227)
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
	bb = Fn1789(m, a9, C+aj)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bc == 0 {
		W = bb
		goto y
	}
	bd = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, bd, 16788227)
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
	bg = *(*int32)(unsafe.Add(a, _consts[150]))
	bh = Fn5715(m, bg, 1)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, _consts[151]))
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
	bi = *(*int32)(unsafe.Add(a, _consts[150]))
	Fn5714(m, bi)
	a = m.M
	Y = -14
k:
	bp = Fn5977(m, Y, l0, Q)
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
	Fn5245(m, 16794901, 17018182)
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
	a1 = *(*int32)(unsafe.Add(a, _consts[18]))
	a2 = Fn4454(m, a1, 16831319, d)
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
	aX = Fn4454(m, aW, 16959330, d+48)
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
	bl = *(*int32)(unsafe.Add(a, _consts[150]))
	Fn5714(m, bl)
	a = m.M
	ch = *(*int64)(unsafe.Add(a, uint32(k+28)))
	*(*int64)(unsafe.Add(a, uint32(c+48))) = ch
	X = *(*int32)(unsafe.Add(a, _consts[150]))
	if X != bk {
		bm = Fn5715(m, X, 1)
		a = m.M
		bn = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = bn + -1
		Fn5714(m, X)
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
	bx = Fn4454(m, bw, 16933639, c+16)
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
	bu = Fn4454(m, bt, 16933710, c)
	a = m.M
	j = bs
	goto a
I:
	by = *(*int32)(unsafe.Add(a, _consts[150]))
	bz = Fn5057(m, by, -1, 0)
	a = m.M
	bA = 0
	at = *(*int32)(unsafe.Add(a, _consts[151]))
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
	Z = *(*int32)(unsafe.Add(a, _consts[150]))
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
	Fn5083(m, Z)
	a = m.M
P:
	p = -14
b:
	cd = Fn5977(m, p, l0, Q)
	a = m.M
	if cd != 0 {
		goto Q
	}
	aM = 19619644
R:
	j = aM
	goto a
M:
	b = *(*int32)(unsafe.Add(a, uint32(E+20)))
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bD + G
	bE = 0
	aa = *(*int32)(unsafe.Add(a, _consts[150]))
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
	Fn5083(m, aa)
	a = m.M
U:
	e = Fn2576(m, 1, 24)
	a = m.M
	if e != 0 {
		goto V
	}
	bG = Fn4493(m)
	a = m.M
V:
	if e != 0 {
		goto W
	}
	bH = 0
	u = *(*int32)(unsafe.Add(a, _consts[150]))
	if u == bH {
		goto X
	}
	bI = Fn5057(m, u, -1, 0)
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
	Fn5083(m, u)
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
	bR = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4466(m, f, bR, 16853582)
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
	v = *(*int32)(unsafe.Add(a, _consts[150]))
	if v == bS {
		goto af
	}
	bT = Fn5057(m, v, -1, 0)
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
	Fn5083(m, v)
	a = m.M
l:
	Fn2578(m, e)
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
	bY = Fn5057(m, bX, -1, 0)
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
	Fn5083(m, ab)
	a = m.M
al:
	b7 = 0
	w = *(*int32)(unsafe.Add(a, _consts[150]))
	if w == b7 {
		goto am
	}
	b8 = Fn5057(m, w, -1, 0)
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
	Fn5083(m, w)
	a = m.M
m:
	if N != 0 {
		p = 0
		goto b
	}
	cc = Fn4383(m, e, 0)
	a = m.M
	Fn2578(m, e)
	a = m.M
	p = L
	goto b
ac:
	n = 0
	bN = Fn4382(m, f, t, 1, e)
	a = m.M
	if bN == n {
		o = n
		goto c
	}
	l = Fn4461(m, f)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if bO != 19605664 {
		goto n
	}
	bP = Fn4372(m, f, t, e)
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
	Fn2323(m, l)
	a = m.M
	J = 0
	goto f
ab:
	bM = Fn4382(m, f, t, 0, e)
	a = m.M
	J = bM
	goto f
n:
	bQ = Fn4385(m, f, t, e)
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
	Fn2323(m, l)
	a = m.M
	J = 0
	goto f
ap:
	Fn4460(m, f)
	a = m.M
	goto n
aq:
	Fn4451(m, f, l)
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
	i = Fn2575(m, 24)
	a = m.M
	if i != 0 {
		goto at
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[4]))
	b2 = Fn1228(m, b1)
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
func Fn6063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	L = 19857096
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
	aM = *(*int32)(unsafe.Add(a, _consts[18]))
	aN = Fn4454(m, aM, 16899538, o)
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
	return 19620436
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
	return 19620436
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
	z = base.B2i32(i == 19638760)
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
	ae = *(*int32)(unsafe.Add(a, _consts[152]))
	if 1073741823 < ae {
		c = 19571624
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = ae + 1
	return 19571624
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
	F = base.B2i32(j == 19638760)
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
	af = *(*int32)(unsafe.Add(a, _consts[153]))
	if 1073741823 < af {
		c = 19571608
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[153])) = af + 1
	return 19571608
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
	l = 19571608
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
	d = 19571624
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
	a1 = Fn2341(m, b, e, l2)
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
	Fn2323(m, b)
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
	Fn2323(m, e)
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
	ap = Fn2344(m, b, e, 2)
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
	Fn2323(m, b)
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
	Fn2323(m, e)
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
	Fn2323(m, b)
	a = m.M
	return 0
ab:
	ax = 19571608
	ay = *(*int32)(unsafe.Add(a, _consts[153]))
	if 1073741823 < ay {
		g = ax
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[153])) = ay + 1
	g = ax
	goto g
aa:
	av = 19571624
	aw = *(*int32)(unsafe.Add(a, _consts[152]))
	if 1073741823 < aw {
		g = av
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = aw + 1
	g = av
	goto g
d:
	aE = *(*int32)(unsafe.Add(a, _consts[153]))
	if 1073741823 < aE {
		c = 19571608
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[153])) = aE + 1
	return 19571608
b:
	aD = *(*int32)(unsafe.Add(a, _consts[152]))
	if 1073741823 < aD {
		c = 19571624
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = aD + 1
	return 19571624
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
func Fn6226(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ac = Fn6235(m, D, l1)
	a = m.M
	if ac != 0 {
		r = ac
		goto n
	}
	d = Fn2579(m, 48)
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
	Fn2323(m, B)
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
	bm = Fn6235(m, Y, r)
	a = m.M
	if bm != 0 {
		bt = bm
		goto C
	}
	e = Fn2579(m, 48)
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
	cG = Fn6232(m, l0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(o))) = cG
	goto e
z:
	E = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if E == 19618264 {
		goto o
	}
	ae = 19618264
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
	aU = 16811200
	S = 0
	aV = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aV&64 == S {
		T = S
		goto s
	}
	ce = Fn9540(m, aU)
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
	cg = Fn9530(m, aX, aU, aW)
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
	Fn3245(m, aZ)
	a = m.M
	ck = Fn3325(m, aZ, 16978159, aY)
	a = m.M
	if -1 < ck {
		goto V
	}
	Fn3249(m, l+12)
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
	Fn2323(m, c)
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
	Fn2323(m, A)
	a = m.M
g:
	Fn2582(m, d)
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
	Fn3245(m, a4)
	a = m.M
	cp = Fn3325(m, a4, 16978154, b)
	a = m.M
	if -1 < cp {
		goto aa
	}
	Fn3249(m, n+12)
	a = m.M
	a5 = 0
ab:
	m.G0 = n + 48
	h = a5
	goto b
Q:
	bU = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	aA = *(*int32)(unsafe.Add(a, uint32(bU)))
	aB = Fn9540(m, aA)
	a = m.M
	if -1 < aB {
		goto ac
	}
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, bW, 16876201)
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
	b0 = Fn2868(m, bY, i, v+12)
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
	Fn2323(m, i)
	a = m.M
u:
	if g == 0 {
		goto t
	}
	aG = Fn2334(m, g)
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
	Fn2323(m, g)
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
	Fn2323(m, y)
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
	Fn3245(m, aP)
	a = m.M
	b7 = Fn3325(m, aP, 16978167, aO)
	a = m.M
	if -1 < b7 {
		goto af
	}
	Fn3249(m, j+12)
	a = m.M
	aQ = 0
ag:
	m.G0 = j + 48
	h = aQ
	goto b
R:
	if s == 19619052 {
		goto ah
	}
	an = 19619052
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
	if at == 19619052 {
		goto y
	}
	bJ = Fn2866(m, at, 19619052)
	a = m.M
	if bJ != 0 {
		goto y
	}
	bK = Fn4492(m)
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
	Fn2323(m, u)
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
	bN = Fn1954(m, Q, 19702160, t+12)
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
	Fn2323(m, p)
	a = m.M
c:
	bQ = Fn4469(m)
	a = m.M
	if bQ != 0 {
		q = 0
		goto k
	}
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4467(m, bS, 16899221)
	a = m.M
	q = bR
	goto k
ac:
	aC = 0
	bX = Fn3308(m, aA, aB, 1, aC, aC)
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
	Fn3245(m, aS)
	a = m.M
	cc = Fn3325(m, aS, 16978214, aR)
	a = m.M
	if -1 < cc {
		goto ao
	}
	Fn3249(m, k+12)
	a = m.M
	aT = 0
ap:
	m.G0 = k + 48
	h = aT
	goto b
af:
	b8 = Fn3264(m, j+12)
	a = m.M
	aQ = b8
	goto ag
ao:
	cd = Fn3264(m, k+12)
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
	Fn2323(m, c)
	a = m.M
	goto a
S:
	cf = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aX = cf
	goto T
V:
	cl = Fn3264(m, l+12)
	a = m.M
	z = cl
	goto W
aa:
	cq = Fn3264(m, n+12)
	a = m.M
	a5 = cq
	goto ab
O:
	bc = 4
	goto P
A:
	bh = Fn2579(m, 24)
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
func Fn6649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, i, P, Q, R, S, q, T, r, U, s, V, t, W, u, X int32
	var v, Y, w, Z, x, aa, y, ab, z, ac, A, ad, B, ae, j, n int32
	var af, ag, k, ah, C, h, D, e int32
	var f, E, F, g, b, G, l, ai, o, c, d, H, p, I, J, K float64
	var L, N float64
	_ = R
	O = m.G0
	i = O - 16
	m.G0 = i
	if l2 == 3 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l2
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[18]))
	R = Fn4454(m, Q, 16914305, i)
	a = m.M
	e = P
b:
	m.G0 = i + 16
	return e
e:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn1450(m, S)
	a = m.M
	if base.F64_ne(f, float64(-1)) != 0 {
		goto f
	}
	q = 0
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, uint32(T+88)))
	if r == q {
		s = q
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = U
g:
	if s != 0 {
		e = 0
		goto b
	}
f:
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	E = Fn1450(m, V)
	a = m.M
	if base.F64_ne(E, float64(-1)) != 0 {
		goto h
	}
	t = 0
	W = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, uint32(W+88)))
	if u == t {
		v = t
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = X
i:
	if v != 0 {
		e = 0
		goto b
	}
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	F = Fn1450(m, Y)
	a = m.M
	if base.F64_ne(F, float64(-1)) != 0 {
		goto j
	}
	w = 0
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if x == w {
		y = w
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = aa
k:
	if y != 0 {
		e = 0
		goto b
	}
j:
	if base.F64_le(f, float64(0)) != 0 {
		goto a
	}
	if base.F64_ge(f, float64(1)) != 0 {
		goto a
	}
	g = base.F64_add(f, float64(-0.5))
	if base.F64_le(base.F64_abs(g), float64(0.425)) == 0 {
		goto l
	}
	b = base.F64_sub(float64(0.180625), base.F64_mul(g, g))
	G = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(b, float64(5226.495278852854)), float64(28729.085735721943)), b), float64(39307.89580009271)), b), float64(21213.794301586597)), b), float64(5394.196021424751)), b), float64(687.1870074920579)), b), float64(42.31333070160091)), b), float64(1))
	if base.F64_eq(G, float64(0)) != 0 {
		goto a
	}
	K = base.F64_div(base.F64_mul(g, base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(b, float64(2509.0809287301227)), float64(33430.57558358813)), b), float64(67265.7709270087)), b), float64(45921.95393154987)), b), float64(13731.69376550946)), b), float64(1971.5909503065513)), b), float64(133.14166789178438)), b), float64(3.3871328727963665))), G)
m:
	L = base.F64_add(base.F64_mul(K, F), E)
	if base.F64_ne(L, float64(-1)) != 0 {
		N = L
		goto c
	}
n:
	z = 0
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	A = *(*int32)(unsafe.Add(a, uint32(ac+88)))
	if A == z {
		B = z
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(A+4)))
	B = ad
o:
	if B == 0 {
		goto p
	}
	e = 0
	goto b
c:
	ae = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	if n == ae {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19]))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21]))) = ag + -1
	h = n
d:
	Fn2386(m, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h+8))) = N
	D = h
r:
	e = D
	goto b
a:
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ab, 16808170)
	a = m.M
	goto n
l:
	if base.F64_le(g, float64(0)) != 0 {
		goto s
	}
	l = base.F64_sub(float64(1), f)
t:
	if base.F64_le(l, float64(0)) != 0 {
		goto a
	}
	if base.F64_ge(l, float64(1)) != 0 {
		goto a
	}
	ai = Fn9440(m, l)
	a = m.M
	o = base.F64_sqrt(base.F64_neg(ai))
	if base.F64_le(o, float64(5)) == 0 {
		goto u
	}
	c = base.F64_add(o, float64(-1.6))
	H = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(c, float64(0.0007745450142783414)), float64(0.022723844989269184)), c), float64(0.2417807251774506)), c), float64(1.2704582524523684)), c), float64(3.6478483247632045)), c), float64(5.769497221460691)), c), float64(4.630337846156546)), c), float64(1.4234371107496835))
	p = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(c, float64(1.0507500716444169e-09)), float64(0.0005475938084995345)), c), float64(0.015198666563616457)), c), float64(0.14810397642748008)), c), float64(0.6897673349851)), c), float64(1.6763848301838038)), c), float64(2.053191626637759)), c), float64(1))
v:
	if base.F64_eq(p, float64(0)) != 0 {
		goto a
	}
	I = base.F64_div(H, p)
	if base.F64_lt(g, float64(0)) != 0 {
		goto w
	}
	J = I
x:
	K = J
	goto m
s:
	l = f
	goto t
u:
	d = base.F64_add(o, float64(-5))
	H = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(d, float64(2.0103343992922881e-07)), float64(2.7115555687434876e-05)), d), float64(0.0012426609473880784)), d), float64(0.026532189526576124)), d), float64(0.29656057182850487)), d), float64(1.7848265399172913)), d), float64(5.463784911164114)), d), float64(6.657904643501103))
	p = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(d, float64(2.0442631033899397e-15)), float64(1.421511758316446e-07)), d), float64(1.8463183175100548e-05)), d), float64(0.0007868691311456133)), d), float64(0.014875361290850615)), d), float64(0.1369298809227358)), d), float64(0.599832206555888)), d), float64(1))
	goto v
w:
	J = base.F64_neg(I)
	goto x
p:
	N = float64(-1)
	goto c
q:
	k = Fn2589(m, 16)
	a = m.M
	if k == 0 {
		ah = Fn4493(m)
		a = m.M
		D = ah
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19603868
	C = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < C {
		h = k
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = C + 1
	h = k
	goto d
}
func Fn6892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a5, f, l, S, E, T, n, a6, a7, c, a8, s, a9, t, ba, U int32
	var u, bb, F, j, V, W, X, Y, G, Z, aa, ab, H, ac, ad, bc int32
	var o, ae, bd, be, af, ag, v, bf, bg, bh, g, bi, bj, bk, ah, bl int32
	var d, bm, w, bn, x, bo, ai, y, bp, I, k, aj, ak, al, am, J int32
	var an, ao, ap, K, aq, ar, bq, p, as, br, bs, bt, at, bu, z, bv int32
	var au, av, bw, bx, by, bz, bA, aw, e, ax, L, ay, az, bB, bC, aA int32
	var aB, b, aC, bD, N, aD, bE, aE, aF, bF, aG, bG, aH, bH, bI, aI int32
	var aJ, A, aK, bJ, bK, aL, aM, aN, bL, bM, q, aO, aP, bN, bO, bP int32
	var aQ, bQ, O, aR, aS, aT, aU, bR, P, aV, aW, bS, bT, bU, bV, Q int32
	var R, bW, r, B, bX, C, aX, bY, bZ, b0, b1, b2, D, b3, aY, aZ int32
	var a0, a1, a2, b4, a3, b5, b6, h, b7, b8, b9, a4, ca, i int32
	var cb int64
	_, _, _ = bl, bz, ca
	a5 = m.G0
	f = a5 - 16
	m.G0 = f
	if l2 == 0 {
		goto g
	}
	if l4 != 0 {
		goto g
	}
	if uint32(l3+-1) < 2 {
		E = l2
		goto q
	}
g:
	l = 0
	S = Fn4625(m, l2, l3, l, l4, 19878832, 1, 2, l, l, f+8)
	a = m.M
	if S == l {
		i = l
		goto a
	}
	E = S
q:
	T = 0
	n = *(*int32)(unsafe.Add(a, uint32(E)))
	if n == 19619644 {
		af = T
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+87))))
	if a7&16 == 0 {
		goto r
	}
	c = Fn3380(m, n, f+4)
	a = m.M
	if c == 0 {
		goto b
	}
	if c&3 == 0 {
		j = c
		goto c
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a8 != 0 {
		goto s
	}
	ae = c - c
t:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ae == bd {
		af = c
		goto h
	}
	be = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, be, 16842662)
	a = m.M
b:
	i = 0
a:
	m.G0 = f + 16
	return i
r:
	b6 = m.G0
	h = b6 - 16
	m.G0 = h
	b7 = *(*int32)(unsafe.Add(a, _consts[18]))
	if n != 19619644 {
		goto u
	}
	a4 = 16896318
v:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(h))) = 16891100
	ca = Fn4454(m, b7, 16823403, h)
	a = m.M
	m.G0 = h + 16
	goto b
h:
	if l3 < 2 {
		at = T
		goto i
	}
	ag = 4
	v = *(*int32)(unsafe.Add(a, uint32(E+ag)))
	bf = *(*int32)(unsafe.Add(a, uint32(v+ag)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf+87))))
	if bg&16 != 0 {
		goto w
	}
	bh = m.G0
	g = bh - 16
	m.G0 = g
	bi = *(*int32)(unsafe.Add(a, _consts[18]))
	if v != 19619644 {
		goto x
	}
	ah = 16896318
y:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16982844
	*(*int32)(unsafe.Add(a, uint32(g))) = 16891100
	bl = Fn4454(m, bi, 16823403, g)
	a = m.M
	m.G0 = g + 16
	goto b
d:
	ae = o - c
	goto t
c:
	V = j + -5
	W = j + -4
z:
	X = 4
	Y = V + X
	G = W + X
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	aa = -2139062144
	if (16843008-Z|Z)&aa == aa {
		V = Y
		W = G
		goto z
	}
	ab = Y
	H = G
A:
	ac = 1
	ad = ab + ac
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bc != 0 {
		ab = ad
		H = H + ac
		goto A
	}
	o = ad
	goto d
s:
	s = c + 1
	if s&3 == 0 {
		j = s
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a9 == 0 {
		o = s
		goto d
	}
	t = c + 2
	if t&3 == 0 {
		j = t
		goto c
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ba == 0 {
		o = t
		goto d
	}
	U = 3
	u = c + U
	if u&U == 0 {
		j = u
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bb == 0 {
		o = u
		goto d
	}
	F = c + 4
	if F&3 != 0 {
		o = F
		goto d
	}
	j = F
	goto c
i:
	bu = m.G0
	z = bu - 16
	m.G0 = z
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if bv&2 != 0 {
		goto B
	}
	av = 16893528
C:
	bw = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bw
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[18]))
	bz = Fn4454(m, by, av, z)
	a = m.M
	aw = bx
D:
	m.G0 = z + 16
	e = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = 0
	L = *(*int32)(unsafe.Add(a, uint32(e+84)))
	ay = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if L&4 == ax {
		aB = ay
		goto E
	}
	az = *(*int32)(unsafe.Add(a, uint32(e+444)))
	bB = *(*int32)(unsafe.Add(a, uint32(az+16)))
	bC = *(*int32)(unsafe.Add(a, uint32(az+12)))
	aA = bB + bC
	aB = ay + aA<<2 + (aA+3)&-4 + 4
E:
	b = Fn4589(m, aB, (int32(uint32(L)>>14)&1+base.B2i32(L&24 != ax))<<3)
	a = m.M
	if b == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aC + 1
F:
	Fn2386(m, b)
	a = m.M
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if bD&4 == 0 {
		goto j
	}
	Fn2054(m, b, e)
	a = m.M
j:
	if b == 0 {
		goto b
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b+40))) = N
	*(*int32)(unsafe.Add(a, uint32(b+32))) = N
	*(*int32)(unsafe.Add(a, uint32(b+24))) = N
	aD = 36
	bE = *(*int32)(unsafe.Add(a, uint32(l0+aD)))
	*(*int32)(unsafe.Add(a, uint32(b+aD))) = bE
	aE = 16
	cb = *(*int64)(unsafe.Add(a, uint32(l0+aE)))
	*(*int64)(unsafe.Add(a, uint32(b+aE))) = cb
	aF = 28
	bF = *(*int32)(unsafe.Add(a, uint32(l0+aF)))
	*(*int32)(unsafe.Add(a, uint32(b+aF))) = bF
	aG = 44
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aG))))
	*(*uint8)(unsafe.Add(a, uint32(b+aG))) = uint8(bG)
	aH = 8
	bH = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	bI = Fn8877(m, bH, af, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+aH))) = bI
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aI {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI + 1
G:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b+52))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l0
	A = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if A == aJ {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aK + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if bJ == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+36)))
	aL = Fn2579(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aL
	if aL != 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	if aN != 0 {
		goto m
	}
	Fn2323(m, b)
	a = m.M
m:
	bL = *(*int32)(unsafe.Add(a, _consts[4]))
	bM = Fn1228(m, bL)
	a = m.M
	i = bM
	goto a
w:
	d = Fn3380(m, v, f)
	a = m.M
	if d == 0 {
		goto b
	}
	if d&3 == 0 {
		k = d
		goto e
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bm != 0 {
		goto H
	}
	as = d - d
I:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if as == br {
		at = d
		goto i
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bt, 16842662)
	a = m.M
	i = bs
	goto a
x:
	bj = *(*int32)(unsafe.Add(a, uint32(v+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	ah = bk
	goto y
f:
	as = p - d
	goto I
e:
	aj = k + -5
	ak = k + -4
J:
	al = 4
	am = aj + al
	J = ak + al
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	ao = -2139062144
	if (16843008-an|an)&ao == ao {
		aj = am
		ak = J
		goto J
	}
	ap = am
	K = J
K:
	aq = 1
	ar = ap + aq
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bq != 0 {
		ap = ar
		K = K + aq
		goto K
	}
	p = ar
	goto f
H:
	w = d + 1
	if w&3 == 0 {
		k = w
		goto e
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bn == 0 {
		p = w
		goto f
	}
	x = d + 2
	if x&3 == 0 {
		k = x
		goto e
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bo == 0 {
		p = x
		goto f
	}
	ai = 3
	y = d + ai
	if y&ai == 0 {
		k = y
		goto e
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bp == 0 {
		p = y
		goto f
	}
	I = d + 4
	if I&3 != 0 {
		p = I
		goto f
	}
	k = I
	goto e
L:
	bA = *(*int32)(unsafe.Add(a, uint32(au+12)))
	aw = bA
	goto D
B:
	au = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if au != 0 {
		goto L
	}
	av = 16899772
	goto C
l:
	q = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if q != 0 {
		goto M
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	if aP != 0 {
		goto n
	}
	Fn2323(m, b)
	a = m.M
n:
	bN = *(*int32)(unsafe.Add(a, _consts[4]))
	bO = Fn1228(m, bN)
	a = m.M
	i = bO
	goto a
M:
	if q == 0 {
		goto o
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	aQ = q + 4
	bQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if bP != bQ {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b
o:
	O = 19876032
	aR = -1
	aS = -4
N:
	aT = aR + 1
	aU = aS + 4
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	if bR != 0 {
		O = O + 32
		aR = aT
		aS = aU
		goto N
	}
	if uint32(aT) < 536870912 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b+52))) = 0
P:
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	if aW != 0 {
		goto p
	}
	Fn2323(m, b)
	a = m.M
p:
	bS = *(*int32)(unsafe.Add(a, _consts[4]))
	bT = Fn1228(m, bS)
	a = m.M
	i = bT
	goto a
Q:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[154]))
	if bV == bU {
		goto R
	}
	Q = P
	R = 19876064
S:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(R)))
	if bW != 0 {
		Q = Q + 4
		R = R + 32
		goto S
	}
	r = 19876064
	B = 0
T:
	bX = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	C = *(*int32)(unsafe.Add(a, uint32(bX+B)))
	if C == 0 {
		goto U
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aX + 1
V:
	bY = *(*int32)(unsafe.Add(a, uint32(b+52)))
	*(*int32)(unsafe.Add(a, uint32(bY+B))) = C
	bZ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	b0 = *(*int32)(unsafe.Add(a, uint32(r+-24)))
	b1 = *(*int32)(unsafe.Add(a, uint32(r+-28)))
	m.T0[b1].(func(*base.Module, int32, int32))(m, bZ, b0)
	a = m.M
U:
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b2 != 0 {
		r = r + 32
		B = B + 4
		goto T
	}
R:
	D = b + -8
	b3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if b3 == 0 {
		goto W
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	P = Fn2579(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+52))) = P
	if P != 0 {
		goto Q
	}
	goto P
X:
	i = b
	goto a
W:
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+3836)))
	a0 = aZ + 4
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = D
	a2 = b + -4
	b4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 | b4&3
	a3 = aY + 3824
	b5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ
	*(*int32)(unsafe.Add(a, uint32(a0))) = D
	goto X
u:
	b8 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	a4 = b9
	goto v
}
func Fn7138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, bV, b, bW, aE, s, aF, ad, t, bX, bY, aG, u, bZ, b0, d int32
	var b1, y, b2, z, b3, aH, A, b4, ae, p, aI, aJ, aK, aL, af, aM int32
	var aN, aO, ag, aP, aQ, b5, v, aR, b6, b7, b8, n, b9, ca, cb, aS int32
	var cc, B, C, ah, D, ai, aj, ak, E, aT, F, G, al, H, am, an int32
	var ao, I, aU, J, K, ap, L, aq, ar, as, N, aV, O, P, aW, cd int32
	var ce, aX, cf, at, cg, ch, o, c, e, aY, aZ, q, a0, ci, Q, R int32
	var cj, ck, a1, a2, a3, au, a4, a5, k, cl, cm, cn, co, a6, a7, a8 int32
	var a9, av, ba, cp, bb, cq, S, bc, g, bd, aw, be, bf, cr, bg, bh int32
	var bi, cs, bj, ct, cu, h, ax, bk, bl, cv, bm, cw, cx, bn, bo, bp int32
	var bq, cy, f, T, br, bs, bt, bu, cz, U, V, cA, cB, w, cC, bv int32
	var W, bw, bx, r, cD, by, bz, ay, az, bA, j, aA, bB, bC, cE, X int32
	var Y, cF, cG, bD, bE, bF, aB, bG, bH, l, cH, cI, cJ, cK, bI, bJ int32
	var bK, bL, aC, bM, cL, bN, cM, Z, bO, bP, bQ, aa, bR, bS, ab, bT int32
	var bU, i, cN int32
	var x, ac int64
	_, _, _ = cc, cC, cD
	aD = 0
	bV = m.G0
	b = bV - 112
	m.G0 = b
	if l3 == aD {
		aE = aD
		goto B
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	aE = bW
B:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	if l3 != 0 {
		goto t
	}
	if l1 == 0 {
		goto t
	}
	if uint32(l2+-1) < 2 {
		ad = l1
		goto C
	}
t:
	s = 0
	aF = Fn4625(m, l1, l2, s, l3, 19882684, 1, 2, s, s, b+44)
	a = m.M
	if aF == s {
		i = s
		goto a
	}
	ad = aF
C:
	t = 0
	bX = *(*int32)(unsafe.Add(a, uint32(ad)))
	bY = Fn524(m, bX, b, t)
	a = m.M
	if bY != 0 {
		i = t
		goto a
	}
	aG = 1
	if aE+l2 == aG {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	if u == 19619644 {
		goto u
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(u+4)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+87))))
	if b0&16 == 0 {
		goto D
	}
	d = Fn3380(m, u, b+52)
	a = m.M
	if d == 0 {
		i = t
		goto a
	}
	if d&3 == 0 {
		p = d
		goto b
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if b1 != 0 {
		goto E
	}
	aR = d - d
F:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aR == b6 {
		goto G
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, b7, 16842662)
	a = m.M
	i = t
a:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cN == 0 {
		goto H
	}
	Fn519(m, b)
	a = m.M
H:
	m.G0 = b + 112
	return i
h:
	i = 0
	goto a
c:
	if e != 0 {
		goto I
	}
	if c == 0 {
		goto J
	}
	if uint32(c) < 4 {
		goto i
	}
J:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto i
	}
	Fn2323(m, c)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, _consts[155]))
	if q == 0 {
		goto h
	}
	a0 = 19674560
	ci = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[156])))
	if R == ci {
		goto K
	}
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[156]))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[157]))) = ck + -1
	Fn2386(m, R)
	a = m.M
	k = R
L:
	*(*int32)(unsafe.Add(a, uint32(k+20))) = a0
	*(*int32)(unsafe.Add(a, uint32(k+16))) = q
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	cl = *(*int32)(unsafe.Add(a, uint32(q+4)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl+85))))
	if cm&64 != 0 {
		goto M
	}
	cn = *(*int32)(unsafe.Add(a, _consts[158]))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn+85))))
	if co&64 == 0 {
		S = k
		goto e
	}
M:
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+3836)))
	a8 = a7 + 4
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	av = k + -8
	*(*int32)(unsafe.Add(a, uint32(a9))) = av
	ba = k + -4
	cp = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 | cp&3
	bb = a6 + 3824
	cq = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = cq + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = a7
	*(*int32)(unsafe.Add(a, uint32(a8))) = av
	bc = k
N:
	i = bc
	goto a
u:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	o = ch
	c = aG
	e = cg
	goto c
G:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if D == 0 {
		F = ah
		G = D
		goto j
	}
	if D != ah&255 {
		F = ah
		G = D
		goto j
	}
	ai = d + 1
	aj = 16795052
O:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if E == 0 {
		F = ak
		G = E
		goto j
	}
	aT = 1
	if E == ak&255 {
		ai = ai + aT
		aj = aj + aT
		goto O
	}
	F = ak
	G = E
j:
	if G-F&255 != 0 {
		goto P
	}
	o = B
	c = 1
	e = C
	goto c
D:
	b8 = m.G0
	n = b8 - 16
	m.G0 = n
	b9 = *(*int32)(unsafe.Add(a, _consts[18]))
	if u != 19619644 {
		goto Q
	}
	aS = 16896318
R:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 17022718
	*(*int32)(unsafe.Add(a, uint32(n))) = 16911303
	cc = Fn4454(m, b9, 16823403, n)
	a = m.M
	m.G0 = n + 16
	i = t
	goto a
d:
	aR = v - d
	goto F
b:
	aI = p + -5
	aJ = p + -4
S:
	aK = 4
	aL = aI + aK
	af = aJ + aK
	aM = *(*int32)(unsafe.Add(a, uint32(af)))
	aN = -2139062144
	if (16843008-aM|aM)&aN == aN {
		aI = aL
		aJ = af
		goto S
	}
	aO = aL
	ag = af
T:
	aP = 1
	aQ = aO + aP
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if b5 != 0 {
		aO = aQ
		ag = ag + aP
		goto T
	}
	v = aQ
	goto d
E:
	y = d + 1
	if y&3 == 0 {
		p = y
		goto b
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if b2 == 0 {
		v = y
		goto d
	}
	z = d + 2
	if z&3 == 0 {
		p = z
		goto b
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if b3 == 0 {
		v = z
		goto d
	}
	aH = 3
	A = d + aH
	if A&aH == 0 {
		p = A
		goto b
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if b4 == 0 {
		v = A
		goto d
	}
	ae = d + 4
	if ae&3 != 0 {
		v = ae
		goto d
	}
	p = ae
	goto b
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(u+4)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	aS = cb
	goto R
P:
	al = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if H == 0 {
		J = al
		K = H
		goto k
	}
	if H != al&255 {
		J = al
		K = H
		goto k
	}
	am = d + 1
	an = 16892376
U:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if I == 0 {
		J = ao
		K = I
		goto k
	}
	aU = 1
	if I == ao&255 {
		am = am + aU
		an = an + aU
		goto U
	}
	J = ao
	K = I
k:
	if K-J&255 == 0 {
		o = B
		c = 2
		e = C
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if L == 0 {
		O = ap
		P = L
		goto l
	}
	if L != ap&255 {
		O = ap
		P = L
		goto l
	}
	aq = d + 1
	ar = 16913576
V:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if N == 0 {
		O = as
		P = N
		goto l
	}
	aV = 1
	if N == as&255 {
		aq = aq + aV
		ar = ar + aV
		goto V
	}
	O = as
	P = N
l:
	if P-O&255 == 0 {
		o = B
		c = 3
		e = C
		goto c
	}
	aW = Fn9540(m, d)
	a = m.M
	if -1 < aW {
		goto W
	}
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, ce, 16876201)
	a = m.M
	at = cd
X:
	if at != 0 {
		o = B
		c = at
		e = C
		goto c
	}
	goto h
W:
	aX = 0
	cf = Fn3308(m, d, aW, 1, aX, aX)
	a = m.M
	at = cf
	goto X
I:
	g = b + 68
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(g))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 127
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o + e
	aw = l0 + 8
	be = *(*int32)(unsafe.Add(a, uint32(aw)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+28)))
	if bf == bd {
		goto v
	}
	cr = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, b+104, be)
	a = m.M
	if cr != 0 {
		goto w
	}
v:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(bh) <= uint32(bg) {
		goto x
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aw)))
	cs = *(*int32)(unsafe.Add(a, uint32(bi+24)))
	bj = m.T0[cs].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+104, bi, b+52, bh-bg, g)
	a = m.M
	if bj == 0 {
		goto x
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aw)))
	cu = Fn7139(m, ct, b+52, c, bj)
	a = m.M
	if cu == 0 {
		goto v
	}
w:
	if c == 0 {
		goto Y
	}
	if uint32(c) < 4 {
		goto m
	}
Y:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto m
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto m
	}
	Fn2323(m, c)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aa == 0 {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bR {
		goto n
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bS
	if bS != 0 {
		goto n
	}
	Fn2323(m, aa)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if ab == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bT {
		goto o
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bU
	if bU != 0 {
		goto o
	}
	Fn2323(m, ab)
	a = m.M
o:
	goto h
e:
	bc = S
	goto N
K:
	a1 = Fn4590(m, 19637168, 2)
	a = m.M
	if a1 != 0 {
		k = a1
		goto L
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if a3 != 0 {
		goto y
	}
	Fn2323(m, q)
	a = m.M
y:
	au = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < a4 {
		S = au
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, _consts[27])) = a5
	if a5 != 0 {
		S = au
		goto e
	}
	Fn2323(m, a0)
	a = m.M
	S = au
	goto e
x:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if ax != 0 {
		goto Z
	}
	if h == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto p
	}
	Fn2323(m, h)
	a = m.M
p:
	cv = Fn3290(m)
	a = m.M
	f = cv
q:
	if f == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if T == 0 {
		goto r
	}
	br = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < br {
		goto r
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bs
	if bs != 0 {
		goto r
	}
	Fn2323(m, T)
	a = m.M
r:
	if c == 0 {
		goto aa
	}
	if uint32(c) < 4 {
		goto s
	}
aa:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto s
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto s
	}
	Fn2323(m, c)
	a = m.M
s:
	if 1029 < uint32(e+5) {
		goto ab
	}
	j = e<<4 + 19674560
f:
	if j != 0 {
		goto ac
	}
	aA = 0
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		i = aA
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		i = aA
		goto a
	}
	Fn2323(m, f)
	a = m.M
	i = aA
	goto a
Z:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b+101))))
	if cw != bm {
		f = h
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if cx != ax {
		goto ad
	}
	bq = h
ae:
	cy = Fn3295(m, bq)
	a = m.M
	f = cy
	goto q
ad:
	bn = Fn3296(m, h, ax)
	a = m.M
	if bn != 0 {
		bq = bn
		goto ae
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bo {
		goto z
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	if bp != 0 {
		goto z
	}
	Fn2323(m, h)
	a = m.M
z:
	f = 0
	goto q
ac:
	cE = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[156])))
	if Y == cE {
		goto af
	}
	cF = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[156]))) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[157]))) = cG + -1
	Fn2386(m, Y)
	a = m.M
	l = Y
ag:
	*(*int32)(unsafe.Add(a, uint32(l+20))) = j
	*(*int32)(unsafe.Add(a, uint32(l+16))) = f
	*(*int32)(unsafe.Add(a, uint32(l+12))) = -1
	cH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH+85))))
	if cI&64 != 0 {
		goto ah
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+85))))
	if cK&64 == 0 {
		Z = l
		goto g
	}
ah:
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+3836)))
	bK = bJ + 4
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aC = l + -8
	*(*int32)(unsafe.Add(a, uint32(bL))) = aC
	bM = l + -4
	cL = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL | cL&3
	bN = bI + 3824
	cM = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = cM + 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bJ
	*(*int32)(unsafe.Add(a, uint32(bK))) = aC
	bO = l
ai:
	i = bO
	goto a
ab:
	if 2147483646 < uint32(e+1073741823) {
		goto aj
	}
	cz = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[23])))
	if V == cz {
		goto ak
	}
	cA = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[23]))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[24]))) = cB + -1
	Fn2386(m, V)
	a = m.M
	W = V
al:
	bw = e >> 31
	*(*int32)(unsafe.Add(a, uint32(W+12))) = e ^ bw - bw
	bx = 8
	*(*int32)(unsafe.Add(a, uint32(W+bx))) = int32(uint32(e)>>30)&2 | bx
	j = W
	goto f
aj:
	r = Fn2589(m, 20)
	a = m.M
	if r != 0 {
		goto am
	}
	cD = Fn4493(m)
	a = m.M
	j = 0
	goto f
ak:
	w = Fn2589(m, 16)
	a = m.M
	if w == 0 {
		cC = Fn4493(m)
		a = m.M
		j = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 19610276
	bv = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < bv {
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = bv + 1
an:
	Fn2386(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w+8))) = 1
	W = w
	goto al
am:
	by = e >> 31
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 19610276
	bz = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < bz {
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = bz + 1
ao:
	Fn2386(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+8))) = int32(uint32(e)>>30)&2 | 16
	ay = r + 12
	az = e ^ by - by
ap:
	*(*int32)(unsafe.Add(a, uint32(ay))) = az & 1073741823
	bA = int32(uint32(az) >> 30)
	if bA != 0 {
		ay = ay + 4
		az = bA
		goto ap
	}
	j = r
	goto f
g:
	bO = Z
	goto ai
af:
	bD = Fn4590(m, 19637168, 2)
	a = m.M
	if bD != 0 {
		l = bD
		goto ag
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto A
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto A
	}
	Fn2323(m, f)
	a = m.M
A:
	aB = 0
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		Z = aB
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH != 0 {
		Z = aB
		goto g
	}
	Fn2323(m, j)
	a = m.M
	Z = aB
	goto g
}
func Fn7305(m *base.Module, l0 int32) int32 {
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
	T = Fn2882(m, E, 19887128, E, l0, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+4))) = T
	d = -1
	if T == 0 {
		c = d
		goto a
	}
	F = 0
	U = Fn2882(m, F, 19887148, F, l0, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U == 0 {
		c = d
		goto a
	}
	G = 0
	H = Fn2882(m, G, 19887168, G, l0, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = H
	if H == 0 {
		c = d
		goto a
	}
	V = 0
	W = Fn2882(m, V, 19887188, V, l0, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = W
	if W == 0 {
		c = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+8)))
	a8 = Fn2836(m, B)
	a = m.M
	if a8 != 0 {
		goto d
	}
	a9 = Fn2928(m, B)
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
	bc = Fn2836(m, C)
	a = m.M
	if bc != 0 {
		goto e
	}
	bd = Fn2928(m, C)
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
	r = Fn3310(m, 16851745)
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
	h = Fn2863(m, 19634640, J)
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
	*(*int32)(unsafe.Add(a, uint32(q))) = 16783970
	ah = 17007834
	N = 0
	bj = m.G0
	f = bj - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ah
	D = Fn5126(m, ah, N)
	a = m.M
	if D < N {
		s = N
		goto c
	}
	if D != 0 {
		goto z
	}
	s = 19619644
c:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b+20))) = s
	if s == 0 {
		c = d
		goto a
	}
	t = Fn3310(m, 16802707)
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
	ak = Fn2348(m, l, 16780736)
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
	Fn2323(m, l)
	a = m.M
f:
	u = Fn3310(m, 16818253)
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
	ap = Fn2348(m, n, 16836014)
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
	Fn2323(m, n)
	a = m.M
g:
	v = Fn3310(m, 16810293)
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
	au = Fn2348(m, j, 16839221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+48))) = au
	if au == 0 {
		e = j
		goto b
	}
	av = Fn2348(m, j, 16839705)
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
	Fn2323(m, j)
	a = m.M
h:
	w = Fn3310(m, 16812981)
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
	aA = Fn2348(m, g, 16836003)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+60))) = aA
	if aA == 0 {
		e = g
		goto b
	}
	aB = Fn2348(m, g, 16872519)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+52))) = aB
	if aB == 0 {
		e = g
		goto b
	}
	aC = Fn2348(m, g, 16872501)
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
	Fn2323(m, g)
	a = m.M
i:
	x = Fn3310(m, 16819471)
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
	aH = Fn2348(m, o, 16896439)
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
	Fn2323(m, o)
	a = m.M
j:
	y = Fn3310(m, 16873147)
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
	aM = Fn2348(m, p, 16872535)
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
	Fn2323(m, p)
	a = m.M
k:
	z = Fn3310(m, 16882281)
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
	A = Fn2348(m, k, 16794849)
	a = m.M
	if A == 0 {
		e = k
		goto b
	}
	aR = Fn888(m, A)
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
	Fn2323(m, A)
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
	i = Fn2863(m, 19634640, O)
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
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 19885992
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
	ba = Fn2857(m, B)
	a = m.M
	bb = Fn5134(m, l0, ba, B)
	a = m.M
	X = bb
	goto u
e:
	be = Fn2857(m, C)
	a = m.M
	bf = Fn5134(m, l0, be, C)
	a = m.M
	Y = bf
	goto v
w:
	bg = Fn4799(m, r)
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
	Fn2323(m, r)
	a = m.M
m:
	I = bg
	goto x
z:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bk
	if D == 1 {
		bl = Fn5127(m, f+8, f+4)
		a = m.M
		s = bl
		goto c
	}
	bm = Fn5128(m, f+8, f+4, 0, D)
	a = m.M
	s = bm
	goto c
A:
	bn = Fn4799(m, t)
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
	Fn2323(m, t)
	a = m.M
n:
	l = bn
	goto B
l:
	Fn2323(m, a5)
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
	bo = Fn4799(m, u)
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
	Fn2323(m, u)
	a = m.M
o:
	n = bo
	goto D
E:
	bp = Fn4799(m, v)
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
	Fn2323(m, v)
	a = m.M
p:
	j = bp
	goto F
G:
	bq = Fn4799(m, w)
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
	Fn2323(m, w)
	a = m.M
q:
	g = bq
	goto H
I:
	br = Fn4799(m, x)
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
	Fn2323(m, x)
	a = m.M
r:
	o = br
	goto J
K:
	bs = Fn4799(m, y)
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
	Fn2323(m, y)
	a = m.M
s:
	p = bs
	goto L
M:
	bt = Fn4799(m, z)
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
	Fn2323(m, z)
	a = m.M
t:
	k = bt
	goto N
}
func Fn7699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a5, J, n, b, a6, K, a7, aa, a8, a9, ba, bb, o, L, ab, bc int32
	var ac, bd, ad, be, ae, bf, af, bg, ag, bh, N, bi, bj, bk, O, ah int32
	var bl, ai, bm, bn, bo, e, P, bp, bq, aj, br, ak, bs, bt, bu, Q int32
	var al, am, bv, an, R, p, ao, c, bw, bx, s, by, bz, bA, t, ap int32
	var bB, aq, bC, ar, bD, bE, u, bF, bG, bH, v, as, bI, at, bJ, au int32
	var bK, bL, w, bM, bN, bO, x, av, bP, aw, bQ, ax, q, ay, az, y int32
	var S, aA, bR, z, bS, bT, bU, A, aB, bV, aC, bW, aD, aE, T, U int32
	var f, aF, bX, B, bY, bZ, b0, C, aG, b1, aH, b2, aI, aJ, aK, V int32
	var g, aL, b3, D, b4, b5, b6, E, aM, b7, aN, b8, aO, aP, W, r int32
	var aQ, b9, F, ca, cb, cc, G, aR, cd, aS, ce, aT, aU, aV, H, X int32
	var Y, cf, cg, I, ch, ci, cj, Z, ck, aW, cl, aX, cm, aY, h, i int32
	var j, k, l, aZ, a0, a1, a2, a3, a4, cn, d int32
	_ = bk
	a5 = m.G0
	J = a5 - 48
	m.G0 = J
	n = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 1 < uint32(n+-1) {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if n != 2 {
		K = 19619644
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	K = a6
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(a7+84)))
	if aa&134217728 == 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if a8 != 10 {
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+18))))
	if 11 < uint32(a9&127+-1) {
		goto c
	}
	ba = Fn7700(m, l0, b, K)
	a = m.M
	d = ba
a:
	m.G0 = J + 48
	return d
c:
	if l2 != 0 {
		goto l
	}
	an = 0
m:
	R = l1 + 16
	if 5 < uint32(n+-3) {
		goto e
	}
	if R == 0 {
		goto e
	}
	if l2 == 0 {
		c = R
		goto n
	}
e:
	p = 0
	ao = Fn4625(m, R, n, l2, p, 19900796, 3, 8, p, p, J)
	a = m.M
	if ao == p {
		d = p
		goto a
	}
	c = ao
n:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = m.G0
	s = bx - 16
	m.G0 = s
	by = Fn1789(m, bw, s+12)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bz == 0 {
		t = by
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, bA, 16788227)
	a = m.M
	t = -1
o:
	m.G0 = s + 16
	if t != -1 {
		goto p
	}
	ap = 0
	bB = *(*int32)(unsafe.Add(a, _consts[4]))
	aq = *(*int32)(unsafe.Add(a, uint32(bB+88)))
	if aq == ap {
		ar = ap
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	ar = bC
q:
	if ar != 0 {
		goto b
	}
p:
	bD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bE = m.G0
	u = bE - 16
	m.G0 = u
	bF = Fn1789(m, bD, u+12)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bG == 0 {
		v = bF
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, bH, 16788227)
	a = m.M
	v = -1
r:
	m.G0 = u + 16
	if v != -1 {
		goto s
	}
	as = 0
	bI = *(*int32)(unsafe.Add(a, _consts[4]))
	at = *(*int32)(unsafe.Add(a, uint32(bI+88)))
	if at == as {
		au = as
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = bJ
t:
	if au != 0 {
		goto b
	}
s:
	bK = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bL = m.G0
	w = bL - 16
	m.G0 = w
	bM = Fn1789(m, bK, w+12)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bN == 0 {
		x = bM
		goto u
	}
	bO = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, bO, 16788227)
	a = m.M
	x = -1
u:
	m.G0 = w + 16
	if x != -1 {
		goto v
	}
	av = 0
	bP = *(*int32)(unsafe.Add(a, _consts[4]))
	aw = *(*int32)(unsafe.Add(a, uint32(bP+88)))
	if aw == av {
		ax = av
		goto w
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = bQ
w:
	if ax != 0 {
		goto b
	}
v:
	q = 19619644
	ay = an + n
	az = ay + -3
	if az != 0 {
		goto x
	}
	y = 0
	h = y
	i = y
	j = q
	k = y
	l = y
d:
	aZ = 0
	a0 = h
	a1 = i
	a2 = j
	a3 = k
	a4 = l
y:
	cn = Fn7580(m, t, v, x, a0, a1, a4, a3, a2, aZ, l0)
	a = m.M
	d = cn
	goto a
k:
	if aa&268435456 == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if bb != 10 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+16)))
	L = o & 32
	switch int32(uint32(o)>>2)&7 + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	if L == 0 {
		goto B
	}
	if o&64 != 0 {
		goto C
	}
	af = 28
D:
	ag = b + af
E:
	bh = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	N = bh
f:
	if 11 < uint32(N&127+-1) {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+87))))
	if bj&16 != 0 {
		goto F
	}
	bk = Fn4492(m)
	a = m.M
	e = 0
g:
	if e != 0 {
		goto G
	}
	P = 0
	bp = *(*int32)(unsafe.Add(a, _consts[107]))
	bq = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = *(*int32)(unsafe.Add(a, uint32(bq+88)))
	if aj == P {
		ak = P
		goto H
	}
	br = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = br
H:
	bs = Fn4470(m, ak, bp)
	a = m.M
	if bs == 0 {
		d = P
		goto a
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bu, 16998852)
	a = m.M
	d = bt
	goto a
A:
	if L == 0 {
		goto I
	}
	if o&64 != 0 {
		goto J
	}
	ad = 28
K:
	ae = b + ad
L:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(ae+4))))
	N = bf
	goto f
z:
	if L == 0 {
		goto M
	}
	if o&64 != 0 {
		goto N
	}
	ab = 28
O:
	ac = b + ab
P:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ac+2))))
	N = bd
	goto f
M:
	bc = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ac = bc
	goto P
N:
	ab = 20
	goto O
I:
	be = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ae = be
	goto L
J:
	ad = 20
	goto K
B:
	bg = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ag = bg
	goto E
C:
	af = 20
	goto D
G:
	Q = Fn7700(m, l0, e, K)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		d = Q
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		d = Q
		goto a
	}
	Fn2323(m, e)
	a = m.M
	d = Q
	goto a
F:
	O = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if O&28 != 4 {
		goto Q
	}
	if O&32 == 0 {
		goto R
	}
	if O&64 != 0 {
		goto S
	}
	ah = 28
T:
	ai = b + ah
U:
	bm = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bn = Fn770(m, ai, bm)
	a = m.M
	e = bn
	goto g
Q:
	bo = Fn3363(m, b, 0, 256)
	a = m.M
	e = bo
	goto g
R:
	bl = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ai = bl
	goto U
S:
	ah = 20
	goto T
l:
	bv = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	an = bv
	goto m
b:
	d = 0
	goto a
x:
	S = 0
	aA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aA == S {
		U = az
		f = S
		goto h
	}
	bR = m.G0
	z = bR - 16
	m.G0 = z
	bS = Fn1789(m, aA, z+12)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bT == 0 {
		A = bS
		goto V
	}
	bU = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, bU, 16788227)
	a = m.M
	A = -1
V:
	m.G0 = z + 16
	if A != -1 {
		goto W
	}
	aB = 0
	bV = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = *(*int32)(unsafe.Add(a, uint32(bV+88)))
	if aC == aB {
		aD = aB
		goto X
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	aD = bW
X:
	if aD != 0 {
		goto b
	}
W:
	aE = ay + -4
	if aE != 0 {
		U = aE
		f = A
		goto h
	}
	T = 0
	h = A
	i = T
	j = q
	k = T
	l = T
	goto d
h:
	aF = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aF == 0 {
		V = U
		g = S
		goto i
	}
	bX = m.G0
	B = bX - 16
	m.G0 = B
	bY = Fn1789(m, aF, B+12)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if bZ == 0 {
		C = bY
		goto Y
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, b0, 16788227)
	a = m.M
	C = -1
Y:
	m.G0 = B + 16
	if C != -1 {
		goto Z
	}
	aG = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[4]))
	aH = *(*int32)(unsafe.Add(a, uint32(b1+88)))
	if aH == aG {
		aI = aG
		goto aa
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	aI = b2
aa:
	if aI != 0 {
		goto b
	}
Z:
	aJ = U + -1
	if aJ != 0 {
		V = aJ
		g = C
		goto i
	}
	aK = 0
	h = f
	i = C
	j = q
	k = aK
	l = aK
	goto d
i:
	aL = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aL != 0 {
		goto ab
	}
	W = V
	r = 0
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aQ == 0 {
		aV = W
		H = 0
		goto ad
	}
	b9 = m.G0
	F = b9 - 16
	m.G0 = F
	ca = Fn1789(m, aQ, F+12)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if cb == 0 {
		G = ca
		goto ae
	}
	cc = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, cc, 16788227)
	a = m.M
	G = -1
ae:
	m.G0 = F + 16
	if G != -1 {
		goto af
	}
	aR = 0
	cd = *(*int32)(unsafe.Add(a, _consts[4]))
	aS = *(*int32)(unsafe.Add(a, uint32(cd+88)))
	if aS == aR {
		aT = aR
		goto ag
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	aT = ce
ag:
	if aT != 0 {
		goto b
	}
af:
	aU = W + -1
	if aU == 0 {
		h = f
		i = g
		j = q
		k = G
		l = r
		goto d
	}
	aV = aU
	H = G
ad:
	X = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if X != 0 {
		goto ah
	}
	Y = 19619644
ai:
	cf = *(*int32)(unsafe.Add(a, uint32(c+32)))
	cg = m.G0
	I = cg - 16
	m.G0 = I
	ch = Fn1789(m, cf, I+12)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if ci == 0 {
		Z = ch
		goto aj
	}
	cj = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, cj, 16788227)
	a = m.M
	Z = -1
aj:
	m.G0 = I + 16
	if Z == -1 {
		goto ak
	}
	ck = Fn7580(m, t, v, x, f, g, r, H, Y, Z, l0)
	a = m.M
	d = ck
	goto a
ab:
	b3 = m.G0
	D = b3 - 16
	m.G0 = D
	b4 = Fn1789(m, aL, D+12)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if b5 == 0 {
		E = b4
		goto al
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, b6, 16788227)
	a = m.M
	E = -1
al:
	m.G0 = D + 16
	if E != -1 {
		goto am
	}
	aM = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[4]))
	aN = *(*int32)(unsafe.Add(a, uint32(b7+88)))
	if aN == aM {
		aO = aM
		goto an
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	aO = b8
an:
	if aO != 0 {
		goto b
	}
am:
	aP = V + -1
	if aP != 0 {
		W = aP
		r = E
		goto ac
	}
	h = f
	i = g
	j = q
	k = 0
	l = E
	goto d
ah:
	if aV == 1 {
		h = f
		i = g
		j = X
		k = H
		l = r
		goto d
	}
	Y = X
	goto ai
ak:
	aW = 0
	cl = *(*int32)(unsafe.Add(a, _consts[4]))
	aX = *(*int32)(unsafe.Add(a, uint32(cl+88)))
	if aX == aW {
		aY = aW
		goto ao
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	aY = cm
ao:
	if aY == 0 {
		aZ = -1
		a0 = f
		a1 = g
		a2 = Y
		a3 = H
		a4 = r
		goto y
	}
	goto b
	goto b
}
func Fn7720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, b, bi, Y, k, aE, Z, aa, aF, e, bj, bk, bl, g, bm, bn int32
	var bo, aG, bp, aH, bq, br, bs, s, ab, aI, bt, bu, bv, aJ, bw, bx int32
	var by, aK, bz, aL, bA, l, aM, aN, v, bB, bC, bD, h, bE, bF, bG int32
	var aO, bH, f, bI, w, bJ, x, bK, aP, y, bL, ac, n, aQ, aR, aS int32
	var aT, ad, aU, aV, aW, ae, aX, aY, bM, t, aZ, bN, bO, bP, c, af int32
	var bQ, bR, bS, i, ag, z, ah, ai, aj, A, a0, B, C, ak, D, al int32
	var am, an, E, a1, F, G, ao, H, ap, aq, ar, I, a2, J, K, as int32
	var L, at, au, av, N, a3, O, P, aw, Q, ax, ay, az, R, a4, S int32
	var T, aA, U, aB, aC, aD, V, a5, W, X, a6, bT, bU, a7, bV, o int32
	var p, bW, bX, bY, a8, bZ, b0, b1, b2, b3, b4, q, a9, b5, b6, j int32
	var u, b7, b8, b9, ba, bb, bc, bd, ca, cb, be, cc, r, bf, bg, cd int32
	var d int32
	_, _, _, _ = bp, bs, bH, bU
	bh = m.G0
	b = bh - 176
	m.G0 = b
	if l3 == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	Y = bi + l2
m:
	k = 0
	aE = Fn4625(m, l1, l2, k, l3, 19900516, k, 2, k, k, b+52)
	a = m.M
	if aE == k {
		d = k
		goto a
	}
	Z = aE
	aa = Y
q:
	aF = 0
	if aa != 0 {
		goto r
	}
	c = aF
	af = 84
n:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+22))))
	i = bQ<<8 | bR<<16 | bS
	if c == 0 {
		goto o
	}
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if z == 0 {
		B = ag
		C = z
		goto f
	}
	if z != ag&255 {
		B = ag
		C = z
		goto f
	}
	ah = c + 1
	ai = 16850991
s:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if A == 0 {
		B = aj
		C = A
		goto f
	}
	a0 = 1
	if A == aj&255 {
		ah = ah + a0
		ai = ai + a0
		goto s
	}
	B = aj
	C = A
f:
	if C-B&255 == 0 {
		goto o
	}
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if D == 0 {
		F = ak
		G = D
		goto g
	}
	if D != ak&255 {
		F = ak
		G = D
		goto g
	}
	al = c + 1
	am = 16807338
t:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if E == 0 {
		F = an
		G = E
		goto g
	}
	a1 = 1
	if E == an&255 {
		al = al + a1
		am = am + a1
		goto t
	}
	F = an
	G = E
g:
	if G-F&255 != 0 {
		goto u
	}
	o = i
	p = 0
b:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	a8 = 16
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+a8))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = o
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b2
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b1
	*(*int32)(unsafe.Add(a, uint32(b+a8))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(b))) = bW | bX<<8
	b3 = *(*int32)(unsafe.Add(a, uint32(p<<3)+uint32(_consts[164])))
	b4 = m.G0
	q = b4 - 48
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b
	a9 = q + 12
	Fn3245(m, a9)
	a = m.M
	b5 = Fn3325(m, a9, b3, b)
	a = m.M
	if -1 < b5 {
		goto v
	}
	Fn3249(m, q+12)
	a = m.M
	j = 0
w:
	m.G0 = q + 48
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	u = 0
	if j == u {
		d = u
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if b7 != 0 {
		goto x
	}
	d = j
a:
	m.G0 = b + 176
	return d
p:
	if l1 == 0 {
		Y = l2
		goto m
	}
	if 3 <= uint32(l2) {
		Y = l2
		goto m
	}
	Z = l1
	aa = l2
	goto q
r:
	e = *(*int32)(unsafe.Add(a, uint32(Z)))
	if e != 0 {
		goto y
	}
	aM = 84
z:
	aN = 4
	v = *(*int32)(unsafe.Add(a, uint32(Z+aN)))
	bB = *(*int32)(unsafe.Add(a, uint32(v+aN)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB+87))))
	if bC&16 != 0 {
		goto A
	}
	bD = m.G0
	h = bD - 16
	m.G0 = h
	bE = *(*int32)(unsafe.Add(a, _consts[18]))
	if v != 19619644 {
		goto B
	}
	aO = 16896318
C:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 17028763
	*(*int32)(unsafe.Add(a, uint32(h))) = 16800193
	bH = Fn4454(m, bE, 16823403, h)
	a = m.M
	m.G0 = h + 16
	d = 0
	goto a
y:
	bj = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+87))))
	if bk&16 != 0 {
		goto D
	}
	bl = m.G0
	g = bl - 16
	m.G0 = g
	bm = *(*int32)(unsafe.Add(a, _consts[18]))
	if e != 19619644 {
		goto E
	}
	aG = 16896318
F:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16842761
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 17027797
	*(*int32)(unsafe.Add(a, uint32(g))) = 16800193
	bp = Fn4454(m, bm, 16823403, g)
	a = m.M
	m.G0 = g + 16
	d = 0
	goto a
D:
	aH = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aH == 1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[18]))
	bs = Fn4454(m, br, 16918719, b+32)
	a = m.M
	d = bq
	goto a
E:
	bn = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	aG = bo
	goto F
G:
	s = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ab = s & 32
	switch int32(uint32(s)>>2)&7 + -1 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	if ab == 0 {
		goto J
	}
	if s&64 != 0 {
		goto K
	}
	aK = 28
L:
	aL = e + aK
M:
	bA = *(*int32)(unsafe.Add(a, uint32(aL)))
	l = bA
e:
	if aa == 1 {
		c = aF
		af = l
		goto n
	}
	aM = l
	goto z
I:
	if ab == 0 {
		goto N
	}
	if s&64 != 0 {
		goto O
	}
	aJ = 28
P:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(e+aJ))))
	l = bw
	goto e
H:
	if ab == 0 {
		goto Q
	}
	if s&64 != 0 {
		goto R
	}
	aI = 28
S:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e+aI))))
	l = bt
	goto e
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(e+28)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	l = bv
	goto e
R:
	aI = 20
	goto S
N:
	bx = *(*int32)(unsafe.Add(a, uint32(e+28)))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	l = by
	goto e
O:
	aJ = 20
	goto P
J:
	bz = *(*int32)(unsafe.Add(a, uint32(e+28)))
	aL = bz
	goto M
K:
	aK = 20
	goto L
A:
	f = Fn3380(m, v, b+48)
	a = m.M
	if f != 0 {
		goto T
	}
	d = 0
	goto a
B:
	bF = *(*int32)(unsafe.Add(a, uint32(v+4)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+12)))
	aO = bG
	goto C
T:
	if f&3 == 0 {
		n = f
		goto c
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bI != 0 {
		goto U
	}
	aZ = f - f
V:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aZ == bN {
		c = f
		af = aM
		goto n
	}
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bP, 16842662)
	a = m.M
	d = bO
	goto a
d:
	aZ = t - f
	goto V
c:
	aQ = n + -5
	aR = n + -4
W:
	aS = 4
	aT = aQ + aS
	ad = aR + aS
	aU = *(*int32)(unsafe.Add(a, uint32(ad)))
	aV = -2139062144
	if (16843008-aU|aU)&aV == aV {
		aQ = aT
		aR = ad
		goto W
	}
	aW = aT
	ae = ad
X:
	aX = 1
	aY = aW + aX
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if bM != 0 {
		aW = aY
		ae = ae + aX
		goto X
	}
	t = aY
	goto d
U:
	w = f + 1
	if w&3 == 0 {
		n = w
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bJ == 0 {
		t = w
		goto d
	}
	x = f + 2
	if x&3 == 0 {
		n = x
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bK == 0 {
		t = x
		goto d
	}
	aP = 3
	y = f + aP
	if y&aP == 0 {
		n = y
		goto c
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bL == 0 {
		t = y
		goto d
	}
	ac = f + 4
	if ac&3 != 0 {
		t = ac
		goto d
	}
	n = ac
	goto c
Y:
	bV = base.I32_div_u_s(i, int32(1000))
	o = bV
	p = 3
	goto b
o:
	if i != 0 {
		goto Z
	}
	a7 = 2
aa:
	o = i
	p = a7
	goto b
u:
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[165])))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if H == 0 {
		J = ao
		K = H
		goto h
	}
	if H != ao&255 {
		J = ao
		K = H
		goto h
	}
	ap = c + 1
	aq = 16817296
ab:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if I == 0 {
		J = ar
		K = I
		goto h
	}
	a2 = 1
	if I == ar&255 {
		ap = ap + a2
		aq = aq + a2
		goto ab
	}
	J = ar
	K = I
h:
	if K-J&255 == 0 {
		o = i
		p = 1
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if L == 0 {
		O = as
		P = L
		goto i
	}
	if L != as&255 {
		O = as
		P = L
		goto i
	}
	at = c + 1
	au = 16821814
ac:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if N == 0 {
		O = av
		P = N
		goto i
	}
	a3 = 1
	if N == av&255 {
		at = at + a3
		au = au + a3
		goto ac
	}
	O = av
	P = N
i:
	if P-O&255 == 0 {
		o = i
		p = 2
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Q == 0 {
		S = aw
		T = Q
		goto j
	}
	if Q != aw&255 {
		S = aw
		T = Q
		goto j
	}
	ax = c + 1
	ay = 16821768
ad:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if R == 0 {
		S = az
		T = R
		goto j
	}
	a4 = 1
	if R == az&255 {
		ax = ax + a4
		ay = ay + a4
		goto ad
	}
	S = az
	T = R
j:
	if T-S&255 == 0 {
		goto Y
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if U == 0 {
		W = aA
		X = U
		goto k
	}
	if U != aA&255 {
		W = aA
		X = U
		goto k
	}
	aB = c + 1
	aC = 16821644
ae:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if V == 0 {
		W = aD
		X = V
		goto k
	}
	a5 = 1
	if V == aD&255 {
		aB = aB + a5
		aC = aC + a5
		goto ae
	}
	W = aD
	X = V
k:
	if X-W&255 == 0 {
		o = i
		p = 4
		goto b
	}
	a6 = 0
	bT = *(*int32)(unsafe.Add(a, _consts[5]))
	bU = Fn4454(m, bT, 16888220, a6)
	a = m.M
	d = a6
	goto a
Z:
	a7 = 4
	goto aa
v:
	b6 = Fn3264(m, q+12)
	a = m.M
	j = b6
	goto w
x:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	b9 = Fn7657(m, b+64, 16980213, b8, l0)
	a = m.M
	if -1 < b9 {
		goto af
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		d = u
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		d = u
		goto a
	}
	Fn2323(m, j)
	a = m.M
	d = u
	goto a
af:
	bc = b + 64
	bd = Fn9540(m, bc)
	a = m.M
	if -1 < bd {
		goto ag
	}
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, cb, 16876201)
	a = m.M
	r = ca
ah:
	Fn3451(m, b+60, r)
	a = m.M
	if r == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	if bg != 0 {
		goto l
	}
	Fn2323(m, r)
	a = m.M
l:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = cd
	goto a
ag:
	be = 0
	cc = Fn3308(m, bc, bd, 1, be, be)
	a = m.M
	r = cc
	goto ah
}
func Fn8032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cl = Fn4626(m, 16871537, l2, 1, 2)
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
	co = Fn1789(m, cm, N+12)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if cp == 0 {
		s = co
		goto N
	}
	cq = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, cq, 16788227)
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
	Fn4467(m, bT, 16930740)
	a = m.M
	b = aB
	goto a
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aU = 19904408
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
	cM = *(*int32)(unsafe.Add(a, _consts[18]))
	cN = Fn4454(m, cM, 16899538, P)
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
	w = Fn920(m, 19720720, R+a0, -2147483647, Q)
	a = m.M
	if w == Q {
		x = Q
		goto f
	}
	if w == 19571608 {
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
	Fn2323(m, w)
	a = m.M
w:
	cR = *(*int32)(unsafe.Add(a, uint32(cO+4)))
	Fn4467(m, cR, 16996825)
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
	Fn4467(m, cE, 16902213)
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
	u = Fn2349(m, aQ, 19708364)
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
	cB = Fn4454(m, cA, 16924704, L)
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
	aj = Fn2345(m, u)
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
	Fn2323(m, u)
	a = m.M
	v = aj
	goto g
V:
	cS = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
	cT = m.G0
	S = cT - 16
	m.G0 = S
	n = Fn509(m, aL)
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
	y = Fn920(m, 19722660, o+12, -2147483647, 0)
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
	b = base.I32_wrap_i64(int64(0))<<4 + 19674560
	goto a
U:
	a3 = *(*int32)(unsafe.Add(a, _consts[153]))
	if !(a3 <= 1073741823) {
		x = 19571608
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, _consts[153])) = a4
	if a4 != 0 {
		x = 19571608
		goto f
	}
	a5 = 19571608
	Fn2323(m, a5)
	a = m.M
	x = a5
	goto f
Y:
	bV = Fn1813(m, n)
	a = m.M
	if bV != -1 {
		H = bV
		goto B
	}
	a7 = Fn4469(m)
	a = m.M
	if a7 == 0 {
		goto o
	}
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[22]))
	cW = Fn4470(m, a7, cV)
	a = m.M
	if cW == cU {
		goto o
	}
	Fn4479(m)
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
	Fn2323(m, n)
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
	c0 = Fn4454(m, a6, 16846618, S)
	a = m.M
	goto o
ai:
	bW = int64(-9223372036854775807 - 1)
	goto aj
b:
	df = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	d2 = Fn5433(m, 0)
	a = m.M
	dg = Fn5057(m, df, d2, 0)
	a = m.M
	if dg != 0 {
		goto ak
	}
	dh = m.G0
	p = dh - 32
	m.G0 = p
	di = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	dj = Fn5698(m)
	a = m.M
	if di != dj {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = l0
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[30]))
	dm = Fn4454(m, dl, 16961528, p)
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
	dt = *(*int32)(unsafe.Add(a, _consts[169]))
	if dt != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[169])) = 1
	du = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	if du != 0 {
		goto am
	}
	dv = 1
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(dv)
am:
	at = 19666336
	dw = Fn9331(m, at)
	a = m.M
	dx = Fn9332(m, at, 19551284)
	a = m.M
	if dx != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[171])) = at
D:
	bo = Fn9342(m)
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
	d3 = Fn8014(m, l0, cb-aG, 1)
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
	Fn5083(m, aA)
	a = m.M
at:
	b = ab
	goto a
ac:
	c6 = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = Fn7886(m, y, c6)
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
	Fn2323(m, y)
	a = m.M
F:
	aC = -1
	if aC < ad {
		goto au
	}
	c7 = Fn4469(m)
	a = m.M
	if c7 != 0 {
		ae = aC
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = ad
	c8 = *(*int32)(unsafe.Add(a, _consts[121]))
	c9 = Fn4454(m, c8, 16922022, o)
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
	A = base.I32_wrap_i64(j)<<4 + 19674560
j:
	b = A
	goto a
av:
	if 2147483646 < uint64(j+1073741823) {
		goto aw
	}
	db = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[23])))
	if U == db {
		goto ax
	}
	dc = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[23]))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[24]))) = dd + -1
	Fn2386(m, U)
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
	W = Fn1781(m, ap)
	a = m.M
	if W != 0 {
		goto aB
	}
	A = 0
	goto j
ax:
	z = Fn2589(m, 16)
	a = m.M
	if z == 0 {
		de = Fn4493(m)
		a = m.M
		A = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = 19610276
	bf = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < bf {
		goto aC
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = bf + 1
aC:
	Fn2386(m, z)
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
	do = Fn5246(m, dn)
	a = m.M
	bi = Fn4657(m)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if do == 0 {
		bk = 1
		dp = Fn5715(m, bj, bk)
		a = m.M
		Fn4658(m, bi)
		a = m.M
		ar = bk
		goto C
	}
	dq = Fn5713(m, bj, 1000000, 0)
	a = m.M
	Fn4658(m, bi)
	a = m.M
	bl = 1
	if dq == bl {
		ar = bl
		goto C
	}
	bm = Fn2336(m, l0)
	a = m.M
	if bm == 0 {
		bn = 16979303
		goto aE
	}
	dr = Fn3381(m, bm)
	a = m.M
	bn = dr
aE:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bn
	Fn5249(m, 16778512, 16822115, p+16)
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
	f = Fn1811(m, i)
	a = m.M
	if f == 0 {
		k = J
		goto d
	}
	C = Fn1784(m, t)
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
	Fn2323(m, f)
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
	r = base.I32_wrap_i64(d)<<4 + 19674560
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
	Fn2323(m, c)
	a = m.M
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	c = 19619644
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
	br = Fn8015(m, l0, dB+base.I32_wrap_i64(aH), base.I32_wrap_i64(cc-aH))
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
	dF = Fn7545(m)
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
	Fn4479(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 16880008
	av = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = av
	dC = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(q))) = dC
	dD = *(*int32)(unsafe.Add(a, _consts[172]))
	B = Fn909(m, dD, 16852402, q)
	a = m.M
	if B == av {
		c = av
		goto c
	}
	aw = 0
	dE = *(*int32)(unsafe.Add(a, _consts[172]))
	Fn4462(m, dE, B)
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
	Fn2323(m, B)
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
	h = Fn1811(m, ah+i)
	a = m.M
	if h == 0 {
		l = K
		goto e
	}
	E = Fn1784(m, 1)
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
	Fn2323(m, h)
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
	D = Fn921(m, dH, 19720692, e+16)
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
	Fn2323(m, f)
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
	Fn2323(m, C)
	a = m.M
H:
	if D == 0 {
		k = J
		goto d
	}
	dI = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = Fn7886(m, D, dI)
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
	Fn2323(m, D)
	a = m.M
I:
	aI = -1
	if aI < ag {
		goto aP
	}
	dJ = Fn4469(m)
	a = m.M
	if dJ != 0 {
		k = aI
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = ag
	dK = *(*int32)(unsafe.Add(a, _consts[121]))
	dL = Fn4454(m, dK, 16922022, e)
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
	F = Fn921(m, dP, 19720692, g+16)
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
	Fn2323(m, h)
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
	Fn2323(m, E)
	a = m.M
K:
	if F == 0 {
		l = K
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = Fn7886(m, F, dQ)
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
	Fn2323(m, F)
	a = m.M
L:
	aJ = -1
	if aJ < ai {
		goto aQ
	}
	dR = Fn4469(m)
	a = m.M
	if dR != 0 {
		l = aJ
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = ai
	dS = *(*int32)(unsafe.Add(a, _consts[121]))
	dT = Fn4454(m, dS, 16922022, g)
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
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[23])))
	if Y == dU {
		goto aS
	}
	dV = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[23]))) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[24]))) = dW + -1
	Fn2386(m, Y)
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
	aa = Fn1781(m, ay)
	a = m.M
	if aa != 0 {
		goto aW
	}
	r = 0
	goto k
aS:
	G = Fn2589(m, 16)
	a = m.M
	if G == 0 {
		dX = Fn4493(m)
		a = m.M
		r = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 19610276
	bO = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < bO {
		goto aX
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = bO + 1
aX:
	Fn2386(m, G)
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
	Fn4467(m, bT, 16798682)
	a = m.M
	b = aB
	goto a
}
func Fn8231(m *base.Module, l0 int32) int32 {
	a := m.M
	var ba, b, f, z, c, bb, bc, o, p, bd, be, X, Y, A, l, Z int32
	var aa, ab, ac, ad, B, ae, bf, af, bg, d, C, ag, q, ah, ai, bh int32
	var D, aj, ak, bi, E, al, F, am, an, ao, bj, G, ap, n, bk, bl int32
	var bm, bn, r, s, bo, bp, aq, ar, H, i, as, at, t, au, av, u int32
	var bq, br, I, aw, ax, ay, az, aA, aB, J, aC, bs, aD, bt, aE, g int32
	var aF, aG, v, bu, aH, aI, aJ, aK, aL, bv, aM, bw, j, aN, w, aO int32
	var aP, aQ, e, K, L, N, O, x, aR, P, bx, Q, aS, aT, aU, R int32
	var aV, aW, by, S, T, k, aX, aY, aZ, U, a0, a1, bz, y, a2, bA int32
	var V, a3, a4, W, a5, a6, a7, h, a8, a9 int32
	var bB, bC int64
	ba = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ba != 0 {
		a9 = 0
		goto n
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c != 0 {
		goto o
	}
	if b != 0 {
		goto p
	}
	d = 19731580
c:
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = d
	if b < 1 {
		h = d
		goto b
	}
	C = z + 16
	if b == 1 {
		am = 0
		goto q
	}
	ag = 0
	q = ag
	ah = ag
r:
	ai = f + q
	bh = *(*int32)(unsafe.Add(a, uint32(ai)))
	D = *(*int32)(unsafe.Add(a, uint32(C+bh<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aj {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aj + 1
s:
	ak = d + q
	*(*int32)(unsafe.Add(a, uint32(ak+16))) = D
	bi = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	E = *(*int32)(unsafe.Add(a, uint32(C+bi<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
t:
	*(*int32)(unsafe.Add(a, uint32(ak+20))) = E
	F = ah + 2
	if b&2147483646 != F {
		q = q + 8
		ah = F
		goto r
	}
	if b&1 == 0 {
		h = d
		goto b
	}
	am = F
q:
	an = 2
	ao = am << (uint(an) % 32)
	bj = *(*int32)(unsafe.Add(a, uint32(f+ao)))
	G = *(*int32)(unsafe.Add(a, uint32(C+bj<<(uint(an)%32))))
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d+16+ao))) = G
	h = d
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a8 + 1
v:
	a9 = h
n:
	return a9
w:
	a1 = f + (n-Q)<<2
	bz = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bz
	*(*int32)(unsafe.Add(a, uint32(a1))) = aT
	if b <= e {
		h = j
		goto b
	}
	y = K
	a2 = O
x:
	bA = *(*int32)(unsafe.Add(a, uint32(f+-4+y)))
	V = *(*int32)(unsafe.Add(a, uint32(z+16+bA<<2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a3 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a3 + 1
y:
	a4 = j + y + 12
	W = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = V
	a5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a5 {
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a6
	if a6 != 0 {
		goto f
	}
	Fn2323(m, W)
	a = m.M
f:
	a7 = a2 + -1
	if a7 != 0 {
		y = y + 4
		a2 = a7
		goto x
	}
	h = j
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = 1
	return 0
o:
	n = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if n == 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if bl == 1 {
		goto z
	}
	if b != 0 {
		goto A
	}
	g = 19731580
g:
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = g
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		j = g
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		j = g
		goto d
	}
	Fn2323(m, c)
	a = m.M
	j = g
d:
	aN = b + -1
	if aN < 0 {
		goto a
	}
	w = n + -1
	aO = 2
	aP = b << (uint(aO) % 32)
	aQ = n - b
	e = aN
	K = aP
	L = aP + f + -4
	N = aQ
	O = 1
	x = 0
B:
	aR = e << 2
	P = bk + aR
	bx = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = bx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	aS = f + aR
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if Q != 0 {
		goto w
	}
	if w <= e {
		goto h
	}
	if (aQ+x)&3 == 0 {
		T = e
		goto C
	}
	aU = 0
	R = L
	aV = aU
D:
	aW = R + 4
	by = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(R))) = by
	S = aV + -1
	if aU-N&3 != S {
		R = aW
		aV = S
		goto D
	}
	T = e - S
C:
	if uint32(w-b+x) < 3 {
		goto h
	}
	k = f + T<<2
	aX = T
E:
	aY = 4
	bB = *(*int64)(unsafe.Add(a, uint32(k+aY)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(k+12)))
	*(*int64)(unsafe.Add(a, uint32(k+8))) = bC
	aZ = aX + aY
	if aZ < w {
		k = k + 16
		aX = aZ
		goto E
	}
h:
	*(*int32)(unsafe.Add(a, uint32(f+w<<(uint(aO)%32)))) = aT
	*(*int32)(unsafe.Add(a, uint32(P))) = n - e
	U = 1
	a0 = -4
	if 0 < e {
		e = e + -1
		K = K + a0
		L = L + a0
		N = N + U
		O = O + U
		x = x + U
		goto B
	}
	goto a
p:
	if !(-1 < b) {
		Fn4503(m, 16937735, 40)
		a = m.M
		d = 0
		goto c
	}
	if 20 < uint32(b) {
		goto F
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	o = bc + b<<3
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[23])))
	if p == bb {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[23]))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[24]))) = be + -1
	Fn2386(m, p)
	a = m.M
	A = p
G:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = -1
	l = A
H:
	Z = b << 2
	if Z == 0 {
		goto I
	}
	base.MemoryFill(m, l+16, int32(0), Z)
I:
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+3836)))
	ac = ab + 4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	B = l + -8
	*(*int32)(unsafe.Add(a, uint32(ad))) = B
	ae = l + -4
	bf = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad | bf&3
	af = aa + 3824
	bg = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bg + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac))) = B
	d = l
	goto c
j:
	d = 0
	goto c
J:
	Y = Fn4493(m)
	a = m.M
	if Y != 0 {
		l = Y
		goto H
	}
	goto j
i:
	X = Fn4590(m, 19637168, b)
	a = m.M
	if X != 0 {
		A = X
		goto G
	}
	goto j
F:
	if 536870907 < uint32(b) {
		goto J
	}
	goto i
z:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	v = c + -8
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if bu != 0 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+3836)))
	aJ = aI + 4
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = v
	aL = c + -4
	bv = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK | bv&3
	aM = aH + 3824
	bw = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bw + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	*(*int32)(unsafe.Add(a, uint32(aJ))) = v
K:
	j = c
	goto d
A:
	if -1 < b {
		goto L
	}
	Fn4503(m, 16937735, 40)
	a = m.M
k:
	aE = 0
M:
	g = aE
	goto g
l:
	as = 0
	at = b
	t = as
	au = as
N:
	av = 1
	u = *(*int32)(unsafe.Add(a, uint32(c+16+t)))
	if au&av != 0 {
		I = av
		goto O
	}
	bq = *(*int32)(unsafe.Add(a, uint32(u+4)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq+85))))
	I = int32(uint32(br&64) >> 6)
O:
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aw + 1
P:
	*(*int32)(unsafe.Add(a, uint32(i+t+16))) = u
	ax = at + -1
	if ax != 0 {
		at = ax
		t = t + 4
		au = I
		goto N
	}
	if I == 0 {
		aE = i
		goto M
	}
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	az = *(*int32)(unsafe.Add(a, uint32(ay+3836)))
	aA = az + 4
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	J = i + -8
	*(*int32)(unsafe.Add(a, uint32(aB))) = J
	aC = i + -4
	bs = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB | bs&3
	aD = ay + 3824
	bt = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bt + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = az
	*(*int32)(unsafe.Add(a, uint32(aA))) = J
	g = i
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = -1
	i = H
	goto l
L:
	if 20 < uint32(b) {
		goto Q
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	r = bn + b<<3
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[23])))
	if s == bm {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[23]))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[24]))) = bp + -1
	Fn2386(m, s)
	a = m.M
	H = s
	goto m
R:
	ar = Fn4493(m)
	a = m.M
	if ar != 0 {
		i = ar
		goto l
	}
	goto k
e:
	aq = Fn4590(m, 19637168, b)
	a = m.M
	if aq != 0 {
		H = aq
		goto m
	}
	goto k
Q:
	if 536870907 < uint32(b) {
		goto R
	}
	goto e
	goto e
}
func Fn8270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, e, q, S, T, g, d, bf, bg, v, bh, bi, bj, D, U, bk int32
	var V, bl, W, r, bm, bn, bo, h, bp, bq, br, X, bs, bt, f, bu int32
	var bv, bw, w, bx, Y, Z, aa, ab, by, E, F, ac, bz, x, ad, ae int32
	var bA, af, y, ag, ah, ai, bB, aj, bC, ak, al, i, bD, bE, bF, j int32
	var bG, bH, bI, am, bJ, k, an, bK, bL, bM, l, bN, bO, bP, ao, bQ int32
	var bR, n, o, G, bS, bT, ap, aq, s, ar, as, b, H, z, at, bU int32
	var p, bV, bW, bX, au, t, bY, bZ, I, av, J, aw, K, b0, ax, ay int32
	var b1, L, N, az, b2, aA, b3, aB, aC, A, b4, aD, aE, aF, aG, aH int32
	var b5, aI, b6, aJ, b7, aK, b8, aL, O, aM, aN, aO, aP, aQ, aR, aS int32
	var B, b9, aT, C, ca, cb, cc, aU, cd, aV, aW, aX, ce, P, cf, cg int32
	var ch, ci, cj, aY, ck, aZ, a0, cl, u, a1, a2, cm, a3, a4, a5, cn int32
	var a6, co, a7, Q, cp, a8, a9, ba, cq, cr, R, cs, bb, bc, bd, c int32
	_, _, _, _ = bs, bJ, bQ, cj
	be = m.G0
	e = be - 80
	m.G0 = e
	if l1 == 0 {
		goto f
	}
	if l2 != 6 {
		goto f
	}
	if l3 == 0 {
		g = l1
		goto s
	}
f:
	q = 0
	S = 6
	T = Fn4625(m, l1, l2, q, l3, 19915512, S, S, q, q, e)
	a = m.M
	if T == q {
		c = q
		goto a
	}
	g = T
s:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	bf = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bg = m.G0
	v = bg - 16
	m.G0 = v
	bh = Fn1789(m, bf, v+12)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if bi == 0 {
		D = bh
		goto t
	}
	bj = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, bj, 16788227)
	a = m.M
	D = -1
t:
	m.G0 = v + 16
	if D != -1 {
		goto g
	}
	U = 0
	bk = *(*int32)(unsafe.Add(a, _consts[4]))
	V = *(*int32)(unsafe.Add(a, uint32(bk+88)))
	if V == U {
		W = U
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = bl
u:
	if W == 0 {
		goto g
	}
	c = 0
a:
	m.G0 = e + 80
	return c
g:
	r = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bm = *(*int32)(unsafe.Add(a, uint32(r+4)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+87))))
	if bn&2 != 0 {
		goto v
	}
	bo = m.G0
	h = bo - 16
	m.G0 = h
	bp = *(*int32)(unsafe.Add(a, _consts[18]))
	if r != 19619644 {
		goto w
	}
	X = 16896318
x:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16785353
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 17028683
	*(*int32)(unsafe.Add(a, uint32(h))) = 16901738
	bs = Fn4454(m, bp, 16823403, h)
	a = m.M
	m.G0 = h + 16
	c = 0
	goto a
v:
	bt = *(*int32)(unsafe.Add(a, uint32(g+12)))
	f = Fn509(m, bt)
	a = m.M
	if f == 0 {
		goto y
	}
	if f != 0 {
		goto z
	}
	Fn4503(m, 16937622, 714)
	a = m.M
h:
	af = -1
A:
	y = af
i:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto j
	}
	Fn2323(m, f)
	a = m.M
j:
	if y != -1 {
		al = y
		goto k
	}
y:
	ai = 0
	bB = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = *(*int32)(unsafe.Add(a, uint32(bB+88)))
	if aj == ai {
		ak = ai
		goto B
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = bC
B:
	if ak == 0 {
		goto C
	}
	c = 0
	goto a
w:
	bq = *(*int32)(unsafe.Add(a, uint32(r+4)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	X = br
	goto x
k:
	i = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bD = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD+87))))
	if bE&32 != 0 {
		goto D
	}
	bF = m.G0
	j = bF - 16
	m.G0 = j
	bG = *(*int32)(unsafe.Add(a, _consts[18]))
	if i != 19619644 {
		goto E
	}
	am = 16896318
F:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16795654
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 17022449
	*(*int32)(unsafe.Add(a, uint32(j))) = 16901738
	bJ = Fn4454(m, bG, 16823403, j)
	a = m.M
	m.G0 = j + 16
	c = 0
	goto a
z:
	bu = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu+87))))
	if bv&1 == 0 {
		bw = *(*int32)(unsafe.Add(a, _consts[18]))
		Fn4467(m, bw, 16928100)
		a = m.M
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if !(15 < uint32(w)) {
		bx = *(*int32)(unsafe.Add(a, uint32(f+12)))
		y = bx * (1 - w&3)
		goto i
	}
	Y = 3
	Z = int32(uint32(w) >> (uint(Y) % 32))
	aa = w & Y
	ab = Z<<2 + f
	by = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	E = by
	F = ab + 4
	ac = Z + -1
G:
	if 3 < uint32(E) {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	x = bz | E<<30
	ad = ac + -1
	if 0 < ad {
		E = x
		F = F + -4
		ac = ad
		goto G
	}
	if x < 0 {
		goto H
	}
	y = x * (1 - aa)
	goto i
d:
	bA = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, bA, 16800745)
	a = m.M
	goto h
H:
	if uint32(aa) < 2 {
		goto d
	}
	ae = -2147483648
	if x == ae {
		af = ae
		goto A
	}
	goto d
C:
	al = -1
	goto k
D:
	k = *(*int32)(unsafe.Add(a, uint32(g+20)))
	an = 4
	bK = *(*int32)(unsafe.Add(a, uint32(k+an)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+87))))
	if bL&an != 0 {
		goto I
	}
	bM = m.G0
	l = bM - 16
	m.G0 = l
	bN = *(*int32)(unsafe.Add(a, _consts[18]))
	if k != 19619644 {
		goto J
	}
	ao = 16896318
K:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16901327
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 17027775
	*(*int32)(unsafe.Add(a, uint32(l))) = 16901738
	bQ = Fn4454(m, bN, 16823403, l)
	a = m.M
	m.G0 = l + 16
	c = 0
	goto a
E:
	bH = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	am = bI
	goto F
I:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	n = *(*int32)(unsafe.Add(a, uint32(bR)))
	o = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if -1 < o {
		goto L
	}
	Fn4503(m, 16938269, 2056)
	a = m.M
	b = 0
M:
	if b != 0 {
		goto N
	}
	c = 0
	goto a
J:
	bO = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+12)))
	ao = bP
	goto K
N:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = H
	*(*int32)(unsafe.Add(a, uint32(b+32))) = H
	*(*int32)(unsafe.Add(a, uint32(b+40))) = o
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	if o < 1 {
		goto l
	}
	z = H
	at = o
O:
	bU = *(*int32)(unsafe.Add(a, uint32(r+12)))
	p = *(*int32)(unsafe.Add(a, uint32(bU+z)))
	if p != 0 {
		goto P
	}
	Fn4503(m, 16937622, 763)
	a = m.M
e:
	L = -1
m:
	N = L
Q:
	if N != -1 {
		goto R
	}
	az = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[4]))
	aA = *(*int32)(unsafe.Add(a, uint32(b2+88)))
	if aA == az {
		aB = az
		goto S
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	aB = b3
S:
	if aB != 0 {
		goto l
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+44+z))) = N
	aC = at + -1
	if aC != 0 {
		z = z + 4
		at = aC
		goto O
	}
l:
	A = b + -8
	b4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if b4 == 0 {
		goto T
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	G = 0
	bS = *(*int32)(unsafe.Add(a, uint32(n+16)))
	bT = *(*int32)(unsafe.Add(a, uint32(n+20)))
	ap = 3
	aq = *(*int32)(unsafe.Add(a, uint32(n+84)))
	s = Fn4589(m, (bS+bT*o+ap)&-4, (int32(uint32(aq)>>14)&1+base.B2i32(aq&24 != G))<<(uint(ap)%32))
	a = m.M
	if s == G {
		as = G
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = n
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ar + 1
V:
	Fn2386(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s+8))) = o
	as = s
U:
	b = as
	goto M
P:
	bV = *(*int32)(unsafe.Add(a, uint32(p+4)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV+87))))
	if bW&1 == 0 {
		bX = *(*int32)(unsafe.Add(a, _consts[18]))
		Fn4467(m, bX, 16928100)
		a = m.M
		goto e
	}
	au = 8
	t = *(*int32)(unsafe.Add(a, uint32(p+au)))
	if !(uint32(au) < uint32(t&-5)) {
		bY = *(*int32)(unsafe.Add(a, uint32(p+12)))
		N = bY * (1 - t&3)
		goto Q
	}
	if t&3 == 2 {
		bZ = *(*int32)(unsafe.Add(a, _consts[22]))
		Fn4467(m, bZ, 16788142)
		a = m.M
		goto e
	}
	I = int32(uint32(t) >> 3)
	av = *(*int32)(unsafe.Add(a, uint32(p+I<<2+8)))
	if uint32(t) < 16 {
		L = av
		goto m
	}
	J = I<<2 + p + 4
	aw = I + -1
	K = av
W:
	if 3 < uint32(K) {
		goto X
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(J)))
	ax = b0 | K<<30
	ay = aw + -1
	if 0 < ay {
		J = J + -4
		aw = ay
		K = ax
		goto W
	}
	L = ax
	goto m
X:
	b1 = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, b1, 16876634)
	a = m.M
	goto e
Y:
	aJ = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[4]))
	aK = *(*int32)(unsafe.Add(a, uint32(b7+88)))
	if aK == aJ {
		aL = aJ
		goto Z
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	aL = b8
Z:
	if aL == 0 {
		goto aa
	}
	O = 0
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aM {
		c = O
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	if aN == 0 {
		bd = O
		goto n
	}
	c = O
	goto a
T:
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+3836)))
	aF = aE + 4
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = A
	aH = b + -4
	b5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG | b5&3
	aI = aD + 3824
	b6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	*(*int32)(unsafe.Add(a, uint32(aF))) = A
	goto Y
n:
	Fn2323(m, b)
	a = m.M
	c = bd
	goto a
aa:
	if d != 19619644 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b+36))) = -1
	aO = *(*int32)(unsafe.Add(a, _consts[113]))
	if aO < 1073741824 {
		a4 = aO
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = D
	*(*int32)(unsafe.Add(a, uint32(b+24))) = d
	a5 = b + 12
	*(*int32)(unsafe.Add(a, uint32(a5))) = al
	cn = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if cn < 1 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a6 + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = i
	co = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if co < 1 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a7 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = k
q:
	Q = b + 44
	cp = *(*int32)(unsafe.Add(a, uint32(b+40)))
	a8 = Q + cp<<2
	if uint32(a8) <= uint32(Q) {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 268435455 < uint32(a9) {
		goto b
	}
	ba = a8 + -4
	cq = *(*int32)(unsafe.Add(a, uint32(ba)))
	if cq != 1 {
		goto b
	}
	cr = Fn8272(m, Q, ba, a9)
	a = m.M
	if cr != 0 {
		goto b
	}
	c = b
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
	goto p
ab:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aP
	aQ = e + 76
	aR = b + 36
	aS = e + 72
	B = e + 28
	b9 = m.G0
	aT = 16
	C = b9 - aT
	m.G0 = C
	ca = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca+87))))
	if cb&aT == aP {
		goto ae
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cc
	aU = d + 16
	cd = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = int32(uint32(cd)>>2) & 7
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(aR))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aW&32 == aV {
		goto af
	}
	if aW&64 != 0 {
		goto ag
	}
	aX = 28
ah:
	u = d + aX
c:
	m.G0 = C + 16
	if u != 0 {
		goto ai
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a1 {
		goto r
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	if a2 != 0 {
		goto r
	}
	Fn2323(m, b)
	a = m.M
r:
	c = 0
	goto a
ai:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if cm == 0 {
		goto aj
	}
	Fn519(m, e+28)
	a = m.M
aj:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3
	goto o
ae:
	P = 0
	cf = Fn524(m, d, B, P)
	a = m.M
	if cf == P {
		goto ak
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+12)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ch
	ci = *(*int32)(unsafe.Add(a, _consts[18]))
	cj = Fn4454(m, ci, 17024725, C)
	a = m.M
	u = P
	goto c
af:
	ce = *(*int32)(unsafe.Add(a, uint32(d+28)))
	u = ce
	goto c
ag:
	aX = 20
	goto ah
ak:
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aY
	*(*int32)(unsafe.Add(a, uint32(aR))) = aY
	ck = *(*int32)(unsafe.Add(a, uint32(e+36)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ck
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aZ != 0 {
		u = aZ
		goto c
	}
	a0 = 0
	cl = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, cl, 16965260)
	a = m.M
	Fn519(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	u = a0
	goto c
b:
	R = 0
	cs = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn4467(m, cs, 16911553)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bb {
		c = R
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	if bc != 0 {
		c = R
		goto a
	}
	bd = R
	goto n
}
func Fn8300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cF, b, cG, F, ad, y, aH, G, ae, c, aI, aJ, j, cH, cI, cJ int32
	var H, cK, aK, aL, aM, aN, cL, af, ag, aO, cM, I, aP, aQ, cN, aR int32
	var J, aS, aT, aU, cO, aV, cP, aW, ah, ai, cQ, k, cR, cS, cT, K int32
	var cU, aX, aY, aZ, a0, cV, aj, ak, a1, cW, L, a2, a3, cX, a4, N int32
	var a5, a6, a7, cY, a8, cZ, a9, u, v, ba, c0, n, bb, bc, c1, bd int32
	var be, O, bf, bg, c2, c3, al, c4, P, bh, am, bi, an, bj, bk, c5 int32
	var Q, bl, c6, ao, ap, bm, R, S, c7, c8, bn, p, bo, bp, bq, br int32
	var aq, bs, c9, bt, da, e, bu, db, ar, bv, bw, bx, dc, by, bz, bA int32
	var dd, bB, de, bC, df, dg, dh, o, di, as, bD, w, dj, f, dk, dl int32
	var dm, bE, T, l, dn, do, dp, dq, dr, q, bF, ds, bG, z, at, r int32
	var U, dt, au, du, dv, bH, A, V, dw, bI, bJ, bK, bL, bM, x, bN int32
	var bO, dx, bP, bQ, bR, dy, bS, dz, W, s, dA, bT, bU, bV, bW, dB int32
	var dC, dD, dE, bX, dF, bY, dG, av, bZ, X, B, dH, dI, dJ, b0, dK int32
	var dL, dM, dN, g, dO, dP, Y, Z, dQ, dR, b1, b2, aw, C, b3, b4 int32
	var b5, b6, b7, ax, b8, dS, b9, dT, h, dU, ca, ay, az, cb, cc, dV int32
	var cd, ce, cf, dW, dX, dY, dZ, cg, d0, ch, d1, aA, ci, aa, D, d2 int32
	var d3, d4, cj, d5, d6, d7, d8, i, ck, cl, d9, d, ea, eb, cm, ec int32
	var cn, aB, ed, ee, aC, co, cp, ef, ab, eg, eh, aD, cq, cr, t, cs int32
	var ei, ac, ct, cu, cv, cw, cx, ej, aE, cy, cz, aF, cA, cB, cC, cD int32
	var aG, cE, E int32
	_, _ = c1, dg
	cF = m.G0
	b = cF - 144
	m.G0 = b
	if l3 == 0 {
		goto M
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	ad = l2 + cG + -1
v:
	y = 0
	aH = Fn4625(m, l1, l2, y, l3, 19916556, 1, 3, y, y, b)
	a = m.M
	if aH == y {
		E = y
		goto h
	}
	G = aH
	ae = ad
N:
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	aI = 2147483647
	if ae != 0 {
		goto O
	}
	u = aI
	v = 0
j:
	ba = 12
	c0 = m.G0
	n = c0 - 16
	m.G0 = n
	base.MemoryFill(m, b+ba, int32(0), int32(132))
	bb = *(*int32)(unsafe.Add(a, uint32(l0+ba)))
	if bb&1879048192 != 0 {
		goto P
	}
	bc = Fn2579(m, bb<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+112))) = bc
	if bc != 0 {
		goto Q
	}
P:
	c1 = Fn4493(m)
	a = m.M
k:
	bk = b + 112
	c5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	Fn2582(m, c5)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(bk))) = Q
	bl = b + 32
	c6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if c6 == Q {
		ao = Q
		goto w
	}
	Fn519(m, bl)
	a = m.M
	ao = Q
w:
	m.G0 = n + 16
	if ao == 0 {
		E = 0
		goto h
	}
	ap = 0
	bm = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[124])))
	if S == bm {
		goto R
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[124]))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[125]))) = c8 + -1
	Fn2386(m, S)
	a = m.M
	p = S
S:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = 0
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+3836)))
	bq = bp + 4
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	aq = p + -8
	*(*int32)(unsafe.Add(a, uint32(br))) = aq
	bs = p + -4
	c9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = br | c9&3
	*(*int32)(unsafe.Add(a, uint32(p+16))) = ap
	*(*int32)(unsafe.Add(a, uint32(p+8))) = ap
	bt = bo + 3824
	da = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = da + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bp
	*(*int32)(unsafe.Add(a, uint32(bq))) = aq
	e = p
T:
	if e == 0 {
		t = ap
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	db = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(bu) <= uint32(db) {
		goto U
	}
	t = e
e:
	cs = b + 32
	ei = *(*int32)(unsafe.Add(a, uint32(cs)))
	if ei == 0 {
		goto V
	}
	Fn519(m, cs)
	a = m.M
V:
	ac = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if ac == 0 {
		goto l
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ct {
		goto l
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cu
	if cu != 0 {
		goto l
	}
	Fn2323(m, ac)
	a = m.M
l:
	cv = b + 116
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	if cw == 0 {
		goto W
	}
	Fn2582(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
W:
	*(*int64)(unsafe.Add(a, uint32(b+120))) = 0
	cx = b + 112
	ej = *(*int32)(unsafe.Add(a, uint32(cx)))
	Fn2582(m, ej)
	a = m.M
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(cx))) = aE
	cy = b + 132
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aE
	if cz == aE {
		goto X
	}
	aF = cz
Y:
	cA = *(*int32)(unsafe.Add(a, uint32(aF+20)))
	Fn2582(m, aF)
	a = m.M
	if cA != 0 {
		aF = cA
		goto Y
	}
X:
	cB = b + 136
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD
	if cC == cD {
		goto Z
	}
	aG = cC
aa:
	cE = *(*int32)(unsafe.Add(a, uint32(aG+20)))
	Fn2582(m, aG)
	a = m.M
	if cE != 0 {
		aG = cE
		goto aa
	}
Z:
	E = t
h:
	m.G0 = b + 144
	return E
M:
	F = l2 + -1
	if l1 == 0 {
		ad = F
		goto v
	}
	if uint32(F) < 3 {
		G = l1
		ae = F
		goto N
	}
	ad = F
	goto v
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if aJ != 0 {
		goto ab
	}
	ai = 0
ac:
	cQ = *(*int32)(unsafe.Add(a, uint32(G+8)))
	k = Fn509(m, cQ)
	a = m.M
	if k == 0 {
		goto ad
	}
	if k != 0 {
		goto ae
	}
	Fn4503(m, 16937622, 714)
	a = m.M
x:
	a4 = -1
af:
	N = a4
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto z
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto z
	}
	Fn2323(m, k)
	a = m.M
z:
	if N != -1 {
		u = N
		v = ai
		goto j
	}
ad:
	a7 = 0
	cY = *(*int32)(unsafe.Add(a, _consts[4]))
	a8 = *(*int32)(unsafe.Add(a, uint32(cY+88)))
	if a8 == a7 {
		a9 = a7
		goto ag
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	a9 = cZ
ag:
	if a9 == 0 {
		goto ah
	}
	E = 0
	goto h
ab:
	j = Fn509(m, aJ)
	a = m.M
	if j == 0 {
		goto ai
	}
	if j != 0 {
		goto aj
	}
	Fn4503(m, 16937622, 714)
	a = m.M
A:
	aR = -1
ak:
	J = aR
B:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto C
	}
	Fn2323(m, j)
	a = m.M
C:
	if J != -1 {
		ah = J
		goto D
	}
ai:
	aU = 0
	cO = *(*int32)(unsafe.Add(a, _consts[4]))
	aV = *(*int32)(unsafe.Add(a, uint32(cO+88)))
	if aV == aU {
		aW = aU
		goto al
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	aW = cP
al:
	if aW == 0 {
		goto am
	}
	E = 0
	goto h
D:
	if ae == 1 {
		u = aI
		v = ah
		goto j
	}
	ai = ah
	goto ac
aj:
	cH = *(*int32)(unsafe.Add(a, uint32(j+4)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH+87))))
	if cI&1 == 0 {
		cJ = *(*int32)(unsafe.Add(a, _consts[18]))
		Fn4467(m, cJ, 16928100)
		a = m.M
		goto A
	}
	H = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if !(15 < uint32(H)) {
		cK = *(*int32)(unsafe.Add(a, uint32(j+12)))
		J = cK * (1 - H&3)
		goto B
	}
	aK = 3
	aL = int32(uint32(H) >> (uint(aK) % 32))
	aM = H & aK
	aN = aL<<2 + j
	cL = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	af = cL
	ag = aN + 4
	aO = aL + -1
an:
	if 3 < uint32(af) {
		goto m
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ag)))
	I = cM | af<<30
	aP = aO + -1
	if 0 < aP {
		af = I
		ag = ag + -4
		aO = aP
		goto an
	}
	if I < 0 {
		goto ao
	}
	J = I * (1 - aM)
	goto B
m:
	cN = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, cN, 16800745)
	a = m.M
	goto A
ao:
	if uint32(aM) < 2 {
		goto m
	}
	aQ = -2147483648
	if I == aQ {
		aR = aQ
		goto ak
	}
	goto m
am:
	ah = -1
	goto D
ae:
	cR = *(*int32)(unsafe.Add(a, uint32(k+4)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR+87))))
	if cS&1 == 0 {
		cT = *(*int32)(unsafe.Add(a, _consts[18]))
		Fn4467(m, cT, 16928100)
		a = m.M
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if !(15 < uint32(K)) {
		cU = *(*int32)(unsafe.Add(a, uint32(k+12)))
		N = cU * (1 - K&3)
		goto y
	}
	aX = 3
	aY = int32(uint32(K) >> (uint(aX) % 32))
	aZ = K & aX
	a0 = aY<<2 + k
	cV = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	aj = cV
	ak = a0 + 4
	a1 = aY + -1
ap:
	if 3 < uint32(aj) {
		goto n
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ak)))
	L = cW | aj<<30
	a2 = a1 + -1
	if 0 < a2 {
		aj = L
		ak = ak + -4
		a1 = a2
		goto ap
	}
	if L < 0 {
		goto aq
	}
	N = L * (1 - aZ)
	goto y
n:
	cX = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, cX, 16800745)
	a = m.M
	goto x
aq:
	if uint32(aZ) < 2 {
		goto n
	}
	a3 = -2147483648
	if L == a3 {
		a4 = a3
		goto af
	}
	goto n
ah:
	u = -1
	v = ai
	goto j
Q:
	bd = b + 32
	be = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	*(*int64)(unsafe.Add(a, uint32(b+104))) = -1
	O = Fn8271(m, c, n+12, n+8, n+4, bd)
	a = m.M
	if O == be {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bg == 0 {
		goto ar
	}
	if bf == 0 {
		c2 = *(*int32)(unsafe.Add(a, _consts[18]))
		Fn4467(m, c2, 16798079)
		a = m.M
		goto k
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+84))) = bg
	*(*int64)(unsafe.Add(a, uint32(b+92))) = 0
	al = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(b+88))) = al
	*(*int32)(unsafe.Add(a, uint32(b+16))) = O
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(b+100))) = int32(uint32(c4)>>7) & 1
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if u < P {
		goto at
	}
	bh = P
au:
	if u < 0 {
		goto av
	}
	am = bh
aw:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = O + al*am
	if v < P {
		goto ax
	}
	bi = P
ay:
	if v < 0 {
		goto az
	}
	an = bi
aA:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = O + al*an
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bj + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = am
	*(*int32)(unsafe.Add(a, uint32(b+76))) = an
	*(*int32)(unsafe.Add(a, uint32(b+28))) = c
	ao = c
	goto w
ar:
	if bf < 1 {
		goto as
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4467(m, c3, 16798130)
	a = m.M
	goto k
at:
	bh = u
	goto au
av:
	am = 0
	goto aw
ax:
	bi = v
	goto ay
az:
	an = 0
	goto aA
aC:
	e = bm
	goto T
R:
	bn = Fn4588(m, 19608672)
	a = m.M
	if bn == 0 {
		goto aC
	}
	p = bn
	goto S
U:
	ar = l0 + 12
	bv = bu
aD:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = -1
	bx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bx == bw {
		by = bv
		goto aE
	}
	Fn2582(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	by = dc
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = by
	bz = Fn8296(m, b+12, l0+44)
	a = m.M
	bA = 0
	dd = *(*int32)(unsafe.Add(a, _consts[4]))
	bB = *(*int32)(unsafe.Add(a, uint32(dd+88)))
	if bB == bA {
		bC = bA
		goto aF
	}
	de = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	bC = de
aF:
	if bC != 0 {
		goto a
	}
	if 0 < bz {
		goto aG
	}
	switch bz + 10 {
	case 0:
		goto a
	case 1:
		goto aH
	default:
	case 7:
		goto aI
	case 10:
		t = e
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn4467(m, dh, 16896914)
	a = m.M
a:
	aD = 0
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		t = aD
		goto e
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cr
	if cr != 0 {
		t = aD
		goto e
	}
	Fn2323(m, e)
	a = m.M
	t = aD
	goto e
aI:
	eh = *(*int32)(unsafe.Add(a, _consts[173]))
	Fn4467(m, eh, 16931502)
	a = m.M
	goto a
aJ:
	t = e
	goto e
aG:
	o = *(*int32)(unsafe.Add(a, uint32(ar)))
	switch o {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
	}
	if o != 0 {
		goto aM
	}
	h = 19731580
o:
	if h == 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dU < 1 {
		d = h
		goto d
	}
	ca = 0
	ay = h + 16
aN:
	az = ca + 1
	if c == 19619644 {
		goto p
	}
	cb = az << 1
	cc = cb + -2
	dV = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if dV <= cc {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b+112)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+cc<<2)))
	if ce == 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(cd+cb<<2+-4)))
	if cf != 0 {
		goto aO
	}
p:
	dW = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if dW == 0 {
		goto aP
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b+16)))
	dY = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if dY != 19575216 {
		goto E
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if dZ != 0 {
		goto E
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if cg <= 1073741823 {
		goto aQ
	}
	i = c
b:
	if i != 0 {
		goto aR
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ck {
		goto a
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	if cl != 0 {
		goto a
	}
	Fn2323(m, h)
	a = m.M
	goto a
aH:
	df = *(*int32)(unsafe.Add(a, _consts[4]))
	dg = Fn1228(m, df)
	a = m.M
	goto a
d:
	if d == 0 {
		goto F
	}
	ea = *(*int32)(unsafe.Add(a, uint32(e+4)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea+84)))
	if eb&33554432 == 0 {
		goto F
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cm + 1
aS:
	ec = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cn = e + 8
	aB = *(*int32)(unsafe.Add(a, uint32(cn)))
	if ec <= aB {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = aB + 1
	ed = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(ed+aB<<2))) = d
	aC = 0
G:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto H
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp != 0 {
		goto H
	}
	Fn2323(m, d)
	a = m.M
H:
	if aC < 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = base.B2i32(ab == ef)
	eg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(ab) <= uint32(eg) {
		bv = ab
		goto aD
	}
	goto aJ
aL:
	if c == 19619644 {
		goto q
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if dA <= 0 {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+112)))
	bU = 0
	bV = *(*int32)(unsafe.Add(a, uint32(bT+bU)))
	if bV == bU {
		goto q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	if bW != 0 {
		goto aU
	}
q:
	dB = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if dB == 0 {
		goto aV
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b+16)))
	dD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if dD != 19575216 {
		goto I
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if dE != 0 {
		goto I
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if bX <= 1073741823 {
		goto aW
	}
	g = c
c:
	if g != 0 {
		d = g
		goto d
	}
	goto a
aK:
	di = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	w = base.I32_div_s(di-as, bD)
	dj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = base.I32_div_s(dj-as, bD)
	dk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dk == 0 {
		goto aX
	}
	if f != 0 {
		goto r
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if dl != 19575216 {
		goto r
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if w != dm {
		goto r
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		d = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bE + 1
	d = c
	goto d
aX:
	U = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if f != 0 {
		goto J
	}
	if w < U {
		goto J
	}
	dt = Fn3457(m, c)
	a = m.M
	s = dt
f:
	if s != 0 {
		d = s
		goto d
	}
	goto a
r:
	T = as + f
	l = w - f
	if -1 < l {
		goto aY
	}
	dn = 0
	do = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4467(m, do, 16883995)
	a = m.M
	r = dn
g:
	if r != 0 {
		d = r
		goto d
	}
	goto a
aY:
	if T == 0 {
		goto aZ
	}
	if l == 1 {
		dp = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
		r = dp*24 + 19690980
		goto g
	}
aZ:
	if l == 0 {
		r = 19690960
		goto g
	}
	if !(uint32(l) < 2147483631) {
		dq = 0
		dr = *(*int32)(unsafe.Add(a, _consts[22]))
		Fn4467(m, dr, 16905618)
		a = m.M
		r = dq
		goto g
	}
	q = Fn2589(m, l+17)
	a = m.M
	if q == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 19575216
	bF = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < bF {
		goto a1
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = bF + 1
a1:
	Fn2386(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(q+8))) = l
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(q+l+16))) = uint8(ds)
	z = q
a2:
	if T == 0 {
		at = z
		goto s
	}
	if l == 0 {
		at = z
		goto s
	}
	base.MemoryCopy(m, z+16, T, l)
	r = z
	goto g
s:
	r = at
	goto g
a0:
	bG = Fn4493(m)
	a = m.M
	if bG != 0 {
		z = bG
		goto a2
	}
	at = 0
	goto s
J:
	if f < 0 {
		goto a3
	}
	if w < U {
		goto a4
	}
	au = U
a5:
	if -1 < au {
		goto a6
	}
a3:
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[123]))
	Fn4467(m, dv, 16906276)
	a = m.M
	s = du
	goto f
a6:
	bH = 19697544
	if w < f {
		W = bH
		goto i
	}
	if U <= f {
		W = bH
		goto i
	}
	A = au - f
	V = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if V&64 == 0 {
		goto a7
	}
	if V&32 == 0 {
		goto a8
	}
	bI = c + 20
a9:
	bJ = bI + f
	if A != 1 {
		goto ba
	}
	bK = int32(*(*int8)(unsafe.Add(a, uint32(bJ))))
	bL = bK & 255
	if bK < 0 {
		goto bb
	}
	bM = bL*24 + 19724404
bc:
	s = bM
	goto f
a4:
	au = w
	goto a5
i:
	s = W
	goto f
a7:
	bQ = c + 28
	bR = int32(uint32(V)>>2) & 7
	if V&32 != 0 {
		bS = bQ
		goto bd
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = dy
bd:
	dz = Fn3316(m, bR, bS+bR*f, A)
	a = m.M
	W = dz
	goto i
a8:
	dw = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bI = dw
	goto a9
ba:
	x = Fn3297(m, A, 127)
	a = m.M
	if x != 0 {
		goto be
	}
	s = 0
	goto f
bb:
	bM = bL<<5 + 19723380
	goto bc
be:
	bN = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if bN&32 == 0 {
		goto bf
	}
	if bN&64 != 0 {
		goto bg
	}
	bO = 28
bh:
	bP = x + bO
bi:
	if A == 0 {
		W = x
		goto i
	}
	base.MemoryCopy(m, bP, bJ, A)
	s = x
	goto f
bf:
	dx = *(*int32)(unsafe.Add(a, uint32(x+28)))
	bP = dx
	goto bi
bg:
	bO = 20
	goto bh
bj:
	g = dM
	goto c
aU:
	av = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bZ = *(*int32)(unsafe.Add(a, uint32(b+88)))
	X = base.I32_div_s(bW-av, bZ)
	B = base.I32_div_s(bV-av, bZ)
	if X < B {
		goto bk
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if dH == 0 {
		goto bl
	}
	if B != 0 {
		goto t
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if dI != 19575216 {
		goto t
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if X != dJ {
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b0 <= 1073741823 {
		goto bm
	}
	g = c
	goto c
aV:
	bY = 0
	dG = Fn3456(m, c, bY, bY)
	a = m.M
	g = dG
	goto c
I:
	dF = Fn770(m, dC, 0)
	a = m.M
	g = dF
	goto c
aW:
	*(*int32)(unsafe.Add(a, uint32(c))) = bX + 1
	g = c
	goto c
bk:
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4467(m, dN, 16996486)
	a = m.M
	goto bj
bl:
	dL = Fn3456(m, c, B, X)
	a = m.M
	g = dL
	goto c
t:
	dK = Fn770(m, av+B, X-B)
	a = m.M
	g = dK
	goto c
bm:
	*(*int32)(unsafe.Add(a, uint32(c))) = b0 + 1
	g = c
	goto c
aM:
	if !(-1 < o) {
		Fn4503(m, 16937735, 40)
		a = m.M
		h = 0
		goto o
	}
	if 20 < uint32(o) {
		goto bn
	}
	dO = 0
	dP = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = dP + o<<3
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[23])))
	if Z == dO {
		goto K
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[23]))) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[24]))) = dR + -1
	Fn2386(m, Z)
	a = m.M
	aw = Z
bo:
	*(*int32)(unsafe.Add(a, uint32(aw+12))) = -1
	C = aw
bp:
	b3 = o << 2
	if b3 == 0 {
		goto bq
	}
	base.MemoryFill(m, C+16, int32(0), b3)
bq:
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+3836)))
	b6 = b5 + 4
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ax = C + -8
	*(*int32)(unsafe.Add(a, uint32(b7))) = ax
	b8 = C + -4
	dS = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b7 | dS&3
	b9 = b4 + 3824
	dT = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = dT + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = b5
	*(*int32)(unsafe.Add(a, uint32(b6))) = ax
	h = C
	goto o
L:
	h = 0
	goto o
br:
	b2 = Fn4493(m)
	a = m.M
	if b2 != 0 {
		C = b2
		goto bp
	}
	goto L
K:
	b1 = Fn4590(m, 19637168, o)
	a = m.M
	if b1 != 0 {
		aw = b1
		goto bo
	}
	goto L
bn:
	if 536870907 < uint32(o) {
		goto br
	}
	goto K
bs:
	d = h
	goto d
aR:
	*(*int32)(unsafe.Add(a, uint32(ay))) = i
	d9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if az < d9 {
		ca = az
		ay = ay + 4
		goto aN
	}
	goto bs
bt:
	i = d7
	goto b
aO:
	aA = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ci = *(*int32)(unsafe.Add(a, uint32(b+88)))
	aa = base.I32_div_s(cf-aA, ci)
	D = base.I32_div_s(ce-aA, ci)
	if aa < D {
		goto bu
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if d2 == 0 {
		goto bv
	}
	if D != 0 {
		goto u
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if d3 != 19575216 {
		goto u
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aa != d4 {
		goto u
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if cj <= 1073741823 {
		goto bw
	}
	i = c
	goto b
aP:
	ch = 0
	d1 = Fn3456(m, c, ch, ch)
	a = m.M
	i = d1
	goto b
E:
	d0 = Fn770(m, dX, 0)
	a = m.M
	i = d0
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(c))) = cg + 1
	i = c
	goto b
bu:
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4467(m, d8, 16996486)
	a = m.M
	goto bt
bv:
	d6 = Fn3456(m, c, D, aa)
	a = m.M
	i = d6
	goto b
u:
	d5 = Fn770(m, aA+D, aa-D)
	a = m.M
	i = d5
	goto b
bw:
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
	i = c
	goto b
F:
	Fn4503(m, 16937432, 569)
	a = m.M
	aC = -1
	goto G
aT:
	ee = Fn1700(m, e, d)
	a = m.M
	aC = ee
	goto G
}
func Fn8472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aB = Fn4626(m, 16872363, l2, F, F)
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
	d = Fn2349(m, r, 19704332)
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
	aF = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4467(m, aF, 16893789)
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
	Fn2323(m, d)
	a = m.M
	e = A
	goto a
o:
	aG = Fn2340(m, z, 19699560, b+4)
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
	Fn2323(m, d)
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
	g = Fn3633(m, 19649256, N, O)
	a = m.M
	if g != 0 {
		goto s
	}
	P = 0
	aI = *(*int32)(unsafe.Add(a, _consts[18]))
	aJ = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = *(*int32)(unsafe.Add(a, uint32(aJ+88)))
	if Q == P {
		R = P
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = aK
t:
	aL = Fn4470(m, R, aI)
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
	Fn2323(m, t)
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
	o = Fn3643(m, u, 0)
	a = m.M
	if o != 0 {
		goto w
	}
	aX = *(*int32)(unsafe.Add(a, _consts[18]))
	aY = Fn4474(m, aX)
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
	a0 = Fn920(m, 19703816, b+8, -2147483646, 0)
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
	Fn2323(m, d)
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
	Fn2323(m, y)
	a = m.M
	e = c
	goto a
s:
	aN = m.G0
	k = aN - 16
	m.G0 = k
	B = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if B == 19634640 {
		goto f
	}
	if B == 19635216 {
		goto f
	}
	aO = Fn2866(m, B, 19634640)
	a = m.M
	if aO != 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aQ = Fn2866(m, aP, 19635216)
	a = m.M
	if aQ != 0 {
		goto f
	}
	Fn4503(m, 16937459, 3069)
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
	Fn2323(m, g)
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
	af = 19571608
	ag = *(*int32)(unsafe.Add(a, _consts[153]))
	if 1073741823 < ag {
		c = af
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[153])) = ag + 1
	c = af
	goto b
f:
	aR = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aR != 19646544 {
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if W != -1 {
		ab = W
		goto l
	}
z:
	X = Fn2347(m, g)
	a = m.M
	if X != -1 {
		ab = X
		goto l
	}
	l = Fn4477(m)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(l+4)))
	Y = *(*int32)(unsafe.Add(a, _consts[18]))
	if aS == Y {
		goto A
	}
	Fn4456(m, l)
	a = m.M
	i = -1
	goto e
l:
	aU = Fn2663(m, n, g, ab, k+12)
	a = m.M
	i = aU
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	aT = Fn4454(m, Y, 17017394, k)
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
	Fn2323(m, l)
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
	h = Fn920(m, 19703816, b+8, -2147483646, x)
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
	Fn2323(m, f)
	a = m.M
	c = x
	goto b
y:
	ak = 19571624
	al = *(*int32)(unsafe.Add(a, _consts[152]))
	if 1073741823 < al {
		c = ak
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = al + 1
	c = ak
	goto b
d:
	w = p
	goto i
w:
	E = Fn2687(m, D, o)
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
	Fn2323(m, o)
	a = m.M
	p = E
	goto d
x:
	Fn4479(m)
	a = m.M
	w = 0
	goto i
C:
	a2 = Fn2345(m, h)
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
	Fn2323(m, f)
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
	Fn2323(m, h)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	a3 = Fn920(m, 19703816, b+8, -2147483646, 0)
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
	Fn2323(m, h)
	a = m.M
	q = 0
	goto g
}
func Fn8734(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ay, az, i, aA, B, j, e, C, k, aB, D, l, E, F, G, aC int32
	var H, aD, aE, I, aF, J, n, K, o, aG, L, p, q, N, O, aH int32
	var P, aI, aJ, Q, R, b, f, aK, r, s, S, T, U, aL, V, aM int32
	var aN, W, X, Y, t, Z, g, aa, ab, ac, ad, u, ae, v, af, w int32
	var ag, ah, aO, ai, aP, aQ, aj, ak, c, x, aR, y, z, al, am, an int32
	var aS, ao, aT, aU, ap, aV, aW, d, aq, ar, aX, h, A, aY, as, at int32
	var au, av, aZ, aw, a0, a1, ax, a2 int32
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	if ay != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[177])))
	h = az
c:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1026)))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1024)))
	at = int32(int64(aY) | int64(as<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))) = uint16(at)
	if h <= 16-A {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	av = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = au + av
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(au+aZ))) = uint8(at)
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw + av
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[178]))))
	*(*uint8)(unsafe.Add(a, uint32(aw+a0))) = uint8(a1)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[177])))
	a2 = int32(uint32(as) >> (uint(16-ax) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[177]))) = A + ax + -16
	return
b:
	i = 0
e:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[174])))
	B = aA + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if e != 0 {
		goto f
	}
	C = l1 + j<<2
	k = int32(*(*uint16)(unsafe.Add(a, uint32(C)+2)))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[177])))
	E = int32(int64(aB) | int64(D<<(uint(l)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))) = uint16(E)
	if l <= 16-k {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F + G
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(F+aC))) = uint8(E)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H + G
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[178]))))
	*(*uint8)(unsafe.Add(a, uint32(H+aD))) = uint8(aE)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[177])))
	aF = int32(uint32(D) >> (uint(16-I) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))) = uint16(aF)
	d = k + I + -16
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[177]))) = d
	aq = d
h:
	ar = i + 3
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	if uint32(ar) < uint32(aX) {
		i = ar
		goto e
	}
	h = aq
	goto c
f:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[175]))))
	n = J << 2
	K = l1 + n
	o = int32(*(*uint16)(unsafe.Add(a, uint32(K)+1030)))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K)+1028)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[177])))
	q = int32(int64(aG) | int64(L<<(uint(p)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))) = uint16(q)
	if p <= 16-o {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N + O
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(N+aH))) = uint8(q)
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = P + O
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[178]))))
	*(*uint8)(unsafe.Add(a, uint32(P+aI))) = uint8(aJ)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[177])))
	R = int32(uint32(L) >> (uint(16-Q) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))) = uint16(R)
	b = o + Q + -16
	f = R
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[177]))) = b
	if uint32((J+-28)&255) < 236 {
		g = b
		aa = f
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[179])))
	r = j - aK
	s = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[180])))
	if b <= 16-s {
		goto l
	}
	S = int32(int64(f) | int64(r<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))) = uint16(S)
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = T + U
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(T+aL))) = uint8(S)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = V + U
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[178]))))
	*(*uint8)(unsafe.Add(a, uint32(V+aM))) = uint8(aN)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[177])))
	X = int32(uint32(r&65535) >> (uint(16-W) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))) = uint16(X)
	t = s + W + -16
	Z = X
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[177]))) = t
	g = t
	aa = Z
k:
	ab = e + -1
	if uint32(e) < 257 {
		goto n
	}
	ac = int32(uint32(ab)>>7) + 19540128
o:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	u = ad << 2
	ae = l2 + u
	v = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+2)))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	w = int32(int64(aa) | int64(af<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))) = uint16(w)
	if g <= 16-v {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ag + ah
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ag+aO))) = uint8(w)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ai + ah
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[178]))))
	*(*uint8)(unsafe.Add(a, uint32(ai+aP))) = uint8(aQ)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[177])))
	ak = int32(uint32(af) >> (uint(16-aj) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))) = uint16(ak)
	c = v + aj + -16
	x = ak
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[177]))) = c
	if uint32(ad) < 4 {
		aq = c
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[181])))
	y = ab - aR
	z = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[182])))
	if c <= 16-z {
		goto r
	}
	al = int32(int64(x) | int64(y<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))) = uint16(al)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = am + an
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(am+aS))) = uint8(al)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ao + an
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[178]))))
	*(*uint8)(unsafe.Add(a, uint32(ao+aT))) = uint8(aU)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[177])))
	aV = int32(uint32(y&65535) >> (uint(16-ap) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))) = uint16(aV)
	d = z + ap + -16
	goto a
g:
	d = l + k
	goto a
i:
	b = p + o
	f = q
	goto j
l:
	Y = int32(int64(f) | int64(r<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))) = uint16(Y)
	t = s + b
	Z = Y
	goto m
n:
	ac = e + 19539871
	goto o
p:
	c = g + v
	x = w
	goto q
r:
	aW = int32(int64(x) | int64(y<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))) = uint16(aW)
	d = z + c
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[177]))) = h + A
	return
}
func Fn8790(m *base.Module, l0 int32, l1 int32) {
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
	Fn8770(m, b+64, b)
	a = m.M
	if uint32(k) < 112 {
	} else {
		Fn8770(m, b+192, b)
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
func Fn8792(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, j, v, w, u, x, y, z, D, E, A, B int32
	var t, k, c, d, e, f, g, h, i, l, n, o, p, q, r, s int64
	_ = E
	C = m.G0
	b = C - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(b))) = 7640891576956012808
	j = l2 & 127
	v = int32(uint32(l2) >> 7)
	if v == 0 {
	} else {
		w = v
		u = l1
		for {
			Fn8770(m, u, b)
			a = m.M
			x = w + -1
			if x != 0 {
				w = x
				u = u + 128
				continue
			}
			break
			break
		}
	}
	t = base.I64_extend_i32_u(l2)
	y = 0
	base.MemoryFill(m, b+64, y, int32(256))
	if j == y {
	} else {
		base.MemoryCopy(m, b+64, l1+l2-j, j)
	}
	z = b + 64
	D = 128
	*(*uint8)(unsafe.Add(a, uint32(z+j))) = uint8(D)
	E = base.B2i32(111 < uint32(j))
	if 111 < uint32(j) {
		A = 240
	} else {
		A = 112
	}
	*(*int64)(unsafe.Add(a, uint32(z+A))) = 0
	if 111 < uint32(j) {
		B = 248
	} else {
		B = 120
	}
	*(*int64)(unsafe.Add(a, uint32(b+64+B))) = int64(uint64(t)>>5)&117440512 | (t<<59 | t<<43&71776119061217280 | (t<<27&280375465082880 | t<<11&1095216660480))
	Fn8770(m, b+64, b)
	a = m.M
	if uint32(j) < 112 {
	} else {
		Fn8770(m, b+192, b)
		a = m.M
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+56))
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = k<<(uint(c)%64) | k&d<<(uint(e)%64) | (k&f<<(uint(g)%64) | k&h<<(uint(i)%64)) | (int64(uint64(k)>>(uint(i)%64))&h | int64(uint64(k)>>(uint(g)%64))&f | (int64(uint64(k)>>(uint(e)%64))&d | int64(uint64(k)>>(uint(c)%64))))
	l = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = l<<(uint(c)%64) | l&d<<(uint(e)%64) | (l&f<<(uint(g)%64) | l&h<<(uint(i)%64)) | (int64(uint64(l)>>(uint(i)%64))&h | int64(uint64(l)>>(uint(g)%64))&f | (int64(uint64(l)>>(uint(e)%64))&d | int64(uint64(l)>>(uint(c)%64))))
	n = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = n<<(uint(c)%64) | n&d<<(uint(e)%64) | (n&f<<(uint(g)%64) | n&h<<(uint(i)%64)) | (int64(uint64(n)>>(uint(i)%64))&h | int64(uint64(n)>>(uint(g)%64))&f | (int64(uint64(n)>>(uint(e)%64))&d | int64(uint64(n)>>(uint(c)%64))))
	o = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = o<<(uint(c)%64) | o&d<<(uint(e)%64) | (o&f<<(uint(g)%64) | o&h<<(uint(i)%64)) | (int64(uint64(o)>>(uint(i)%64))&h | int64(uint64(o)>>(uint(g)%64))&f | (int64(uint64(o)>>(uint(e)%64))&d | int64(uint64(o)>>(uint(c)%64))))
	p = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))
	q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q<<(uint(c)%64) | q&d<<(uint(e)%64) | (q&f<<(uint(g)%64) | q&h<<(uint(i)%64)) | (int64(uint64(q)>>(uint(i)%64))&h | int64(uint64(q)>>(uint(g)%64))&f | (int64(uint64(q)>>(uint(e)%64))&d | int64(uint64(q)>>(uint(c)%64))))
	r = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r<<(uint(c)%64) | r&d<<(uint(e)%64) | (r&f<<(uint(g)%64) | r&h<<(uint(i)%64)) | (int64(uint64(r)>>(uint(i)%64))&h | int64(uint64(r)>>(uint(g)%64))&f | (int64(uint64(r)>>(uint(e)%64))&d | int64(uint64(r)>>(uint(c)%64))))
	s = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s<<(uint(c)%64) | s&d<<(uint(e)%64) | (s&f<<(uint(g)%64) | s&h<<(uint(i)%64)) | (int64(uint64(s)>>(uint(i)%64))&h | int64(uint64(s)>>(uint(g)%64))&f | (int64(uint64(s)>>(uint(e)%64))&d | int64(uint64(s)>>(uint(c)%64))))
	m.G0 = b + 320
	return
}
func Fn8855(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 16938287
	aP = *(*int32)(unsafe.Add(a, _consts[8]))
	aQ = m.G0
	ah = 16
	S = aQ - ah
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = c
	aR = Fn9572(m, aP, 17035231, c)
	a = m.M
	m.G0 = S + ah
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 253)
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
	Fn9581(m, d)
	a = m.M
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 16975669
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 568
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16938287
	aM = *(*int32)(unsafe.Add(a, _consts[8]))
	af = c + 32
	aN = m.G0
	ag = 16
	R = aN - ag
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = af
	aO = Fn9572(m, aM, 17033876, af)
	a = m.M
	m.G0 = R + ag
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Q = base.I32_wrap_i64(base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(int32(8)))
	z = Fn9578(m, Q)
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
	A = Fn9578(m, 8)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16975669
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 505
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16938287
	aH = *(*int32)(unsafe.Add(a, _consts[8]))
	O = 16
	ad = c + O
	aI = m.G0
	P = aI - O
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ad
	aJ = Fn9572(m, aH, 17033876, ad)
	a = m.M
	m.G0 = P + O
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	N = base.I32_wrap_i64(base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(int32(4)))
	x = Fn9578(m, N)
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
	y = Fn9578(m, 8)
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
	v = Fn9578(m, L)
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
	w = Fn9578(m, 8)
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
	t = Fn9578(m, K)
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
	u = Fn9578(m, 8)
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
	r = Fn9578(m, J)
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
	s = Fn9578(m, 8)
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
	p = Fn9578(m, I)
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
	q = Fn9578(m, 8)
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
	n = Fn9578(m, H)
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
	o = Fn9578(m, 8)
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
	k = Fn9578(m, G)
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
	l = Fn9578(m, 8)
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
	i = Fn9578(m, F)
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
	j = Fn9578(m, 8)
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
	g = Fn9578(m, E)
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
	h = Fn9578(m, 8)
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
	e = Fn9578(m, D)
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
	f = Fn9578(m, 8)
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
	d = Fn9578(m, C)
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
	B = Fn9578(m, 8)
	a = m.M
	if B == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	b = B
	goto a
N:
	Fn9581(m, e)
	a = m.M
	goto b
M:
	Fn9581(m, g)
	a = m.M
	goto b
L:
	Fn9581(m, i)
	a = m.M
	goto b
K:
	Fn9581(m, k)
	a = m.M
	goto b
J:
	Fn9581(m, n)
	a = m.M
	goto b
I:
	Fn9581(m, p)
	a = m.M
	goto b
H:
	Fn9581(m, r)
	a = m.M
	goto b
G:
	Fn9581(m, t)
	a = m.M
	goto b
F:
	Fn9581(m, v)
	a = m.M
	goto b
E:
	Fn9581(m, x)
	a = m.M
	goto b
D:
	Fn9581(m, z)
	a = m.M
	goto b
	goto b
}
func Fn9088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var U, O, f, k, p, q, l, B, aC, aT, z, A, n, h, e, i int32
	var o, j, a, V, c, r, t, u, v, g, b, s, aD, aU, aE, aV int32
	var aF, aW, aG, aX, w, C, H, aY, aZ, aH, aI, aJ, aK, L, aL, aM int32
	var I, D, a0, a1, aN, aO, a2, a3, aP, a4, a5, aQ, aR, W, x, X int32
	var y, E, Y, aS, Z, T, J, F, G, N, a6, a7, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, P, Q, K, R, S, a8 int32
	U = 0
	O = l0 + 72
	f = l1
	k = 1
	p = U
	q = U
	l = U
a:
	B = f + 1
	aC = int32(*(*uint8)(unsafe.Add(d, uint32(B))))
	aT = int32(*(*uint8)(unsafe.Add(d, uint32(O+aC))))
	switch aT + -3 {
	case 0:
		P = B
		Q = k
		K = p
		R = q
		S = l
	default:
		f = B
		goto a
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 6, 7:
		goto v
	case 8, 14:
		goto w
	case 9:
		goto x
	case 10:
		goto y
	case 18:
		goto z
	case 19, 21, 26:
		goto A
	}
g:
	if l2 <= K {
		f = P
		k = Q
		p = K
		q = R
		l = S
		goto a
	}
	a8 = 0
	*(*uint8)(unsafe.Add(d, uint32(l3+K<<4+12))) = uint8(a8)
	f = P
	k = Q
	p = K
	q = R
	l = S
	goto a
h:
	f = ax + 3
	k = ay
	p = az
	q = aA
	l = aB
	goto a
i:
	f = as + 4
	k = at
	p = au
	q = av
	l = aw
	goto a
b:
	h = f
	i = B
	j = k
	V = p
	r = q
	u = aC
	g = z
	s = A
	n = h
	e = i
	o = j
	a = V
	c = r
	t = u
	v = g
	b = s
c:
	switch v {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	default:
	}
	if o == 2 {
		goto e
	}
p:
	return a
K:
	z = 7
	A = B
	goto b
L:
	z = 6
	A = B
	goto b
y:
	z = 5
	A = l
	goto b
x:
	z = 4
	A = l
	goto b
w:
	z = 9
	A = l
	goto b
v:
	z = 8
	A = l
	goto b
z:
	switch k + -1 {
	case 0:
		goto L
	case 1:
		goto K
	default:
		f = B
		l = B
		goto a
	}
A:
	if k != 0 {
		f = B
		goto a
	}
	z = 3
	A = l
	goto b
u:
	if k != 0 {
		as = f
		at = k
		au = p
		av = q
		aw = f
		goto i
	}
	z = 2
	A = f
	goto b
t:
	if k != 0 {
		ax = f
		ay = k
		az = p
		aA = q
		aB = f
		goto h
	}
	z = 1
	A = f
	goto b
s:
	z = 0
	A = l
	goto b
j:
	h = am
	i = an
	j = ao
	r = ap
	u = aq
	g = 0
	s = ar
	n = h
	e = i
	o = j
	c = r
	t = u
	v = g
	b = s
	goto c
k:
	h = ag
	i = ah
	j = ai
	r = aj
	u = ak
	g = 4
	s = al
	n = h
	e = i
	o = j
	c = r
	t = u
	v = g
	b = s
	goto c
l:
	h = aa
	i = ab
	j = ac
	r = ad
	u = ae
	g = 5
	s = af
	n = h
	e = i
	o = j
	c = r
	t = u
	v = g
	b = s
	goto c
m:
	Y = W
	Z = e
	J = X
	E = Y
	aS = Z
	T = J
n:
	switch T {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	if l2 <= a {
		goto O
	}
	a7 = 0
	*(*uint8)(unsafe.Add(d, uint32(l3+a<<4+12))) = uint8(a7)
O:
	J = 0
	T = J
	goto n
e:
	W = e
	x = c
	X = 1
	y = b
	goto m
P:
	h = w
	i = H
	j = C
	g = 8
	n = h
	e = i
	o = j
	v = g
	goto c
Q:
	h = b
	i = D
	j = I
	g = 3
	n = h
	e = i
	o = j
	v = g
	goto c
R:
	h = b
	i = D
	j = I
	g = 2
	n = h
	e = i
	o = j
	v = g
	goto c
S:
	h = b
	i = D
	j = I
	g = 1
	n = h
	e = i
	o = j
	v = g
	goto c
T:
	f = n + 2
	k = o
	p = a
	q = c
	l = b
	goto a
U:
	W = n
	x = c
	X = 2
	y = e
	goto m
q:
	V = aQ
	r = aR
	g = 6
	s = e
	a = V
	c = r
	v = g
	b = s
	goto c
J:
	switch o + -1 {
	case 0:
		aQ = a
		aR = c
		goto q
	case 1:
		goto U
	default:
		f = e
		k = o
		p = a
		q = c
		l = e
		goto a
	}
I:
	if l2 <= a {
		goto e
	}
	aN = l3 + a<<4
	aO = aN + 12
	a2 = int32(*(*uint8)(unsafe.Add(d, uint32(aO))))
	if a2 == 0 {
		goto e
	}
	if t != 32 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(d, uint32(aN+4)))
	if e == a3 {
		goto o
	}
	aP = int32(*(*uint8)(unsafe.Add(d, uint32(n+2))))
	if aP == 32 {
		goto o
	}
	a4 = int32(*(*uint8)(unsafe.Add(d, uint32(O+aP))))
	if c != a4 {
		goto e
	}
o:
	a5 = 0
	*(*uint8)(unsafe.Add(d, uint32(aO))) = uint8(a5)
	goto e
V:
	f = H
	k = 0
	p = a
	q = c
	l = b
	goto a
H:
	I = 0
	D = b + 1
	a0 = int32(*(*uint8)(unsafe.Add(d, uint32(D))))
	a1 = int32(*(*uint8)(unsafe.Add(d, uint32(O+a0))))
	switch a1 + -3 {
	case 0:
		P = D
		Q = I
		K = a
		R = c
		S = b
		goto g
	default:
		f = D
		k = I
		p = a
		q = c
		l = b
		goto a
	case 2:
		am = b
		an = D
		ao = I
		ap = c
		aq = t
		ar = b
		goto j
	case 3:
		goto S
	case 4:
		goto R
	case 8, 14:
		goto p
	case 9:
		ag = b
		ah = D
		ai = I
		aj = c
		ak = t
		al = b
		goto k
	case 10:
		aa = b
		ab = D
		ac = I
		ad = c
		ae = t
		af = b
		goto l
	case 19, 21, 26:
		goto Q
	}
r:
	aQ = aL
	aR = aM
	goto q
W:
	if l2 <= a {
		goto X
	}
	*(*int32)(unsafe.Add(d, uint32(l3+a<<4+8))) = e
X:
	aL = a + 1
	aM = 13
	goto r
d:
	W = n
	x = L
	X = 0
	y = b
	goto m
G:
	if o == 2 {
		goto Y
	}
	aJ = 13
	if l2 <= a {
		L = aJ
		goto d
	}
	aK = 4
	*(*int32)(unsafe.Add(d, uint32(l3+a<<(uint(aK)%32)+aK))) = n + 2
	L = aJ
	goto d
F:
	if o == 2 {
		goto Z
	}
	aH = 12
	if l2 <= a {
		L = aH
		goto d
	}
	aI = 4
	*(*int32)(unsafe.Add(d, uint32(l3+a<<(uint(aI)%32)+aI))) = n + 2
	L = aH
	goto d
f:
	C = 1
	H = w + C
	aY = int32(*(*uint8)(unsafe.Add(d, uint32(H))))
	aZ = int32(*(*uint8)(unsafe.Add(d, uint32(O+aY))))
	switch aZ + -3 {
	case 0:
		P = H
		Q = C
		K = a
		R = c
		S = b
		goto g
	default:
		f = H
		k = C
		p = a
		q = c
		l = b
		goto a
	case 2:
		am = w
		an = H
		ao = C
		ap = c
		aq = t
		ar = b
		goto j
	case 3:
		ax = w
		ay = C
		az = a
		aA = c
		aB = b
		goto h
	case 4:
		as = w
		at = C
		au = a
		av = c
		aw = b
		goto i
	case 6, 7:
		goto P
	case 8, 14:
		goto p
	case 9:
		ag = w
		ah = H
		ai = C
		aj = c
		ak = t
		al = b
		goto k
	case 10:
		aa = w
		ab = H
		ac = C
		ad = c
		ae = t
		af = b
		goto l
	case 18:
		goto V
	}
E:
	if a < l2 {
		goto aa
	}
	w = e
	goto f
D:
	if l2 <= a {
		goto ab
	}
	aF = l3 + a<<4
	*(*int32)(unsafe.Add(d, uint32(aF))) = e
	aW = 1
	*(*uint8)(unsafe.Add(d, uint32(aF+12))) = uint8(aW)
ab:
	w = b + 4
	goto f
C:
	if l2 <= a {
		goto ac
	}
	aE = l3 + a<<4
	*(*int32)(unsafe.Add(d, uint32(aE))) = e
	aV = 1
	*(*uint8)(unsafe.Add(d, uint32(aE+12))) = uint8(aV)
ac:
	w = b + 3
	goto f
B:
	if o != 0 {
		goto T
	}
	if l2 <= a {
		goto ad
	}
	aD = l3 + a<<4
	*(*int32)(unsafe.Add(d, uint32(aD))) = e
	aU = 1
	*(*uint8)(unsafe.Add(d, uint32(aD+12))) = uint8(aU)
ad:
	w = n + 2
	goto f
aa:
	aG = l3 + a<<4
	*(*int32)(unsafe.Add(d, uint32(aG))) = e
	aX = 1
	*(*uint8)(unsafe.Add(d, uint32(aG+12))) = uint8(aX)
	w = e
	goto f
Z:
	if c != 12 {
		L = c
		goto d
	}
	if l2 <= a {
		goto ae
	}
	*(*int32)(unsafe.Add(d, uint32(l3+a<<4+8))) = e
ae:
	aL = a + 1
	aM = 12
	goto r
Y:
	if c == 13 {
		goto W
	}
	L = c
	goto d
af:
	Z = G
	J = 2
	aS = Z
	T = J
	goto n
ag:
	h = E
	i = G
	j = F
	r = x
	u = N
	g = 7
	s = y
	n = h
	e = i
	o = j
	c = r
	t = u
	v = g
	b = s
	goto c
ah:
	h = E
	i = G
	j = F
	r = x
	u = N
	g = 9
	s = y
	n = h
	e = i
	o = j
	c = r
	t = u
	v = g
	b = s
	goto c
N:
	F = 2
	G = E + 1
	N = int32(*(*uint8)(unsafe.Add(d, uint32(G))))
	a6 = int32(*(*uint8)(unsafe.Add(d, uint32(O+N))))
	switch a6 + -3 {
	case 0:
		P = G
		Q = F
		K = a
		R = x
		S = y
		goto g
	default:
		f = G
		k = F
		p = a
		q = x
		l = y
		goto a
	case 2:
		am = E
		an = G
		ao = F
		ap = x
		aq = N
		ar = y
		goto j
	case 3:
		ax = E
		ay = F
		az = a
		aA = x
		aB = y
		goto h
	case 4:
		as = E
		at = F
		au = a
		av = x
		aw = y
		goto i
	case 6, 7:
		goto af
	case 8, 14:
		goto ah
	case 9:
		ag = E
		ah = G
		ai = F
		aj = x
		ak = N
		al = y
		goto k
	case 10:
		aa = E
		ab = G
		ac = F
		ad = x
		ae = N
		af = y
		goto l
	case 18:
		goto ag
	}
M:
	Y = aS
	J = 1
	E = Y
	T = J
	goto n
}
func Fn9417(m *base.Module, l0 float64, l1 int32) int32 {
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
	u = Fn9416(m, c+16, c, int32(uint32(d)>>20)+-1046, t, 1)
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
func Fn9446(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.M
	var b, N, c, p, q, O, P, j, k, Q, r, R, S, T, s, aE int64
	var t, U int64
	var V, W, u, v, X, l, w, Y, h, Z, aa, x, f, y, aF, n int32
	var ab, aG, ac int32
	var z, ad, A, ae, B, af, ag, aH, aI, ah, ai, aj, C, ak, al, am float64
	var an, aJ, aK, ao, ap, d, D, E, aq, aL, aM, F, aN, aO, aP, aQ float64
	var aR, aS, ar, G, H, I, as, aT, aU, aV, at, au, av, aW, aX, i float64
	var J, aY, aZ, a0, a1, a2, K, aw, L, ax, g, o, ay, az, aA, aB float64
	var aC, aD, e float64
	_, _ = aF, aG
	b = base.I64_reinterpret_f64(l1)
	N = 52
	V = base.I32_wrap_i64(int64(uint64(b)>>(uint(N)%64))) & 2047
	W = V + -1086
	c = base.I64_reinterpret_f64(l0)
	u = base.I32_wrap_i64(int64(uint64(c) >> (uint(N) % 64)))
	if uint32(u+-2047) < 4294965250 {
		goto g
	}
	if 4294967167 < uint32(W) {
		k = c
		f = 0
		goto b
	}
g:
	p = b << 1
	if uint64(p+-1) < 18437736874454810623 {
		goto h
	}
	z = float64(1)
	if c == 4607182418800017408 {
		e = z
		goto a
	}
	if p == 0 {
		e = z
		goto a
	}
	q = c << 1
	if 18437736874454810624 < uint64(q) {
		goto i
	}
	if uint64(p) < 18437736874454810625 {
		goto j
	}
i:
	return base.F64_add(l0, l1)
a:
	return e
b:
	Q = -134217728
	ah = base.F64_reinterpret_i64(b & Q)
	r = k + -4604531861337669632
	R = k - r&-4503599627370496
	ai = base.F64_reinterpret_i64((R + 2147483648) & -4294967296)
	y = base.I32_wrap_i64(int64(uint64(r)>>45)) & 127 << 5
	aj = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[183])))
	C = base.F64_add(base.F64_mul(ai, aj), float64(-1))
	aF = 0
	ak = *(*float64)(unsafe.Add(a, _consts[184]))
	al = base.F64_mul(C, ak)
	am = base.F64_mul(C, al)
	S = 52
	an = base.F64_convert_i64_s(r >> (uint(S) % 64))
	aJ = *(*float64)(unsafe.Add(a, _consts[185]))
	aK = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[186])))
	ao = base.F64_add(base.F64_mul(an, aJ), aK)
	ap = base.F64_mul(aj, base.F64_sub(base.F64_reinterpret_i64(R), ai))
	d = base.F64_add(C, ap)
	D = base.F64_add(ao, d)
	E = base.F64_add(am, D)
	aq = base.F64_mul(ak, d)
	aL = *(*float64)(unsafe.Add(a, _consts[187]))
	aM = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[188])))
	F = base.F64_mul(d, aq)
	aN = *(*float64)(unsafe.Add(a, _consts[189]))
	aO = *(*float64)(unsafe.Add(a, _consts[190]))
	aP = *(*float64)(unsafe.Add(a, _consts[191]))
	aQ = *(*float64)(unsafe.Add(a, _consts[192]))
	aR = *(*float64)(unsafe.Add(a, _consts[193]))
	aS = *(*float64)(unsafe.Add(a, _consts[194]))
	ar = base.F64_add(base.F64_add(base.F64_add(am, base.F64_sub(D, E)), base.F64_add(base.F64_mul(ap, base.F64_add(al, aq)), base.F64_add(base.F64_add(base.F64_mul(an, aL), aM), base.F64_add(d, base.F64_sub(ao, D))))), base.F64_mul(base.F64_mul(d, F), base.F64_add(base.F64_mul(F, base.F64_add(base.F64_mul(F, base.F64_add(base.F64_mul(d, aN), aO)), base.F64_add(base.F64_mul(d, aP), aQ))), base.F64_add(base.F64_mul(d, aR), aS))))
	G = base.F64_add(E, ar)
	H = base.F64_reinterpret_i64(base.I64_reinterpret_f64(G) & Q)
	I = base.F64_mul(ah, H)
	T = base.I64_reinterpret_f64(I)
	n = base.I32_wrap_i64(int64(uint64(T)>>(uint(S)%64))) & 2047
	if uint32(n+-969) < 63 {
		ab = n
		goto e
	}
	if 968 < uint32(n) {
		goto k
	}
	if f != 0 {
		goto l
	}
	as = float64(1)
m:
	return as
h:
	if uint64(c<<1+-1) < 18437736874454810623 {
		goto n
	}
	A = base.F64_mul(l0, l0)
	if -1 < c {
		B = A
		goto o
	}
	v = base.I32_wrap_i64(int64(uint64(b)>>52)) & 2047
	if uint32(v) < 1023 {
		l = 0
		goto c
	}
	if 1075 < uint32(v) {
		l = 2
		goto c
	}
	O = int64(1) << (uint(base.I64_extend_i32_u(1075-v)) % 64)
	if (O+-1)&b != 0 {
		l = 0
		goto c
	}
	if O&b == 0 {
		goto p
	}
	X = 1
q:
	l = X
c:
	if l == 1 {
		goto r
	}
	ae = A
s:
	B = ae
o:
	if -1 < b {
		e = B
		goto a
	}
	return base.F64_div(float64(1), B)
j:
	if q == 9214364837600034816 {
		e = z
		goto a
	}
	if base.B2i32(uint64(q) < 9214364837600034816)^base.B2i32(b < 0) != 0 {
		goto t
	}
	ad = base.F64_mul(l1, l1)
u:
	return ad
t:
	ad = float64(0)
	goto u
n:
	if -1 < c {
		j = c
		aa = u
		x = 0
		goto f
	}
	w = base.I32_wrap_i64(int64(uint64(b)>>52)) & 2047
	if uint32(w) < 1023 {
		h = 0
		goto d
	}
	if 1075 < uint32(w) {
		h = 2
		goto d
	}
	P = int64(1) << (uint(base.I64_extend_i32_u(1075-w)) % 64)
	if (P+-1)&b != 0 {
		h = 0
		goto d
	}
	if P&b == 0 {
		goto v
	}
	Y = 1
w:
	h = Y
d:
	if h != 0 {
		goto x
	}
	af = base.F64_sub(l0, l0)
	return base.F64_div(af, af)
p:
	X = 2
	goto q
r:
	ae = base.F64_neg(A)
	goto s
f:
	if 4294967167 < uint32(W) {
		goto y
	}
	ag = float64(1)
	if j == 4607182418800017408 {
		e = ag
		goto a
	}
	if uint32(V) < 958 {
		e = ag
		goto a
	}
	if base.B2i32(b < 0) == base.B2i32(4607182418800017408 < uint64(j)) {
		goto z
	}
	aH = Fn9425(m, 0, float64(3.105036184601418e+231))
	a = m.M
	return aH
x:
	if h == 1 {
		goto A
	}
	Z = 0
B:
	j = base.I64_reinterpret_f64(l0) & 9223372036854775807
	aa = u & 2047
	x = Z
	goto f
v:
	Y = 2
	goto w
A:
	Z = 262144
	goto B
y:
	if aa != 0 {
		k = j
		f = x
		goto b
	}
	k = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15)))&9223372036854775807 + -234187180623265792
	f = x
	goto b
z:
	aI = Fn9425(m, 0, float64(1.2882297539194267e-231))
	a = m.M
	return aI
e:
	aG = 0
	aV = *(*float64)(unsafe.Add(a, _consts[195]))
	at = *(*float64)(unsafe.Add(a, _consts[196]))
	au = base.F64_add(base.F64_mul(I, aV), at)
	av = base.F64_sub(au, at)
	aW = *(*float64)(unsafe.Add(a, _consts[197]))
	aX = *(*float64)(unsafe.Add(a, _consts[198]))
	i = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, ah), H), base.F64_mul(l1, base.F64_add(base.F64_add(ar, base.F64_sub(E, G)), base.F64_sub(G, H)))), base.F64_add(base.F64_mul(av, aW), base.F64_add(base.F64_mul(av, aX), I)))
	J = base.F64_mul(i, i)
	aY = *(*float64)(unsafe.Add(a, _consts[199]))
	aZ = *(*float64)(unsafe.Add(a, _consts[200]))
	a0 = *(*float64)(unsafe.Add(a, _consts[201]))
	a1 = *(*float64)(unsafe.Add(a, _consts[202]))
	s = base.I64_reinterpret_f64(au)
	ac = base.I32_wrap_i64(s) << 4 & 2032
	a2 = *(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[203])))
	K = base.F64_add(base.F64_mul(base.F64_mul(J, J), base.F64_add(base.F64_mul(i, aY), aZ)), base.F64_add(base.F64_mul(J, base.F64_add(base.F64_mul(i, a0), a1)), base.F64_add(a2, i)))
	aE = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[204])))
	t = aE + (s+base.I64_extend_i32_u(f))<<45
	if ab != 0 {
		goto C
	}
	if s&2147483648 != 0 {
		goto D
	}
	aw = base.F64_reinterpret_i64(t + -4544132024016830464)
	aC = base.F64_mul(base.F64_add(base.F64_mul(aw, K), aw), float64(5.486124068793689e+303))
E:
	return aC
k:
	if uint32(n) < 1033 {
		ab = 0
		goto e
	}
	if -1 < T {
		goto F
	}
	aT = Fn9425(m, f, float64(1.2882297539194267e-231))
	a = m.M
	return aT
l:
	as = float64(-1)
	goto m
F:
	aU = Fn9425(m, f, float64(3.105036184601418e+231))
	a = m.M
	return aU
C:
	aD = base.F64_reinterpret_i64(t)
	e = base.F64_add(base.F64_mul(aD, K), aD)
	goto a
D:
	U = t + 4602678819172646912
	L = base.F64_reinterpret_i64(U)
	ax = base.F64_mul(L, K)
	g = base.F64_add(ax, L)
	if base.F64_lt(base.F64_abs(g), float64(1)) == 0 {
		aB = g
		goto G
	}
	if base.F64_lt(g, float64(0)) != 0 {
		goto H
	}
	o = float64(1)
I:
	ay = base.F64_add(g, o)
	az = base.F64_sub(base.F64_add(ay, base.F64_add(base.F64_add(ax, base.F64_sub(L, g)), base.F64_add(g, base.F64_sub(o, ay)))), o)
	if base.F64_eq(az, float64(0)) != 0 {
		goto J
	}
	aA = az
K:
	aB = aA
G:
	aC = base.F64_mul(aB, float64(2.2250738585072014e-308))
	goto E
H:
	o = float64(-1)
	goto I
J:
	aA = base.F64_reinterpret_i64(U & int64(-9223372036854775807-1))
	goto K
}
func Fn9457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, w, J, as, at, au, bh, x, y, av, K, aw, ax, bi, z int32
	var bj, A, bk, ay, B, bl, L, i, az, aA, aB, aC, N, aD, aE, aF int32
	var O, aG, aH, bm, q, aI, aJ, aK, r, c, s, P, bn, aL, aM, bo int32
	var aN, bp, Q, t, e, R, S, aO, aP, aQ, T, U, j, k, l, aR int32
	var bq, aS, aT, n, o, d, C, V, u, p, f, D, aU, g, W, h int32
	var E, X, br, bs, bt, aV, Y, Z, bu, aa, ab, ac, F, aW, G, ad int32
	var ae, af, aX, aY, aZ, ag, ah, ai, a0, a1, a2, a3, bv, a4, a5, a6 int32
	var aj, bw, a7, a8, a9, ba, bx, bb, ak, al, am, bc, bd, be, an, by int32
	var v, ao, ap, aq, bf, H, I, bz, bg int32
	ar = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l3 == ar {
		J = ar
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if w == 0 {
		J = w
		goto f
	}
	if l0 != 0 {
		goto r
	}
	aJ = w
	aK = 0
s:
	r = l2
	c = b
	s = aJ
	P = aK
g:
	switch P {
	case 0:
		goto t
	default:
	}
	t = r
	e = c
u:
	R = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if R < 1 {
		j = t
		k = e
		l = R
		goto d
	}
	if e&3 != 0 {
		j = t
		k = e
		l = R
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if (S+-16843009|S)&-2139062144 != 0 {
		j = t
		k = e
		l = S
		goto d
	}
	aO = t
	aP = e
v:
	aQ = aO + -4
	T = aP + 4
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if (U+-16843009|U)&-2139062144 == 0 {
		aO = aQ
		aP = T
		goto v
	}
	j = aQ
	k = T
	l = U
d:
	if base.I32_extend8_s(l) < 1 {
		goto w
	}
	t = j + -1
	e = k + 1
	goto u
h:
	return -1
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bg
	goto h
c:
	bz = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = 25
	if H == bz {
		goto h
	}
	bg = I
	goto i
e:
	if aq&255 != 0 {
		H = v
		I = ap
		goto c
	}
	if v == 0 {
		goto x
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = bf
	*(*int32)(unsafe.Add(a, uint32(v))) = bf
x:
	return l2 - ao
j:
	an = bd + -1
	if be != 0 {
		H = am
		I = an
		goto c
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	v = am
	ao = bc
	ap = an
	aq = by
	goto e
k:
	n = l0
	o = l2
	d = b
	C = aS
	V = aT
l:
	switch V {
	case 0:
		goto y
	default:
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	a5 = int32(uint32(a4) >> 3)
	if 7 < uint32(a5+-16|(a5+C>>26)) {
		am = n
		bc = o
		bd = d
		be = C
		goto j
	}
	a6 = d + 1
	aj = a4 + -128 | C<<6
	if aj <= -1 {
		goto z
	}
	ak = a6
	al = aj
m:
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	n = n + 4
	o = o + -1
	d = ak
	V = 0
	goto l
A:
	aJ = J
	aK = 1
	goto s
B:
	aS = w
	aT = 1
	goto k
f:
	as = *(*int32)(unsafe.Add(a, _consts[205]))
	if as != 0 {
		au = as
		goto C
	}
	at = 19950300
	*(*int32)(unsafe.Add(a, _consts[205])) = at
	au = at
C:
	bh = *(*int32)(unsafe.Add(a, uint32(au)))
	if bh != 0 {
		goto D
	}
	if l0 == 0 {
		goto E
	}
	if l2 == 0 {
		aw = b
		goto F
	}
	x = l0
	y = 0
G:
	av = int32(*(*int8)(unsafe.Add(a, uint32(b+y))))
	if av == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = av & 57343
	K = y + 1
	if l2 != K {
		x = x + 4
		y = K
		goto G
	}
	aw = b + K
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aw
	return l2
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto B
E:
	if b&3 == 0 {
		i = b
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bi != 0 {
		goto I
	}
	aI = b - b
J:
	return aI
D:
	if l0 == 0 {
		goto A
	}
	aS = J
	aT = 0
	goto k
H:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	return y
b:
	aI = q - b
	goto J
a:
	az = i + -5
	aA = i + -4
K:
	aB = 4
	aC = az + aB
	N = aA + aB
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	aE = -2139062144
	if (16843008-aD|aD)&aE == aE {
		az = aC
		aA = N
		goto K
	}
	aF = aC
	O = N
L:
	aG = 1
	aH = aF + aG
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bm != 0 {
		aF = aH
		O = O + aG
		goto L
	}
	q = aH
	goto b
I:
	z = b + 1
	if z&3 == 0 {
		i = z
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bj == 0 {
		q = z
		goto b
	}
	A = b + 2
	if A&3 == 0 {
		i = A
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bk == 0 {
		q = A
		goto b
	}
	ay = 3
	B = b + ay
	if B&ay == 0 {
		i = B
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bl == 0 {
		q = B
		goto b
	}
	L = b + 4
	if L&3 != 0 {
		q = L
		goto b
	}
	i = L
	goto a
t:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aL = int32(uint32(bn) >> 3)
	if 7 < uint32(aL+-16|(s>>26+aL)) {
		am = l0
		bc = r
		bd = c
		be = s
		goto j
	}
	aM = c + 1
	if s&33554432 != 0 {
		goto M
	}
	Q = aM
n:
	r = r + -1
	c = Q
	P = 1
	goto g
M:
	bo = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	if !(bo < -64) {
		H = l0
		I = c + -1
		goto c
	}
	aN = c + 2
	if s&524288 == 0 {
		Q = aN
		goto n
	}
	bp = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	if !(bp < -64) {
		H = l0
		I = c + -1
		goto c
	}
	Q = c + 3
	goto n
w:
	aR = l&255 + -194
	if 50 < uint32(aR) {
		v = l0
		ao = j
		ap = k
		aq = l
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aR<<2)+uint32(_consts[206])))
	r = j
	c = k + 1
	s = bq
	P = 0
	goto g
y:
	if o == 0 {
		aZ = d
		goto N
	}
	u = n
	p = o
	f = d
O:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aU = base.I32_extend8_s(D)
	if aU <= 0 {
		ag = u
		ah = p
		ai = f
		a0 = aU
		a1 = D
		goto o
	}
	if uint32(p) < 5 {
		G = u
		ad = p
		ae = f
		af = D
		goto p
	}
	if f&3 != 0 {
		G = u
		ad = p
		ae = f
		af = D
		goto p
	}
	g = u
	W = p
	h = f
P:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if (E+-16843009|E)&-2139062144 != 0 {
		aa = g
		ab = W
		ac = h
		F = E
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = E & 255
	X = 4
	br = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	*(*int32)(unsafe.Add(a, uint32(g+X))) = br
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	*(*int32)(unsafe.Add(a, uint32(g+8))) = bs
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = bt
	aV = g + 16
	Y = h + X
	Z = W + -4
	if uint32(X) < uint32(Z) {
		g = aV
		W = Z
		h = Y
		goto P
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aa = aV
	ab = Z
	ac = Y
	F = bu
Q:
	aW = F & 255
	if base.I32_extend8_s(F) < 1 {
		ag = aa
		ah = ab
		ai = ac
		a0 = F
		a1 = aW
		goto o
	}
	G = aa
	ad = ab
	ae = ac
	af = aW
p:
	*(*int32)(unsafe.Add(a, uint32(G))) = af
	aX = ae + 1
	aY = ad + -1
	if aY != 0 {
		u = G + 4
		p = aY
		f = aX
		goto O
	}
	aZ = aX
N:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aZ
	return l2
o:
	a2 = a1 + -194
	if 50 < uint32(a2) {
		v = ag
		ao = ah
		ap = ai
		aq = a0
		goto e
	}
	a3 = 1
	bv = *(*int32)(unsafe.Add(a, uint32(a2<<2)+uint32(_consts[206])))
	n = ag
	o = ah
	d = ai + a3
	C = bv
	V = a3
	goto l
q:
	*(*int32)(unsafe.Add(a, _consts[11])) = 25
	bg = d + -1
	goto i
z:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	a7 = bw + -128
	if 63 < uint32(a7) {
		goto q
	}
	a8 = d + 2
	a9 = aj << 6
	ba = a7 | a9
	if !(a9 <= -1) {
		ak = a8
		al = ba
		goto m
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	bb = bx + -128
	if 63 < uint32(bb) {
		goto q
	}
	ak = d + 3
	al = bb | ba<<6
	goto m
}
