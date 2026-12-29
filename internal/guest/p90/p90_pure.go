//go:build !arm64 && !amd64

package p90

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89"
	"unsafe"
)

func Fn225(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, E, h, l, F, G, aW, H, I, J, K, aX, q, aY, r, aZ int32
	var a0, a1, a2, L, a3, N, a4, O, a5, a6, a7, s, a8, P, a9, Q int32
	var R, S, T, i, n, U, V, ba, W, X, Y, Z, bb, bc, aa, bd int32
	var ab, ac, be, bf, ad, bg, ae, bh, af, ag, bi, bj, bk, ah, bl, j int32
	var bm, ai, bn, bo, bp, bq, br, bs, bt, bu, aj, bv, bw, t, ak, bx int32
	var al, c, am, by, an, ao, bz, bA, bB, u, bC, ap, bD, aq, ar, o int32
	var bE, bF, v, bG, bH, bI, d, bJ, w, as, e, x, y, at, bK, au int32
	var bL, bM, bN, bO, bP, av, aw, ax, bQ, ay, bR, bS, f, bT, az, bU int32
	var aA, bV, aB, bW, aC, aD, bX, aE, aF, bY, bZ, aG, aH, aI, b0, b1 int32
	var b2, z, b3, aJ, b4, aK, aL, aM, A, b5, B, aN, C, aO, aP, k int32
	var aQ, b6, b7, b8, b, aR, p, b9, aS, ca, aT, cb, aU, g, aV, cc int32
	D = l0 + 88
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E + 1
	if E == 4000 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h != 0 {
		goto u
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	q = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aY != 0 {
		g = q
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if r != aZ {
		goto i
	}
	a0 = Fn64(m, l0)
	a = m.M
	if -1 < a0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
j:
	g = 0
a:
	aV = l0 + 88
	cc = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = cc + -1
	return g
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aX, 16915269)
	a = m.M
	goto h
u:
	l = m.G0
	F = *(*int32)(unsafe.Add(a, uint32(h+788)))
	G = 8192
	if uint32(F+G) < uint32(l) {
		K = 0
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if aW != 0 {
		I = 1
		J = F
		goto x
	}
	Fn3722(m, h)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(h+788)))
	I = base.B2i32(uint32(l) <= uint32(H+G))
	J = H
x:
	K = I & base.B2i32(uint32(J+-16384) <= uint32(l))
w:
	m.G0 = l
	if K == 0 {
		goto h
	}
	goto g
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	L = *(*int32)(unsafe.Add(a, uint32(a2+r<<2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(L+16)))
	N = 12
	a4 = *(*int32)(unsafe.Add(a, uint32(L+N)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	if O != a5 {
		s = O
		goto y
	}
	a6 = Fn64(m, l0)
	a = m.M
	if a6 < 0 {
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = a7
y:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = *(*int32)(unsafe.Add(a, uint32(a8+s<<2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if a9 != 7 {
		Q = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s + 1
	Q = P
A:
	R = Q
B:
	if R == 0 {
		goto b
	}
	S = l0 + 88
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	if T == 4000 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto C
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a1 != 0 {
		g = q
		goto a
	}
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r
	goto j
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	R = 0
	goto B
l:
	bc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bc != 0 {
		goto m
	}
	aa = l0 + 8
	bd = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = l0 + 88
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac + 1
	if ac == 4000 {
		goto D
	}
	be = Fn4805(m)
	a = m.M
	bf = Fn3721(m, be, 1)
	a = m.M
	if bf == 0 {
		goto E
	}
D:
	Fn95(m, l0)
	a = m.M
E:
	ad = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bg != 0 {
		c = ad
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bh == 0 {
		goto n
	}
	af = l0 + 88
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag + 1
	if ag == 4000 {
		goto F
	}
	bi = Fn4805(m)
	a = m.M
	bj = Fn3721(m, bi, 1)
	a = m.M
	if bj == 0 {
		goto G
	}
F:
	Fn95(m, l0)
	a = m.M
G:
	bk = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bk != 0 {
		goto o
	}
	ah = l0 + 8
	bl = *(*int32)(unsafe.Add(a, uint32(ah)))
	j = Fn70(m, l0, 35)
	a = m.M
	if j == 0 {
		goto p
	}
	bm = Fn210(m, l0)
	a = m.M
	if bm == 0 {
		goto p
	}
	ai = 0
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	bo = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bp = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bq = *(*int32)(unsafe.Add(a, uint32(j+20)))
	br = *(*int32)(unsafe.Add(a, uint32(j+24)))
	Fn198(m, l0, bn, bo, bp, bq, br, 16916553, ai)
	a = m.M
	bs = Fn4117(m)
	a = m.M
	if bs == ai {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
o:
	ak = l0 + 88
	bx = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bx + -1
	al = 0
H:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ae
	c = al
c:
	am = l0 + 88
	by = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = by + -1
	if c == 0 {
		goto e
	}
	an = 12
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bz = *(*int32)(unsafe.Add(a, uint32(l0+an)))
	if ao != bz {
		u = ao
		goto I
	}
	bA = Fn64(m, l0)
	a = m.M
	if bA < 0 {
		goto J
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = bB
I:
	bC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(bC+u<<2)))
	bD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bD != an {
		aq = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	aq = ap
K:
	ar = aq
L:
	if ar == 0 {
		goto e
	}
	o = Fn307(m, l0)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bE != 0 {
		goto e
	}
	if o != 0 {
		goto M
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	v = Fn3603(m, 1, bF)
	a = m.M
	if v != 0 {
		goto N
	}
	f = 0
f:
	if f == 0 {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bT != 0 {
		goto q
	}
	az = l0 + 88
	bU = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bU + -1
	aG = f
O:
	aH = 8
	aI = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aI != b0 {
		z = aI
		goto P
	}
	b1 = Fn64(m, l0)
	a = m.M
	if b1 < 0 {
		goto Q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = b2
P:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b3+z<<2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if b4 != aH {
		aK = 0
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z + 1
	aK = aJ
R:
	aL = aK
S:
	if aL == 0 {
		goto b
	}
	aM = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if A+-1 < aM {
		k = aM
		goto r
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = A<<2 + b5 + -4
	aN = A
T:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(aO+-4) < 3 {
		goto U
	}
	if aO != 0 {
		k = C
		goto r
	}
U:
	aP = aN + -1
	if 0 < aP {
		B = B + -4
		aN = aP
		goto T
	}
	k = C
r:
	if k == 0 {
		g = q
		goto a
	}
	aQ = 20
	b6 = *(*int32)(unsafe.Add(a, uint32(k+aQ)))
	b7 = *(*int32)(unsafe.Add(a, uint32(k+24)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+aQ)))
	b = Fn4698(m, b8, 36)
	a = m.M
	if b != 0 {
		goto V
	}
	p = 0
W:
	if p == 0 {
		goto X
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b9 == 0 {
		g = p
		goto a
	}
X:
	aS = 0
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*int32)(unsafe.Add(a, uint32(ca+88)))
	if aT == aS {
		aU = aS
		goto Y
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	aU = cb
Y:
	if aU == 0 {
		g = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bb, 16915269)
	a = m.M
	goto l
C:
	n = m.G0
	U = *(*int32)(unsafe.Add(a, uint32(i+788)))
	V = 8192
	if uint32(U+V) < uint32(n) {
		Z = 0
		goto Z
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if ba != 0 {
		X = 1
		Y = U
		goto aa
	}
	Fn3722(m, i)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(i+788)))
	X = base.B2i32(uint32(n) <= uint32(W+V))
	Y = W
aa:
	Z = X & base.B2i32(uint32(Y+-16384) <= uint32(n))
Z:
	m.G0 = n
	if Z == 0 {
		goto l
	}
	goto k
s:
	aF = l0 + 88
	bY = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bY + -1
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bZ != 0 {
		goto b
	}
	aG = aE
	goto O
e:
	*(*int32)(unsafe.Add(a, uint32(aa))) = bd
	aE = 0
	goto s
m:
	aD = l0 + 88
	bX = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bX + -1
	goto b
n:
	t = Fn255(m, l0)
	a = m.M
	if t != 0 {
		c = t
		goto c
	}
	al = t
	goto H
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ae
	aj = l0 + 88
	bv = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bv + -1
	bw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bw != 0 {
		c = ad
		goto c
	}
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(ah))) = bl
	bt = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bt == 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bu != 0 {
		goto o
	}
	Fn257(m, l0)
	a = m.M
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ar = 0
	goto L
q:
	aA = 0
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*int32)(unsafe.Add(a, uint32(bV+88)))
	if aB == aA {
		aC = aA
		goto ab
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	aC = bW
ab:
	if aC == 0 {
		aE = f
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto m
M:
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	bI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d = Fn3603(m, bH+1, bI)
	a = m.M
	if d != 0 {
		goto ac
	}
	f = 0
	goto f
N:
	bG = *(*int32)(unsafe.Add(a, uint32(v+4)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = c
	f = v
	goto f
ac:
	bJ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w < 2 {
		goto t
	}
	if w == 2 {
		aw = 1
		goto ad
	}
	as = w + -1
	e = 4
	x = 0
ae:
	y = 4
	at = d + y
	bK = *(*int32)(unsafe.Add(a, uint32(at)))
	au = o + y
	bL = *(*int32)(unsafe.Add(a, uint32(au)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+e+-4)))
	*(*int32)(unsafe.Add(a, uint32(bK+e))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(at)))
	bO = *(*int32)(unsafe.Add(a, uint32(au)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+e)))
	*(*int32)(unsafe.Add(a, uint32(bN+e+y))) = bP
	av = x + 2
	if as&-2 != av {
		e = e + 8
		x = av
		goto ae
	}
	if as&1 == 0 {
		goto t
	}
	aw = x + 3
ad:
	ax = 4
	bQ = *(*int32)(unsafe.Add(a, uint32(d+ax)))
	ay = aw << 2
	bR = *(*int32)(unsafe.Add(a, uint32(o+ax)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+ay+-4)))
	*(*int32)(unsafe.Add(a, uint32(bQ+ay))) = bS
t:
	f = d
	goto f
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aL = 0
	goto S
V:
	aR = 28
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b7
	*(*int32)(unsafe.Add(a, uint32(b+aR))) = b6
	*(*int32)(unsafe.Add(a, uint32(b+24))) = a3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = a4
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = aG
	p = b
	goto W
}
func Fn226(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, f, k, A, B, az, C, D, E, F, aA, e, aB, l, aC int32
	var aD, aE, aF, G, aG, H, aH, I, aI, aJ, aK, q, aL, J, aM, K int32
	var L, N, O, g, n, P, Q, aN, R, S, T, U, aO, aP, V, W int32
	var X, aQ, Y, aR, aS, Z, aa, aT, aU, aV, h, aW, ab, aX, aY, r int32
	var aZ, ac, a0, a1, a2, a3, ad, o, a4, ae, s, af, a5, a6, a7, t int32
	var a8, a9, ba, bb, ag, b, ah, bc, p, ai, bd, aj, ak, al, be, bf int32
	var bg, u, bh, am, bi, an, ao, ap, v, bj, w, aq, x, ar, as, i int32
	var at, bk, bl, bm, bn, bo, d, j, bp, au, bq, av, br, aw, ax, bs int32
	var bt, bu, c, ay, bv int32
	y = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z + 1
	if z == 4000 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if f != 0 {
		goto o
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aB != 0 {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l != aC {
		goto h
	}
	aD = Fn64(m, l0)
	a = m.M
	if -1 < aD {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
a:
	ay = l0 + 88
	bv = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bv + -1
	return c
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aA, 16915269)
	a = m.M
	goto g
o:
	k = m.G0
	A = *(*int32)(unsafe.Add(a, uint32(f+788)))
	B = 8192
	if uint32(A+B) < uint32(k) {
		F = 0
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if az != 0 {
		D = 1
		E = A
		goto r
	}
	Fn3722(m, f)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(f+788)))
	D = base.B2i32(uint32(k) <= uint32(C+B))
	E = C
r:
	F = D & base.B2i32(uint32(E+-16384) <= uint32(k))
q:
	m.G0 = k
	if F == 0 {
		goto g
	}
	goto f
h:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(aF+l<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(G+16)))
	H = 12
	aH = *(*int32)(unsafe.Add(a, uint32(G+H)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+H)))
	if I != aI {
		q = I
		goto s
	}
	aJ = Fn64(m, l0)
	a = m.M
	if aJ < 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = aK
s:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = *(*int32)(unsafe.Add(a, uint32(aL+q<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(J)))
	if aM != 7 {
		K = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	K = J
u:
	L = K
v:
	if L == 0 {
		goto c
	}
	N = l0 + 88
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
	if O == 4000 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if g != 0 {
		goto w
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aE != 0 {
		c = e
		goto a
	}
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	bt = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bt == 0 {
		c = e
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bu != 0 {
		c = e
		goto a
	}
	Fn243(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	c = e
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	L = 0
	goto v
j:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP != 0 {
		goto d
	}
	V = l0 + 8
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = Fn209(m, l0)
	a = m.M
	if X != 0 {
		p = X
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aQ != 0 {
		goto d
	}
	Y = Fn165(m, l0)
	a = m.M
	if Y == 0 {
		goto x
	}
	aR = Fn68(m, 0, 6, l0, 53)
	a = m.M
	if aR != 0 {
		p = Y
		goto k
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = W
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS != 0 {
		goto d
	}
	Z = l0 + 88
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa + 1
	if aa == 4000 {
		goto y
	}
	aT = Fn4805(m)
	a = m.M
	aU = Fn3721(m, aT, 1)
	a = m.M
	if aU == 0 {
		goto z
	}
y:
	Fn95(m, l0)
	a = m.M
z:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aV != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != aW {
		r = 0
		goto A
	}
	ab = 0
	aX = Fn64(m, l0)
	a = m.M
	if aX < ab {
		goto B
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	r = aY
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(aZ+h<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if a2 == 0 {
		ad = r
		goto C
	}
	if r != 0 {
		goto e
	}
	Fn257(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	ad = a3
C:
	o = 0
	if ad != 0 {
		b = o
		goto b
	}
	a4 = Fn70(m, l0, 16)
	a = m.M
	if a4 == 0 {
		goto l
	}
	ae = Fn165(m, l0)
	a = m.M
	if ae == 0 {
		goto l
	}
	s = Fn76(m, l0)
	a = m.M
	if s == 0 {
		b = o
		goto b
	}
	af = 20
	a5 = *(*int32)(unsafe.Add(a, uint32(s+af)))
	a6 = *(*int32)(unsafe.Add(a, uint32(s+24)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	t = Fn3509(m, ae, 1, a1, a0, a5, a6, a7)
	a = m.M
	if t == 0 {
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a8 == 0 {
		b = t
		goto b
	}
D:
	a9 = Fn4117(m)
	a = m.M
	if a9 == 0 {
		b = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	b = 0
b:
	ah = l0 + 88
	bc = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bc + -1
	if b == 0 {
		goto d
	}
	p = b
k:
	ai = l0 + 88
	bd = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bd + -1
	aj = Fn242(m, l0)
	a = m.M
	if aj == 0 {
		goto c
	}
	ak = 8
	al = *(*int32)(unsafe.Add(a, uint32(l0+ak)))
	be = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if al != be {
		u = al
		goto E
	}
	bf = Fn64(m, l0)
	a = m.M
	if bf < 0 {
		goto F
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = bg
E:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	am = *(*int32)(unsafe.Add(a, uint32(bh+u<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(am)))
	if bi != ak {
		an = 0
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	an = am
G:
	ao = an
H:
	if ao == 0 {
		goto c
	}
	ap = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if v+-1 < ap {
		i = ap
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = v<<2 + bj + -4
	aq = v
I:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(ar+-4) < 3 {
		goto J
	}
	if ar != 0 {
		i = x
		goto m
	}
J:
	as = aq + -1
	if 0 < as {
		w = w + -4
		aq = as
		goto I
	}
	i = x
m:
	if i == 0 {
		c = e
		goto a
	}
	at = 20
	bk = *(*int32)(unsafe.Add(a, uint32(i+at)))
	bl = *(*int32)(unsafe.Add(a, uint32(i+24)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0+at)))
	if p != 0 {
		goto K
	}
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bo, 16873169)
	a = m.M
	j = bn
n:
	if j == 0 {
		goto L
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bp == 0 {
		c = j
		goto a
	}
L:
	au = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*int32)(unsafe.Add(a, uint32(bq+88)))
	if av == au {
		aw = au
		goto M
	}
	br = *(*int32)(unsafe.Add(a, uint32(av+4)))
	aw = br
M:
	if aw == 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aO, 16915269)
	a = m.M
	goto j
w:
	n = m.G0
	P = *(*int32)(unsafe.Add(a, uint32(g+788)))
	Q = 8192
	if uint32(P+Q) < uint32(n) {
		U = 0
		goto N
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if aN != 0 {
		S = 1
		T = P
		goto O
	}
	Fn3722(m, g)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(g+788)))
	S = base.B2i32(uint32(n) <= uint32(R+Q))
	T = R
O:
	U = S & base.B2i32(uint32(T+-16384) <= uint32(n))
N:
	m.G0 = n
	if U == 0 {
		goto j
	}
	goto i
d:
	ax = l0 + 88
	bs = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bs + -1
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = ab
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	ba = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if ba == 0 {
		b = o
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bb != 0 {
		b = o
		goto b
	}
	ag = Fn258(m, l0)
	a = m.M
	if ag != 0 {
		b = ag
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ao = 0
	goto H
K:
	d = Fn4698(m, bm, 36)
	a = m.M
	if d == 0 {
		j = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 12
	*(*int32)(unsafe.Add(a, uint32(d+32))) = bl
	*(*int32)(unsafe.Add(a, uint32(d+28))) = bk
	*(*int32)(unsafe.Add(a, uint32(d+24))) = aG
	*(*int32)(unsafe.Add(a, uint32(d+20))) = aH
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aj
	*(*int32)(unsafe.Add(a, uint32(d+4))) = p
	j = d
	goto n
}
func Fn230(m *base.Module, l0 int32) {
	a := m.M
	var t, u, c, e, v, w, aE, x, y, z, A, aF, aG, aH, B, aI int32
	var aJ, C, D, d, f, E, F, aK, G, H, I, J, aL, aM, K, b int32
	var aN, aO, aP, i, aQ, L, aR, N, O, aS, P, aT, aU, aV, j, aW int32
	var Q, aX, R, S, aY, T, aZ, a0, a1, k, a2, U, a3, V, W, a4 int32
	var X, a5, a6, a7, l, a8, Y, a9, Z, aa, ba, ab, bb, bc, bd, n int32
	var be, ac, bf, ad, ae, bg, af, bh, bi, bj, o, bk, ag, bl, ah, ai int32
	var bm, aj, bn, bo, bp, p, bq, ak, br, al, am, an, bs, ao, bt, ap int32
	var bu, bv, bw, q, bx, aq, by, ar, g, r, as, bz, bA, at, au, bB int32
	var av, bC, s, aw, ax, ay, az, bD, aA, bE, aB, bF, aC, aD, bG, h int32
	_ = bD
	t = l0 + 88
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = u + 1
	if u == 4000 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		goto i
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aG == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	h = aH
d:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = h + -1
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aF, 16915269)
	a = m.M
	goto f
i:
	e = m.G0
	v = *(*int32)(unsafe.Add(a, uint32(c+788)))
	w = 8192
	if uint32(v+w) < uint32(e) {
		A = 0
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if aE != 0 {
		y = 1
		z = v
		goto l
	}
	Fn3722(m, c)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c+788)))
	y = base.B2i32(uint32(e) <= uint32(x+w))
	z = x
l:
	A = y & base.B2i32(uint32(z+-16384) <= uint32(e))
k:
	m.G0 = e
	if A == 0 {
		goto f
	}
	goto e
j:
	B = l0 + 8
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	aJ = Fn229(m, l0)
	a = m.M
	if aJ == 0 {
		goto c
	}
	C = l0 + 88
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = D + 1
	if D == 4000 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != 0 {
		goto m
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(B))) = aI
	bG = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	h = bG
	goto d
h:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aM != 0 {
		goto a
	}
	K = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(K)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b != aN {
		i = b
		goto n
	}
	aO = Fn64(m, l0)
	a = m.M
	if aO < 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = aP
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	L = *(*int32)(unsafe.Add(a, uint32(aQ+i<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(L)))
	if aR != 14 {
		N = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	N = L
p:
	O = N
q:
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if P != aT {
		j = P
		goto r
	}
	aU = Fn64(m, l0)
	a = m.M
	if aU < 0 {
		goto s
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = aV
r:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(aW+j<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aX != 15 {
		R = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	R = Q
t:
	S = R
u:
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aY != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if T != aZ {
		k = T
		goto v
	}
	a0 = Fn64(m, l0)
	a = m.M
	if a0 < 0 {
		goto w
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = a1
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	U = *(*int32)(unsafe.Add(a, uint32(a2+k<<2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if a3 != 16 {
		V = 0
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k + 1
	V = U
x:
	W = V
y:
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a4 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if X != a5 {
		l = X
		goto z
	}
	a6 = Fn64(m, l0)
	a = m.M
	if a6 < 0 {
		goto A
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = a7
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(a8+l<<2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a9 != 17 {
		Z = 0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l + 1
	Z = Y
B:
	aa = Z
C:
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	ba = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ba != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ab != bb {
		n = ab
		goto D
	}
	bc = Fn64(m, l0)
	a = m.M
	if bc < 0 {
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = bd
D:
	be = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(be+n<<2)))
	bf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bf != 24 {
		ad = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	ad = ac
F:
	ae = ad
G:
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	bg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bg != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if af != bh {
		o = af
		goto H
	}
	bi = Fn64(m, l0)
	a = m.M
	if bi < 0 {
		goto I
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = bj
H:
	bk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(bk+o<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bl != 47 {
		ah = 0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o + 1
	ah = ag
J:
	ai = ah
K:
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	bm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bm != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bn = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aj != bn {
		p = aj
		goto L
	}
	bo = Fn64(m, l0)
	a = m.M
	if bo < 0 {
		goto M
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = bp
L:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(bq+p<<2)))
	br = *(*int32)(unsafe.Add(a, uint32(ak)))
	if br != 49 {
		al = 0
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
	al = ak
N:
	am = al
O:
	if am != 0 {
		goto b
	}
a:
	an = l0 + 88
	bs = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bs + -1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aL, 16915269)
	a = m.M
	goto h
m:
	f = m.G0
	E = *(*int32)(unsafe.Add(a, uint32(d+788)))
	F = 8192
	if uint32(E+F) < uint32(f) {
		J = 0
		goto P
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if aK != 0 {
		H = 1
		I = E
		goto Q
	}
	Fn3722(m, d)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(d+788)))
	H = base.B2i32(uint32(f) <= uint32(G+F))
	I = G
Q:
	J = H & base.B2i32(uint32(I+-16384) <= uint32(f))
P:
	m.G0 = f
	if J == 0 {
		goto h
	}
	goto g
b:
	ao = l0 + 88
	bt = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bt + -1
	ap = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ap != bu {
		q = ap
		goto R
	}
	bv = Fn64(m, l0)
	a = m.M
	if bv < 0 {
		goto S
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = bw
R:
	bx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(bx+q<<2)))
	by = *(*int32)(unsafe.Add(a, uint32(aq)))
	if by != 721 {
		ar = 0
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	ar = aq
T:
	g = ar
U:
	if g == 0 {
		goto c
	}
	r = Fn232(m, l0)
	a = m.M
	if r == 0 {
		goto c
	}
	as = 0
	bz = *(*int32)(unsafe.Add(a, _consts[2]))
	bA = *(*int32)(unsafe.Add(a, uint32(g+12)))
	at = 16
	au = *(*int32)(unsafe.Add(a, uint32(g+at)))
	bB = *(*int32)(unsafe.Add(a, uint32(r+28)))
	av = *(*int32)(unsafe.Add(a, uint32(r+32)))
	bC = m.G0
	s = bC - at
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = as
	aw = -5
	if au == aw {
		goto V
	}
	ax = au + 1
W:
	ay = -5
	if av == ay {
		goto X
	}
	az = av + 1
Y:
	bD = Fn89(m, l0, bz, bA, ax, bB, az, 16946720, as)
	a = m.M
	m.G0 = s + 16
	aA = 0
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*int32)(unsafe.Add(a, uint32(bE+88)))
	if aB == aA {
		aC = aA
		goto Z
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	aC = bF
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if aC == 0 {
		h = aD
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = aD
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	O = 0
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	S = 0
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	W = 0
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aa = 0
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ae = 0
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ai = 0
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	am = 0
	goto O
S:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto U
V:
	ax = aw
	goto W
X:
	az = ay
	goto Y
}
func Fn280(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, F, h, n, G, H, av, I, J, K, L, aw, ax, i, ay, N int32
	var az, aA, q, aB, O, P, Q, aC, aD, R, r, S, aE, aF, aG, s int32
	var aH, e, aI, aJ, T, U, aK, aL, V, aM, aN, aO, aP, W, j, X int32
	var aQ, aR, aS, t, aT, Y, aU, Z, aa, u, ab, v, aV, w, ac, x int32
	var ad, ae, k, aW, af, aX, aY, aZ, a0, a1, c, o, a2, f, a3, ag int32
	var a4, ah, a5, ai, a6, aj, a7, a8, a9, y, ba, ak, bb, al, am, z int32
	var A, B, bc, C, an, D, ao, ap, l, aq, bd, be, bf, bg, bh, d int32
	var p, bi, g, bj, ar, bk, as, bl, at, b, au, bm int32
	E = l0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = F + 1
	if F == 4000 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h != 0 {
		goto m
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ax != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != ay {
		q = 0
		goto n
	}
	N = 0
	az = Fn64(m, l0)
	a = m.M
	if az < N {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	q = aA
n:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = *(*int32)(unsafe.Add(a, uint32(aB+i<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(O+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+12)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if aC == 0 {
		R = q
		goto p
	}
	if q != 0 {
		goto b
	}
	Fn281(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	aD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	R = aD
p:
	r = 0
	if R != 0 {
		b = r
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if S != aE {
		s = S
		goto q
	}
	aF = Fn64(m, l0)
	a = m.M
	if aF < 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = aG
q:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, uint32(aH+s<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if aI != 1 {
		W = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	T = Fn759(m, aJ)
	a = m.M
	if T != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
c:
	if j == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if X != aQ {
		t = X
		goto t
	}
	aR = Fn64(m, l0)
	a = m.M
	if aR < 0 {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = aS
t:
	aT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(aT+t<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aU != 22 {
		Z = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	Z = Y
v:
	aa = Z
w:
	if aa == 0 {
		goto d
	}
	u = Fn165(m, l0)
	a = m.M
	if u == 0 {
		goto d
	}
	ab = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if v+-1 < ab {
		k = ab
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = v<<2 + aV + -4
	ac = v
x:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(ad+-4) < 3 {
		goto y
	}
	if ad != 0 {
		k = x
		goto h
	}
y:
	ae = ac + -1
	if 0 < ae {
		w = w + -4
		ac = ae
		goto x
	}
	k = x
h:
	if k == 0 {
		b = r
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j+4)))
	af = 20
	aX = *(*int32)(unsafe.Add(a, uint32(k+af)))
	aY = *(*int32)(unsafe.Add(a, uint32(k+24)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	if u != 0 {
		goto z
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, a1, 16942881)
	a = m.M
	o = a0
i:
	if o != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = Fn4698(m, a2, 8)
	a = m.M
	if f == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 1
B:
	if f == 0 {
		goto C
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 == 0 {
		b = f
		goto a
	}
C:
	ag = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(a4+88)))
	if ah == ag {
		ai = ag
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = a5
D:
	if ai == 0 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	b = 0
a:
	au = l0 + 88
	bm = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bm + -1
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aw, 16915269)
	a = m.M
	goto f
m:
	n = m.G0
	G = *(*int32)(unsafe.Add(a, uint32(h+788)))
	H = 8192
	if uint32(G+H) < uint32(n) {
		L = 0
		goto E
	}
	av = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if av != 0 {
		J = 1
		K = G
		goto F
	}
	Fn3722(m, h)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(h+788)))
	J = base.B2i32(uint32(n) <= uint32(I+H))
	K = I
F:
	L = J & base.B2i32(uint32(K+-16384) <= uint32(n))
E:
	m.G0 = n
	if L == 0 {
		goto f
	}
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = N
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a6 != 0 {
		b = r
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aj != a7 {
		y = aj
		goto G
	}
	a8 = Fn64(m, l0)
	a = m.M
	if a8 < 0 {
		goto H
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	y = a9
G:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(ba+y<<2)))
	bb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bb != 35 {
		al = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y + 1
	al = ak
I:
	am = al
J:
	if am == 0 {
		goto j
	}
	z = Fn165(m, l0)
	a = m.M
	if z == 0 {
		goto j
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if B+-1 < A {
		l = A
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = B<<2 + bc + -4
	an = B
K:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(ao+-4) < 3 {
		goto L
	}
	if ao != 0 {
		l = D
		goto k
	}
L:
	ap = an + -1
	if 0 < ap {
		C = C + -4
		an = ap
		goto K
	}
	l = D
k:
	if l == 0 {
		b = A
		goto a
	}
	aq = 20
	bd = *(*int32)(unsafe.Add(a, uint32(l+aq)))
	be = *(*int32)(unsafe.Add(a, uint32(l+24)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0+aq)))
	if z != 0 {
		goto M
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bh, 16942881)
	a = m.M
	p = bg
l:
	if p != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
N:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn4698(m, bi, 8)
	a = m.M
	if g == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 1
O:
	if g == 0 {
		goto P
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bj == 0 {
		b = g
		goto a
	}
P:
	ar = 0
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*int32)(unsafe.Add(a, uint32(bk+88)))
	if as == ar {
		at = ar
		goto Q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = bl
Q:
	if at == 0 {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
	goto c
g:
	j = W
	goto c
s:
	U = Fn75(m, l0, T)
	a = m.M
	if U == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		j = 0
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aL = *(*int32)(unsafe.Add(a, uint32(e+16)))
	V = 20
	aM = *(*int32)(unsafe.Add(a, uint32(e+V)))
	aN = *(*int32)(unsafe.Add(a, uint32(e+24)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	aP = Fn3510(m, U, 1, aK, aL, aM, aN, aO)
	a = m.M
	W = aP
	goto g
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aa = 0
	goto w
z:
	c = Fn4698(m, aZ, 24)
	a = m.M
	if c == 0 {
		o = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aY
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aX
	*(*int32)(unsafe.Add(a, uint32(c+12))) = P
	*(*int32)(unsafe.Add(a, uint32(c+8))) = Q
	*(*int32)(unsafe.Add(a, uint32(c+4))) = u
	o = c
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	am = 0
	goto J
M:
	d = Fn4698(m, bf, 24)
	a = m.M
	if d == 0 {
		p = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+20))) = be
	*(*int32)(unsafe.Add(a, uint32(d+16))) = bd
	*(*int32)(unsafe.Add(a, uint32(d+12))) = P
	*(*int32)(unsafe.Add(a, uint32(d+8))) = Q
	*(*int32)(unsafe.Add(a, uint32(d+4))) = z
	p = d
	goto l
}
func Fn442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, T, aO, w, U, aP, aQ, aR, aS, aT, o, H, aU, V, W, x int32
	var y, p, z, X, Y, A, B, C, I, Z, aa, ab, ac, ad, e, f int32
	var ae, af, aV, aW, ag, q, aX, aY, aZ, d, a0, D, a1, E, a2, F int32
	var a3, J, h, ah, ai, aj, ak, K, al, am, an, L, ao, ap, a4, r int32
	var i, a5, a6, a7, a8, a9, aq, s, ba, bb, bc, G, bd, be, N, bf int32
	var ar, bg, bh, bi, as, t, bj, bk, bl, c, b, at, au, bm, av, O int32
	var aw, ax, P, ay, az, bn, bo, aA, aB, bp, aC, bq, Q, aD, aE, aF int32
	var aG, br, bs, bt, bu, bv, bw, g, aH, bx, aI, u, R, j, k, by int32
	var v, l, aJ, bz, aK, aL, n, bA, aM, aN int32
	_, _, _, _, _, _, _, _ = aT, aV, aZ, a8, bc, bh, bl, br
	S = 4
	T = *(*int32)(unsafe.Add(a, uint32(l1+S)))
	aO = m.G0
	w = aO - 16
	m.G0 = w
	U = *(*int32)(unsafe.Add(a, uint32(T+S)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if aP&8 != 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(U+12)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[4]))
	aT = Fn4103(m, aS, 16944285, w)
	a = m.M
	o = aR
m:
	m.G0 = w + 16
	if o == 0 {
		aM = 0
		goto g
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[5]))))
	if aU&3 != 0 {
		goto n
	}
	V = 1
	e = o
	f = H
	ae = V
	af = V
o:
	switch f + -34 {
	case 0, 5:
		goto p
	default:
	}
	aV = 0
	aW = m.G0
	ag = 16
	q = aW - ag
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q))) = 16961178
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 286
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = *(*int32)(unsafe.Add(a, _consts[6]))
	aZ = Fn4108(m, aX, aY, 16879944, q)
	a = m.M
	m.G0 = q + ag
	return 0
g:
	return aM
l:
	o = T + 16
	goto m
n:
	W = 0
	x = o
	y = H
	p = W
	z = W
h:
	X = 1
	switch y&223 + -66 {
	case 0:
		A = X
		B = p
		goto i
	default:
	case 16:
		goto q
	case 19:
		Y = p
		goto j
	}
	Z = p
	aa = x
	ab = y
	ac = z
r:
	ad = 0
	e = aa
	f = ab
	ae = base.B2i32(ac == ad)
	af = base.B2i32(Z == ad)
	goto o
i:
	C = x + 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if A == 0 {
		x = C
		y = I
		p = B
		z = A
		goto h
	}
	if B == 0 {
		x = C
		y = I
		p = B
		z = A
		goto h
	}
	Z = 1
	aa = C
	ab = I
	ac = X
	goto r
j:
	A = z
	B = Y
	goto i
q:
	Y = 1
	goto j
p:
	d = e + 1
	if d&3 == 0 {
		h = d
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a0 != 0 {
		goto s
	}
	i = d - d
t:
	if !(-1 < i) {
		a5 = 0
		a6 = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, a6, 16900539)
		a = m.M
		return a5
	}
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(e+i))))
	if f == a7 {
		goto u
	}
	a8 = 0
	a9 = m.G0
	aq = 16
	s = a9 - aq
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s))) = 16961178
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 303
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = *(*int32)(unsafe.Add(a, _consts[6]))
	bc = Fn4108(m, ba, bb, 16879944, s)
	a = m.M
	m.G0 = s + aq
	return 0
b:
	i = r - d
	goto t
a:
	ah = h + -5
	ai = h + -4
v:
	aj = 4
	ak = ah + aj
	K = ai + aj
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	am = -2139062144
	if (16843008-al|al)&am == am {
		ah = ak
		ai = K
		goto v
	}
	an = ak
	L = K
w:
	ao = 1
	ap = an + ao
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if a4 != 0 {
		an = ap
		L = L + ao
		goto w
	}
	r = ap
	goto b
s:
	D = e + 2
	if D&3 == 0 {
		h = D
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a1 == 0 {
		r = D
		goto b
	}
	aN = 3
	E = e + aN
	if E&aN == 0 {
		h = E
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if a2 == 0 {
		r = E
		goto b
	}
	F = e + 4
	if F&3 == 0 {
		h = F
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a3 == 0 {
		r = F
		goto b
	}
	J = e + 5
	if J&3 != 0 {
		r = J
		goto b
	}
	h = J
	goto a
u:
	G = i + -1
	if uint32(G) < 4 {
		c = d
		b = G
		goto e
	}
	bd = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if f != bd {
		c = d
		b = G
		goto e
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	if f != be {
		c = d
		b = G
		goto e
	}
	N = e + 3
	bf = int32(*(*int8)(unsafe.Add(a, uint32(N+i+-4))))
	if f != bf {
		goto x
	}
	ar = i + -5
	bg = int32(*(*int8)(unsafe.Add(a, uint32(N+ar))))
	if f == bg {
		c = N
		b = ar
		goto e
	}
x:
	bh = 0
	bi = m.G0
	as = 16
	t = bi - as
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t))) = 16961178
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 314
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = *(*int32)(unsafe.Add(a, _consts[6]))
	bl = Fn4108(m, bj, bk, 16879944, t)
	a = m.M
	m.G0 = t + as
	return 0
e:
	if af == 0 {
		O = 1
		goto y
	}
	at = 92
	au = Fn12678(m, c, at)
	a = m.M
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bm == at {
		goto z
	}
	av = 0
A:
	O = base.B2i32(av == 0)
y:
	if ae != 0 {
		goto B
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aw == 0 {
		goto k
	}
	ax = aw
	P = c + 1
C:
	if base.I32_extend8_s(ax) <= -1 {
		goto D
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ay == 0 {
		goto k
	}
	ax = ay
	P = P + 1
	goto C
z:
	av = au
	goto A
B:
	bA = Fn440(m, l0, O, c, b, l1)
	a = m.M
	aM = bA
	goto g
k:
	if O == 0 {
		goto E
	}
	if -1 < b {
		goto F
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bt, 16907759)
	a = m.M
	j = bs
c:
	return j
D:
	az = 0
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	bo = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aA = 16
	aB = *(*int32)(unsafe.Add(a, uint32(l1+aA)))
	bp = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bq = m.G0
	Q = bq - aA
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = az
	aD = -5
	if aB == aD {
		goto G
	}
	aE = aB + 1
H:
	aF = -5
	if aC == aF {
		goto I
	}
	aG = aC + 1
J:
	br = Fn89(m, l0, bn, bo, aE, bp, aG, 16810842, az)
	a = m.M
	m.G0 = Q + 16
	return 0
G:
	aE = aD
	goto H
I:
	aG = aF
	goto J
E:
	k = 0
	by = m.G0
	v = by - 16
	m.G0 = v
	l = Fn756(m, c, b, k, v+12, v+8)
	a = m.M
	if l == k {
		n = k
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aJ != 0 {
		goto K
	}
	n = l
d:
	m.G0 = v + 16
	return n
F:
	if c == 0 {
		goto L
	}
	if b == 1 {
		bu = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		j = bu*24 + 20268852
		goto c
	}
L:
	if b == 0 {
		j = 20268832
		goto c
	}
	if !(uint32(b) < 2147483631) {
		bv = 0
		bw = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, bw, 16928966)
		a = m.M
		j = bv
		goto c
	}
	g = Fn2372(m, b+17)
	a = m.M
	if g == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20154224
	aH = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < aH {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = aH + 1
N:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = b
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(g+b+16))) = uint8(bx)
	u = g
O:
	if c == 0 {
		R = u
		goto f
	}
	if b == 0 {
		R = u
		goto f
	}
	base.MemoryCopy(m, u+16, c, b)
	j = u
	goto c
f:
	j = R
	goto c
M:
	aI = Fn4137(m)
	a = m.M
	if aI != 0 {
		u = aI
		goto O
	}
	R = 0
	goto f
K:
	bz = Fn441(m, l0, c, aJ, l1)
	a = m.M
	if !(bz <= -1) {
		n = l
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		n = k
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		n = k
		goto d
	}
	Fn2144(m, l)
	a = m.M
	n = k
	goto d
}
func Fn458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, E, U, V, W, X, i, d, F, h, j, k, o, p, q, r int32
	var J, K, Y, l, y, e, f, b, c, g, Z, L, N, z, O, P int32
	var G, A, Q, aa, R, ab, s, t, u, v, w, x, B, C, n, D int32
	var S, H, ac, I int32
	T = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	E = l0 + T<<6
	U = *(*int32)(unsafe.Add(a, uint32(E+2808)))
	if U != 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(E+2816)))
	if V != 1 {
		return 0
	}
g:
	W = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if W != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	i = *(*int32)(unsafe.Add(a, uint32(E+2800)))
	d = X - i
	if d < 1 {
		goto h
	}
	F = 0
	h = F
	j = F
	k = F
i:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i+h))))
	switch o + -34 {
	case 0, 5:
		goto j
	case 1, 2, 3, 4:
		goto e
	default:
	}
	if o != 92 {
		goto e
	}
	p = h + 1
	q = j
	r = k
b:
	J = p + 1
	if J < d {
		h = J
		j = q
		k = r
		goto i
	}
h:
	K = 0
	Y = Fn3050(m, i, d, 1, K, K)
	a = m.M
	I = Y
k:
	if I != 0 {
		goto l
	}
	return -1
d:
	return 0
m:
	l = Fn2362(m, d+1)
	a = m.M
	if l != 0 {
		goto n
	}
	return -1
e:
	if o != 35 {
		p = h
		q = j
		r = k
		goto b
	}
	if k == 0 {
		goto m
	}
	p = h
	q = j
	r = k
	goto b
j:
	if k == 0 {
		p = h
		q = o
		r = 1
		goto b
	}
	p = h
	q = j
	r = base.B2i32(o != j&255)
	goto b
n:
	y = 0
	e = y
	f = y
	b = y
	c = y
o:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(i+e))))
	switch g + -34 {
	case 0, 5:
		goto p
	case 1, 2, 3, 4:
		goto f
	default:
	}
	if g != 92 {
		goto f
	}
	Z = 92
	*(*uint8)(unsafe.Add(a, uint32(l+b))) = uint8(Z)
	L = 1
	N = b + L
	z = e + L
	if z < d {
		goto q
	}
	B = z
	C = f
	n = N
	D = c
c:
	S = B + 1
	if S < d {
		e = S
		f = C
		b = n
		c = D
		goto o
	}
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l+n))) = uint8(H)
	ac = Fn3050(m, l, n, 1, H, H)
	a = m.M
	Fn2365(m, l)
	a = m.M
	I = ac
	goto k
a:
	*(*uint8)(unsafe.Add(a, uint32(l+w))) = uint8(t)
	B = s
	C = u
	n = b + x
	D = v
	goto c
q:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i+z))))
	s = z
	t = ab
	u = f
	v = c
	w = N
	x = 2
	goto a
f:
	G = 1
	if g == 35 {
		goto r
	}
	s = e
	t = g
	u = f
	v = c
	w = b
	x = G
	goto a
p:
	if f != 0 {
		goto s
	}
	O = g
t:
	P = 255
	s = e
	t = g
	u = base.B2i32(f == 0) | base.B2i32(g&P != c&P)
	v = O
	w = b
	x = 1
	goto a
s:
	O = c
	goto t
r:
	if f != 0 {
		s = e
		t = g
		u = f
		v = c
		w = b
		x = G
		goto a
	}
	if !(e < d) {
		B = e
		C = 0
		n = b
		D = c
		goto c
	}
	A = e
u:
	Q = 10
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i+A))))
	if aa != Q {
		goto v
	}
	s = A
	t = Q
	u = 0
	v = c
	w = b
	x = G
	goto a
w:
	B = d
	C = 0
	n = b
	D = c
	goto c
v:
	R = A + 1
	if R < d {
		A = R
		goto u
	}
	goto w
l:
	*(*int32)(unsafe.Add(a, uint32(l1+28))) = I
	goto d
}
func Fn459(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, aw, t, ax, O, P, i, h, D, u, Q, R, S, ay, T, az int32
	var aA, aB, b, U, V, f, aC, n, W, X, o, aD, p, Y, Z, q int32
	var aE, r, aa, ab, ac, s, aF, ad, g, c, d, aG, v, E, aH, ae int32
	var af, ag, F, G, w, j, k, x, ah, aI, ai, aj, ak, aJ, al, H int32
	var am, I, y, l, e, an, J, K, z, A, aK, aL, ao, aM, ap, aq int32
	var ar, L, N, as, B, aN, aO, aP, at, au, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, av int32
	C = l0 + 8
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	t = l0 + 4
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	O = l0 + 32
	P = l0 + 476
	i = aw
	h = ax
	D = 0
	u = l1
f:
	if h == i {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(Q) < 2147483647 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 29
	y = i
	l = h
	e = -1
c:
	an = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if an != 0 {
		goto k
	}
	J = 0
	if uint32(e&-33+-65) < 26 {
		z = J
		goto d
	}
	if e == 95 {
		z = J
		goto d
	}
	if uint32(e+-48) < 10 {
		z = J
		goto d
	}
	K = base.B2i32(e < 128)
l:
	if e == -1 {
		ap = K
		aq = l
		goto m
	}
	z = K
d:
	A = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = A
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(A) < uint32(aK) {
		goto n
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aL != e&255 {
		goto o
	}
	ao = l0 + 476
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + -1
	ap = z
	aq = A
m:
	if u == l1 {
		goto p
	}
	ar = l0 + 476
	L = aq
	N = D
q:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1+N))))
	if as == 255 {
		at = L
		goto r
	}
	B = L + -1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = B
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(B) < uint32(aN) {
		goto s
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aO != as {
		goto t
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aP + -1
	at = B
r:
	au = N + -1
	if au != 0 {
		L = at
		N = au
		goto q
	}
p:
	return ap
i:
	T = -1
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	if az != 10 {
		y = i
		l = h
		e = T
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if aB == 0 {
		goto u
	}
	b = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = b
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	f = V - b
	if b&3 == U {
		goto g
	}
	if f == 0 {
		goto g
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aC != 0 {
		goto v
	}
	j = b
	k = f
b:
	x = j
	ah = k
w:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aI != 0 {
		goto x
	}
	aj = x
y:
	if aj == 0 {
		i = V
		h = b
		goto f
	}
	ak = 0
	aJ = m.G0
	al = 16
	H = aJ - al
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ak
	am = -1
	Fn485(m, l0, 16841349, am, am, ak)
	a = m.M
	m.G0 = H + al
u:
	I = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(t))) = I
	y = I
	l = I
	e = T
	goto c
j:
	R = 1
	S = h + R
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + R
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	y = i
	l = S
	e = ay
	goto c
e:
	aj = 0
	goto y
a:
	if g == 0 {
		goto e
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aG == 0 {
		G = c
		w = d
		goto h
	}
	if uint32(d) < 4 {
		G = c
		w = d
		goto h
	}
	v = c
	E = d
z:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	ae = aH ^ 0
	af = -2139062144
	if (16843008-ae|ae)&af != af {
		j = v
		k = E
		goto b
	}
	ag = v + 4
	F = E + -4
	if 3 < uint32(F) {
		v = ag
		E = F
		goto z
	}
	G = ag
	w = F
h:
	if w == 0 {
		goto e
	}
	j = G
	k = w
	goto b
g:
	g = base.B2i32(f != U)
	c = b
	d = f
	goto a
v:
	n = f + -1
	W = 0
	X = base.B2i32(n != W)
	o = b + 1
	if o&3 == W {
		g = X
		c = o
		d = n
		goto a
	}
	if n == 0 {
		g = X
		c = o
		d = n
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aD == 0 {
		j = o
		k = n
		goto b
	}
	p = f + -2
	Y = 0
	Z = base.B2i32(p != Y)
	q = b + 2
	if q&3 == Y {
		g = Z
		c = q
		d = p
		goto a
	}
	if p == 0 {
		g = Z
		c = q
		d = p
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aE == 0 {
		j = q
		k = p
		goto b
	}
	r = f + -3
	aa = 0
	ab = base.B2i32(r != aa)
	ac = 3
	s = b + ac
	if s&ac == aa {
		g = ab
		c = s
		d = r
		goto a
	}
	if r == 0 {
		g = ab
		c = s
		d = r
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aF == 0 {
		j = s
		k = r
		goto b
	}
	ad = f + -4
	g = base.B2i32(ad != 0)
	c = b + 4
	d = ad
	goto a
x:
	ai = ah + -1
	if ai != 0 {
		x = x + 1
		ah = ai
		goto w
	}
	goto e
A:
	av = 1
	i = y
	h = l
	D = D + av
	u = u + av
	goto f
t:
	aW = *(*int32)(unsafe.Add(a, _consts[10]))
	aX = Fn12625(m, aW)
	a = m.M
	Fn4723(m, aX, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aU = *(*int32)(unsafe.Add(a, _consts[10]))
	aV = Fn12625(m, aU)
	a = m.M
	Fn4723(m, aV, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aS = *(*int32)(unsafe.Add(a, _consts[10]))
	aT = Fn12625(m, aS)
	a = m.M
	Fn4723(m, aT, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aQ = *(*int32)(unsafe.Add(a, _consts[10]))
	aR = Fn12625(m, aQ)
	a = m.M
	Fn4723(m, aR, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if e == an {
		goto A
	}
	K = 0
	goto l
}
func Fn472(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ao, b, J, n, ap, aq, ar, K, u, z, as, v, i, at, w, A int32
	var L, au, av, N, aw, B, g, o, O, P, C, p, D, Q, R, j int32
	var S, T, U, V, W, c, X, E, ax, F, ay, q, Y, Z, d, aa int32
	var ab, ac, x, ad, ae, r, az, k, af, aA, aB, ag, G, aC, s, l int32
	var aD, e, y, aE, H, ah, aF, aG, aH, ai, aj, I, ak, aI, aJ, h int32
	var t, al, am, f int32
	var aK, an int64
	_, _, _, _, _ = aw, aF, aG, aI, aJ
	ao = m.G0
	b = ao - 32
	m.G0 = b
	J = l0 + 36
	n = *(*int32)(unsafe.Add(a, uint32(J)))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+68))
	if -1 < ap {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+56))
	u = aq
f:
	if -1 < u {
		z = u
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8
	z = -1
m:
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	v = Fn12640(m, as)
	a = m.M
	if v == -1 {
		goto n
	}
	i = 0
	at = m.G0
	w = at - 16
	m.G0 = w
	A = Fn12357(m, z, base.I64_extend_i32_s(v-base.B2i32(i < v)), i, w+8)
	a = m.M
	if A == i {
		goto o
	}
	if A == 76 {
		goto p
	}
	L = A
q:
	*(*int32)(unsafe.Add(a, _consts[11])) = L
	an = -1
r:
	m.G0 = w + 16
	if an != -1 {
		goto s
	}
n:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[12]))
	N = 0
	aw = Fn4139(m, av, N, N)
	a = m.M
	f = au
a:
	m.G0 = b + 32
	return f
l:
	ar = Fn12614(m, n)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(n)+56))
	if ar == 0 {
		u = K
		goto f
	}
	Fn12615(m, n)
	a = m.M
	u = K
	goto f
s:
	B = 0
	g = Fn3052(m, 16876253)
	a = m.M
	if g == B {
		c = B
		goto c
	}
	o = Fn3052(m, 16889973)
	a = m.M
	if o != 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		c = B
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	C = 0
	if P == C {
		W = C
		goto g
	}
	c = C
c:
	if c == 0 {
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 20150632
	X = 20198636
	*(*int32)(unsafe.Add(a, uint32(b+20))) = X
	E = 16
	*(*int32)(unsafe.Add(a, uint32(b+E))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16873088
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	ax = m.G0
	F = ax - E
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = b
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	q = Fn868(m, ay, c, 16984696, b)
	a = m.M
	m.G0 = F + E
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
h:
	if q == 0 {
		f = i
		goto a
	}
	d = Fn2167(m, q, 20297572)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto i
	}
	Fn2144(m, q)
	a = m.M
i:
	if d == 0 {
		f = i
		goto a
	}
	ac = l0 + 2716
	x = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = d
	if x == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ad {
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ae
	if ae != 0 {
		goto d
	}
	Fn2144(m, x)
	a = m.M
d:
	r = 1
	if v < r {
		f = r
		goto a
	}
	az = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(af+85))))
	if aA&8 == az {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(af+28)))
	ag = *(*int32)(unsafe.Add(a, uint32(d+aB)))
	if ag != 0 {
		goto v
	}
u:
	G = 0
	aC = Fn850(m, k, d, G, G, G)
	a = m.M
	t = aC
w:
	if t != 0 {
		goto x
	}
	f = 0
	goto a
o:
	aK = *(*int64)(unsafe.Add(a, uint32(w)+8))
	an = aK
	goto r
p:
	L = 70
	goto q
g:
	Fn2144(m, g)
	a = m.M
	c = W
	goto c
t:
	p = Fn4396(m, g)
	a = m.M
	if p != 0 {
		goto y
	}
	j = 0
e:
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto j
	}
	Fn2144(m, o)
	a = m.M
j:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		c = j
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		c = j
		goto c
	}
	W = j
	goto g
y:
	D = Fn2167(m, p, o)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		j = D
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		j = D
		goto e
	}
	Fn2144(m, p)
	a = m.M
	j = D
	goto e
v:
	s = 0
	l = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, s, s, s)
	a = m.M
	aD = m.G0
	e = aD - 64
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if l != 0 {
		goto z
	}
	if y == 0 {
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if aE != 0 {
		h = 0
		goto b
	}
A:
	H = 0
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	if d == H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	aF = Fn4108(m, k, ah, 16878702, e+16)
	a = m.M
	h = H
b:
	m.G0 = e + 64
	t = h
	goto w
z:
	if y == 0 {
		h = l
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if aH == 0 {
		h = l
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto k
	}
	Fn2144(m, l)
	a = m.M
k:
	I = 0
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	if d == I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = d
	aI = Fn4133(m, k, ak, 16797469, e+48)
	a = m.M
	h = I
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	aG = Fn4108(m, k, ah, 16878656, e)
	a = m.M
	h = H
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	aJ = Fn4133(m, k, ak, 16797426, e+32)
	a = m.M
	h = I
	goto b
x:
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		f = r
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		f = r
		goto a
	}
	Fn2144(m, t)
	a = m.M
	f = r
	goto a
}
func Fn679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, K, d, L, N, O, r, c, p, P, Q, R, S, f, s, T int32
	var t, u, v, g, w, x, y, q, z, U, n, k, e, V, W, b int32
	var X, Y, Z, aa, h, A, ab, B, C, D, i, E, F, G, o, H int32
	var ac, ad, I, J, ae, af, ag, l int32
	_, _ = K, L
	j = 0
	K = base.B2i32(j < l2)
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = base.B2i32(j < l1)
	if j < l1 {
		goto d
	}
	if j < l2 {
		goto d
	}
	if -1 < d {
		goto e
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, O, 16907705)
	a = m.M
	return N
a:
	return l
d:
	if j < l2 {
		goto f
	}
	n = 0
g:
	if j < l1 {
		goto h
	}
	k = 0
i:
	e = n + k + d
	if -1 < e {
		goto j
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, W, 16907705)
	a = m.M
	return V
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = Fn2147(m, 20152128)
	a = m.M
	if c == 0 {
		return 0
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c+24))) = p
	if -1 < d {
		goto k
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, Q, 16907759)
	a = m.M
	g = P
b:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = g
	if g != 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		l = p
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		l = p
		goto a
	}
	Fn2144(m, c)
	a = m.M
	return 0
k:
	if d == 0 {
		g = 20268832
		goto b
	}
	if !(uint32(d) < 2147483631) {
		R = 0
		S = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, S, 16928966)
		a = m.M
		g = R
		goto b
	}
	f = Fn2372(m, d+17)
	a = m.M
	if f == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20154224
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = s + 1
n:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = d
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(f+d+16))) = uint8(T)
	u = f
o:
	v = u
p:
	g = v
	goto b
m:
	t = Fn4137(m)
	a = m.M
	if t != 0 {
		u = t
		goto o
	}
	v = 0
	goto p
l:
	y = 16
	q = g + y
	*(*int32)(unsafe.Add(a, uint32(c+20))) = q
	*(*int32)(unsafe.Add(a, uint32(c+y))) = q
	z = 8
	U = *(*int32)(unsafe.Add(a, uint32(g+z)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = U
	*(*int32)(unsafe.Add(a, uint32(c+z))) = d
	if d == 0 {
		return c
	}
	if r == 0 {
		return c
	}
	if d == 0 {
		return c
	}
	base.MemoryCopy(m, q, r, d)
	return c
j:
	b = Fn2147(m, 20152128)
	a = m.M
	if b != 0 {
		goto q
	}
	return 0
f:
	n = l2
	goto g
h:
	k = l1
	goto i
q:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	if -1 < e {
		goto r
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, Y, 16907759)
	a = m.M
	i = X
c:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = i
	if i != 0 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if E <= 1073741823 {
		goto t
	}
	return 0
r:
	if e == 0 {
		i = 20268832
		goto c
	}
	if !(uint32(e) < 2147483631) {
		Z = 0
		aa = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, aa, 16928966)
		a = m.M
		i = Z
		goto c
	}
	h = Fn2372(m, e+17)
	a = m.M
	if h == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20154224
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = A + 1
v:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = e
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(h+e+16))) = uint8(ab)
	C = h
w:
	D = C
x:
	i = D
	goto c
u:
	B = Fn4137(m)
	a = m.M
	if B != 0 {
		C = B
		goto w
	}
	D = 0
	goto x
s:
	G = 16
	o = i + G
	*(*int32)(unsafe.Add(a, uint32(b+20))) = o
	*(*int32)(unsafe.Add(a, uint32(b+G))) = o
	H = 8
	ac = *(*int32)(unsafe.Add(a, uint32(i+H)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+H))) = e
	if l1 < 1 {
		I = o
		goto y
	}
	if k == 0 {
		goto z
	}
	base.MemoryFill(m, o, l3, k)
z:
	ad = *(*int32)(unsafe.Add(a, uint32(b+20)))
	I = ad
y:
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if J == 0 {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	base.MemoryCopy(m, I+k, ae, J)
A:
	if l2 < 1 {
		l = b
		goto a
	}
	if n == 0 {
		l = b
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	base.MemoryFill(m, af+k+ag, l3, n)
	l = b
	goto a
t:
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		return 0
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn1111(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, s, t, u, c, v, w, x, d, y, z, A, e, B, C int32
	var D, f, E, F, G, g, H, I, J, h, K, L, N, i, O, P int32
	var Q, j, R, S, T, k, U, V, W, l, X, Y, Z, n, aa, ab int32
	var ac, o, ad, ae, af, p, ag, ah, ai, q, aj, ak int32
	r = l0 + 36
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
	u = l0 + 40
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
	x = l0 + 44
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
	A = l0 + 48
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
	D = l0 + 52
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
	G = l0 + 56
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
	J = l0 + 60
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
	N = l0 + 64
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
	Q = l0 + 68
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
	T = l0 + 8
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
	af = l0 + 28
	p = *(*int32)(unsafe.Add(a, uint32(af)))
	if p == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(af))) = 0
		ag = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < ag {
		} else {
			ah = ag + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = ah
			if ah != 0 {
			} else {
				Fn2144(m, p)
				a = m.M
			}
		}
	}
	ai = l0 + 24
	q = *(*int32)(unsafe.Add(a, uint32(ai)))
	if q == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ai))) = 0
		aj = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < aj {
		} else {
			ak = aj + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = ak
			if ak != 0 {
			} else {
				Fn2144(m, q)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, b, N, O, P, e, r, Q, R, S, T, U, f, s, g, t int32
	var u, v, l, n, w, V, h, x, W, X, Y, Z, aa, ab, y, z int32
	var i, o, A, B, C, D, j, p, E, F, G, ac, ad, H, k, q int32
	var I, d, J, K, c int32
	_ = U
	L = m.G0
	b = L - 48
	m.G0 = b
	if l2 == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N+12)))
	P = m.G0
	e = P - 16
	m.G0 = e
	r = 1
	if l2 == 0 {
		f = r
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if Q == 20190240 {
		goto g
	}
	Fn4147(m, 16961155, 2949)
	a = m.M
	f = 0
b:
	m.G0 = e + 16
	if f != 0 {
		goto f
	}
	c = -1
a:
	m.G0 = b + 48
	return c
f:
	s = l0 + 12
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
h:
	*(*int32)(unsafe.Add(a, uint32(s))) = l1
	if g == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
c:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	n = -1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	w = 16
	*(*int32)(unsafe.Add(a, uint32(b+w))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 28
	V = m.G0
	h = V - w
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	x = 4
	W = *(*int32)(unsafe.Add(a, uint32(l1+x)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&x != 0 {
		goto i
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, Z, 16924329)
	a = m.M
	y = Y
j:
	m.G0 = h + 16
	if y == 0 {
		c = n
		goto a
	}
	z = l0 + 36
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
k:
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	if i == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
d:
	D = l0 + 40
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
l:
	*(*int32)(unsafe.Add(a, uint32(D))) = p
	if j == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto e
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto e
	}
	Fn2144(m, j)
	a = m.M
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = ad
	H = l0 + 52
	k = *(*int32)(unsafe.Add(a, uint32(H)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = I + 1
m:
	*(*int32)(unsafe.Add(a, uint32(H))) = q
	d = 0
	if k == d {
		c = d
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		c = d
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		c = d
		goto a
	}
	Fn2144(m, k)
	a = m.M
	c = d
	goto a
g:
	R = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if R == 0 {
		f = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	U = Fn4103(m, T, 16806929, e)
	a = m.M
	f = S
	goto b
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ab = Fn4230(m, l1, l1+16, aa, 16970139, h+12, 0)
	a = m.M
	y = ab
	goto j
}
func Fn1425(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, az, c, t, aA, aB, K, k, l, aC, aD, L, g, N, O, P int32
	var Q, u, R, aE, S, aF, b, v, T, U, n, w, x, aG, aH, j int32
	var aI, h, aJ, V, aK, o, W, X, y, Y, i, Z, aL, p, q, aM int32
	var aN, aa, ab, ac, z, ad, ae, f, aO, aP, aQ, aR, af, ag, ah, ai int32
	var A, aj, aS, ak, aT, r, d, aU, aV, al, aW, am, B, aX, aY, C int32
	var an, ao, aZ, s, ap, aq, a0, D, a1, a2, E, F, ar, as, e, a3 int32
	var a4, at, a5, au, G, a6, a7, H, av, aw, ax, ay, I int32
	J = 0
	az = m.G0
	c = az - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aA = *(*int32)(unsafe.Add(a, uint32(t+12)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	K = 0
	k = *(*int32)(unsafe.Add(a, _consts[13]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	if l == K {
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14]))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15]))) = aD + -1
	Fn2197(m, l)
	a = m.M
	g = l
q:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
	N = *(*int32)(unsafe.Add(a, _consts[13]))
	O = *(*int32)(unsafe.Add(a, uint32(N+3836)))
	P = O + 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	u = g + -8
	*(*int32)(unsafe.Add(a, uint32(Q))) = u
	R = g + -4
	aE = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | aE&3
	*(*int32)(unsafe.Add(a, uint32(g+16))) = J
	*(*int32)(unsafe.Add(a, uint32(g+8))) = J
	S = N + 3824
	aF = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aF + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = O
	*(*int32)(unsafe.Add(a, uint32(P))) = u
	b = g
r:
	if b == 0 {
		goto b
	}
	v = aB & -2
	T = v + 48
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U < 1 {
		goto s
	}
	n = 40
	w = U
	x = 0
t:
	aG = *(*int32)(unsafe.Add(a, uint32(t+12)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+n)))
	j = aH & -2
	if j == 0 {
		s = w
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v+72)))
	h = *(*int32)(unsafe.Add(a, uint32(aI+n+-24)))
	aJ = *(*int32)(unsafe.Add(a, uint32(v+76)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+x+16))))
	if V == 128 {
		goto u
	}
	if V&64 == 0 {
		goto e
	}
u:
	aK = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aK != 20155656 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if o == 0 {
		s = w
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if W < 1073741824 {
		y = o
		Y = W
		goto f
	}
	i = o
g:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	aL = 0
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	if q == aL {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16]))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17]))) = aN + -1
	Fn2197(m, q)
	a = m.M
	f = q
x:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = i
	*(*int32)(unsafe.Add(a, uint32(f+16))) = h
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	aO = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+85))))
	if aP&64 != 0 {
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+85))))
	if aR&64 == 0 {
		r = f
		goto a
	}
y:
	af = *(*int32)(unsafe.Add(a, _consts[13]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+3836)))
	ah = ag + 4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	A = f + -8
	*(*int32)(unsafe.Add(a, uint32(ai))) = A
	aj = f + -4
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai | aS&3
	ak = af + 3824
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah))) = A
	d = f
z:
	if d == 0 {
		goto c
	}
	if d == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+84)))
	if aV&33554432 == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
A:
	aW = *(*int32)(unsafe.Add(a, uint32(b+16)))
	am = b + 8
	B = *(*int32)(unsafe.Add(a, uint32(am)))
	if aW <= B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = B + 1
	aX = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(aX+B<<2))) = d
	C = 0
i:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto j
	}
	Fn2144(m, d)
	a = m.M
j:
	if C < 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(T)))
	s = aZ
d:
	ap = x + 1
	if ap < s {
		n = n + 4
		w = s
		x = ap
		goto t
	}
s:
	aq = t + 28
	a0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if a0 == 0 {
		I = b
		goto k
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	a2 = Fn1785(m, a1, c+12, c+8, c+4, 0)
	a = m.M
	if a2 == 0 {
		I = b
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ar {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ar + 1
D:
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < as {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = as + 1
E:
	e = Fn2574(m, E, F)
	a = m.M
	if e == 0 {
		goto c
	}
	if e == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+84)))
	if a4&33554432 == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = at + 1
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	au = b + 8
	G = *(*int32)(unsafe.Add(a, uint32(au)))
	if a5 <= G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = G + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(a6+G<<2))) = e
	H = 0
m:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto n
	}
	Fn2144(m, e)
	a = m.M
n:
	if -1 < H {
		goto C
	}
c:
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	if ay != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
b:
	I = 0
k:
	m.G0 = c + 16
	return I
H:
	b = K
	goto r
p:
	L = Fn4220(m, 20187664)
	a = m.M
	if L == 0 {
		goto H
	}
	g = L
	goto q
f:
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
	i = y
	goto g
e:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		i = j
		goto g
	}
	y = j
	Y = X
	goto f
a:
	d = r
	goto z
w:
	aa = Fn4222(m, 20216096, 2)
	a = m.M
	if aa != 0 {
		f = aa
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto o
	}
	Fn2144(m, h)
	a = m.M
o:
	z = 0
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		r = z
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		r = z
		goto a
	}
	Fn2144(m, i)
	a = m.M
	r = z
	goto a
h:
	Fn4147(m, 16960581, 569)
	a = m.M
	C = -1
	goto i
B:
	aY = Fn1566(m, b, d)
	a = m.M
	C = aY
	goto i
l:
	Fn4147(m, 16960581, 569)
	a = m.M
	H = -1
	goto m
G:
	a7 = Fn1566(m, b, e)
	a = m.M
	H = a7
	goto m
}
func Fn1618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, B, j, k, as, at, C, D, r, E, F, au, av, G, H, c int32
	var I, aw, d, ax, J, K, L, N, s, O, ay, P, az, aA, aB, aC int32
	var e, Q, l, n, aD, aE, R, b, aF, S, T, U, V, t, W, aG int32
	var X, aH, Y, Z, aa, aI, ab, f, ac, o, i, u, ad, ae, af, ag int32
	var v, ah, w, ai, x, p, y, aj, ak, al, aJ, am, an, ao, aK, z int32
	var A, g, ap, q, aq, ar int32
	if l1 < 1 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h != 0 {
		goto g
	}
f:
	B = 0
	j = *(*int32)(unsafe.Add(a, _consts[13]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	if k == B {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14]))) = as
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15]))) = at + -1
	Fn2197(m, k)
	a = m.M
	d = k
i:
	ax = 0
	J = *(*int32)(unsafe.Add(a, _consts[13]))
	K = *(*int32)(unsafe.Add(a, uint32(J+3836)))
	L = K + 4
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	s = d + -8
	*(*int32)(unsafe.Add(a, uint32(N))) = s
	O = d + -4
	ay = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N | ay&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = ax
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	P = J + 3824
	az = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = az + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	*(*int32)(unsafe.Add(a, uint32(L))) = s
	return d
b:
	return ar
g:
	aA = base.I32_div_u_s(int32(2147483647), l1)
	if h <= aA {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = Fn1132(m, aB)
	a = m.M
	return aC
h:
	C = 20187664
	D = 0
	r = *(*int32)(unsafe.Add(a, _consts[18]))
	E = *(*int32)(unsafe.Add(a, _consts[19]))
	if r&4 == D {
		H = E
		goto k
	}
	F = *(*int32)(unsafe.Add(a, _consts[20]))
	au = *(*int32)(unsafe.Add(a, uint32(F+16)))
	av = *(*int32)(unsafe.Add(a, uint32(F+12)))
	G = au + av
	H = E + G<<2 + (G+3)&-4 + 4
k:
	c = Fn4221(m, H, (int32(uint32(r)>>14)&1+base.B2i32(r&24 != D))<<3)
	a = m.M
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = C
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < I {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = I + 1
l:
	Fn2197(m, c)
	a = m.M
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if aw&4 == 0 {
		goto c
	}
	Fn1893(m, c, C)
	a = m.M
c:
	if c == 0 {
		ar = B
		goto b
	}
	d = c
	goto i
j:
	e = h * l1
	Q = 0
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14])))
	if n == Q {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14]))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15]))) = aE + -1
	Fn2197(m, n)
	a = m.M
	b = n
n:
	aF = 0
	S = *(*int32)(unsafe.Add(a, _consts[13]))
	T = *(*int32)(unsafe.Add(a, uint32(S+3836)))
	U = T + 4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	t = b + -8
	*(*int32)(unsafe.Add(a, uint32(V))) = t
	W = b + -4
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V | aG&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aF
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	X = S + 3824
	aH = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aH + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	*(*int32)(unsafe.Add(a, uint32(U))) = t
	if 536870911 < uint32(e) {
		goto o
	}
	Y = Fn2362(m, e<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = Y
	if Y != 0 {
		goto p
	}
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
d:
	aI = Fn4137(m)
	a = m.M
	f = aI
q:
	if f == 0 {
		return 0
	}
	ac = 12
	o = *(*int32)(unsafe.Add(a, uint32(l0+ac)))
	i = *(*int32)(unsafe.Add(a, uint32(f+ac)))
	if h != 1 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + l1
	if 1073741823 < ae {
		goto t
	}
	af = ae
u:
	*(*int32)(unsafe.Add(a, uint32(u))) = af
s:
	ag = i + e<<2
	if uint32(ag) <= uint32(i) {
		goto a
	}
	v = i
v:
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	ah = v + 4
	if uint32(ah) < uint32(ag) {
		v = ah
		goto v
	}
a:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = e
	ar = f
	goto b
e:
	f = ab
	goto q
m:
	R = Fn4220(m, 20187664)
	a = m.M
	if R == 0 {
		ab = Q
		goto e
	}
	b = R
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = e
	ab = b
	goto e
r:
	w = h << 2
	ai = o + w
	if uint32(ai) <= uint32(o) {
		z = i
		goto w
	}
	x = i
	p = o
x:
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aj {
		am = y
		goto y
	}
	ak = aj + l1
	if 1073741823 < ak {
		goto z
	}
	al = ak
A:
	*(*int32)(unsafe.Add(a, uint32(y))) = al
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	am = aJ
y:
	*(*int32)(unsafe.Add(a, uint32(x))) = am
	an = 4
	ao = p + an
	if uint32(ao) < uint32(ai) {
		x = x + an
		p = ao
		goto x
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f+12)))
	z = aK
w:
	A = e << 2
	if A <= w {
		goto a
	}
	g = w
B:
	ap = A - g
	if g < ap {
		goto C
	}
	q = ap
D:
	if q == 0 {
		goto E
	}
	base.MemoryCopy(m, z+g, z, q)
E:
	aq = q + g
	if aq < A {
		g = aq
		goto B
	}
	goto a
t:
	af = 1342177280
	goto u
z:
	al = 1342177280
	goto A
C:
	q = g
	goto D
}
func Fn1719(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, I, J, K, L, u, aK, h, N, O, aL, P, Q, R, S int32
	var aM, aN, aO, aP, T, i, U, aQ, V, W, X, aR, aS, aT, aU, Y int32
	var l, Z, aa, b, ab, aV, ac, aW, ad, ae, aX, aY, r, aZ, v, a0 int32
	var d, c, af, g, ag, ah, ai, a1, aj, ak, al, am, an, ao, ap, a2 int32
	var a3, a4, n, aq, w, x, ar, as, at, y, au, a5, av, z, A, s int32
	var a6, aw, B, C, ax, ay, az, D, aA, a7, aB, E, F, a8, t, G int32
	var aC, a9, f, j, aD, aE, aF, aG, aH, o, H, ba, bb, aI, aJ, k int32
	var bc, bd, p int32
	_, _ = a4, bb
	if l0 == 20189268 {
		goto q
	}
	q = 0
	e = Fn1719(m, 20189268, l1, l2)
	a = m.M
	if e == q {
		p = q
		goto a
	}
	I = e + 8
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = int32(uint32(J) >> 3)
	L = 1
	if uint32(L) < uint32(K) {
		goto r
	}
	u = L
s:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	h = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, l0, u)
	a = m.M
	if h != 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		p = q
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		p = q
		goto a
	}
	Fn2144(m, e)
	a = m.M
	return 0
a:
	return p
q:
	if l1 != 0 {
		goto u
	}
	if l2 != 0 {
		goto v
	}
	return 20252432
t:
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(h+8))) = aL&3 | J&-8
	P = u << 2
	if P == 0 {
		goto w
	}
	Q = 12
	base.MemoryCopy(m, h+Q, e+Q, P)
w:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R <= 1073741823 {
		goto x
	}
	return h
r:
	u = K
	goto s
x:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		return h
	}
	Fn2144(m, e)
	a = m.M
	return h
u:
	if l2 != 0 {
		goto y
	}
	aO = Fn561(m, l1)
	a = m.M
	return aO
v:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aN, 16791908)
	a = m.M
	return aM
y:
	aP = m.G0
	T = aP - 16
	m.G0 = T
	i = Fn507(m, l2)
	a = m.M
	if i != 0 {
		goto z
	}
	b = -1
e:
	m.G0 = T + 16
	if b != -1 {
		goto A
	}
	ab = 0
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, uint32(aV+88)))
	if ac == ab {
		ad = ab
		goto B
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ad = aW
B:
	if ad != 0 {
		p = 0
		goto a
	}
A:
	if 36 < b {
		goto C
	}
	ae = 0
	if base.B2i32(b != ae)&base.B2i32(b < 2) == ae {
		goto D
	}
C:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aY, 17003082)
	a = m.M
	return aX
z:
	U = Fn1656(m, i)
	a = m.M
	if U != -1 {
		l = U
		goto j
	}
	aQ = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*int32)(unsafe.Add(a, uint32(V+88)))
	if W == aQ {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if X == 0 {
		goto f
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[7]))
	aT = Fn4118(m, X, aS)
	a = m.M
	if aT == aR {
		goto f
	}
	Fn4109(m, V)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aU&3 == 2 {
		goto E
	}
	Y = 2147483647
F:
	l = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		b = l
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		b = l
		goto e
	}
	Fn2144(m, i)
	a = m.M
	b = l
	goto e
f:
	l = -1
	goto j
E:
	Y = -2147483648
	goto F
D:
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if aZ&16 == 0 {
		goto G
	}
	v = 0
	a0 = m.G0
	d = a0 - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	c = Fn3150(m, l1)
	a = m.M
	if c == v {
		n = v
		goto c
	}
	af = Fn3114(m, c, d+8)
	a = m.M
	g = Fn1686(m, af, d+12, b)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ag == 0 {
		goto k
	}
	if g != 0 {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai == 0 {
		an = c
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[3]))
	a4 = Fn4103(m, a3, 16979875, d)
	a = m.M
	n = a2
c:
	m.G0 = d + 16
	return n
G:
	if r == 20152128 {
		goto m
	}
	aq = 20152128
	w = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if w != 0 {
		goto I
	}
	x = r
J:
	if x != aq {
		goto K
	}
	A = 1
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if A != 0 {
		goto L
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if a6&8 == 0 {
		goto M
	}
L:
	if s == 20152128 {
		goto m
	}
	aw = 20152128
	B = *(*int32)(unsafe.Add(a, uint32(s+172)))
	if B != 0 {
		goto N
	}
	C = s
O:
	if C != aw {
		goto P
	}
	F = 1
o:
	if F == 0 {
		goto Q
	}
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	t = a8
R:
	G = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aC = 0
	a9 = m.G0
	f = a9 - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aC
	j = Fn1686(m, t, f+12, b)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aD == aC {
		k = j
		goto b
	}
	if j == 0 {
		goto g
	}
	if aD == t+G {
		k = j
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto g
	}
	Fn2144(m, j)
	a = m.M
g:
	aG = 200
	if G < aG {
		goto S
	}
	aH = aG
T:
	o = Fn740(m, t, aH)
	a = m.M
	if o != 0 {
		goto U
	}
	k = 0
b:
	m.G0 = f + 16
	return k
k:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		n = g
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		n = g
		goto c
	}
	Fn2144(m, c)
	a = m.M
	n = g
	goto c
l:
	Fn2144(m, an)
	a = m.M
	goto d
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ag == af+a1 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto p
	}
	Fn2144(m, c)
	a = m.M
p:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto d
	}
	an = g
	goto l
M:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bd, 16915772)
	a = m.M
	p = bc
	goto a
Q:
	t = l1 + 16
	goto R
h:
	A = z
	goto n
I:
	as = 0
	at = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if at < 1 {
		z = as
		goto h
	}
	y = w + 16
	au = at
V:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a5 == aq {
		goto W
	}
	av = au + -1
	if av == 0 {
		z = as
		goto h
	}
	y = y + 4
	au = av
	goto V
X:
	z = 0
	goto h
K:
	ar = *(*int32)(unsafe.Add(a, uint32(x+128)))
	if ar != 0 {
		x = ar
		goto J
	}
	goto X
W:
	A = 1
	goto n
i:
	F = E
	goto o
N:
	ay = 0
	az = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if az < 1 {
		E = ay
		goto i
	}
	D = B + 16
	aA = az
Y:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a7 == aw {
		goto Z
	}
	aB = aA + -1
	if aB == 0 {
		E = ay
		goto i
	}
	D = D + 4
	aA = aB
	goto Y
aa:
	E = 0
	goto i
P:
	ax = *(*int32)(unsafe.Add(a, uint32(C+128)))
	if ax != 0 {
		C = ax
		goto O
	}
	goto aa
Z:
	F = 1
	goto o
U:
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	H = 0
	ba = *(*int32)(unsafe.Add(a, _consts[3]))
	bb = Fn4103(m, ba, 16979875, f)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		k = H
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		k = H
		goto b
	}
	Fn2144(m, o)
	a = m.M
	k = H
	goto b
S:
	aH = G
	goto T
}
func Fn1806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aA, g, aB, aC, b, A, aD, B, C, p, j, c, f, aE, D int32
	var E, F, G, H, q, aF, I, J, aG, K, L, N, O, r, aH, P int32
	var Q, s, aI, R, S, T, U, t, aJ, V, W, k, aK, X, Y, aL int32
	var Z, aM, e, l, aN, n, aa, u, ab, ac, aO, v, ad, ae, aP, af int32
	var aQ, ag, aR, ah, ai, aj, ak, w, al, am, o, h, an, aS, ao, aT int32
	var ap, i, aU, aq, aV, aW, ar, as, x, at, au, av, aw, ax, y, ay int32
	var az, d int32
	z = 0
	aA = m.G0
	g = aA - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = z
	aB = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if aB == z {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aC != 20225472 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	A = Fn1778(m, b, l1, l2)
	a = m.M
	if A != -1 {
		e = A
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if aD < 1 {
		e = -1
		goto d
	}
	B = 8
	*(*int32)(unsafe.Add(a, uint32(b+B))) = 0
	C = -1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	j = int32(int64(C<<(uint(p)%32)) ^ int64(C))
	c = l2 & j
	if uint32(p) < uint32(B) {
		goto m
	}
	f = b + 20
	if 15 < uint32(p) {
		goto n
	}
	aE = int32(*(*int16)(unsafe.Add(a, uint32(f+c<<1))))
	if aE < 0 {
		I = c
		goto o
	}
	D = l2
	E = c
p:
	F = 5
	G = int32(uint32(D) >> (uint(F) % 32))
	H = 1
	q = (G + E*F + H) & j
	aF = int32(*(*int16)(unsafe.Add(a, uint32(f+q<<(uint(H)%32)))))
	if 0 <= aF {
		D = G
		E = q
		goto p
	}
	I = q
o:
	J = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*uint16)(unsafe.Add(a, uint32(f+I<<1))) = uint16(J)
	k = J
e:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < X {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = X + 1
q:
	*(*int32)(unsafe.Add(a, uint32(int32(int64(b)+int64(int32(1)<<(uint(aK)%32)))+k<<3+20))) = l1
	Y = b + 12
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aL + -1
	Z = b + 16
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aM + 1
	e = k
d:
	if e == -1 {
		goto f
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	n = *(*int32)(unsafe.Add(a, uint32(aN+e<<2+4)))
	if n != 0 {
		goto r
	}
	if l == 0 {
		goto s
	}
	Fn1789(m, l, 0, l0, l1, l3)
	a = m.M
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < aa {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aa + 1
t:
	u = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ab = u + 4
	ac = 2
	*(*int32)(unsafe.Add(a, uint32(ab+e<<(uint(ac)%32)))) = l3
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = 1
	ad = u + v
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(ab+aO<<(uint(ac)%32)+ae))) = uint8(e)
	aP = ae + v
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(aP)
	af = l0 + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aQ + v
u:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	if ak != 0 {
		goto g
	}
	Fn2144(m, l1)
	a = m.M
g:
	w = 0
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < al {
		d = w
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = am
	if am != 0 {
		d = w
		goto a
	}
	Fn2144(m, l3)
	a = m.M
	d = w
a:
	m.G0 = g + 16
	return d
h:
	Fn2144(m, l1)
	a = m.M
	d = az
	goto a
i:
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = aw
	if aw != 0 {
		goto j
	}
	Fn2144(m, l3)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ax {
		d = -1
		goto a
	}
	y = -1
	ay = ax + y
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	if ay != 0 {
		d = y
		goto a
	}
	az = y
	goto h
v:
	if h == l3 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if ap == 0 {
		goto w
	}
	Fn1789(m, ap, 1, l0, l1, l3)
	a = m.M
w:
	i = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	if aU == 0 {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if aq == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aq+o<<2+4))) = l3
b:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto k
	}
	Fn2144(m, h)
	a = m.M
k:
	x = 0
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < at {
		d = x
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	if au == 0 {
		az = x
		goto h
	}
	d = x
	goto a
f:
	an = 0
	aS = Fn1810(m, l0, l2, l1, l3)
	a = m.M
	if aS < an {
		goto i
	}
	ao = l0 + 8
	aT = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aT + 1
	d = an
	goto a
c:
	o = Fn1781(m, l0, l1, l2, g+12)
	a = m.M
	if o == -3 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != 0 {
		goto v
	}
	goto f
m:
	s = b + 20
	aI = int32(*(*int8)(unsafe.Add(a, uint32(s+c))))
	if aI < 0 {
		V = c
		goto z
	}
	R = l2
	S = c
A:
	T = 5
	U = int32(uint32(R) >> (uint(T) % 32))
	t = (U + S*T + 1) & j
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(s+t))))
	if 0 <= aJ {
		R = U
		S = t
		goto A
	}
	V = t
z:
	W = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*uint8)(unsafe.Add(a, uint32(s+V))) = uint8(W)
	k = W
	goto e
n:
	aG = *(*int32)(unsafe.Add(a, uint32(f+c<<2)))
	if aG < 0 {
		P = c
		goto B
	}
	K = l2
	L = c
C:
	N = 5
	O = int32(uint32(K) >> (uint(N) % 32))
	r = (O + L*N + 1) & j
	aH = *(*int32)(unsafe.Add(a, uint32(f+r<<2)))
	if 0 <= aH {
		K = O
		L = r
		goto C
	}
	P = r
B:
	Q = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int32)(unsafe.Add(a, uint32(f+P<<2))) = Q
	k = Q
	goto e
r:
	if l == 0 {
		goto D
	}
	Fn1789(m, l, 1, l0, l1, l3)
	a = m.M
D:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ag {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag + 1
E:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(aR+e<<2+4))) = l3
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto l
	}
	Fn2144(m, n)
	a = m.M
l:
	goto u
x:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	*(*int32)(unsafe.Add(a, uint32(int32(int64(i)+int64(int32(1)<<(uint(aW)%32)))+o*12+28))) = l3
	goto b
y:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	*(*int32)(unsafe.Add(a, uint32(int32(int64(i)+int64(int32(1)<<(uint(aV)%32)))+o<<3+24))) = l3
	goto b
}
func Fn1813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, e, f, G, o, h, i, p, q, r, j, s, H, t, k, l int32
	var I, J, K, u, c, L, N, O, n, v, w, x, y, z, g, A int32
	var B, P, Q, b, R, C, D, E, d int32
	_, _ = J, O
	F = m.G0
	e = F - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if G&32 != 0 {
		goto f
	}
	if f == 20193232 {
		goto g
	}
	o = 20193232
	h = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if h != 0 {
		goto h
	}
	i = f
i:
	if i != o {
		goto j
	}
	l = 1
e:
	if l == 0 {
		goto k
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, I, 16879578)
	a = m.M
	d = -1
a:
	m.G0 = e + 16
	return d
f:
	n = Fn1781(m, l0, l1, l2, e+12)
	a = m.M
	if n == -3 {
		d = -1
		goto a
	}
	v = -1
	if n == v {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w != 0 {
		goto m
	}
l:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	z = y + 88
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = x
	if g == x {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
b:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[22]))
	b = Fn862(m, Q, l1)
	a = m.M
	if b == P {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn4107(m, y, R, b)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
c:
	d = v
	goto a
k:
	J = 0
	K = m.G0
	u = 16
	c = K - u
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 16960634
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2946
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	O = Fn4108(m, L, N, 16879944, c)
	a = m.M
	m.G0 = c + u
	d = -1
	goto a
d:
	l = k
	goto e
h:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if r < 1 {
		k = q
		goto d
	}
	j = h + 16
	s = r
n:
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if H == o {
		goto o
	}
	t = s + -1
	if t == 0 {
		k = q
		goto d
	}
	j = j + 4
	s = t
	goto n
p:
	k = 0
	goto d
j:
	p = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if p != 0 {
		i = p
		goto i
	}
	goto p
o:
	l = 1
	goto e
m:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if E == 0 {
		goto q
	}
	Fn1789(m, E, 2, l0, l1, 0)
	a = m.M
q:
	Fn1815(m, l0, l2, n, w)
	a = m.M
	d = 0
	goto a
}
func Fn2038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, n, o, p, q, c, r, d, s, t, e, f, u, g, v, h int32
	var w, i, x, j, y, z, A, B, C, k, l, D int32
	var E, F, G, H, I int64
	_ = C
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b&1 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if o&1 == 0 {
		goto d
	}
c:
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, p, 16798968)
	a = m.M
	return -1
d:
	if b&32 != 0 {
		q = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, q, 16786173)
		a = m.M
		return -1
	}
	c = l0 + 28
	E = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = E
	r = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = r
	F = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = I
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = d
	if l2&1 == d {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if s != 0 {
		t = *(*int32)(unsafe.Add(a, _consts[23]))
		Fn4116(m, t, 16927081)
		a = m.M
		return -1
	}
e:
	if l2&4 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = 0
f:
	e = b & 10
	f = 56
	if l2&f != f {
		goto g
	}
	if e == 0 {
		u = *(*int32)(unsafe.Add(a, _consts[23]))
		Fn4116(m, u, 16804041)
		a = m.M
		return -1
	}
g:
	g = 88
	if l2&g != g {
		goto h
	}
	if b&12 == 0 {
		v = *(*int32)(unsafe.Add(a, _consts[23]))
		Fn4116(m, v, 16804139)
		a = m.M
		return -1
	}
h:
	h = 152
	if l2&h != h {
		goto i
	}
	if b&14 == 0 {
		w = *(*int32)(unsafe.Add(a, _consts[23]))
		Fn4116(m, w, 16804091)
		a = m.M
		return -1
	}
i:
	i = 280
	if l2&i == i {
		goto j
	}
	if b&16 != 0 {
		x = *(*int32)(unsafe.Add(a, _consts[23]))
		Fn4116(m, x, 16808312)
		a = m.M
		return -1
	}
j:
	j = 24
	if l2&j == j {
		goto a
	}
	if e != 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn4116(m, y, 16804041)
	a = m.M
	return -1
a:
	if l2&8 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if z == 0 {
		goto l
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[23]))
	C = Fn4103(m, B, 16791420, A)
	a = m.M
	return -1
k:
	*(*int32)(unsafe.Add(a, uint32(l1+32))) = 0
	goto a
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
m:
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = l0
	l = l0 + 24
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = D + 1
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l1+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = 1
	goto b
}
func Fn2053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, aN, e, B, aO, R, S, r, T, U, V, W, aP, X, Y, aQ int32
	var Z, aa, aR, ab, aS, aT, C, ac, s, ad, ae, af, ag, aU, ah, ai int32
	var aV, aj, ak, aW, al, aX, aY, D, aZ, i, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, j, a8, t, E, am, an, F, ao, ap, aq, G, H, b, a9 int32
	var f, ba, bb, bc, bd, be, I, bf, k, ar, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, J, bp, as, K, bq, br, bs, bt, bu, L, at, au, bv int32
	var u, bw, bx, by, c, av, aw, bz, v, w, bA, bB, l, bC, ax, x int32
	var ay, az, g, bD, aA, aB, N, O, aC, n, aD, aE, aF, bE, y, z int32
	var bF, bG, o, bH, aG, A, aH, aI, h, bI, aJ, aK, P, Q, aL, p int32
	var aM, bJ, bK, bL, d int32
	_, _, _, _, _, _ = bl, br, bC, bD, bH, bI
	q = 0
	aN = m.G0
	e = aN - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	B = 2147483647
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	if uint32(l2+-1) < 3 {
		goto t
	}
	aO = Fn4245(m, 16785308, l2, 1, 3)
	a = m.M
	if aO == 0 {
		d = q
		goto a
	}
t:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		i = B
		goto f
	}
	S = 4
	r = *(*int32)(unsafe.Add(a, uint32(l1+S)))
	T = e + 12
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(r+S)))
	if V != 20189268 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if 15 < uint32(W) {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r+12)))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aP * (X - W&3)
	C = X
h:
	if C == 0 {
		d = q
		goto a
	}
	if l2 == 2 {
		i = B
		goto f
	}
	ac = 8
	s = *(*int32)(unsafe.Add(a, uint32(l1+ac)))
	ad = e + ac
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if af != 20189268 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if 15 < uint32(ag) {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s+12)))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aU * (ah - ag&3)
	D = ah
j:
	if D == 0 {
		d = q
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = aZ
f:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if a0&1 != 0 {
		goto u
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+8))))
	if a2&1 == 0 {
		goto v
	}
u:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, a4, 16798968)
	a = m.M
	d = a3
a:
	m.G0 = e + 16
	return d
g:
	Y = *(*int32)(unsafe.Add(a, uint32(V+48)))
	if Y == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Y+132)))
	if aQ == 0 {
		goto k
	}
	Z = Fn505(m, r, 0)
	a = m.M
	if Z != -1 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(U+88)))
	if aa == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if aR != 0 {
		ab = 0
		goto w
	}
l:
	*(*int32)(unsafe.Add(a, uint32(T))) = Z
	ab = 1
w:
	C = ab
	goto h
k:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, U, aT, 16943332)
	a = m.M
	C = aS
	goto h
i:
	ai = *(*int32)(unsafe.Add(a, uint32(af+48)))
	if ai == 0 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ai+132)))
	if aV == 0 {
		goto m
	}
	aj = Fn505(m, s, 0)
	a = m.M
	if aj != -1 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(ae+88)))
	if ak == 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if aW != 0 {
		al = 0
		goto x
	}
n:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aj
	al = 1
x:
	D = al
	goto j
m:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, ae, aY, 16943332)
	a = m.M
	D = aX
	goto j
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	switch a5 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, bL, 16948774)
	a = m.M
	d = bK
	goto a
z:
	j = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	t = *(*int32)(unsafe.Add(a, uint32(a8)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = t + E
	if j < am {
		goto A
	}
	an = j
B:
	if E < 0 {
		goto C
	}
	F = E
D:
	ao = t + i
	ap = 0
	if ap < ao {
		goto E
	}
	aq = ap
F:
	if i < 0 {
		goto G
	}
	G = i
H:
	if G < t {
		goto I
	}
	H = t
J:
	if H <= F {
		goto o
	}
	b = F
K:
	a9 = m.G0
	f = a9 - 32
	m.G0 = f
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if ba&1 != 0 {
		goto L
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+8))))
	if bc&1 == 0 {
		goto M
	}
L:
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, be, 16798968)
	a = m.M
	c = bd
b:
	m.G0 = f + 32
	if c == 0 {
		d = j
		goto a
	}
	if c != R {
		goto N
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto p
	}
	Fn2144(m, c)
	a = m.M
p:
	if 1029 < uint32(b+5) {
		goto O
	}
	n = b<<4 + 20252432
c:
	d = n
	goto a
y:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, a7, 16782555)
	a = m.M
	d = a6
	goto a
o:
	bJ = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bJ, 16943640)
	a = m.M
	d = j
	goto a
A:
	an = am
	goto B
C:
	F = an
	goto D
E:
	aq = ao
	goto F
G:
	G = aq
	goto H
I:
	H = G
	goto J
M:
	I = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	k = I + base.B2i32(bf == 64)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ar == 0 {
		goto e
	}
	if ar != 90 {
		goto P
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if bg == 0 {
		goto q
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if bh != 0 {
		goto e
	}
q:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	switch bm {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, by, 16948908)
	a = m.M
	c = bx
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = I
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[24]))
	bl = Fn4103(m, bk, 16858485, f+16)
	a = m.M
	c = bj
	goto b
P:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if bi == 0 {
		goto q
	}
	goto e
R:
	J = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	as = *(*int32)(unsafe.Add(a, uint32(bp)))
	K = b>>31&as + b
	if K < J {
		goto S
	}
	if K < as {
		goto T
	}
S:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	bq = *(*int32)(unsafe.Add(a, _consts[25]))
	br = Fn4103(m, bq, 16957047, f)
	a = m.M
	c = J
	goto b
Q:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bo, 16782586)
	a = m.M
	c = bn
	goto b
T:
	bs = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	L = bs + bu*K
	at = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if at == 0 {
		u = L
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au < 0 {
		u = L
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	u = bv + au
r:
	if u == 0 {
		c = J
		goto b
	}
	bw = Fn2009(m, l0, u, k)
	a = m.M
	c = bw
	goto b
N:
	aD = Fn2162(m, c, R, 2)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto s
	}
	Fn2144(m, c)
	a = m.M
s:
	if aD < 1 {
		goto U
	}
	if 1029 < uint32(b+5) {
		goto V
	}
	p = b<<4 + 20252432
d:
	d = p
	goto a
O:
	if 2147483646 < uint32(b+1073741823) {
		goto W
	}
	bz = 0
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[26])))
	if w == bz {
		goto X
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[26]))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[27]))) = bB + -1
	Fn2197(m, w)
	a = m.M
	x = w
Y:
	ay = b >> 31
	*(*int32)(unsafe.Add(a, uint32(x+12))) = b ^ ay - ay
	az = 8
	*(*int32)(unsafe.Add(a, uint32(x+az))) = int32(uint32(b)>>30)&2 | az
	n = x
	goto c
W:
	g = Fn2372(m, 20)
	a = m.M
	if g != 0 {
		goto Z
	}
	bD = Fn4137(m)
	a = m.M
	n = 0
	goto c
X:
	l = Fn2372(m, 16)
	a = m.M
	if l == 0 {
		bC = Fn4137(m)
		a = m.M
		n = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 20189268
	ax = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < ax {
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = ax + 1
aa:
	Fn2197(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 1
	x = l
	goto Y
Z:
	aA = b >> 31
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	aB = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < aB {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = aB + 1
ab:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = int32(uint32(b)>>30)&2 | 16
	N = g + 12
	O = b ^ aA - aA
ac:
	*(*int32)(unsafe.Add(a, uint32(N))) = O & 1073741823
	aC = int32(uint32(O) >> 30)
	if aC != 0 {
		N = N + 4
		O = aC
		goto ac
	}
	n = g
	goto c
U:
	if aD != 0 {
		d = j
		goto a
	}
	aM = b + 1
	if H != aM {
		b = aM
		goto K
	}
	goto o
V:
	if 2147483646 < uint32(b+1073741823) {
		goto ad
	}
	bE = 0
	y = *(*int32)(unsafe.Add(a, _consts[13]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[26])))
	if z == bE {
		goto ae
	}
	bF = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[26]))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[27]))) = bG + -1
	Fn2197(m, z)
	a = m.M
	A = z
af:
	aH = b >> 31
	*(*int32)(unsafe.Add(a, uint32(A+12))) = b ^ aH - aH
	aI = 8
	*(*int32)(unsafe.Add(a, uint32(A+aI))) = int32(uint32(b)>>30)&2 | aI
	p = A
	goto d
ad:
	h = Fn2372(m, 20)
	a = m.M
	if h != 0 {
		goto ag
	}
	bI = Fn4137(m)
	a = m.M
	p = 0
	goto d
ae:
	o = Fn2372(m, 16)
	a = m.M
	if o == 0 {
		bH = Fn4137(m)
		a = m.M
		p = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 20189268
	aG = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = aG + 1
ah:
	Fn2197(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 1
	A = o
	goto af
ag:
	aJ = b >> 31
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20189268
	aK = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = aK + 1
ai:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = int32(uint32(b)>>30)&2 | 16
	P = h + 12
	Q = b ^ aJ - aJ
aj:
	*(*int32)(unsafe.Add(a, uint32(P))) = Q & 1073741823
	aL = int32(uint32(Q) >> 30)
	if aL != 0 {
		P = P + 4
		Q = aL
		goto aj
	}
	p = h
	goto d
}
func Fn2144(m *base.Module, l0 int32) {
	a := m.M
	var e, f, G, j, H, d, I, k, l, J, g, n, K, o, h, L int32
	var p, N, q, O, r, P, i, s, Q, t, R, S, u, v, b, c int32
	var w, x, T, U, y, z, A, B, C, V, D, W, E, X, Y, F int32
	_, _ = S, Y
	e = m.G0
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(f+84)))
	j = G & 16384
	H = *(*int32)(unsafe.Add(a, uint32(f+24)))
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(d+788)))
	k = (e - I) >> 13
	if 1 < k {
		goto b
	}
	if j == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f+164)))
	if l == 0 {
		goto c
	}
	J = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if J != 0 {
		goto c
	}
	i = 0
d:
	s = d + 116
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = l0
	*(*int32)(unsafe.Add(a, uint32(l0+-8))) = i | Q
	m.G0 = e
	return
b:
	t = *(*int32)(unsafe.Add(a, _consts[29]))
	if t == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, _consts[30]))
	S = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, R)
	a = m.M
e:
	m.T0[H].(func(*base.Module, int32))(m, l0)
	a = m.M
	if k < 4 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+116)))
	if u == 0 {
		goto a
	}
	if j == 0 {
		goto a
	}
	v = d + 116
	b = u
f:
	c = b + -8
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	*(*int32)(unsafe.Add(a, uint32(v))) = w & -2
	T = *(*int32)(unsafe.Add(a, uint32(b+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T+24)))
	if w&1 == x {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, _consts[13]))
	z = *(*int32)(unsafe.Add(a, uint32(y+3836)))
	A = z + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	C = b + -4
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B | V&3
	D = y + 3824
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(A))) = c
g:
	E = *(*int32)(unsafe.Add(a, _consts[29]))
	if E == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, _consts[30]))
	Y = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, X)
	a = m.M
h:
	m.T0[U].(func(*base.Module, int32))(m, b)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if F != 0 {
		b = F
		goto f
	}
a:
	m.G0 = e
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0+-8)))
	if g == 0 {
		i = 0
		goto d
	}
	n = g + 4
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	o = -4
	h = l0 + o
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	p = L & o
	*(*int32)(unsafe.Add(a, uint32(n))) = K&3 | p
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	N = *(*int32)(unsafe.Add(a, _consts[13]))
	q = N + 3824
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = O + -1
	r = 1
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P & r
	i = r
	goto d
}
func Fn2157(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, b, P, g, n, Q, R, d, o, c, k, p, q, r, s, t int32
	var u, v, l, w, x, y, f, z, A, B, C, D, S, h, E, T int32
	var U, F, G, V, i, H, W, X, I, e, J, K, L, N, j int32
	O = m.G0
	b = O - 32
	m.G0 = b
	P = Fn2158(m, l0, 20280564, b+28)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g != 0 {
		goto i
	}
	n = 0
	if P < n {
		j = n
		goto a
	}
	Q = Fn2152(m, l0)
	a = m.M
	j = Q
a:
	m.G0 = b + 32
	return j
i:
	R = Fn2158(m, l0, 20279936, b+24)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d == 0 {
		goto f
	}
	if d == 20198636 {
		goto f
	}
	o = 20285136
	if d == o {
		goto d
	}
	c = Fn2159(m, d, o, 3)
	a = m.M
	if c != 0 {
		goto j
	}
	e = 0
c:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto g
	}
	Fn2144(m, g)
	a = m.M
g:
	if d == 0 {
		j = e
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		j = e
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		j = e
		goto a
	}
	Fn2144(m, d)
	a = m.M
	j = e
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	V = m.G0
	i = V - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	H = i + 12
	Fn2994(m, H)
	a = m.M
	W = Fn3065(m, H, 17040151, b)
	a = m.M
	if -1 < W {
		goto k
	}
	Fn2998(m, i+12)
	a = m.M
	I = 0
l:
	m.G0 = i + 48
	e = I
	goto c
f:
	G = 0
	if R < G {
		e = G
		goto c
	}
	goto d
j:
	k = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if k != 20150792 {
		goto m
	}
	C = base.B2i32(c == 20150616)
n:
	if C == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	D = b + 16
	S = m.G0
	h = S - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	E = h + 12
	Fn2994(m, E)
	a = m.M
	T = Fn3065(m, E, 17040148, D)
	a = m.M
	if -1 < T {
		goto o
	}
	Fn2998(m, h+12)
	a = m.M
	F = 0
p:
	m.G0 = h + 48
	e = F
	goto c
m:
	if c != 20150616 {
		goto q
	}
	f = 1
b:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
h:
	B = 0
	if f < B {
		e = B
		goto c
	}
	C = f
	goto n
q:
	p = 0
	if c == 20150632 {
		f = p
		goto b
	}
	if c == 20198636 {
		f = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if q == 0 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(q+36)))
	if r != 0 {
		l = r
		goto e
	}
r:
	s = *(*int32)(unsafe.Add(a, uint32(k+56)))
	if s == 0 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		l = t
		goto e
	}
s:
	u = *(*int32)(unsafe.Add(a, uint32(k+52)))
	if u != 0 {
		goto t
	}
	f = 1
	goto b
e:
	w = m.T0[l].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = 1
	if w < x {
		goto u
	}
	y = x
v:
	f = y
	goto b
t:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == 0 {
		f = 1
		goto b
	}
	l = v
	goto e
u:
	y = w
	goto v
o:
	U = Fn3011(m, h+12)
	a = m.M
	F = U
	goto p
k:
	X = Fn3011(m, i+12)
	a = m.M
	I = X
	goto l
}
func Fn2259(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, b, Y, Z, aa, ab, ac, ad, j, ae, af, g, ag, t, u, v int32
	var ah, ai, aj, ak, w, d, al, am, an, x, ao, y, z, e, k, ap int32
	var l, A, B, n, f, o, C, D, p, E, F, G, H, q, I, c int32
	var J, K, h, aq, L, N, r, O, ar int32
	var P, Q, R, as, at, au, av, aw, S, T, s, U, V, W, i int64
	_, _, _, _ = Z, aj, al, ao
	X = m.G0
	b = X - 16
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, _consts[31]))
	if Y != 0 {
		goto d
	}
	Fn2216(m, 20205644)
	a = m.M
d:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[32]))
	ab = *(*int32)(unsafe.Add(a, _consts[33]))
	if ab != 0 {
		goto e
	}
	Fn2216(m, 20205824)
	a = m.M
e:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[34]))
	j = ad * aa
	if j < ac {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if j == 0 {
		goto f
	}
	if (ae^-1)&1 == 0 {
		goto g
	}
f:
	Fn2261(m, l0, l1, l2)
	a = m.M
a:
	m.G0 = b + 16
	return
g:
	af = m.G0
	g = af - 16
	m.G0 = g
	ag = *(*int32)(unsafe.Add(a, _consts[36]))
	t = Fn12342(m, ag, 1, g+8)
	a = m.M
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = t
	v = -1
i:
	m.G0 = g + 16
	if v != 0 {
		goto j
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = base.I32_div_s(ah, int32(1000000))
	S = at*1000 + base.I64_extend_i32_s(ai)
k:
	x = l0 + 80
	T = S + base.I64_extend_i32_u(j)
	s = *(*int64)(unsafe.Add(a, uint32(x)))
	if s == 0 {
		goto l
	}
	U = s
m:
	*(*int64)(unsafe.Add(a, uint32(x))) = U
	if s != 0 {
		goto n
	}
	ao = 0
	V = *(*int64)(unsafe.Add(a, _consts[39]))
	if V == 0 {
		goto o
	}
	W = V
p:
	*(*int64)(unsafe.Add(a, _consts[39])) = W
n:
	y = int32(uint32(l1) >> 5)
	z = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	e = l1 & 31
	if 32 < uint32(e+l2) {
		goto q
	}
	if uint32(l2) <= 31 {
		goto r
	}
	r = -1
b:
	O = z + y<<2
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ar | r
	goto a
j:
	aj = 0
	ak = m.G0
	w = 16
	d = ak - w
	m.G0 = d
	al = Fn12324(m, 20130272, d)
	a = m.M
	au = *(*int64)(unsafe.Add(a, _consts[37]))
	av = *(*int64)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, _consts[38]))
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + w
	aw = base.I64_div_s(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(av-au), float64(1e+09)), base.F64_convert_i32_s(am)), base.F64_convert_i32_s(an))), int64(1000000))
	S = aw
	goto k
h:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	P = *(*int64)(unsafe.Add(a, uint32(g)+8))
	Q = 1000000000
	R = base.I64_div_u_s(P, Q)
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	as = P - R*Q
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(as)
	v = u
	goto i
l:
	U = T
	goto m
o:
	W = T
	goto p
s:
	N = -1
	r = int32(int64(N<<(uint(l2)%32))^int64(N)) << (uint(e) % 32)
	goto b
q:
	k = z + y<<2
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	l = -1
	A = 32 - e
	if e != 0 {
		goto t
	}
	B = l
u:
	*(*int32)(unsafe.Add(a, uint32(k))) = ap | B
	n = k + 4
	f = l2 - A
	o = int32(uint32(f) >> 5)
	if o == 0 {
		h = n
		goto c
	}
	C = o & 7
	if C == 0 {
		H = o
		q = n
		goto v
	}
	D = C
	p = n
w:
	E = -1
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	F = p + 4
	G = D + E
	if G != 0 {
		D = G
		p = F
		goto w
	}
	H = int32(uint32(f)>>5) & 134217720
	q = F
v:
	if uint32(f) < 256 {
		h = q
		goto c
	}
	I = H
	c = q
x:
	i = -1
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	*(*int64)(unsafe.Add(a, uint32(c+8))) = i
	*(*int64)(unsafe.Add(a, uint32(c+16))) = i
	*(*int64)(unsafe.Add(a, uint32(c+24))) = i
	J = c + 32
	K = I + -8
	if K != 0 {
		I = K
		c = J
		goto x
	}
	h = J
c:
	if f&31 == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	L = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq | int32(int64(L<<(uint(f)%32))^int64(L))
	goto a
r:
	if l2 != 0 {
		goto s
	}
	r = 0
	goto b
t:
	B = int32(int64(l<<(uint(A)%32))^int64(l)) << (uint(e) % 32)
	goto u
}
func Fn2451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, ad, b, ae, q, H, af, ag, ah, ai, aj, r, v, ak, I, al int32
	var am, w, an, ao, ap, aq, l, ar, s, J, K, h, i, as, at, L int32
	var au, av, aw, ax, ay, az, N, O, x, P, Q, R, y, z, aA, aB int32
	var S, T, n, A, aC, g, B, aD, U, aE, aF, aG, V, aH, aI, aJ int32
	var t, W, X, c, d, Y, C, D, u, o, E, Z, aa, j, f, F int32
	var aK, ab, aL, aM, aN, ac, aO, aP, aQ, p, k int32
	var aR, aS, aT, aU, aV, aW, aX, aY, e int64
	_ = aj
	G = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	if l2 == G {
		goto j
	}
	ae = m.G0
	q = ae - 16
	m.G0 = q
	H = 1
	if l2 == 0 {
		r = H
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if af == 20190240 {
		goto l
	}
	Fn4147(m, 16961155, 2949)
	a = m.M
	r = 0
e:
	m.G0 = q + 16
	if r != 0 {
		goto j
	}
	k = -1
a:
	m.G0 = b + 80
	return k
j:
	v = 4
	ak = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	I = 12
	al = *(*int32)(unsafe.Add(a, uint32(ak+I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + I
	am = m.G0
	w = am - 16
	m.G0 = w
	an = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if ao&v != 0 {
		goto m
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aq, 16924280)
	a = m.M
	n = ap
b:
	m.G0 = w + 16
	if n != 0 {
		goto n
	}
	k = -1
	goto a
l:
	ag = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if ag == 0 {
		r = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 16797689
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = Fn4103(m, ai, 16806929, q)
	a = m.M
	r = ah
	goto e
n:
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aC != 1 {
		goto o
	}
	if A != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = -1
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		goto p
	}
	k = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b
	l = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ar = Fn4245(m, al, l, 0, 1)
	a = m.M
	if ar == 0 {
		n = 0
		goto b
	}
	s = 1
	if l < s {
		n = s
		goto b
	}
	J = l & 3
	if uint32(l) < 4 {
		P = 0
		Q = b
		goto q
	}
	K = 0
	h = l1 + 28
	i = b
r:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	at = *(*int32)(unsafe.Add(a, uint32(h+-12)))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	L = 4
	au = *(*int32)(unsafe.Add(a, uint32(i+L)))
	av = *(*int32)(unsafe.Add(a, uint32(h+-8)))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(i+12)))
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	N = 16
	O = i + N
	x = K + L
	if l&2147483644 != x {
		K = x
		h = h + N
		i = O
		goto r
	}
	if J == 0 {
		n = s
		goto b
	}
	P = x
	Q = O
q:
	R = J
	y = P<<2 + l1 + 16
	z = Q
s:
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	S = 4
	T = R + -1
	if T != 0 {
		R = T
		y = y + S
		z = z + S
		goto s
	}
	n = s
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = -1
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto t
	}
	k = 0
	goto a
k:
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	X = l0 + 20
	c = *(*int32)(unsafe.Add(a, uint32(X)))
	d = l0 + 32
	if c != d {
		Y = c
		goto u
	}
	if A < 1 {
		C = c
		goto v
	}
	aR = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	Y = b + 16
u:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = e
	*(*int32)(unsafe.Add(a, uint32(X))) = d
	C = Y
v:
	if W < 1 {
		goto w
	}
	D = C
	u = W
x:
	o = *(*int32)(unsafe.Add(a, uint32(D)))
	if o == 0 {
		j = u
		goto c
	}
	if o == 20214372 {
		j = u
		goto c
	}
	E = u + -1
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		j = E
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		j = E
		goto c
	}
	Fn2144(m, o)
	a = m.M
	j = E
c:
	if 0 < j {
		D = D + 8
		u = j
		goto x
	}
w:
	if c == d {
		goto f
	}
	Fn2365(m, C)
	a = m.M
	goto f
o:
	if A == 0 {
		goto f
	}
	goto k
p:
	B = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if B == 20213584 {
		goto g
	}
	if B == 20214160 {
		goto g
	}
	aD = Fn2627(m, B, 20213584)
	a = m.M
	if aD != 0 {
		goto g
	}
	U = g + 4
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	aF = Fn2627(m, aE, 20214160)
	a = m.M
	if aF == 0 {
		goto y
	}
g:
	aG = Fn2476(m, l0, g)
	a = m.M
	t = aG
h:
	k = t
	goto a
y:
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == 20190240 {
		aH = Fn2477(m, l0, g)
		a = m.M
		t = aH
		goto h
	}
	if V == 20193232 {
		aI = Fn2477(m, l0, g)
		a = m.M
		t = aI
		goto h
	}
	aJ = Fn2478(m, l0, g)
	a = m.M
	t = aJ
	goto h
t:
	F = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if F == 20213584 {
		goto i
	}
	if F == 20214160 {
		goto i
	}
	aK = Fn2627(m, F, 20213584)
	a = m.M
	if aK != 0 {
		goto i
	}
	ab = f + 4
	aL = *(*int32)(unsafe.Add(a, uint32(ab)))
	aM = Fn2627(m, aL, 20214160)
	a = m.M
	if aM == 0 {
		goto z
	}
i:
	if l0 != f {
		goto A
	}
	p = 0
d:
	k = p
	goto a
z:
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac != 20190240 {
		goto B
	}
	aO = Fn2477(m, l0, f)
	a = m.M
	p = aO
	goto d
A:
	aN = Fn2476(m, l0, f)
	a = m.M
	p = aN
	goto d
B:
	if ac == 20193232 {
		aP = Fn2477(m, l0, f)
		a = m.M
		p = aP
		goto d
	}
	aQ = Fn2478(m, l0, f)
	a = m.M
	p = aQ
	goto d
}
func Fn2759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aJ, f, J, h, b, K, aK, n, aL, p, q, aM, aN, L, i, N int32
	var s, O, P, Q, r, aO, aP, t, R, S, T, U, V, W, u, X int32
	var aQ, Y, aR, v, Z, aa, aS, d, aT, aU, ab, aV, ac, w, aW, aX int32
	var l, ad, ae, aY, aZ, af, x, ag, y, a0, ah, ai, a1, a2, a3, aj int32
	var a4, a5, a6, z, ak, al, am, an, a7, a8, a9, ao, A, ap, aq, ba int32
	var B, ar, bb, C, bc, g, j, bd, be, bf, as, D, at, au, bg, av int32
	var aw, E, F, bh, bi, k, G, bj, ax, ay, bk, H, az, aA, c, aB int32
	var I, aC, bl, bm, aD, aE, o, aF, aG, aH, aI, e int32
	aJ = m.G0
	f = aJ - 16
	m.G0 = f
	J = Fn2712(m, l0, f+12)
	a = m.M
	if J < 1 {
		e = J
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	b = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if b == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	K = 3
	aK = m.G0
	n = aK - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	aL = 0
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40])))
	if q == aL {
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40]))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[41]))) = aN + -1
	Fn2197(m, q)
	a = m.M
	i = q
p:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	N = K
	s = i + 16
	O = 0
q:
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = P + 4
	Q = 1
	r = *(*int32)(unsafe.Add(a, uint32(P)))
	if O&Q != 0 {
		t = Q
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+85))))
	t = int32(uint32(aP&64) >> 6)
r:
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
s:
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	S = N + -1
	if S != 0 {
		N = S
		s = s + 4
		O = t
		goto q
	}
	if t == 0 {
		v = i
		goto f
	}
	T = *(*int32)(unsafe.Add(a, _consts[13]))
	U = *(*int32)(unsafe.Add(a, uint32(T+3836)))
	V = U + 4
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	u = i + -8
	*(*int32)(unsafe.Add(a, uint32(W))) = u
	X = i + -4
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W | aQ&3
	Y = T + 3824
	aR = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aR + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = U
	*(*int32)(unsafe.Add(a, uint32(V))) = u
	v = i
f:
	m.G0 = n + 16
	d = v
t:
	if d == 0 {
		goto u
	}
	if d == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+84)))
	if aU&33554432 == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
v:
	aV = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ac = l1 + 8
	w = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aV <= w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = w + 1
	aW = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(aW+w<<2))) = d
	l = 0
h:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto i
	}
	Fn2144(m, d)
	a = m.M
i:
	if -1 < l {
		goto x
	}
u:
	if b == 0 {
		goto c
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if aY&2 == 0 {
		goto c
	}
	aZ = Fn4217(m, b)
	a = m.M
	if aZ == 0 {
		goto j
	}
	af = b + -8
	x = *(*int32)(unsafe.Add(a, uint32(af)))
	if x == 0 {
		goto j
	}
	ag = -4
	y = b + ag
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	ah = a0 & ag
	*(*int32)(unsafe.Add(a, uint32(ah))) = x
	ai = x + 4
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a1&3 | ah
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = a2
	a3 = *(*int32)(unsafe.Add(a, _consts[13]))
	aj = a3 + 3824
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a4 + -1
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a5 & 1
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1342177280
c:
	*(*int32)(unsafe.Add(a, uint32(l0+172))) = b
	z = -1
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		e = z
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al == 0 {
		aH = z
		aI = h
		goto k
	}
	e = z
a:
	m.G0 = f + 16
	return e
n:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z + 1
y:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
z:
	aS = Fn2574(m, l0, h)
	a = m.M
	d = aS
	goto t
A:
	v = 0
	goto f
o:
	L = Fn4222(m, 20216096, K)
	a = m.M
	if L != 0 {
		i = L
		goto p
	}
	goto A
k:
	Fn2144(m, aI)
	a = m.M
	e = aH
	goto a
x:
	if b == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
d:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if a7&2 == 0 {
		goto B
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[13]))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	ao = a9 + -1
	A = a8 + ao*28
	ap = A + 91548
	if 10 < uint32(ao) {
		goto C
	}
	aq = A + 97240
D:
	ba = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[42])))
	if ba == l0 {
		goto E
	}
	B = aq
F:
	if B == 0 {
		e = l
		goto a
	}
	ar = B + 20
G:
	bb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bb == 0 {
		e = l
		goto a
	}
	C = 0
	bc = m.G0
	g = bc - 16
	m.G0 = g
	j = Fn1558(m, C)
	a = m.M
	if j == C {
		c = C
		goto b
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if bd&2 == 0 {
		goto H
	}
	be = *(*int32)(unsafe.Add(a, _consts[13]))
	bf = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	as = bf + -1
	D = be + as*28
	at = D + 91548
	if 10 < uint32(as) {
		goto I
	}
	au = D + 97240
J:
	bg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[42])))
	if bg == l0 {
		goto K
	}
	av = au
L:
	aw = av + 20
M:
	E = *(*int32)(unsafe.Add(a, uint32(aw)))
	if E != 0 {
		goto N
	}
	c = j
b:
	m.G0 = g + 16
	if c != 0 {
		goto O
	}
	e = -1
	goto a
g:
	Fn4147(m, 16960581, 569)
	a = m.M
	l = -1
	goto h
w:
	aX = Fn1566(m, l1, d)
	a = m.M
	l = aX
	goto h
B:
	ar = l0 + 180
	goto G
C:
	aq = ap
	goto D
E:
	B = ap
	goto F
O:
	aB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aB < 1 {
		o = l
		goto e
	}
	I = 0
	aC = aB
P:
	bl = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+I)))
	aD = Fn2759(m, bm, l1)
	a = m.M
	if aD <= -1 {
		goto Q
	}
	aE = aC + -1
	if aE == 0 {
		o = aD
		goto e
	}
	I = I + 4
	aC = aE
	goto P
H:
	aw = l0 + 180
	goto M
I:
	au = at
	goto J
K:
	av = at
	goto L
N:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	bh = Fn1786(m, E, g+12, F, g+8)
	a = m.M
	if bh == F {
		goto R
	}
S:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	k = *(*int32)(unsafe.Add(a, uint32(bi+8)))
	if k == 20198636 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if G < 1 {
		goto l
	}
	if 1073741823 < uint32(G) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
T:
	bj = Fn1567(m, j, k)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto m
	}
	Fn2144(m, k)
	a = m.M
m:
	if bj < 0 {
		goto U
	}
l:
	bk = Fn1786(m, E, g+12, 0, g+8)
	a = m.M
	if bk != 0 {
		goto S
	}
R:
	c = j
	goto b
U:
	H = 0
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		c = H
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		c = H
		goto b
	}
	Fn2144(m, j)
	a = m.M
	c = H
	goto b
e:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		e = o
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		e = o
		goto a
	}
	aH = o
	aI = c
	goto k
Q:
	o = -1
	goto e
}
func Fn3041(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cz, cA, cB, H, aB, aC, aD, aE, aF, q, aG, V, aH, aI, aJ, W int32
	var I, Q, R, S, r, cC, cD, cE, d, cF, aK, aL, cG, cH, X, cI int32
	var cJ, cK, cL, b, n, aM, c, i, o, aN, cM, aO, aP, j, k, s int32
	var p, aQ, cN, aR, aS, aT, cO, aU, cP, aV, aW, aX, cQ, Y, aY, J int32
	var aZ, a0, t, u, cR, a1, cS, a2, cT, cU, a3, Z, aa, v, a4, a5 int32
	var ab, ac, a6, cV, a7, a8, a9, ba, bb, e, f, cW, bc, cX, bd, cY int32
	var be, cZ, bf, c0, c1, c2, c3, bg, bh, c4, bi, bj, bk, c5, ad, bl int32
	var K, bm, bn, w, x, c6, bo, c7, c8, c9, bp, ae, af, y, bq, br int32
	var ag, ah, bs, da, bt, bu, bv, bw, bx, g, h, db, by, dc, bz, dd int32
	var de, df, dg, dh, di, bA, bB, dj, bC, bD, bE, dk, bF, bG, bH, L int32
	var bI, bJ, z, A, dl, bK, dm, bL, dn, do, bM, ai, bN, aj, ak, al int32
	var dp, bO, bP, dq, bQ, bR, dr, bS, bT, bU, N, bV, bW, B, C, ds int32
	var bX, dt, bY, du, dv, bZ, am, b0, an, ao, ap, dw, b1, b2, dx, b3 int32
	var b4, dy, b5, b6, b7, O, b8, b9, D, E, dz, ca, dA, dB, dC, cb int32
	var aq, cc, ar, as, at, dD, cd, ce, dE, cf, cg, ch, dF, ci, cj, ck int32
	var P, cl, cm, F, G, dG, cn, dH, co, dI, dJ, cp, au, cq, av, aw int32
	var ax, dK, cr, cs, ct, T, cu, dL, dM, dN, cv, ay, dO, cw, cx, dP int32
	var dQ, l, dR, dS, az, cy, dT, U, dU, dV, aA int32
	_, _, _, _ = cO, dN, dQ, dS
	cz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if cz != 20225472 {
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cA != 1 {
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cB != -1 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if H&3 == 0 {
		goto m
	}
c:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aB&64 != 0 {
		q = 127
		goto n
	}
	aC = 2
	aD = int32(uint32(aB)>>(uint(aC)%32)) & 7
	if aD == aC {
		goto o
	}
	aE = 1114111
p:
	if aD == 1 {
		goto q
	}
	aF = aE
r:
	q = aF
n:
	if l1 != 0 {
		goto s
	}
	b = 20275416
b:
	if b != 0 {
		goto t
	}
	return 0
d:
	return aA
m:
	if H&64 != 0 {
		goto u
	}
	T = 28
v:
	cu = int32(uint32(H)>>2) & 7
	dL = base.I32_div_u_s(T^2147483647, cu)
	if l1 < dL {
		goto w
	}
	dM = *(*int32)(unsafe.Add(a, _consts[0]))
	dN = Fn1132(m, dM)
	a = m.M
	return 0
o:
	aE = 65535
	goto p
q:
	aF = 255
	goto r
t:
	n = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < aM {
		goto x
	}
	c = aM
y:
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	o = i & 32
	if o == 0 {
		goto z
	}
	if i&64 != 0 {
		goto A
	}
	aN = 28
B:
	aO = l0 + aN
C:
	aP = 7
	j = int32(uint32(i)>>2) & aP
	k = *(*int32)(unsafe.Add(a, uint32(b+16)))
	s = int32(uint32(k)>>2) & aP
	p = k & 32
	if p == 0 {
		goto D
	}
	if k&64 != 0 {
		goto E
	}
	aQ = 28
F:
	aR = b + aQ
G:
	if j != s {
		goto H
	}
	aS = j * c
	if aS == 0 {
		goto g
	}
	aT = j * n
	base.MemoryCopy(m, aR+aT, aO+aT, aS)
g:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cs {
		aA = b
		goto d
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ct
	if ct != 0 {
		aA = b
		goto d
	}
	Fn2144(m, l0)
	a = m.M
	return b
s:
	if 128 <= uint32(q) {
		goto I
	}
	aG = 1
	I = 20
	Q = aG
	R = 0
	S = 64
	r = aG
e:
	if -1 < l1 {
		goto J
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cD, 16786371)
	a = m.M
	b = cC
	goto b
K:
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cL, 16786321)
	a = m.M
	b = cK
	goto b
I:
	V = 28
	if !(256 <= uint32(q)) {
		aH = 1
		aI = 0
		I = V
		Q = aH
		R = aI
		S = aI
		r = aH
		goto e
	}
	if !(65536 <= uint32(q)) {
		aJ = 0
		I = V
		Q = aJ
		R = 1
		S = aJ
		r = 2
		goto e
	}
	if 1114112 <= uint32(q) {
		goto K
	}
	W = 0
	I = V
	Q = W
	R = W
	S = W
	r = 4
	goto e
J:
	if !(uint32(l1) < uint32(int32(uint32(I^2147483647)>>(uint(base.I32_ctz(r))%32)))) {
		cE = Fn4137(m)
		a = m.M
		b = cE
		goto b
	}
	d = Fn2372(m, I+r*(l1+1))
	a = m.M
	if d == 0 {
		cF = Fn4137(m)
		a = m.M
		b = cF
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20225472
	aK = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < aK {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = aK + 1
L:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = l1
	aL = d + 16
	cG = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = cG&-256 | r<<2 | S | 32
	if !(127 < uint32(q)) {
		cH = 0
		*(*uint8)(unsafe.Add(a, uint32(d+20+l1))) = uint8(cH)
		b = d
		goto b
	}
	X = d + 28
	if Q != 0 {
		cI = 0
		*(*uint8)(unsafe.Add(a, uint32(X+l1))) = uint8(cI)
		*(*int64)(unsafe.Add(a, uint32(d+20))) = 0
		b = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d+20))) = 0
	if R != 0 {
		cJ = 0
		*(*uint16)(unsafe.Add(a, uint32(X+l1<<1))) = uint16(cJ)
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(X+l1<<2))) = 0
	b = d
	goto b
x:
	c = l1
	goto y
a:
	goto g
z:
	cM = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aO = cM
	goto C
A:
	aN = 20
	goto B
D:
	cN = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aR = cN
	goto G
E:
	aQ = 20
	goto F
H:
	cO = base.B2i32(j != 1)
	if j != 1 {
		goto h
	}
	if s != 2 {
		goto h
	}
	if p == 0 {
		goto M
	}
	if k&64 != 0 {
		goto N
	}
	aU = 28
O:
	aV = b + aU
P:
	aW = 0
	if o == aW {
		goto Q
	}
	if i&64 != 0 {
		goto R
	}
	aX = 28
S:
	Y = l0 + aX
T:
	aY = aV + aW
	J = Y + n
	aZ = J + c
	a0 = J + c&-4
	if uint32(a0) <= uint32(J) {
		aa = aY
		v = J
		goto U
	}
	t = aY
	u = J
V:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(cR)
	a1 = 2
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	*(*uint16)(unsafe.Add(a, uint32(t+a1))) = uint16(cS)
	a2 = 4
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(u+a1))))
	*(*uint16)(unsafe.Add(a, uint32(t+a2))) = uint16(cT)
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(u+3))))
	*(*uint16)(unsafe.Add(a, uint32(t+6))) = uint16(cU)
	a3 = t + 8
	Z = u + a2
	if uint32(Z) < uint32(a0) {
		t = a3
		u = Z
		goto V
	}
	aa = a3
	v = Z
U:
	if uint32(aZ) <= uint32(v) {
		goto a
	}
	a4 = c + n + Y
	a5 = (a4 - v) & 7
	if a5 != 0 {
		goto W
	}
	ba = v
	bb = aa
X:
	if 4294967288 < uint32(v-a4) {
		goto a
	}
	e = ba
	f = bb
Y:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cW)
	bc = 2
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	*(*uint16)(unsafe.Add(a, uint32(f+bc))) = uint16(cX)
	bd = 4
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(e+bc))))
	*(*uint16)(unsafe.Add(a, uint32(f+bd))) = uint16(cY)
	be = 6
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	*(*uint16)(unsafe.Add(a, uint32(f+be))) = uint16(cZ)
	bf = 8
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+bd))))
	*(*uint16)(unsafe.Add(a, uint32(f+bf))) = uint16(c0)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	*(*uint16)(unsafe.Add(a, uint32(f+10))) = uint16(c1)
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+be))))
	*(*uint16)(unsafe.Add(a, uint32(f+12))) = uint16(c2)
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	*(*uint16)(unsafe.Add(a, uint32(f+14))) = uint16(c3)
	bg = e + bf
	if uint32(bg) < uint32(aZ) {
		e = bg
		f = f + 16
		goto Y
	}
	goto a
h:
	if j != 1 {
		goto i
	}
	if s != 4 {
		goto i
	}
	if p == 0 {
		goto Z
	}
	if k&64 != 0 {
		goto aa
	}
	bh = 28
ab:
	bi = b + bh
ac:
	bj = 0
	if o == bj {
		goto ad
	}
	if i&64 != 0 {
		goto ae
	}
	bk = 28
af:
	ad = l0 + bk
ag:
	bl = bi + bj
	K = ad + n
	bm = K + c
	bn = K + c&-4
	if uint32(bn) <= uint32(K) {
		af = bl
		y = K
		goto ah
	}
	w = bl
	x = K
ai:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*int32)(unsafe.Add(a, uint32(w))) = c6
	bo = 4
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	*(*int32)(unsafe.Add(a, uint32(w+bo))) = c7
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(x+2))))
	*(*int32)(unsafe.Add(a, uint32(w+8))) = c8
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(x+3))))
	*(*int32)(unsafe.Add(a, uint32(w+12))) = c9
	bp = w + 16
	ae = x + bo
	if uint32(ae) < uint32(bn) {
		w = bp
		x = ae
		goto ai
	}
	af = bp
	y = ae
ah:
	if uint32(bm) <= uint32(y) {
		goto a
	}
	bq = c + n + ad
	br = (bq - y) & 7
	if br != 0 {
		goto aj
	}
	bw = y
	bx = af
ak:
	if 4294967288 < uint32(y-bq) {
		goto a
	}
	g = bw
	h = bx
al:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*int32)(unsafe.Add(a, uint32(h))) = db
	by = 4
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	*(*int32)(unsafe.Add(a, uint32(h+by))) = dc
	bz = 8
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	*(*int32)(unsafe.Add(a, uint32(h+bz))) = dd
	de = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	*(*int32)(unsafe.Add(a, uint32(h+12))) = de
	df = int32(*(*uint8)(unsafe.Add(a, uint32(g+by))))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = df
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	*(*int32)(unsafe.Add(a, uint32(h+20))) = dg
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	*(*int32)(unsafe.Add(a, uint32(h+24))) = dh
	di = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	*(*int32)(unsafe.Add(a, uint32(h+28))) = di
	bA = g + bz
	if uint32(bA) < uint32(bm) {
		g = bA
		h = h + 32
		goto al
	}
	goto a
M:
	cP = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aV = cP
	goto P
N:
	aU = 20
	goto O
Q:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	Y = cQ
	goto T
R:
	aX = 20
	goto S
W:
	ab = v
	ac = aa
	a6 = a5
am:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(cV)
	a7 = ac + 2
	a8 = ab + 1
	a9 = a6 + -1
	if a9 != 0 {
		ab = a8
		ac = a7
		a6 = a9
		goto am
	}
	ba = a8
	bb = a7
	goto X
i:
	if j != 2 {
		goto j
	}
	if s != 4 {
		goto j
	}
	if p == 0 {
		goto an
	}
	if k&64 != 0 {
		goto ao
	}
	bB = 28
ap:
	bC = b + bB
aq:
	bD = 0
	if o == bD {
		goto ar
	}
	if i&64 != 0 {
		goto as
	}
	bE = 28
at:
	bF = l0 + bE
au:
	bG = bC + bD
	bH = 1
	L = bF + 0
	bI = L + c<<(uint(bH)%32)
	bJ = L + c&2147483644<<(uint(bH)%32)
	if uint32(bJ) <= uint32(L) {
		bN = bG
		aj = L
		goto av
	}
	z = bG
	A = L
aw:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	*(*int32)(unsafe.Add(a, uint32(z))) = dl
	bK = 4
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(A+2))))
	*(*int32)(unsafe.Add(a, uint32(z+bK))) = dm
	bL = 8
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(A+bK))))
	*(*int32)(unsafe.Add(a, uint32(z+bL))) = dn
	do = int32(*(*uint16)(unsafe.Add(a, uint32(A+6))))
	*(*int32)(unsafe.Add(a, uint32(z+12))) = do
	bM = z + 16
	ai = A + bL
	if uint32(ai) < uint32(bJ) {
		z = bM
		A = ai
		goto aw
	}
	bN = bM
	aj = ai
av:
	if uint32(bI) <= uint32(aj) {
		goto a
	}
	ak = bN
	al = aj
ax:
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	*(*int32)(unsafe.Add(a, uint32(ak))) = dp
	bO = al + 2
	if uint32(bO) < uint32(bI) {
		ak = ak + 4
		al = bO
		goto ax
	}
	goto a
Z:
	c4 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bi = c4
	goto ac
aa:
	bh = 20
	goto ab
ad:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ad = c5
	goto ag
ae:
	bk = 20
	goto af
aj:
	ag = y
	ah = af
	bs = br
ay:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*int32)(unsafe.Add(a, uint32(ah))) = da
	bt = ah + 4
	bu = ag + 1
	bv = bs + -1
	if bv != 0 {
		ag = bu
		ah = bt
		bs = bv
		goto ay
	}
	bw = bu
	bx = bt
	goto ak
j:
	if j != 2 {
		goto k
	}
	if s != 1 {
		goto k
	}
	if p == 0 {
		goto az
	}
	if k&64 != 0 {
		goto aA
	}
	bP = 28
aB:
	bQ = b + bP
aC:
	if o == 0 {
		goto aD
	}
	if i&64 != 0 {
		goto aE
	}
	bR = 28
aF:
	bS = l0 + bR
aG:
	bT = bQ + n
	bU = 1
	N = bS + 0
	bV = N + c<<(uint(bU)%32)
	bW = N + c&2147483644<<(uint(bU)%32)
	if uint32(bW) <= uint32(N) {
		b0 = bT
		an = N
		goto aH
	}
	B = bT
	C = N
aI:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ds)
	bX = 2
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(C+bX))))
	*(*uint8)(unsafe.Add(a, uint32(B+1))) = uint8(dt)
	bY = 4
	du = int32(*(*uint8)(unsafe.Add(a, uint32(C+bY))))
	*(*uint8)(unsafe.Add(a, uint32(B+bX))) = uint8(du)
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(C+6))))
	*(*uint8)(unsafe.Add(a, uint32(B+3))) = uint8(dv)
	bZ = B + bY
	am = C + 8
	if uint32(am) < uint32(bW) {
		B = bZ
		C = am
		goto aI
	}
	b0 = bZ
	an = am
aH:
	if uint32(bV) <= uint32(an) {
		goto a
	}
	ao = b0
	ap = an
aJ:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(dw)
	b1 = ap + 2
	if uint32(b1) < uint32(bV) {
		ao = ao + 1
		ap = b1
		goto aJ
	}
	goto a
an:
	dj = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bC = dj
	goto aq
ao:
	bB = 20
	goto ap
ar:
	dk = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bF = dk
	goto au
as:
	bE = 20
	goto at
k:
	if j != 4 {
		goto l
	}
	if s != 1 {
		goto l
	}
	if p == 0 {
		goto aK
	}
	if k&64 != 0 {
		goto aL
	}
	b2 = 28
aM:
	b3 = b + b2
aN:
	if o == 0 {
		goto aO
	}
	if i&64 != 0 {
		goto aP
	}
	b4 = 28
aQ:
	b5 = l0 + b4
aR:
	b6 = b3 + n
	b7 = 2
	O = b5 + 0
	b8 = O + c<<(uint(b7)%32)
	b9 = O + c&1073741820<<(uint(b7)%32)
	if uint32(b9) <= uint32(O) {
		cc = b6
		ar = O
		goto aS
	}
	D = b6
	E = O
aT:
	dz = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(dz)
	ca = 4
	dA = *(*int32)(unsafe.Add(a, uint32(E+ca)))
	*(*uint8)(unsafe.Add(a, uint32(D+1))) = uint8(dA)
	dB = *(*int32)(unsafe.Add(a, uint32(E+8)))
	*(*uint8)(unsafe.Add(a, uint32(D+2))) = uint8(dB)
	dC = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*uint8)(unsafe.Add(a, uint32(D+3))) = uint8(dC)
	cb = D + ca
	aq = E + 16
	if uint32(aq) < uint32(b9) {
		D = cb
		E = aq
		goto aT
	}
	cc = cb
	ar = aq
aS:
	if uint32(b8) <= uint32(ar) {
		goto a
	}
	as = cc
	at = ar
aU:
	dD = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(dD)
	cd = at + 4
	if uint32(cd) < uint32(b8) {
		as = as + 1
		at = cd
		goto aU
	}
	goto a
az:
	dq = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bQ = dq
	goto aC
aA:
	bP = 20
	goto aB
aD:
	dr = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bS = dr
	goto aG
aE:
	bR = 20
	goto aF
l:
	if p == 0 {
		goto aV
	}
	if k&64 != 0 {
		goto aW
	}
	ce = 28
aX:
	cf = b + ce
aY:
	cg = 0
	if o == cg {
		goto aZ
	}
	if i&64 != 0 {
		goto a0
	}
	ch = 28
a1:
	ci = l0 + ch
a2:
	cj = cf + cg
	ck = 2
	P = ci + 0
	cl = P + c<<(uint(ck)%32)
	cm = P + c&1073741820<<(uint(ck)%32)
	if uint32(cm) <= uint32(P) {
		cq = cj
		av = P
		goto a3
	}
	F = cj
	G = P
a4:
	dG = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(dG)
	cn = 4
	dH = *(*int32)(unsafe.Add(a, uint32(G+cn)))
	*(*uint16)(unsafe.Add(a, uint32(F+2))) = uint16(dH)
	co = 8
	dI = *(*int32)(unsafe.Add(a, uint32(G+co)))
	*(*uint16)(unsafe.Add(a, uint32(F+cn))) = uint16(dI)
	dJ = *(*int32)(unsafe.Add(a, uint32(G+12)))
	*(*uint16)(unsafe.Add(a, uint32(F+6))) = uint16(dJ)
	cp = F + co
	au = G + 16
	if uint32(au) < uint32(cm) {
		F = cp
		G = au
		goto a4
	}
	cq = cp
	av = au
a3:
	if uint32(cl) <= uint32(av) {
		goto a
	}
	aw = cq
	ax = av
a5:
	dK = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(dK)
	cr = ax + 4
	if uint32(cr) < uint32(cl) {
		aw = aw + 2
		ax = cr
		goto a5
	}
	goto a
aK:
	dx = *(*int32)(unsafe.Add(a, uint32(b+28)))
	b3 = dx
	goto aN
aL:
	b2 = 20
	goto aM
aO:
	dy = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b5 = dy
	goto aR
aP:
	b4 = 20
	goto aQ
aV:
	dE = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cf = dE
	goto aY
aW:
	ce = 20
	goto aX
aZ:
	dF = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ci = dF
	goto a2
a0:
	ch = 20
	goto a1
w:
	cv = 96
	if H&cv == cv {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ay == 0 {
		goto f
	}
	if H&32 == 0 {
		goto a6
	}
	cw = l0 + T
a7:
	if ay == cw {
		goto f
	}
	Fn2365(m, ay)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 0
f:
	cx = *(*int32)(unsafe.Add(a, _consts[29]))
	if cx == 0 {
		goto a8
	}
	dP = *(*int32)(unsafe.Add(a, _consts[30]))
	dQ = m.T0[cx].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, dP)
	a = m.M
a8:
	l = Fn2374(m, l0, T+cu*(l1+1))
	a = m.M
	if l != 0 {
		goto a9
	}
	Fn2198(m, l0)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, _consts[0]))
	dS = Fn1132(m, dR)
	a = m.M
	return 0
u:
	T = 20
	goto v
a6:
	dO = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cw = dO
	goto a7
a9:
	Fn2198(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = l1
	az = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if az&32 == 0 {
		goto ba
	}
	if az&64 != 0 {
		goto bb
	}
	cy = 28
bc:
	U = l + cy
bd:
	switch int32(uint32(az)>>2)&7 + -1 {
	case 0:
		goto be
	case 1:
		goto bf
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(U+l1<<2))) = 0
	aA = l
	goto d
ba:
	dT = *(*int32)(unsafe.Add(a, uint32(l+28)))
	U = dT
	goto bd
bb:
	cy = 20
	goto bc
bf:
	dV = 0
	*(*uint16)(unsafe.Add(a, uint32(U+l1<<1))) = uint16(dV)
	return l
be:
	dU = 0
	*(*uint8)(unsafe.Add(a, uint32(U+l1))) = uint8(dU)
	return l
}
func Fn3101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var P, d, Q, R, S, f, T, U, n, V, s, W, X, Y, h, t int32
	var Z, e, u, aa, ab, ac, ad, ae, af, ag, i, v, w, g, x, ah int32
	var b, y, ai, aj, o, ak, z, A, B, al, j, C, am, an, ao, ap int32
	var aq, ar, D, E, F, p, as, at, q, au, G, H, r, I, k, l int32
	var av, aw, J, K, L, N, O, ax, c int32
	_, _ = Y, aw
	P = m.G0
	d = P - 32
	m.G0 = d
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q != 0 {
		goto c
	}
	R = 0
	S = m.G0
	f = S - 16
	m.G0 = f
	T = *(*int32)(unsafe.Add(a, _consts[13]))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[44])))
	if l0 != 0 {
		goto g
	}
	n = 16798100
h:
	V = Fn1869(m, U, n, f+12)
	a = m.M
	if V < 0 {
		h = R
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if s != 0 {
		h = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[45]))
	Y = Fn4103(m, X, 17043047, f)
	a = m.M
	h = W
d:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if h != 0 {
		goto c
	}
	c = 0
a:
	m.G0 = d + 32
	return c
c:
	t = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	Z = m.G0
	e = Z - 32
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(l5)))
	if u != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l7
	aa = *(*int32)(unsafe.Add(a, _consts[46]))
	ab = Fn867(m, aa, 16835663, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l5))) = ab
b:
	m.G0 = e + 32
	g = 0
	x = *(*int32)(unsafe.Add(a, uint32(l5)))
	if x == g {
		c = g
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn862(m, ah, x)
	a = m.M
	if b == 0 {
		c = g
		goto a
	}
	y = 4
	ai = *(*int32)(unsafe.Add(a, uint32(b+y)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if aj&y != 0 {
		goto j
	}
	o = 0
	ak = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ak, 16924737)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		c = o
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		c = o
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = o
	goto a
g:
	n = l0
	goto h
i:
	ac = Fn1120(m, u, l6)
	a = m.M
	if ac != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l5)))
	ae = Fn1124(m, ad, l7)
	a = m.M
	if ae != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l5)))
	ag = Fn1127(m, af, l3)
	a = m.M
	if ag == 0 {
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(l5)))
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		goto b
	}
	Fn2144(m, i)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l8
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 28
	B = 16
	al = m.G0
	j = al - B
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d + B
	C = 4
	am = *(*int32)(unsafe.Add(a, uint32(b+C)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if an&C != 0 {
		goto k
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ap, 16924329)
	a = m.M
	D = ao
l:
	m.G0 = j + 16
	if D != 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = g
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = g
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = g
	goto a
m:
	p = *(*int32)(unsafe.Add(a, uint32(d)+28))
	as = *(*int32)(unsafe.Add(a, uint32(p+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if at&24 != 0 {
		goto n
	}
	q = 0
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, au, 16924737)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		c = q
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		c = q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = q
	goto a
k:
	aq = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ar = Fn4230(m, b, b+16, aq, 16924734, j+12, 0)
	a = m.M
	D = ar
	goto l
n:
	r = *(*int32)(unsafe.Add(a, uint32(l8)))
	if -1 < r {
		k = r
		goto o
	}
	I = r + t
	*(*int32)(unsafe.Add(a, uint32(l8))) = I
	k = I
o:
	l = 0
	if k < l {
		goto p
	}
	if k <= t {
		goto q
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	av = *(*int32)(unsafe.Add(a, _consts[25]))
	aw = Fn4103(m, av, 16845950, d)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = l
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = l
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = l
	goto a
q:
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = L + 1
r:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c = ax
	goto a
}
func Fn3260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, t, c1, c2, aN, aO, c3, aP, aQ, aR, aS, aT, aU, aV, O, aW int32
	var aX, c4, aY, aa, aZ, c5, a0, a1, P, d, a2, q, a3, c6, c7, a4 int32
	var a5, a6, a7, a8, ab, l, u, a9, ac, ba, bb, bc, ad, Q, X, Y int32
	var Z, v, c8, c9, da, e, db, bd, be, dc, dd, ae, de, df, dg, dh int32
	var b, af, bf, di, f, bg, bh, ag, bi, bj, ah, bk, w, ai, dj, bl int32
	var aj, bm, ak, bn, bo, al, bp, am, bq, c, x, n, r, br, dk, bs int32
	var bt, g, o, y, s, bu, dl, bv, bw, dm, bx, dn, by, bz, do, an int32
	var bA, R, bB, bC, z, A, dp, bD, dq, bE, dr, ds, bF, ao, ap, B int32
	var bG, bH, aq, ar, bI, dt, bJ, bK, bL, bM, bN, h, i, du, bO, dv int32
	var bP, dw, bQ, dx, bR, dy, dz, dA, dB, bS, bT, dC, bU, bV, dD, as int32
	var bW, S, bX, bY, C, D, dE, bZ, dF, dG, dH, b0, at, au, E, b1 int32
	var b2, av, aw, b3, dI, b4, b5, b6, b7, b8, j, k, dJ, b9, dK, ca int32
	var dL, dM, dN, dO, dP, dQ, cb, cc, dR, cd, ce, dS, cf, cg, ch, T int32
	var ci, cj, F, G, dT, ck, dU, cl, dV, dW, cm, ax, cn, ay, az, aA int32
	var dX, co, cp, dY, cq, cr, dZ, cs, ct, cu, U, cv, cw, H, I, d0 int32
	var cx, d1, cy, d2, d3, cz, aB, cA, aC, aD, aE, d4, cB, cC, d5, cD int32
	var cE, d6, cF, cG, cH, V, cI, cJ, J, K, d7, cK, d8, d9, ea, cL int32
	var aF, cM, aG, aH, aI, eb, cN, cO, ec, cP, cQ, ed, cR, cS, cT, W int32
	var cU, cV, L, N, ee, cW, ef, cX, eg, eh, cY, aJ, cZ, aK, aL, aM int32
	var ei, c0 int32
	_, _, _ = c1, c2, dm
	p = l3
	t = 0
	c1 = base.B2i32(t < l2)
	c2 = base.B2i32(t < l1)
	if t < l1 {
		goto g
	}
	if t < l2 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aN != 20225472 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aO <= 1073741823 {
		goto p
	}
	P = l0
e:
	return P
g:
	if t < l1 {
		goto q
	}
	d = 0
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if a2^2147483647 < d {
		goto s
	}
	if t < l2 {
		goto t
	}
	q = 0
u:
	a3 = a2 + d
	if q <= a3^2147483647 {
		goto v
	}
s:
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, c7, 16900513)
	a = m.M
	return c6
o:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aN+87))))
	if c3&16 != 0 {
		goto w
	}
	Fn4147(m, 16960939, 2441)
	a = m.M
	P = 0
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aO + 1
	P = l0
	goto e
w:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aQ&64 != 0 {
		aV = 127
		goto x
	}
	aR = 2
	aS = int32(uint32(aQ)>>(uint(aR)%32)) & 7
	if aS == aR {
		goto y
	}
	aT = 1114111
z:
	if aS == 1 {
		goto A
	}
	aU = aT
B:
	aV = aU
x:
	O = Fn3042(m, aP, aV)
	a = m.M
	if O != 0 {
		goto C
	}
	P = 0
	goto e
y:
	aT = 65535
	goto z
A:
	aU = 255
	goto B
C:
	aW = *(*int32)(unsafe.Add(a, uint32(O+16)))
	if aW&32 == 0 {
		goto D
	}
	if aW&64 != 0 {
		goto E
	}
	aX = 28
F:
	aY = O + aX
G:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aa&32 == 0 {
		goto H
	}
	if aa&64 != 0 {
		goto I
	}
	aZ = 28
J:
	a0 = l0 + aZ
K:
	a1 = int32(uint32(aa)>>2) & 7 * aP
	if a1 == 0 {
		goto L
	}
	base.MemoryCopy(m, aY, a0, a1)
L:
	P = O
	goto e
D:
	c4 = *(*int32)(unsafe.Add(a, uint32(O+28)))
	aY = c4
	goto G
E:
	aX = 20
	goto F
H:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	a0 = c5
	goto K
I:
	aZ = 20
	goto J
v:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if a4&64 != 0 {
		ab = 127
		goto M
	}
	a5 = 2
	a6 = int32(uint32(a4)>>(uint(a5)%32)) & 7
	if a6 == a5 {
		goto N
	}
	a7 = 1114111
O:
	if a6 == 1 {
		goto P
	}
	a8 = a7
Q:
	ab = a8
M:
	l = a3 + q
	if uint32(p) < uint32(ab) {
		goto R
	}
	u = p
S:
	if l != 0 {
		goto T
	}
	b = 20275416
b:
	if b != 0 {
		goto U
	}
	return 0
q:
	d = l1
	goto r
t:
	q = l2
	goto u
N:
	a7 = 65535
	goto O
P:
	a8 = 255
	goto Q
U:
	af = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if af&32 == 0 {
		goto V
	}
	if af&64 != 0 {
		goto W
	}
	bf = 28
X:
	f = b + bf
Y:
	bg = int32(uint32(af)>>2) & 7
	if l1 < 1 {
		goto c
	}
	switch bg + -1 {
	default:
	case 1:
		goto Z
	case 2:
		goto h
	case 3:
		goto aa
	}
	if d == 0 {
		goto c
	}
	base.MemoryFill(m, f, p, d)
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l2 < 1 {
		c = w
		goto d
	}
	ai = w + d
	switch bg + -1 {
	default:
	case 1:
		goto ab
	case 2:
		goto h
	case 3:
		goto ac
	}
	if q == 0 {
		goto ad
	}
	base.MemoryFill(m, f+ai, p, q)
ad:
	dj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = dj
d:
	x = 0
	if c == x {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	r = n & 32
	if r == 0 {
		goto ae
	}
	if n&64 != 0 {
		goto af
	}
	br = 28
ag:
	bs = l0 + br
ah:
	bt = 7
	g = int32(uint32(n)>>2) & bt
	o = *(*int32)(unsafe.Add(a, uint32(b+16)))
	y = int32(uint32(o)>>2) & bt
	s = o & 32
	if s == 0 {
		goto ai
	}
	if o&64 != 0 {
		goto aj
	}
	bu = 28
ak:
	bv = b + bu
al:
	if g != y {
		goto am
	}
	bw = g * c
	if bw == 0 {
		goto i
	}
	base.MemoryCopy(m, bv+g*d, bs+g*x, bw)
i:
	return b
R:
	u = ab
	goto S
T:
	if 128 <= uint32(u) {
		goto an
	}
	a9 = 1
	Q = 20
	X = a9
	Y = 0
	Z = 64
	v = a9
f:
	if -1 < l {
		goto ao
	}
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, c9, 16786371)
	a = m.M
	b = c8
	goto b
ap:
	dg = 0
	dh = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, dh, 16786321)
	a = m.M
	b = dg
	goto b
an:
	ac = 28
	if !(256 <= uint32(u)) {
		ba = 1
		bb = 0
		Q = ac
		X = ba
		Y = bb
		Z = bb
		v = ba
		goto f
	}
	if !(65536 <= uint32(u)) {
		bc = 0
		Q = ac
		X = bc
		Y = 1
		Z = bc
		v = 2
		goto f
	}
	if 1114112 <= uint32(u) {
		goto ap
	}
	ad = 0
	Q = ac
	X = ad
	Y = ad
	Z = ad
	v = 4
	goto f
ao:
	if !(uint32(l) < uint32(int32(uint32(Q^2147483647)>>(uint(base.I32_ctz(v))%32)))) {
		da = Fn4137(m)
		a = m.M
		b = da
		goto b
	}
	e = Fn2372(m, Q+v*(l+1))
	a = m.M
	if e == 0 {
		db = Fn4137(m)
		a = m.M
		b = db
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20225472
	bd = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < bd {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = bd + 1
aq:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l
	be = e + 16
	dc = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = dc&-256 | v<<2 | Z | 32
	if !(127 < uint32(u)) {
		dd = 0
		*(*uint8)(unsafe.Add(a, uint32(e+20+l))) = uint8(dd)
		b = e
		goto b
	}
	ae = e + 28
	if X != 0 {
		de = 0
		*(*uint8)(unsafe.Add(a, uint32(ae+l))) = uint8(de)
		*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
		b = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
	if Y != 0 {
		df = 0
		*(*uint16)(unsafe.Add(a, uint32(ae+l<<1))) = uint16(df)
		b = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ae+l<<2))) = 0
	b = e
	goto b
V:
	di = *(*int32)(unsafe.Add(a, uint32(b+28)))
	f = di
	goto Y
W:
	bf = 20
	goto X
h:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bj = f + d<<2
	if uint32(bj) <= uint32(f) {
		goto c
	}
	ah = f
ar:
	*(*int32)(unsafe.Add(a, uint32(ah))) = p
	bk = ah + 4
	if uint32(bk) < uint32(bj) {
		ah = bk
		goto ar
	}
	goto c
Z:
	bh = f + d<<1
	if uint32(bh) <= uint32(f) {
		goto c
	}
	ag = f
as:
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(p)
	bi = ag + 2
	if uint32(bi) < uint32(bh) {
		ag = bi
		goto as
	}
	goto c
ac:
	bo = 2
	al = f + ai<<(uint(bo)%32)
	bp = al + q<<(uint(bo)%32)
	if uint32(bp) <= uint32(al) {
		c = w
		goto d
	}
	am = al
at:
	*(*int32)(unsafe.Add(a, uint32(am))) = p
	bq = am + 4
	if uint32(bq) < uint32(bp) {
		am = bq
		goto at
	}
	c = w
	goto d
ab:
	bl = 1
	aj = f + ai<<(uint(bl)%32)
	bm = aj + q<<(uint(bl)%32)
	if uint32(bm) <= uint32(aj) {
		c = w
		goto d
	}
	ak = aj
au:
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(p)
	bn = ak + 2
	if uint32(bn) < uint32(bm) {
		ak = bn
		goto au
	}
	c = w
	goto d
a:
	goto i
ae:
	dk = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bs = dk
	goto ah
af:
	br = 20
	goto ag
ai:
	dl = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bv = dl
	goto al
aj:
	bu = 20
	goto ak
am:
	dm = base.B2i32(g != 1)
	if g != 1 {
		goto j
	}
	if y != 2 {
		goto j
	}
	if s == 0 {
		goto av
	}
	if o&64 != 0 {
		goto aw
	}
	bx = 28
ax:
	by = b + bx
ay:
	if r == 0 {
		goto az
	}
	if n&64 != 0 {
		goto aA
	}
	bz = 28
aB:
	an = l0 + bz
aC:
	bA = by + d<<1
	R = an + x
	bB = R + c
	bC = R + c&-4
	if uint32(bC) <= uint32(R) {
		ap = bA
		B = R
		goto aD
	}
	z = bA
	A = R
aE:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(dp)
	bD = 2
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(A+1))))
	*(*uint16)(unsafe.Add(a, uint32(z+bD))) = uint16(dq)
	bE = 4
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(A+bD))))
	*(*uint16)(unsafe.Add(a, uint32(z+bE))) = uint16(dr)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(A+3))))
	*(*uint16)(unsafe.Add(a, uint32(z+6))) = uint16(ds)
	bF = z + 8
	ao = A + bE
	if uint32(ao) < uint32(bC) {
		z = bF
		A = ao
		goto aE
	}
	ap = bF
	B = ao
aD:
	if uint32(bB) <= uint32(B) {
		goto a
	}
	bG = c + x + an
	bH = (bG - B) & 7
	if bH != 0 {
		goto aF
	}
	bM = B
	bN = ap
aG:
	if 4294967288 < uint32(B-bG) {
		goto a
	}
	h = bM
	i = bN
aH:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(du)
	bO = 2
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	*(*uint16)(unsafe.Add(a, uint32(i+bO))) = uint16(dv)
	bP = 4
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(h+bO))))
	*(*uint16)(unsafe.Add(a, uint32(i+bP))) = uint16(dw)
	bQ = 6
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	*(*uint16)(unsafe.Add(a, uint32(i+bQ))) = uint16(dx)
	bR = 8
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(h+bP))))
	*(*uint16)(unsafe.Add(a, uint32(i+bR))) = uint16(dy)
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	*(*uint16)(unsafe.Add(a, uint32(i+10))) = uint16(dz)
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(h+bQ))))
	*(*uint16)(unsafe.Add(a, uint32(i+12))) = uint16(dA)
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	*(*uint16)(unsafe.Add(a, uint32(i+14))) = uint16(dB)
	bS = h + bR
	if uint32(bS) < uint32(bB) {
		h = bS
		i = i + 16
		goto aH
	}
	goto a
j:
	if g != 1 {
		goto k
	}
	if y != 4 {
		goto k
	}
	if s == 0 {
		goto aI
	}
	if o&64 != 0 {
		goto aJ
	}
	bT = 28
aK:
	bU = b + bT
aL:
	if r == 0 {
		goto aM
	}
	if n&64 != 0 {
		goto aN
	}
	bV = 28
aO:
	as = l0 + bV
aP:
	bW = bU + d<<2
	S = as + x
	bX = S + c
	bY = S + c&-4
	if uint32(bY) <= uint32(S) {
		au = bW
		E = S
		goto aQ
	}
	C = bW
	D = S
aR:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*int32)(unsafe.Add(a, uint32(C))) = dE
	bZ = 4
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(D+1))))
	*(*int32)(unsafe.Add(a, uint32(C+bZ))) = dF
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(D+2))))
	*(*int32)(unsafe.Add(a, uint32(C+8))) = dG
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(D+3))))
	*(*int32)(unsafe.Add(a, uint32(C+12))) = dH
	b0 = C + 16
	at = D + bZ
	if uint32(at) < uint32(bY) {
		C = b0
		D = at
		goto aR
	}
	au = b0
	E = at
aQ:
	if uint32(bX) <= uint32(E) {
		goto a
	}
	b1 = c + x + as
	b2 = (b1 - E) & 7
	if b2 != 0 {
		goto aS
	}
	b7 = E
	b8 = au
aT:
	if 4294967288 < uint32(E-b1) {
		goto a
	}
	j = b7
	k = b8
aU:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*int32)(unsafe.Add(a, uint32(k))) = dJ
	b9 = 4
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	*(*int32)(unsafe.Add(a, uint32(k+b9))) = dK
	ca = 8
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	*(*int32)(unsafe.Add(a, uint32(k+ca))) = dL
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	*(*int32)(unsafe.Add(a, uint32(k+12))) = dM
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(j+b9))))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = dN
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	*(*int32)(unsafe.Add(a, uint32(k+20))) = dO
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	*(*int32)(unsafe.Add(a, uint32(k+24))) = dP
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(j+7))))
	*(*int32)(unsafe.Add(a, uint32(k+28))) = dQ
	cb = j + ca
	if uint32(cb) < uint32(bX) {
		j = cb
		k = k + 32
		goto aU
	}
	goto a
av:
	dn = *(*int32)(unsafe.Add(a, uint32(b+28)))
	by = dn
	goto ay
aw:
	bx = 20
	goto ax
az:
	do = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	an = do
	goto aC
aA:
	bz = 20
	goto aB
aF:
	aq = B
	ar = ap
	bI = bH
aV:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(dt)
	bJ = ar + 2
	bK = aq + 1
	bL = bI + -1
	if bL != 0 {
		aq = bK
		ar = bJ
		bI = bL
		goto aV
	}
	bM = bK
	bN = bJ
	goto aG
k:
	if g != 2 {
		goto l
	}
	if y != 4 {
		goto l
	}
	if s == 0 {
		goto aW
	}
	if o&64 != 0 {
		goto aX
	}
	cc = 28
aY:
	cd = b + cc
aZ:
	if r == 0 {
		goto a0
	}
	if n&64 != 0 {
		goto a1
	}
	ce = 28
a2:
	cf = l0 + ce
a3:
	cg = cd + d<<2
	ch = 1
	T = cf + 0
	ci = T + c<<(uint(ch)%32)
	cj = T + c&2147483644<<(uint(ch)%32)
	if uint32(cj) <= uint32(T) {
		cn = cg
		ay = T
		goto a4
	}
	F = cg
	G = T
a5:
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	*(*int32)(unsafe.Add(a, uint32(F))) = dT
	ck = 4
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(G+2))))
	*(*int32)(unsafe.Add(a, uint32(F+ck))) = dU
	cl = 8
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(G+ck))))
	*(*int32)(unsafe.Add(a, uint32(F+cl))) = dV
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(G+6))))
	*(*int32)(unsafe.Add(a, uint32(F+12))) = dW
	cm = F + 16
	ax = G + cl
	if uint32(ax) < uint32(cj) {
		F = cm
		G = ax
		goto a5
	}
	cn = cm
	ay = ax
a4:
	if uint32(ci) <= uint32(ay) {
		goto a
	}
	az = cn
	aA = ay
a6:
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	*(*int32)(unsafe.Add(a, uint32(az))) = dX
	co = aA + 2
	if uint32(co) < uint32(ci) {
		az = az + 4
		aA = co
		goto a6
	}
	goto a
aI:
	dC = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bU = dC
	goto aL
aJ:
	bT = 20
	goto aK
aM:
	dD = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	as = dD
	goto aP
aN:
	bV = 20
	goto aO
aS:
	av = E
	aw = au
	b3 = b2
a7:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*int32)(unsafe.Add(a, uint32(aw))) = dI
	b4 = aw + 4
	b5 = av + 1
	b6 = b3 + -1
	if b6 != 0 {
		av = b5
		aw = b4
		b3 = b6
		goto a7
	}
	b7 = b5
	b8 = b4
	goto aT
l:
	if g != 2 {
		goto m
	}
	if y != 1 {
		goto m
	}
	if s == 0 {
		goto a8
	}
	if o&64 != 0 {
		goto a9
	}
	cp = 28
ba:
	cq = b + cp
bb:
	if r == 0 {
		goto bc
	}
	if n&64 != 0 {
		goto bd
	}
	cr = 28
be:
	cs = l0 + cr
bf:
	ct = cq + d
	cu = 1
	U = cs + 0
	cv = U + c<<(uint(cu)%32)
	cw = U + c&2147483644<<(uint(cu)%32)
	if uint32(cw) <= uint32(U) {
		cA = ct
		aC = U
		goto bg
	}
	H = ct
	I = U
bh:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(d0)
	cx = 2
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(I+cx))))
	*(*uint8)(unsafe.Add(a, uint32(H+1))) = uint8(d1)
	cy = 4
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(I+cy))))
	*(*uint8)(unsafe.Add(a, uint32(H+cx))) = uint8(d2)
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(I+6))))
	*(*uint8)(unsafe.Add(a, uint32(H+3))) = uint8(d3)
	cz = H + cy
	aB = I + 8
	if uint32(aB) < uint32(cw) {
		H = cz
		I = aB
		goto bh
	}
	cA = cz
	aC = aB
bg:
	if uint32(cv) <= uint32(aC) {
		goto a
	}
	aD = cA
	aE = aC
bi:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(d4)
	cB = aE + 2
	if uint32(cB) < uint32(cv) {
		aD = aD + 1
		aE = cB
		goto bi
	}
	goto a
aW:
	dR = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cd = dR
	goto aZ
aX:
	cc = 20
	goto aY
a0:
	dS = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cf = dS
	goto a3
a1:
	ce = 20
	goto a2
m:
	if g != 4 {
		goto n
	}
	if y != 1 {
		goto n
	}
	if s == 0 {
		goto bj
	}
	if o&64 != 0 {
		goto bk
	}
	cC = 28
bl:
	cD = b + cC
bm:
	if r == 0 {
		goto bn
	}
	if n&64 != 0 {
		goto bo
	}
	cE = 28
bp:
	cF = l0 + cE
bq:
	cG = cD + d
	cH = 2
	V = cF + 0
	cI = V + c<<(uint(cH)%32)
	cJ = V + c&1073741820<<(uint(cH)%32)
	if uint32(cJ) <= uint32(V) {
		cM = cG
		aG = V
		goto br
	}
	J = cG
	K = V
bs:
	d7 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(d7)
	cK = 4
	d8 = *(*int32)(unsafe.Add(a, uint32(K+cK)))
	*(*uint8)(unsafe.Add(a, uint32(J+1))) = uint8(d8)
	d9 = *(*int32)(unsafe.Add(a, uint32(K+8)))
	*(*uint8)(unsafe.Add(a, uint32(J+2))) = uint8(d9)
	ea = *(*int32)(unsafe.Add(a, uint32(K+12)))
	*(*uint8)(unsafe.Add(a, uint32(J+3))) = uint8(ea)
	cL = J + cK
	aF = K + 16
	if uint32(aF) < uint32(cJ) {
		J = cL
		K = aF
		goto bs
	}
	cM = cL
	aG = aF
br:
	if uint32(cI) <= uint32(aG) {
		goto a
	}
	aH = cM
	aI = aG
bt:
	eb = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(eb)
	cN = aI + 4
	if uint32(cN) < uint32(cI) {
		aH = aH + 1
		aI = cN
		goto bt
	}
	goto a
a8:
	dY = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cq = dY
	goto bb
a9:
	cp = 20
	goto ba
bc:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cs = dZ
	goto bf
bd:
	cr = 20
	goto be
n:
	if s == 0 {
		goto bu
	}
	if o&64 != 0 {
		goto bv
	}
	cO = 28
bw:
	cP = b + cO
bx:
	if r == 0 {
		goto by
	}
	if n&64 != 0 {
		goto bz
	}
	cQ = 28
bA:
	cR = l0 + cQ
bB:
	cS = cP + d<<1
	cT = 2
	W = cR + 0
	cU = W + c<<(uint(cT)%32)
	cV = W + c&1073741820<<(uint(cT)%32)
	if uint32(cV) <= uint32(W) {
		cZ = cS
		aK = W
		goto bC
	}
	L = cS
	N = W
bD:
	ee = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(ee)
	cW = 4
	ef = *(*int32)(unsafe.Add(a, uint32(N+cW)))
	*(*uint16)(unsafe.Add(a, uint32(L+2))) = uint16(ef)
	cX = 8
	eg = *(*int32)(unsafe.Add(a, uint32(N+cX)))
	*(*uint16)(unsafe.Add(a, uint32(L+cW))) = uint16(eg)
	eh = *(*int32)(unsafe.Add(a, uint32(N+12)))
	*(*uint16)(unsafe.Add(a, uint32(L+6))) = uint16(eh)
	cY = L + cX
	aJ = N + 16
	if uint32(aJ) < uint32(cV) {
		L = cY
		N = aJ
		goto bD
	}
	cZ = cY
	aK = aJ
bC:
	if uint32(cU) <= uint32(aK) {
		goto a
	}
	aL = cZ
	aM = aK
bE:
	ei = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(ei)
	c0 = aM + 4
	if uint32(c0) < uint32(cU) {
		aL = aL + 2
		aM = c0
		goto bE
	}
	goto a
bj:
	d5 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cD = d5
	goto bm
bk:
	cC = 20
	goto bl
bn:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cF = d6
	goto bq
bo:
	cE = 20
	goto bp
bu:
	ec = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cP = ec
	goto bx
bv:
	cO = 20
	goto bw
by:
	ed = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cR = ed
	goto bB
bz:
	cQ = 20
	goto bA
}
func Fn3621(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, i, e, f, o, p, N, c, h, q, O, j, r, P, Q, R int32
	var S, T, l, U, V, s, W, d, t, g, X, u, v, w, x, y int32
	var z, A, n, Y, B, Z, C, aa, ab, ac, D, E, F, ad, G, ae int32
	var H, af, I, k, J, K, b int32
	_, _, _ = S, W, ad
	L = m.G0
	i = L - 16
	m.G0 = i
	e = 1
	if l0 == 20198636 {
		b = e
		goto a
	}
	if l0 == 20214836 {
		b = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 20154224 {
		b = e
		goto a
	}
	if f == 20225472 {
		b = e
		goto a
	}
	if f == 20150792 {
		b = e
		goto a
	}
	if f == 20158236 {
		b = e
		goto a
	}
	if f == 20189268 {
		b = e
		goto a
	}
	if f == 20182860 {
		b = e
		goto a
	}
	if f == 20216096 {
		goto g
	}
	if f != 20214160 {
		goto h
	}
g:
	o = 16886299
	p = 0
	N = m.G0
	c = N - 112
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, uint32(h+788)))
	if uint32(q) <= uint32(c) {
		l = p
		goto b
	}
	if uint32(c) < uint32(q+-16384) {
		l = p
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if uint32(c) < uint32(O) {
		goto i
	}
	j = h + 44
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if r != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	P = *(*int32)(unsafe.Add(a, uint32(h+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	Q = base.I32_div_s(P-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	R = *(*int32)(unsafe.Add(a, _consts[47]))
	S = Fn4108(m, h, R, 16857192, c+16)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = T + -1
j:
	l = base.B2i32(r == 0)
b:
	m.G0 = c + 112
	if l == 0 {
		goto k
	}
	b = 0
a:
	m.G0 = i + 16
	return b
c:
	G = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(ae+88)))
	if H == G {
		I = G
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = af
l:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if I == 0 {
		goto m
	}
	if k <= 1073741823 {
		goto n
	}
	b = 0
	goto a
h:
	n = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(Y+88)))
	if B == n {
		C = n
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = Z
o:
	if C != 0 {
		b = n
		goto a
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	E = Fn12692(m, D, 46)
	a = m.M
	if E != 0 {
		goto p
	}
	F = D
q:
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	ad = Fn4103(m, ab, 16859212, i)
	a = m.M
	b = aa
	goto a
k:
	d = Fn571(m, l0)
	a = m.M
	if d != 0 {
		goto r
	}
	b = 0
	goto a
i:
	U = *(*int32)(unsafe.Add(a, uint32(h+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	V = base.I32_div_s(U-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	s = c + 32
	W = Fn12657(m, s, 80, 16857148, c)
	a = m.M
	Fn4734(m, 16893317, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	t = Fn572(m, d)
	a = m.M
	if t == 0 {
		goto c
	}
	g = t
s:
	X = Fn3621(m, g)
	a = m.M
	if X != 0 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if w <= 1073741823 {
		goto u
	}
	b = 0
	goto a
t:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
e:
	A = Fn572(m, d)
	a = m.M
	if A != 0 {
		g = A
		goto s
	}
	goto c
u:
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		b = 0
		goto a
	}
	Fn2144(m, g)
	a = m.M
	b = 0
	goto a
p:
	F = E + 1
	goto q
m:
	if 1073741823 < k {
		goto f
	}
	K = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	b = e
	goto a
n:
	J = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		b = 0
		goto a
	}
	Fn2144(m, d)
	a = m.M
	b = 0
	goto a
}
func Fn3810(m *base.Module, l0 int32) int32 {
	a := m.M
	var aS, b, w, n, x, y, Z, aa, ab, z, ac, aT, ad, A, B, aU int32
	var o, C, p, D, E, ae, af, ag, F, ah, aV, ai, G, H, aj, ak int32
	var al, I, am, J, q, aW, h, d, aX, aY, aZ, a0, a1, a2, an, i int32
	var ao, ap, K, r, L, aq, ar, N, O, as, at, au, P, av, aw, j int32
	var a3, k, ax, a4, a5, a6, f, a7, ay, az, a8, a9, e, Q, aA, aB int32
	var aC, aD, ba, aE, aF, aG, bb, l, R, aH, bc, bd, be, aI, bf, bg int32
	var bh, aJ, bi, bj, s, aK, aL, bk, aM, S, bl, c, t, bm, bn, bo int32
	var u, T, v, U, V, aN, aO, aP, W, aQ, bp, aR, X, Y, bq, br int32
	var bs, bt, g int32
	_, _, _, _ = aY, a2, bd, bt
	aS = m.G0
	b = aS - 48
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = *(*int32)(unsafe.Add(a, _consts[46]))
	if w == n {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(w+172)))
	if x != 0 {
		goto o
	}
	y = w
p:
	if y != n {
		goto q
	}
	B = 1
h:
	if B == 0 {
		goto r
	}
n:
	aU = Fn3811(m, l0)
	a = m.M
	g = aU
a:
	m.G0 = b + 48
	return g
r:
	o = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = *(*int32)(unsafe.Add(a, _consts[48]))
	if C == p {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(C+172)))
	if D != 0 {
		goto t
	}
	E = C
u:
	if E != p {
		goto v
	}
	H = 1
i:
	if H == 0 {
		goto w
	}
s:
	aj = b + 44
	ak = 40
	al = b + ak
	I = b + 36
	am = 32
	J = b + am
	q = b + 28
	aW = m.G0
	h = aW - am
	m.G0 = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+ak)))
	if d != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 16801820
	aX = *(*int32)(unsafe.Add(a, _consts[4]))
	aY = Fn4103(m, aX, 16797031, h)
	a = m.M
	j = -1
b:
	m.G0 = h + 32
	if j < 0 {
		g = o
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = a3 << 2
	if k != 0 {
		goto y
	}
	e = 20275416
c:
	if e != 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aA {
		g = o
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB
	if aB != 0 {
		g = o
		goto a
	}
	Fn2144(m, Q)
	a = m.M
	g = o
	goto a
d:
	B = A
	goto h
o:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if ab < 1 {
		A = aa
		goto d
	}
	z = x + 16
	ac = ab
A:
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if aT == n {
		goto B
	}
	ad = ac + -1
	if ad == 0 {
		A = aa
		goto d
	}
	z = z + 4
	ac = ad
	goto A
C:
	A = base.B2i32(n == 20217688)
	goto d
q:
	Z = *(*int32)(unsafe.Add(a, uint32(y+128)))
	if Z != 0 {
		y = Z
		goto p
	}
	goto C
B:
	B = 1
	goto h
w:
	T = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, _consts[49]))
	if T == v {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(T+172)))
	if U != 0 {
		goto E
	}
	V = T
F:
	if V != v {
		goto G
	}
	Y = 1
j:
	if Y == 0 {
		goto H
	}
D:
	bq = Fn3811(m, l0)
	a = m.M
	g = bq
	goto a
e:
	H = G
	goto i
t:
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if ag < 1 {
		G = af
		goto e
	}
	F = D + 16
	ah = ag
I:
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if aV == p {
		goto J
	}
	ai = ah + -1
	if ai == 0 {
		G = af
		goto e
	}
	F = F + 4
	ah = ai
	goto I
K:
	G = base.B2i32(p == 20217688)
	goto e
v:
	ae = *(*int32)(unsafe.Add(a, uint32(E+128)))
	if ae != 0 {
		E = ae
		goto u
	}
	goto K
J:
	H = 1
	goto i
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+84)))
	if a0&134217728 == 0 {
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = 16801820
		*(*int32)(unsafe.Add(a, uint32(h)+20)) = 16841824
		a1 = *(*int32)(unsafe.Add(a, _consts[4]))
		a2 = Fn4103(m, a1, 16859100, h+16)
		a = m.M
		j = -1
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = an + 1
L:
	i = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if al == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = i
M:
	if I|q == 0 {
		L = -1
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	ap = 0
	if ap < ao {
		goto N
	}
	K = ap
O:
	if K < i {
		goto P
	}
	r = i - base.B2i32(i != 0)
Q:
	if I == 0 {
		L = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = r
	L = r
k:
	if J|q == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ar = 1
	if ar < aq {
		goto R
	}
	N = ar
S:
	if N < i {
		goto T
	}
	O = i
U:
	if J == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = O
V:
	if q == 0 {
		goto l
	}
	as = O - L
	at = 0
	if at < as {
		goto W
	}
	au = at
X:
	*(*int32)(unsafe.Add(a, uint32(q))) = au
l:
	if aj == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = d
	j = 0
	goto b
N:
	K = ao
	goto O
P:
	r = K
	goto Q
R:
	N = aq
	goto S
T:
	O = N
	goto U
W:
	au = as
	goto X
Y:
	P = 0
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		j = P
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		j = P
		goto b
	}
	Fn2144(m, d)
	a = m.M
	j = P
	goto b
z:
	aC = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if aC&32 == 0 {
		goto Z
	}
	if aC&64 != 0 {
		goto aa
	}
	aD = 28
ab:
	aE = e + aD
ac:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bb <= aG {
		s = aF
		goto ad
	}
	l = aE
	R = aG
ae:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aF+16+R))))
	bc = 30812
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bc)
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[50]))
	aI = 4
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(aH)>>(uint(aI)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, _consts[50]))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg+aH&15))))
	*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(bh)
	aJ = R + 1
	bi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aJ < bi {
		l = l + aI
		R = aJ
		goto ae
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	s = bj
ad:
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto m
	}
	Fn2144(m, s)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	bk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bk
	aM = 17030149
	S = 0
	bl = m.G0
	c = bl - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aM
	t = Fn4648(m, aM, S)
	a = m.M
	if t < S {
		u = S
		goto f
	}
	if t != 0 {
		goto af
	}
	u = 20198636
f:
	m.G0 = c + 16
	g = u
	goto a
y:
	ax = 1
	if !(-1 < k) {
		a4 = 0
		a5 = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, a5, 16786371)
		a = m.M
		e = a4
		goto c
	}
	if !(uint32(k) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(ax))%32)))) {
		a6 = Fn4137(m)
		a = m.M
		e = a6
		goto c
	}
	f = Fn2372(m, 20+ax*(k+1))
	a = m.M
	if f == 0 {
		a7 = Fn4137(m)
		a = m.M
		e = a7
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20225472
	ay = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = ay + 1
ag:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = k
	az = f + 16
	a8 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = a8&-256 | 4 | 64 | 32
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(f+20+k))) = uint8(a9)
	e = f
	goto c
Z:
	ba = *(*int32)(unsafe.Add(a, uint32(e+28)))
	aE = ba
	goto ac
aa:
	aD = 20
	goto ab
af:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bm
	if t == 1 {
		bn = Fn4649(m, c+8, c+4)
		a = m.M
		u = bn
		goto f
	}
	bo = Fn4650(m, c+8, c+4, 0, t)
	a = m.M
	u = bo
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[4]))
	bt = Fn4103(m, bs, 16897213, b+16)
	a = m.M
	g = br
	goto a
g:
	Y = X
	goto j
E:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if aP < 1 {
		X = aO
		goto g
	}
	W = U + 16
	aQ = aP
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(W)))
	if bp == v {
		goto ai
	}
	aR = aQ + -1
	if aR == 0 {
		X = aO
		goto g
	}
	W = W + 4
	aQ = aR
	goto ah
aj:
	X = base.B2i32(v == 20217688)
	goto g
G:
	aN = *(*int32)(unsafe.Add(a, uint32(V+128)))
	if aN != 0 {
		V = aN
		goto F
	}
	goto aj
ai:
	Y = 1
	goto j
}
func Fn3821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, K, L, N, O, P, Q, v, k, w, R, d, x, S, T, l int32
	var y, e, z, U, n, o, V, W, X, A, B, C, Y, D, E, f int32
	var F, Z, p, q, aa, ab, ac, G, H, I, r, g, s, t, u, h int32
	var J, i, j, b int32
	c = Fn3114(m, l0, 0)
	a = m.M
	if c == 0 {
		return -1
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[51]))))
	if L != 117 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[51]))))
	if O != 116 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[51]))))
	if Q != 102 {
		goto b
	}
	v = c + 3
	k = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if k == 95 {
		goto e
	}
	if k != 45 {
		d = v
		x = k
		goto f
	}
e:
	w = c + 4
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	d = w
	x = R
f:
	switch x&255 + -49 {
	case 0:
		goto g
	default:
		b = -1
	case 2:
		goto h
	case 7:
		goto i
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 0
d:
	b = 0
	goto a
b:
	r = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g == 0 {
		i = r
		j = g
		goto c
	}
	if g != r&255 {
		i = r
		j = g
		goto c
	}
	s = c + 1
	t = 17002185
j:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if h == 0 {
		i = u
		j = h
		goto c
	}
	J = 1
	if h == u&255 {
		s = s + J
		t = t + J
		goto j
	}
	i = u
	j = h
c:
	if j-i&255 != 0 {
		b = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	goto d
h:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if Y == 50 {
		goto k
	}
	b = -1
	goto a
g:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if T == 54 {
		goto l
	}
	b = -1
	goto a
i:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if S != 0 {
		b = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	goto d
l:
	l = 2
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	y = d + l
	e = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if e == 0 {
		b = l
		goto a
	}
	if e == 95 {
		goto m
	}
	if e != 45 {
		n = e
		o = y
		goto n
	}
m:
	z = d + 3
	U = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	n = U
	o = z
n:
	if n&255 == 0 {
		b = -1
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[51]))))
	if W != 101 {
		b = -1
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if X != 0 {
		b = -1
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n&255)+uint32(_consts[51]))))
	if A == 108 {
		goto o
	}
	B = -1
p:
	if A == 98 {
		goto q
	}
	C = B
r:
	b = C
	goto a
o:
	B = 2
	goto p
q:
	C = 1
	goto r
k:
	D = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	E = d + 2
	f = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if f == 0 {
		b = D
		goto a
	}
	if f == 95 {
		goto s
	}
	if f != 45 {
		p = f
		q = E
		goto t
	}
s:
	F = d + 3
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	p = Z
	q = F
t:
	if p&255 == 0 {
		b = -1
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[51]))))
	if ab != 101 {
		b = -1
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	if ac != 0 {
		b = -1
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p&255)+uint32(_consts[51]))))
	if G == 108 {
		goto u
	}
	H = -1
v:
	if G == 98 {
		goto w
	}
	I = H
x:
	b = I
	goto a
u:
	H = 4
	goto v
w:
	I = 3
	goto x
}
func Fn3824(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	switch l0 {
	case 0, 17, 19, 20, 25, 26, 31, 32, 34, 58, 60, 61, 62, 63, 67, 74, 75, 76, 80, 81, 82, 83, 84, 85, 86, 87, 88, 91, 92, 93, 96, 128, 181, 182, 196, 197, 200, 201, 237, 238, 239, 244, 252, 253, 254, 255, 256, 257, 260, 261, 262, 263, 264, 265:
		a = 0
		goto a
	case 1, 10, 36, 95, 98, 105, 157, 158, 166, 167, 168, 198, 199, 202, 203, 204, 208, 209, 233, 235, 248:
		goto b
	case 2, 3, 5, 6, 8, 13, 22, 28, 42, 52, 54, 55, 66, 68, 72, 73, 107, 109, 113, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 205, 206, 207, 234, 236, 247:
		goto c
	case 4, 7, 35, 151, 152, 153, 251:
		goto d
	case 9, 11, 12, 14, 15, 16, 18, 21, 23, 24, 27, 29, 30, 33, 37, 38, 39, 40, 51, 56, 59, 69, 70, 71, 79, 89, 90, 94, 99, 100, 101, 102, 110, 111, 112, 114, 115, 117, 118, 119, 179, 180, 183, 184, 185, 186, 187, 188, 189, 190, 191, 192, 193, 194, 195, 210, 211, 212, 213, 214, 215, 216, 217, 218, 240, 241, 242, 243, 245, 246, 258, 259, 266:
		goto e
	case 41:
		goto f
	case 43:
		goto g
	case 44, 46, 47, 48, 49, 57, 103, 116:
		goto h
	case 45:
		goto i
	case 50:
		goto j
	case 53:
		goto k
	case 64:
		goto l
	case 65:
		goto m
	case 77:
		goto n
	case 78:
		goto o
	case 97:
		goto p
	case 104:
		goto q
	case 106:
		goto r
	case 108:
		goto s
	default:
	case 144:
		goto t
	case 145:
		goto u
	case 146:
		goto v
	case 147:
		goto w
	case 148:
		goto x
	case 149:
		goto y
	case 150:
		goto z
	case 154:
		goto A
	case 155:
		goto B
	case 156:
		goto C
	case 159:
		goto D
	case 160:
		goto E
	case 161:
		goto F
	case 162:
		goto G
	case 163:
		goto H
	case 164:
		goto I
	case 165:
		goto J
	case 249:
		goto K
	case 250:
		goto L
	}
	a = -1
a:
	return a
f:
	return 5
s:
	return l1 + 1
r:
	return l1 + 1
q:
	return l1 + 1
p:
	return l1 + 2
o:
	return l1 + 1
n:
	return l1 + 1
L:
	return l1 + 3
K:
	return l1 + 2
m:
	return l1 + 1
l:
	return l1 + 4
J:
	return l1 + 2
I:
	return l1 + 2
H:
	return l1 + 2
G:
	return l1 + 2
F:
	return l1 + 2
E:
	return l1 + 2
D:
	return l1 + 2
C:
	return l1 + 3
B:
	return l1 + 3
A:
	return l1 + 3
k:
	return l1 + 3
e:
	return 1
d:
	return 4
z:
	return l1 + 2
y:
	return l1 + 2
x:
	return l1 + 2
w:
	return l1 + 2
v:
	return l1 + 2
u:
	return l1 + 2
t:
	return l1 + 2
j:
	return l1 + 2
i:
	return l1 << 1
h:
	return l1
g:
	return l1&1 | 2
b:
	return 3
c:
	return 2
}
func Fn4059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, a7, b, W, E, a8, a9, ba, F, d, X, Y, Z, bb, bc, h int32
	var u, bd, aa, ab, be, bf, bg, bh, bi, bj, ac, ad, bk, G, ae, H int32
	var af, ag, bl, ah, ai, aj, bm, ak, al, bn, am, an, ao, bo, ap, I int32
	var bp, bq, br, aq, c, v, ar, j, bs, w, bt, bu, bv, bw, k, bx int32
	var as, by, x, bz, at, J, au, bA, bB, bC, K, bD, bE, L, l, av int32
	var bF, bG, f, bH, aw, ax, y, ay, az, aA, z, N, bI, bJ, aB, n int32
	var O, bK, aC, o, g, bL, P, aD, aE, p, aF, bM, bN, bO, aG, aH int32
	var aI, bP, i, aJ, aK, bQ, Q, aL, A, aM, aN, aO, B, aP, aQ, aR int32
	var bR, bS, aS, bT, bU, bV, bW, bX, aT, R, bY, bZ, b0, q, aU, r int32
	var aV, b1, aW, aX, s, aY, aZ, a0, S, a1, T, a2, b2, a3, U, b3 int32
	var b4, b5, e int32
	var b6, a4, t, a5, b7, C, b8, a6, V, b9 int64
	_, _, _, _, _ = be, br, bW, b0, b5
	D = 0
	a7 = m.G0
	b = a7 - 64
	m.G0 = b
	if l2 == D {
		c = D
		goto g
	}
	W = -1
	if l2 == 0 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if E == 20193232 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E+84)))
	if a8&536870912 != 0 {
		goto h
	}
	a9 = Fn2627(m, E, 20193232)
	a = m.M
	if a9 != 0 {
		goto h
	}
z:
	Fn4147(m, 16960634, 4611)
	a = m.M
	F = -1
A:
	if -1 < F {
		goto B
	}
	if l3 == 0 {
		e = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = -6
	e = W
a:
	m.G0 = b + 64
	return e
g:
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if v != 0 {
		goto C
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if F == 0 {
		c = D
		goto g
	}
	d = Fn4060(m, l2)
	a = m.M
	if d != 0 {
		goto D
	}
	X = -1
	if l3 == 0 {
		e = X
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = -6
	e = X
	goto a
h:
	ba = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	F = ba
	goto A
D:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	Z = b + 48
	bb = Fn4805(m)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc < 1 {
		goto l
	}
	h = d + 16
	u = 0
E:
	bd = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	aa = Fn1868(m, l2, bd)
	a = m.M
	if aa == 0 {
		goto F
	}
	ab = Fn2359(m, 1, 24)
	a = m.M
	if ab != 0 {
		goto G
	}
	be = Fn4137(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
m:
	ac = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	if ac != -5524 {
		goto H
	}
	Fn4127(m)
	a = m.M
I:
	Fn4119(m, 16862720, 0)
	a = m.M
n:
	if u != 0 {
		goto J
	}
	an = -1
K:
	if -1 < an {
		c = d
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bo = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bo != 0 {
		goto L
	}
	Fn4070(m, d)
	a = m.M
d:
	if l3 == 0 {
		goto M
	}
	if ao != 0 {
		goto N
	}
	aq = -1
O:
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = aq
M:
	e = -1
	goto a
o:
	an = am
	goto K
l:
	am = 0
	goto o
p:
	ai = 8
	aj = d + ai
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bm + ak
	al = u + ak
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if al < bn {
		h = h + ai
		u = al
		goto E
	}
	goto l
F:
	bj = Fn4117(m)
	a = m.M
	if bj == 0 {
		goto p
	}
	goto m
G:
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	bf = Fn4805(m)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	bh = Fn4036(m, bf, aa, Y, bg)
	a = m.M
	if -1 < bh {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn2361(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto m
P:
	bk = Fn4122(m, ad)
	a = m.M
	if bk == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(Z))) = 4294967287
	goto n
H:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[53])))
	if ad != 0 {
		goto P
	}
	goto I
J:
	G = d + 12
	ae = u
Q:
	Fn4071(m, G)
	a = m.M
	H = -1
	af = 8
	ag = d + af
	bl = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bl + H
	ah = ae + H
	if ah != 0 {
		G = G + af
		ae = ah
		goto Q
	}
	am = H
	goto o
L:
	ap = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if ap == 0 {
		Fn4070(m, d)
		a = m.M
		goto d
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(ap+8)))
	I = Fn4785(m, b6)
	a = m.M
	bp = Fn4784(m)
	a = m.M
	if I == bp {
		Fn4070(m, d)
		a = m.M
		goto d
	}
	bq = Fn4784(m)
	a = m.M
	if I == bq {
		Fn4070(m, d)
		a = m.M
		goto d
	}
	br = Fn4275(m, I, 1761, d, 0)
	a = m.M
	goto d
N:
	aq = ao
	goto O
C:
	ar = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if l1 == ar {
		at = v
		goto R
	}
	j = Fn4780(m, l1, 5)
	a = m.M
	if j == 0 {
		goto q
	}
	bs = Fn5115(m)
	a = m.M
	w = j + 16
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bt | 2
	*(*int32)(unsafe.Add(a, uint32(j+108))) = bs
	bu = *(*int32)(unsafe.Add(a, _consts[54]))
	if bu != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = j
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bv | 8
q:
	bw = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if k == bw {
		goto S
	}
	bx = *(*int32)(unsafe.Add(a, uint32(k+120)))
	if bx == 0 {
		goto T
	}
	Fn4009(m, k)
	a = m.M
T:
	as = k + 16
	by = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = by & -17
	x = 0
	*(*int32)(unsafe.Add(a, uint32(k+32))) = x
	*(*int32)(unsafe.Add(a, _consts[13])) = x
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	bz = *(*int32)(unsafe.Add(a, uint32(k+8)))
	Fn4269(m, bz, k, x)
	a = m.M
S:
	if j == 0 {
		goto U
	}
	Fn4781(m, j)
	a = m.M
U:
	at = j
R:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = J
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	au = base.B2i32(l1 != ar)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = a4
	bA = *(*int32)(unsafe.Add(a, uint32(l1+3704)))
	if bA == J {
		goto V
	}
	bB = *(*int32)(unsafe.Add(a, _consts[55]))
	Fn4116(m, bB, 16903935)
	a = m.M
	L = -1
r:
	if 0 <= L {
		goto W
	}
	aB = -4
X:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = b + 48
	if O != 0 {
		goto Z
	}
	o = 0
aa:
	g = Fn4110(m, n)
	a = m.M
	if o == 0 {
		goto s
	}
	if g == 0 {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	if bL != -4 {
		goto t
	}
	P = 0
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		i = P
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		i = P
		goto b
	}
	Fn2144(m, g)
	a = m.M
	i = P
b:
	if o == 0 {
		goto u
	}
	if i != 0 {
		goto u
	}
	aJ = 8
	aK = b + aJ
	*(*int32)(unsafe.Add(a, uint32(b+4))) = aK
	b7 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = b7
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(n+aJ)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aL = l0 + 24
	A = *(*int32)(unsafe.Add(a, uint32(aL)))
	if A == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto i
	}
	Fn2144(m, A)
	a = m.M
i:
	aO = l0 + 28
	B = *(*int32)(unsafe.Add(a, uint32(aO)))
	if B == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		goto j
	}
	Fn2144(m, B)
	a = m.M
j:
	aR = l0 + 20
	bR = *(*int32)(unsafe.Add(a, uint32(aR)))
	if bR == 0 {
		goto ab
	}
	bS = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	Fn4767(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
ab:
	aS = l0 + 8
	bT = *(*int32)(unsafe.Add(a, uint32(aS)))
	bU = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bT == bU {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 0
	Fn4760(m, Q)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(aS)))
	bW = Fn4806(m, bV)
	a = m.M
	Fn4791(m, Q)
	a = m.M
ac:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	if c == 0 {
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bX != 0 {
		goto ad
	}
	Fn4070(m, c)
	a = m.M
c:
	q = Fn4067(m, b, i)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	r = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if r == aU {
		goto ae
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if aV == 0 {
		goto v
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b1 == 0 {
		goto v
	}
	Fn2361(m, aV)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if aW == 0 {
		goto af
	}
	Fn2361(m, aW)
	a = m.M
af:
	aX = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if aX == 0 {
		goto ag
	}
	Fn2361(m, aX)
	a = m.M
ag:
	s = b + 20
	aY = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if aY == 0 {
		goto ah
	}
	Fn2361(m, aY)
	a = m.M
ah:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(s))) = a6
	aZ = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if aZ == 0 {
		goto ai
	}
	Fn2361(m, aZ)
	a = m.M
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if a0 == 0 {
		goto aj
	}
	Fn2361(m, a0)
	a = m.M
aj:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(s))) = V
	S = -1
	if q == 0 {
		e = S
		goto a
	}
	if l3 == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = q
	e = S
	goto a
al:
	b2 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if b2 != 0 {
		goto am
	}
	Fn4070(m, c)
	a = m.M
e:
	e = 0
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	if c == 0 {
		e = J
		goto a
	}
	l = b + 48
	av = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if bF != 0 {
		z = av
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	f = Fn4773(m, bG)
	a = m.M
	bH = Fn4774(m, f)
	a = m.M
	if -1 < bH {
		goto an
	}
	if f == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto k
	}
	Fn2144(m, f)
	a = m.M
k:
	if l == 0 {
		z = -1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967291
	N = -1
w:
	if N < 0 {
		goto Y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bJ = Fn4064(m, c, bI)
	a = m.M
	if 0 <= bJ {
		goto al
	}
	aB = -6
	goto X
V:
	bC = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if K == bC {
		goto ao
	}
	bD = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if bD == l1 {
		goto ap
	}
	bE = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4116(m, bE, 16866224)
	a = m.M
	L = -1
	goto r
ao:
	Fn4734(m, 16888661, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(l1+3704))) = K
	L = 0
	goto r
f:
	N = z
	goto w
an:
	y = Fn2105(m, f)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto x
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto x
	}
	Fn2144(m, f)
	a = m.M
x:
	if y != 0 {
		goto aq
	}
	if l == 0 {
		z = -1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967291
	N = -1
	goto w
aq:
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aA + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = y
	z = av
	goto f
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(O)))
	if bK == -1 {
		goto as
	}
	aC = O
at:
	o = aC
	goto aa
as:
	aC = 0
	goto at
t:
	p = Fn4050(m, b+20, g)
	a = m.M
	if p == 0 {
		goto au
	}
	aF = b + 8
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	bN = Fn4121(m, n, bM)
	a = m.M
	if bN != 0 {
		goto av
	}
	a5 = 4294967294
aw:
	*(*int64)(unsafe.Add(a, uint32(aF))) = a5
	*(*int32)(unsafe.Add(a, uint32(b+4))) = aF
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(n+8)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bO
	Fn4127(m)
	a = m.M
au:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto y
	}
	Fn2144(m, g)
	a = m.M
y:
	aI = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if aI == 0 {
		i = p
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if bP == 0 {
		i = p
		goto b
	}
	Fn4119(m, p, 0)
	a = m.M
	i = p
	goto b
s:
	if g != 0 {
		goto t
	}
	i = 0
	goto b
av:
	a5 = 4294967293
	goto aw
ad:
	aT = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aT == 0 {
		Fn4070(m, c)
		a = m.M
		goto c
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(aT+8)))
	R = Fn4785(m, b8)
	a = m.M
	bY = Fn4784(m)
	a = m.M
	if R == bY {
		Fn4070(m, c)
		a = m.M
		goto c
	}
	bZ = Fn4784(m)
	a = m.M
	if R == bZ {
		Fn4070(m, c)
		a = m.M
		goto c
	}
	b0 = Fn4275(m, R, 1761, c, 0)
	a = m.M
	goto c
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		e = S
		goto a
	}
	T = -1
	a2 = a1 + T
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		e = T
		goto a
	}
	Fn2144(m, q)
	a = m.M
	e = T
	goto a
am:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if a3 == 0 {
		Fn4070(m, c)
		a = m.M
		goto e
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(a3+8)))
	U = Fn4785(m, b9)
	a = m.M
	b3 = Fn4784(m)
	a = m.M
	if U == b3 {
		Fn4070(m, c)
		a = m.M
		goto e
	}
	b4 = Fn4784(m)
	a = m.M
	if U == b4 {
		Fn4070(m, c)
		a = m.M
		goto e
	}
	b5 = Fn4275(m, U, 1761, c, 0)
	a = m.M
	goto e
}
func Fn4236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, f, g, c, h, r, s, t, d, u, i, v, j, w, k, x int32
	var y, z, l, n, o, p, b, e int32
	q = m.G0
	f = q - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = g + 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch h + -40 {
	case 0:
		goto c
	case 1:
		e = 16901758
		goto b
	default:
	case 26, 27, 28, 32, 33, 35, 36, 43, 45, 49, 58, 59, 60, 62, 64, 65, 67, 68, 70, 72:
		goto g
	case 39:
		goto h
	case 61:
		goto i
	case 75, 79, 81, 82:
		d = c
		goto d
	}
e:
	e = 16997434
b:
	m.G0 = f + 16
	return e
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	e = 0
	goto b
c:
	l = 16901797
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch o + -41 {
	case 0:
		goto j
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto k
	case 17, 18:
		e = l
		goto b
	default:
	}
	if o == 0 {
		e = l
		goto b
	}
k:
	p = Fn4236(m, f+12, l1)
	a = m.M
	if p == 0 {
		goto c
	}
	e = p
	goto b
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch w + -33 {
	case 0:
		goto l
	default:
	case 5:
		goto m
	}
	if l1 == 0 {
		b = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 4
	b = c
	goto a
f:
	b = d + 1
	goto a
n:
	if i&255 != 35 {
		goto o
	}
	if l1 == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 4
p:
	b = d + 1
	goto a
d:
	if l1 == 0 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 4
q:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h != 119 {
		goto n
	}
	if i&255 == 42 {
		goto f
	}
	goto e
i:
	if l1 == 0 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 4
r:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 1 < uint32((t+-115)&255) {
		goto e
	}
	d = g + 2
	goto d
g:
	if l1 == 0 {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 4
	b = c
	goto a
o:
	j = h + -115
	if 7 < uint32(j) {
		b = d
		goto a
	}
	if int32(1)<<(uint(j)%32)&209 == 0 {
		b = d
		goto a
	}
	if i&255 != 42 {
		b = d
		goto a
	}
	goto f
m:
	if l1 == 0 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + 8
s:
	b = g + 2
	goto a
l:
	k = g + 2
	if l1 == 0 {
		b = k
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 8
	b = k
	goto a
j:
	b = n + 1
	goto a
}
func Fn4242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, z, ao, o, A, p, q, ap, aq, B, ar, C, as, D, at int32
	var au, E, F, av, G, H, aw, ax, I, J, K, L, ay, az, aA, i int32
	var f, n, N, O, P, Q, j, d, R, aB, g, r, S, k, T, aC int32
	var U, s, l, V, h, aD, t, aE, W, X, Y, Z, aa, ab, u, v int32
	var ac, ad, ae, e, w, af, ag, c, ah, ai, x, y, aF, aj, ak, aG int32
	var al, am, aH, aI int32
	_, _, _ = ax, aG, aH
	an = m.G0
	b = an - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if l0 != 0 {
		goto k
	}
	z = l1 + 8
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	if ao < 1 {
		goto d
	}
	o = l1 + 16
	A = 0
l:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	q = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	ap = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+87))))
	if aq&16 == 0 {
		goto e
	}
	B = Fn577(m, l2, p)
	a = m.M
	if B < 1 {
		I = B
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if q < ar {
		o = o + 4
		A = q
		goto l
	}
d:
	if l3 != 0 {
		goto m
	}
	G = 16879930
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	if l3 != 0 {
		goto o
	}
	H = 17063712
p:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	ax = Fn4103(m, aw, 16856559, b+32)
	a = m.M
a:
	m.G0 = b + 48
	return
e:
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aI, 16839262)
	a = m.M
	goto a
f:
	if I != 0 {
		goto a
	}
	if l2 != 0 {
		goto q
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(K+88)))
	if L == J {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if ay != 0 {
		j = J
		goto c
	}
r:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, K, aA, 16920368)
	a = m.M
	d = az
g:
	if d == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aB = m.G0
	g = aB - 16
	m.G0 = g
	r = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 749 < r {
		c = 0
		goto b
	}
	S = Fn3114(m, R, g+12)
	a = m.M
	if S != 0 {
		goto s
	}
	c = 0
b:
	m.G0 = g + 16
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto h
	}
	Fn2144(m, d)
	a = m.M
h:
	if l3 != 0 {
		goto t
	}
	x = 17063712
u:
	if l3 != 0 {
		goto v
	}
	y = 16879930
w:
	aF = 0
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c == aF {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	aG = Fn4103(m, aj, 16996387, b+16)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
k:
	C = 0
	as = Fn1785(m, l0, b+44, b+40, C, C)
	a = m.M
	if as == 0 {
		goto d
	}
y:
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	at = *(*int32)(unsafe.Add(a, uint32(D+4)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+87))))
	if au&16 == 0 {
		goto e
	}
	E = Fn577(m, l2, D)
	a = m.M
	if E <= 0 {
		I = E
		goto f
	}
	F = 0
	av = Fn1785(m, l0, b+44, b+40, F, F)
	a = m.M
	if av != 0 {
		goto y
	}
	goto d
m:
	G = l3
	goto n
o:
	H = 17040221
	goto p
c:
	d = j
	goto g
q:
	i = 0
	f = Fn1558(m, i)
	a = m.M
	if f == i {
		j = i
		goto c
	}
	n = Fn1575(m, f, l2)
	a = m.M
	if n != 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		j = i
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		j = i
		goto c
	}
	Fn2144(m, f)
	a = m.M
	d = 0
	goto g
z:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto i
	}
	Fn2144(m, n)
	a = m.M
i:
	j = f
	goto c
s:
	k = Fn2362(m, 160)
	a = m.M
	if k == 0 {
		goto A
	}
	T = 0
	if !(T < r) {
		Fn2365(m, k)
		a = m.M
		c = T
		goto b
	}
	U = 0
	s = U
	l = U
	V = r
	h = 2147483647
B:
	aD = *(*int32)(unsafe.Add(a, uint32(d+12)))
	t = *(*int32)(unsafe.Add(a, uint32(aD+s)))
	aE = Fn3166(m, R, t)
	a = m.M
	if aE != 0 {
		e = l
		w = h
		goto j
	}
	W = Fn3114(m, t, g+8)
	a = m.M
	if W == 0 {
		goto C
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = 6
	aa = base.I32_div_s((Y+X)<<1+Z, Z)
	ab = h + -1
	if aa < ab {
		goto D
	}
	u = ab
E:
	v = Fn5261(m, S, X, W, Y, u, k)
	a = m.M
	if u < v {
		e = l
		w = h
		goto j
	}
	ac = base.B2i32(l == 0) | base.B2i32(v < h)
	if ac != 0 {
		goto F
	}
	ad = h
G:
	if ac != 0 {
		goto H
	}
	ae = l
I:
	e = ae
	w = ad
j:
	af = V + -1
	if af != 0 {
		s = s + 4
		l = e
		V = af
		h = w
		goto B
	}
	Fn2365(m, k)
	a = m.M
	if e != 0 {
		goto J
	}
	c = 0
	goto b
A:
	aC = Fn4137(m)
	a = m.M
	c = aC
	goto b
C:
	Fn2365(m, k)
	a = m.M
	c = 0
	goto b
D:
	u = aa
	goto E
F:
	ad = v
	goto G
H:
	ae = t
	goto I
J:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
	c = e
	goto b
t:
	x = 17040221
	goto u
v:
	y = l3
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	aH = Fn4103(m, aj, 17050237, b)
	a = m.M
	goto a
}
func Fn4968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, aa, d, b, B, ab, ac, C, j, D, ad, q, ae, E, r, F int32
	var af, ag, ah, ai, aj, t, G, k, u, ak, al, am, an, e, H, I int32
	var J, ao, ap, aq, ar, K, v, L, as, N, at, O, au, w, av, aw int32
	var P, Q, R, ax, ay, x, f, h, y, S, az, aA, aB, l, T, U int32
	var V, aC, n, aD, aE, aF, aG, aH, z, g, i, A, W, aI, aJ, aK int32
	var o, X, Y, Z, aL, p, aM, aN, aO, c int32
	var aP, aQ, aR, aS, aT, aU int64
	s = 0
	aa = m.G0
	d = aa - 48
	m.G0 = d
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aQ
	b = Fn4963(m, l0, l1, l2, l3, d+32)
	a = m.M
	if b == s {
		c = s
		goto a
	}
	B = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ac = Fn1567(m, ab, b)
	a = m.M
	if ac < B {
		e = B
		goto b
	}
	C = l0 + 4
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	if j == 0 {
		goto e
	}
	D = 64
	ad = *(*int32)(unsafe.Add(a, uint32(j+D)))
	*(*int32)(unsafe.Add(a, uint32(b+D))) = ad
	q = *(*int32)(unsafe.Add(a, uint32(j+36)))
	if q == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if ae == 1 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = q
e:
	*(*int32)(unsafe.Add(a, uint32(C))) = b
	r = 1
	F = *(*int32)(unsafe.Add(a, uint32(b+40)))
	af = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	if ag&r == 0 {
		goto k
	}
	if F == 3 {
		e = r
		goto b
	}
k:
	if F != 2 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = ah
l:
	if j == 0 {
		e = r
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j+28)))
	aj = Fn1567(m, ai, b)
	a = m.M
	if -1 < aj {
		e = r
		goto b
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = t
	G = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	k = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if k == t {
		e = t
		goto b
	}
	u = 0
	ak = Fn1573(m, G, k+-1, k, u)
	a = m.M
	if k == 1 {
		e = u
		goto b
	}
	if ak < 0 {
		e = u
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	an = *(*int32)(unsafe.Add(a, uint32(am+k<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = an
	e = 0
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	if e == 0 {
		c = s
		goto a
	}
	J = 1
	if 6 < uint32(l2) {
		c = J
		goto a
	}
	if int32(1)<<(uint(l2)%32)&88 == 0 {
		c = J
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l4)))
	K = 16966298
	v = 0
	L = *(*int32)(unsafe.Add(a, _consts[57]))
	if L&64 == v {
		w = v
		goto g
	}
	as = Fn12685(m, K)
	a = m.M
	N = *(*int32)(unsafe.Add(a, _consts[58]))
	if as != N {
		w = v
		goto g
	}
	if L&32 == 0 {
		goto m
	}
	O = 20275460
n:
	au = Fn12675(m, O, K, N)
	a = m.M
	w = base.B2i32(au == 0)
g:
	if w == 0 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, av, 16966257)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = 1
	Fn4157(m, aw, ar, ap+P, aq, ao+P)
	a = m.M
p:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = x
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	h = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if h == x {
		c = x
		goto a
	}
	y = 0
	S = h + -1
	az = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+87))))
	if aA&2 != 0 {
		goto q
	}
	Fn4147(m, 16960581, 1095)
	a = m.M
	n = -1
c:
	if h == 1 {
		c = y
		goto a
	}
	if n < 0 {
		c = y
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+h<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = aF
r:
	c = 0
a:
	m.G0 = d + 48
	return c
s:
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aU
	aH = Fn4969(m, l0, 20275440, 16, aG, d)
	a = m.M
	if aH != 0 {
		c = 1
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = z
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	i = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if i == z {
		c = z
		goto a
	}
	A = 0
	W = i + -1
	aI = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+87))))
	if aJ&2 != 0 {
		goto t
	}
	Fn4147(m, 16960581, 1095)
	a = m.M
	p = -1
d:
	if i == 1 {
		c = A
		goto a
	}
	if p < 0 {
		c = A
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+i<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = aO
	goto r
o:
	Q = 4
	R = l0 + Q
	ax = *(*int32)(unsafe.Add(a, uint32(R)))
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aS
	ay = Fn4969(m, l0, 20275440, Q, ax, d+16)
	a = m.M
	if ay != 0 {
		goto s
	}
	goto p
m:
	at = *(*int32)(unsafe.Add(a, _consts[59]))
	O = at
	goto n
q:
	if f != y {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f+8)))
	l = Fn1569(m, f, 0, aB)
	a = m.M
	if l != 0 {
		goto v
	}
	n = -1
	goto c
h:
	n = T
	goto c
u:
	aC = Fn1574(m, f, S, h, 0)
	a = m.M
	n = aC
	goto c
v:
	T = Fn1574(m, f, S, h, l)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto h
	}
	Fn2144(m, l)
	a = m.M
	n = T
	goto c
t:
	if g != A {
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g+8)))
	o = Fn1569(m, g, 0, aK)
	a = m.M
	if o != 0 {
		goto x
	}
	p = -1
	goto d
i:
	p = X
	goto d
w:
	aL = Fn1574(m, g, W, i, 0)
	a = m.M
	p = aL
	goto d
x:
	X = Fn1574(m, g, W, i, o)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto i
	}
	Fn2144(m, o)
	a = m.M
	p = X
	goto d
}
func Fn6183(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, N, O, P, d, q, c, w, Q, R, e, l, b, S, T, i int32
	var U, V, W, X, Y, Z, aa, n, ab, ac, ad, ae, af, ag, ah, r int32
	var x, ai, aj, y, ak, s, z, A, B, al, o, g, am, p, C, an int32
	var ao, D, ap, aq, E, ar, as, at, au, j, t, h, av, aw, ax, ay int32
	var F, G, H, az, aA, I, aB, u, k, aC, J, K, L, f int32
	var aD, aE, aF, aG int64
	_, _, _, _, _, _ = O, R, T, Y, af, at
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if v == 20198044 {
		goto e
	}
	N = Fn2627(m, v, 20198044)
	a = m.M
	if N != 0 {
		goto e
	}
	O = Fn4136(m)
	a = m.M
	d = 0
k:
	q = 0
	c = Fn4339(m, 2808, 2809, q, 2810, q)
	a = m.M
	if c == q {
		goto l
	}
	w = c + 12
	e = 17597296
	l = 17000339
m:
	b = Fn2362(m, 36)
	a = m.M
	if b != 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	T = Fn1132(m, S)
	a = m.M
b:
	Fn4343(m, c)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	return -1
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = P
	goto k
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	B = 0
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	o = Fn4149(m, 16863435, al, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+4))) = o
	g = -1
	if o == B {
		f = g
		goto a
	}
	am = m.G0
	p = am - 16
	m.G0 = p
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if C == 20198044 {
		goto f
	}
	an = Fn2627(m, C, 20198044)
	a = m.M
	if an != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ao, 16923486)
	a = m.M
	j = -1
c:
	m.G0 = p + 16
	if j < 0 {
		f = g
		goto a
	}
	t = 0
	h = Fn2642(m, t, 20453348, t, l0, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = h
	if h == 0 {
		f = g
		goto a
	}
	av = Fn2608(m, h)
	a = m.M
	if av != 0 {
		goto g
	}
	aw = Fn2678(m, h)
	a = m.M
	if 0 <= aw {
		goto g
	}
	F = -1
q:
	if F < 0 {
		f = g
		goto a
	}
	G = 16864921
	H = Fn12685(m, G)
	a = m.M
	if -1 < H {
		goto r
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aA, 16900328)
	a = m.M
	u = az
s:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = u
	if u == 0 {
		f = g
		goto a
	}
	k = Fn1648(m, 2048)
	a = m.M
	aC = Fn4654(m, l0, 16989834, k)
	a = m.M
	if k == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
d:
	if aC < 0 {
		f = g
		goto a
	}
	L = 0
	*(*uint16)(unsafe.Add(a, uint32(d+16))) = uint16(L)
	f = L
a:
	return f
l:
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = Fn1132(m, Q)
	a = m.M
	goto o
n:
	aD = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	i = b + 32
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	V = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, l)
	a = m.M
	if V != 0 {
		goto h
	}
	W = Fn4336(m, c, l, b)
	a = m.M
	if -1 < W {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = Fn1132(m, X)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if Z != 0 {
		goto b
	}
	Fn2365(m, b)
	a = m.M
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if n == 0 {
		r = l
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, n)
	a = m.M
	if ac != 0 {
		goto j
	}
	ad = Fn4336(m, c, n, b)
	a = m.M
	if -1 < ad {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	af = Fn1132(m, ae)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if ag != 0 {
		goto b
	}
	Fn2365(m, b)
	a = m.M
	goto b
t:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
	goto h
i:
	x = Fn12685(m, r)
	a = m.M
	if -1 < x {
		goto v
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aj, 16900328)
	a = m.M
	s = ai
w:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = s
	if s == 0 {
		goto b
	}
	z = e + 36
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		goto p
	}
	e = z
	l = A
	goto m
j:
	r = n
	goto i
u:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ah + 1
	goto j
v:
	y = 0
	ak = Fn3050(m, r, x, 1, y, y)
	a = m.M
	s = ak
	goto w
f:
	if o != 0 {
		goto x
	}
	D = -1
	ap = Fn4117(m)
	a = m.M
	if ap != 0 {
		j = D
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aq, 16986391)
	a = m.M
	j = D
	goto c
x:
	E = Fn2105(m, l0)
	a = m.M
	if E == 0 {
		ar = *(*int32)(unsafe.Add(a, _consts[6]))
		as = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(p))) = as
		at = Fn4103(m, ar, 16964383, p)
		a = m.M
		j = -1
		goto c
	}
	au = Fn1870(m, E, 16863441, o)
	a = m.M
	j = au
	goto c
g:
	ax = Fn2619(m, h)
	a = m.M
	ay = Fn4654(m, l0, ax, h)
	a = m.M
	F = ay
	goto q
r:
	I = 0
	aB = Fn3050(m, G, H, 1, I, I)
	a = m.M
	u = aB
	goto s
}
func Fn6366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aG, aH, aI, aJ, g, aK, C, D, aL, aM, aN, aO, aP, E, o, p int32
	var F, aQ, d, aR, b, G, H, I, J, aS, aT, q, K, aU, f, aV int32
	var L, N, r, c, O, P, Q, R, aW, S, T, aX, s, U, V, W int32
	var X, Y, Z, aY, aa, ab, aZ, t, ac, ad, ae, h, a0, af, i, a1 int32
	var a2, e, a3, ag, ah, u, ai, j, aj, ak, v, al, w, am, an, ao int32
	var k, ap, a4, aq, a5, x, ar, a6, y, as, at, au, av, z, aw, l int32
	var a7, A, ax, a8, B, ay, a9, az, aA, aB, ba, aC, aD, aE, aF, n int32
	_, _, _, _ = aO, aV, a3, a6
	if l3 != 0 {
		goto k
	}
	if l4 == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if aG == 0 {
		goto e
	}
k:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aI, 16806118)
	a = m.M
	return aH
e:
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if aK&2 != 0 {
		goto l
	}
	D = 16917258
m:
	aL = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[4]))
	aO = Fn4103(m, aN, D, g)
	a = m.M
	E = aM
n:
	m.G0 = g + 16
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if F == p {
		d = p
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	d = aQ
o:
	aR = *(*int32)(unsafe.Add(a, uint32(E+52)))
	b = Fn4220(m, aR)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = G + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = o
	H = *(*int32)(unsafe.Add(a, _consts[60]))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 20198636
	I = *(*int32)(unsafe.Add(a, _consts[60]))
	if 1073741823 < I {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = I + 1
r:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = J
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 20198636
	Fn4215(m, b)
	a = m.M
	if d == J {
		r = b
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aS != 20190240 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aT == 0 {
		r = b
		goto c
	}
s:
	q = Fn2362(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	if q == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		f = q
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
	aU = *(*int32)(unsafe.Add(a, uint32(b+20)))
	f = aU
u:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f+12))) = f + 16
	*(*int64)(unsafe.Add(a, uint32(f+4))) = 17179869184
	c = b
v:
	if c == 0 {
		n = p
		goto b
	}
	O = l0 + 12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = P & -2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		S = P
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	S = aW
w:
	T = c + 12
	aX = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	s = aX & -2
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = V
	if V != 0 {
		goto f
	}
	Fn2144(m, s)
	a = m.M
f:
	W = l0 + 16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = X & -2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		aa = X
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z + 1
	aY = *(*int32)(unsafe.Add(a, uint32(W)))
	aa = aY
x:
	ab = c + 16
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	t = aZ & -2
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	if ad != 0 {
		goto g
	}
	Fn2144(m, t)
	a = m.M
g:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if ae == 0 {
		goto y
	}
	h = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = c + 20
	i = *(*int32)(unsafe.Add(a, uint32(af)))
	if i == h {
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ah = a1
	u = i
	ai = a2
A:
	j = ai + a0
	if j <= ah {
		goto h
	}
	aj = 3
	if j < 9 {
		goto B
	}
	ak = 6
C:
	v = j>>(uint(aj)%32) + j + ak
	if 536870911 < uint32(v) {
		goto i
	}
	al = 1
	if uint32(al) < uint32(v) {
		goto D
	}
	w = al
E:
	am = w << 2
	an = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if an == u+16 {
		goto F
	}
	ao = Fn2364(m, an, am)
	a = m.M
	if ao != 0 {
		x = ao
		goto d
	}
i:
	a6 = Fn4137(m)
	a = m.M
	y = -1
j:
	if y < 0 {
		goto G
	}
	as = l0 + 20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if au < 1 {
		goto H
	}
	av = 0
	z = at
	aw = av
	l = av
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(z+12)))
	A = *(*int32)(unsafe.Add(a, uint32(a7+l)))
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		B = z
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ax + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(as)))
	B = a8
J:
	ay = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	*(*int32)(unsafe.Add(a, uint32(a9+l))) = A
	az = 4
	aA = aw + 1
	aB = *(*int32)(unsafe.Add(a, uint32(B+az)))
	if aA < aB {
		z = B
		aw = aA
		l = l + az
		goto I
	}
	aC = aB
	aD = ay
K:
	*(*int32)(unsafe.Add(a, uint32(aD+4))) = aC
y:
	return c
L:
	aP = *(*int32)(unsafe.Add(a, uint32(C+12)))
	E = aP
	goto n
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if C != 0 {
		goto L
	}
	D = 16923433
	goto m
b:
	return n
c:
	c = r
	goto v
a:
	r = 0
	goto c
t:
	aV = Fn4137(m)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
G:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		n = h
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		n = h
		goto b
	}
	Fn2144(m, c)
	a = m.M
	n = h
	goto b
z:
	e = Fn2362(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af))) = e
	if e == 0 {
		a3 = Fn4137(m)
		a = m.M
		y = -1
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = e + 16
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ag
	ah = ag
	u = e
	ai = 0
	goto A
h:
	y = 0
	goto j
B:
	ak = aj
	goto C
D:
	w = v
	goto E
d:
	ar = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = x
	*(*int32)(unsafe.Add(a, uint32(ar+8))) = w
	goto h
F:
	k = Fn2362(m, am)
	a = m.M
	if k == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = a4 << 2
	if aq == 0 {
		x = k
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	base.MemoryCopy(m, k, a5, aq)
	x = k
	goto d
H:
	ba = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aC = au
	aD = ba
	goto K
}
func Fn6546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, au, Q, c, av, g, R, aw, ax, ay, az, aA, aB, S, aC, b int32
	var d, T, aD, h, aE, y, aF, U, V, z, W, X, aG, A, aH, Y int32
	var aI, aJ, aK, aL, i, Z, aM, aN, aO, aa, aP, aQ, aR, ab, aS, B int32
	var ac, ad, ae, e, C, j, D, E, F, k, af, l, n, G, o, H int32
	var I, J, p, ag, q, r, K, s, L, N, O, t, ah, u, v, w int32
	var ai, aT, aU, aj, aV, P, ak, al, aW, am, an, ao, ap, aq, ar, as int32
	var at, f int32
	_, _ = aL, aN
	x = 0
	au = m.G0
	Q = 16
	c = au - Q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	av = m.G0
	g = av - Q
	m.G0 = g
	if l1 == x {
		goto b
	}
	R = 4
	aw = *(*int32)(unsafe.Add(a, uint32(l1+R)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+87))))
	if ax&R == 0 {
		goto b
	}
	if l2 == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+84)))
	if az&536870912 == 0 {
		goto b
	}
n:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	aA = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aB = Fn4235(m, l1+16, aA, l2, 0, 16872063, 20461304, g+12)
	a = m.M
	S = aB
o:
	m.G0 = g + 16
	if S == 0 {
		f = x
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if b != 0 {
		goto p
	}
	f = 0
a:
	m.G0 = c + 16
	return f
b:
	Fn4147(m, 16961155, 1435)
	a = m.M
	S = 0
	goto o
p:
	d = Fn2166(m, l0, 16960379)
	a = m.M
	if d == 0 {
		goto c
	}
	T = 20460100
	aD = m.G0
	h = aD - 16
	m.G0 = h
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aE&2 == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if y == 0 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y+44)))
	if aF == T {
		i = y
		goto i
	}
q:
	U = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	V = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if V < 2 {
		goto h
	}
	z = U + 20
	W = V + -1
r:
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(X+85))))
	if aG&2 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(X+448)))
	if A == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A+44)))
	if aH == T {
		i = A
		goto i
	}
j:
	Y = W + -1
	if Y != 0 {
		z = z + 4
		W = Y
		goto r
	}
h:
	aI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[4]))
	aL = Fn4103(m, aK, 16923199, h)
	a = m.M
	i = aJ
i:
	m.G0 = h + 16
	Z = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if Z == 20198044 {
		goto k
	}
	aM = Fn2627(m, Z, 20198044)
	a = m.M
	if aM != 0 {
		goto k
	}
	aN = Fn4136(m)
	a = m.M
	aa = 0
s:
	aP = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	if aP == aQ {
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aR, 16917665)
	a = m.M
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		goto l
	}
	Fn2144(m, b)
	a = m.M
l:
	if d != 0 {
		goto u
	}
	f = 0
	goto a
m:
	Fn2144(m, d)
	a = m.M
	f = at
	goto a
k:
	aO = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aa = aO
	goto s
t:
	ab = 8
	aS = *(*int32)(unsafe.Add(a, uint32(d+ab)))
	*(*int32)(unsafe.Add(a, uint32(b+ab))) = aS
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
v:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ad
	*(*int32)(unsafe.Add(a, uint32(b+36))) = B
	ae = 1
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == ad {
		w = ae
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if j == 0 {
		l = C
		n = j
		goto e
	}
	if j != C&255 {
		l = C
		n = j
		goto e
	}
	D = e + 1
	E = 16798101
w:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if k == 0 {
		l = F
		n = k
		goto e
	}
	af = 1
	if k == F&255 {
		D = D + af
		E = E + af
		goto w
	}
	l = F
	n = k
e:
	if n-l&255 == 0 {
		w = ae
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o == 0 {
		q = G
		r = o
		goto f
	}
	if o != G&255 {
		q = G
		r = o
		goto f
	}
	H = e + 1
	I = 16916141
x:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if p == 0 {
		q = J
		r = p
		goto f
	}
	ag = 1
	if p == J&255 {
		H = H + ag
		I = I + ag
		goto x
	}
	q = J
	r = p
f:
	if r-q&255 != 0 {
		goto y
	}
	w = 2
d:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = w
z:
	ak = *(*int32)(unsafe.Add(a, uint32(b+8)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	if al == 0 {
		goto A
	}
	aW = m.T0[al].(func(*base.Module, int32, int32) int32)(m, b+12, ak)
	a = m.M
	if aW != 0 {
		goto c
	}
A:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		f = b
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an == 0 {
		at = b
		goto m
	}
	f = b
	goto a
B:
	ai = Fn12685(m, e)
	a = m.M
	if -1 < ai {
		goto C
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aU, 16900328)
	a = m.M
	P = aT
D:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = P
	if P == 0 {
		goto c
	}
	goto z
y:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if s == 0 {
		u = K
		v = s
		goto g
	}
	if s != K&255 {
		u = K
		v = s
		goto g
	}
	L = e + 1
	N = 16936859
E:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if t == 0 {
		u = O
		v = t
		goto g
	}
	ah = 1
	if t == O&255 {
		L = L + ah
		N = N + ah
		goto E
	}
	u = O
	v = t
g:
	if v-u&255 != 0 {
		goto B
	}
	w = 3
	goto d
C:
	aj = 0
	aV = Fn3050(m, e, ai, 1, aj, aj)
	a = m.M
	P = aV
	goto D
u:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		f = 0
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	as = 0
	if ar != 0 {
		f = as
		goto a
	}
	at = as
	goto m
}
func Fn6657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, am, b, an, Q, ao, ap, aq, ar, n, as, at, au, r, s, av int32
	var R, aw, S, f, t, u, T, v, w, ax, U, ay, g, x, V, az int32
	var aA, aB, aC, aD, aE, y, W, aF, h, aG, z, A, aH, X, aI, i int32
	var B, Y, aJ, aK, aL, aM, aN, aO, C, Z, D, E, aP, j, aQ, F int32
	var G, aR, aa, aS, k, H, ab, aT, aU, aV, aW, aX, aY, I, ac, aZ int32
	var a0, ad, ae, c, a1 int32
	var l, d, af, J, o, K, ag, e, ah, ai, L, aj, N, p, O, ak int64
	var q, al int64
	P = 0
	l = 0
	am = m.G0
	b = am - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	if uint32(l2+-1) < 2 {
		goto s
	}
	an = Fn4245(m, 16893062, l2, 1, 2)
	a = m.M
	if an == 0 {
		c = P
		goto a
	}
s:
	Q = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = Fn516(m, ao, b, Q)
	a = m.M
	if ap != 0 {
		c = Q
		goto a
	}
	if l2 < 2 {
		f = 0
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ar = m.G0
	n = ar - 16
	m.G0 = n
	as = Fn1653(m, aq, n+12)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if at == 0 {
		r = as
		goto t
	}
	au = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, au, 16791302)
	a = m.M
	r = -1
t:
	m.G0 = n + 16
	if r != -1 {
		f = r
		goto g
	}
	s = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, uint32(av+88)))
	if R == s {
		S = s
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = aw
u:
	if S != 0 {
		c = s
		goto a
	}
	f = -1
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	if 0 < d {
		goto v
	}
	T = 0
	v = u
	w = t
w:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	ax = Fn6647(m, l0, 1, 3253, b+48, d)
	a = m.M
	if ax < 0 {
		c = T
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ay = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	x = g + 12
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if V&16 == ay {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = az & -17
	Fn4219(m, g)
	a = m.M
x:
	if V&8 == 0 {
		goto h
	}
	aA = Fn4282(m, g)
	a = m.M
	if 0 <= aA {
		goto h
	}
	y = -1
i:
	if y != 0 {
		c = T
		goto a
	}
	W = w - U
	if 0 < W {
		v = v + U
		w = W
		goto w
	}
j:
	ad = 20198636
	ae = *(*int32)(unsafe.Add(a, _consts[60]))
	if 1073741823 < ae {
		c = ad
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = ae + 1
	c = ad
a:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a1 == 0 {
		goto y
	}
	Fn515(m, b)
	a = m.M
y:
	m.G0 = b + 64
	return c
v:
	aF = m.G0
	h = aF - 16
	m.G0 = h
	aG = Fn12324(m, 20130272, h)
	a = m.M
	if aG != 0 {
		e = 0
		goto b
	}
	af = 9223372036854775807
	J = *(*int64)(unsafe.Add(a, uint32(h)))
	if uint64(J+9223372036) < 18446744073 {
		goto z
	}
	o = J>>63 ^ af
A:
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	K = base.I64_extend_i32_s(z)
	if z < 1 {
		goto B
	}
	if o <= K^9223372036854775807 {
		goto c
	}
	e = af
b:
	if d < 1 {
		goto C
	}
	ah = 9223372036854775807
	if e <= d^ah {
		goto d
	}
	L = ah
k:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	A = 0
	aH = Fn6647(m, l0, 1, 3253, b+48, d)
	a = m.M
	if aH < A {
		c = A
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aI = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	B = i + 12
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if Y&16 == aI {
		goto D
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ & -17
	Fn4219(m, i)
	a = m.M
D:
	if Y&8 == 0 {
		goto l
	}
	aK = Fn4282(m, i)
	a = m.M
	if 0 <= aK {
		goto l
	}
	C = -1
m:
	if C != 0 {
		c = A
		goto a
	}
	Z = t - X
	if Z < 1 {
		goto j
	}
	D = u + X
	E = Z
E:
	aP = m.G0
	j = aP - 16
	m.G0 = j
	aQ = Fn12324(m, 20130272, j)
	a = m.M
	if aQ != 0 {
		q = 0
		goto e
	}
	aj = 9223372036854775807
	N = *(*int64)(unsafe.Add(a, uint32(j)))
	if uint64(N+9223372036) < 18446744073 {
		goto F
	}
	p = N>>63 ^ aj
G:
	F = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = base.I64_extend_i32_s(F)
	if F < 1 {
		goto H
	}
	if p <= O^9223372036854775807 {
		goto f
	}
	q = aj
e:
	m.G0 = j + 16
	al = L - q
	if al < 1 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	G = 0
	aR = Fn6647(m, l0, 1, 3253, b+48, al)
	a = m.M
	if aR < G {
		c = G
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aS = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	H = k + 12
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if ab&16 == aS {
		goto J
	}
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aT & -17
	Fn4219(m, k)
	a = m.M
J:
	if ab&8 == 0 {
		goto n
	}
	aU = Fn4282(m, k)
	a = m.M
	if 0 <= aU {
		goto n
	}
	I = -1
o:
	if I != 0 {
		c = G
		goto a
	}
	ac = E - aa
	if ac <= 0 {
		goto j
	}
	D = D + aa
	E = ac
	goto E
h:
	aB = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aC = Fn4829(m)
	a = m.M
	if aC == 0 {
		goto p
	}
	aD = Fn4809(m)
	a = m.M
	if aB != aD {
		goto p
	}
	aE = Fn6924(m, g)
	a = m.M
	if !(0 <= aE) {
		y = -1
		goto i
	}
p:
	y = 0
	goto i
z:
	o = J * 1000000000
	goto A
c:
	e = o + K
	goto b
B:
	if z == 0 {
		goto c
	}
	ag = int64(-9223372036854775807 - 1)
	if o < ag-K {
		e = ag
		goto b
	}
	goto c
d:
	L = e + d
	goto k
C:
	if d == 0 {
		goto d
	}
	ai = int64(-9223372036854775807 - 1)
	if e < ai-d {
		L = ai
		goto k
	}
	goto d
l:
	aL = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aM = Fn4829(m)
	a = m.M
	if aM == 0 {
		goto q
	}
	aN = Fn4809(m)
	a = m.M
	if aL != aN {
		goto q
	}
	aO = Fn6924(m, i)
	a = m.M
	if !(0 <= aO) {
		C = -1
		goto m
	}
q:
	C = 0
	goto m
I:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4116(m, a0, 16787846)
	a = m.M
	c = aZ
	goto a
F:
	p = N * 1000000000
	goto G
f:
	q = p + O
	goto e
H:
	if F == 0 {
		goto f
	}
	ak = int64(-9223372036854775807 - 1)
	if p < ak-O {
		q = ak
		goto e
	}
	goto f
n:
	aV = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aW = Fn4829(m)
	a = m.M
	if aW == 0 {
		goto r
	}
	aX = Fn4809(m)
	a = m.M
	if aV != aX {
		goto r
	}
	aY = Fn6924(m, k)
	a = m.M
	if !(0 <= aY) {
		I = -1
		goto o
	}
r:
	I = 0
	goto o
}
func Fn6700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aU, V, h, l, W, aV, n, aW, x, aX, X, Y, y, Z, aa, aY int32
	var z, aZ, ab, a0, a1, a2, a3, A, o, ac, b, a4, p, B, C, ad int32
	var ae, af, D, ag, a5, ah, E, F, G, q, H, I, ai, aj, ak, J int32
	var al, a6, am, K, L, e, an, ao, a7, ap, a8, a9, aq, ar, ba, bb int32
	var as, bc, at, au, av, N, bd, be, O, bf, aw, bg, bh, ax, ay, az int32
	var bi, P, aA, Q, aB, r, aC, aD, R, aE, i, bj, aF, aG, aH, j int32
	var f, S, aI, aJ, bk, s, T, aK, aL, t, bl, k, u, aM, bm, bn int32
	var bo, g, bp, bq, br, bs, bt, bu, bv, v, aN, aO, c, aP, aQ, bw int32
	var bx, by, aR, w, U, aS, aT, d int32
	_, _ = a3, bu
	aU = m.G0
	V = 16
	h = aU - V
	m.G0 = h
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	W = 20463968
	aV = m.G0
	n = aV - V
	m.G0 = n
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l+85))))
	if aW&2 == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l+448)))
	if x == 0 {
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x+44)))
	if aX == W {
		A = x
		goto j
	}
s:
	X = *(*int32)(unsafe.Add(a, uint32(l+172)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if Y < 2 {
		goto i
	}
	y = X + 20
	Z = Y + -1
t:
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aa+85))))
	if aY&2 == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(aa+448)))
	if z == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z+44)))
	if aZ == W {
		A = z
		goto j
	}
k:
	ab = Z + -1
	if ab != 0 {
		y = y + 4
		Z = ab
		goto t
	}
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[4]))
	a3 = Fn4103(m, a2, 16923199, n)
	a = m.M
	A = a1
j:
	m.G0 = n + 16
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ac = 12
	b = *(*int32)(unsafe.Add(a, uint32(A+ac)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b+ac)))
	if o == a4 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if o == p {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if B != 0 {
		goto u
	}
	C = o
v:
	if C != p {
		goto w
	}
	F = 1
l:
	if F != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	q = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if G == q {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(G+172)))
	if H != 0 {
		goto x
	}
	I = G
y:
	if I != q {
		goto z
	}
	L = 1
m:
	if L == 0 {
		goto b
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if e == 0 {
		goto b
	}
	if e != l0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1+48))) = 0
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ar == ba {
		goto B
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if ar != bb {
		goto C
	}
B:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	as = h + 12
	bc = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	switch bc + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b+48)))
	Fn4116(m, bf, 17004832)
	a = m.M
	f = -1
c:
	switch f + 1 {
	case 0:
		goto n
	case 1:
		goto F
	default:
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	T = Fn6690(m, b, l0, s)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		d = T
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		d = T
		goto a
	}
	Fn2144(m, s)
	a = m.M
	d = T
a:
	m.G0 = h + 16
	return d
g:
	F = E
	goto l
u:
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if af < 1 {
		E = ae
		goto g
	}
	D = B + 16
	ag = af
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a5 == p {
		goto H
	}
	ah = ag + -1
	if ah == 0 {
		E = ae
		goto g
	}
	D = D + 4
	ag = ah
	goto G
I:
	E = base.B2i32(p == 20217688)
	goto g
w:
	ad = *(*int32)(unsafe.Add(a, uint32(C+128)))
	if ad != 0 {
		C = ad
		goto v
	}
	goto I
H:
	F = 1
	goto l
h:
	L = K
	goto m
x:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if ak < 1 {
		K = aj
		goto h
	}
	J = H + 16
	al = ak
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a6 == q {
		goto K
	}
	am = al + -1
	if am == 0 {
		K = aj
		goto h
	}
	J = J + 4
	al = am
	goto J
L:
	K = base.B2i32(q == 20217688)
	goto h
z:
	ai = *(*int32)(unsafe.Add(a, uint32(I+128)))
	if ai != 0 {
		I = ai
		goto y
	}
	goto L
K:
	L = 1
	goto m
A:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+57))))
	if a7 == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ap == 20213584 {
		goto o
	}
	a8 = Fn2627(m, ap, 20213584)
	a = m.M
	if a8 != 0 {
		goto o
	}
	Fn4147(m, 16960608, 3086)
	a = m.M
	aq = -1
M:
	if aq < 0 {
		d = 0
		goto a
	}
	goto b
o:
	a9 = Fn2468(m, e, l0)
	a = m.M
	aq = a9
	goto M
n:
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = by + 88
	w = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bx
	U = Fn6690(m, b, l0, w)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		d = U
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		d = U
		goto a
	}
	Fn2144(m, w)
	a = m.M
	d = U
	goto a
C:
	t = 0
	bl = m.G0
	k = bl - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 == t {
		goto N
	}
	g = Fn2166(m, l1, 16795003)
	a = m.M
	if g != 0 {
		goto O
	}
	c = 0
d:
	m.G0 = k + 16
	if c == 0 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto p
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto p
	}
	Fn2144(m, c)
	a = m.M
p:
	bw = Fn6690(m, b, l0, 0)
	a = m.M
	d = bw
	goto a
F:
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aJ
	if aJ != 0 {
		goto q
	}
	Fn2144(m, S)
	a = m.M
q:
	bk = Fn6690(m, b, l0, 0)
	a = m.M
	d = bk
	goto a
e:
	f = j
	goto c
r:
	bj = *(*int32)(unsafe.Add(a, uint32(b+44)))
	Fn4111(m, bj, i)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if aF <= 1073741823 {
		goto P
	}
	f = -1
	goto c
E:
	aw = l1 + 58
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bh = bg & 254
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(bh)
	ax = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if ax == 0 {
		goto Q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if ay != 0 {
		goto R
	}
	az = 20198636
S:
	bi = Fn1099(m, ax, az)
	a = m.M
	if 0 <= bi {
		goto T
	}
	f = -1
	goto c
D:
	at = l1 + 44
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au != 0 {
		*(*int32)(unsafe.Add(a, uint32(at))) = 0
		i = au
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+44)))
	N = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if N == 0 {
		goto U
	}
	if N != 20198636 {
		goto V
	}
U:
	bd = Fn849(m, av)
	a = m.M
	O = bd
W:
	if O != 0 {
		i = O
		goto r
	}
	f = -1
	goto c
V:
	be = Fn862(m, av, N)
	a = m.M
	O = be
	goto W
Q:
	R = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aE + 1
X:
	*(*int32)(unsafe.Add(a, uint32(as))) = R
	j = 0
	goto e
T:
	P = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aA + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(as))) = P
	Q = 1
	aB = l1 + 28
	r = *(*int32)(unsafe.Add(a, uint32(aB)))
	if r == 0 {
		j = Q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		j = Q
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		j = Q
		goto e
	}
	Fn2144(m, r)
	a = m.M
	f = 1
	goto c
R:
	az = ay
	goto S
P:
	aG = -1
	aH = aF + aG
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		j = aG
		goto e
	}
	Fn2144(m, i)
	a = m.M
	f = -1
	goto c
N:
	aM = *(*int32)(unsafe.Add(a, uint32(u+88)))
	if aM == 0 {
		goto Z
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	if bm != 0 {
		c = 0
		goto d
	}
Z:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, u, bo, 16920368)
	a = m.M
	c = bn
	goto d
O:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	bp = Fn2184(m, g)
	a = m.M
	if bp != 0 {
		goto aa
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g+4)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[4]))
	bu = Fn4108(m, u, bt, 16927714, k)
	a = m.M
	v = bs
ab:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		c = v
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		c = v
		goto d
	}
	Fn2144(m, g)
	a = m.M
	c = v
	goto d
aa:
	bv = Fn868(m, u, g, t, t)
	a = m.M
	v = bv
	goto ab
}
func Fn6746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if F == 0 {
		goto p
	}
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, F, l2)
	a = m.M
	if G != 0 {
		b = G
		goto a
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if H == 0 {
		goto q
	}
	I = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, H, l2)
	a = m.M
	if I != 0 {
		b = I
		goto a
	}
q:
	J = Fn1904(m, l0, l1, l2)
	a = m.M
	b = J
a:
	return b
}
func Fn7031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, q, V, e, r, c, s, W, t, X, Y, u, Z, aa, v int32
	var w, ab, ac, x, ad, ae, y, z, d, af, A, B, ag, ah, C, D int32
	var E, f, g, F, G, H, I, h, J, K, L, N, O, P, Q, R int32
	var S, n, o, p, ai, i, aj, ak, al, T, am, j, an, ao, ap, aq int32
	var k, ar, as, at, l int32
	_, _, _, _, _ = aa, ae, ak, ao, as
	U = m.G0
	b = U - 80
	m.G0 = b
	q = 16796775
	V = m.G0
	e = V - 48
	m.G0 = e
	r = 20198636
	if l2 == r {
		d = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l3
	c = Fn869(m, l2, q, 16985065, e+32)
	a = m.M
	if c != 20198636 {
		goto i
	}
	d = c
a:
	m.G0 = e + 48
	if d != 0 {
		goto j
	}
	l = -1
b:
	m.G0 = b + 80
	return l
j:
	if d != 20198636 {
		goto k
	}
	af = 0
	A = *(*int32)(unsafe.Add(a, _consts[60]))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, _consts[60])) = B
	if B != 0 {
		goto d
	}
	Fn2144(m, 20198636)
	a = m.M
d:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ag)
	l = af
	goto b
i:
	if c == 0 {
		d = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if s == 20474960 {
		goto l
	}
	W = Fn2627(m, s, 20474960)
	a = m.M
	if W == 0 {
		goto m
	}
l:
	t = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if t != -1 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if X == 0 {
		goto o
	}
	d = c
	goto a
e:
	Fn2144(m, c)
	a = m.M
	d = 0
	goto a
m:
	ab = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ac
	x = 0
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = Fn4103(m, ad, 17044639, e+16)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		d = x
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		d = x
		goto a
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	u = 0
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = Fn4103(m, Z, 16980265, e)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		d = u
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w == 0 {
		goto e
	}
	d = u
	goto a
n:
	if uint32(t+-1) <= 4294967293 {
		goto f
	}
	d = c
	goto a
o:
	Y = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if Y < 1 {
		goto f
	}
	d = c
	goto a
k:
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ah <= -1 {
		goto p
	}
	f = d
	g = 43
q:
	F = *(*int32)(unsafe.Add(a, uint32(f+16)))
	G = *(*int32)(unsafe.Add(a, uint32(f+20)))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto g
	}
	Fn2144(m, f)
	a = m.M
g:
	h = 60
	J = base.I32_div_s(F, h)
	K = -60
	L = J*K + F
	N = 31
	O = L >> (uint(N) % 32)
	P = O + J
	Q = base.I32_div_s(P, h)
	R = Q*K + P
	S = R >> (uint(N) % 32)
	n = S&h + R
	o = S + Q
	p = O&h + L
	if G == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+72))) = G
	*(*int32)(unsafe.Add(a, uint32(b+68))) = p
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	ai = m.G0
	i = ai - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b + 48
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ak = Fn12661(m, l0, 100, 16956214, aj)
	a = m.M
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+99))) = uint8(al)
	m.G0 = i + 16
c:
	l = 0
	goto b
s:
	l = -1
	goto b
p:
	C = Fn6988(m, d)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto h
	}
	Fn2144(m, d)
	a = m.M
h:
	if C == 0 {
		goto s
	}
	f = C
	g = 45
	goto q
r:
	if p != 0 {
		*(*int32)(unsafe.Add(a, uint32(b+36))) = p
		*(*int32)(unsafe.Add(a, uint32(b+32))) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
		T = 16
		am = m.G0
		j = am - T
		m.G0 = j
		*(*int32)(unsafe.Add(a, uint32(j)+12)) = b + T
		an = *(*int32)(unsafe.Add(a, uint32(j)+12))
		ao = Fn12661(m, l0, 100, 16956406, an)
		a = m.M
		ap = 0
		*(*uint8)(unsafe.Add(a, uint32(l0+99))) = uint8(ap)
		m.G0 = j + 16
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aq = m.G0
	k = aq - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	ar = *(*int32)(unsafe.Add(a, uint32(k)+12))
	as = Fn12661(m, l0, 100, 16956425, ar)
	a = m.M
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+99))) = uint8(at)
	m.G0 = k + 16
	goto c
	goto c
}
func Fn7244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, ag, c, ah, ai, aj, ak, i, w, al, am, an, ao, ap, aq, x int32
	var d, j, y, ar, k, as, p, at, z, A, q, B, C, au, r, av int32
	var D, aw, ax, ay, az, s, aA, e, E, t, F, G, aB, aC, H, I int32
	var b, J, aD, K, aE, aF, L, N, aG, u, aH, l, aI, O, P, Q int32
	var R, S, aJ, T, aK, aL, v, U, V, aM, aN, aO, W, X, Y, Z int32
	var aa, ab, n, aP, g, ac, aQ, h, ad, aR, aS, ae, af, f int32
	_ = az
	o = 0
	ag = m.G0
	c = ag - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	ah = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	ak = m.G0
	i = ak - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	w = 4
	al = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&w != 0 {
		goto i
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ao, 16924329)
	a = m.M
	x = an
j:
	m.G0 = i + 16
	if x == 0 {
		f = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j = *(*int32)(unsafe.Add(a, uint32(d+4)))
	y = 20480516
	ar = m.G0
	k = ar - 16
	m.G0 = k
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j+85))))
	if as&2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(j+448)))
	if p == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(p+44)))
	if at == y {
		s = p
		goto e
	}
k:
	z = *(*int32)(unsafe.Add(a, uint32(j+172)))
	A = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if A < 2 {
		goto d
	}
	q = z + 20
	B = A + -1
l:
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(C+85))))
	if au&2 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(C+448)))
	if r == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(r+44)))
	if av == y {
		s = r
		goto e
	}
f:
	D = B + -1
	if D != 0 {
		q = q + 4
		B = D
		goto l
	}
d:
	aw = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	az = Fn4103(m, ay, 16923199, k)
	a = m.M
	s = ax
e:
	m.G0 = k + 16
	aA = *(*int32)(unsafe.Add(a, uint32(s+12)))
	e = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	E = 0
	t = *(*int32)(unsafe.Add(a, uint32(e+84)))
	F = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if t&4 == E {
		I = F
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(e+444)))
	aB = *(*int32)(unsafe.Add(a, uint32(G+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(G+12)))
	H = aB + aC
	I = F + H<<2 + (H+3)&-4 + 4
m:
	b = Fn4221(m, I, (int32(uint32(t)>>14)&1+base.B2i32(t&24 != E))<<3)
	a = m.M
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
n:
	Fn2197(m, b)
	a = m.M
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if aD&4 == 0 {
		goto g
	}
	Fn1893(m, b, e)
	a = m.M
g:
	if b == 0 {
		f = o
		goto a
	}
	K = 12
	aE = *(*int32)(unsafe.Add(a, uint32(d+K)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*int32)(unsafe.Add(a, uint32(b+K))) = aF
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
o:
	N = b + 16
	*(*int32)(unsafe.Add(a, uint32(N))) = d
	aG = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aG
	u = b + 24
	aH = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	l = b + -8
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if aI == 0 {
		goto p
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	return f
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aq = Fn4230(m, l1, l1+16, ap, 16876533, i+12, 0)
	a = m.M
	x = aq
	goto j
q:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aL < 1 {
		goto b
	}
	v = b + 12
	U = b + 8
	V = 0
r:
	aM = *(*int32)(unsafe.Add(a, uint32(N)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if aN != aO {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if W == 0 {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	Z = 1
	aa = Y + Z
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(U)))
	n = *(*int32)(unsafe.Add(a, uint32(ab+Y<<2+4)))
	if X < Z {
		goto h
	}
	if aa != 64 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(ab+260)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aP
h:
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = g + 1
	if g == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	if g != 0 {
		goto c
	}
	Fn2144(m, n)
	a = m.M
c:
	ac = V + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ac < aQ {
		V = ac
		goto r
	}
b:
	f = b
	goto a
p:
	O = *(*int32)(unsafe.Add(a, _consts[13]))
	P = *(*int32)(unsafe.Add(a, uint32(O+3836)))
	Q = P + 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = l
	S = b + -4
	aJ = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R | aJ&3
	T = O + 3824
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aK + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	*(*int32)(unsafe.Add(a, uint32(Q))) = l
	goto q
s:
	h = 0
	ad = b + 24
	*(*int32)(unsafe.Add(a, uint32(ad))) = h
	aR = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4116(m, aR, 16885447)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aS == h {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		f = h
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		f = h
		goto a
	}
	Fn2144(m, b)
	a = m.M
	f = h
	goto a
}
func Fn7248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, ag, c, ah, ai, aj, ak, i, v, al, am, an, ao, ap, aq, w int32
	var d, j, x, ar, k, as, p, at, y, z, q, A, B, au, r, av int32
	var C, aw, ax, ay, az, s, D, aA, e, E, t, F, G, aB, aC, H int32
	var I, b, J, aD, aE, aF, K, L, aG, aH, l, aI, N, O, P, Q int32
	var R, aJ, S, aK, aL, T, u, U, V, W, aM, aN, aO, X, Y, Z int32
	var aa, ab, n, aP, g, ac, aQ, h, ad, aR, aS, ae, af, f int32
	_ = az
	o = 0
	ag = m.G0
	c = ag - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	ah = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	ak = m.G0
	i = ak - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	v = 4
	al = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&v != 0 {
		goto j
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ao, 16924329)
	a = m.M
	w = an
k:
	m.G0 = i + 16
	if w == 0 {
		f = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j = *(*int32)(unsafe.Add(a, uint32(d+4)))
	x = 20480516
	ar = m.G0
	k = ar - 16
	m.G0 = k
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j+85))))
	if as&2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(j+448)))
	if p == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(p+44)))
	if at == x {
		s = p
		goto e
	}
l:
	y = *(*int32)(unsafe.Add(a, uint32(j+172)))
	z = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if z < 2 {
		goto d
	}
	q = y + 20
	A = z + -1
m:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(B+85))))
	if au&2 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(B+448)))
	if r == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(r+44)))
	if av == x {
		s = r
		goto e
	}
f:
	C = A + -1
	if C != 0 {
		q = q + 4
		A = C
		goto m
	}
d:
	aw = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	az = Fn4103(m, ay, 16923199, k)
	a = m.M
	s = ax
e:
	m.G0 = k + 16
	D = 12
	aA = *(*int32)(unsafe.Add(a, uint32(s+D)))
	e = *(*int32)(unsafe.Add(a, uint32(aA+D)))
	E = 0
	t = *(*int32)(unsafe.Add(a, uint32(e+84)))
	F = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if t&4 == E {
		I = F
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(e+444)))
	aB = *(*int32)(unsafe.Add(a, uint32(G+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(G+12)))
	H = aB + aC
	I = F + H<<2 + (H+3)&-4 + 4
n:
	b = Fn4221(m, I, (int32(uint32(t)>>14)&1+base.B2i32(t&24 != E))<<3)
	a = m.M
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
o:
	Fn2197(m, b)
	a = m.M
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if aD&4 == 0 {
		goto g
	}
	Fn1893(m, b, e)
	a = m.M
g:
	if b == 0 {
		f = o
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aF
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	L = b + 20
	aG = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aH
	l = b + -8
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if aI == 0 {
		goto q
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	return f
j:
	ap = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aq = Fn4230(m, l1, l1+16, ap, 16876533, i+12, 0)
	a = m.M
	w = aq
	goto k
r:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aL < 1 {
		goto b
	}
	T = b + 24
	u = b + 12
	U = b + 8
	V = 0
s:
	W = *(*int32)(unsafe.Add(a, uint32(T)))
	if W == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	if aN != aO {
		goto h
	}
	X = -1
	Y = W + X
	*(*int32)(unsafe.Add(a, uint32(T))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	aa = Z + X
	*(*int32)(unsafe.Add(a, uint32(u))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(U)))
	n = *(*int32)(unsafe.Add(a, uint32(ab+Z<<2+4)))
	if Y < 1 {
		goto i
	}
	if -1 < aa {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 63
	aP = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aP
i:
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = g + 1
	if g == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	if g != 0 {
		goto c
	}
	Fn2144(m, n)
	a = m.M
c:
	ac = V + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ac < aQ {
		V = ac
		goto s
	}
b:
	f = b
	goto a
q:
	N = *(*int32)(unsafe.Add(a, _consts[13]))
	O = *(*int32)(unsafe.Add(a, uint32(N+3836)))
	P = O + 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = l
	R = b + -4
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | aJ&3
	S = N + 3824
	aK = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aK + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	*(*int32)(unsafe.Add(a, uint32(P))) = l
	goto r
h:
	h = 0
	ad = b + 24
	*(*int32)(unsafe.Add(a, uint32(ad))) = h
	aR = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4116(m, aR, 16885447)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aS == h {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		f = h
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		f = h
		goto a
	}
	Fn2144(m, b)
	a = m.M
	f = h
	goto a
	goto h
}
func Fn7297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aI, g, y, aJ, z, aK, o, O, P, aL, aM, aN, Q, aO, aP, aQ int32
	var aR, aS, p, A, R, q, r, aT, aU, S, i, T, U, V, W, B int32
	var X, aV, Y, aW, C, D, Z, aa, s, t, aX, aY, ab, j, ac, ad int32
	var ae, af, E, ag, aZ, ah, a0, b, k, ai, a1, d, u, aj, a2, a3 int32
	var a4, ak, a5, n, a6, al, F, v, a7, am, a8, an, G, w, a9, ao int32
	var x, ba, ap, e, aq, ar, h, H, c, as, bb, at, bc, au, bd, be int32
	var av, bf, aw, I, bg, bh, J, ax, ay, K, az, aA, aB, aC, aD, aE int32
	var l, aF, aG, aH, L, N, f int32
	_ = aS
	aI = m.G0
	g = aI - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = -1
	if uint32(l2) < 2 {
		goto n
	}
	y = 0
	aJ = Fn4245(m, 16844021, l2, y, 1)
	a = m.M
	if aJ == y {
		f = y
		goto a
	}
n:
	if l2 < 1 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = m.G0
	o = aK - 16
	m.G0 = o
	if z == 20198636 {
		p = 1
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(z+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O+48)))
	if P == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(P+132)))
	if aL == 0 {
		goto g
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = Fn505(m, z, aN)
	a = m.M
	if Q != -1 {
		goto p
	}
	aO = Fn4117(m)
	a = m.M
	if aO != 0 {
		p = aM
		goto e
	}
p:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = Q
	p = 1
e:
	m.G0 = o + 16
	if p != 0 {
		goto q
	}
	f = 0
a:
	m.G0 = g + 16
	return f
f:
	Fn2144(m, N)
	a = m.M
	f = L
	goto a
c:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if aF <= 1073741823 {
		goto r
	}
	f = 0
	goto a
s:
	h = Fn571(m, l0)
	a = m.M
	if h == 0 {
		l = b
		goto c
	}
	H = 0
t:
	c = Fn572(m, h)
	a = m.M
	if c != 0 {
		goto u
	}
	as = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*int32)(unsafe.Add(a, uint32(bb+88)))
	if at == as {
		au = as
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = bc
v:
	if au != 0 {
		goto d
	}
w:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if aB <= 1073741823 {
		goto x
	}
	f = b
	goto a
h:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	a1 = m.G0
	d = a1 - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if k == ai {
		goto y
	}
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k | ak
	a5 = Fn2179(m, u, d+12, 20289388, d+8)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if -1 < a5 {
		goto z
	}
	if n&1 != 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	al = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto i
	}
	Fn2144(m, n)
	a = m.M
i:
	F = 0
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v&1 != 0 {
		e = F
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	am = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		e = F
		goto b
	}
	Fn2144(m, v)
	a = m.M
	e = F
b:
	m.G0 = d + 16
	if e == 0 {
		l = k
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq <= 1073741823 {
		goto A
	}
	f = k
	goto a
q:
	D = 0
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = 0
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
	if t == aa {
		goto B
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14]))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15]))) = aY + -1
	Fn2197(m, t)
	a = m.M
	j = t
C:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = 0
	ac = *(*int32)(unsafe.Add(a, _consts[13]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3836)))
	ae = ad + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	E = j + -8
	*(*int32)(unsafe.Add(a, uint32(af))) = E
	ag = j + -4
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | aZ&3
	*(*int32)(unsafe.Add(a, uint32(j+16))) = D
	*(*int32)(unsafe.Add(a, uint32(j+8))) = D
	ah = ac + 3824
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = E
	b = j
D:
	if b == 0 {
		f = D
		goto a
	}
	if 0 < Z {
		goto s
	}
	k = b
	goto h
o:
	A = 0
	R = 0
	q = *(*int32)(unsafe.Add(a, _consts[13]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	if r == R {
		goto E
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14]))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15]))) = aU + -1
	Fn2197(m, r)
	a = m.M
	i = r
F:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 0
	T = *(*int32)(unsafe.Add(a, _consts[13]))
	U = *(*int32)(unsafe.Add(a, uint32(T+3836)))
	V = U + 4
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	B = i + -8
	*(*int32)(unsafe.Add(a, uint32(W))) = B
	X = i + -4
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W | aV&3
	*(*int32)(unsafe.Add(a, uint32(i+16))) = A
	*(*int32)(unsafe.Add(a, uint32(i+8))) = A
	Y = T + 3824
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = U
	*(*int32)(unsafe.Add(a, uint32(V))) = B
	C = i
G:
	if C != 0 {
		k = C
		goto h
	}
	f = A
	goto a
g:
	aP = *(*int32)(unsafe.Add(a, uint32(O+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[4]))
	aS = Fn4103(m, aR, 17044222, o)
	a = m.M
	p = aQ
	goto e
H:
	C = R
	goto G
E:
	S = Fn4220(m, 20187664)
	a = m.M
	if S == 0 {
		goto H
	}
	i = S
	goto F
I:
	b = aa
	goto D
B:
	ab = Fn4220(m, 20187664)
	a = m.M
	if ab == 0 {
		goto I
	}
	j = ab
	goto C
y:
	aj = *(*int32)(unsafe.Add(a, uint32(u+88)))
	if aj == 0 {
		goto J
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if a2 != 0 {
		e = 0
		goto b
	}
J:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, u, a4, 16920368)
	a = m.M
	e = a3
	goto b
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	an = -2
	G = Fn875(m, u, a8&an, n&an, g)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w&1 != 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	ao = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	if ao != 0 {
		goto j
	}
	Fn2144(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x&1 != 0 {
		e = G
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	ap = ba + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap != 0 {
		e = G
		goto b
	}
	Fn2144(m, x)
	a = m.M
	e = G
	goto b
A:
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar == 0 {
		L = k
		N = e
		goto f
	}
	f = k
	goto a
d:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		l = b
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		l = b
		goto c
	}
	Fn2144(m, h)
	a = m.M
	l = b
	goto c
u:
	if c == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+4)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+84)))
	if be&33554432 == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
K:
	bf = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aw = b + 8
	I = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bf <= I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = I + 1
	bg = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(bg+I<<2))) = c
	J = 0
l:
	if -1 < J {
		goto M
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
	goto d
M:
	K = Fn501(m, c)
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
	Fn2144(m, c)
	a = m.M
m:
	if K < 0 {
		goto d
	}
	if K <= Z-H {
		H = K + H
		goto t
	}
	goto w
k:
	Fn4147(m, 16960581, 569)
	a = m.M
	J = -1
	goto l
L:
	bh = Fn1566(m, b, c)
	a = m.M
	J = bh
	goto l
x:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC == 0 {
		L = b
		N = h
		goto f
	}
	f = b
	goto a
r:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	aH = 0
	if aG != 0 {
		f = aH
		goto a
	}
	L = aH
	N = l
	goto f
}
func Fn7320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var af, b, ag, ah, ai, aj, u, ak, al, n, c, am, an, ao, v, ap int32
	var f, aq, ar, as, at, au, w, av, x, y, aw, o, z, g, ax, A int32
	var h, p, B, C, e, D, E, i, F, ay, az, G, aA, H, aB, aC int32
	var I, q, aD, aE, J, j, K, L, N, O, P, Q, r, R, S, aF int32
	var T, aG, U, V, aH, aI, W, X, Y, aJ, s, Z, d, aK, t, aa int32
	var k, ab, ac, ad, ae, l int32
	_ = aI
	af = m.G0
	b = af - 32
	m.G0 = b
	if l3 != 0 {
		goto l
	}
	if l4 == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if ag == 0 {
		goto h
	}
l:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ai, 16806065)
	a = m.M
	l = ah
d:
	m.G0 = b + 32
	return l
h:
	aj = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	u = 12
	ak = *(*int32)(unsafe.Add(a, uint32(aj+u)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	n = 0
	c = Fn873(m, 20286208, b+24, -2147483646, n)
	a = m.M
	am = int32(*(*int8)(unsafe.Add(a, uint32(l0+u))))
	if !(am < n) {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = -1
		l = c
		goto d
	}
	if c != 0 {
		f = n
		goto m
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	v = ao + 88
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	f = ap
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	if aq == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ar < 0 {
		goto b
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(l0+12))))
	if -1 < as {
		goto b
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	w = au + 88
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	x = 16
	y = b + x
	aw = m.G0
	o = aw - x
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	z = *(*int32)(unsafe.Add(a, _consts[65]))
	g = Fn3064(m, 16983053, y)
	a = m.M
	if g != 0 {
		goto n
	}
	i = -1
f:
	m.G0 = o + 16
	if i == 0 {
		goto o
	}
	F = 0
	ay = *(*int32)(unsafe.Add(a, _consts[67]))
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int32)(unsafe.Add(a, uint32(az+88)))
	if G == F {
		H = F
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = aA
p:
	aB = Fn4118(m, H, ay)
	a = m.M
	if aB != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		aC = m.G0
		I = 16
		q = aC - I
		m.G0 = q
		*(*int32)(unsafe.Add(a, uint32(q)+12)) = b
		Fn4120(m, 16983010, b, 0)
		a = m.M
		m.G0 = q + I
	}
o:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	J = aE + 88
	j = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = av
	if j == aD {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto b
	}
	Fn2144(m, j)
	a = m.M
b:
	N = *(*int32)(unsafe.Add(a, _consts[60]))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, _consts[60])) = O
	if O != 0 {
		goto e
	}
	Fn2144(m, 20198636)
	a = m.M
e:
	P = l0 + 8
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q < 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = -1
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, r)
	a = m.M
	Fn12440(m)
	a = m.M
	R = Fn12344(m, Q)
	a = m.M
	if R != 0 {
		goto r
	}
	S = 0
s:
	aF = *(*int32)(unsafe.Add(a, _consts[11]))
	if r != 0 {
		goto t
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ax = *(*int32)(unsafe.Add(a, _consts[66]))
	if z != 0 {
		goto u
	}
	A = ax
v:
	h = Fn3416(m, g, A, 1, l0, 0)
	a = m.M
	if h != 0 {
		goto w
	}
	e = -1
g:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		i = e
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		i = e
		goto f
	}
	Fn2144(m, g)
	a = m.M
	i = e
	goto f
w:
	p = 0
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		e = p
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		e = p
		goto g
	}
	Fn2144(m, h)
	a = m.M
	e = p
	goto g
u:
	A = z
	goto v
c:
	l = 0
	goto d
i:
	if f == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = s + 88
	d = *(*int32)(unsafe.Add(a, uint32(Z)))
	if d != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = f
j:
	goto c
k:
	if c != 0 {
		l = c
		goto d
	}
	goto i
q:
	Y = l0 + 16
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	Fn2365(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	goto k
r:
	*(*int32)(unsafe.Add(a, _consts[11])) = R
	S = -1
	goto s
y:
	T = l0 + 16
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	Fn2365(m, aG)
	a = m.M
	U = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U <= S {
		goto k
	}
	V = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = aF
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
	aI = Fn4139(m, aH, V, V)
	a = m.M
	if c == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
	goto c
t:
	Fn4781(m, r)
	a = m.M
	goto y
a:
	goto j
x:
	aK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aK == 0 {
		goto z
	}
	t = s + 88
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	Fn1104(m, d, f)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	if k == aa {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto a
	}
	Fn2144(m, k)
	a = m.M
	goto j
z:
	*(*int32)(unsafe.Add(a, uint32(s+88))) = f
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
}
func Fn7360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, d, F, G, ao, ap, H, aq, ar, as, at, au, av, aw, ax, ay int32
	var p, az, aA, i, aB, w, aC, aD, aE, j, aF, f, aG, aH, aI, I int32
	var J, aJ, K, x, L, y, N, aK, aL, O, P, aM, aN, g, b, aO int32
	var q, r, aP, aQ, n, aR, Q, s, R, S, k, aS, T, U, z, A int32
	var V, e, W, X, l, Y, aT, aU, aV, aW, aX, aY, aZ, a0, t, a1 int32
	var Z, aa, ab, ac, a2, B, C, ad, a3, u, ae, af, a4, ag, o, ah int32
	var a5, ai, a6, aj, a7, a8, h, ak, a9, ba, bb, bc, bd, v, al, D int32
	var be, bf, bg, bh, E, am, c int32
	_, _, _, _, _ = av, aR, aS, aX, bd
	an = m.G0
	d = an - 48
	m.G0 = d
	F = 4
	G = *(*int32)(unsafe.Add(a, uint32(l1+F)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if ao&F == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 2 < ap {
		goto n
	}
m:
	H = 12
	aq = *(*int32)(unsafe.Add(a, uint32(G+H)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+H)))
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aq
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	av = Fn4103(m, au, 16851169, d)
	a = m.M
	c = at
a:
	m.G0 = d + 48
	return c
n:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if !(aw < 1) {
		ax = 0
		ay = *(*int32)(unsafe.Add(a, _consts[23]))
		Fn4116(m, ay, 16946906)
		a = m.M
		c = ax
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = 0
	p = 0
	az = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aA = m.G0
	i = aA - 48
	m.G0 = i
	aB = Fn516(m, az, i+4, 8)
	a = m.M
	if p <= aB {
		goto o
	}
	b = -1
p:
	m.G0 = i + 48
	if b < 0 {
		c = p
		goto a
	}
	if 1029 < uint32(b+5) {
		goto q
	}
	e = b<<4 + 20252432
c:
	if e == 0 {
		c = p
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto f
	}
	Fn2144(m, e)
	a = m.M
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	Y = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(Y+87))))
	if aT&1 != 0 {
		goto r
	}
	aU = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aU
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[4]))
	aX = Fn4103(m, aW, 16849965, d+16)
	a = m.M
	c = aV
	goto a
o:
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if w != 0 {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aC, 17015398)
	a = m.M
	g = -1
b:
	Fn515(m, i+4)
	a = m.M
	b = g
	goto p
s:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if !(aD < 1) {
		aE = *(*int32)(unsafe.Add(a, _consts[23]))
		Fn4116(m, aE, 16946906)
		a = m.M
		g = -1
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j == 0 {
		g = 0
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	f = aF + j
	aG = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if uint32(f) <= uint32(aG) {
		goto t
	}
	aH = Fn7358(m, l0, f)
	a = m.M
	if !(0 <= aH) {
		g = -1
		goto b
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	L = l0 + 16
	y = *(*int32)(unsafe.Add(a, uint32(L)))
	if x <= y {
		O = x
		P = K
		goto u
	}
	N = x - y
	if N == 0 {
		goto v
	}
	base.MemoryFill(m, K+y+16, int32(0), N)
v:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = aK
	P = aL
u:
	if j == 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	base.MemoryCopy(m, P+O+16, aM, j)
w:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = f
	aN = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(f) <= uint32(aN) {
		g = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = f
	g = j
	goto b
t:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if aI == 1 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(I) < uint32(f) {
		goto x
	}
	J = I
y:
	aJ = Fn7362(m, l0, J)
	a = m.M
	if 0 <= aJ {
		goto g
	}
	g = -1
	goto b
x:
	J = f
	goto y
q:
	if 2147483646 < uint32(b+1073741823) {
		goto z
	}
	aO = 0
	q = *(*int32)(unsafe.Add(a, _consts[13]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26])))
	if r == aO {
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26]))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27]))) = aQ + -1
	Fn2197(m, r)
	a = m.M
	s = r
B:
	R = b >> 31
	*(*int32)(unsafe.Add(a, uint32(s+12))) = b ^ R - R
	S = 8
	*(*int32)(unsafe.Add(a, uint32(s+S))) = int32(uint32(b)>>30)&2 | S
	e = s
	goto c
z:
	k = Fn2372(m, 20)
	a = m.M
	if k != 0 {
		goto C
	}
	aS = Fn4137(m)
	a = m.M
	e = 0
	goto c
A:
	n = Fn2372(m, 16)
	a = m.M
	if n == 0 {
		aR = Fn4137(m)
		a = m.M
		e = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20189268
	Q = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < Q {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = Q + 1
D:
	Fn2197(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 1
	s = n
	goto B
C:
	T = b >> 31
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20189268
	U = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < U {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = U + 1
E:
	Fn2197(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+8))) = int32(uint32(b)>>30)&2 | 16
	z = k + 12
	A = b ^ T - T
F:
	*(*int32)(unsafe.Add(a, uint32(z))) = A & 1073741823
	V = int32(uint32(A) >> 30)
	if V != 0 {
		z = z + 4
		A = V
		goto F
	}
	e = k
	goto c
r:
	if l != 0 {
		goto G
	}
	Fn4147(m, 16960771, 714)
	a = m.M
h:
	ag = -1
H:
	o = ag
i:
	if o != -1 {
		goto I
	}
	ah = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*int32)(unsafe.Add(a, uint32(a5+88)))
	if ai == ah {
		aj = ah
		goto J
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	aj = a6
J:
	if aj == 0 {
		goto j
	}
	c = p
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = o
	h = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if h == 20198636 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h+4)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ak+87))))
	if a9&32 != 0 {
		goto L
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ba
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[4]))
	bd = Fn4103(m, bc, 16855014, d+32)
	a = m.M
	c = bb
	goto a
j:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, a8, 16908756)
	a = m.M
	c = a7
	goto a
I:
	if -1 < o {
		goto K
	}
	goto j
G:
	aY = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+87))))
	if aZ&1 == 0 {
		a0 = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, a0, 16951298)
		a = m.M
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if !(15 < uint32(t)) {
		a1 = *(*int32)(unsafe.Add(a, uint32(l+12)))
		o = a1 * (1 - t&3)
		goto i
	}
	Z = 3
	aa = int32(uint32(t) >> (uint(Z) % 32))
	ab = t & Z
	ac = aa<<2 + l
	a2 = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	B = a2
	C = ac + 4
	ad = aa + -1
M:
	if 3 < uint32(B) {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	u = a3 | B<<30
	ae = ad + -1
	if 0 < ae {
		B = u
		C = C + -4
		ad = ae
		goto M
	}
	if u < 0 {
		goto N
	}
	o = u * (1 - ab)
	goto i
e:
	a4 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, a4, 16803312)
	a = m.M
	goto h
N:
	if uint32(ab) < 2 {
		goto e
	}
	af = -2147483648
	if u == af {
		ag = af
		goto H
	}
	goto e
d:
	c = 20198636
	goto a
L:
	v = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if v == 0 {
		goto O
	}
	al = 0
	if v == al {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if h == 0 {
		goto P
	}
	be = *(*int32)(unsafe.Add(a, uint32(D+84)))
	if be&536870912 != 0 {
		goto Q
	}
P:
	if D == 20193232 {
		goto R
	}
	bf = Fn2627(m, D, 20193232)
	a = m.M
	if bf == 0 {
		goto k
	}
R:
	bg = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bg, 16792923)
	a = m.M
	E = -1
l:
	if 0 <= E {
		goto d
	}
	c = al
	goto a
O:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = am + 1
S:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = h
	goto d
Q:
	bh = Fn1825(m, v, h, 1, 0)
	a = m.M
	E = bh
	goto l
k:
	Fn4147(m, 16960634, 4369)
	a = m.M
	E = -1
	goto l
}
func Fn7666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, Q, i, j, R, S, o, p, d, q, r, b, s, k, t, u int32
	var l, T, U, f, g, V, W, X, v, w, Y, Z, x, y, e, n int32
	var aa, z, A, B, C, D, E, ab, F, G, H, ac, ad, h, ae, I int32
	var J, K, L, N, af, O, ag, ah, ai, aj, ak, al, am, P int32
	var an int64
	_ = am
	if l3 < 1 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	i = Q<<1 + 2
	if -1 < i {
		goto f
	}
	Fn4147(m, 16961392, 2056)
	a = m.M
	b = 0
g:
	if b == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < s {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < t {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 1
i:
	u = 12
	l = l1 + u
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	U = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	g = *(*int32)(unsafe.Add(a, uint32(l2+76)))
	V = base.I32_div_s(U-f, g)
	*(*int32)(unsafe.Add(a, uint32(b+40))) = V
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = base.I32_div_s(W-f, g)
	*(*int32)(unsafe.Add(a, uint32(b+44))) = X
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = v
	*(*int32)(unsafe.Add(a, uint32(b+u))) = k
	w = 1
	*(*int32)(unsafe.Add(a, uint32(b+36))) = T + w
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if Y < w {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2+92)))
	x = 0
	y = x
	e = v
	n = x
j:
	if Z <= n {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2+100)))
	z = aa + e
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if B == 0 {
		goto b
	}
	C = b + e
	D = base.I32_div_s(B-f, g)
	*(*int32)(unsafe.Add(a, uint32(C+52))) = D
	E = base.I32_div_s(A-f, g)
	*(*int32)(unsafe.Add(a, uint32(C+48))) = E
	if E <= D {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ab, 17015211)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
a:
	P = 0
k:
	return P
e:
	switch l3 + 10 {
	case 0:
		goto a
	case 1:
		goto l
	default:
	case 7:
		goto m
	case 10:
		P = 20198636
		goto k
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4116(m, ak, 16920629)
	a = m.M
	return aj
f:
	j = 0
	R = *(*int32)(unsafe.Add(a, uint32(c+16)))
	S = *(*int32)(unsafe.Add(a, uint32(c+20)))
	o = 3
	p = *(*int32)(unsafe.Add(a, uint32(c+84)))
	d = Fn4221(m, (R+S*i+o)&-4, (int32(uint32(p)>>14)&1+base.B2i32(p&24 != j))<<(uint(o)%32))
	a = m.M
	if d == j {
		r = j
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = c
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
o:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = i
	r = d
n:
	b = r
	goto g
c:
	an = *(*int64)(unsafe.Add(a, uint32(l2+64)))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = an
	ad = *(*int32)(unsafe.Add(a, uint32(l2+96)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ad
	h = b + -8
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if ae == 0 {
		goto p
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	goto c
d:
	H = y + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if H < ac {
		y = H
		e = e + 8
		n = n + 2
		goto j
	}
	goto q
b:
	*(*int64)(unsafe.Add(a, uint32(b+e+48))) = -1
	goto d
r:
	return b
p:
	I = *(*int32)(unsafe.Add(a, _consts[13]))
	J = *(*int32)(unsafe.Add(a, uint32(I+3836)))
	K = J + 4
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = h
	N = b + -4
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L | af&3
	O = I + 3824
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	*(*int32)(unsafe.Add(a, uint32(K))) = h
	goto r
l:
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	am = Fn1132(m, al)
	a = m.M
	goto a
m:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn4116(m, ai, 16954829)
	a = m.M
	return ah
}
func Fn7862(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, e, l, C, X, Y, D, s, Z, t, u, f, aa, g, n, ab int32
	var ac, ad, ae, af, E, F, ag, ah, ai, j, v, o, w, h, aj, ak int32
	var al, am, G, an, d, ao, p, H, ap, aq, I, ar, as, J, at, au int32
	var av, aw, k, q, K, L, N, x, i, y, ax, ay, az, aA, O, z int32
	var c, aB, aC, aD, aE, P, r, Q, R, S, A, T, B, U, V, b int32
	_, _, _ = ae, ai, av
	W = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int32)(unsafe.Add(a, _consts[68]))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C+85))))
	if X&8 == W {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C+28)))
	D = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[69])))
	if D != 0 {
		goto l
	}
k:
	s = 0
	Z = Fn850(m, l, 20217688, s, s, s)
	a = m.M
	v = Z
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	o = -1
	if v == 0 {
		b = o
		goto a
	}
	w = 0
	h = Fn2642(m, w, 20499060, w, l0, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+4))) = h
	if h == 0 {
		b = o
		goto a
	}
	aj = Fn2608(m, h)
	a = m.M
	if aj != 0 {
		goto d
	}
	ak = Fn2678(m, h)
	a = m.M
	if 0 <= ak {
		goto d
	}
	G = -1
n:
	if G < 0 {
		b = o
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	d = Fn849(m, an)
	a = m.M
	if d == 0 {
		b = o
		goto a
	}
	ao = m.G0
	p = ao - 16
	m.G0 = p
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if H == 20198044 {
		goto e
	}
	ap = Fn2627(m, H, 20198044)
	a = m.M
	if ap != 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aq, 16923486)
	a = m.M
	k = -1
b:
	m.G0 = p + 16
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if -1 < k {
		goto o
	}
	if 1073741823 < q {
		b = -1
		goto a
	}
	K = -1
	L = q + K
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = K
		goto a
	}
	Fn2144(m, d)
	a = m.M
	return -1
l:
	t = 20217688
	u = 0
	f = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, u, u, u)
	a = m.M
	aa = m.G0
	g = aa - 64
	m.G0 = g
	n = *(*int32)(unsafe.Add(a, uint32(l+88)))
	if f != 0 {
		goto p
	}
	if n == 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if ab != 0 {
		j = 0
		goto c
	}
q:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	ae = Fn4108(m, l, ad, 16878702, g+16)
	a = m.M
	j = ac
c:
	m.G0 = g + 64
	v = j
	goto m
p:
	if n == 0 {
		j = f
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if af == 0 {
		j = f
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto f
	}
	Fn2144(m, f)
	a = m.M
f:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = t
	ai = Fn4133(m, l, ah, 16797469, g+48)
	a = m.M
	j = ag
	goto c
a:
	return b
d:
	al = Fn2619(m, h)
	a = m.M
	am = Fn4654(m, l0, al, h)
	a = m.M
	G = am
	goto n
e:
	if d != 0 {
		goto r
	}
	I = -1
	ar = Fn4117(m)
	a = m.M
	if ar != 0 {
		k = I
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, as, 16986391)
	a = m.M
	k = I
	goto b
r:
	J = Fn2105(m, l0)
	a = m.M
	if J == 0 {
		at = *(*int32)(unsafe.Add(a, _consts[6]))
		au = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(p))) = au
		av = Fn4103(m, at, 16964383, p)
		a = m.M
		k = -1
		goto b
	}
	aw = Fn1870(m, J, 16871864, d)
	a = m.M
	k = aw
	goto b
o:
	if 1073741823 < q {
		goto g
	}
	N = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto g
	}
	Fn2144(m, d)
	a = m.M
g:
	x = 0
	i = Fn2642(m, x, 20499080, x, l0, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = i
	y = -1
	if i == 0 {
		b = y
		goto a
	}
	ax = Fn2608(m, i)
	a = m.M
	if ax != 0 {
		goto h
	}
	ay = Fn2678(m, i)
	a = m.M
	if 0 <= ay {
		goto h
	}
	O = -1
s:
	if O < 0 {
		b = y
		goto a
	}
	z = 0
	c = Fn2642(m, z, 20499100, z, l0, z)
	a = m.M
	if c == 0 {
		b = y
		goto a
	}
	aB = Fn2608(m, c)
	a = m.M
	if aB != 0 {
		goto i
	}
	aC = Fn2678(m, c)
	a = m.M
	if 0 <= aC {
		goto i
	}
	P = -1
t:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < P {
		goto u
	}
	if 1073741823 < r {
		b = -1
		goto a
	}
	Q = -1
	R = r + Q
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		b = Q
		goto a
	}
	Fn2144(m, c)
	a = m.M
	return -1
h:
	az = Fn2619(m, i)
	a = m.M
	aA = Fn4654(m, l0, az, i)
	a = m.M
	O = aA
	goto s
i:
	aD = Fn2619(m, c)
	a = m.M
	aE = Fn4654(m, l0, aD, c)
	a = m.M
	P = aE
	goto t
u:
	if 1073741823 < r {
		goto j
	}
	S = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	A = 0
	T = Fn2642(m, A, 20499120, A, l0, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+16))) = T
	if T == 0 {
		return -1
	}
	B = 0
	U = Fn2642(m, B, 20499140, B, l0, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+20))) = U
	if U != 0 {
		goto v
	}
	V = -1
w:
	b = V
	goto a
v:
	V = 0
	goto w
}
func Fn8017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var au, b, I, av, aw, j, f, ax, ay, p, q, az, aA, J, K, w int32
	var k, L, N, O, P, Q, x, R, aB, S, aC, g, y, T, U, V int32
	var l, W, aD, z, X, Y, Z, aE, A, aa, ab, B, ac, aF, ad, C int32
	var ae, aG, af, D, aH, c, r, aI, aJ, aK, s, E, h, n, ag, ah int32
	var F, o, G, ai, aj, i, ak, al, am, an, ao, e, aL, aM, aN, ap int32
	var aq, aO, ar, as, at, H, aP, d, t, aQ, aR, aS, u, v int32
	var aT int64
	au = m.G0
	b = au - 32
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if I == 0 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if av != 0 {
		goto n
	}
m:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	f = j + 1
	if f != 0 {
		goto o
	}
	g = 20309452
b:
	if g != 0 {
		goto p
	}
	v = 0
c:
	m.G0 = b + 32
	return v
n:
	E = 0
	h = Fn3052(m, 16836472)
	a = m.M
	if h == E {
		e = E
		goto a
	}
	n = Fn3052(m, 16894876)
	a = m.M
	if n != 0 {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		e = E
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	F = 0
	if ah == F {
		ao = F
		goto g
	}
	e = F
a:
	if e != 0 {
		goto r
	}
	v = 0
	goto c
p:
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < T {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = T + 1
s:
	U = g + 16
	*(*int32)(unsafe.Add(a, uint32(U))) = y
	if j < 1 {
		goto h
	}
	if j == 1 {
		ac = 0
		goto t
	}
	V = l0 + 12
	l = 16
	W = 0
u:
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	z = *(*int32)(unsafe.Add(a, uint32(aD+l)))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
v:
	Y = g + l
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(Y+Z))) = z
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	A = *(*int32)(unsafe.Add(a, uint32(aE+l+Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aa {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aa + 1
w:
	ab = 8
	*(*int32)(unsafe.Add(a, uint32(Y+ab))) = A
	B = W + 2
	if j&2147483646 != B {
		l = l + ab
		W = B
		goto u
	}
	if j&1 == 0 {
		goto h
	}
	ac = B
t:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ad = ac << 2
	C = *(*int32)(unsafe.Add(a, uint32(aF+ad+16)))
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ae {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ae + 1
x:
	*(*int32)(unsafe.Add(a, uint32(U+ad+4))) = C
h:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	af = 16985540
	D = 0
	aH = m.G0
	c = aH - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	r = Fn4648(m, af, D)
	a = m.M
	if r < D {
		s = D
		goto d
	}
	if r != 0 {
		goto y
	}
	s = 20198636
d:
	m.G0 = c + 16
	v = s
	goto c
o:
	if !(-1 < f) {
		Fn4147(m, 16960884, 40)
		a = m.M
		g = 0
		goto b
	}
	if 20 < uint32(f) {
		goto z
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[13]))
	p = ay + f<<3
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[26])))
	if q == ax {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[26]))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27]))) = aA + -1
	Fn2197(m, q)
	a = m.M
	w = q
A:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = -1
	k = w
B:
	L = f << 2
	if L == 0 {
		goto C
	}
	base.MemoryFill(m, k+16, int32(0), L)
C:
	N = *(*int32)(unsafe.Add(a, _consts[13]))
	O = *(*int32)(unsafe.Add(a, uint32(N+3836)))
	P = O + 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	x = k + -8
	*(*int32)(unsafe.Add(a, uint32(Q))) = x
	R = k + -4
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | aB&3
	S = N + 3824
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = O
	*(*int32)(unsafe.Add(a, uint32(P))) = x
	g = k
	goto b
j:
	g = 0
	goto b
D:
	K = Fn4137(m)
	a = m.M
	if K != 0 {
		k = K
		goto B
	}
	goto j
i:
	J = Fn4222(m, 20216096, f)
	a = m.M
	if J != 0 {
		w = J
		goto A
	}
	goto j
z:
	if 536870907 < uint32(f) {
		goto D
	}
	goto i
y:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aI
	if r == 1 {
		aJ = Fn4649(m, c+8, c+4)
		a = m.M
		s = aJ
		goto d
	}
	aK = Fn4650(m, c+8, c+4, 0, r)
	a = m.M
	s = aK
	goto d
r:
	aT = *(*int64)(unsafe.Add(a, uint32(l0+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aL = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = Fn851(m, aM, e, b+24, 2, aL)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto k
	}
	Fn2144(m, e)
	a = m.M
k:
	aO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	ar = 16984749
	as = 16
	at = b + as
	H = 0
	aP = m.G0
	d = aP - as
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	t = Fn4648(m, ar, H)
	a = m.M
	if t < H {
		u = H
		goto e
	}
	if t != 0 {
		goto E
	}
	u = 20198636
e:
	m.G0 = d + 16
	v = u
	goto c
g:
	Fn2144(m, h)
	a = m.M
	e = ao
	goto a
q:
	o = Fn4396(m, h)
	a = m.M
	if o != 0 {
		goto F
	}
	i = 0
f:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto l
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto l
	}
	Fn2144(m, n)
	a = m.M
l:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		e = i
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		e = i
		goto a
	}
	ao = i
	goto g
F:
	G = Fn2167(m, o, n)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		i = G
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		i = G
		goto f
	}
	Fn2144(m, o)
	a = m.M
	i = G
	goto f
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aQ
	if t == 1 {
		aR = Fn4649(m, d+8, d+4)
		a = m.M
		u = aR
		goto e
	}
	aS = Fn4650(m, d+8, d+4, 0, t)
	a = m.M
	u = aS
	goto e
}
func Fn8354(m *base.Module, l0 int32) int64 {
	a := m.M
	var au, c, av, j, aw, k, ax, l, ay, n, az, o, aA, p, aB, h int64
	var aC, aD, q, r, aE, s, t, d, u, v, b, e, w, f, x, y int64
	var z, g, A, B, C, D, E, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag, ah, ai, aj, i, ak, al, am, an, ao int64
	var aF, ap, aq, ar, as, at int32
	au = *(*int64)(unsafe.Add(a, uint32(l0+48)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	ap = l0 + 32
	aq = aF - ap
	c = (au + base.I64_extend_i32_u(aq)) << 56
	switch base.I32_extend8_s(aq) + -1 {
	case 0:
		p = c
		goto a
	case 1:
		o = c
		goto b
	case 2:
		n = c
		goto c
	case 3:
		l = c
		goto d
	case 4:
		k = c
		goto e
	case 5:
		j = c
		goto f
	case 6:
		goto g
	default:
		h = c
	}
h:
	ar = l0 + 16
	aC = *(*int64)(unsafe.Add(a, uint32(ar)))
	as = l0 + 24
	aD = *(*int64)(unsafe.Add(a, uint32(as)))
	q = aD ^ h
	r = aC + q
	aE = *(*int64)(unsafe.Add(a, uint32(l0)))
	at = l0 + 8
	s = *(*int64)(unsafe.Add(a, uint32(at)))
	t = aE + s
	d = 13
	u = t ^ base.I64_rotl(s, d)
	v = r + u
	b = 32
	e = 16
	w = r ^ base.I64_rotl(q, e)
	f = 21
	x = w + base.I64_rotl(t, b)
	y = base.I64_rotl(w, f) ^ x
	z = base.I64_rotl(v, b) + y
	g = 17
	A = v ^ base.I64_rotl(u, g)
	B = x + A
	C = B ^ base.I64_rotl(A, d)
	D = z + C
	E = z ^ base.I64_rotl(y, e)
	F = E + base.I64_rotl(B, b)
	G = base.I64_rotl(E, f) ^ F
	H = base.I64_rotl(D, b) ^ 255 + G
	I = D ^ base.I64_rotl(C, g)
	J = F ^ h + I
	K = J ^ base.I64_rotl(I, d)
	L = H + K
	N = H ^ base.I64_rotl(G, e)
	O = N + base.I64_rotl(J, b)
	P = base.I64_rotl(N, f) ^ O
	Q = base.I64_rotl(L, b) + P
	R = L ^ base.I64_rotl(K, g)
	S = O + R
	T = S ^ base.I64_rotl(R, d)
	U = Q + T
	V = Q ^ base.I64_rotl(P, e)
	W = V + base.I64_rotl(S, b)
	X = base.I64_rotl(V, f) ^ W
	Y = base.I64_rotl(U, b) + X
	Z = U ^ base.I64_rotl(T, g)
	aa = W + Z
	ab = aa ^ base.I64_rotl(Z, d)
	ac = Y + ab
	ad = Y ^ base.I64_rotl(X, e)
	ae = ad + base.I64_rotl(aa, b)
	af = base.I64_rotl(ad, f) ^ ae
	ag = base.I64_rotl(ac, b) + af
	ah = ag ^ base.I64_rotl(af, e)
	ai = ac ^ base.I64_rotl(ab, g)
	aj = ae + ai
	i = ah + base.I64_rotl(aj, b)
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	ak = aj ^ base.I64_rotl(ai, d)
	al = ag + ak
	am = al ^ base.I64_rotl(ak, g)
	*(*int64)(unsafe.Add(a, uint32(at))) = am
	an = base.I64_rotl(ah, f) ^ i
	*(*int64)(unsafe.Add(a, uint32(as))) = an
	ao = base.I64_rotl(al, b)
	*(*int64)(unsafe.Add(a, uint32(ar))) = ao
	return i ^ am ^ ao ^ an
a:
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(ap))))
	h = p | aB
	goto h
b:
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	p = aA<<8 | o
	goto a
c:
	az = int64(*(*uint8)(unsafe.Add(a, uint32(l0+34))))
	o = az<<16 | n
	goto b
d:
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(l0+35))))
	n = ay<<24 | l
	goto c
e:
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	l = ax<<32 | k
	goto d
f:
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(l0+37))))
	k = aw<<40 | j
	goto e
g:
	av = int64(*(*uint8)(unsafe.Add(a, uint32(l0+38))))
	j = av<<48 | c
	goto f
}
func Fn8454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, k, w, x, p, q, h, y, r, z, s, l, A, B, t, C int32
	var D, E, F, G, H, f, e, u, d, i, I, J, K, L, N, O int32
	var P, Q, j, n, v, b, c, o int32
	if !(uint32(l1) < uint32(l2)) {
		return -4
	}
	g = 0
	k = l0 + 72
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k+w))))
	switch x {
	case 0, 1, 8:
		b = l1
		c = g
		goto a
	default:
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	}
	f = l1 + 1
b:
	e = 6
	u = l2 - f
	if 1 <= u {
		goto k
	}
	b = f
	c = e
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	o = c
d:
	return o
h:
	if 4 <= l2-l1 {
		goto l
	}
	return -2
g:
	if 3 <= l2-l1 {
		goto m
	}
	return -2
f:
	if 2 <= l2-l1 {
		goto n
	}
	return -2
j:
	b = l1 + 1
	c = 7
	goto a
i:
	s = 1
	l = l1 + s
	if s <= l2-l {
		goto o
	}
	return -1
e:
	p = -1
	q = 1
	h = l1 + q
	if l2-h < q {
		o = p
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if y != 93 {
		f = h
		goto b
	}
	r = l1 + 2
	if l2-r < 1 {
		o = p
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if z != 62 {
		f = h
		goto b
	}
	b = l1 + 3
	c = 40
	goto a
o:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k+A))))
	if B == 10 {
		goto p
	}
	t = l
q:
	b = t
	c = 7
	goto a
p:
	t = l1 + 2
	goto q
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != 0 {
		b = l1
		c = g
		goto a
	}
	f = l1 + 2
	goto b
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if F != 0 {
		b = l1
		c = g
		goto a
	}
	f = l1 + 3
	goto b
l:
	G = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if H != 0 {
		b = l1
		c = g
		goto a
	}
	f = l1 + 4
	goto b
k:
	d = f
	i = u
r:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k+I))))
	switch J {
	case 0, 1, 4, 8, 9, 10:
		b = d
		c = e
		goto a
	default:
		j = 1
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		goto u
	}
c:
	n = d + j
	v = l2 - n
	if 0 < v {
		d = n
		i = v
		goto r
	}
	b = n
	c = e
	goto a
u:
	if uint32(i) < 4 {
		b = d
		c = e
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if Q != 0 {
		b = d
		c = e
		goto a
	}
	j = 4
	goto c
t:
	if uint32(i) < 3 {
		b = d
		c = e
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if O != 0 {
		b = d
		c = e
		goto a
	}
	j = 3
	goto c
s:
	if i == 1 {
		b = d
		c = e
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if L != 0 {
		b = d
		c = e
		goto a
	}
	j = 2
	goto c
}
func Fn8501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, i, b, j, c, d, k, s, l, t, L, u, N, n, o, O int32
	var v, w, P, x, Q, p, f, g, y, z, A, R, B, C, D, q int32
	var S, T, E, F, G, U, H, V, h, r, I, J, K int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = e + (l2-e)&-2
	if uint32(i) <= uint32(e) {
		I = e
		goto b
	}
	b = e
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	c = base.I32_extend8_s(j)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	switch d {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6, 7:
		goto c
	default:
	}
	if uint32(d+-216) < 4 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 3 <= l4-n {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	return K
b:
	J = I
	K = 0
	goto d
i:
	I = r
	goto b
a:
	r = h + 2
	if uint32(r) < uint32(i) {
		b = r
		goto e
	}
	goto i
c:
	s = 2
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l4-l < s {
		J = b
		K = s
		goto d
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = l + t
	L = d<<2 | int32(uint32(c)>>6)&3 | 192
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(L)
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = u + t
	N = c&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(N)
	h = b
	goto a
f:
	if c < 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k == l4 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		return 2
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = k + 1
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(c)
	h = b
	goto a
g:
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 4 <= l4-p {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 2
h:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = n + o
	O = int32(uint32(d)>>4) | 224
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(O)
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = v + o
	w = 128
	P = int32(uint32(c&192)>>6) | d<<2&60 | w
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(P)
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = x + o
	Q = c&63 | w
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Q)
	h = b
	goto a
j:
	if !(4 <= i-b) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		return 1
	}
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = p + f
	g = 2
	y = 12
	z = 6
	A = d<<(uint(g)%32)&y | int32(uint32(j)>>(uint(z)%32)) + f
	R = int32(uint32(A)>>(uint(g)%32)) | 240
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(R)
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = B + f
	C = 4
	D = 48
	q = 128
	S = A<<(uint(C)%32)&D | int32(uint32(j)>>(uint(g)%32))&15 | q
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	E = b + g
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = G + f
	U = c<<(uint(C)%32)&D | int32(uint32(F)>>(uint(z)%32)) | T<<(uint(g)%32)&y | q
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(U)
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = H + f
	V = F&63 | q
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(V)
	h = E
	goto a
}
func Fn8529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, i, b, j, c, d, k, s, l, t, L, u, N, n, o, O int32
	var v, w, P, x, Q, p, f, g, y, z, A, R, B, C, D, q int32
	var S, E, T, F, G, U, H, V, h, r, I, J, K int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = e + (l2-e)&-2
	if uint32(i) <= uint32(e) {
		I = e
		goto b
	}
	b = e
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	c = base.I32_extend8_s(j)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch d {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6, 7:
		goto c
	default:
	}
	if uint32(d+-216) < 4 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 3 <= l4-n {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	return K
b:
	J = I
	K = 0
	goto d
i:
	I = r
	goto b
a:
	r = h + 2
	if uint32(r) < uint32(i) {
		b = r
		goto e
	}
	goto i
c:
	s = 2
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l4-l < s {
		J = b
		K = s
		goto d
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = l + t
	L = d<<2 | int32(uint32(c)>>6)&3 | 192
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(L)
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = u + t
	N = c&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(N)
	h = b
	goto a
f:
	if c < 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k == l4 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		return 2
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = k + 1
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(c)
	h = b
	goto a
g:
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 4 <= l4-p {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 2
h:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = n + o
	O = int32(uint32(d)>>4) | 224
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(O)
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = v + o
	w = 128
	P = int32(uint32(c&192)>>6) | d<<2&60 | w
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(P)
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = x + o
	Q = c&63 | w
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Q)
	h = b
	goto a
j:
	if !(4 <= i-b) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		return 1
	}
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = p + f
	g = 2
	y = 12
	z = 6
	A = d<<(uint(g)%32)&y | int32(uint32(j)>>(uint(z)%32)) + f
	R = int32(uint32(A)>>(uint(g)%32)) | 240
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(R)
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = B + f
	C = 4
	D = 48
	q = 128
	S = A<<(uint(C)%32)&D | int32(uint32(j)>>(uint(g)%32))&15 | q
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(S)
	E = b + g
	T = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = G + f
	U = c<<(uint(C)%32)&D | int32(uint32(F)>>(uint(z)%32)) | T<<(uint(g)%32)&y | q
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(U)
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = H + f
	V = F&63 | q
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(V)
	h = E
	goto a
}
func Fn8734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aX, b, ai, K, aY, i, aj, ak, al, d, am, aZ, L, a0, k, q int32
	var an, N, v, O, a1, a2, a3, a4, ao, ap, aq, o, P, ar, w, x int32
	var a5, as, l, y, at, a6, n, Q, au, av, a7, aw, ax, R, S, a8 int32
	var a9, ba, bb, bc, bd, T, ay, be, bf, az, U, V, aA, aB, aC, aD int32
	var aE, r, aF, W, e, z, A, B, aG, bg, bh, X, bi, Y, aH, aI int32
	var bj, C, Z, aJ, bk, aa, bl, ab, bm, ac, s, D, bn, aK, t, bo int32
	var E, g, aL, aM, bp, p, j, bq, aN, aO, br, ad, aP, aQ, F, aR int32
	var aS, aT, aU, G, bs, bt, bu, H, ae, bv, af, bw, f, bx, by, I int32
	var u, aV, J, aW, bz, bA, ag int32
	var bB, h, c, bC, ah, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ, bR int64
	aX = m.G0
	b = aX - 96
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1:
		goto r
	case 2:
		goto s
	}
	r = b + 36
	if l3 == 0 {
		goto i
	}
	aF = l3 + -7
	if uint32(l3) < uint32(aF) {
		goto t
	}
	W = aF
u:
	e = 0
v:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2+e))))
	A = base.I32_extend8_s(z)
	if A < 0 {
		goto w
	}
	if ((l2+3)&-4-l2-e)&3 != 0 {
		goto x
	}
	if uint32(W) <= uint32(e) {
		s = e
		goto j
	}
	B = e
y:
	aG = l2 + B
	bg = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	bh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if (bg|bh)&-2139062144 != 0 {
		s = B
		goto j
	}
	X = B + 8
	if uint32(X) < uint32(W) {
		B = X
		goto y
	}
	s = X
j:
	if uint32(l3) <= uint32(s) {
		t = s
		goto b
	}
	D = s
z:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(l2+D))))
	if bn < 0 {
		t = D
		goto b
	}
	aK = D + 1
	if l3 != aK {
		D = aK
		goto z
	}
i:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
A:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bo != 0 {
		goto B
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = -1
C:
	ag = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = b + 96
	return
B:
	E = b | 4
	g = b + 56
	ah = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aL = base.I32_wrap_i64(ah)
	if ah&4294967296 == 0 {
		goto D
	}
	aM = aL + base.I32_wrap_i64(int64(uint64(ah)>>40))&255
E:
	bp = m.G0
	p = bp - 48
	m.G0 = p
	j = Fn1130(m, 16999566, l2, l3, aL, aM, 16999558)
	a = m.M
	if j == 0 {
		goto F
	}
	bq = 0
	aN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aO = *(*int32)(unsafe.Add(a, _consts[48]))
	if aN == aO {
		goto l
	}
	br = Fn2627(m, aN, aO)
	a = m.M
	if br != 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, _consts[48]))
	aP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aP {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aP + 1
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ + 1
H:
	F = Fn12722(m, 8)
	a = m.M
	if F == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto m
	}
	Fn2144(m, j)
	a = m.M
m:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = F
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aU
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aT)
	ae = aU
n:
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	m.G0 = p + 48
	bv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bv != 1 {
		goto J
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
K:
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bz
	bP = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bR
	bA = *(*int32)(unsafe.Add(a, uint32(E)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bA
	ag = 1
	goto k
s:
	if l3 != 0 {
		goto L
	}
	ap = 0
	aC = ap
	aD = 1
	aE = ap
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aE
	ag = 0
	goto k
r:
	ai = 4
	K = l0 + ai
	aY = m.G0
	i = aY - 32
	m.G0 = i
	aj = 3
	ak = base.I32_div_u_s(l3, aj)
	al = ak << 2
	if l3-ak*aj != 0 {
		goto N
	}
	d = al
O:
	if d <= -1 {
		goto P
	}
	if d != 0 {
		goto Q
	}
	am = 1
	aZ = Fn9200(m, l2, l3, am, 0)
	a = m.M
	k = aZ
	q = am
R:
	if uint32(d) < uint32(k) {
		goto S
	}
	an = 0
	N = (an - k) & 3
	if N == an {
		goto d
	}
	v = d - k
	if d == k {
		goto e
	}
	O = q + k
	a1 = 61
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(a1)
	if N == 1 {
		goto d
	}
	if v == 1 {
		goto e
	}
	a2 = 61
	*(*uint8)(unsafe.Add(a, uint32(O)+1)) = uint8(a2)
	if N == 2 {
		goto d
	}
	if v == 2 {
		goto e
	}
	a3 = 61
	*(*uint8)(unsafe.Add(a, uint32(O)+2)) = uint8(a3)
d:
	Fn8838(m, i+12, q, d)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if a4 != 1 {
		*(*int32)(unsafe.Add(a, uint32(K)+8)) = d
		*(*int32)(unsafe.Add(a, uint32(K)+4)) = q
		*(*int32)(unsafe.Add(a, uint32(K))) = d
		m.G0 = i + 32
		goto C
	}
	bB = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bB
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	ao = 12
	Fn8600(m, 19580288, ao, i+ao, 19580272, 19580300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8611(m, v, v, 19578168)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn8618(m, k, d, d, 19578184)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn8633(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	d = al + ai
	goto O
Q:
	L = Fn12727(m, d, 1)
	a = m.M
	if L == 0 {
		goto T
	}
	a0 = Fn9200(m, l2, l3, L, d)
	a = m.M
	k = a0
	q = L
	goto R
L:
	aq = 0
	o = aq
	P = l2
	ar = l3
	w = 1
	x = aq
U:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4646))<<32 | base.I64_extend_i32_u(b+32)
	Fn8591(m, b+56, 19581927, b+48)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(l) <= uint32(x-o) {
		goto V
	}
	y = b + 36
	at = 1
	a6 = m.G0
	n = a6 - 16
	m.G0 = n
	Q = l + o
	if uint32(l) <= uint32(Q) {
		goto W
	}
	au = 0
	Fn8633(m, au, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aC = aA
	aD = U
	aE = V
	goto M
o:
	if a5 != 0 {
		Fn12726(m, as)
		a = m.M
	}
	aA = az + l
	aB = ar + -1
	if aB != 0 {
		o = aA
		P = P + 1
		ar = aB
		w = U
		x = V
		goto U
	}
	goto X
p:
	if l == 0 {
		goto Y
	}
	base.MemoryCopy(m, ay+T, as, l)
Y:
	be = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	az = T
	U = be
	V = bf
	goto o
V:
	if l == 0 {
		az = o
		U = w
		V = x
		goto o
	}
	T = o
	ay = w
	goto p
Z:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	T = bd
	ay = bc
	goto p
W:
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	a7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aw = 8
	ax = av << 1
	if uint32(Q) < uint32(ax) {
		goto aa
	}
	R = Q
ab:
	if uint32(R) < uint32(aw) {
		goto ac
	}
	S = R
ad:
	Fn8635(m, n+4, av, a7, S, at, at)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if a8 != 1 {
		goto ae
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn8633(m, a9, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	R = ax
	goto ab
ac:
	S = aw
	goto ad
ae:
	bb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = S
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bb
	m.G0 = n + 16
	goto Z
t:
	W = 0
	goto u
b:
	if uint32(t) < uint32(l3) {
		e = t
		goto v
	}
	goto i
x:
	t = e + 1
	goto b
w:
	h = 1103806595072
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[70]))))
	switch bi + -2 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	default:
		c = h
	}
a:
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = c | base.I64_extend_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	goto A
f:
	t = ac + 1
	goto b
c:
	ab = e + 2
	if uint32(l3) <= uint32(ab) {
		c = 0
		goto a
	}
	bm = int32(*(*int8)(unsafe.Add(a, uint32(l2+ab))))
	if bm <= -65 {
		ac = ab
		goto f
	}
	c = 2203318222848
	goto a
ai:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(l2+aI))))
	switch z + -240 {
	case 0:
		goto aj
	default:
	case 4:
		goto ak
	}
	if 2 < uint32((A+15)&255) {
		c = h
		goto a
	}
	if Z < -64 {
		goto g
	}
	c = h
	goto a
al:
	C = int32(*(*int8)(unsafe.Add(a, uint32(l2+aH))))
	switch z + -224 {
	case 0:
		goto am
	default:
	case 13:
		goto an
	}
	if uint32((A+31)&255) < 12 {
		goto ao
	}
	if A&-2 != -18 {
		c = h
		goto a
	}
	if C < -64 {
		goto c
	}
	c = h
	goto a
ap:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(l2+Y))))
	if -65 < bj {
		c = h
		goto a
	}
	ac = Y
	goto f
ah:
	aI = e + 1
	if uint32(aI) < uint32(l3) {
		goto ai
	}
	c = 0
	goto a
ag:
	aH = e + 1
	if uint32(aH) < uint32(l3) {
		goto al
	}
	c = 0
	goto a
af:
	Y = e + 1
	if uint32(Y) < uint32(l3) {
		goto ap
	}
	c = 0
	goto a
an:
	if -97 < C {
		c = h
		goto a
	}
	goto c
am:
	if C&-32 == -96 {
		goto c
	}
	c = h
	goto a
ao:
	if C < -64 {
		goto c
	}
	c = h
	goto a
g:
	aJ = e + 2
	if uint32(aJ) < uint32(l3) {
		goto aq
	}
	c = 0
	goto a
ak:
	if -113 < Z {
		c = h
		goto a
	}
	goto g
aj:
	if uint32((Z+112)&255) < 48 {
		goto g
	}
	c = h
	goto a
aq:
	bk = int32(*(*int8)(unsafe.Add(a, uint32(l2+aJ))))
	if !(bk <= -65) {
		c = 2203318222848
		goto a
	}
	aa = e + 3
	if uint32(l3) <= uint32(aa) {
		c = 0
		goto a
	}
	bl = int32(*(*int8)(unsafe.Add(a, uint32(l2+aa))))
	if bl < -64 {
		ac = aa
		goto f
	}
	c = 3302829850624
	goto a
D:
	aM = l3
	goto E
I:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	H = p + 8
	bD = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bG
	ae = 1
	goto n
ar:
	Fn8566(m, p+8)
	a = m.M
	goto q
as:
	Fn8565(m, p+8, G)
	a = m.M
	goto q
l:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	ae = bq
	goto n
F:
	G = Fn4125(m)
	a = m.M
	if G == 0 {
		goto ar
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bt = *(*int32)(unsafe.Add(a, _consts[71]))
	if bt == 2 {
		goto at
	}
	Fn8564(m, p+47)
	a = m.M
at:
	bu = *(*int32)(unsafe.Add(a, _consts[72]))
	if bs != bu {
		goto as
	}
	Fn8570(m, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bw = m.G0
	f = bw - 32
	m.G0 = f
	bx = *(*int32)(unsafe.Add(a, uint32(af)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+87)))
	if by&64 != 0 {
		goto au
	}
	I = *(*int32)(unsafe.Add(a, _consts[73]))
	u = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741824 <= u {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = u + 1
	if u == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = u
	if u != 0 {
		goto h
	}
	Fn2144(m, I)
	a = m.M
h:
	aV = *(*int32)(unsafe.Add(a, _consts[60]))
	if 1073741823 < aV {
		goto av
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = aV + 1
av:
	J = Fn12722(m, 8)
	a = m.M
	if J == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(J))) = af
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19764944
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aW)
ax:
	bL = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	m.G0 = f + 32
	goto K
aw:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn8565(m, f, af)
	a = m.M
	goto ax
}
func Fn8902(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, g, D, s, i, t, h, u, E, F, n, v, w, o, c int32
	var G, j, d, b, e, k, H, I, x, y, J, f, K, p, z, l int32
	var L, N, A int32
	var B, C int64
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch r {
	case 0:
		goto d
	default:
	case 2:
		d = r
		b = q
		e = q
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g != 0 {
		goto e
	}
	d = 1
	b = 0
	e = 4
a:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if k == 0 {
		goto b
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[74]))
	if H < I {
		goto f
	}
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = -1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if J != y {
		goto g
	}
	z = y
	C = 0
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if l == 0 {
		goto c
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[74]))
	if N <= L {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z
	return
j:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8594(m, 19765812, 145, 19580316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8571(m, 4, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto m
	}
	d = o
	b = 0
	e = 1
	goto a
e:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = g << 2
	i = Fn12723(m, s)
	a = m.M
	if i == 0 {
		goto l
	}
	t = 1
	h = 0
	u = g
n:
	if g<<2 == h {
		d = t
		b = g
		e = i
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[74]))
	if F <= E {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(D+h)))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < v {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = v + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i+h))) = n
	w = u + -1
	if w != 0 {
		h = h + 4
		u = w
		goto n
	}
	d = t
	b = g
	e = i
	goto a
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = Fn12723(m, c)
	a = m.M
	if j == 0 {
		goto j
	}
	if c == 0 {
		d = o
		b = c
		e = j
		goto a
	}
	base.MemoryCopy(m, j, G, c)
	d = o
	b = c
	e = j
	goto a
f:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
	goto b
i:
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8571(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if f != 0 {
		goto q
	}
	B = 1
r:
	z = f
	C = base.I64_extend_i32_u(f)<<32 | B
	goto h
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p = Fn12723(m, f)
	a = m.M
	if p == 0 {
		goto p
	}
	if f == 0 {
		goto s
	}
	base.MemoryCopy(m, p, K, f)
s:
	B = base.I64_extend_i32_u(p)
	goto r
}
func Fn8930(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, b, ab, ac, u, ad, ae, E, o, af, ag, ah, ai, f, F, G int32
	var aj, ak, al, am, p, H, an, I, c, ao, ap, aq, l, J, ar, as int32
	var K, L, v, w, at, au, x, N, av, aw, O, P, y, n, e, ax int32
	var d, g, Q, R, z, ay, S, h, az, aA, aB, q, T, U, r, aC int32
	var aD, A, i, B, V, W, X, Y, C, aE, aF, D, j, s, Z, t int32
	var k int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	aa = m.G0
	b = aa - 96
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ab != 2 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = Fn862(m, ac, l1)
	a = m.M
	if u != 0 {
		k = u
		goto a
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	E = ae + 88
	o = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ad
	if o == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ag = *(*int32)(unsafe.Add(a, _consts[71]))
	if ag == 2 {
		goto j
	}
	ah = 0
	ai = m.G0
	f = ai - 16
	m.G0 = f
	F = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = ah
	G = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b + 95
	aj = *(*int32)(unsafe.Add(a, _consts[71]))
	if aj != 2 {
		goto k
	}
	Fn4273(m, G)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = F
	al = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if al == ak {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = f + 16
j:
	am = *(*int32)(unsafe.Add(a, _consts[72]))
	if af == am {
		goto l
	}
	p = b + 16
	H = 0
	an = m.G0
	I = 48
	c = an - I
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(H)
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ao)
	Fn11411(m, c+36, c+47)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = aJ
	m.G0 = c + I
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	t = b + 16
	aO = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	Fn8816(m, b+48)
	a = m.M
	k = u
a:
	m.G0 = b + 96
	return k
l:
	Fn8570(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	j = b + 16
	s = Fn12722(m, 8)
	a = m.M
	if s != 0 {
		goto n
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+87)))
	if aq&32 != 0 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, _consts[76]))
	if 1073741823 < l {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = l + 1
	if l == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = l
	if l != 0 {
		goto b
	}
	Fn2144(m, 20190240)
	a = m.M
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(J) < 2 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = ar
	L = as
q:
	v = K * 24
	w = L
r:
	if v != 0 {
		goto s
	}
	k = 0
	goto a
k:
	Fn11406(m, f+4)
	a = m.M
	goto c
o:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(N) < 2 {
		goto t
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = av
	P = aw
u:
	y = O * 24
	n = P
v:
	if y != 0 {
		goto w
	}
	k = 0
	goto a
p:
	K = J
	L = l0 + 4
	goto q
s:
	Fn8987(m, b+48, w, l1)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if at != 0 {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+52))
	x = au
y:
	if x == 0 {
		v = v + -24
		w = w + 24
		goto r
	}
	k = x
	goto a
x:
	Fn8988(m, b+48)
	a = m.M
	x = 0
	goto y
t:
	O = N
	P = l0 + 4
	goto u
w:
	e = b + 48
	ax = m.G0
	d = ax - 64
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
z:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	z = Fn1799(m, l1, g, d+12)
	a = m.M
	if z < R {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z != 0 {
		goto B
	}
	S = 0
C:
	q = S
d:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
e:
	if -1 < z {
		goto D
	}
	r = d + 24
	aK = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aN
	C = 1
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	m.G0 = d + 64
	aE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aE != 0 {
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	D = aF
F:
	if D == 0 {
		y = y + -24
		n = n + 24
		goto v
	}
	k = D
	goto a
A:
	h = Fn4125(m)
	a = m.M
	if h == 0 {
		goto G
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = *(*int32)(unsafe.Add(a, _consts[71]))
	if aA == 2 {
		goto H
	}
	Fn8564(m, d+63)
	a = m.M
H:
	aB = *(*int32)(unsafe.Add(a, _consts[72]))
	if az == aB {
		goto I
	}
	Fn8565(m, d+24, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 1
	q = h
	goto d
B:
	S = ay
	goto C
I:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	Fn8566(m, d+24)
	a = m.M
	q = h
	goto d
D:
	if q == 0 {
		goto J
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	A = aD
	i = q
	B = aC << 4
K:
	if B == 0 {
		goto L
	}
	V = Fn8993(m, A, i)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto g
	}
	Fn2144(m, i)
	a = m.M
g:
	if V != 0 {
		A = A + 16
		i = V
		B = B + -16
		goto K
	}
J:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Y
	C = Y
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	C = 0
	goto f
E:
	Fn8988(m, b+48)
	a = m.M
	D = 0
	goto F
n:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(s))) = 19765396
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Z)
	goto m
}
func Fn8949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a1, b, a2, aC, aD, ah, aE, aF, aG, at, aH, ai, aI, au, a3, a4 int32
	var av, aw, ax, aJ, aK, aL, aM, aN, ay, aO, az int32
	var a5, aP, a6, a7, aA, aQ, aR, a8, a9, ba, bb, aj, ak, ac, ad, s int64
	var t, u, v, w, x, y, ae, af, k, bc, bd, be, d, z, A, B int64
	var C, D, E, F, bf, bg, e, l, bh, aS, bi, f, G, H, I, J int64
	var K, L, N, aT, bj, g, n, aU, aV, bk, h, O, P, Q, R, S int64
	var T, U, bl, i, o, aW, r, ag, al, am, an, ao, ap, aq, ar, p int64
	var j, V, W, X, Y, Z, aa, ab, c, q, aX, aB, aY, aZ, as, a0 int64
	a1 = m.G0
	b = a1 - 32
	m.G0 = b
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a2 != 0 {
		goto e
	}
	az = 0
b:
	m.G0 = b + 32
	return az
e:
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	aA = (aP + base.I64_extend_i32_u(l2)) * 6364136223846793005
	if 8 < uint32(l2) {
		goto f
	}
	if 1 < uint32(l2) {
		goto g
	}
	aQ = 0
	if l2 != 1 {
		aj = aQ
		ak = aQ
		goto a
	}
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aj = aR
	ak = aR
a:
	ac = *(*int64)(unsafe.Add(a, uint32(b)))
	ad = ac ^ aj
	s = 56
	t = 65280
	u = 40
	v = 16711680
	w = 24
	x = 4278190080
	y = 8
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	af = ae ^ ak
	k = (ad<<(uint(s)%64) | ad&t<<(uint(u)%64) | (ad&v<<(uint(w)%64) | ad&x<<(uint(y)%64)) | (int64(uint64(ac)>>(uint(y)%64))&x | int64(uint64(ac)>>(uint(w)%64))&v | (int64(uint64(ac)>>(uint(u)%64))&t | int64(uint64(ac)>>(uint(s)%64))))) * (af ^ -1)
	bc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = base.I64_rotl(k<<(uint(s)%64)|k&t<<(uint(u)%64)|(k&v<<(uint(w)%64)|k&x<<(uint(y)%64))|(int64(uint64(k)>>(uint(y)%64))&x|int64(uint64(k)>>(uint(w)%64))&v|(int64(uint64(k)>>(uint(u)%64))&t|int64(uint64(k)>>(uint(s)%64))))^(bc+aA)^(af<<(uint(s)%64)|af&t<<(uint(u)%64)|(af&v<<(uint(w)%64)|af&x<<(uint(y)%64))|(int64(uint64(ae)>>(uint(y)%64))&x|int64(uint64(ae)>>(uint(w)%64))&v|(int64(uint64(ae)>>(uint(u)%64))&t|int64(uint64(ae)>>(uint(s)%64)))))*ad, int64(23))
c:
	ag = r ^ 255
	al = 56
	am = 65280
	an = 40
	ao = 16711680
	ap = 24
	aq = 4278190080
	ar = 8
	p = (ag<<(uint(al)%64) | ag&am<<(uint(an)%64) | (ag&ao<<(uint(ap)%64) | ag&aq<<(uint(ar)%64)) | (int64(uint64(r)>>(uint(ar)%64))&aq | int64(uint64(r)>>(uint(ap)%64))&ao | (int64(uint64(r)>>(uint(an)%64))&am | int64(uint64(r)>>(uint(al)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p<<(uint(al)%64) | p&am<<(uint(an)%64) | (p&ao<<(uint(ap)%64) | p&aq<<(uint(ar)%64)) | (int64(uint64(p)>>(uint(ar)%64))&aq | int64(uint64(p)>>(uint(ap)%64))&ao | (int64(uint64(p)>>(uint(an)%64))&am | int64(uint64(p)>>(uint(al)%64)))) ^ ag*3278503208170049880
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int64)(unsafe.Add(a, uint32(b)+24))
	V = 56
	W = 65280
	X = 40
	Y = 16711680
	Z = 24
	aa = 4278190080
	ab = 8
	c = *(*int64)(unsafe.Add(a, uint32(b)+16))
	q = (c<<(uint(V)%64) | c&W<<(uint(X)%64) | (c&Y<<(uint(Z)%64) | c&aa<<(uint(ab)%64)) | (int64(uint64(c)>>(uint(ab)%64))&aa | int64(uint64(c)>>(uint(Z)%64))&Y | (int64(uint64(c)>>(uint(X)%64))&W | int64(uint64(c)>>(uint(V)%64))))) * (j ^ -1)
	aX = base.I64_rotl((j<<(uint(V)%64)|j&W<<(uint(X)%64)|(j&Y<<(uint(Z)%64)|j&aa<<(uint(ab)%64))|(int64(uint64(j)>>(uint(ab)%64))&aa|int64(uint64(j)>>(uint(Z)%64))&Y|(int64(uint64(j)>>(uint(X)%64))&W|int64(uint64(j)>>(uint(V)%64)))))*c^(q<<(uint(V)%64)|q&W<<(uint(X)%64)|(q&Y<<(uint(Z)%64)|q&aa<<(uint(ab)%64))|(int64(uint64(q)>>(uint(ab)%64))&aa|int64(uint64(q)>>(uint(Z)%64))&Y|(int64(uint64(q)>>(uint(X)%64))&W|int64(uint64(q)>>(uint(V)%64))))), c)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = at & base.I32_wrap_i64(aX)
	aI = 0
h:
	aB = *(*int64)(unsafe.Add(a, uint32(aH+ai)))
	aY = aB ^ int64(uint64(aX)>>25)&127*72340172838076673
	aZ = (aY ^ -1) & (aY + -72340172838076673) & -9187201950435737472
	if aZ == 0 {
		goto i
	}
	as = aZ
j:
	au = aH - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(as)))>>3)+ai)&at<<4
	a3 = *(*int32)(unsafe.Add(a, uint32(au+-8)))
	if l2 != a3 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(au+-12)))
	av = 0
	if l2 == av {
		ay = av
		goto d
	}
	aw = l1
	ax = a4
	aJ = l2
l:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if aK != aL {
		goto m
	}
	aM = 1
	aN = aJ + -1
	if aN != 0 {
		aw = aw + aM
		ax = ax + aM
		aJ = aN
		goto l
	}
	ay = av
d:
	if ay == 0 {
		goto n
	}
k:
	a0 = (as + -1) & as
	if a0 != 0 {
		as = a0
		goto j
	}
i:
	if aB&(aB<<1)&-9187201950435737472 == 0 {
		goto o
	}
	az = 0
	goto b
f:
	if 16 < uint32(l2) {
		goto p
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)))
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = bd ^ be
	z = 56
	A = 65280
	B = 40
	C = 16711680
	D = 24
	E = 4278190080
	F = 8
	bf = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(l1+l2+-8)))
	e = bf ^ bg
	l = (d<<(uint(z)%64) | d&A<<(uint(B)%64) | (d&C<<(uint(D)%64) | d&E<<(uint(F)%64)) | (int64(uint64(d)>>(uint(F)%64))&E | int64(uint64(d)>>(uint(D)%64))&C | (int64(uint64(d)>>(uint(B)%64))&A | int64(uint64(d)>>(uint(z)%64))))) * (e ^ -1)
	bh = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = base.I64_rotl(l<<(uint(z)%64)|l&A<<(uint(B)%64)|(l&C<<(uint(D)%64)|l&E<<(uint(F)%64))|(int64(uint64(l)>>(uint(F)%64))&E|int64(uint64(l)>>(uint(D)%64))&C|(int64(uint64(l)>>(uint(B)%64))&A|int64(uint64(l)>>(uint(z)%64))))^(bh+aA)^(e<<(uint(z)%64)|e&A<<(uint(B)%64)|(e&C<<(uint(D)%64)|e&E<<(uint(F)%64))|(int64(uint64(e)>>(uint(F)%64))&E|int64(uint64(e)>>(uint(D)%64))&C|(int64(uint64(e)>>(uint(B)%64))&A|int64(uint64(e)>>(uint(z)%64)))))*d, int64(23))
	goto c
g:
	aC = l1 + l2
	if !(3 < uint32(l2)) {
		a8 = int64(*(*uint8)(unsafe.Add(a, uint32(aC+-1))))
		a9 = int64(*(*uint16)(unsafe.Add(a, uint32(l1))))
		aj = a9
		ak = a8
		goto a
	}
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(aC+-4))))
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aj = bb
	ak = ba
	goto a
p:
	aS = *(*int64)(unsafe.Add(a, uint32(b)))
	aD = l1 + l2 + -16
	bi = *(*int64)(unsafe.Add(a, uint32(aD)))
	f = aS ^ bi
	G = 56
	H = 65280
	I = 40
	J = 16711680
	K = 24
	L = 4278190080
	N = 8
	aT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	g = aT ^ bj
	n = (f<<(uint(G)%64) | f&H<<(uint(I)%64) | (f&J<<(uint(K)%64) | f&L<<(uint(N)%64)) | (int64(uint64(f)>>(uint(N)%64))&L | int64(uint64(f)>>(uint(K)%64))&J | (int64(uint64(f)>>(uint(I)%64))&H | int64(uint64(f)>>(uint(G)%64))))) * (g ^ -1)
	aU = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ah = l1
	aE = l2
	aV = base.I64_rotl(n<<(uint(G)%64)|n&H<<(uint(I)%64)|(n&J<<(uint(K)%64)|n&L<<(uint(N)%64))|(int64(uint64(n)>>(uint(N)%64))&L|int64(uint64(n)>>(uint(K)%64))&J|(int64(uint64(n)>>(uint(I)%64))&H|int64(uint64(n)>>(uint(G)%64))))^(aU+aA)^(g<<(uint(G)%64)|g&H<<(uint(I)%64)|(g&J<<(uint(K)%64)|g&L<<(uint(N)%64))|(int64(uint64(g)>>(uint(N)%64))&L|int64(uint64(g)>>(uint(K)%64))&J|(int64(uint64(g)>>(uint(I)%64))&H|int64(uint64(g)>>(uint(G)%64)))))*f, int64(23))
q:
	bk = *(*int64)(unsafe.Add(a, uint32(ah)))
	h = aS ^ bk
	O = 56
	P = 65280
	Q = 40
	R = 16711680
	S = 24
	T = 4278190080
	U = 8
	bl = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	i = aT ^ bl
	o = (h<<(uint(O)%64) | h&P<<(uint(Q)%64) | (h&R<<(uint(S)%64) | h&T<<(uint(U)%64)) | (int64(uint64(h)>>(uint(U)%64))&T | int64(uint64(h)>>(uint(S)%64))&R | (int64(uint64(h)>>(uint(Q)%64))&P | int64(uint64(h)>>(uint(O)%64))))) * (i ^ -1)
	aW = base.I64_rotl(o<<(uint(O)%64)|o&P<<(uint(Q)%64)|(o&R<<(uint(S)%64)|o&T<<(uint(U)%64))|(int64(uint64(o)>>(uint(U)%64))&T|int64(uint64(o)>>(uint(S)%64))&R|(int64(uint64(o)>>(uint(Q)%64))&P|int64(uint64(o)>>(uint(O)%64))))^(aV+aU)^(i<<(uint(O)%64)|i&P<<(uint(Q)%64)|(i&R<<(uint(S)%64)|i&T<<(uint(U)%64))|(int64(uint64(i)>>(uint(U)%64))&T|int64(uint64(i)>>(uint(S)%64))&R|(int64(uint64(i)>>(uint(Q)%64))&P|int64(uint64(i)>>(uint(O)%64)))))*h, int64(23))
	aF = 16
	aG = aE + -16
	if uint32(aF) < uint32(aG) {
		ah = ah + aF
		aE = aG
		aV = aW
		goto q
	}
	r = aW
	goto c
n:
	az = au + -4
	goto b
m:
	ay = aK - aL
	goto d
o:
	aO = aI + 8
	ai = (ai + aO) & at
	aI = aO
	goto h
}
func Fn8985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a1, b, a2, aA, aB, ah, aC, aD, aE, at, aF, ai, aG, aH, a3, a4 int32
	var au, av, aw, aI, aJ, aK, aL, aM, ax, aN, aO int32
	var a5, aP, a6, a7, ay, aQ, aR, a8, a9, ba, bb, aj, ak, ac, ad, s int64
	var t, u, v, w, x, y, ae, af, k, bc, bd, be, d, z, A, B int64
	var C, D, E, F, bf, bg, e, l, bh, aS, bi, f, G, H, I, J int64
	var K, L, N, aT, bj, g, n, aU, aV, bk, h, O, P, Q, R, S int64
	var T, U, bl, i, o, aW, r, ag, al, am, an, ao, ap, aq, ar, p int64
	var j, V, W, X, Y, Z, aa, ab, c, q, aX, az, aY, aZ, as, a0 int64
	a1 = m.G0
	b = a1 - 32
	m.G0 = b
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a2 == 0 {
		goto b
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	ay = (aP + base.I64_extend_i32_u(l2)) * 6364136223846793005
	if 8 < uint32(l2) {
		goto g
	}
	if 1 < uint32(l2) {
		goto h
	}
	aQ = 0
	if l2 != 1 {
		aj = aQ
		ak = aQ
		goto a
	}
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aj = aR
	ak = aR
a:
	ac = *(*int64)(unsafe.Add(a, uint32(b)))
	ad = ac ^ aj
	s = 56
	t = 65280
	u = 40
	v = 16711680
	w = 24
	x = 4278190080
	y = 8
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	af = ae ^ ak
	k = (ad<<(uint(s)%64) | ad&t<<(uint(u)%64) | (ad&v<<(uint(w)%64) | ad&x<<(uint(y)%64)) | (int64(uint64(ac)>>(uint(y)%64))&x | int64(uint64(ac)>>(uint(w)%64))&v | (int64(uint64(ac)>>(uint(u)%64))&t | int64(uint64(ac)>>(uint(s)%64))))) * (af ^ -1)
	bc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = base.I64_rotl(k<<(uint(s)%64)|k&t<<(uint(u)%64)|(k&v<<(uint(w)%64)|k&x<<(uint(y)%64))|(int64(uint64(k)>>(uint(y)%64))&x|int64(uint64(k)>>(uint(w)%64))&v|(int64(uint64(k)>>(uint(u)%64))&t|int64(uint64(k)>>(uint(s)%64))))^(bc+ay)^(af<<(uint(s)%64)|af&t<<(uint(u)%64)|(af&v<<(uint(w)%64)|af&x<<(uint(y)%64))|(int64(uint64(ae)>>(uint(y)%64))&x|int64(uint64(ae)>>(uint(w)%64))&v|(int64(uint64(ae)>>(uint(u)%64))&t|int64(uint64(ae)>>(uint(s)%64)))))*ad, int64(23))
c:
	ag = r ^ 255
	al = 56
	am = 65280
	an = 40
	ao = 16711680
	ap = 24
	aq = 4278190080
	ar = 8
	p = (ag<<(uint(al)%64) | ag&am<<(uint(an)%64) | (ag&ao<<(uint(ap)%64) | ag&aq<<(uint(ar)%64)) | (int64(uint64(r)>>(uint(ar)%64))&aq | int64(uint64(r)>>(uint(ap)%64))&ao | (int64(uint64(r)>>(uint(an)%64))&am | int64(uint64(r)>>(uint(al)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p<<(uint(al)%64) | p&am<<(uint(an)%64) | (p&ao<<(uint(ap)%64) | p&aq<<(uint(ar)%64)) | (int64(uint64(p)>>(uint(ar)%64))&aq | int64(uint64(p)>>(uint(ap)%64))&ao | (int64(uint64(p)>>(uint(an)%64))&am | int64(uint64(p)>>(uint(al)%64)))) ^ ag*3278503208170049880
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int64)(unsafe.Add(a, uint32(b)+24))
	V = 56
	W = 65280
	X = 40
	Y = 16711680
	Z = 24
	aa = 4278190080
	ab = 8
	c = *(*int64)(unsafe.Add(a, uint32(b)+16))
	q = (c<<(uint(V)%64) | c&W<<(uint(X)%64) | (c&Y<<(uint(Z)%64) | c&aa<<(uint(ab)%64)) | (int64(uint64(c)>>(uint(ab)%64))&aa | int64(uint64(c)>>(uint(Z)%64))&Y | (int64(uint64(c)>>(uint(X)%64))&W | int64(uint64(c)>>(uint(V)%64))))) * (j ^ -1)
	aX = base.I64_rotl((j<<(uint(V)%64)|j&W<<(uint(X)%64)|(j&Y<<(uint(Z)%64)|j&aa<<(uint(ab)%64))|(int64(uint64(j)>>(uint(ab)%64))&aa|int64(uint64(j)>>(uint(Z)%64))&Y|(int64(uint64(j)>>(uint(X)%64))&W|int64(uint64(j)>>(uint(V)%64)))))*c^(q<<(uint(V)%64)|q&W<<(uint(X)%64)|(q&Y<<(uint(Z)%64)|q&aa<<(uint(ab)%64))|(int64(uint64(q)>>(uint(ab)%64))&aa|int64(uint64(q)>>(uint(Z)%64))&Y|(int64(uint64(q)>>(uint(X)%64))&W|int64(uint64(q)>>(uint(V)%64))))), c)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = at & base.I32_wrap_i64(aX)
	aG = 0
i:
	az = *(*int64)(unsafe.Add(a, uint32(aF+ai)))
	aY = az ^ int64(uint64(aX)>>25)&127*72340172838076673
	aZ = (aY ^ -1) & (aY + -72340172838076673) & -9187201950435737472
	if aZ == 0 {
		goto d
	}
	as = aZ
j:
	aH = aF + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(as)))>>3)+ai)&at)*12
	a3 = *(*int32)(unsafe.Add(a, uint32(aH+-4)))
	if l2 != a3 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(aH+-8)))
	au = 0
	if l2 == au {
		ax = au
		goto f
	}
	av = l1
	aw = a4
	aI = l2
k:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if aJ != aK {
		goto l
	}
	aL = 1
	aM = aI + -1
	if aM != 0 {
		av = av + aL
		aw = aw + aL
		aI = aM
		goto k
	}
	ax = au
f:
	if ax != 0 {
		goto e
	}
	aO = 1
m:
	m.G0 = b + 32
	return aO
b:
	aO = 0
	goto m
g:
	if 16 < uint32(l2) {
		goto n
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)))
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = bd ^ be
	z = 56
	A = 65280
	B = 40
	C = 16711680
	D = 24
	E = 4278190080
	F = 8
	bf = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(l1+l2+-8)))
	e = bf ^ bg
	l = (d<<(uint(z)%64) | d&A<<(uint(B)%64) | (d&C<<(uint(D)%64) | d&E<<(uint(F)%64)) | (int64(uint64(d)>>(uint(F)%64))&E | int64(uint64(d)>>(uint(D)%64))&C | (int64(uint64(d)>>(uint(B)%64))&A | int64(uint64(d)>>(uint(z)%64))))) * (e ^ -1)
	bh = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = base.I64_rotl(l<<(uint(z)%64)|l&A<<(uint(B)%64)|(l&C<<(uint(D)%64)|l&E<<(uint(F)%64))|(int64(uint64(l)>>(uint(F)%64))&E|int64(uint64(l)>>(uint(D)%64))&C|(int64(uint64(l)>>(uint(B)%64))&A|int64(uint64(l)>>(uint(z)%64))))^(bh+ay)^(e<<(uint(z)%64)|e&A<<(uint(B)%64)|(e&C<<(uint(D)%64)|e&E<<(uint(F)%64))|(int64(uint64(e)>>(uint(F)%64))&E|int64(uint64(e)>>(uint(D)%64))&C|(int64(uint64(e)>>(uint(B)%64))&A|int64(uint64(e)>>(uint(z)%64)))))*d, int64(23))
	goto c
h:
	aA = l1 + l2
	if !(3 < uint32(l2)) {
		a8 = int64(*(*uint8)(unsafe.Add(a, uint32(aA+-1))))
		a9 = int64(*(*uint16)(unsafe.Add(a, uint32(l1))))
		aj = a9
		ak = a8
		goto a
	}
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(aA+-4))))
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aj = bb
	ak = ba
	goto a
n:
	aS = *(*int64)(unsafe.Add(a, uint32(b)))
	aB = l1 + l2 + -16
	bi = *(*int64)(unsafe.Add(a, uint32(aB)))
	f = aS ^ bi
	G = 56
	H = 65280
	I = 40
	J = 16711680
	K = 24
	L = 4278190080
	N = 8
	aT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	g = aT ^ bj
	n = (f<<(uint(G)%64) | f&H<<(uint(I)%64) | (f&J<<(uint(K)%64) | f&L<<(uint(N)%64)) | (int64(uint64(f)>>(uint(N)%64))&L | int64(uint64(f)>>(uint(K)%64))&J | (int64(uint64(f)>>(uint(I)%64))&H | int64(uint64(f)>>(uint(G)%64))))) * (g ^ -1)
	aU = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ah = l1
	aC = l2
	aV = base.I64_rotl(n<<(uint(G)%64)|n&H<<(uint(I)%64)|(n&J<<(uint(K)%64)|n&L<<(uint(N)%64))|(int64(uint64(n)>>(uint(N)%64))&L|int64(uint64(n)>>(uint(K)%64))&J|(int64(uint64(n)>>(uint(I)%64))&H|int64(uint64(n)>>(uint(G)%64))))^(aU+ay)^(g<<(uint(G)%64)|g&H<<(uint(I)%64)|(g&J<<(uint(K)%64)|g&L<<(uint(N)%64))|(int64(uint64(g)>>(uint(N)%64))&L|int64(uint64(g)>>(uint(K)%64))&J|(int64(uint64(g)>>(uint(I)%64))&H|int64(uint64(g)>>(uint(G)%64)))))*f, int64(23))
o:
	bk = *(*int64)(unsafe.Add(a, uint32(ah)))
	h = aS ^ bk
	O = 56
	P = 65280
	Q = 40
	R = 16711680
	S = 24
	T = 4278190080
	U = 8
	bl = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	i = aT ^ bl
	o = (h<<(uint(O)%64) | h&P<<(uint(Q)%64) | (h&R<<(uint(S)%64) | h&T<<(uint(U)%64)) | (int64(uint64(h)>>(uint(U)%64))&T | int64(uint64(h)>>(uint(S)%64))&R | (int64(uint64(h)>>(uint(Q)%64))&P | int64(uint64(h)>>(uint(O)%64))))) * (i ^ -1)
	aW = base.I64_rotl(o<<(uint(O)%64)|o&P<<(uint(Q)%64)|(o&R<<(uint(S)%64)|o&T<<(uint(U)%64))|(int64(uint64(o)>>(uint(U)%64))&T|int64(uint64(o)>>(uint(S)%64))&R|(int64(uint64(o)>>(uint(Q)%64))&P|int64(uint64(o)>>(uint(O)%64))))^(aV+aU)^(i<<(uint(O)%64)|i&P<<(uint(Q)%64)|(i&R<<(uint(S)%64)|i&T<<(uint(U)%64))|(int64(uint64(i)>>(uint(U)%64))&T|int64(uint64(i)>>(uint(S)%64))&R|(int64(uint64(i)>>(uint(Q)%64))&P|int64(uint64(i)>>(uint(O)%64)))))*h, int64(23))
	aD = 16
	aE = aC + -16
	if uint32(aD) < uint32(aE) {
		ah = ah + aD
		aC = aE
		aV = aW
		goto o
	}
	r = aW
	goto c
d:
	if az&(az<<1)&-9187201950435737472 != 0 {
		goto b
	}
	aN = aG + 8
	ai = (ai + aN) & at
	aG = aN
	goto i
e:
	a0 = (as + -1) & as
	if a0 != 0 {
		as = a0
		goto j
	}
	goto d
l:
	ax = aJ - aK
	goto f
}
func Fn9152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, b, B, d, C, D, k, g, E, F, G, H, e, l, n, I int32
	var J, K, L, h, o, N, p, c, O, f, i, q, j, r, P, Q int32
	var R, s, t, S, T, U, V, W, u, v, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, w, x, y, z int64
	A = m.G0
	b = A - 176
	m.G0 = b
	if l2&1 == 0 {
		goto f
	}
	if l1 == 20198636 {
		goto g
	}
f:
	if l1 == l3 {
		goto h
	}
	if l4 == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	d = Fn862(m, B, l1)
	a = m.M
	if d != 0 {
		goto i
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	k = D + 88
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if g == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, _consts[71]))
	if F == 2 {
		goto k
	}
	G = 0
	H = m.G0
	e = H - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = G
	n = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 175
	I = *(*int32)(unsafe.Add(a, _consts[71]))
	if I != 2 {
		goto l
	}
	Fn4273(m, n)
	a = m.M
	J = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = l
	K = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if K == J {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = e + 16
k:
	L = *(*int32)(unsafe.Add(a, _consts[72]))
	if E == L {
		goto m
	}
	h = b + 136
	o = 0
	N = m.G0
	p = 48
	c = N - p
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(o)
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(O)
	Fn11411(m, c+36, c+47)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = ac
	m.G0 = c + p
n:
	j = b + 136
	ad = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
o:
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+42)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+34)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+26)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+18)) = z
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(X)
b:
	m.G0 = b + 176
	return
p:
	Y = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(Y)
	goto b
e:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[74]))
	if V < W {
		goto q
	}
	Fn8601(m, d)
	a = m.M
c:
	if r == 0 {
		goto p
	}
	goto o
a:
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(U)
	goto b
h:
	T = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(T)
	goto b
m:
	Fn8570(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	S = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(S)
	goto b
i:
	Fn8690(m, b+88, d)
	a = m.M
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if r != 1 {
		goto r
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	goto e
j:
	f = b + 136
	i = Fn12722(m, 8)
	a = m.M
	if i != 0 {
		goto s
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn11406(m, e+4)
	a = m.M
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(i))) = 19765396
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(q)
	goto n
r:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if P != 0 {
		goto e
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[74]))
	if !(Q < R) {
		Fn8601(m, d)
		a = m.M
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
q:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
	goto c
}
func Fn9202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bc, b, p, al, bd, be, bf, am, bg, an, ao, ap, bh, bi, aq, ar int32
	var n, bj, c, q, as, i, at, au, av, bk, r, s, aw, bl, t, ax int32
	var bm, bn, u, v, ay, bo, w, az, bp, bq, x, y, aA, br, z, aB int32
	var bs, A, bt, bu, bv, bw, bx, d, B, aC, j, aD, aE, aF, by, C int32
	var D, aG, bz, E, aH, bA, bB, F, G, aI, bC, H, aJ, bD, bE, I int32
	var J, aK, bF, K, aL, bG, L, g, N, aM, aN, aO, bH, bI, aP, o int32
	var bJ, e, O, aQ, k, aR, aS, aT, bK, P, Q, aU, bL, R, aV, bM int32
	var bN, S, T, aW, bO, U, aX, bP, bQ, V, W, aY, bR, X, aZ, bS int32
	var Y, bT, bU, bV, bW, bX, f, Z, a0, l, a1, a2, a3, bY, aa, ab int32
	var a4, bZ, ac, a5, b0, b1, ad, ae, a6, b2, af, a7, b3, b4, ag, ah int32
	var a8, b5, ai, a9, b6, aj, b7, b8, b9, ca, h, ba, ak, cb, cc, cd int32
	var ce, bb int32
	var cf, cg, ch int64
	bc = m.G0
	b = bc - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+12))
	am = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, bd, 20106744, 1)
	a = m.M
	if p != 0 {
		goto h
	}
	ak = am
c:
	if ak != 0 {
		bb = 1
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	ce = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, cb, 20106745, 1)
	a = m.M
	bb = ce
i:
	m.G0 = b + 48
	return bb
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	if am != 0 {
		g = 1
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bg&128 == 0 {
		goto j
	}
	an = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, ao, 19775650, an)
	a = m.M
	if bi != 0 {
		g = an
		goto a
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	ar = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + ar
	n = b + 32
	bj = m.G0
	c = bj - ar
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(b+12)))
	as = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if as&33554432 != 0 {
		goto k
	}
	if as&67108864 != 0 {
		goto l
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32(i) < 10 {
		r = 3
		s = i
		goto m
	}
	at = 1
	au = 100
	av = base.I32_div_u_s(i, au)
	bk = int32(*(*uint16)(unsafe.Add(a, uint32((i-av*au)&255<<(uint(at)%32))+uint32(_consts[79]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bk)
	r = at
	s = av
m:
	if i == 0 {
		goto n
	}
	if s == 0 {
		t = r
		goto o
	}
n:
	aw = r + -1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(c+11+aw))) = uint8(bl)
	t = aw
o:
	ax = 1
	bm = Fn9165(m, n, ax, ax, 0, c+11+t, t^3)
	a = m.M
	A = bm
d:
	m.G0 = c + 16
	if A != 0 {
		g = aq
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, bt, 19630309, 2)
	a = m.M
	g = bw
a:
	if p == 1 {
		ak = g
		goto c
	}
	N = al + 1
	aM = p + -1
	aN = g
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	aO = 1
	if aN&aO != 0 {
		h = aO
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bH&128 == 0 {
		goto q
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(bI)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	aP = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + aP
	o = b + 32
	bJ = m.G0
	e = bJ - aP
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aQ&33554432 != 0 {
		goto r
	}
	if aQ&67108864 != 0 {
		goto s
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32(k) < 10 {
		P = 3
		Q = k
		goto t
	}
	aR = 1
	aS = 100
	aT = base.I32_div_u_s(k, aS)
	bK = int32(*(*uint16)(unsafe.Add(a, uint32((k-aT*aS)&255<<(uint(aR)%32))+uint32(_consts[79]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(bK)
	P = aR
	Q = aT
t:
	if k == 0 {
		goto u
	}
	if Q == 0 {
		R = P
		goto v
	}
u:
	aU = P + -1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(e+11+aU))) = uint8(bL)
	R = aU
v:
	aV = 1
	bM = Fn9165(m, o, aV, aV, 0, e+11+R, R^3)
	a = m.M
	Y = bM
e:
	m.G0 = e + 16
	if Y == 0 {
		goto w
	}
	h = 1
b:
	ba = aM + -1
	if ba != 0 {
		N = N + 1
		aM = ba
		aN = h
		goto p
	}
	ak = h
	goto c
j:
	bx = m.G0
	d = bx - 16
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC&33554432 != 0 {
		goto x
	}
	if aC&67108864 != 0 {
		goto y
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if uint32(j) < 10 {
		C = 3
		D = j
		goto z
	}
	aD = 1
	aE = 100
	aF = base.I32_div_u_s(j, aE)
	by = int32(*(*uint16)(unsafe.Add(a, uint32((j-aF*aE)&255<<(uint(aD)%32))+uint32(_consts[79]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(by)
	C = aD
	D = aF
z:
	if j == 0 {
		goto A
	}
	if D == 0 {
		E = C
		goto B
	}
A:
	aG = C + -1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(d+11+aG))) = uint8(bz)
	E = aG
B:
	aH = 1
	bA = Fn9165(m, l1, aH, aH, 0, d+11+E, E^3)
	a = m.M
	L = bA
f:
	m.G0 = d + 16
	g = L
	goto a
l:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	x = 3
	y = bq
C:
	aA = 15
	br = int32(*(*uint8)(unsafe.Add(a, uint32(y&aA)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(c+14+x+-2))) = uint8(br)
	z = x + -1
	aB = int32(uint32(y)>>4) & aA
	if aB != 0 {
		x = z
		y = aB
		goto C
	}
	bs = Fn9165(m, n, 1, 20106596, 2, c+14+z+-1, 3-z)
	a = m.M
	A = bs
	goto d
k:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	u = 3
	v = bn
D:
	ay = 15
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(v&ay)+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(a, uint32(c+9+u+-2))) = uint8(bo)
	w = u + -1
	az = int32(uint32(v)>>4) & ay
	if az != 0 {
		u = w
		v = az
		goto D
	}
	bp = Fn9165(m, n, 1, 20106596, 2, c+9+w+-1, 3-w)
	a = m.M
	A = bp
	goto d
y:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	I = 3
	J = bE
E:
	aK = 15
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(J&aK)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+I+-2))) = uint8(bF)
	K = I + -1
	aL = int32(uint32(J)>>4) & aK
	if aL != 0 {
		I = K
		J = aL
		goto E
	}
	bG = Fn9165(m, l1, 1, 20106596, 2, d+14+K+-1, 3-K)
	a = m.M
	L = bG
	goto f
x:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	F = 3
	G = bB
F:
	aI = 15
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(G&aI)+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+F+-2))) = uint8(bC)
	H = F + -1
	aJ = int32(uint32(G)>>4) & aI
	if aJ != 0 {
		F = H
		G = aJ
		goto F
	}
	bD = Fn9165(m, l1, 1, 20106596, 2, d+9+H+-1, 3-H)
	a = m.M
	L = bD
	goto f
w:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	ca = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, b7, 19630309, 2)
	a = m.M
	h = ca
	goto b
q:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	bW = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, bT, 19774836, 2)
	a = m.M
	if bW != 0 {
		h = 1
		goto b
	}
	bX = m.G0
	f = bX - 16
	m.G0 = f
	Z = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a0&33554432 != 0 {
		goto G
	}
	if a0&67108864 != 0 {
		goto H
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32(l) < 10 {
		aa = 3
		ab = l
		goto I
	}
	a1 = 1
	a2 = 100
	a3 = base.I32_div_u_s(l, a2)
	bY = int32(*(*uint16)(unsafe.Add(a, uint32((l-a3*a2)&255<<(uint(a1)%32))+uint32(_consts[79]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(bY)
	aa = a1
	ab = a3
I:
	if l == 0 {
		goto J
	}
	if ab == 0 {
		ac = aa
		goto K
	}
J:
	a4 = aa + -1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(f+11+a4))) = uint8(bZ)
	ac = a4
K:
	a5 = 1
	b0 = Fn9165(m, l1, a5, a5, 0, f+11+ac, ac^3)
	a = m.M
	aj = b0
g:
	m.G0 = f + 16
	h = aj
	goto b
s:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	V = 3
	W = bQ
L:
	aY = 15
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(W&aY)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(e+14+V+-2))) = uint8(bR)
	X = V + -1
	aZ = int32(uint32(W)>>4) & aY
	if aZ != 0 {
		V = X
		W = aZ
		goto L
	}
	bS = Fn9165(m, o, 1, 20106596, 2, e+14+X+-1, 3-X)
	a = m.M
	Y = bS
	goto e
r:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	S = 3
	T = bN
M:
	aW = 15
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(T&aW)+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(a, uint32(e+9+S+-2))) = uint8(bO)
	U = S + -1
	aX = int32(uint32(T)>>4) & aW
	if aX != 0 {
		S = U
		T = aX
		goto M
	}
	bP = Fn9165(m, o, 1, 20106596, 2, e+9+U+-1, 3-U)
	a = m.M
	Y = bP
	goto e
H:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ag = 3
	ah = b4
N:
	a8 = 15
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ah&a8)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(f+14+ag+-2))) = uint8(b5)
	ai = ag + -1
	a9 = int32(uint32(ah)>>4) & a8
	if a9 != 0 {
		ag = ai
		ah = a9
		goto N
	}
	b6 = Fn9165(m, l1, 1, 20106596, 2, f+14+ai+-1, 3-ai)
	a = m.M
	aj = b6
	goto g
G:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ad = 3
	ae = b1
O:
	a6 = 15
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ae&a6)+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(a, uint32(f+9+ad+-2))) = uint8(b2)
	af = ad + -1
	a7 = int32(uint32(ae)>>4) & a6
	if a7 != 0 {
		ad = af
		ae = a7
		goto O
	}
	b3 = Fn9165(m, l1, 1, 20106596, 2, f+9+af+-1, 3-af)
	a = m.M
	aj = b3
	goto g
}
func Fn9216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, u, v, w, c, j, x, d, b, i, y, k, l, R, z, A int32
	var n, S, B, C, D, o, E, F, G, H, I, J, s, e, p, T int32
	var K, q, L, f, U, g, r, N, O, P, V, W, X, Y, Q, Z int32
	var aa, t int32
	h = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = h
	j = h
	x = h
h:
	if x&1 != 0 {
		t = h
		goto d
	}
	if uint32(l2) < uint32(j) {
		g = j
		goto a
	}
	d = j
i:
	b = l1 + d
	i = l2 - d
	if 7 < uint32(i) {
		goto j
	}
	if l2 != d {
		goto k
	}
	g = l2
a:
	if l2 == c {
		t = h
		goto d
	}
	r = l2
	N = g
	O = 1
	P = c
l:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if V == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(u)+12))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, v, 19641951, 4)
	a = m.M
	if X != 0 {
		goto n
	}
m:
	if r == c {
		Q = 0
		goto o
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+r+-1))))
	Q = base.B2i32(Y == 10)
o:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(Q)
	Z = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, v, l1+c, r-c)
	a = m.M
	if aa == 0 {
		c = P
		j = N
		x = O
		goto h
	}
n:
	t = 1
d:
	return t
e:
	g = f
	goto a
b:
	L = q + d
	f = L + 1
	if uint32(l2) <= uint32(L) {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b+q))))
	if U != 10 {
		goto f
	}
	r = f
	N = f
	O = 0
	P = f
	goto l
c:
	if i != e {
		goto p
	}
	g = l2
	goto a
g:
	o = C
q:
	E = 16843008
	F = b + o
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = 168430090
	I = *(*int32)(unsafe.Add(a, uint32(F+4)))
	J = -2139062144
	if (E-(G^H)|G)&(E-(I^H)|I)&J != J {
		e = o
		goto c
	}
	s = o + 8
	if uint32(s) <= uint32(D) {
		o = s
		goto q
	}
	e = s
	goto c
r:
	C = 0
	D = i + -8
	goto g
k:
	n = 0
s:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b+n))))
	if S == 10 {
		q = n
		goto b
	}
	B = n + 1
	if i != B {
		n = B
		goto s
	}
	g = l2
	goto a
j:
	y = (b + 3) & -4
	if y == b {
		goto r
	}
	k = y - b
	l = 0
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b+l))))
	if R == 10 {
		q = l
		goto b
	}
	z = l + 1
	if k != z {
		l = z
		goto t
	}
	A = i + -8
	if uint32(A) < uint32(k) {
		e = k
		goto c
	}
	C = k
	D = A
	goto g
p:
	p = 0
u:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+e+p))))
	if T == 10 {
		goto v
	}
	K = p + 1
	if l2-e-d != K {
		p = K
		goto u
	}
	g = l2
	goto a
v:
	q = p + e
	goto b
f:
	if uint32(f) <= uint32(l2) {
		d = f
		goto i
	}
	goto e
	goto e
}
func Fn9248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, n, c, o, p, q, r, s, t, u, h, b, v, e, w, i int32
	var j, k, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, l, O, P, Q, R, f, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, d int32
	var ah int64
	g = 0
	n = m.G0
	c = n - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, 19612105, 14)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	s = Fn8678(m, c+8, 19612002, 15, l0+12, 4681)
	a = m.M
	t = Fn8678(m, s, 19611886, 6, l0+16, 4689)
	a = m.M
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if u == g {
		goto b
	}
	d = 1
a:
	m.G0 = c + 32
	return d
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(t)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if v&128 != 0 {
		goto c
	}
	e = 1
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	i = h & e
	if i != 0 {
		goto d
	}
	j = 19630303
e:
	if i != 0 {
		goto f
	}
	k = 3
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, j, k)
	a = m.M
	if z != 0 {
		d = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 20110390, 4)
	a = m.M
	if D != 0 {
		d = e
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, 19776222, 2)
	a = m.M
	if H != 0 {
		d = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = Fn9162(m, I, J, K, L)
	a = m.M
	if N != 0 {
		d = e
		goto a
	}
h:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if Y&128 != 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, 19630533, 2)
	a = m.M
	d = ac
	goto a
c:
	l = 1
	if h&l != 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, O, 19630306, 3)
	a = m.M
	if R != 0 {
		d = l
		goto a
	}
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(f)
	ah = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	S = Fn9216(m, c+16, 20110390, 4)
	a = m.M
	if S != 0 {
		d = f
		goto a
	}
	T = Fn9216(m, c+16, 19776222, 2)
	a = m.M
	if T != 0 {
		d = f
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = Fn9162(m, U, V, c+16, 19630584)
	a = m.M
	if W != 0 {
		d = f
		goto a
	}
	X = Fn9216(m, c+16, 19630309, 2)
	a = m.M
	if X == 0 {
		goto h
	}
	d = 1
	goto a
d:
	j = 19774836
	goto e
f:
	k = 2
	goto g
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, 19774971, 1)
	a = m.M
	d = ag
	goto a
}
func Fn9249(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, c, p, h, q, r, s, t, u, v, i, b, w, e, x int32
	var j, k, l, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, n, P, Q, R, S, f, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, d int32
	var ai int64
	g = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = 15
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, p, 19612148, h)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	t = Fn8678(m, c+8, 19612002, h, l0+12, 4681)
	a = m.M
	u = Fn8678(m, t, 19611886, 6, l0+16, 4689)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if v == g {
		goto b
	}
	d = 1
a:
	m.G0 = c + 32
	return d
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if w&128 != 0 {
		goto c
	}
	e = 1
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	j = i & e
	if j != 0 {
		goto d
	}
	k = 19630303
e:
	if j != 0 {
		goto f
	}
	l = 3
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, k, l)
	a = m.M
	if A != 0 {
		d = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 20110390, 4)
	a = m.M
	if E != 0 {
		d = e
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 19776222, 2)
	a = m.M
	if I != 0 {
		d = e
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = Fn9162(m, J, K, L, N)
	a = m.M
	if O != 0 {
		d = e
		goto a
	}
h:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if Z&128 != 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, aa, 19630533, 2)
	a = m.M
	d = ad
	goto a
c:
	n = 1
	if i&n != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19630306, 3)
	a = m.M
	if S != 0 {
		d = n
		goto a
	}
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(f)
	ai = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	T = Fn9216(m, c+16, 20110390, 4)
	a = m.M
	if T != 0 {
		d = f
		goto a
	}
	U = Fn9216(m, c+16, 19776222, 2)
	a = m.M
	if U != 0 {
		d = f
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = Fn9162(m, V, W, c+16, 19630584)
	a = m.M
	if X != 0 {
		d = f
		goto a
	}
	Y = Fn9216(m, c+16, 19630309, 2)
	a = m.M
	if Y == 0 {
		goto h
	}
	d = 1
	goto a
d:
	k = 19774836
	goto e
f:
	l = 2
	goto g
i:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, ae, 19774971, 1)
	a = m.M
	d = ah
	goto a
}
func Fn9262(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, c, p, q, r, s, h, t, u, v, i, b, w, e, x int32
	var j, k, l, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, n, P, Q, R, S, f, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, d int32
	var ai int64
	g = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, p, 19612017, 22)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	h = 4681
	t = Fn8678(m, c+8, 19589421, 4, l0+12, h)
	a = m.M
	u = Fn8678(m, t, 19581965, 6, l0+16, h)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if v == g {
		goto b
	}
	d = 1
a:
	m.G0 = c + 32
	return d
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if w&128 != 0 {
		goto c
	}
	e = 1
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	j = i & e
	if j != 0 {
		goto d
	}
	k = 19630303
e:
	if j != 0 {
		goto f
	}
	l = 3
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, k, l)
	a = m.M
	if A != 0 {
		d = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 20110390, 4)
	a = m.M
	if E != 0 {
		d = e
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 19776222, 2)
	a = m.M
	if I != 0 {
		d = e
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = Fn9162(m, J, K, L, N)
	a = m.M
	if O != 0 {
		d = e
		goto a
	}
h:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if Z&128 != 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, aa, 19630533, 2)
	a = m.M
	d = ad
	goto a
c:
	n = 1
	if i&n != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19630306, 3)
	a = m.M
	if S != 0 {
		d = n
		goto a
	}
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(f)
	ai = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	T = Fn9216(m, c+16, 20110390, 4)
	a = m.M
	if T != 0 {
		d = f
		goto a
	}
	U = Fn9216(m, c+16, 19776222, 2)
	a = m.M
	if U != 0 {
		d = f
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = Fn9162(m, V, W, c+16, 19630584)
	a = m.M
	if X != 0 {
		d = f
		goto a
	}
	Y = Fn9216(m, c+16, 19630309, 2)
	a = m.M
	if Y == 0 {
		goto h
	}
	d = 1
	goto a
d:
	k = 19774836
	goto e
f:
	l = 2
	goto g
i:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, ae, 19774971, 1)
	a = m.M
	d = ah
	goto a
}
func Fn9301(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, e, v, w, x, j, k, y, z, f, g, A, l, B, C int32
	var D, E, n, F, G, H, I, J, K, c, o, p, h, q, r, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, d, s, i, Y, Z int32
	var aa, ab, t int32
	var ac, ad, ae, af int64
	u = m.G0
	b = u - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 20106744, 1)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(k) < 2 {
		f = k
		g = e + 4
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(e)+4))
		z = *(*int32)(unsafe.Add(a, uint32(e)+8))
		f = y
		g = z
	}
	if f != 0 {
		if j != 0 {
			c = 1
		} else {
			A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if A&128 == 0 {
				K = Fn9302(m, g, l1)
				a = m.M
				c = K
			} else {
				l = 1
				B = *(*int32)(unsafe.Add(a, uint32(l1)))
				C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19775650, l)
				a = m.M
				if E != 0 {
					c = l
				} else {
					ac = *(*int64)(unsafe.Add(a, uint32(l1)))
					n = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(n)
					*(*int64)(unsafe.Add(a, uint32(b))) = ac
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
					ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					F = Fn9302(m, g, b+16)
					a = m.M
					if F != 0 {
						c = n
					} else {
						G = *(*int32)(unsafe.Add(a, uint32(b)+16))
						H = *(*int32)(unsafe.Add(a, uint32(b)+20))
						I = *(*int32)(unsafe.Add(a, uint32(H)+12))
						J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, 19630309, 2)
						a = m.M
						c = J
					}
				}
			}
		}
		if f == 1 {
			i = c
		} else {
			o = 24
			p = c
			h = g + o
			q = f*o + -24
			for {
				r = 1
				if p&r != 0 {
					d = r
				} else {
					L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if L&128 == 0 {
						P = *(*int32)(unsafe.Add(a, uint32(l1)))
						Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
						S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19774836, 2)
						a = m.M
						if S != 0 {
							d = 1
						} else {
							T = Fn9302(m, h, l1)
							a = m.M
							d = T
						}
					} else {
						ae = *(*int64)(unsafe.Add(a, uint32(l1)))
						N = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(N)
						*(*int64)(unsafe.Add(a, uint32(b))) = ae
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
						af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						O = Fn9302(m, h, b+16)
						a = m.M
						if O == 0 {
							U = *(*int32)(unsafe.Add(a, uint32(b)+16))
							V = *(*int32)(unsafe.Add(a, uint32(b)+20))
							W = *(*int32)(unsafe.Add(a, uint32(V)+12))
							X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, 19630309, 2)
							a = m.M
							d = X
						} else {
							d = 1
						}
					}
				}
				s = q + -24
				if s != 0 {
					p = d
					h = h + 24
					q = s
					continue
				}
				break
				break
			}
			i = d
		}
	} else {
		i = j
	}
	if i != 0 {
		t = 1
	} else {
		Y = *(*int32)(unsafe.Add(a, uint32(l1)))
		Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
		ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, 20106745, 1)
		a = m.M
		t = ab
	}
	m.G0 = b + 32
	return t
}
func Fn9346(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, j, c, T, U, x, k, h, l, n, y, z, A int32
	var o, B, V, C, p, q, W, X, r, d, Y, Z, D, s, E, F int32
	var i, G, aa, t, H, g, I, J, ab, ac, K, ad, L, ae, af, ag int32
	var u, N, O, P, v, ah, e, w, ai, f int32
	Q = m.G0
	b = Q - 48
	m.G0 = b
	R = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if R == 3 {
		x = 20512832
		goto g
	}
	S = m.G0
	j = 16
	c = S - j
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19601784
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8573(m, b+8, 20512792, 4622, 19579719, j, c+4)
	a = m.M
	m.G0 = c + j
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T != 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = U
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	if k == h {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if l != 0 {
		goto i
	}
	n = k
j:
	if n != h {
		goto k
	}
	q = 1
d:
	if q != 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if W == 3 {
		D = 20512832
		goto l
	}
	X = m.G0
	r = 16
	d = X - r
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 19601784
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Fn8573(m, b+8, 20512792, 4622, 19579719, r, d+4)
	a = m.M
	m.G0 = d + r
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Y != 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = Z
l:
	s = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < F {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = F + 1
o:
	i = Fn12723(m, 8)
	a = m.M
	if i == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i))) = l1
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(G)
	aa = 254
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aa)
e:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < N {
		goto a
	}
	O = N
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	if P == 0 {
		goto f
	}
a:
	m.G0 = b + 48
	return
f:
	Fn2144(m, l1)
	a = m.M
	goto a
p:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	w = 16
	ai = m.G0
	f = ai - w
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f))) = 19579719
	Fn11408(m, b+w)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(f)
	Fn8594(m, 16963262, f+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	v = 16
	ah = m.G0
	e = ah - v
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e))) = 19579719
	Fn11408(m, b+v)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(e)
	Fn8594(m, 16963262, e+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		g = t
		goto r
	}
	H = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	g = H
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if J != 4 {
		K = J
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	K = ac
s:
	if K&255 == 1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	ad = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ad)
	if 1073741823 < g {
		goto a
	}
	L = g + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	if L != 0 {
		goto a
	}
	goto f
b:
	q = p
	goto d
i:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if A < 1 {
		p = z
		goto b
	}
	o = l + 16
	B = A
u:
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if V == h {
		goto v
	}
	C = B + -1
	if C == 0 {
		p = z
		goto b
	}
	o = o + 4
	B = C
	goto u
w:
	p = base.B2i32(h == 20217688)
	goto b
k:
	y = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if y != 0 {
		n = y
		goto j
	}
	goto w
v:
	q = 1
	goto d
t:
	ae = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ae)
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[74]))
	if !(af < ag) {
		Fn8601(m, l1)
		a = m.M
		goto e
	}
	if 1073741823 < g {
		goto a
	}
	u = g + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	if u != 0 {
		O = u
		goto q
	}
	Fn2144(m, l1)
	a = m.M
	goto e
}
func Fn9718(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, f, d, aa, g, b, h, e, u, i, v, l, n, j, w, c int32
	var k int32
	var ab, o, ac, p, ad, x, ae, q, af, ag, y, z, A, ah, B, C int64
	var D, E, F, G, ai, aj, ak, al, r, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W, X, am, s, an, t, ao, Y int64
	_ = aa
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = Z + l2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if f != 0 {
		goto a
	}
	e = 0
b:
	u = l2 - e
	i = u & 7
	v = u & -8
	if uint32(v) <= uint32(e) {
		j = e
		goto c
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	l = e
	r = aj
	H = ai
	I = ak
	J = al
d:
	K = *(*int64)(unsafe.Add(a, uint32(l1+l)))
	L = I ^ K
	N = H + L
	O = r + J
	P = base.I64_rotl(r, int64(13)) ^ O
	Q = N + P
	R = Q ^ base.I64_rotl(P, int64(17))
	S = N ^ base.I64_rotl(L, int64(16))
	T = 32
	U = S + base.I64_rotl(O, T)
	V = base.I64_rotl(S, int64(21)) ^ U
	W = base.I64_rotl(Q, T)
	X = U ^ K
	n = l + 8
	if uint32(n) < uint32(v) {
		l = n
		r = R
		H = W
		I = V
		J = X
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	j = n
c:
	w = 4
	if uint32(w) <= uint32(i) {
		goto e
	}
	c = 0
	s = 0
f:
	if uint32(i) <= uint32(c|1) {
		k = c
		t = s
		goto g
	}
	an = int64(*(*uint16)(unsafe.Add(a, uint32(l1+j+c))))
	k = c | 2
	t = an<<(uint(base.I64_extend_i32_u(c<<3))%64) | s
g:
	if uint32(i) <= uint32(k) {
		Y = t
		goto h
	}
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(l1+(k+j)))))
	Y = ao<<(uint(base.I64_extend_i32_u(k<<3))%64) | t
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = i
	return
a:
	d = 8 - f
	aa = base.B2i32(uint32(l2) < uint32(d))
	if uint32(l2) < uint32(d) {
		goto i
	}
	g = d
j:
	if 4 <= uint32(g) {
		goto k
	}
	b = 0
	o = 0
l:
	if uint32(g) <= uint32(b|1) {
		h = b
		p = o
		goto m
	}
	ac = int64(*(*uint16)(unsafe.Add(a, uint32(l1+b))))
	h = b | 2
	p = ac<<(uint(base.I64_extend_i32_u(b<<3))%64) | o
m:
	if uint32(g) <= uint32(h) {
		x = p
		goto n
	}
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	x = ad<<(uint(base.I64_extend_i32_u(h<<3))%64) | p
n:
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	q = ae | x<<(uint(base.I64_extend_i32_u(f<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = q
	if uint32(l2) < uint32(d) {
		goto o
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	y = ag ^ q
	z = af + y
	A = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int64)(unsafe.Add(a, uint32(l0)))
	B = A + ah
	C = base.I64_rotl(A, int64(13)) ^ B
	D = z + C
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D ^ base.I64_rotl(C, int64(17))
	E = 32
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_rotl(D, E)
	F = z ^ base.I64_rotl(y, int64(16))
	G = F + base.I64_rotl(B, E)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = base.I64_rotl(F, int64(21)) ^ G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G ^ q
	e = d
	goto b
k:
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	b = 4
	o = ab
	goto l
i:
	g = l2
	goto j
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = f + l2
	return
e:
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l1+j))))
	c = w
	s = am
	goto f
}
func Fn9789(m *base.Module, l0 int32) {
	a := m.M
	var u, v, s, b, e, ah, ai, w, x, c, aj, ak, y, z, A, B int32
	var d, C, al, f, am, g, an, D, E, F, G, h, H, ao, i, ap int32
	var aq, I, J, K, ar, L, j, as, k, at, N, O, P, Q, l, R int32
	var au, n, av, aw, S, T, U, ax, V, W, t, o, p, ay, az, X int32
	var Y, Z, aa, q, ab, aA, r, aB, aC, ac, ad, ae, aD, af, ag, aE int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v == 0 {
	} else {
		s = 0
		for {
			b = u + s*80
			e = *(*int32)(unsafe.Add(a, uint32(b)+56))
			ah = 0
			ai = *(*int32)(unsafe.Add(a, _consts[74]))
			if ah < ai {
				w = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < w {
				} else {
					x = w + -1
					*(*int32)(unsafe.Add(a, uint32(e))) = x
					if x != 0 {
					} else {
						Fn2144(m, e)
						a = m.M
					}
				}
			} else {
				Fn8601(m, e)
				a = m.M
			}
			c = *(*int32)(unsafe.Add(a, uint32(b)+72))
			if c == 0 {
			} else {
				aj = 0
				ak = *(*int32)(unsafe.Add(a, _consts[74]))
				if aj < ak {
					y = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < y {
					} else {
						z = y + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = z
						if z != 0 {
						} else {
							Fn2144(m, c)
							a = m.M
						}
					}
				} else {
					Fn8601(m, c)
					a = m.M
				}
			}
			A = *(*int32)(unsafe.Add(a, uint32(b)+68))
			B = *(*int32)(unsafe.Add(a, uint32(A)))
			*(*int32)(unsafe.Add(a, uint32(A))) = B + -1
			if B != 1 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(b+68)))
				Fn9752(m, d+8)
				a = m.M
				if d == -1 {
				} else {
					C = *(*int32)(unsafe.Add(a, uint32(d)+4))
					*(*int32)(unsafe.Add(a, uint32(d)+4)) = C + -1
					if C != 1 {
					} else {
						Fn12725(m, d)
						a = m.M
					}
				}
			}
			al = *(*int32)(unsafe.Add(a, uint32(b)))
			if al == 2 {
			} else {
				f = b + 32
				am = 0
				g = *(*int32)(unsafe.Add(a, uint32(f)+12))
				an = *(*int32)(unsafe.Add(a, _consts[74]))
				if am < an {
					D = *(*int32)(unsafe.Add(a, uint32(g)))
					if 1073741823 < D {
					} else {
						E = D + -1
						*(*int32)(unsafe.Add(a, uint32(g))) = E
						if E != 0 {
						} else {
							Fn2144(m, g)
							a = m.M
						}
					}
				} else {
					Fn8601(m, g)
					a = m.M
				}
				F = *(*int32)(unsafe.Add(a, uint32(f)+4))
				G = *(*int32)(unsafe.Add(a, uint32(f)+8))
				if G == 0 {
				} else {
					h = F
					H = G
					for {
						ao = *(*int32)(unsafe.Add(a, uint32(h)))
						if ao != 0 {
						} else {
							i = *(*int32)(unsafe.Add(a, uint32(h+4)))
							ap = 0
							aq = *(*int32)(unsafe.Add(a, _consts[74]))
							if ap < aq {
								I = *(*int32)(unsafe.Add(a, uint32(i)))
								if 1073741823 < I {
								} else {
									J = I + -1
									*(*int32)(unsafe.Add(a, uint32(i))) = J
									if J != 0 {
									} else {
										Fn2144(m, i)
										a = m.M
									}
								}
							} else {
								Fn8601(m, i)
								a = m.M
							}
						}
						K = H + -1
						if K != 0 {
							h = h + 16
							H = K
							continue
						}
						break
						break
					}
				}
				ar = *(*int32)(unsafe.Add(a, uint32(f)))
				if ar == 0 {
				} else {
					Fn12725(m, F)
					a = m.M
				}
				L = *(*int32)(unsafe.Add(a, uint32(b)+28))
				if 1 < uint32(L) {
					V = *(*int32)(unsafe.Add(a, uint32(b)+8))
					W = *(*int32)(unsafe.Add(a, uint32(b)+4))
					if W == 0 {
					} else {
						t = 0
						for {
							o = V + t*24
							p = *(*int32)(unsafe.Add(a, uint32(o)+12))
							ay = 0
							az = *(*int32)(unsafe.Add(a, _consts[74]))
							if ay < az {
								X = *(*int32)(unsafe.Add(a, uint32(p)))
								if 1073741823 < X {
								} else {
									Y = X + -1
									*(*int32)(unsafe.Add(a, uint32(p))) = Y
									if Y != 0 {
									} else {
										Fn2144(m, p)
										a = m.M
									}
								}
							} else {
								Fn8601(m, p)
								a = m.M
							}
							Z = *(*int32)(unsafe.Add(a, uint32(o)+4))
							aa = *(*int32)(unsafe.Add(a, uint32(o)+8))
							if aa == 0 {
							} else {
								q = Z
								ab = aa
								for {
									aA = *(*int32)(unsafe.Add(a, uint32(q)))
									if aA != 0 {
									} else {
										r = *(*int32)(unsafe.Add(a, uint32(q+4)))
										aB = 0
										aC = *(*int32)(unsafe.Add(a, _consts[74]))
										if aB < aC {
											ac = *(*int32)(unsafe.Add(a, uint32(r)))
											if 1073741823 < ac {
											} else {
												ad = ac + -1
												*(*int32)(unsafe.Add(a, uint32(r))) = ad
												if ad != 0 {
												} else {
													Fn2144(m, r)
													a = m.M
												}
											}
										} else {
											Fn8601(m, r)
											a = m.M
										}
									}
									ae = ab + -1
									if ae != 0 {
										q = q + 16
										ab = ae
										continue
									}
									break
									break
								}
							}
							aD = *(*int32)(unsafe.Add(a, uint32(o)))
							if aD == 0 {
							} else {
								Fn12726(m, Z)
								a = m.M
							}
							af = t + 1
							if af != W {
								t = af
								continue
							}
							break
							break
						}
					}
					Fn12726(m, V)
					a = m.M
				} else {
					if L == 0 {
					} else {
						j = b + 4
						as = 0
						k = *(*int32)(unsafe.Add(a, uint32(j)+12))
						at = *(*int32)(unsafe.Add(a, _consts[74]))
						if as < at {
							N = *(*int32)(unsafe.Add(a, uint32(k)))
							if 1073741823 < N {
							} else {
								O = N + -1
								*(*int32)(unsafe.Add(a, uint32(k))) = O
								if O != 0 {
								} else {
									Fn2144(m, k)
									a = m.M
								}
							}
						} else {
							Fn8601(m, k)
							a = m.M
						}
						P = *(*int32)(unsafe.Add(a, uint32(j)+4))
						Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
						if Q == 0 {
						} else {
							l = P
							R = Q
							for {
								au = *(*int32)(unsafe.Add(a, uint32(l)))
								if au != 0 {
								} else {
									n = *(*int32)(unsafe.Add(a, uint32(l+4)))
									av = 0
									aw = *(*int32)(unsafe.Add(a, _consts[74]))
									if av < aw {
										S = *(*int32)(unsafe.Add(a, uint32(n)))
										if 1073741823 < S {
										} else {
											T = S + -1
											*(*int32)(unsafe.Add(a, uint32(n))) = T
											if T != 0 {
											} else {
												Fn2144(m, n)
												a = m.M
											}
										}
									} else {
										Fn8601(m, n)
										a = m.M
									}
								}
								U = R + -1
								if U != 0 {
									l = l + 16
									R = U
									continue
								}
								break
								break
							}
						}
						ax = *(*int32)(unsafe.Add(a, uint32(j)))
						if ax == 0 {
						} else {
							Fn12725(m, P)
							a = m.M
						}
					}
				}
			}
			ag = s + 1
			if ag != v {
				s = ag
				continue
			}
			break
			break
		}
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE == 0 {
	} else {
		Fn12726(m, u)
		a = m.M
	}
	return
}
func Fn9865(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, o, c, e, p, q, r, s, t, u, v, i, b, w, f, x int32
	var j, k, l, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, n, P, Q, R, S, g, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, d int32
	var ai int64
	h = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, p, 19613592, 20)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	t = Fn8678(m, c+8, 19610604, 9, e+40, 4766)
	a = m.M
	u = Fn8678(m, t, 19603882, 12, e, 4850)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if v == h {
		goto b
	}
	d = 1
a:
	m.G0 = c + 32
	return d
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if w&128 != 0 {
		goto c
	}
	f = 1
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	j = i & f
	if j != 0 {
		goto d
	}
	k = 19630303
e:
	if j != 0 {
		goto f
	}
	l = 3
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, k, l)
	a = m.M
	if A != 0 {
		d = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 20110390, 4)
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
	J = *(*int32)(unsafe.Add(a, uint32(e)+48))
	K = *(*int32)(unsafe.Add(a, uint32(e)+52))
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = Fn9162(m, J, K, L, N)
	a = m.M
	if O != 0 {
		d = f
		goto a
	}
h:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if Z&128 != 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, aa, 19630533, 2)
	a = m.M
	d = ad
	goto a
c:
	n = 1
	if i&n != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19630306, 3)
	a = m.M
	if S != 0 {
		d = n
		goto a
	}
j:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(g)
	ai = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	T = Fn9216(m, c+16, 20110390, 4)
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
	V = *(*int32)(unsafe.Add(a, uint32(e)+48))
	W = *(*int32)(unsafe.Add(a, uint32(e)+52))
	X = Fn9162(m, V, W, c+16, 19630584)
	a = m.M
	if X != 0 {
		d = g
		goto a
	}
	Y = Fn9216(m, c+16, 19630309, 2)
	a = m.M
	if Y == 0 {
		goto h
	}
	d = 1
	goto a
d:
	k = 19774836
	goto e
f:
	l = 2
	goto g
i:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, ae, 19774971, 1)
	a = m.M
	d = ah
	goto a
}
func Fn9871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, q, c, e, r, i, s, t, u, j, v, w, x, k, b, y int32
	var f, z, l, n, o, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, p, R, S, T, U, g, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, d int32
	var ak int64
	h = 0
	q = m.G0
	c = q - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 12
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, 19610869, i)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	j = 4766
	v = Fn8678(m, c+8, 19589421, 4, e+i, j)
	a = m.M
	w = Fn8678(m, v, 19581965, 6, e+16, j)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if x == h {
		goto b
	}
	d = 1
a:
	m.G0 = c + 32
	return d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(w)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if y&128 != 0 {
		goto c
	}
	f = 1
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	l = k & f
	if l != 0 {
		goto d
	}
	n = 19630303
e:
	if l != 0 {
		goto f
	}
	o = 3
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, n, o)
	a = m.M
	if C != 0 {
		d = f
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, 20110390, 4)
	a = m.M
	if G != 0 {
		d = f
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, 19776222, 2)
	a = m.M
	if K != 0 {
		d = f
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = Fn9162(m, L, N, O, P)
	a = m.M
	if Q != 0 {
		d = f
		goto a
	}
h:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if ab&128 != 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, 19630533, 2)
	a = m.M
	d = af
	goto a
c:
	p = 1
	if k&p != 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 19630306, 3)
	a = m.M
	if U != 0 {
		d = p
		goto a
	}
j:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(g)
	ak = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	V = Fn9216(m, c+16, 20110390, 4)
	a = m.M
	if V != 0 {
		d = g
		goto a
	}
	W = Fn9216(m, c+16, 19776222, 2)
	a = m.M
	if W != 0 {
		d = g
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = Fn9162(m, X, Y, c+16, 19630584)
	a = m.M
	if Z != 0 {
		d = g
		goto a
	}
	aa = Fn9216(m, c+16, 19630309, 2)
	a = m.M
	if aa == 0 {
		goto h
	}
	d = 1
	goto a
d:
	n = 19774836
	goto e
f:
	o = 2
	goto g
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ag, 19774971, 1)
	a = m.M
	d = aj
	goto a
}
func Fn9969(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, f, u, n, d, o, g, v, w, i, x, y, z, A, B int32
	var C, j, D, E, F, G, H, p, q, I, r, e, s, h, J, K int32
	var k, L, N, O, l, P, Q, R, c int32
	var S, T int64
	t = m.G0
	b = t - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 4
	n = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(o)+12))
	v = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, 19619093, 8)
	a = m.M
	if v != 0 {
		c = n
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if w&128 != 0 {
		goto d
	}
	i = 1
	x = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, i)
	a = m.M
	if x != 0 {
		c = i
		goto a
	}
	y = Fn9300(m, b+12, l1)
	a = m.M
	if y != 0 {
		c = i
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	p = z
	q = B
e:
	I = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, p, 19775928, 1)
	a = m.M
	c = I
a:
	m.G0 = b + 48
	return c
c:
	r = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(s)+12))
	J = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, 19619084, 9)
	a = m.M
	if J != 0 {
		c = r
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if K&128 != 0 {
		goto f
	}
	k = 1
	L = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, 19630311, k)
	a = m.M
	if L != 0 {
		c = k
		goto a
	}
	N = Fn9970(m, f, l1)
	a = m.M
	if N == 0 {
		goto b
	}
	c = k
	goto a
d:
	C = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if C != 0 {
		c = n
		goto a
	}
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 19
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 20
	D = Fn9300(m, b+12, b+32)
	a = m.M
	if D != 0 {
		c = j
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, 19630309, 2)
	a = m.M
	if H != 0 {
		c = j
		goto a
	}
	p = d
	q = g
	goto e
b:
	R = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, 19775928, 1)
	a = m.M
	c = R
	goto a
f:
	O = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, 19630312, 2)
	a = m.M
	if O != 0 {
		c = r
		goto a
	}
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 20
	P = Fn9970(m, f, b+32)
	a = m.M
	if P != 0 {
		c = l
		goto a
	}
	Q = Fn9216(m, b+20, 19630309, 2)
	a = m.M
	if Q != 0 {
		c = l
		goto a
	}
	goto b
	goto b
}
func Fn9981(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, g, h, s, i, t, u, j, v, w, x, y, z, A, B int32
	var C, D, E, F, k, G, H, I, J, K, L, e, N, O, P, l int32
	var Q, R, S, T, c, n, U, o, p, q, d, V, W, X, Y, Z int32
	var aa, ab, ac, ad, f int32
	var ae int64
	r = m.G0
	b = r - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, 19616446, 19)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if t != 0 {
		c = 1
	} else {
		u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if u&128 != 0 {
			L = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, 19630306, 3)
			a = m.M
			if L != 0 {
				c = 1
			} else {
				ae = *(*int64)(unsafe.Add(a, uint32(l1)))
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
				e = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(e)
				*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
				N = Fn9216(m, b+16, 19616465, 11)
				a = m.M
				if N != 0 {
					c = e
				} else {
					O = Fn9216(m, b+16, 19776222, 2)
					a = m.M
					if O != 0 {
						c = e
					} else {
						P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
						l = (P + -1) & 255
						Q = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[82])))
						R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[83]))))
						S = Fn9216(m, b+16, Q, R)
						a = m.M
						if S != 0 {
							c = e
						} else {
							T = Fn9216(m, b+16, 19630309, 2)
							a = m.M
							c = T
						}
					}
				}
			}
		} else {
			j = 1
			v = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, 19630303, 3)
			a = m.M
			if v != 0 {
				c = j
			} else {
				w = *(*int32)(unsafe.Add(a, uint32(l1)))
				x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19616465, 11)
				a = m.M
				if z != 0 {
					c = j
				} else {
					A = *(*int32)(unsafe.Add(a, uint32(l1)))
					B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
					C = *(*int32)(unsafe.Add(a, uint32(B)+12))
					D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 19776222, 2)
					a = m.M
					if D != 0 {
						c = j
					} else {
						E = *(*int32)(unsafe.Add(a, uint32(l1)))
						F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
						k = (F + -1) & 255
						G = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[84])))
						H = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[85]))))
						I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						J = *(*int32)(unsafe.Add(a, uint32(I)+12))
						K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, E, G, H)
						a = m.M
						c = K
					}
				}
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(n)
	U = Fn8678(m, b+8, 19616476, 11, b+4, 4711)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	q = o | p
	if o != n {
		f = q
	} else {
		if p&1 != 0 {
			f = q
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(U)))
			V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
			if V&128 != 0 {
				aa = *(*int32)(unsafe.Add(a, uint32(d)))
				ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
				ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
				ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, aa, 19774971, 1)
				a = m.M
				f = ad
			} else {
				W = *(*int32)(unsafe.Add(a, uint32(d)))
				X = *(*int32)(unsafe.Add(a, uint32(d)+4))
				Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
				Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, W, 19630533, 2)
				a = m.M
				f = Z
			}
		}
	}
	m.G0 = b + 32
	return f & 1
}
func Fn9985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, e, v, w, x, j, k, y, z, f, g, A, l, B, C int32
	var D, E, n, F, G, H, I, J, K, c, o, p, h, q, r, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, d, s, i, Y, Z int32
	var aa, ab, t int32
	var ac, ad, ae, af int64
	u = m.G0
	b = u - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 20106744, 1)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(k) < 2 {
		f = k
		g = e + 4
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(e)+4))
		z = *(*int32)(unsafe.Add(a, uint32(e)+8))
		f = y
		g = z
	}
	if f != 0 {
		if j != 0 {
			c = 1
		} else {
			A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if A&128 == 0 {
				K = Fn9980(m, g, l1)
				a = m.M
				c = K
			} else {
				l = 1
				B = *(*int32)(unsafe.Add(a, uint32(l1)))
				C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19775650, l)
				a = m.M
				if E != 0 {
					c = l
				} else {
					ac = *(*int64)(unsafe.Add(a, uint32(l1)))
					n = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(n)
					*(*int64)(unsafe.Add(a, uint32(b))) = ac
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
					ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					F = Fn9980(m, g, b+16)
					a = m.M
					if F != 0 {
						c = n
					} else {
						G = *(*int32)(unsafe.Add(a, uint32(b)+16))
						H = *(*int32)(unsafe.Add(a, uint32(b)+20))
						I = *(*int32)(unsafe.Add(a, uint32(H)+12))
						J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, 19630309, 2)
						a = m.M
						c = J
					}
				}
			}
		}
		if f == 1 {
			i = c
		} else {
			o = 12
			p = c
			h = g + o
			q = f*o + -12
			for {
				r = 1
				if p&r != 0 {
					d = r
				} else {
					L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if L&128 == 0 {
						P = *(*int32)(unsafe.Add(a, uint32(l1)))
						Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
						S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19774836, 2)
						a = m.M
						if S != 0 {
							d = 1
						} else {
							T = Fn9980(m, h, l1)
							a = m.M
							d = T
						}
					} else {
						ae = *(*int64)(unsafe.Add(a, uint32(l1)))
						N = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(N)
						*(*int64)(unsafe.Add(a, uint32(b))) = ae
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
						af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						O = Fn9980(m, h, b+16)
						a = m.M
						if O == 0 {
							U = *(*int32)(unsafe.Add(a, uint32(b)+16))
							V = *(*int32)(unsafe.Add(a, uint32(b)+20))
							W = *(*int32)(unsafe.Add(a, uint32(V)+12))
							X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, 19630309, 2)
							a = m.M
							d = X
						} else {
							d = 1
						}
					}
				}
				s = q + -12
				if s != 0 {
					p = d
					h = h + 12
					q = s
					continue
				}
				break
				break
			}
			i = d
		}
	} else {
		i = j
	}
	if i != 0 {
		t = 1
	} else {
		Y = *(*int32)(unsafe.Add(a, uint32(l1)))
		Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
		ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, 20106745, 1)
		a = m.M
		t = ab
	}
	m.G0 = b + 32
	return t
}
func Fn10111(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, c, i, p, q, r, s, L, e, t, d, N, O, P, u, Q int32
	var R, v, j, S, T, U, V, f, w, x, W, X, Y, Z, k, y int32
	var aa, z, b, ab, g, l, A, ac, B, C, n, ad, h, o, D, ae int32
	var af, ag, E, F, ah, G, H, ai, aj, I, J int32
	var ak, al, am, an, ao, ap, aq, ar int64
	K = m.G0
	c = K - 64
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(p) < uint32(r) {
		goto d
	}
	s = r
e:
	if uint32(i) < uint32(s) {
		goto f
	}
	I = 0
	J = i
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = c + 64
	return
h:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	L = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e = *(*int32)(unsafe.Add(a, uint32(L+i<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
i:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i + 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	u = Fn2167(m, e, P)
	a = m.M
	if u != 0 {
		goto j
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	v = R + 88
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = Q
	if j == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = *(*int32)(unsafe.Add(a, _consts[71]))
	if T == 2 {
		goto l
	}
	U = 0
	V = m.G0
	f = V - 16
	m.G0 = f
	w = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = U
	x = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 63
	W = *(*int32)(unsafe.Add(a, _consts[71]))
	if W != 2 {
		goto m
	}
	Fn4273(m, x)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = w
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if Y == X {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = f + 16
l:
	Z = *(*int32)(unsafe.Add(a, _consts[72]))
	if S == Z {
		goto h
	}
	k = c + 24
	y = 0
	aa = m.G0
	z = 48
	b = aa - z
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(y)
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ab)
	Fn11411(m, b+36, b+47)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = an
	m.G0 = b + z
n:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
c:
	n = c + 28
	ao = *(*int64)(unsafe.Add(a, uint32(d)))
	if ao == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ad == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+32))
	o = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if o == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if D == 0 {
		goto p
	}
	m.T0[D].(func(*base.Module, int32))(m, o)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ae != 0 {
		Fn12726(m, o)
		a = m.M
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	ap = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = ar
	ah = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ah
	G = c + 12
	H = 0
q:
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = ai
	J = aj
	goto g
d:
	s = p
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	G = c + 8
	H = e
	goto q
k:
	g = c + 24
	l = Fn12722(m, 8)
	a = m.M
	if l != 0 {
		goto r
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn11406(m, f+4)
	a = m.M
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(l))) = 19765396
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(A)
	goto n
o:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[74]))
	if !(af < ag) {
		Fn8601(m, h)
		a = m.M
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
}
func Fn10251(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, g, d, l, n, h, e, c, f, o, p, i int32
	var q, r, s, t, u, v, w, x, y, z, A, B, C, D, E, F int64
	_, _ = o, p
	j = m.G0
	b = j - 48
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if g&268435456 != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741824 <= d {
		h = g
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = d + 1
	if d == 1073741823 {
		h = g
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = d
	if d != 0 {
		h = g
		goto a
	}
	Fn2144(m, 20225472)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+84))
	h = n
a:
	if h&536870912 != 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, _consts[76]))
	if 1073741824 <= e {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = e + 1
	if e == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = e
	if e != 0 {
		goto b
	}
	Fn2144(m, 20190240)
	a = m.M
b:
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f < 1073741824 {
		goto h
	}
	o = 0
	q = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	i = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	A = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
d:
	m.G0 = b + 48
	return
g:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934591
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	p = 0
	v = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	if f == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if f != 0 {
		goto c
	}
	Fn2144(m, l1)
	a = m.M
	goto c
}
func Fn10344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a2, b, a3, aA, aB, ah, aC, aD, aE, at, aF, ai, aG, aH, aI, a4 int32
	var a5, au, av, aw, aJ, aK, aL, aM, aN, ax, aO, aP int32
	var a6, aQ, a7, a8, ay, aR, aS, a9, ba, bb, bc, aj, ak, ac, ad, s int64
	var t, u, v, w, x, y, ae, af, k, bd, be, bf, d, z, A, B int64
	var C, D, E, F, bg, bh, e, l, bi, aT, bj, f, G, H, I, J int64
	var K, L, N, aU, bk, g, n, aV, aW, bl, h, O, P, Q, R, S int64
	var T, U, bm, i, o, aX, r, ag, al, am, an, ao, ap, aq, ar, p int64
	var j, V, W, X, Y, Z, aa, ab, c, q, aY, az, aZ, a0, as, a1 int64
	a2 = m.G0
	b = a2 - 32
	m.G0 = b
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a3 == 0 {
		goto b
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	ay = (aQ + base.I64_extend_i32_u(l2)) * 6364136223846793005
	if 8 < uint32(l2) {
		goto g
	}
	if 1 < uint32(l2) {
		goto h
	}
	aR = 0
	if l2 != 1 {
		aj = aR
		ak = aR
		goto a
	}
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aj = aS
	ak = aS
a:
	ac = *(*int64)(unsafe.Add(a, uint32(b)))
	ad = ac ^ aj
	s = 56
	t = 65280
	u = 40
	v = 16711680
	w = 24
	x = 4278190080
	y = 8
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	af = ae ^ ak
	k = (ad<<(uint(s)%64) | ad&t<<(uint(u)%64) | (ad&v<<(uint(w)%64) | ad&x<<(uint(y)%64)) | (int64(uint64(ac)>>(uint(y)%64))&x | int64(uint64(ac)>>(uint(w)%64))&v | (int64(uint64(ac)>>(uint(u)%64))&t | int64(uint64(ac)>>(uint(s)%64))))) * (af ^ -1)
	bd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = base.I64_rotl(k<<(uint(s)%64)|k&t<<(uint(u)%64)|(k&v<<(uint(w)%64)|k&x<<(uint(y)%64))|(int64(uint64(k)>>(uint(y)%64))&x|int64(uint64(k)>>(uint(w)%64))&v|(int64(uint64(k)>>(uint(u)%64))&t|int64(uint64(k)>>(uint(s)%64))))^(bd+ay)^(af<<(uint(s)%64)|af&t<<(uint(u)%64)|(af&v<<(uint(w)%64)|af&x<<(uint(y)%64))|(int64(uint64(ae)>>(uint(y)%64))&x|int64(uint64(ae)>>(uint(w)%64))&v|(int64(uint64(ae)>>(uint(u)%64))&t|int64(uint64(ae)>>(uint(s)%64)))))*ad, int64(23))
c:
	ag = r ^ 255
	al = 56
	am = 65280
	an = 40
	ao = 16711680
	ap = 24
	aq = 4278190080
	ar = 8
	p = (ag<<(uint(al)%64) | ag&am<<(uint(an)%64) | (ag&ao<<(uint(ap)%64) | ag&aq<<(uint(ar)%64)) | (int64(uint64(r)>>(uint(ar)%64))&aq | int64(uint64(r)>>(uint(ap)%64))&ao | (int64(uint64(r)>>(uint(an)%64))&am | int64(uint64(r)>>(uint(al)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p<<(uint(al)%64) | p&am<<(uint(an)%64) | (p&ao<<(uint(ap)%64) | p&aq<<(uint(ar)%64)) | (int64(uint64(p)>>(uint(ar)%64))&aq | int64(uint64(p)>>(uint(ap)%64))&ao | (int64(uint64(p)>>(uint(an)%64))&am | int64(uint64(p)>>(uint(al)%64)))) ^ ag*3278503208170049880
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int64)(unsafe.Add(a, uint32(b)+24))
	V = 56
	W = 65280
	X = 40
	Y = 16711680
	Z = 24
	aa = 4278190080
	ab = 8
	c = *(*int64)(unsafe.Add(a, uint32(b)+16))
	q = (c<<(uint(V)%64) | c&W<<(uint(X)%64) | (c&Y<<(uint(Z)%64) | c&aa<<(uint(ab)%64)) | (int64(uint64(c)>>(uint(ab)%64))&aa | int64(uint64(c)>>(uint(Z)%64))&Y | (int64(uint64(c)>>(uint(X)%64))&W | int64(uint64(c)>>(uint(V)%64))))) * (j ^ -1)
	aY = base.I64_rotl((j<<(uint(V)%64)|j&W<<(uint(X)%64)|(j&Y<<(uint(Z)%64)|j&aa<<(uint(ab)%64))|(int64(uint64(j)>>(uint(ab)%64))&aa|int64(uint64(j)>>(uint(Z)%64))&Y|(int64(uint64(j)>>(uint(X)%64))&W|int64(uint64(j)>>(uint(V)%64)))))*c^(q<<(uint(V)%64)|q&W<<(uint(X)%64)|(q&Y<<(uint(Z)%64)|q&aa<<(uint(ab)%64))|(int64(uint64(q)>>(uint(ab)%64))&aa|int64(uint64(q)>>(uint(Z)%64))&Y|(int64(uint64(q)>>(uint(X)%64))&W|int64(uint64(q)>>(uint(V)%64))))), c)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = at & base.I32_wrap_i64(aY)
	aG = 0
i:
	az = *(*int64)(unsafe.Add(a, uint32(aF+ai)))
	aZ = az ^ int64(uint64(aY)>>25)&127*72340172838076673
	a0 = (aZ ^ -1) & (aZ + -72340172838076673) & -9187201950435737472
	if a0 == 0 {
		goto d
	}
	as = a0
j:
	aH = 3
	aI = aF - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(as)))>>(uint(aH)%32))+ai)&at<<(uint(aH)%32)
	a4 = *(*int32)(unsafe.Add(a, uint32(aI+-4)))
	if l2 != a4 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aI+-8)))
	au = 0
	if l2 == au {
		ax = au
		goto f
	}
	av = l1
	aw = a5
	aJ = l2
k:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if aK != aL {
		goto l
	}
	aM = 1
	aN = aJ + -1
	if aN != 0 {
		av = av + aM
		aw = aw + aM
		aJ = aN
		goto k
	}
	ax = au
f:
	if ax != 0 {
		goto e
	}
	aP = 1
m:
	m.G0 = b + 32
	return aP
b:
	aP = 0
	goto m
g:
	if 16 < uint32(l2) {
		goto n
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)))
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = be ^ bf
	z = 56
	A = 65280
	B = 40
	C = 16711680
	D = 24
	E = 4278190080
	F = 8
	bg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bh = *(*int64)(unsafe.Add(a, uint32(l1+l2+-8)))
	e = bg ^ bh
	l = (d<<(uint(z)%64) | d&A<<(uint(B)%64) | (d&C<<(uint(D)%64) | d&E<<(uint(F)%64)) | (int64(uint64(d)>>(uint(F)%64))&E | int64(uint64(d)>>(uint(D)%64))&C | (int64(uint64(d)>>(uint(B)%64))&A | int64(uint64(d)>>(uint(z)%64))))) * (e ^ -1)
	bi = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = base.I64_rotl(l<<(uint(z)%64)|l&A<<(uint(B)%64)|(l&C<<(uint(D)%64)|l&E<<(uint(F)%64))|(int64(uint64(l)>>(uint(F)%64))&E|int64(uint64(l)>>(uint(D)%64))&C|(int64(uint64(l)>>(uint(B)%64))&A|int64(uint64(l)>>(uint(z)%64))))^(bi+ay)^(e<<(uint(z)%64)|e&A<<(uint(B)%64)|(e&C<<(uint(D)%64)|e&E<<(uint(F)%64))|(int64(uint64(e)>>(uint(F)%64))&E|int64(uint64(e)>>(uint(D)%64))&C|(int64(uint64(e)>>(uint(B)%64))&A|int64(uint64(e)>>(uint(z)%64)))))*d, int64(23))
	goto c
h:
	aA = l1 + l2
	if !(3 < uint32(l2)) {
		a9 = int64(*(*uint8)(unsafe.Add(a, uint32(aA+-1))))
		ba = int64(*(*uint16)(unsafe.Add(a, uint32(l1))))
		aj = ba
		ak = a9
		goto a
	}
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(aA+-4))))
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aj = bc
	ak = bb
	goto a
n:
	aT = *(*int64)(unsafe.Add(a, uint32(b)))
	aB = l1 + l2 + -16
	bj = *(*int64)(unsafe.Add(a, uint32(aB)))
	f = aT ^ bj
	G = 56
	H = 65280
	I = 40
	J = 16711680
	K = 24
	L = 4278190080
	N = 8
	aU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bk = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	g = aU ^ bk
	n = (f<<(uint(G)%64) | f&H<<(uint(I)%64) | (f&J<<(uint(K)%64) | f&L<<(uint(N)%64)) | (int64(uint64(f)>>(uint(N)%64))&L | int64(uint64(f)>>(uint(K)%64))&J | (int64(uint64(f)>>(uint(I)%64))&H | int64(uint64(f)>>(uint(G)%64))))) * (g ^ -1)
	aV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ah = l1
	aC = l2
	aW = base.I64_rotl(n<<(uint(G)%64)|n&H<<(uint(I)%64)|(n&J<<(uint(K)%64)|n&L<<(uint(N)%64))|(int64(uint64(n)>>(uint(N)%64))&L|int64(uint64(n)>>(uint(K)%64))&J|(int64(uint64(n)>>(uint(I)%64))&H|int64(uint64(n)>>(uint(G)%64))))^(aV+ay)^(g<<(uint(G)%64)|g&H<<(uint(I)%64)|(g&J<<(uint(K)%64)|g&L<<(uint(N)%64))|(int64(uint64(g)>>(uint(N)%64))&L|int64(uint64(g)>>(uint(K)%64))&J|(int64(uint64(g)>>(uint(I)%64))&H|int64(uint64(g)>>(uint(G)%64)))))*f, int64(23))
o:
	bl = *(*int64)(unsafe.Add(a, uint32(ah)))
	h = aT ^ bl
	O = 56
	P = 65280
	Q = 40
	R = 16711680
	S = 24
	T = 4278190080
	U = 8
	bm = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	i = aU ^ bm
	o = (h<<(uint(O)%64) | h&P<<(uint(Q)%64) | (h&R<<(uint(S)%64) | h&T<<(uint(U)%64)) | (int64(uint64(h)>>(uint(U)%64))&T | int64(uint64(h)>>(uint(S)%64))&R | (int64(uint64(h)>>(uint(Q)%64))&P | int64(uint64(h)>>(uint(O)%64))))) * (i ^ -1)
	aX = base.I64_rotl(o<<(uint(O)%64)|o&P<<(uint(Q)%64)|(o&R<<(uint(S)%64)|o&T<<(uint(U)%64))|(int64(uint64(o)>>(uint(U)%64))&T|int64(uint64(o)>>(uint(S)%64))&R|(int64(uint64(o)>>(uint(Q)%64))&P|int64(uint64(o)>>(uint(O)%64))))^(aW+aV)^(i<<(uint(O)%64)|i&P<<(uint(Q)%64)|(i&R<<(uint(S)%64)|i&T<<(uint(U)%64))|(int64(uint64(i)>>(uint(U)%64))&T|int64(uint64(i)>>(uint(S)%64))&R|(int64(uint64(i)>>(uint(Q)%64))&P|int64(uint64(i)>>(uint(O)%64)))))*h, int64(23))
	aD = 16
	aE = aC + -16
	if uint32(aD) < uint32(aE) {
		ah = ah + aD
		aC = aE
		aW = aX
		goto o
	}
	r = aX
	goto c
d:
	if az&(az<<1)&-9187201950435737472 != 0 {
		goto b
	}
	aO = aG + 8
	ai = (ai + aO) & at
	aG = aO
	goto i
e:
	a1 = (as + -1) & as
	if a1 != 0 {
		as = a1
		goto j
	}
	goto d
l:
	ax = aK - aL
	goto f
}
func Fn10352(m *base.Module, l0 int32) {
	a := m.M
	var I, b, g, n, J, t, u, e, v, f, k, h, w, o, d, x int32
	var y, p, K, L, j, z, A, B, q, r, C, s, D, l, N, i int32
	var E, F, G, O, c int32
	var H int64
	I = m.G0
	b = I - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(g) < 5 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = n
	v = l0 + 4
	f = J
	k = base.I32_clz(n)
	h = g
j:
	w = 32 - k
	o = int32(1) << (uint(w) % 32)
	if uint32(o) < uint32(e) {
		goto k
	}
	if uint32(e) < 4 {
		goto l
	}
	if o == h {
		goto b
	}
	if 67108863 < uint32(e) {
		goto m
	}
	d = int32(24) << (uint(w) % 32)
	if uint32(g) < 5 {
		goto n
	}
	if uint32(h) <= 89478485 {
		goto o
	}
m:
	Fn8594(m, 19759052, 35, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h * 24
	G = 8
	O = m.G0
	c = O - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19575720
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + G
	H = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(H)%64) | base.I64_extend_i32_u(c+G)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(H)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19759036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return
q:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	F = e * 24
	if F == E {
		goto r
	}
	base.MemoryCopy(m, v, f, F)
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = e
	if 89478486 <= uint32(h) {
		goto p
	}
	Fn12726(m, f)
	a = m.M
	goto b
k:
	Fn8594(m, 19759952, 65, 19759984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	N = m.G0
	i = N - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = 19759052
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8594(m, 16780778, i+8, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	t = 4
	u = l0 + t
	e = g
	v = u
	f = u
	k = base.I32_clz(g)
	h = t
	goto j
l:
	if 5 <= uint32(g) {
		goto q
	}
	goto b
a:
	Fn11121(m, d, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
o:
	if 3 < uint32(k) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		B = 28
		goto d
	}
	if uint32(d) <= 4294967228 {
		goto t
	}
	q = 48
e:
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r == 0 {
		goto a
	}
	C = h * 24
	if uint32(C) < uint32(d) {
		goto u
	}
	s = d
v:
	if s == 0 {
		goto w
	}
	base.MemoryCopy(m, r, f, s)
w:
	Fn12726(m, f)
	a = m.M
	l = r
	goto c
n:
	if 3 < uint32(k) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		y = 28
		goto f
	}
	if uint32(d) <= 4294967228 {
		goto y
	}
	p = 48
g:
	if p != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = K
z:
	if j == 0 {
		goto a
	}
	z = e * 24
	if z == 0 {
		l = j
		goto c
	}
	base.MemoryCopy(m, j, f, z)
	l = j
	goto c
x:
	L = Fn12723(m, d)
	a = m.M
	j = L
	goto z
f:
	p = y
	goto g
A:
	if x != 0 {
		goto B
	}
	p = 48
	goto g
y:
	x = Fn12731(m, 16, d)
	a = m.M
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = x
	y = 0
	goto f
s:
	D = Fn12728(m, f, d)
	a = m.M
	if D == 0 {
		goto a
	}
	l = D
	goto c
d:
	q = B
	goto e
C:
	if A != 0 {
		goto D
	}
	q = 48
	goto e
t:
	A = Fn12731(m, 16, d)
	a = m.M
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = A
	B = 0
	goto d
u:
	s = C
	goto v
}
func Fn10416(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, f, U, V, v, h, W, X, w, g, d, Y, Z, aa, p int32
	var ab, x, y, l, ac, ad, z, A, n, ae, af, B, C, o, ag, ah int32
	var D, E, F, G, e, t, ai, u, aj, ak, H, q, al, am, an, ao int32
	var i, I, J, ap, aq, ar, as, r, K, at, L, c, au, av, j, k int32
	var s, N, O, P, Q, R, S int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	T = m.G0
	b = T - 96
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if U == 3 {
		w = 20513600
		goto j
	}
	V = m.G0
	v = 16
	h = V - v
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 19602288
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 19602256
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	Fn8573(m, b+48, 20513560, 4907, 19579846, 14, h+4)
	a = m.M
	m.G0 = h + v
	W = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if W != 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	w = X
j:
	g = l2 + 4
	d = b + 16
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn8599(m, b+48, 20217688, Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Z != 1 {
		goto l
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d))) = az
	aa = 0
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, _consts[74]))
	if aa < ab {
		goto m
	}
	Fn8601(m, p)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if l == 0 {
		goto a
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[74]))
	if ac < ad {
		goto n
	}
	Fn8601(m, l)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if n == 0 {
		goto b
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[74]))
	if ae < af {
		goto o
	}
	Fn8601(m, n)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if o == 0 {
		goto c
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[74]))
	if ag < ah {
		goto p
	}
	Fn8601(m, o)
	a = m.M
q:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto e
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
e:
	aG = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	S = 1
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	m.G0 = b + 96
	return
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	S = 0
	goto r
f:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto g
	}
	Fn2144(m, f)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto h
	}
	Fn2144(m, e)
	a = m.M
h:
	if u != 0 {
		goto s
	}
	goto e
t:
	Fn8570(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k = b + 16
	s = Fn12722(m, 8)
	a = m.M
	if s != 0 {
		goto v
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	av = m.G0
	j = av - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 14
	*(*int32)(unsafe.Add(a, uint32(j))) = 19579846
	Fn11408(m, b+56)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(j)
	Fn8594(m, 16963262, j+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = t
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ai
	aA = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	u = Fn859(m, l1, b+52, -2147483646, t)
	a = m.M
	if u != 0 {
		goto f
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	H = ak + 88
	q = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aj
	if q == 0 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	am = *(*int32)(unsafe.Add(a, _consts[71]))
	if am == 2 {
		goto w
	}
	an = 0
	ao = m.G0
	i = ao - 16
	m.G0 = i
	I = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = an
	J = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 95
	ap = *(*int32)(unsafe.Add(a, _consts[71]))
	if ap != 2 {
		goto x
	}
	Fn4273(m, J)
	a = m.M
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = I
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if ar == aq {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = i + 16
w:
	as = *(*int32)(unsafe.Add(a, _consts[72]))
	if al == as {
		goto t
	}
	r = b + 16
	K = 0
	at = m.G0
	L = 48
	c = at - L
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(K)
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(au)
	Fn11411(m, c+36, c+47)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = aF
	m.G0 = c + L
	goto f
m:
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	if y != 0 {
		goto d
	}
	Fn2144(m, p)
	a = m.M
	goto d
n:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	if A != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
	goto a
o:
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	if C != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
	goto b
c:
	goto q
p:
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	if E != 0 {
		goto c
	}
	Fn2144(m, o)
	a = m.M
	goto c
x:
	Fn11406(m, i+4)
	a = m.M
	goto i
v:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(s))) = 19765396
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(N)
	goto f
}
func Fn10418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var N, O, P, b, j, g, w, k, l, x, Q, n, h, y, o, p int32
	var z, R, q, S, T, U, V, W, i, c, X, Y, f, e, r, A int32
	var s, t, d, Z, aa, ab, u, B, v, C, D, E, ac, ad, F, G int32
	var H, I, ae, J, K, af, ag, ah, ai, L int32
	var aj, ak, al, am, an int64
	N = l5
	O = l6
	P = m.G0
	b = P - 128
	m.G0 = b
	j = Fn12723(m, l2)
	a = m.M
	if j == 0 {
		goto g
	}
	if l2 == 0 {
		goto h
	}
	base.MemoryCopy(m, j, l1, l2)
h:
	g = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
b:
	k = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if k != 0 {
		goto i
	}
	n = 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if h == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = y + 1
d:
	o = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if o != 0 {
		goto j
	}
	q = 0
e:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+15)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+12)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+18)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+17)))
	i = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	c = i + 8
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if X == 0 {
		goto k
	}
	Y = m.G0
	f = Y - 16
	m.G0 = f
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e != 0 {
		goto l
	}
	r = 0
	F = r
	G = 19767288
	H = r
	I = r
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	aj = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	m.G0 = f + 16
	J = 1
	K = 0
n:
	*(*uint8)(unsafe.Add(a, uint32(l0)+192)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(l0)+186)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = l2
	*(*uint8)(unsafe.Add(a, uint32(l0)+187)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(l0)+189)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(l0)+188)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = h
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+136)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	L = 128
	base.MemoryCopy(m, l0+8, b, L)
	*(*uint8)(unsafe.Add(a, uint32(l0)+193)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(l0)+136)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(l0)+190)) = uint8(ag)
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = an
	*(*uint8)(unsafe.Add(a, uint32(l0)+191)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(l0)+185)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(l0)+184)) = uint8(N)
	m.G0 = b + L
	return
g:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= x {
		n = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Q
	goto c
j:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= z {
		q = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	q = R
	goto e
k:
	base.MemoryCopy(m, b, c, int32(128))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = 0
	K = ae
	goto n
f:
	Fn8571(m, 8, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	A = e + 1
	if 536870911 < uint32(A) {
		goto a
	}
	s = A << 3
	t = e + 9
	d = s + t
	if uint32(d) < uint32(s) {
		goto a
	}
	if 2147483640 < uint32(d) {
		goto a
	}
	if d != 0 {
		goto o
	}
	B = 8
p:
	v = B + s
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if t == 0 {
		goto q
	}
	base.MemoryCopy(m, v, C, t)
q:
	D = e<<3 + 8
	if D == 0 {
		goto r
	}
	E = (e ^ -1) << 3
	base.MemoryCopy(m, v+E, C+E, D)
r:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = e
	G = v
	H = ad
	I = ac
	goto m
o:
	if 7 < uint32(d) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	Z = Fn12730(m, f+12, 8, d)
	a = m.M
	if Z != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	u = aa
t:
	if u == 0 {
		goto f
	}
	B = u
	goto p
s:
	ab = Fn12722(m, d)
	a = m.M
	u = ab
	goto t
}
func Fn10460(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, d, l, n, o, e, A, g, j, f, B, h, k, i int32
	var C, D, p, c, q, r, s int32
	var E, t, u, v, w, x int64
	y = m.G0
	b = y - 96
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == -1 {
		goto d
	}
	Fn9666(m, b+8, l1)
	a = m.M
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < l {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l + 1
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	n = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	E = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	t = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = n
	s = d
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = b + 96
	return
h:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8571(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e == 0 {
		j = o
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = Fn12723(m, e)
	a = m.M
	if g == 0 {
		goto k
	}
	if e == 0 {
		j = g
		goto a
	}
	base.MemoryCopy(m, g, A, e)
	j = g
a:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if f == 0 {
		k = o
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = Fn12723(m, f)
	a = m.M
	if h == 0 {
		goto j
	}
	if f == 0 {
		k = h
		goto b
	}
	base.MemoryCopy(m, h, B, f)
	k = h
b:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if i == 0 {
		goto c
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[74]))
	if D <= C {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
c:
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < q {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 1
l:
	r = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483588
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = c
	goto g
}
func Fn10465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var V, b, W, X, u, Y, Z, aa, ab, v, w, ac, ad, x, k, y int32
	var z, ae, e, A, af, B, C, p, q, ag, ah, ai, aj, ak, D, E int32
	var al, am, an, d, ao, ap, F, aq, ar, as, G, l, H, I, at, f int32
	var J, au, K, L, r, s, av, aw, ax, ay, az, N, O, aA, aB, P int32
	var Q, aC, aD, c, aE, aF, j, t, g, aG, R, n, o, i, h, aH int32
	var aI, S, T, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, U, aS, aT int64
	V = m.G0
	b = V - 32
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if X == 2 {
		goto i
	}
	u = l1
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(u)+52)))
	if Y != 0 {
		goto b
	}
	if l3 == 0 {
		goto k
	}
	Z = Fn10495(m, l1)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	v = Fn10488(m, Z, aa, ab)
	a = m.M
	w = 255
	if v&w == w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	ac = Fn10471(m, v, b+16)
	a = m.M
	if ac != 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	aP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483551
c:
	m.G0 = b + 32
	return
b:
	if l4&1 == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ap == 2 {
		goto m
	}
	F = l1
n:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(F)+28)))
	if aq != 0 {
		goto d
	}
	ar = Fn10495(m, l1)
	a = m.M
	as = Fn10489(m, ar, l5)
	a = m.M
	if as == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	G = 16
	l = b + G
	H = 10
	I = 1
	at = m.G0
	f = at - G
	m.G0 = f
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	au = *(*int32)(unsafe.Add(a, uint32(l)+4))
	K = 8
	L = J << 1
	if uint32(H) < uint32(L) {
		goto o
	}
	r = H
p:
	if uint32(r) < uint32(K) {
		goto q
	}
	s = r
r:
	Fn8635(m, f+4, J, au, s, I, I)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if av != 1 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, aw, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	u = W + 8
	goto j
l:
	an = m.G0
	d = an - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 31
	U = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(U)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(U)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	x = 16
	k = b + x
	y = 10
	z = 1
	ae = m.G0
	e = ae - x
	m.G0 = e
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	B = 8
	C = A << 1
	if uint32(y) < uint32(C) {
		goto t
	}
	p = y
u:
	if uint32(p) < uint32(B) {
		goto v
	}
	q = p
w:
	Fn8635(m, e+4, A, af, q, z, z)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ag != 1 {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, ah, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aQ
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	E = ak + D
	al = 0
	aR = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(E))) = aR
	am = int32(*(*uint16)(unsafe.Add(a, _consts[93])))
	*(*uint16)(unsafe.Add(a, uint32(E)+8)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D + 10
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483551
	goto c
t:
	p = C
	goto u
v:
	q = B
	goto w
x:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aj
	m.G0 = e + 16
	goto y
d:
	if l6 == 0 {
		goto e
	}
	P = 8
	Q = b + P
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aD == 2 {
		goto z
	}
	c = l1
A:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE != 1 {
		goto B
	}
	R = c + 4
C:
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(i) < uint32(h) {
		goto a
	}
	if uint32(n) < uint32(i) {
		goto a
	}
	if h == n {
		goto h
	}
	if h == 0 {
		goto D
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(o+h))))
	if aH <= -65 {
		goto a
	}
D:
	if i == n {
		goto h
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(o+i))))
	if aI <= -65 {
		goto a
	}
h:
	S = i - h
	T = o + h
E:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(Q))) = T
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch aJ {
	case 0:
		goto f
	case 1:
		goto F
	default:
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
m:
	F = ao + 8
	goto n
G:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aS
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = az + N
	aA = 0
	aT = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(O))) = aT
	aB = int32(*(*uint16)(unsafe.Add(a, _consts[93])))
	*(*uint16)(unsafe.Add(a, uint32(O)+8)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N + 10
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483551
	goto c
o:
	r = L
	goto p
q:
	s = K
	goto r
s:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ay
	m.G0 = f + 16
	goto G
z:
	c = aC + P
	goto A
a:
	Fn8634(m, o, n, h, i, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aF != 0 {
		R = c + 12
		goto C
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if g == 0 {
		goto g
	}
	if uint32(g) < uint32(j) {
		goto H
	}
	if j == g {
		goto g
	}
I:
	Fn8634(m, t, j, g, j, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	S = j - g
	T = t + g
	goto E
H:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(t+g))))
	if aG < -64 {
		goto I
	}
	goto g
f:
	aM = Fn10495(m, l1)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	Fn10490(m, aM, aN, aO)
	a = m.M
	goto e
F:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if aL != 47 {
		goto e
	}
	goto f
	goto f
}
func Fn10472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var an, b, ao, ap, A, aq, ar, k, as, B, l, C, D, at, E, au int32
	var av, aw, ax, ay, F, G, az, aA, H, n, I, J, aB, e, K, aC int32
	var L, N, v, w, aD, aE, aF, aG, aH, O, P, aI, aJ, aK, d, aL int32
	var aM, Q, aN, aO, o, aP, R, p, S, T, aQ, U, aR, aS, aT, aU int32
	var V, q, W, X, aV, f, Y, aW, Z, aa, x, y, aX, aY, aZ, a0 int32
	var a1, ab, ac, a2, a3, ad, ae, a4, a5, c, a6, a7, j, z, g, a8 int32
	var af, r, s, i, h, a9, ba, ag, ah, bb, bc, bd, be, t, bf, ai int32
	var u, aj, ak, bg, al, bh, bi, bj, bk, bl int32
	var bm, bn, bo, am, bp, bq int64
	an = m.G0
	b = an - 32
	m.G0 = b
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ap == 2 {
		goto o
	}
	A = l1
p:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(A)+52)))
	if aq != 0 {
		goto c
	}
	if l3 == 0 {
		goto q
	}
	ar = m.G0
	k = ar - 112
	m.G0 = k
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if as != 2 {
		goto r
	}
	B = 8
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn10491(m, k+B, l+B)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto j
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		goto j
	}
	Fn2144(m, l)
	a = m.M
j:
	base.MemoryCopy(m, l1, k+8, int32(104))
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if at == 2 {
		goto s
	}
r:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if uint32(E) < 2 {
		goto d
	}
	switch E + -2 {
	default:
	case 1:
		goto t
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return
c:
	if l4&1 == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aM == 2 {
		goto u
	}
	Q = l1
v:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+28)))
	if aN != 0 {
		goto e
	}
	aO = m.G0
	o = aO - 112
	m.G0 = o
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aP != 2 {
		goto w
	}
	R = 8
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn10491(m, o+R, p+R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		goto k
	}
	Fn2144(m, p)
	a = m.M
k:
	base.MemoryCopy(m, l1, o+8, int32(104))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aQ == 2 {
		goto x
	}
w:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if uint32(U) < 2 {
		goto f
	}
	switch U + -2 {
	default:
	case 1:
		goto y
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	A = ao + 8
	goto p
z:
	aK = m.G0
	d = aK - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 31
	am = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(am)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(am)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	H = 16
	n = b + H
	I = 10
	J = 1
	aB = m.G0
	e = aB - H
	m.G0 = e
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	L = 8
	N = K << 1
	if uint32(I) < uint32(N) {
		goto A
	}
	v = I
B:
	if uint32(v) < uint32(L) {
		goto C
	}
	w = v
D:
	Fn8635(m, e+4, K, aC, w, J, J)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aD != 1 {
		goto E
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, aE, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	F = Fn10488(m, l1, ax, ay)
	a = m.M
	G = 255
	if F&G == G {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	az = Fn10471(m, F, b+16)
	a = m.M
	if az != 0 {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aA
	bm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483551
	goto a
s:
	Fn8672(m, 19779544, 40, 19616180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = k + 112
	goto F
t:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+84)) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if 4294967293 < uint32(av+-1) {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	Fn12725(m, aw)
	a = m.M
	goto d
G:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bn
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	P = aH + O
	aI = 0
	bo = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(P))) = bo
	aJ = int32(*(*uint16)(unsafe.Add(a, _consts[93])))
	*(*uint16)(unsafe.Add(a, uint32(P)+8)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O + 10
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483551
	goto a
A:
	v = N
	goto B
C:
	w = L
	goto D
E:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aG
	m.G0 = e + 16
	goto G
e:
	if l6 == 0 {
		goto g
	}
	ad = 8
	ae = b + ad
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a5 == 2 {
		goto H
	}
	c = l1
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6 != 1 {
		goto J
	}
	af = c + 4
K:
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = *(*int32)(unsafe.Add(a, uint32(af)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(i) < uint32(h) {
		goto b
	}
	if uint32(r) < uint32(i) {
		goto b
	}
	if h == r {
		goto l
	}
	if h == 0 {
		goto L
	}
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(s+h))))
	if a9 <= -65 {
		goto b
	}
L:
	if i == r {
		goto l
	}
	ba = int32(*(*int8)(unsafe.Add(a, uint32(s+i))))
	if ba <= -65 {
		goto b
	}
l:
	ag = i - h
	ah = s + h
M:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ae))) = ah
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch bb {
	case 0:
		goto m
	case 1:
		goto N
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
u:
	Q = aL + 8
	goto v
O:
	aU = Fn10489(m, l1, l5)
	a = m.M
	if aU == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	V = 16
	q = b + V
	W = 10
	X = 1
	aV = m.G0
	f = aV - V
	m.G0 = f
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Z = 8
	aa = Y << 1
	if uint32(W) < uint32(aa) {
		goto P
	}
	x = W
Q:
	if uint32(x) < uint32(Z) {
		goto R
	}
	y = x
S:
	Fn8635(m, f+4, Y, aW, y, X, X)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aX != 1 {
		goto T
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, aY, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8672(m, 19779544, 40, 19616180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = o + 112
	goto O
y:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+84)) = uint8(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if 4294967293 < uint32(aS+-1) {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	Fn12725(m, aT)
	a = m.M
	goto f
U:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bp
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ac = a1 + ab
	a2 = 0
	bq = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(ac))) = bq
	a3 = int32(*(*uint16)(unsafe.Add(a, _consts[93])))
	*(*uint16)(unsafe.Add(a, uint32(ac)+8)) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab + 10
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483551
	goto a
P:
	x = aa
	goto Q
R:
	y = Z
	goto S
T:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = y
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = a0
	m.G0 = f + 16
	goto U
H:
	c = a4 + ad
	goto I
b:
	Fn8634(m, s, r, h, i, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a7 != 0 {
		af = c + 12
		goto K
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if g == 0 {
		goto h
	}
	if uint32(g) < uint32(j) {
		goto V
	}
	if j == g {
		goto h
	}
W:
	Fn8634(m, z, j, g, j, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ag = j - g
	ah = z + g
	goto M
V:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(z+g))))
	if a8 < -64 {
		goto W
	}
	goto h
m:
	be = m.G0
	t = be - 112
	m.G0 = t
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bf != 2 {
		goto X
	}
	ai = 8
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn10491(m, t+ai, u+ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ak
	if ak != 0 {
		goto n
	}
	Fn2144(m, u)
	a = m.M
n:
	base.MemoryCopy(m, l1, t+8, int32(104))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bg == 2 {
		goto Y
	}
X:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if uint32(al) < 2 {
		goto i
	}
	switch al + -2 {
	default:
	case 1:
		goto Z
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if bd != 47 {
		goto g
	}
	goto m
aa:
	bk = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	Fn10490(m, l1, bk, bl)
	a = m.M
	goto g
Y:
	Fn8672(m, 19779544, 40, 19616180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = t + 112
	goto aa
Z:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+84)) = uint8(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if 4294967293 < uint32(bi+-1) {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	Fn12725(m, bj)
	a = m.M
	goto i
}
func Fn10579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, s, t, E, F, G, H, j, I, J, K, L, N, d, O int32
	var e, k, c, u, v, P, Q, g, R, h, i, l, w, f, x, S int32
	var n, o, p, q, y, r, z, A, T int32
	var U, V, W, X, B, C, Y, Z, aa, ab, ac, ad int64
	var ae, af float64
	_ = T
	D = m.G0
	b = D - 96
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s < 0 {
		goto g
	}
	t = 3
h:
	switch t + -2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
	}
b:
	k = Fn12723(m, 72)
	a = m.M
	if k == 0 {
		goto m
	}
	c = b + 72
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u < 0 {
		goto n
	}
	v = 3
o:
	switch v {
	default:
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
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
a:
	A = 72
	Fn10560(m, b, b+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	T = 0
	Z = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	base.MemoryCopy(m, k, b, A)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
c:
	m.G0 = b + 96
	return
m:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	O = m.G0
	e = O - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 95
	C = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(C)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(C)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	N = m.G0
	d = N - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 95
	B = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(B)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(B)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	goto c
k:
	if l2 != 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	ae = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	I = Fn9185(m, b, ae, j, j)
	a = m.M
	if I != 0 {
		goto w
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J
	W = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(K)
	goto c
j:
	if l2 != 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	F = Fn9135(m, l1, b)
	a = m.M
	if F != 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G
	V = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(H)
	goto c
i:
	if l2 != 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Fn9175(m, l0+4, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(E)
	goto c
g:
	t = s ^ -2147483648
	goto h
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	goto a
d:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn8633(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8633(m, 4, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
	if z < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	goto a
u:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
	if 0 <= y {
		goto y
	}
	goto d
t:
	w = -1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if S != w {
		goto B
	}
	o = x
	p = w
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	af = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = af
	goto a
r:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != 0 {
		goto C
	}
	l = 4
f:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Y
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(P)
	goto a
n:
	v = u ^ -2147483648
	goto o
C:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = g << 2
	i = Fn12722(m, h)
	a = m.M
	if i == 0 {
		goto A
	}
	if h == 0 {
		l = i
		goto f
	}
	base.MemoryCopy(m, i, R, h)
	l = i
	goto f
B:
	if f == 0 {
		o = 1
		p = 0
		goto e
	}
	n = Fn12722(m, f)
	a = m.M
	if n == 0 {
		goto z
	}
	if f == 0 {
		goto D
	}
	base.MemoryCopy(m, n, x, f)
D:
	o = n
	p = f
	goto e
}
func Fn10597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a1, b, a2, aC, aD, ah, aE, aF, aG, at, aH, ai, aI, au, a3, a4 int32
	var av, aw, ax, aJ, aK, aL, aM, aN, ay, aO, az int32
	var a5, aP, a6, a7, aA, aQ, aR, a8, a9, ba, bb, aj, ak, ac, ad, s int64
	var t, u, v, w, x, y, ae, af, k, bc, bd, be, d, z, A, B int64
	var C, D, E, F, bf, bg, e, l, bh, aS, bi, f, G, H, I, J int64
	var K, L, N, aT, bj, g, n, aU, aV, bk, h, O, P, Q, R, S int64
	var T, U, bl, i, o, aW, r, ag, al, am, an, ao, ap, aq, ar, p int64
	var j, V, W, X, Y, Z, aa, ab, c, q, aX, aB, aY, aZ, as, a0 int64
	a1 = m.G0
	b = a1 - 32
	m.G0 = b
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a2 != 0 {
		goto e
	}
	az = 0
b:
	m.G0 = b + 32
	return az
e:
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	aA = (aP + base.I64_extend_i32_u(l2)) * 6364136223846793005
	if 8 < uint32(l2) {
		goto f
	}
	if 1 < uint32(l2) {
		goto g
	}
	aQ = 0
	if l2 != 1 {
		aj = aQ
		ak = aQ
		goto a
	}
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aj = aR
	ak = aR
a:
	ac = *(*int64)(unsafe.Add(a, uint32(b)))
	ad = ac ^ aj
	s = 56
	t = 65280
	u = 40
	v = 16711680
	w = 24
	x = 4278190080
	y = 8
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	af = ae ^ ak
	k = (ad<<(uint(s)%64) | ad&t<<(uint(u)%64) | (ad&v<<(uint(w)%64) | ad&x<<(uint(y)%64)) | (int64(uint64(ac)>>(uint(y)%64))&x | int64(uint64(ac)>>(uint(w)%64))&v | (int64(uint64(ac)>>(uint(u)%64))&t | int64(uint64(ac)>>(uint(s)%64))))) * (af ^ -1)
	bc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = base.I64_rotl(k<<(uint(s)%64)|k&t<<(uint(u)%64)|(k&v<<(uint(w)%64)|k&x<<(uint(y)%64))|(int64(uint64(k)>>(uint(y)%64))&x|int64(uint64(k)>>(uint(w)%64))&v|(int64(uint64(k)>>(uint(u)%64))&t|int64(uint64(k)>>(uint(s)%64))))^(bc+aA)^(af<<(uint(s)%64)|af&t<<(uint(u)%64)|(af&v<<(uint(w)%64)|af&x<<(uint(y)%64))|(int64(uint64(ae)>>(uint(y)%64))&x|int64(uint64(ae)>>(uint(w)%64))&v|(int64(uint64(ae)>>(uint(u)%64))&t|int64(uint64(ae)>>(uint(s)%64)))))*ad, int64(23))
c:
	ag = r ^ 255
	al = 56
	am = 65280
	an = 40
	ao = 16711680
	ap = 24
	aq = 4278190080
	ar = 8
	p = (ag<<(uint(al)%64) | ag&am<<(uint(an)%64) | (ag&ao<<(uint(ap)%64) | ag&aq<<(uint(ar)%64)) | (int64(uint64(r)>>(uint(ar)%64))&aq | int64(uint64(r)>>(uint(ap)%64))&ao | (int64(uint64(r)>>(uint(an)%64))&am | int64(uint64(r)>>(uint(al)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p<<(uint(al)%64) | p&am<<(uint(an)%64) | (p&ao<<(uint(ap)%64) | p&aq<<(uint(ar)%64)) | (int64(uint64(p)>>(uint(ar)%64))&aq | int64(uint64(p)>>(uint(ap)%64))&ao | (int64(uint64(p)>>(uint(an)%64))&am | int64(uint64(p)>>(uint(al)%64)))) ^ ag*3278503208170049880
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int64)(unsafe.Add(a, uint32(b)+24))
	V = 56
	W = 65280
	X = 40
	Y = 16711680
	Z = 24
	aa = 4278190080
	ab = 8
	c = *(*int64)(unsafe.Add(a, uint32(b)+16))
	q = (c<<(uint(V)%64) | c&W<<(uint(X)%64) | (c&Y<<(uint(Z)%64) | c&aa<<(uint(ab)%64)) | (int64(uint64(c)>>(uint(ab)%64))&aa | int64(uint64(c)>>(uint(Z)%64))&Y | (int64(uint64(c)>>(uint(X)%64))&W | int64(uint64(c)>>(uint(V)%64))))) * (j ^ -1)
	aX = base.I64_rotl((j<<(uint(V)%64)|j&W<<(uint(X)%64)|(j&Y<<(uint(Z)%64)|j&aa<<(uint(ab)%64))|(int64(uint64(j)>>(uint(ab)%64))&aa|int64(uint64(j)>>(uint(Z)%64))&Y|(int64(uint64(j)>>(uint(X)%64))&W|int64(uint64(j)>>(uint(V)%64)))))*c^(q<<(uint(V)%64)|q&W<<(uint(X)%64)|(q&Y<<(uint(Z)%64)|q&aa<<(uint(ab)%64))|(int64(uint64(q)>>(uint(ab)%64))&aa|int64(uint64(q)>>(uint(Z)%64))&Y|(int64(uint64(q)>>(uint(X)%64))&W|int64(uint64(q)>>(uint(V)%64))))), c)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = at & base.I32_wrap_i64(aX)
	aI = 0
h:
	aB = *(*int64)(unsafe.Add(a, uint32(aH+ai)))
	aY = aB ^ int64(uint64(aX)>>25)&127*72340172838076673
	aZ = (aY ^ -1) & (aY + -72340172838076673) & -9187201950435737472
	if aZ == 0 {
		goto i
	}
	as = aZ
j:
	au = aH - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(as)))>>3)+ai)&at<<4
	a3 = *(*int32)(unsafe.Add(a, uint32(au+-8)))
	if l2 != a3 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(au+-12)))
	av = 0
	if l2 == av {
		ay = av
		goto d
	}
	aw = l1
	ax = a4
	aJ = l2
l:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if aK != aL {
		goto m
	}
	aM = 1
	aN = aJ + -1
	if aN != 0 {
		aw = aw + aM
		ax = ax + aM
		aJ = aN
		goto l
	}
	ay = av
d:
	if ay == 0 {
		goto n
	}
k:
	a0 = (as + -1) & as
	if a0 != 0 {
		as = a0
		goto j
	}
i:
	if aB&(aB<<1)&-9187201950435737472 == 0 {
		goto o
	}
	az = 0
	goto b
f:
	if 16 < uint32(l2) {
		goto p
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)))
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = bd ^ be
	z = 56
	A = 65280
	B = 40
	C = 16711680
	D = 24
	E = 4278190080
	F = 8
	bf = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(l1+l2+-8)))
	e = bf ^ bg
	l = (d<<(uint(z)%64) | d&A<<(uint(B)%64) | (d&C<<(uint(D)%64) | d&E<<(uint(F)%64)) | (int64(uint64(d)>>(uint(F)%64))&E | int64(uint64(d)>>(uint(D)%64))&C | (int64(uint64(d)>>(uint(B)%64))&A | int64(uint64(d)>>(uint(z)%64))))) * (e ^ -1)
	bh = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = base.I64_rotl(l<<(uint(z)%64)|l&A<<(uint(B)%64)|(l&C<<(uint(D)%64)|l&E<<(uint(F)%64))|(int64(uint64(l)>>(uint(F)%64))&E|int64(uint64(l)>>(uint(D)%64))&C|(int64(uint64(l)>>(uint(B)%64))&A|int64(uint64(l)>>(uint(z)%64))))^(bh+aA)^(e<<(uint(z)%64)|e&A<<(uint(B)%64)|(e&C<<(uint(D)%64)|e&E<<(uint(F)%64))|(int64(uint64(e)>>(uint(F)%64))&E|int64(uint64(e)>>(uint(D)%64))&C|(int64(uint64(e)>>(uint(B)%64))&A|int64(uint64(e)>>(uint(z)%64)))))*d, int64(23))
	goto c
g:
	aC = l1 + l2
	if !(3 < uint32(l2)) {
		a8 = int64(*(*uint8)(unsafe.Add(a, uint32(aC+-1))))
		a9 = int64(*(*uint16)(unsafe.Add(a, uint32(l1))))
		aj = a9
		ak = a8
		goto a
	}
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(aC+-4))))
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aj = bb
	ak = ba
	goto a
p:
	aS = *(*int64)(unsafe.Add(a, uint32(b)))
	aD = l1 + l2 + -16
	bi = *(*int64)(unsafe.Add(a, uint32(aD)))
	f = aS ^ bi
	G = 56
	H = 65280
	I = 40
	J = 16711680
	K = 24
	L = 4278190080
	N = 8
	aT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	g = aT ^ bj
	n = (f<<(uint(G)%64) | f&H<<(uint(I)%64) | (f&J<<(uint(K)%64) | f&L<<(uint(N)%64)) | (int64(uint64(f)>>(uint(N)%64))&L | int64(uint64(f)>>(uint(K)%64))&J | (int64(uint64(f)>>(uint(I)%64))&H | int64(uint64(f)>>(uint(G)%64))))) * (g ^ -1)
	aU = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ah = l1
	aE = l2
	aV = base.I64_rotl(n<<(uint(G)%64)|n&H<<(uint(I)%64)|(n&J<<(uint(K)%64)|n&L<<(uint(N)%64))|(int64(uint64(n)>>(uint(N)%64))&L|int64(uint64(n)>>(uint(K)%64))&J|(int64(uint64(n)>>(uint(I)%64))&H|int64(uint64(n)>>(uint(G)%64))))^(aU+aA)^(g<<(uint(G)%64)|g&H<<(uint(I)%64)|(g&J<<(uint(K)%64)|g&L<<(uint(N)%64))|(int64(uint64(g)>>(uint(N)%64))&L|int64(uint64(g)>>(uint(K)%64))&J|(int64(uint64(g)>>(uint(I)%64))&H|int64(uint64(g)>>(uint(G)%64)))))*f, int64(23))
q:
	bk = *(*int64)(unsafe.Add(a, uint32(ah)))
	h = aS ^ bk
	O = 56
	P = 65280
	Q = 40
	R = 16711680
	S = 24
	T = 4278190080
	U = 8
	bl = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	i = aT ^ bl
	o = (h<<(uint(O)%64) | h&P<<(uint(Q)%64) | (h&R<<(uint(S)%64) | h&T<<(uint(U)%64)) | (int64(uint64(h)>>(uint(U)%64))&T | int64(uint64(h)>>(uint(S)%64))&R | (int64(uint64(h)>>(uint(Q)%64))&P | int64(uint64(h)>>(uint(O)%64))))) * (i ^ -1)
	aW = base.I64_rotl(o<<(uint(O)%64)|o&P<<(uint(Q)%64)|(o&R<<(uint(S)%64)|o&T<<(uint(U)%64))|(int64(uint64(o)>>(uint(U)%64))&T|int64(uint64(o)>>(uint(S)%64))&R|(int64(uint64(o)>>(uint(Q)%64))&P|int64(uint64(o)>>(uint(O)%64))))^(aV+aU)^(i<<(uint(O)%64)|i&P<<(uint(Q)%64)|(i&R<<(uint(S)%64)|i&T<<(uint(U)%64))|(int64(uint64(i)>>(uint(U)%64))&T|int64(uint64(i)>>(uint(S)%64))&R|(int64(uint64(i)>>(uint(Q)%64))&P|int64(uint64(i)>>(uint(O)%64)))))*h, int64(23))
	aF = 16
	aG = aE + -16
	if uint32(aF) < uint32(aG) {
		ah = ah + aF
		aE = aG
		aV = aW
		goto q
	}
	r = aW
	goto c
n:
	az = au + -4
	goto b
m:
	ay = aK - aL
	goto d
o:
	aO = aI + 8
	ai = (ai + aO) & at
	aI = aO
	goto h
}
func Fn10669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, c, w, f, G, b, H, I, J, n, o, K, L, N, d, i int32
	var p, O, x, P, Q, y, R, z, g, q, e, j, r, S, A, B int32
	var T, k, s, U, V, l, W, C, h, t, u int32
	var D, X, v, Y, E float64
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	_ = O
	F = m.G0
	c = F - 48
	m.G0 = c
	w = 8
	f = c + w
	G = m.G0
	b = G - 64
	m.G0 = b
	Fn10200(m, b+w, l3, l4)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn10633(m, b+16, H, I)
	a = m.M
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if J != 1 {
		goto j
	}
	Fn10201(m, b+36, l3, l4)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if n == -1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10633(m, b+48, o, K)
	a = m.M
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if L == 0 {
		goto k
	}
	if n == 0 {
		goto d
	}
	Fn12725(m, o)
	a = m.M
d:
	d = Fn12722(m, 72)
	a = m.M
	if d == 0 {
		goto l
	}
	if l4 == 0 {
		p = 1
		goto e
	}
	i = Fn12722(m, l4)
	a = m.M
	if i == 0 {
		goto m
	}
	if l4 == 0 {
		p = i
		goto e
	}
	base.MemoryCopy(m, i, l3, l4)
	p = i
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	O = 0
	Z = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967296
n:
	m.G0 = b + 64
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == -1 {
		goto o
	}
	ae = *(*int64)(unsafe.Add(a, uint32(c)+33))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*float64)(unsafe.Add(a, uint32(c)+24))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
a:
	m.G0 = c + 48
	return
m:
	Fn8633(m, 1, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	goto n
j:
	X = *(*float64)(unsafe.Add(a, uint32(b)+24))
	v = X
	goto b
k:
	D = *(*float64)(unsafe.Add(a, uint32(b)+56))
	if n == 0 {
		v = D
		goto b
	}
	Fn12725(m, o)
	a = m.M
	v = D
	goto b
o:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+38)))
	switch R {
	default:
	case 1:
		goto p
	case 2:
		z = y
		goto f
	}
g:
	E = *(*float64)(unsafe.Add(a, uint32(c)+24))
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l2&1 == 0 {
		goto q
	}
	if q&1 != 0 {
		u = g
		goto c
	}
r:
	T = 0
	k = *(*int32)(unsafe.Add(a, _consts[13]))
	s = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	if s == T {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99]))) = U
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100]))) = V + -1
	h = s
h:
	Fn2197(m, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h+8))) = E
	t = h
t:
	if t != 0 {
		u = t
		goto c
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*uint8)(unsafe.Add(a, uint32(l5)+38)) = uint8(z)
	goto g
p:
	if y&255 != 0 {
		goto g
	}
	z = 0
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	goto a
q:
	if q&1 != 0 {
		goto u
	}
	if uint64(base.I64_reinterpret_f64(E)<<1) < 18437736874454810624 {
		goto r
	}
v:
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto w
	}
	if l4 == 0 {
		r = 1
		goto i
	}
	j = Fn12723(m, l4)
	a = m.M
	if j == 0 {
		goto x
	}
	if l4 == 0 {
		r = j
		goto i
	}
	base.MemoryCopy(m, j, l3, l4)
	r = j
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	S = 0
	ai = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ak
	al = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = al
	am = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = am
	if q == S {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
u:
	ah = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if uint64(ah<<1) <= 18437736874454810623 {
		u = g
		goto c
	}
	goto v
x:
	Fn8571(m, 1, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	l = Fn2372(m, 16)
	a = m.M
	if l == 0 {
		W = Fn4137(m)
		a = m.M
		t = W
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 20182860
	C = *(*int32)(unsafe.Add(a, _consts[106]))
	if 1073741823 < C {
		h = l
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = C + 1
	h = l
	goto h
}
func Fn10737(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, j, k, c, d, e, r, s, t, f, l, g, n, h, u int32
	var o, v, w, i, x, y, z, A, B int32
	var p, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int64
	var S, T, U, V, W int64
	q = m.G0
	b = q - 176
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == k {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	p = 32
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	d = b + 136
	e = b + 32
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = b + 56
	l = b + 8 | 4
	g = j
b:
	n = 8
	h = g + n
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(int32(4732))<<(uint(p)%64) | base.I64_extend_i32_u(b+80)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4606))<<(uint(p)%64) | C
	Fn8591(m, b+84, 16777341, b+96)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Fn10735(m, b+n, o, v, t, s, w)
	a = m.M
	if u != 0 {
		Fn12726(m, o)
		a = m.M
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != 2 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x == -1 {
		goto d
	}
	Fn9637(m, c)
	a = m.M
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
e:
	m.G0 = b + 176
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	B = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	goto e
c:
	I = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = I
	J = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = K
	y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = y
	L = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	if i != -1 {
		goto f
	}
	if h != k {
		g = h
		goto b
	}
	goto a
	goto a
}
func Fn10758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, j, l, C, f, g, K, ai, h, n, aj, b, o, D, E, L int32
	var ak, i, N, O, d, e, P, Q, F, R, S, G, H, p, T, U int32
	var q, al, c, I, am, J, V, an, r, W, ao, X, s, t, u, v int32
	var w, x, y, z int32
	var Y, Z, aa, A, ab, ac, ap, ad, aq, ae, B, af, ag, ar, ah int64
	k = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if uint32(j) <= uint32(k) {
		O = 0
		goto b
	}
	l = int32(uint32(k) >> 6)
	if uint32(l6) <= uint32(l) {
		goto h
	}
	C = l5 + l<<3
	Y = *(*int64)(unsafe.Add(a, uint32(C)))
	Z = int64(1) << (uint(base.I64_extend_i32_u(k)) % 64)
	if Y&Z == 0 {
		N = l
		ae = Y
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if uint32(f) < uint32(g) {
		goto d
	}
	if uint32(l4) < uint32(f) {
		goto d
	}
	if f == g {
		goto e
	}
	K = (f - g) << 2
	if K == 0 {
		goto e
	}
	base.MemoryFill(m, l3+g<<2, int32(0), K)
e:
	o = k
i:
	D = int32(uint32(o) >> 6)
	if uint32(l6) <= uint32(D) {
		goto j
	}
	E = l5 + D<<3
	ap = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(E))) = ap & base.I64_rotl(int64(-2), base.I64_extend_i32_u(o))
	L = o + 1
	if j == L {
		goto k
	}
	o = L
	goto i
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if uint32(d) < uint32(e) {
		goto f
	}
	if uint32(l4) < uint32(d) {
		goto f
	}
	P = 2
	if d == e {
		H = d
		p = O
		goto l
	}
	Q = 2
	F = l3 + e<<(uint(Q)%32)
	R = (d - e) << (uint(Q) % 32)
m:
	*(*int32)(unsafe.Add(a, uint32(F))) = l2
	S = F + 4
	G = R + -4
	if G != 0 {
		F = S
		R = G
		goto m
	}
	H = S
	p = G
l:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if T < 0 {
		goto n
	}
	U = 3
o:
	switch U + -6 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		s = l3
		t = l4
		u = l5
		v = e
		w = H
		x = j
		y = p
		z = P
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	return
c:
	*(*int64)(unsafe.Add(a, uint32(C))) = ae | Z
	O = N
	goto b
d:
	n = 19591216
	aj = m.G0
	b = aj - 32
	m.G0 = b
	if uint32(l4) < uint32(g) {
		goto r
	}
	if uint32(l4) < uint32(f) {
		goto s
	}
	A = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(g) <= uint32(f) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ai = m.G0
	h = ai - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	aa = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aa | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aa | base.I64_extend_i32_u(h+12)
	Fn8594(m, 16778292, h+16, 19591184)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	ac = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	ab = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aq = *(*int64)(unsafe.Add(a, uint32(C)))
	N = E
	ae = aq
	goto c
j:
	ak = m.G0
	i = ak - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	ad = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ad | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ad | base.I64_extend_i32_u(i+12)
	Fn8594(m, 16778292, i+16, 19591200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	s = l3
	t = l4
	u = l5
	v = e
	w = H
	x = j
	y = X
	z = P
	goto a
u:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	W = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	ar = *(*int64)(unsafe.Add(a, uint32(r)))
	ah = (ar ^ -1) & -9187201950435737472
	s = r + ao + W
	t = r + 8
	u = base.I32_wrap_i64(ah)
	v = l2 + 4
	w = r
	x = base.I32_wrap_i64(int64(uint64(ah) >> 32))
	y = I
	z = W
	goto a
q:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if am == 0 {
		X = p
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	V = *(*int32)(unsafe.Add(a, uint32(J)+12))
	an = *(*int32)(unsafe.Add(a, uint32(J)+16))
	s = l3
	t = l4
	u = V + an<<5
	v = V
	w = J
	x = j
	y = p
	z = 0
	goto a
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if I != 0 {
		goto u
	}
	X = I
	goto g
f:
	q = 19591232
	al = m.G0
	c = al - 32
	m.G0 = c
	if uint32(l4) < uint32(e) {
		goto v
	}
	if uint32(l4) < uint32(d) {
		goto w
	}
	B = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(e) <= uint32(d) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	U = T ^ -2147483648
	goto o
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	ag = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ag | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ag | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	af = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = af | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = af | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, b, l, B, C, n, D, o, d, h, c, p, q, E, r, s int32
	var F, f, i, G, H, g, I, t, e, j, k int32
	var J, K, L, N, O, u, v, w, x, y int64
	var P, z float64
	A = m.G0
	b = A - 48
	m.G0 = b
	Fn10906(m, b, l3, l4)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l == -1 {
		goto f
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*float64)(unsafe.Add(a, uint32(b)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
a:
	m.G0 = b + 48
	return
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+38)))
	switch D {
	default:
	case 1:
		goto g
	case 2:
		o = n
		goto c
	}
d:
	z = *(*float64)(unsafe.Add(a, uint32(b)+16))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l2&1 == 0 {
		goto h
	}
	if h&1 != 0 {
		k = d
		goto b
	}
i:
	F = 0
	f = *(*int32)(unsafe.Add(a, _consts[13]))
	i = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	if i == F {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100]))) = H + -1
	e = i
e:
	Fn2197(m, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e+8))) = z
	j = e
k:
	if j != 0 {
		k = j
		goto b
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(l5)+38)) = uint8(o)
	goto d
g:
	if n&255 != 0 {
		goto d
	}
	o = 0
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	goto a
h:
	if h&1 != 0 {
		goto l
	}
	if uint64(base.I64_reinterpret_f64(z)<<1) < 18437736874454810624 {
		goto i
	}
m:
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l4
	q = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	O = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
	E = 0
	u = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	v = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = v
	w = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
	x = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = x
	y = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if h == E {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
l:
	N = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(N<<1) <= 18437736874454810623 {
		k = d
		goto b
	}
	goto m
n:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	g = Fn2372(m, 16)
	a = m.M
	if g == 0 {
		I = Fn4137(m)
		a = m.M
		j = I
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20182860
	t = *(*int32)(unsafe.Add(a, _consts[106]))
	if 1073741823 < t {
		e = g
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = t + 1
	e = g
	goto e
}
func Fn10896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, e, c, f, g, w, h, d, i, j, x int32
	var y, k, l, n, o, p, z, q, r, s, t, u int64
	_, _ = w, x
	v = m.G0
	b = v - 48
	m.G0 = b
	if l3 != 0 {
		goto b
	}
	if l1 != 1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741824 <= e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
a:
	m.G0 = b + 48
	return
e:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if l1 != 1 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741824 <= h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	goto a
c:
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
i:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	g = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	y = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	w = 0
	k = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	l = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	n = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	o = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
	p = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
g:
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < i {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = i + 1
j:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	j = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	z = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = z
	x = 0
	q = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
	r = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = r
	s = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = s
	t = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = t
	u = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
}
func Fn11078(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, p, b, q, h, r, s, t, u, v, i, c, w, e, x, j int32
	var k, l, y, z, A, B, C, D, E, F, G, H, I, J, n, K int32
	var L, N, O, f, o, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, d int32
	var af, ag int64
	g = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = 6
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, 19776859, h)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	u = Fn8678(m, b+8, 19776865, h, l0+56, 4932)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if v == g {
		goto b
	}
	d = 1
a:
	m.G0 = b + 48
	return d
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if w&128 != 0 {
		goto c
	}
	e = 1
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	j = i & e
	if j != 0 {
		goto d
	}
	k = 19630303
e:
	if j != 0 {
		goto f
	}
	l = 3
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, k, l)
	a = m.M
	if A != 0 {
		d = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19775708, 8)
	a = m.M
	if E != 0 {
		d = e
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 19776222, 2)
	a = m.M
	if I != 0 {
		d = e
		goto a
	}
	J = Fn11081(m, l0, c)
	a = m.M
	if J != 0 {
		d = e
		goto a
	}
h:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if W&128 != 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, 19630533, 2)
	a = m.M
	d = aa
	goto a
c:
	n = 1
	if i&n != 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, 19630306, 3)
	a = m.M
	if O != 0 {
		d = n
		goto a
	}
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	af = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	o = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	P = Fn9216(m, o, 19775708, 8)
	a = m.M
	if P != 0 {
		d = f
		goto a
	}
	Q = Fn9216(m, b+16, 19776222, 2)
	a = m.M
	if Q != 0 {
		d = f
		goto a
	}
	R = Fn11081(m, l0, b+32)
	a = m.M
	if R != 0 {
		d = f
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, 19630309, 2)
	a = m.M
	if V == 0 {
		goto h
	}
	d = 1
	goto a
d:
	k = 19774836
	goto e
f:
	l = 2
	goto g
i:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, 19774971, 1)
	a = m.M
	d = ae
	goto a
}
func Fn11082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, g, d, v, e, o, h, w, x, j, y, z, A, B, C int32
	var D, k, E, F, G, H, I, p, q, J, f, r, i, K, L, l int32
	var N, O, P, Q, R, S, n, T, U, V, W, X, s, t, Y, c int32
	var Z, aa int64
	u = m.G0
	b = u - 32
	m.G0 = b
	g = l0 + 4
	d = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v != d {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(o)+12))
	w = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, 19776111, 5)
	a = m.M
	if w != 0 {
		c = d
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if x&128 != 0 {
		goto c
	}
	j = 1
	y = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, 19630311, j)
	a = m.M
	if y != 0 {
		c = j
		goto a
	}
	z = Fn11083(m, g, l1)
	a = m.M
	if z != 0 {
		c = j
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	p = A
	q = C
d:
	J = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, p, 19775928, 1)
	a = m.M
	c = J
a:
	m.G0 = b + 32
	return c
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(r)+12))
	K = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, 19776103, 8)
	a = m.M
	if K != 0 {
		c = d
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if L&128 != 0 {
		goto e
	}
	l = 1
	N = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630311, l)
	a = m.M
	if N != 0 {
		c = l
		goto a
	}
	O = Fn11084(m, g, l1)
	a = m.M
	if O != 0 {
		c = l
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	s = P
	t = R
f:
	Y = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, s, 19775928, 1)
	a = m.M
	c = Y
	goto a
c:
	D = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, 19630312, 2)
	a = m.M
	if D != 0 {
		c = d
		goto a
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	E = Fn11083(m, g, b+16)
	a = m.M
	if E != 0 {
		c = k
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 19630309, 2)
	a = m.M
	if I != 0 {
		c = k
		goto a
	}
	p = e
	q = h
	goto d
e:
	S = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630312, 2)
	a = m.M
	if S != 0 {
		c = d
		goto a
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	T = Fn11084(m, g, b+16)
	a = m.M
	if T != 0 {
		c = n
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, 19630309, 2)
	a = m.M
	if X != 0 {
		c = n
		goto a
	}
	s = f
	t = i
	goto f
}
func Fn11083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bc, b, p, al, bd, be, bf, am, bg, an, ao, ap, bh, bi, aq, ar int32
	var n, bj, c, q, as, i, at, au, av, bk, r, s, aw, bl, t, ax int32
	var bm, bn, u, v, ay, bo, w, az, bp, bq, x, y, aA, br, z, aB int32
	var bs, A, bt, bu, bv, bw, bx, d, B, aC, j, aD, aE, aF, by, C int32
	var D, aG, bz, E, aH, bA, bB, F, G, aI, bC, H, aJ, bD, bE, I int32
	var J, aK, bF, K, aL, bG, L, g, N, aM, aN, aO, bH, bI, aP, o int32
	var bJ, e, O, aQ, k, aR, aS, aT, bK, P, Q, aU, bL, R, aV, bM int32
	var bN, S, T, aW, bO, U, aX, bP, bQ, V, W, aY, bR, X, aZ, bS int32
	var Y, bT, bU, bV, bW, bX, f, Z, a0, l, a1, a2, a3, bY, aa, ab int32
	var a4, bZ, ac, a5, b0, b1, ad, ae, a6, b2, af, a7, b3, b4, ag, ah int32
	var a8, b5, ai, a9, b6, aj, b7, b8, b9, ca, h, ba, ak, cb, cc, cd int32
	var ce, bb int32
	var cf, cg, ch int64
	bc = m.G0
	b = bc - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+12))
	am = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, bd, 20106744, 1)
	a = m.M
	if p != 0 {
		goto h
	}
	ak = am
c:
	if ak != 0 {
		bb = 1
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	ce = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, cb, 20106745, 1)
	a = m.M
	bb = ce
i:
	m.G0 = b + 48
	return bb
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	if am != 0 {
		g = 1
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bg&128 == 0 {
		goto j
	}
	an = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, ao, 19775650, an)
	a = m.M
	if bi != 0 {
		g = an
		goto a
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	ar = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + ar
	n = b + 32
	bj = m.G0
	c = bj - ar
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(b+12)))
	as = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if as&33554432 != 0 {
		goto k
	}
	if as&67108864 != 0 {
		goto l
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32(i) < 10 {
		r = 3
		s = i
		goto m
	}
	at = 1
	au = 100
	av = base.I32_div_u_s(i, au)
	bk = int32(*(*uint16)(unsafe.Add(a, uint32((i-av*au)&255<<(uint(at)%32))+uint32(_consts[79]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bk)
	r = at
	s = av
m:
	if i == 0 {
		goto n
	}
	if s == 0 {
		t = r
		goto o
	}
n:
	aw = r + -1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(c+11+aw))) = uint8(bl)
	t = aw
o:
	ax = 1
	bm = Fn9165(m, n, ax, ax, 0, c+11+t, t^3)
	a = m.M
	A = bm
d:
	m.G0 = c + 16
	if A != 0 {
		g = aq
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, bt, 19630309, 2)
	a = m.M
	g = bw
a:
	if p == 1 {
		ak = g
		goto c
	}
	N = al + 1
	aM = p + -1
	aN = g
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	aO = 1
	if aN&aO != 0 {
		h = aO
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bH&128 == 0 {
		goto q
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(bI)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	aP = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + aP
	o = b + 32
	bJ = m.G0
	e = bJ - aP
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aQ&33554432 != 0 {
		goto r
	}
	if aQ&67108864 != 0 {
		goto s
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32(k) < 10 {
		P = 3
		Q = k
		goto t
	}
	aR = 1
	aS = 100
	aT = base.I32_div_u_s(k, aS)
	bK = int32(*(*uint16)(unsafe.Add(a, uint32((k-aT*aS)&255<<(uint(aR)%32))+uint32(_consts[79]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(bK)
	P = aR
	Q = aT
t:
	if k == 0 {
		goto u
	}
	if Q == 0 {
		R = P
		goto v
	}
u:
	aU = P + -1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(e+11+aU))) = uint8(bL)
	R = aU
v:
	aV = 1
	bM = Fn9165(m, o, aV, aV, 0, e+11+R, R^3)
	a = m.M
	Y = bM
e:
	m.G0 = e + 16
	if Y == 0 {
		goto w
	}
	h = 1
b:
	ba = aM + -1
	if ba != 0 {
		N = N + 1
		aM = ba
		aN = h
		goto p
	}
	ak = h
	goto c
j:
	bx = m.G0
	d = bx - 16
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC&33554432 != 0 {
		goto x
	}
	if aC&67108864 != 0 {
		goto y
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if uint32(j) < 10 {
		C = 3
		D = j
		goto z
	}
	aD = 1
	aE = 100
	aF = base.I32_div_u_s(j, aE)
	by = int32(*(*uint16)(unsafe.Add(a, uint32((j-aF*aE)&255<<(uint(aD)%32))+uint32(_consts[79]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(by)
	C = aD
	D = aF
z:
	if j == 0 {
		goto A
	}
	if D == 0 {
		E = C
		goto B
	}
A:
	aG = C + -1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(d+11+aG))) = uint8(bz)
	E = aG
B:
	aH = 1
	bA = Fn9165(m, l1, aH, aH, 0, d+11+E, E^3)
	a = m.M
	L = bA
f:
	m.G0 = d + 16
	g = L
	goto a
l:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	x = 3
	y = bq
C:
	aA = 15
	br = int32(*(*uint8)(unsafe.Add(a, uint32(y&aA)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(c+14+x+-2))) = uint8(br)
	z = x + -1
	aB = int32(uint32(y)>>4) & aA
	if aB != 0 {
		x = z
		y = aB
		goto C
	}
	bs = Fn9165(m, n, 1, 20106596, 2, c+14+z+-1, 3-z)
	a = m.M
	A = bs
	goto d
k:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	u = 3
	v = bn
D:
	ay = 15
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(v&ay)+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(a, uint32(c+9+u+-2))) = uint8(bo)
	w = u + -1
	az = int32(uint32(v)>>4) & ay
	if az != 0 {
		u = w
		v = az
		goto D
	}
	bp = Fn9165(m, n, 1, 20106596, 2, c+9+w+-1, 3-w)
	a = m.M
	A = bp
	goto d
y:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	I = 3
	J = bE
E:
	aK = 15
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(J&aK)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+I+-2))) = uint8(bF)
	K = I + -1
	aL = int32(uint32(J)>>4) & aK
	if aL != 0 {
		I = K
		J = aL
		goto E
	}
	bG = Fn9165(m, l1, 1, 20106596, 2, d+14+K+-1, 3-K)
	a = m.M
	L = bG
	goto f
x:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	F = 3
	G = bB
F:
	aI = 15
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(G&aI)+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+F+-2))) = uint8(bC)
	H = F + -1
	aJ = int32(uint32(G)>>4) & aI
	if aJ != 0 {
		F = H
		G = aJ
		goto F
	}
	bD = Fn9165(m, l1, 1, 20106596, 2, d+9+H+-1, 3-H)
	a = m.M
	L = bD
	goto f
w:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	ca = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, b7, 19630309, 2)
	a = m.M
	h = ca
	goto b
q:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	bW = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, bT, 19774836, 2)
	a = m.M
	if bW != 0 {
		h = 1
		goto b
	}
	bX = m.G0
	f = bX - 16
	m.G0 = f
	Z = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a0&33554432 != 0 {
		goto G
	}
	if a0&67108864 != 0 {
		goto H
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32(l) < 10 {
		aa = 3
		ab = l
		goto I
	}
	a1 = 1
	a2 = 100
	a3 = base.I32_div_u_s(l, a2)
	bY = int32(*(*uint16)(unsafe.Add(a, uint32((l-a3*a2)&255<<(uint(a1)%32))+uint32(_consts[79]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(bY)
	aa = a1
	ab = a3
I:
	if l == 0 {
		goto J
	}
	if ab == 0 {
		ac = aa
		goto K
	}
J:
	a4 = aa + -1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(f+11+a4))) = uint8(bZ)
	ac = a4
K:
	a5 = 1
	b0 = Fn9165(m, l1, a5, a5, 0, f+11+ac, ac^3)
	a = m.M
	aj = b0
g:
	m.G0 = f + 16
	h = aj
	goto b
s:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	V = 3
	W = bQ
L:
	aY = 15
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(W&aY)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(e+14+V+-2))) = uint8(bR)
	X = V + -1
	aZ = int32(uint32(W)>>4) & aY
	if aZ != 0 {
		V = X
		W = aZ
		goto L
	}
	bS = Fn9165(m, o, 1, 20106596, 2, e+14+X+-1, 3-X)
	a = m.M
	Y = bS
	goto e
r:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	S = 3
	T = bN
M:
	aW = 15
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(T&aW)+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(a, uint32(e+9+S+-2))) = uint8(bO)
	U = S + -1
	aX = int32(uint32(T)>>4) & aW
	if aX != 0 {
		S = U
		T = aX
		goto M
	}
	bP = Fn9165(m, o, 1, 20106596, 2, e+9+U+-1, 3-U)
	a = m.M
	Y = bP
	goto e
H:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ag = 3
	ah = b4
N:
	a8 = 15
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ah&a8)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(f+14+ag+-2))) = uint8(b5)
	ai = ag + -1
	a9 = int32(uint32(ah)>>4) & a8
	if a9 != 0 {
		ag = ai
		ah = a9
		goto N
	}
	b6 = Fn9165(m, l1, 1, 20106596, 2, f+14+ai+-1, 3-ai)
	a = m.M
	aj = b6
	goto g
G:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ad = 3
	ae = b1
O:
	a6 = 15
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ae&a6)+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(a, uint32(f+9+ad+-2))) = uint8(b2)
	af = ad + -1
	a7 = int32(uint32(ae)>>4) & a6
	if a7 != 0 {
		ad = af
		ae = a7
		goto O
	}
	b3 = Fn9165(m, l1, 1, 20106596, 2, f+9+af+-1, 3-af)
	a = m.M
	aj = b3
	goto g
}
func Fn11084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bc, b, p, al, bd, be, bf, am, bg, an, ao, ap, bh, bi, aq, ar int32
	var n, bj, c, q, as, i, at, au, av, bk, r, s, aw, bl, t, ax int32
	var bm, bn, u, v, ay, bo, w, az, bp, bq, x, y, aA, br, z, aB int32
	var bs, A, bt, bu, bv, bw, bx, d, B, aC, j, aD, aE, aF, by, C int32
	var D, aG, bz, E, aH, bA, bB, F, G, aI, bC, H, aJ, bD, bE, I int32
	var J, aK, bF, K, aL, bG, L, g, N, aM, aN, aO, bH, bI, aP, o int32
	var bJ, e, O, aQ, k, aR, aS, aT, bK, P, Q, aU, bL, R, aV, bM int32
	var bN, S, T, aW, bO, U, aX, bP, bQ, V, W, aY, bR, X, aZ, bS int32
	var Y, bT, bU, bV, bW, bX, f, Z, a0, l, a1, a2, a3, bY, aa, ab int32
	var a4, bZ, ac, a5, b0, b1, ad, ae, a6, b2, af, a7, b3, b4, ag, ah int32
	var a8, b5, ai, a9, b6, aj, b7, b8, b9, ca, h, ba, ak, cb, cc, cd int32
	var ce, bb int32
	var cf, cg, ch int64
	bc = m.G0
	b = bc - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+12))
	am = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, bd, 20106744, 1)
	a = m.M
	if p != 0 {
		goto h
	}
	ak = am
c:
	if ak != 0 {
		bb = 1
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	ce = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, cb, 20106745, 1)
	a = m.M
	bb = ce
i:
	m.G0 = b + 48
	return bb
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	if am != 0 {
		g = 1
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bg&128 == 0 {
		goto j
	}
	an = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, ao, 19775650, an)
	a = m.M
	if bi != 0 {
		g = an
		goto a
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	ar = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + ar
	n = b + 32
	bj = m.G0
	c = bj - ar
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(b+12)))
	as = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if as&33554432 != 0 {
		goto k
	}
	if as&67108864 != 0 {
		goto l
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32(i) < 10 {
		r = 3
		s = i
		goto m
	}
	at = 1
	au = 100
	av = base.I32_div_u_s(i, au)
	bk = int32(*(*uint16)(unsafe.Add(a, uint32((i-av*au)&255<<(uint(at)%32))+uint32(_consts[79]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bk)
	r = at
	s = av
m:
	if i == 0 {
		goto n
	}
	if s == 0 {
		t = r
		goto o
	}
n:
	aw = r + -1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(c+11+aw))) = uint8(bl)
	t = aw
o:
	ax = 1
	bm = Fn9165(m, n, ax, ax, 0, c+11+t, t^3)
	a = m.M
	A = bm
d:
	m.G0 = c + 16
	if A != 0 {
		g = aq
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, bt, 19630309, 2)
	a = m.M
	g = bw
a:
	if p == 1 {
		ak = g
		goto c
	}
	N = al + 1
	aM = p + -1
	aN = g
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	aO = 1
	if aN&aO != 0 {
		h = aO
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bH&128 == 0 {
		goto q
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(bI)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	aP = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + aP
	o = b + 32
	bJ = m.G0
	e = bJ - aP
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aQ&33554432 != 0 {
		goto r
	}
	if aQ&67108864 != 0 {
		goto s
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32(k) < 10 {
		P = 3
		Q = k
		goto t
	}
	aR = 1
	aS = 100
	aT = base.I32_div_u_s(k, aS)
	bK = int32(*(*uint16)(unsafe.Add(a, uint32((k-aT*aS)&255<<(uint(aR)%32))+uint32(_consts[79]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(bK)
	P = aR
	Q = aT
t:
	if k == 0 {
		goto u
	}
	if Q == 0 {
		R = P
		goto v
	}
u:
	aU = P + -1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(e+11+aU))) = uint8(bL)
	R = aU
v:
	aV = 1
	bM = Fn9165(m, o, aV, aV, 0, e+11+R, R^3)
	a = m.M
	Y = bM
e:
	m.G0 = e + 16
	if Y == 0 {
		goto w
	}
	h = 1
b:
	ba = aM + -1
	if ba != 0 {
		N = N + 1
		aM = ba
		aN = h
		goto p
	}
	ak = h
	goto c
j:
	bx = m.G0
	d = bx - 16
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC&33554432 != 0 {
		goto x
	}
	if aC&67108864 != 0 {
		goto y
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if uint32(j) < 10 {
		C = 3
		D = j
		goto z
	}
	aD = 1
	aE = 100
	aF = base.I32_div_u_s(j, aE)
	by = int32(*(*uint16)(unsafe.Add(a, uint32((j-aF*aE)&255<<(uint(aD)%32))+uint32(_consts[79]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(by)
	C = aD
	D = aF
z:
	if j == 0 {
		goto A
	}
	if D == 0 {
		E = C
		goto B
	}
A:
	aG = C + -1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(d+11+aG))) = uint8(bz)
	E = aG
B:
	aH = 1
	bA = Fn9165(m, l1, aH, aH, 0, d+11+E, E^3)
	a = m.M
	L = bA
f:
	m.G0 = d + 16
	g = L
	goto a
l:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	x = 3
	y = bq
C:
	aA = 15
	br = int32(*(*uint8)(unsafe.Add(a, uint32(y&aA)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(c+14+x+-2))) = uint8(br)
	z = x + -1
	aB = int32(uint32(y)>>4) & aA
	if aB != 0 {
		x = z
		y = aB
		goto C
	}
	bs = Fn9165(m, n, 1, 20106596, 2, c+14+z+-1, 3-z)
	a = m.M
	A = bs
	goto d
k:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	u = 3
	v = bn
D:
	ay = 15
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(v&ay)+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(a, uint32(c+9+u+-2))) = uint8(bo)
	w = u + -1
	az = int32(uint32(v)>>4) & ay
	if az != 0 {
		u = w
		v = az
		goto D
	}
	bp = Fn9165(m, n, 1, 20106596, 2, c+9+w+-1, 3-w)
	a = m.M
	A = bp
	goto d
y:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	I = 3
	J = bE
E:
	aK = 15
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(J&aK)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+I+-2))) = uint8(bF)
	K = I + -1
	aL = int32(uint32(J)>>4) & aK
	if aL != 0 {
		I = K
		J = aL
		goto E
	}
	bG = Fn9165(m, l1, 1, 20106596, 2, d+14+K+-1, 3-K)
	a = m.M
	L = bG
	goto f
x:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	F = 3
	G = bB
F:
	aI = 15
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(G&aI)+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+F+-2))) = uint8(bC)
	H = F + -1
	aJ = int32(uint32(G)>>4) & aI
	if aJ != 0 {
		F = H
		G = aJ
		goto F
	}
	bD = Fn9165(m, l1, 1, 20106596, 2, d+9+H+-1, 3-H)
	a = m.M
	L = bD
	goto f
w:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	ca = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, b7, 19630309, 2)
	a = m.M
	h = ca
	goto b
q:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	bW = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, bT, 19774836, 2)
	a = m.M
	if bW != 0 {
		h = 1
		goto b
	}
	bX = m.G0
	f = bX - 16
	m.G0 = f
	Z = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a0&33554432 != 0 {
		goto G
	}
	if a0&67108864 != 0 {
		goto H
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32(l) < 10 {
		aa = 3
		ab = l
		goto I
	}
	a1 = 1
	a2 = 100
	a3 = base.I32_div_u_s(l, a2)
	bY = int32(*(*uint16)(unsafe.Add(a, uint32((l-a3*a2)&255<<(uint(a1)%32))+uint32(_consts[79]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(bY)
	aa = a1
	ab = a3
I:
	if l == 0 {
		goto J
	}
	if ab == 0 {
		ac = aa
		goto K
	}
J:
	a4 = aa + -1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(f+11+a4))) = uint8(bZ)
	ac = a4
K:
	a5 = 1
	b0 = Fn9165(m, l1, a5, a5, 0, f+11+ac, ac^3)
	a = m.M
	aj = b0
g:
	m.G0 = f + 16
	h = aj
	goto b
s:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	V = 3
	W = bQ
L:
	aY = 15
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(W&aY)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(e+14+V+-2))) = uint8(bR)
	X = V + -1
	aZ = int32(uint32(W)>>4) & aY
	if aZ != 0 {
		V = X
		W = aZ
		goto L
	}
	bS = Fn9165(m, o, 1, 20106596, 2, e+14+X+-1, 3-X)
	a = m.M
	Y = bS
	goto e
r:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	S = 3
	T = bN
M:
	aW = 15
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(T&aW)+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(a, uint32(e+9+S+-2))) = uint8(bO)
	U = S + -1
	aX = int32(uint32(T)>>4) & aW
	if aX != 0 {
		S = U
		T = aX
		goto M
	}
	bP = Fn9165(m, o, 1, 20106596, 2, e+9+U+-1, 3-U)
	a = m.M
	Y = bP
	goto e
H:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ag = 3
	ah = b4
N:
	a8 = 15
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ah&a8)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(f+14+ag+-2))) = uint8(b5)
	ai = ag + -1
	a9 = int32(uint32(ah)>>4) & a8
	if a9 != 0 {
		ag = ai
		ah = a9
		goto N
	}
	b6 = Fn9165(m, l1, 1, 20106596, 2, f+14+ai+-1, 3-ai)
	a = m.M
	aj = b6
	goto g
G:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ad = 3
	ae = b1
O:
	a6 = 15
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ae&a6)+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(a, uint32(f+9+ad+-2))) = uint8(b2)
	af = ad + -1
	a7 = int32(uint32(ae)>>4) & a6
	if a7 != 0 {
		ad = af
		ae = a7
		goto O
	}
	b3 = Fn9165(m, l1, 1, 20106596, 2, f+9+af+-1, 3-af)
	a = m.M
	aj = b3
	goto g
}
func Fn11156(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, h, f, z, A, B, V, c, C, D, b, W, E, F, G, H int32
	var I, i, X, d, J, r, j, K, Y, o, s, k, L, Z, aa, e int32
	var ab int32
	var g, t, ac, p, ad, u, N, l, O, v, n, P, Q, w, R, ae int64
	var af, S, x, y, T, U int64
	q = l0 + 8
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = base.I64_extend_i32_u(l1 & 63)
	f = -768
	t = 0
f:
	z = 0 - h + f
	if z == -768 {
		l = t
		goto c
	}
	if f == 0 {
		goto g
	}
	A = l0 + f
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(A+776))))
	p = t*10 + ac
	if int64(uint64(p)>>(uint(g)%64)) != 0 {
		goto h
	}
	if z == -769 {
		l = p
		goto c
	}
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(A+777))))
	u = p*10 + ad
	if int64(uint64(u)>>(uint(g)%64)) == 0 {
		f = f + 2
		t = u
		goto f
	}
	n = u
	b = f + 770
b:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = W - b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	if E < -2047 {
		goto i
	}
	P = -1
	Q = P<<(uint(g)%64) ^ P
	if uint32(h) <= uint32(b) {
		r = 0
		x = n
		goto d
	}
	F = 0
	G = 768
	H = G - b
	if uint32(G) < uint32(H) {
		goto j
	}
	I = H
k:
	w = n
	i = F
l:
	if I != i {
		goto m
	}
	X = m.G0
	d = X - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 768
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + i
	R = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = R | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = R | base.I64_extend_i32_u(d+12)
	Fn8594(m, 16778292, d+16, 19630656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	if l == 0 {
		goto a
	}
	if int64(uint64(l)>>(uint(g)%64)) == 0 {
		goto n
	}
	n = l
	b = h
	goto b
h:
	n = p
	b = f + 769
	goto b
g:
	B = 768
	V = m.G0
	c = V - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	N = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = N | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = N | base.I64_extend_i32_u(c+12)
	Fn8594(m, 16778292, c+16, 19630640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	O = l
	C = h
o:
	D = C + 1
	v = O * 10
	if int64(uint64(v)>>(uint(g)%64)) == 0 {
		O = v
		C = D
		goto o
	}
	n = v
	b = D
	goto b
i:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+776)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
d:
	if x == 0 {
		s = r
		goto p
	}
	j = r
	y = x
q:
	T = y & Q * 10
	K = base.I32_wrap_i64(int64(uint64(y) >> (uint(g) % 64)))
	if uint32(j) < 768 {
		goto r
	}
	if K&255 == 0 {
		o = j
		goto e
	}
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+776)) = uint8(Y)
	o = j
e:
	if base.B2i32(T == 0) == 0 {
		j = o
		y = T
		goto q
	}
	s = o
p:
	k = s
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	if k == 0 {
		goto a
	}
	L = k + -1
	if 768 < uint32(s) {
		goto t
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+k+7))))
	if Z == 0 {
		k = L
		goto s
	}
	goto a
j:
	I = F
	goto k
u:
	r = h - b
	x = S
	goto d
m:
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(q+b+i))))
	af = int64(uint64(w) >> (uint(g) % 64))
	*(*uint8)(unsafe.Add(a, uint32(q+i))) = uint8(af)
	S = ae + w&Q*10
	J = i + 1
	if b-h+J != 0 {
		w = S
		i = J
		goto l
	}
	goto u
r:
	*(*uint8)(unsafe.Add(a, uint32(q+j))) = uint8(K)
	o = j + 1
	goto e
v:
	aa = m.G0
	e = aa - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 768
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	U = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = U | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = U | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19630608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	goto v
}
func Fn11223(m *base.Module, l0 int32) {
	a := m.M
	var H, b, g, n, I, t, e, u, f, k, h, v, o, d, w, x int32
	var p, J, K, j, y, z, A, q, r, B, s, C, l, L, i, D int32
	var E, F, N, c int32
	var G int64
	H = m.G0
	b = H - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(g) < 9 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = n
	u = l0 + 4
	f = I
	k = base.I32_clz(n)
	h = g
j:
	v = 32 - k
	o = int32(1) << (uint(v) % 32)
	if uint32(o) < uint32(e) {
		goto k
	}
	if uint32(e) < 8 {
		goto l
	}
	if o == h {
		goto b
	}
	if 134217727 < uint32(e) {
		goto m
	}
	d = int32(12) << (uint(v) % 32)
	if uint32(g) < 9 {
		goto n
	}
	if uint32(h) <= 178956970 {
		goto o
	}
m:
	Fn8594(m, 19759052, 35, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h * 12
	F = 8
	N = m.G0
	c = N - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19697296
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + F
	G = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(G)%64) | base.I64_extend_i32_u(c+F)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(G)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19759036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return
q:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	E = e * 12
	if E == D {
		goto r
	}
	base.MemoryCopy(m, u, f, E)
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = e
	if 178956971 <= uint32(h) {
		goto p
	}
	Fn12726(m, f)
	a = m.M
	goto b
k:
	Fn8594(m, 19759952, 65, 19759984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	L = m.G0
	i = L - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = 19759052
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8594(m, 16780778, i+8, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	t = l0 + 4
	e = g
	u = t
	f = t
	k = base.I32_clz(g)
	h = 8
	goto j
l:
	if 9 <= uint32(g) {
		goto q
	}
	goto b
a:
	Fn11121(m, d, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
o:
	if 2 < uint32(k) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		A = 28
		goto d
	}
	if uint32(d) <= 4294967228 {
		goto t
	}
	q = 48
e:
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r == 0 {
		goto a
	}
	B = h * 12
	if uint32(B) < uint32(d) {
		goto u
	}
	s = d
v:
	if s == 0 {
		goto w
	}
	base.MemoryCopy(m, r, f, s)
w:
	Fn12726(m, f)
	a = m.M
	l = r
	goto c
n:
	if 2 < uint32(k) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		x = 28
		goto f
	}
	if uint32(d) <= 4294967228 {
		goto y
	}
	p = 48
g:
	if p != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = J
z:
	if j == 0 {
		goto a
	}
	y = e * 12
	if y == 0 {
		l = j
		goto c
	}
	base.MemoryCopy(m, j, f, y)
	l = j
	goto c
x:
	K = Fn12723(m, d)
	a = m.M
	j = K
	goto z
f:
	p = x
	goto g
A:
	if w != 0 {
		goto B
	}
	p = 48
	goto g
y:
	w = Fn12731(m, 16, d)
	a = m.M
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = w
	x = 0
	goto f
s:
	C = Fn12728(m, f, d)
	a = m.M
	if C == 0 {
		goto a
	}
	l = C
	goto c
d:
	q = A
	goto e
C:
	if z != 0 {
		goto D
	}
	q = 48
	goto e
t:
	z = Fn12731(m, 16, d)
	a = m.M
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = z
	A = 0
	goto d
u:
	s = B
	goto v
}
func Fn11377(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, b, l, z, A, n, B, g, W, C, X, f, Y, D, Z, aa int32
	var ab, ac, ad, c, h, ae, E, i, F, af, G, H, ag, I, j, ah int32
	var d, o, J, ai, K, p, aj, ak, al, am, an, L, ao, N, k, ap int32
	var e, q, O, aq, P, r, ar, as, at, au, av, Q, R, aw, s, t int32
	var u, S, T, U, v, w, x, y int32
	var ax, ay, az int64
	V = m.G0
	b = V - 32
	m.G0 = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if l != 0 {
		D = 0
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = A
	B = z << 2
	g = 0
k:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if W != 0 {
		goto l
	}
	C = B + -4
	if C != 0 {
		n = n + 4
		B = C
		g = g + 1
		goto k
	}
j:
	X = m.G0
	f = X - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 28
	*(*int32)(unsafe.Add(a, uint32(f))) = 19761556
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(f)
	Fn8594(m, 16780778, f+8, 19761584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Z == -1 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
d:
	if D == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	ay = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	if c == 0 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	E = ae + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto a
	}
	if c == 1 {
		goto f
	}
	i = h + 4
	F = c<<2 + -4
o:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	G = af + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto a
	}
	H = F + -4
	if H == 0 {
		goto f
	}
	i = i + 4
	F = H
	goto o
l:
	Y = *(*int32)(unsafe.Add(a, uint32(A+g<<2)))
	D = base.B2i32(base.I32_ctz(Y)|g == 0)
	goto b
c:
	Fn11387(m, b, l1, 0, 1)
	a = m.M
	goto d
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if ad != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	goto d
e:
	s = 1
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if l == s {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S != 0 {
		goto q
	}
	T = 1
r:
	v = S
	w = u
	x = t
	y = T
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(y)
	m.G0 = b + 32
	return
a:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	az = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	goto e
f:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c != ao {
		Q = h
		goto h
	}
	N = 16
	k = b + N
	ap = m.G0
	e = ap - N
	m.G0 = e
	q = 4
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	P = O << 1
	if uint32(q) < uint32(P) {
		goto s
	}
	r = q
t:
	Fn11364(m, e+q, O, aq, r)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ar != 1 {
		goto u
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, as, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ag != 0 {
		goto i
	}
	I = 16
	j = b + I
	ah = m.G0
	d = ah - I
	m.G0 = d
	o = 4
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+4))
	K = J << 1
	if uint32(o) < uint32(K) {
		goto v
	}
	p = o
w:
	Fn11364(m, d+o, J, ai, p)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aj != 1 {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, ak, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = 1
	*(*int32)(unsafe.Add(a, uint32(an))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	goto a
v:
	p = K
	goto w
x:
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = am
	m.G0 = d + 16
	goto i
h:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(Q+c<<2))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c + R
	goto a
y:
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = av
	goto h
s:
	r = P
	goto t
u:
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = au
	m.G0 = e + 16
	goto y
p:
	if uint32(u) < 4 {
		v = 0
		w = u
		x = t
		y = s
		goto g
	}
	Fn12726(m, t)
	a = m.M
	U = 0
	v = U
	w = U
	x = 4
	y = s
	goto g
q:
	T = l
	goto r
}
func Fn11427(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, f, d, aa, g, b, h, e, u, i, v, l, n, j, w, c int32
	var k int32
	var ab, o, ac, p, ad, x, ae, q, af, ag, y, z, A, ah, B, C int64
	var D, E, F, G, ai, aj, ak, al, r, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W, X, am, s, an, t, ao, Y int64
	_ = aa
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = Z + l2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if f != 0 {
		goto a
	}
	e = 0
b:
	u = l2 - e
	i = u & 7
	v = u & -8
	if uint32(v) <= uint32(e) {
		j = e
		goto c
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	l = e
	r = aj
	H = ai
	I = ak
	J = al
d:
	K = *(*int64)(unsafe.Add(a, uint32(l1+l)))
	L = K ^ I
	N = L + H
	O = J + r
	P = O ^ base.I64_rotl(r, int64(13))
	Q = N + P
	R = Q ^ base.I64_rotl(P, int64(17))
	S = N ^ base.I64_rotl(L, int64(16))
	T = 32
	U = S + base.I64_rotl(O, T)
	V = base.I64_rotl(S, int64(21)) ^ U
	W = base.I64_rotl(Q, T)
	X = U ^ K
	n = l + 8
	if uint32(n) < uint32(v) {
		l = n
		r = R
		H = W
		I = V
		J = X
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	j = n
c:
	w = 4
	if uint32(w) <= uint32(i) {
		goto e
	}
	c = 0
	s = 0
f:
	if uint32(i) <= uint32(c|1) {
		k = c
		t = s
		goto g
	}
	an = int64(*(*uint16)(unsafe.Add(a, uint32(l1+j+c))))
	k = c | 2
	t = an<<(uint(base.I64_extend_i32_u(c<<3))%64) | s
g:
	if uint32(i) <= uint32(k) {
		Y = t
		goto h
	}
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(l1+(k+j)))))
	Y = ao<<(uint(base.I64_extend_i32_u(k<<3))%64) | t
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = i
	return
a:
	d = 8 - f
	aa = base.B2i32(uint32(l2) < uint32(d))
	if uint32(l2) < uint32(d) {
		goto i
	}
	g = d
j:
	if 4 <= uint32(g) {
		goto k
	}
	b = 0
	o = 0
l:
	if uint32(g) <= uint32(b|1) {
		h = b
		p = o
		goto m
	}
	ac = int64(*(*uint16)(unsafe.Add(a, uint32(l1+b))))
	h = b | 2
	p = ac<<(uint(base.I64_extend_i32_u(b<<3))%64) | o
m:
	if uint32(g) <= uint32(h) {
		x = p
		goto n
	}
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	x = ad<<(uint(base.I64_extend_i32_u(h<<3))%64) | p
n:
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	q = ae | x<<(uint(base.I64_extend_i32_u(f<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = q
	if uint32(l2) < uint32(d) {
		goto o
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	y = ag ^ q
	z = af + y
	A = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int64)(unsafe.Add(a, uint32(l0)))
	B = A + ah
	C = base.I64_rotl(A, int64(13)) ^ B
	D = z + C
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D ^ base.I64_rotl(C, int64(17))
	E = 32
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_rotl(D, E)
	F = z ^ base.I64_rotl(y, int64(16))
	G = F + base.I64_rotl(B, E)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = base.I64_rotl(F, int64(21)) ^ G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G ^ q
	e = d
	goto b
k:
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	b = 4
	o = ab
	goto l
i:
	g = l2
	goto j
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = f + l2
	return
e:
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l1+j))))
	c = w
	s = am
	goto f
}
func Fn11533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var y, b, z, q, A, B, d, j, C, D, e, f, r, s, E, k int32
	var l, n, g, o, F, p, t, u, v, w, h, i, G, c, H int32
	var x int64
	y = m.G0
	b = y - 64
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(q) <= uint32(l4) {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = int32(*(*int8)(unsafe.Add(a, uint32(A+l4))))
	if B <= -65 {
		goto c
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 64
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	x = 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4630))<<(uint(x)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4956))<<(uint(x)%64) | base.I64_extend_i32_u(b+36)
	G = m.G0
	c = G - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16778523
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
e:
	Fn8672(m, 19631636, 43, 19767404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	k = e + 1
	l = l2
	n = l3
	g = l4
	o = e
m:
	if uint32(d) <= uint32(g) {
		goto n
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(j+g))))
	if -65 < F {
		h = l
		i = n
		goto a
	}
o:
	if k == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	p = o + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	if o == s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	Fn11534(m, b+48, l5, l6, b+8)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if u == 2 {
		goto p
	}
	if u != 1 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = k + 1
	l = t
	n = v
	g = v
	o = p
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
j:
	if l4 == q {
		goto k
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(d) < uint32(f) {
		goto q
	}
	r = f + 1
	if uint32(r) < uint32(e) {
		goto r
	}
	s = r
s:
	goto l
q:
	if uint32(l4) < uint32(d) {
		goto t
	}
	if l4 != d {
		goto g
	}
	h = l2
	i = l3
	goto a
r:
	s = e
	goto s
g:
	if e == -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 1
	goto d
t:
	E = int32(*(*int8)(unsafe.Add(a, uint32(j+l4))))
	if -65 < E {
		h = l2
		i = l3
		goto a
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	w = 2
	goto h
f:
	w = 0
	goto h
n:
	if g == d {
		h = l
		i = n
		goto a
	}
	goto o
	goto f
}
func Fn11601(m *base.Module, l0 int32) {
	a := m.M
	var c, L, f, q, r, h, s, t, N, O, i, P, Q, R, S, T int32
	var d, j, u, U, V, W, X, b, k, v, w, Y, l, x, y, Z int32
	var aa, n, z, ab, ac, ad, A, ae, B, C, e, o, D, af, E, ag int32
	var F, g, G, H, p, I, J, ah, K, ai int32
	Fn11653(m, l0)
	a = m.M
	c = l0 + 4
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch L {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if r == 0 {
		goto r
	}
	h = q
	s = r
s:
	Fn11601(m, h)
	a = m.M
	t = s + -1
	if t != 0 {
		h = h + 8
		s = t
		goto s
	}
r:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if N != 0 {
		Fn12726(m, q)
		a = m.M
	}
	Fn12726(m, f)
	a = m.M
	return
b:
	Fn12726(m, d)
	a = m.M
	return
e:
	ai = *(*int32)(unsafe.Add(a, uint32(d+K)))
	Fn12726(m, ai)
	a = m.M
	goto b
q:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if H == 0 {
		goto t
	}
	p = G
	I = H
u:
	Fn11601(m, p)
	a = m.M
	J = I + -1
	if J != 0 {
		p = p + 8
		I = J
		goto u
	}
t:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah != 0 {
		Fn12726(m, G)
		a = m.M
	}
	Fn12726(m, g)
	a = m.M
	return
p:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o < 0 {
		goto v
	}
	D = 1
w:
	switch D {
	case 0:
		goto c
	case 1:
		goto x
	default:
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if af == 0 {
		goto c
	}
	E = 8
y:
	ag = *(*int32)(unsafe.Add(a, uint32(e+E)))
	Fn12726(m, ag)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Fn11601(m, F)
	a = m.M
	Fn12726(m, F)
	a = m.M
	Fn12726(m, e)
	a = m.M
	return
o:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+36))
	Fn11601(m, C)
	a = m.M
	Fn12726(m, C)
	a = m.M
	Fn12726(m, B)
	a = m.M
	return
n:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11657(m, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == -1 {
		goto z
	}
	if 1114111 < uint32(k) {
		goto A
	}
	v = 2
B:
	switch v {
	case 0, 1, 2, 3, 5:
		goto a
	case 4:
		goto C
	case 6:
		goto D
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w == 0 {
		goto E
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = Y
	x = w
F:
	Fn11655(m, l)
	a = m.M
	y = x + -1
	if y != 0 {
		l = l + 88
		x = y
		goto F
	}
E:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Z == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12725(m, aa)
	a = m.M
	Fn12725(m, b)
	a = m.M
d:
	return
m:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12726(m, X)
	a = m.M
	return
l:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j < 0 {
		goto G
	}
	u = 2
H:
	switch u {
	case 0:
		goto b
	case 1:
		goto I
	default:
	}
	if j != 0 {
		U = *(*int32)(unsafe.Add(a, uint32(d)+4))
		Fn12726(m, U)
		a = m.M
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if V == 0 {
		goto b
	}
	K = 16
	goto e
k:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12726(m, T)
	a = m.M
	return
j:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12726(m, S)
	a = m.M
	return
i:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12726(m, R)
	a = m.M
	return
h:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if P != 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(i+4)))
		Fn12726(m, Q)
		a = m.M
	}
	Fn12726(m, i)
	a = m.M
	return
g:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12726(m, O)
	a = m.M
	return
I:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if W == 0 {
		goto b
	}
	K = 8
	goto e
G:
	u = j ^ -2147483648
	goto H
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b+4+A)))
	Fn12725(m, ae)
	a = m.M
	Fn12725(m, b)
	a = m.M
	goto d
a:
	Fn12725(m, b)
	a = m.M
	goto d
z:
	Fn11658(m, b+4)
	a = m.M
	Fn11658(m, b+8)
	a = m.M
	goto a
D:
	Fn11654(m, b+4)
	a = m.M
	Fn12725(m, b)
	a = m.M
	goto d
C:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n < 0 {
		goto J
	}
	z = 2
K:
	switch z {
	case 0:
		goto a
	case 1:
		goto L
	default:
	}
	if n == 0 {
		goto M
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12725(m, ab)
	a = m.M
M:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ac == 0 {
		goto a
	}
	A = 16
	goto f
A:
	v = k + -1114112
	goto B
L:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad == 0 {
		goto a
	}
	A = 8
	goto f
J:
	z = n ^ -2147483648
	goto K
x:
	if o == 0 {
		goto c
	}
	E = 4
	goto y
v:
	D = o ^ -2147483648
	goto w
}
func Fn11667(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, z, A, B, aa, ab, l, ac, ad, c, n, C, ae, D, o int32
	var af, ag, ah, ai, aj, E, F, ak, al, am, an, p, ao, i, ap, d int32
	var q, G, aq, H, r, ar, as, at, au, av, j, aw, s, t, ax, k int32
	var ay, e, u, I, az, J, v, aA, aB, aC, aD, w, aE, x, aF, K int32
	var L, N, aG, f, O, P, Q, R, aH, g, S, T, U, V, aI, h int32
	var W int32
	var aJ, aK, X, aL, Y, y, aM, aN int64
	_, _, _ = al, am, aw
	Z = m.G0
	b = Z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	if l1 != z {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	if l1 != A {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	if l1 != B {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	l = 0
h:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != ac {
		goto a
	}
	ad = m.G0
	c = ad - 16
	m.G0 = c
	n = 4
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = C << 1
	if uint32(n) < uint32(D) {
		goto i
	}
	o = n
j:
	Fn11529(m, c+n, C, ae, o, 4, 8)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af != 1 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, ag, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	T = 0
	U = 12
	V = 16
	aI = m.G0
	h = aI - V
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b + V
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + U
	W = 19630168
	Fn9160(m, T, h+8, W, h+U, W, T, l0, 19772172)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	P = 0
	Q = 12
	R = 16
	aH = m.G0
	g = aH - R
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b + R
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + Q
	S = 19630168
	Fn9160(m, P, g+8, S, g+Q, S, P, l0, 19772156)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = 0
	L = 8
	N = 16
	aG = m.G0
	f = aG - N
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b + N
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + L
	O = 19630168
	Fn9160(m, K, f+L, O, f+12, O, K, l0, 19772140)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+l1<<3+-4)))
	l = ab
	goto h
a:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = aj + l1<<3
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	F = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1 + F
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if ak != F {
		goto m
	}
	al = 0
	aJ = *(*int64)(unsafe.Add(a, _consts[113]))
	aK = *(*int64)(unsafe.Add(a, _consts[114]))
	Y = aJ
	y = aK
n:
	*(*int64)(unsafe.Add(a, _consts[114])) = y + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != ao {
		goto b
	}
	i = l0 + 12
	ap = m.G0
	d = ap - 16
	m.G0 = d
	q = 4
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	H = G << 1
	if uint32(q) < uint32(H) {
		goto o
	}
	r = q
p:
	Fn11529(m, d+q, G, aq, r, 8, 32)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ar != 1 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, as, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	goto a
i:
	o = D
	goto j
k:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ai
	m.G0 = c + 16
	goto r
m:
	Fn10624(m, b+16)
	a = m.M
	am = 0
	an = 1
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(an)
	X = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[113])) = X
	aL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	Y = X
	y = aL
	goto n
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p + 1
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = av + p<<5
	aw = 0
	aM = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(j))) = aM
	aN = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = y
	s = Fn12723(m, 8)
	a = m.M
	if s == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t != ax {
		goto c
	}
	k = l0 + 24
	ay = m.G0
	e = ay - 16
	m.G0 = e
	u = 4
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	az = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = I << 1
	if uint32(u) < uint32(J) {
		goto s
	}
	v = u
t:
	Fn11529(m, e+u, I, az, v, 4, 12)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aA != 1 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, aB, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	goto b
o:
	r = H
	goto p
q:
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = au
	m.G0 = d + 16
	goto v
c:
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = t + w
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = aE + t*12
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aF + 8
	m.G0 = b + 32
	return
s:
	v = J
	goto t
u:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aD
	m.G0 = e + 16
	goto c
}
func Fn11694(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, b, aq, ar, as, at, au, av, c, d, aw, o, f, g, ax, y int32
	var ay, p, z, A, B, C, D, E, F, G, h, i, az, H, aA, q int32
	var I, J, K, L, N, O, P, Q, e, aB, r, j, k, aC, R, aD int32
	var s, S, T, U, V, W, X, Y, Z, l, n, aE, aa, aF, t, ab int32
	var ac, ad, ae, af, ag, ah, ai, aG, aH, u, aj int32
	var aI, aJ, ak, aK, al, v, am, an, ao, aL, aM, aN, w, x, aO, aP int64
	var aQ, aR, aS, aT int64
	_, _ = ar, as
	ap = m.G0
	b = ap - 304
	m.G0 = b
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if aq != 1 {
		Fn10624(m, b)
		a = m.M
		as = 0
		at = 1
		*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(at)
		ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, _consts[113])) = ak
		aK = *(*int64)(unsafe.Add(a, uint32(b)))
		al = ak
		v = aK
	} else {
		ar = 0
		aI = *(*int64)(unsafe.Add(a, _consts[113]))
		aJ = *(*int64)(unsafe.Add(a, _consts[114]))
		al = aI
		v = aJ
	}
	au = 0
	*(*int64)(unsafe.Add(a, _consts[114])) = v + 1
	av = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	c = *(*int32)(unsafe.Add(a, uint32(av)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = au
	d = b + 248
	aw = m.G0
	o = aw - 16
	m.G0 = o
	if c <= -1 {
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(int32(4637))<<32 | base.I64_extend_i32_u(int32(19769232))
		Fn8594(m, 16779088, o+8, 19773004)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)+8))
		if uint32(c) <= uint32(f) {
			G = c
		} else {
			g = c - f
			ax = *(*int32)(unsafe.Add(a, uint32(d)))
			if uint32(g) <= uint32(ax-f) {
				p = f
			} else {
				y = 4
				Fn11525(m, d, f, g, y, y)
				a = m.M
				ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
				p = ay
			}
			z = *(*int32)(unsafe.Add(a, uint32(d)+4))
			A = 2
			B = z + p<<(uint(A)%32)
			if uint32(g) < uint32(A) {
				E = p
				F = B
			} else {
				C = g<<2 + -4
				if C == 0 {
				} else {
					base.MemoryFill(m, B, int32(0), C)
				}
				D = p + g
				E = D + -1
				F = z + D<<2 + -4
			}
			*(*int32)(unsafe.Add(a, uint32(F))) = 0
			G = E + 1
		}
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
		h = *(*int32)(unsafe.Add(a, uint32(d)+20))
		if uint32(c) <= uint32(h) {
			Q = c
		} else {
			i = c - h
			az = *(*int32)(unsafe.Add(a, uint32(d)+12))
			if uint32(i) <= uint32(az-h) {
				q = h
			} else {
				H = 4
				Fn11525(m, b+260, h, i, H, H)
				a = m.M
				aA = *(*int32)(unsafe.Add(a, uint32(d)+20))
				q = aA
			}
			I = *(*int32)(unsafe.Add(a, uint32(d)+16))
			J = 2
			K = I + q<<(uint(J)%32)
			if uint32(i) < uint32(J) {
				O = K
				P = q
			} else {
				L = i<<2 + -4
				if L == 0 {
				} else {
					base.MemoryFill(m, K, int32(0), L)
				}
				N = q + i
				O = I + N<<2 + -4
				P = N + -1
			}
			*(*int32)(unsafe.Add(a, uint32(O))) = 0
			Q = P + 1
		}
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = Q
		m.G0 = o + 16
		*(*int64)(unsafe.Add(a, uint32(b)+292)) = 4
		*(*int64)(unsafe.Add(a, uint32(b)+284)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+276)) = 17179869184
		*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
		e = b + 276
		aB = m.G0
		r = aB - 16
		m.G0 = r
		if c <= -1 {
			*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(int32(4637))<<32 | base.I64_extend_i32_u(int32(19769232))
			Fn8594(m, 16779088, r+8, 19773004)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
			j = *(*int32)(unsafe.Add(a, uint32(e)+8))
			if uint32(c) <= uint32(j) {
				Z = c
			} else {
				k = c - j
				aC = *(*int32)(unsafe.Add(a, uint32(e)))
				if uint32(k) <= uint32(aC-j) {
					s = j
				} else {
					R = 4
					Fn11525(m, e, j, k, R, R)
					a = m.M
					aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
					s = aD
				}
				S = *(*int32)(unsafe.Add(a, uint32(e)+4))
				T = 2
				U = S + s<<(uint(T)%32)
				if uint32(k) < uint32(T) {
					X = s
					Y = U
				} else {
					V = k<<2 + -4
					if V == 0 {
					} else {
						base.MemoryFill(m, U, int32(0), V)
					}
					W = s + k
					X = W + -1
					Y = S + W<<2 + -4
				}
				*(*int32)(unsafe.Add(a, uint32(Y))) = 0
				Z = X + 1
			}
			*(*int32)(unsafe.Add(a, uint32(e)+8)) = Z
			l = *(*int32)(unsafe.Add(a, uint32(e)+20))
			if uint32(c) <= uint32(l) {
				ai = c
			} else {
				n = c - l
				aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
				if uint32(n) <= uint32(aE-l) {
					t = l
				} else {
					aa = 4
					Fn11525(m, b+288, l, n, aa, aa)
					a = m.M
					aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
					t = aF
				}
				ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
				ac = 2
				ad = ab + t<<(uint(ac)%32)
				if uint32(n) < uint32(ac) {
					ag = ad
					ah = t
				} else {
					ae = n<<2 + -4
					if ae == 0 {
					} else {
						base.MemoryFill(m, ad, int32(0), ae)
					}
					af = t + n
					ag = ab + af<<2 + -4
					ah = af + -1
				}
				*(*int32)(unsafe.Add(a, uint32(ag))) = 0
				ai = ah + 1
			}
			*(*int32)(unsafe.Add(a, uint32(e)+20)) = ai
			m.G0 = r + 16
			aG = *(*int32)(unsafe.Add(a, uint32(b)+272))
			*(*int32)(unsafe.Add(a, uint32(b)+216)) = aG
			am = *(*int64)(unsafe.Add(a, uint32(b)+264))
			*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
			an = *(*int64)(unsafe.Add(a, uint32(b)+256))
			*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
			ao = *(*int64)(unsafe.Add(a, uint32(b)+248))
			*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
			aL = *(*int64)(unsafe.Add(a, uint32(b)+276))
			*(*int64)(unsafe.Add(a, uint32(b)+220)) = aL
			aM = *(*int64)(unsafe.Add(a, uint32(b)+284))
			*(*int64)(unsafe.Add(a, uint32(b)+228)) = aM
			aN = *(*int64)(unsafe.Add(a, uint32(b)+292))
			*(*int64)(unsafe.Add(a, uint32(b)+236)) = aN
			aH = *(*int32)(unsafe.Add(a, uint32(b)+300))
			*(*int32)(unsafe.Add(a, uint32(b)+244)) = aH
			w = 17179869184
			*(*int64)(unsafe.Add(a, uint32(b)+140)) = w
			*(*int64)(unsafe.Add(a, uint32(b)+132)) = 4
			x = 0
			*(*int64)(unsafe.Add(a, uint32(b)+124)) = x
			*(*int64)(unsafe.Add(a, uint32(b)+116)) = w
			u = 0
			*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
			aO = *(*int64)(unsafe.Add(a, _consts[116]))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
			aP = *(*int64)(unsafe.Add(a, _consts[115]))
			*(*int64)(unsafe.Add(a, uint32(b))) = aP
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
			aQ = *(*int64)(unsafe.Add(a, uint32(b)+240))
			*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
			aR = *(*int64)(unsafe.Add(a, uint32(b)+232))
			*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
			aS = *(*int64)(unsafe.Add(a, uint32(b)+224))
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
			aT = *(*int64)(unsafe.Add(a, uint32(b)+216))
			*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
			*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
			*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
			*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
			*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
			*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
			*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
			*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
			*(*int32)(unsafe.Add(a, uint32(b)+192)) = l1
			*(*int32)(unsafe.Add(a, uint32(b)+196)) = b
			aj = 192
			Fn11552(m, b+aj)
			a = m.M
			base.MemoryCopy(m, l0, b, aj)
			m.G0 = b + 304
			return
		}
	}
}
func Fn11755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, b, e, u, f, v, w, x, d, k, g, l, n, y, o, p int32
	var q, z, A, h, i, B, C, r, D, E, F, c int32
	var j, s int64
	t = m.G0
	b = t - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l1, 19775635, 15)
	a = m.M
	if u == 0 {
		goto d
	}
	c = 1
a:
	m.G0 = b + 48
	return c
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if f == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	j = 32
	w = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	d = 0
	k = f * 20
	g = v
e:
	if f == d {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if w == d {
		goto g
	}
	l = 32
h:
	if x == d {
		goto i
	}
	n = l
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4973))<<(uint(j)%64) | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4637))<<(uint(j)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4748))<<(uint(j)%64) | base.I64_extend_i32_u(b+40)
	y = Fn8682(m, l1, l2, 19775675, b+16)
	a = m.M
	if y == 0 {
		goto k
	}
	c = 1
	goto a
c:
	D = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l1, 19775650, 1)
	a = m.M
	if D == 0 {
		goto l
	}
	c = 1
	goto a
f:
	Fn8672(m, 19631636, 43, 19768580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if uint32(p) <= 1 {
		goto c
	}
	q = 1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l1, 19775650, q)
	a = m.M
	if z != 0 {
		c = q
		goto a
	}
	s = base.I64_extend_i32_u(int32(4637)) << 32
	A = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	h = A
	i = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+40)
	C = Fn8682(m, l1, l2, 19775653, b+16)
	a = m.M
	if C != 0 {
		goto n
	}
	r = i + 1
	if p == r {
		goto c
	}
	h = h + 4
	i = r
	goto m
g:
	l = 62
	goto h
i:
	n = 94
	goto j
k:
	o = k + -20
	if o != 0 {
		d = d + 1
		k = o
		g = g + 20
		goto e
	}
	goto b
n:
	c = 1
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4974))<<32 | base.I64_extend_i32_u(l0)
	E = Fn8682(m, l1, l2, 17063369, b+16)
	a = m.M
	if E != 0 {
		c = 1
		goto a
	}
	F = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l1, 19775651, 2)
	a = m.M
	c = F
	goto a
}
func Fn11797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, e, h, i, s, t, u, j, v, k, w, x, y, z, l int32
	var A, B, C, D, E, F, c, f, n, o, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, d, p, g, T, U, V, W, q int32
	var X, Y, Z, aa int64
	r = m.G0
	b = r - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, 20106744, i)
	a = m.M
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
		if j != 0 {
			c = i
		} else {
			v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if v&128 == 0 {
				F = Fn11798(m, b+12, l1)
				a = m.M
				c = F
			} else {
				k = 1
				w = *(*int32)(unsafe.Add(a, uint32(l1)))
				x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19775650, k)
				a = m.M
				if z != 0 {
					c = k
				} else {
					X = *(*int64)(unsafe.Add(a, uint32(l1)))
					l = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(l)
					*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
					*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
					Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
					*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
					A = Fn11798(m, b+12, b+32)
					a = m.M
					if A != 0 {
						c = l
					} else {
						B = *(*int32)(unsafe.Add(a, uint32(b)+32))
						C = *(*int32)(unsafe.Add(a, uint32(b)+36))
						D = *(*int32)(unsafe.Add(a, uint32(C)+12))
						E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19630309, 2)
						a = m.M
						c = E
					}
				}
			}
		}
		if e == 1 {
			g = c
		} else {
			f = h + 4
			n = e<<2 + -4
			o = c
			for {
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
				if o&1 == 0 {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if G&128 == 0 {
						J = *(*int32)(unsafe.Add(a, uint32(l1)))
						K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						L = *(*int32)(unsafe.Add(a, uint32(K)+12))
						N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 19774836, 2)
						a = m.M
						if N != 0 {
							d = 1
						} else {
							O = Fn11798(m, b+12, l1)
							a = m.M
							d = O
						}
					} else {
						Z = *(*int64)(unsafe.Add(a, uint32(l1)))
						H = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(H)
						*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
						*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
						aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
						*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
						*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
						I = Fn11798(m, b+12, b+32)
						a = m.M
						if I == 0 {
							P = *(*int32)(unsafe.Add(a, uint32(b)+32))
							Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
							R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
							S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19630309, 2)
							a = m.M
							d = S
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				p = n + -4
				if p != 0 {
					f = f + 4
					n = p
					o = d
					continue
				}
				break
				break
			}
			g = d
		}
	} else {
		g = j
	}
	if g != 0 {
		q = 1
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(l1)))
		U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		V = *(*int32)(unsafe.Add(a, uint32(U)+12))
		W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 20106745, 1)
		a = m.M
		q = W
	}
	m.G0 = b + 48
	return q
}
func Fn11856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bc, b, p, al, bd, be, bf, am, bg, an, ao, ap, bh, bi, aq, ar int32
	var n, bj, c, q, as, i, at, au, av, bk, r, s, aw, bl, t, ax int32
	var bm, bn, u, v, ay, bo, w, az, bp, bq, x, y, aA, br, z, aB int32
	var bs, A, bt, bu, bv, bw, bx, d, B, aC, j, aD, aE, aF, by, C int32
	var D, aG, bz, E, aH, bA, bB, F, G, aI, bC, H, aJ, bD, bE, I int32
	var J, aK, bF, K, aL, bG, L, g, N, aM, aN, aO, bH, bI, aP, o int32
	var bJ, e, O, aQ, k, aR, aS, aT, bK, P, Q, aU, bL, R, aV, bM int32
	var bN, S, T, aW, bO, U, aX, bP, bQ, V, W, aY, bR, X, aZ, bS int32
	var Y, bT, bU, bV, bW, bX, f, Z, a0, l, a1, a2, a3, bY, aa, ab int32
	var a4, bZ, ac, a5, b0, b1, ad, ae, a6, b2, af, a7, b3, b4, ag, ah int32
	var a8, b5, ai, a9, b6, aj, b7, b8, b9, ca, h, ba, ak, cb, cc, cd int32
	var ce, bb int32
	var cf, cg, ch int64
	bc = m.G0
	b = bc - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	al = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+12))
	am = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, bd, 20106744, 1)
	a = m.M
	if p != 0 {
		goto h
	}
	ak = am
c:
	if ak != 0 {
		bb = 1
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	ce = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, cb, 20106745, 1)
	a = m.M
	bb = ce
i:
	m.G0 = b + 48
	return bb
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	if am != 0 {
		g = 1
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bg&128 == 0 {
		goto j
	}
	an = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, ao, 19775650, an)
	a = m.M
	if bi != 0 {
		g = an
		goto a
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	ar = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + ar
	n = b + 32
	bj = m.G0
	c = bj - ar
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(b+12)))
	as = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if as&33554432 != 0 {
		goto k
	}
	if as&67108864 != 0 {
		goto l
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32(i) < 10 {
		r = 3
		s = i
		goto m
	}
	at = 1
	au = 100
	av = base.I32_div_u_s(i, au)
	bk = int32(*(*uint16)(unsafe.Add(a, uint32((i-av*au)&255<<(uint(at)%32))+uint32(_consts[79]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bk)
	r = at
	s = av
m:
	if i == 0 {
		goto n
	}
	if s == 0 {
		t = r
		goto o
	}
n:
	aw = r + -1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(c+11+aw))) = uint8(bl)
	t = aw
o:
	ax = 1
	bm = Fn9165(m, n, ax, ax, 0, c+11+t, t^3)
	a = m.M
	A = bm
d:
	m.G0 = c + 16
	if A != 0 {
		g = aq
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, bt, 19630309, 2)
	a = m.M
	g = bw
a:
	if p == 1 {
		ak = g
		goto c
	}
	N = al + 1
	aM = p + -1
	aN = g
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	aO = 1
	if aN&aO != 0 {
		h = aO
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bH&128 == 0 {
		goto q
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(bI)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	aP = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + aP
	o = b + 32
	bJ = m.G0
	e = bJ - aP
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aQ&33554432 != 0 {
		goto r
	}
	if aQ&67108864 != 0 {
		goto s
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32(k) < 10 {
		P = 3
		Q = k
		goto t
	}
	aR = 1
	aS = 100
	aT = base.I32_div_u_s(k, aS)
	bK = int32(*(*uint16)(unsafe.Add(a, uint32((k-aT*aS)&255<<(uint(aR)%32))+uint32(_consts[79]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(bK)
	P = aR
	Q = aT
t:
	if k == 0 {
		goto u
	}
	if Q == 0 {
		R = P
		goto v
	}
u:
	aU = P + -1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(e+11+aU))) = uint8(bL)
	R = aU
v:
	aV = 1
	bM = Fn9165(m, o, aV, aV, 0, e+11+R, R^3)
	a = m.M
	Y = bM
e:
	m.G0 = e + 16
	if Y == 0 {
		goto w
	}
	h = 1
b:
	ba = aM + -1
	if ba != 0 {
		N = N + 1
		aM = ba
		aN = h
		goto p
	}
	ak = h
	goto c
j:
	bx = m.G0
	d = bx - 16
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC&33554432 != 0 {
		goto x
	}
	if aC&67108864 != 0 {
		goto y
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if uint32(j) < 10 {
		C = 3
		D = j
		goto z
	}
	aD = 1
	aE = 100
	aF = base.I32_div_u_s(j, aE)
	by = int32(*(*uint16)(unsafe.Add(a, uint32((j-aF*aE)&255<<(uint(aD)%32))+uint32(_consts[79]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(by)
	C = aD
	D = aF
z:
	if j == 0 {
		goto A
	}
	if D == 0 {
		E = C
		goto B
	}
A:
	aG = C + -1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(d+11+aG))) = uint8(bz)
	E = aG
B:
	aH = 1
	bA = Fn9165(m, l1, aH, aH, 0, d+11+E, E^3)
	a = m.M
	L = bA
f:
	m.G0 = d + 16
	g = L
	goto a
l:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	x = 3
	y = bq
C:
	aA = 15
	br = int32(*(*uint8)(unsafe.Add(a, uint32(y&aA)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(c+14+x+-2))) = uint8(br)
	z = x + -1
	aB = int32(uint32(y)>>4) & aA
	if aB != 0 {
		x = z
		y = aB
		goto C
	}
	bs = Fn9165(m, n, 1, 20106596, 2, c+14+z+-1, 3-z)
	a = m.M
	A = bs
	goto d
k:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	u = 3
	v = bn
D:
	ay = 15
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(v&ay)+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(a, uint32(c+9+u+-2))) = uint8(bo)
	w = u + -1
	az = int32(uint32(v)>>4) & ay
	if az != 0 {
		u = w
		v = az
		goto D
	}
	bp = Fn9165(m, n, 1, 20106596, 2, c+9+w+-1, 3-w)
	a = m.M
	A = bp
	goto d
y:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	I = 3
	J = bE
E:
	aK = 15
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(J&aK)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+I+-2))) = uint8(bF)
	K = I + -1
	aL = int32(uint32(J)>>4) & aK
	if aL != 0 {
		I = K
		J = aL
		goto E
	}
	bG = Fn9165(m, l1, 1, 20106596, 2, d+14+K+-1, 3-K)
	a = m.M
	L = bG
	goto f
x:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	F = 3
	G = bB
F:
	aI = 15
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(G&aI)+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+F+-2))) = uint8(bC)
	H = F + -1
	aJ = int32(uint32(G)>>4) & aI
	if aJ != 0 {
		F = H
		G = aJ
		goto F
	}
	bD = Fn9165(m, l1, 1, 20106596, 2, d+9+H+-1, 3-H)
	a = m.M
	L = bD
	goto f
w:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	ca = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, b7, 19630309, 2)
	a = m.M
	h = ca
	goto b
q:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	bW = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, bT, 19774836, 2)
	a = m.M
	if bW != 0 {
		h = 1
		goto b
	}
	bX = m.G0
	f = bX - 16
	m.G0 = f
	Z = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a0&33554432 != 0 {
		goto G
	}
	if a0&67108864 != 0 {
		goto H
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32(l) < 10 {
		aa = 3
		ab = l
		goto I
	}
	a1 = 1
	a2 = 100
	a3 = base.I32_div_u_s(l, a2)
	bY = int32(*(*uint16)(unsafe.Add(a, uint32((l-a3*a2)&255<<(uint(a1)%32))+uint32(_consts[79]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(bY)
	aa = a1
	ab = a3
I:
	if l == 0 {
		goto J
	}
	if ab == 0 {
		ac = aa
		goto K
	}
J:
	a4 = aa + -1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(f+11+a4))) = uint8(bZ)
	ac = a4
K:
	a5 = 1
	b0 = Fn9165(m, l1, a5, a5, 0, f+11+ac, ac^3)
	a = m.M
	aj = b0
g:
	m.G0 = f + 16
	h = aj
	goto b
s:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	V = 3
	W = bQ
L:
	aY = 15
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(W&aY)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(e+14+V+-2))) = uint8(bR)
	X = V + -1
	aZ = int32(uint32(W)>>4) & aY
	if aZ != 0 {
		V = X
		W = aZ
		goto L
	}
	bS = Fn9165(m, o, 1, 20106596, 2, e+14+X+-1, 3-X)
	a = m.M
	Y = bS
	goto e
r:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	S = 3
	T = bN
M:
	aW = 15
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(T&aW)+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(a, uint32(e+9+S+-2))) = uint8(bO)
	U = S + -1
	aX = int32(uint32(T)>>4) & aW
	if aX != 0 {
		S = U
		T = aX
		goto M
	}
	bP = Fn9165(m, o, 1, 20106596, 2, e+9+U+-1, 3-U)
	a = m.M
	Y = bP
	goto e
H:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ag = 3
	ah = b4
N:
	a8 = 15
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ah&a8)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(f+14+ag+-2))) = uint8(b5)
	ai = ag + -1
	a9 = int32(uint32(ah)>>4) & a8
	if a9 != 0 {
		ag = ai
		ah = a9
		goto N
	}
	b6 = Fn9165(m, l1, 1, 20106596, 2, f+14+ai+-1, 3-ai)
	a = m.M
	aj = b6
	goto g
G:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ad = 3
	ae = b1
O:
	a6 = 15
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ae&a6)+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(a, uint32(f+9+ad+-2))) = uint8(b2)
	af = ad + -1
	a7 = int32(uint32(ae)>>4) & a6
	if a7 != 0 {
		ad = af
		ae = a7
		goto O
	}
	b3 = Fn9165(m, l1, 1, 20106596, 2, f+9+af+-1, 3-af)
	a = m.M
	aj = b3
	goto g
}
func Fn11858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, q, b, g, r, i, s, t, u, v, w, j, c, x, e, y int32
	var k, l, n, z, A, B, C, D, E, F, G, H, I, J, K, o int32
	var L, N, O, P, f, p, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, d int32
	var ag, ah int64
	h = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 6
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, 19776859, i)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	v = Fn8678(m, b+8, 19776865, i, g+56, 4998)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if w == h {
		goto b
	}
	d = 1
a:
	m.G0 = b + 48
	return d
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if x&128 != 0 {
		goto c
	}
	e = 1
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	k = j & e
	if k != 0 {
		goto d
	}
	l = 19630303
e:
	if k != 0 {
		goto f
	}
	n = 3
g:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, l, n)
	a = m.M
	if B != 0 {
		d = e
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 19775708, 8)
	a = m.M
	if F != 0 {
		d = e
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, 19776222, 2)
	a = m.M
	if J != 0 {
		d = e
		goto a
	}
	K = Fn11081(m, g, c)
	a = m.M
	if K != 0 {
		d = e
		goto a
	}
h:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if X&128 != 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, 19630533, 2)
	a = m.M
	d = ab
	goto a
c:
	o = 1
	if j&o != 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, 19630306, 3)
	a = m.M
	if P != 0 {
		d = o
		goto a
	}
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	ag = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	p = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	Q = Fn9216(m, p, 19775708, 8)
	a = m.M
	if Q != 0 {
		d = f
		goto a
	}
	R = Fn9216(m, b+16, 19776222, 2)
	a = m.M
	if R != 0 {
		d = f
		goto a
	}
	S = Fn11081(m, g, b+32)
	a = m.M
	if S != 0 {
		d = f
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 19630309, 2)
	a = m.M
	if W == 0 {
		goto h
	}
	d = 1
	goto a
d:
	l = 19774836
	goto e
f:
	n = 2
	goto g
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, 19774971, 1)
	a = m.M
	d = af
	goto a
}
func Fn11864(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, g, d, v, e, o, h, w, x, j, y, z, A, B, C int32
	var D, k, E, F, G, H, I, p, q, J, f, r, i, K, L, l int32
	var N, O, P, Q, R, S, n, T, U, V, W, X, s, t, Y, c int32
	var Z, aa int64
	u = m.G0
	b = u - 32
	m.G0 = b
	g = l0 + 4
	d = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v != d {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(o)+12))
	w = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, 19776111, 5)
	a = m.M
	if w != 0 {
		c = d
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if x&128 != 0 {
		goto c
	}
	j = 1
	y = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, 19630311, j)
	a = m.M
	if y != 0 {
		c = j
		goto a
	}
	z = Fn11083(m, g, l1)
	a = m.M
	if z != 0 {
		c = j
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	p = A
	q = C
d:
	J = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, p, 19775928, 1)
	a = m.M
	c = J
a:
	m.G0 = b + 32
	return c
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(r)+12))
	K = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, 19776103, 8)
	a = m.M
	if K != 0 {
		c = d
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if L&128 != 0 {
		goto e
	}
	l = 1
	N = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630311, l)
	a = m.M
	if N != 0 {
		c = l
		goto a
	}
	O = Fn11083(m, g, l1)
	a = m.M
	if O != 0 {
		c = l
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	s = P
	t = R
f:
	Y = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, s, 19775928, 1)
	a = m.M
	c = Y
	goto a
c:
	D = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, 19630312, 2)
	a = m.M
	if D != 0 {
		c = d
		goto a
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	E = Fn11083(m, g, b+16)
	a = m.M
	if E != 0 {
		c = k
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 19630309, 2)
	a = m.M
	if I != 0 {
		c = k
		goto a
	}
	p = e
	q = h
	goto d
e:
	S = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630312, 2)
	a = m.M
	if S != 0 {
		c = d
		goto a
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	T = Fn11083(m, g, b+16)
	a = m.M
	if T != 0 {
		c = n
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, 19630309, 2)
	a = m.M
	if X != 0 {
		c = n
		goto a
	}
	s = f
	t = i
	goto f
}
func Fn11913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, c, u, j, H, g, h, k, I, J, K, L, N, v, d int32
	var O, w, P, x, y, Q, o, p, R, z, A, l, q, r, n, S int32
	var T, U, V, e, s, B, W, C, t, X, Y, Z, aa, ab, i, D int32
	var E, F, ac, f int32
	var ad, ae, af, ag, ah, ai, aj, ak int64
	G = m.G0
	b = G - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(l3) < uint32(u) {
		goto d
	}
	j = u
e:
	if j != 0 {
		goto f
	}
	d = 0
a:
	if uint32(l3) <= uint32(d) {
		goto g
	}
	Fn11918(m, b, l1, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O == -2 {
		goto h
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
i:
	m.G0 = b + 64
	return
f:
	H = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = H + 14
	h = 0
	k = l2
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g+-2))))
	if I != 1 {
		d = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if J != K {
		d = h
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if L != N {
		d = h
		goto a
	}
	v = h + 1
	if j != v {
		g = g + 16
		h = v
		k = k + 2
		goto j
	}
	d = j
	goto a
d:
	j = l3
	goto e
k:
	Fn8594(m, 19771596, 121, 19771656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ac = m.G0
	f = ac - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(f))) = 19771672
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(f)
	Fn8594(m, 16780778, f+8, 19771688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8594(m, 19771720, 87, 19771764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if w == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	x = P + w<<4
	y = x + -4
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if Q == 1 {
		goto k
	}
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(o)
	p = l2 + d<<(uint(o)%32)
	R = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	*(*uint16)(unsafe.Add(a, uint32(x+-3))) = uint16(R)
	z = l3 - d
	if z == o {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = c + 20
	q = A << 4
	r = A
	n = p + 2
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if r != U {
		goto c
	}
	V = m.G0
	e = V - 16
	m.G0 = e
	s = 4
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	W = *(*int32)(unsafe.Add(a, uint32(l)+4))
	C = B << 1
	if uint32(s) < uint32(C) {
		goto n
	}
	t = s
o:
	Fn11529(m, e+s, B, W, t, 4, 16)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if X != 1 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, Y, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto i
c:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i = ab + q
	*(*int64)(unsafe.Add(a, uint32(i))) = 17179869184
	*(*uint8)(unsafe.Add(a, uint32(i+14))) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(i+13))) = uint8(T)
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(i+12))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 0
	E = r + D
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	F = n + 2
	if F != p+z<<1 {
		q = q + 16
		r = E
		n = F
		goto m
	}
	goto b
n:
	t = C
	goto o
p:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aa
	m.G0 = e + 16
	goto c
}
func Fn12202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var at, h, u, j, au, b, N, av, c, O, aw, P, Q, v, R, w int32
	var ax, ay, az, aA, k, r, aB, S, aC, aD, T, aE, x, U, aF, y int32
	var V, aG, z, A, aH, d, W, aI, X, Y, B, Z, C, aJ, aK, aL int32
	var aM, aN, i, l, s, t, aa, aO, e, aP, D, aQ, aR, f, ab, aS int32
	var ac, ad, E, ae, F, aT, aU, aV, aW, aX, af, G, aY, ag, aZ, a0 int32
	var ah, n, a1, a2, a3, a4, a5, a6, ai, H, aj, ak, a7, I, o, al int32
	var J, a8, am, a9, g, an, ba, ao, ap, K, aq, L, bb, bc, bd, be int32
	var ar, bf, bg, as, p, bh, bi, bj, bk, bl, bm, q int32
	_ = aP
	at = m.G0
	h = at - 16
	m.G0 = h
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = u + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if au != b {
		goto d
	}
	N = 1
	av = m.G0
	c = av - 16
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = O << (uint(N) % 32)
	Q = N + b
	if uint32(Q) < uint32(P) {
		goto h
	}
	v = Q
i:
	R = 8
	if uint32(R) < uint32(v) {
		goto j
	}
	w = R
k:
	Fn12193(m, c+4, O, aw, w)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ax != 1 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, ay, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = b + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = 101
	*(*uint8)(unsafe.Add(a, uint32(r+b))) = uint8(aB)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(S) <= uint32(j) {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+j))))
	switch aD + -43 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
m:
	T = 43
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aE == k {
		z = j
		A = T
		goto b
	}
	i = j
	l = r
	s = T
c:
	t = b + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*uint8)(unsafe.Add(a, uint32(l+k))) = uint8(s)
	if uint32(S) <= uint32(i) {
		goto p
	}
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i + aa
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = int32(*(*int8)(unsafe.Add(a, uint32(aO+i))))
	aP = base.B2i32(-1 < e)
	if -1 < e {
		goto q
	}
	D = 2
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(D) <= uint32(aQ-t) {
		af = l
		goto e
	}
	aR = m.G0
	f = aR - 16
	m.G0 = f
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = ab << 1
	ad = D + t
	if uint32(ad) < uint32(ac) {
		goto s
	}
	E = ad
t:
	ae = 8
	if uint32(ae) < uint32(E) {
		goto u
	}
	F = ae
v:
	Fn12193(m, f+4, ab, aS, F)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aT != 1 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, aU, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto d
h:
	v = P
	goto i
j:
	w = v
	goto k
l:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aA
	m.G0 = c + 16
	goto x
b:
	aH = m.G0
	d = aH - 16
	m.G0 = d
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = W << 1
	Y = b + 2
	if uint32(Y) < uint32(X) {
		goto y
	}
	B = Y
z:
	Z = 8
	if uint32(Z) < uint32(B) {
		goto A
	}
	C = Z
B:
	Fn12193(m, d+4, W, aI, C)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aJ != 1 {
		goto C
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, aK, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	y = u + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y
	V = 45
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aG != k {
		i = y
		l = r
		s = V
		goto c
	}
	z = y
	A = V
	goto b
n:
	x = u + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	U = 43
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aF == k {
		z = x
		A = U
		goto b
	}
	i = x
	l = r
	s = U
	goto c
D:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = z
	l = aN
	s = A
	goto c
y:
	B = X
	goto z
A:
	C = B
	goto B
C:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aM
	m.G0 = d + 16
	goto D
a:
	m.G0 = h + 16
	return q
f:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 13
	bg = m.G0
	as = 16
	p = bg - as
	m.G0 = p
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn12196(m, p+8, bh, bi, bj)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bm = Fn12194(m, h+4, bk, bl)
	a = m.M
	m.G0 = p + as
	q = bm
	goto a
E:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(e)
	ai = b + 3
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	if 9 < uint32((e+-48)&255) {
		goto f
	}
	H = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(ak) <= uint32(aj) {
		q = H
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = aj
	o = ai
F:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(a7+I))))
	if 9 < uint32((al+-48)&255) {
		q = H
		goto a
	}
	J = I + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o != a8 {
		goto g
	}
	am = 1
	a9 = m.G0
	g = a9 - 16
	m.G0 = g
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = an << (uint(am) % 32)
	ap = am + o
	if uint32(ap) < uint32(ao) {
		goto G
	}
	K = ap
H:
	aq = 8
	if uint32(aq) < uint32(K) {
		goto I
	}
	L = aq
J:
	Fn12193(m, g+4, an, ba, L)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bb != 1 {
		goto K
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, bc, bd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 5
	a0 = m.G0
	ah = 16
	n = a0 - ah
	m.G0 = n
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn12196(m, n+8, a1, a2, a3)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a6 = Fn12194(m, h+4, a4, a5)
	a = m.M
	m.G0 = n + ah
	q = a6
	goto a
e:
	G = af + t
	if -1 < e {
		goto E
	}
	aY = e & 191
	*(*uint8)(unsafe.Add(a, uint32(G)+1)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b + 4
	ag = 192
	aZ = int32(uint32(e&ag)>>6) | ag
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aZ)
	goto f
q:
	D = aa
	goto r
L:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = aX
	goto e
s:
	E = ac
	goto t
u:
	F = E
	goto v
w:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aW
	m.G0 = f + 16
	goto L
g:
	ar = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ar
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(bf+o))) = uint8(al)
	if ak != J {
		I = J
		o = ar
		goto F
	}
	q = H
	goto a
G:
	K = ao
	goto H
I:
	L = K
	goto J
K:
	be = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = be
	m.G0 = g + 16
	goto g
}
