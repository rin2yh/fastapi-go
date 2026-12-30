//go:build !arm64 && !amd64

package p33

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p32"
	"math"
	"unsafe"
)

func Fn228(m *base.Module, l0 int32) int32 {
	a := m.M
	var bb, g, S, T, o, w, U, V, bc, W, X, Y, Z, bd, aa, ab int32
	var be, bf, bg, ac, bh, bi, ad, p, bj, ae, bk, bl, af, z, ag, bm int32
	var e, h, ah, ai, bn, bo, aj, q, bp, ak, bq, i, al, br, am, bs int32
	var an, bt, ao, bu, bv, ap, bw, A, x, f, B, aq, r, y, ar, as int32
	var bx, at, au, av, aw, by, s, bz, j, bA, bB, bC, bD, ax, ay, az int32
	var C, aA, bE, bF, bG, D, bH, aB, bI, aC, aD, E, F, G, bJ, H int32
	var aE, I, aF, aG, t, aH, bK, bL, bM, bN, bO, bP, bQ, c, k, bR int32
	var aI, bS, aJ, bT, aK, bU, J, aL, bV, bW, bX, K, bY, aM, bZ, aN int32
	var aO, L, N, O, b0, P, aP, Q, aQ, aR, u, aS, b1, b2, b3, b4 int32
	var b5, b6, b7, d, l, b8, aT, b9, aU, ca, aV, cb, cc, cd, aW, b int32
	var aX, aY, ce, aZ, a0, cf, cg, a1, v, ch, a2, ci, n, a3, cj, a4 int32
	var ck, a5, cl, a6, cm, cn, a7, co, R, a8, cp, cq, cr, a9, ba int32
	bb = m.G0
	g = bb - 16
	m.G0 = g
	S = l0 + 88
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	if T == 4000 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if o != 0 {
		goto u
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	aa = 12
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	be = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if ab != be {
		ac = ab
		goto v
	}
	bf = Fn64(m, l0)
	a = m.M
	if bf < 0 {
		goto w
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ac = bg
v:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+ac<<2)))
	ad = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	if ad == 0 {
		goto i
	}
	p = ad
x:
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if bj != 1138 {
		goto y
	}
	ae = 8
	bk = *(*int32)(unsafe.Add(a, uint32(p+ae)))
	*(*int32)(unsafe.Add(a, uint32(l0+ae))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(g+aa))) = bl
	z = 1
j:
	if z == 0 {
		goto z
	}
	ag = l0 + 88
	bm = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bm + -1
k:
	cq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ba = cq
A:
	m.G0 = g + 16
	return ba
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bd, 16891482)
	a = m.M
	goto h
u:
	w = m.G0
	U = *(*int32)(unsafe.Add(a, uint32(o+788)))
	V = 8192
	if uint32(U+V) < uint32(w) {
		Z = 0
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if bc != 0 {
		X = 1
		Y = U
		goto C
	}
	Fn4007(m, o)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(o+788)))
	X = base.B2i32(uint32(w) <= uint32(W+V))
	Y = W
C:
	Z = X & base.B2i32(uint32(Y+-16384) <= uint32(w))
B:
	m.G0 = w
	if Z == 0 {
		goto h
	}
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = a9 + -1
	ba = 0
	goto A
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cr = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	a9 = cr + -1
	goto l
z:
	e = l0 + 8
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = 1138
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+h<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(bo+28)))
	if aj == 0 {
		goto D
	}
	q = aj
E:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if bp == ah {
		goto F
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if ak != 0 {
		q = ak
		goto E
	}
D:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn5197(m, bq, 16)
	a = m.M
	if i != 0 {
		goto G
	}
	A = -1
m:
	if A != 0 {
		goto n
	}
	x = l0 + 88
	f = l0 + 60
	B = h
H:
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aq + 1
	if aq == 4000 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if r != 0 {
		goto I
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	z = -1
	goto j
i:
	z = 0
	goto j
y:
	af = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if af != 0 {
		p = af
		goto x
	}
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aX + -2
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B
	goto k
n:
	a8 = l0 + 88
	cp = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cp + -1
	goto k
F:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = ai
	ap = 8
	bw = *(*int32)(unsafe.Add(a, uint32(l0+ap)))
	*(*int32)(unsafe.Add(a, uint32(q+ap))) = bw
	A = 0
	goto m
G:
	al = 4
	*(*int32)(unsafe.Add(a, uint32(i+al))) = ai
	br = *(*int32)(unsafe.Add(a, uint32(l0+al)))
	am = br + h<<2
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	an = 28
	bt = *(*int32)(unsafe.Add(a, uint32(bs+an)))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bt
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ao = 8
	bu = *(*int32)(unsafe.Add(a, uint32(l0+ao)))
	*(*int32)(unsafe.Add(a, uint32(i+ao))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(bv+an))) = i
	A = 0
	goto m
q:
	s = 0
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if bz != 0 {
		b = s
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	bA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if j != bA {
		goto J
	}
	bB = Fn64(m, l0)
	a = m.M
	if bB < 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if bC != 0 {
		b = s
		goto a
	}
J:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(bD+j<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	az = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	C = Fn228(m, l0)
	a = m.M
	if C == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aA != bE {
		D = aA
		goto K
	}
	bF = Fn64(m, l0)
	a = m.M
	if bF < 0 {
		goto L
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = bG
K:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(bH+D<<2)))
	bI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bI != 33 {
		aC = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	aC = aB
M:
	aD = aC
N:
	if aD == 0 {
		goto c
	}
	E = Fn229(m, l0)
	a = m.M
	if E == 0 {
		goto c
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if G+-1 < F {
		t = F
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = G<<2 + bJ + -4
	aE = G
O:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(aF+-4) < 3 {
		goto P
	}
	if aF != 0 {
		t = I
		goto r
	}
P:
	aG = aE + -1
	if 0 < aG {
		H = H + -4
		aE = aG
		goto O
	}
	t = I
r:
	if t == 0 {
		b = F
		goto a
	}
	aH = 20
	bK = *(*int32)(unsafe.Add(a, uint32(t+aH)))
	bL = *(*int32)(unsafe.Add(a, uint32(t+24)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	if C != 0 {
		goto Q
	}
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bO, 16850579)
	a = m.M
	k = bN
d:
	if k == 0 {
		goto R
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if bR == 0 {
		b = k
		goto a
	}
R:
	aI = 0
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*int32)(unsafe.Add(a, uint32(bS+88)))
	if aJ == aI {
		aK = aI
		goto S
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = bT
S:
	if aK == 0 {
		b = k
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, by, 16891482)
	a = m.M
	goto q
I:
	y = m.G0
	ar = *(*int32)(unsafe.Add(a, uint32(r+788)))
	as = 8192
	if uint32(ar+as) < uint32(y) {
		aw = 0
		goto T
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r+792)))
	if bx != 0 {
		au = 1
		av = ar
		goto U
	}
	Fn4007(m, r)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(r+788)))
	au = base.B2i32(uint32(y) <= uint32(at+as))
	av = at
U:
	aw = au & base.B2i32(uint32(av+-16384) <= uint32(y))
T:
	m.G0 = y
	if aw == 0 {
		goto q
	}
	goto o
a:
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if ce != 0 {
		a9 = aY
		goto l
	}
	if b == 0 {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aZ <= B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	a0 = 1138
	cf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+h<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(cg+28)))
	if a1 == 0 {
		goto V
	}
	v = a1
W:
	ch = *(*int32)(unsafe.Add(a, uint32(v)))
	if ch == a0 {
		goto X
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if a2 != 0 {
		v = a2
		goto W
	}
V:
	ci = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	n = Fn5197(m, ci, 16)
	a = m.M
	if n != 0 {
		goto Y
	}
	R = -1
s:
	if R == 0 {
		B = aZ
		goto H
	}
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if bU != 0 {
		b = s
		goto a
	}
	J = Fn228(m, l0)
	a = m.M
	if J == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aL != bV {
		K = aL
		goto Z
	}
	bW = Fn64(m, l0)
	a = m.M
	if bW < 0 {
		goto aa
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = bX
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(bY+K<<2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bZ != 34 {
		aN = 0
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = K + 1
	aN = aM
ab:
	aO = aN
ac:
	if aO == 0 {
		goto e
	}
	L = Fn229(m, l0)
	a = m.M
	if L == 0 {
		goto e
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if O+-1 < N {
		u = N
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = O<<2 + b0 + -4
	aP = O
ad:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(aQ+-4) < 3 {
		goto ae
	}
	if aQ != 0 {
		u = Q
		goto t
	}
ae:
	aR = aP + -1
	if 0 < aR {
		P = P + -4
		aP = aR
		goto ad
	}
	u = Q
t:
	if u == 0 {
		b = N
		goto a
	}
	aS = 20
	b1 = *(*int32)(unsafe.Add(a, uint32(u+aS)))
	b2 = *(*int32)(unsafe.Add(a, uint32(u+24)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+aS)))
	if J != 0 {
		goto af
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, b5, 16850579)
	a = m.M
	l = b4
f:
	if l == 0 {
		goto ag
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b8 == 0 {
		b = l
		goto a
	}
ag:
	aT = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = *(*int32)(unsafe.Add(a, uint32(b9+88)))
	if aU == aT {
		aV = aT
		goto ah
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	aV = ca
ah:
	if aV != 0 {
		goto b
	}
	b = l
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aD = 0
	goto N
Q:
	if E == 0 {
		bP = 0
		bQ = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, bQ, 16850543)
		a = m.M
		k = bP
		goto d
	}
	c = Fn5197(m, bM, 36)
	a = m.M
	if c == 0 {
		k = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bL
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bK
	*(*int32)(unsafe.Add(a, uint32(c+24))) = ay
	*(*int32)(unsafe.Add(a, uint32(c+20))) = az
	*(*int32)(unsafe.Add(a, uint32(c+12))) = E
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 8
	*(*int32)(unsafe.Add(a, uint32(c+4))) = C
	k = c
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	cb = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if cb == 0 {
		goto ai
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if cc != 0 {
		b = s
		goto a
	}
	Fn230(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = j
ai:
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if cd != 0 {
		b = s
		goto a
	}
	aW = Fn229(m, l0)
	a = m.M
	if aW != 0 {
		b = aW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	b = 0
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aO = 0
	goto ac
af:
	if L == 0 {
		b6 = 0
		b7 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, b7, 16850543)
		a = m.M
		l = b6
		goto f
	}
	d = Fn5197(m, b3, 36)
	a = m.M
	if d == 0 {
		l = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	*(*int32)(unsafe.Add(a, uint32(d+32))) = b2
	*(*int32)(unsafe.Add(a, uint32(d+28))) = b1
	*(*int32)(unsafe.Add(a, uint32(d+24))) = ay
	*(*int32)(unsafe.Add(a, uint32(d+20))) = az
	*(*int32)(unsafe.Add(a, uint32(d+12))) = L
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 9
	*(*int32)(unsafe.Add(a, uint32(d+4))) = J
	l = d
	goto f
X:
	*(*int32)(unsafe.Add(a, uint32(v+4))) = b
	a7 = 8
	co = *(*int32)(unsafe.Add(a, uint32(l0+a7)))
	*(*int32)(unsafe.Add(a, uint32(v+a7))) = co
	R = 0
	goto s
Y:
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(n+a3))) = b
	cj = *(*int32)(unsafe.Add(a, uint32(l0+a3)))
	a4 = cj + h<<2
	ck = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = 28
	cl = *(*int32)(unsafe.Add(a, uint32(ck+a5)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = cl
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	a6 = 8
	cm = *(*int32)(unsafe.Add(a, uint32(l0+a6)))
	*(*int32)(unsafe.Add(a, uint32(n+a6))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(cn+a5))) = n
	R = 0
	goto s
}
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
	Fn3245(m, S)
	a = m.M
	bj = Fn3325(m, S, 16989989, R)
	a = m.M
	if -1 < bj {
		goto j
	}
	Fn3249(m, g+12)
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
	Fn3245(m, W)
	a = m.M
	bm = Fn3325(m, W, 16990233, V)
	a = m.M
	if -1 < bm {
		goto n
	}
	Fn3249(m, h+12)
	a = m.M
	X = 0
o:
	m.G0 = h + 48
	c = X
	goto l
j:
	bk = Fn3264(m, g+12)
	a = m.M
	T = bk
	goto k
n:
	bn = Fn3264(m, h+12)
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
	Y = 19583864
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
	by = *(*int32)(unsafe.Add(a, _consts[3]))
	bz = Fn4454(m, by, 16920993, n)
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
	bD = *(*int32)(unsafe.Add(a, _consts[3]))
	bE = Fn4454(m, bD, 16920993, o)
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
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if I == H {
		goto z
	}
	aJ = I + 8
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK != 0 {
		goto A
	}
z:
	bO = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, bO, 16841522)
	a = m.M
	J = -1
e:
	if -1 < J {
		goto B
	}
	aP = 0
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*int32)(unsafe.Add(a, uint32(bS+88)))
	if aQ == aP {
		aR = aP
		goto C
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	aR = bT
C:
	bU = Fn4470(m, aR, u)
	a = m.M
	if bU == 0 {
		goto f
	}
	aS = 0
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2323(m, s)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = l3
	aW = e + 1
	aX = e + -1
	aY = *(*int32)(unsafe.Add(a, _consts[5]))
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
	bX = Fn89(m, l0, aY, j, a0, j, a2, 16990133, b)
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
	Y = 19583872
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
	bJ = *(*int32)(unsafe.Add(a, _consts[3]))
	bK = Fn4454(m, bJ, 16920993, q)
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
	Fn2323(m, c)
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
	bP = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn5068(m, aK+5576)
	a = m.M
	if u != 0 {
		goto ae
	}
	aL = bP
af:
	aM = 0
	r = Fn3704(m, I, aL, c, bM, j, bN, H, aM, aM)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bR = Fn5071(m, bQ+5576)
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
	Fn2323(m, r)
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
	bZ = Fn89(m, l0, aY, j, a6, j, a8, 16990367, a4)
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
func Fn485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aB, J, b, aC, aD, k, K, aE, aF, g, L, aG, h, aH, N, O int32
	var P, Q, R, S, u, n, aI, o, aJ, aK, aL, v, w, T, U, V int32
	var x, W, aM, X, Y, i, aN, j, Z, aa, ab, ac, y, p, aO, q int32
	var aP, aQ, aR, z, A, ad, ae, af, B, ag, aS, ah, ai, l, d, aT int32
	var aU, e, C, aV, aW, D, E, aj, aX, ak, al, am, F, G, aY, H int32
	var an, r, ao, aZ, ap, aq, a0, ar, as, at, au, av, aw, I, a1, c int32
	var s, a2, a3, a4, f, a5, a6, a7, ax, ay, az, aA int32
	var t int64
	_, _ = aT, a5
	aB = m.G0
	J = 32
	b = aB - J
	m.G0 = b
	aC = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	if aC == 17 {
		goto h
	}
	aD = m.G0
	k = aD - 48
	m.G0 = k
	K = k + 12
	Fn3245(m, K)
	a = m.M
	aE = Fn3325(m, K, l1, l4)
	a = m.M
	if -1 < aE {
		goto i
	}
	Fn3249(m, k+12)
	a = m.M
	g = 0
j:
	m.G0 = k + 48
	if g == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+2708)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = Fn3308(m, L, aG-L, 0, 16913575, 0)
	a = m.M
	if h == 0 {
		goto a
	}
	if l2 != -1 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h+8)))
	i = aH
b:
	if l3 != -1 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+2708)))
	l = i
	d = aN
c:
	aT = 17038673
	aU = m.G0
	e = aU - 32
	m.G0 = e
	C = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if C == 0 {
		goto m
	}
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if aV != 0 {
		goto n
	}
m:
	aW = Fn9533(m, d, base.I32_extend8_s(C))
	a = m.M
	r = aW
e:
	m.G0 = e + 32
	ao = r - d
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ao == aZ-d {
		as = h
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto g
	}
	Fn2323(m, h)
	a = m.M
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+2708)))
	ar = Fn3308(m, a0, ao, 0, 16913575, 0)
	a = m.M
	if ar == 0 {
		goto a
	}
	as = ar
o:
	at = *(*int32)(unsafe.Add(a, uint32(l0+2284)))
	au = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l
	*(*int32)(unsafe.Add(a, uint32(b+20))) = au
	*(*int32)(unsafe.Add(a, uint32(b+16))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if at != 0 {
		goto p
	}
	av = 19619644
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	aw = 17019340
	I = 0
	a1 = m.G0
	c = a1 - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw
	s = Fn5126(m, aw, I)
	a = m.M
	if s < I {
		f = I
		goto f
	}
	if s != 0 {
		goto r
	}
	f = 19619644
f:
	m.G0 = c + 16
	if f == 0 {
		goto a
	}
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4458(m, a7, a6, f)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto a
	}
	Fn2323(m, f)
	a = m.M
a:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 17
h:
	m.G0 = b + 32
	return
i:
	aF = Fn3264(m, k+12)
	a = m.M
	g = aF
	goto j
k:
	N = 1
	if !(N <= l2) {
		i = l2
		goto b
	}
	if l2 == 1 {
		i = N
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+2708)))
	P = l2 + -1
	Q = 3
	R = P & Q
	if uint32(l2+-2) < uint32(Q) {
		T = 1
		U = 0
		goto s
	}
	S = 1
	u = 0
t:
	n = O + u
	aI = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = -65
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(n+1))))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(n+2))))
	aL = int32(*(*int8)(unsafe.Add(a, uint32(n+3))))
	v = S + base.B2i32(o < aI) + base.B2i32(o < aJ) + base.B2i32(o < aK) + base.B2i32(o < aL)
	w = u + 4
	if P&-4 != w {
		S = v
		u = w
		goto t
	}
	if R == 0 {
		i = v
		goto b
	}
	T = v
	U = w
s:
	V = R
	x = O + U
	W = T
u:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	X = W + base.B2i32(-65 < aM)
	Y = V + -1
	if Y != 0 {
		V = Y
		x = x + 1
		W = X
		goto u
	}
	i = X
	goto b
l:
	j = *(*int32)(unsafe.Add(a, uint32(l0+2708)))
	if l3 < 1 {
		l = l3
		d = j
		goto c
	}
	if l3 == 1 {
		l = 1
		d = j
		goto c
	}
	Z = l3 + -1
	aa = 3
	ab = Z & aa
	if uint32(l3+-2) < uint32(aa) {
		ad = 1
		ae = 0
		goto v
	}
	ac = 1
	y = 0
w:
	p = j + y
	aO = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	q = -65
	aP = int32(*(*int8)(unsafe.Add(a, uint32(p+1))))
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(p+2))))
	aR = int32(*(*int8)(unsafe.Add(a, uint32(p+3))))
	z = ac + base.B2i32(q < aO) + base.B2i32(q < aP) + base.B2i32(q < aQ) + base.B2i32(q < aR)
	A = y + 4
	if Z&-4 != A {
		ac = z
		y = A
		goto w
	}
	if ab == 0 {
		l = z
		d = j
		goto c
	}
	ad = z
	ae = A
v:
	af = ab
	B = j + ae
	ag = ad
x:
	aS = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	ah = ag + base.B2i32(-65 < aS)
	ai = af + -1
	if ai != 0 {
		af = ai
		B = B + 1
		ag = ah
		goto x
	}
	l = ah
	d = j
	goto c
n:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	D = 17038674
	E = C
y:
	aj = e + int32(uint32(E)>>3)&28
	aX = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = int32(int64(aX) | int64(ak<<(uint(E)%32)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if al != 0 {
		D = D + ak
		E = al
		goto y
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if am == 0 {
		r = d
		goto e
	}
	F = d
	G = am
z:
	aY = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(G)>>3)&28)))
	if int32(uint32(aY)>>(uint(G)%32))&1 != 0 {
		r = F
		goto e
	}
	H = F + 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if an != 0 {
		F = H
		G = an
		goto z
	}
	r = H
	goto e
p:
	av = at
	goto q
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a2
	if s == 1 {
		a3 = Fn5127(m, c+8, c+4)
		a = m.M
		f = a3
		goto f
	}
	a4 = Fn5128(m, c+8, c+4, 0, s)
	a = m.M
	f = a4
	goto f
}
func Fn577(m *base.Module, l0 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bM = *(*int32)(unsafe.Add(a, _consts[9]))
	x = Fn3310(m, 16896653)
	a = m.M
	if x == am {
		goto i
	}
	Fn4458(m, ak, bM, x)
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
	Fn2323(m, x)
	a = m.M
i:
	b = am
a:
	m.G0 = d + 96
	return b
A:
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p != 19610276 {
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
	if ar != 19610276 {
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
	e = Fn3423(m, l0)
	a = m.M
	if e == T {
		D = T
		goto g
	}
	aW = Fn3380(m, e, g+8)
	a = m.M
	n = Fn1831(m, aW, g+12, aV)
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
	bZ = *(*int32)(unsafe.Add(a, _consts[2]))
	b0 = Fn4454(m, bZ, 16958333, g)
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
	h = Fn509(m, l0)
	a = m.M
	if h == 0 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bU != 19610276 {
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
	bO = *(*int32)(unsafe.Add(a, _consts[3]))
	bP = Fn4454(m, bO, 16950428, d+16)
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
	Fn2323(m, c)
	a = m.M
	b = P
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = c
	Q = 0
	au = *(*int32)(unsafe.Add(a, _consts[10]))
	av = d + 32
	bQ = m.G0
	R = bQ - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = av
	y = Fn3324(m, 16991764, av)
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
	Fn2323(m, c)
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
	A = aF<<4 + 19674560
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
	Fn2323(m, c)
	a = m.M
	b = A
	goto a
J:
	S = 0
	bR = *(*int32)(unsafe.Add(a, _consts[6]))
	if au != 0 {
		goto M
	}
	aw = bR
N:
	ax = 0
	I = Fn3700(m, y, aw, 1, ax, ax)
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
	Fn2323(m, y)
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
	Fn2323(m, I)
	a = m.M
	q = S
	goto k
M:
	aw = au
	goto N
t:
	aH = int32(uint32(z) >> 3)
	K = Fn1781(m, aH)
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
	C = aN<<4 + 19674560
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
	Fn2323(m, h)
	a = m.M
	b = C
	goto a
v:
	aP = int32(uint32(B) >> 3)
	L = Fn1781(m, aP)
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
	r = Fn1831(m, U, j+12, a8)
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
	Fn2323(m, r)
	a = m.M
l:
	bd = 200
	if V < bd {
		goto V
	}
	be = bd
W:
	E = Fn770(m, U, be)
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
	Fn2323(m, e)
	a = m.M
	D = n
	goto g
s:
	Fn2323(m, a4)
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
	Fn2323(m, e)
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
	if p == 19573120 {
		goto Y
	}
	bh = 19573120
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
	t = Fn1831(m, ac, k+12, bn)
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
	Fn2323(m, t)
	a = m.M
m:
	bs = 200
	if ad < bs {
		goto ad
	}
	bt = bs
ae:
	F = Fn770(m, ac, bt)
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
	b2 = *(*int32)(unsafe.Add(a, _consts[2]))
	b3 = Fn4454(m, b2, 16958333, j)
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
	Fn2323(m, E)
	a = m.M
	s = W
	goto b
V:
	be = V
	goto W
ac:
	b8 = Fn524(m, l0, d+52, 0)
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
	ca = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, ca, 16883995)
	a = m.M
	f = b9
d:
	if f != 0 {
		goto ai
	}
	Fn519(m, d+52)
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
	b6 = *(*int32)(unsafe.Add(a, _consts[2]))
	b7 = Fn4454(m, b6, 16958333, k)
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
	Fn2323(m, F)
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
	ck = *(*int32)(unsafe.Add(a, _consts[3]))
	cl = Fn4454(m, ck, 17023969, d)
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
	v = Fn1831(m, ag, l+12, bz)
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
	Fn2323(m, v)
	a = m.M
o:
	bE = 200
	if ah < bE {
		goto am
	}
	bF = bE
an:
	H = Fn770(m, ag, bF)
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
	Fn2323(m, f)
	a = m.M
z:
	Fn519(m, d+52)
	a = m.M
	b = w
	goto a
ah:
	if N == 0 {
		goto ap
	}
	if i == 1 {
		cb = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
		f = cb*24 + 19690980
		goto d
	}
ap:
	if i == 0 {
		f = 19690960
		goto d
	}
	if !(uint32(i) < 2147483631) {
		cc = 0
		cd = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, cd, 16905618)
		a = m.M
		f = cc
		goto d
	}
	o = Fn2589(m, i+17)
	a = m.M
	if o == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 19575216
	bw = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < bw {
		goto ar
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = bw + 1
ar:
	Fn2386(m, o)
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
	bx = Fn4493(m)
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
	cg = *(*int32)(unsafe.Add(a, _consts[2]))
	ch = Fn4454(m, cg, 16958333, l)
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
	Fn2323(m, H)
	a = m.M
	w = ai
	goto e
am:
	bF = ah
	goto an
}
func Fn816(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, C, D, E, F, n, g, G, H, I, d, i, J, e, o, K int32
	var L, p, q, r, N, O, P, f, s, Q, R, t, S, u, T, U int32
	var h, v, V, W, X, Y, w, j, k, x, y, z, l, A, B, c int32
	_, _, _, _, _ = E, I, U, W, Y
	if l1 < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C+84)))
	if D&134217728 != 0 {
		goto e
	}
d:
	E = 0
	F = m.G0
	n = 16
	g = F - n
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = 16937540
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 3424
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	I = Fn4459(m, G, H, 16855515, g)
	a = m.M
	m.G0 = g + n
	return -1
e:
	d = 0
	i = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if i == l1 {
		c = d
		goto a
	}
	if i != 0 {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	l = 19690960
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		c = d
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		c = d
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return c
f:
	if l1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 19690960
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		c = d
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		c = d
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
g:
	if !(uint32(l1) < 2147483631) {
		J = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, J, 16905618)
		a = m.M
		return -1
	}
	e = Fn2589(m, l1+17)
	a = m.M
	if e == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19575216
	o = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = o + 1
j:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l1
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(e+l1+16))) = uint8(K)
	l = e
	goto b
i:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	p = Fn1228(m, L)
	a = m.M
	if p != 0 {
		l = p
		goto b
	}
	return -1
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N != 1 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if O == -1 {
		goto l
	}
k:
	if uint32(l1) < 2147483631 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, P, 16905618)
	a = m.M
	return -1
c:
	if i < l1 {
		goto n
	}
	k = l1
o:
	if k == 0 {
		goto p
	}
	x = 16
	base.MemoryCopy(m, j+x, b+x, k)
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		c = d
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		c = d
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
l:
	if uint32(l1) < 2147483631 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, S, 16905618)
	a = m.M
	return -1
m:
	f = Fn2589(m, l1+17)
	a = m.M
	if f == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	s = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < s {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = s + 1
s:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = l1
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(f+l1+16))) = uint8(Q)
	j = f
	goto c
r:
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	t = Fn1228(m, R)
	a = m.M
	if t != 0 {
		j = t
		goto c
	}
	return -1
q:
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	if u == 0 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, _consts[14]))
	U = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, T)
	a = m.M
t:
	h = Fn2591(m, b, l1+17)
	a = m.M
	if h != 0 {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	if v == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, _consts[14]))
	W = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, b, 0, V)
	a = m.M
v:
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = Fn1228(m, X)
	a = m.M
	return -1
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	Fn2387(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = l1
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(h+l1+16))) = uint8(w)
	c = w
	goto a
n:
	k = i
	goto o
}
func Fn920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am | C
	an = Fn2368(m, e, b+60, l0, b+56)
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
	Fn2323(m, h)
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
	Fn2323(m, ak)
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
	at = Fn889(m, e, d, I, G&2147483647, l3)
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
	Fn2323(m, r)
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
	aE = Fn889(m, e, d, l1, U, l3)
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
	Fn2323(m, f)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[9]))
	x = 16
	T = b + x
	aA = m.G0
	y = aA - x
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = T
	Fn4490(m, e, az, 16794399, T)
	a = m.M
	m.G0 = y + x
	c = ay
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	v = 0
	av = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn2323(m, o)
	a = m.M
c:
	i = Fn3324(m, 16854222, b)
	a = m.M
	if i == 0 {
		goto d
	}
	Fn4458(m, e, av, i)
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
	Fn2323(m, i)
	a = m.M
d:
	m.G0 = w + 16
	c = v
	goto a
r:
	aM = Fn919(m, e, d, u, l1+4, l2+-1, l3)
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
	Fn2323(m, g)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[9]))
	af = b + 48
	aL = m.G0
	ag = 16
	B = aL - ag
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = af
	Fn4490(m, e, aK, 16794399, af)
	a = m.M
	m.G0 = B + ag
	c = aJ
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	z = 0
	aG = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn2323(m, q)
	a = m.M
e:
	j = Fn3324(m, 16854222, X)
	a = m.M
	if j == 0 {
		goto f
	}
	Fn4458(m, e, aG, j)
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
	Fn2323(m, j)
	a = m.M
f:
	m.G0 = A + 16
	c = z
	goto a
}
func Fn995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, H, d, I, J, K, f, e, g, L, N, O, h, i, j int32
	var P, Q, k, l, n, o, p, R, S, T, aG, q, U, V, r, W int32
	var s, t, X, Y, Z, u, v, aa, ab, w, x, ac, y, ad, ae, z int32
	var af, ag, ah, ai, aj, ak, A, B, al, am, an, ao, ap, aq, ar, C int32
	var D, as, at, au, av, E, aw, ax, ay, az, aH, F, aA, aB, aI, G int32
	var aC, aJ, aK, aD, aE, aF int32
	b = l0 + 16
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	H = 1
	d = c + H
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	J = l0 + 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	*(*int32)(unsafe.Add(a, uint32(J))) = K + I<<(uint(H)%32)&14 + 2
	f = int32(uint32(I)>>3) & 15
	switch f + -10 {
	case 0, 1, 2:
		aB = l0 + 12
		aI = *(*int32)(unsafe.Add(a, uint32(aB)))
		G = f + aI + -10
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = G
		*(*int32)(unsafe.Add(a, uint32(aB))) = G
		aC = c + 2
		*(*int32)(unsafe.Add(a, uint32(b))) = aC
		*(*int32)(unsafe.Add(a, uint32(l1))) = G
		aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 3
		*(*int32)(unsafe.Add(a, uint32(l2))) = aJ
		aK = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
		*(*int32)(unsafe.Add(a, uint32(l3))) = aK
		return
	case 3:
		ap = c + 2
		*(*int32)(unsafe.Add(a, uint32(b))) = ap
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		ar = aq & 63
		if aq&64 == 0 {
			E = ar
		} else {
			C = 6
			D = ap
			as = ar
			for {
				at = D + 1
				*(*int32)(unsafe.Add(a, uint32(l0+16))) = at
				au = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
				av = int32(int64(au&63<<(uint(C)%32)) | int64(as))
				if au&64 != 0 {
					C = C + 6
					D = at
					as = av
					continue
				}
				break
				break
			}
			E = av
		}
		aw = 1
		ax = int32(uint32(E) >> (uint(aw) % 32))
		if E&aw != 0 {
			ay = 0 - ax
		} else {
			ay = ax
		}
		az = l0 + 12
		aH = *(*int32)(unsafe.Add(a, uint32(az)))
		F = ay + aH
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = F
		*(*int32)(unsafe.Add(a, uint32(az))) = F
		*(*int32)(unsafe.Add(a, uint32(l1))) = F
		aA = -1
		*(*int32)(unsafe.Add(a, uint32(l3))) = aA
		*(*int32)(unsafe.Add(a, uint32(l2))) = aA
		return
	case 4:
		g = c + 2
		*(*int32)(unsafe.Add(a, uint32(b))) = g
		L = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		N = L & 63
		if L&64 == 0 {
			k = N
			l = g
		} else {
			O = N
			h = 6
			i = g
			for {
				j = i + 1
				*(*int32)(unsafe.Add(a, uint32(l0+16))) = j
				P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
				Q = int32(int64(P&63<<(uint(h)%32)) | int64(O))
				if P&64 != 0 {
					O = Q
					h = h + 6
					i = j
					continue
				}
				break
				break
			}
			k = Q
			l = j
		}
		n = l0 + 16
		o = 1
		p = l + o
		*(*int32)(unsafe.Add(a, uint32(n))) = p
		R = int32(uint32(k) >> (uint(o) % 32))
		if k&o != 0 {
			S = 0 - R
		} else {
			S = R
		}
		T = l0 + 12
		aG = *(*int32)(unsafe.Add(a, uint32(T)))
		q = S + aG
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = q
		*(*int32)(unsafe.Add(a, uint32(T))) = q
		U = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
		V = U & 63
		if U&64 == 0 {
			Z = V
			u = p
		} else {
			r = 6
			W = V
			s = p
			for {
				t = s + 1
				*(*int32)(unsafe.Add(a, uint32(n))) = t
				X = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
				Y = int32(int64(X&63<<(uint(r)%32)) | int64(W))
				if X&64 != 0 {
					r = r + 6
					W = Y
					s = t
					continue
				}
				break
				break
			}
			Z = Y
			u = t
		}
		v = u + 1
		*(*int32)(unsafe.Add(a, uint32(n))) = v
		*(*int32)(unsafe.Add(a, uint32(l1))) = Z + q
		aa = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
		ab = aa & 63
		if aa&64 == 0 {
			z = v
			af = ab
		} else {
			w = v
			x = 6
			ac = ab
			for {
				y = w + 1
				*(*int32)(unsafe.Add(a, uint32(l0+16))) = y
				ad = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
				ae = int32(int64(ad&63<<(uint(x)%32)) | int64(ac))
				if ad&64 != 0 {
					w = y
					x = x + 6
					ac = ae
					continue
				}
				break
				break
			}
			z = y
			af = ae
		}
		ag = l0 + 16
		ah = z + 1
		*(*int32)(unsafe.Add(a, uint32(ag))) = ah
		*(*int32)(unsafe.Add(a, uint32(l2))) = af + -1
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
		aj = ai & 63
		if ai&64 == 0 {
			ao = aj
		} else {
			ak = aj
			A = 6
			B = ah
			for {
				al = B + 1
				*(*int32)(unsafe.Add(a, uint32(ag))) = al
				am = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
				an = int32(int64(am&63<<(uint(A)%32)) | int64(ak))
				if am&64 != 0 {
					ak = an
					A = A + 6
					B = al
					continue
				}
				break
				break
			}
			ao = an
		}
		*(*int32)(unsafe.Add(a, uint32(l3))) = ao + -1
		return
	case 5:
		e = -1
		*(*int32)(unsafe.Add(a, uint32(l1))) = e
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = e
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		return
	default:
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 2
		aD = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		aE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = aE
		*(*int32)(unsafe.Add(a, uint32(l1))) = aE
		aF = int32(uint32(aD)>>4) | f<<3
		*(*int32)(unsafe.Add(a, uint32(l2))) = aF
		*(*int32)(unsafe.Add(a, uint32(l3))) = aF + aD&15
		return
	}
}
func Fn1534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, af, t, b, u, E, F, j, v, G, ag, ah, H, ai, w, I int32
	var J, c, k, K, aj, L, ak, al, f, am, N, an, l, n, O, x int32
	var y, P, z, Q, o, h, R, S, p, A, ao, T, ap, U, aq, V int32
	var ar, W, as, d, q, at, X, au, Y, av, aw, g, ax, Z, ay, r int32
	var aa, az, B, C, D, ab, ac, i, s, ad, e int32
	ae = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = Fn2347(m, l1)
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
	ap = Fn2347(m, T)
	a = m.M
	if ap != t {
		goto d
	}
	U = Fn2344(m, T, l1, 2)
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
	if an != 19576648 {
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
	Fn2323(m, h)
	a = m.M
	return c
p:
	d = 0
	q = 40
y:
	at = *(*int32)(unsafe.Add(a, uint32(b+72)))
	X = *(*int32)(unsafe.Add(a, uint32(at+q+-24)))
	au = Fn2347(m, X)
	a = m.M
	if au != t {
		goto c
	}
	Y = Fn2344(m, X, l1, 2)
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
	if ay != 19576648 {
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
	Fn2323(m, i)
	a = m.M
	e = d
	goto a
}
func Fn1564(m *base.Module, l0 int32) int32 {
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
	r = 19702160
	s = c + 12
	aC = m.G0
	d = aC - G
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if t == 19614240 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if aD&536870912 != 0 {
		goto b
	}
	aE = Fn2866(m, t, 19614240)
	a = m.M
	if aE != 0 {
		goto b
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	u = -1
e:
	m.G0 = d + 16
	if u < 0 {
		f = g
		goto a
	}
	V = 19605664
	W = 0
	v = *(*int32)(unsafe.Add(a, _consts[17]))
	X = *(*int32)(unsafe.Add(a, _consts[18]))
	if v&4 == W {
		aa = X
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, _consts[19]))
	aL = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	aM = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	Z = aL + aM
	aa = X + Z<<2 + (Z+3)&-4 + 4
k:
	b = Fn4589(m, aa, (int32(uint32(v)>>14)&1+base.B2i32(v&24 != W))<<3)
	a = m.M
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = V
	ab = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < ab {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = ab + 1
l:
	Fn2386(m, b)
	a = m.M
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if aN&4 == 0 {
		goto f
	}
	Fn2054(m, b, V)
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
	Fn2323(m, k)
	a = m.M
	f = g
a:
	m.G0 = c + 16
	return f
b:
	aF = *(*int32)(unsafe.Add(a, _consts[15]))
	if aF != 19646544 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, _consts[16]))
	if H != -1 {
		R = H
		goto g
	}
n:
	I = Fn2347(m, r)
	a = m.M
	if I != -1 {
		R = I
		goto g
	}
	e = Fn4477(m)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(e+4)))
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	if aG == J {
		goto o
	}
	Fn4456(m, e)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	u = -1
	goto e
g:
	aK = Fn1934(m, q, r, R, d+12)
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
	if K != 19614240 {
		goto q
	}
	N = 17017318
	O = J
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	aJ = Fn4454(m, O, N, d)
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
	Fn2323(m, e)
	a = m.M
	goto c
q:
	aH = Fn2866(m, K, 19614240)
	a = m.M
	if aH != 0 {
		goto s
	}
	L = 17017359
t:
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	N = L
	O = aI
	goto r
s:
	L = 17017318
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
	aq = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < aq {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = aq + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = 19619644
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b+56))) = aA
	*(*int64)(unsafe.Add(a, uint32(b+44))) = aA
	B = 0
	p = *(*int32)(unsafe.Add(a, _consts[22]))
	ar = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	as = ar + 4
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	C = b + -8
	*(*int32)(unsafe.Add(a, uint32(at))) = C
	au = b + -4
	aR = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at | aR&3
	*(*int32)(unsafe.Add(a, uint32(b+72))) = B
	*(*int32)(unsafe.Add(a, uint32(b+68))) = 627
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = aS
	*(*int32)(unsafe.Add(a, uint32(b+64))) = B
	av = p + 3824
	aT = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aT + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ar
	*(*int32)(unsafe.Add(a, uint32(as))) = C
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[23]))))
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
		*(*int32)(unsafe.Add(a, uint32(c))) = 16970115
		aX = m.G0
		ay = 16
		F = aX - ay
		m.G0 = F
		*(*int32)(unsafe.Add(a, uint32(F)+12)) = c
		Fn4472(m, 16850923, c, 0)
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
func Fn1805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var X, Y, i, Z, b, j, k, aa, ab, w, g, x, l, n, y, e int32
	var ac, ad, ae, af, z, A, ag, ah, ai, aj, ak, B, C, D, al, E int32
	var h, F, o, am, p, a3, an, ao, G, ap, aq, ar, as, at, f, au int32
	var av, aw, ax, H, I, ay, az, aA, aB, aC, J, K, L, aD, N, q int32
	var r, s, t, O, aE, a4, aF, aG, a5, u, d, P, c, Q, R, aH int32
	var aI, aJ, aK, aL, S, aM, aN, aO, aP, aQ, aR, aS, aT, aU, v int32
	var aV, aW, T, aX, U, aY, aZ, V, a0, W, a1, a2, a6 int64
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = Y & 3
	if i != 2 {
		Z = X
		goto d
	}
	if l4 != 0 {
		Z = 1
		goto d
	}
	if l5 == 0 {
		goto e
	}
	aG = 16928879
i:
	a5 = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, a5, aG)
	a = m.M
e:
	return -1
a:
	return v
c:
	P = 0
	if uint32(l2) <= uint32(d) {
		v = P
		goto a
	}
	if i == 2 {
		goto j
	}
	c = 0
k:
	Q = (l2 - d) & 7
	if Q != 0 {
		goto l
	}
	aK = u
	aL = d
m:
	if 4294967288 < uint32(d-l2) {
		v = P
		goto a
	}
	S = aK
	aM = l2 - aL
n:
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(c)
	aN = S + b
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(c)
	aO = aN + b
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(c)
	aP = aO + b
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(c)
	aQ = aP + b
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(c)
	aR = aQ + b
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(c)
	aS = aR + b
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(c)
	aT = aS + b
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(c)
	aU = aM + -8
	if aU != 0 {
		S = aT + b
		aM = aU
		goto n
	}
	v = P
	goto a
d:
	if l3 != 0 {
		goto o
	}
	b = -1
p:
	if l3 != 0 {
		goto q
	}
	j = l1 + l2 + -1
r:
	k = int32(uint32(Y) >> 3)
	if k == 0 {
		s = j
		t = X
		goto f
	}
	aa = k + -1
	ab = l0 + 12
	if i == 2 {
		goto s
	}
	w = 0
	g = w
	x = j
	l = w
	aV = 0
	n = w
t:
	y = *(*int32)(unsafe.Add(a, uint32(ab+n<<2)))
	if n != aa {
		goto u
	}
	if y == 0 {
		e = g
		goto g
	}
	e = g - base.I32_clz(y) + 32
g:
	aW = base.I64_extend_i32_u(y)<<(uint(base.I64_extend_i32_u(g))%64) | aV
	if uint32(e) < 8 {
		B = e
		C = x
		D = l
		U = aW
		goto v
	}
	ac = l2 - l
	if uint32(l2) < uint32(ac) {
		goto w
	}
	ad = ac
x:
	ae = int32(uint32(e+-8)>>3) + 1
	af = e
	z = x
	A = ad
	T = aW
	ag = ae
y:
	if A == 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(T)
	ah = -1
	aX = int64(uint64(T) >> 8)
	ai = af + -8
	aj = z + b
	ak = ag + ah
	if ak != 0 {
		af = ai
		z = aj
		A = A + ah
		T = aX
		ag = ak
		goto y
	}
	B = ai
	C = aj
	D = ae + l
	U = aX
v:
	al = n + 1
	if al != k {
		g = B
		x = C
		l = D
		aV = U
		n = al
		goto t
	}
	N = B
	q = C
	r = D
	a1 = U
z:
	if N == 0 {
		s = q
		t = r
		goto f
	}
	if uint32(l2) <= uint32(r) {
		goto b
	}
	if i == 2 {
		goto A
	}
	a2 = 0
B:
	a6 = a2 | a1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(a6)
	u = q + b
	d = r + 1
	goto c
o:
	b = 1
	goto p
q:
	j = l1
	goto r
b:
	if l5 == 0 {
		goto e
	}
	aG = 16786423
	goto i
f:
	if l4 == 0 {
		u = s
		d = t
		goto c
	}
	if t != l2 {
		u = s
		d = t
		goto c
	}
	O = 0
	if l2 == O {
		aF = O
		goto C
	}
	if l3 != 0 {
		goto D
	}
	aE = 1
E:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(s+aE))))
	aF = int32(uint32(a4) >> 7)
C:
	if aF == Z {
		v = O
		goto a
	}
	goto b
s:
	E = 0
	h = E
	F = j
	o = E
	am = 1
	aY = 0
	p = E
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(ab+p<<2)))
	an = 1073741823
	ao = a3 ^ an + am
	G = ao & an
	if p == aa {
		goto G
	}
	f = h + 30
h:
	aZ = base.I64_extend_i32_u(G)<<(uint(base.I64_extend_i32_u(h))%64) | aY
	if uint32(f) < 8 {
		J = f
		K = F
		L = o
		W = aZ
		goto H
	}
	au = l2 - o
	if uint32(l2) < uint32(au) {
		goto I
	}
	av = au
J:
	aw = int32(uint32(f+-8)>>3) + 1
	ax = f
	H = F
	I = av
	V = aZ
	ay = aw
K:
	if I == 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(V)
	az = -1
	a0 = int64(uint64(V) >> 8)
	aA = ax + -8
	aB = H + b
	aC = ay + az
	if aC != 0 {
		ax = aA
		H = aB
		I = I + az
		V = a0
		ay = aC
		goto K
	}
	J = aA
	K = aB
	L = aw + o
	W = a0
H:
	aD = p + 1
	if aD != k {
		h = J
		F = K
		o = L
		am = int32(uint32(ao) >> 30)
		aY = W
		p = aD
		goto F
	}
	N = J
	q = K
	r = L
	a1 = W
	goto z
u:
	e = g + 30
	goto g
w:
	ad = 0
	goto x
G:
	if G == 1073741823 {
		f = h
		goto h
	}
	ap = h
	aq = G ^ 1073741823
L:
	ar = 1
	as = ap + ar
	at = int32(uint32(aq) >> (uint(ar) % 32))
	if at != 0 {
		ap = as
		aq = at
		goto L
	}
	f = as
	goto h
I:
	av = 0
	goto J
A:
	a2 = int64(-1) << (uint(base.I64_extend_i32_u(N)) % 64)
	goto B
D:
	aE = -1
	goto E
j:
	c = -1
	goto k
l:
	R = u
	aH = Q
M:
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(c)
	aI = R + b
	aJ = aH + -1
	if aJ != 0 {
		R = aI
		aH = aJ
		goto M
	}
	aK = aI
	aL = d + Q
	goto m
}
func Fn1972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn2323(m, l3)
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
	Fn2323(m, k)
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
func Fn2038(m *base.Module, l0 int32) int32 {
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
		an = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, an, 16856977)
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
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, au, 16861023)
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
	Fn2323(m, g)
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
	if R != 19612156 {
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
	if R != 19612580 {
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
	Fn2323(m, t)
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
	Fn2323(m, s)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	l = e + -8
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if aw != 0 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, _consts[22]))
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
	az = Fn2800(m, d, c)
	a = m.M
	u = az
	goto c
}
func Fn2041(m *base.Module, l0 int32, l1 int32) int32 {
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
	if w != 19613064 {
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
	if av != 19634640 {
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
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == aw {
		goto D
	}
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c | ay
	bJ = Fn2368(m, q, d+12, 19714344, d+8)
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
	Fn2323(m, o)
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
	Fn2323(m, r)
	a = m.M
	k = H
b:
	m.G0 = d + 16
	e = k
a:
	m.G0 = l + 16
	return e
z:
	ag = 19613064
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
	if C != 19613376 {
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
	am = 19613376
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
	if u == 19613064 {
		goto c
	}
	aE = 19613064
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
	if P == 19613376 {
		goto c
	}
	aK = 19613376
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
	h = Fn2863(m, 19634640, g)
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
	aU = *(*int32)(unsafe.Add(a, _consts[22]))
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
	i = Fn591(m, aT)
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
	Fn2323(m, b)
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
	bI = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4466(m, q, bI, 16896653)
	a = m.M
	k = bH
	goto b
E:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	aB = -2
	I = Fn922(m, q, bM&aB, o&aB, l)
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
	Fn2323(m, s)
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
	Fn2323(m, t)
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
	if X != 19613064 {
		goto as
	}
	a9 = 798
at:
	ba = Fn592(m, i)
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
	if bc == 19634640 {
		goto ax
	}
	bX = Fn2866(m, bc, 19634640)
	a = m.M
	if bX == 0 {
		goto ay
	}
ax:
	bY = Fn2691(m, b, f)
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
	Fn2323(m, f)
	a = m.M
t:
	bm = Fn592(m, i)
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
	Fn2323(m, i)
	a = m.M
u:
	bp = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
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
	a2 = 19613064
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
	a8 = 799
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
	a8 = 798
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
	Fn2323(m, i)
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
	Fn2323(m, b)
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
	Fn2323(m, f)
	a = m.M
	e = af
	goto a
ay:
	bd = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bd == 19635216 {
		goto aJ
	}
	bZ = Fn2866(m, bd, 19635216)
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
	if b1 != 19635216 {
		goto j
	}
	b2 = Fn4594(m, b)
	a = m.M
	if b2 != 0 {
		goto j
	}
	b3 = Fn4594(m, f)
	a = m.M
	if b3 == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, _consts[22]))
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
	b6 = Fn2691(m, b, f)
	a = m.M
	ae = b6
	goto s
y:
	Fn4503(m, 16937459, 3121)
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
	Fn2323(m, b)
	a = m.M
	e = g
	goto a
}
func Fn2068(m *base.Module, l0 int32) {
	a := m.M
	var J, z, aJ, d, aK, h, K, aL, L, aM, i, N, j, O, P, Q int32
	var aN, c, aO, A, R, e, S, T, U, aP, B, V, f, W, k, l int32
	var X, n, aQ, Y, aR, Z, aS, C, aT, aa, ab, ac, D, ad, E, aU int32
	var ae, af, aV, aW, F, ag, ah, ai, aX, aY, G, aZ, aj, H, ak, al int32
	var b, I, a0, am, o, a1, p, an, q, ao, ap, r, aq, ar, as, s int32
	var at, t, au, av, u, aw, ax, ay, a2, a3, v, az, a4, aA, a5, a6 int32
	var g, a7, aB, a8, w, aC, x, aD, aE, aF, a9, aG, y, aH, aI int32
	_ = aY
	J = 4
	z = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(z+84))))
	if aJ&J == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+-12)))
	if d != 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z+16)))
	h = l0 + aK
	K = h + 3
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aL == 0 {
		goto b
	}
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(L)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aM == L {
		goto b
	}
	i = h + 4
	N = 0
n:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto c
	}
	Fn2323(m, j)
	a = m.M
c:
	Q = N + 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(Q) < uint32(aN) {
		i = i + 4
		N = Q
		goto n
	}
o:
	if d == 0 {
		goto b
	}
a:
	aG = l0 + -12
	y = *(*int32)(unsafe.Add(a, uint32(aG)))
	if y == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto b
	}
	Fn2323(m, y)
	a = m.M
b:
	return
m:
	c = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(z+16)))
	if c != l0+aO {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	R = A << 2
	e = Fn2579(m, R+(A+3)&508+4)
	a = m.M
	if e == 0 {
		goto p
	}
	S = 1
	T = e + S
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(U)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(A)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c+S))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aP)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if B == U {
		goto q
	}
	V = 4
	base.MemoryCopy(m, e+R+V, c+B<<2+V, B)
q:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f == 0 {
		goto l
	}
	W = f & 3
	if uint32(f) < 4 {
		ab = 0
		goto r
	}
	k = 0
s:
	l = e + k
	X = 4
	n = c + k
	aQ = *(*int32)(unsafe.Add(a, uint32(n+X)))
	*(*int32)(unsafe.Add(a, uint32(l+X))) = aQ
	Y = 8
	aR = *(*int32)(unsafe.Add(a, uint32(n+Y)))
	*(*int32)(unsafe.Add(a, uint32(l+Y))) = aR
	Z = 12
	aS = *(*int32)(unsafe.Add(a, uint32(n+Z)))
	*(*int32)(unsafe.Add(a, uint32(l+Z))) = aS
	C = 16
	aT = *(*int32)(unsafe.Add(a, uint32(n+C)))
	*(*int32)(unsafe.Add(a, uint32(l+C))) = aT
	aa = k + C
	if f<<2&1008 != aa {
		k = aa
		goto s
	}
	if W == 0 {
		goto l
	}
	ab = f & 252
r:
	ac = ab<<2 + 4
	D = c + ac
	ad = W
	E = e + ac
t:
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	ae = 4
	af = ad + -1
	if af != 0 {
		D = D + ae
		ad = af
		E = E + ae
		goto t
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = e
	aV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+16)))
	F = l0 + aW
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(F+3))) = uint8(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ah == ag {
		goto a
	}
	ai = ah << 2
	if ai == 0 {
		goto a
	}
	base.MemoryFill(m, F+4, int32(0), ai)
	goto a
p:
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = Fn1228(m, aX)
	a = m.M
	G = 0
	aZ = m.G0
	aj = 16
	H = aZ - aj
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = G
	Fn4472(m, 16795504, G, G)
	a = m.M
	m.G0 = H + aj
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(d+28))) = ak
	al = d + 24
	b = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = 19614452
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I < ak {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = I + -1
	if I != 1 {
		goto d
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	am = int32(1) << (uint(a0) % 32)
	o = *(*int32)(unsafe.Add(a, uint32(b+16)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if a1 == 0 {
		goto u
	}
	if o < 1 {
		goto e
	}
	p = int32(int64(am)+int64(b)) + 24
	an = o
v:
	q = *(*int32)(unsafe.Add(a, uint32(p+-4)))
	if q == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto f
	}
	Fn2323(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	if r == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto g
	}
	Fn2323(m, r)
	a = m.M
g:
	as = an + -1
	if as != 0 {
		p = p + 8
		an = as
		goto v
	}
e:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if a2 != 3 {
		goto h
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if a3 != 1 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, _consts[22]))
	az = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[24])))
	if 79 < uint32(az) {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[24]))) = az + 1
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[25]))) = b
w:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aA
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+16)))
	g = l0 + a6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	if a7 == aA {
		goto a
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(aB)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a8 == aB {
		goto a
	}
	w = g + 4
	aC = 0
x:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto i
	}
	Fn2323(m, x)
	a = m.M
i:
	aF = aC + 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(aF) < uint32(a9) {
		w = w + 4
		aC = aF
		goto x
	}
	goto o
d:
	goto w
u:
	if o < 1 {
		goto e
	}
	s = int32(int64(am)+int64(b)) + 28
	at = o
y:
	t = *(*int32)(unsafe.Add(a, uint32(s+-4)))
	if t == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto j
	}
	Fn2323(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	if u == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto k
	}
	Fn2323(m, u)
	a = m.M
k:
	ay = at + -1
	if ay != 0 {
		s = s + 12
		at = ay
		goto y
	}
	goto e
h:
	Fn2582(m, b)
	a = m.M
	goto d
}
func Fn2186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, v, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, k, aB, l, n, w, i, x, o int32
	var aC, p, q, y, j, z, aD, aE, aF, aG, aH, A, aI, B, aJ, aK int32
	var c, aL, g, C, D, E, b, F, aM, aN, aO, d, aP, h, G, H int32
	var I, e, r, J, K, L, N, O, s, P, Q, R, aQ, f int32
	var aR, aS, aT, aU, S, T int64
	var aV, aW, aX, aY, aZ, a0 float32
	var a1, a2, U, V, W, X, Y, t, Z, aa, ab, ac, ad, u, a3, a4 float64
	var a5, a6 float64
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch ae + -63 {
	case 0:
		goto h
	default:
	case 3:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 13:
		goto l
	case 15:
		goto m
	case 17:
		goto n
	case 18:
		goto o
	case 27:
		goto p
	case 32:
		goto q
	case 35:
		goto r
	case 36:
		goto s
	case 37:
		goto t
	case 38:
		goto u
	case 39:
		goto v
	case 41:
		goto w
	case 42:
		goto x
	case 45:
		goto y
	case 47:
		goto z
	case 50:
		goto A
	}
B:
	aQ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aQ, 16892867)
	a = m.M
	f = -1
a:
	return f
q:
	A = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	if A == 0 {
		goto C
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	base.MemoryCopy(m, aI, l0, A)
C:
	B = -1
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	aK = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	c = Fn903(m, aJ, aK)
	a = m.M
	if c == 0 {
		f = B
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aL == 1 {
		goto D
	}
	b = c
b:
	F = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if F == 0 {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	base.MemoryCopy(m, aM, l1, F)
E:
	aN = *(*int32)(unsafe.Add(a, uint32(l4)))
	aO = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	d = Fn903(m, aN, aO)
	a = m.M
	if d == 0 {
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aP == 1 {
		goto G
	}
	e = d
c:
	r = Fn2344(m, b, e, 2)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		f = r
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N == 0 {
		Q = r
		R = e
		goto e
	}
	f = r
	goto a
n:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	return base.B2i32(aG == aH)
s:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	return base.B2i32(aE == aF)
p:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l2+1))))
	switch aD + -100 {
	case 0:
		goto H
	default:
		goto B
	case 2:
		goto I
	}
u:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+0))))
	l = k<<8&768 | aB
	n = base.I32_extend8_s(k)
	w = 31
	i = int32(uint32(k)>>2) & w
	if i != w {
		goto J
	}
	if l != 0 {
		goto K
	}
	if -1 < n {
		goto L
	}
	U = math.Float64frombits(uint64(0xfff0000000000000))
M:
	t = U
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1+0))))
	p = o<<8&768 | aC
	q = base.I32_extend8_s(o)
	y = 31
	j = int32(uint32(o)>>2) & y
	if j != y {
		goto N
	}
	if p != 0 {
		goto O
	}
	if -1 < q {
		goto P
	}
	Z = math.Float64frombits(uint64(0xfff0000000000000))
Q:
	u = Z
g:
	return base.F64_eq(t, u)
t:
	a1 = *(*float64)(unsafe.Add(a, uint32(l0)))
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	return base.F64_eq(a1, a2)
v:
	aV = *(*float32)(unsafe.Add(a, uint32(l0)))
	aW = *(*float32)(unsafe.Add(a, uint32(l1)))
	return base.F32_eq(aV, aW)
m:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	return base.B2i32(az == aA)
z:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	return base.B2i32(ax == ay)
o:
	aT = *(*int64)(unsafe.Add(a, uint32(l0)))
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	return base.B2i32(aT == aU)
A:
	aR = *(*int64)(unsafe.Add(a, uint32(l0)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	return base.B2i32(aR == aS)
l:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	return base.B2i32(av == aw)
k:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	return base.B2i32(at == au)
j:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	return base.B2i32(ar == as)
h:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	v = 0
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	return base.B2i32(ap != v) ^ base.B2i32(aq == v)
y:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	return base.B2i32(an == ao)
x:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	return base.B2i32(al == am)
w:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	return base.B2i32(aj == ak)
r:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	return base.B2i32(ah == ai)
i:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	return base.B2i32(af == ag)
J:
	V = base.F64_mul(base.F64_convert_i32_u(l), float64(0.0009765625))
	if i != 0 {
		goto R
	}
	W = V
S:
	if i != 0 {
		goto T
	}
	x = -14
U:
	X = Fn9437(m, W, x)
	a = m.M
	if n < 0 {
		goto V
	}
	Y = X
W:
	t = Y
	goto f
K:
	if -1 < n {
		goto X
	}
	S = -4503599627370496
Y:
	t = base.F64_reinterpret_i64(base.I64_extend_i32_u(l)<<42 | S)
	goto f
L:
	U = math.Float64frombits(uint64(0x7ff0000000000000))
	goto M
X:
	S = 9218868437227405312
	goto Y
R:
	W = base.F64_add(V, float64(1))
	goto S
T:
	x = i + -15
	goto U
V:
	Y = base.F64_neg(X)
	goto W
N:
	aa = base.F64_mul(base.F64_convert_i32_u(p), float64(0.0009765625))
	if j != 0 {
		goto Z
	}
	ab = aa
aa:
	if j != 0 {
		goto ab
	}
	z = -14
ac:
	ac = Fn9437(m, ab, z)
	a = m.M
	if q < 0 {
		goto ad
	}
	ad = ac
ae:
	u = ad
	goto g
O:
	if -1 < q {
		goto af
	}
	T = -4503599627370496
ag:
	u = base.F64_reinterpret_i64(base.I64_extend_i32_u(p)<<42 | T)
	goto g
P:
	Z = math.Float64frombits(uint64(0x7ff0000000000000))
	goto Q
af:
	T = 9218868437227405312
	goto ag
Z:
	ab = base.F64_add(aa, float64(1))
	goto aa
ab:
	z = j + -15
	goto ac
ad:
	ad = base.F64_neg(ac)
	goto ae
H:
	a3 = *(*float64)(unsafe.Add(a, uint32(l0)))
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a5 = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	a6 = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	return base.F64_eq(a3, a4) & base.F64_eq(a5, a6)
I:
	aX = *(*float32)(unsafe.Add(a, uint32(l0)))
	aY = *(*float32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*float32)(unsafe.Add(a, uint32(l0)+4))
	a0 = *(*float32)(unsafe.Add(a, uint32(l1)+4))
	return base.F32_eq(aX, aY) & base.F32_eq(aZ, a0)
D:
	g = *(*int32)(unsafe.Add(a, uint32(c+16)))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
ah:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = g
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = g
		goto b
	}
	Fn2323(m, c)
	a = m.M
	b = g
	goto b
e:
	Fn2323(m, R)
	a = m.M
	return Q
F:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		f = B
		goto a
	}
	s = -1
	P = O + s
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		f = s
		goto a
	}
	Q = s
	R = b
	goto e
G:
	h = *(*int32)(unsafe.Add(a, uint32(d+16)))
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 1
ai:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		e = h
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		e = h
		goto c
	}
	Fn2323(m, d)
	a = m.M
	e = h
	goto c
}
func Fn2345(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, i, j, k, d, l, n, o, b int32
	if l0 == 19571608 {
		return 1
	}
	e = 0
	if l0 == 19571624 {
		b = e
		goto a
	}
	if l0 == 19619644 {
		b = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if g != 0 {
		d = g
		goto b
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if h == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != 0 {
		d = i
		goto b
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if j != 0 {
		goto e
	}
	return 1
a:
	return b
b:
	l = m.T0[d].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	n = 1
	if l < n {
		goto f
	}
	o = n
g:
	b = o
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		b = 1
		goto a
	}
	d = k
	goto b
f:
	o = l
	goto g
}
func Fn2367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, g, d, aD, aE, aF, I, y, J, K, aG, L, aH, aI, N, z int32
	var o, O, aJ, P, Q, aK, A, aL, aM, aN, p, aO, q, aP, r, s int32
	var R, b, B, S, aQ, C, aR, aS, aT, aU, D, T, U, t, j, V int32
	var aV, aW, W, X, k, Y, Z, E, u, aX, aY, aa, ab, ac, ad, ae int32
	var e, af, aZ, h, F, a0, a1, a2, ag, ah, i, a3, ai, aj, a4, ak int32
	var a5, al, am, a6, an, ao, ap, a7, l, aq, ar, as, v, w, G, x int32
	var at, n, au, av, aw, a8, a9, H, ax, ay, ba, az, bb, bc, bd, be int32
	var bf, f, bg, bh, bi, bj, bk, bl, aA, aB, c int32
	_, _, _ = aP, a6, bc
	aC = m.G0
	g = aC - 16
	m.G0 = g
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d+84))))
	if aD&2 == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, _consts[22]))
	aF = *(*int32)(unsafe.Add(a, uint32(d+180)))
	I = aF + -1
	y = aE + I*28
	J = y + 91548
	if 10 < uint32(I) {
		goto o
	}
	K = y + 97240
p:
	aG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[26])))
	if aG == d {
		goto q
	}
	L = K
r:
	aH = *(*int32)(unsafe.Add(a, uint32(L+16)))
	N = aH
s:
	if N != 0 {
		goto t
	}
	z = 0
	o = *(*int32)(unsafe.Add(a, uint32(d+84)))
	if o&4096 != 0 {
		A = z
		goto j
	}
	if o&512 != 0 {
		P = o
		goto u
	}
	O = d + 84
	*(*int32)(unsafe.Add(a, uint32(O))) = o | 256
	Fn2388(m, d)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aJ
u:
	if P&4096 != 0 {
		A = z
		goto j
	}
	Q = 1
	aK = Fn2917(m, d, Q, Q)
	a = m.M
	A = aK
j:
	if A < 0 {
		c = z
		goto a
	}
t:
	aL = *(*int32)(unsafe.Add(a, uint32(d+72)))
	if aL != 132 {
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aM == 19646544 {
		goto w
	}
v:
	aN = Fn2349(m, l0, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = aN
	c = 0
a:
	m.G0 = g + 16
	return c
n:
	aI = *(*int32)(unsafe.Add(a, uint32(d+132)))
	N = aI
	goto s
o:
	K = J
	goto p
q:
	L = J
	goto r
w:
	p = 1
	aO = m.G0
	q = aO - 16
	m.G0 = q
	aP = Fn2868(m, d, l1, q+12)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == p {
		b = 0
		goto e
	}
	if r&1 != 0 {
		goto x
	}
	b = r
e:
	m.G0 = q + 16
	if b != 0 {
		goto y
	}
	t = p
	j = 0
f:
	V = *(*int32)(unsafe.Add(a, uint32(d+84)))
	if V&4 == 0 {
		W = V
		goto z
	}
	aV = Fn2063(m, l0, l1, g+12)
	a = m.M
	if aV != 0 {
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+84)))
	W = aW
z:
	if W&16 == 0 {
		goto B
	}
	ae = l0 + -12
C:
	e = *(*int32)(unsafe.Add(a, uint32(ae)))
	if e == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
D:
	aZ = m.G0
	h = aZ - 16
	m.G0 = h
	F = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if F == 19614240 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(F+84)))
	if a0&536870912 != 0 {
		goto g
	}
	a1 = Fn2866(m, F, 19614240)
	a = m.M
	if a1 != 0 {
		goto g
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	G = -1
k:
	m.G0 = h + 16
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if G == 0 {
		goto E
	}
	if 1073741823 < x {
		goto l
	}
	at = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto l
	}
	Fn2323(m, e)
	a = m.M
l:
	n = 0
	if b == n {
		c = n
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		c = n
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	if av != 0 {
		c = n
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = n
	goto a
y:
	B = 0
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(S+86))))
	if aQ&2 == B {
		goto F
	}
	t = 0
	j = B
	goto f
x:
	s = r & -2
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < R {
		b = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = R + 1
	b = s
	goto e
F:
	C = *(*int32)(unsafe.Add(a, uint32(S+136)))
	if C == 0 {
		t = p
		j = B
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+140)))
	if aS == 0 {
		t = p
		j = C
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aU = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, b, l0, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = aU
	D = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		c = D
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		c = D
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = D
	goto a
b:
	if t != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	c = 1
	goto a
B:
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(E+144)))
	if u == 0 {
		goto b
	}
	if -1 < u {
		ac = u
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E+16)))
	aY = *(*int32)(unsafe.Add(a, uint32(E+20)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = aa >> 31
	ac = (aX+aY*(aa^ab-ab)+3)&-4 + u
H:
	ad = l0 + ac
	if ad == 0 {
		goto b
	}
	ae = ad
	goto C
A:
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if X == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = X
	k = 0
	if b == k {
		c = k
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		c = k
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		c = k
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = k
	goto a
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if a2 != 19646544 {
		goto I
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ag != -1 {
		ap = ag
		goto m
	}
I:
	ah = Fn2347(m, l1)
	a = m.M
	if ah != -1 {
		ap = ah
		goto m
	}
	i = Fn4477(m)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	if a3 == ai {
		goto J
	}
	Fn4456(m, i)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	G = -1
	goto k
m:
	a7 = Fn1934(m, e, l1, ap, h+12)
	a = m.M
	if a7 != -3 {
		goto K
	}
	v = 0
	w = -1
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	G = w
	goto k
J:
	aj = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aj != 19614240 {
		goto L
	}
	al = 17017318
	am = ai
M:
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	a6 = Fn4454(m, am, al, h)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto h
	}
	Fn2323(m, i)
	a = m.M
	goto h
L:
	a4 = Fn2866(m, aj, 19614240)
	a = m.M
	if a4 != 0 {
		goto N
	}
	ak = 17017359
O:
	a5 = *(*int32)(unsafe.Add(a, _consts[3]))
	al = ak
	am = a5
	goto M
N:
	ak = 17017318
	goto O
K:
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l == 0 {
		aq = 0
		v = aq
		w = aq
		goto i
	}
	ar = 1
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		v = l
		w = ar
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = as + 1
	v = l
	w = ar
	goto i
E:
	if 1073741823 < x {
		goto b
	}
	aw = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
	goto b
G:
	if j == 0 {
		goto P
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a9 = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, b, l0, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = a9
	H = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ax {
		c = H
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	if ay != 0 {
		c = H
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = H
	goto a
P:
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = b
		c = 0
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1
	az = 0
	bb = *(*int32)(unsafe.Add(a, _consts[27]))
	bc = Fn4454(m, bb, 17029700, g)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, _consts[27]))
	be = Fn4474(m, bd)
	a = m.M
	if be == az {
		goto c
	}
	bf = 0
	f = Fn4477(m)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, _consts[27]))
	bh = Fn4470(m, f, bg)
	a = m.M
	if bh == bf {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f+40)))
	if bi != 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if bj != 0 {
		goto d
	}
	bk = Fn2355(m, f, 19717060, l1)
	a = m.M
	if bk != 0 {
		goto Q
	}
	bl = Fn2355(m, f, 19717656, l0)
	a = m.M
	if bl == 0 {
		goto d
	}
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
R:
	c = az
	goto a
c:
	goto R
d:
	Fn4456(m, f)
	a = m.M
	goto c
}
func Fn2369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, c, U, a6, a7, a8, a9, b, ba, bb, bc, V, D, W, X, bd int32
	var Y, be, bf, Z, aa, t, ab, bg, ac, ad, bh, E, ae, af, u, ag int32
	var i, j, bi, bj, o, ah, F, bk, bl, bm, bn, bo, k, bp, bq, br int32
	var bs, G, ai, aj, ak, bt, v, bu, al, bv, am, bw, bx, H, by, I int32
	var l, bz, bA, bB, an, bC, bD, w, ao, ap, bE, bF, bG, J, x, K int32
	var y, bH, bI, aq, ar, L, p, bJ, bK, bL, as, bM, bN, bO, bP, bQ int32
	var d, bR, bS, bT, bU, bV, bW, at, au, bX, bY, bZ, av, aw, b0, ax int32
	var b1, z, A, b2, b3, ay, N, e, az, aA, aB, aC, aD, O, aE, b4 int32
	var aF, b5, P, b6, Q, aG, b7, q, b8, aH, aI, n, b9, aJ, aK, ca int32
	var aL, cb, aM, aN, cc, aO, R, aP, aQ, cd, r, S, ce, cf, cg, aR int32
	var aS, ch, T, B, aT, aU, g, aV, ci, cj, aW, ck, aX, cl, cm, cn int32
	var co, cp, cq, cr, cs, f, ct, cu, cv, cw, cx, cy, aY, aZ, h, C int32
	var cz, a0, a1, a2, a3, a4, s int32
	_, _, _, _, _, _ = a9, bn, bM, bZ, cc, cp
	a5 = m.G0
	c = a5 - 64
	m.G0 = c
	U = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if a6&16 != 0 {
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(U+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	a8 = *(*int32)(unsafe.Add(a, _consts[3]))
	a9 = Fn4454(m, a8, 17024118, c)
	a = m.M
	s = -1
c:
	m.G0 = c + 64
	return s
z:
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b+84))))
	if ba&2 == 0 {
		goto A
	}
	bb = *(*int32)(unsafe.Add(a, _consts[22]))
	bc = *(*int32)(unsafe.Add(a, uint32(b+180)))
	V = bc + -1
	D = bb + V*28
	W = D + 91548
	if 10 < uint32(V) {
		goto B
	}
	X = D + 97240
C:
	bd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[26])))
	if bd == b {
		goto D
	}
	Y = X
E:
	be = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	Z = be
F:
	if Z != 0 {
		goto G
	}
	aa = 0
	t = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if t&4096 != 0 {
		E = aa
		goto m
	}
	if t&512 != 0 {
		ac = t
		goto H
	}
	ab = b + 84
	*(*int32)(unsafe.Add(a, uint32(ab))) = t | 256
	Fn2388(m, b)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bg
H:
	if ac&4096 != 0 {
		E = aa
		goto m
	}
	ad = 1
	bh = Fn2917(m, b, ad, ad)
	a = m.M
	E = bh
m:
	if !(0 <= E) {
		s = -1
		goto c
	}
G:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae + 1
I:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 1
	u = c + 60
	ag = *(*int32)(unsafe.Add(a, _consts[22]))
	i = *(*int32)(unsafe.Add(a, uint32(b+192)))
	j = ag + (i^int32(uint32(l1)>>3))&4095*12
	bi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	if bi != i {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	if bj != l1 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	if o != 0 {
		goto K
	}
	F = 1
o:
	*(*int32)(unsafe.Add(a, uint32(u))) = F
p:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+60))
	v = bt & -2
	if v == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(v+4)))
	al = *(*int32)(unsafe.Add(a, uint32(bu+140)))
	if al == 0 {
		goto q
	}
	bv = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, v, l0, l2)
	a = m.M
	h = bv
a:
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if C&1 != 0 {
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(C)))
	a0 = cz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto r
	}
	Fn2323(m, C)
	a = m.M
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	if a2 != 0 {
		goto s
	}
	Fn2323(m, b)
	a = m.M
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < a3 {
		s = h
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = a4
	if a4 != 0 {
		s = h
		goto c
	}
	Fn2323(m, l1)
	a = m.M
	s = h
	goto c
A:
	bf = *(*int32)(unsafe.Add(a, uint32(b+132)))
	Z = bf
	goto F
B:
	X = W
	goto C
D:
	Y = W
	goto E
n:
	if i != 0 {
		k = i
		goto d
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(b+206))))
	if 999 < uint32(bk) {
		k = i
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bl != 19646544 {
		k = i
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < bm {
		k = i
		goto d
	}
	bn = Fn2851(m, ag, b)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b+192)))
	k = bo
d:
	bp = Fn2871(m, b, l1, u)
	a = m.M
	if -1 < bp {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	goto p
K:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(ah < 1073741824) {
		F = o | 1
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	F = o
	goto o
L:
	if k == 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bq != 19646544 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < br {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29]))) = bs & -2
	G = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai + 1
M:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30]))) = l1
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ak
	if ak != 0 {
		goto b
	}
	Fn2323(m, G)
	a = m.M
b:
	goto p
q:
	if l3 != 0 {
		goto N
	}
	am = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if am&4 == 0 {
		goto O
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+16)))
	H = l0 + bx
	by = int32(*(*uint8)(unsafe.Add(a, uint32(H+3))))
	if by != 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+-12)))
	if I != 0 {
		goto P
	}
	l = Fn2060(m, l0, l0)
	a = m.M
	if l != 0 {
		goto Q
	}
	x = -1
k:
	g = x
e:
	if -1 < g {
		h = g
		goto a
	}
	aV = 0
	ci = *(*int32)(unsafe.Add(a, _consts[31]))
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*int32)(unsafe.Add(a, uint32(cj+88)))
	if aW == aV {
		aX = aV
		goto R
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	aX = ck
R:
	cl = Fn4470(m, aX, ci)
	a = m.M
	if cl == 0 {
		h = g
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l1
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[27]))
	cp = Fn4454(m, co, 17029700, c+48)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, _consts[27]))
	cr = Fn4474(m, cq)
	a = m.M
	if cr == cn {
		goto f
	}
	cs = 0
	f = Fn4477(m)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, _consts[27]))
	cu = Fn4470(m, f, ct)
	a = m.M
	if cu == cs {
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(f+40)))
	if cv != 0 {
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if cw != 0 {
		goto g
	}
	cx = Fn2355(m, f, 19717060, l1)
	a = m.M
	if cx != 0 {
		goto S
	}
	cy = Fn2355(m, f, 19717656, l0)
	a = m.M
	if cy == 0 {
		goto g
	}
S:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto f
	}
	Fn2323(m, f)
	a = m.M
T:
	h = g
	goto a
N:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aG + 1
U:
	if l2 != 0 {
		goto V
	}
	b7 = m.G0
	q = b7 - 16
	m.G0 = q
	b8 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if b8 != 19646544 {
		goto W
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if aH != -1 {
		aQ = aH
		goto u
	}
W:
	aI = Fn2347(m, l1)
	a = m.M
	if aI != -1 {
		aQ = aI
		goto u
	}
	n = Fn4477(m)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aJ = *(*int32)(unsafe.Add(a, _consts[3]))
	if b9 == aJ {
		goto X
	}
	Fn4456(m, n)
	a = m.M
	r = -1
h:
	m.G0 = q + 16
	B = r
Y:
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < aT {
		g = B
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = aU
	if aU != 0 {
		g = B
		goto e
	}
	Fn2323(m, l3)
	a = m.M
	g = B
	goto e
O:
	if am&16 != 0 {
		L = -12
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(K+144)))
	if y == 0 {
		goto Z
	}
	if -1 < y {
		L = y
		goto v
	}
	bH = *(*int32)(unsafe.Add(a, uint32(K+16)))
	bI = *(*int32)(unsafe.Add(a, uint32(K+20)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ar = aq >> 31
	L = (bH+bI*(aq^ar-ar)+3)&-4 + y
v:
	p = l0 + L
	if p != 0 {
		goto aa
	}
Z:
	if v != 0 {
		goto ab
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+76)))
	bK = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	bL = *(*int32)(unsafe.Add(a, _consts[27]))
	if bJ == 232 {
		goto ac
	}
	as = 17029700
ad:
	bM = Fn4454(m, bL, as, c+16)
	a = m.M
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[27]))
	bP = Fn4474(m, bO)
	a = m.M
	if bP == bN {
		goto i
	}
	bQ = 0
	d = Fn4477(m)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, _consts[27]))
	bS = Fn4470(m, d, bR)
	a = m.M
	if bS == bQ {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if bT != 0 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if bU != 0 {
		goto j
	}
	bV = Fn2355(m, d, 19717060, l1)
	a = m.M
	if bV != 0 {
		goto ae
	}
	bW = Fn2355(m, d, 19717656, l0)
	a = m.M
	if bW == 0 {
		goto j
	}
ae:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto i
	}
	Fn2323(m, d)
	a = m.M
af:
	h = -1
	goto a
l:
	x = J
	goto k
t:
	bG = Fn2061(m, l0, H, l1, l2)
	a = m.M
	J = bG
	goto l
P:
	bE = *(*int32)(unsafe.Add(a, uint32(I+28)))
	if bE == H {
		goto t
	}
	bF = Fn2058(m, I, l1, l2)
	a = m.M
	x = bF
	goto k
Q:
	bz = *(*int32)(unsafe.Add(a, uint32(l+28)))
	bA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+16)))
	an = l0 + bB
	if bz != an {
		goto ag
	}
	bC = Fn2061(m, l0, an, l1, l2)
	a = m.M
	w = bC
ah:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		J = w
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		J = w
		goto l
	}
	Fn2323(m, l)
	a = m.M
	x = w
	goto k
ag:
	bD = Fn2058(m, l, l1, l2)
	a = m.M
	w = bD
	goto ah
aa:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if av != 0 {
		P = av
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+85))))
	if b0&2 == 0 {
		goto ai
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw+444)))
	if ax != 0 {
		goto aj
	}
ai:
	b1 = 0
	z = *(*int32)(unsafe.Add(a, _consts[22]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[32])))
	if A == b1 {
		goto ak
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[32]))) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[33]))) = b3 + -1
	Fn2386(m, A)
	a = m.M
	e = A
al:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[22]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+3836)))
	aC = aB + 4
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	O = e + -8
	*(*int32)(unsafe.Add(a, uint32(aD))) = O
	aE = e + -4
	b4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD | b4&3
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(e+28))) = az
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = az
	aF = aA + 3824
	b5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = aB
	*(*int32)(unsafe.Add(a, uint32(aC))) = O
	P = e
w:
	b6 = Fn2058(m, P, l1, l2)
	a = m.M
	Q = b6
x:
	g = Q
	goto e
ab:
	bX = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	bY = *(*int32)(unsafe.Add(a, _consts[27]))
	bZ = Fn4454(m, bY, 16780030, c+32)
	a = m.M
	h = -1
	goto a
ac:
	as = 16817364
	goto ad
i:
	goto af
j:
	Fn4456(m, d)
	a = m.M
	goto i
aj:
	N = Fn2062(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		P = N
		goto w
	}
	Q = -1
	goto x
ak:
	ay = Fn4588(m, 19611248)
	a = m.M
	if ay != 0 {
		e = ay
		goto al
	}
	Fn1928(m, 19614452)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	Q = -1
	goto x
V:
	S = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(S+87))))
	if ce&32 != 0 {
		goto am
	}
	if S == 19614240 {
		goto an
	}
	cf = Fn2866(m, S, 19614240)
	a = m.M
	if cf == 0 {
		goto ao
	}
an:
	cg = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, cg, 16789825)
	a = m.M
	T = -1
y:
	B = T
	goto Y
u:
	cd = Fn1970(m, l3, l1, aQ)
	a = m.M
	r = cd
	goto h
X:
	aK = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if aK != 19614240 {
		goto ap
	}
	aM = 17017318
	aN = aJ
aq:
	*(*int32)(unsafe.Add(a, uint32(q))) = l1
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n
	cc = Fn4454(m, aN, aM, q)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aO {
		r = -1
		goto h
	}
	R = -1
	aP = aO + R
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	if aP != 0 {
		r = R
		goto h
	}
	Fn2323(m, n)
	a = m.M
	r = R
	goto h
ap:
	ca = Fn2866(m, aK, 19614240)
	a = m.M
	if ca != 0 {
		goto ar
	}
	aL = 17017359
as:
	cb = *(*int32)(unsafe.Add(a, _consts[3]))
	aM = aL
	aN = cb
	goto aq
ar:
	aL = 17017318
	goto as
am:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aR + 1
at:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aS {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aS + 1
au:
	ch = Fn1946(m, l3, l1, l2)
	a = m.M
	T = ch
	goto y
ao:
	Fn4503(m, 16937485, 2799)
	a = m.M
	T = -1
	goto y
f:
	goto T
g:
	Fn4456(m, f)
	a = m.M
	goto f
}
func Fn2431(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
			Fn2427(m, 21, 17037643, b)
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
	Fn2434(m, l0, l1, l2-c, l2)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn2434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	bz = *(*int32)(unsafe.Add(a, _consts[34]))
	if bz == by {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1+120)))
	if bA != 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, _consts[35]))
	if bB == 17089216 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, _consts[36]))
	if bC != 0 {
		goto p
	}
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = 1
	*(*int32)(unsafe.Add(a, _consts[37])) = 19624704
	Fn2496(m, 19624796)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, _consts[38]))
	B = bE
q:
	if 0 < B {
		ae = B
		goto r
	}
	Fn2448(m, 19624796)
	a = m.M
	ad = 16
	*(*int32)(unsafe.Add(a, _consts[38])) = ad
	ae = ad
r:
	af = (16 - ae) << 2
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[39])))
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[39]))) = ah
	bF = *(*int32)(unsafe.Add(a, _consts[38]))
	C = bF + -1
	*(*int32)(unsafe.Add(a, _consts[38])) = C
	if ag == ah {
		B = C
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = ag
	D = C
s:
	if 0 < D {
		aj = D
		goto t
	}
	Fn2448(m, 19624796)
	a = m.M
	ai = 16
	*(*int32)(unsafe.Add(a, _consts[38])) = ai
	aj = ai
t:
	ak = (16 - aj) << 2
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[39])))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[39]))) = am
	bG = *(*int32)(unsafe.Add(a, _consts[38]))
	E = bG + -1
	*(*int32)(unsafe.Add(a, _consts[38])) = E
	if al == am {
		D = E
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = al
	F = E
u:
	if 0 < F {
		ao = F
		goto v
	}
	Fn2448(m, 19624796)
	a = m.M
	an = 16
	*(*int32)(unsafe.Add(a, _consts[38])) = an
	ao = an
v:
	ap = (16 - ao) << 2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[39])))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[39]))) = ar
	bH = *(*int32)(unsafe.Add(a, _consts[38]))
	as = bH + -1
	*(*int32)(unsafe.Add(a, _consts[38])) = as
	if aq == ar {
		F = as
		goto u
	}
	bI = 0
	*(*int64)(unsafe.Add(a, _consts[41])) = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = aq
p:
	at = *(*int32)(unsafe.Add(a, _consts[43]))
	if at == 1 {
		goto f
	}
	if at == 19624704 {
		goto f
	}
	bJ = 19927864
	au = 10000
	G = 0
w:
	H = *(*int32)(unsafe.Add(a, _consts[44]))
	if H != 0 {
		goto x
	}
	av = 1
y:
	*(*int32)(unsafe.Add(a, _consts[44])) = av
	if H == 0 {
		goto z
	}
	aw = G + -1
	if uint32(G) < 2 {
		goto A
	}
	bK = Fn9168(m)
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
	Fn2427(m, 21, 17037361, 0)
	a = m.M
z:
	bM = 0
	I = *(*int32)(unsafe.Add(a, _consts[43]))
	if I != 0 {
		goto E
	}
	az = 19624704
F:
	*(*int32)(unsafe.Add(a, _consts[43])) = az
	if I != 0 {
		goto G
	}
	Fn2493(m)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(bN) < 2 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 1
G:
	bO = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = bO
f:
	bP = Fn2494(m)
	a = m.M
	if bP != 0 {
		goto H
	}
	bQ = 0
	cQ = *(*int64)(unsafe.Add(a, _consts[45]))
	ac = cQ + 1
	*(*int64)(unsafe.Add(a, _consts[45])) = ac
	cR = *(*int64)(unsafe.Add(a, _consts[46]))
	z = cR
I:
	if ac <= z {
		goto J
	}
	bR = 0
	A = *(*int64)(unsafe.Add(a, _consts[46]))
	if A == z {
		goto K
	}
	bx = A
L:
	*(*int64)(unsafe.Add(a, _consts[46])) = bx
	if A != z {
		z = A
		goto I
	}
J:
	bS = 0
	cS = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, _consts[47])) = cS + 1
	bT = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = bT + 1
H:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[35]))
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
	if b9 != 19624704 {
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
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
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
	cT = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, _consts[50])) = cT + base.I64_extend_i32_u(bo)
	cU = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, _consts[51])) = cU + 1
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
	bL = Fn9187(m, 0)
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
	aB = *(*int32)(unsafe.Add(a, _consts[52]))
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
	b2 = *(*int32)(unsafe.Add(a, uint32(aD<<2)+uint32(_consts[53])))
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
	*(*int32)(unsafe.Add(a, uint32(l1+120))) = 19624704
al:
	N = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(r)))
	b7 = Fn2520(m, l1, r, N, N, b6+20)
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
	b5 = Fn2446(m, l1, 1)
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
	Fn2434(m, d, g, l3-V, l3)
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
	Fn2432(m, d)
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
	Fn2485(m, Q, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	S = cp + 20
	cq = Fn2486(m, d, S)
	a = m.M
	j = (b + 123) & -4194304
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if a0 != 0 {
		goto as
	}
	Fn2487(m, j, S)
	a = m.M
	goto i
S:
	aW = 32
	goto T
as:
	cr = *(*int32)(unsafe.Add(a, uint32(j+80)))
	if a0 == cr {
		Fn2488(m, j, S)
		a = m.M
		goto i
	}
	Fn2489(m, j, 0)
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
	Fn2427(m, 21, 17037643, k)
	a = m.M
	T = 0
	goto l
ap:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if cy&1 == 0 {
		goto m
	}
	Fn2433(m, d)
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
	Fn2427(m, 21, 17037643, l)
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
	Fn2427(m, 21, 17037643, n)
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
func Fn2482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn2679(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, t, L, N, O, P, aW, aX, Q, R, aY, aZ, S, u, v, a0 int32
	var g, a1, T, l, a2, a3, b, U, w, a4, V, a5, a6, a7, W, a8 int32
	var a9, ba, n, X, Y, Z, aa, ab, ac, ad, x, ae, bb, af, bc, o int32
	var ag, y, ah, ai, aj, ak, bd, be, al, am, bf, bg, an, z, A, bh int32
	var h, bi, ao, p, bj, bk, f, bl, q, ap, B, aq, ar, as, at, bm int32
	var bn, au, av, bo, bp, aw, C, D, bq, i, br, ax, r, bs, bt, c int32
	var E, F, bu, ay, bv, bw, bx, az, by, bz, bA, s, aA, aB, aC, d int32
	var aD, aE, aF, aG, aH, G, aI, bB, aJ, bC, bD, aK, aL, H, aM, bE int32
	var I, J, j, aN, bF, bG, bH, aO, aP, aQ, K, bI, aR, aS, aT, aU int32
	var bJ, bK, bL, aV, bM, bN, e int32
	if l0 == 19635216 {
		goto h
	}
	k = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	L = 1
	N = int32(uint32(t)>>14)&L + base.B2i32(t&24 != k)
	O = 3
	P = N << (uint(O) % 32)
	aW = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aX = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Q = (aW + aX*L + O) & -4
	if t&4 == k {
		u = Q
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	aY = *(*int32)(unsafe.Add(a, uint32(R+16)))
	aZ = *(*int32)(unsafe.Add(a, uint32(R+12)))
	S = aY + aZ
	u = Q + S<<2 + (S+3)&-4 + 4
i:
	v = Fn2589(m, u+P)
	a = m.M
	if v != 0 {
		goto j
	}
	a0 = Fn4493(m)
	a = m.M
	b = a0
k:
	if b == 0 {
		e = k
		goto a
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = U
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	if l1 == U {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if w == 19634640 {
		goto b
	}
	if w == 19635216 {
		goto b
	}
	a4 = Fn2866(m, w, 19634640)
	a = m.M
	if a4 != 0 {
		goto b
	}
	V = l1 + 4
	a5 = *(*int32)(unsafe.Add(a, uint32(V)))
	a6 = Fn2866(m, a5, 19635216)
	a = m.M
	if a6 == 0 {
		goto l
	}
b:
	a7 = Fn2697(m, b, l1)
	a = m.M
	n = a7
c:
	if n == 0 {
		goto g
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		e = X
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		e = X
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return e
h:
	if l1 != 0 {
		goto m
	}
	o = 0
	ag = 19635216
	y = *(*int32)(unsafe.Add(a, _consts[54]))
	ah = 1
	ai = int32(uint32(y)>>14)&ah + base.B2i32(y&24 != o)
	aj = 3
	ak = ai << (uint(aj) % 32)
	bd = *(*int32)(unsafe.Add(a, _consts[55]))
	be = *(*int32)(unsafe.Add(a, _consts[56]))
	al = (bd + be*ah + aj) & -4
	if y&4 == o {
		z = al
		goto n
	}
	am = *(*int32)(unsafe.Add(a, _consts[57]))
	bf = *(*int32)(unsafe.Add(a, uint32(am+16)))
	bg = *(*int32)(unsafe.Add(a, uint32(am+12)))
	an = bf + bg
	z = al + an<<2 + (an+3)&-4 + 4
n:
	A = Fn2589(m, z+ak)
	a = m.M
	if A != 0 {
		goto o
	}
	bh = Fn4493(m)
	a = m.M
	f = bh
p:
	if f == 0 {
		e = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(f+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(f+20))) = f + 32
	*(*int32)(unsafe.Add(a, uint32(f+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(f+8))) = 0
	d = f
q:
	aD = *(*int32)(unsafe.Add(a, _consts[22]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+3836)))
	aF = 4
	aG = aE + aF
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	G = d + -8
	*(*int32)(unsafe.Add(a, uint32(aH))) = G
	aI = d + -4
	bB = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH | bB&3
	aJ = aD + 3824
	bC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bC + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = aE
	*(*int32)(unsafe.Add(a, uint32(aG))) = G
	bD = *(*int32)(unsafe.Add(a, uint32(d+aF)))
	if bD != 19635216 {
		e = d
		goto a
	}
	aK = d + 16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL < 0 {
		goto d
	}
	H = 0
	aM = aL
r:
	bE = *(*int32)(unsafe.Add(a, uint32(d+20)))
	I = bE + H<<3
	J = H
s:
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	if j == 0 {
		goto t
	}
	if j != 19635428 {
		goto u
	}
t:
	aN = J + 1
	if aN <= aM {
		I = I + 8
		J = aN
		goto s
	}
d:
	aQ = -4
	K = d + aQ
	bI = *(*int32)(unsafe.Add(a, uint32(K)))
	aR = bI & aQ
	aS = d + -8
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT
	aU = aT + 4
	bJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bJ&3 | aR
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(aS))) = bK
	bL = *(*int32)(unsafe.Add(a, _consts[22]))
	aV = bL + 3824
	bM = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bM + -1
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bN & 1
	e = d
	goto a
j:
	if N == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
v:
	g = v + P
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if a1&64 == 0 {
		goto w
	}
	Fn4586(m, g)
	a = m.M
w:
	T = u + -8
	if T == 0 {
		goto x
	}
	base.MemoryFill(m, g+8, int32(0), T)
x:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = l0
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if a2 != 0 {
		goto y
	}
	if 1073741823 < l {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
z:
	Fn2386(m, g)
	a = m.M
A:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if a3&4 == 0 {
		goto B
	}
	Fn2054(m, g, l0)
	a = m.M
B:
	b = g
	goto k
y:
	if 1073741823 < l {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
C:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = k
	goto A
g:
	aa = *(*int32)(unsafe.Add(a, _consts[22]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+3836)))
	ac = ab + 4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	x = b + -8
	*(*int32)(unsafe.Add(a, uint32(ad))) = x
	ae = b + -4
	bb = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad | bb&3
	af = aa + 3824
	bc = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bc + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac))) = x
	return b
l:
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == 19611248 {
		a8 = Fn2698(m, b, l1)
		a = m.M
		n = a8
		goto c
	}
	if W == 19614240 {
		a9 = Fn2698(m, b, l1)
		a = m.M
		n = a9
		goto c
	}
	ba = Fn2699(m, b, l1)
	a = m.M
	n = ba
	goto c
m:
	bl = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bl == 19635216 {
		goto D
	}
	q = 0
	ap = 19635216
	B = *(*int32)(unsafe.Add(a, _consts[54]))
	aq = 1
	ar = int32(uint32(B)>>14)&aq + base.B2i32(B&24 != q)
	as = 3
	at = ar << (uint(as) % 32)
	bm = *(*int32)(unsafe.Add(a, _consts[55]))
	bn = *(*int32)(unsafe.Add(a, _consts[56]))
	au = (bm + bn*aq + as) & -4
	if B&4 == q {
		C = au
		goto E
	}
	av = *(*int32)(unsafe.Add(a, _consts[57]))
	bo = *(*int32)(unsafe.Add(a, uint32(av+16)))
	bp = *(*int32)(unsafe.Add(a, uint32(av+12)))
	aw = bo + bp
	C = au + aw<<2 + (aw+3)&-4 + 4
E:
	D = Fn2589(m, C+at)
	a = m.M
	if D != 0 {
		goto F
	}
	bq = Fn4493(m)
	a = m.M
	c = bq
G:
	if c == 0 {
		e = q
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c+96))) = E
	*(*int64)(unsafe.Add(a, uint32(c+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if F == 19634640 {
		goto e
	}
	if F == 19635216 {
		goto e
	}
	bu = Fn2866(m, F, 19634640)
	a = m.M
	if bu != 0 {
		goto e
	}
	ay = l1 + 4
	bv = *(*int32)(unsafe.Add(a, uint32(ay)))
	bw = Fn2866(m, bv, 19635216)
	a = m.M
	if bw == 0 {
		goto H
	}
e:
	bx = Fn2697(m, c, l1)
	a = m.M
	s = bx
f:
	if s != 0 {
		goto I
	}
	d = c
	goto q
o:
	if ai == 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
J:
	h = A + ak
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if bi&64 == 0 {
		goto K
	}
	Fn4586(m, h)
	a = m.M
K:
	ao = z + -8
	if ao == 0 {
		goto L
	}
	base.MemoryFill(m, h+8, int32(0), ao)
L:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = ag
	p = *(*int32)(unsafe.Add(a, _consts[59]))
	bj = *(*int32)(unsafe.Add(a, _consts[56]))
	if bj != 0 {
		goto M
	}
	if 1073741823 < p {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = p + 1
N:
	Fn2386(m, h)
	a = m.M
O:
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if bk&4 == 0 {
		goto P
	}
	Fn2054(m, h, ag)
	a = m.M
P:
	f = h
	goto p
M:
	if 1073741823 < p {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = p + 1
Q:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = o
	goto O
D:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aC <= 1073741823 {
		goto R
	}
	return l1
F:
	if ar == 0 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(D))) = 0
S:
	i = D + at
	br = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if br&64 == 0 {
		goto T
	}
	Fn4586(m, i)
	a = m.M
T:
	ax = C + -8
	if ax == 0 {
		goto U
	}
	base.MemoryFill(m, i+8, int32(0), ax)
U:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = ap
	r = *(*int32)(unsafe.Add(a, _consts[59]))
	bs = *(*int32)(unsafe.Add(a, _consts[56]))
	if bs != 0 {
		goto V
	}
	if 1073741823 < r {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = r + 1
W:
	Fn2386(m, i)
	a = m.M
X:
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if bt&4 == 0 {
		goto Y
	}
	Fn2054(m, i, ap)
	a = m.M
Y:
	c = i
	goto G
V:
	if 1073741823 < r {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = r + 1
Z:
	Fn2386(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = q
	goto X
I:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		e = E
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		e = E
		goto a
	}
	Fn2323(m, c)
	a = m.M
	return 0
H:
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az == 19611248 {
		by = Fn2698(m, c, l1)
		a = m.M
		s = by
		goto f
	}
	if az == 19614240 {
		bz = Fn2698(m, c, l1)
		a = m.M
		s = bz
		goto f
	}
	bA = Fn2699(m, c, l1)
	a = m.M
	s = bA
	goto f
R:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC + 1
	return l1
u:
	bF = Fn4585(m, j)
	a = m.M
	if bF == 0 {
		goto aa
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bG != 19637168 {
		e = d
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j+-8)))
	if bH != 0 {
		e = d
		goto a
	}
aa:
	aO = J + 1
	aP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aO <= aP {
		H = aO
		aM = aP
		goto r
	}
	goto d
	goto d
}
func Fn2887(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a int32
	switch l1&65535 + -5 {
	case 0:
		a = 376
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 13:
		goto n
	case 14:
		goto o
	case 15:
		goto p
	case 16:
		goto q
	case 17:
		goto r
	case 18:
		goto s
	case 19:
		goto t
	case 20:
		goto u
	case 21:
		goto v
	case 22:
		goto w
	case 23:
		goto x
	case 24:
		goto y
	case 25:
		goto z
	case 26:
		goto A
	case 27:
		goto B
	case 28:
		goto C
	case 29:
		goto D
	case 30:
		goto E
	case 31:
		goto F
	case 32:
		goto G
	case 33:
		goto H
	case 34:
		goto I
	case 35:
		goto J
	case 36:
		goto K
	case 37:
		goto L
	case 38:
		goto M
	case 39:
		goto N
	case 40:
		goto O
	case 41:
		goto P
	case 42:
		goto Q
	case 43:
		goto R
	case 44:
		goto S
	case 45:
		goto T
	case 46:
		goto U
	case 47:
		goto V
	case 48:
		goto W
	case 49:
		goto X
	case 50:
		goto Y
	case 51:
		goto Z
	case 52:
		goto aa
	case 53:
		goto ab
	case 54:
		goto ac
	case 55:
		goto ad
	case 56:
		goto ae
	case 57:
		goto af
	case 58:
		goto ag
	case 59:
		goto ah
	case 60:
		goto ai
	case 61:
		goto aj
	case 62:
		goto ak
	case 63:
		goto al
	case 64:
		goto am
	case 65:
		goto an
	case 66:
		goto ao
	case 67:
		goto ap
	case 68:
		goto aq
	case 69:
		goto ar
	case 70:
		goto as
	case 71:
		goto at
	case 72:
		goto au
	case 73:
		goto av
	case 74:
		goto aw
	case 75:
		goto ax
	case 76:
		goto ay
	case 77:
		goto az
	default:
	case 83:
		goto aA
	case 84:
		goto aB
	case 85:
		goto aC
	case 86:
		goto aD
	}
aE:
	return
a:
	*(*int32)(unsafe.Add(b, uint32(l0+a))) = l2
	goto aE
aD:
	a = 372
	goto a
aC:
	a = 380
	goto a
aB:
	a = 428
	goto a
aA:
	a = 424
	goto a
az:
	a = 200
	goto a
ay:
	a = 224
	goto a
ax:
	a = 196
	goto a
aw:
	a = 220
	goto a
av:
	a = 216
	goto a
au:
	a = 212
	goto a
at:
	a = 368
	goto a
as:
	a = 364
	goto a
ar:
	a = 160
	goto a
aq:
	a = 124
	goto a
ap:
	a = 120
	goto a
ao:
	a = 92
	goto a
an:
	a = 68
	goto a
am:
	a = 76
	goto a
al:
	a = 36
	goto a
ak:
	a = 100
	goto a
aj:
	a = 44
	goto a
ai:
	a = 156
	goto a
ah:
	a = 116
	goto a
ag:
	a = 112
	goto a
af:
	a = 108
	goto a
ae:
	a = 164
	goto a
ad:
	a = 148
	goto a
ac:
	a = 60
	goto a
ab:
	a = 72
	goto a
aa:
	a = 32
	goto a
Z:
	a = 88
	goto a
Y:
	a = 140
	goto a
X:
	a = 136
	goto a
W:
	a = 188
	goto a
V:
	a = 24
	goto a
U:
	a = 96
	goto a
T:
	a = 64
	goto a
S:
	a = 168
	goto a
R:
	a = 128
	goto a
Q:
	a = 152
	goto a
P:
	a = 392
	goto a
O:
	a = 384
	goto a
N:
	a = 396
	goto a
M:
	a = 420
	goto a
L:
	a = 416
	goto a
K:
	a = 412
	goto a
J:
	a = 388
	goto a
I:
	a = 404
	goto a
H:
	a = 284
	goto a
G:
	a = 348
	goto a
F:
	a = 232
	goto a
E:
	a = 276
	goto a
D:
	a = 240
	goto a
C:
	a = 248
	goto a
B:
	a = 256
	goto a
A:
	a = 288
	goto a
z:
	a = 252
	goto a
y:
	a = 236
	goto a
x:
	a = 272
	goto a
w:
	a = 268
	goto a
v:
	a = 292
	goto a
u:
	a = 336
	goto a
t:
	a = 356
	goto a
s:
	a = 308
	goto a
r:
	a = 328
	goto a
q:
	a = 316
	goto a
p:
	a = 320
	goto a
o:
	a = 340
	goto a
n:
	a = 312
	goto a
m:
	a = 324
	goto a
l:
	a = 352
	goto a
k:
	a = 332
	goto a
j:
	a = 304
	goto a
i:
	a = 360
	goto a
h:
	a = 344
	goto a
g:
	a = 300
	goto a
f:
	a = 244
	goto a
e:
	a = 264
	goto a
d:
	a = 280
	goto a
c:
	a = 228
	goto a
b:
	a = 260
	goto a
}
func Fn2967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(i) <= 131070 {
		goto k
	}
	j = 0
l:
	aw = 0
	I = *(*int32)(unsafe.Add(a, _consts[22]))
	J = *(*int32)(unsafe.Add(a, uint32(l1+192)))
	if J == aw {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(I+J&4095<<2)+uint32(_consts[61]))) = 0
m:
	if j == 0 {
		goto n
	}
	K = l1 + 206
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	ay = ax + 1
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(I+j&4095<<2)+uint32(_consts[61]))) = l1
n:
	*(*int32)(unsafe.Add(a, uint32(l1+192))) = j
i:
	if l2 == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[62])))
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
	aR = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[63]))) = aR + 1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[64]))) = l1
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
	y = Fn2917(m, l1, l3, ac)
	a = m.M
	if -1 < y {
		goto a
	}
	aD = Fn2834(m, l0, l1)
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
	if g == 19619644 {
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
	aG = *(*int32)(unsafe.Add(a, _consts[22]))
	aH = Fn2834(m, aG, g)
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
	*(*int32)(unsafe.Add(a, uint32(af))) = 19619644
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
	aS = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[63]))) = aS + -1
	if l3 == 0 {
		goto C
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[64]))) = an
	*(*int32)(unsafe.Add(a, uint32(aj))) = an
C:
	if l2 == 0 {
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[62]))) = aL + -1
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
	aQ = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[63]))) = aQ + 1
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
	p = *(*int32)(unsafe.Add(a, _consts[60]))
	if p == i {
		goto J
	}
	H = p
K:
	*(*int32)(unsafe.Add(a, _consts[60])) = H
	if p != i {
		goto j
	}
	goto I
J:
	H = G
	goto K
o:
	q = l0 + 97520
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[65]))))
	if r != 0 {
		goto L
	}
	N = 1
M:
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[65]))) = uint8(N)
	if r != 0 {
		az = Fn5057(m, q, -1, 1)
		a = m.M
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	k = 1
	t = s + k
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66]))) = t
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[65]))))
	aA = base.B2i32(l == k)
	if l == k {
		goto N
	}
	O = l
O:
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[65]))) = uint8(O)
	P = 97240
	if l == k {
		f = s
		u = P
		v = t
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[65]))))
	if Q&1 == 0 {
		goto f
	}
	e = Q
P:
	if e&2 == 0 {
		goto Q
	}
	Fn5157(m, q, 1905, q)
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
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	goto f
Q:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[65]))))
	aB = base.B2i32(b == e&255)
	if b == e&255 {
		goto T
	}
	R = b
U:
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[65]))) = uint8(R)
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
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[65]))))
	if E != 0 {
		goto V
	}
	ao = 1
W:
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[65]))) = uint8(ao)
	if E != 0 {
		aM = Fn5057(m, D, -1, 1)
		a = m.M
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[67])))
	ap = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[67]))) = ap
	if ap != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66]))) = 0
X:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[65]))))
	aO = base.B2i32(o == 1)
	if o == 1 {
		goto Y
	}
	aq = o
Z:
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[65]))) = uint8(aq)
	if o == 1 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[65]))))
	if ar&1 == 0 {
		goto g
	}
	h = ar
aa:
	if h&2 == 0 {
		goto ab
	}
	Fn5157(m, D, 1905, D)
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
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	goto g
ab:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[65]))))
	aP = base.B2i32(d == h&255)
	if d == h&255 {
		goto ae
	}
	as = d
af:
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[65]))) = uint8(as)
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
func Fn3020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bp = *(*int32)(unsafe.Add(a, _consts[3]))
	bq = Fn4454(m, bp, 17027123, u)
	a = m.M
	c = -1
a:
	m.G0 = u + 16
	return c
x:
	if U&2 == 0 {
		goto y
	}
	br = *(*int32)(unsafe.Add(a, _consts[22]))
	bs = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	V = bs + -1
	v = br + V*28
	W = v + 91548
	if 10 < uint32(V) {
		goto z
	}
	X = v + 97240
A:
	bt = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[26])))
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
	k = Fn3310(m, 16941258)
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
	Fn2323(m, b)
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
	bx = 19699116
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if by&32 != 0 {
		goto J
	}
	if z == 19614240 {
		goto K
	}
	bz = Fn2866(m, z, 19614240)
	a = m.M
	if bz == 0 {
		goto L
	}
K:
	bA = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bA, 16789825)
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
	Fn2323(m, b)
	a = m.M
	c = J
	goto a
E:
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if w == 19614240 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(w+84)))
	if bu&536870912 != 0 {
		goto g
	}
	bv = Fn2866(m, w, 19614240)
	a = m.M
	if bv != 0 {
		goto g
	}
	Fn4503(m, 16937485, 5251)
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
	Fn2323(m, k)
	a = m.M
p:
	x = ab
	goto F
g:
	bw = Fn1989(m, b, k)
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
	Fn2323(m, b)
	a = m.M
	c = O
	goto a
H:
	if l1 == 0 {
		goto Q
	}
	bO = 19699152
	E = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if bP&32 != 0 {
		goto R
	}
	if E == 19614240 {
		goto S
	}
	bQ = Fn2866(m, E, 19614240)
	a = m.M
	if bQ == 0 {
		goto T
	}
S:
	bR = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bR, 16789825)
	a = m.M
	F = -1
q:
	N = F
	goto h
I:
	B = 19699116
	bC = m.G0
	l = bC - 16
	m.G0 = l
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if bD&32 != 0 {
		goto U
	}
	if C == 19614240 {
		goto V
	}
	bE = Fn2866(m, C, 19614240)
	a = m.M
	if bE == 0 {
		goto W
	}
V:
	bF = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bF, 16855102)
	a = m.M
	e = -1
b:
	m.G0 = l + 16
	if e != 0 {
		aI = e
		goto M
	}
	bN = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, bN, 16941258)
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
	Fn2323(m, b)
	a = m.M
	c = D
	goto a
J:
	ag = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = ag + 1
X:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ah {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah + 1
Y:
	bB = Fn1946(m, b, bx, l1)
	a = m.M
	A = bB
	goto o
L:
	Fn4503(m, 16937485, 2799)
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
	Fn4503(m, 16937485, 3288)
	a = m.M
	e = -1
	goto b
Z:
	bH = *(*int32)(unsafe.Add(a, _consts[69]))
	if bH != 19646544 {
		goto aa
	}
	ai = *(*int32)(unsafe.Add(a, _consts[70]))
	if ai != -1 {
		ar = ai
		goto r
	}
aa:
	aj = Fn2347(m, B)
	a = m.M
	if aj != -1 {
		ar = aj
		goto r
	}
	d = Fn4477(m)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	if bI == ak {
		goto ab
	}
	Fn4456(m, d)
	a = m.M
i:
	e = -1
	goto b
r:
	bM = Fn1978(m, b, B, ar, 0)
	a = m.M
	e = bM
	goto b
ab:
	al = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if al != 19614240 {
		goto ac
	}
	an = 17017318
	ao = ak
ad:
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	bL = Fn4454(m, ao, an, l)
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
	Fn2323(m, d)
	a = m.M
	goto i
ac:
	bJ = Fn2866(m, al, 19614240)
	a = m.M
	if bJ != 0 {
		goto ae
	}
	am = 17017359
af:
	bK = *(*int32)(unsafe.Add(a, _consts[3]))
	an = am
	ao = bK
	goto ad
ae:
	am = 17017318
	goto af
Q:
	G = 19699152
	bT = m.G0
	n = bT - 16
	m.G0 = n
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if bU&32 != 0 {
		goto ag
	}
	if H == 19614240 {
		goto ah
	}
	bV = Fn2866(m, H, 19614240)
	a = m.M
	if bV == 0 {
		goto ai
	}
ah:
	bW = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bW, 16855102)
	a = m.M
	g = -1
c:
	m.G0 = n + 16
	if g != 0 {
		N = g
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, b4, 16941258)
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
	Fn2323(m, b)
	a = m.M
	c = I
	goto a
R:
	au = *(*int32)(unsafe.Add(a, _consts[71]))
	if 1073741823 < au {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = au + 1
aj:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = av + 1
ak:
	bS = Fn1946(m, b, bO, l1)
	a = m.M
	F = bS
	goto q
T:
	Fn4503(m, 16937485, 2799)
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
	Fn4503(m, 16937485, 3288)
	a = m.M
	g = -1
	goto c
al:
	bY = *(*int32)(unsafe.Add(a, _consts[72]))
	if bY != 19646544 {
		goto am
	}
	aw = *(*int32)(unsafe.Add(a, _consts[73]))
	if aw != -1 {
		aF = aw
		goto s
	}
am:
	ax = Fn2347(m, G)
	a = m.M
	if ax != -1 {
		aF = ax
		goto s
	}
	f = Fn4477(m)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ay = *(*int32)(unsafe.Add(a, _consts[3]))
	if bZ == ay {
		goto an
	}
	Fn4456(m, f)
	a = m.M
j:
	g = -1
	goto c
s:
	b3 = Fn1978(m, b, G, aF, 0)
	a = m.M
	g = b3
	goto c
an:
	az = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if az != 19614240 {
		goto ao
	}
	aB = 17017318
	aC = ay
ap:
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	b2 = Fn4454(m, aC, aB, n)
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
	Fn2323(m, f)
	a = m.M
	goto j
ao:
	b0 = Fn2866(m, az, 19614240)
	a = m.M
	if b0 != 0 {
		goto aq
	}
	aA = 17017359
ar:
	b1 = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = aA
	aC = b1
	goto ap
aq:
	aA = 17017318
	goto ar
N:
	K = 19699152
	b5 = m.G0
	o = b5 - 16
	m.G0 = o
	L = *(*int32)(unsafe.Add(a, uint32(b+4)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if b6&32 != 0 {
		goto as
	}
	if L == 19614240 {
		goto at
	}
	b7 = Fn2866(m, L, 19614240)
	a = m.M
	if b7 == 0 {
		goto au
	}
at:
	b8 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, b8, 16855102)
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
	Fn4503(m, 16937485, 3288)
	a = m.M
	p = -1
	goto d
av:
	ca = *(*int32)(unsafe.Add(a, _consts[72]))
	if ca != 19646544 {
		goto aw
	}
	aM = *(*int32)(unsafe.Add(a, _consts[73]))
	if aM != -1 {
		aV = aM
		goto t
	}
aw:
	aN = Fn2347(m, K)
	a = m.M
	if aN != -1 {
		aV = aN
		goto t
	}
	h = Fn4477(m)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aO = *(*int32)(unsafe.Add(a, _consts[3]))
	if cb == aO {
		goto ax
	}
	Fn4456(m, h)
	a = m.M
k:
	p = -1
	goto d
t:
	cf = Fn1978(m, b, K, aV, 0)
	a = m.M
	p = cf
	goto d
ax:
	aP = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aP != 19614240 {
		goto ay
	}
	aR = 17017318
	aS = aO
az:
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h
	ce = Fn4454(m, aS, aR, o)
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
	Fn2323(m, h)
	a = m.M
	goto k
ay:
	cc = Fn2866(m, aP, 19614240)
	a = m.M
	if cc != 0 {
		goto aA
	}
	aQ = 17017359
aB:
	cd = *(*int32)(unsafe.Add(a, _consts[3]))
	aR = aQ
	aS = cd
	goto az
aA:
	aQ = 17017318
	goto aB
P:
	P = 19699076
	cg = m.G0
	q = cg - 16
	m.G0 = q
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if ch&32 != 0 {
		goto aC
	}
	if Q == 19614240 {
		goto aD
	}
	ci = Fn2866(m, Q, 19614240)
	a = m.M
	if ci == 0 {
		goto aE
	}
aD:
	cj = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, cj, 16855102)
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
	Fn2854(m, l0)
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
	Fn2323(m, b)
	a = m.M
	c = R
	goto a
aF:
	S = 19699040
	cs = m.G0
	s = cs - 16
	m.G0 = s
	T = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if ct&32 != 0 {
		goto aH
	}
	if T == 19614240 {
		goto aI
	}
	cu = Fn2866(m, T, 19614240)
	a = m.M
	if cu == 0 {
		goto aJ
	}
aI:
	cv = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, cv, 16855102)
	a = m.M
	t = -1
f:
	m.G0 = s + 16
	cD = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if cD == 0 {
		goto aK
	}
	Fn2854(m, l0)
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
	Fn2323(m, b)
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
	Fn4503(m, 16937485, 3288)
	a = m.M
	r = -1
	goto e
aL:
	cl = *(*int32)(unsafe.Add(a, _consts[74]))
	if cl != 19646544 {
		goto aM
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[75]))
	if aZ != -1 {
		a8 = aZ
		goto v
	}
aM:
	a0 = Fn2347(m, P)
	a = m.M
	if a0 != -1 {
		a8 = a0
		goto v
	}
	i = Fn4477(m)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(i+4)))
	a1 = *(*int32)(unsafe.Add(a, _consts[3]))
	if cm == a1 {
		goto aN
	}
	Fn4456(m, i)
	a = m.M
l:
	r = -1
	goto e
v:
	cq = Fn1978(m, b, P, a8, 0)
	a = m.M
	r = cq
	goto e
aN:
	a2 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if a2 != 19614240 {
		goto aO
	}
	a4 = 17017318
	a5 = a1
aP:
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	cp = Fn4454(m, a5, a4, q)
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
	Fn2323(m, i)
	a = m.M
	goto l
aO:
	cn = Fn2866(m, a2, 19614240)
	a = m.M
	if cn != 0 {
		goto aQ
	}
	a3 = 17017359
aR:
	co = *(*int32)(unsafe.Add(a, _consts[3]))
	a4 = a3
	a5 = co
	goto aP
aQ:
	a3 = 17017318
	goto aR
aH:
	cw = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if cw != 0 {
		goto aS
	}
	t = 0
	goto f
aJ:
	Fn4503(m, 16937485, 3288)
	a = m.M
	t = -1
	goto f
aS:
	cx = *(*int32)(unsafe.Add(a, _consts[76]))
	if cx != 19646544 {
		goto aT
	}
	bb = *(*int32)(unsafe.Add(a, _consts[77]))
	if bb != -1 {
		bk = bb
		goto w
	}
aT:
	bc = Fn2347(m, S)
	a = m.M
	if bc != -1 {
		bk = bc
		goto w
	}
	j = Fn4477(m)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bd = *(*int32)(unsafe.Add(a, _consts[3]))
	if cy == bd {
		goto aU
	}
	Fn4456(m, j)
	a = m.M
m:
	t = -1
	goto f
w:
	cC = Fn1978(m, b, S, bk, 0)
	a = m.M
	t = cC
	goto f
aU:
	be = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if be != 19614240 {
		goto aV
	}
	bg = 17017318
	bh = bd
aW:
	*(*int32)(unsafe.Add(a, uint32(s))) = S
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
	cB = Fn4454(m, bh, bg, s)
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
	Fn2323(m, j)
	a = m.M
	goto m
aV:
	cz = Fn2866(m, be, 19614240)
	a = m.M
	if cz != 0 {
		goto aX
	}
	bf = 17017359
aY:
	cA = *(*int32)(unsafe.Add(a, _consts[3]))
	bg = bf
	bh = cA
	goto aW
aX:
	bf = 17017318
	goto aY
}
func Fn3230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	if cw != 19646544 {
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
	cX = Fn3231(m, l1, l2, l3, l4, c+8, 115, 60)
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
	cY = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, cY, 16845086)
	a = m.M
	b = o
	goto a
z:
	d = Fn2333(m, l1)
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
	Fn3299(m, cI, aR, l1, aS, l)
	a = m.M
	aT = l0 + 20
	cJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cJ + l
	aU = aS
	goto j
i:
	aQ = -1
	cG = Fn3247(m, l0, l, Q)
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
	Fn2323(m, d)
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
	Fn3299(m, cV, bh, d, bi, n)
	a = m.M
	bj = l0 + 20
	cW = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cW + n
	bk = bi
	goto n
m:
	bg = -1
	cT = Fn3247(m, l0, n, S)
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
	dO = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(T+-33) < 95 {
		goto ao
	}
	cu = 17024867
ap:
	dP = Fn4454(m, dO, cu, c)
	a = m.M
	b = o
	goto a
C:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if c0 == 0 {
		goto aq
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, c1, 16845131)
	a = m.M
	b = o
	goto a
D:
	cZ = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, cZ, 16845042)
	a = m.M
	b = o
	goto a
aq:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if c2 != 0 {
		c3 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, c3, 16845197)
		a = m.M
		b = o
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U == 61 {
		c4 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, c4, 16844989)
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
	Fn3438(m, dD, dE, k, E)
	a = m.M
aV:
	if au == 0 {
		goto aW
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0)))
	dG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Fn3438(m, dF, k+e+dG, au, E)
	a = m.M
aW:
	cr = l0 + 20
	dH = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = dH + k
	if e != 0 {
		dI = *(*int32)(unsafe.Add(a, uint32(l0)))
		dJ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		cs = 0
		dK = Fn3298(m, dI, dJ, l1, cs, e, cs)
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
	Fn3299(m, dg, bK, l1, bL, p)
	a = m.M
	bM = l0 + 20
	dh = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = dh + p
	bN = bL
	goto u
t:
	bJ = -1
	de = Fn3247(m, l0, p, V)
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
	dC = Fn3247(m, l0, i, at)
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
	cu = 17024922
	goto ap
}
func Fn3317(m *base.Module, l0 int32, l1 int32) int32 {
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
		H = 19697544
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
	ad = f<<5 + 19723380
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
	aN = Fn4493(m)
	a = m.M
	d = aN
b:
	if d != 0 {
		goto v
	}
	return 0
r:
	ad = f*24 + 19724404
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
	aU = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, aU, 16782867)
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
	c = Fn2589(m, o+h*2)
	a = m.M
	if c == 0 {
		aO = Fn4493(m)
		a = m.M
		d = aO
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19646544
	aj = *(*int32)(unsafe.Add(a, _consts[78]))
	if 1073741823 < aj {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = aj + 1
B:
	Fn2386(m, c)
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
	b = 19697544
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
	a7 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, a7, 16782917)
	a = m.M
	b = a6
	goto a
Q:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bf, 16782867)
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
		a8 = Fn4493(m)
		a = m.M
		b = a8
		goto a
	}
	e = Fn2589(m, t+k*(l1+1))
	a = m.M
	if e == 0 {
		a9 = Fn4493(m)
		a = m.M
		b = a9
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19646544
	aC = *(*int32)(unsafe.Add(a, _consts[78]))
	if 1073741823 < aC {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = aC + 1
R:
	Fn2386(m, e)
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
func Fn3377(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2323(m, N)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	h = 1
a:
	m.G0 = C + 16
	return h
p:
	e = Fn7427(m, l0)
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
	o = *(*int32)(unsafe.Add(a, _consts[22]))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[79])))
	if aL == aK {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
	aO = Fn3308(m, n, s, aM, aN, 0)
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
	Fn2323(m, e)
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
	bg = *(*int32)(unsafe.Add(a, _consts[3]))
	bh = Fn4454(m, bg, 16826462, C)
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
	Fn2323(m, e)
	a = m.M
	h = P
	goto a
C:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[82])))
	if Z != 0 {
		aP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
		aQ = Fn3339(m, n, s, Z, aP)
		a = m.M
		D = aQ
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[83])))
	aa = 1
	if j == 0 {
		O = aa
		goto h
	}
	aR = Fn9553(m, j, 17219112)
	a = m.M
	if aR == 0 {
		O = aa
		goto h
	}
	aS = Fn9553(m, j, 17219140)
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
	a0 = Fn9540(m, n)
	a = m.M
	if s == a0 {
		goto F
	}
E:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, a2, 16888779)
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
	aT = Fn9553(m, j, 17219204)
	a = m.M
	if aT == 0 {
		p = 3
		goto f
	}
	aU = Fn9553(m, j, 17219236)
	a = m.M
	if aU == 0 {
		p = 4
		goto f
	}
	aV = Fn9553(m, j, 17219264)
	a = m.M
	if aV == 0 {
		p = 5
		goto f
	}
	aW = Fn9553(m, j, 17219332)
	a = m.M
	if aW == 0 {
		p = 6
		goto f
	}
	aX = Fn9553(m, j, 17219388)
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
	a3 = Fn5822(m, n, c+44, c+40, c+36, 0, p)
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
	a9 = Fn4493(m)
	a = m.M
	k = 0
	goto d
K:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bc = Fn3305(m, ba, bb)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn2578(m, bd)
	a = m.M
	k = bc
	goto d
I:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, a8, 16844067)
	a = m.M
	k = a7
	goto d
J:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ac + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = a4
	*(*int32)(unsafe.Add(a, uint32(c))) = 16905258
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	t = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[84]))
	u = Fn909(m, a5, 16811068, c)
	a = m.M
	if u == t {
		k = t
		goto d
	}
	a6 = Fn4126(m, u)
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
	Fn2323(m, u)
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
	bu = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bu, 16842662)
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
	Fn2323(m, i)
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
func Fn3378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, t, aN, ad, K, u, aO, ae, v, w, aP, af, ag, aQ, ah, ai int32
	var L, aj, N, x, aR, ak, y, i, j, aS, O, P, al, am, an, aT int32
	var z, A, Q, R, aU, ao, ap, B, aV, aq, ar, S, as, T, C, aW int32
	var at, D, k, l, aX, U, V, au, av, aw, aY, E, F, W, X, aZ int32
	var G, ax, a0, ay, Y, az, a1, n, aA, aB, o, a2, p, aC, aD, q int32
	var a3, r, aE, aF, aG, s, a4, aH, f, c, d, a5, H, Z, a6, aI int32
	var aJ, aK, aa, ab, I, g, h, J, aL, a7, aM, ac, b int32
	e = -1
	switch l1 + e {
	default:
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	}
	if 255 < uint32(l3) {
		b = e
		goto a
	}
	if l4 < 1 {
		goto p
	}
	if 15 < l2 {
		goto q
	}
	if uint32(l0+l2) <= uint32(l0) {
		b = e
		goto a
	}
	t = 0
r:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+t))))
	if aN != l3&255 {
		goto s
	}
	return t
a:
	return b
q:
	az = 0
	if l0&3 == az {
		goto j
	}
	if l2 == 0 {
		goto j
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a1 != l3&255 {
		goto t
	}
	g = l0
	h = l2
c:
	J = g
	aL = h
u:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if a7 != l3&255 {
		goto v
	}
	ac = J
w:
	if ac == 0 {
		b = e
		goto a
	}
	return ac - l0
x:
	if l2 == 0 {
		goto k
	}
	G = l0
	ax = l2
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a0 != l3 {
		goto z
	}
	Y = G
A:
	if Y != 0 {
		goto B
	}
	return -1
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if l4 < 1 {
		goto C
	}
	if 15 < l2 {
		goto x
	}
	ao = -1
	ap = l0 + l2<<2
	if uint32(ap) <= uint32(l0) {
		b = ao
		goto a
	}
	B = 0
D:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	if aV != l3 {
		goto E
	}
	return B >> 2
m:
	if 65535 < uint32(l3) {
		b = e
		goto a
	}
	if l4 < 1 {
		goto F
	}
	aQ = Fn3379(m, l0, l2, l3&65535)
	a = m.M
	return aQ
p:
	if l2 < 16 {
		goto G
	}
	K = 0
	if l2 == K {
		v = K
		goto g
	}
	u = l2
H:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-1+u))))
	if aO == l3&255 {
		goto I
	}
	ae = u + -1
	if ae == 0 {
		v = K
		goto g
	}
	u = ae
	goto H
s:
	ad = t + 1
	if l2 != ad {
		t = ad
		goto r
	}
	b = e
	goto a
G:
	if uint32(l0+l2) <= uint32(l0) {
		b = e
		goto a
	}
	w = l2 + -1
J:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+w))))
	if aP == l3&255 {
		goto K
	}
	af = -1
	ag = w + af
	if uint32(l0+ag+1) <= uint32(l0) {
		b = af
		goto a
	}
	w = ag
	goto J
L:
	if v == 0 {
		b = e
		goto a
	}
	return v - l0
g:
	goto L
I:
	v = l0 + u + -1
	goto g
K:
	return w
F:
	if l2 < 41 {
		A = l2
		goto d
	}
	ah = l3 & 255
	if ah == 0 {
		A = l2
		goto d
	}
	ai = l3 & 65535
	L = l2
M:
	aj = L << 1
	N = 0
	if aj == N {
		y = N
		goto h
	}
	x = aj
N:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-1+x))))
	if aR == ah&255 {
		goto O
	}
	ak = x + -1
	if ak == 0 {
		y = N
		goto h
	}
	x = ak
	goto N
d:
	Q = A << 1
P:
	if uint32(l0+Q) <= uint32(l0) {
		b = e
		goto a
	}
	R = Q + -2
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(R+l0))))
	if aU != l3&65535 {
		Q = R
		goto P
	}
	return R >> 1
Q:
	A = z
	goto d
R:
	if y == 0 {
		b = e
		goto a
	}
	i = y & -2
	j = (i - l0) >> 1
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if aS != ai {
		goto S
	}
	return j
h:
	goto R
O:
	y = l0 + x + -1
	goto h
S:
	if L-j <= 40 {
		goto T
	}
	z = j
U:
	if 40 < z {
		L = z
		goto M
	}
	goto Q
T:
	if j < 41 {
		A = j
		goto d
	}
	O = i
	P = 0 - l0 + i
V:
	if uint32(O) <= uint32(i+-80) {
		goto W
	}
	al = -2
	am = P + al
	an = O + al
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if aT != ai {
		O = an
		P = am
		goto V
	}
	return am >> 1
W:
	z = P >> 1
	goto U
C:
	if l2 < 41 {
		F = l2
		goto e
	}
	ar = l3 & 255
	if ar == 0 {
		F = l2
		goto e
	}
	S = l2
X:
	as = S << 2
	T = 0
	if as == T {
		D = T
		goto i
	}
	C = as
Y:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-1+C))))
	if aW == ar&255 {
		goto Z
	}
	at = C + -1
	if at == 0 {
		D = T
		goto i
	}
	C = at
	goto Y
E:
	aq = B + 4
	if uint32(l0+aq) < uint32(ap) {
		B = aq
		goto D
	}
	b = ao
	goto a
e:
	W = F << 2
aa:
	if uint32(l0) < uint32(l0+W) {
		goto ab
	}
	return -1
ac:
	F = E
	goto e
ad:
	k = D & -4
	l = (k - l0) >> 2
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if aX == l3 {
		b = l
		goto a
	}
	if S-l <= 40 {
		goto ae
	}
	E = l
af:
	if 40 < E {
		S = E
		goto X
	}
	goto ac
ag:
	if D != 0 {
		goto ad
	}
	return -1
i:
	goto ag
Z:
	D = l0 + C + -1
	goto i
ae:
	if l < 41 {
		F = l
		goto e
	}
	U = k
	V = 0 - l0 + k
ah:
	if uint32(U) <= uint32(k+-160) {
		goto ai
	}
	au = -4
	av = V + au
	aw = U + au
	aY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if aY != l3 {
		U = aw
		V = av
		goto ah
	}
	return av >> 2
ai:
	E = V >> 2
	goto af
aj:
	return X >> 2
ab:
	X = W + -4
	aZ = *(*int32)(unsafe.Add(a, uint32(X+l0)))
	if aZ != l3 {
		W = X
		goto aa
	}
	goto aj
B:
	b = (Y - l0) >> 2
	goto a
k:
	Y = 0
	goto A
z:
	ay = ax + -1
	if ay != 0 {
		G = G + 4
		ax = ay
		goto y
	}
	goto k
f:
	ac = 0
	goto w
b:
	if f == 0 {
		goto f
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a5 == l3&255 {
		ab = c
		I = d
		goto l
	}
	if uint32(d) < 4 {
		ab = c
		I = d
		goto l
	}
	H = c
	Z = d
ak:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	aI = a6 ^ l3&255*16843009
	aJ = -2139062144
	if (16843008-aI|aI)&aJ != aJ {
		g = H
		h = Z
		goto c
	}
	aK = H + 4
	aa = Z + -4
	if 3 < uint32(aa) {
		H = aK
		Z = aa
		goto ak
	}
	ab = aK
	I = aa
l:
	if I == 0 {
		goto f
	}
	g = ab
	h = I
	goto c
j:
	f = base.B2i32(l2 != az)
	c = l0
	d = l2
	goto b
t:
	n = l2 + -1
	aA = 0
	aB = base.B2i32(n != aA)
	o = l0 + 1
	if o&3 == aA {
		f = aB
		c = o
		d = n
		goto b
	}
	if n == 0 {
		f = aB
		c = o
		d = n
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if a2 == l3&255 {
		g = o
		h = n
		goto c
	}
	p = l2 + -2
	aC = 0
	aD = base.B2i32(p != aC)
	q = l0 + 2
	if q&3 == aC {
		f = aD
		c = q
		d = p
		goto b
	}
	if p == 0 {
		f = aD
		c = q
		d = p
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if a3 == l3&255 {
		g = q
		h = p
		goto c
	}
	r = l2 + -3
	aE = 0
	aF = base.B2i32(r != aE)
	aG = 3
	s = l0 + aG
	if s&aG == aE {
		f = aF
		c = s
		d = r
		goto b
	}
	if r == 0 {
		f = aF
		c = s
		d = r
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a4 == l3&255 {
		g = s
		h = r
		goto c
	}
	aH = l2 + -4
	f = base.B2i32(aH != 0)
	c = l0 + 4
	d = aH
	goto b
v:
	aM = aL + -1
	if aM != 0 {
		J = J + 1
		aL = aM
		goto u
	}
	goto f
	goto f
}
func Fn3405(m *base.Module, l0 int32) int32 {
	a := m.M
	var I, J, K, L, N, h, v, w, i, O, k, x, y, P, j, z int32
	var Q, R, S, e, l, T, U, A, n, b, B, o, p, q, V, W int32
	var X, c, f, Y, Z, r, aa, ab, ac, ad, ae, af, C, ag, ah, ai int32
	var aj, ak, al, am, an, ao, s, ap, D, aq, ar, as, at, au, av, E int32
	var aw, ax, g, ay, az, aA, aB, aC, aD, F, aE, aF, aG, aH, aI, d int32
	var G, H, t, aJ, aK, u, aL int32
	_, _, _ = ae, al, aw
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if J&16 != 0 {
		goto e
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Fn3310(m, 16861263)
	a = m.M
	if h == K {
		goto b
	}
	Fn4458(m, N, L, h)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto b
	}
	Fn2323(m, h)
	a = m.M
b:
	return 0
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i == 0 {
		O = *(*int32)(unsafe.Add(a, _consts[85]))
		return O
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	x = int32(uint32(k)>>2) & 7
	if k&32 == 0 {
		goto f
	}
	if k&64 != 0 {
		goto g
	}
	y = 28
h:
	j = l0 + y
i:
	z = x<<1 + 2
	Q = base.I32_div_u_s(int32(2147483647), z)
	if i <= Q {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	S = Fn1228(m, R)
	a = m.M
	return S
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	j = P
	goto i
g:
	y = 20
	goto h
j:
	e = Fn774(m, z*i, 0)
	a = m.M
	if e == 0 {
		return 0
	}
	l = *(*int32)(unsafe.Add(a, uint32(e+256)))
	if l == 0 {
		A = e
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e+264)))
	if T == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(l+20)))
	n = U
l:
	if i < 1 {
		H = n
		goto m
	}
	b = n
	B = i
	o = j
	p = j
	q = j
n:
	switch x + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	c = X
q:
	if 255 < uint32(c) {
		goto r
	}
	f = c
s:
	if 94 < uint32(f+-32) {
		goto t
	}
	if f == 92 {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f)
	d = b + 1
a:
	G = B + -1
	if G != 0 {
		b = d
		B = G
		o = o + 1
		p = p + 4
		q = q + 2
		goto n
	}
	H = d
m:
	t = *(*int32)(unsafe.Add(a, uint32(e+256)))
	if t == 0 {
		u = e
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e+264)))
	if aJ == 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t+20)))
	u = aK
d:
	aL = Fn776(m, e, H-u)
	a = m.M
	return aL
c:
	n = A
	goto l
k:
	A = l + 16
	goto c
r:
	aj = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aj)
	if 65535 < uint32(c) {
		goto w
	}
	ak = 117
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(ak)
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[86]))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(c)>>12)))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, _consts[86]))
	s = 15
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(c)>>8)&s))))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(ap)
	D = 4
	aq = *(*int32)(unsafe.Add(a, _consts[86]))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(c)>>(uint(D)%32))&s))))
	*(*uint8)(unsafe.Add(a, uint32(b+D))) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, _consts[86]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+c&s))))
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(at)
	d = b + 6
	goto a
p:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	c = W
	goto q
o:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	f = V
	goto s
t:
	Z = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Z)
	r = b + 2
	switch f + -9 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	case 4:
		goto z
	}
	ad = 120
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(ad)
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[86]))
	C = 4
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(f)>>(uint(C)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, _consts[86]))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+f&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(ai)
	d = b + C
	goto a
u:
	Y = 23644
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(Y)
	d = b + 2
	goto a
z:
	ac = 114
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(ac)
	d = r
	goto a
y:
	ab = 110
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(ab)
	d = r
	goto a
x:
	aa = 116
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(aa)
	d = r
	goto a
w:
	au = 48
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(au)
	av = 12373
	*(*uint16)(unsafe.Add(a, uint32(b+1))) = uint16(av)
	E = 4
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[86]))
	g = 15
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(c)>>20)&g))))
	*(*uint8)(unsafe.Add(a, uint32(b+E))) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, _consts[86]))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(c)>>16)&g))))
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(aA)
	aB = *(*int32)(unsafe.Add(a, _consts[86]))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(c)>>12)&g))))
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, _consts[86]))
	F = 8
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(c)>>(uint(F)%32))&g))))
	*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, _consts[86]))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(c)>>(uint(E)%32))&g))))
	*(*uint8)(unsafe.Add(a, uint32(b+F))) = uint8(aG)
	aH = *(*int32)(unsafe.Add(a, _consts[86]))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+c&g))))
	*(*uint8)(unsafe.Add(a, uint32(b+9))) = uint8(aI)
	d = b + 10
	goto a
v:
	u = t + 16
	goto d
}
func Fn3431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var r, s, n, t, u, h, o, j, v, c, l, w, x, y, i, z int32
	var A, B, a, e, C, aj, f, D, ak, k, al, am, an, p, E, F int32
	var G, ao, H, g, ap, aq, I, J, K, L, N, O, P, Q, R, S int32
	var ar, as, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, d, q int32
	_ = ao
	r = -1
	s = 16
	n = *(*int32)(unsafe.Add(b, uint32(l0+s)))
	t = 2
	u = 7
	h = int32(uint32(n)>>(uint(t)%32)) & u
	o = *(*int32)(unsafe.Add(b, uint32(l1+s)))
	j = int32(uint32(o)>>(uint(t)%32)) & u
	if uint32(h) < uint32(j) {
		q = r
		goto b
	}
	v = 8
	c = *(*int32)(unsafe.Add(b, uint32(l1+v)))
	l = *(*int32)(unsafe.Add(b, uint32(l0+v)))
	if l < l3 {
		i = l
		goto c
	}
	if l3 <= -1 {
		goto i
	}
	i = l3
c:
	z = l + l2
	A = 0
	if A < z {
		goto j
	}
	B = A
k:
	if l2 < 0 {
		goto l
	}
	a = l2
m:
	e = i - a
	if e < c {
		q = r
		goto b
	}
	if n&32 == 0 {
		goto n
	}
	if n&64 != 0 {
		goto o
	}
	C = 28
p:
	f = l0 + C
q:
	if o&32 == 0 {
		goto r
	}
	if o&64 != 0 {
		goto s
	}
	D = 28
t:
	k = l1 + D
u:
	if c != 1 {
		goto v
	}
	switch j + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	an = *(*int32)(unsafe.Add(b, uint32(k)))
	p = an
d:
	E = -1
	F = Fn3378(m, f+a*h, h, e, p, l4)
	b = m.M
	if F == E {
		goto y
	}
	G = F + a
z:
	return G
b:
	return q
i:
	w = l + l3
	x = 0
	if x < w {
		goto A
	}
	y = x
B:
	i = y
	goto c
A:
	y = w
	goto B
j:
	B = z
	goto k
l:
	a = B
	goto m
n:
	aj = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	f = aj
	goto q
o:
	C = 20
	goto p
r:
	ak = *(*int32)(unsafe.Add(b, uint32(l1+28)))
	k = ak
	goto u
s:
	D = 20
	goto t
v:
	ao = base.B2i32(j == h)
	if j == h {
		g = k
		goto e
	}
	H = Fn3426(m, j, k, c, h)
	b = m.M
	if H != 0 {
		g = H
		goto e
	}
	return -2
x:
	am = int32(*(*uint16)(unsafe.Add(b, uint32(k))))
	p = am
	goto d
w:
	al = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	p = al
	goto d
y:
	G = E
	goto z
e:
	if l4 < 1 {
		goto C
	}
	switch h + -1 {
	default:
	case 1:
		goto D
	case 2:
		goto f
	case 3:
		goto E
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l0+16))))
	if ap&64 == 0 {
		goto g
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(l1+16))))
	if aq&64 == 0 {
		goto g
	}
	if c != 0 {
		goto F
	}
	d = a
a:
	if j == h {
		goto G
	}
	Fn2582(m, g)
	b = m.M
G:
	q = d
	goto b
F:
	ag = 0
	ah = Fn3432(m, f+a, e, g, c, 1)
	b = m.M
	if ah < ag {
		goto H
	}
	ai = a
I:
	d = ai + ah
	goto a
f:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	switch h + -1 {
	default:
	case 1:
		goto J
	case 2:
		goto f
	case 3:
		goto K
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(l0+16))))
	if ar&64 == 0 {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(l1+16))))
	if as&64 == 0 {
		goto h
	}
	if c == 0 {
		d = i
		goto a
	}
	T = 0
	U = Fn3432(m, f+a, e, g, c, 2)
	b = m.M
	if U < T {
		goto L
	}
	V = a
M:
	d = V + U
	goto a
E:
	if c != 0 {
		goto N
	}
	d = a
	goto a
D:
	if c != 0 {
		goto O
	}
	d = a
	goto a
g:
	if c == 0 {
		d = a
		goto a
	}
	I = 0
	J = Fn3429(m, f+a, e, g, c, -1, 1)
	b = m.M
	if J < I {
		goto P
	}
	K = a
Q:
	d = K + J
	goto a
P:
	K = I
	goto Q
O:
	L = 0
	N = 1
	O = Fn3427(m, f+a<<(uint(N)%32), e, g, c, -1, N)
	b = m.M
	if O < L {
		goto R
	}
	P = a
S:
	d = P + O
	goto a
R:
	P = L
	goto S
N:
	Q = 0
	R = Fn3428(m, f+a<<2, e, g, c, -1, 1)
	b = m.M
	if R < Q {
		goto T
	}
	S = a
U:
	d = S + R
	goto a
T:
	S = Q
	goto U
K:
	if c == 0 {
		d = i
		goto a
	}
	ac = 0
	ad = 2
	ae = Fn3428(m, f+a<<(uint(ad)%32), e, g, c, -1, ad)
	b = m.M
	if ae < ac {
		goto V
	}
	af = a
W:
	d = af + ae
	goto a
J:
	if c == 0 {
		d = i
		goto a
	}
	Z = 0
	aa = Fn3427(m, f+a<<1, e, g, c, -1, 2)
	b = m.M
	if aa < Z {
		goto X
	}
	ab = a
Y:
	d = ab + aa
	goto a
h:
	if c == 0 {
		d = i
		goto a
	}
	W = 0
	X = Fn3429(m, f+a, e, g, c, -1, 2)
	b = m.M
	if X < W {
		goto Z
	}
	Y = a
aa:
	d = Y + X
	goto a
L:
	V = T
	goto M
Z:
	Y = W
	goto aa
X:
	ab = Z
	goto Y
V:
	af = ac
	goto W
H:
	ai = ag
	goto I
}
func Fn3523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, O, aL, P, Q, R, S, T, U, V, o, W, X, aM, Y, A int32
	var Z, aN, aa, ab, p, ac, aO, aP, aQ, d, ad, ae, af, ag, ah, i int32
	var ai, B, aj, ak, al, C, q, t, u, v, j, aR, aS, aT, c, aU int32
	var am, an, aV, aW, D, aX, aY, aZ, a0, b, r, E, ao, ap, a1, w int32
	var x, F, aq, a2, ar, a3, as, a4, G, g, at, e, au, av, H, aw int32
	var I, ax, ay, az, a5, J, h, aA, f, aB, aC, K, aD, L, aE, aF int32
	var aG, aH, a6, k, l, aI, a7, y, s, a8, n, aJ, z, aK int32
	if !(1 <= l1) {
		return 19697544
	}
	if l1 != 1 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if N != 19646544 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O <= 1073741823 {
		goto i
	}
	p = l0
c:
	return p
g:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aO = base.I32_div_u_s(int32(2147483647), l1)
	if ac <= aO {
		goto j
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, aQ, 16876358)
	a = m.M
	return aP
h:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if aL&16 != 0 {
		goto k
	}
	Fn4503(m, 16937790, 2441)
	a = m.M
	p = 0
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = O + 1
	p = l0
	goto c
k:
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if Q&64 != 0 {
		V = 127
		goto l
	}
	R = 2
	S = int32(uint32(Q)>>(uint(R)%32)) & 7
	if S == R {
		goto m
	}
	T = 1114111
n:
	if S == 1 {
		goto o
	}
	U = T
p:
	V = U
l:
	o = Fn3297(m, P, V)
	a = m.M
	if o != 0 {
		goto q
	}
	p = 0
	goto c
m:
	T = 65535
	goto n
o:
	U = 255
	goto p
q:
	W = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if W&32 == 0 {
		goto r
	}
	if W&64 != 0 {
		goto s
	}
	X = 28
t:
	Y = o + X
u:
	A = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if A&32 == 0 {
		goto v
	}
	if A&64 != 0 {
		goto w
	}
	Z = 28
x:
	aa = l0 + Z
y:
	ab = int32(uint32(A)>>2) & 7 * P
	if ab == 0 {
		goto z
	}
	base.MemoryCopy(m, Y, aa, ab)
z:
	p = o
	goto c
r:
	aM = *(*int32)(unsafe.Add(a, uint32(o+28)))
	Y = aM
	goto u
s:
	X = 20
	goto t
v:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aa = aN
	goto y
w:
	Z = 20
	goto x
j:
	d = ac * l1
	ad = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ad&64 != 0 {
		i = 127
		goto A
	}
	ae = 2
	af = int32(uint32(ad)>>(uint(ae)%32)) & 7
	if af == ae {
		goto B
	}
	ag = 1114111
C:
	if af == 1 {
		goto D
	}
	ah = ag
E:
	i = ah
A:
	if d != 0 {
		goto F
	}
	b = 19697544
a:
	if b != 0 {
		goto G
	}
	return 0
B:
	ag = 65535
	goto C
D:
	ah = 255
	goto E
G:
	r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	E = int32(uint32(r)>>2) & 7
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ao != 1 {
		goto H
	}
	if r&32 == 0 {
		goto I
	}
	if r&64 != 0 {
		goto J
	}
	ap = 28
K:
	w = l0 + ap
L:
	x = *(*int32)(unsafe.Add(a, uint32(b+16)))
	F = x & 32
	switch E + -1 {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	if F == 0 {
		goto O
	}
	if x&64 != 0 {
		goto P
	}
	az = 28
Q:
	J = b + az
R:
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	aA = l1 & 7
	if uint32(l1) < 8 {
		aD = 0
		goto S
	}
	f = J
	aB = 0
T:
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f+28))) = h
	*(*int32)(unsafe.Add(a, uint32(f+24))) = h
	*(*int32)(unsafe.Add(a, uint32(f+20))) = h
	*(*int32)(unsafe.Add(a, uint32(f+16))) = h
	*(*int32)(unsafe.Add(a, uint32(f+12))) = h
	aC = 8
	*(*int32)(unsafe.Add(a, uint32(f+aC))) = h
	*(*int32)(unsafe.Add(a, uint32(f+4))) = h
	K = aB + aC
	if l1&2147483640 != K {
		f = f + 32
		aB = K
		goto T
	}
	if aA == 0 {
		goto b
	}
	aD = K
S:
	L = J + aD<<2
	aE = aA
U:
	*(*int32)(unsafe.Add(a, uint32(L))) = h
	aF = aE + -1
	if aF != 0 {
		L = L + 4
		aE = aF
		goto U
	}
b:
	return b
F:
	if 128 <= uint32(i) {
		goto V
	}
	ai = 1
	q = 20
	t = ai
	u = 0
	v = 64
	j = ai
e:
	if -1 < d {
		goto W
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, aS, 16782917)
	a = m.M
	b = aR
	goto a
X:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, a0, 16782867)
	a = m.M
	b = aZ
	goto a
V:
	B = 28
	if !(256 <= uint32(i)) {
		aj = 1
		ak = 0
		q = B
		t = aj
		u = ak
		v = ak
		j = aj
		goto e
	}
	if !(65536 <= uint32(i)) {
		al = 0
		q = B
		t = al
		u = 1
		v = al
		j = 2
		goto e
	}
	if 1114112 <= uint32(i) {
		goto X
	}
	C = 0
	q = B
	t = C
	u = C
	v = C
	j = 4
	goto e
W:
	if !(uint32(d) < uint32(int32(uint32(q^2147483647)>>(uint(base.I32_ctz(j))%32)))) {
		aT = Fn4493(m)
		a = m.M
		b = aT
		goto a
	}
	c = Fn2589(m, q+j*(d+1))
	a = m.M
	if c == 0 {
		aU = Fn4493(m)
		a = m.M
		b = aU
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19646544
	am = *(*int32)(unsafe.Add(a, _consts[78]))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = am + 1
Y:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = d
	an = c + 16
	aV = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aV&-256 | j<<2 | v | 32
	if !(127 < uint32(i)) {
		aW = 0
		*(*uint8)(unsafe.Add(a, uint32(c+20+d))) = uint8(aW)
		b = c
		goto a
	}
	D = c + 28
	if t != 0 {
		aX = 0
		*(*uint8)(unsafe.Add(a, uint32(D+d))) = uint8(aX)
		*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
		b = c
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
	if u != 0 {
		aY = 0
		*(*uint16)(unsafe.Add(a, uint32(D+d<<1))) = uint16(aY)
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D+d<<2))) = 0
	b = c
	goto a
H:
	aG = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aG&32 == 0 {
		goto Z
	}
	if aG&64 != 0 {
		goto aa
	}
	aH = 28
ab:
	k = b + aH
ac:
	l = E * d
	if r&32 == 0 {
		goto ad
	}
	if r&64 != 0 {
		goto ae
	}
	aI = 28
af:
	y = l0 + aI
ag:
	s = E * ao
	if l == 0 {
		goto d
	}
	if s != 1 {
		goto ah
	}
	if l == 0 {
		goto d
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	base.MemoryFill(m, k, a8, l)
ai:
	goto b
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	w = a1
	goto L
J:
	ap = 20
	goto K
N:
	if F == 0 {
		goto aj
	}
	if x&64 != 0 {
		goto ak
	}
	as = 28
al:
	G = b + as
am:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	at = l1 & 7
	if uint32(l1) < 8 {
		aw = 0
		goto an
	}
	e = G
	au = 0
ao:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(e+14))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(e+12))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(e+10))) = uint16(g)
	av = 8
	*(*uint16)(unsafe.Add(a, uint32(e+av))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(e+6))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(e+4))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(e+2))) = uint16(g)
	H = au + av
	if l1&2147483640 != H {
		e = e + 16
		au = H
		goto ao
	}
	if at == 0 {
		goto b
	}
	aw = H
an:
	I = G + aw<<1
	ax = at
ap:
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(g)
	ay = ax + -1
	if ay != 0 {
		I = I + 2
		ax = ay
		goto ap
	}
	goto b
M:
	if F == 0 {
		goto aq
	}
	if x&64 != 0 {
		goto ar
	}
	aq = 28
as:
	ar = b + aq
at:
	if l1 == 0 {
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	base.MemoryFill(m, ar, a3, l1)
	return b
aq:
	a2 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ar = a2
	goto at
ar:
	aq = 20
	goto as
aj:
	a4 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	G = a4
	goto am
ak:
	as = 20
	goto al
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	J = a5
	goto R
P:
	az = 20
	goto Q
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	k = a6
	goto ac
aa:
	aH = 20
	goto ab
ad:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	y = a7
	goto ag
ae:
	aI = 20
	goto af
d:
	goto ai
ah:
	if y == k {
		goto f
	}
	if s == 0 {
		goto f
	}
	base.MemoryCopy(m, k, y, s)
f:
	if l <= s {
		goto d
	}
	n = s
au:
	aJ = l - n
	if n < aJ {
		goto av
	}
	z = aJ
aw:
	if z == 0 {
		goto ax
	}
	base.MemoryCopy(m, k+n, k, z)
ax:
	aK = z + n
	if aK < l {
		n = aK
		goto au
	}
	goto d
av:
	z = n
	goto aw
}
func Fn3535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>6)&67108862)+uint32(_consts[87]))))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(cr<<8|p&127<<1)+uint32(_consts[88]))))
	bv = cs
r:
	bw = bv << 4
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[89]))))
	if ct&64 == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[90])))
	e = int32(uint32(an)>>20) & 7
	if e == 0 {
		goto e
	}
	bx = 2
	q = an&65535<<(uint(bx)%32) + an>>24<<(uint(bx)%32)
	cu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(K))) = cu
	if e == 1 {
		h = e
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = cv
	if e == 2 {
		h = e
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = cw
	if e == 3 {
		h = e
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = cx
	if e == 4 {
		h = e
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = cy
	if e == 5 {
		h = e
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = cz
	if e == 6 {
		h = e
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[97])))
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
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&67108862)+uint32(_consts[87]))))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(cd<<8|l&127<<1)+uint32(_consts[88]))))
	a1 = ce
B:
	a2 = a1 << 4
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[89]))))
	if cf&64 == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[90])))
	d = int32(uint32(ad)>>20) & 7
	if d == 0 {
		goto h
	}
	a3 = 2
	n = ad&65535<<(uint(a3)%32) + ad>>24<<(uint(a3)%32)
	cg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(E))) = cg
	if d == 1 {
		g = d
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = ch
	if d == 2 {
		g = d
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = ci
	if d == 3 {
		g = d
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = cj
	if d == 4 {
		g = d
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ck
	if d == 5 {
		g = d
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = cl
	if d == 6 {
		g = d
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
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
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&67108862)+uint32(_consts[87]))))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ<<8|i&127<<1)+uint32(_consts[88]))))
	ax = b0
L:
	ay = ax << 4
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[89]))))
	if b1&64 == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[90])))
	c = int32(uint32(T)>>20) & 7
	if c == 0 {
		goto k
	}
	az = 2
	j = T&65535<<(uint(az)%32) + T>>24<<(uint(az)%32)
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(y))) = b2
	if c == 1 {
		f = c
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = b3
	if c == 2 {
		f = c
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = b4
	if c == 3 {
		f = c
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b5
	if c == 4 {
		f = c
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b6
	if c == 5 {
		f = c
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b7
	if c == 6 {
		f = c
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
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
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&67108862)+uint32(_consts[87]))))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b9<<8|i&127<<1)+uint32(_consts[88]))))
	aA = ca
V:
	aB = aA << 4
	U = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[90])))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[89]))))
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
	aH = aD + 17119552 + z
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
	W = aK + aD + 17119552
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
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&67108862)+uint32(_consts[87]))))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(cn<<8|l&127<<1)+uint32(_consts[88]))))
	a4 = co
aa:
	a5 = a4 << 4
	ae = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[90])))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[89]))))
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
	bb = a7 + 17119552 + F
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
	ag = be + a7 + 17119552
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
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>6)&67108862)+uint32(_consts[87]))))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(cB<<8|p&127<<1)+uint32(_consts[88]))))
	by = cC
af:
	bz = by << 4
	ao = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[90])))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[89]))))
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
	bF = bB + 17119552 + L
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
	aq = bI + bB + 17119552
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
func Fn3897(m *base.Module, l0 int32) int32 {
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
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	aI = Fn4454(m, aH, 16923099, b)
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
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	aM = Fn4454(m, aL, 16923031, b+80)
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
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	aP = Fn4454(m, aO, 16906870, b+16)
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
	bs = Fn3896(m, R, 1)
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
	G = 16896318
	f = *(*int32)(unsafe.Add(a, uint32(c+4)))
	H = 0
	ar = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if ar&64 == H {
		I = H
		goto h
	}
	bg = Fn9540(m, G)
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
	bi = Fn9530(m, at, G, as)
	a = m.M
	I = base.B2i32(bi == 0)
h:
	if I != 0 {
		Q = G
		goto i
	}
	J = 16885565
	K = 0
	au = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if au&64 == K {
		L = K
		goto j
	}
	bj = Fn9540(m, J)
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
	bl = Fn9530(m, aw, J, av)
	a = m.M
	L = base.B2i32(bl == 0)
j:
	if L != 0 {
		Q = J
		goto i
	}
	N = 16891682
	O = 0
	ax = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if ax&64 == O {
		P = O
		goto k
	}
	bm = Fn9540(m, N)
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
	bo = Fn9530(m, az, N, ay)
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
	bq = *(*int32)(unsafe.Add(a, _consts[2]))
	br = Fn4454(m, bq, 16791590, b+64)
	a = m.M
	g = bp
	goto a
z:
	w = 16896318
	e = *(*int32)(unsafe.Add(a, uint32(c+4)))
	x = 0
	ah = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if ah&64 == x {
		y = x
		goto l
	}
	a4 = Fn9540(m, w)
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
	a6 = Fn9530(m, aj, w, ai)
	a = m.M
	y = base.B2i32(a6 == 0)
l:
	if y != 0 {
		F = w
		goto m
	}
	z = 16885565
	A = 0
	ak = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if ak&64 == A {
		B = A
		goto n
	}
	a7 = Fn9540(m, z)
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
	a9 = Fn9530(m, am, z, al)
	a = m.M
	B = base.B2i32(a9 == 0)
n:
	if B != 0 {
		F = z
		goto m
	}
	C = 16891682
	D = 0
	an = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if an&64 == D {
		E = D
		goto o
	}
	ba = Fn9540(m, C)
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
	bc = Fn9530(m, ap, C, ao)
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
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	bf = Fn4454(m, be, 16791590, b+48)
	a = m.M
	g = bd
	goto a
y:
	l = 16896318
	d = *(*int32)(unsafe.Add(a, uint32(c+4)))
	n = 0
	X = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if X&64 == n {
		o = n
		goto p
	}
	aR = Fn9540(m, l)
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
	aT = Fn9530(m, Z, l, Y)
	a = m.M
	o = base.B2i32(aT == 0)
p:
	if o != 0 {
		v = l
		goto q
	}
	p = 16885565
	q = 0
	aa = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if aa&64 == q {
		r = q
		goto r
	}
	aU = Fn9540(m, p)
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
	aW = Fn9530(m, ac, p, ab)
	a = m.M
	r = base.B2i32(aW == 0)
r:
	if r != 0 {
		v = p
		goto q
	}
	s = 16891682
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if ad&64 == t {
		u = t
		goto s
	}
	aX = Fn9540(m, s)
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
	aZ = Fn9530(m, af, s, ae)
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
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	a2 = Fn4454(m, a1, 16791590, b+32)
	a = m.M
	g = a0
	goto a
V:
	ag = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ag == 0 {
		goto g
	}
	a3 = Fn3896(m, ag, 1)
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
func Fn4173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bo, b, aa, bp, bq, d, br, bs, ab, bt, k, ac, bu, bv, ad, ae int32
	var D, af, ag, bw, bx, ah, r, l, n, by, s, ai, t, u, aj, bz int32
	var bA, ak, bB, bC, bD, o, al, am, bE, bF, bG, an, bH, E, F, G int32
	var ao, v, H, ap, aq, bI, bJ, bK, bL, bM, bN, bO, I, ar, bP, as int32
	var g, at, J, K, bQ, bR, au, bS, av, aw, w, L, bT, bU, bV, ax int32
	var bW, p, ay, bX, bY, az, bZ, aA, b0, aB, aC, aD, aE, aF, aG, b1 int32
	var aH, b2, N, b3, h, aI, b4, aJ, aK, O, aL, b5, P, aM, Q, aN int32
	var b6, x, R, aO, aP, aQ, aR, f, b7, S, y, aS, b8, aT, i, aU int32
	var T, b9, ca, aV, cb, aW, aX, z, U, aY, A, aZ, a0, cc, cd, a1 int32
	var ce, a2, cf, q, a3, cg, ch, a4, ci, a5, cj, a6, a7, a8, a9, ck int32
	var cl, cm, cn, co, ba, c, bb, bc, cp, bd, cq, V, B, cr, be, bf int32
	var cs, bg, j, bh, W, ct, cu, bi, cv, bj, bk, C, X, bl, bm, Y int32
	var bn, Z, e int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int64
	var cM, cN, cO, cP, cQ, cR, cS int64
	bo = m.G0
	b = bo - 96
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bp = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	bq = *(*int32)(unsafe.Add(a, uint32(aa)))
	d = Fn5560(m, bp, bq, l2)
	a = m.M
	if d != 0 {
		goto w
	}
	e = -1
b:
	m.G0 = b + 96
	return e
w:
	br = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ab = 0
	bt = m.G0
	k = bt - 16
	m.G0 = k
	ac = 12
	bu = *(*int32)(unsafe.Add(a, uint32(bs+ac)))
	bv = Fn1954(m, bu, d, k+ac)
	a = m.M
	if bv < ab {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ad == 0 {
		ah = ab
		goto j
	}
	ae = Fn1790(m, ad)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(k)+12))
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ag
	if ag != 0 {
		goto k
	}
	Fn2323(m, D)
	a = m.M
k:
	if -1 < ae {
		ah = ae
		goto j
	}
	bw = Fn4469(m)
	a = m.M
	if bw != 0 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bx, 16868393)
	a = m.M
i:
	r = -1
x:
	m.G0 = k + 16
	if r == -1 {
		goto e
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	n = b + 92
	by = m.G0
	s = by - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(n))) = 3
	ai = -1
	t = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	u = *(*int32)(unsafe.Add(a, uint32(t+732)))
	aj = 1
	switch r + ai {
	case 0:
		goto y
	case 1:
		E = u
		F = aj
		goto f
	case 2:
		goto z
	case 3:
		an = 744
		goto l
	case 4:
		goto A
	default:
		G = u
	}
m:
	ao = Fn4234(m, G, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+88))) = ao
	if ao == -1 {
		v = ai
		goto g
	}
B:
	v = 0
g:
	m.G0 = s + 16
	if -1 < v {
		goto C
	}
	H = -1
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		e = H
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq == 0 {
		Z = H
		goto h
	}
	e = H
	goto b
h:
	Fn2323(m, d)
	a = m.M
	e = Z
	goto b
e:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		e = -1
		goto b
	}
	Y = -1
	bn = bm + Y
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		e = Y
		goto b
	}
	Z = Y
	goto h
j:
	r = int32(uint32(ah)>>12) & 15
	goto x
C:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	switch bI {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	default:
		c = l
	}
a:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto n
	}
	Fn2323(m, d)
	a = m.M
n:
	if c != 91 {
		bd = c
		goto H
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cp << 1
	bd = 91
H:
	cq = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	V = *(*int32)(unsafe.Add(a, uint32(cq+28)))
	cO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cP
	B = -1
	cr = *(*int32)(unsafe.Add(a, uint32(b)+88))
	be = 8
	bf = b + be
	cs = m.G0
	bg = 16
	j = cs - bg
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 429496729644
	bh = V + be
	cQ = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(j))) = cQ
	W = V + bg
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	cu = Fn4148(m, j, ct+1)
	a = m.M
	if cu == B {
		X = B
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	cv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(V+12))) = cv
	bj = *(*int32)(unsafe.Add(a, uint32(W)))
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = bk
	if bk == 0 {
		X = B
		goto o
	}
	C = bi + bj*44
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	*(*int32)(unsafe.Add(a, uint32(C+4))) = cr
	cR = *(*int64)(unsafe.Add(a, uint32(bf)))
	*(*int64)(unsafe.Add(a, uint32(C+8))) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	*(*int64)(unsafe.Add(a, uint32(C+16))) = cS
	X = 0
o:
	m.G0 = j + 16
	if X == -1 {
		goto I
	}
	bl = 0
J:
	e = bl
	goto b
K:
	v = -1
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	G = E
	goto m
l:
	bH = *(*int32)(unsafe.Add(a, uint32(t+an)))
	E = bH
	F = 2
	goto f
A:
	an = 740
	goto l
d:
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if bG != 0 {
		G = u
		goto m
	}
	goto B
z:
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	bF = Fn5558(m, bE)
	a = m.M
	if bF != 0 {
		E = u
		F = aj
		goto f
	}
	goto d
y:
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	bA = Fn5558(m, bz)
	a = m.M
	if bA != 0 {
		ak = 0
		*(*int32)(unsafe.Add(a, uint32(n))) = ak
		v = ak
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+748)))
	bD = Fn1954(m, bC, d, s+12)
	a = m.M
	if bD == -1 {
		goto K
	}
	o = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if o != 19571608 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
M:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto d
	}
	Fn2323(m, o)
	a = m.M
	goto d
L:
	if o == 0 {
		goto d
	}
	goto M
G:
	switch l3 + -1 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
		c = l
		goto a
	}
E:
	switch l3 + -1 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	default:
		c = l
		goto a
	}
D:
	aF = -1
	aG = l3 + aF
	if 2 < uint32(aG) {
		aH = 0
		goto T
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[98]))))
	aH = b1
T:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	N = *(*int32)(unsafe.Add(a, uint32(b2+736)))
	b3 = m.G0
	h = b3 - 16
	m.G0 = h
	aI = -1
	b4 = Fn1954(m, N, d, h+12)
	a = m.M
	if b4 < 0 {
		f = aI
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aJ != 0 {
		goto U
	}
	aK = *(*int32)(unsafe.Add(a, uint32(N+8)))
	O = Fn1812(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = O
	if O == 0 {
		f = aI
		goto c
	}
	aL = -1
	b5 = Fn1964(m, N, d, O)
	a = m.M
	if aL < b5 {
		x = aK
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aM {
		f = aL
		goto c
	}
	Q = -1
	aN = aM + Q
	*(*int32)(unsafe.Add(a, uint32(P))) = aN
	if aN == 0 {
		aQ = P
		aR = Q
		goto q
	}
	f = Q
c:
	m.G0 = h + 16
	if f == -1 {
		A = aF
		goto V
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	S = *(*int32)(unsafe.Add(a, uint32(b7+28)))
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cG
	y = -1
	aS = b + 56
	b8 = m.G0
	aT = 16
	i = b8 - aT
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 429496729644
	aU = S + 8
	cH = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(i))) = cH
	T = S + aT
	b9 = *(*int32)(unsafe.Add(a, uint32(T)))
	ca = Fn4148(m, i, b9+1)
	a = m.M
	if ca == y {
		U = y
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	cb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(S+12))) = cb
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aX
	if aX == 0 {
		U = y
		goto r
	}
	z = aV + aW*44
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	*(*int32)(unsafe.Add(a, uint32(z+4))) = f
	cI = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(z+8))) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	*(*int64)(unsafe.Add(a, uint32(z+16))) = cJ
	U = 0
r:
	m.G0 = i + 16
	if U == -1 {
		goto W
	}
	aY = 0
X:
	A = aY
V:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		e = A
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 == 0 {
		Z = A
		goto h
	}
	e = A
	goto b
F:
	switch l3 + -1 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
	default:
		c = l
		goto a
	}
	c = 60
	goto a
Z:
	c = 110
	goto a
Y:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+40)))
	if bL != 1 {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+40)))
	if bN != 0 {
		goto s
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	I = *(*int32)(unsafe.Add(a, uint32(bO+28)))
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cx
	ar = b + 24
	bP = m.G0
	as = 16
	g = bP - as
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 429496729644
	at = I + 8
	cy = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cy
	J = -1
	K = I + as
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	bR = Fn4148(m, g, bQ+1)
	a = m.M
	if bR == J {
		L = J
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(I+12))) = bS
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	aw = av + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = aw
	if aw == 0 {
		L = J
		goto t
	}
	w = au + av*44
	*(*int32)(unsafe.Add(a, uint32(w))) = 20
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 0
	cz = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(w+8))) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	*(*int64)(unsafe.Add(a, uint32(w+16))) = cA
	L = 0
t:
	m.G0 = g + 16
	if L < 0 {
		goto e
	}
	c = 89
	goto a
s:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU+60))))
	if bV&128 == 0 {
		c = 82
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cC
	ax = b + 40
	bW = m.G0
	p = bW - 16
	m.G0 = p
	ay = -1
	bX = Fn4272(m, l0)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(bX+24)))
	az = Fn4234(m, bY, 19699668)
	a = m.M
	if az == ay {
		aC = ay
		goto aa
	}
	bZ = Fn4261(m, l0)
	a = m.M
	cD = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(p))) = cE
	aA = -1
	b0 = Fn5004(m, bZ, 82, az, p)
	a = m.M
	if b0 == aA {
		goto ab
	}
	aB = 0
ac:
	aC = aB
aa:
	aD = *(*int32)(unsafe.Add(a, _consts[99]))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, _consts[99])) = aE
	if aE != 0 {
		goto u
	}
	Fn2323(m, 19699668)
	a = m.M
u:
	m.G0 = p + 16
	if aC < 0 {
		goto e
	}
	c = 89
	goto a
ab:
	aB = aA
	goto ac
q:
	Fn2323(m, aQ)
	a = m.M
	f = aR
	goto c
p:
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(R)))
	if aO <= 1073741823 {
		goto ad
	}
	f = x
	goto c
U:
	b6 = Fn1790(m, aJ)
	a = m.M
	x = b6
	goto p
ad:
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aP
	if aP != 0 {
		f = x
		goto c
	}
	aQ = R
	aR = x
	goto q
W:
	aY = y
	goto X
S:
	c = 62
	goto a
R:
	c = 114
	goto a
Q:
	cc = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	a1 = 91
	if r != 3 {
		c = a1
		goto a
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(cd+60))))
	if ce&128 == 0 {
		c = a1
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	a2 = b + 72
	cf = m.G0
	q = cf - 16
	m.G0 = q
	a3 = -1
	cg = Fn4272(m, l0)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(cg+24)))
	a4 = Fn4234(m, ch, 19699668)
	a = m.M
	if a4 == a3 {
		a7 = a3
		goto ae
	}
	ci = Fn4261(m, l0)
	a = m.M
	cM = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(q))) = cN
	a5 = -1
	cj = Fn5004(m, ci, 82, a4, q)
	a = m.M
	if cj == a5 {
		goto af
	}
	a6 = 0
ag:
	a7 = a6
ae:
	a8 = *(*int32)(unsafe.Add(a, _consts[99]))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, _consts[99])) = a9
	if a9 != 0 {
		goto v
	}
	Fn2323(m, 19699668)
	a = m.M
v:
	m.G0 = q + 16
	if a7 < 0 {
		goto e
	}
	c = 90
	goto a
af:
	a6 = a5
	goto ag
P:
	c = 63
	goto a
O:
	c = 115
	goto a
N:
	ck = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+40)))
	if cm != 1 {
		c = 92
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+40)))
	if co != 0 {
		goto ah
	}
	ba = 92
ai:
	c = ba
	goto a
ah:
	ba = 91
	goto ai
I:
	bl = B
	goto J
}
func Fn4212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 19674576
	D = 1
	bt = m.G0
	o = bt - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b + 80
	bu = 0
	s = *(*int32)(unsafe.Add(a, _consts[22]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[100])))
	if t == bu {
		goto z
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[100]))) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[101]))) = bw + -1
	Fn2386(m, t)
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
	am = *(*int32)(unsafe.Add(a, _consts[22]))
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
	af = Fn4590(m, 19637168, D)
	a = m.M
	if af != 0 {
		i = af
		goto A
	}
	goto F
E:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	p = Fn4236(m, bF, j, 1)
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
	bM = Fn4148(m, k, bL+1)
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
	Fn2323(m, j)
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
	bS = Fn4180(m, l0, b+48, l3, l2)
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
	bV = Fn4150(m, l0, bU)
	a = m.M
	if aE < bV {
		goto J
	}
	bW = Fn4477(m)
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
	Fn4239(m, bZ)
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
	b3 = Fn928(m, b2, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N))) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	b5 = Fn515(m, b4, O)
	a = m.M
	if -1 < b5 {
		goto L
	}
	Fn4471(m, 16867495, 0)
	a = m.M
L:
	if d == 0 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+28)))
	b8 = Fn5008(m, b7, d)
	a = m.M
	if -1 < b8 {
		goto l
	}
	Fn4471(m, 16912141, 0)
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
	Fn2323(m, d)
	a = m.M
b:
	Fn4456(m, bW)
	a = m.M
	c = aE
	goto a
G:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+728)))
	bI = Fn4234(m, bH, p)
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
	Fn2323(m, p)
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
	cQ = Fn4148(m, n, cP+1)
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
	cS = Fn4477(m)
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
	Fn4239(m, cV)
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
	cZ = Fn928(m, cY, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab))) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	c1 = Fn515(m, c0, ac)
	a = m.M
	if -1 < c1 {
		goto O
	}
	Fn4471(m, 16867495, 0)
	a = m.M
O:
	if g == 0 {
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+28)))
	c4 = Fn5008(m, c3, g)
	a = m.M
	if -1 < c4 {
		goto q
	}
	Fn4471(m, 16912141, 0)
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
	Fn2323(m, g)
	a = m.M
c:
	Fn4456(m, cS)
	a = m.M
	c = q
	goto a
j:
	aZ = -1
	cv = Fn4150(m, l0, l1)
	a = m.M
	if aZ < cv {
		goto n
	}
	cw = Fn4477(m)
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
	Fn4239(m, cz)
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
	cD = Fn928(m, cC, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(a1)))
	cF = Fn515(m, cE, W)
	a = m.M
	if -1 < cF {
		goto Q
	}
	Fn4471(m, 16867495, 0)
	a = m.M
Q:
	if f == 0 {
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG+28)))
	cI = Fn5008(m, cH, f)
	a = m.M
	if -1 < cI {
		goto s
	}
	Fn4471(m, 16912141, 0)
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
	Fn2323(m, f)
	a = m.M
d:
	Fn4456(m, cw)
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
	cg = Fn4148(m, l, cf+aM)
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
	ci = Fn4477(m)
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
	Fn4239(m, cl)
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
	cp = Fn928(m, co, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T))) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(aU)))
	cr = Fn515(m, cq, U)
	a = m.M
	if -1 < cr {
		goto S
	}
	Fn4471(m, 16867495, 0)
	a = m.M
S:
	if e == 0 {
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+28)))
	cu = Fn5008(m, ct, e)
	a = m.M
	if -1 < cu {
		goto v
	}
	Fn4471(m, 16912141, 0)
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
	Fn2323(m, e)
	a = m.M
e:
	Fn4456(m, ci)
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
	r = Fn4274(m, l0, bh)
	a = m.M
	c5 = Fn4477(m)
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
	Fn4239(m, c8)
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
	dc = Fn928(m, db, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(bj)))
	de = Fn515(m, dd, ae)
	a = m.M
	if -1 < de {
		goto U
	}
	Fn4471(m, 16867495, 0)
	a = m.M
U:
	if h == 0 {
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dg = *(*int32)(unsafe.Add(a, uint32(df+28)))
	dh = Fn5008(m, dg, h)
	a = m.M
	if -1 < dh {
		goto x
	}
	Fn4471(m, 16912141, 0)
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
	Fn2323(m, h)
	a = m.M
f:
	Fn4456(m, c5)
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
	dm = Fn4190(m, l0, b, r, 1)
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
	Fn2323(m, r)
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
func Fn4238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, t, u, bm, bn, Z, h, aa, ab, ac, ad, ae, D, af, bo, ag int32
	var bp, c, bq, i, E, br, bs, F, G, ah, ai, o, aj, bt, ak, al int32
	var am, an, v, bu, H, I, ao, bv, ap, bw, b, aq, ar, J, bx, by int32
	var as, w, at, au, K, av, aw, ax, ay, L, az, e, N, aA, bz, g int32
	var bA, j, O, bB, bC, bD, aB, aC, x, p, bE, aD, aE, bF, aF, bG int32
	var aG, aH, bH, aI, aJ, aK, bI, bJ, k, aL, bK, aM, bL, aN, bM, bN int32
	var bO, aO, aP, aQ, aR, P, bP, y, Q, bQ, bR, aS, bS, aT, bT, aU int32
	var aV, aW, aX, aY, R, bU, z, A, bV, bW, r, bX, aZ, B, a0, a1 int32
	var q, bY, a2, a3, S, T, a4, d, a5, a6, a7, a8, U, V, bZ, b0 int32
	var b1, a9, ba, b2, W, bb, bc, bd, be, bf, bg, X, Y, bh, bi, C int32
	var bj, bk, bl, l, n, f int32
	_, _, _, _, _ = bH, bI, bM, bX, bY
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[22]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[32])))
	if u == s {
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[32]))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[33]))) = bn + -1
	Fn2386(m, u)
	a = m.M
	h = u
w:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[22]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+3836)))
	ad = ac + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	D = h + -8
	*(*int32)(unsafe.Add(a, uint32(ae))) = D
	af = h + -4
	bo = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae | bo&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = aa
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = aa
	ag = ab + 3824
	bp = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bp + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = D
	c = h
x:
	if c == 0 {
		f = s
		goto a
	}
	bq = m.G0
	i = bq - 16
	m.G0 = i
	if l0 == 0 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if E == 19614240 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(E+84)))
	if br&536870912 != 0 {
		goto f
	}
	bs = Fn2866(m, E, 19614240)
	a = m.M
	if bs != 0 {
		goto f
	}
y:
	Fn4503(m, 16937485, 3817)
	a = m.M
	b = 0
g:
	m.G0 = i + 16
	if b != 0 {
		goto z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		f = s
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	J = 0
	if ar == J {
		l = J
		n = c
		goto b
	}
	f = J
a:
	return f
v:
	Z = Fn4588(m, 19611248)
	a = m.M
	if Z != 0 {
		h = Z
		goto w
	}
	Fn1928(m, 19614452)
	a = m.M
	c = 0
	goto x
b:
	Fn2323(m, n)
	a = m.M
	f = l
	goto a
z:
	if b == 0 {
		goto A
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+4)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx+87))))
	if by&2 != 0 {
		goto B
	}
A:
	Fn4503(m, 16937432, 3235)
	a = m.M
	K = -1
i:
	if K == 0 {
		goto C
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	if aw != 0 {
		goto j
	}
	Fn2323(m, b)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		f = s
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	L = 0
	if ay == L {
		l = L
		n = c
		goto b
	}
	f = L
	goto a
f:
	F = 0
	G = l0 + 8
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	ai = Fn1692(m, ah)
	a = m.M
	if ai == F {
		b = F
		goto g
	}
	o = ai
	aj = ah
D:
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	if aj == bt {
		goto E
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto k
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto k
	}
	Fn2323(m, o)
	a = m.M
k:
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	an = Fn1692(m, am)
	a = m.M
	if an != 0 {
		o = an
		aj = am
		goto D
	}
	b = F
	goto g
E:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	bu = Fn1938(m, l0, i+12, i+8, v, v)
	a = m.M
	if bu == v {
		goto F
	}
	H = 0
G:
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ao {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ao + 1
H:
	bv = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(bv+H))) = I
	ap = 0
	bw = Fn1938(m, l0, i+12, i+8, ap, ap)
	a = m.M
	if bw != 0 {
		H = H + 4
		goto G
	}
F:
	b = o
	goto g
C:
	az = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if az < 1 {
		goto l
	}
	e = l3
	N = 0
	aA = az
I:
	bz = *(*int32)(unsafe.Add(a, uint32(b+12)))
	g = *(*int32)(unsafe.Add(a, uint32(bz+N)))
	bA = m.G0
	j = bA - 16
	m.G0 = j
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if O == 19614240 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(O+84)))
	if bB&536870912 != 0 {
		goto h
	}
	bC = Fn2866(m, O, 19614240)
	a = m.M
	if bC != 0 {
		goto h
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	k = 0
c:
	m.G0 = j + 16
	if k != 0 {
		goto J
	}
	aL = 0
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*int32)(unsafe.Add(a, uint32(bK+88)))
	if aM == aL {
		aN = aL
		goto K
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	aN = bL
K:
	if aN == 0 {
		bM = 0
		bN = *(*int32)(unsafe.Add(a, _consts[31]))
		bO = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4458(m, bO, bN, g)
		a = m.M
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	if aP != 0 {
		goto m
	}
	Fn2323(m, b)
	a = m.M
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ <= 1073741823 {
		goto L
	}
	return 0
B:
	as = 0
	w = Fn1720(m, b, as, as)
	a = m.M
	if w == 0 {
		K = -1
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto n
	}
	Fn2323(m, w)
	a = m.M
n:
	K = 0
	goto i
l:
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	if bk <= 1073741823 {
		goto M
	}
	return c
J:
	bP = m.G0
	y = bP - 16
	m.G0 = y
	Q = Fn1789(m, k, y+12)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if bQ == 0 {
		goto N
	}
	bR = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, bR, 16876685)
	a = m.M
N:
	m.G0 = y + 16
	if Q != -1 {
		goto o
	}
	aS = 0
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*int32)(unsafe.Add(a, uint32(bS+88)))
	if aT == aS {
		aU = aS
		goto O
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	aU = bT
O:
	if aU == 0 {
		goto o
	}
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
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX <= 1073741823 {
		goto P
	}
	return 0
h:
	bD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bD != 19646544 {
		goto Q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aB != -1 {
		aK = aB
		goto q
	}
Q:
	aC = Fn2347(m, g)
	a = m.M
	if aC != -1 {
		aK = aC
		goto q
	}
	x = 0
	p = Fn4477(m)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	if bE == aD {
		goto R
	}
	Fn4456(m, p)
	a = m.M
	k = x
	goto c
q:
	bI = Fn1934(m, l0, g, aK, j+12)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = bJ
	goto c
R:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aE != 19614240 {
		goto S
	}
	aG = 17017318
	aH = aD
T:
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	bH = Fn4454(m, aH, aG, j)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		k = x
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		k = x
		goto c
	}
	Fn2323(m, p)
	a = m.M
	k = x
	goto c
S:
	bF = Fn2866(m, aE, 19614240)
	a = m.M
	if bF != 0 {
		goto U
	}
	aF = 17017359
V:
	bG = *(*int32)(unsafe.Add(a, _consts[3]))
	aG = aF
	aH = bG
	goto T
U:
	aF = 17017318
	goto V
L:
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	P = 0
	if aR == P {
		l = P
		n = c
		goto b
	}
	f = P
	goto a
o:
	if Q&l2 != 0 {
		goto W
	}
	if int32(uint32(Q)>>12)&15 != l1 {
		C = e
		goto d
	}
W:
	if 1029 < uint32(e+5) {
		goto X
	}
	d = e<<4 + 19674560
e:
	if d != 0 {
		goto Y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	if a6 != 0 {
		goto r
	}
	Fn2323(m, b)
	a = m.M
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7 <= 1073741823 {
		goto Z
	}
	return 0
P:
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	R = 0
	if aY == R {
		l = R
		n = c
		goto b
	}
	f = R
	goto a
d:
	bj = aA + -1
	if bj != 0 {
		e = C
		N = N + 4
		aA = bj
		goto I
	}
	goto l
Y:
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if bZ&32 != 0 {
		goto aa
	}
	if V == 19614240 {
		goto ab
	}
	b0 = Fn2866(m, V, 19614240)
	a = m.M
	if b0 == 0 {
		goto ac
	}
ab:
	b1 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, b1, 16789825)
	a = m.M
	W = -1
s:
	if -1 < W {
		goto ad
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bb {
		goto t
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	if bc != 0 {
		goto t
	}
	Fn2323(m, b)
	a = m.M
t:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto u
	}
	Fn2323(m, d)
	a = m.M
u:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf <= 1073741823 {
		goto ae
	}
	return 0
X:
	if 2147483646 < uint32(e+1073741823) {
		goto af
	}
	bU = 0
	z = *(*int32)(unsafe.Add(a, _consts[22]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[102])))
	if A == bU {
		goto ag
	}
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[102]))) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[103]))) = bW + -1
	Fn2386(m, A)
	a = m.M
	B = A
ah:
	a0 = e >> 31
	*(*int32)(unsafe.Add(a, uint32(B+12))) = e ^ a0 - a0
	a1 = 8
	*(*int32)(unsafe.Add(a, uint32(B+a1))) = int32(uint32(e)>>30)&2 | a1
	d = B
	goto e
af:
	q = Fn2589(m, 20)
	a = m.M
	if q != 0 {
		goto ai
	}
	bY = Fn4493(m)
	a = m.M
	d = 0
	goto e
ag:
	r = Fn2589(m, 16)
	a = m.M
	if r == 0 {
		bX = Fn4493(m)
		a = m.M
		d = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 19610276
	aZ = *(*int32)(unsafe.Add(a, _consts[104]))
	if 1073741823 < aZ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = aZ + 1
aj:
	Fn2386(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+8))) = 1
	B = r
	goto ah
ai:
	a2 = e >> 31
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 19610276
	a3 = *(*int32)(unsafe.Add(a, _consts[104]))
	if 1073741823 < a3 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = a3 + 1
ak:
	Fn2386(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+8))) = int32(uint32(e)>>30)&2 | 16
	S = q + 12
	T = e ^ a2 - a2
al:
	*(*int32)(unsafe.Add(a, uint32(S))) = T & 1073741823
	a4 = int32(uint32(T) >> 30)
	if a4 != 0 {
		S = S + 4
		T = a4
		goto al
	}
	d = q
	goto e
Z:
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	U = 0
	if a8 == U {
		l = U
		n = c
		goto b
	}
	f = U
	goto a
ad:
	Y = e + 1
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		C = Y
		goto d
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi != 0 {
		C = Y
		goto d
	}
	Fn2323(m, d)
	a = m.M
	C = Y
	goto d
aa:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a9 + 1
am:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
an:
	b2 = Fn1946(m, c, g, d)
	a = m.M
	W = b2
	goto s
ac:
	Fn4503(m, 16937485, 2799)
	a = m.M
	W = -1
	goto s
ae:
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	X = 0
	if bg == X {
		l = X
		n = c
		goto b
	}
	f = X
	goto a
M:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	if bl != 0 {
		f = c
		goto a
	}
	l = c
	n = b
	goto b
}
func Fn5190(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, o, p, X, Y, r, c, s, t, u, v, w, q, x, Z, y int32
	var aa, b, ab, d, ac, z, A, ad, e, ae, B, C, af, f, ag, D int32
	var E, ah, g, ai, F, G, aj, h, ak, H, I, al, i, am, J, K int32
	var an, j, ao, L, N, ap, k, aq, O, P, ar, l, as, Q, R, at int32
	var n, au, S, T, U, V int32
	W = 0
	o = *(*int32)(unsafe.Add(a, _consts[22]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	if p == W {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32]))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33]))) = Y + -1
	Fn2386(m, p)
	a = m.M
	c = p
n:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[22]))
	u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
	v = u + 4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	q = c + -8
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	x = c + -4
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w | Z&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = s
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = s
	y = t + 3824
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = u
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	b = c
o:
	if b == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn1784(m, ab)
	a = m.M
	if d == 0 {
		goto a
	}
	ac = Fn2031(m, b, 16792407, d)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	if ac < 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = Fn1784(m, ad)
	a = m.M
	if e == 0 {
		goto a
	}
	ae = Fn2031(m, b, 16783197, e)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	if ae < 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = Fn1784(m, af)
	a = m.M
	if f == 0 {
		goto a
	}
	ag = Fn2031(m, b, 16927066, f)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
e:
	if ag < 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = Fn1784(m, ah)
	a = m.M
	if g == 0 {
		goto a
	}
	ai = Fn2031(m, b, 16789747, g)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto f
	}
	Fn2323(m, g)
	a = m.M
f:
	if ai < 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	h = Fn1784(m, aj)
	a = m.M
	if h == 0 {
		goto a
	}
	ak = Fn2031(m, b, 16905176, h)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto g
	}
	Fn2323(m, h)
	a = m.M
g:
	if ak < 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn1784(m, al)
	a = m.M
	if i == 0 {
		goto a
	}
	am = Fn2031(m, b, 16905193, i)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto h
	}
	Fn2323(m, i)
	a = m.M
h:
	if am < 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	j = Fn1784(m, an)
	a = m.M
	if j == 0 {
		goto a
	}
	ao = Fn2031(m, b, 16853105, j)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto i
	}
	Fn2323(m, j)
	a = m.M
i:
	if ao < 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	k = Fn1784(m, ap)
	a = m.M
	if k == 0 {
		goto a
	}
	aq = Fn2031(m, b, 16910525, k)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto j
	}
	Fn2323(m, k)
	a = m.M
j:
	if aq < 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	l = Fn1784(m, ar)
	a = m.M
	if l == 0 {
		goto a
	}
	as = Fn2031(m, b, 16910460, l)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto k
	}
	Fn2323(m, l)
	a = m.M
k:
	if as < 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	n = Fn1784(m, at)
	a = m.M
	if n == 0 {
		goto a
	}
	au = Fn2031(m, b, 16837874, n)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto l
	}
	Fn2323(m, n)
	a = m.M
l:
	if au <= -1 {
		goto a
	}
	return b
b:
	return 0
m:
	r = Fn4588(m, 19611248)
	a = m.M
	if r != 0 {
		c = r
		goto n
	}
	Fn1928(m, 19614452)
	a = m.M
	b = 0
	goto o
a:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
	goto b
}
func Fn5223(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, b, an, z, ao, g, ap, aq, ar, as, at, A, au, av, aw, o int32
	var j, ax, p, ay, B, C, k, az, aA, aB, D, E, F, G, H, aC int32
	var I, J, d, aD, q, aE, f, h, K, l, i, aF, aG, L, N, O int32
	var aH, aI, aJ, P, Q, R, S, T, aK, aL, U, aM, aN, V, W, r int32
	var aO, aP, X, aQ, aR, c, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, Y, Z, aa, ab, a6, e, a7, n, a8, a9, ba, bb int32
	var ac, bc, bd, be, s, bf, bg, bh, t, bi, bj, bk, u, v, w, x int32
	var bl, ad, ae, bm, af, y, bn, ag, ah, ai, bo, bp, aj, ak, al int64
	_ = at
	am = m.G0
	b = am - 48
	m.G0 = b
	an = *(*int32)(unsafe.Add(a, _consts[105]))
	if an == 0 {
		goto k
	}
	D = 16923785
	E = 16897053
	F = 1
	G = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
a:
	m.G0 = b + 48
	return
m:
	Fn5272(m, b+16, 0, b+44)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if H != 0 {
		t = H
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(aC+3664))) = 1
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(I+3672))) = 1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[106]))) = 956
	J = 16
	d = b + J
	aD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	q = aD + 4136
	aE = m.G0
	f = aE - J
	m.G0 = f
	Fn4878(m, q)
	a = m.M
	h = 17256052
n:
	K = *(*int32)(unsafe.Add(a, uint32(h+-32)))
	l = l2 + K
	i = q + K
	aF = *(*int32)(unsafe.Add(a, uint32(h+-28)))
	switch aF {
	default:
	case 2:
		goto o
	case 4, 5, 6, 7, 8, 9:
		goto p
	case 10, 11:
		goto q
	case 12:
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
c:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if aN != 0 {
		h = h + 36
		goto n
	}
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(d))) = ah
f:
	m.G0 = f + 16
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if V != 0 {
		t = V
		goto b
	}
	W = b + 16
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aO = *(*int32)(unsafe.Add(a, _consts[107]))
	if r != aO {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r+3720)))
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[108]))) = r
s:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(W))) = ai
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if X != 0 {
		t = X
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 8589934592
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR
	bo = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aS = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aS == aQ {
		goto t
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))) = aT | 32
u:
	aV = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if aV == 0 {
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))) = aW | 32768
v:
	aX = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if aX == 0 {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))) = aY | 65536
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if aZ == 0 {
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))) = a0 | 1024
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if a1 == 0 {
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))) = a2 | 2048
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))) = a4 | 256
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if uint32(a5) < 3 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16888317
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16814458
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
g:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if Y != 0 {
		s = Y
		goto d
	}
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z != 0 {
		s = Z
		goto d
	}
	Fn5750(m, b)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if aa != 0 {
		s = aa
		goto d
	}
	ab = 1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = Fn5298(m, a6, ab)
	a = m.M
	if e != 0 {
		goto B
	}
	u = 16932370
	v = 16841496
	w = 0
	x = ab
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	goto a
k:
	Fn4892(m, b+16, l2, 19665168)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if z != 0 {
		k = z
		goto e
	}
	*(*int64)(unsafe.Add(a, _consts[113])) = 0
	ao = m.G0
	g = ao - 16
	m.G0 = g
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if ap != 0 {
		goto C
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, _consts[114])) = uint8(aq)
	ar = Fn51(m)
	a = m.M
	as = Fn4637(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(g))) = 16982795
	at = Fn5146(m, 19947808, 300, 16823383, g)
	a = m.M
C:
	m.G0 = g + 16
	Fn5466(m, b, l2)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	ad = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	A = base.I32_wrap_i64(ad)
	if A != 0 {
		k = A
		goto e
	}
	au = *(*int32)(unsafe.Add(a, _consts[115]))
	if au == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16923822
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792453
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
i:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	af = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	B = base.I32_wrap_i64(af)
	if B != 0 {
		k = B
		goto e
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int64)(unsafe.Add(a, _consts[116])) = y
	bn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	ag = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	C = base.I32_wrap_i64(ag)
	if C == 0 {
		goto m
	}
	k = C
e:
	az = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = aA
	E = aB
	F = k
	G = az
	goto l
D:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[117]))
	o = av
E:
	j = o + 8
	ax = *(*int32)(unsafe.Add(a, uint32(aw+o)))
	if ax != 0 {
		o = j
		goto E
	}
	p = Fn2550(m, j)
	a = m.M
	if p == 0 {
		Fn4863(m, b)
		a = m.M
		goto i
	}
	if j == 0 {
		goto F
	}
	ay = *(*int32)(unsafe.Add(a, _consts[117]))
	base.MemoryCopy(m, p, ay, j)
F:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	*(*int32)(unsafe.Add(a, _consts[115])) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	goto i
b:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = bj
	v = bk
	w = bi
	x = t
	goto h
j:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn2578(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	goto c
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aK = Fn4871(m, i, l, 0)
	a = m.M
	if -1 < aK {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16779548
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto f
q:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	N = 0
	Fn5221(m, f, q, N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if O == N {
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = aH
	R = aI
	S = aJ
	T = O
H:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	goto f
o:
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	goto c
G:
	if L == 0 {
		U = 0
		goto j
	}
	P = Fn2583(m, L)
	a = m.M
	if P != 0 {
		U = P
		goto j
	}
	Q = 0
	R = 16929571
	S = 16878784
	T = 1
	goto H
t:
	aU = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if aU != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16820385
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16814458
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto g
A:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	goto g
d:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = bg
	v = bh
	w = bf
	x = s
	goto h
B:
	*(*int32)(unsafe.Add(a, _consts[118])) = e
	a7 = Fn5698(m)
	a = m.M
	n = e + 16
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a8 | 2
	*(*int32)(unsafe.Add(a, uint32(e+108))) = a7
	a9 = *(*int32)(unsafe.Add(a, _consts[119]))
	if a9 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = e
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ba | 8
I:
	bb = *(*int32)(unsafe.Add(a, uint32(e+8)))
	Fn4646(m, bb)
	a = m.M
	Fn5344(m, e)
	a = m.M
	Fn4645(m, e, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	Fn5242(m, b+16, e)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ac != 0 {
		bc = *(*int32)(unsafe.Add(a, uint32(b)+24))
		bd = *(*int32)(unsafe.Add(a, uint32(b)+20))
		be = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = be
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bc
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bd
		*(*int32)(unsafe.Add(a, uint32(l0))) = ac
		goto a
	}
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	*(*int32)(unsafe.Add(a, _consts[120])) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	goto a
}
func Fn5247(m *base.Module, l0 int32, l1 int32) {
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
	if ao == 19614240 {
		goto n
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ao+84)))
	if dH&536870912 != 0 {
		goto n
	}
	dI = Fn2866(m, ao, 19614240)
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
	dU = Fn3444(m, bX, 16820089)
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
	if ax == 19614240 {
		goto o
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ax+84)))
	if dV&536870912 != 0 {
		goto o
	}
	dW = Fn2866(m, ax, 19614240)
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
	if aM == 19614240 {
		goto p
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aM+84)))
	if d7&536870912 != 0 {
		goto p
	}
	d8 = Fn2866(m, aM, 19614240)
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
	if cy == 19619052 {
		goto z
	}
	el = Fn2866(m, cy, 19619052)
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
	if aX == 19634640 {
		goto k
	}
	if aX == 19635216 {
		goto k
	}
	eq = Fn2866(m, aX, 19634640)
	a = m.M
	if eq != 0 {
		goto k
	}
	er = *(*int32)(unsafe.Add(a, uint32(f+4)))
	es = Fn2866(m, er, 19635216)
	a = m.M
	if es != 0 {
		goto k
	}
	Fn4503(m, 16937459, 3131)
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
	eA = *(*int32)(unsafe.Add(a, _consts[3]))
	eB = Fn4454(m, eA, 16951421, v)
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
	eK = Fn4492(m)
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
	if aG != 19635216 {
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
	cc = 19635216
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
	*(*int32)(unsafe.Add(a, _consts[121])) = fV
	fW = Fn9189(m, l0, 17032118, 9)
	a = m.M
	if -1 < fW {
		goto aJ
	}
	fX = *(*int32)(unsafe.Add(a, _consts[121]))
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
	f0 = Fn5844(m, l0, I+5+bH+10, 0-bH)
	a = m.M
	m.G0 = I + 16
aL:
	f1 = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = f1
	f2 = Fn9189(m, l0, 17021884, 1)
	a = m.M
	if -1 < f2 {
		goto G
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[121]))
	if f3 == 27 {
		goto aL
	}
G:
	f4 = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = f4
	f5 = Fn9189(m, l0, 17038673, 1)
	a = m.M
	if -1 < f5 {
		goto aM
	}
	f6 = *(*int32)(unsafe.Add(a, _consts[121]))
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
	if c7 == 19619052 {
		goto I
	}
	fn = Fn2866(m, c7, 19619052)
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
	if bo == 19614240 {
		goto u
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bo+84)))
	if fs&536870912 != 0 {
		goto u
	}
	ft = Fn2866(m, bo, 19614240)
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
	if be == 19614240 {
		goto v
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(be+84)))
	if e9&536870912 != 0 {
		goto v
	}
	fa = Fn2866(m, be, 19614240)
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
	*(*int32)(unsafe.Add(a, _consts[121])) = eR
	eS = Fn9189(m, l0, 17031986, 20)
	a = m.M
	if -1 < eS {
		goto K
	}
	eT = *(*int32)(unsafe.Add(a, _consts[121]))
	if eT == 27 {
		goto aR
	}
K:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn5739(m, l0, eX)
	a = m.M
	cD = 1
	cE = aV + cD
	cF = b + 28
	cG = b + 24
	cH = b + 20
	a5 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if a5 == 19614240 {
		goto w
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a5+84)))
	if eY&536870912 != 0 {
		goto w
	}
	eZ = Fn2866(m, a5, 19614240)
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
	if aZ != 19635428 {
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
		eE = *(*int32)(unsafe.Add(a, _consts[3]))
		eF = Fn4454(m, eE, 16951421, v+16)
		a = m.M
		a3 = -1
		goto B
	}
	eG = Fn3435(m, a2, B, 0, p, -1)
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
	eM = *(*int32)(unsafe.Add(a, _consts[122]))
	Fn4467(m, eM, 16906276)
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
	*(*int32)(unsafe.Add(a, _consts[121])) = eU
	eV = Fn9189(m, l0, 17032464, 2)
	a = m.M
	if -1 < eV {
		goto a5
	}
	eW = *(*int32)(unsafe.Add(a, _consts[121]))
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
	*(*int32)(unsafe.Add(a, _consts[121])) = fD
	fE = Fn9189(m, l0, 17032464, 2)
	a = m.M
	if -1 < fE {
		goto O
	}
	fF = *(*int32)(unsafe.Add(a, _consts[121]))
	if fF == 27 {
		goto bn
	}
O:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn5739(m, l0, fJ)
	a = m.M
	dl = 1
	dm = bn + dl
	dn = b + 28
	do = b + 24
	dp = b + 20
	bx = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bx == 19614240 {
		goto x
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bx+84)))
	if fK&536870912 != 0 {
		goto x
	}
	fL = Fn2866(m, bx, 19614240)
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
	*(*int32)(unsafe.Add(a, _consts[121])) = fG
	fH = Fn9189(m, l0, 17031986, 20)
	a = m.M
	if -1 < fH {
		goto bx
	}
	fI = *(*int32)(unsafe.Add(a, _consts[121]))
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
func Fn5258(m *base.Module, l0 int32, l1 int32) {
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
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	ad = Fn2968(m, l1, ac)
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
	ae = Fn2836(m, 19638760)
	a = m.M
	j = Fn1956(m, ae, 19702824)
	a = m.M
	if j != 0 {
		goto e
	}
	af = Fn4469(m)
	a = m.M
	if af == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16797220
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16819256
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16893740
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16819256
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[124]))) = j
	ag = Fn3151(m, l1)
	a = m.M
	if !(-1 < ag) {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16819206
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16819256
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		goto c
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	goto c
m:
	l = 0
	n = Fn2765(m, l1, 19926824, 19610488, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	o = 31
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(n) >> (uint(o) % 32))
	p = n >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p & 16893575
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p & 16819319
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
	al = Fn2968(m, l1, 19647344)
	a = m.M
	if al < 0 {
		goto d
	}
	am = Fn2968(m, l1, 19648080)
	a = m.M
	if am < 0 {
		goto d
	}
	an = Fn2968(m, l1, 19648292)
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16819141
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16819359
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto n
o:
	s = 0
	t = Fn2765(m, l1, 19926612, 19604080, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	u = 31
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(t) >> (uint(u) % 32))
	v = t >> (uint(u) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v & 16893600
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v & 16819237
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
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	as = Fn2968(m, l1, f)
	a = m.M
	if 0 <= as {
		goto q
	}
	y = -1
r:
	if !(-1 < y) {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16893686
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16818456
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	Fn1236(m, b, l1)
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
	if at != 378 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+148)))
	if au != 379 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f+200))) = 380
f:
	x = h + 8
	if x != 0 {
		h = x
		goto p
	}
	goto t
s:
	Fn1237(m, b, l1)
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
	C = Fn2765(m, l1, 19947584, 19656752, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	D = 31
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(C) >> (uint(D) % 32))
	E = C >> (uint(D) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E & 16893462
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E & 16819275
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
	aB = Fn2836(m, 19655884)
	a = m.M
	aC = Fn2031(m, aB, 16967902, 19731628)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[126]))
	if aC == 0 {
		goto u
	}
	if 1073741823 < g {
		goto g
	}
	G = g + -1
	*(*int32)(unsafe.Add(a, _consts[126])) = G
	if G != 0 {
		goto g
	}
	Fn2323(m, 19731628)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16818941
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792437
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
	*(*int32)(unsafe.Add(a, _consts[126])) = H
	if H != 0 {
		goto h
	}
	Fn2323(m, 19731628)
	a = m.M
h:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	goto v
w:
	aF = 0
	J = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, _consts[128])) = J
	K = J + 92
	a8 = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, _consts[129])) = a8
	aG = Fn2968(m, l1, 19656328)
	a = m.M
	if aG < aF {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[130]))) = 19656328
	a9 = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, _consts[131])) = a9
	aH = Fn2968(m, l1, 19656540)
	a = m.M
	if -1 < aH {
		goto y
	}
x:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[132])))
	if aI == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[132]))) = 0
	Fn2932(m, l1, 19656540)
	a = m.M
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[130])))
	if aJ == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[130]))) = 0
	Fn2932(m, l1, 19656328)
	a = m.M
A:
	L = 0
	Fn5395(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16818966
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16819380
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
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[132]))) = 19656540
	goto B
C:
	aM = m.G0
	d = aM - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 16936781
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16862936
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16862770
	*(*int32)(unsafe.Add(a, uint32(d))) = 16888370
	c = Fn5125(m, 17005385, d)
	a = m.M
	if c == 0 {
		goto b
	}
	O = Fn2836(m, 19606964)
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
	Fn2323(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16819062
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16819292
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
	aN = Fn2031(m, O, 16941426, c)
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
	Fn2323(m, c)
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
	Fn7578(m, b, l1)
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
func Fn5261(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[133]))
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
	*(*int32)(unsafe.Add(a, _consts[121])) = 8
	H = -1
s:
	av = Fn9173(m, H, s)
	a = m.M
	if av != 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aw&61440 != 16384 {
		goto g
	}
	aq = 16885740
t:
	A = 1
	B = aq
	C = 16811718
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = s + 144
	return
g:
	n = Fn3310(m, 16851753)
	a = m.M
	if n != 0 {
		goto u
	}
	h = 0
v:
	if h != 0 {
		goto w
	}
	aq = 16811735
	goto t
r:
	au = Fn9469(m, c)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if au == 0 {
		t = G
		goto f
	}
	Fn9470(m, c)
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
	*(*int32)(unsafe.Add(a, _consts[121])) = 8
	L = -1
y:
	k = 16811718
	l = 16811735
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	i = Fn5267(m, aB, h, L, 0, 16978997, aC, aD)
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
	Fn2323(m, h)
	a = m.M
	A = d
	B = e
	C = f
	goto c
u:
	ax = Fn4799(m, n)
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
	Fn2323(m, n)
	a = m.M
i:
	h = ax
	goto v
x:
	aA = Fn9469(m, c)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aA == 0 {
		u = K
		goto h
	}
	Fn9470(m, c)
	a = m.M
	u = K
	goto h
z:
	aE = *(*int32)(unsafe.Add(a, _consts[22]))
	aF = Fn5577(m, aE, 16942071, i)
	a = m.M
	N = 19721952
	aG = *(*int32)(unsafe.Add(a, _consts[22]))
	D = *(*int32)(unsafe.Add(a, uint32(aG+3840)))
	if D != 0 {
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aH, 16899179)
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
	Fn2323(m, i)
	a = m.M
k:
	o = *(*int32)(unsafe.Add(a, _consts[137]))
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
	*(*int32)(unsafe.Add(a, _consts[121])) = 8
	R = -1
C:
	S = 1
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	j = Fn5267(m, aN, h, R, S, 16977960, aO, aP)
	a = m.M
	if j == 0 {
		d = S
		e = l
		f = k
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[22]))
	aR = Fn5577(m, aQ, 16940393, j)
	a = m.M
	T = 19721980
	aS = *(*int32)(unsafe.Add(a, _consts[22]))
	E = *(*int32)(unsafe.Add(a, uint32(aS+3840)))
	if E != 0 {
		goto D
	}
	aT = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aT, 16899179)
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
	Fn2323(m, j)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, _consts[138]))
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
	*(*int32)(unsafe.Add(a, _consts[121])) = 8
	X = -1
F:
	q = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	b = Fn5267(m, aZ, h, X, q, 16978235, a0, 17278428)
	a = m.M
	if b == 0 {
		d = q
		e = l
		f = k
		goto a
	}
	r = Fn2348(m, b, 16880858)
	a = m.M
	if r == 0 {
		goto d
	}
	Y = Fn3380(m, r, 0)
	a = m.M
	if Y == 0 {
		goto b
	}
	x = Fn4105(m, Y)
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
	Fn2323(m, x)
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
	Fn2323(m, r)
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
	Fn2323(m, y)
	a = m.M
e:
	a1 = *(*int32)(unsafe.Add(a, _consts[22]))
	a2 = Fn5577(m, a1, 16941702, b)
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
	Fn2323(m, b)
	a = m.M
	d = q
	e = l
	f = k
	goto a
A:
	if i == 0 {
		aI = Fn1979(m, D, N, 0)
		a = m.M
		goto j
	}
	aJ = Fn1964(m, D, N, i)
	a = m.M
	goto j
B:
	aM = Fn9469(m, o)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(o)+56))
	if aM == 0 {
		v = Q
		goto l
	}
	Fn9470(m, o)
	a = m.M
	v = Q
	goto l
D:
	if j == 0 {
		aU = Fn1979(m, E, T, 0)
		a = m.M
		goto m
	}
	aV = Fn1964(m, E, T, j)
	a = m.M
	goto m
E:
	aY = Fn9469(m, p)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(p)+56))
	if aY == 0 {
		w = W
		goto o
	}
	Fn9470(m, p)
	a = m.M
	w = W
	goto o
G:
	aj = 19721924
	a3 = *(*int32)(unsafe.Add(a, _consts[22]))
	F = *(*int32)(unsafe.Add(a, uint32(a3+3840)))
	if F != 0 {
		goto H
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, a4, 16899179)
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
	Fn2323(m, b)
	a = m.M
q:
	am = 31
	an = z >> (uint(am) % 32)
	d = int32(uint32(z) >> (uint(am) % 32))
	e = an & 16811735
	f = an & 16811718
	goto a
I:
	z = a6
	goto p
H:
	if b == 0 {
		a5 = Fn1979(m, F, aj, 0)
		a = m.M
		z = a5 >> 31
		goto p
	}
	a6 = Fn1964(m, F, aj, b)
	a = m.M
	goto I
}
func Fn5473(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	at = *(*int32)(unsafe.Add(a, _consts[22]))
	au = *(*int32)(unsafe.Add(a, uint32(d+180)))
	B = au + -1
	s = at + B*28
	C = s + 91548
	if 10 < uint32(B) {
		goto p
	}
	D = s + 97240
q:
	av = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[26])))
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
	if ay == 19619052 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if az != 232 {
		goto c
	}
	G = 12
	H = h + G
	aA = m.G0
	j = aA - 16
	m.G0 = j
	aB = Fn2868(m, d, l2, j+G)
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
	aC = Fn3444(m, l2, 16941146)
	a = m.M
	if aC != 0 {
		goto j
	}
	aD = m.G0
	n = aD - 16
	m.G0 = n
	aE = Fn2868(m, 19638760, l2, n+12)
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
	Fn2323(m, e)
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
	Fn2323(m, b)
	a = m.M
c:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[139]))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(aZ)
	ao = l1 + 2
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0&7<<1)+uint32(_consts[140]))))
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
	Fn2323(m, b)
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
	if g != 19580204 {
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
	if g == 19582204 {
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
	if g == 19579924 {
		c = 6
		goto a
	}
	if g == 19606084 {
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
	af = Fn1933(m, aR, l2)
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
	x = base.B2i32(q == 19638760)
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
	if aU != 19611248 {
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
	aj = Fn1949(m, r, l2, z+12)
	a = m.M
	m.G0 = z + ai
	if 65536 <= uint32(aj) {
		goto b
	}
	ak = 207
	al = aj
	goto L
}
func Fn5742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, _consts[119]))
	if w == 0 {
		goto m
	}
	e = w
l:
	c = 16930996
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
	j = 16930980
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
	b = 16890744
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
	y = *(*int32)(unsafe.Add(a, _consts[141]))
	if y != 0 {
		f = y
		g = x
		goto c
	}
	b = 16890418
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
	*(*int32)(unsafe.Add(a, _consts[121])) = N
	O = Fn9189(m, l0, 17038673, 1)
	a = m.M
	if -1 < O {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, _consts[121]))
	if P == 27 {
		goto u
	}
f:
	if p != B {
		goto v
	}
w:
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = Q
	R = Fn9189(m, l0, 17037092, 4)
	a = m.M
	if -1 < R {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, _consts[121]))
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
	*(*int32)(unsafe.Add(a, _consts[121])) = X
	Y = Fn9189(m, l0, 16782271, 17)
	a = m.M
	if -1 < Y {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[121]))
	if Z == 27 {
		goto B
	}
h:
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(F)
	ae = *(*int32)(unsafe.Add(a, _consts[86]))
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
	*(*int32)(unsafe.Add(a, _consts[121])) = ag
	ah = Fn9189(m, l0, r, H)
	a = m.M
	if -1 < ah {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, _consts[121]))
	if ai == 27 {
		goto j
	}
k:
	aj = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = aj
	ak = Fn9189(m, l0, 17036285, 27)
	a = m.M
	if -1 < ak {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, _consts[121]))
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
	*(*int32)(unsafe.Add(a, _consts[121])) = ao
	ap = Fn9189(m, l0, 17034599, 21)
	a = m.M
	if -1 < ap {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, _consts[121]))
	if aq == 27 {
		goto E
	}
d:
	I = 0
	Fn5741(m, l0, d, I)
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
	*(*int32)(unsafe.Add(a, _consts[121])) = T
	U = Fn9189(m, l0, 17035808, 21)
	a = m.M
	if -1 < U {
		goto F
	}
	V = *(*int32)(unsafe.Add(a, _consts[121]))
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
	*(*int32)(unsafe.Add(a, _consts[121])) = aa
	ab = Fn9189(m, l0, 16782289, 9)
	a = m.M
	if -1 < ab {
		goto G
	}
	ac = *(*int32)(unsafe.Add(a, _consts[121]))
	if ac == 27 {
		goto g
	}
G:
	goto h
C:
	H = n
	goto j
}
func Fn5774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, au, ac, av, f, bK, bL, A, B, bM, bN, aw, ax, ad, s, ay int32
	var az, aA, aB, aC, ae, aD, bO, aE, bP, b, bQ, aF, aG, af, C, aH int32
	var c, D, aI, aJ, bR, E, bS, F, bT, aK, G, bU, ag, g, aL, aM int32
	var aN, aO, ah, aP, aQ, aR, ai, aS, aT, bV, t, aU, aV, e, bW, H int32
	var aW, bX, bY, aX, aj, I, bZ, J, K, b0, b1, aY, h, aZ, a0, a1 int32
	var a2, ak, a3, b2, a4, b3, i, u, b4, L, N, b5, b6, v, b7, a5 int32
	var O, a6, j, b8, a7, al, am, a8, k, a9, ba, b9, bb, bc, an, P int32
	var d, ca, Q, cb, R, cc, bd, S, cd, ao, l, be, bf, bg, bh, ap int32
	var bi, bj, bk, aq, bl, bm, ce, w, bn, bo, bp, T, cf, U, V, cg int32
	var ch, bq, n, br, bs, bt, bu, ar, bv, ci, bw, cj, o, x, ck, W int32
	var X, cl, cm, y, cn, bx, Y, by, p, co, bz, as, at, bA, q, bB int32
	var bC, cp, Z, bD, bE, aa, bF, bG, bH, bI, cq, ab, bJ, cr, cs, z int32
	_, _, _, _, _, _ = bY, b7, b8, cn, co, cs
	if l1 == 0 {
		goto l
	}
	r = Fn4724(m, l1, l0)
	a = m.M
	if r == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		z = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = au + 1
	return r
b:
	return z
l:
	ac = 0
	av = l0 + 4
	f = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if f != 0 {
		goto w
	}
	b = 19731580
i:
	if b == 0 {
		z = ac
		goto b
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if bQ == 0 {
		goto m
	}
	aF = b + 16
	if l2 == 0 {
		goto x
	}
	aG = 19697376
	af = aF
	C = l0 + 12
	aH = 0
y:
	c = *(*int32)(unsafe.Add(a, uint32(C+-4)))
	D = Fn4724(m, l2, c)
	a = m.M
	if D == 0 {
		goto z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if aI < 1073741824 {
		aX = aI
		aj = D
		goto n
	}
	I = D
o:
	bZ = 0
	J = *(*int32)(unsafe.Add(a, _consts[22]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[142])))
	if K == bZ {
		goto A
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[142]))) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[143]))) = b1 + -1
	Fn2386(m, K)
	a = m.M
	h = K
B:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	base.MemoryFill(m, h+16, int32(0), int32(8))
	aZ = *(*int32)(unsafe.Add(a, _consts[22]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+3836)))
	a1 = a0 + 4
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	ak = h + -8
	*(*int32)(unsafe.Add(a, uint32(a2))) = ak
	a3 = h + -4
	b2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 | b2&3
	a4 = aZ + 3824
	b3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a0
	*(*int32)(unsafe.Add(a, uint32(a1))) = ak
	i = h
C:
	if i == 0 {
		Z = I
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i+16))) = I
	u = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1024 < uint32(u) {
		goto D
	}
	k = u<<4 + 19674560
g:
	if k == 0 {
		aa = i
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i+20))) = k
	*(*int32)(unsafe.Add(a, uint32(af))) = i
	a9 = 4
	ba = aH + 1
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+a9))))
	if uint32(ba) < uint32(b9) {
		af = af + a9
		C = C + 8
		aH = ba
		goto y
	}
m:
	if l1 == 0 {
		goto j
	}
	cq = Fn4723(m, l1, l0, b)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if -1 < cq {
		goto E
	}
	if 1073741823 < ab {
		goto r
	}
	bJ = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	if bJ != 0 {
		goto r
	}
	Fn2323(m, b)
	a = m.M
r:
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	cs = Fn1228(m, cr)
	a = m.M
	return 0
w:
	if !(-1 < f) {
		Fn4503(m, 16937735, 40)
		a = m.M
		b = 0
		goto i
	}
	if 20 < uint32(f) {
		goto F
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[22]))
	A = bL + f<<3
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[102])))
	if B == bK {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[102]))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[103]))) = bN + -1
	Fn2386(m, B)
	a = m.M
	ad = B
G:
	*(*int32)(unsafe.Add(a, uint32(ad+12))) = -1
	s = ad
H:
	ay = f << 2
	if ay == 0 {
		goto I
	}
	base.MemoryFill(m, s+16, int32(0), ay)
I:
	az = *(*int32)(unsafe.Add(a, _consts[22]))
	aA = *(*int32)(unsafe.Add(a, uint32(az+3836)))
	aB = aA + 4
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	ae = s + -8
	*(*int32)(unsafe.Add(a, uint32(aC))) = ae
	aD = s + -4
	bO = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC | bO&3
	aE = az + 3824
	bP = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bP + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aA
	*(*int32)(unsafe.Add(a, uint32(aB))) = ae
	b = s
	goto i
t:
	b = 0
	goto i
J:
	ax = Fn4493(m)
	a = m.M
	if ax != 0 {
		s = ax
		goto H
	}
	goto t
s:
	aw = Fn4590(m, 19637168, f)
	a = m.M
	if aw != 0 {
		ad = aw
		goto G
	}
	goto t
F:
	if 536870907 < uint32(f) {
		goto J
	}
	goto s
a:
	bH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bH {
		z = ac
		goto b
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	if bI != 0 {
		z = ac
		goto b
	}
	Fn2323(m, b)
	a = m.M
	return 0
q:
	bF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bF {
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bG
	if bG != 0 {
		goto a
	}
	Fn2323(m, aa)
	a = m.M
	goto a
p:
	bD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bD {
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bE
	if bE != 0 {
		goto a
	}
	Fn2323(m, Z)
	a = m.M
	goto a
x:
	bb = 19697376
	bc = 0
	an = aF
	P = l0 + 12
K:
	d = *(*int32)(unsafe.Add(a, uint32(P+-4)))
	if d == 17479300 {
		goto L
	}
	if d&3 == 0 {
		l = d
		goto c
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ca != 0 {
		goto M
	}
	bn = d - d
N:
	bo = Fn3308(m, d, bn, 0, 16806747, 0)
	a = m.M
	if bo != 0 {
		T = bo
		goto k
	}
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aX + 1
	I = aj
	goto o
z:
	if c != 17479300 {
		goto O
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[144]))
	if 1073741823 < aJ {
		e = aG
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = aJ + 1
	e = aG
u:
	bW = Fn4723(m, l2, c, e)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if -1 < bW {
		goto P
	}
	if 1073741823 < H {
		goto v
	}
	aW = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto v
	}
	Fn2323(m, e)
	a = m.M
v:
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = Fn1228(m, bX)
	a = m.M
	goto a
O:
	if c&3 == 0 {
		g = c
		goto d
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bR != 0 {
		goto Q
	}
	aU = c - c
R:
	aV = Fn3308(m, c, aU, 0, 16806747, 0)
	a = m.M
	if aV == 0 {
		goto a
	}
	e = aV
	goto u
e:
	aU = t - c
	goto R
d:
	aL = g + -5
	aM = g + -4
S:
	aN = 4
	aO = aL + aN
	ah = aM + aN
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	aQ = -2139062144
	if (16843008-aP|aP)&aQ == aQ {
		aL = aO
		aM = ah
		goto S
	}
	aR = aO
	ai = ah
T:
	aS = 1
	aT = aR + aS
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bV != 0 {
		aR = aT
		ai = ai + aS
		goto T
	}
	t = aT
	goto e
Q:
	E = c + 1
	if E&3 == 0 {
		g = E
		goto d
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bS == 0 {
		t = E
		goto e
	}
	F = c + 2
	if F&3 == 0 {
		g = F
		goto d
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bT == 0 {
		t = F
		goto e
	}
	aK = 3
	G = c + aK
	if G&aK == 0 {
		g = G
		goto d
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bU == 0 {
		t = G
		goto e
	}
	ag = c + 4
	if ag&3 != 0 {
		t = ag
		goto e
	}
	g = ag
	goto d
P:
	if 1073741823 < H {
		I = e
		goto o
	}
	aX = H
	aj = e
	goto n
U:
	i = 0
	goto C
A:
	aY = Fn4590(m, 19637168, 2)
	a = m.M
	if aY != 0 {
		h = aY
		goto B
	}
	goto U
D:
	if 1073741823 < uint32(u) {
		goto V
	}
	b4 = 0
	L = *(*int32)(unsafe.Add(a, _consts[22]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[102])))
	if N == b4 {
		goto W
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[102]))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[103]))) = b6 + -1
	Fn2386(m, N)
	a = m.M
	O = N
X:
	*(*int32)(unsafe.Add(a, uint32(O+12))) = u
	a6 = 8
	*(*int32)(unsafe.Add(a, uint32(O+a6))) = a6
	k = O
	goto g
V:
	j = Fn2589(m, 20)
	a = m.M
	if j != 0 {
		goto Y
	}
	b8 = Fn4493(m)
	a = m.M
	k = 0
	goto g
W:
	v = Fn2589(m, 16)
	a = m.M
	if v == 0 {
		b7 = Fn4493(m)
		a = m.M
		k = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = 19610276
	a5 = *(*int32)(unsafe.Add(a, _consts[104]))
	if 1073741823 < a5 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = a5 + 1
Z:
	Fn2386(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v+8))) = 1
	O = v
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19610276
	a7 = *(*int32)(unsafe.Add(a, _consts[104]))
	if 1073741823 < a7 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = a7 + 1
aa:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 16
	al = u
	am = j + 12
ab:
	*(*int32)(unsafe.Add(a, uint32(am))) = al & 1073741823
	a8 = int32(uint32(al) >> 30)
	if a8 != 0 {
		al = a8
		am = am + 4
		goto ab
	}
	k = j
	goto g
k:
	cf = 0
	U = *(*int32)(unsafe.Add(a, _consts[22]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[142])))
	if V == cf {
		goto ac
	}
	cg = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[142]))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[143]))) = ch + -1
	Fn2386(m, V)
	a = m.M
	n = V
ad:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = -1
	base.MemoryFill(m, n+16, int32(0), int32(8))
	br = *(*int32)(unsafe.Add(a, _consts[22]))
	bs = *(*int32)(unsafe.Add(a, uint32(br+3836)))
	bt = bs + 4
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ar = n + -8
	*(*int32)(unsafe.Add(a, uint32(bu))) = ar
	bv = n + -4
	ci = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu | ci&3
	bw = br + 3824
	cj = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = cj + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bs
	*(*int32)(unsafe.Add(a, uint32(bt))) = ar
	o = n
ae:
	if o == 0 {
		Z = T
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o+16))) = T
	x = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1024 < uint32(x) {
		goto af
	}
	q = x<<4 + 19674560
h:
	if q == 0 {
		aa = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o+20))) = q
	*(*int32)(unsafe.Add(a, uint32(an))) = o
	bB = 4
	bC = bc + 1
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(l0+bB))))
	if uint32(bC) < uint32(cp) {
		bc = bC
		an = an + bB
		P = P + 8
		goto K
	}
	goto m
L:
	bp = *(*int32)(unsafe.Add(a, _consts[144]))
	if 1073741823 < bp {
		T = bb
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = bp + 1
	T = bb
	goto k
f:
	bn = w - d
	goto N
c:
	be = l + -5
	bf = l + -4
ag:
	bg = 4
	bh = be + bg
	ap = bf + bg
	bi = *(*int32)(unsafe.Add(a, uint32(ap)))
	bj = -2139062144
	if (16843008-bi|bi)&bj == bj {
		be = bh
		bf = ap
		goto ag
	}
	bk = bh
	aq = ap
ah:
	bl = 1
	bm = bk + bl
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if ce != 0 {
		bk = bm
		aq = aq + bl
		goto ah
	}
	w = bm
	goto f
M:
	Q = d + 1
	if Q&3 == 0 {
		l = Q
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cb == 0 {
		w = Q
		goto f
	}
	R = d + 2
	if R&3 == 0 {
		l = R
		goto c
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cc == 0 {
		w = R
		goto f
	}
	bd = 3
	S = d + bd
	if S&bd == 0 {
		l = S
		goto c
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cd == 0 {
		w = S
		goto f
	}
	ao = d + 4
	if ao&3 != 0 {
		w = ao
		goto f
	}
	l = ao
	goto c
ai:
	o = 0
	goto ae
ac:
	bq = Fn4590(m, 19637168, 2)
	a = m.M
	if bq != 0 {
		n = bq
		goto ad
	}
	goto ai
af:
	if 1073741823 < uint32(x) {
		goto aj
	}
	ck = 0
	W = *(*int32)(unsafe.Add(a, _consts[22]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[102])))
	if X == ck {
		goto ak
	}
	cl = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[102]))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[103]))) = cm + -1
	Fn2386(m, X)
	a = m.M
	Y = X
al:
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = x
	by = 8
	*(*int32)(unsafe.Add(a, uint32(Y+by))) = by
	q = Y
	goto h
aj:
	p = Fn2589(m, 20)
	a = m.M
	if p != 0 {
		goto am
	}
	co = Fn4493(m)
	a = m.M
	q = 0
	goto h
ak:
	y = Fn2589(m, 16)
	a = m.M
	if y == 0 {
		cn = Fn4493(m)
		a = m.M
		q = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 19610276
	bx = *(*int32)(unsafe.Add(a, _consts[104]))
	if 1073741823 < bx {
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = bx + 1
an:
	Fn2386(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y+8))) = 1
	Y = y
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 19610276
	bz = *(*int32)(unsafe.Add(a, _consts[104]))
	if 1073741823 < bz {
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = bz + 1
ao:
	Fn2386(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 16
	as = x
	at = p + 12
ap:
	*(*int32)(unsafe.Add(a, uint32(at))) = as & 1073741823
	bA = int32(uint32(as) >> 30)
	if bA != 0 {
		as = bA
		at = at + 4
		goto ap
	}
	q = p
	goto h
j:
	z = b
	goto b
E:
	if 1073741823 < ab {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 1
	goto j
}
func Fn5789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, _consts[145]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC != 0 {
		g = aB
		f = aC
		goto j
	}
	x = -1
	h = *(*int32)(unsafe.Add(a, _consts[146]))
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
	P = *(*int32)(unsafe.Add(a, _consts[147]))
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
	R = 17479328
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
	*(*int32)(unsafe.Add(a, _consts[146])) = h + 1
	b = x
a:
	m.G0 = c + 64
	return b
j:
	e = g + 4
	*(*int32)(unsafe.Add(a, _consts[145])) = e
	if f != 45 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a7 != 0 {
		goto o
	}
	aI = -1
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[148]))
	if a9 == a8 {
		b = aI
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, _consts[138]))
	bb = Fn9501(m, 17034082, 21, 1, ba)
	a = m.M
	b = aI
	goto a
m:
	T = *(*int32)(unsafe.Add(a, _consts[149]))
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
	V = 17479340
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
		*(*int32)(unsafe.Add(a, _consts[146])) = h + 1
		b = 104
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[150]))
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
	Z = 17479368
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
	*(*int32)(unsafe.Add(a, _consts[146])) = h + 1
	if base.B2i32(n < o)-base.B2i32(o < n) != 0 {
		g = aD
		f = aE
		goto j
	}
	b = 86
	goto a
n:
	aW = 17479468
	if f == 0 {
		goto r
	}
	aX = 17479464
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
	bx = *(*int32)(unsafe.Add(a, _consts[148]))
	if bx == bw {
		b = aZ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = base.I32_extend8_s(f)
	by = *(*int32)(unsafe.Add(a, _consts[138]))
	a0 = c + 32
	bz = m.G0
	a1 = 16
	ay = bz - a1
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = a0
	bA = Fn9572(m, by, 17035302, a0)
	a = m.M
	m.G0 = ay + a1
	b = aZ
	goto a
o:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, _consts[151]))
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
	ad = 17479584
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
	G = *(*int32)(unsafe.Add(a, _consts[152]))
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
	ah = 17479672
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
	I = *(*int32)(unsafe.Add(a, _consts[153]))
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
	al = 17479708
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
	K = *(*int32)(unsafe.Add(a, _consts[154]))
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
	ap = 17479744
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
	bd = *(*int32)(unsafe.Add(a, _consts[148]))
	if bd == bc {
		b = aR
		goto a
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[146]))
	bg = *(*int32)(unsafe.Add(a, uint32(l1+bf<<2+-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bg
	bh = *(*int32)(unsafe.Add(a, _consts[138]))
	as = 16
	aS = c + as
	bi = m.G0
	at = bi - as
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = aS
	bj = Fn9572(m, bh, 17033238, aS)
	a = m.M
	m.G0 = at + as
	b = aR
	goto a
b:
	bk = 0
	*(*int32)(unsafe.Add(a, _consts[145])) = 17479320
	aT = N * 12
	if aK != bk {
		bl = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[155])))
		b = bl
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[146]))
	if O < l0 {
		goto C
	}
	aU = 95
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[148]))
	if bn == bm {
		b = aU
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1+O<<2+-4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	bp = *(*int32)(unsafe.Add(a, _consts[138]))
	bq = m.G0
	aV = 16
	au = bq - aV
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = c
	br = Fn9572(m, bp, 17033145, c)
	a = m.M
	m.G0 = au + aV
	b = aU
	goto a
C:
	bs = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = O + 1
	bt = *(*int32)(unsafe.Add(a, uint32(l1+O<<2)))
	*(*int32)(unsafe.Add(a, _consts[156])) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[155])))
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
	*(*int32)(unsafe.Add(a, _consts[145])) = 17479320
	*(*int32)(unsafe.Add(a, _consts[156])) = e
k:
	b = f
	goto a
r:
	bv = Fn9555(m, aW)
	a = m.M
	ax = aW + bv<<2
	goto w
u:
	aY = av
	goto v
D:
	az = *(*int32)(unsafe.Add(a, _consts[146]))
	if az < l0 {
		goto E
	}
	a2 = 95
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[148]))
	if bF == bE {
		b = a2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = base.I32_extend8_s(f)
	bG = *(*int32)(unsafe.Add(a, _consts[138]))
	a3 = c + 48
	bH = m.G0
	a4 = 16
	aA = bH - a4
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = a3
	bI = Fn9572(m, bG, 17034104, a3)
	a = m.M
	m.G0 = aA + a4
	b = a2
	goto a
E:
	bJ = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = az + 1
	bK = *(*int32)(unsafe.Add(a, uint32(l1+az<<2)))
	*(*int32)(unsafe.Add(a, _consts[156])) = bK
	goto k
}
func Fn5895(m *base.Module, l0 int32, l1 int32) int32 {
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
	al = *(*int32)(unsafe.Add(a, _consts[22]))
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
	r = *(*int32)(unsafe.Add(a, _consts[22]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[157])))
	if s == H {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[157]))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[158]))) = aC + -1
	Fn2386(m, s)
	a = m.M
	j = s
p:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = 0
	J = *(*int32)(unsafe.Add(a, _consts[22]))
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
	*(*int32)(unsafe.Add(a, uint32(b+128))) = 16856896
	*(*int32)(unsafe.Add(a, uint32(b+124))) = an
	*(*int32)(unsafe.Add(a, uint32(b+120))) = 16817659
	*(*int32)(unsafe.Add(a, uint32(b+116))) = ao
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 16903652
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 16926925
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 16810552
	Q = 16777625
	R = b + 96
	y = 0
	aF = m.G0
	g = aF - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Q
	t = Fn5126(m, Q, y)
	a = m.M
	if t < y {
		d = y
		goto c
	}
	if t != 0 {
		goto r
	}
	d = 19619644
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
	Fn2323(m, d)
	a = m.M
h:
	if A != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b+88))) = a8
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 16856896
	*(*int32)(unsafe.Add(a, uint32(b+76))) = ax
	*(*int32)(unsafe.Add(a, uint32(b+72))) = 16817659
	*(*int32)(unsafe.Add(a, uint32(b+68))) = ay
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 16903652
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 16926925
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16810552
	W = 16777625
	X = b + 48
	B = 0
	aO = m.G0
	h = aO - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	u = Fn5126(m, W, B)
	a = m.M
	if u < B {
		e = B
		goto d
	}
	if u != 0 {
		goto u
	}
	e = 19619644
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
	Fn2323(m, e)
	a = m.M
k:
	if D != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b+40))) = a7
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 16856896
	*(*int32)(unsafe.Add(a, uint32(b+28))) = as
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 16817659
	*(*int32)(unsafe.Add(a, uint32(b+20))) = at
	ac = 16
	*(*int32)(unsafe.Add(a, uint32(b+ac))) = 16903652
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16926925
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(b))) = 16810552
	ad = 16777625
	E = 0
	aX = m.G0
	i = aX - ac
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ad
	v = Fn5126(m, ad, E)
	a = m.M
	if v < E {
		f = E
		goto e
	}
	if v != 0 {
		goto x
	}
	f = 19619644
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
	Fn2323(m, f)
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
	I = Fn4588(m, 19608672)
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
	Fn2323(m, c)
	a = m.M
	q = k
	goto b
r:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aG
	if t == 1 {
		aH = Fn5127(m, g+8, g+4)
		a = m.M
		d = aH
		goto c
	}
	aI = Fn5128(m, g+8, g+4, 0, t)
	a = m.M
	d = aI
	goto c
f:
	Fn4503(m, 16937432, 569)
	a = m.M
	A = -1
	goto g
t:
	aN = Fn1700(m, c, d)
	a = m.M
	A = aN
	goto g
u:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aP
	if u == 1 {
		aQ = Fn5127(m, h+8, h+4)
		a = m.M
		e = aQ
		goto d
	}
	aR = Fn5128(m, h+8, h+4, 0, u)
	a = m.M
	e = aR
	goto d
i:
	Fn4503(m, 16937432, 569)
	a = m.M
	D = -1
	goto j
w:
	aW = Fn1700(m, c, e)
	a = m.M
	D = aW
	goto j
x:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aY
	if v == 1 {
		aZ = Fn5127(m, i+8, i+4)
		a = m.M
		f = aZ
		goto e
	}
	a0 = Fn5128(m, i+8, i+4, 0, v)
	a = m.M
	f = a0
	goto e
l:
	Fn4503(m, 16937432, 569)
	a = m.M
	G = -1
	goto m
z:
	a5 = Fn1700(m, c, f)
	a = m.M
	G = a5
	goto m
}
func Fn6073(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = 19857096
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
	bp = *(*int32)(unsafe.Add(a, _consts[3]))
	bq = Fn4454(m, bp, 16899538, t)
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
	ah = *(*int32)(unsafe.Add(a, _consts[122]))
	bu = m.G0
	u = bu - 16
	m.G0 = u
	o = Fn509(m, l1)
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
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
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
	cl = *(*int32)(unsafe.Add(a, _consts[122]))
	Fn4467(m, cl, 16906053)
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
	if bG != 19636064 {
		goto D
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ar = 4
	b = *(*int32)(unsafe.Add(a, uint32(bH+ar)))
	as = d + 12
	at = d + 8
	v = d + ar
	au = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if au != 19619644 {
		goto E
	}
	I = 1
F:
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	av = I
G:
	aw = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aw != 19619644 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = av >> 31 & 2147483647
I:
	ax = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ax != 19619644 {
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
	R = Fn2589(m, Q+aG)
	a = m.M
	if R != 0 {
		goto U
	}
	bV = Fn4493(m)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[22]))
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
	ai = Fn1792(m, o)
	a = m.M
	if ai != -1 {
		r = ai
		goto m
	}
	bv = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*int32)(unsafe.Add(a, uint32(G+88)))
	if aj == bv {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if ak == 0 {
		goto c
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[11]))
	by = Fn4470(m, ak, bx)
	a = m.M
	if by == bw {
		goto c
	}
	Fn4460(m, G)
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
	Fn2323(m, o)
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
	bC = Fn4459(m, G, ah, 16846570, u)
	a = m.M
	goto c
X:
	al = -2147483648
	goto Y
D:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, cj, 16809095)
	a = m.M
	h = ci
	goto a
n:
	J = ay
	goto j
E:
	bI = Fn4095(m, au, v)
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
	bJ = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bJ, 16851345)
	a = m.M
	J = -1
	goto j
o:
	ay = -1
	goto n
H:
	bK = Fn4095(m, aw, as)
	a = m.M
	if bK == 0 {
		goto o
	}
	goto I
J:
	bM = Fn4095(m, ax, at)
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
	Fn4503(m, 16938161, 807)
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
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = Fn1228(m, bZ)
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
	Fn4586(m, j)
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
	Fn2386(m, j)
	a = m.M
ai:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	if bY&4 == 0 {
		goto aj
	}
	Fn2054(m, j, f)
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
	Fn2386(m, j)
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
	e = Fn2863(m, b1, S)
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
	b3 = Fn4493(m)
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
	Fn2323(m, e)
	a = m.M
	goto d
an:
	aP = Fn2579(m, aO)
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
func Fn6132(m *base.Module, l0 int32) int32 {
	a := m.M
	var aK, g, k, K, aL, l, aM, u, aN, L, N, v, O, P, aO, w int32
	var aP, Q, aQ, aR, aS, aT, j, R, aU, aV, aW, d, aX, aY, aZ, S int32
	var n, x, T, o, p, a0, a1, U, f, V, W, X, Y, y, Z, a2 int32
	var aa, a3, q, ab, ac, a4, z, A, ad, ae, a5, b, h, a6, af, a7 int32
	var ag, a8, a9, ba, bb, bc, ah, ai, bd, aj, be, ak, al, am, bf, e int32
	var bg, bh, an, ao, ap, r, i, bi, bj, aq, ar, B, as, bk, bl, bm int32
	var bn, C, at, au, bo, bp, D, av, aw, bq, E, ax, br, s, t, F int32
	var ay, bs, bt, az, G, aA, bu, bv, aB, H, aC, bw, bx, aD, I, aE int32
	var aF, J, aG, aH, aI, by, bz, aJ, bA, c int32
	_, _, _, _ = aT, aV, aZ, bn
	aK = m.G0
	g = aK - 32
	m.G0 = g
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = 19859136
	aL = m.G0
	l = aL - 16
	m.G0 = l
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k+85))))
	if aM&2 == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(k+448)))
	if u == 0 {
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u+44)))
	if aN == K {
		j = u
		goto h
	}
r:
	L = *(*int32)(unsafe.Add(a, uint32(k+172)))
	N = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if N < 2 {
		goto g
	}
	v = L + 20
	O = N + -1
s:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(P+85))))
	if aO&2 == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(P+448)))
	if w == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w+44)))
	if aP == K {
		j = w
		goto h
	}
i:
	Q = O + -1
	if Q != 0 {
		v = v + 4
		O = Q
		goto s
	}
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[3]))
	aT = Fn4454(m, aS, 16899538, l)
	a = m.M
	j = aR
h:
	m.G0 = l + 16
	if j != 0 {
		goto t
	}
	c = 0
a:
	m.G0 = g + 32
	return c
t:
	R = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if R == 19619052 {
		goto j
	}
	aU = Fn2866(m, R, 19619052)
	a = m.M
	if aU != 0 {
		goto j
	}
	aV = Fn4492(m)
	a = m.M
	d = 0
u:
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(g))) = 16940377
		aX = 0
		aY = *(*int32)(unsafe.Add(a, _consts[9]))
		aZ = Fn4454(m, aY, 16921058, g)
		a = m.M
		c = aX
		goto a
	}
	S = l0 + 16
	n = *(*int32)(unsafe.Add(a, uint32(S)))
	x = 0
	T = 0
	o = *(*int32)(unsafe.Add(a, _consts[22]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157])))
	if p == T {
		goto v
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157]))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[158]))) = a1 + -1
	Fn2386(m, p)
	a = m.M
	f = p
w:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 0
	V = *(*int32)(unsafe.Add(a, _consts[22]))
	W = *(*int32)(unsafe.Add(a, uint32(V+3836)))
	X = W + 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	y = f + -8
	*(*int32)(unsafe.Add(a, uint32(Y))) = y
	Z = f + -4
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y | a2&3
	*(*int32)(unsafe.Add(a, uint32(f+16))) = x
	*(*int32)(unsafe.Add(a, uint32(f+8))) = x
	aa = V + 3824
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = W
	*(*int32)(unsafe.Add(a, uint32(X))) = y
	q = f
x:
	*(*int32)(unsafe.Add(a, uint32(S))) = q
	if n == 0 {
		z = q
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		z = q
		goto k
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto y
	}
	Fn2323(m, n)
	a = m.M
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	z = a4
k:
	if z == 0 {
		c = x
		goto a
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+36))) = uint8(A)
	ad = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(ad))) = A
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = A
	ae = l0 + 40
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = Fn592(m, a5)
	a = m.M
	if b != 0 {
		goto A
	}
	h = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(a6+88)))
	if af == h {
		ag = h
		goto B
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = a7
B:
	if ag != 0 {
		c = h
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if a8 != 0 {
		goto C
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if a9 != 4 {
		c = h
		goto a
	}
C:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba+10))))
	if bb == 0 {
		goto D
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn4467(m, bc, 16939387)
	a = m.M
	c = h
	goto a
j:
	aW = *(*int32)(unsafe.Add(a, uint32(j+12)))
	d = aW
	goto u
E:
	q = T
	goto x
v:
	U = Fn4588(m, 19608672)
	a = m.M
	if U == 0 {
		goto E
	}
	f = U
	goto w
l:
	aJ = l0 + 16
	bA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	c = bA
	goto a
A:
	as = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if bk&16 != 0 {
		goto F
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	bm = *(*int32)(unsafe.Add(a, uint32(as+12)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bm
	bn = Fn4454(m, bl, 17013256, g+16)
	a = m.M
	C = 0
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		c = C
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au == 0 {
		J = C
		goto c
	}
	c = C
	goto a
D:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	ai = 12
	bd = *(*int32)(unsafe.Add(a, uint32(l0+ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(bd+ai)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if be != 1 {
		goto d
	}
	if ah != 0 {
		goto d
	}
	if aj&-2 != 4 {
		goto d
	}
	ak = 19619644
	al = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < al {
		i = ak
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = al + 1
	i = ak
m:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bj = Fn1701(m, bi, i)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto n
	}
	Fn2323(m, i)
	a = m.M
n:
	B = bj >> 31
o:
	if -1 < B {
		goto l
	}
	c = h
	goto a
d:
	am = -1
	bf = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	e = Fn3316(m, 4, bf, ah)
	a = m.M
	if e == 0 {
		B = am
		goto o
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if bg == 1 {
		goto G
	}
	r = e
e:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 0
	i = r
	goto m
G:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if bh == 0 {
		r = e
		goto e
	}
	switch aj + -2 {
	case 0, 2:
	default:
		r = e
		goto e
	}
	an = Fn578(m, e)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto p
	}
	Fn2323(m, e)
	a = m.M
p:
	if an == 0 {
		B = am
		goto o
	}
	r = an
	goto e
b:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		goto q
	}
	Fn2323(m, b)
	a = m.M
q:
	aI = 0
	by = Fn6134(m, l0, d, -2)
	a = m.M
	if by < aI {
		c = aI
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bz != 0 {
		goto z
	}
	goto l
c:
	Fn2323(m, b)
	a = m.M
	c = J
	goto a
F:
	bo = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bo != 0 {
		goto H
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn4467(m, bp, 16847437)
	a = m.M
	D = 0
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < av {
		c = D
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	if aw == 0 {
		J = D
		goto c
	}
	c = D
	goto a
H:
	bq = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bq + 1
	E = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if E&32 == 0 {
		goto I
	}
	if E&64 != 0 {
		goto J
	}
	ax = 28
K:
	s = b + ax
L:
	t = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if t == 0 {
		goto b
	}
	switch int32(uint32(E)>>2)&7 + -1 {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	H = s
	aC = t
O:
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	bx = Fn6134(m, l0, d, bw)
	a = m.M
	if bx <= -1 {
		goto f
	}
	aD = aC + -1
	if aD == 0 {
		goto b
	}
	H = H + 4
	aC = aD
	goto O
I:
	br = *(*int32)(unsafe.Add(a, uint32(b+28)))
	s = br
	goto L
J:
	ax = 20
	goto K
f:
	I = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aE {
		c = I
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	if aF != 0 {
		c = I
		goto a
	}
	J = I
	goto c
N:
	G = s
	aA = t
P:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	bv = Fn6134(m, l0, d, bu)
	a = m.M
	if bv < 0 {
		goto f
	}
	aB = aA + -1
	if aB != 0 {
		G = G + 2
		aA = aB
		goto P
	}
	goto b
M:
	F = s
	ay = t
Q:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bt = Fn6134(m, l0, d, bs)
	a = m.M
	if bt < 0 {
		goto f
	}
	az = ay + -1
	if az != 0 {
		F = F + 1
		ay = az
		goto Q
	}
	goto b
	goto b
}
func Fn6824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, aq, ar, y, as, at, au, s, l, av, z, n, A, B, aw, ax int32
	var ay, C, D, E, i, az, o, p, aA, aB, F, f, G, H, I, J int32
	var t, K, aC, L, aD, b, N, O, P, aE, e, Q, R, S, T, aF int32
	var aG, j, U, V, W, aH, u, X, c, k, Y, Z, g, aa, ab, ac int32
	var ad, aI, ae, af, h, aJ, ag, ah, aK, aL, aM, v, q, aN, ai, r int32
	var aj, ak, aO, aP, aQ, al, am, an, w, ao, ap, d int32
	_ = aI
	x = -1
	aq = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	if ar == 0 {
		d = x
		goto a
	}
	if l1 != 0 {
		goto m
	}
	i = 19619644
n:
	az = 0
	o = *(*int32)(unsafe.Add(a, _consts[22]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[100])))
	if p == az {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[100]))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[101]))) = aB + -1
	Fn2386(m, p)
	a = m.M
	f = p
p:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	base.MemoryFill(m, f+16, int32(0), int32(4))
	G = *(*int32)(unsafe.Add(a, _consts[22]))
	H = *(*int32)(unsafe.Add(a, uint32(G+3836)))
	I = H + 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	t = f + -8
	*(*int32)(unsafe.Add(a, uint32(J))) = t
	K = f + -4
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J | aC&3
	L = G + 3824
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aD + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	*(*int32)(unsafe.Add(a, uint32(I))) = t
	b = f
q:
	if b != 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		d = x
		goto a
	}
	O = -1
	P = N + O
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		d = O
		goto a
	}
	Fn2323(m, i)
	a = m.M
	return -1
a:
	return d
m:
	y = Fn3308(m, l1, l2, 0, 16795051, 0)
	a = m.M
	if y != 0 {
		i = y
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if as == 0 {
		goto f
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[159]))
	if au == at {
		goto f
	}
	s = 0
	l = 19876064
s:
	av = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	z = av + s
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	if B != 0 {
		goto d
	}
	Fn2323(m, n)
	a = m.M
d:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(l+-28)))
	m.T0[ax].(func(*base.Module, int32, int32))(m, aw, 0)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if ay != 0 {
		s = s + 4
		l = l + 32
		goto s
	}
f:
	C = l0 + 8
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(D+132))) = 2865
t:
	E = *(*int32)(unsafe.Add(a, uint32(C)))
	if E == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E+80))) = 2866
u:
	return -1
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = i
	aE = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	e = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	if e != 0 {
		goto v
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		d = Q
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		d = Q
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
w:
	b = 0
	goto q
o:
	F = Fn4590(m, 19637168, 1)
	a = m.M
	if F != 0 {
		f = F
		goto p
	}
	goto w
v:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
x:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	j = Fn900(m, aG, e, b, aF)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto g
	}
	Fn2323(m, e)
	a = m.M
g:
	if j != 0 {
		goto b
	}
	W = 381
	aH = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	X = Fn4461(m, u)
	a = m.M
	c = Fn1927(m)
	a = m.M
	if c == aH {
		goto c
	}
	k = Fn988(m, 16937951, 16939503, W)
	a = m.M
	if k != 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	Fn4487(m, X)
	a = m.M
z:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h+520)))
	switch aJ {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	if j != 0 {
		goto E
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if aK == 0 {
		goto i
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[159]))
	if aM == aL {
		goto i
	}
	v = 0
	q = 19876064
F:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ai = aN + v
	r = *(*int32)(unsafe.Add(a, uint32(ai)))
	if r == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto e
	}
	Fn2323(m, r)
	a = m.M
e:
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(q+-28)))
	m.T0[aP].(func(*base.Module, int32, int32))(m, aO, 0)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if aQ != 0 {
		v = v + 4
		q = q + 32
		goto F
	}
i:
	al = l0 + 8
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(am+132))) = 2865
G:
	an = *(*int32)(unsafe.Add(a, uint32(al)))
	if an == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(an+80))) = 2866
H:
	return -1
y:
	g = Fn1511(m, u, k, c, 0)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto k
	}
	Fn2323(m, k)
	a = m.M
k:
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g+20))) = W
	Fn4451(m, u, X)
	a = m.M
	aI = Fn5731(m, g)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto l
	}
	Fn2323(m, g)
	a = m.M
l:
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(h+520))) = 2
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(h+304))) = 36
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(h+520))) = 2
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(h+304))) = 44
	goto b
E:
	w = 0
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		d = w
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		d = w
		goto a
	}
	Fn2323(m, j)
	a = m.M
	d = w
	goto a
}
func Fn6932(m *base.Module, l0 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, _consts[160]))
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4458(m, aD, aC, aB)
	a = m.M
	return 0
e:
	Fn2323(m, aA)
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
	Fn2323(m, r)
	a = m.M
g:
	G = 0
	if c == G {
		o = G
		goto b
	}
	if c != 19619644 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, _consts[21])) = aw
	if aw != 0 {
		goto a
	}
	Fn2323(m, 19619644)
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
	if ae == 19619644 {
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
	if aH == 19608672 {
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
	j = Fn2414(m, 7)
	a = m.M
	if j == w {
		x = w
		goto k
	}
	k = Fn3436(m, j, g)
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
	Fn2323(m, j)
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
	Fn2323(m, g)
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
	if aU == 19608672 {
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
	if aj == 19619644 {
		o = b
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ak = Fn2344(m, aT, aj, 2)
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
	Fn2323(m, b)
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
	Fn2323(m, b)
	a = m.M
p:
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = Fn1228(m, aR)
	a = m.M
	return 0
v:
	Z = A << 1
	if 268435455 < uint32(Z) {
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	B = Fn2581(m, aM, A<<4)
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
	l = Fn2414(m, 7)
	a = m.M
	if l == E {
		F = E
		goto m
	}
	n = Fn3436(m, l, h)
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
	Fn2323(m, l)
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
	Fn2323(m, h)
	a = m.M
	f = n
	goto d
u:
	ax = Fn2345(m, c)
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
	Fn2323(m, c)
	a = m.M
r:
	if -1 < ax {
		goto a
	}
	o = G
	goto b
}
func Fn6958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aR = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, aR, 16900702)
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
	if p == 19614240 {
		q = o
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if aU&536870912 != 0 {
		q = o
		goto d
	}
	T = 19614240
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
	aW = *(*int32)(unsafe.Add(a, _consts[3]))
	aX = Fn4454(m, aW, 16950600, b)
	a = m.M
	c = l
a:
	m.G0 = b + 32
	return c
p:
	aS = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aT = Fn4600(m, l1, l1+16, aS, 16791268, n+12, 0)
	a = m.M
	S = aT
	goto q
v:
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = Fn1228(m, bi)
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
	Fn2323(m, O)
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
	Fn2323(m, v)
	a = m.M
e:
	aC = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < aC {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = aC + 1
x:
	aD = l0 + 12
	bg = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 19619644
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
	Fn2323(m, K)
	a = m.M
l:
	L = 0
	aG = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < aG {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = aG + 1
y:
	aH = l0 + 16
	bh = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 19619644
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
	Fn2323(m, N)
	a = m.M
	c = L
	goto a
f:
	bd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bd != 19611248 {
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if be == 0 {
		u = g
		goto A
	}
z:
	I = Fn2579(m, 32)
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
	Fn2323(m, u)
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
	a6 = Fn1980(m, l2, 16938492, d+12)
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
	if G == 19614240 {
		h = r
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G+84)))
	if a7&536870912 != 0 {
		h = r
		goto g
	}
	a8 = Fn2866(m, G, 19614240)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a8 != 0 {
		h = aj
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	ak = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[3]))
	ba = Fn4454(m, a9, 16950497, d)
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
	if Z == 19614240 {
		goto E
	}
	aY = Fn2866(m, Z, 19614240)
	a = m.M
E:
	aa = 0
	f = Fn2003(m, q, aa)
	a = m.M
	if f == aa {
		goto F
	}
	ab = *(*int32)(unsafe.Add(a, _consts[22]))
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
	if D == 19614240 {
		goto I
	}
	a2 = Fn2866(m, D, 19614240)
	a = m.M
	if a2 == 0 {
		goto n
	}
I:
	a3 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, a3, 16789825)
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
	Fn2323(m, i)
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
	a4 = Fn1983(m, f, l2, 1, 0)
	a = m.M
	E = a4
	goto o
n:
	Fn4503(m, 16937485, 4369)
	a = m.M
	E = -1
	goto o
m:
	Fn2323(m, at)
	a = m.M
	e = 0
	goto b
i:
	if s == 0 {
		e = j
		goto b
	}
	bc = Fn1999(m, s, l2)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bc <= -1 {
		goto M
	}
	e = t
	goto b
D:
	aq = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	s = aq
	goto i
g:
	an = Fn2006(m, h)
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
	Fn2323(m, h)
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
func Fn7000(m *base.Module, l0 int32) int32 {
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
				Fn2323(m, b)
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
				Fn2323(m, c)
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
				Fn2323(m, d)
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
				Fn2323(m, e)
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
				Fn2323(m, f)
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
				Fn2323(m, g)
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
				Fn2323(m, h)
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
				Fn2323(m, i)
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
				Fn2323(m, j)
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
				Fn2323(m, k)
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
				Fn2323(m, l)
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
				Fn2323(m, n)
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
				Fn2323(m, o)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aV, b, aW, aX, aY, f, aZ, a0, a1, T, a2, U, a3, a4, a5, i int32
	var C, V, a6, a7, a8, W, a9, ba, bb, X, bc, Y, bd, e, D, Z int32
	var E, F, aa, ab, ac, G, ad, be, ae, H, I, bf, bg, bh, bi, J int32
	var af, ag, ah, ai, aj, ak, bj, al, am, an, bk, o, bl, bm, bn, bo int32
	var p, bp, bq, br, ao, ap, bs, bt, aq, bu, ar, bv, bw, K, as, at int32
	var d, bx, q, by, r, bz, au, s, bA, L, g, av, aw, ax, ay, N int32
	var az, aA, aB, O, aC, aD, bB, j, k, aE, P, t, aF, bC, u, bD int32
	var c, v, bE, w, bF, bG, bH, bI, x, bJ, y, bK, aG, z, bL, Q int32
	var h, aH, aI, aJ, aK, R, aL, aM, aN, S, aO, aP, bM, l, aQ, aR int32
	var aS, A, aT, bN, bO, aU, bP, bQ, bR, B, n int32
	_, _, _, _, _ = a2, a5, bm, bq, bG
	aV = m.G0
	b = aV - 320
	m.G0 = b
	aW = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+87))))
	if aX&16 != 0 {
		goto k
	}
	aY = m.G0
	f = aY - 16
	m.G0 = f
	aZ = *(*int32)(unsafe.Add(a, _consts[3]))
	if l1 != 19619644 {
		goto l
	}
	T = 16896318
m:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16842761
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(f))) = 16854894
	a2 = Fn4454(m, aZ, 16823403, f)
	a = m.M
	m.G0 = f + 16
	n = 0
e:
	m.G0 = b + 320
	return n
k:
	U = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if U == 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[3]))
	a5 = Fn4454(m, a4, 16917515, b+48)
	a = m.M
	n = a3
	goto e
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	T = a1
	goto m
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	C = i & 32
	switch int32(uint32(i)>>2)&7 + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	if C == 0 {
		goto q
	}
	if i&64 != 0 {
		goto r
	}
	X = 28
s:
	Y = l1 + X
t:
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	e = bd
f:
	if l0 == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if D == 19619052 {
		goto g
	}
	Z = 19619052
	E = *(*int32)(unsafe.Add(a, uint32(D+172)))
	if E != 0 {
		goto u
	}
	F = D
v:
	if F != Z {
		goto w
	}
	I = 1
j:
	if I != 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bg = m.T0[bf].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg+1))))
	if bh != 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, _consts[161]))
	n = bi
	goto e
p:
	if C == 0 {
		goto x
	}
	if i&64 != 0 {
		goto y
	}
	W = 28
z:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(l1+W))))
	e = a9
	goto f
o:
	if C == 0 {
		goto A
	}
	if i&64 != 0 {
		goto B
	}
	V = 28
C:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+V))))
	e = a6
	goto f
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	e = a8
	goto f
B:
	V = 20
	goto C
x:
	ba = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	e = bb
	goto f
y:
	W = 20
	goto z
q:
	bc = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	Y = bc
	goto t
r:
	X = 20
	goto s
g:
	J = e + -44032
	if 11171 < uint32(J) {
		goto D
	}
	af = 65535
	ag = J & af
	ah = 588
	ai = base.I32_div_u_s(ag, ah)
	aj = ai | 4352
	ak = 28
	bj = base.I32_div_u_s((J-ai*ah)&af, ak)
	al = bj + 4449
	am = base.I32_rem_u_s(ag, ak)
	if am == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am + 4519
	an = 16
	bk = m.G0
	o = bk - an
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b + an
	bl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bm = Fn9516(m, b+64, 256, 16945921, bl)
	a = m.M
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(b+319))) = uint8(bn)
	m.G0 = o + 16
F:
	ao = b + 64
	ap = Fn9540(m, ao)
	a = m.M
	if -1 < ap {
		goto G
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, bt, 16876201)
	a = m.M
	ar = bs
H:
	n = ar
	goto e
h:
	I = H
	goto j
u:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if ac < 1 {
		H = ab
		goto h
	}
	G = E + 16
	ad = ac
I:
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if be == Z {
		goto J
	}
	ae = ad + -1
	if ae == 0 {
		H = ab
		goto h
	}
	G = G + 4
	ad = ae
	goto I
K:
	H = 0
	goto h
w:
	aa = *(*int32)(unsafe.Add(a, uint32(F+128)))
	if aa != 0 {
		F = aa
		goto v
	}
	goto K
J:
	I = 1
	goto j
D:
	if 1114111 < uint32(e) {
		K = 0
		goto L
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>7))+uint32(_consts[162]))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<8|e&127<<1)+uint32(_consts[163]))))
	K = bw
L:
	as = 2
	at = *(*int32)(unsafe.Add(a, uint32(K<<(uint(as)%32))+uint32(_consts[164])))
	d = *(*int32)(unsafe.Add(a, uint32(at&255<<(uint(as)%32))+uint32(_consts[165])))
	if d&3 == 0 {
		g = d
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bx != 0 {
		goto M
	}
	k = d - d
N:
	if k == 0 {
		goto O
	}
	base.MemoryCopy(m, b+64, d, k)
O:
	aE = int32(uint32(at) >> 8)
	if aE == 0 {
		A = k
		goto P
	}
	P = K<<2 + 18335508
	t = k
	aF = aE + 1
Q:
	if t != 0 {
		goto R
	}
	u = 0
S:
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD
	c = b + 64 + u
	v = 256 - u
	bE = m.G0
	w = bE - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b + 32
	if 2147483646 < uint32(v) {
		goto T
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bG = Fn9516(m, c, v, 16945931, bF)
	a = m.M
	if v == 0 {
		goto U
	}
T:
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(c+v+-1))) = uint8(bH)
U:
	m.G0 = w + 16
	if c&3 == 0 {
		h = c
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bI != 0 {
		goto V
	}
	aQ = c - c
W:
	aR = aQ + u
	aS = aF + -1
	if 1 < uint32(aS) {
		P = P + 4
		t = aR
		aF = aS
		goto Q
	}
	A = aR
P:
	aT = b + 64
	if -1 < A {
		goto X
	}
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bO, 16884045)
	a = m.M
	B = bN
i:
	n = B
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	bo = m.G0
	p = bo - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	bp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bq = Fn9516(m, b+64, 256, 16945926, bp)
	a = m.M
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(b+319))) = uint8(br)
	m.G0 = p + 16
	goto F
G:
	aq = 0
	bu = Fn3308(m, ao, ap, 1, aq, aq)
	a = m.M
	ar = bu
	goto H
c:
	k = j - d
	goto N
a:
	av = g + -5
	aw = g + -4
Y:
	ax = 4
	ay = av + ax
	N = aw + ax
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	aA = -2139062144
	if (16843008-az|az)&aA == aA {
		av = ay
		aw = N
		goto Y
	}
	aB = ay
	O = N
Z:
	aC = 1
	aD = aB + aC
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bB != 0 {
		aB = aD
		O = O + aC
		goto Z
	}
	j = aD
	goto c
M:
	q = d + 1
	if q&3 == 0 {
		g = q
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if by == 0 {
		j = q
		goto c
	}
	r = d + 2
	if r&3 == 0 {
		g = r
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bz == 0 {
		j = r
		goto c
	}
	au = 3
	s = d + au
	if s&au == 0 {
		g = s
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bA == 0 {
		j = s
		goto c
	}
	L = d + 4
	if L&3 != 0 {
		j = L
		goto c
	}
	g = L
	goto a
R:
	bC = 32
	*(*uint8)(unsafe.Add(a, uint32(b+64+t))) = uint8(bC)
	u = t + 1
	goto S
d:
	aQ = l - c
	goto W
b:
	aH = h + -5
	aI = h + -4
aa:
	aJ = 4
	aK = aH + aJ
	R = aI + aJ
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	aM = -2139062144
	if (16843008-aL|aL)&aM == aM {
		aH = aK
		aI = R
		goto aa
	}
	aN = aK
	S = R
ab:
	aO = 1
	aP = aN + aO
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bM != 0 {
		aN = aP
		S = S + aO
		goto ab
	}
	l = aP
	goto d
V:
	x = c + 1
	if x&3 == 0 {
		h = x
		goto b
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bJ == 0 {
		l = x
		goto d
	}
	y = c + 2
	if y&3 == 0 {
		h = y
		goto b
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bK == 0 {
		l = y
		goto d
	}
	aG = 3
	z = c + aG
	if z&aG == 0 {
		h = z
		goto b
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bL == 0 {
		l = z
		goto d
	}
	Q = c + 4
	if Q&3 != 0 {
		l = Q
		goto d
	}
	h = Q
	goto b
X:
	if aT != 0 {
		aU = 0
		bP = Fn3308(m, aT, A, 1, aU, aU)
		a = m.M
		B = bP
		goto i
	}
	if A == 0 {
		B = 19697544
		goto i
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bR, 16884097)
	a = m.M
	B = bQ
	goto i
}
func Fn7202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, C, h, i, D, E, F, j, G, as, H, k, l, n, I, at int32
	var c, d, J, K, e, L, o, N, O, p, q, au, av, P, f, aw int32
	var ax, Q, R, r, ay, S, T, s, U, V, W, X, Y, az, aA, Z int32
	var t, aB, aa, u, ab, ac, v, ad, ae, af, ag, aC, aD, ah, w, aE int32
	var ai, x, aj, ak, y, al, am, an, z, aF, aG, ao, ap, A, aH, aq int32
	var B, ar, b int32
	if l0 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 19619052 {
		goto c
	}
	C = 19619052
	h = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if h != 0 {
		goto i
	}
	i = g
j:
	if i != C {
		goto k
	}
	l = 1
d:
	if l == 0 {
		return 1
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if n&64 == 0 {
		goto l
	}
	return 0
b:
	l = k
	goto d
i:
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if F < 1 {
		k = E
		goto b
	}
	j = h + 16
	G = F
m:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if as == C {
		goto n
	}
	H = G + -1
	if H == 0 {
		k = E
		goto b
	}
	j = j + 4
	G = H
	goto m
o:
	k = 0
	goto b
k:
	D = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if D != 0 {
		i = D
		goto j
	}
	goto o
n:
	l = 1
	goto d
l:
	I = l1 + 28
	if n&32 != 0 {
		c = I
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	c = at
p:
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if d < 1 {
		b = 0
		goto a
	}
	if l3 != 0 {
		goto q
	}
	J = 0
r:
	if l2 != 0 {
		goto s
	}
	K = 0
t:
	e = J | K
	L = int32(uint32(n)>>2) & 7
	if l4 == 0 {
		goto u
	}
	o = c
	N = d
	O = 0
	p = c
	q = c
v:
	switch L + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1114111 < uint32(P) {
		Q = 0
		goto y
	}
	f = P
e:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>6)&67108862)+uint32(_consts[166]))))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<8|f&127<<1)+uint32(_consts[167]))))
	Q = ax
y:
	R = Q * 9
	r = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[168]))))
	if r == 0 {
		goto f
	}
	if uint32(O&255) <= uint32(r) {
		goto f
	}
	return 2
a:
	return b
q:
	J = 2
	goto r
s:
	K = 4
	goto t
u:
	switch L + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	ak = 0
	y = c
	al = d
	am = ak
	an = ak
B:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1114111 < uint32(z) {
		ao = 0
		goto C
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(z)>>6)&67108862)+uint32(_consts[166]))))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<8|z&127<<1)+uint32(_consts[167]))))
	ao = aG
C:
	ap = ao * 9
	A = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[168]))))
	if A == 0 {
		goto g
	}
	if uint32(am&255) <= uint32(A) {
		goto g
	}
	return 2
D:
	return 0
w:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	f = av
	goto e
x:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	f = au
	goto e
f:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[169]))))
	if int32(3)<<(uint(e)%32)&ay != 0 {
		return 1
	}
	S = N + -1
	if S != 0 {
		o = o + 2
		N = S
		O = r
		p = p + 1
		q = q + 4
		goto v
	}
	goto D
A:
	ac = 0
	v = c
	ad = d
	ae = ac
	af = ac
E:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ag)>>6)&1022)+uint32(_consts[166]))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<8|ag&127<<1)+uint32(_consts[167]))))
	ah = aD * 9
	w = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[168]))))
	if w == 0 {
		goto h
	}
	if uint32(ae&255) <= uint32(w) {
		goto h
	}
	return 2
z:
	T = 0
	s = c
	U = d
	V = T
	W = T
F:
	X = 2
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(Y)>>6)&X)+uint32(_consts[166]))))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az<<8|Y&127<<1)+uint32(_consts[167]))))
	Z = aA * 9
	t = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[168]))))
	if t == 0 {
		goto G
	}
	if uint32(t) < uint32(W&255) {
		b = X
		goto a
	}
G:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[169]))))
	aa = int32(uint32(aB)>>(uint(e)%32)) & 3
	switch aa + -1 {
	case 0:
		goto H
	case 1:
		b = aa
		goto a
	default:
		u = V
	}
I:
	ab = U + -1
	if ab != 0 {
		s = s + 1
		U = ab
		V = u
		W = t
		goto F
	}
	b = u
	goto a
H:
	u = 1
	goto I
h:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[169]))))
	ai = int32(uint32(aE)>>(uint(e)%32)) & 3
	switch ai + -1 {
	case 0:
		goto J
	case 1:
		b = ai
		goto a
	default:
		x = af
	}
K:
	aj = ad + -1
	if aj != 0 {
		v = v + 2
		ad = aj
		ae = w
		af = x
		goto E
	}
	b = x
	goto a
J:
	x = 1
	goto K
L:
	b = B
	goto a
g:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[169]))))
	aq = int32(uint32(aH)>>(uint(e)%32)) & 3
	switch aq + -1 {
	case 0:
		goto M
	case 1:
		b = aq
		goto a
	default:
		B = an
	}
N:
	ar = al + -1
	if ar != 0 {
		y = y + 4
		al = ar
		am = A
		an = B
		goto B
	}
	goto L
M:
	B = 1
	goto N
}
func Fn7313(m *base.Module, l0 int32, l1 int32) int32 {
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
	am = Fn920(m, 19707864, b, -2147483645, 0)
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
	Fn2323(m, g)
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
	Fn2323(m, e)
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
	Fn2323(m, f)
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
	p = base.B2i32(i == 19638760)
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
	Fn2323(m, x)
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
	ao = Fn920(m, 19707864, b, -2147483645, an)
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
	X = 19707864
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
	aq = Fn920(m, X, b, -2147483645, 0)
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
	Fn2323(m, h)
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
	as = Fn920(m, X, b, -2147483645, ar)
	a = m.M
	h = as
	goto x
}
func Fn7580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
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
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = Fn4454(m, K, 16933465, b)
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
		O = *(*int32)(unsafe.Add(a, _consts[2]))
		P = Fn4454(m, O, 16933496, b+16)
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
	S = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[170])))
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
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = Fn4454(m, U, 16874031, b+32)
	a = m.M
	d = T
	goto a
i:
	if !(uint32(j) < 24) {
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
		W = 0
		X = *(*int32)(unsafe.Add(a, _consts[2]))
		Y = Fn4454(m, X, 16873966, b+48)
		a = m.M
		d = W
		goto a
	}
	if !(uint32(k) < 60) {
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
		Z = 0
		aa = *(*int32)(unsafe.Add(a, _consts[2]))
		ab = Fn4454(m, aa, 16873902, b+64)
		a = m.M
		d = Z
		goto a
	}
	if !(uint32(l) < 60) {
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
		ac = 0
		ad = *(*int32)(unsafe.Add(a, _consts[2]))
		ae = Fn4454(m, ad, 16873934, b+80)
		a = m.M
		d = ac
		goto a
	}
	if !(uint32(g) < 1000000) {
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
		af = 0
		ag = *(*int32)(unsafe.Add(a, _consts[2]))
		ah = Fn4454(m, ag, 16873861, b+96)
		a = m.M
		d = af
		goto a
	}
	if !(uint32(n) < 2) {
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
		ai = 0
		aj = *(*int32)(unsafe.Add(a, _consts[2]))
		ak = Fn4454(m, aj, 16873996, b+112)
		a = m.M
		d = ai
		goto a
	}
	if l7 == 19619644 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	if o == 19896592 {
		goto e
	}
	z = 19896592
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
		ap = *(*int32)(unsafe.Add(a, _consts[3]))
		aq = Fn4454(m, ap, 17026917, b+128)
		a = m.M
		d = ao
		goto a
	}
e:
	ar = *(*int32)(unsafe.Add(a, uint32(l9+152)))
	c = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, l9, base.B2i32(l7 != 19619644))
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
	G = 19619644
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
func Fn7606(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, aT, k, K, L, N, aU, d, O, P, aV, E, aW, F, Q, R int32
	var aX, aY, S, T, G, U, V, W, X, Y, v, aZ, Z, aa, H, w int32
	var I, a0, ab, a1, o, i, ac, ad, a2, a3, ae, a4, a5, af, ag, ah int32
	var ai, a6, a7, aj, ak, c, a8, a9, y, ba, bb, bc, p, al, bd, am int32
	var be, an, l, ao, ap, aq, bf, ar, bg, q, j, as, at, bh, bi, au int32
	var bj, bk, av, aw, ax, ay, bl, bm, az, aA, b, aB, aC, bn, bo, z int32
	var bp, bq, br, r, aD, bs, aE, bt, aF, f, aG, bu, A, bv, bw, bx int32
	var s, by, bz, bA, bB, bC, t, aH, bD, aI, bE, aJ, bF, x, B, aK int32
	var bG, aL, aM, e, g, h, aN, aO, C, D, aP, aQ, n, aR, aS, u int32
	_, _, _, _, _ = a5, a7, bk, bm, bA
	J = 0
	aT = m.G0
	k = aT - 16
	m.G0 = k
	K = *(*int32)(unsafe.Add(a, _consts[22]))
	if K != 0 {
		goto p
	}
	Fn5245(m, 16794878, 16841581)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = k + 16
	return u
p:
	L = k + 12
	N = 0
	aU = m.G0
	d = aU - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	O = Fn5292(m, K)
	a = m.M
	if O == N {
		goto f
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	aV = Fn1954(m, O, 19707652, d+8)
	a = m.M
	if aV < P {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if E == 0 {
		goto e
	}
	if E == 19619644 {
		goto e
	}
	aW = Fn3647(m, E, d+12)
	a = m.M
	if -1 < aW {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = R
	if R != 0 {
		goto f
	}
	Fn2323(m, F)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	X = -1
r:
	m.G0 = d + 16
	if X < 0 {
		u = J
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if Y != 0 {
		w = Y
		goto s
	}
	v = Fn3310(m, 16897147)
	a = m.M
	if v != 0 {
		goto t
	}
	H = 0
u:
	if H == 0 {
		u = J
		goto b
	}
	w = H
s:
	I = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if I != 0 {
		goto v
	}
	u = 0
	goto b
e:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(L))) = W
	X = base.B2i32(W != 0)
	goto r
q:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aX != 19619644 {
		goto i
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aY
	S = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, _consts[21])) = T
	if T != 0 {
		goto i
	}
	Fn2323(m, 19619644)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = V
	if V != 0 {
		goto e
	}
	Fn2323(m, G)
	a = m.M
	goto e
t:
	aZ = Fn4799(m, v)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	if aa != 0 {
		goto j
	}
	Fn2323(m, v)
	a = m.M
j:
	H = aZ
	goto u
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(I+8)))
	ab = 0
	a1 = m.G0
	o = a1 - 32
	m.G0 = o
	i = Fn546(m, l0, a0)
	a = m.M
	if i == ab {
		c = ab
		goto c
	}
	ac = 4
	ad = *(*int32)(unsafe.Add(a, uint32(i+ac)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if a2&ac != 0 {
		goto w
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	ae = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[3]))
	a5 = Fn4454(m, a4, 17007450, o)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		c = ae
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag == 0 {
		goto k
	}
	c = ae
c:
	m.G0 = o + 32
	if c != 0 {
		goto x
	}
	n = 0
g:
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		u = n
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		u = n
		goto b
	}
	Fn2323(m, w)
	a = m.M
	u = n
	goto b
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a9 = m.G0
	y = a9 - 16
	m.G0 = y
	ba = Fn1789(m, a8, y+12)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if bb == 0 {
		p = ba
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, bc, 16788227)
	a = m.M
	p = -1
y:
	m.G0 = y + 16
	if p != -1 {
		goto z
	}
	al = 0
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	am = *(*int32)(unsafe.Add(a, uint32(bd+88)))
	if am == al {
		an = al
		goto A
	}
	be = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = be
A:
	if an == 0 {
		B = c
		goto h
	}
	aL = c
B:
	aM = 0
	e = aL
	g = aM
	h = aM
a:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto l
	}
	Fn2323(m, e)
	a = m.M
l:
	if h == 0 {
		n = g
		goto g
	}
	C = g
	D = h
C:
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		n = C
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aQ
	if aQ != 0 {
		n = C
		goto g
	}
	Fn2323(m, D)
	a = m.M
	n = C
	goto g
k:
	Fn2323(m, i)
	a = m.M
	c = 0
	goto c
w:
	ah = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if ah == 2 {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ah
	ai = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[3]))
	a7 = Fn4454(m, a6, 16919037, o+16)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		c = ai
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		c = ai
		goto c
	}
	goto k
h:
	aK = 0
	bG = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bG, 16906763)
	a = m.M
	e = B
	g = aK
	h = aK
	goto a
z:
	if 999999 < uint32(p) {
		B = c
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ao + 1
D:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto m
	}
	Fn2323(m, c)
	a = m.M
m:
	bf = *(*int32)(unsafe.Add(a, uint32(I+28)))
	ar = 0
	bg = m.G0
	q = bg - 32
	m.G0 = q
	j = Fn546(m, l, bf)
	a = m.M
	if j == ar {
		b = ar
		goto d
	}
	as = 4
	at = *(*int32)(unsafe.Add(a, uint32(j+as)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(at+87))))
	if bh&as != 0 {
		goto E
	}
	bi = *(*int32)(unsafe.Add(a, uint32(at+12)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	au = 0
	bj = *(*int32)(unsafe.Add(a, _consts[3]))
	bk = Fn4454(m, bj, 17007450, q)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		b = au
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw == 0 {
		goto n
	}
	b = au
d:
	m.G0 = q + 32
	if b == 0 {
		C = 0
		D = l
		goto C
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto o
	}
	Fn2323(m, l)
	a = m.M
o:
	bn = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bo = m.G0
	z = bo - 16
	m.G0 = z
	bp = Fn1789(m, bn, z+12)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bq == 0 {
		r = bp
		goto F
	}
	br = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, br, 16788227)
	a = m.M
	r = -1
F:
	m.G0 = z + 16
	if r != -1 {
		goto G
	}
	aD = 0
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*int32)(unsafe.Add(a, uint32(bs+88)))
	if aE == aD {
		aF = aD
		goto H
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	aF = bt
H:
	if aF != 0 {
		aL = b
		goto B
	}
	B = b
	goto h
n:
	Fn2323(m, j)
	a = m.M
	b = 0
	goto d
E:
	ax = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if ax == 2 {
		b = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ax
	ay = 0
	bl = *(*int32)(unsafe.Add(a, _consts[3]))
	bm = Fn4454(m, bl, 16919037, q+16)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		b = ay
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		b = ay
		goto d
	}
	goto n
G:
	if 86399 < uint32(r) {
		B = b
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 1
I:
	bu = m.G0
	A = bu - 16
	m.G0 = A
	bv = Fn1789(m, f, A+12)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bw == 0 {
		s = bv
		goto J
	}
	bx = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, bx, 16788227)
	a = m.M
	s = -1
J:
	m.G0 = A + 16
	if s == -1 {
		goto K
	}
	if uint32(s+999999999) < 1999999999 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 999999999
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[11]))
	bA = Fn4454(m, bz, 16935353, k)
	a = m.M
	e = b
	g = by
	h = f
	goto a
K:
	aH = 0
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*int32)(unsafe.Add(a, uint32(bD+88)))
	if aI == aH {
		aJ = aH
		goto M
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	aJ = bE
M:
	if aJ == 0 {
		goto N
	}
	e = b
	g = 0
	h = f
	goto a
L:
	if r|p|s != 0 {
		goto O
	}
	bB = *(*int32)(unsafe.Add(a, _consts[171]))
	if l1 == bB {
		e = b
		g = 19897396
		h = f
		goto a
	}
O:
	bC = *(*int32)(unsafe.Add(a, uint32(l1+152)))
	t = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	if t == 0 {
		e = b
		g = 0
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t+20))) = p
	*(*int32)(unsafe.Add(a, uint32(t+16))) = r
	*(*int32)(unsafe.Add(a, uint32(t+12))) = s
	*(*int32)(unsafe.Add(a, uint32(t+8))) = -1
	e = b
	g = t
	h = f
	goto a
N:
	bF = *(*int32)(unsafe.Add(a, uint32(l1+152)))
	x = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	if x == 0 {
		e = b
		g = 0
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x+20))) = p
	*(*int32)(unsafe.Add(a, uint32(x+16))) = r
	*(*int64)(unsafe.Add(a, uint32(x+8))) = -1
	e = b
	g = x
	h = f
	goto a
}
func Fn7816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	J = 19902644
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
	aR = *(*int32)(unsafe.Add(a, _consts[3]))
	aS = Fn4454(m, aR, 16899538, o)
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
	return 19620436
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
	return 19620436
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
	y = base.B2i32(j == 19638760)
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
	l = Fn591(m, l0)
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
	E = base.B2i32(k == 19638760)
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
	return 19571624
F:
	if l0 == l1 {
		return 19571608
	}
	if ad == ac {
		goto m
	}
	return 19571624
L:
	if ad == ac {
		goto m
	}
	return 19571608
H:
	f = Fn591(m, l1)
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
	Fn2323(m, l)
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
	Fn2323(m, f)
	a = m.M
e:
	if c != 0 {
		goto M
	}
	aI = 19571624
N:
	if c == 1 {
		goto O
	}
	aJ = aI
P:
	return aJ
n:
	b = Fn592(m, l)
	a = m.M
	if b != 0 {
		goto Q
	}
	ae = 0
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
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
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2323(m, ax)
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
	d = Fn592(m, f)
	a = m.M
	if d == 0 {
		goto ac
	}
	ah = Fn2344(m, b, d, 2)
	a = m.M
	if ah != 0 {
		goto af
	}
	H = Fn2344(m, b, d, l2)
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
	Fn2323(m, b)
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
	Fn2323(m, d)
	a = m.M
	c = H
	goto a
S:
	G = 1
	g = Fn592(m, f)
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
	Fn2323(m, b)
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
	Fn2323(m, d)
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
	aJ = 19571608
	goto P
}
func Fn8035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	N = Fn4625(m, l2, l3, h, l4, 19908240, h, 1, h, h, g+4)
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
	P = 19619644
x:
	aX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < aX {
		goto y
	}
	aY = 0
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aZ == aY {
		goto z
	}
	Fn4467(m, Q, 16930740)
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
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, a5, 16902274)
	a = m.M
	c = a4
	goto a
z:
	Fn4467(m, Q, 16798682)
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
	Fn4467(m, a9, 16891252)
	a = m.M
	c = 0
	goto a
B:
	l = Fn2349(m, R, 19708364)
	a = m.M
	if l == 0 {
		c = 0
		goto a
	}
	A = Fn2345(m, l)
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
	Fn2323(m, l)
	a = m.M
	n = A
	goto f
C:
	V = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	bT = Fn5433(m, 0)
	a = m.M
	bb = Fn5057(m, ba, bT, 0)
	a = m.M
	if bb != 0 {
		goto D
	}
	bc = m.G0
	i = bc - 32
	m.G0 = i
	bd = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	be = Fn5698(m)
	a = m.M
	if bd != be {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l0
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[4]))
	bh = Fn4454(m, bg, 16961528, i)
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
	bo = *(*int32)(unsafe.Add(a, _consts[172]))
	if bo != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = 1
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[173])))
	if bp != 0 {
		goto F
	}
	bq = 1
	*(*uint8)(unsafe.Add(a, _consts[173])) = uint8(bq)
F:
	D = 19666336
	br = Fn9331(m, D)
	a = m.M
	bs = Fn9332(m, D, 19551284)
	a = m.M
	if bs != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[174])) = D
n:
	ad = Fn9342(m)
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
	bU = Fn8014(m, l0, aO-I, 1)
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
	Fn2323(m, b)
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
	e = Fn1811(m, w)
	a = m.M
	if e == 0 {
		f = s
		goto c
	}
	p = Fn1784(m, 1)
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
	Fn2323(m, e)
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
	au = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, _consts[21])) = av
	if av != 0 {
		goto q
	}
	Fn2323(m, 19619644)
	a = m.M
q:
	aw = 8
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+aw)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bJ
	ax = 0
	ay = Fn920(m, 19723316, g+aw, -2147483646, ax)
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
	r = Fn920(m, 19722660, k+12, -2147483647, 0)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2323(m, t)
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
	Fn5083(m, H)
	a = m.M
P:
	c = u
	goto a
E:
	bi = *(*int32)(unsafe.Add(a, _consts[22]))
	bj = Fn5246(m, bi)
	a = m.M
	W = Fn4657(m)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if bj == 0 {
		Y = 1
		bk = Fn5715(m, X, Y)
		a = m.M
		Fn4658(m, W)
		a = m.M
		B = Y
		goto m
	}
	bl = Fn5713(m, X, 1000000, 0)
	a = m.M
	Fn4658(m, W)
	a = m.M
	Z = 1
	if bl == Z {
		B = Z
		goto m
	}
	aa = Fn2336(m, l0)
	a = m.M
	if aa == 0 {
		ab = 16979303
		goto Q
	}
	bm = Fn3381(m, aa)
	a = m.M
	ab = bm
Q:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ab
	Fn5249(m, 16778512, 16822115, i+16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	b = 19619644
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
	ag = Fn8015(m, l0, bv+base.I32_wrap_i64(J), base.I32_wrap_i64(aP-J))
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
	bz = Fn7545(m)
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
	Fn4479(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 16880008
	F = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = F
	bw = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	bx = *(*int32)(unsafe.Add(a, _consts[175]))
	o = Fn909(m, bx, 16852402, j)
	a = m.M
	if o == F {
		b = F
		goto b
	}
	G = 0
	by = *(*int32)(unsafe.Add(a, _consts[175]))
	Fn4462(m, by, o)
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
	Fn2323(m, o)
	a = m.M
	b = G
	goto b
L:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	q = Fn921(m, bD, 19720692, d+16)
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
	Fn2323(m, e)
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
	Fn2323(m, p)
	a = m.M
s:
	if q == 0 {
		f = s
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, _consts[2]))
	x = Fn7886(m, q, bE)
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
	Fn2323(m, q)
	a = m.M
t:
	K = -1
	if K < x {
		goto T
	}
	bF = Fn4469(m)
	a = m.M
	if bF != 0 {
		f = K
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	bG = *(*int32)(unsafe.Add(a, _consts[176]))
	bH = Fn4454(m, bG, 16922022, d)
	a = m.M
	f = K
	goto c
T:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = x
	f = x
	goto c
M:
	bM = *(*int32)(unsafe.Add(a, _consts[2]))
	y = Fn7886(m, r, bM)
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
	Fn2323(m, r)
	a = m.M
u:
	L = -1
	if L < y {
		goto U
	}
	bN = Fn4469(m)
	a = m.M
	if bN != 0 {
		z = L
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = y
	bO = *(*int32)(unsafe.Add(a, _consts[176]))
	bP = Fn4454(m, bO, 16922022, k)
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
func Fn8195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aW, P, k, aX, v, Q, R, l, aj, w, S, b, f, T, U, x int32
	var y, aY, aZ, a0, a1, g, V, W, z, A, a2, a3, a4, a5, h, o int32
	var X, Y, B, C, a6, a7, a8, a9, i, Z, aa, ba, bb, bc, bd, ab int32
	var ac, D, E, be, bf, bg, bh, j, bi, bj, ak, ad, bk, bl, F, G int32
	var al, am, bm, bn, bo, H, bp, an, ao, ap, aq, bq, ae, af, ar, br int32
	var I, as, at, bs, au, J, av, bt, aw, bu, ax, ay, bv, az, K, aA int32
	var aB, ag, ah, aC, aD, aE, bw, bx, aF, aG, p, c, q, r, s, aH int32
	var e, aI, L, by, N, bz, bA, bB, aJ, bC, aK, bD, aL, aM, bE, aN int32
	var O, aO, aP, aQ, aR, d, t, bF, u, aS, aT, ai, aU, aV, n int32
	aW = m.G0
	P = aW - 16
	m.G0 = P
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	Q = l1 + 16
	R = aX + k
n:
	l = 0
	aj = Fn4625(m, Q, k, l2, l, 19913456, l, 2, l, l, P+8)
	a = m.M
	if aj == l {
		n = l
		goto e
	}
	w = aj
	S = R
v:
	if S != 0 {
		goto w
	}
	aF = 19674560
x:
	aG = 0
	p = aG
	c = aF
	q = 1
	r = 1
	s = aG
f:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
y:
	if q != 0 {
		goto z
	}
	e = p
A:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
B:
	L = 2147483647
	if r == 0 {
		d = c
		t = L
		goto g
	}
	by = m.G0
	N = by - 16
	m.G0 = N
	bz = Fn1789(m, e, N+12)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if bA == 0 {
		goto C
	}
	bB = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, bB, 16876685)
	a = m.M
C:
	m.G0 = N + 16
	switch bz + 1 {
	case 0:
		goto D
	default:
		d = c
		t = L
	case 2:
		goto E
	}
g:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	u = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if u != 0 {
		goto F
	}
	if d == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto h
	}
	Fn2323(m, d)
	a = m.M
h:
	ai = 0
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		n = ai
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		n = ai
		goto e
	}
	Fn2323(m, e)
	a = m.M
	n = ai
e:
	m.G0 = P + 16
	return n
u:
	v = l1 + 16
	if v == 0 {
		Q = v
		R = k
		goto n
	}
	if 3 <= uint32(k) {
		Q = v
		R = k
		goto n
	}
	w = v
	S = k
	goto v
w:
	b = *(*int32)(unsafe.Add(a, uint32(w)))
	if b == 0 {
		goto G
	}
	if S == 1 {
		goto H
	}
	f = *(*int32)(unsafe.Add(a, uint32(w+4)))
	T = 0
	if b == T {
		g = T
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b+4)))
	x = *(*int32)(unsafe.Add(a, uint32(U+48)))
	if x == 0 {
		g = T
		goto a
	}
	y = 1
	aY = *(*int32)(unsafe.Add(a, uint32(x+132)))
	if aY != 0 {
		g = y
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x+64)))
	if aZ != 0 {
		g = y
		goto a
	}
	if U == 19579228 {
		g = y
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x+72)))
	if a0 != 0 {
		g = y
		goto a
	}
	a1 = Fn2866(m, U, 19579228)
	a = m.M
	g = base.B2i32(a1 != 0)
a:
	if g == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	V = 0
	if f == V {
		h = V
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(f+4)))
	z = *(*int32)(unsafe.Add(a, uint32(W+48)))
	if z == 0 {
		h = V
		goto b
	}
	A = 1
	a2 = *(*int32)(unsafe.Add(a, uint32(z+132)))
	if a2 != 0 {
		h = A
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z+64)))
	if a3 != 0 {
		h = A
		goto b
	}
	if W == 19579228 {
		h = A
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z+72)))
	if a4 != 0 {
		h = A
		goto b
	}
	a5 = Fn2866(m, W, 19579228)
	a = m.M
	h = base.B2i32(a5 != 0)
b:
	if h != 0 {
		goto I
	}
i:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bx, 16928225)
	a = m.M
	n = bw
	goto e
p:
	p = aC
	c = b
	q = aD
	r = 0
	s = aE
	goto f
j:
	aC = ag
	aD = ah
	aE = 0
	goto p
q:
	al = -1
	am = 1
	if b != 0 {
		goto J
	}
	Fn4503(m, 16937622, 714)
	a = m.M
r:
	au = -1
K:
	J = au
s:
	if J == -1 {
		goto L
	}
	p = F
	c = b
	q = G
	r = am
	s = J
	goto f
M:
	ad = 0
	bk = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+87))))
	if bl&1 == ad {
		ag = f
		ah = ad
		goto j
	}
	F = f
	G = ad
	goto q
N:
	ab = 0
	if o == ab {
		j = ab
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o+4)))
	D = *(*int32)(unsafe.Add(a, uint32(ac+48)))
	if D == 0 {
		j = ab
		goto c
	}
	E = 1
	be = *(*int32)(unsafe.Add(a, uint32(D+132)))
	if be != 0 {
		j = E
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D+64)))
	if bf != 0 {
		j = E
		goto c
	}
	if ac == 19579228 {
		j = E
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(D+72)))
	if bg != 0 {
		j = E
		goto c
	}
	bh = Fn2866(m, ac, 19579228)
	a = m.M
	j = base.B2i32(bh != 0)
c:
	if j == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+4)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+87))))
	ak = 0
	p = o
	c = 19674560
	q = ak
	r = bj & 1
	s = ak
	goto f
I:
	bc = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+87))))
	if bd&1 != 0 {
		goto M
	}
	ag = f
	ah = 0
	goto j
o:
	Z = 1
	aa = 0
	ba = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba+87))))
	if bb&Z == aa {
		ag = aa
		ah = Z
		goto j
	}
	F = aa
	G = Z
	goto q
H:
	X = 0
	if b == X {
		i = X
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	B = *(*int32)(unsafe.Add(a, uint32(Y+48)))
	if B == 0 {
		i = X
		goto d
	}
	C = 1
	a6 = *(*int32)(unsafe.Add(a, uint32(B+132)))
	if a6 != 0 {
		i = C
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B+64)))
	if a7 != 0 {
		i = C
		goto d
	}
	if Y == 19579228 {
		i = C
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B+72)))
	if a8 != 0 {
		i = C
		goto d
	}
	a9 = Fn2866(m, Y, 19579228)
	a = m.M
	i = base.B2i32(a9 != 0)
d:
	if i == 0 {
		goto i
	}
	goto o
G:
	o = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if o != 0 {
		goto N
	}
	aF = 19674560
	goto x
L:
	av = 0
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*int32)(unsafe.Add(a, uint32(bt+88)))
	if aw == av {
		ax = av
		goto O
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = bu
O:
	if ax == 0 {
		p = F
		c = b
		q = G
		r = am
		s = al
		goto f
	}
	ay = 0
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	az = bv + 88
	K = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	if K == ay {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aB
	if aB != 0 {
		goto k
	}
	Fn2323(m, K)
	a = m.M
k:
	aC = F
	aD = G
	aE = al
	goto p
J:
	bm = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+87))))
	if bn&1 == 0 {
		bo = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, bo, 16928100)
		a = m.M
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(H)) {
		bp = *(*int32)(unsafe.Add(a, uint32(b+12)))
		J = bp * (1 - H&3)
		goto s
	}
	an = 3
	ao = int32(uint32(H) >> (uint(an) % 32))
	ap = H & an
	aq = ao<<2 + b
	bq = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	ae = bq
	af = aq + 4
	ar = ao + -1
P:
	if 3 < uint32(ae) {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(af)))
	I = br | ae<<30
	as = ar + -1
	if 0 < as {
		ae = I
		af = af + -4
		ar = as
		goto P
	}
	if I < 0 {
		goto Q
	}
	J = I * (1 - ap)
	goto s
l:
	bs = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, bs, 16800745)
	a = m.M
	goto r
Q:
	if uint32(ap) < 2 {
		goto l
	}
	at = -2147483648
	if I == at {
		au = at
		goto K
	}
	goto l
z:
	e = 19674576
	goto A
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto t
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto t
	}
	Fn2323(m, c)
	a = m.M
t:
	d = 0
	t = s
	goto g
D:
	aJ = 0
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*int32)(unsafe.Add(a, uint32(bC+88)))
	if aK == aJ {
		aL = aJ
		goto R
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	aL = bD
R:
	if aL == 0 {
		d = c
		t = L
		goto g
	}
	aM = 0
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = bE + 88
	O = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM
	if O == aM {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aP
	if aP != 0 {
		goto m
	}
	Fn2323(m, O)
	a = m.M
m:
	d = c
	t = L
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(u+16))) = e
	*(*int32)(unsafe.Add(a, uint32(u+12))) = d
	*(*int32)(unsafe.Add(a, uint32(u+8))) = t
	n = u
	goto e
}
func Fn8237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aR = *(*int64)(unsafe.Add(a, _consts[177]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aR
	K = 19731580
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 28
	L = 16
	p = f + L
	aw = m.G0
	k = aw - L
	m.G0 = k
	ax = *(*int32)(unsafe.Add(a, _consts[178]))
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
	aB = *(*int32)(unsafe.Add(a, _consts[179]))
	aC = Fn4610(m, 19731596, aB, l2, 0, 16795016, p, k+12)
	a = m.M
	N = aC
m:
	m.G0 = k + 16
	l = *(*int32)(unsafe.Add(a, _consts[180]))
	if N != 0 {
		goto n
	}
	if 1073741823 < l {
		d = j
		goto a
	}
	O = l + -1
	*(*int32)(unsafe.Add(a, _consts[180])) = O
	if O != 0 {
		d = j
		goto a
	}
	Fn2323(m, K)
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
	g = Fn2579(m, c<<2)
	a = m.M
	if g != 0 {
		goto p
	}
o:
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = Fn1228(m, aH)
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
	aG = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, aG, 16905565)
	a = m.M
	d = aF
	goto a
b:
	Fn4503(m, 16938006, 1435)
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
	*(*int32)(unsafe.Add(a, _consts[180])) = P
	if P != 0 {
		goto f
	}
	Fn2323(m, K)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if !(-1 < q) {
		aD = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, aD, 16884873)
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
	b = 19731580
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
	ad = Fn590(m, aP)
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
	Fn2582(m, g)
	a = m.M
	d = 0
	goto a
q:
	if !(-1 < c) {
		Fn4503(m, 16937735, 40)
		a = m.M
		b = 0
		goto c
	}
	if 20 < uint32(c) {
		goto z
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[22]))
	n = aK + c<<3
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102])))
	if o == aJ {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[103]))) = aM + -1
	Fn2386(m, o)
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
	V = *(*int32)(unsafe.Add(a, _consts[22]))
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
	T = Fn4493(m)
	a = m.M
	if T != 0 {
		h = T
		goto B
	}
	goto j
i:
	S = Fn4590(m, 19637168, c)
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
	Fn2582(m, g)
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
	Fn2323(m, b)
	a = m.M
	d = I
	goto a
}
func Fn8432(m *base.Module, l0 int32, l1 int32) int32 {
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
	ai = Fn2836(m, l0)
	a = m.M
	j = Fn1956(m, ai, 19716948)
	a = m.M
	if j != 0 {
		goto d
	}
	aj = Fn4469(m)
	a = m.M
	if aj != 0 {
		b = 0
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 19716948
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	an = Fn4454(m, am, 16834592, d)
	a = m.M
	b = al
b:
	m.G0 = d + 32
	if b == 0 {
		c = g
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	o = Fn1784(m, au+1900)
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
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return c
d:
	h = 0
	f = Fn1792(m, j)
	a = m.M
	if f < h {
		b = h
		goto b
	}
	ao = Fn2836(m, l0)
	a = m.M
	k = Fn1956(m, ao, 19716980)
	a = m.M
	if k != 0 {
		goto f
	}
	ap = Fn4469(m)
	a = m.M
	if ap != 0 {
		b = h
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 19716980
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aq
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	at = Fn4454(m, as, 16834592, d+16)
	a = m.M
	b = ar
	goto b
f:
	i = 0
	l = Fn1792(m, k)
	a = m.M
	if l < i {
		b = i
		goto b
	}
	e = Fn4590(m, l0, f)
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
	s = Fn1784(m, av+1)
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
	Fn2323(m, b)
	a = m.M
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = s
	aw = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	v = Fn1784(m, aw)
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
	Fn2323(m, b)
	a = m.M
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = v
	ax = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	z = Fn1784(m, ax)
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
	Fn2323(m, b)
	a = m.M
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = z
	ay = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	D = Fn1784(m, ay)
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
	Fn2323(m, b)
	a = m.M
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = D
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = Fn1784(m, az)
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
	Fn2323(m, b)
	a = m.M
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = H
	aA = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aB = base.I32_rem_s(aA+6, int32(7))
	L = Fn1784(m, aB)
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
	Fn2323(m, b)
	a = m.M
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = L
	aC = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	Q = Fn1784(m, aC+1)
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
	Fn2323(m, b)
	a = m.M
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = Q
	aD = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	U = Fn1784(m, aD)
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
	Fn2323(m, b)
	a = m.M
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	Y = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	aE = Fn9540(m, Y)
	a = m.M
	aF = Fn3293(m, 16895008)
	a = m.M
	Z = Fn3371(m, Y, aE, aF, 1)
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
	Fn2323(m, b)
	a = m.M
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = Z
	aG = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	ad = Fn1784(m, aG)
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
	Fn2323(m, b)
	a = m.M
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = ad
	c = b
	goto a
}
func Fn8447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bz, b, bA, v, aD, bB, bC, bD, bE, bF, bG, aE, g, X, w, Y int32
	var Z, aa, x, aF, y, z, aG, aH, aI, aJ, bH, h, bI, bJ, bK, ab int32
	var ac, bL, bM, bN, ad, ae, A, af, ag, ah, B, aK, C, D, aL, aM int32
	var aN, aO, bO, i, bP, bQ, bR, ai, aj, bS, bT, bU, bV, bW, ak, al int32
	var E, am, an, ao, F, aP, G, H, bX, ap, I, aq, ar, as, J, aQ int32
	var K, L, at, aR, bY, bZ, aS, r, b0, b1, b2, aT, N, O, b3, b4 int32
	var aU, j, aV, aW, aX, aY, aZ, au, a0, b5, a1, b6, d, P, a2, a3 int32
	var b7, b8, a4, b9, k, ca, cb, cc, cd, ce, a5, a6, cf, l, cg, a7 int32
	var a8, ch, n, ci, a9, ba, cj, Q, av, ck, cl, R, cm, bb, s, o int32
	var cn, bc, bd, aw, be, bf, e, bg, bh, t, bi, bj, c int32
	var bk, ax, bl, S, ay, bm, bn, co, bo, az, bp, T, aA, bq, br, cp int64
	var cq, cr, cs, ct, p, f, U, cu, cv, u, V, bs, cw, bt, bu, cx int64
	var bv, q, W, bw, bx, aB, aC int64
	var by, cy float64
	_, _, _, _, _ = bK, bR, bW, bY, b0
	bz = m.G0
	b = bz - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	bA = m.G0
	v = bA - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = b
	aD = 4
	bB = *(*int32)(unsafe.Add(a, uint32(l1+aD)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB+87))))
	if bC&aD != 0 {
		goto A
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bE, 16900702)
	a = m.M
	aE = bD
B:
	m.G0 = v + 16
	if aE == 0 {
		c = 0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17038680
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	X = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if w == 0 {
		y = X
		z = w
		goto d
	}
	if w != X&255 {
		y = X
		z = w
		goto d
	}
	Y = g + 1
	Z = 16897412
C:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if x == 0 {
		y = aa
		z = x
		goto d
	}
	aF = 1
	if x == aa&255 {
		Y = Y + aF
		Z = Z + aF
		goto C
	}
	y = aa
	z = x
d:
	if z-y&255 != 0 {
		goto D
	}
	aG = 0
	aH = b + 8
	aI = 16
	aJ = b + aI
	bH = m.G0
	h = bH - 32
	m.G0 = h
	bI = Fn9177(m, 19551288, h+aI)
	a = m.M
	if bI == aG {
		goto E
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[176]))
	bK = Fn4497(m, bJ)
	a = m.M
F:
	ad = -1
i:
	m.G0 = h + 32
	if 0 <= ad {
		goto c
	}
	c = aG
a:
	m.G0 = b + 48
	return c
A:
	bF = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bG = Fn4600(m, l1, l1+16, bF, 16851879, v+12, 0)
	a = m.M
	aE = bG
	goto B
b:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto j
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto j
	}
	Fn2323(m, d)
	a = m.M
j:
	t = 0
	if e == t {
		c = t
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		c = t
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		c = t
		goto a
	}
	Fn2323(m, e)
	a = m.M
	c = t
	goto a
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto k
	}
	Fn2323(m, k)
	a = m.M
k:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cf != 0 {
		goto H
	}
	l = 19571624
I:
	if l == 0 {
		e = P
		goto b
	}
	cg = Fn2031(m, d, 16936530, l)
	a = m.M
	if cg != -1 {
		goto J
	}
	e = l
	goto b
K:
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ce, 16871587)
	a = m.M
	c = cd
	goto a
L:
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, cc, 16925500)
	a = m.M
	c = cb
	goto a
c:
	aT = 0
	N = *(*int32)(unsafe.Add(a, _consts[22]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[32])))
	if O == aT {
		goto M
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[32]))) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[33]))) = b4 + -1
	Fn2386(m, O)
	a = m.M
	j = O
N:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[22]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+3836)))
	aY = aX + 4
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	au = j + -8
	*(*int32)(unsafe.Add(a, uint32(aZ))) = au
	a0 = j + -4
	b5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ | b5&3
	*(*int32)(unsafe.Add(a, uint32(j+28))) = aV
	*(*int32)(unsafe.Add(a, uint32(j+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(j+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+8))) = aV
	a1 = aW + 3824
	b6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = aX
	*(*int32)(unsafe.Add(a, uint32(aY))) = au
	d = j
O:
	if d == 0 {
		c = aT
		goto a
	}
	P = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a3 = Fn9540(m, a2)
	a = m.M
	if -1 < a3 {
		goto P
	}
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, b8, 16876201)
	a = m.M
	k = b7
Q:
	if k == 0 {
		e = P
		goto b
	}
	ca = Fn2031(m, d, 16856700, k)
	a = m.M
	if ca != -1 {
		goto G
	}
	e = k
	goto b
D:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[182])))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A == 0 {
		C = ae
		D = A
		goto e
	}
	if A != ae&255 {
		C = ae
		D = A
		goto e
	}
	af = g + 1
	ag = 16936531
R:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if B == 0 {
		C = ah
		D = B
		goto e
	}
	aK = 1
	if B == ah&255 {
		af = af + aK
		ag = ag + aK
		goto R
	}
	C = ah
	D = B
e:
	if D-C&255 != 0 {
		goto S
	}
	aL = 0
	aM = b + 8
	aN = 16
	aO = b + aN
	bO = m.G0
	i = bO - 32
	m.G0 = i
	bP = Fn9177(m, 19551284, i+aN)
	a = m.M
	if bP == aL {
		goto T
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[176]))
	bR = Fn4497(m, bQ)
	a = m.M
l:
	ak = -1
m:
	m.G0 = i + 32
	if 0 <= ak {
		goto c
	}
	c = aL
	goto a
E:
	bk = 9223372036854775807
	ax = *(*int64)(unsafe.Add(a, uint32(h)+16))
	bl = ax + 9223372036
	if uint64(bl) < 18446744073 {
		goto U
	}
	S = ax>>63 ^ bk
V:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ay = base.I64_extend_i32_s(ab)
	if ab < 1 {
		goto W
	}
	if ay^9223372036854775807 < S {
		bn = bk
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(aH))) = S + ay
	if 18446744073 <= uint64(bl) {
		goto p
	}
	ac = 0
	if aJ == ac {
		ad = ac
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 17018355
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 4294967296
	bL = Fn9176(m, 19551288, h)
	a = m.M
	if bL != 0 {
		by = float64(1e-09)
		goto X
	}
	bM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	co = *(*int64)(unsafe.Add(a, uint32(h)))
	by = base.F64_add(base.F64_mul(base.F64_convert_i32_s(bM), float64(1e-09)), base.F64_convert_i64_s(co))
X:
	*(*float64)(unsafe.Add(a, uint32(b+32))) = by
	ad = ac
	goto i
U:
	S = ax * 1000000000
	goto V
p:
	bN = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, bN, 16800950)
	a = m.M
	goto F
n:
	*(*int64)(unsafe.Add(a, uint32(aH))) = bn
	goto p
W:
	if ab == 0 {
		goto o
	}
	bm = int64(-9223372036854775807 - 1)
	if bm-ay <= S {
		goto o
	}
	bn = bm
	goto n
S:
	al = int32(*(*uint8)(unsafe.Add(a, _consts[183])))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if E == 0 {
		G = al
		H = E
		goto f
	}
	if E != al&255 {
		G = al
		H = E
		goto f
	}
	am = g + 1
	an = 16840958
Y:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if F == 0 {
		G = ao
		H = F
		goto f
	}
	aP = 1
	if F == ao&255 {
		am = am + aP
		an = an + aP
		goto Y
	}
	G = ao
	H = F
f:
	if H-G&255 != 0 {
		goto Z
	}
	bX = Fn5453(m, b+8, b+16)
	a = m.M
	if 0 <= bX {
		goto c
	}
	c = 0
	goto a
T:
	bo = 9223372036854775807
	az = *(*int64)(unsafe.Add(a, uint32(i)+16))
	bp = az + 9223372036
	if uint64(bp) < 18446744073 {
		goto aa
	}
	T = az>>63 ^ bo
ab:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aA = base.I64_extend_i32_s(ai)
	if ai < 1 {
		goto ac
	}
	if aA^9223372036854775807 < T {
		br = bo
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(aM))) = T + aA
	if 18446744073 <= uint64(bp) {
		goto s
	}
	aj = 0
	if aO == aj {
		ak = aj
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = 17018385
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 1
	bS = Fn9176(m, 19551284, i)
	a = m.M
	if bS != 0 {
		goto ad
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cp = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b+32))) = base.F64_add(base.F64_mul(base.F64_convert_i32_s(bT), float64(1e-09)), base.F64_convert_i64_s(cp))
	ak = aj
	goto m
aa:
	T = az * 1000000000
	goto ab
ad:
	bV = *(*int32)(unsafe.Add(a, _consts[176]))
	bW = Fn4497(m, bV)
	a = m.M
	goto l
s:
	bU = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, bU, 16800950)
	a = m.M
	goto l
q:
	*(*int64)(unsafe.Add(a, uint32(aM))) = br
	goto s
ac:
	if ai == 0 {
		goto r
	}
	bq = int64(-9223372036854775807 - 1)
	if bq-aA <= T {
		goto r
	}
	br = bq
	goto q
Z:
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[184])))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if I == 0 {
		K = ap
		L = I
		goto g
	}
	if I != ap&255 {
		K = ap
		L = I
		goto g
	}
	aq = g + 1
	ar = 16897300
ae:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if J == 0 {
		K = as
		L = J
		goto g
	}
	aQ = 1
	if J == as&255 {
		aq = aq + aQ
		ar = ar + aQ
		goto ae
	}
	K = as
	L = J
g:
	if L-K&255 != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17020260
	at = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aR = at + 8
	cq = *(*int64)(unsafe.Add(a, uint32(aR)))
	cr = *(*int64)(unsafe.Add(a, uint32(at+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_div(base.F64_div(base.F64_convert_i64_s(cq), base.F64_convert_i64_s(cr)), float64(1e+09))
	bY = 0
	bZ = m.G0
	aS = 16
	r = bZ - aS
	m.G0 = r
	b0 = Fn9177(m, 19551284, r)
	a = m.M
	cs = *(*int64)(unsafe.Add(a, _consts[185]))
	ct = *(*int64)(unsafe.Add(a, uint32(r)))
	b1 = *(*int32)(unsafe.Add(a, _consts[186]))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	m.G0 = r + aS
	p = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(ct-cs), float64(1e+09)), base.F64_convert_i32_s(b1)), base.F64_convert_i32_s(b2)))
	if p == -1 {
		goto L
	}
	f = *(*int64)(unsafe.Add(a, uint32(aR)))
	U = *(*int64)(unsafe.Add(a, uint32(at+16)))
	if U != 1 {
		goto af
	}
	if f == 0 {
		goto t
	}
	cu = base.I64_div_s(int64(-9223372036854775807-1), f)
	if p < cu {
		goto ag
	}
	cv = base.I64_div_s(int64(9223372036854775807), f)
	if p <= cv {
		goto t
	}
ag:
	aC = p>>63 ^ 9223372036854775807
u:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	goto c
af:
	u = base.I64_div_s(p, U)
	if base.B2i32(f == 0) == 0 {
		goto ah
	}
	bv = 0
ai:
	q = bv
	W = u * f
aj:
	if q < 1 {
		goto ak
	}
	bw = 9223372036854775807
	if W <= q^bw {
		goto h
	}
	aB = bw
v:
	aC = aB
	goto u
t:
	aC = f * p
	goto u
ah:
	V = p - u*U
	bs = base.I64_div_s(int64(-9223372036854775807-1), f)
	if V < bs {
		goto al
	}
	cw = base.I64_div_s(int64(9223372036854775807), f)
	if V <= cw {
		goto am
	}
al:
	bt = V>>63 ^ 9223372036854775807
an:
	bu = base.I64_div_s(bt, U)
	if u < bs {
		goto ao
	}
	cx = base.I64_div_s(int64(9223372036854775807), f)
	if u <= cx {
		bv = bu
		goto ai
	}
ao:
	q = bu
	W = u>>63 ^ 9223372036854775807
	goto aj
am:
	bt = V * f
	goto an
h:
	aB = W + q
	goto v
ak:
	if q == 0 {
		goto h
	}
	bx = int64(-9223372036854775807 - 1)
	if W < bx-q {
		aB = bx
		goto v
	}
	goto h
M:
	aU = Fn4588(m, 19611248)
	a = m.M
	if aU != 0 {
		j = aU
		goto N
	}
	Fn1928(m, 19614452)
	a = m.M
	d = 0
	goto O
P:
	a4 = 0
	b9 = Fn3308(m, a2, a3, 1, a4, a4)
	a = m.M
	k = b9
	goto Q
H:
	l = 19571608
	goto I
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a8
	if a8 != 0 {
		goto w
	}
	Fn2323(m, l)
	a = m.M
w:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ch != 0 {
		goto ap
	}
	n = 19571624
aq:
	if n == 0 {
		e = P
		goto b
	}
	ci = Fn2031(m, d, 16903166, n)
	a = m.M
	if ci != -1 {
		goto ar
	}
	e = n
	goto b
ap:
	n = 19571608
	goto aq
ar:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto x
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto x
	}
	Fn2323(m, n)
	a = m.M
x:
	cy = *(*float64)(unsafe.Add(a, uint32(b)+32))
	cj = 0
	Q = *(*int32)(unsafe.Add(a, _consts[22]))
	av = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[187])))
	if av == cj {
		goto as
	}
	ck = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[187]))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[188]))) = cl + -1
	s = av
y:
	Fn2386(m, s)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s+8))) = cy
	o = s
at:
	if o == 0 {
		e = P
		goto b
	}
	cn = Fn2031(m, d, 16853541, o)
	a = m.M
	if cn != -1 {
		goto au
	}
	e = o
	goto b
as:
	R = Fn2589(m, 16)
	a = m.M
	if R == 0 {
		cm = Fn4493(m)
		a = m.M
		o = cm
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(R+4))) = 19603868
	bb = *(*int32)(unsafe.Add(a, _consts[189]))
	if 1073741823 < bb {
		s = R
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = bb + 1
	s = R
	goto y
au:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto z
	}
	Fn2323(m, o)
	a = m.M
z:
	aw = Fn2315(m, d)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		c = aw
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		c = aw
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = aw
	goto a
}
func Fn8517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if G == 19646544 {
		goto k
	}
	if G != 19610276 {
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
	c = 19731580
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
	aM = Fn1938(m, l2, b+4, b+12, b+8, af)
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
	aN = Fn1938(m, l2, b+ak, b+12, b+am, 0)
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
		Fn4503(m, 16937735, 40)
		a = m.M
		c = 0
		goto b
	}
	if 20 < uint32(f) {
		goto x
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[22]))
	j = aG + f<<3
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
	if k == aF {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102]))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103]))) = aI + -1
	Fn2386(m, k)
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
	Q = *(*int32)(unsafe.Add(a, _consts[22]))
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
	O = Fn4493(m)
	a = m.M
	if O != 0 {
		g = O
		goto z
	}
	goto g
f:
	N = Fn4590(m, 19637168, f)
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
	aR = Fn1938(m, l2, b+4, b+12, b+8, ay)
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
	aT = Fn1938(m, l2, b+aA, b+12, b+8, 0)
	a = m.M
	if aT != 0 {
		D = D + aA
		goto H
	}
	d = c
	goto a
}
func Fn8612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, b, i, J, j, c, d, K, L, N, O, k, l, P, Q, R int32
	var n, S, h, o, p, q, T, r, U, V, s, W, f, X, Y, Z int32
	var aa, t, ab, ac, ad, u, ae, v, af, w, ag, x, y, ah, z, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, A, av, B, C int32
	var aw, D, ax, ay, E, az, g, aA, aB, aC, aD, F, aE, aF, G, H int32
	var e int32
	_ = an
	I = m.G0
	b = I - 112
	m.G0 = b
	if l2 == 2 {
		goto f
	}
	i = 2
	J = Fn4626(m, 16785574, l2, i, i)
	a = m.M
	if J == 0 {
		goto b
	}
f:
	j = 4
	c = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(d+j)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if L&16 == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&16 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if k&64 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if l&64 != 0 {
		goto h
	}
g:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, Q, 16924810)
	a = m.M
	e = P
a:
	m.G0 = b + 112
	return e
d:
	if G&255 == 0 {
		goto i
	}
	H = 19571624
j:
	e = H
	goto a
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	av = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	if B != C {
		D = 0
		goto l
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+107)) = uint8(aw)
	D = av
l:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == ax {
		E = D
		goto m
	}
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+107)) = uint8(ay)
	E = A
m:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az < 1 {
		goto n
	}
	g = 0
o:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(E+g))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(A+g))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	aD = aC | (aB ^ aA)
	*(*uint8)(unsafe.Add(a, uint32(b)+107)) = uint8(aD)
	F = g + 1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F < aE {
		g = F
		goto o
	}
n:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	Fn519(m, b+60)
	a = m.M
	Fn519(m, b+16)
	a = m.M
	G = aF
	goto d
b:
	e = 0
	goto a
c:
	ad = *(*int32)(unsafe.Add(a, uint32(d+4)))
	u = *(*int32)(unsafe.Add(a, uint32(ad+80)))
	if u != 0 {
		goto p
	}
	v = 0
q:
	if v != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+4)))
	w = *(*int32)(unsafe.Add(a, uint32(af+80)))
	if w != 0 {
		goto r
	}
	x = 0
s:
	if x != 0 {
		goto e
	}
	y = 4
	ah = *(*int32)(unsafe.Add(a, uint32(c+y)))
	z = 12
	ai = *(*int32)(unsafe.Add(a, uint32(ah+z)))
	aj = *(*int32)(unsafe.Add(a, uint32(d+y)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+z)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	an = Fn4454(m, am, 17025759, b)
	a = m.M
	e = al
	goto a
h:
	if k&32 == 0 {
		goto t
	}
	n = d + 20
u:
	if l&32 == 0 {
		goto v
	}
	h = c + 20
w:
	o = 8
	p = *(*int32)(unsafe.Add(a, uint32(d+o)))
	q = *(*int32)(unsafe.Add(a, uint32(c+o)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	if p != q {
		r = 0
		goto x
	}
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(T)
	r = n
x:
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == U {
		s = r
		goto y
	}
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(V)
	s = h
y:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W < 1 {
		goto z
	}
	f = 0
A:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s+f))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h+f))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	aa = Z | (Y ^ X)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aa)
	t = f + 1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t < ab {
		f = t
		goto A
	}
z:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	G = ac
	goto d
t:
	R = *(*int32)(unsafe.Add(a, uint32(d+28)))
	n = R
	goto u
v:
	S = *(*int32)(unsafe.Add(a, uint32(c+28)))
	h = S
	goto w
e:
	ao = Fn524(m, d, b+60, 0)
	a = m.M
	if ao == -1 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ap < 2 {
		goto B
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[190]))
	Fn4467(m, ar, 16863129)
	a = m.M
	Fn519(m, b+60)
	a = m.M
	e = aq
	goto a
p:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	v = base.B2i32(ae != 0)
	goto q
r:
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	x = base.B2i32(ag != 0)
	goto s
B:
	as = Fn524(m, c, b+16, 0)
	a = m.M
	if as == -1 {
		Fn519(m, b+60)
		a = m.M
		e = 0
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if at < 2 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, _consts[190]))
	Fn4467(m, au, 16863129)
	a = m.M
	Fn519(m, b+60)
	a = m.M
	Fn519(m, b+16)
	a = m.M
	goto b
i:
	H = 19571608
	goto j
}
func Fn8842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
		j4 = *(*int64)(unsafe.Add(a, _consts[191]))
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = j4
		j5 = *(*int64)(unsafe.Add(a, _consts[192]))
		*(*int64)(unsafe.Add(a, uint32(s))) = j5
		eG = 6
		eP = int32(uint32(l2) >> (uint(eG) % 32))
		cB = l2 & 63
		f5 = base.B2i32(cB == db)
		eQ = eP - f5&base.B2i32(eP != db)
		Fn8741(m, s, l1, eQ)
		a = m.M
		eH = eQ << (uint(eG) % 32)
		eR = l1 + eH
		eI = l2 - eH
		Fn8741(m, s, eR, int32(uint32(eI)>>(uint(eG)%32)))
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
		Fn8741(m, s, s+16, int32(uint32(cB+cC+9)>>6))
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
	j8 = *(*int64)(unsafe.Add(a, _consts[193]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j8
	j9 = *(*int64)(unsafe.Add(a, _consts[194]))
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
		Fn8741(m, b, fF, int32(uint32(cY)>>6))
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
		Fn8741(m, b, b5, int32(uint32(ed+cZ+9)>>6))
		a = m.M
		m.G0 = b5 + 128
	} else {
		fc = 0
		gx = m.G0
		fd = 128
		a4 = gx - fd
		m.G0 = a4
		Fn8741(m, b, b+80, 1)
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
		Fn8741(m, b, a4, int32(uint32(cD+9)>>6))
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
	Fn8741(m, b, b+80, fU)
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
	Fn8741(m, b, a3, int32(uint32(da+25)>>6))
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
func Fn8843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dA, b, bx, dB, by, c, dC, bz, bA, bB, ah, ai, B, C, f, aj int32
	var ak, al, am, Q, R, bC, bD, S, dD, dE, dF, bE, bF, dG, dH, dI int32
	var bG, bH, dJ, dK, dL, bI, bJ, dM, dN, dO, bK, T, U, bL, bM, V int32
	var dP, dQ, dR, bN, bO, dS, dT, dU, bP, bQ, dV, dW, dX, bR, bS, dY int32
	var dZ, d0, bT, d1, d2, bU, d3, bV, v, d4, bW, D, E, bX, bY, W int32
	var bZ, b0, d5, F, b1, d6, b2, d7, b3, d8, b4, d9, ea, an, ao, ap int32
	var aq, ar, as, b5, b6, at, j, au, av, b7, eb, ec, ed, ee, b8, b9 int32
	var ca, k, aw, cb, ax, X, ay, l, az, aA, aB, Y, aC, w, aD, ef int32
	var aE, cc, cd, ce, aF, aG, cf, cg, ch, ci, cj, ck, cl, cm, cn, aH int32
	var co, cp, cq, cr, Z, eg, G, cs, eh, ct, ei, cu, ej, cv, ek, el int32
	var aI, aJ, aK, aL, aM, aN, cw, cx, aO, n, aP, aQ, cy, em, en, eo int32
	var ep, cz, cA, cB, o, aR, cC, aS, aa, aT, p, aU, aV, aW, ab, aX int32
	var x, aY, eq, aZ, cD, cE, cF, a0, a1, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, H, cS, er, cT, y, ac, cU, es, cV, I, J int32
	var cW, cX, ad, cY, cZ, a2, z, K, e, a3, a4, a5, a6, et, L, c0 int32
	var eu, c1, ev, c2, ew, c3, ex, ey, a7, a8, a9, ba, bb, bc, c4, c5 int32
	var bd, q, be, bf, c6, ez, eA, eB, eC, c7, c8, c9, r, bg, da, bh int32
	var ae, bi, s, bj, bk, bl, af, bm, A, bn, eD, bo, db, dc, dd, bp int32
	var bq, de, df, dg, dh, di, dj, dk, dl, dm, eE, dn, br, do, eF, dp int32
	var t, eG, dq, N, O, dr, ds, ag, dt, du, bs, u, P, d, dv, bt int32
	var bu, dw, bv, bw int32
	var g, eH, eI, h, i, eJ, eK, dx, dy, dz int64
	_ = d1
	dA = m.G0
	b = dA - 224
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	if 64 < uint32(l2) {
		goto h
	}
	if l2 == 0 {
		goto a
	}
	base.MemoryCopy(m, b+160, l1, l2)
a:
	h = 3906369333256140342
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	Q = -64
i:
	R = b + 96 + Q
	bC = 64
	bD = R + bC
	S = b + 160 + Q
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(S+bC))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	dF = dD ^ dE
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(dF)
	bE = 65
	bF = R + bE
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(S+bE))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	dI = dG ^ dH
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(dI)
	bG = 66
	bH = R + bG
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(S+bG))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	dL = dJ ^ dK
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(dL)
	bI = 67
	bJ = R + bI
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(S+bI))))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	dO = dM ^ dN
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(dO)
	bK = Q + 4
	if bK != 0 {
		Q = bK
		goto i
	}
	i = 6655295901103053916
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	T = -64
j:
	U = b + 32 + T
	bL = 64
	bM = U + bL
	V = b + 160 + T
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(V+bL))))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	dR = dP ^ dQ
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(dR)
	bN = 65
	bO = U + bN
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(V+bN))))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	dU = dS ^ dT
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(dU)
	bP = 66
	bQ = U + bP
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(V+bP))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	dX = dV ^ dW
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(dX)
	bR = 67
	bS = U + bR
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(V+bR))))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	d0 = dY ^ dZ
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(d0)
	bT = T + 4
	if bT != 0 {
		T = bT
		goto j
	}
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[198]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d2
	eJ = *(*int64)(unsafe.Add(a, _consts[199]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eJ
	eK = *(*int64)(unsafe.Add(a, _consts[200]))
	*(*int64)(unsafe.Add(a, uint32(b))) = eK
	if l4 != 0 {
		goto k
	}
	bU = 0
	d3 = m.G0
	bV = 128
	v = d3 - bV
	m.G0 = v
	Fn8751(m, b, b+96, 1)
	a = m.M
	base.MemoryFill(m, v, bU, bV)
	d4 = 128
	*(*uint8)(unsafe.Add(a, uint32(v+bU))) = uint8(d4)
	bW = v + 1
	dx = 0 + base.I64_extend_i32_u(int32(64))
	D = base.I32_wrap_i64(dx)
	E = (55 - D) & 63
	if E == 0 {
		goto b
	}
	if E == 0 {
		goto b
	}
	base.MemoryFill(m, bW, int32(0), E)
b:
	bX = 65280
	bY = 16711680
	W = base.I32_wrap_i64(int64(uint64(dx) >> 29))
	bZ = 24
	b0 = 8
	*(*int64)(unsafe.Add(a, uint32(bW+E))) = base.I64_extend_i32_u(D<<27|int32(uint32(D)>>21)&255|int32(uint32(D)>>5)&bX|D<<11&bY)<<32 | base.I64_extend_i32_u(W<<(uint(bZ)%32)|int32(uint32(W)>>(uint(bZ)%32))|int32(uint32(W)>>(uint(b0)%32))&bX|W<<(uint(b0)%32)&bY)
	Fn8751(m, b, v, int32(uint32(E+9)>>6))
	a = m.M
	m.G0 = v + 128
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	z = 16
	K = -16711936
	e = 8
	*(*int32)(unsafe.Add(a, uint32(b+96))) = int32(uint32((a2^base.I32_rotr(a2, z))&K)>>(uint(e)%32)) ^ base.I32_rotr(a2, e)
	a3 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(b+100))) = int32(uint32((a3^base.I32_rotr(a3, z))&K)>>(uint(e)%32)) ^ base.I32_rotr(a3, e)
	a4 = *(*int32)(unsafe.Add(a, uint32(b+e)))
	*(*int32)(unsafe.Add(a, uint32(b+104))) = int32(uint32((a4^base.I32_rotr(a4, z))&K)>>(uint(e)%32)) ^ base.I32_rotr(a4, e)
	a5 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(b+108))) = int32(uint32((a5^base.I32_rotr(a5, z))&K)>>(uint(e)%32)) ^ base.I32_rotr(a5, e)
	a6 = *(*int32)(unsafe.Add(a, uint32(b+z)))
	*(*int32)(unsafe.Add(a, uint32(b+112))) = int32(uint32((a6^base.I32_rotr(a6, z))&K)>>(uint(e)%32)) ^ base.I32_rotr(a6, e)
	*(*int64)(unsafe.Add(a, uint32(b))) = -1167088121787636991
	*(*int32)(unsafe.Add(a, uint32(b+16))) = -1009589776
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 1167088121787636990
	et = m.G0
	L = et - 320
	m.G0 = L
	c0 = b + 16
	eu = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = b + 12
	ev = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = b + 8
	ew = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = b + 4
	ex = *(*int32)(unsafe.Add(a, uint32(c3)))
	ey = *(*int32)(unsafe.Add(a, uint32(b)))
	a7 = b + 32
	a8 = eu
	a9 = ev
	ba = ew
	bb = ex
	bc = ey
	c4 = 0
m:
	c5 = 0
	base.MemoryFill(m, L, c5, int32(320))
	bd = a7
	q = L + -64
	be = c5
n:
	if 15 < uint32(be) {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(bd)))
	c6 = 8
	c7 = int32(uint32((bf^base.I32_rotr(bf, int32(16)))&-16711936)>>(uint(c6)%32)) ^ base.I32_rotr(bf, c6)
p:
	*(*int32)(unsafe.Add(a, uint32(q+64))) = c7
	c8 = 4
	c9 = be + 1
	if c9 != 80 {
		bd = bd + c8
		q = q + c8
		be = c9
		goto n
	}
	bg = a9
	bh = a8
	bi = -40
	bj = ba
	bl = L
	bm = bc
	bn = bb
	r = bg
	da = bh
	ae = bi
	s = bj
	bk = bl
	af = bm
	A = bn
q:
	eD = *(*int32)(unsafe.Add(a, uint32(bk)))
	bo = ae + 40
	if uint32(bo) < 20 {
		goto r
	}
	if 19 < uint32(ae) {
		goto s
	}
	dc = (s^A)&r ^ s&A
t:
	if uint32(bo) < 60 {
		goto u
	}
	dd = -899497514
v:
	bp = dd
	bq = dc
c:
	de = base.I32_rotl(A, int32(30))
	df = da + base.I32_rotl(af, int32(5)) + eD + bq + bp
	dg = ae + 1
	if dg != 40 {
		bg = s
		bh = r
		bi = dg
		bj = de
		bl = bk + 4
		bm = df
		bn = af
		r = bg
		da = bh
		ae = bi
		s = bj
		bk = bl
		af = bm
		A = bn
		goto q
	}
	dh = r + a8
	*(*int32)(unsafe.Add(a, uint32(c0))) = dh
	di = s + a9
	*(*int32)(unsafe.Add(a, uint32(c1))) = di
	dj = de + ba
	*(*int32)(unsafe.Add(a, uint32(c2))) = dj
	dk = af + bb
	*(*int32)(unsafe.Add(a, uint32(c3))) = dk
	dl = df + bc
	*(*int32)(unsafe.Add(a, uint32(b))) = dl
	dm = c4 + 1
	if dm != 1 {
		a7 = a7 + 64
		a8 = dh
		a9 = di
		ba = dj
		bb = dk
		bc = dl
		c4 = dm
		goto m
	}
	m.G0 = L + 320
	eE = m.G0
	dn = eE - 320
	m.G0 = dn
	m.G0 = dn + 320
	br = 20
	do = 0
	eF = m.G0
	dp = 128
	t = eF - dp
	m.G0 = t
	Fn8751(m, b, b+96, do)
	a = m.M
	base.MemoryFill(m, t, do, dp)
	base.MemoryCopy(m, t, b+96, br)
	eG = 128
	*(*uint8)(unsafe.Add(a, uint32(t+br))) = uint8(eG)
	dq = t + 21
	dz = 64 + base.I64_extend_i32_u(br)
	N = base.I32_wrap_i64(dz)
	O = (55 - N) & 63
	if O == 0 {
		goto d
	}
	if O == 0 {
		goto d
	}
	base.MemoryFill(m, dq, int32(0), O)
d:
	dr = 65280
	ds = 16711680
	ag = base.I32_wrap_i64(int64(uint64(dz) >> 29))
	dt = 24
	du = 8
	*(*int64)(unsafe.Add(a, uint32(dq+O))) = base.I64_extend_i32_u(N<<27|int32(uint32(N)>>21)&255|int32(uint32(N)>>5)&dr|N<<11&ds)<<32 | base.I64_extend_i32_u(ag<<(uint(dt)%32)|int32(uint32(ag)>>(uint(dt)%32))|int32(uint32(ag)>>(uint(du)%32))&dr|ag<<(uint(du)%32)&ds)
	Fn8751(m, b, t, int32(uint32(O+29)>>6))
	a = m.M
	m.G0 = t + 128
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	u = 16
	P = -16711936
	d = 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32((bs^base.I32_rotr(bs, u))&P)>>(uint(d)%32)) ^ base.I32_rotr(bs, d)
	dv = 4
	bt = *(*int32)(unsafe.Add(a, uint32(b+dv)))
	*(*int32)(unsafe.Add(a, uint32(l0+dv))) = int32(uint32((bt^base.I32_rotr(bt, u))&P)>>(uint(d)%32)) ^ base.I32_rotr(bt, d)
	bu = *(*int32)(unsafe.Add(a, uint32(b+d)))
	*(*int32)(unsafe.Add(a, uint32(l0+d))) = int32(uint32((bu^base.I32_rotr(bu, u))&P)>>(uint(d)%32)) ^ base.I32_rotr(bu, d)
	dw = 12
	bv = *(*int32)(unsafe.Add(a, uint32(b+dw)))
	*(*int32)(unsafe.Add(a, uint32(l0+dw))) = int32(uint32((bv^base.I32_rotr(bv, u))&P)>>(uint(d)%32)) ^ base.I32_rotr(bv, d)
	bw = *(*int32)(unsafe.Add(a, uint32(b+u)))
	*(*int32)(unsafe.Add(a, uint32(l0+u))) = int32(uint32((bw^base.I32_rotr(bw, u))&P)>>(uint(d)%32)) ^ base.I32_rotr(bw, d)
	m.G0 = b + 224
	return
h:
	bx = 0
	dB = m.G0
	by = 32
	c = dB - by
	m.G0 = c
	dC = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dC
	eH = *(*int64)(unsafe.Add(a, _consts[196]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eH
	eI = *(*int64)(unsafe.Add(a, _consts[197]))
	*(*int64)(unsafe.Add(a, uint32(c))) = eI
	bz = 6
	bA = int32(uint32(l2) >> (uint(bz) % 32))
	bB = bA - base.B2i32(l2&63 == bx)&base.B2i32(bA != bx)
	Fn8751(m, c, l1, bB)
	a = m.M
	ah = bB << (uint(bz) % 32)
	Fn8752(m, c, base.I64_extend_i32_u(ah), l1+ah, l2-ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	B = 16
	C = -16711936
	f = 8
	*(*int32)(unsafe.Add(a, uint32(b+160))) = int32(uint32((ai^base.I32_rotr(ai, B))&C)>>(uint(f)%32)) ^ base.I32_rotr(ai, f)
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b+164))) = int32(uint32((aj^base.I32_rotr(aj, B))&C)>>(uint(f)%32)) ^ base.I32_rotr(aj, f)
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b+168))) = int32(uint32((ak^base.I32_rotr(ak, B))&C)>>(uint(f)%32)) ^ base.I32_rotr(ak, f)
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b+172))) = int32(uint32((al^base.I32_rotr(al, B))&C)>>(uint(f)%32)) ^ base.I32_rotr(al, f)
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b+176))) = int32(uint32((am^base.I32_rotr(am, B))&C)>>(uint(f)%32)) ^ base.I32_rotr(am, f)
	m.G0 = c + by
	goto a
k:
	d5 = m.G0
	F = d5 - 320
	m.G0 = F
	b1 = b + 16
	d6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = b + 12
	d7 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = b + 8
	d8 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = b + 4
	d9 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ea = *(*int32)(unsafe.Add(a, uint32(b)))
	an = b + 96
	ao = d6
	ap = d7
	aq = d8
	ar = d9
	as = ea
	b5 = 0
w:
	b6 = 0
	base.MemoryFill(m, F, b6, int32(320))
	at = an
	j = F + -64
	au = b6
x:
	if 15 < uint32(au) {
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(at)))
	b7 = 8
	b8 = int32(uint32((av^base.I32_rotr(av, int32(16)))&-16711936)>>(uint(b7)%32)) ^ base.I32_rotr(av, b7)
z:
	*(*int32)(unsafe.Add(a, uint32(j+64))) = b8
	b9 = 4
	ca = au + 1
	if ca != 80 {
		at = at + b9
		j = j + b9
		au = ca
		goto x
	}
	aw = ap
	ax = ao
	ay = -40
	az = aq
	aB = F
	aC = as
	aD = ar
	k = aw
	cb = ax
	X = ay
	l = az
	aA = aB
	Y = aC
	w = aD
A:
	ef = *(*int32)(unsafe.Add(a, uint32(aA)))
	aE = X + 40
	if uint32(aE) < 20 {
		goto B
	}
	if 19 < uint32(X) {
		goto C
	}
	cd = (l^w)&k ^ l&w
D:
	if uint32(aE) < 60 {
		goto E
	}
	ce = -899497514
F:
	aF = ce
	aG = cd
e:
	cf = base.I32_rotl(w, int32(30))
	cg = cb + base.I32_rotl(Y, int32(5)) + ef + aG + aF
	ch = X + 1
	if ch != 40 {
		aw = l
		ax = k
		ay = ch
		az = cf
		aB = aA + 4
		aC = cg
		aD = Y
		k = aw
		cb = ax
		X = ay
		l = az
		aA = aB
		Y = aC
		w = aD
		goto A
	}
	ci = k + ao
	*(*int32)(unsafe.Add(a, uint32(b1))) = ci
	cj = l + ap
	*(*int32)(unsafe.Add(a, uint32(b2))) = cj
	ck = cf + aq
	*(*int32)(unsafe.Add(a, uint32(b3))) = ck
	cl = Y + ar
	*(*int32)(unsafe.Add(a, uint32(b4))) = cl
	cm = cg + as
	*(*int32)(unsafe.Add(a, uint32(b))) = cm
	cn = b5 + 1
	if cn != 1 {
		an = an + 64
		ao = ci
		ap = cj
		aq = ck
		ar = cl
		as = cm
		b5 = cn
		goto w
	}
	m.G0 = F + 320
	aH = int32(uint32(l4) >> 6)
	co = aH + -1
	cp = 0
	cq = l4 & 63
	cr = base.B2i32(aH != cp) & base.B2i32(cq == cp)
	if cr != 0 {
		goto G
	}
	Z = aH
H:
	eg = m.G0
	G = eg - 320
	m.G0 = G
	if Z == 0 {
		goto I
	}
	cs = b + 16
	eh = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = b + 12
	ei = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = b + 8
	ej = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = b + 4
	ek = *(*int32)(unsafe.Add(a, uint32(cv)))
	el = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = l3
	aJ = eh
	aK = ei
	aL = ej
	aM = ek
	aN = el
	cw = 0
J:
	cx = 0
	base.MemoryFill(m, G, cx, int32(320))
	aO = aI
	n = G + -64
	aP = cx
K:
	if 15 < uint32(aP) {
		goto L
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	cy = 8
	cz = int32(uint32((aQ^base.I32_rotr(aQ, int32(16)))&-16711936)>>(uint(cy)%32)) ^ base.I32_rotr(aQ, cy)
M:
	*(*int32)(unsafe.Add(a, uint32(n+64))) = cz
	cA = 4
	cB = aP + 1
	if cB != 80 {
		aO = aO + cA
		n = n + cA
		aP = cB
		goto K
	}
	aR = aK
	aS = aJ
	aT = -40
	aU = aL
	aW = G
	aX = aN
	aY = aM
	o = aR
	cC = aS
	aa = aT
	p = aU
	aV = aW
	ab = aX
	x = aY
N:
	eq = *(*int32)(unsafe.Add(a, uint32(aV)))
	aZ = aa + 40
	if uint32(aZ) < 20 {
		goto O
	}
	if 19 < uint32(aa) {
		goto P
	}
	cE = (p^x)&o ^ p&x
Q:
	if uint32(aZ) < 60 {
		goto R
	}
	cF = -899497514
S:
	a0 = cF
	a1 = cE
f:
	cG = base.I32_rotl(x, int32(30))
	cH = cC + base.I32_rotl(ab, int32(5)) + eq + a1 + a0
	cI = aa + 1
	if cI != 40 {
		aR = p
		aS = o
		aT = cI
		aU = cG
		aW = aV + 4
		aX = cH
		aY = ab
		o = aR
		cC = aS
		aa = aT
		p = aU
		aV = aW
		ab = aX
		x = aY
		goto N
	}
	cJ = o + aJ
	*(*int32)(unsafe.Add(a, uint32(cs))) = cJ
	cK = p + aK
	*(*int32)(unsafe.Add(a, uint32(ct))) = cK
	cL = cG + aL
	*(*int32)(unsafe.Add(a, uint32(cu))) = cL
	cM = ab + aM
	*(*int32)(unsafe.Add(a, uint32(cv))) = cM
	cN = cH + aN
	*(*int32)(unsafe.Add(a, uint32(b))) = cN
	cO = cw + 1
	if cO != Z {
		aI = aI + 64
		aJ = cJ
		aK = cK
		aL = cL
		aM = cM
		aN = cN
		cw = cO
		goto J
	}
I:
	m.G0 = G + 320
	cP = 6
	cQ = Z << (uint(cP) % 32)
	cR = l3 + cQ
	if cr != 0 {
		goto T
	}
	H = cq
U:
	cS = 0
	er = m.G0
	cT = 128
	y = er - cT
	m.G0 = y
	Fn8751(m, b, cR, int32(uint32(H)>>6))
	a = m.M
	base.MemoryFill(m, y, cS, cT)
	ac = H & 63
	if ac == cS {
		goto V
	}
	base.MemoryCopy(m, y, cR+H&-64, ac)
V:
	cU = y + ac
	es = 128
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(es)
	cV = cU + 1
	dy = base.I64_extend_i32_u(cQ) + 64 + base.I64_extend_i32_u(H)
	I = base.I32_wrap_i64(dy)
	J = (55 - I) & 63
	if J == 0 {
		goto g
	}
	if J == 0 {
		goto g
	}
	base.MemoryFill(m, cV, int32(0), J)
g:
	cW = 65280
	cX = 16711680
	ad = base.I32_wrap_i64(int64(uint64(dy) >> 29))
	cY = 24
	cZ = 8
	*(*int64)(unsafe.Add(a, uint32(cV+J))) = base.I64_extend_i32_u(I<<27|int32(uint32(I)>>21)&255|int32(uint32(I)>>5)&cW|I<<11&cX)<<32 | base.I64_extend_i32_u(ad<<(uint(cY)%32)|int32(uint32(ad)>>(uint(cY)%32))|int32(uint32(ad)>>(uint(cZ)%32))&cW|ad<<(uint(cZ)%32)&cX)
	Fn8751(m, b, y, int32(uint32(ac+J+9)>>6))
	a = m.M
	m.G0 = y + 128
	goto l
y:
	eb = *(*int32)(unsafe.Add(a, uint32(j+32)))
	ec = *(*int32)(unsafe.Add(a, uint32(j+52)))
	ed = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ee = *(*int32)(unsafe.Add(a, uint32(j)))
	b8 = base.I32_rotl(eb^ec^ed^ee, int32(1))
	goto z
C:
	cc = l ^ w ^ k
	if uint32(aE) < 40 {
		aF = 1859775393
		aG = cc
		goto e
	}
	cd = cc
	goto D
B:
	aF = 1518500249
	aG = (l^k)&w ^ k
	goto e
E:
	ce = -1894007588
	goto F
G:
	Z = co
	goto H
L:
	em = *(*int32)(unsafe.Add(a, uint32(n+32)))
	en = *(*int32)(unsafe.Add(a, uint32(n+52)))
	eo = *(*int32)(unsafe.Add(a, uint32(n+8)))
	ep = *(*int32)(unsafe.Add(a, uint32(n)))
	cz = base.I32_rotl(em^en^eo^ep, int32(1))
	goto M
P:
	cD = p ^ x ^ o
	if uint32(aZ) < 40 {
		a0 = 1859775393
		a1 = cD
		goto f
	}
	cE = cD
	goto Q
O:
	a0 = 1518500249
	a1 = (p^o)&x ^ o
	goto f
R:
	cF = -1894007588
	goto S
T:
	H = l4 - co<<(uint(cP)%32)
	goto U
o:
	ez = *(*int32)(unsafe.Add(a, uint32(q+32)))
	eA = *(*int32)(unsafe.Add(a, uint32(q+52)))
	eB = *(*int32)(unsafe.Add(a, uint32(q+8)))
	eC = *(*int32)(unsafe.Add(a, uint32(q)))
	c7 = base.I32_rotl(ez^eA^eB^eC, int32(1))
	goto p
s:
	db = s ^ A ^ r
	if uint32(bo) < 40 {
		bp = 1859775393
		bq = db
		goto c
	}
	dc = db
	goto t
r:
	bp = 1518500249
	bq = (s^r)&A ^ r
	goto c
u:
	dd = -1894007588
	goto v
}
func Fn8846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a9, b, ab, K, L, ac, ad, N, ba, bb, bc, ae, af, bd, be, bf int32
	var ag, ah, bg, bh, bi, ai, aj, bj, bk, bl, ak, O, P, al, am, Q int32
	var bm, bn, bo, an, ao, bp, bq, br, ap, aq, bs, bt, bu, ar, as, bv int32
	var bw, bx, at, au, av, aw, by, ax, r, bz, ay, W, az, X, aA, aB int32
	var aC, aD, aE, aF, Y, aG, aH, Z, aI, I, aJ, aK, aL, bA, aM, s int32
	var bB, R, bC, aN, aO, J, aP, aa, aQ, aR, bD, aS, v, bE int32
	var aT, aU, S, t, aV, T, aW, aX, aY, aZ, a0, a1, U, u, a2, V int64
	var a3, a4, a5, a6, w, x, y, z, A, B, c, d, e, f, g, h int64
	var i, a7, a8, C, D, E, F, G, H, j, k, l, n, o, p, q int64
	_ = bC
	a9 = m.G0
	b = a9 - 544
	m.G0 = b
	ab = 128
	base.MemoryFill(m, b+416, int32(0), ab)
	if uint32(ab) < uint32(l2) {
		Fn8794(m, b+416, l1, l2)
		a = m.M
	} else {
		if l2 == 0 {
		} else {
			base.MemoryCopy(m, b+416, l1, l2)
		}
	}
	base.MemoryFill(m, b+288, int32(54), int32(128))
	K = -128
	for {
		L = b + 288 + K
		ac = 128
		ad = L + ac
		N = b + 416 + K
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(N+ac))))
		bb = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
		bc = ba ^ bb
		*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(bc)
		ae = 129
		af = L + ae
		bd = int32(*(*uint8)(unsafe.Add(a, uint32(N+ae))))
		be = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
		bf = bd ^ be
		*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(bf)
		ag = 130
		ah = L + ag
		bg = int32(*(*uint8)(unsafe.Add(a, uint32(N+ag))))
		bh = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
		bi = bg ^ bh
		*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bi)
		ai = 131
		aj = L + ai
		bj = int32(*(*uint8)(unsafe.Add(a, uint32(N+ai))))
		bk = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
		bl = bj ^ bk
		*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bl)
		ak = K + 4
		if ak != 0 {
			K = ak
			continue
		}
		break
		break
	}
	base.MemoryFill(m, b+160, int32(92), int32(128))
	O = -128
	for {
		P = b + 160 + O
		al = 128
		am = P + al
		Q = b + 416 + O
		bm = int32(*(*uint8)(unsafe.Add(a, uint32(Q+al))))
		bn = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
		bo = bm ^ bn
		*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(bo)
		an = 129
		ao = P + an
		bp = int32(*(*uint8)(unsafe.Add(a, uint32(Q+an))))
		bq = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
		br = bp ^ bq
		*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(br)
		ap = 130
		aq = P + ap
		bs = int32(*(*uint8)(unsafe.Add(a, uint32(Q+ap))))
		bt = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
		bu = bs ^ bt
		*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bu)
		ar = 131
		as = P + ar
		bv = int32(*(*uint8)(unsafe.Add(a, uint32(Q+ar))))
		bw = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
		bx = bv ^ bw
		*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(bx)
		at = O + 4
		if at != 0 {
			O = at
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 5167115440072839076
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = -2662702644619276377
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = -8163818279084223215
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 7436329637833083697
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1526699215303891257
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = -7973340178411365097
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 7105036623409894663
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = -3766243637369397544
	if l4 != 0 {
		ay = 1
		W = b + 288
		for {
			Fn8770(m, W, b+96)
			a = m.M
			az = ay + -1
			if az != 0 {
				ay = az
				W = W + 128
				continue
			}
			break
			break
		}
		X = int32(uint32(l4) >> 7)
		aA = X + -1
		aB = 0
		aC = l4 & 127
		aD = base.B2i32(X != aB) & base.B2i32(aC == aB)
		if aD != 0 {
			aE = aA
		} else {
			aE = X
		}
		aF = 7
		Y = aE << (uint(aF) % 32)
		aG = int32(uint32(Y) >> (uint(aF) % 32))
		if aG == 0 {
		} else {
			aH = aG
			Z = l3
			for {
				Fn8770(m, Z, b+96)
				a = m.M
				aI = aH + -1
				if aI != 0 {
					aH = aI
					Z = Z + 128
					continue
				}
				break
				break
			}
		}
		a0 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
		if aD != 0 {
			I = l4 - aA<<7
		} else {
			I = aC
		}
		a1 = base.I64_extend_i32_u(Y) + base.I64_extend_i32_u(I) + 128
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
		aJ = b + 32
		aK = b + 96
		aL = 0
		bA = m.G0
		aM = 256
		s = bA - aM
		m.G0 = s
		U = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
		u = *(*int64)(unsafe.Add(a, uint32(aJ)))
		base.MemoryFill(m, s, aL, aM)
		if I == aL {
		} else {
			base.MemoryCopy(m, s, l3+Y, I)
		}
		bB = 128
		*(*uint8)(unsafe.Add(a, uint32(s+I))) = uint8(bB)
		R = I + -112
		bC = base.B2i32(uint32(R) < 4294967167)
		if uint32(R) < 4294967167 {
			aN = 240
		} else {
			aN = 112
		}
		a2 = U << 3
		V = a2 | int64(uint64(u)>>61)
		a3 = 56
		a4 = 65280
		a5 = 16711680
		a6 = 4278190080
		*(*int64)(unsafe.Add(a, uint32(s+aN))) = V<<(uint(a3)%64) | V&a4<<40 | (V&a5<<24 | V&a6<<8) | (int64(uint64(U)>>5)&a6 | int64(uint64(U)>>21)&a5 | (int64(uint64(U)>>37)&a4 | int64(uint64(a2)>>(uint(a3)%64))))
		if uint32(R) < 4294967167 {
			aO = 248
		} else {
			aO = 120
		}
		*(*int64)(unsafe.Add(a, uint32(s+aO))) = u<<59 | u<<43&71776119061217280 | (u<<27&280375465082880 | u<<11&1095216660480) | (int64(uint64(u)>>5)&4278190080 | int64(uint64(u)>>21)&16711680 | (int64(uint64(u)>>37)&65280 | int64(uint64(u<<3)>>56)))
		Fn8770(m, s, aK)
		a = m.M
		if 4294967166 < uint32(R) {
		} else {
			Fn8770(m, s+128, aK)
			a = m.M
		}
		m.G0 = s + 256
	} else {
		aT = 0
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
		aU = 128
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
		au = b + 16
		av = 128
		aw = b + 96
		by = m.G0
		ax = 256
		r = by - ax
		m.G0 = r
		S = *(*int64)(unsafe.Add(a, uint32(au)+8))
		t = *(*int64)(unsafe.Add(a, uint32(au)))
		base.MemoryFill(m, r, int32(0), ax)
		base.MemoryCopy(m, r, b+288, av)
		bz = 128
		*(*uint8)(unsafe.Add(a, uint32(r+av))) = uint8(bz)
		aV = S << 3
		T = aV | int64(uint64(t)>>61)
		aW = 56
		aX = 65280
		aY = 16711680
		aZ = 4278190080
		*(*int64)(unsafe.Add(a, uint32(r+240))) = T<<(uint(aW)%64) | T&aX<<40 | (T&aY<<24 | T&aZ<<8) | (int64(uint64(S)>>5)&aZ | int64(uint64(S)>>21)&aY | (int64(uint64(S)>>37)&aX | int64(uint64(aV)>>(uint(aW)%64))))
		*(*int64)(unsafe.Add(a, uint32(r+248))) = t<<59 | t<<43&71776119061217280 | (t<<27&280375465082880 | t<<11&1095216660480) | (int64(uint64(t)>>5)&4278190080 | int64(uint64(t)>>21)&16711680 | (int64(uint64(t)>>37)&65280 | int64(uint64(t<<3)>>56)))
		Fn8770(m, r, aw)
		a = m.M
		Fn8770(m, r+128, aw)
		a = m.M
		m.G0 = r + 256
	}
	J = b + 288
	w = *(*int64)(unsafe.Add(a, uint32(b+104)))
	x = *(*int64)(unsafe.Add(a, uint32(b+112)))
	y = *(*int64)(unsafe.Add(a, uint32(b+120)))
	z = *(*int64)(unsafe.Add(a, uint32(b+128)))
	A = *(*int64)(unsafe.Add(a, uint32(b+136)))
	B = *(*int64)(unsafe.Add(a, uint32(b+96)))
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	*(*int64)(unsafe.Add(a, uint32(J))) = B<<(uint(c)%64) | B&d<<(uint(e)%64) | (B&f<<(uint(g)%64) | B&h<<(uint(i)%64)) | (int64(uint64(B)>>(uint(i)%64))&h | int64(uint64(B)>>(uint(g)%64))&f | (int64(uint64(B)>>(uint(e)%64))&d | int64(uint64(B)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(J)+40)) = A<<(uint(c)%64) | A&d<<(uint(e)%64) | (A&f<<(uint(g)%64) | A&h<<(uint(i)%64)) | (int64(uint64(A)>>(uint(i)%64))&h | int64(uint64(A)>>(uint(g)%64))&f | (int64(uint64(A)>>(uint(e)%64))&d | int64(uint64(A)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = z<<(uint(c)%64) | z&d<<(uint(e)%64) | (z&f<<(uint(g)%64) | z&h<<(uint(i)%64)) | (int64(uint64(z)>>(uint(i)%64))&h | int64(uint64(z)>>(uint(g)%64))&f | (int64(uint64(z)>>(uint(e)%64))&d | int64(uint64(z)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = y<<(uint(c)%64) | y&d<<(uint(e)%64) | (y&f<<(uint(g)%64) | y&h<<(uint(i)%64)) | (int64(uint64(y)>>(uint(i)%64))&h | int64(uint64(y)>>(uint(g)%64))&f | (int64(uint64(y)>>(uint(e)%64))&d | int64(uint64(y)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = x<<(uint(c)%64) | x&d<<(uint(e)%64) | (x&f<<(uint(g)%64) | x&h<<(uint(i)%64)) | (int64(uint64(x)>>(uint(i)%64))&h | int64(uint64(x)>>(uint(g)%64))&f | (int64(uint64(x)>>(uint(e)%64))&d | int64(uint64(x)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = w<<(uint(c)%64) | w&d<<(uint(e)%64) | (w&f<<(uint(g)%64) | w&h<<(uint(i)%64)) | (int64(uint64(w)>>(uint(i)%64))&h | int64(uint64(w)>>(uint(g)%64))&f | (int64(uint64(w)>>(uint(e)%64))&d | int64(uint64(w)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b+96))) = -3766243637369397544
	*(*int64)(unsafe.Add(a, uint32(b+152))) = 5167115440072839076
	*(*int64)(unsafe.Add(a, uint32(b+144))) = -2662702644619276377
	*(*int64)(unsafe.Add(a, uint32(b+136))) = -8163818279084223215
	*(*int64)(unsafe.Add(a, uint32(b+128))) = 7436329637833083697
	*(*int64)(unsafe.Add(a, uint32(b+120))) = 1526699215303891257
	*(*int64)(unsafe.Add(a, uint32(b+112))) = -7973340178411365097
	*(*int64)(unsafe.Add(a, uint32(b+104))) = 7105036623409894663
	aP = 1
	aa = b + 160
	for {
		Fn8770(m, aa, b+96)
		a = m.M
		aQ = aP + -1
		if aQ != 0 {
			aP = aQ
			aa = aa + 128
			continue
		}
		break
		break
	}
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = 176
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	aR = 48
	bD = m.G0
	aS = 256
	v = bD - aS
	m.G0 = v
	base.MemoryFill(m, v, int32(0), aS)
	base.MemoryCopy(m, v, b+288, aR)
	bE = 128
	*(*uint8)(unsafe.Add(a, uint32(v+aR))) = uint8(bE)
	*(*int64)(unsafe.Add(a, uint32(v+112))) = 0
	*(*int64)(unsafe.Add(a, uint32(v+120))) = -9221964661971222528
	Fn8770(m, v, b+96)
	a = m.M
	m.G0 = v + 256
	C = *(*int64)(unsafe.Add(a, uint32(b+104)))
	D = *(*int64)(unsafe.Add(a, uint32(b+112)))
	E = *(*int64)(unsafe.Add(a, uint32(b+120)))
	F = *(*int64)(unsafe.Add(a, uint32(b+128)))
	G = *(*int64)(unsafe.Add(a, uint32(b+136)))
	H = *(*int64)(unsafe.Add(a, uint32(b+96)))
	j = 56
	k = 65280
	l = 40
	n = 16711680
	o = 24
	p = 4278190080
	q = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = H<<(uint(j)%64) | H&k<<(uint(l)%64) | (H&n<<(uint(o)%64) | H&p<<(uint(q)%64)) | (int64(uint64(H)>>(uint(q)%64))&p | int64(uint64(H)>>(uint(o)%64))&n | (int64(uint64(H)>>(uint(l)%64))&k | int64(uint64(H)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = G<<(uint(j)%64) | G&k<<(uint(l)%64) | (G&n<<(uint(o)%64) | G&p<<(uint(q)%64)) | (int64(uint64(G)>>(uint(q)%64))&p | int64(uint64(G)>>(uint(o)%64))&n | (int64(uint64(G)>>(uint(l)%64))&k | int64(uint64(G)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F<<(uint(j)%64) | F&k<<(uint(l)%64) | (F&n<<(uint(o)%64) | F&p<<(uint(q)%64)) | (int64(uint64(F)>>(uint(q)%64))&p | int64(uint64(F)>>(uint(o)%64))&n | (int64(uint64(F)>>(uint(l)%64))&k | int64(uint64(F)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = E<<(uint(j)%64) | E&k<<(uint(l)%64) | (E&n<<(uint(o)%64) | E&p<<(uint(q)%64)) | (int64(uint64(E)>>(uint(q)%64))&p | int64(uint64(E)>>(uint(o)%64))&n | (int64(uint64(E)>>(uint(l)%64))&k | int64(uint64(E)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D<<(uint(j)%64) | D&k<<(uint(l)%64) | (D&n<<(uint(o)%64) | D&p<<(uint(q)%64)) | (int64(uint64(D)>>(uint(q)%64))&p | int64(uint64(D)>>(uint(o)%64))&n | (int64(uint64(D)>>(uint(l)%64))&k | int64(uint64(D)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C<<(uint(j)%64) | C&k<<(uint(l)%64) | (C&n<<(uint(o)%64) | C&p<<(uint(q)%64)) | (int64(uint64(C)>>(uint(q)%64))&p | int64(uint64(C)>>(uint(o)%64))&n | (int64(uint64(C)>>(uint(l)%64))&k | int64(uint64(C)>>(uint(j)%64))))
	m.G0 = b + 544
	return
}
func Fn8847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
		Fn8792(m, b+416, l1, l2)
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
			Fn8770(m, ad, b+96)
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
				Fn8770(m, ag, b+96)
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
		Fn8770(m, s, aR)
		a = m.M
		if 4294967166 < uint32(W) {
		} else {
			Fn8770(m, s+128, aR)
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
		Fn8770(m, r, aD)
		a = m.M
		Fn8770(m, r+128, aD)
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
		Fn8770(m, ah, b+96)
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
	Fn8770(m, x, b+96)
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
func Fn8959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Q = Fn8878(m, h)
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
	U = Fn8878(m, h)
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
	Y = Fn8878(m, h)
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
	ab = Fn8878(m, h)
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
	i = Fn8879(m, l0, b+40, l, 12)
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
	ao = Fn8878(m, h)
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
	ar = Fn8878(m, h)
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
	v = Fn8879(m, l0, b+60, at, 8)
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
	al = Fn8879(m, l0, b+60, d+7, 8)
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
func Fn9115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[201]))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	O = *(*int32)(unsafe.Add(a, uint32(N<<5|int32(uint32(o)>>3)&28)+uint32(_consts[202])))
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
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[203]))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ac = *(*int32)(unsafe.Add(a, uint32(ab<<5|int32(uint32(H)>>3)&28)+uint32(_consts[202])))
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
func Fn9143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[201]))))
	o = 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	Q = *(*int32)(unsafe.Add(a, uint32(P<<5|int32(uint32(p)>>3)&28)+uint32(_consts[202])))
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
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[203]))))
	I = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e+I))))
	ae = *(*int32)(unsafe.Add(a, uint32(ad<<5|int32(uint32(J)>>3)&28)+uint32(_consts[202])))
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
func Fn9403(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = 16965623
	Fn9261(m)
	a = m.M
	ao = Fn9533(m, p, 61)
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
	h = l0*12 + 19554128
	Fn9261(m)
	a = m.M
	at = Fn9533(m, h, 61)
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
	az = 16980465
	u = 16968322
	Fn9261(m)
	a = m.M
	aA = Fn9533(m, u, 61)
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
	bn = 16980465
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
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[204])))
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
	ab = 16980466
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
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[205])))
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
	af = 16945010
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
		am = 19554084
		goto h
	}
z:
	return 0
m:
	q = 0
	K = ao - p
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[206]))))
	if bv != 0 {
		g = q
		goto b
	}
	bw = 0
	L = *(*int32)(unsafe.Add(a, _consts[207]))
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
	bx = Fn9542(m, p, N, K)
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
	Q = *(*int32)(unsafe.Add(a, _consts[207]))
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
	bB = Fn9542(m, h, R, P)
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
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[208]))))
	if bD != 0 {
		j = v
		goto d
	}
	bE = 0
	U = *(*int32)(unsafe.Add(a, _consts[207]))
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
	bF = Fn9542(m, u, V, T)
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
	bq = *(*int32)(unsafe.Add(a, _consts[209]))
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
	e = Fn9578(m, 36)
	a = m.M
	if e == 0 {
		goto M
	}
	bL = 0
	bO = *(*int64)(unsafe.Add(a, _consts[210]))
	*(*int64)(unsafe.Add(a, uint32(e))) = bO
	bt = e + 8
	if l == bL {
		goto N
	}
	base.MemoryCopy(m, bt, d, l)
N:
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(bt+l))) = uint8(bM)
	bN = *(*int32)(unsafe.Add(a, _consts[209]))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bN
	*(*int32)(unsafe.Add(a, _consts[209])) = e
M:
	if l0|e != 0 {
		goto O
	}
	bu = 19554084
P:
	am = bu
	goto h
O:
	bu = e
	goto P
}
