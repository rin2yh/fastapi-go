//go:build !arm64 && !amd64

package p72

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71"
	"unsafe"
)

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
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if k != 0 {
		goto t
	}
	Fn4734(m, 16797950, 17037819)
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
	bq = Fn68(m, ae, 6, l0, 13)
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
	l = Fn3603(m, 1, bw)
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
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bo, 16915269)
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
	Fn3722(m, k)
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
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		goto E
	}
	Fn4734(m, 16797950, 17037819)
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
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if o != 0 {
		goto F
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bD, 16915269)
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
	Fn3722(m, n)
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
	w = Fn2362(m, 4)
	a = m.M
	if w != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = Fn1132(m, bI)
	a = m.M
b:
	bj = l0 + 88
	cL = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cL + -1
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bG, 16915269)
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
	Fn3722(m, o)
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
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2365(m, p)
	a = m.M
	goto b
R:
	Fn2365(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cJ = *(*int32)(unsafe.Add(a, _consts[0]))
	cK = Fn1132(m, cJ)
	a = m.M
	goto b
S:
	Fn2365(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = Fn1132(m, cH)
	a = m.M
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
	bY = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto T
	}
	bZ = Fn4137(m)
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
	Fn2365(m, d)
	a = m.M
	C = l0 + 88
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = cc + -1
	if c != 0 {
		goto X
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	N = Fn3603(m, 1, cd)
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
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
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
	aN = Fn2364(m, p, r<<3)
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
		b0 = Fn4137(m)
		a = m.M
		c = 0
		goto g
	}
	K = J + 12
	f = Fn4698(m, bY, K)
	a = m.M
	if f != 0 {
		goto ao
	}
	b1 = Fn4137(m)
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
	g = Fn3603(m, cf+1, cg)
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
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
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
	Fn485(m, l0, 16894443, ae, ae, n)
	a = m.M
	m.G0 = af + bh
	u = 0
f:
	m.G0 = n + 32
	return u
y:
	co = *(*int32)(unsafe.Add(a, _consts[3]))
	cp = Fn12625(m, co)
	a = m.M
	Fn4723(m, cp, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cm = *(*int32)(unsafe.Add(a, _consts[3]))
	cn = Fn12625(m, cm)
	a = m.M
	Fn4723(m, cn, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cf = *(*int32)(unsafe.Add(a, _consts[3]))
	cg = Fn12625(m, cf)
	a = m.M
	Fn4723(m, cg, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cd = *(*int32)(unsafe.Add(a, _consts[3]))
	ce = Fn12625(m, cd)
	a = m.M
	Fn4723(m, ce, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cb = *(*int32)(unsafe.Add(a, _consts[3]))
	cc = Fn12625(m, cb)
	a = m.M
	Fn4723(m, cc, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	b9 = *(*int32)(unsafe.Add(a, _consts[3]))
	ca = Fn12625(m, b9)
	a = m.M
	Fn4723(m, ca, 1, 16873717, 16871403, -1)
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
	aK = *(*int32)(unsafe.Add(a, _consts[4]))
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
	bG = Fn459(m, l0, 16790522)
	a = m.M
	r = bG
	goto c
w:
	bF = Fn459(m, l0, 16873088)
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
	bm = Fn459(m, l0, 16864589)
	a = m.M
	r = bm
	goto c
s:
	bl = Fn459(m, l0, 16915471)
	a = m.M
	r = bl
	goto c
r:
	bk = Fn459(m, l0, 16945018)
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
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[5]))))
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
	Fn485(m, l0, 16841349, aC, aC, aA)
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
	h = Fn3064(m, 16894443, aM)
	a = m.M
	if h == 0 {
		goto l
	}
	N = 0
	bO = *(*int32)(unsafe.Add(a, uint32(l0+2284)))
	bP = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+2288)))
	bR = Fn3419(m, aK, h, bO, bP, bQ, N)
	a = m.M
	if -1 < bR {
		goto S
	}
	bS = Fn4122(m, aK)
	a = m.M
	if bS == 0 {
		goto T
	}
	Fn4127(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	bT = Fn484(m, l0, 16971053, B)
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
	Fn2144(m, h)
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
	Fn2144(m, h)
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
	Fn485(m, l0, 16841349, be, be, bc)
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
func Fn666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aU, d, A, S, aV, aW, T, aX, t, o, U, aY, B, V, W, aZ int32
	var a0, a1, a2, X, a3, a4, a5, s, Y, Z, i, aa, a6, ab, a7, ac int32
	var a8, ad, ae, u, af, a9, C, ba, D, ag, ah, bb, ai, bc, bd, aj int32
	var E, ak, p, v, F, j, G, al, am, w, H, I, q, x, be, bf int32
	var b, h, an, bg, r, bh, bi, e, y, bj, bk, bl, bm, k, ao, bn int32
	var ap, aq, ar, l, as, at, au, J, av, bo, aw, f, ax, bp, bq, br int32
	var bs, n, ay, bt, az, aA, aB, g, K, aC, aD, aE, bu, aF, aG, aH int32
	var aI, L, N, z, bv, bw, aJ, bx, by, aK, bz, bA, aL, bB, bC, aM int32
	var O, aN, aO, P, Q, aP, bD, bE, aQ, bF, bG, bH, bI, aR, aS, R int32
	var aT, bJ, bK, bL, bM, c int32
	_, _ = a5, bI
	aU = m.G0
	d = aU - 16
	m.G0 = d
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	S = *(*int32)(unsafe.Add(a, uint32(A+48)))
	if S == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(S+132)))
	if aV == 0 {
		goto g
	}
	aW = 0
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	aX = m.G0
	t = aX - 16
	m.G0 = t
	o = Fn507(m, l1)
	a = m.M
	if o != 0 {
		goto n
	}
	i = -1
c:
	m.G0 = t + 16
	if i != -1 {
		goto o
	}
	aa = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, uint32(a6+88)))
	if ab == aa {
		ac = aa
		goto p
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = a7
p:
	if ac != 0 {
		c = aW
		goto a
	}
q:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aS = aR + i
	if aS < 0 {
		goto r
	}
	R = aS
	aT = aR
s:
	if R < aT {
		goto t
	}
r:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bK, 16929258)
	a = m.M
	c = bJ
a:
	m.G0 = d + 16
	return c
t:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL+R))))
	c = bM<<4 + 20252432
	goto a
g:
	if A != 20214992 {
		goto u
	}
	ad = d + 12
	ae = d + 8
	u = d + 4
	af = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if af != 20198636 {
		goto v
	}
	D = 1
w:
	*(*int32)(unsafe.Add(a, uint32(u))) = D
	ag = D
x:
	ah = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ah != 20198636 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ag >> 31 & 2147483647
z:
	ai = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ai != 20198636 {
		goto A
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bc>>31 ^ 2147483647
B:
	E = 0
h:
	if E < 0 {
		c = 0
		goto a
	}
	ak = 8
	p = *(*int32)(unsafe.Add(a, uint32(l0+ak)))
	v = d + 12
	F = d + ak
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if -1 < G {
		goto C
	}
	al = G + p
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if -1 < al {
		goto i
	}
	am = j >> 31
D:
	*(*int32)(unsafe.Add(a, uint32(v))) = am
i:
	w = *(*int32)(unsafe.Add(a, uint32(F)))
	if -1 < w {
		goto E
	}
	H = w + p
	*(*int32)(unsafe.Add(a, uint32(F))) = H
	if -1 < H {
		q = H
		goto j
	}
	I = j >> 31
F:
	*(*int32)(unsafe.Add(a, uint32(F))) = I
	q = I
j:
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	if -1 < j {
		goto G
	}
	if q < x {
		goto H
	}
	b = 0
d:
	if 0 < b {
		goto I
	}
	h = Fn2147(m, 20152128)
	a = m.M
	if h == 0 {
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+28))) = 20268832
	an = 20268848
	*(*int32)(unsafe.Add(a, uint32(h+20))) = an
	*(*int32)(unsafe.Add(a, uint32(h+16))) = an
	bg = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bg
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 0
	c = h
	goto a
o:
	if i < 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = i
	aT = a8
	goto s
n:
	U = Fn1656(m, o)
	a = m.M
	if U != -1 {
		s = U
		goto k
	}
	aY = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if V == aY {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if W == 0 {
		goto b
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[9]))
	a1 = Fn4118(m, W, a0)
	a = m.M
	if a1 == aZ {
		goto b
	}
	Fn4109(m, B)
	a = m.M
	if T != 0 {
		goto J
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if a2&3 == 2 {
		goto K
	}
	X = 2147483647
L:
	s = X
k:
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		i = s
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		i = s
		goto c
	}
	Fn2144(m, o)
	a = m.M
	i = s
	goto c
b:
	s = -1
	goto k
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = a4
	a5 = Fn4108(m, B, T, 16871016, t)
	a = m.M
	goto b
K:
	X = -2147483648
	goto L
u:
	bF = *(*int32)(unsafe.Add(a, uint32(A+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[6]))
	bI = Fn4103(m, bH, 16849620, d)
	a = m.M
	c = bG
	goto a
l:
	E = aj
	goto h
v:
	a9 = Fn3784(m, af, u)
	a = m.M
	if a9 == 0 {
		aj = -1
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if C == -2147483648 {
		D = -2147483647
		goto w
	}
	if C != 0 {
		ag = C
		goto x
	}
	ba = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, ba, 16875844)
	a = m.M
	E = -1
	goto h
m:
	aj = -1
	goto l
y:
	bb = Fn3784(m, ah, ad)
	a = m.M
	if bb == 0 {
		goto m
	}
	goto z
A:
	bd = Fn3784(m, ai, ae)
	a = m.M
	if bd != 0 {
		goto B
	}
	goto m
I:
	r = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bh != 1 {
		goto M
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = Fn2147(m, 20152128)
	a = m.M
	if e != 0 {
		goto N
	}
	c = 0
	goto a
C:
	if G < p {
		goto i
	}
	am = j>>31 + p
	goto D
E:
	if w < p {
		q = w
		goto j
	}
	I = j>>31 + p
	goto F
G:
	if x < q {
		goto O
	}
	b = 0
	goto d
H:
	be = base.I32_div_s(x+(q^-1), 0-j)
	b = be + 1
	goto d
O:
	bf = base.I32_div_s(q+(x^-1), j)
	b = bf + 1
	goto d
M:
	f = Fn2147(m, 20152128)
	a = m.M
	if f != 0 {
		goto P
	}
	c = 0
	goto a
N:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = y
	if -1 < b {
		goto Q
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, bk, 16907759)
	a = m.M
	l = bj
e:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = l
	if l != 0 {
		goto R
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		c = y
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		c = y
		goto a
	}
	Fn2144(m, e)
	a = m.M
	c = y
	goto a
Q:
	if b == 0 {
		l = 20268832
		goto e
	}
	if !(uint32(b) < 2147483631) {
		bl = 0
		bm = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4116(m, bm, 16928966)
		a = m.M
		l = bl
		goto e
	}
	k = Fn2372(m, b+17)
	a = m.M
	if k == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20154224
	ao = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = ao + 1
T:
	Fn2197(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(k+8))) = b
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(k+b+16))) = uint8(bn)
	aq = k
U:
	ar = aq
V:
	l = ar
	goto e
S:
	ap = Fn4137(m)
	a = m.M
	if ap != 0 {
		aq = ap
		goto U
	}
	ar = 0
	goto V
R:
	au = 16
	J = l + au
	*(*int32)(unsafe.Add(a, uint32(e+20))) = J
	*(*int32)(unsafe.Add(a, uint32(e+au))) = J
	av = 8
	bo = *(*int32)(unsafe.Add(a, uint32(l+av)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bo
	*(*int32)(unsafe.Add(a, uint32(e+av))) = b
	aw = r + bi
	if aw == 0 {
		c = e
		goto a
	}
	if b == 0 {
		c = e
		goto a
	}
	base.MemoryCopy(m, J, aw, b)
	c = e
	goto a
P:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(f+24))) = ax
	if -1 < b {
		goto W
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, bq, 16907759)
	a = m.M
	g = bp
f:
	*(*int32)(unsafe.Add(a, uint32(f+28))) = g
	if g != 0 {
		goto X
	}
	K = 0
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		c = K
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		c = K
		goto a
	}
	Fn2144(m, f)
	a = m.M
	c = K
	goto a
W:
	if b == 0 {
		g = 20268832
		goto f
	}
	if !(uint32(b) < 2147483631) {
		br = 0
		bs = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4116(m, bs, 16928966)
		a = m.M
		g = br
		goto f
	}
	n = Fn2372(m, b+17)
	a = m.M
	if n == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20154224
	ay = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < ay {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = ay + 1
Z:
	Fn2197(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(n+8))) = b
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(n+b+16))) = uint8(bt)
	aA = n
aa:
	aB = aA
ab:
	g = aB
	goto f
Y:
	az = Fn4137(m)
	a = m.M
	if az != 0 {
		aA = az
		goto aa
	}
	aB = 0
	goto ab
X:
	aE = 8
	bu = *(*int32)(unsafe.Add(a, uint32(g+aE)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bu
	*(*int32)(unsafe.Add(a, uint32(f+aE))) = b
	aF = 16
	aG = g + aF
	*(*int32)(unsafe.Add(a, uint32(f+20))) = aG
	*(*int32)(unsafe.Add(a, uint32(f+aF))) = aG
	aH = b & 3
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(b) < 4 {
		aN = aI
		aO = ax
		goto ac
	}
	L = aI
	N = 0
ad:
	z = g + N
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(r+L))))
	*(*uint8)(unsafe.Add(a, uint32(z+16))) = uint8(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = bw + L
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(r+aJ))))
	*(*uint8)(unsafe.Add(a, uint32(z+17))) = uint8(bx)
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = by + aJ
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(r+aK))))
	*(*uint8)(unsafe.Add(a, uint32(z+18))) = uint8(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = bA + aK
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(r+aL))))
	*(*uint8)(unsafe.Add(a, uint32(z+19))) = uint8(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = bC + aL
	O = N + 4
	if b&2147483644 != O {
		L = aM
		N = O
		goto ad
	}
	if aH == 0 {
		goto ae
	}
	aN = aM
	aO = O
ac:
	P = aN
	Q = aO + g + 16
	aP = aH
af:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(r+P))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = aP + -1
	if aQ != 0 {
		P = bE + P
		Q = Q + 1
		aP = aQ
		goto af
	}
ae:
	c = f
	goto a
}
func Fn983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bs, e, h, bt, x, G, H, i, ax, I, J, ay, K, bu, y, d int32
	var o, p, az, bv, aA, bw, aB, b, z, L, bx, by, aC, N, O, aD int32
	var aE, aF, P, aG, bz, aH, Q, R, q, bA, bB, aI, aJ, A, S, bC int32
	var bD, aK, T, U, aL, aM, aN, V, aO, bE, aP, W, X, r, bF, bG int32
	var aQ, aR, Y, aS, Z, aa, aT, aU, aV, ab, aW, bH, aX, ac, ad, aY int32
	var aZ, a0, ae, bI, af, bJ, bK, bL, a1, a2, bM, ag, s, ah, bN, a3 int32
	var a4, B, a5, a6, j, a7, a8, C, t, ai, a9, ba, k, aj, bb, ak int32
	var al, bc, bd, be, am, bf, bO, bg, an, ao, bP, bh, bi, bQ, ap, u int32
	var aq, bR, bj, bk, D, bl, bm, l, bn, bo, E, v, bp, bq, ar, bS int32
	var F, c int32
	var as, at, au, av, g, f, bT, bU, aw, w, n, br float64
	_, _ = bB, bG
	bs = m.G0
	e = bs - 64
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	G = l1 + 16
	H = bt + h
o:
	i = 0
	ax = Fn4244(m, G, h, l2, i, 20158496, i, 2, i, i, e+56)
	a = m.M
	if ax == i {
		c = i
		goto a
	}
	I = ax
	J = H
w:
	ay = 0
	if J != 0 {
		goto x
	}
	y = 0
	d = ay
p:
	if y != 0 {
		goto y
	}
	o = 20252432
z:
	p = Fn974(m, o)
	a = m.M
	if p != 0 {
		b = p
		goto q
	}
	az = 0
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*int32)(unsafe.Add(a, uint32(bv+88)))
	if aA == az {
		aB = az
		goto A
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	aB = bw
A:
	if aB == 0 {
		b = o
		goto q
	}
	c = 0
a:
	m.G0 = e + 64
	return c
v:
	x = l1 + 16
	if x == 0 {
		G = x
		H = h
		goto o
	}
	if 3 <= uint32(h) {
		G = x
		H = h
		goto o
	}
	I = x
	J = h
	goto w
x:
	K = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != 1 {
		goto B
	}
	if K != 0 {
		y = K
		d = ay
		goto p
	}
B:
	bu = *(*int32)(unsafe.Add(a, uint32(I+4)))
	y = K
	d = bu
	goto p
y:
	o = y
	goto z
q:
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	L = *(*int32)(unsafe.Add(a, uint32(z+48)))
	if L == 0 {
		goto C
	}
	bx = *(*int32)(unsafe.Add(a, uint32(L+72)))
	if bx != 0 {
		goto d
	}
	if z == 20158236 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(L+132)))
	if by != 0 {
		goto d
	}
	aC = 20158236
	N = *(*int32)(unsafe.Add(a, uint32(z+172)))
	if N != 0 {
		goto D
	}
	O = z
E:
	if O != aC {
		goto F
	}
	R = 1
r:
	if R != 0 {
		goto d
	}
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	q = 0
	bA = *(*int32)(unsafe.Add(a, _consts[6]))
	bB = Fn4103(m, bA, 16975226, e)
	a = m.M
	if p == q {
		c = q
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aI {
		c = q
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	if aJ != 0 {
		c = q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = q
	goto a
d:
	if d == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+4)))
	S = *(*int32)(unsafe.Add(a, uint32(A+48)))
	if S == 0 {
		goto G
	}
	bC = *(*int32)(unsafe.Add(a, uint32(S+72)))
	if bC != 0 {
		goto c
	}
	if A == 20158236 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(S+132)))
	if bD != 0 {
		goto c
	}
	aK = 20158236
	T = *(*int32)(unsafe.Add(a, uint32(A+172)))
	if T != 0 {
		goto H
	}
	U = A
I:
	if U != aK {
		goto J
	}
	X = 1
s:
	if X != 0 {
		goto c
	}
G:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	r = 0
	bF = *(*int32)(unsafe.Add(a, _consts[6]))
	bG = Fn4103(m, bF, 16975282, e+16)
	a = m.M
	if p == r {
		c = r
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aQ {
		c = r
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	if aR != 0 {
		c = r
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = r
	goto a
f:
	R = Q
	goto r
D:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if aF < 1 {
		Q = aE
		goto f
	}
	P = N + 16
	aG = aF
K:
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	if bz == aC {
		goto L
	}
	aH = aG + -1
	if aH == 0 {
		Q = aE
		goto f
	}
	P = P + 4
	aG = aH
	goto K
M:
	Q = 0
	goto f
F:
	aD = *(*int32)(unsafe.Add(a, uint32(O+128)))
	if aD != 0 {
		O = aD
		goto E
	}
	goto M
L:
	R = 1
	goto r
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if Y == 20158236 {
		goto N
	}
	aS = 20158236
	Z = *(*int32)(unsafe.Add(a, uint32(Y+172)))
	if Z != 0 {
		goto O
	}
	aa = Y
P:
	if aa != aS {
		goto Q
	}
	ad = 1
t:
	if ad == 0 {
		goto R
	}
N:
	as = *(*float64)(unsafe.Add(a, uint32(b+16)))
	at = *(*float64)(unsafe.Add(a, uint32(b+8)))
	if p == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	if aZ != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	a0 = 0
	ae = base.B2i32(d != a0)
	bI = *(*int32)(unsafe.Add(a, uint32(o+4)))
	af = *(*int32)(unsafe.Add(a, uint32(bI+48)))
	if af == a0 {
		goto S
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(af+72)))
	if bJ != 0 {
		k = ae
		g = as
		f = at
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(af+132)))
	if bK != 0 {
		k = ae
		g = as
		f = at
		goto b
	}
S:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = o
	bL = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[13]))
	a2 = e + 48
	bM = m.G0
	ag = bM - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = a2
	s = Fn3064(m, 16975226, a2)
	a = m.M
	if s != 0 {
		goto T
	}
	C = -1
h:
	m.G0 = ag + 16
	if C == 0 {
		k = ae
		g = as
		f = at
		goto b
	}
	c = bL
	goto a
i:
	X = W
	goto s
H:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if aN < 1 {
		W = aM
		goto i
	}
	V = T + 16
	aO = aN
U:
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if bE == aK {
		goto V
	}
	aP = aO + -1
	if aP == 0 {
		W = aM
		goto i
	}
	V = V + 4
	aO = aP
	goto U
W:
	W = 0
	goto i
J:
	aL = *(*int32)(unsafe.Add(a, uint32(U+128)))
	if aL != 0 {
		U = aL
		goto I
	}
	goto W
V:
	X = 1
	goto s
b:
	if d != 0 {
		goto X
	}
	w = f
	n = g
e:
	ar = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	F = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, l0, ar)
	a = m.M
	if F == ar {
		c = ar
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(F+8))) = w
	if k != 0 {
		goto Y
	}
	br = n
Z:
	*(*float64)(unsafe.Add(a, uint32(F+16))) = br
	c = F
	goto a
R:
	t = Fn562(m, b)
	a = m.M
	if t != 0 {
		goto aa
	}
	c = 0
	goto a
j:
	ad = ac
	goto t
O:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if aV < 1 {
		ac = aU
		goto j
	}
	ab = Z + 16
	aW = aV
ab:
	bH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bH == aS {
		goto ac
	}
	aX = aW + -1
	if aX == 0 {
		ac = aU
		goto j
	}
	ab = ab + 4
	aW = aX
	goto ab
ad:
	ac = 0
	goto j
Q:
	aT = *(*int32)(unsafe.Add(a, uint32(aa+128)))
	if aT != 0 {
		aa = aT
		goto P
	}
	goto ad
ac:
	ad = 1
	goto t
T:
	ah = 0
	bN = *(*int32)(unsafe.Add(a, _consts[14]))
	if a1 != 0 {
		goto ae
	}
	a3 = bN
af:
	a4 = 0
	B = Fn3416(m, s, a3, 1, a4, a4)
	a = m.M
	if B != 0 {
		goto ag
	}
	j = -1
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		C = j
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		C = j
		goto h
	}
	Fn2144(m, s)
	a = m.M
	C = j
	goto h
ag:
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		j = ah
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		j = ah
		goto k
	}
	Fn2144(m, B)
	a = m.M
	j = ah
	goto k
ae:
	a3 = a1
	goto af
aa:
	au = Fn1341(m, t)
	a = m.M
	av = float64(0)
	ai = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		k = ai
		g = av
		f = au
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		k = ai
		g = av
		f = au
		goto b
	}
	Fn2144(m, t)
	a = m.M
	k = ai
	g = av
	f = au
	goto b
X:
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj == 20158236 {
		goto ah
	}
	bb = 20158236
	ak = *(*int32)(unsafe.Add(a, uint32(aj+172)))
	if ak != 0 {
		goto ai
	}
	al = aj
aj:
	if al != bb {
		goto ak
	}
	ao = 1
u:
	if ao == 0 {
		goto al
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = d
	bP = 0
	bh = *(*int32)(unsafe.Add(a, _consts[13]))
	bi = e + 32
	bQ = m.G0
	ap = bQ - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bi
	u = Fn3064(m, 16975282, bi)
	a = m.M
	if u != 0 {
		goto am
	}
	E = -1
l:
	m.G0 = ap + 16
	if E != 0 {
		c = bP
		goto a
	}
	bT = *(*float64)(unsafe.Add(a, uint32(d+16)))
	bU = *(*float64)(unsafe.Add(a, uint32(d+8)))
	w = base.F64_sub(f, bT)
	n = bU
	goto e
al:
	v = Fn562(m, d)
	a = m.M
	if v != 0 {
		goto an
	}
	c = 0
	goto a
m:
	ao = an
	goto u
ai:
	bd = 0
	be = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if be < 1 {
		an = bd
		goto m
	}
	am = ak + 16
	bf = be
ao:
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	if bO == bb {
		goto ap
	}
	bg = bf + -1
	if bg == 0 {
		an = bd
		goto m
	}
	am = am + 4
	bf = bg
	goto ao
aq:
	an = 0
	goto m
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(al+128)))
	if bc != 0 {
		al = bc
		goto aj
	}
	goto aq
ap:
	ao = 1
	goto u
am:
	aq = 0
	bR = *(*int32)(unsafe.Add(a, _consts[14]))
	if bh != 0 {
		goto ar
	}
	bj = bR
as:
	bk = 0
	D = Fn3416(m, u, bj, 1, bk, bk)
	a = m.M
	if D != 0 {
		goto at
	}
	l = -1
n:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bn {
		E = l
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if bo != 0 {
		E = l
		goto l
	}
	Fn2144(m, u)
	a = m.M
	E = l
	goto l
at:
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		l = aq
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		l = aq
		goto n
	}
	Fn2144(m, D)
	a = m.M
	l = aq
	goto n
ar:
	bj = bh
	goto as
an:
	aw = Fn1341(m, v)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		w = f
		n = aw
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bq
	if bq != 0 {
		w = f
		n = aw
		goto e
	}
	Fn2144(m, v)
	a = m.M
	w = f
	n = aw
	goto e
Y:
	br = base.F64_add(g, n)
	goto Z
}
func Fn1335(m *base.Module) int32 {
	a := m.M
	var q, ay, d, az, x, aA, aB, aC, aD, aE, r, i, aF, y, aG, aH int32
	var aI, aJ, aK, s, z, e, A, b, aL, j, t, aM, aN, k, B, aO int32
	var C, D, E, F, f, G, H, I, J, K, L, N, O, P, aP, l int32
	var u, aQ, aR, n, Q, aS, R, S, T, U, g, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, aT, o, v, aU int32
	var aV, p, aW, am, h, w, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, c int32
	_, _ = aE, aK
	q = 20515860
	ay = m.G0
	d = ay - 32
	m.G0 = d
	az = Fn2608(m, q)
	a = m.M
	x = Fn1801(m, az, 20294820)
	a = m.M
	if x != 0 {
		goto g
	}
	aA = Fn4117(m)
	a = m.M
	if aA != 0 {
		b = 0
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(d))) = 20294820
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aB
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	aE = Fn4103(m, aD, 16858998, d)
	a = m.M
	b = aC
b:
	m.G0 = d + 32
	if b == 0 {
		return 0
	}
	aL = 0
	j = *(*int32)(unsafe.Add(a, _consts[16]))
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	if t == aL {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17]))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19]))) = aN + -1
	f = t
c:
	Fn2197(m, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f+8))) = 9218868437227405311
	G = f
i:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = G
	I = Fn1648(m, 1024)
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
	Fn2144(m, b)
	a = m.M
	return 0
g:
	r = 0
	i = Fn1656(m, x)
	a = m.M
	if i < r {
		b = r
		goto b
	}
	aF = Fn2608(m, q)
	a = m.M
	y = Fn1801(m, aF, 20294852)
	a = m.M
	if y != 0 {
		goto k
	}
	aG = Fn4117(m)
	a = m.M
	if aG != 0 {
		b = r
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 20294852
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aH
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[6]))
	aK = Fn4103(m, aJ, 16858998, d+16)
	a = m.M
	b = aI
	goto b
k:
	s = 0
	z = Fn1656(m, y)
	a = m.M
	if z < s {
		b = s
		goto b
	}
	e = Fn4222(m, q, i)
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
	k = Fn2372(m, 16)
	a = m.M
	if k == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20182860
	B = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < B {
		f = k
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = B + 1
	f = k
	goto c
l:
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	C = Fn1132(m, aO)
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
	Fn2144(m, b)
	a = m.M
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = I
	L = Fn1648(m, 308)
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
	Fn2144(m, b)
	a = m.M
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = L
	aP = 0
	l = *(*int32)(unsafe.Add(a, _consts[16]))
	u = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17])))
	if u == aP {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17]))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19]))) = aR + -1
	g = u
e:
	Fn2197(m, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g+8))) = 4503599627370496
	V = g
o:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = V
	W = Fn1648(m, -1021)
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
	Fn2144(m, b)
	a = m.M
	return 0
n:
	n = Fn2372(m, 16)
	a = m.M
	if n == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20182860
	Q = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < Q {
		g = n
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = Q + 1
	g = n
	goto e
q:
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	R = Fn1132(m, aS)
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
	Fn2144(m, b)
	a = m.M
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = W
	aa = Fn1648(m, -307)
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
	Fn2144(m, b)
	a = m.M
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = aa
	ae = Fn1648(m, 15)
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
	Fn2144(m, b)
	a = m.M
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = ae
	ai = Fn1648(m, 53)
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
	Fn2144(m, b)
	a = m.M
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = ai
	aT = 0
	o = *(*int32)(unsafe.Add(a, _consts[16]))
	v = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17])))
	if v == aT {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17]))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19]))) = aV + -1
	h = v
f:
	Fn2197(m, h)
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
	Fn2144(m, b)
	a = m.M
	return 0
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	aq = Fn1648(m, 2)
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
	Fn2144(m, b)
	a = m.M
	return 0
u:
	p = Fn2372(m, 16)
	a = m.M
	if p == 0 {
		aW = Fn4137(m)
		a = m.M
		w = aW
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20182860
	am = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < am {
		h = p
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = am + 1
	h = p
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = aq
	au = Fn1648(m, 1)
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
	Fn2144(m, b)
	a = m.M
	return 0
y:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = au
	c = b
	goto a
}
func Fn1744(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = N + 1
w:
	O = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = O + 1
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
	q = 20252432
	h = 20252448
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
	Fn2144(m, q)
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
	Fn2144(m, p)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, _consts[22]))
	av = g + 8
	s = *(*int32)(unsafe.Add(a, uint32(av)))
	if 15 < uint32(r|s) {
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, _consts[23]))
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
	Fn2144(m, g)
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
	Fn2144(m, h)
	a = m.M
h:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, bf, 16804195)
	a = m.M
	n = be
a:
	m.G0 = i + 16
	return n
i:
	Fn2144(m, aQ)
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
	Fn2144(m, z)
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
	Fn2144(m, b)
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
	Fn2144(m, e)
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
	C = 20252432
	D = 20252448
	j = A
	k = B
	e = C
	b = D
D:
	aU = Fn1742(m, j, k, i+12, i+8)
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
	Fn2144(m, j)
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
	aX = Fn1690(m, base.I64_extend_i32_s(aV*(Y-U&Z))*base.I64_extend_i32_s(aW*(Y-W&Z)))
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
	Fn2144(m, l)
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
	a5 = Fn1690(m, base.I64_extend_i32_s(a3*(ah-H&ai))-base.I64_extend_i32_s(a4*(ah-G&ai)))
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
	Fn2144(m, c)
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
	Fn2144(m, b)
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
	d = Fn1758(m, l, e)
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
	a2 = Fn1690(m, 0-base.I64_extend_i32_s(a1*(1-E&3)))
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
	Fn2144(m, d)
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
	a6 = Fn1712(m, c, b)
	a = m.M
	f = a6
	goto b
H:
	if ak != 2 {
		goto J
	}
	a7 = Fn1713(m, b, c)
	a = m.M
	f = a7
	goto b
I:
	I = Fn1713(m, b, c)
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
	a8 = Fn1712(m, b, c)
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
	bd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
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
func Fn2127(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn2167(m, l0, 20277904)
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
	bA = *(*int32)(unsafe.Add(a, _consts[6]))
	bB = Fn4103(m, bA, 16782876, r)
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
	Fn2144(m, b)
	a = m.M
	e = r
	goto b
H:
	G = 20276988
	H = c + 8
	bC = m.G0
	f = bC - 16
	m.G0 = f
	I = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if I == 20193232 {
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(I+84)))
	if bD&536870912 != 0 {
		goto d
	}
	bE = Fn2627(m, I, 20193232)
	a = m.M
	if bE != 0 {
		goto d
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	J = -1
o:
	m.G0 = f + 16
	if J != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = 20281556
	aq = 4
	N = c + aq
	bL = m.G0
	g = bL - 16
	m.G0 = g
	O = *(*int32)(unsafe.Add(a, uint32(K+aq)))
	if O == 20193232 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(O+84)))
	if bM&536870912 != 0 {
		goto e
	}
	bN = Fn2627(m, O, 20193232)
	a = m.M
	if bN != 0 {
		goto e
	}
	Fn4147(m, 16960634, 2568)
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
	Fn2144(m, b)
	a = m.M
r:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = cl
	goto b
d:
	bF = *(*int32)(unsafe.Add(a, _consts[24]))
	if bF != 20225472 {
		goto J
	}
	ad = *(*int32)(unsafe.Add(a, _consts[25]))
	if ad != -1 {
		am = ad
		goto s
	}
J:
	ae = Fn2165(m, G)
	a = m.M
	if ae != -1 {
		am = ae
		goto s
	}
	i = Fn4125(m)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(i+4)))
	af = *(*int32)(unsafe.Add(a, _consts[6]))
	if bG == af {
		goto K
	}
	Fn4105(m, i)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	J = -1
	goto o
s:
	bK = Fn1781(m, b, G, am, f+12)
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
	if ag != 20193232 {
		goto M
	}
	ai = 17036955
	aj = af
N:
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	bJ = Fn4103(m, aj, ai, f)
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
	Fn2144(m, i)
	a = m.M
	goto f
M:
	bH = Fn2627(m, ag, 20193232)
	a = m.M
	if bH != 0 {
		goto O
	}
	ah = 17036996
P:
	bI = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = ah
	aj = bI
	goto N
O:
	ah = 17036955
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
	S = 20276912
	T = c + 12
	bV = m.G0
	h = bV - 16
	m.G0 = h
	U = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if U == 20193232 {
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(U+84)))
	if bW&536870912 != 0 {
		goto h
	}
	bX = Fn2627(m, U, 20193232)
	a = m.M
	if bX != 0 {
		goto h
	}
	Fn4147(m, 16960634, 2568)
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
	Fn2144(m, b)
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
	Fn2144(m, p)
	a = m.M
w:
	aO = base.B2i32(o != 0)
	goto t
q:
	Fn2144(m, b)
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
	bO = *(*int32)(unsafe.Add(a, _consts[26]))
	if bO != 20225472 {
		goto T
	}
	ar = *(*int32)(unsafe.Add(a, _consts[27]))
	if ar != -1 {
		aA = ar
		goto x
	}
T:
	as = Fn2165(m, L)
	a = m.M
	if as != -1 {
		aA = as
		goto x
	}
	j = Fn4125(m)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(j+4)))
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	if bP == at {
		goto U
	}
	Fn4105(m, j)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	P = -1
	goto p
x:
	bT = Fn1781(m, K, L, aA, g+12)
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
	if au != 20193232 {
		goto W
	}
	aw = 17036955
	ax = at
X:
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	bS = Fn4103(m, ax, aw, g)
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
	Fn2144(m, j)
	a = m.M
	goto i
W:
	bQ = Fn2627(m, au, 20193232)
	a = m.M
	if bQ != 0 {
		goto Y
	}
	av = 17036996
Z:
	bR = *(*int32)(unsafe.Add(a, _consts[6]))
	aw = av
	ax = bR
	goto X
Y:
	av = 17036955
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
	aH = Fn2158(m, aG, 20282980, c+12)
	a = m.M
	if aH < 1 {
		o = aH
		goto k
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = Fn2163(m, bU)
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
	Fn2144(m, R)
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
	Fn2144(m, p)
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
	Fn2144(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO|base.B2i32(E == 0) != 0 {
		goto c
	}
	cg = 20276988
	Z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if ch&32 != 0 {
		goto aa
	}
	if Z == 20193232 {
		goto ab
	}
	ci = Fn2627(m, Z, 20193232)
	a = m.M
	if ci == 0 {
		goto ac
	}
ab:
	cj = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cj, 16792923)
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
	Fn2144(m, F)
	a = m.M
	goto c
B:
	cb = 0
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[28])))
	if C == cb {
		goto ad
	}
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[28]))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[29]))) = cd + -1
	Fn2197(m, C)
	a = m.M
	d = C
ae:
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[16]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+3836)))
	bk = bj + 4
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	Y = d + -8
	*(*int32)(unsafe.Add(a, uint32(bl))) = Y
	bm = d + -4
	ce = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bl | ce&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = bh
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 20193444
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
	A = Fn862(m, b6, 20252448)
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
	Fn2144(m, V)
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
	bY = *(*int32)(unsafe.Add(a, _consts[30]))
	if bY != 20225472 {
		goto aj
	}
	aP = *(*int32)(unsafe.Add(a, _consts[31]))
	if aP != -1 {
		aY = aP
		goto D
	}
aj:
	aQ = Fn2165(m, S)
	a = m.M
	if aQ != -1 {
		aY = aQ
		goto D
	}
	k = Fn4125(m)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	if bZ == aR {
		goto ak
	}
	Fn4105(m, k)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	z = -1
	goto u
D:
	b3 = Fn1781(m, b, S, aY, h+12)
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
	if aS != 20193232 {
		goto am
	}
	aU = 17036955
	aV = aR
an:
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	b2 = Fn4103(m, aV, aU, h)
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
	Fn2144(m, k)
	a = m.M
	goto m
am:
	b0 = Fn2627(m, aS, 20193232)
	a = m.M
	if b0 != 0 {
		goto ao
	}
	aT = 17036996
ap:
	b1 = *(*int32)(unsafe.Add(a, _consts[6]))
	aU = aT
	aV = b1
	goto an
ao:
	aT = 17036955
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
	b9 = *(*int32)(unsafe.Add(a, _consts[6]))
	ca = Fn4103(m, b9, 16973496, c)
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
	Fn2144(m, W)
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
	Fn2144(m, X)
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
	bg = Fn4220(m, 20190240)
	a = m.M
	if bg != 0 {
		d = bg
		goto ae
	}
	Fn1777(m, 20193444)
	a = m.M
	bo = 0
	goto af
aa:
	br = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < br {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = br + 1
aq:
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bs {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bs + 1
ar:
	ck = Fn1792(m, b, cg, E)
	a = m.M
	aa = ck
	goto A
ac:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aa = -1
	goto A
}
func Fn2217(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e1, u, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var fw, fx, fy, fz, cE, bA, fA, bB, fB, cF, fC, aW, fD, x, d, fE int32
	var cG, aa, y, b, aX, cH, bC, bD, aY, cI, cJ, aZ, D, ab, cK, a0 int32
	var bE, cL, a1, a2, v, cM, bF, a3, ac, cN, cO, cP, L, q, ad, cQ int32
	var cR, bG, cS, cT, ae, a4, U, V, bH, bI, cU, a5, cV, cW, cX, cY int32
	var cZ, c0, c1, fF, fG, c2, fH, c3, c4, c5, a6, j, E, c6, c7, c8 int32
	var F, G, af, ag, bJ, c9, da, ah, db, W, dc, ai, bK, fI, bL, bM int32
	var bN, dd, aj, N, fJ, ak, fK, al, de, fL, am, fM, bO, df, dg, dh int32
	var O, a7, fN, di, bP, bQ, an, bR, fO, ao, dj, ap, dk, aq, bS, fP int32
	var bT, bU, bV, dl, ar, P, fQ, as, fR, at, dm, fS, au, fT, bW, dn int32
	var bX, do, dp, dq, dr, fU, f, k, h, o, r, av, bY, ds, dt, du int32
	var dv, bZ, a8, dw, dx, dy, dz, a9, ba, dA, bb, fV, dB, fW, dC, fX int32
	var fY, b0, b1, b2, b3, dD, fZ, b4, dE, b5, dF, dG, bc, B, f0, f1 int32
	var dH, f2, f3, dI, dJ, b6, dK, f4, bd, f5, z, e, f6, dL, aw, A int32
	var c, be, dM, b7, b8, bf, dN, dO, bg, H, ax, dP, bh, b9, dQ, bi int32
	var bj, w, dR, ca, bk, ay, dS, dT, dU, Q, s, az, dV, dW, cb, dX int32
	var dY, aA, bl, X, Y, cc, cd, dZ, bm, d0, d1, d2, d3, d4, d5, d6 int32
	var f7, f8, d7, f9, d8, d9, ea, bn, l, I, eb, ec, ed, J, K, aB int32
	var aC, ce, ee, ef, aD, eg, Z, eh, aE, cf, ga, cg, ch, ci, ei, aF int32
	var R, gb, aG, gc, aH, ej, gd, aI, ge, cj, ek, el, em, S, bo, gf int32
	var en, ck, cl, aJ, cm, gg, aK, eo, aL, ep, aM, cn, gh, co, cp, cq int32
	var eq, aN, T, gi, aO, gj, aP, er, gk, aQ, gl, cr, es, cs, et, eu int32
	var ev, ew, gm, g, n, i, p, t, aR, ct, ex, ey, ez, eA, cu, bp int32
	var eB, eC, eD, eE, bq, br, eF, bs, gn, eG, gp, eH, gq, gr, cv, cw int32
	var cx, cy, eI, gs, cz, eJ, cA, eK, eL, bt, C, gt, gu, eM, gv, eN int32
	var cB, gw, eO, gx int32
	var gy, gz, aS, eP, eQ, bu, bv, eR, eS, gA, gB, aT, eT, bw, cC, eU int64
	var gC, gD, aU, eV, eW, bx, by, eX, eY, gE, gF, aV, eZ, bz, cD, e0 int64
	_, _ = fB, f3
	e1 = m.G0
	u = e1 - 592
	m.G0 = u
	if l0 == 0 {
		goto i
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e2 == 0 {
		goto a
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	if e3 == 0 {
		goto a
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	if e4 == 0 {
		goto a
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+3))))
	if e5 == 0 {
		goto a
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	if e6 == 0 {
		goto a
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+5))))
	if e7 == 0 {
		goto a
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+6))))
	if e8 == 0 {
		goto a
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+7))))
	if e9 == 0 {
		goto a
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
	if fa == 0 {
		goto a
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l0+9))))
	if fb == 0 {
		goto a
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l0+10))))
	if fc == 0 {
		goto a
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+11))))
	if fd == 0 {
		goto a
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if fe == 0 {
		goto a
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	if ff == 0 {
		goto a
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	if fg == 0 {
		goto a
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	if fh == 0 {
		goto a
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if fi == 0 {
		goto a
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	if fj == 0 {
		goto a
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	if fk == 0 {
		goto a
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	if fl == 0 {
		goto a
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if fm == 0 {
		goto a
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
	if fn == 0 {
		goto a
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(l0+22))))
	if fo == 0 {
		goto a
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l0+23))))
	if fp == 0 {
		goto a
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+24))))
	if fq == 0 {
		goto a
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l0+25))))
	if fr == 0 {
		goto a
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(l0+26))))
	if fs == 0 {
		goto a
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l0+27))))
	if ft == 0 {
		goto a
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l0+28))))
	if fu == 0 {
		goto a
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+29))))
	if fv == 0 {
		goto a
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+30))))
	if fw == 0 {
		goto a
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l0+31))))
	if fx == 0 {
		goto a
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(l0+32))))
	if fy != 0 {
		goto i
	}
a:
	fz = 0
	cE = *(*int32)(unsafe.Add(a, _consts[33]))
	if cE == fz {
		goto i
	}
	if cE == 20203648 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = l0
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 20203648
	bA = 16
	fA = m.G0
	bB = fA - bA
	m.G0 = bB
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = u
	fB = Fn2264(m, u+bA, 64, 17052651, u)
	a = m.M
	m.G0 = bB + bA
	if l1 == 0 {
		goto f
	}
	cF = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if cF != 0 {
		goto F
	}
	fC = 1
	*(*uint8)(unsafe.Add(a, _consts[34])) = uint8(fC)
F:
	if cF^1 == 0 {
		goto f
	}
	aW = u + 80
	fD = m.G0
	x = fD - 160
	m.G0 = x
	if aW == 0 {
		goto n
	}
	if l1 == 0 {
		goto n
	}
	d = u + 590
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(fE)
	if uint32(d) <= uint32(aW) {
		B = aW
		goto d
	}
	cG = x + -1
	aa = l1
	y = l2
	b = aW
G:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aX == 0 {
		B = b
		goto d
	}
	cH = aa + 1
	bC = aX & 255
	if bC == 37 {
		goto H
	}
	if uint32((aX+-32)&255) < 95 {
		goto I
	}
	if 13 < uint32(bC) {
		bD = b
		goto o
	}
	if int32(1)<<(uint(bC)%32)&9728 == 0 {
		bD = b
		goto o
	}
I:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aX)
	bD = b + 1
o:
	dF = cH
	dG = y
	bc = bD
J:
	if uint32(bc) < uint32(d) {
		aa = dF
		y = dG
		b = bc
		goto G
	}
	B = bc
d:
	f0 = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(f0)
n:
	m.G0 = x + 160
	f1 = 0
	*(*uint8)(unsafe.Add(a, _consts[34])) = uint8(f1)
	dH = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if dH != 0 {
		goto K
	}
	f2 = 1
	*(*uint8)(unsafe.Add(a, _consts[34])) = uint8(f2)
K:
	if dH^1 == 0 {
		goto f
	}
	f3 = 0
	dI = *(*int32)(unsafe.Add(a, _consts[35]))
	dJ = *(*int32)(unsafe.Add(a, _consts[36]))
	if dJ != 0 {
		goto L
	}
	b6 = 989
M:
	m.T0[b6].(func(*base.Module, int32, int32))(m, u+16, dI)
	a = m.M
	m.T0[b6].(func(*base.Module, int32, int32))(m, u+80, dI)
	a = m.M
N:
	gx = 0
	*(*uint8)(unsafe.Add(a, _consts[34])) = uint8(gx)
f:
	m.G0 = u + 592
	return
i:
	if l1 == 0 {
		goto f
	}
	dK = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if dK != 0 {
		goto O
	}
	f4 = 1
	*(*uint8)(unsafe.Add(a, _consts[34])) = uint8(f4)
O:
	if dK^1 == 0 {
		goto f
	}
	bd = u + 80
	f5 = m.G0
	z = f5 - 160
	m.G0 = z
	if bd == 0 {
		goto p
	}
	if l1 == 0 {
		goto p
	}
	e = u + 590
	f6 = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(f6)
	if uint32(e) <= uint32(bd) {
		C = bd
		goto e
	}
	dL = z + -1
	aw = l1
	A = l2
	c = bd
P:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if be == 0 {
		C = c
		goto e
	}
	dM = aw + 1
	b7 = be & 255
	if b7 == 37 {
		goto Q
	}
	if uint32((be+-32)&255) < 95 {
		goto R
	}
	if 13 < uint32(b7) {
		b8 = c
		goto q
	}
	if int32(1)<<(uint(b7)%32)&9728 == 0 {
		b8 = c
		goto q
	}
R:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(be)
	b8 = c + 1
q:
	eK = dM
	eL = A
	bt = b8
S:
	if uint32(bt) < uint32(e) {
		aw = eK
		A = eL
		c = bt
		goto P
	}
	C = bt
e:
	gt = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(gt)
p:
	m.G0 = z + 160
	gu = 0
	*(*uint8)(unsafe.Add(a, _consts[34])) = uint8(gu)
	eM = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if eM != 0 {
		goto T
	}
	gv = 1
	*(*uint8)(unsafe.Add(a, _consts[34])) = uint8(gv)
T:
	if eM^1 == 0 {
		goto f
	}
	eN = *(*int32)(unsafe.Add(a, _consts[36]))
	if eN != 0 {
		goto U
	}
	cB = 989
V:
	gw = 0
	eO = *(*int32)(unsafe.Add(a, _consts[35]))
	if l0 == gw {
		goto W
	}
	m.T0[cB].(func(*base.Module, int32, int32))(m, l0, eO)
	a = m.M
W:
	m.T0[cB].(func(*base.Module, int32, int32))(m, u+80, eO)
	a = m.M
	goto N
H:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if aY == 0 {
		B = b
		goto d
	}
	cI = aa + 2
	switch aY + -32 {
	case 0, 11:
		goto X
	default:
		aZ = cI
		D = 0
		ab = aY
	}
Y:
	if ab == 45 {
		goto Z
	}
	a0 = aZ
	bE = ab
aa:
	if bE != 48 {
		a1 = a0
		a2 = bE
		v = 32
		goto ab
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if cL == 0 {
		B = b
		goto d
	}
	a1 = a0 + 1
	a2 = cL
	v = 48
ab:
	if uint32((a2+-49)&255) <= 8 {
		goto ac
	}
	L = a1
	q = 0
	ad = a2
ad:
	cQ = ad + -76
	switch (cQ<<7 | int32(uint32(cQ&254)>>1)) & 255 {
	case 0, 20, 23:
		goto ae
	default:
		ae = 100
		a4 = L
		U = ad
	case 16:
		goto af
	}
j:
	V = U & 255
	if V != 115 {
		goto ag
	}
	bH = y + 4
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if bI != 0 {
		goto ah
	}
	f = b
	k = q
	h = b
	o = v
	r = bH
b:
	av = f - h
	if uint32(av) < uint32(k) {
		goto ai
	}
	b5 = f
r:
	dF = a4
	dG = r
	bc = b5
	goto J
X:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if cJ == 0 {
		B = b
		goto d
	}
	aZ = aa + 3
	D = aY
	ab = cJ
	goto Y
Z:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if cK == 0 {
		B = b
		goto d
	}
	a0 = aZ + 1
	bE = cK
	goto aa
ac:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if cM == 0 {
		B = b
		goto d
	}
	bF = cM
	a3 = a1 + 1
	ac = (a2 + -48) & 255
aj:
	cN = (bF + -48) & 255
	if !(uint32(cN) <= 9) {
		L = a3
		q = ac
		ad = bF
		goto ad
	}
	if uint32(ac) < 4194303 {
		goto ak
	}
	cO = ac
al:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if cP != 0 {
		bF = cP
		a3 = a3 + 1
		ac = cO
		goto aj
	}
	B = b
	goto d
ak:
	cO = ac*10 + cN
	goto al
af:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bG == 0 {
		B = b
		goto d
	}
	cS = L + 1
	if bG == 108 {
		goto am
	}
	ae = ad
	a4 = cS
	U = bG
	goto j
ae:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cR == 0 {
		B = b
		goto d
	}
	ae = ad
	a4 = L + 1
	U = cR
	goto j
am:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if cT == 0 {
		B = b
		goto d
	}
	ae = 76
	a4 = L + 2
	U = cT
	goto j
ag:
	switch V + -100 {
	case 0, 5:
		goto an
	default:
	case 12:
		goto ao
	case 17, 20:
		goto ap
	}
	if uint32((U+-32)&255) <= 94 {
		goto aq
	}
	bP = b
s:
	f = bP
	k = q
	h = b
	o = v
	r = y
	goto b
ah:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if cU == 0 {
		f = b
		k = q
		h = b
		o = v
		r = bH
		goto b
	}
	a5 = 0
	cV = cU
ar:
	cW = b + a5
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(cV)
	cX = 1
	cY = a5 + cX
	if uint32(d) <= uint32(cW+cX) {
		goto as
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bI+1+a5))))
	if cZ&255 != 0 {
		a5 = cY
		cV = cZ
		goto ar
	}
as:
	f = b + cY
	k = q
	h = b
	o = v
	r = bH
	goto b
t:
	fU = 48
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(fU)
	f = bX + 1
	k = do
	h = dp
	o = dq
	r = dr
	goto b
u:
	an = 0
	bR = 1
	bw = eT
at:
	cC = 10
	eU = base.I64_div_u_s(bw, cC)
	fO = base.I32_wrap_i64(bw-eU*cC) | 48
	*(*uint8)(unsafe.Add(a, uint32(x+an))) = uint8(fO)
	ao = an + 1
	if uint64(bw) < uint64(cC) {
		goto au
	}
	if uint32(an) < 159 {
		an = ao
		bR = bR + 1
		bw = eU
		goto at
	}
au:
	dj = an + 0
	if 158 < uint32(dj) {
		f = b
		k = q
		h = b
		o = v
		r = O
		goto b
	}
	if bQ == 0 {
		ap = b
		goto av
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bQ)
	ap = b + 1
av:
	if uint32(d) <= uint32(ap) {
		f = ap
		k = q
		h = b
		o = v
		r = O
		goto b
	}
	if ao&3 == 0 {
		bV = ap
		dl = ao
		goto aw
	}
	dk = 0
	aq = ap
	bS = dk
ax:
	if uint32(d) <= uint32(aq) {
		bT = aq
		goto ay
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(cG+ao+bS))))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(fP)
	bT = aq + 1
ay:
	bU = bS + -1
	if dk-bR&3 != bU {
		aq = bT
		bS = bU
		goto ax
	}
	bV = bT
	dl = ao + bU
aw:
	if uint32(dj) < 3 {
		f = bV
		k = q
		h = b
		o = v
		r = O
		goto b
	}
	ar = bV
	P = dl + -4
az:
	if uint32(d) <= uint32(ar) {
		as = ar
		goto aA
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(x+P+3))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(fQ)
	as = ar + 1
aA:
	if uint32(d) <= uint32(as) {
		at = as
		goto aB
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(x+P+2))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(fR)
	at = as + 1
aB:
	if uint32(d) <= uint32(at) {
		au = at
		goto aC
	}
	dm = 1
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(x+P+dm))))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(fS)
	au = at + dm
aC:
	if uint32(d) <= uint32(au) {
		bW = au
		goto aD
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(x+P))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(fT)
	bW = au + 1
aD:
	dn = 4
	if dn < P+dn {
		ar = bW
		P = P + -4
		goto az
	}
	f = bW
	k = q
	h = b
	o = v
	r = O
	goto b
an:
	dg = ae + -76
	switch (dg<<7 | int32(uint32(dg&254)>>1)) & 255 {
	case 0:
		goto aE
	default:
	}
	gB = int64(*(*int32)(unsafe.Add(a, uint32(y))))
	O = y + 4
	aT = gB
aF:
	if -1 < aT {
		goto aG
	}
	bQ = 45
	eT = 0 - aT
	goto u
k:
	if a6 != 0 {
		F = a6
		G = v
		goto v
	}
	switch V + -112 {
	case 0, 8:
		goto aH
	default:
		F = 0
		G = v
	}
v:
	if aS != 0 {
		goto aI
	}
	if D == 0 {
		af = j
		goto w
	}
	if uint32(d) <= uint32(j) {
		af = j
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(D)
	af = j + 1
w:
	if uint32(d) <= uint32(af) {
		f = af
		k = F
		h = j
		o = G
		r = E
		goto b
	}
	bX = af
	do = F
	dp = j
	dq = G
	dr = E
	goto t
ao:
	fF = *(*int32)(unsafe.Add(a, uint32(y)))
	fG = 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(fG)
	c2 = b + 1
	if uint32(d) <= uint32(c2) {
		c3 = c2
		goto aJ
	}
	fH = 120
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(fH)
	c3 = b + 2
aJ:
	c4 = q + -2
	if uint32(q) < uint32(c4) {
		goto aK
	}
	c5 = c4
aL:
	a6 = c5
	j = c3
	E = y + 4
	aS = base.I64_extend_i32_u(fF)
	goto k
ap:
	c0 = ae + -76
	switch (c0<<7 | int32(uint32(c0&254)>>1)) & 255 {
	case 0:
		goto aM
	default:
	}
	gz = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	a6 = q
	j = b
	E = y + 4
	aS = gz
	goto k
aM:
	c1 = (y + 7) & -8
	gy = *(*int64)(unsafe.Add(a, uint32(c1)))
	a6 = q
	j = b
	E = c1 + 8
	aS = gy
	goto k
aK:
	c5 = 0
	goto aL
aH:
	if uint64(aS+-281474976710656) < 18446462603027808256 {
		goto aN
	}
	c6 = 12
aO:
	if V == 112 {
		goto aP
	}
	c7 = 2
aQ:
	if ab == 45 {
		goto aR
	}
	c8 = 48
aS:
	F = c7
	G = c8
	goto v
aN:
	c6 = 8
	goto aO
aP:
	c7 = c6
	goto aQ
aR:
	c8 = v
	goto aS
aI:
	eP = 16
	if V == 112 {
		goto aT
	}
	eQ = 10
aU:
	if V == 120 {
		goto aV
	}
	bu = eQ
aW:
	ag = 0
	bJ = 1
	bv = aS
aX:
	eR = base.I64_div_u_s(bv, bu)
	eS = bv - eR*bu
	c9 = base.I32_wrap_i64(eS)
	if uint64(eS) < 10 {
		goto aY
	}
	da = c9 + 55
aZ:
	*(*uint8)(unsafe.Add(a, uint32(x+ag))) = uint8(da)
	ah = ag + 1
	if uint64(bv) < uint64(bu) {
		goto a0
	}
	if uint32(ag) < 159 {
		ag = ah
		bJ = bJ + 1
		bv = eR
		goto aX
	}
a0:
	db = ag + 0
	if 158 < uint32(db) {
		f = j
		k = F
		h = j
		o = G
		r = E
		goto b
	}
	if D == 0 {
		W = j
		goto x
	}
	if uint32(d) <= uint32(j) {
		W = j
		goto x
	}
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(D)
	W = j + 1
x:
	if uint32(d) <= uint32(W) {
		f = W
		k = F
		h = j
		o = G
		r = E
		goto b
	}
	if ah&3 == 0 {
		bN = W
		dd = ah
		goto a1
	}
	dc = 0
	ai = W
	bK = dc
a2:
	if uint32(d) <= uint32(ai) {
		bL = ai
		goto a3
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(cG+ah+bK))))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(fI)
	bL = ai + 1
a3:
	bM = bK + -1
	if dc-bJ&3 != bM {
		ai = bL
		bK = bM
		goto a2
	}
	bN = bL
	dd = ah + bM
a1:
	if uint32(db) < 3 {
		f = bN
		k = F
		h = j
		o = G
		r = E
		goto b
	}
	aj = bN
	N = dd + -4
a4:
	if uint32(d) <= uint32(aj) {
		ak = aj
		goto a5
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(x+N+3))))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(fJ)
	ak = aj + 1
a5:
	if uint32(d) <= uint32(ak) {
		al = ak
		goto a6
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(x+N+2))))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(fK)
	al = ak + 1
a6:
	if uint32(d) <= uint32(al) {
		am = al
		goto a7
	}
	de = 1
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(x+N+de))))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(fL)
	am = al + de
a7:
	if uint32(d) <= uint32(am) {
		bO = am
		goto a8
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(x+N))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(fM)
	bO = am + 1
a8:
	df = 4
	if df < N+df {
		aj = bO
		N = N + -4
		goto a4
	}
	f = bO
	k = F
	h = j
	o = G
	r = E
	goto b
aT:
	eQ = eP
	goto aU
aV:
	bu = eP
	goto aW
aY:
	da = c9 | 48
	goto aZ
aE:
	dh = (y + 7) & -8
	gA = *(*int64)(unsafe.Add(a, uint32(dh)))
	O = dh + 8
	aT = gA
	goto aF
aG:
	if aT != 0 {
		bQ = D
		eT = aT
		goto u
	}
	if D == 0 {
		a7 = b
		goto a9
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(D)
	a7 = b + 1
a9:
	if uint32(a7) < uint32(d) {
		bX = a7
		do = q
		dp = b
		dq = v
		dr = O
		goto t
	}
	f = a7
	k = q
	h = b
	o = v
	r = O
	goto b
aq:
	fN = 37
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(fN)
	di = b + 1
	if uint32(d) <= uint32(di) {
		bP = di
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(U)
	bP = b + 2
	goto s
ai:
	bY = k - av
	if uint32(d) <= uint32(f) {
		a8 = f
		goto ba
	}
	ds = -1
	dt = f ^ ds + d
	du = bY + ds
	if uint32(dt) < uint32(du) {
		goto bb
	}
	dv = du
bc:
	bZ = dv + 1
	if bZ == 0 {
		goto bd
	}
	base.MemoryFill(m, f, o, bZ)
bd:
	a8 = f + bZ
ba:
	if ab == 45 {
		goto g
	}
	if uint32(d) < uint32(a8) {
		goto g
	}
	if uint32(d) <= uint32(h+k) {
		goto g
	}
	if f == h {
		goto g
	}
	dw = av & 3
	if 4294967292 < uint32(h-f) {
		b1 = 1
		goto be
	}
	dx = 0
	dy = -4
	dz = h + dy
	a9 = dx
bf:
	ba = dz + k + a9
	dA = 3
	bb = dz + av + a9
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(bb+dA))))
	*(*uint8)(unsafe.Add(a, uint32(ba+dA))) = uint8(fV)
	dB = 2
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(bb+dB))))
	*(*uint8)(unsafe.Add(a, uint32(ba+dB))) = uint8(fW)
	dC = 1
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(bb+dC))))
	*(*uint8)(unsafe.Add(a, uint32(ba+dC))) = uint8(fX)
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(fY)
	b0 = a9 + -4
	if dx-av&dy != b0 {
		a9 = b0
		goto bf
	}
	if dw == 0 {
		goto bg
	}
	b1 = 1 - b0
be:
	b2 = f - b1
	b3 = h + (k - b1)
	dD = dw
bh:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(fZ)
	b4 = -1
	dE = dD + b4
	if dE != 0 {
		b2 = b2 + b4
		b3 = b3 + b4
		dD = dE
		goto bh
	}
bg:
	if bY == 0 {
		goto g
	}
	base.MemoryFill(m, h, o, bY)
	b5 = a8
	goto r
bb:
	dv = dt
	goto bc
g:
	b5 = a8
	goto r
L:
	b6 = dJ
	goto M
Q:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if bf == 0 {
		C = c
		goto e
	}
	dN = aw + 2
	switch bf + -32 {
	case 0, 11:
		goto bi
	default:
		bg = dN
		H = 0
		ax = bf
	}
bj:
	if ax == 45 {
		goto bk
	}
	bh = bg
	b9 = ax
bl:
	if b9 != 48 {
		bi = bh
		bj = b9
		w = 32
		goto bm
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if dQ == 0 {
		C = c
		goto e
	}
	bi = bh + 1
	bj = dQ
	w = 48
bm:
	if uint32((bj+-49)&255) <= 8 {
		goto bn
	}
	Q = bi
	s = 0
	az = bj
bo:
	dV = az + -76
	switch (dV<<7 | int32(uint32(dV&254)>>1)) & 255 {
	case 0, 20, 23:
		goto bp
	default:
		aA = 100
		bl = Q
		X = az
	case 16:
		goto bq
	}
l:
	Y = X & 255
	if Y != 115 {
		goto br
	}
	cc = A + 4
	cd = *(*int32)(unsafe.Add(a, uint32(A)))
	if cd != 0 {
		goto bs
	}
	g = c
	n = s
	i = c
	p = w
	t = cc
c:
	aR = g - i
	if uint32(aR) < uint32(n) {
		goto bt
	}
	cA = g
y:
	eK = bl
	eL = t
	bt = cA
	goto S
bi:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if dO == 0 {
		C = c
		goto e
	}
	bg = aw + 3
	H = bf
	ax = dO
	goto bj
bk:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if dP == 0 {
		C = c
		goto e
	}
	bh = bg + 1
	b9 = dP
	goto bl
bn:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if dR == 0 {
		C = c
		goto e
	}
	ca = dR
	bk = bi + 1
	ay = (bj + -48) & 255
bu:
	dS = (ca + -48) & 255
	if !(uint32(dS) <= 9) {
		Q = bk
		s = ay
		az = ca
		goto bo
	}
	if uint32(ay) < 4194303 {
		goto bv
	}
	dT = ay
bw:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if dU != 0 {
		ca = dU
		bk = bk + 1
		ay = dT
		goto bu
	}
	C = c
	goto e
bv:
	dT = ay*10 + dS
	goto bw
bq:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cb == 0 {
		C = c
		goto e
	}
	dX = Q + 1
	if cb == 108 {
		goto bx
	}
	aA = az
	bl = dX
	X = cb
	goto l
bp:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dW == 0 {
		C = c
		goto e
	}
	aA = az
	bl = Q + 1
	X = dW
	goto l
bx:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if dY == 0 {
		C = c
		goto e
	}
	aA = 76
	bl = Q + 2
	X = dY
	goto l
br:
	switch Y + -100 {
	case 0, 5:
		goto by
	default:
	case 12:
		goto bz
	case 17, 20:
		goto bA
	}
	if uint32((X+-32)&255) <= 94 {
		goto bB
	}
	ck = c
z:
	g = ck
	n = s
	i = c
	p = w
	t = A
	goto c
bs:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if dZ == 0 {
		g = c
		n = s
		i = c
		p = w
		t = cc
		goto c
	}
	bm = 0
	d0 = dZ
bC:
	d1 = c + bm
	*(*uint8)(unsafe.Add(a, uint32(d1))) = uint8(d0)
	d2 = 1
	d3 = bm + d2
	if uint32(e) <= uint32(d1+d2) {
		goto bD
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(cd+1+bm))))
	if d4&255 != 0 {
		bm = d3
		d0 = d4
		goto bC
	}
bD:
	g = c + d3
	n = s
	i = c
	p = w
	t = cc
	goto c
A:
	gm = 48
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(gm)
	g = cs + 1
	n = et
	i = eu
	p = ev
	t = ew
	goto c
B:
	aJ = 0
	cm = 1
	bz = eZ
bE:
	cD = 10
	e0 = base.I64_div_u_s(bz, cD)
	gg = base.I32_wrap_i64(bz-e0*cD) | 48
	*(*uint8)(unsafe.Add(a, uint32(z+aJ))) = uint8(gg)
	aK = aJ + 1
	if uint64(bz) < uint64(cD) {
		goto bF
	}
	if uint32(aJ) < 159 {
		aJ = aK
		cm = cm + 1
		bz = e0
		goto bE
	}
bF:
	eo = aJ + 0
	if 158 < uint32(eo) {
		g = c
		n = s
		i = c
		p = w
		t = S
		goto c
	}
	if cl == 0 {
		aL = c
		goto bG
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cl)
	aL = c + 1
bG:
	if uint32(e) <= uint32(aL) {
		g = aL
		n = s
		i = c
		p = w
		t = S
		goto c
	}
	if aK&3 == 0 {
		cq = aL
		eq = aK
		goto bH
	}
	ep = 0
	aM = aL
	cn = ep
bI:
	if uint32(e) <= uint32(aM) {
		co = aM
		goto bJ
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(dL+aK+cn))))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(gh)
	co = aM + 1
bJ:
	cp = cn + -1
	if ep-cm&3 != cp {
		aM = co
		cn = cp
		goto bI
	}
	cq = co
	eq = aK + cp
bH:
	if uint32(eo) < 3 {
		g = cq
		n = s
		i = c
		p = w
		t = S
		goto c
	}
	aN = cq
	T = eq + -4
bK:
	if uint32(e) <= uint32(aN) {
		aO = aN
		goto bL
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(z+T+3))))
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(gi)
	aO = aN + 1
bL:
	if uint32(e) <= uint32(aO) {
		aP = aO
		goto bM
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(z+T+2))))
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(gj)
	aP = aO + 1
bM:
	if uint32(e) <= uint32(aP) {
		aQ = aP
		goto bN
	}
	er = 1
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(z+T+er))))
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(gk)
	aQ = aP + er
bN:
	if uint32(e) <= uint32(aQ) {
		cr = aQ
		goto bO
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(z+T))))
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(gl)
	cr = aQ + 1
bO:
	es = 4
	if es < T+es {
		aN = cr
		T = T + -4
		goto bK
	}
	g = cr
	n = s
	i = c
	p = w
	t = S
	goto c
by:
	el = aA + -76
	switch (el<<7 | int32(uint32(el&254)>>1)) & 255 {
	case 0:
		goto bP
	default:
	}
	gF = int64(*(*int32)(unsafe.Add(a, uint32(A))))
	S = A + 4
	aV = gF
bQ:
	if -1 < aV {
		goto bR
	}
	cl = 45
	eZ = 0 - aV
	goto B
m:
	if bn != 0 {
		J = bn
		K = w
		goto C
	}
	switch Y + -112 {
	case 0, 8:
		goto bS
	default:
		J = 0
		K = w
	}
C:
	if aU != 0 {
		goto bT
	}
	if H == 0 {
		aB = l
		goto D
	}
	if uint32(e) <= uint32(l) {
		aB = l
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(H)
	aB = l + 1
D:
	if uint32(e) <= uint32(aB) {
		g = aB
		n = J
		i = l
		p = K
		t = I
		goto c
	}
	cs = aB
	et = J
	eu = l
	ev = K
	ew = I
	goto A
bz:
	f7 = *(*int32)(unsafe.Add(a, uint32(A)))
	f8 = 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f8)
	d7 = c + 1
	if uint32(e) <= uint32(d7) {
		d8 = d7
		goto bU
	}
	f9 = 120
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(f9)
	d8 = c + 2
bU:
	d9 = s + -2
	if uint32(s) < uint32(d9) {
		goto bV
	}
	ea = d9
bW:
	bn = ea
	l = d8
	I = A + 4
	aU = base.I64_extend_i32_u(f7)
	goto m
bA:
	d5 = aA + -76
	switch (d5<<7 | int32(uint32(d5&254)>>1)) & 255 {
	case 0:
		goto bX
	default:
	}
	gD = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	bn = s
	l = c
	I = A + 4
	aU = gD
	goto m
bX:
	d6 = (A + 7) & -8
	gC = *(*int64)(unsafe.Add(a, uint32(d6)))
	bn = s
	l = c
	I = d6 + 8
	aU = gC
	goto m
bV:
	ea = 0
	goto bW
bS:
	if uint64(aU+-281474976710656) < 18446462603027808256 {
		goto bY
	}
	eb = 12
bZ:
	if Y == 112 {
		goto b0
	}
	ec = 2
b1:
	if ax == 45 {
		goto b2
	}
	ed = 48
b3:
	J = ec
	K = ed
	goto C
bY:
	eb = 8
	goto bZ
b0:
	ec = eb
	goto b1
b2:
	ed = w
	goto b3
bT:
	eV = 16
	if Y == 112 {
		goto b4
	}
	eW = 10
b5:
	if Y == 120 {
		goto b6
	}
	bx = eW
b7:
	aC = 0
	ce = 1
	by = aU
b8:
	eX = base.I64_div_u_s(by, bx)
	eY = by - eX*bx
	ee = base.I32_wrap_i64(eY)
	if uint64(eY) < 10 {
		goto b9
	}
	ef = ee + 55
ca:
	*(*uint8)(unsafe.Add(a, uint32(z+aC))) = uint8(ef)
	aD = aC + 1
	if uint64(by) < uint64(bx) {
		goto cb
	}
	if uint32(aC) < 159 {
		aC = aD
		ce = ce + 1
		by = eX
		goto b8
	}
cb:
	eg = aC + 0
	if 158 < uint32(eg) {
		g = l
		n = J
		i = l
		p = K
		t = I
		goto c
	}
	if H == 0 {
		Z = l
		goto E
	}
	if uint32(e) <= uint32(l) {
		Z = l
		goto E
	}
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(H)
	Z = l + 1
E:
	if uint32(e) <= uint32(Z) {
		g = Z
		n = J
		i = l
		p = K
		t = I
		goto c
	}
	if aD&3 == 0 {
		ci = Z
		ei = aD
		goto cc
	}
	eh = 0
	aE = Z
	cf = eh
cd:
	if uint32(e) <= uint32(aE) {
		cg = aE
		goto ce
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(dL+aD+cf))))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(ga)
	cg = aE + 1
ce:
	ch = cf + -1
	if eh-ce&3 != ch {
		aE = cg
		cf = ch
		goto cd
	}
	ci = cg
	ei = aD + ch
cc:
	if uint32(eg) < 3 {
		g = ci
		n = J
		i = l
		p = K
		t = I
		goto c
	}
	aF = ci
	R = ei + -4
cf:
	if uint32(e) <= uint32(aF) {
		aG = aF
		goto cg
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(z+R+3))))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(gb)
	aG = aF + 1
cg:
	if uint32(e) <= uint32(aG) {
		aH = aG
		goto ch
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(z+R+2))))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(gc)
	aH = aG + 1
ch:
	if uint32(e) <= uint32(aH) {
		aI = aH
		goto ci
	}
	ej = 1
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(z+R+ej))))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(gd)
	aI = aH + ej
ci:
	if uint32(e) <= uint32(aI) {
		cj = aI
		goto cj
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(z+R))))
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(ge)
	cj = aI + 1
cj:
	ek = 4
	if ek < R+ek {
		aF = cj
		R = R + -4
		goto cf
	}
	g = cj
	n = J
	i = l
	p = K
	t = I
	goto c
b4:
	eW = eV
	goto b5
b6:
	bx = eV
	goto b7
b9:
	ef = ee | 48
	goto ca
bP:
	em = (A + 7) & -8
	gE = *(*int64)(unsafe.Add(a, uint32(em)))
	S = em + 8
	aV = gE
	goto bQ
bR:
	if aV != 0 {
		cl = H
		eZ = aV
		goto B
	}
	if H == 0 {
		bo = c
		goto ck
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(H)
	bo = c + 1
ck:
	if uint32(bo) < uint32(e) {
		cs = bo
		et = s
		eu = c
		ev = w
		ew = S
		goto A
	}
	g = bo
	n = s
	i = c
	p = w
	t = S
	goto c
bB:
	gf = 37
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(gf)
	en = c + 1
	if uint32(e) <= uint32(en) {
		ck = en
		goto z
	}
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(X)
	ck = c + 2
	goto z
bt:
	ct = n - aR
	if uint32(e) <= uint32(g) {
		bp = g
		goto cl
	}
	ex = -1
	ey = g ^ ex + e
	ez = ct + ex
	if uint32(ey) < uint32(ez) {
		goto cm
	}
	eA = ez
cn:
	cu = eA + 1
	if cu == 0 {
		goto co
	}
	base.MemoryFill(m, g, p, cu)
co:
	bp = g + cu
cl:
	if ax == 45 {
		goto h
	}
	if uint32(e) < uint32(bp) {
		goto h
	}
	if uint32(e) <= uint32(i+n) {
		goto h
	}
	if g == i {
		goto h
	}
	eB = aR & 3
	if 4294967292 < uint32(i-g) {
		cw = 1
		goto cp
	}
	eC = 0
	eD = -4
	eE = i + eD
	bq = eC
cq:
	br = eE + n + bq
	eF = 3
	bs = eE + aR + bq
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bs+eF))))
	*(*uint8)(unsafe.Add(a, uint32(br+eF))) = uint8(gn)
	eG = 2
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(bs+eG))))
	*(*uint8)(unsafe.Add(a, uint32(br+eG))) = uint8(gp)
	eH = 1
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bs+eH))))
	*(*uint8)(unsafe.Add(a, uint32(br+eH))) = uint8(gq)
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(gr)
	cv = bq + -4
	if eC-aR&eD != cv {
		bq = cv
		goto cq
	}
	if eB == 0 {
		goto cr
	}
	cw = 1 - cv
cp:
	cx = g - cw
	cy = i + (n - cw)
	eI = eB
cs:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(gs)
	cz = -1
	eJ = eI + cz
	if eJ != 0 {
		cx = cx + cz
		cy = cy + cz
		eI = eJ
		goto cs
	}
cr:
	if ct == 0 {
		goto h
	}
	base.MemoryFill(m, i, p, ct)
	cA = bp
	goto y
cm:
	eA = ey
	goto cn
h:
	cA = bp
	goto y
U:
	cB = eN
	goto V
}
func Fn2274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, au, e, av, J, K, L, s, aw, ax, N, O, b, P, Q, t int32
	var ay, az, R, S, u, T, aA, aB, h, v, U, V, W, X, Y, i int32
	var w, f, Z, x, aC, aa, ab, j, aD, aE, aF, aG, aH, ac, y, aI int32
	var z, c, ad, aJ, A, ae, af, k, ag, B, ah, ai, aj, C, ak, al int32
	var aK, am, aL, an, ao, aM, aN, aO, ap, aP int32
	var aq, aQ, D, aR, l, n, ar, aS, E, aT, aU, F, aV, o, p, as int64
	var aW, G, aX, aY, H, aZ, q, r, at, a0, I, a1, a2, a3, g int64
	_ = aK
	d = *(*int32)(unsafe.Add(a, uint32(l1+456)))
	au = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	e = l0 + 10
	av = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	J = au * av
	if J == 0 {
		b = d
		goto b
	}
	aq = base.I64_extend_i32_u(J)
	K = d + 96
	if uint32(K) < 20199488 {
		goto e
	}
	if 20203648 <= uint32(K) {
		goto e
	}
	L = d + 112
	aQ = *(*int64)(unsafe.Add(a, uint32(L)))
	D = aQ - aq
	*(*int64)(unsafe.Add(a, uint32(L))) = D
	s = d + 104
	aR = *(*int64)(unsafe.Add(a, uint32(s)))
	l = aR
j:
	if D <= l {
		goto k
	}
	n = *(*int64)(unsafe.Add(a, uint32(s)))
	aw = base.B2i32(n == l)
	if n == l {
		goto l
	}
	ar = n
m:
	*(*int64)(unsafe.Add(a, uint32(s))) = ar
	if aw == 0 {
		l = n
		goto j
	}
k:
	ax = *(*int32)(unsafe.Add(a, uint32(l1+456)))
	b = ax
b:
	P = b + 8
	if uint32(P) < 20199488 {
		goto f
	}
	if 20203648 <= uint32(P) {
		goto f
	}
	Q = b + 24
	aU = *(*int64)(unsafe.Add(a, uint32(Q)))
	F = aU + -1
	*(*int64)(unsafe.Add(a, uint32(Q))) = F
	t = b + 16
	aV = *(*int64)(unsafe.Add(a, uint32(t)))
	o = aV
n:
	if F <= o {
		goto o
	}
	p = *(*int64)(unsafe.Add(a, uint32(t)))
	ay = base.B2i32(p == o)
	if p == o {
		goto p
	}
	as = p
q:
	*(*int64)(unsafe.Add(a, uint32(t))) = as
	if ay == 0 {
		o = p
		goto n
	}
o:
	az = *(*int32)(unsafe.Add(a, uint32(l1+456)))
	u = az
g:
	T = 73
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
	if aA&4 != 0 {
		i = T
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	h = aB + 3
	v = int32(uint32(h) >> 2)
	if 19 < uint32(h) {
		goto r
	}
	U = 1
	if 7 < uint32(h) {
		goto s
	}
	V = U
t:
	i = V
c:
	w = (l0 + -1) & -4194304
	f = u + 2384 + i*24
	if uint32(f) < 20199488 {
		goto h
	}
	if 20203648 <= uint32(f) {
		goto h
	}
	Z = f + 16
	aY = *(*int64)(unsafe.Add(a, uint32(Z)))
	H = aY + -1
	*(*int64)(unsafe.Add(a, uint32(Z))) = H
	x = f + 8
	aZ = *(*int64)(unsafe.Add(a, uint32(x)))
	q = aZ
u:
	if H <= q {
		goto d
	}
	r = *(*int64)(unsafe.Add(a, uint32(x)))
	aC = base.B2i32(r == q)
	if r == q {
		goto v
	}
	at = r
w:
	*(*int64)(unsafe.Add(a, uint32(x))) = at
	if aC == 0 {
		q = r
		goto u
	}
d:
	if l0 != 0 {
		goto x
	}
	j = 0
y:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(w+20))))
	if aD != 1 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[37]))
	if aE != 0 {
		goto z
	}
	Fn2216(m, 20205564)
	a = m.M
z:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[38]))
	if aG == aF {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = 15
	y = aH << (uint(ac) % 32)
	aI = base.I32_div_s(l0-j+-124, int32(60))
	z = j + aI<<(uint(ac)%32)
	c = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if 32767 < uint32(c+-1) {
		k = 0
		goto A
	}
	ad = 0
	aJ = base.I32_rem_u_s(z, c)
	A = c - aJ
	if uint32(y) < uint32(A+c) {
		goto B
	}
	ae = A
C:
	if uint32(c) <= uint32(A) {
		goto D
	}
	af = ae
E:
	k = af
A:
	if uint32(c) < 4 {
		B = k
		goto i
	}
	if 64 < uint32(c) {
		goto F
	}
	B = k + c*3
i:
	ah = (B + 15) & -16
	if y == ah {
		goto a
	}
	ai = z + ah
	if ai == 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if aj != 0 {
		goto G
	}
	C = -4096
H:
	if aj != 0 {
		goto I
	}
	ak = 4096
J:
	al = C&(z+y) - (ai+ak+-1)&C
	if al < 1 {
		goto a
	}
	aK = 0
	a2 = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, _consts[40])) = a2 + base.I64_extend_i32_u(al)
	a3 = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, _consts[41])) = a3 + 1
a:
	am = l0 + 27
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = g
	an = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+48)) = uint16(an)
	*(*int64)(unsafe.Add(a, uint32(e))) = g
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = g
	ao = l0 + 8
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	aN = aM & 253
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 1
	aO = Fn2306(m, l0, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(w+78))) = uint8(an)
	ap = j + 88
	aP = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aP + -1
	return aO
e:
	N = d + 112
	aS = *(*int64)(unsafe.Add(a, uint32(N)))
	E = aS - aq
	*(*int64)(unsafe.Add(a, uint32(N))) = E
	O = d + 104
	aT = *(*int64)(unsafe.Add(a, uint32(O)))
	if E <= aT {
		b = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(O))) = E
	b = d
	goto b
l:
	ar = D
	goto m
f:
	R = b + 24
	aW = *(*int64)(unsafe.Add(a, uint32(R)))
	G = aW + -1
	*(*int64)(unsafe.Add(a, uint32(R))) = G
	S = b + 16
	aX = *(*int64)(unsafe.Add(a, uint32(S)))
	if G <= aX {
		u = b
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(S))) = G
	u = b
	goto g
p:
	as = F
	goto q
r:
	if 32771 < uint32(h) {
		i = T
		goto c
	}
	if uint32(h) < 68 {
		goto K
	}
	W = v
L:
	X = W + -1
	Y = base.I32_clz(X)
	i = int32(uint32(X)>>(uint(29-Y)%32))&3 - Y<<2 + 121
	goto c
s:
	V = (v + U) & 14
	goto t
K:
	W = (v + 3) & 60
	goto L
h:
	aa = f + 16
	a0 = *(*int64)(unsafe.Add(a, uint32(aa)))
	I = a0 + -1
	*(*int64)(unsafe.Add(a, uint32(aa))) = I
	ab = f + 8
	a1 = *(*int64)(unsafe.Add(a, uint32(ab)))
	if I <= a1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(ab))) = I
	goto d
v:
	at = H
	goto w
x:
	j = w
	goto y
B:
	ae = ad
	goto C
D:
	af = ad
	goto E
F:
	if uint32(c) < 513 {
		goto M
	}
	ag = 0
N:
	B = k + ag
	goto i
M:
	ag = c
	goto N
G:
	C = -65536
	goto H
I:
	ak = 65536
	goto J
}
func Fn2416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn4147(m, 16960771, 604)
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
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn4147(m, 16960771, 604)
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
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn4147(m, 16960771, 604)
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
	b0 = Fn2162(m, l3, 20252432, 4)
	a = m.M
	switch b0 + 1 {
	case 0:
		b = j
		goto a
	default:
	case 2:
		goto Q
	}
	aT = Fn555(m, l3)
	a = m.M
	if aT == 0 {
		b = j
		goto a
	}
	c = aT
	w = l2
	x = l1
v:
	aU = Fn2162(m, w, x, 5)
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
	Fn2144(m, c)
	a = m.M
w:
	aX = 0
	if aU < aX {
		b = aX
		goto a
	}
	aY = 20252432
	aZ = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < aZ {
		i = aY
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = aZ + 1
	i = aY
b:
	cp = 0
	L = *(*int32)(unsafe.Add(a, _consts[16]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[42])))
	if N == cp {
		goto S
	}
	cq = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[42]))) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[43]))) = cr + -1
	Fn2197(m, N)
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
	X = Fn507(m, l1)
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
	Fn2144(m, k)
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
	Fn2144(m, c)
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
	Fn2144(m, v)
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
	Fn2144(m, u)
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
	Fn2144(m, d)
	a = m.M
	b = y
	goto a
z:
	u = 0
	v = a0
	goto h
c:
	bn = Fn1648(m, K)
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
	an = Fn507(m, l2)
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
	Fn2144(m, l)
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
	aD = Fn507(m, l3)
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
	Fn2144(m, n)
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
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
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
	a1 = Fn524(m, x, w, 4)
	a = m.M
	if a1 != 20199428 {
		d = a1
		goto ae
	}
	b2 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[44]))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, _consts[44])) = a3
	if a3 != 0 {
		goto C
	}
	Fn2144(m, 20199428)
	a = m.M
C:
	a4 = 4
	b3 = *(*int32)(unsafe.Add(a, uint32(w+a4)))
	a5 = 12
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+a5)))
	b5 = *(*int32)(unsafe.Add(a, uint32(x+a4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+a5)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 17022560
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b4
	b7 = *(*int32)(unsafe.Add(a, _consts[6]))
	b8 = Fn4103(m, b7, 17045799, q)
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
	a6 = Fn524(m, d, 20252448, 4)
	a = m.M
	if a6 != 20199428 {
		h = a6
		goto af
	}
	ca = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[44]))
	if 1073741823 < a7 {
		goto D
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, _consts[44])) = a8
	if a8 != 0 {
		goto D
	}
	Fn2144(m, 20199428)
	a = m.M
D:
	cb = *(*int32)(unsafe.Add(a, _consts[45]))
	a9 = 12
	cc = *(*int32)(unsafe.Add(a, uint32(cb+a9)))
	cd = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+a9)))
	*(*int32)(unsafe.Add(a, uint32(r))) = 17022560
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cc
	cf = *(*int32)(unsafe.Add(a, _consts[6]))
	cg = Fn4103(m, cf, 17045799, r)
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
	ba = Fn524(m, h, c, 116)
	a = m.M
	if ba != 20199428 {
		p = ba
		goto ag
	}
	ci = 0
	bb = *(*int32)(unsafe.Add(a, _consts[44]))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, _consts[44])) = bc
	if bc != 0 {
		goto E
	}
	Fn2144(m, 20199428)
	a = m.M
E:
	bd = 4
	cj = *(*int32)(unsafe.Add(a, uint32(c+bd)))
	be = 12
	ck = *(*int32)(unsafe.Add(a, uint32(cj+be)))
	cl = *(*int32)(unsafe.Add(a, uint32(h+bd)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+be)))
	*(*int32)(unsafe.Add(a, uint32(s))) = 17003599
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ck
	cn = *(*int32)(unsafe.Add(a, _consts[6]))
	co = Fn4103(m, cn, 17045799, s)
	a = m.M
	p = ci
ag:
	m.G0 = s + 16
	if p == 0 {
		u = h
		v = a0
		goto h
	}
	J = Fn531(m, p, 20252448)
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
	Fn2144(m, p)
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
	Fn2144(m, h)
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
	Fn2144(m, c)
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
	Fn2144(m, d)
	a = m.M
	i = J
	goto b
S:
	bo = Fn2147(m, l0)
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
	Fn2144(m, i)
	a = m.M
	b = U
	goto a
}
func Fn2712(m *base.Module, l0 int32, l1 int32) int32 {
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
	if af == 20217284 {
		goto y
	}
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ag
	ah = 0
	ai = Fn2635(m, l0, 20294716, f+12, ag)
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
	bp = Fn862(m, g, l0)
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
	Fn2144(m, v)
	a = m.M
	k = q
i:
	I = 0
	if k == I {
		b = I
		goto a
	}
	d = Fn570(m, k)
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
	Fn2144(m, k)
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
	Fn2144(m, d)
	a = m.M
q:
	au = 0
	bD = *(*int32)(unsafe.Add(a, _consts[6]))
	bE = Fn4103(m, bD, 16781694, au)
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
	Fn2144(m, c)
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
	bC = Fn2746(m, l0)
	a = m.M
	k = bC
	goto i
z:
	bq = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bt = Fn850(m, o, g, F, F, F)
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
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	if g == G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	bw = Fn4108(m, o, al, 16878702, e+16)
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
	Fn2144(m, p)
	a = m.M
r:
	H = 0
	ao = *(*int32)(unsafe.Add(a, _consts[11]))
	if g == H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = g
	bz = Fn4133(m, o, ao, 16797469, e+48)
	a = m.M
	l = H
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	bx = Fn4108(m, o, al, 16878656, e)
	a = m.M
	l = G
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = r
	bA = Fn4133(m, o, ao, 16797426, e+32)
	a = m.M
	l = H
	goto c
A:
	if af == 20217284 {
		b = d
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	if av != 0 {
		goto I
	}
	w = 20217688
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
	bF = Fn2740(m, av)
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
	z = 17040444
k:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	Q = 0
	bS = *(*int32)(unsafe.Add(a, _consts[6]))
	bT = Fn4103(m, bS, z, f)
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
	Fn2144(m, d)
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
	x = 20217688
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
	aD = 17040481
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
	bM = Fn2740(m, az)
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
	if y == 20217688 {
		goto l
	}
	z = 17040481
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
	Fn2144(m, b)
	a = m.M
	j = R
	goto b
Z:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if bV&2 == 0 {
		goto s
	}
	bW = Fn4217(m, b)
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
	b0 = *(*int32)(unsafe.Add(a, _consts[16]))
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
	if aU == 20217284 {
		goto aa
	}
	U = 1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = U
	aV = 20294716
	b5 = Fn2629(m, aU, aV, h+12)
	a = m.M
	b6 = Fn2629(m, 20217284, aV, h+8)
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
	Fn2144(m, s)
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
	Fn2144(m, A)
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
	if a8 == 20217284 {
		goto af
	}
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Z
	a9 = 20294716
	ch = Fn2629(m, a8, a9, i+12)
	a = m.M
	ci = Fn2629(m, 20217284, a9, i+8)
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
	Fn2144(m, t)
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
	Fn2144(m, C)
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
	cd = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(cd+a5&4095<<2)+uint32(_consts[46]))) = cc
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
	if B != 20217688 {
		goto d
	}
	goto m
al:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if cs&2 != 0 {
		goto am
	}
	Fn2618(m, l0)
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
	cp = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(cp+bj&4095<<2)+uint32(_consts[46]))) = co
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
	if D != 20217688 {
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
	Fn2144(m, c)
	a = m.M
	j = E
	goto b
}
func Fn2935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aS, y, q, aT, z, W, A, k, X, e, f, aU, aV, B, aW, aX int32
	var C, Y, D, Z, E, r, aa, ab, F, ac, s, G, ad, ae, H, af int32
	var ag, I, ah, ai, J, aj, aY, t, l, u, aZ, a0, v, ak, al, am int32
	var a1, a2, an, ao, K, L, N, O, n, j, P, o, Q, R, ap, S int32
	var a3, aq, ar, as, a4, a5, p, at, a6, au, w, av, aw, ax, g, ay int32
	var a7, d, T, az, aA, a8, a9, aB, aC, b, aD, ba, aE, aF, aG, x int32
	var aH, aI, aJ, aK, U, aL, bb, aM, bc, bd, aN, aO, h, aP, aQ, V int32
	var be, i, bf, bg, bh, aR, bi, c int32
	_ = bi
	aS = m.G0
	y = aS - 32
	m.G0 = y
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	W = l1 + 16
	A = aT + q
n:
	k = 0
	X = 1
	e = Fn4244(m, W, q, l2, k, 20223356, X, X, k, k, y)
	a = m.M
	if e == k {
		c = k
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+87))))
	if aV&16 != 0 {
		goto o
	}
	V = f
p:
	be = m.G0
	i = be - 16
	m.G0 = i
	bf = *(*int32)(unsafe.Add(a, _consts[6]))
	if V != 20198636 {
		goto q
	}
	aR = 16920033
r:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17048390
	*(*int32)(unsafe.Add(a, uint32(i))) = 16923617
	bi = Fn4103(m, bf, 16847981, i)
	a = m.M
	m.G0 = i + 16
	c = 0
a:
	m.G0 = y + 32
	return c
c:
	ap = 0
	S = 20198636
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*int32)(unsafe.Add(a, uint32(a3+56)))
	if aq == ap {
		g = S
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	if ar == 1 {
		g = S
		goto d
	}
	as = ar & -2
	a4 = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if a4 == 20184656 {
		goto s
	}
	Fn4147(m, 16961025, 405)
	a = m.M
	p = 0
t:
	if p != 0 {
		goto u
	}
	at = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	au = a6 + 88
	w = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at
	if w == at {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto e
	}
	Fn2144(m, w)
	a = m.M
e:
	g = S
d:
	ay = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[16]))
	d = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[47])))
	T = *(*int32)(unsafe.Add(a, uint32(d+84)))
	az = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if T&4 == ay {
		aC = az
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+444)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	aB = a8 + a9
	aC = az + aB<<2 + (aB+3)&-4 + 4
v:
	b = Fn4221(m, aC, (int32(uint32(T)>>14)&1+base.B2i32(T&24 != ay))<<3)
	a = m.M
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = d
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aD + 1
w:
	Fn2197(m, b)
	a = m.M
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d+84))))
	if ba&4 == 0 {
		goto g
	}
	Fn1893(m, b, d)
	a = m.M
g:
	if b == 0 {
		h = ap
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aE + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = n
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aF + 1
y:
	*(*uint8)(unsafe.Add(a, uint32(b+26))) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(b+25))) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b+24))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = o
	if j == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aG + 1
h:
	x = 0
	aH = *(*int32)(unsafe.Add(a, _consts[16]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+3836)))
	aJ = aI + 4
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	U = b + -8
	*(*int32)(unsafe.Add(a, uint32(aK))) = U
	aL = b + -4
	bb = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK | bb&3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = x
	*(*int32)(unsafe.Add(a, uint32(b+16))) = j
	aM = aH + 3824
	bc = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bc + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = aI
	*(*int32)(unsafe.Add(a, uint32(aJ))) = U
	bd = Fn2170(m, b, 16966638, g)
	a = m.M
	if bd <= -1 {
		goto z
	}
	h = b
b:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		c = h
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		c = h
		goto a
	}
	Fn2144(m, g)
	a = m.M
	c = h
	goto a
f:
	O = 0
	n = K
	j = 20221412
	P = O
	o = N
	Q = O
	R = base.B2i32(L != O)
	goto c
i:
	K = an
	L = ao
	N = 20198636
	goto f
o:
	C = 0
	Y = A + -1
	if Y == C {
		an = f
		ao = C
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if D != 0 {
		goto A
	}
	E = Y
	r = 20198636
B:
	aa = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aa != 0 {
		goto C
	}
	s = 0
	G = E
D:
	ad = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ad == 0 {
		ag = G
		I = 0
		goto j
	}
	ae = 0
	H = Fn2163(m, ad)
	a = m.M
	if H < ae {
		c = ae
		goto a
	}
	af = G + -1
	if af != 0 {
		ag = af
		I = H
		goto j
	}
	t = 20221412
	l = H
	u = 0
k:
	if s == 0 {
		goto l
	}
	if l == 0 {
		goto l
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, a0, 17016869)
	a = m.M
	c = aZ
	goto a
E:
	B = *(*int32)(unsafe.Add(a, uint32(z)))
	aW = *(*int32)(unsafe.Add(a, uint32(B+4)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+87))))
	if aX&16 == 0 {
		V = B
		goto p
	}
	an = B
	ao = 0
	goto i
m:
	z = l1 + 16
	if z == 0 {
		goto F
	}
	if q == 1 {
		goto E
	}
F:
	W = z
	A = q
	goto n
A:
	Z = A + -2
	if Z == 0 {
		K = f
		L = C
		N = D
		goto f
	}
	E = Z
	r = D
	goto B
C:
	ab = 0
	F = Fn2163(m, aa)
	a = m.M
	if F < ab {
		c = ab
		goto a
	}
	ac = E + -1
	if ac == 0 {
		K = f
		L = F
		N = r
		goto f
	}
	s = F
	G = ac
	goto D
j:
	ah = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if ah != 0 {
		goto G
	}
	aj = 0
H:
	aY = *(*int32)(unsafe.Add(a, uint32(e+20)))
	t = aY
	l = I
	u = aj
	goto k
G:
	ai = 0
	J = Fn2163(m, ah)
	a = m.M
	if J < ai {
		c = ai
		goto a
	}
	if 2 <= uint32(ag) {
		aj = J
		goto H
	}
	t = 20221412
	l = I
	u = J
	goto k
l:
	v = 0
	ak = base.B2i32(l != v)
	al = base.B2i32(s != v)
	am = base.B2i32(u != v)
	if l|s == v {
		n = f
		j = t
		P = am
		o = r
		Q = ak
		R = al
		goto c
	}
	if u == 0 {
		n = f
		j = t
		P = am
		o = r
		Q = ak
		R = al
		goto c
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, a2, 17016245)
	a = m.M
	c = a1
	goto a
u:
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ax + 1
I:
	g = p
	goto d
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(as+52)))
	p = a5
	goto t
z:
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aN {
		h = x
		goto b
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	if aO != 0 {
		h = x
		goto b
	}
	Fn2144(m, b)
	a = m.M
	h = x
	goto b
q:
	bg = *(*int32)(unsafe.Add(a, uint32(V+4)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	aR = bh
	goto r
}
func Fn3006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	af = ae*24 + 20302276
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
	bi = Fn2996(m, l0, b, 127)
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
	q = Fn3042(m, b, 127)
	a = m.M
	if q != 0 {
		goto G
	}
	h = 0
	goto f
m:
	af = ae<<5 + 20301252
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
func Fn3058(m *base.Module, l0 int32, l1 int32) int32 {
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
		k = 20275416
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
	am = f<<5 + 20301252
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
	aZ = Fn4137(m)
	a = m.M
	d = aZ
d:
	if d != 0 {
		goto v
	}
	return 0
r:
	am = f*24 + 20302276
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
	a6 = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, a6, 16786321)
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
	c = Fn2372(m, t+l*2)
	a = m.M
	if c == 0 {
		a0 = Fn4137(m)
		a = m.M
		d = a0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20225472
	as = *(*int32)(unsafe.Add(a, _consts[48]))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = as + 1
B:
	Fn2197(m, c)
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
	b = 20275416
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
	bn = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, bn, 16786371)
	a = m.M
	b = bm
	goto a
Y:
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, bv, 16786321)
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
		bo = Fn4137(m)
		a = m.M
		b = bo
		goto a
	}
	e = Fn2372(m, y+o*(l1+1))
	a = m.M
	if e == 0 {
		bp = Fn4137(m)
		a = m.M
		b = bp
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20225472
	aI = *(*int32)(unsafe.Add(a, _consts[48]))
	if 1073741823 < aI {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = aI + 1
Z:
	Fn2197(m, e)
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
func Fn3158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, f, B, bY, ar, S, C, bZ, as, D, E, b0, at, au, h, F int32
	var av, aw, ax, ay, T, G, az, aA, aB, aC, aD, aE, H, aF, U, V int32
	var W, aG, aH, aI, aJ, aK, aL, I, X, aM, aN, g, b1, aO, b2, aP int32
	var q, b3, b4, aQ, b5, aR, aS, Y, aT, aU, r, aV, s, aW, aX, aY int32
	var aZ, Z, aa, t, a0, a1, a2, a3, a4, a5, a6, ab, a7, a8, a9, ac int32
	var ba, bb, k, ad, b6, J, b7, b8, b9, bc, ca, bd, ae, be, bf, bg int32
	var cb, bh, bi, u, l, K, bj, af, L, bk, bl, bm, bn, bo, bp, N int32
	var bq, ag, br, ah, bs, bt, bu, bv, bw, bx, by, O, b, ai, cc, bz int32
	var cd, bA, bB, n, ce, cf, bC, bD, cg, bE, bF, bG, bH, bI, aj, ak int32
	var al, bJ, am, bK, ch, v, bL, bM, w, ci, x, bN, bO, y, cj, z int32
	var bP, bQ, bR, A, ck, bS, i, c, d, cl, P, an, cm, bT, bU, bV int32
	var ao, ap, Q, o, p, R, bW, cn, bX, aq, e int32
	j = -1
	if l1 < l3 {
		e = j
		goto a
	}
	if 1 < l3 {
		goto n
	}
	if l3 != 1 {
		e = j
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if l4 != 1 {
		goto o
	}
	if 15 < l1 {
		goto p
	}
	if uint32(l0+l1) <= uint32(l0) {
		e = j
		goto a
	}
	B = 0
q:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0+B))))
	if bY != f {
		goto r
	}
	return B
a:
	return e
p:
	bK = 0
	if l0&3 == bK {
		goto g
	}
	if l1 == 0 {
		goto g
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ch != f&255 {
		goto s
	}
	o = l0
	p = l1
c:
	R = o
	bW = p
t:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cn != f&255 {
		goto u
	}
	aq = R
v:
	if aq == 0 {
		e = j
		goto a
	}
	return aq - l0
n:
	if l4 == 2 {
		goto w
	}
	if l1 < 2500 {
		goto h
	}
	if uint32(l3) < 6 {
		goto h
	}
	if base.B2i32(uint32(l1) < 30000)&base.B2i32(uint32(l3) < 100) == 0 {
		goto x
	}
h:
	h = l3 + -1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2+h))))
	av = 0
	if l3 == 2 {
		W = av
		aG = av
		aH = h
		goto y
	}
	aw = -2
	ax = 0
	ay = F & 255
	T = l3 + aw
	G = ax
	az = ax
	aA = h
z:
	aB = l2 + G
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if aC == ay {
		goto A
	}
	aD = aA
B:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aB+1))))
	if aE == ay {
		goto C
	}
	H = aD
D:
	aF = 1
	U = int32(int64(aF<<(uint(aE)%32)) | int64(int32(int64(aF<<(uint(aC)%32))|int64(az))))
	V = G + 2
	if h&aw != V {
		T = T + -2
		G = V
		az = U
		aA = H
		goto z
	}
	if h&1 == 0 {
		aK = U
		aL = H
		goto E
	}
	W = V
	aG = U
	aH = H
y:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l2+W))))
	if aI == F&255 {
		goto F
	}
	aJ = aH
G:
	aK = int32(int64(int32(1)<<(uint(aI)%32)) | int64(aG))
	aL = aJ
E:
	I = l1 - l3
	if 0 <= I {
		goto H
	}
	return -1
o:
	if l1 < 16 {
		goto I
	}
	S = 0
	if l1 == S {
		D = S
		goto e
	}
	C = l1
J:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-1+C))))
	if bZ == f&255 {
		goto K
	}
	as = C + -1
	if as == 0 {
		D = S
		goto e
	}
	C = as
	goto J
r:
	ar = B + 1
	if l1 != ar {
		B = ar
		goto q
	}
	e = j
	goto a
I:
	if uint32(l0+l1) <= uint32(l0) {
		e = j
		goto a
	}
	E = l1 + -1
L:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+E))))
	if b0 == f {
		goto M
	}
	at = -1
	au = E + at
	if uint32(l0+au+1) <= uint32(l0) {
		e = at
		goto a
	}
	E = au
	goto L
N:
	if D == 0 {
		e = j
		goto a
	}
	return D - l0
e:
	goto N
K:
	D = l0 + C + -1
	goto e
M:
	return E
x:
	bg = 2
	if uint32(int32(uint32(l1)>>(uint(bg)%32))) <= uint32(int32(uint32(l3)>>(uint(bg)%32))*3) {
		goto O
	}
	cb = Fn3224(m, l0, l1, l2, l3)
	a = m.M
	return cb
w:
	aU = 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	aV = aU << (uint(r) % 32)
	s = l3 + -1
	if s&aU != 0 {
		goto P
	}
	aZ = s
	Z = s
	aa = aV
Q:
	if l3 == 2 {
		a9 = Z
		ac = aa
		goto R
	}
	t = aZ
	a0 = Z
	a1 = aa
S:
	a2 = t + -2
	a3 = l2 + t
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if a4 == r {
		goto T
	}
	a5 = a0
U:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+-1))))
	if a6 == r {
		goto V
	}
	ab = a5
W:
	a7 = 1
	a8 = int32(int64(a7<<(uint(a6)%32)) | int64(int32(int64(a7<<(uint(a4)%32))|int64(a1))))
	if 2 < t {
		t = a2
		a0 = ab
		a1 = a8
		goto S
	}
	a9 = ab
	ac = a8
R:
	ba = l1 - l3
	if 0 <= ba {
		goto X
	}
	return -1
A:
	aD = T
	goto B
C:
	H = h + (G ^ -2)
	goto D
F:
	aJ = h + (W ^ -1)
	goto G
H:
	X = l0 + h
	aM = int32(int64(aK) | int64(int32(1)<<(uint(F)%32)))
	aN = l3 + -1
	g = 0
Y:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(X+g))))
	if b1 == F&255 {
		goto Z
	}
	aO = g + 1
	if I < aO {
		Y = g
		goto i
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(X+aO))))
	if int32(uint32(aM)>>(uint(b2)%32))&1 != 0 {
		goto aa
	}
	aP = l3
ab:
	Y = aP + g
i:
	aT = Y + 1
	if aT <= I {
		g = aT
		goto Y
	}
	e = -1
	goto a
Z:
	q = 0
ac:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g+q))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+q))))
	if b3 == b4 {
		goto ad
	}
	if aN != q {
		goto ae
	}
	return g
aa:
	aP = 0
	goto ab
af:
	return g
ad:
	aS = q + 1
	if aN != aS {
		q = aS
		goto ac
	}
	goto af
ae:
	aQ = g + 1
	if I < aQ {
		goto ag
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(X+aQ))))
	if int32(uint32(aM)>>(uint(b5)%32))&1 == 0 {
		aR = l3
		goto ah
	}
ag:
	aR = aL
ah:
	Y = aR + g
	goto i
P:
	aW = l3 + -2
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l2+s))))
	if aX == r {
		goto ai
	}
	aY = s
aj:
	aZ = aW
	Z = aY
	aa = int32(int64(int32(1)<<(uint(aX)%32)) | int64(aV))
	goto Q
ai:
	aY = aW
	goto aj
T:
	a5 = t + -1
	goto U
V:
	ab = a2
	goto W
X:
	bb = -1
	k = ba
ak:
	ad = l0 + k
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if b6 != r {
		goto al
	}
	J = l3
am:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bb+k+J))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+bb+J))))
	if b7 == b8 {
		goto an
	}
	if k == 0 {
		goto ao
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+-1))))
	if int32(uint32(ac)>>(uint(b9)%32))&1 == 0 {
		ae = l3
		goto j
	}
ao:
	ae = a9
j:
	be = -1
	bf = k - ae
	if 0 < bf {
		k = bf + be
		goto ak
	}
	e = be
	goto a
al:
	if k != 0 {
		goto ap
	}
	return -1
aq:
	return k
an:
	bc = J + -1
	if 1 < bc {
		J = bc
		goto am
	}
	goto aq
ap:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ad+-1))))
	if int32(uint32(ac)>>(uint(ca)%32))&1 != 0 {
		goto ar
	}
	bd = l3
as:
	ae = bd
	goto j
ar:
	bd = 0
	goto as
O:
	bh = 0
	bi = -2
	u = l1 - l3
	l = l3 + -1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2+l))))
	bj = K & 255
	af = l3 + bi
	L = bh
	bk = bh
	bl = l
at:
	bm = l2 + L
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if bn == bj {
		goto au
	}
	bo = bl
av:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bm+1))))
	if bp == bj {
		goto aw
	}
	N = bo
ax:
	bq = 1
	ag = int32(int64(bq<<(uint(bp)%32)) | int64(int32(int64(bq<<(uint(bn)%32))|int64(bk))))
	br = af + -2
	ah = L + 2
	if l&bi != ah {
		af = br
		L = ah
		bk = ag
		bl = N
		goto at
	}
	if l&1 == 0 {
		bu = ag
		bv = N
		goto ay
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ah))))
	if bs == K&255 {
		goto az
	}
	bt = N
aA:
	bu = int32(int64(int32(1)<<(uint(bs)%32)) | int64(ag))
	bv = bt
ay:
	if 0 <= u {
		goto aB
	}
	am = -1
k:
	e = am
	goto a
au:
	bo = af
	goto av
aw:
	N = l + (L ^ -2)
	goto ax
az:
	bt = br
	goto aA
aB:
	bw = int32(int64(bu) | int64(int32(1)<<(uint(K)%32)))
	bx = l3 + -1
	by = 0
	O = by
	b = by
aC:
	ai = l0 + l + b
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if cc == K&255 {
		goto aD
	}
	if u <= b {
		ak = O
		al = b
		goto l
	}
	bz = 1
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ai+bz))))
	if int32(uint32(bw)>>(uint(cd)%32))&bz != 0 {
		goto aE
	}
	bA = l3
aF:
	ak = O
	al = bA + b
l:
	bJ = al + 1
	if bJ <= u {
		O = ak
		b = bJ
		goto aC
	}
	am = -1
	goto k
aD:
	bB = l0 + b
	n = 0
aG:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(bB+n))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l2+n))))
	if ce == cf {
		goto aH
	}
	if bx == n {
		aj = b
		goto f
	}
	bC = O + n + 1
	if bC <= int32(uint32(l3)>>2) {
		goto aI
	}
	if 2000 < u-b {
		goto aJ
	}
aI:
	if u <= b {
		goto aK
	}
	bD = 1
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ai+bD))))
	if int32(uint32(bw)>>(uint(cg)%32))&bD == 0 {
		bE = l3
		goto aL
	}
aK:
	bE = bv
aL:
	ak = bC
	al = bE + b
	goto l
aE:
	bA = 0
	goto aF
f:
	am = aj
	goto k
aJ:
	bG = -1
	bH = Fn3224(m, bB, l1-b, l2, l3)
	a = m.M
	if bH == bG {
		goto aM
	}
	bI = bH + b
aN:
	aj = bI
	goto f
aH:
	bF = n + 1
	if bx != bF {
		n = bF
		goto aG
	}
	aj = b
	goto f
aM:
	bI = bG
	goto aN
d:
	aq = 0
	goto v
b:
	if i == 0 {
		goto d
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cl == f&255 {
		ap = c
		Q = d
		goto m
	}
	if uint32(d) < 4 {
		ap = c
		Q = d
		goto m
	}
	P = c
	an = d
aO:
	cm = *(*int32)(unsafe.Add(a, uint32(P)))
	bT = cm ^ f&255*16843009
	bU = -2139062144
	if (16843008-bT|bT)&bU != bU {
		o = P
		p = an
		goto c
	}
	bV = P + 4
	ao = an + -4
	if 3 < uint32(ao) {
		P = bV
		an = ao
		goto aO
	}
	ap = bV
	Q = ao
m:
	if Q == 0 {
		goto d
	}
	o = ap
	p = Q
	goto c
g:
	i = base.B2i32(l1 != bK)
	c = l0
	d = l1
	goto b
s:
	v = l1 + -1
	bL = 0
	bM = base.B2i32(v != bL)
	w = l0 + 1
	if w&3 == bL {
		i = bM
		c = w
		d = v
		goto b
	}
	if v == 0 {
		i = bM
		c = w
		d = v
		goto b
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ci == f&255 {
		o = w
		p = v
		goto c
	}
	x = l1 + -2
	bN = 0
	bO = base.B2i32(x != bN)
	y = l0 + 2
	if y&3 == bN {
		i = bO
		c = y
		d = x
		goto b
	}
	if x == 0 {
		i = bO
		c = y
		d = x
		goto b
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cj == f&255 {
		o = y
		p = x
		goto c
	}
	z = l1 + -3
	bP = 0
	bQ = base.B2i32(z != bP)
	bR = 3
	A = l0 + bR
	if A&bR == bP {
		i = bQ
		c = A
		d = z
		goto b
	}
	if z == 0 {
		i = bQ
		c = A
		d = z
		goto b
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ck == f&255 {
		o = A
		p = z
		goto c
	}
	bS = l1 + -4
	i = base.B2i32(bS != 0)
	c = l0 + 4
	d = bS
	goto b
u:
	bX = bW + -1
	if bX != 0 {
		R = R + 1
		bW = bX
		goto t
	}
	goto d
	goto d
}
func Fn3762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var s, bb, d, bc, bd, be, t, u, bf, bg, Y, Z, J, j, aa, ab int32
	var v, ac, ad, w, bh, bi, K, ae, af, ag, ah, ai, aj, L, ak, bj int32
	var al, bk, am, b, bl, x, N, bm, bn, bo, an, o, ao, e, y, ap int32
	var O, aq, bp, bq, k, ar, br, as, c, at, au, av, bs, bt, bu, bv int32
	var aw, bw, bx, z, A, by, bz, ax, ay, P, p, az, aA, aB, aC, aD int32
	var Q, aE, bA, aF, bB, f, aG, l, aH, aI, aJ, B, aK, C, D, bC int32
	var R, bD, aL, bE, aM, bF, S, aN, aO, T, U, aP, bG, aQ, aR, E int32
	var aS, F, V, aT, aU, bH, aV, aW, W, G, aX, g, aY, X, aZ, a0 int32
	var a1, bI, bJ, bK, bL, q, H, I, n, a2, a3, a4, bM, bN, bO, bP int32
	var h, r, a5, a6, a7, bQ, bR, bS, bT, a8, a9, ba, bU, bV, bW, bX int32
	var i int32
	_, _, _, _, _ = bt, bJ, bN, bR, bV
	s = 0
	bb = m.G0
	d = bb - 32
	m.G0 = d
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	if l8 != 0 {
		goto q
	}
	b = 20309452
g:
	if b == 0 {
		i = s
		goto b
	}
	bl = m.G0
	x = bl - 16
	m.G0 = x
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if N == 20193232 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(N+84)))
	if bm&536870912 != 0 {
		goto d
	}
	bn = Fn2627(m, N, 20193232)
	a = m.M
	if bn != 0 {
		goto d
	}
	Fn4147(m, 16960634, 2698)
	a = m.M
	c = 0
a:
	m.G0 = x + 16
	if c != 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		i = s
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		i = s
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[49]))
	if av == 0 {
		goto s
	}
	bs = *(*int32)(unsafe.Add(a, _consts[50]))
	bt = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, bs)
	a = m.M
s:
	bu = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+24)))
	m.T0[bv].(func(*base.Module, int32))(m, b)
	a = m.M
	i = s
b:
	m.G0 = d + 32
	return i
q:
	if -1 < l8 {
		goto t
	}
	Fn4147(m, 16960884, 40)
	a = m.M
h:
	am = 0
u:
	b = am
	goto g
i:
	aa = 0
	ab = l8
	v = aa
	ac = aa
v:
	ad = 1
	w = *(*int32)(unsafe.Add(a, uint32(l7+v)))
	if ac&ad != 0 {
		K = ad
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+85))))
	K = int32(uint32(bi&64) >> 6)
w:
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ae {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ae + 1
x:
	*(*int32)(unsafe.Add(a, uint32(j+v+16))) = w
	af = ab + -1
	if af != 0 {
		ab = af
		v = v + 4
		ac = K
		goto v
	}
	if K == 0 {
		am = j
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, _consts[16]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+3836)))
	ai = ah + 4
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	L = j + -8
	*(*int32)(unsafe.Add(a, uint32(aj))) = L
	ak = j + -4
	bj = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj | bj&3
	al = ag + 3824
	bk = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bk + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = ah
	*(*int32)(unsafe.Add(a, uint32(ai))) = L
	b = j
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = -1
	j = J
	goto i
t:
	if 20 < uint32(l8) {
		goto y
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[16]))
	t = be + l8<<3
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[51])))
	if u == bd {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[51]))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[52]))) = bg + -1
	Fn2197(m, u)
	a = m.M
	J = u
	goto j
z:
	Z = Fn4137(m)
	a = m.M
	if Z != 0 {
		j = Z
		goto i
	}
	goto h
k:
	Y = Fn4222(m, 20216096, l8)
	a = m.M
	if Y != 0 {
		J = Y
		goto j
	}
	goto h
y:
	if 536870907 < uint32(l8) {
		goto z
	}
	goto k
r:
	if l6 != 0 {
		goto A
	}
	aw = 0
	aW = l3
	W = aw
	G = aw
B:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l10
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l9
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	aX = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aX
	g = Fn1442(m, d)
	a = m.M
	if g == 0 {
		q = 0
		goto e
	}
	if l2 != 0 {
		goto C
	}
	aY = l1
D:
	X = Fn3729(m, bc, g, aY, aW, l4, G)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		q = X
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		q = X
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[49]))
	if a1 == 0 {
		goto E
	}
	bI = *(*int32)(unsafe.Add(a, _consts[50]))
	bJ = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, g, 1, bI)
	a = m.M
E:
	bK = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+24)))
	m.T0[bL].(func(*base.Module, int32))(m, g)
	a = m.M
	q = X
e:
	if G == 0 {
		h = q
		r = W
		goto c
	}
	H = q
	I = W
	n = G
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		h = H
		r = I
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		h = H
		r = I
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[49]))
	if a4 == 0 {
		goto G
	}
	bM = *(*int32)(unsafe.Add(a, _consts[50]))
	bN = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, n, 1, bM)
	a = m.M
G:
	bO = *(*int32)(unsafe.Add(a, uint32(n+4)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+24)))
	m.T0[bP].(func(*base.Module, int32))(m, n)
	a = m.M
	h = H
	r = I
c:
	Fn2365(m, r)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto l
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[49]))
	if a7 == 0 {
		goto H
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[50]))
	bR = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, bQ)
	a = m.M
H:
	bS = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+24)))
	m.T0[bT].(func(*base.Module, int32))(m, c)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a8 {
		i = h
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	if a9 != 0 {
		i = h
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, _consts[49]))
	if ba == 0 {
		goto I
	}
	bU = *(*int32)(unsafe.Add(a, _consts[50]))
	bV = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, bU)
	a = m.M
I:
	bW = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+24)))
	m.T0[bX].(func(*base.Module, int32))(m, b)
	a = m.M
	i = h
	goto b
d:
	bo = *(*int32)(unsafe.Add(a, _consts[53]))
	an = Fn1781(m, l1, 20277264, bo, x+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if o == 0 {
		goto J
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if ao < 1073741824 {
		goto K
	}
	e = o | 1
L:
	if an != -3 {
		goto M
	}
	c = 0
	goto a
N:
	O = e & -2
	aq = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if aq == 20198044 {
		goto O
	}
	bp = Fn2627(m, aq, 20198044)
	a = m.M
	if bp == 0 {
		k = O
		goto P
	}
O:
	bq = *(*int32)(unsafe.Add(a, uint32(O+8)))
	k = bq
P:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
Q:
	if e&1 != 0 {
		c = k
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	as = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		c = k
		goto a
	}
	Fn2144(m, e)
	a = m.M
	c = k
	goto a
m:
	y = Fn3776(m)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ap {
		c = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ap + 1
	c = y
	goto a
M:
	if e != 1 {
		goto N
	}
	goto m
J:
	if an != -3 {
		goto m
	}
	c = 0
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(o))) = ao + 1
	e = o
	goto L
A:
	if l6 != 0 {
		goto R
	}
	f = 20309452
f:
	if f == 0 {
		aG = 0
		h = aG
		r = aG
		goto c
	}
	l = Fn2362(m, (l6+l4)<<2)
	a = m.M
	if l != 0 {
		goto S
	}
	aH = 0
	H = aH
	I = aH
	n = f
	goto F
R:
	if !(-1 < l6) {
		Fn4147(m, 16960884, 40)
		a = m.M
		f = 0
		goto f
	}
	if 20 < uint32(l6) {
		goto T
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[16]))
	z = bx + l6<<3
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[51])))
	if A == bw {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[51]))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[52]))) = bz + -1
	Fn2197(m, A)
	a = m.M
	P = A
U:
	*(*int32)(unsafe.Add(a, uint32(P+12))) = -1
	p = P
V:
	az = l6 << 2
	if az == 0 {
		goto W
	}
	base.MemoryFill(m, p+16, int32(0), az)
W:
	aA = *(*int32)(unsafe.Add(a, _consts[16]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+3836)))
	aC = aB + 4
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	Q = p + -8
	*(*int32)(unsafe.Add(a, uint32(aD))) = Q
	aE = p + -4
	bA = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD | bA&3
	aF = aA + 3824
	bB = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bB + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB
	*(*int32)(unsafe.Add(a, uint32(aC))) = Q
	f = p
	goto f
o:
	f = 0
	goto f
X:
	ay = Fn4137(m)
	a = m.M
	if ay != 0 {
		p = ay
		goto V
	}
	goto o
n:
	ax = Fn4222(m, 20216096, l6)
	a = m.M
	if ax != 0 {
		P = ax
		goto U
	}
	goto o
T:
	if 536870907 < uint32(l6) {
		goto X
	}
	goto n
S:
	if l4 < 1 {
		goto p
	}
	aI = l4 & 3
	if uint32(l4) < 4 {
		aN = 0
		goto Y
	}
	aJ = 0
	B = aJ
	aK = aJ
Z:
	C = l + B
	D = l3 + B
	bC = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bC
	R = 4
	bD = *(*int32)(unsafe.Add(a, uint32(D+R)))
	*(*int32)(unsafe.Add(a, uint32(C+R))) = bD
	aL = 8
	bE = *(*int32)(unsafe.Add(a, uint32(D+aL)))
	*(*int32)(unsafe.Add(a, uint32(C+aL))) = bE
	aM = 12
	bF = *(*int32)(unsafe.Add(a, uint32(D+aM)))
	*(*int32)(unsafe.Add(a, uint32(C+aM))) = bF
	S = aK + R
	if l4&2147483644 != S {
		B = B + 16
		aK = S
		goto Z
	}
	if aI == 0 {
		goto p
	}
	aN = S
Y:
	aO = aN << 2
	T = l + aO
	U = l3 + aO
	aP = aI
aa:
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = bG
	aQ = 4
	aR = aP + -1
	if aR != 0 {
		T = T + aQ
		U = U + aQ
		aP = aR
		goto aa
	}
p:
	if l6 < 1 {
		goto ab
	}
	E = l5
	aS = l6
	F = 16
ac:
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aT {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aT + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(f+F))) = V
	aU = 4
	bH = *(*int32)(unsafe.Add(a, uint32(E+aU)))
	*(*int32)(unsafe.Add(a, uint32(l+l4<<2+F+-16))) = bH
	aV = aS + -1
	if aV != 0 {
		E = E + 8
		aS = aV
		F = F + aU
		goto ac
	}
ab:
	aW = l
	W = l
	G = f
	goto B
C:
	aY = l2
	goto D
}
func Fn3822(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, _consts[54]))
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
	*(*int32)(unsafe.Add(a, uint32(l))) = 16801820
	bZ = *(*int32)(unsafe.Add(a, _consts[6]))
	b0 = Fn4103(m, bZ, 16797031, l)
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
	b6 = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, b6, 16907759)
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
	Fn2144(m, ae)
	a = m.M
	f = ad
a:
	m.G0 = b + 64
	return f
D:
	cv = 0
	am = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	I = *(*int32)(unsafe.Add(a, _consts[55]))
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
	*(*int32)(unsafe.Add(a, uint32(o))) = 16801820
	cy = *(*int32)(unsafe.Add(a, _consts[6]))
	cz = Fn4103(m, cy, 16797031, o)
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
	Fn2144(m, L)
	a = m.M
n:
	if c != 0 {
		goto P
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cK = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, cK, cJ, l1)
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
	U = base.B2i32(A == 20217688)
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
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = 16801820
		*(*int32)(unsafe.Add(a, uint32(l)+20)) = 16902900
		b3 = *(*int32)(unsafe.Add(a, _consts[6]))
		b4 = Fn4103(m, b3, 16859100, l+16)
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
	Fn2144(m, i)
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
	ce = *(*int32)(unsafe.Add(a, _consts[6]))
	cf = Fn4103(m, ce, 16944285, D)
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
	Fn2144(m, h)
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
	Fn2144(m, g)
	a = m.M
t:
	cn = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, co, cn, l1)
	a = m.M
	f = 0
	goto a
F:
	if q == 0 {
		g = 20268832
		goto f
	}
	if !(uint32(q) < 2147483631) {
		b7 = 0
		b8 = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4116(m, b8, 16928966)
		a = m.M
		g = b7
		goto f
	}
	n = Fn2372(m, q+17)
	a = m.M
	if n == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20154224
	aV = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < aV {
		goto ar
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = aV + 1
ar:
	Fn2197(m, n)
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
	aW = Fn4137(m)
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
	Fn2144(m, ak)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	cq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cq
	bh = 17030149
	al = 0
	cr = m.G0
	d = cr - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bh
	G = Fn4648(m, bh, al)
	a = m.M
	if G < al {
		H = al
		goto i
	}
	if G != 0 {
		goto au
	}
	H = 20198636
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
		ct = Fn4649(m, d+8, d+4)
		a = m.M
		H = ct
		goto i
	}
	cu = Fn4650(m, d+8, d+4, 0, G)
	a = m.M
	H = cu
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[6]))
	c1 = Fn4103(m, c0, 16897213, b+32)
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
	aq = base.B2i32(I == 20217688)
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
		*(*int32)(unsafe.Add(a, uint32(o)+16)) = 16801820
		*(*int32)(unsafe.Add(a, uint32(o)+20)) = 16841824
		cC = *(*int32)(unsafe.Add(a, _consts[6]))
		cD = Fn4103(m, cC, 16859100, o+16)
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
	Fn2144(m, j)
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
	cM = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, cM, 16908232)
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
	bS = 17030149
	bT = 16
	bU = b + bT
	aD = 0
	cV = m.G0
	e = cV - bT
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bS
	O = Fn4648(m, bS, aD)
	a = m.M
	if O < aD {
		P = aD
		goto k
	}
	if O != 0 {
		goto aU
	}
	P = 20198636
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
	cT = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, cT, 16944782)
	a = m.M
	aC = cS
x:
	k = aC
	goto b
aX:
	cR = Fn3058(m, t, c)
	a = m.M
	k = cR
	goto b
aW:
	cQ = Fn3057(m, t, c)
	a = m.M
	k = cQ
	goto b
aV:
	switch c {
	case 0:
		aC = 20275416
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
	u = Fn3042(m, c, aB)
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
	bM = bL*24 + 20302276
a5:
	k = bM
	goto b
a4:
	bM = bL<<5 + 20301252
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
		cX = Fn4649(m, e+8, e+4)
		a = m.M
		P = cX
		goto k
	}
	cY = Fn4650(m, e+8, e+4, 0, O)
	a = m.M
	P = cY
	goto k
}
func Fn4500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	d = Fn1648(m, l4-I)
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
	at = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[56]))))
	y = at
p:
	n = int32(1) << (uint(y) % 32)
	P = Fn4501(m, f, l1, i, w, base.I32_extend8_s(y), l2)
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
	Fn2144(m, d)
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
	aF = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(ab)%32)))+uint32(_consts[56]))))
	q = aF + ab
u:
	ac = Fn4501(m, f, l1, i, w, base.I32_extend8_s(q), l2)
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
	aH = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[10]))
	aK = Fn4103(m, aJ, 17016708, h)
	a = m.M
	ae = f + q*76 + ad
	r = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[58])))
	if r == aI {
		b = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[58]))) = 0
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
	Fn2144(m, r)
	a = m.M
	b = D
	goto a
w:
	b = 0
	goto a
o:
	O = 4
	au = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(O)%32)))+uint32(_consts[56]))))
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(Z&255)+uint32(_consts[59]))))
	if A == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(A)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[60]))))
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
	aL = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[56]))))
	F = aL
C:
	G = int32(1) << (uint(F) % 32)
	ak = Fn4501(m, f, l1, i, w, base.I32_extend8_s(F), l2)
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
	aG = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[56]))))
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
	aM = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(aj)%32)))+uint32(_consts[56]))))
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
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f+l2)+uint32(_consts[61]))))
	aT = aR | aS
	*(*uint8)(unsafe.Add(a, uint32(am+16))) = uint8(aT)
	goto d
	goto d
}
func Fn4834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b8, P, x, b9, ca, au, av, n, aw, cb, cc, d, y, W, cd, ce int32
	var cf, ax, ay, az, Q, cg, u, aA, ch, X, ci, cj, ck, Y, aB, aC int32
	var cl, z, Z, aD, aE, R, cm, cn, co, aF, aG, cp, cq, aH, cr, j int32
	var cs, v, ct, cu, cv, cw, cx, cy, cz, cA, cB, aa, aI, aJ, cC, aK int32
	var cD, cE, cF, aL, cG, cH, cI, cJ, cK, cL, cM, aM, cN, cO, cP, cQ int32
	var cR, cS, aN, cT, cU, cV, cW, A, aO, cX, B, C, aP, aQ, cY, aR int32
	var aS, ab, cZ, c0, c1, c2, aT, ac, c3, f, c4, c5, c6, c7, D, c8 int32
	var aU, aV, aW, c9, da, db, aX, aY, ad, aZ, a0, dc, dd, de, ae, a1 int32
	var af, a2, df, dg, dh, di, c, dj, dk, dl, dm, dn, E, a3, do, F int32
	var G, a4, a5, dp, a6, a7, ag, dq, dr, ds, dt, du, dv, o, a8, dw int32
	var a9, ba, bb, dx, bc, dy, bd, dz, p, dA, be, dB, q, dC, bf, dD int32
	var r, dE, bg, bh, dF, bi, dG, bj, S, dH, b, dI, dJ, bk, H, bl int32
	var dK, I, bm, bn, ah, bo, bp, bq, ai, T, br, bs, aj, bt, bu, bv int32
	var e, dL, bw, bx, J, dM, dN, dO, ak, dP, dQ, dR, dS, by, bz, bA int32
	var dT, dU, dV, dW, al, K, dX, dY, bB, bC, k, i, bD, bE, bF, bG int32
	var bH, bI, am, bJ, dZ, s, t, d0, L, d1, d2, an, d3, bK, d4, bL int32
	var bM, ao, bN, ap, bO, bP, w, d5, l, bQ, d6, d7, bR, d8, aq, bS int32
	var bT, d9, bU, ea, ar, bV, bW, g, N, O, as, bX, bY, U, eb, ec int32
	var ed, bZ, b0, h, b1, b2, V int32
	var b3, b4, b5, b6, ee, at, b7 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = co, cw, cA, cG, cI, cN, cP, c1, c2, de, dh, di, dl, ds, dt, dN
	_, _, _ = dO, d3, ed
	b8 = m.G0
	P = b8 - 16
	m.G0 = P
	x = Fn3052(m, 16965734)
	a = m.M
	if x != 0 {
		goto R
	}
	n = 0
S:
	if n != 0 {
		goto T
	}
	V = 0
g:
	m.G0 = P + 16
	return V
T:
	aw = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if aw == 20198044 {
		goto o
	}
	cb = Fn2627(m, aw, 20198044)
	a = m.M
	if cb != 0 {
		goto o
	}
	Fn4147(m, 16960855, 833)
	a = m.M
	d = 0
U:
	y = Fn3052(m, 16966649)
	a = m.M
	if y != 0 {
		goto V
	}
	Q = -1
W:
	if Q < 0 {
		h = 0
		goto a
	}
	if Q != 0 {
		goto p
	}
	cg = m.G0
	u = cg - 16
	m.G0 = u
	aA = Fn3052(m, 16966649)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aA
	if aA != 0 {
		goto X
	}
	R = -1
h:
	m.G0 = u + 16
	if -1 < R {
		goto p
	}
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[3]))
	co = Fn12646(m, 17055936, 40, 1, cn)
	a = m.M
	h = cm
a:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		V = h
		goto g
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		V = h
		goto g
	}
	Fn2144(m, n)
	a = m.M
	V = h
	goto g
R:
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = Fn4359(m, b9, x)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto q
	}
	Fn2144(m, x)
	a = m.M
q:
	n = ca
	goto S
o:
	cc = *(*int32)(unsafe.Add(a, uint32(n+8)))
	d = cc
	goto U
V:
	W = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if W == 20193232 {
		goto i
	}
	cd = *(*int32)(unsafe.Add(a, uint32(W+84)))
	if cd&536870912 != 0 {
		goto i
	}
	ce = Fn2627(m, W, 20193232)
	a = m.M
	if ce != 0 {
		goto i
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	ax = -1
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = az
	if az != 0 {
		goto r
	}
	Fn2144(m, y)
	a = m.M
r:
	Q = ax
	goto W
i:
	cf = Fn1831(m, d, y)
	a = m.M
	ax = cf
	goto Y
p:
	aF = 16958650
	aG = Fn12685(m, aF)
	a = m.M
	if -1 < aG {
		goto Z
	}
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, cq, 16900328)
	a = m.M
	j = cp
aa:
	if j != 0 {
		goto ab
	}
	g = 0
d:
	if Q == 0 {
		goto ac
	}
	h = g
	goto a
X:
	ch = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn3054(m, ch, u+12)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if ci&32 != 0 {
		goto ad
	}
	if X == 20193232 {
		goto ae
	}
	cj = Fn2627(m, X, 20193232)
	a = m.M
	if cj == 0 {
		goto af
	}
ae:
	ck = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ck, 16792923)
	a = m.M
	z = -1
s:
	Z = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aD {
		R = z
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE
	if aE != 0 {
		R = z
		goto h
	}
	Fn2144(m, Z)
	a = m.M
	R = z
	goto h
ad:
	Y = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aB + 1
ag:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aC {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC + 1
ah:
	cl = Fn1792(m, d, Y, l1)
	a = m.M
	z = cl
	goto s
af:
	Fn4147(m, 16960634, 2799)
	a = m.M
	z = -1
	goto s
ab:
	cs = m.G0
	v = cs - 32
	m.G0 = v
	ct = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct+87))))
	if cu&16 != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = l1
	cv = *(*int32)(unsafe.Add(a, _consts[6]))
	cw = Fn4103(m, cv, 16974082, v)
	a = m.M
	aa = -1
t:
	m.G0 = v + 32
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto u
	}
	Fn2144(m, j)
	a = m.M
u:
	if aa != 0 {
		goto aj
	}
	if l2 == 0 {
		goto e
	}
	cC = Fn12640(m, l0)
	a = m.M
	if cC != 0 {
		goto e
	}
	aK = 2
	cD = Fn12639(m, P+14, 1, aK, l0)
	a = m.M
	if cD == aK {
		goto ak
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if cE < 0 {
		goto al
	}
	cF = Fn12614(m, l0)
	a = m.M
	aL = 0
	cG = Fn12654(m, l0, 0, aL)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cH & -33
	if cF == aL {
		goto v
	}
	Fn12615(m, l0)
	a = m.M
e:
	cR = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR+87))))
	if cS&16 == 0 {
		goto am
	}
	aN = 16998179
	cT = Fn12685(m, aN)
	a = m.M
	cU = Fn3171(m, l1, aN, cT)
	a = m.M
	if cU != 0 {
		goto w
	}
am:
	cV = 0
	cW = m.G0
	A = cW - 16
	m.G0 = A
	aO = -1
	cX = *(*int32)(unsafe.Add(a, _consts[16]))
	B = Fn4389(m, cX, 16871948)
	a = m.M
	if B == cV {
		ab = aO
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(A))) = 16965734
	C = Fn867(m, B, 16984599, A)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		goto y
	}
	Fn2144(m, B)
	a = m.M
y:
	if C == 0 {
		ab = aO
		goto x
	}
	cY = Fn1870(m, d, 16965543, C)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		goto z
	}
	Fn2144(m, C)
	a = m.M
z:
	ab = cY >> 31
x:
	m.G0 = A + 16
	if -1 < ab {
		goto w
	}
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[3]))
	c1 = Fn12646(m, 17055893, 42, 1, c0)
	a = m.M
	g = cZ
	goto d
Z:
	aH = 0
	cr = Fn3050(m, aF, aG, 1, aH, aH)
	a = m.M
	j = cr
	goto aa
ai:
	cx = *(*int32)(unsafe.Add(a, uint32(j+4)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx+87))))
	if cy&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(v)+16)) = j
		cz = *(*int32)(unsafe.Add(a, _consts[6]))
		cA = Fn4103(m, cz, 16974082, v+16)
		a = m.M
		aa = -1
		goto t
	}
	cB = Fn3161(m, l1, j, 0, 2147483647, 1)
	a = m.M
	aa = cB
	goto t
b:
	d5 = m.G0
	l = d5 - 16
	m.G0 = l
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	d6 = Fn4110(m, bQ)
	a = m.M
	d7 = Fn5009(m, 20299796, l+8)
	a = m.M
	if -1 < d7 {
		goto an
	}
	Fn4127(m)
	a = m.M
an:
	bR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bR == 0 {
		goto j
	}
	d8 = Fn1327(m, bR)
	a = m.M
	if -1 < d8 {
		goto ao
	}
	Fn4127(m)
	a = m.M
ao:
	aq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bS {
		goto j
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bT
	if bT != 0 {
		goto j
	}
	Fn2144(m, aq)
	a = m.M
j:
	d9 = Fn5009(m, 20299852, l+12)
	a = m.M
	if -1 < d9 {
		goto ap
	}
	Fn4127(m)
	a = m.M
ap:
	bU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bU == 0 {
		goto k
	}
	ea = Fn1327(m, bU)
	a = m.M
	if -1 < ea {
		goto aq
	}
	Fn4127(m)
	a = m.M
aq:
	ar = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bV {
		goto k
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bW
	if bW != 0 {
		goto k
	}
	Fn2144(m, ar)
	a = m.M
k:
	Fn4100(m, bQ, d6)
	a = m.M
	m.G0 = l + 16
	g = w
	goto d
w:
	k = Fn2362(m, 12)
	a = m.M
	if k == 0 {
		goto ar
	}
	i = Fn2362(m, 8208)
	a = m.M
	if i != 0 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
A:
	Fn2365(m, k)
	a = m.M
ar:
	dZ = Fn4137(m)
	a = m.M
	s = dZ
at:
	if s != 0 {
		goto au
	}
	w = 0
	goto b
B:
	aT = 16961597
	ac = 0
	c3 = m.G0
	f = c3 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	c4 = Fn5019(m, 16889973, 16897744, f+16)
	a = m.M
	if c4 < ac {
		c = ac
		goto c
	}
	c5 = Fn3110(m, l1, f+28)
	a = m.M
	if c5 != 0 {
		goto av
	}
	c = 0
c:
	m.G0 = f + 32
	if c != 0 {
		goto aw
	}
	dj = 0
	dk = *(*int32)(unsafe.Add(a, _consts[3]))
	dl = Fn12646(m, 17055400, 31, 1, dk)
	a = m.M
	g = dj
	goto d
C:
	c2 = Fn12617(m, l0)
	a = m.M
	goto B
aj:
	if l2 == 0 {
		goto B
	}
	goto C
ak:
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(P)+14)))
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if cL < 0 {
		goto ax
	}
	cM = Fn12614(m, l0)
	a = m.M
	aM = 0
	cN = Fn12654(m, l0, 0, aM)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cO & -33
	if cM == aM {
		goto D
	}
	Fn12615(m, l0)
	a = m.M
ay:
	if cK == 3666 {
		goto C
	}
	goto e
v:
	goto e
al:
	cI = Fn12654(m, l0, 0, 0)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cJ & -33
	goto v
D:
	goto ay
ax:
	cP = Fn12654(m, l0, 0, 0)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cQ & -33
	goto D
aw:
	dm = 0
	dn = m.G0
	E = dn - 16
	m.G0 = E
	a3 = -1
	do = *(*int32)(unsafe.Add(a, _consts[16]))
	F = Fn4389(m, do, 16871927)
	a = m.M
	if F == dm {
		ag = a3
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(E))) = 16965734
	G = Fn867(m, F, 16984599, E)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		goto F
	}
	Fn2144(m, F)
	a = m.M
F:
	if G == 0 {
		ag = a3
		goto E
	}
	dp = Fn1870(m, d, 16965543, G)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a6 {
		goto G
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a7
	if a7 != 0 {
		goto G
	}
	Fn2144(m, G)
	a = m.M
G:
	ag = dp >> 31
E:
	m.G0 = E + 16
	if -1 < ag {
		goto az
	}
	dq = 0
	dr = *(*int32)(unsafe.Add(a, _consts[3]))
	ds = Fn12646(m, 17055893, 42, 1, dr)
	a = m.M
	dt = Fn12617(m, c)
	a = m.M
	g = dq
	goto d
av:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
aA:
	c7 = Fn4272(m)
	a = m.M
	D = Fn12628(m, c6+16, aT)
	a = m.M
	Fn4273(m, c7)
	a = m.M
	c8 = 0
	aU = base.B2i32(D != c8)
	aV = *(*int32)(unsafe.Add(a, _consts[62]))
	aW = aU | base.B2i32(aV != 27)
	if aW != 0 {
		aX = aU
		aY = aV
		goto aB
	}
	c9 = Fn6923(m)
	a = m.M
	if c9 == 0 {
		goto aA
	}
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[62]))
	aX = da
	aY = db
aB:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aZ {
		goto H
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a0
	if a0 != 0 {
		goto H
	}
	Fn2144(m, ad)
	a = m.M
H:
	if aW == 0 {
		c = 0
		goto c
	}
	if aX == 0 {
		dc = 0
		*(*int32)(unsafe.Add(a, _consts[62])) = aY
		dd = *(*int32)(unsafe.Add(a, _consts[63]))
		de = Fn4138(m, dd, l1)
		a = m.M
		c = dc
		goto c
	}
	ae = 0
	a1 = Fn12625(m, D)
	a = m.M
	af = Fn12311(m, a1, 1, ae)
	a = m.M
	if af < ae {
		goto I
	}
	a2 = af | 1
	if a2 != af {
		goto aC
	}
	c = D
	goto c
I:
	dg = *(*int32)(unsafe.Add(a, _consts[63]))
	dh = Fn4141(m, dg)
	a = m.M
	di = Fn12617(m, D)
	a = m.M
	c = ae
	goto c
aC:
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	df = Fn12311(m, a1, 2, f)
	a = m.M
	if df <= -1 {
		goto I
	}
	c = D
	goto c
az:
	du = *(*int32)(unsafe.Add(a, _consts[0]))
	dv = m.G0
	o = dv - 48
	m.G0 = o
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = b3
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = b3
	a8 = Fn4618(m, 4, o+12)
	a = m.M
	if a8 != 0 {
		goto aD
	}
	a9 = -1
aE:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if ba == 0 {
		goto aF
	}
	Fn2365(m, ba)
	a = m.M
aF:
	m.G0 = o + 48
	if a9 == 168627794 {
		goto aG
	}
	bb = 0
	dx = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = *(*int32)(unsafe.Add(a, uint32(dx+88)))
	if bc == bb {
		bd = bb
		goto aH
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	bd = dy
aH:
	if bd != 0 {
		goto J
	}
	J = 16925922
f:
	dM = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4116(m, dM, J)
	a = m.M
J:
	dN = Fn12617(m, c)
	a = m.M
	w = 0
	goto b
aI:
	dO = Fn12617(m, c)
	a = m.M
	if d == 0 {
		goto aJ
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ak == 20193232 {
		goto l
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ak+84)))
	if dP&536870912 != 0 {
		goto l
	}
	dQ = Fn2627(m, ak, 20193232)
	a = m.M
	if dQ != 0 {
		goto l
	}
aJ:
	dR = 0
	dS = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, dS, 16798207)
	a = m.M
	K = dR
aK:
	if l3 == 0 {
		goto K
	}
	if K == 0 {
		goto K
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l3)))
	dY = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dX | dY&33423360
K:
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bB {
		w = K
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	if bC != 0 {
		w = K
		goto b
	}
	Fn2144(m, e)
	a = m.M
	w = K
	goto b
aG:
	dz = m.G0
	p = dz - 48
	m.G0 = p
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = b4
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(p)+28)) = b4
	dA = Fn4618(m, 4, p+12)
	a = m.M
	if dA == 0 {
	}
	be = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if be == 0 {
		goto aL
	}
	Fn2365(m, be)
	a = m.M
aL:
	m.G0 = p + 48
	dB = m.G0
	q = dB - 48
	m.G0 = q
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(q)+20)) = b5
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(q)+28)) = b5
	dC = Fn4618(m, 4, q+12)
	a = m.M
	if dC == 0 {
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if bf == 0 {
		goto aM
	}
	Fn2365(m, bf)
	a = m.M
aM:
	m.G0 = q + 48
	dD = m.G0
	r = dD - 48
	m.G0 = r
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = b6
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(r)+28)) = b6
	dE = Fn4618(m, 4, r+12)
	a = m.M
	if dE == 0 {
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if bg == 0 {
		goto aN
	}
	Fn2365(m, bg)
	a = m.M
aN:
	m.G0 = r + 48
	bh = 0
	dF = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = *(*int32)(unsafe.Add(a, uint32(dF+88)))
	if bi == bh {
		bj = bh
		goto aO
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	bj = dG
aO:
	if bj != 0 {
		goto J
	}
	S = 16925893
	dH = m.G0
	b = dH - 144
	m.G0 = b
	dI = Fn12625(m, c)
	a = m.M
	dJ = Fn5230(m, dI, b)
	a = m.M
	ee = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if dJ != 0 {
		goto aP
	}
	at = ee
aQ:
	if 262143 < uint64(at+-1) {
		goto L
	}
	bk = base.I32_wrap_i64(at)
	H = Fn2362(m, bk)
	a = m.M
	if H == 0 {
		goto L
	}
	bl = 1
	dK = Fn12639(m, H, bl, bk, c)
	a = m.M
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + dK
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bl
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	bm = Fn1558(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bm
	if bm == I {
		ai = I
		goto M
	}
	bn = Fn4621(m, b)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bo {
		goto N
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bp
	if bp != 0 {
		goto N
	}
	Fn2144(m, ah)
	a = m.M
N:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bq == 0 {
		ai = bn
		goto M
	}
	Fn2365(m, bq)
	a = m.M
	ai = bn
M:
	Fn2365(m, H)
	a = m.M
	e = ai
m:
	m.G0 = b + 144
	if e == 0 {
		J = S
		goto f
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if dL == 20157512 {
		goto aI
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		J = S
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		J = S
		goto f
	}
	Fn2144(m, e)
	a = m.M
	J = S
	goto f
aD:
	dw = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = dw
	goto aE
L:
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = b7
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	br = Fn1558(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = br
	if br == T {
		e = T
		goto m
	}
	bs = Fn4621(m, b)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bt {
		goto O
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bu
	if bu != 0 {
		goto O
	}
	Fn2144(m, aj)
	a = m.M
O:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bv == 0 {
		e = bs
		goto m
	}
	Fn2365(m, bv)
	a = m.M
	e = bs
	goto m
aP:
	at = -1
	goto aQ
l:
	by = 0
	bz = Fn1856(m, d, 16964884)
	a = m.M
	if bz < by {
		al = by
		goto P
	}
	if bz != 0 {
		goto aR
	}
	bA = 0
	dT = *(*int32)(unsafe.Add(a, uint32(du+8)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT+3844)))
	dV = Fn1870(m, d, 16964884, dU)
	a = m.M
	if dV < bA {
		al = bA
		goto P
	}
aR:
	dW = Fn3726(m, e, d, d)
	a = m.M
	al = dW
P:
	K = al
	goto aK
au:
	t = 0
	d0 = m.G0
	L = d0 - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(L))) = 20198636
	d1 = Fn5019(m, 16925345, 16984738, L)
	a = m.M
	if d1 < t {
		an = t
		goto aS
	}
	d2 = Fn84(m, l0, 257, l1, t, t, t, l3, t, 0, s)
	a = m.M
	an = d2
aS:
	m.G0 = L + 16
	if l2 == 0 {
		goto aT
	}
	d3 = Fn12617(m, l0)
	a = m.M
aT:
	if an == 0 {
		bL = t
		goto aU
	}
	bK = 0
	d4 = Fn4839(m, an, l1, d, d, l3, s, bK, bK)
	a = m.M
	bL = d4
aU:
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	if bM == 0 {
		goto aV
	}
	ao = bM
aW:
	bN = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	Fn2365(m, ao)
	a = m.M
	if bN != 0 {
		ao = bN
		goto aW
	}
aV:
	ap = *(*int32)(unsafe.Add(a, uint32(s+8)))
	bO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bO {
		goto Q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bP
	if bP != 0 {
		goto Q
	}
	Fn2144(m, ap)
	a = m.M
Q:
	Fn2365(m, s)
	a = m.M
	w = bL
	goto b
as:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8192
	*(*int32)(unsafe.Add(a, uint32(k))) = i
	bD = i + 16
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bD
	bE = 8
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(i+bE))) = bF
	bG = 4
	*(*int32)(unsafe.Add(a, uint32(k+bG))) = i
	*(*int32)(unsafe.Add(a, uint32(i+bG))) = (i+23)&-8 - bD
	bH = Fn1558(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+bE))) = bH
	if bH != 0 {
		s = k
		goto at
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if bI == 0 {
		goto A
	}
	am = bI
aX:
	bJ = *(*int32)(unsafe.Add(a, uint32(am+8)))
	Fn2365(m, am)
	a = m.M
	if bJ != 0 {
		am = bJ
		goto aX
	}
	goto A
ac:
	N = 0
	O = Fn3052(m, 16966649)
	a = m.M
	if O != 0 {
		goto aY
	}
	U = -1
n:
	if !(U <= -1) {
		h = g
		goto a
	}
	eb = 0
	ec = *(*int32)(unsafe.Add(a, _consts[3]))
	ed = Fn12646(m, 17055977, 43, 1, ec)
	a = m.M
	if g == eb {
		h = N
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bZ {
		h = N
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b0
	if b0 != 0 {
		h = N
		goto a
	}
	Fn2144(m, g)
	a = m.M
	h = N
	goto a
aY:
	as = Fn1822(m, d, O, N)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		U = as
		goto n
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bY
	if bY != 0 {
		U = as
		goto n
	}
	Fn2144(m, O)
	a = m.M
	U = as
	goto n
}
func Fn4971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	c = Fn4963(m, l0, l1, 5, l2, b+112)
	a = m.M
	if c == o {
		e = o
		goto b
	}
	B = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	at = Fn1567(m, as, c)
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
	aA = Fn1567(m, az, c)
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
	aB = Fn1573(m, G, i+-1, i, q)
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
	Fn2144(m, c)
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
	aJ = Fn4969(m, l0, 20277540, 16, aI, b+96)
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
	L = 16966298
	r = 0
	N = *(*int32)(unsafe.Add(a, _consts[65]))
	if N&64 == r {
		s = r
		goto h
	}
	aO = Fn12685(m, L)
	a = m.M
	O = *(*int32)(unsafe.Add(a, _consts[66]))
	if aO != O {
		s = r
		goto h
	}
	if N&32 == 0 {
		goto r
	}
	P = 20275724
s:
	aQ = Fn12675(m, P, L, O)
	a = m.M
	s = base.B2i32(aQ == 0)
h:
	if s == 0 {
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn4116(m, aR, 16966257)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = 1
	Fn4157(m, aS, aN, aL+Q, aM, aK+Q)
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
	Fn4147(m, 16960581, 1095)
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
	Y = 16966298
	v = 0
	Z = *(*int32)(unsafe.Add(a, _consts[68]))
	if Z&64 == v {
		w = v
		goto j
	}
	be = Fn12685(m, Y)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[69]))
	if be != aa {
		w = v
		goto j
	}
	if Z&32 == 0 {
		goto v
	}
	ab = 20275372
w:
	bg = Fn12675(m, ab, Y, aa)
	a = m.M
	w = base.B2i32(bg == 0)
j:
	if w == 0 {
		goto x
	}
	bh = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn4116(m, bh, 16966257)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = 1
	Fn4157(m, bi, bd, bb+ac, bc, ba+ac)
	a = m.M
	goto a
t:
	R = l0 + 4
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	bH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	aU = Fn4969(m, l0, 20275704, 2, aT, b+80)
	a = m.M
	if aU == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(R)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	aW = Fn4969(m, l0, 20275704, 16, aV, b+64)
	a = m.M
	if aW == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(l6)))
	S = 16966298
	t = 0
	T = *(*int32)(unsafe.Add(a, _consts[70]))
	if T&64 == t {
		u = t
		goto k
	}
	a1 = Fn12685(m, S)
	a = m.M
	U = *(*int32)(unsafe.Add(a, _consts[71]))
	if a1 != U {
		u = t
		goto k
	}
	if T&32 == 0 {
		goto y
	}
	V = 20275516
z:
	a3 = Fn12675(m, V, S, U)
	a = m.M
	u = base.B2i32(a3 == 0)
k:
	if u == 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn4116(m, a4, 16966257)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = 1
	Fn4157(m, a5, a0, aY+W, aZ, aX+W)
	a = m.M
	goto a
r:
	aP = *(*int32)(unsafe.Add(a, _consts[72]))
	P = aP
	goto s
A:
	X = l0 + 4
	a6 = *(*int32)(unsafe.Add(a, uint32(X)))
	bL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bM
	a7 = Fn4969(m, l0, 20275496, 2, a6, b+48)
	a = m.M
	if a7 == 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	bN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	a9 = Fn4969(m, l0, 20275496, 16, a8, b+32)
	a = m.M
	if a9 == 0 {
		goto a
	}
	goto g
y:
	a2 = *(*int32)(unsafe.Add(a, _consts[73]))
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
	af = 16966298
	x = 0
	ag = *(*int32)(unsafe.Add(a, _consts[74]))
	if ag&64 == x {
		y = x
		goto l
	}
	bp = Fn12685(m, af)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, _consts[75]))
	if bp != ah {
		y = x
		goto l
	}
	if ag&32 == 0 {
		goto B
	}
	ai = 20275588
C:
	br = Fn12675(m, ai, af, ah)
	a = m.M
	y = base.B2i32(br == 0)
l:
	if y == 0 {
		goto D
	}
	bs = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn4116(m, bs, 16966257)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = 1
	Fn4157(m, bt, bo, bm+aj, bn, bl+aj)
	a = m.M
	goto a
x:
	ad = 4
	bj = *(*int32)(unsafe.Add(a, uint32(l0+ad)))
	bP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	bk = Fn4969(m, l0, 20275352, ad, bj, b+16)
	a = m.M
	if bk == 0 {
		goto a
	}
	goto i
v:
	bf = *(*int32)(unsafe.Add(a, _consts[76]))
	ab = bf
	goto w
D:
	ak = 4
	bu = *(*int32)(unsafe.Add(a, uint32(l0+ak)))
	bR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bS
	bv = Fn4969(m, l0, 20275568, ak, bu, b)
	a = m.M
	if bv != 0 {
		e = ae
		goto b
	}
	goto a
B:
	bq = *(*int32)(unsafe.Add(a, _consts[77]))
	ai = bq
	goto C
u:
	if f != A {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(f+8)))
	j = Fn1569(m, f, 0, by)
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
	bz = Fn1574(m, f, al, g, 0)
	a = m.M
	k = bz
	goto d
F:
	am = Fn1574(m, f, al, g, j)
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
	Fn2144(m, j)
	a = m.M
	k = am
	goto d
}
func Fn4973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	au = Fn4968(m, l0, 20276912, 3, l2, b+16)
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
	Fn2144(m, i)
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
	aE = Fn4969(m, l0, 20277540, 16, aD, b)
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
	aL = Fn4966(m, l0, aK)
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
	aT = Fn4966(m, l0, aS)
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
	a1 = Fn4966(m, l0, a0)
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
	a8 = Fn4966(m, l0, a7)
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
	bf = Fn4966(m, l0, be)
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
	bk = Fn4966(m, l0, l3)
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
	Fn4147(m, 16960581, 1095)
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
	g = Fn1569(m, d, 0, bn)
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
	bo = Fn1574(m, d, aj, f, 0)
	a = m.M
	h = bo
	goto b
z:
	ak = Fn1574(m, d, aj, f, g)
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
	Fn2144(m, g)
	a = m.M
	h = ak
	goto b
}
func Fn5309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	T = Fn4244(m, l2, l3, j, l4, 20431468, j, 1, j, j, b+76)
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
	Z = 16917258
w:
	aV = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	aY = Fn4103(m, aX, Z, t)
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
		a8 = Fn4595(m, e, -1, 1)
		a = m.M
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = af
	c = Fn743(m, 32768, af)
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
	Fn2144(m, B)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, _consts[16]))
	bz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[78])))
	if bz != 0 {
		goto D
	}
	bA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[78]))) = 1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[79]))) = d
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
	Fn4674(m, e, 1904, e)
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
	ac = 16917258
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	a5 = Fn4103(m, a4, ac, u)
	a = m.M
	ad = a3
O:
	m.G0 = u + 16
	if s != 0 {
		v = s
		k = ad
		goto y
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[80]))
	q = a7
	goto c
t:
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	aN = m.G0
	r = aN - 16
	m.G0 = r
	aO = Fn1653(m, aM, r+12)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aP == 0 {
		s = aO
		goto P
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, aQ, 16791302)
	a = m.M
	s = -1
P:
	m.G0 = r + 16
	if s != -1 {
		goto L
	}
	E = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Z = 16923433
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
	ac = 16923433
	goto N
z:
	ae = F
	goto A
k:
	bx = *(*int32)(unsafe.Add(a, uint32(k+12)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16904408
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
	if aE != 0 {
		goto T
	}
	aF = 16914299
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	by = Fn4103(m, bx, 16855065, b)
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
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, H)
	a = m.M
	I = l0 + 8
	aj = Fn8084(m, I, v)
	a = m.M
	if H != 0 {
		goto X
	}
	Fn4734(m, 16956018, 17037819)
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
	f = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[81])))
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
	bf = Fn643(m, z, n)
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
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bi, 17512544)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = -1
	d = c
	goto a
X:
	Fn4781(m, H)
	a = m.M
	goto Y
m:
	if v != 4 {
		goto o
	}
	if i != 1 {
		goto o
	}
	o = Fn8079(m, I)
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
		A = 16892430
		goto e
	default:
	case 2:
		goto aq
	case 3:
		goto ar
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16887352
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	bn = Fn4103(m, bm, 16859088, b+16)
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
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, O)
	a = m.M
	ax = Fn8084(m, I, v)
	a = m.M
	if O != 0 {
		goto av
	}
	Fn4734(m, 16956018, 17037819)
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
	bc = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, bc, 16907595)
	a = m.M
	h = -1
	goto b
ae:
	bb = Fn4137(m)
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
	K = Fn640(m, 0, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = K
	if K != 0 {
		goto ax
	}
	h = -1
	goto b
al:
	bg = Fn779(m, y, n)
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
	L = Fn740(m, 0, n)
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
	Fn4781(m, O)
	a = m.M
	goto az
r:
	aD = Fn744(m, c, aB-aC)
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
		R = 16892430
		goto g
	default:
	case 2:
		goto aC
	}
	br = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 16904408
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	bs = Fn4103(m, br, 16859088, b+48)
	a = m.M
	d = c
	goto a
e:
	bo = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 16887352
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	bp = Fn4103(m, bo, 16855065, b+32)
	a = m.M
	d = c
	goto a
ao:
	P = 16899531
	goto ap
ar:
	A = 16914299
	goto e
aq:
	A = 16962193
	goto e
g:
	bt = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 16904408
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bu = Fn4103(m, bt, 16855065, b+64)
	a = m.M
	d = c
	goto a
aA:
	Q = 16899531
	goto aB
aC:
	R = 16962193
	goto g
T:
	aF = aE
	goto U
i:
	goto E
D:
	Fn2365(m, d)
	a = m.M
	goto i
G:
	aI = 0
	goto H
j:
	Fn4734(m, 16895877, 16953874)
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
func Fn6031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	R = Fn4103(m, Q, 16937588, i)
	a = m.M
	e = P
b:
	m.G0 = i + 16
	return e
e:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn1341(m, S)
	a = m.M
	if base.F64_ne(f, float64(-1)) != 0 {
		goto f
	}
	q = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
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
	E = Fn1341(m, V)
	a = m.M
	if base.F64_ne(E, float64(-1)) != 0 {
		goto h
	}
	t = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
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
	F = Fn1341(m, Y)
	a = m.M
	if base.F64_ne(F, float64(-1)) != 0 {
		goto j
	}
	w = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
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
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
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
	j = *(*int32)(unsafe.Add(a, _consts[16]))
	n = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	if n == ae {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17]))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19]))) = ag + -1
	h = n
d:
	Fn2197(m, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h+8))) = N
	D = h
r:
	e = D
	goto b
a:
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, ab, 16810621)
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
	ai = Fn12586(m, l)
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
	k = Fn2372(m, 16)
	a = m.M
	if k == 0 {
		ah = Fn4137(m)
		a = m.M
		D = ah
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20182860
	C = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < C {
		h = k
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = C + 1
	h = k
	goto d
}
func Fn6274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	S = Fn4244(m, l2, l3, l, l4, 20456704, 1, 2, l, l, f+8)
	a = m.M
	if S == l {
		i = l
		goto a
	}
	E = S
q:
	T = 0
	n = *(*int32)(unsafe.Add(a, uint32(E)))
	if n == 20198636 {
		af = T
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+87))))
	if a7&16 == 0 {
		goto r
	}
	c = Fn3114(m, n, f+4)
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
	be = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, be, 16867040)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[6]))
	if n != 20198636 {
		goto u
	}
	a4 = 16920033
v:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(h))) = 16914887
	ca = Fn4103(m, b7, 16847981, h)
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
	bi = *(*int32)(unsafe.Add(a, _consts[6]))
	if v != 20198636 {
		goto x
	}
	ah = 16920033
y:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(g))) = 16914887
	bl = Fn4103(m, bi, 16847981, g)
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
	av = 16917258
C:
	bw = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bw
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[6]))
	bz = Fn4103(m, by, av, z)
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
	b = Fn4221(m, aB, (int32(uint32(L)>>14)&1+base.B2i32(L&24 != ax))<<3)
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
	Fn2197(m, b)
	a = m.M
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if bD&4 == 0 {
		goto j
	}
	Fn1893(m, b, e)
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
	bI = Fn8250(m, bH, af, at)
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
	aL = Fn2362(m, bK)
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
	Fn2144(m, b)
	a = m.M
m:
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	bM = Fn1132(m, bL)
	a = m.M
	i = bM
	goto a
w:
	d = Fn3114(m, v, f)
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
	bt = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, bt, 16867040)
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
	av = 16923433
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
	Fn2144(m, b)
	a = m.M
n:
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = Fn1132(m, bN)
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
	O = 20453904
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
	Fn2144(m, b)
	a = m.M
p:
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = Fn1132(m, bS)
	a = m.M
	i = bT
	goto a
Q:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[82]))
	if bV == bU {
		goto R
	}
	Q = P
	R = 20453936
S:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(R)))
	if bW != 0 {
		Q = Q + 4
		R = R + 32
		goto S
	}
	r = 20453936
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
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	P = Fn2362(m, aU)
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
	aY = *(*int32)(unsafe.Add(a, _consts[16]))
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
func Fn6520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = Fn4244(m, l1, l2, s, l3, 20460556, 1, 2, s, s, b+44)
	a = m.M
	if aF == s {
		i = s
		goto a
	}
	ad = aF
C:
	t = 0
	bX = *(*int32)(unsafe.Add(a, uint32(ad)))
	bY = Fn516(m, bX, b, t)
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
	if u == 20198636 {
		goto u
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(u+4)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+87))))
	if b0&16 == 0 {
		goto D
	}
	d = Fn3114(m, u, b+52)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, b7, 16867040)
	a = m.M
	i = t
a:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cN == 0 {
		goto H
	}
	Fn515(m, b)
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
	Fn2144(m, c)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, _consts[83]))
	if q == 0 {
		goto h
	}
	a0 = 20252432
	ci = 0
	Q = *(*int32)(unsafe.Add(a, _consts[16]))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[84])))
	if R == ci {
		goto K
	}
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[84]))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[85]))) = ck + -1
	Fn2197(m, R)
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
	cn = *(*int32)(unsafe.Add(a, _consts[86]))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn+85))))
	if co&64 == 0 {
		S = k
		goto e
	}
M:
	a6 = *(*int32)(unsafe.Add(a, _consts[16]))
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
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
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
	aj = 16798101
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
	b9 = *(*int32)(unsafe.Add(a, _consts[6]))
	if u != 20198636 {
		goto Q
	}
	aS = 16920033
R:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 17042723
	*(*int32)(unsafe.Add(a, uint32(n))) = 16934465
	cc = Fn4103(m, b9, 16847981, n)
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
	al = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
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
	an = 16916141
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
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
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
	ar = 16936859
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
	aW = Fn12685(m, d)
	a = m.M
	if -1 < aW {
		goto W
	}
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, ce, 16900328)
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
	cf = Fn3050(m, d, aW, 1, aX, aX)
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
	cu = Fn6521(m, ct, b+52, c, bj)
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
	Fn2144(m, c)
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
	Fn2144(m, aa)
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
	Fn2144(m, ab)
	a = m.M
o:
	goto h
e:
	bc = S
	goto N
K:
	a1 = Fn4222(m, 20216096, 2)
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
	Fn2144(m, q)
	a = m.M
y:
	au = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < a4 {
		S = au
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, _consts[21])) = a5
	if a5 != 0 {
		S = au
		goto e
	}
	Fn2144(m, a0)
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
	Fn2144(m, h)
	a = m.M
p:
	cv = Fn3036(m)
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
	Fn2144(m, T)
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
	Fn2144(m, c)
	a = m.M
s:
	if 1029 < uint32(e+5) {
		goto ab
	}
	j = e<<4 + 20252432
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
	Fn2144(m, f)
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
	cy = Fn3040(m, bq)
	a = m.M
	f = cy
	goto q
ad:
	bn = Fn3041(m, h, ax)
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
	Fn2144(m, h)
	a = m.M
z:
	f = 0
	goto q
ac:
	cE = 0
	X = *(*int32)(unsafe.Add(a, _consts[16]))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[84])))
	if Y == cE {
		goto af
	}
	cF = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[84]))) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[85]))) = cG + -1
	Fn2197(m, Y)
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
	bI = *(*int32)(unsafe.Add(a, _consts[16]))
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
	U = *(*int32)(unsafe.Add(a, _consts[16]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[51])))
	if V == cz {
		goto ak
	}
	cA = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[51]))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[52]))) = cB + -1
	Fn2197(m, V)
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
	r = Fn2372(m, 20)
	a = m.M
	if r != 0 {
		goto am
	}
	cD = Fn4137(m)
	a = m.M
	j = 0
	goto f
ak:
	w = Fn2372(m, 16)
	a = m.M
	if w == 0 {
		cC = Fn4137(m)
		a = m.M
		j = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 20189268
	bv = *(*int32)(unsafe.Add(a, _consts[90]))
	if 1073741823 < bv {
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = bv + 1
an:
	Fn2197(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w+8))) = 1
	W = w
	goto al
am:
	by = e >> 31
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 20189268
	bz = *(*int32)(unsafe.Add(a, _consts[90]))
	if 1073741823 < bz {
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = bz + 1
ao:
	Fn2197(m, r)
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
	bD = Fn4222(m, 20216096, 2)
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
	Fn2144(m, f)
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
	Fn2144(m, j)
	a = m.M
	Z = aB
	goto g
}
func Fn6548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aQ, b, aR, d, T, h, U, t, B, aS, C, aT, u, D, V, aU int32
	var aV, aW, i, aX, aY, aZ, a0, a1, a2, a3, E, W, X, n, Y, Z int32
	var a4, a5, v, F, aa, a6, a7, a8, j, a9, ba, bb, bc, bd, be, bf int32
	var G, ab, ac, o, c, ad, bg, bh, bi, bj, ae, H, Q, bk, bl, p int32
	var bm, bn, bo, bp, k, af, bq, ag, ah, ai, l, aj, ak, al, br, am int32
	var an, bs, w, q, I, bt, ao, ap, aq, ar, as, bu, at, bv, bw, bx int32
	var by, bz, J, K, bA, bB, bC, bD, bE, x, y, z, R, bF, bG, au int32
	var av, bH, bI, aw, f, bJ, A, bK, bL, bM, ax, ay, bN, az, aA, bO int32
	var e, S, aB, aC, bP, aD, bQ, bR, aE, aF, aG, aH, bS, g, L, aI int32
	var aJ, r, aK, aL, N, aM, aN, O, aO, aP, s int32
	var P int64
	_, _, _, _, _ = a2, be, bj, bl, bK
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	if l2 != 0 {
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, _consts[83]))
	s = aR
a:
	m.G0 = b + 80
	return s
v:
	d = b + 44
	P = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(d))) = P
	*(*int32)(unsafe.Add(a, uint32(b+72))) = 127
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	T = l0 + 24
	h = l0 + 32
	U = l0 + 20
	t = l2
w:
	B = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aS = base.B2i32(-1 < t)
	if -1 < t {
		goto x
	}
	C = 0
	aT = m.G0
	u = aT - 16
	m.G0 = u
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if B == C {
		goto y
	}
	if l1 != 0 {
		goto z
	}
y:
	V = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if V == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if aU == 0 {
		goto l
	}
	n = 0
b:
	m.G0 = u + 16
	c = n
A:
	if c == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if bg&8 != 0 {
		goto B
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	bi = *(*int32)(unsafe.Add(a, _consts[6]))
	bj = Fn4103(m, bi, 17027135, b)
	a = m.M
	r = c
f:
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto e
	}
	Fn2144(m, r)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if N == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aN
	if aN != 0 {
		goto g
	}
	Fn2144(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aP
	if aP != 0 {
		goto h
	}
	Fn2144(m, O)
	a = m.M
h:
	s = 0
	goto a
C:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if S != 0 {
		goto D
	}
	if e == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
i:
	bP = Fn3036(m)
	a = m.M
	g = bP
j:
	if g == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if L == 0 {
		s = g
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aI {
		s = g
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aJ
	if aJ != 0 {
		s = g
		goto a
	}
	Fn2144(m, L)
	a = m.M
	s = g
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	Y = 16
	Z = b + Y
	a4 = 0
	a5 = m.G0
	v = a5 - Y
	m.G0 = v
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if B == a4 {
		goto E
	}
	if l1 != 0 {
		goto F
	}
E:
	aa = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if aa == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if a6 == 0 {
		goto m
	}
	o = 0
c:
	m.G0 = v + 16
	c = o
	goto A
z:
	i = Fn2166(m, B, l1)
	a = m.M
	if i != 0 {
		goto G
	}
	n = 0
	goto b
l:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, D, aW, 16920368)
	a = m.M
	n = aV
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = C
	aX = Fn2184(m, i)
	a = m.M
	if aX != 0 {
		goto H
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[6]))
	a2 = Fn4108(m, D, a1, 16927714, u)
	a = m.M
	E = a0
I:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		n = E
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		n = E
		goto b
	}
	Fn2144(m, i)
	a = m.M
	n = E
	goto b
H:
	a3 = Fn868(m, D, i, C, C)
	a = m.M
	E = a3
	goto I
F:
	j = Fn2166(m, B, l1)
	a = m.M
	if j != 0 {
		goto J
	}
	o = 0
	goto c
m:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, F, a8, 16920368)
	a = m.M
	o = a7
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = Z
	a9 = Fn2184(m, j)
	a = m.M
	if a9 != 0 {
		goto K
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[6]))
	be = Fn4108(m, F, bd, 16927714, v)
	a = m.M
	G = bc
L:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		o = G
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		o = G
		goto c
	}
	Fn2144(m, j)
	a = m.M
	o = G
	goto c
K:
	bf = Fn868(m, F, j, 16898522, Z)
	a = m.M
	G = bf
	goto L
B:
	ae = c + 8
	H = *(*int32)(unsafe.Add(a, uint32(ae)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1 <= Q {
		goto M
	}
	w = H
	q = c
N:
	I = q + 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	bt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt + w
	ao = I + w
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	if w < 1 {
		J = I
		K = ao
		goto n
	}
O:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aq) <= uint32(ap) {
		goto o
	}
	ar = l0 + 8
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	bu = *(*int32)(unsafe.Add(a, uint32(as+24)))
	at = m.T0[bu].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0+12, as, b+28, aq-ap, d)
	a = m.M
	switch at + 2 {
	case 0, 2:
		goto o
	default:
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ar)))
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	bx = Fn6521(m, bv, b+28, bw, at)
	a = m.M
	if bx == 0 {
		goto O
	}
d:
	r = q
	goto f
M:
	if !(H <= Q^2147483647) {
		bk = *(*int32)(unsafe.Add(a, _consts[0]))
		bl = Fn1132(m, bk)
		a = m.M
		r = c
		goto f
	}
	p = Q + H
	if -1 < p {
		goto P
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, bn, 16907759)
	a = m.M
	l = bm
k:
	if l == 0 {
		r = c
		goto f
	}
	aj = l + 16
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if ak == 0 {
		goto Q
	}
	base.MemoryCopy(m, aj, T, ak)
Q:
	al = *(*int32)(unsafe.Add(a, uint32(ae)))
	if al == 0 {
		goto R
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryCopy(m, aj+br, c+16, al)
R:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto p
	}
	Fn2144(m, c)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(l+8)))
	w = bs
	q = l
	goto N
P:
	if p == 0 {
		l = 20268832
		goto k
	}
	if !(uint32(p) < 2147483631) {
		bo = 0
		bp = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4116(m, bp, 16928966)
		a = m.M
		l = bo
		goto k
	}
	k = Fn2372(m, p+17)
	a = m.M
	if k == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20154224
	af = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = af + 1
T:
	Fn2197(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(k+8))) = p
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(k+p+16))) = uint8(bq)
	ah = k
U:
	ai = ah
V:
	l = ai
	goto k
S:
	ag = Fn4137(m)
	a = m.M
	if ag != 0 {
		ah = ag
		goto U
	}
	ai = 0
	goto V
q:
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto r
	}
	Fn2144(m, q)
	a = m.M
r:
	if w == 0 {
		goto s
	}
	if t < 0 {
		goto s
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bO == 0 {
		t = 1
		goto w
	}
s:
	goto C
W:
	if z == 0 {
		goto X
	}
	base.MemoryCopy(m, T+R, x, z)
X:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bN + z
	goto q
n:
	if aS&base.B2i32(H != 0) != 0 {
		x = J
		y = K
		goto t
	}
	if uint32(K) <= uint32(J) {
		x = J
		y = K
		goto t
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bB = *(*int32)(unsafe.Add(a, uint32(U)))
	bC = Fn6521(m, bA, b+28, bB, -2)
	a = m.M
	if bC != 0 {
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	x = bE
	y = bD
t:
	if uint32(y) <= uint32(x) {
		goto q
	}
	z = y - x
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if R^2147483647 < z {
		goto Y
	}
	if R+z < 9 {
		goto W
	}
Y:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	au = *(*int32)(unsafe.Add(a, uint32(b)+32))
	av = y - au
	bH = 0
	bI = m.G0
	aw = 32
	f = bI - aw
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f+16))) = av
	*(*int32)(unsafe.Add(a, uint32(f+20))) = 16785954
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bH
	bJ = *(*int32)(unsafe.Add(a, _consts[55]))
	A = Fn867(m, bJ, 16835669, f)
	a = m.M
	m.G0 = f + aw
	if A == 0 {
		goto d
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[55]))
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, bM, bL, A)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay != 0 {
		goto d
	}
	Fn2144(m, A)
	a = m.M
	goto d
o:
	by = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = bz
	K = by
	goto n
D:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+77))))
	if bQ != aD {
		g = e
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bR != S {
		goto Z
	}
	aH = e
aa:
	bS = Fn3040(m, aH)
	a = m.M
	g = bS
	goto j
Z:
	aE = Fn3041(m, e, S)
	a = m.M
	if aE != 0 {
		aH = aE
		goto aa
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto u
	}
	Fn2144(m, e)
	a = m.M
u:
	g = 0
	goto j
}
func Fn6938(m *base.Module, l0 int32) int32 {
	a := m.M
	var bL, c, g, bM, al, am, h, bN, an, ao, i, bO, ap, aq, j, bP int32
	var ar, as, k, bQ, at, au, l, bR, av, aw, n, bS, ax, ay, o, bT int32
	var az, aA, p, bU, aB, aC, q, bV, aD, aE, r, bW, aF, aG, s, bX int32
	var aH, aI, t, bY, aJ, aK, u, bZ, aL, aM, v, b0, aN, aO, w, b1 int32
	var aP, aQ, x, b2, aR, aS, y, b3, aT, aU, z, b4, aV, aW, A, b5 int32
	var aX, aY, B, b6, aZ, a0, C, b7, a1, a2, D, b8, a3, a4, E, b9 int32
	var a5, a6, F, ca, a7, a8, G, cb, a9, ba, H, cc, bb, bc, I, cd int32
	var bd, be, J, ce, bf, bg, K, cf, bh, bi, L, cg, bj, bk, N, ch int32
	var bl, bm, O, ci, bn, bo, P, cj, bp, bq, br, ck, cl, d, ab, cm int32
	var e, bs, cn, ac, co, cp, cq, ad, bt, bu, cr, Q, ae, bv, bw, T int32
	var af, cs, f, bx, ct, ag, cu, cv, cw, ah, by, bz, cx, R, ai, bA int32
	var bB, U, aj, cy, cz, cA, V, W, X, cB, Y, cC, bC, cD, Z, bD int32
	var bE, bF, bG, aa, cE, S, cF, bH, bI, ak, bJ, bK, cG, b int32
	var cH int64
	_, _ = cB, cG
	bL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cH = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(bL))) = cH
	c = -1
	g = Fn1648(m, 65)
	a = m.M
	bM = Fn4654(m, l0, 16988765, g)
	a = m.M
	if g == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
b:
	if bM < 0 {
		b = c
		goto a
	}
	h = Fn1648(m, 1)
	a = m.M
	bN = Fn4654(m, l0, 16984131, h)
	a = m.M
	if h == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	if bN < 0 {
		b = c
		goto a
	}
	i = Fn1648(m, 2)
	a = m.M
	bO = Fn4654(m, l0, 16971654, i)
	a = m.M
	if i == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
d:
	if bO < 0 {
		b = c
		goto a
	}
	j = Fn1648(m, 3)
	a = m.M
	bP = Fn4654(m, l0, 16971879, j)
	a = m.M
	if j == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto e
	}
	Fn2144(m, j)
	a = m.M
e:
	if bP < 0 {
		b = c
		goto a
	}
	k = Fn1648(m, 4)
	a = m.M
	bQ = Fn4654(m, l0, 16986596, k)
	a = m.M
	if k == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto f
	}
	Fn2144(m, k)
	a = m.M
f:
	if bQ < 0 {
		b = c
		goto a
	}
	l = Fn1648(m, 5)
	a = m.M
	bR = Fn4654(m, l0, 16984575, l)
	a = m.M
	if l == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto g
	}
	Fn2144(m, l)
	a = m.M
g:
	if bR < 0 {
		b = c
		goto a
	}
	n = Fn1648(m, 6)
	a = m.M
	bS = Fn4654(m, l0, 16971577, n)
	a = m.M
	if n == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto h
	}
	Fn2144(m, n)
	a = m.M
h:
	if bS < 0 {
		b = c
		goto a
	}
	o = Fn1648(m, 6)
	a = m.M
	bT = Fn4654(m, l0, 16971484, o)
	a = m.M
	if o == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		goto i
	}
	Fn2144(m, o)
	a = m.M
i:
	if bT < 0 {
		b = c
		goto a
	}
	p = Fn1648(m, 8)
	a = m.M
	bU = Fn4654(m, l0, 16990568, p)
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
	Fn2144(m, p)
	a = m.M
j:
	if bU < 0 {
		b = c
		goto a
	}
	q = Fn1648(m, 9)
	a = m.M
	bV = Fn4654(m, l0, 16986588, q)
	a = m.M
	if q == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto k
	}
	Fn2144(m, q)
	a = m.M
k:
	if bV < 0 {
		b = c
		goto a
	}
	r = Fn1648(m, 7)
	a = m.M
	bW = Fn4654(m, l0, 16977331, r)
	a = m.M
	if r == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto l
	}
	Fn2144(m, r)
	a = m.M
l:
	if bW < 0 {
		b = c
		goto a
	}
	s = Fn1648(m, 11)
	a = m.M
	bX = Fn4654(m, l0, 16970010, s)
	a = m.M
	if s == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto m
	}
	Fn2144(m, s)
	a = m.M
m:
	if bX < 0 {
		b = c
		goto a
	}
	t = Fn1648(m, 31)
	a = m.M
	bY = Fn4654(m, l0, 16977273, t)
	a = m.M
	if t == 0 {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto n
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto n
	}
	Fn2144(m, t)
	a = m.M
n:
	if bY < 0 {
		b = c
		goto a
	}
	u = Fn1648(m, 13)
	a = m.M
	bZ = Fn4654(m, l0, 16990554, u)
	a = m.M
	if u == 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto o
	}
	Fn2144(m, u)
	a = m.M
o:
	if bZ < 0 {
		b = c
		goto a
	}
	v = Fn1648(m, 14)
	a = m.M
	b0 = Fn4654(m, l0, 16985922, v)
	a = m.M
	if v == 0 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto p
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto p
	}
	Fn2144(m, v)
	a = m.M
p:
	if b0 < 0 {
		b = c
		goto a
	}
	w = Fn1648(m, 15)
	a = m.M
	b1 = Fn4654(m, l0, 16985945, w)
	a = m.M
	if w == 0 {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		goto q
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	if aQ != 0 {
		goto q
	}
	Fn2144(m, w)
	a = m.M
q:
	if b1 < 0 {
		b = c
		goto a
	}
	x = Fn1648(m, 10)
	a = m.M
	b2 = Fn4654(m, l0, 17002110, x)
	a = m.M
	if x == 0 {
		goto r
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto r
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		goto r
	}
	Fn2144(m, x)
	a = m.M
r:
	if b2 < 0 {
		b = c
		goto a
	}
	y = Fn1648(m, 12)
	a = m.M
	b3 = Fn4654(m, l0, 17001472, y)
	a = m.M
	if y == 0 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto s
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto s
	}
	Fn2144(m, y)
	a = m.M
s:
	if b3 < 0 {
		b = c
		goto a
	}
	z = Fn1648(m, 17)
	a = m.M
	b4 = Fn4654(m, l0, 16991941, z)
	a = m.M
	if z == 0 {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto t
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto t
	}
	Fn2144(m, z)
	a = m.M
t:
	if b4 < 0 {
		b = c
		goto a
	}
	A = Fn1648(m, 30)
	a = m.M
	b5 = Fn4654(m, l0, 16978980, A)
	a = m.M
	if A == 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto u
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto u
	}
	Fn2144(m, A)
	a = m.M
u:
	if b5 < 0 {
		b = c
		goto a
	}
	B = Fn1648(m, 29)
	a = m.M
	b6 = Fn4654(m, l0, 16984888, B)
	a = m.M
	if B == 0 {
		goto v
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto v
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto v
	}
	Fn2144(m, B)
	a = m.M
v:
	if b6 < 0 {
		b = c
		goto a
	}
	C = Fn1648(m, 23)
	a = m.M
	b7 = Fn4654(m, l0, 16988338, C)
	a = m.M
	if C == 0 {
		goto w
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto w
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto w
	}
	Fn2144(m, C)
	a = m.M
w:
	if b7 < 0 {
		b = c
		goto a
	}
	D = Fn1648(m, 28)
	a = m.M
	b8 = Fn4654(m, l0, 16988056, D)
	a = m.M
	if D == 0 {
		goto x
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto x
	}
	Fn2144(m, D)
	a = m.M
x:
	if b8 < 0 {
		b = c
		goto a
	}
	E = Fn1648(m, 29)
	a = m.M
	b9 = Fn4654(m, l0, 16986580, E)
	a = m.M
	if E == 0 {
		goto y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	if a6 != 0 {
		goto y
	}
	Fn2144(m, E)
	a = m.M
y:
	if b9 < 0 {
		b = c
		goto a
	}
	F = Fn1648(m, 19)
	a = m.M
	ca = Fn4654(m, l0, 16984181, F)
	a = m.M
	if F == 0 {
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto z
	}
	Fn2144(m, F)
	a = m.M
z:
	if ca < 0 {
		b = c
		goto a
	}
	G = Fn1648(m, 20)
	a = m.M
	cb = Fn4654(m, l0, 16984138, G)
	a = m.M
	if G == 0 {
		goto A
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		goto A
	}
	Fn2144(m, G)
	a = m.M
A:
	if cb < 0 {
		b = c
		goto a
	}
	H = Fn1648(m, 18)
	a = m.M
	cc = Fn4654(m, l0, 16971613, H)
	a = m.M
	if H == 0 {
		goto B
	}
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		goto B
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bc
	if bc != 0 {
		goto B
	}
	Fn2144(m, H)
	a = m.M
B:
	if cc < 0 {
		b = c
		goto a
	}
	I = Fn1648(m, 21)
	a = m.M
	cd = Fn4654(m, l0, 16985613, I)
	a = m.M
	if I == 0 {
		goto C
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		goto C
	}
	Fn2144(m, I)
	a = m.M
C:
	if cd < 0 {
		b = c
		goto a
	}
	J = Fn1648(m, 22)
	a = m.M
	ce = Fn4654(m, l0, 16970206, J)
	a = m.M
	if J == 0 {
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto D
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bg
	if bg != 0 {
		goto D
	}
	Fn2144(m, J)
	a = m.M
D:
	if ce < 0 {
		b = c
		goto a
	}
	K = Fn1648(m, 26)
	a = m.M
	cf = Fn4654(m, l0, 16985912, K)
	a = m.M
	if K == 0 {
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto E
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto E
	}
	Fn2144(m, K)
	a = m.M
E:
	if cf < 0 {
		b = c
		goto a
	}
	L = Fn1648(m, 27)
	a = m.M
	cg = Fn4654(m, l0, 16989005, L)
	a = m.M
	if L == 0 {
		goto F
	}
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	if bk != 0 {
		goto F
	}
	Fn2144(m, L)
	a = m.M
F:
	if cg < 0 {
		b = c
		goto a
	}
	N = Fn1648(m, 24)
	a = m.M
	ch = Fn4654(m, l0, 16970198, N)
	a = m.M
	if N == 0 {
		goto G
	}
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bm
	if bm != 0 {
		goto G
	}
	Fn2144(m, N)
	a = m.M
G:
	if ch < 0 {
		b = c
		goto a
	}
	O = Fn1648(m, 25)
	a = m.M
	ci = Fn4654(m, l0, 16968426, O)
	a = m.M
	if O == 0 {
		goto H
	}
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bn {
		goto H
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bo
	if bo != 0 {
		goto H
	}
	Fn2144(m, O)
	a = m.M
H:
	if ci < 0 {
		b = c
		goto a
	}
	P = Fn1648(m, 16)
	a = m.M
	cj = Fn4654(m, l0, 16971869, P)
	a = m.M
	if P == 0 {
		goto I
	}
	bp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bp {
		goto I
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bq
	if bq != 0 {
		goto I
	}
	Fn2144(m, P)
	a = m.M
I:
	if cj < 0 {
		b = c
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if br == 20198044 {
		goto N
	}
	ck = Fn2627(m, br, 20198044)
	a = m.M
	if ck != 0 {
		goto N
	}
	Fn4147(m, 16960855, 833)
	a = m.M
	d = 0
R:
	ab = *(*int32)(unsafe.Add(a, _consts[91]))
	cm = m.G0
	e = cm - 16
	m.G0 = e
	bs = Fn3052(m, 16986846)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bs
	if bs != 0 {
		goto S
	}
	T = -1
J:
	m.G0 = e + 16
	if T < 0 {
		b = c
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[92]))
	cs = m.G0
	f = cs - 16
	m.G0 = f
	bx = Fn3052(m, 16985683)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bx
	if bx != 0 {
		goto T
	}
	U = -1
K:
	m.G0 = f + 16
	if U < 0 {
		b = c
		goto a
	}
	aj = 0
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+8)))
	cA = *(*int32)(unsafe.Add(a, _consts[93]))
	if cz != cA {
		b = aj
		goto a
	}
	V = 20244232
	W = 1
U:
	X = Fn8062(m, W, 1913)
	a = m.M
	if X == 1914 {
		goto V
	}
	cB = Fn8062(m, W, X)
	a = m.M
V:
	Y = *(*int32)(unsafe.Add(a, uint32(V)))
	cC = *(*int32)(unsafe.Add(a, _consts[92]))
	if X == 1913 {
		goto W
	}
	bC = 20198636
X:
	cD = *(*int32)(unsafe.Add(a, _consts[91]))
	if X != 0 {
		goto Y
	}
	Z = cD
Z:
	bD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bD {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bD + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(V))) = Z
	if Y == 0 {
		goto L
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto L
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		goto L
	}
	Fn2144(m, Y)
	a = m.M
L:
	bG = W + 1
	if bG != 65 {
		V = V + 8
		W = bG
		goto U
	}
	aa = *(*int32)(unsafe.Add(a, _consts[94]))
	cE = *(*int32)(unsafe.Add(a, _consts[91]))
	if aa != cE {
		b = aj
		goto a
	}
	S = Fn3052(m, 16868349)
	a = m.M
	if S != 0 {
		goto ab
	}
	ak = 0
ac:
	if ak != 0 {
		goto ad
	}
	return -1
a:
	return b
N:
	cl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d = cl
	goto R
S:
	cn = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn3054(m, cn, e+12)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ac+87))))
	if co&32 != 0 {
		goto ae
	}
	if ac == 20193232 {
		goto af
	}
	cp = Fn2627(m, ac, 20193232)
	a = m.M
	if cp == 0 {
		goto ag
	}
af:
	cq = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cq, 16792923)
	a = m.M
	Q = -1
O:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bv {
		T = Q
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bw
	if bw != 0 {
		T = Q
		goto J
	}
	Fn2144(m, ae)
	a = m.M
	T = Q
	goto J
ae:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bt {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bt + 1
ah:
	bu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bu {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bu + 1
ai:
	cr = Fn1792(m, d, ad, ab)
	a = m.M
	Q = cr
	goto O
ag:
	Fn4147(m, 16960634, 2799)
	a = m.M
	Q = -1
	goto O
T:
	ct = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn3054(m, ct, f+12)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ag+87))))
	if cu&32 != 0 {
		goto aj
	}
	if ag == 20193232 {
		goto ak
	}
	cv = Fn2627(m, ag, 20193232)
	a = m.M
	if cv == 0 {
		goto al
	}
ak:
	cw = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cw, 16792923)
	a = m.M
	R = -1
P:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bA {
		U = R
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bB
	if bB != 0 {
		U = R
		goto K
	}
	Fn2144(m, ai)
	a = m.M
	U = R
	goto K
aj:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	by = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < by {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = by + 1
am:
	bz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bz {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bz + 1
an:
	cx = Fn1792(m, d, ah, af)
	a = m.M
	R = cx
	goto P
al:
	Fn4147(m, 16960634, 2799)
	a = m.M
	R = -1
	goto P
W:
	bC = cC
	goto X
Y:
	Z = bC
	goto Z
ad:
	*(*int32)(unsafe.Add(a, _consts[94])) = ak
	bJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bJ {
		goto Q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bK
	if bK != 0 {
		goto Q
	}
	Fn2144(m, aa)
	a = m.M
Q:
	cG = Fn8062(m, 2, 3498)
	a = m.M
	b = aj
	goto a
M:
	ak = cF
	goto ac
ab:
	cF = Fn504(m, d, S)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bI
	if bI != 0 {
		goto M
	}
	Fn2144(m, S)
	a = m.M
	goto M
}
func Fn7073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		K = 20198636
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
	ba = Fn7074(m, l0, b, K)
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
	ao = Fn4244(m, R, n, l2, p, 20478668, 3, 8, p, p, J)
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
	by = Fn1653(m, bw, s+12)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bz == 0 {
		t = by
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, bA, 16791302)
	a = m.M
	t = -1
o:
	m.G0 = s + 16
	if t != -1 {
		goto p
	}
	ap = 0
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bF = Fn1653(m, bD, u+12)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bG == 0 {
		v = bF
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, bH, 16791302)
	a = m.M
	v = -1
r:
	m.G0 = u + 16
	if v != -1 {
		goto s
	}
	as = 0
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bM = Fn1653(m, bK, w+12)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bN == 0 {
		x = bM
		goto u
	}
	bO = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, bO, 16791302)
	a = m.M
	x = -1
u:
	m.G0 = w + 16
	if x != -1 {
		goto v
	}
	av = 0
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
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
	q = 20198636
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
	cn = Fn6954(m, t, v, x, a0, a1, a4, a3, a2, aZ, l0)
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
	bk = Fn4136(m)
	a = m.M
	e = 0
g:
	if e != 0 {
		goto G
	}
	P = 0
	bp = *(*int32)(unsafe.Add(a, _consts[54]))
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*int32)(unsafe.Add(a, uint32(bq+88)))
	if aj == P {
		ak = P
		goto H
	}
	br = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = br
H:
	bs = Fn4118(m, ak, bp)
	a = m.M
	if bs == 0 {
		d = P
		goto a
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, bu, 17017500)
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
	Q = Fn7074(m, l0, e, K)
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
	Fn2144(m, e)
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
	bn = Fn740(m, ai, bm)
	a = m.M
	e = bn
	goto g
Q:
	bo = Fn3099(m, b, 0, 256)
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
	bS = Fn1653(m, aA, z+12)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bT == 0 {
		A = bS
		goto V
	}
	bU = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, bU, 16791302)
	a = m.M
	A = -1
V:
	m.G0 = z + 16
	if A != -1 {
		goto W
	}
	aB = 0
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bY = Fn1653(m, aF, B+12)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if bZ == 0 {
		C = bY
		goto Y
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, b0, 16791302)
	a = m.M
	C = -1
Y:
	m.G0 = B + 16
	if C != -1 {
		goto Z
	}
	aG = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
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
	ca = Fn1653(m, aQ, F+12)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if cb == 0 {
		G = ca
		goto ae
	}
	cc = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, cc, 16791302)
	a = m.M
	G = -1
ae:
	m.G0 = F + 16
	if G != -1 {
		goto af
	}
	aR = 0
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Y = 20198636
ai:
	cf = *(*int32)(unsafe.Add(a, uint32(c+32)))
	cg = m.G0
	I = cg - 16
	m.G0 = I
	ch = Fn1653(m, cf, I+12)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if ci == 0 {
		Z = ch
		goto aj
	}
	cj = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, cj, 16791302)
	a = m.M
	Z = -1
aj:
	m.G0 = I + 16
	if Z == -1 {
		goto ak
	}
	ck = Fn6954(m, t, v, x, f, g, r, H, Y, Z, l0)
	a = m.M
	d = ck
	goto a
ab:
	b3 = m.G0
	D = b3 - 16
	m.G0 = D
	b4 = Fn1653(m, aL, D+12)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if b5 == 0 {
		E = b4
		goto al
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, b6, 16791302)
	a = m.M
	E = -1
al:
	m.G0 = D + 16
	if E != -1 {
		goto am
	}
	aM = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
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
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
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
func Fn7094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aE = Fn4244(m, l1, l2, k, l3, 20478388, k, 2, k, k, b+52)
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
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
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
	ai = 16875490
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
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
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
	am = 16809669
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
	b3 = *(*int32)(unsafe.Add(a, uint32(p<<3)+uint32(_consts[97])))
	b4 = m.G0
	q = b4 - 48
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b
	a9 = q + 12
	Fn2994(m, a9)
	a = m.M
	b5 = Fn3065(m, a9, b3, b)
	a = m.M
	if -1 < b5 {
		goto v
	}
	Fn2998(m, q+12)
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
	bE = *(*int32)(unsafe.Add(a, _consts[6]))
	if v != 20198636 {
		goto B
	}
	aO = 16920033
C:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 17048727
	*(*int32)(unsafe.Add(a, uint32(h))) = 16802760
	bH = Fn4103(m, bE, 16847981, h)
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
	bm = *(*int32)(unsafe.Add(a, _consts[6]))
	if e != 20198636 {
		goto E
	}
	aG = 16920033
F:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16867139
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 17047761
	*(*int32)(unsafe.Add(a, uint32(g))) = 16802760
	bp = Fn4103(m, bm, 16847981, g)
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
	br = *(*int32)(unsafe.Add(a, _consts[6]))
	bs = Fn4103(m, br, 16942002, b+32)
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
	f = Fn3114(m, v, b+48)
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
	bP = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, bP, 16867040)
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
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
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
	aq = 16841831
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
	as = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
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
	au = 16846167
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
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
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
	ay = 16846121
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
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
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
	aC = 16845997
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
	bT = *(*int32)(unsafe.Add(a, _consts[10]))
	bU = Fn4103(m, bT, 16911990, a6)
	a = m.M
	d = a6
	goto a
Z:
	a7 = 4
	goto aa
v:
	b6 = Fn3011(m, q+12)
	a = m.M
	j = b6
	goto w
x:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	b9 = Fn7031(m, b+64, 16999354, b8, l0)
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
	Fn2144(m, j)
	a = m.M
	d = u
	goto a
af:
	bc = b + 64
	bd = Fn12685(m, bc)
	a = m.M
	if -1 < bd {
		goto ag
	}
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, cb, 16900328)
	a = m.M
	r = ca
ah:
	Fn3176(m, b+60, r)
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
	Fn2144(m, r)
	a = m.M
l:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = cd
	goto a
ag:
	be = 0
	cc = Fn3050(m, bc, bd, 1, be, be)
	a = m.M
	r = cc
	goto ah
}
func Fn7605(m *base.Module, l0 int32) int32 {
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
	d = 20309452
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
	Fn2144(m, W)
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
	g = 20309452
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
	Fn2144(m, c)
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
		Fn4147(m, 16960884, 40)
		a = m.M
		d = 0
		goto c
	}
	if 20 < uint32(b) {
		goto F
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[16]))
	o = bc + b<<3
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[51])))
	if p == bb {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[51]))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[52]))) = be + -1
	Fn2197(m, p)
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
	aa = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Y = Fn4137(m)
	a = m.M
	if Y != 0 {
		l = Y
		goto H
	}
	goto j
i:
	X = Fn4222(m, 20216096, b)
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
	aH = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn4147(m, 16960884, 40)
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
	ay = *(*int32)(unsafe.Add(a, _consts[16]))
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
	bn = *(*int32)(unsafe.Add(a, _consts[16]))
	r = bn + b<<3
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[51])))
	if s == bm {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[51]))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[52]))) = bp + -1
	Fn2197(m, s)
	a = m.M
	H = s
	goto m
R:
	ar = Fn4137(m)
	a = m.M
	if ar != 0 {
		i = ar
		goto l
	}
	goto k
e:
	aq = Fn4222(m, 20216096, b)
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
func Fn7644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = Fn4244(m, l1, l2, q, l3, 20493384, S, S, q, q, e)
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
	bh = Fn1653(m, bf, v+12)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if bi == 0 {
		D = bh
		goto t
	}
	bj = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, bj, 16791302)
	a = m.M
	D = -1
t:
	m.G0 = v + 16
	if D != -1 {
		goto g
	}
	U = 0
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bp = *(*int32)(unsafe.Add(a, _consts[6]))
	if r != 20198636 {
		goto w
	}
	X = 16920033
x:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16788568
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 17048647
	*(*int32)(unsafe.Add(a, uint32(h))) = 16925345
	bs = Fn4103(m, bp, 16847981, h)
	a = m.M
	m.G0 = h + 16
	c = 0
	goto a
v:
	bt = *(*int32)(unsafe.Add(a, uint32(g+12)))
	f = Fn507(m, bt)
	a = m.M
	if f == 0 {
		goto y
	}
	if f != 0 {
		goto z
	}
	Fn4147(m, 16960771, 714)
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
	Fn2144(m, f)
	a = m.M
j:
	if y != -1 {
		al = y
		goto k
	}
y:
	ai = 0
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bG = *(*int32)(unsafe.Add(a, _consts[6]))
	if i != 20198636 {
		goto E
	}
	am = 16920033
F:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16798665
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 17042454
	*(*int32)(unsafe.Add(a, uint32(j))) = 16925345
	bJ = Fn4103(m, bG, 16847981, j)
	a = m.M
	m.G0 = j + 16
	c = 0
	goto a
z:
	bu = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu+87))))
	if bv&1 == 0 {
		bw = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, bw, 16951298)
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
	bA = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, bA, 16803312)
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
	bN = *(*int32)(unsafe.Add(a, _consts[6]))
	if k != 20198636 {
		goto J
	}
	ao = 16920033
K:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16924954
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 17047739
	*(*int32)(unsafe.Add(a, uint32(l))) = 16925345
	bQ = Fn4103(m, bN, 16847981, l)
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
	Fn4147(m, 16961392, 2056)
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
	Fn4147(m, 16960771, 763)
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
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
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
	s = Fn4221(m, (bS+bT*o+ap)&-4, (int32(uint32(aq)>>14)&1+base.B2i32(aq&24 != G))<<(uint(ap)%32))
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
	Fn2197(m, s)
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
		bX = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, bX, 16951298)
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
		bZ = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4116(m, bZ, 16791257)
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
	b1 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, b1, 16900796)
	a = m.M
	goto e
Y:
	aJ = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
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
	aD = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn2144(m, b)
	a = m.M
	c = bd
	goto a
aa:
	if d != 20198636 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b+36))) = -1
	aO = *(*int32)(unsafe.Add(a, _consts[102]))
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
	cr = Fn7646(m, Q, ba, a9)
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
	Fn2144(m, b)
	a = m.M
r:
	c = 0
	goto a
ai:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if cm == 0 {
		goto aj
	}
	Fn515(m, e+28)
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
	cf = Fn516(m, d, B, P)
	a = m.M
	if cf == P {
		goto ak
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+12)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ch
	ci = *(*int32)(unsafe.Add(a, _consts[6]))
	cj = Fn4103(m, ci, 17044730, C)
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
	cl = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, cl, 16986343)
	a = m.M
	Fn515(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	u = a0
	goto c
b:
	R = 0
	cs = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4116(m, cs, 16934715)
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
func Fn7674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aH = Fn4244(m, l1, l2, y, l3, 20494428, 1, 3, y, y, b)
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
	bc = Fn2362(m, bb<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+112))) = bc
	if bc != 0 {
		goto Q
	}
P:
	c1 = Fn4137(m)
	a = m.M
k:
	bk = b + 112
	c5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	Fn2365(m, c5)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(bk))) = Q
	bl = b + 32
	c6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if c6 == Q {
		ao = Q
		goto w
	}
	Fn515(m, bl)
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
	R = *(*int32)(unsafe.Add(a, _consts[16]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[103])))
	if S == bm {
		goto R
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[103]))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[104]))) = c8 + -1
	Fn2197(m, S)
	a = m.M
	p = S
S:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = 0
	bo = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn515(m, cs)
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
	Fn2144(m, ac)
	a = m.M
l:
	cv = b + 116
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	if cw == 0 {
		goto W
	}
	Fn2365(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
W:
	*(*int64)(unsafe.Add(a, uint32(b+120))) = 0
	cx = b + 112
	ej = *(*int32)(unsafe.Add(a, uint32(cx)))
	Fn2365(m, ej)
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
	Fn2365(m, aF)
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
	Fn2365(m, aG)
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
	k = Fn507(m, cQ)
	a = m.M
	if k == 0 {
		goto ad
	}
	if k != 0 {
		goto ae
	}
	Fn4147(m, 16960771, 714)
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
	Fn2144(m, k)
	a = m.M
z:
	if N != -1 {
		u = N
		v = ai
		goto j
	}
ad:
	a7 = 0
	cY = *(*int32)(unsafe.Add(a, _consts[0]))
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
	j = Fn507(m, aJ)
	a = m.M
	if j == 0 {
		goto ai
	}
	if j != 0 {
		goto aj
	}
	Fn4147(m, 16960771, 714)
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
	Fn2144(m, j)
	a = m.M
C:
	if J != -1 {
		ah = J
		goto D
	}
ai:
	aU = 0
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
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
		cJ = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, cJ, 16951298)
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
	cN = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, cN, 16803312)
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
		cT = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, cT, 16951298)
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
	cX = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, cX, 16803312)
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
	O = Fn7645(m, c, n+12, n+8, n+4, bd)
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
		c2 = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, c2, 16800646)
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
	c3 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, c3, 16800697)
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
	bn = Fn4220(m, 20187664)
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
	Fn2365(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	by = dc
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = by
	bz = Fn7670(m, b+12, l0+44)
	a = m.M
	bA = 0
	dd = *(*int32)(unsafe.Add(a, _consts[0]))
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
	dh = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4116(m, dh, 16920629)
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
	Fn2144(m, e)
	a = m.M
	t = aD
	goto e
aI:
	eh = *(*int32)(unsafe.Add(a, _consts[105]))
	Fn4116(m, eh, 16954829)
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
	h = 20309452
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
	if c == 20198636 {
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
	if dY != 20154224 {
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
	Fn2144(m, h)
	a = m.M
	goto a
aH:
	df = *(*int32)(unsafe.Add(a, _consts[0]))
	dg = Fn1132(m, df)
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
	Fn2144(m, d)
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
	if c == 20198636 {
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
	if dD != 20154224 {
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
	if dl != 20154224 {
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
	dt = Fn3182(m, c)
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
	do = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, do, 16907759)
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
		r = dp*24 + 20268852
		goto g
	}
aZ:
	if l == 0 {
		r = 20268832
		goto g
	}
	if !(uint32(l) < 2147483631) {
		dq = 0
		dr = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4116(m, dr, 16928966)
		a = m.M
		r = dq
		goto g
	}
	q = Fn2372(m, l+17)
	a = m.M
	if q == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 20154224
	bF = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < bF {
		goto a1
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = bF + 1
a1:
	Fn2197(m, q)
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
	bG = Fn4137(m)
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
	dv = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, dv, 16929449)
	a = m.M
	s = du
	goto f
a6:
	bH = 20275416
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
	bM = bL*24 + 20302276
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
	dz = Fn3056(m, bR, bS+bR*f, A)
	a = m.M
	W = dz
	goto i
a8:
	dw = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bI = dw
	goto a9
ba:
	x = Fn3042(m, A, 127)
	a = m.M
	if x != 0 {
		goto be
	}
	s = 0
	goto f
bb:
	bM = bL<<5 + 20301252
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
	if dI != 20154224 {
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
	dG = Fn3181(m, c, bY, bY)
	a = m.M
	g = dG
	goto c
I:
	dF = Fn740(m, dC, 0)
	a = m.M
	g = dF
	goto c
aW:
	*(*int32)(unsafe.Add(a, uint32(c))) = bX + 1
	g = c
	goto c
bk:
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, dN, 17015211)
	a = m.M
	goto bj
bl:
	dL = Fn3181(m, c, B, X)
	a = m.M
	g = dL
	goto c
t:
	dK = Fn740(m, av+B, X-B)
	a = m.M
	g = dK
	goto c
bm:
	*(*int32)(unsafe.Add(a, uint32(c))) = b0 + 1
	g = c
	goto c
aM:
	if !(-1 < o) {
		Fn4147(m, 16960884, 40)
		a = m.M
		h = 0
		goto o
	}
	if 20 < uint32(o) {
		goto bn
	}
	dO = 0
	dP = *(*int32)(unsafe.Add(a, _consts[16]))
	Y = dP + o<<3
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[51])))
	if Z == dO {
		goto K
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[51]))) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[52]))) = dR + -1
	Fn2197(m, Z)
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
	b4 = *(*int32)(unsafe.Add(a, _consts[16]))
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
	b2 = Fn4137(m)
	a = m.M
	if b2 != 0 {
		C = b2
		goto bp
	}
	goto L
K:
	b1 = Fn4222(m, 20216096, o)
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
	if d3 != 20154224 {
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
	d1 = Fn3181(m, c, ch, ch)
	a = m.M
	i = d1
	goto b
E:
	d0 = Fn740(m, dX, 0)
	a = m.M
	i = d0
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(c))) = cg + 1
	i = c
	goto b
bu:
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, d8, 17015211)
	a = m.M
	goto bt
bv:
	d6 = Fn3181(m, c, D, aa)
	a = m.M
	i = d6
	goto b
u:
	d5 = Fn740(m, aA+D, aa-D)
	a = m.M
	i = d5
	goto b
bw:
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
	i = c
	goto b
F:
	Fn4147(m, 16960581, 569)
	a = m.M
	aC = -1
	goto G
aT:
	ee = Fn1566(m, e, d)
	a = m.M
	aC = ee
	goto G
}
func Fn8107(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ay, az, i, aA, B, j, e, C, k, aB, D, l, E, F, G, aC int32
	var H, aD, aE, I, aF, J, n, K, o, aG, L, p, q, N, O, aH int32
	var P, aI, aJ, Q, R, b, f, aK, r, s, S, T, U, aL, V, aM int32
	var aN, W, X, Y, t, Z, g, aa, ab, ac, ad, u, ae, v, af, w int32
	var ag, ah, aO, ai, aP, aQ, aj, ak, c, x, aR, y, z, al, am, an int32
	var aS, ao, aT, aU, ap, aV, aW, d, aq, ar, aX, h, A, aY, as, at int32
	var au, av, aZ, aw, a0, a1, ax, a2 int32
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	if ay != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109])))
	h = az
c:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1026)))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1024)))
	at = int32(int64(aY) | int64(as<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))) = uint16(at)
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
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(aw+a0))) = uint8(a1)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109])))
	a2 = int32(uint32(as) >> (uint(16-ax) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109]))) = A + ax + -16
	return
b:
	i = 0
e:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	B = aA + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if e != 0 {
		goto f
	}
	C = l1 + j<<2
	k = int32(*(*uint16)(unsafe.Add(a, uint32(C)+2)))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109])))
	E = int32(int64(aB) | int64(D<<(uint(l)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))) = uint16(E)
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
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(H+aD))) = uint8(aE)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109])))
	aF = int32(uint32(D) >> (uint(16-I) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))) = uint16(aF)
	d = k + I + -16
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109]))) = d
	aq = d
h:
	ar = i + 3
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	if uint32(ar) < uint32(aX) {
		i = ar
		goto e
	}
	h = aq
	goto c
f:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[107]))))
	n = J << 2
	K = l1 + n
	o = int32(*(*uint16)(unsafe.Add(a, uint32(K)+1030)))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K)+1028)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109])))
	q = int32(int64(aG) | int64(L<<(uint(p)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))) = uint16(q)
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
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(P+aI))) = uint8(aJ)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109])))
	R = int32(uint32(L) >> (uint(16-Q) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))) = uint16(R)
	b = o + Q + -16
	f = R
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109]))) = b
	if uint32((J+-28)&255) < 236 {
		g = b
		aa = f
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111])))
	r = j - aK
	s = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[112])))
	if b <= 16-s {
		goto l
	}
	S = int32(int64(f) | int64(r<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))) = uint16(S)
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = T + U
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(T+aL))) = uint8(S)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = V + U
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(V+aM))) = uint8(aN)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109])))
	X = int32(uint32(r&65535) >> (uint(16-W) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))) = uint16(X)
	t = s + W + -16
	Z = X
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109]))) = t
	g = t
	aa = Z
k:
	ab = e + -1
	if uint32(e) < 257 {
		goto n
	}
	ac = int32(uint32(ab)>>7) + 19564320
o:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	u = ad << 2
	ae = l2 + u
	v = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+2)))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	w = int32(int64(aa) | int64(af<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))) = uint16(w)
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
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(ai+aP))) = uint8(aQ)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109])))
	ak = int32(uint32(af) >> (uint(16-aj) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))) = uint16(ak)
	c = v + aj + -16
	x = ak
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109]))) = c
	if uint32(ad) < 4 {
		aq = c
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[113])))
	y = ab - aR
	z = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[114])))
	if c <= 16-z {
		goto r
	}
	al = int32(int64(x) | int64(y<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))) = uint16(al)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = am + an
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(am+aS))) = uint8(al)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ao + an
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(ao+aT))) = uint8(aU)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109])))
	aV = int32(uint32(y&65535) >> (uint(16-ap) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))) = uint16(aV)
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
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))) = uint16(Y)
	t = s + b
	Z = Y
	goto m
n:
	ac = e + 19564063
	goto o
p:
	c = g + v
	x = w
	goto q
r:
	aW = int32(int64(x) | int64(y<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))) = uint16(aW)
	d = z + c
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109]))) = h + A
	return
}
func Fn8165(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
			Fn8143(m, u, b)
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
	Fn8143(m, b+64, b)
	a = m.M
	if uint32(j) < 112 {
	} else {
		Fn8143(m, b+192, b)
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
func Fn8171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f8, b, dl, dm, dn, do, f9, ga, dp, a0, gb, dq, k, R, S, a1 int32
	var dr, l, n, o, p, T, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, a2, q, gc, ds, dt, gd, du int32
	var dv, dw, dx, dy, dz, a3, dA, dB, dC, dD, dE, r, s, t, u, U int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, a4, v, ge, dF, dG, gf, dH, dI, dJ, dK, aZ, f, dL int32
	var g, dM, h, dN, i, dO, j, dP, w, dQ, x, dR, y, dS, z, dT int32
	var A, dU, B, dV, C, dW, D, dX, E, dY, F, a5, G, dZ, H, d0 int32
	var I, d1, J, d2, K, d3, L, d4, N, d5, O, d6, P, d7, d8, a6 int32
	var Q, gg, d9, ea, gh, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et int32
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy int64
	var gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, eu, gJ, gK, gL, gM, gN int64
	var ev, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2 int64
	var g3, g4, g5, g6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, ew, ex, ey, ez, V, W, eA int64
	var eB, eC, X, eD, eE, eF, Y, Z, aa, eG, g7, g8, g9, ha, bs, bt int64
	var bu, c, bv, bw, bx, by, bz, eH, bA, eI, bB, eJ, eK, eL, bC, bD int64
	var bE, bF, bG, eM, eN, eO, eP, eQ, bH, bI, bJ, bK, bL, eR, eS, eT int64
	var eU, eV, bM, bN, bO, bP, bQ, eW, eX, eY, eZ, e0, hb, e1, hc, hd int64
	var he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht int64
	var hu, hv, hw, hx, hy, hz, hA, hB, hC, e2, hD, hE, hF, hG, hH, e3 int64
	var hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX int64
	var hY, hZ, h0, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var b4, b5, b6, b7, b8, b9, ca, cb, e4, e5, e6, e7, ab, ac, e8, e9 int64
	var fa, ad, fb, fc, fd, ae, af, ag, fe, h1, h2, h3, h4, cc, cd, ce int64
	var d, cf, cg, ch, ci, cj, ff, ck, fg, cl, fh, fi, fj, cm, cn, co int64
	var cp, cq, fk, fl, fm, fn, fo, cr, cs, ct, cu, cv, fp, fq, fr, fs int64
	var ft, cw, cx, cy, cz, cA, fu, fv, fw, fx, fy, h5, fz, h6, h7, h8 int64
	var h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip int64
	var iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF int64
	var iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV int64
	var iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb int64
	var jc, jd, je, jf, jg, jh, ji, jj, jk, fA, jl, jm, jn, jo, jp, fB int64
	var jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF int64
	var jG, jH, jI, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, fC, fD, fE, fF, ah, ai, fG, fH int64
	var fI, aj, fJ, fK, fL, ak, al, am, fM, jJ, jK, jL, jM, cW, cX, cY int64
	var e, cZ, c0, c1, c2, c3, fN, c4, fO, c5, fP, fQ, fR, c6, c7, c8 int64
	var c9, da, fS, fT, fU, fV, fW, db, dc, dd, de, df, fX, fY, fZ, f0 int64
	var f1, dg, dh, di, dj, dk, f2, f3, f4, f5, f6, jN, f7 int64
	_ = gb
	f8 = m.G0
	b = f8 - 528
	m.G0 = b
	dl = b + 160
	switch l0 + -8 {
	case 0, 5:
		goto c
	case 1:
		k = 144
		R = dl
		S = dl
		goto a
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961452
	f9 = *(*int32)(unsafe.Add(a, _consts[3]))
	ga = m.G0
	dp = 16
	a0 = ga - dp
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = b
	gb = Fn12717(m, f9, 17055801, b)
	a = m.M
	m.G0 = a0 + dp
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
	if l0&254 == 12 {
		goto g
	}
	a1 = 6
h:
	if l3 != k {
		goto i
	}
	dr = 0
	base.MemoryFill(m, b+272, dr, int32(256))
	if l3 == dr {
		goto j
	}
	base.MemoryCopy(m, b+272, l2, l3)
j:
	gi = *(*int64)(unsafe.Add(a, uint32(b+320)))
	gj = *(*int64)(unsafe.Add(a, uint32(b+328)))
	gk = *(*int64)(unsafe.Add(a, uint32(b+336)))
	gl = *(*int64)(unsafe.Add(a, uint32(b+344)))
	gm = *(*int64)(unsafe.Add(a, uint32(b+352)))
	gn = *(*int64)(unsafe.Add(a, uint32(b+360)))
	gp = *(*int64)(unsafe.Add(a, uint32(b+368)))
	gq = *(*int64)(unsafe.Add(a, uint32(b+376)))
	gr = *(*int64)(unsafe.Add(a, uint32(b+384)))
	gs = *(*int64)(unsafe.Add(a, uint32(b+392)))
	gt = *(*int64)(unsafe.Add(a, uint32(b+400)))
	gu = *(*int64)(unsafe.Add(a, uint32(b+408)))
	gv = *(*int64)(unsafe.Add(a, uint32(b+416)))
	gw = *(*int64)(unsafe.Add(a, uint32(b+424)))
	gx = *(*int64)(unsafe.Add(a, uint32(b+432)))
	gy = *(*int64)(unsafe.Add(a, uint32(b+440)))
	gz = *(*int64)(unsafe.Add(a, uint32(b+448)))
	gA = *(*int64)(unsafe.Add(a, uint32(b+456)))
	gB = *(*int64)(unsafe.Add(a, uint32(b+464)))
	gC = *(*int64)(unsafe.Add(a, uint32(b+312)))
	gD = *(*int64)(unsafe.Add(a, uint32(b+304)))
	gE = *(*int64)(unsafe.Add(a, uint32(b+296)))
	gF = *(*int64)(unsafe.Add(a, uint32(b+288)))
	gG = *(*int64)(unsafe.Add(a, uint32(b+280)))
	gH = *(*int64)(unsafe.Add(a, uint32(b+272)))
	gI = *(*int64)(unsafe.Add(a, uint32(l1)))
	eu = gH ^ gI
	*(*int64)(unsafe.Add(a, uint32(l1))) = eu
	l = l1 + 8
	gJ = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l))) = gG ^ gJ
	n = l1 + 16
	gK = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(n))) = gF ^ gK
	o = l1 + 24
	gL = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(o))) = gE ^ gL
	p = l1 + 32
	gM = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p))) = gD ^ gM
	T = l1 + 40
	gN = *(*int64)(unsafe.Add(a, uint32(T)))
	ev = gC ^ gN
	*(*int64)(unsafe.Add(a, uint32(T))) = ev
	an = l1 + 192
	gO = *(*int64)(unsafe.Add(a, uint32(an)))
	ao = l1 + 184
	gP = *(*int64)(unsafe.Add(a, uint32(ao)))
	ap = l1 + 176
	gQ = *(*int64)(unsafe.Add(a, uint32(ap)))
	aq = l1 + 168
	gR = *(*int64)(unsafe.Add(a, uint32(aq)))
	ar = l1 + 160
	gS = *(*int64)(unsafe.Add(a, uint32(ar)))
	as = l1 + 152
	gT = *(*int64)(unsafe.Add(a, uint32(as)))
	at = l1 + 144
	gU = *(*int64)(unsafe.Add(a, uint32(at)))
	au = l1 + 136
	gV = *(*int64)(unsafe.Add(a, uint32(au)))
	av = l1 + 128
	gW = *(*int64)(unsafe.Add(a, uint32(av)))
	aw = l1 + 120
	gX = *(*int64)(unsafe.Add(a, uint32(aw)))
	ax = l1 + 112
	gY = *(*int64)(unsafe.Add(a, uint32(ax)))
	ay = l1 + 104
	gZ = *(*int64)(unsafe.Add(a, uint32(ay)))
	az = l1 + 96
	g0 = *(*int64)(unsafe.Add(a, uint32(az)))
	aA = l1 + 88
	g1 = *(*int64)(unsafe.Add(a, uint32(aA)))
	aB = l1 + 80
	g2 = *(*int64)(unsafe.Add(a, uint32(aB)))
	aC = l1 + 72
	g3 = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = l1 + 64
	g4 = *(*int64)(unsafe.Add(a, uint32(aD)))
	aE = l1 + 56
	g5 = *(*int64)(unsafe.Add(a, uint32(aE)))
	aF = l1 + 48
	g6 = *(*int64)(unsafe.Add(a, uint32(aF)))
	a7 = gj ^ g5
	a8 = gk ^ g4
	a9 = gl ^ g3
	ba = gm ^ g2
	bb = gn ^ g1
	bc = gp ^ g0
	bd = gq ^ gZ
	be = gr ^ gY
	bf = gs ^ gX
	bg = gt ^ gW
	bh = gu ^ gV
	bi = gv ^ gU
	bj = gw ^ gT
	bk = gx ^ gS
	bl = gy ^ gR
	bm = gz ^ gQ
	bn = gA ^ gP
	bo = gB ^ gO
	bp = ev
	bq = gi ^ g6
	br = eu
	a2 = 0
k:
	ew = *(*int64)(unsafe.Add(a, uint32(p)))
	ex = a9 ^ ew ^ be ^ bj ^ bo
	ey = *(*int64)(unsafe.Add(a, uint32(l)))
	ez = bq ^ ey ^ bb ^ bg ^ bl
	V = 1
	W = ex ^ base.I64_rotl(ez, V)
	*(*int64)(unsafe.Add(a, uint32(ar))) = W ^ bk
	*(*int64)(unsafe.Add(a, uint32(aw))) = W ^ bf
	*(*int64)(unsafe.Add(a, uint32(aB))) = W ^ ba
	*(*int64)(unsafe.Add(a, uint32(T))) = W ^ bp
	*(*int64)(unsafe.Add(a, uint32(l1))) = W ^ br
	eA = *(*int64)(unsafe.Add(a, uint32(n)))
	eB = a7 ^ eA ^ bc ^ bh ^ bm
	eC = bp ^ br ^ ba ^ bf ^ bk
	X = base.I64_rotl(eB, V) ^ eC
	*(*int64)(unsafe.Add(a, uint32(aq))) = X ^ bl
	*(*int64)(unsafe.Add(a, uint32(av))) = X ^ bg
	*(*int64)(unsafe.Add(a, uint32(aA))) = X ^ bb
	*(*int64)(unsafe.Add(a, uint32(aF))) = X ^ bq
	eD = X ^ ey
	*(*int64)(unsafe.Add(a, uint32(l))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(o)))
	eF = a8 ^ eE ^ bd ^ bi ^ bn
	Y = base.I64_rotl(eF, V) ^ ez
	*(*int64)(unsafe.Add(a, uint32(ap))) = Y ^ bm
	*(*int64)(unsafe.Add(a, uint32(au))) = Y ^ bh
	*(*int64)(unsafe.Add(a, uint32(az))) = Y ^ bc
	*(*int64)(unsafe.Add(a, uint32(aE))) = Y ^ a7
	*(*int64)(unsafe.Add(a, uint32(n))) = Y ^ eA
	Z = base.I64_rotl(ex, V) ^ eB
	*(*int64)(unsafe.Add(a, uint32(ao))) = Z ^ bn
	*(*int64)(unsafe.Add(a, uint32(at))) = Z ^ bi
	*(*int64)(unsafe.Add(a, uint32(ay))) = Z ^ bd
	*(*int64)(unsafe.Add(a, uint32(aD))) = Z ^ a8
	*(*int64)(unsafe.Add(a, uint32(o))) = Z ^ eE
	aa = eF ^ base.I64_rotl(eC, V)
	*(*int64)(unsafe.Add(a, uint32(p))) = ew ^ aa
	*(*int64)(unsafe.Add(a, uint32(aC))) = aa ^ a9
	*(*int64)(unsafe.Add(a, uint32(ax))) = aa ^ be
	*(*int64)(unsafe.Add(a, uint32(as))) = aa ^ bj
	*(*int64)(unsafe.Add(a, uint32(an))) = bo ^ aa
	q = -96
	eG = eD
l:
	gc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[115])))
	ds = 3
	dt = l1 + gc<<(uint(ds)%32)
	g7 = *(*int64)(unsafe.Add(a, uint32(dt)))
	g8 = int64(*(*uint32)(unsafe.Add(a, uint32(q)+uint32(_consts[116]))))
	*(*int64)(unsafe.Add(a, uint32(dt))) = base.I64_rotl(eG, g8)
	gd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[117])))
	du = l1 + gd<<(uint(ds)%32)
	g9 = *(*int64)(unsafe.Add(a, uint32(du)))
	ha = int64(*(*uint32)(unsafe.Add(a, uint32(q)+uint32(_consts[118]))))
	*(*int64)(unsafe.Add(a, uint32(du))) = base.I64_rotl(g7, ha)
	dv = q + 8
	if dv != 0 {
		q = dv
		eG = g9
		goto l
	}
	bs = *(*int64)(unsafe.Add(a, uint32(p)))
	bt = *(*int64)(unsafe.Add(a, uint32(l)))
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	c = -1
	*(*int64)(unsafe.Add(a, uint32(p))) = bs ^ bt&(bu^c)
	bv = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bu&(bs^c) ^ bv
	bw = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(n))) = bs&(bv^c) ^ bw
	*(*int64)(unsafe.Add(a, uint32(l))) = bt ^ bv&(bw^c)
	bx = *(*int64)(unsafe.Add(a, uint32(aE)))
	by = *(*int64)(unsafe.Add(a, uint32(aF)))
	bz = *(*int64)(unsafe.Add(a, uint32(T)))
	eH = bx&(by^c) ^ bz
	*(*int64)(unsafe.Add(a, uint32(T))) = eH
	bA = *(*int64)(unsafe.Add(a, uint32(aD)))
	eI = by ^ bA&(bx^c)
	*(*int64)(unsafe.Add(a, uint32(aF))) = eI
	bB = *(*int64)(unsafe.Add(a, uint32(aC)))
	eJ = bx ^ bB&(bA^c)
	*(*int64)(unsafe.Add(a, uint32(aE))) = eJ
	eK = bA ^ bz&(bB^c)
	*(*int64)(unsafe.Add(a, uint32(aD))) = eK
	eL = bB ^ by&(bz^c)
	*(*int64)(unsafe.Add(a, uint32(aC))) = eL
	bC = *(*int64)(unsafe.Add(a, uint32(az)))
	bD = *(*int64)(unsafe.Add(a, uint32(ay)))
	bE = *(*int64)(unsafe.Add(a, uint32(ax)))
	bF = *(*int64)(unsafe.Add(a, uint32(aA)))
	bG = *(*int64)(unsafe.Add(a, uint32(aB)))
	eM = bE ^ bF&(bG^c)
	*(*int64)(unsafe.Add(a, uint32(ax))) = eM
	eN = bD ^ bG&(bE^c)
	*(*int64)(unsafe.Add(a, uint32(ay))) = eN
	eO = bC ^ bE&(bD^c)
	*(*int64)(unsafe.Add(a, uint32(az))) = eO
	eP = bF ^ bD&(bC^c)
	*(*int64)(unsafe.Add(a, uint32(aA))) = eP
	eQ = bG ^ bC&(bF^c)
	*(*int64)(unsafe.Add(a, uint32(aB))) = eQ
	bH = *(*int64)(unsafe.Add(a, uint32(au)))
	bI = *(*int64)(unsafe.Add(a, uint32(at)))
	bJ = *(*int64)(unsafe.Add(a, uint32(as)))
	bK = *(*int64)(unsafe.Add(a, uint32(av)))
	bL = *(*int64)(unsafe.Add(a, uint32(aw)))
	eR = bJ ^ bK&(bL^c)
	*(*int64)(unsafe.Add(a, uint32(as))) = eR
	eS = bI ^ bL&(bJ^c)
	*(*int64)(unsafe.Add(a, uint32(at))) = eS
	eT = bH ^ bJ&(bI^c)
	*(*int64)(unsafe.Add(a, uint32(au))) = eT
	eU = bK ^ bI&(bH^c)
	*(*int64)(unsafe.Add(a, uint32(av))) = eU
	eV = bL ^ bH&(bK^c)
	*(*int64)(unsafe.Add(a, uint32(aw))) = eV
	bM = *(*int64)(unsafe.Add(a, uint32(ap)))
	bN = *(*int64)(unsafe.Add(a, uint32(ao)))
	bO = *(*int64)(unsafe.Add(a, uint32(an)))
	bP = *(*int64)(unsafe.Add(a, uint32(aq)))
	bQ = *(*int64)(unsafe.Add(a, uint32(ar)))
	eW = bO ^ bP&(bQ^c)
	*(*int64)(unsafe.Add(a, uint32(an))) = eW
	eX = bN ^ bQ&(bO^c)
	*(*int64)(unsafe.Add(a, uint32(ao))) = eX
	eY = bM ^ bO&(bN^c)
	*(*int64)(unsafe.Add(a, uint32(ap))) = eY
	eZ = bP ^ bN&(bM^c)
	*(*int64)(unsafe.Add(a, uint32(aq))) = eZ
	e0 = bQ ^ bM&(bP^c)
	*(*int64)(unsafe.Add(a, uint32(ar))) = e0
	hb = *(*int64)(unsafe.Add(a, uint32(a2<<3)+uint32(_consts[115])))
	e1 = bu ^ (bw&(bt^c) ^ hb)
	*(*int64)(unsafe.Add(a, uint32(l1))) = e1
	dw = a2 + 1
	if dw != 24 {
		a7 = eJ
		a8 = eK
		a9 = eL
		ba = eQ
		bb = eP
		bc = eO
		bd = eN
		be = eM
		bf = eV
		bg = eU
		bh = eT
		bi = eS
		bj = eR
		bk = e0
		bl = eZ
		bm = eY
		bn = eX
		bo = eW
		bp = eH
		bq = eI
		br = e1
		a2 = dw
		goto k
	}
	hc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = hc ^ base.I64_extend_i32_u(a1)
	dx = 16
	dy = b + dx
	dz = 0
	base.MemoryFill(m, dy, dz, int32(256))
	a3 = 128
	*(*uint8)(unsafe.Add(a, uint32(R+-1))) = uint8(a3)
	dA = 48
	ee = 64
	hd = *(*int64)(unsafe.Add(a, uint32(b+ee)))
	dB = 56
	ef = 72
	he = *(*int64)(unsafe.Add(a, uint32(b+ef)))
	eg = 80
	hf = *(*int64)(unsafe.Add(a, uint32(b+eg)))
	eh = 88
	hg = *(*int64)(unsafe.Add(a, uint32(b+eh)))
	ei = 96
	hh = *(*int64)(unsafe.Add(a, uint32(b+ei)))
	ej = 104
	hi = *(*int64)(unsafe.Add(a, uint32(b+ej)))
	ek = 112
	hj = *(*int64)(unsafe.Add(a, uint32(b+ek)))
	el = 120
	hk = *(*int64)(unsafe.Add(a, uint32(b+el)))
	hl = *(*int64)(unsafe.Add(a, uint32(b+a3)))
	em = 136
	hm = *(*int64)(unsafe.Add(a, uint32(b+em)))
	en = 144
	hn = *(*int64)(unsafe.Add(a, uint32(b+en)))
	eo = 152
	ho = *(*int64)(unsafe.Add(a, uint32(b+eo)))
	ep = 160
	hp = *(*int64)(unsafe.Add(a, uint32(b+ep)))
	eq = 168
	hq = *(*int64)(unsafe.Add(a, uint32(b+eq)))
	er = 176
	hr = *(*int64)(unsafe.Add(a, uint32(b+er)))
	es = 184
	hs = *(*int64)(unsafe.Add(a, uint32(b+es)))
	et = 192
	ht = *(*int64)(unsafe.Add(a, uint32(b+et)))
	hu = *(*int64)(unsafe.Add(a, uint32(b+200)))
	hv = *(*int64)(unsafe.Add(a, uint32(b+208)))
	dC = 40
	hw = *(*int64)(unsafe.Add(a, uint32(b+dB)))
	dD = 32
	hx = *(*int64)(unsafe.Add(a, uint32(b+dA)))
	dE = 24
	hy = *(*int64)(unsafe.Add(a, uint32(b+dC)))
	hz = *(*int64)(unsafe.Add(a, uint32(b+dD)))
	hA = *(*int64)(unsafe.Add(a, uint32(b+dE)))
	hB = *(*int64)(unsafe.Add(a, uint32(dy)))
	hC = *(*int64)(unsafe.Add(a, uint32(l1)))
	e2 = hB ^ hC
	*(*int64)(unsafe.Add(a, uint32(l1))) = e2
	r = l1 + 8
	hD = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(r))) = hA ^ hD
	s = l1 + dx
	hE = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(s))) = hz ^ hE
	t = l1 + dE
	hF = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(t))) = hy ^ hF
	u = l1 + dD
	hG = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(u))) = hx ^ hG
	U = l1 + dC
	hH = *(*int64)(unsafe.Add(a, uint32(U)))
	e3 = hw ^ hH
	*(*int64)(unsafe.Add(a, uint32(U))) = e3
	aG = l1 + et
	hI = *(*int64)(unsafe.Add(a, uint32(aG)))
	aH = l1 + es
	hJ = *(*int64)(unsafe.Add(a, uint32(aH)))
	aI = l1 + er
	hK = *(*int64)(unsafe.Add(a, uint32(aI)))
	aJ = l1 + eq
	hL = *(*int64)(unsafe.Add(a, uint32(aJ)))
	aK = l1 + ep
	hM = *(*int64)(unsafe.Add(a, uint32(aK)))
	aL = l1 + eo
	hN = *(*int64)(unsafe.Add(a, uint32(aL)))
	aM = l1 + en
	hO = *(*int64)(unsafe.Add(a, uint32(aM)))
	aN = l1 + em
	hP = *(*int64)(unsafe.Add(a, uint32(aN)))
	aO = l1 + a3
	hQ = *(*int64)(unsafe.Add(a, uint32(aO)))
	aP = l1 + el
	hR = *(*int64)(unsafe.Add(a, uint32(aP)))
	aQ = l1 + ek
	hS = *(*int64)(unsafe.Add(a, uint32(aQ)))
	aR = l1 + ej
	hT = *(*int64)(unsafe.Add(a, uint32(aR)))
	aS = l1 + ei
	hU = *(*int64)(unsafe.Add(a, uint32(aS)))
	aT = l1 + eh
	hV = *(*int64)(unsafe.Add(a, uint32(aT)))
	aU = l1 + eg
	hW = *(*int64)(unsafe.Add(a, uint32(aU)))
	aV = l1 + ef
	hX = *(*int64)(unsafe.Add(a, uint32(aV)))
	aW = l1 + ee
	hY = *(*int64)(unsafe.Add(a, uint32(aW)))
	aX = l1 + dB
	hZ = *(*int64)(unsafe.Add(a, uint32(aX)))
	aY = l1 + dA
	h0 = *(*int64)(unsafe.Add(a, uint32(aY)))
	bR = he ^ hZ
	bS = hf ^ hY
	bT = hg ^ hX
	bU = hh ^ hW
	bV = hi ^ hV
	bW = hj ^ hU
	bX = hk ^ hT
	bY = hl ^ hS
	bZ = hm ^ hR
	b0 = hn ^ hQ
	b1 = ho ^ hP
	b2 = hp ^ hO
	b3 = hq ^ hN
	b4 = hr ^ hM
	b5 = hs ^ hL
	b6 = ht ^ hK
	b7 = hu ^ hJ
	b8 = hv ^ hI
	b9 = e3
	ca = hd ^ h0
	cb = e2
	a4 = dz
m:
	e4 = *(*int64)(unsafe.Add(a, uint32(u)))
	e5 = bT ^ e4 ^ bY ^ b3 ^ b8
	e6 = *(*int64)(unsafe.Add(a, uint32(r)))
	e7 = ca ^ e6 ^ bV ^ b0 ^ b5
	ab = 1
	ac = e5 ^ base.I64_rotl(e7, ab)
	*(*int64)(unsafe.Add(a, uint32(aK))) = ac ^ b4
	*(*int64)(unsafe.Add(a, uint32(aP))) = ac ^ bZ
	*(*int64)(unsafe.Add(a, uint32(aU))) = ac ^ bU
	*(*int64)(unsafe.Add(a, uint32(U))) = ac ^ b9
	*(*int64)(unsafe.Add(a, uint32(l1))) = ac ^ cb
	e8 = *(*int64)(unsafe.Add(a, uint32(s)))
	e9 = bR ^ e8 ^ bW ^ b1 ^ b6
	fa = b9 ^ cb ^ bU ^ bZ ^ b4
	ad = base.I64_rotl(e9, ab) ^ fa
	*(*int64)(unsafe.Add(a, uint32(aJ))) = ad ^ b5
	*(*int64)(unsafe.Add(a, uint32(aO))) = ad ^ b0
	*(*int64)(unsafe.Add(a, uint32(aT))) = ad ^ bV
	*(*int64)(unsafe.Add(a, uint32(aY))) = ad ^ ca
	fb = ad ^ e6
	*(*int64)(unsafe.Add(a, uint32(r))) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(t)))
	fd = bS ^ fc ^ bX ^ b2 ^ b7
	ae = base.I64_rotl(fd, ab) ^ e7
	*(*int64)(unsafe.Add(a, uint32(aI))) = ae ^ b6
	*(*int64)(unsafe.Add(a, uint32(aN))) = ae ^ b1
	*(*int64)(unsafe.Add(a, uint32(aS))) = ae ^ bW
	*(*int64)(unsafe.Add(a, uint32(aX))) = ae ^ bR
	*(*int64)(unsafe.Add(a, uint32(s))) = ae ^ e8
	af = base.I64_rotl(e5, ab) ^ e9
	*(*int64)(unsafe.Add(a, uint32(aH))) = af ^ b7
	*(*int64)(unsafe.Add(a, uint32(aM))) = af ^ b2
	*(*int64)(unsafe.Add(a, uint32(aR))) = af ^ bX
	*(*int64)(unsafe.Add(a, uint32(aW))) = af ^ bS
	*(*int64)(unsafe.Add(a, uint32(t))) = af ^ fc
	ag = fd ^ base.I64_rotl(fa, ab)
	*(*int64)(unsafe.Add(a, uint32(u))) = e4 ^ ag
	*(*int64)(unsafe.Add(a, uint32(aV))) = ag ^ bT
	*(*int64)(unsafe.Add(a, uint32(aQ))) = ag ^ bY
	*(*int64)(unsafe.Add(a, uint32(aL))) = ag ^ b3
	*(*int64)(unsafe.Add(a, uint32(aG))) = b8 ^ ag
	v = -96
	fe = fb
n:
	ge = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[115])))
	dF = 3
	dG = l1 + ge<<(uint(dF)%32)
	h1 = *(*int64)(unsafe.Add(a, uint32(dG)))
	h2 = int64(*(*uint32)(unsafe.Add(a, uint32(v)+uint32(_consts[116]))))
	*(*int64)(unsafe.Add(a, uint32(dG))) = base.I64_rotl(fe, h2)
	gf = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[117])))
	dH = l1 + gf<<(uint(dF)%32)
	h3 = *(*int64)(unsafe.Add(a, uint32(dH)))
	h4 = int64(*(*uint32)(unsafe.Add(a, uint32(v)+uint32(_consts[118]))))
	*(*int64)(unsafe.Add(a, uint32(dH))) = base.I64_rotl(h1, h4)
	dI = v + 8
	if dI != 0 {
		v = dI
		fe = h3
		goto n
	}
	cc = *(*int64)(unsafe.Add(a, uint32(u)))
	cd = *(*int64)(unsafe.Add(a, uint32(r)))
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = -1
	*(*int64)(unsafe.Add(a, uint32(u))) = cc ^ cd&(ce^d)
	cf = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(t))) = ce&(cc^d) ^ cf
	cg = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(s))) = cc&(cf^d) ^ cg
	*(*int64)(unsafe.Add(a, uint32(r))) = cd ^ cf&(cg^d)
	ch = *(*int64)(unsafe.Add(a, uint32(aX)))
	ci = *(*int64)(unsafe.Add(a, uint32(aY)))
	cj = *(*int64)(unsafe.Add(a, uint32(U)))
	ff = ch&(ci^d) ^ cj
	*(*int64)(unsafe.Add(a, uint32(U))) = ff
	ck = *(*int64)(unsafe.Add(a, uint32(aW)))
	fg = ci ^ ck&(ch^d)
	*(*int64)(unsafe.Add(a, uint32(aY))) = fg
	cl = *(*int64)(unsafe.Add(a, uint32(aV)))
	fh = ch ^ cl&(ck^d)
	*(*int64)(unsafe.Add(a, uint32(aX))) = fh
	fi = ck ^ cj&(cl^d)
	*(*int64)(unsafe.Add(a, uint32(aW))) = fi
	fj = cl ^ ci&(cj^d)
	*(*int64)(unsafe.Add(a, uint32(aV))) = fj
	cm = *(*int64)(unsafe.Add(a, uint32(aS)))
	cn = *(*int64)(unsafe.Add(a, uint32(aR)))
	co = *(*int64)(unsafe.Add(a, uint32(aQ)))
	cp = *(*int64)(unsafe.Add(a, uint32(aT)))
	cq = *(*int64)(unsafe.Add(a, uint32(aU)))
	fk = co ^ cp&(cq^d)
	*(*int64)(unsafe.Add(a, uint32(aQ))) = fk
	fl = cn ^ cq&(co^d)
	*(*int64)(unsafe.Add(a, uint32(aR))) = fl
	fm = cm ^ co&(cn^d)
	*(*int64)(unsafe.Add(a, uint32(aS))) = fm
	fn = cp ^ cn&(cm^d)
	*(*int64)(unsafe.Add(a, uint32(aT))) = fn
	fo = cq ^ cm&(cp^d)
	*(*int64)(unsafe.Add(a, uint32(aU))) = fo
	cr = *(*int64)(unsafe.Add(a, uint32(aN)))
	cs = *(*int64)(unsafe.Add(a, uint32(aM)))
	ct = *(*int64)(unsafe.Add(a, uint32(aL)))
	cu = *(*int64)(unsafe.Add(a, uint32(aO)))
	cv = *(*int64)(unsafe.Add(a, uint32(aP)))
	fp = ct ^ cu&(cv^d)
	*(*int64)(unsafe.Add(a, uint32(aL))) = fp
	fq = cs ^ cv&(ct^d)
	*(*int64)(unsafe.Add(a, uint32(aM))) = fq
	fr = cr ^ ct&(cs^d)
	*(*int64)(unsafe.Add(a, uint32(aN))) = fr
	fs = cu ^ cs&(cr^d)
	*(*int64)(unsafe.Add(a, uint32(aO))) = fs
	ft = cv ^ cr&(cu^d)
	*(*int64)(unsafe.Add(a, uint32(aP))) = ft
	cw = *(*int64)(unsafe.Add(a, uint32(aI)))
	cx = *(*int64)(unsafe.Add(a, uint32(aH)))
	cy = *(*int64)(unsafe.Add(a, uint32(aG)))
	cz = *(*int64)(unsafe.Add(a, uint32(aJ)))
	cA = *(*int64)(unsafe.Add(a, uint32(aK)))
	fu = cy ^ cz&(cA^d)
	*(*int64)(unsafe.Add(a, uint32(aG))) = fu
	fv = cx ^ cA&(cy^d)
	*(*int64)(unsafe.Add(a, uint32(aH))) = fv
	fw = cw ^ cy&(cx^d)
	*(*int64)(unsafe.Add(a, uint32(aI))) = fw
	fx = cz ^ cx&(cw^d)
	*(*int64)(unsafe.Add(a, uint32(aJ))) = fx
	fy = cA ^ cw&(cz^d)
	*(*int64)(unsafe.Add(a, uint32(aK))) = fy
	h5 = *(*int64)(unsafe.Add(a, uint32(a4<<3)+uint32(_consts[115])))
	fz = ce ^ (cg&(cd^d) ^ h5)
	*(*int64)(unsafe.Add(a, uint32(l1))) = fz
	dJ = a4 + 1
	if dJ != 24 {
		bR = fh
		bS = fi
		bT = fj
		bU = fo
		bV = fn
		bW = fm
		bX = fl
		bY = fk
		bZ = ft
		b0 = fs
		b1 = fr
		b2 = fq
		b3 = fp
		b4 = fy
		b5 = fx
		b6 = fw
		b7 = fv
		b8 = fu
		b9 = ff
		ca = fg
		cb = fz
		a4 = dJ
		goto m
	}
b:
	m.G0 = b + 528
	return
c:
	dq = b + 152
	k = 136
	R = dq
	S = dq
	goto a
f:
	do = b + 184
	k = 168
	R = do
	S = do
	goto a
e:
	dn = b + 88
	k = 72
	R = dn
	S = dn
	goto a
d:
	dm = b + 120
	k = 104
	R = dm
	S = dm
	goto a
g:
	a1 = 31
	goto h
i:
	dK = 0
	base.MemoryFill(m, b+272, dK, int32(256))
	aZ = base.I32_rem_u_s(l3, k)
	if aZ == dK {
		goto o
	}
	base.MemoryCopy(m, b+272, l2+l3-aZ, aZ)
o:
	*(*uint8)(unsafe.Add(a, uint32(b+272+aZ))) = uint8(a1)
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	ia = *(*int64)(unsafe.Add(a, uint32(b)+432))
	ib = *(*int64)(unsafe.Add(a, uint32(b)+424))
	ic = *(*int64)(unsafe.Add(a, uint32(b)+416))
	id = *(*int64)(unsafe.Add(a, uint32(b)+408))
	ie = *(*int64)(unsafe.Add(a, uint32(b)+400))
	ig = *(*int64)(unsafe.Add(a, uint32(b)+392))
	ih = *(*int64)(unsafe.Add(a, uint32(b)+384))
	ii = *(*int64)(unsafe.Add(a, uint32(b)+376))
	ij = *(*int64)(unsafe.Add(a, uint32(b)+368))
	ik = *(*int64)(unsafe.Add(a, uint32(b)+360))
	il = *(*int64)(unsafe.Add(a, uint32(b)+352))
	im = *(*int64)(unsafe.Add(a, uint32(b)+344))
	in = *(*int64)(unsafe.Add(a, uint32(b)+336))
	io = *(*int64)(unsafe.Add(a, uint32(b)+328))
	ip = *(*int64)(unsafe.Add(a, uint32(b)+320))
	iq = *(*int64)(unsafe.Add(a, uint32(b)+312))
	ir = *(*int64)(unsafe.Add(a, uint32(b)+304))
	is = *(*int64)(unsafe.Add(a, uint32(b)+296))
	it = *(*int64)(unsafe.Add(a, uint32(b)+288))
	iu = *(*int64)(unsafe.Add(a, uint32(b)+280))
	iv = *(*int64)(unsafe.Add(a, uint32(b)+272))
	iw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = iv ^ iw
	f = l1 + 8
	ix = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f))) = iu ^ ix
	dL = 16
	g = l1 + dL
	iy = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = it ^ iy
	dM = 24
	h = l1 + dM
	iz = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h))) = is ^ iz
	dN = 32
	i = l1 + dN
	iA = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ir ^ iA
	dO = 40
	j = l1 + dO
	iB = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(j))) = iq ^ iB
	dP = 48
	w = l1 + dP
	iC = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(w))) = ip ^ iC
	dQ = 56
	x = l1 + dQ
	iD = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(x))) = io ^ iD
	dR = 64
	y = l1 + dR
	iE = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(y))) = in ^ iE
	dS = 72
	z = l1 + dS
	iF = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(z))) = im ^ iF
	dT = 80
	A = l1 + dT
	iG = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(A))) = il ^ iG
	dU = 88
	B = l1 + dU
	iH = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B))) = ik ^ iH
	dV = 96
	C = l1 + dV
	iI = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(C))) = ij ^ iI
	dW = 104
	D = l1 + dW
	iJ = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(D))) = ii ^ iJ
	dX = 112
	E = l1 + dX
	iK = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(E))) = ih ^ iK
	dY = 120
	F = l1 + dY
	iL = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(F))) = ig ^ iL
	a5 = 128
	G = l1 + a5
	iM = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(G))) = ie ^ iM
	dZ = 136
	H = l1 + dZ
	iN = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(H))) = id ^ iN
	d0 = 144
	I = l1 + d0
	iO = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(I))) = ic ^ iO
	d1 = 152
	J = l1 + d1
	iP = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(J))) = ib ^ iP
	d2 = 160
	K = l1 + d2
	iQ = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(K))) = ia ^ iQ
	d3 = 168
	L = l1 + d3
	iR = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(L))) = h9 ^ iR
	d4 = 176
	N = l1 + d4
	iS = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(N))) = h8 ^ iS
	d5 = 184
	O = l1 + d5
	iT = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(O))) = h7 ^ iT
	d6 = 192
	P = l1 + d6
	iU = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(P))) = h6 ^ iU
	d7 = b + dL
	d8 = 0
	base.MemoryFill(m, d7, d8, int32(256))
	*(*uint8)(unsafe.Add(a, uint32(S+-1))) = uint8(a5)
	iV = *(*int64)(unsafe.Add(a, uint32(b+dR)))
	iW = *(*int64)(unsafe.Add(a, uint32(b+dS)))
	iX = *(*int64)(unsafe.Add(a, uint32(b+dT)))
	iY = *(*int64)(unsafe.Add(a, uint32(b+dU)))
	iZ = *(*int64)(unsafe.Add(a, uint32(b+dV)))
	i0 = *(*int64)(unsafe.Add(a, uint32(b+dW)))
	i1 = *(*int64)(unsafe.Add(a, uint32(b+dX)))
	i2 = *(*int64)(unsafe.Add(a, uint32(b+dY)))
	i3 = *(*int64)(unsafe.Add(a, uint32(b+a5)))
	i4 = *(*int64)(unsafe.Add(a, uint32(b+dZ)))
	i5 = *(*int64)(unsafe.Add(a, uint32(b+d0)))
	i6 = *(*int64)(unsafe.Add(a, uint32(b+d1)))
	i7 = *(*int64)(unsafe.Add(a, uint32(b+d2)))
	i8 = *(*int64)(unsafe.Add(a, uint32(b+d3)))
	i9 = *(*int64)(unsafe.Add(a, uint32(b+d4)))
	ja = *(*int64)(unsafe.Add(a, uint32(b+d5)))
	jb = *(*int64)(unsafe.Add(a, uint32(b+d6)))
	jc = *(*int64)(unsafe.Add(a, uint32(b+200)))
	jd = *(*int64)(unsafe.Add(a, uint32(b+208)))
	je = *(*int64)(unsafe.Add(a, uint32(b+dQ)))
	jf = *(*int64)(unsafe.Add(a, uint32(b+dP)))
	jg = *(*int64)(unsafe.Add(a, uint32(b+dO)))
	jh = *(*int64)(unsafe.Add(a, uint32(b+dN)))
	ji = *(*int64)(unsafe.Add(a, uint32(b+dM)))
	jj = *(*int64)(unsafe.Add(a, uint32(d7)))
	jk = *(*int64)(unsafe.Add(a, uint32(l1)))
	fA = jj ^ jk
	*(*int64)(unsafe.Add(a, uint32(l1))) = fA
	jl = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ji ^ jl
	jm = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = jh ^ jm
	jn = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h))) = jg ^ jn
	jo = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(i))) = jf ^ jo
	jp = *(*int64)(unsafe.Add(a, uint32(j)))
	fB = je ^ jp
	*(*int64)(unsafe.Add(a, uint32(j))) = fB
	jq = *(*int64)(unsafe.Add(a, uint32(P)))
	jr = *(*int64)(unsafe.Add(a, uint32(O)))
	js = *(*int64)(unsafe.Add(a, uint32(N)))
	jt = *(*int64)(unsafe.Add(a, uint32(L)))
	ju = *(*int64)(unsafe.Add(a, uint32(K)))
	jv = *(*int64)(unsafe.Add(a, uint32(J)))
	jw = *(*int64)(unsafe.Add(a, uint32(I)))
	jx = *(*int64)(unsafe.Add(a, uint32(H)))
	jy = *(*int64)(unsafe.Add(a, uint32(G)))
	jz = *(*int64)(unsafe.Add(a, uint32(F)))
	jA = *(*int64)(unsafe.Add(a, uint32(E)))
	jB = *(*int64)(unsafe.Add(a, uint32(D)))
	jC = *(*int64)(unsafe.Add(a, uint32(C)))
	jD = *(*int64)(unsafe.Add(a, uint32(B)))
	jE = *(*int64)(unsafe.Add(a, uint32(A)))
	jF = *(*int64)(unsafe.Add(a, uint32(z)))
	jG = *(*int64)(unsafe.Add(a, uint32(y)))
	jH = *(*int64)(unsafe.Add(a, uint32(x)))
	jI = *(*int64)(unsafe.Add(a, uint32(w)))
	cB = iW ^ jH
	cC = iX ^ jG
	cD = iY ^ jF
	cE = iZ ^ jE
	cF = i0 ^ jD
	cG = i1 ^ jC
	cH = i2 ^ jB
	cI = i3 ^ jA
	cJ = i4 ^ jz
	cK = i5 ^ jy
	cL = i6 ^ jx
	cM = i7 ^ jw
	cN = i8 ^ jv
	cO = i9 ^ ju
	cP = ja ^ jt
	cQ = jb ^ js
	cR = jc ^ jr
	cS = jd ^ jq
	cT = fB
	cU = iV ^ jI
	cV = fA
	a6 = d8
p:
	fC = *(*int64)(unsafe.Add(a, uint32(i)))
	fD = cD ^ fC ^ cI ^ cN ^ cS
	fE = *(*int64)(unsafe.Add(a, uint32(f)))
	fF = cU ^ fE ^ cF ^ cK ^ cP
	ah = 1
	ai = fD ^ base.I64_rotl(fF, ah)
	*(*int64)(unsafe.Add(a, uint32(K))) = ai ^ cO
	*(*int64)(unsafe.Add(a, uint32(F))) = ai ^ cJ
	*(*int64)(unsafe.Add(a, uint32(A))) = ai ^ cE
	*(*int64)(unsafe.Add(a, uint32(j))) = ai ^ cT
	*(*int64)(unsafe.Add(a, uint32(l1))) = ai ^ cV
	fG = *(*int64)(unsafe.Add(a, uint32(g)))
	fH = cB ^ fG ^ cG ^ cL ^ cQ
	fI = cT ^ cV ^ cE ^ cJ ^ cO
	aj = base.I64_rotl(fH, ah) ^ fI
	*(*int64)(unsafe.Add(a, uint32(L))) = aj ^ cP
	*(*int64)(unsafe.Add(a, uint32(G))) = aj ^ cK
	*(*int64)(unsafe.Add(a, uint32(B))) = aj ^ cF
	*(*int64)(unsafe.Add(a, uint32(w))) = aj ^ cU
	fJ = aj ^ fE
	*(*int64)(unsafe.Add(a, uint32(f))) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(h)))
	fL = cC ^ fK ^ cH ^ cM ^ cR
	ak = base.I64_rotl(fL, ah) ^ fF
	*(*int64)(unsafe.Add(a, uint32(N))) = ak ^ cQ
	*(*int64)(unsafe.Add(a, uint32(H))) = ak ^ cL
	*(*int64)(unsafe.Add(a, uint32(C))) = ak ^ cG
	*(*int64)(unsafe.Add(a, uint32(x))) = ak ^ cB
	*(*int64)(unsafe.Add(a, uint32(g))) = ak ^ fG
	al = base.I64_rotl(fD, ah) ^ fH
	*(*int64)(unsafe.Add(a, uint32(O))) = al ^ cR
	*(*int64)(unsafe.Add(a, uint32(I))) = al ^ cM
	*(*int64)(unsafe.Add(a, uint32(D))) = al ^ cH
	*(*int64)(unsafe.Add(a, uint32(y))) = al ^ cC
	*(*int64)(unsafe.Add(a, uint32(h))) = al ^ fK
	am = fL ^ base.I64_rotl(fI, ah)
	*(*int64)(unsafe.Add(a, uint32(i))) = fC ^ am
	*(*int64)(unsafe.Add(a, uint32(z))) = am ^ cD
	*(*int64)(unsafe.Add(a, uint32(E))) = am ^ cI
	*(*int64)(unsafe.Add(a, uint32(J))) = am ^ cN
	*(*int64)(unsafe.Add(a, uint32(P))) = cS ^ am
	Q = -96
	fM = fJ
q:
	gg = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[115])))
	d9 = 3
	ea = l1 + gg<<(uint(d9)%32)
	jJ = *(*int64)(unsafe.Add(a, uint32(ea)))
	jK = int64(*(*uint32)(unsafe.Add(a, uint32(Q)+uint32(_consts[116]))))
	*(*int64)(unsafe.Add(a, uint32(ea))) = base.I64_rotl(fM, jK)
	gh = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[117])))
	eb = l1 + gh<<(uint(d9)%32)
	jL = *(*int64)(unsafe.Add(a, uint32(eb)))
	jM = int64(*(*uint32)(unsafe.Add(a, uint32(Q)+uint32(_consts[118]))))
	*(*int64)(unsafe.Add(a, uint32(eb))) = base.I64_rotl(jJ, jM)
	ec = Q + 8
	if ec != 0 {
		Q = ec
		fM = jL
		goto q
	}
	cW = *(*int64)(unsafe.Add(a, uint32(i)))
	cX = *(*int64)(unsafe.Add(a, uint32(f)))
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	e = -1
	*(*int64)(unsafe.Add(a, uint32(i))) = cW ^ cX&(cY^e)
	cZ = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h))) = cY&(cW^e) ^ cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cW&(cZ^e) ^ c0
	*(*int64)(unsafe.Add(a, uint32(f))) = cX ^ cZ&(c0^e)
	c1 = *(*int64)(unsafe.Add(a, uint32(x)))
	c2 = *(*int64)(unsafe.Add(a, uint32(w)))
	c3 = *(*int64)(unsafe.Add(a, uint32(j)))
	fN = c1&(c2^e) ^ c3
	*(*int64)(unsafe.Add(a, uint32(j))) = fN
	c4 = *(*int64)(unsafe.Add(a, uint32(y)))
	fO = c2 ^ c4&(c1^e)
	*(*int64)(unsafe.Add(a, uint32(w))) = fO
	c5 = *(*int64)(unsafe.Add(a, uint32(z)))
	fP = c1 ^ c5&(c4^e)
	*(*int64)(unsafe.Add(a, uint32(x))) = fP
	fQ = c4 ^ c3&(c5^e)
	*(*int64)(unsafe.Add(a, uint32(y))) = fQ
	fR = c5 ^ c2&(c3^e)
	*(*int64)(unsafe.Add(a, uint32(z))) = fR
	c6 = *(*int64)(unsafe.Add(a, uint32(C)))
	c7 = *(*int64)(unsafe.Add(a, uint32(D)))
	c8 = *(*int64)(unsafe.Add(a, uint32(E)))
	c9 = *(*int64)(unsafe.Add(a, uint32(B)))
	da = *(*int64)(unsafe.Add(a, uint32(A)))
	fS = c8 ^ c9&(da^e)
	*(*int64)(unsafe.Add(a, uint32(E))) = fS
	fT = c7 ^ da&(c8^e)
	*(*int64)(unsafe.Add(a, uint32(D))) = fT
	fU = c6 ^ c8&(c7^e)
	*(*int64)(unsafe.Add(a, uint32(C))) = fU
	fV = c9 ^ c7&(c6^e)
	*(*int64)(unsafe.Add(a, uint32(B))) = fV
	fW = da ^ c6&(c9^e)
	*(*int64)(unsafe.Add(a, uint32(A))) = fW
	db = *(*int64)(unsafe.Add(a, uint32(H)))
	dc = *(*int64)(unsafe.Add(a, uint32(I)))
	dd = *(*int64)(unsafe.Add(a, uint32(J)))
	de = *(*int64)(unsafe.Add(a, uint32(G)))
	df = *(*int64)(unsafe.Add(a, uint32(F)))
	fX = dd ^ de&(df^e)
	*(*int64)(unsafe.Add(a, uint32(J))) = fX
	fY = dc ^ df&(dd^e)
	*(*int64)(unsafe.Add(a, uint32(I))) = fY
	fZ = db ^ dd&(dc^e)
	*(*int64)(unsafe.Add(a, uint32(H))) = fZ
	f0 = de ^ dc&(db^e)
	*(*int64)(unsafe.Add(a, uint32(G))) = f0
	f1 = df ^ db&(de^e)
	*(*int64)(unsafe.Add(a, uint32(F))) = f1
	dg = *(*int64)(unsafe.Add(a, uint32(N)))
	dh = *(*int64)(unsafe.Add(a, uint32(O)))
	di = *(*int64)(unsafe.Add(a, uint32(P)))
	dj = *(*int64)(unsafe.Add(a, uint32(L)))
	dk = *(*int64)(unsafe.Add(a, uint32(K)))
	f2 = di ^ dj&(dk^e)
	*(*int64)(unsafe.Add(a, uint32(P))) = f2
	f3 = dh ^ dk&(di^e)
	*(*int64)(unsafe.Add(a, uint32(O))) = f3
	f4 = dg ^ di&(dh^e)
	*(*int64)(unsafe.Add(a, uint32(N))) = f4
	f5 = dj ^ dh&(dg^e)
	*(*int64)(unsafe.Add(a, uint32(L))) = f5
	f6 = dk ^ dg&(dj^e)
	*(*int64)(unsafe.Add(a, uint32(K))) = f6
	jN = *(*int64)(unsafe.Add(a, uint32(a6<<3)+uint32(_consts[115])))
	f7 = cY ^ (c0&(cX^e) ^ jN)
	*(*int64)(unsafe.Add(a, uint32(l1))) = f7
	ed = a6 + 1
	if ed != 24 {
		cB = fP
		cC = fQ
		cD = fR
		cE = fW
		cF = fV
		cG = fU
		cH = fT
		cI = fS
		cJ = f1
		cK = f0
		cL = fZ
		cM = fY
		cN = fX
		cO = f6
		cP = f5
		cQ = f4
		cR = f3
		cS = f2
		cT = fN
		cU = fO
		cV = f7
		a6 = ed
		goto p
	}
	goto b
	goto b
}
func Fn8336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ag, b, d, ah, u, v, i, w, ai, x, o, y, z, A, c, B int32
	var C, aj, D, E, F, G, H, I, ak, al, e, g, J, am, an, ao int32
	var ap, K, L, h, N, O, aq, p, ar, as, q, at, P, Q, au, av int32
	var R, S, T, U, j, aw, ax, ay, az, aA, aB, V, aC, W, aD, aE int32
	var aF, aG, k, aH, aI, aJ, X, aK, Y, aL, aM, f int32
	var Z, aa, ab, r, ac, aN, s, l, t, n int64
	var ad, aO, ae, af float32
	_, _, _ = aj, ao, at
	ag = m.G0
	b = ag - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	ah = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != ah {
		goto e
	}
	u = l0 + 308
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	i = u
	w = l0 + 312
f:
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	x = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, l3, b+52)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	y = 4
	z = x + y
	if uint32(y) < uint32(z) {
		goto g
	}
	if z != 1 {
		K = o
		goto h
	}
g:
	A = -1
	c = l0
i:
	B = A + 1
	C = *(*int32)(unsafe.Add(a, uint32(c+516)))
	if C != 0 {
		A = B
		c = C
		goto i
	}
	aj = base.B2i32(l0 == c)
	if l0 == c {
		goto j
	}
	D = 568
k:
	Z = *(*int64)(unsafe.Add(a, uint32(c+D)))
	E = o - d
	aa = base.I64_extend_i32_s(E)
	if uint64(aa^-1) < uint64(Z) {
		goto b
	}
	F = c + 560
	G = c + 568
	if l0 == c {
		goto l
	}
	H = G
m:
	*(*int64)(unsafe.Add(a, uint32(H))) = Z + aa
	ab = *(*int64)(unsafe.Add(a, uint32(G)))
	r = *(*int64)(unsafe.Add(a, uint32(F)))
	ac = ab + r
	if r == 0 {
		goto n
	}
	ad = base.F32_div(base.F32_convert_i64_u(ac), base.F32_convert_i64_u(r))
o:
	aN = *(*int64)(unsafe.Add(a, uint32(c+584)))
	if uint64(ac) < uint64(aN) {
		I = 0
		goto p
	}
	aO = *(*float32)(unsafe.Add(a, uint32(c+580)))
	I = base.F32_le(ad, aO) ^ 1
p:
	ak = *(*int32)(unsafe.Add(a, uint32(c+576)))
	if uint32(ak) < 2 {
		goto q
	}
	al = m.G0
	e = al - 48
	m.G0 = e
	g = c
r:
	J = *(*int32)(unsafe.Add(a, uint32(g+516)))
	if J != 0 {
		g = J
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+576)))
	if am == 0 {
		goto s
	}
	s = *(*int64)(unsafe.Add(a, uint32(g+568)))
	l = *(*int64)(unsafe.Add(a, uint32(g+560)))
	if l == 0 {
		goto t
	}
	ae = base.F32_div(base.F32_convert_i64_u(s+l), base.F32_convert_i64_u(l))
u:
	*(*int32)(unsafe.Add(a, uint32(e+32))) = 17063712
	*(*float64)(unsafe.Add(a, uint32(e+24))) = base.F64_promote_f32(ae)
	*(*int64)(unsafe.Add(a, uint32(e+16))) = s
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = Fn12634(m, an, 16856936, e)
	a = m.M
s:
	m.G0 = e + 48
	Fn8346(m, c, B, d, o, E, 5044, 0)
	a = m.M
q:
	if I != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K = ap
h:
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	L = 4
	switch x + L {
	case 0, 3:
		goto v
	default:
	case 2:
		goto w
	case 4:
		goto x
	case 46:
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	f = 23
a:
	m.G0 = b + 64
	return f
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	i = v
	w = v + 4
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	f = 0
	goto a
v:
	if l5 != 0 {
		goto c
	}
	f = 2
	goto a
w:
	if l5 != 0 {
		goto c
	}
	f = 6
	goto a
x:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	f = L
	goto a
y:
	P = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	if P == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1+68))))
	if au != 0 {
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != av {
		goto A
	}
	S = l0 + 312
	T = l0 + 308
B:
	U = l0 + 64
	j = l0 + 636
C:
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+60, Q, b+56, ax)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(S))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB + V
	aC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	W = *(*int32)(unsafe.Add(a, uint32(U)))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	m.T0[aE].(func(*base.Module, int32, int32, int32))(m, aC, W, aD-W)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(T))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aG + -1
	if uint32(V) < uint32(az) {
		goto C
	}
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l2))) = X
	*(*int32)(unsafe.Add(a, uint32(l4))) = X
	aK = *(*int32)(unsafe.Add(a, uint32(l0+520)))
	if aK == 2 {
		goto D
	}
	Y = 0
E:
	f = Y
	goto a
b:
	h = l0
F:
	N = *(*int32)(unsafe.Add(a, uint32(h+516)))
	if N != 0 {
		h = N
		goto F
	}
	O = 43
	aq = *(*int32)(unsafe.Add(a, uint32(h+576)))
	if aq == 0 {
		f = O
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(h+568)))
	n = *(*int64)(unsafe.Add(a, uint32(h+560)))
	if n == 0 {
		goto G
	}
	af = base.F32_div(base.F32_convert_i64_u(t+n), base.F32_convert_i64_u(n))
H:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 17056240
	*(*float64)(unsafe.Add(a, uint32(b+24))) = base.F64_promote_f32(af)
	p = 16
	*(*int64)(unsafe.Add(a, uint32(b+p))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	as = m.G0
	q = as - p
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b
	at = Fn12717(m, ar, 16856936, b)
	a = m.M
	m.G0 = q + p
	f = O
	goto a
j:
	D = 560
	goto k
l:
	H = F
	goto m
n:
	ad = base.F32_div(base.F32_convert_i64_u(ab+22), float32(22))
	goto o
t:
	ae = base.F32_div(base.F32_convert_i64_u(s+22), float32(22))
	goto u
G:
	af = base.F32_div(base.F32_convert_i64_u(t+22), float32(22))
	goto H
z:
	k = l0 + 636
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aH + 1
	aI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[P].(func(*base.Module, int32, int32, int32))(m, aI, d, Q-d)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ + -1
	goto d
A:
	R = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	S = R + 4
	T = R
	goto B
D:
	Y = 35
	goto E
}
func Fn8461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn8654(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, aO, b, aP, aQ, O, aR, aS, g, P, Q, aT, aU, aV, aW, R int32
	var S, c, aX, l, T, aY, e, U, aZ, n, a0, a1, a2, o, V, x int32
	var W, X, y, Y, a3, h, Z, aa, ab, ac, a4, p, a5, z, a6, ad int32
	var A, ae, q, af, r, a7, a8, ag, ah, s, ai, a9, ba, bb, aj, bc int32
	var bd, i, ak, al, be, bf, bg, bh, am, d, bi, t, an, bj, f, ao int32
	var bk, u, bl, bm, bn, v, ap, B, aq, ar, C, as, bo, at, w, au int32
	var bp, j, av, aw, ax, D, bq, br, E, bs, bt, k, ay, az, aA, F int32
	var bu, bv, bw, aB, G, aC, bx, aD, H, I, aE, J, aF, aG, aH, aI int32
	var aJ, K, aK, L, aL, aM, aN int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	_, _ = a5, a9
	N = 0
	aO = m.G0
	b = aO - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	by = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	aP = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 143
	if aP == 2 {
		R = 20506276
		goto n
	}
	aQ = 20506272
	O = b + 84
	aR = 0
	aS = m.G0
	g = aS - 32
	m.G0 = g
	P = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = aR
	Q = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = P
	aT = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aT
	bz = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bz
	aU = *(*int32)(unsafe.Add(a, _consts[120]))
	if aU != 2 {
		goto o
	}
	Fn4273(m, Q)
	a = m.M
	aV = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = P
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if aW == aV {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = g + 32
	R = 20506276
n:
	S = b + 4
	c = b + 96
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(R)))
	T = 0
	aY = m.G0
	e = aY - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	U = Fn1799(m, aX, l, e+12)
	a = m.M
	if U < T {
		goto p
	}
	if U == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aZ
	y = 0
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	m.G0 = e + 64
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a3 != 1 {
		goto r
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
a:
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 8 < uint32(H) {
		goto s
	}
	if H == 0 {
		goto b
	}
	I = S
	aE = H
t:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aG
	if aG != 0 {
		goto e
	}
	Fn2144(m, J)
	a = m.M
e:
	aH = aE + -1
	if aH != 0 {
		I = I + 4
		aE = aH
		goto t
	}
b:
	m.G0 = b + 144
	return
o:
	Fn8670(m, aQ, g+8)
	a = m.M
	goto c
u:
	Y = 4
	Fn8571(m, Y, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = V + 1
w:
	x = Fn12722(m, 4)
	a = m.M
	if x == 0 {
		goto u
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 19598096
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	X = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	y = X
	goto d
p:
	n = Fn4125(m)
	a = m.M
	if n == 0 {
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a1 = *(*int32)(unsafe.Add(a, _consts[123]))
	if a1 == 2 {
		goto y
	}
	Fn8564(m, e+63)
	a = m.M
y:
	a2 = *(*int32)(unsafe.Add(a, _consts[124]))
	if a0 == a2 {
		goto v
	}
	Fn8565(m, e+24, n)
	a = m.M
z:
	o = e + 24
	bA = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bD
	y = 1
	goto d
x:
	Fn8566(m, e+24)
	a = m.M
	goto z
A:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn8657(m, b+40, b, h)
	a = m.M
	bI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if bI != 1 {
		goto B
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
B:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto f
	}
	Fn2144(m, h)
	a = m.M
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a5 = base.B2i32(8 < uint32(p))
	if 8 < uint32(p) {
		goto C
	}
	z = p
D:
	if z == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 8 < uint32(p) {
		goto E
	}
	ad = S
F:
	A = l1 + 4
	ae = l1 + 36
	q = ad
	af = z << 2
G:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+87)))
	if a8&32 != 0 {
		goto H
	}
	ag = *(*int32)(unsafe.Add(a, _consts[125]))
	if 1073741823 < ag {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = ag + 1
I:
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ah + 1
J:
	s = Fn12723(m, 8)
	a = m.M
	if s == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ai)
K:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
L:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	goto K
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
C:
	z = a4
	goto D
E:
	ad = a6
	goto F
H:
	a9 = 0
	bN = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bN
	ba = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 143
	if ba == 2 {
		am = 20506292
		goto M
	}
	bb = 20506288
	aj = b + 96
	bc = 0
	bd = m.G0
	i = bd - 32
	m.G0 = i
	ak = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = bc
	al = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ak
	be = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = be
	bO = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bO
	bf = *(*int32)(unsafe.Add(a, _consts[127]))
	if bf != 2 {
		goto N
	}
	Fn4273(m, al)
	a = m.M
	bg = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = ak
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if bh == bg {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = i + 32
	am = 20506292
M:
	d = b + 96
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	t = *(*int32)(unsafe.Add(a, uint32(am)))
	an = 0
	bj = m.G0
	f = bj - 64
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = an
	ao = Fn1799(m, bi, t, f+12)
	a = m.M
	if ao < an {
		goto O
	}
	if ao == 0 {
		goto P
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bk
	C = 0
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	m.G0 = f + 64
	bo = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bo != 0 {
		goto L
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+100))
	w = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(w) < 9 {
		goto Q
	}
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au != w {
		E = au
		goto j
	}
	bp = m.G0
	j = bp - 16
	m.G0 = j
	av = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(av) < 9 {
		ax = av
		goto R
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aw < 0 {
		goto S
	}
	ax = aw
R:
	Fn8671(m, j+8, l1, int32(1)<<(uint(32-base.I32_clz(ax))%32))
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if D == -1 {
		goto T
	}
	if D != 0 {
		goto U
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8670(m, bb, i+8)
	a = m.M
	goto h
V:
	as = 4
	Fn8571(m, as, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn8570(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ap + 1
X:
	B = Fn12722(m, 4)
	a = m.M
	if B == 0 {
		goto V
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 19598096
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = B
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(B))) = t
	C = ar
	goto i
O:
	u = Fn4125(m)
	a = m.M
	if u == 0 {
		goto Y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bm = *(*int32)(unsafe.Add(a, _consts[123]))
	if bm == 2 {
		goto Z
	}
	Fn8564(m, f+63)
	a = m.M
Z:
	bn = *(*int32)(unsafe.Add(a, _consts[124]))
	if bl == bn {
		goto W
	}
	Fn8565(m, f+24, u)
	a = m.M
aa:
	v = f + 24
	bP = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bS
	C = 1
	goto i
Y:
	Fn8566(m, f+24)
	a = m.M
	goto aa
k:
	aD = af + -4
	if aD != 0 {
		q = q + 4
		af = aD
		goto G
	}
	goto g
Q:
	if w != 8 {
		aB = w
		G = ae
		aC = A
		goto l
	}
	bt = m.G0
	k = bt - 16
	m.G0 = k
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(ay) < 9 {
		aA = ay
		goto ab
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if az < 0 {
		goto ac
	}
	aA = az
ab:
	Fn8671(m, k+8, l1, int32(1)<<(uint(32-base.I32_clz(aA))%32))
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if F == -1 {
		goto ad
	}
	if F != 0 {
		goto ae
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = E + 1
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(bs+E<<2))) = at
	goto k
af:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = br
	goto j
U:
	bq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8571(m, D, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.G0 = j + 16
	goto af
l:
	*(*int32)(unsafe.Add(a, uint32(aC+aB<<2))) = at
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bx + 1
	goto k
ag:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = bv
	G = A
	aC = bw
	goto l
ae:
	bu = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8571(m, F, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.G0 = k + 16
	goto ag
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aJ == 0 {
		goto ah
	}
	K = aI
	aK = aJ
ai:
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aM
	if aM != 0 {
		goto m
	}
	Fn2144(m, L)
	a = m.M
m:
	aN = aK + -1
	if aN != 0 {
		K = K + 4
		aK = aN
		goto ai
	}
ah:
	Fn12726(m, aI)
	a = m.M
	goto b
	goto b
}
func Fn8793(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, u, v, w, B, C, x, D, U, V, E, F, G, W, y, X int32
	var H, z, I, Y, Z, aa, q, ab, l, ac int32
	var s, t, J, b, c, d, e, f, g, h, K, n, j, o, i, k int64
	var p, L, A, N, r, O, P, Q, R, S int64
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T != 1 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	t = s ^ base.I64_extend_i32_u(l1)
	J = 3278503208170049880
	b = 56
	c = 65280
	d = 40
	e = 16711680
	f = 24
	g = 4278190080
	h = 8
	K = -6364136223846793006
	n = (t<<(uint(b)%64) | t&c<<(uint(d)%64) | (t&e<<(uint(f)%64) | t&g<<(uint(h)%64)) | (int64(uint64(s)>>(uint(h)%64))&g | int64(uint64(s)>>(uint(f)%64))&e | (int64(uint64(s)>>(uint(d)%64))&c | int64(uint64(s)>>(uint(b)%64))))) * K
	j = t*J ^ base.I64_extend_i32_u(l2) ^ (n<<(uint(b)%64) | n&c<<(uint(d)%64) | (n&e<<(uint(f)%64) | n&g<<(uint(h)%64)) | (int64(uint64(n)>>(uint(h)%64))&g | int64(uint64(n)>>(uint(f)%64))&e | (int64(uint64(n)>>(uint(d)%64))&c | int64(uint64(n)>>(uint(b)%64)))))
	o = (j<<(uint(b)%64) | j&c<<(uint(d)%64) | (j&e<<(uint(f)%64) | j&g<<(uint(h)%64)) | (int64(uint64(j)>>(uint(h)%64))&g | int64(uint64(j)>>(uint(f)%64))&e | (int64(uint64(j)>>(uint(d)%64))&c | int64(uint64(j)>>(uint(b)%64))))) * K
	i = o<<(uint(b)%64) | o&c<<(uint(d)%64) | (o&e<<(uint(f)%64) | o&g<<(uint(h)%64)) | (int64(uint64(o)>>(uint(h)%64))&g | int64(uint64(o)>>(uint(f)%64))&e | (int64(uint64(o)>>(uint(d)%64))&c | int64(uint64(o)>>(uint(b)%64)))) ^ j*J
	k = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	p = (i<<(uint(b)%64) | i&c<<(uint(d)%64) | (i&e<<(uint(f)%64) | i&g<<(uint(h)%64)) | (int64(uint64(i)>>(uint(h)%64))&g | int64(uint64(i)>>(uint(f)%64))&e | (int64(uint64(i)>>(uint(d)%64))&c | int64(uint64(i)>>(uint(b)%64))))) * (k ^ -1)
	L = base.I64_rotl(p<<(uint(b)%64)|p&c<<(uint(d)%64)|(p&e<<(uint(f)%64)|p&g<<(uint(h)%64))|(int64(uint64(p)>>(uint(h)%64))&g|int64(uint64(p)>>(uint(f)%64))&e|(int64(uint64(p)>>(uint(d)%64))&c|int64(uint64(p)>>(uint(b)%64))))^i*(k<<(uint(b)%64)|k&c<<(uint(d)%64)|(k&e<<(uint(f)%64)|k&g<<(uint(h)%64))|(int64(uint64(k)>>(uint(h)%64))&g|int64(uint64(k)>>(uint(f)%64))&e|(int64(uint64(k)>>(uint(d)%64))&c|int64(uint64(k)>>(uint(b)%64))))), i)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = u & base.I32_wrap_i64(L)
	B = 0
e:
	A = *(*int64)(unsafe.Add(a, uint32(v+w)))
	N = A ^ int64(uint64(L)>>25)&127*72340172838076673
	r = (N ^ -1) & (N + -72340172838076673) & -9187201950435737472
a:
	if r == 0 {
		goto f
	}
	O = (r + -1) & r
	C = 3
	x = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(r)))>>(uint(C)%32)) + w) & u
	D = v - x<<(uint(C)%32)
	U = *(*int32)(unsafe.Add(a, uint32(D+-8)))
	if l1 != U {
		r = O
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(D+-4)))
	if l2 != V {
		r = O
		goto a
	}
	E = v + x
	P = *(*int64)(unsafe.Add(a, uint32(E)))
	Q = 1
	R = -9187201950435737472
	F = 3
	G = v + (x+-8)&u
	S = *(*int64)(unsafe.Add(a, uint32(G)))
	if 7 < uint32(int32(uint32(base.I32_wrap_i64(base.I64_ctz(P&(P<<(uint(Q)%64))&R)))>>(uint(F)%32))+int32(uint32(base.I32_wrap_i64(base.I64_clz(S&(S<<(uint(Q)%64))&R)))>>(uint(F)%32))) {
		y = 128
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = W + 1
	y = 255
g:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(G+8))) = uint8(y)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = X + -1
	return
b:
	ab = m.G0
	l = ab - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 55
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 19590592
	ac = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19590620
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn11145(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aa = m.G0
	q = aa - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(q))) = 19590636
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(q)
	Fn8594(m, 16780778, q+8, 19590672)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z + -1
	I = l0 + z<<3
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if Y != l1 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if Z != l2 {
		goto b
	}
	goto c
f:
	if A&(A<<1)&-9187201950435737472 != 0 {
		goto c
	}
	H = B + 8
	w = (w + H) & u
	B = H
	goto e
}
func Fn9124(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, y, p, U, V, W, X, Y, z, A, q int64
	var Z, b, g, B, r, h, C, i, D, E, j, F, k, G, H, I int32
	var J, d, aa, s, t, ab, ac, ad, ae, af, ag, K, L, ah, u, l int32
	var ai, aj, ak, N, al, am, an, ao, ap, c, n, O, o, P, Q, R int32
	var S, T, e, aq, v, w, ar, as, at, au, av, x int32
	f = 0
	Z = m.G0
	b = Z - 112
	m.G0 = b
	if l2 != 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if g == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B < 1073741824 {
		goto k
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	if n == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= O {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	if o == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= P {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = P + 1
d:
	Q = 0
	R = -2147483648
	S = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if S < Q {
		goto l
	}
	T = 2
m:
	switch T {
	default:
		w = R
		q = f
	case 1:
		goto n
	case 2:
		goto o
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = -1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+200)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+47)) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+199)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+46)) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+198)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(at)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+196)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = av
	x = Q
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 112
	return
p:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	if j == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = F + 1
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	if k == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= G {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
h:
	H = -2147483648
	I = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if I < 0 {
		goto q
	}
	J = 2
r:
	switch J {
	default:
		t = H
		p = f
	case 1:
		goto s
	case 2:
		goto t
	}
i:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+196)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+195)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+194)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+193)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+192)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+199)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	K = Fn2152(m, r)
	a = m.M
	if K != 0 {
		goto u
	}
	L = b + 72
	ah = m.G0
	u = ah - 16
	m.G0 = u
	l = Fn4125(m)
	a = m.M
	if l == 0 {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = *(*int32)(unsafe.Add(a, _consts[123]))
	if aj == 2 {
		goto w
	}
	Fn8564(m, u+15)
	a = m.M
w:
	ak = *(*int32)(unsafe.Add(a, _consts[124]))
	if ai == ak {
		goto x
	}
	Fn8565(m, L, l)
	a = m.M
y:
	m.G0 = u + 16
	U = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	N = 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	al = Fn8801(m, r, b+24, b+12, 19618064)
	a = m.M
	if al != 0 {
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = am
	Y = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Y
	*(*uint8)(unsafe.Add(a, uint32(l0)+46)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(l0)+43)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+200)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+47)) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+198)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(ao)
	x = 0
	goto f
B:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	if r == 0 {
		goto C
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if h == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(C < 1073741824) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	goto a
C:
	i = Fn12723(m, 8)
	a = m.M
	if i == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 86
	*(*int32)(unsafe.Add(a, uint32(i))) = 19592284
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19591068
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(D)
	x = E
	goto f
A:
	ap = m.G0
	c = ap - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 111
	z = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(z)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(z)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn8571(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if d != 0 {
		goto E
	}
	y = 1
F:
	t = d
	p = base.I64_extend_i32_u(d)<<32 | y
	goto i
s:
	t = -2147483647
	p = f
	goto i
q:
	J = I ^ H
	goto r
E:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	s = Fn12723(m, d)
	a = m.M
	if s == 0 {
		goto D
	}
	if d == 0 {
		goto G
	}
	base.MemoryCopy(m, s, aa, d)
G:
	y = base.I64_extend_i32_u(s)
	goto F
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	N = 0
	goto z
x:
	Fn8570(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8566(m, L)
	a = m.M
	goto y
o:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if e != 0 {
		goto H
	}
	A = 1
I:
	w = e
	q = base.I64_extend_i32_u(e)<<32 | A
	goto e
n:
	w = -2147483647
	q = f
	goto e
l:
	T = S ^ R
	goto m
H:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	v = Fn12723(m, e)
	a = m.M
	if v == 0 {
		goto p
	}
	if e == 0 {
		goto J
	}
	base.MemoryCopy(m, v, aq, e)
J:
	A = base.I64_extend_i32_u(v)
	goto I
}
func Fn9364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ai, aj, b, ak, al, am, f, F, G, an, ao, ap, aq, ar, H, k int32
	var as, I, at, h, au, J, av, r, g, K, aw, ax, l, L, ay, e int32
	var s, N, t, O, az, P, u, v, aA, aB, aC, aD, aE, w, Q, aF int32
	var R, x, y, aG, n, S, aH, aI, T, aJ, z, U, A, o, V, p int32
	var W, aK, aL, X, B, aM, Y, C, c, i, aN, j, aO, aP, Z, aa int32
	var q, ab, ac, D, ad, aQ, ae, aR, aS, d, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, af, a1, E, ag, a2, a3, a4, a5, ah int64
	ai = l3
	aj = m.G0
	b = aj - 144
	m.G0 = b
	ak = *(*int32)(unsafe.Add(a, _consts[128]))
	if ak == 2 {
		goto g
	}
	al = 0
	am = m.G0
	f = am - 16
	m.G0 = f
	F = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = al
	G = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b + 143
	an = *(*int32)(unsafe.Add(a, _consts[128]))
	if an != 2 {
		goto h
	}
	Fn4273(m, G)
	a = m.M
	ao = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = F
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if ap == ao {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = f + 16
g:
	aq = 0
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	Fn9367(m, b+8, ar)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	*(*uint8)(unsafe.Add(a, uint32(b)+102)) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aV
	*(*uint8)(unsafe.Add(a, uint32(b)+91)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(b)+103)) = uint8(aq)
	I = 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H + k*I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 103
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 102
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 91
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 143
	Fn9368(m, b+116, b+I)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if at == -1 {
		goto i
	}
	h = Fn12723(m, 48)
	a = m.M
	if h == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = au
	aW = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(h))) = aW
	J = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 4
	av = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = av
	aX = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	r = 12
	g = J
	K = h
k:
	Fn9368(m, b+128, b+16)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aw == -1 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if g != ax {
		w = K
		goto d
	}
	l = b + 104
	L = 1
	ay = m.G0
	e = ay - 16
	m.G0 = e
	s = L + g
	if uint32(L) <= uint32(s) {
		goto m
	}
	N = 0
	Fn8633(m, N, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn9370(m, f+4)
	a = m.M
	goto c
e:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aT != 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
		Fn12726(m, aU)
		a = m.M
	}
	m.G0 = b + 144
	return
n:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	aS = m.G0
	d = aS - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 56
	ah = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ah)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ah)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19583708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8571(m, 4, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if l2 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	af = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4631))<<(uint(af)%64) | base.I64_extend_i32_u(b+128)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(af)%64) | base.I64_extend_i32_u(b+56)
	Fn8591(m, l0, 16780775, b+16)
	a = m.M
	goto e
f:
	Fn8796(m, b+128, o, A, 19775650, 1)
	a = m.M
	p = o
	W = A
q:
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if aK != 0 {
		aL = *(*int32)(unsafe.Add(a, uint32(p+4)))
		Fn12726(m, aL)
		a = m.M
	}
	X = W + -1
	if X != 0 {
		p = p + 12
		W = X
		goto q
	}
	if V == 0 {
		goto b
	}
	Fn12726(m, o)
	a = m.M
	goto b
a:
	z = Fn12723(m, 12)
	a = m.M
	if z == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4725))<<32 | base.I64_extend_i32_u(b+143)
	Fn8591(m, z, 16968277, b+16)
	a = m.M
	U = 1
	A = U
	o = z
	V = U
	goto f
r:
	if x != -1 {
		A = g
		o = y
		V = x
		goto f
	}
	goto a
i:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+103)))
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 4294967296
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+103)))
	if aG != 1 {
		goto r
	}
	n = y
	S = g
s:
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if aH != 0 {
		aI = *(*int32)(unsafe.Add(a, uint32(n+4)))
		Fn12726(m, aI)
		a = m.M
	}
	T = S + -1
	if T != 0 {
		n = n + 12
		S = T
		goto s
	}
	if x == 0 {
		goto a
	}
	Fn12726(m, y)
	a = m.M
	goto a
d:
	Q = w + r
	aF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aF
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(Q))) = a0
	R = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	r = r + 12
	g = R
	K = w
	goto k
t:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	w = aE
	goto d
m:
	t = 4
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	az = *(*int32)(unsafe.Add(a, uint32(l)+4))
	P = O << 1
	if uint32(s) < uint32(P) {
		goto u
	}
	u = s
v:
	if uint32(u) < uint32(t) {
		goto w
	}
	v = u
x:
	Fn8635(m, e+t, O, az, v, 4, 12)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aA != 1 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, aB, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	u = P
	goto v
w:
	v = t
	goto x
y:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aD
	m.G0 = e + 16
	goto t
p:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	B = 1
	aM = base.B2i32(k != B)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	if k != B {
		goto z
	}
	Y = B
A:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	C = 16
	c = b + C
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = m.G0
	j = aN - C
	m.G0 = j
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+87)))
	if aP&C != 0 {
		goto B
	}
	Z = *(*int32)(unsafe.Add(a, _consts[48]))
	if 1073741823 < Z {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = Z + 1
C:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
D:
	q = Fn12722(m, 8)
	a = m.M
	if q == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
F:
	m.G0 = j + 16
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aR != 0 {
		goto n
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	E = 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4631))<<(uint(E)%64) | base.I64_extend_i32_u(b+128)
	ag = base.I64_extend_i32_u(int32(4606)) << (uint(E) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag | base.I64_extend_i32_u(b+56)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag | base.I64_extend_i32_u(b+116)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4630))<<(uint(E)%64) | base.I64_extend_i32_u(b+104)
	Fn8591(m, l0, 16780749, b+16)
	a = m.M
	goto e
z:
	Y = 19780195
	goto A
E:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	ad = Fn3114(m, i, j+12)
	a = m.M
	if ad == D {
		goto G
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
	ae = D
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	goto F
G:
	Fn8616(m, b+24)
	a = m.M
	ae = 1
	goto H
}
func Fn10121(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, au, b, av, aw, q, ax, ay, h, r, s, az, aA, aB, aC, t int32
	var aD, u, aE, v, aF, aG, w, i, l, c, f, aH, x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, d, e, am, an, n, j, ao, ap, o, aq, aI, p int32
	var k, aJ, aK, aL, ar, aM, g int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, as int64
	_ = at
	at = 0
	au = m.G0
	b = au - 96
	m.G0 = b
	aN = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aN
	av = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 95
	if av == 2 {
		t = 20507156
		goto g
	}
	aw = 20507152
	q = b + 48
	ax = 0
	ay = m.G0
	h = ay - 32
	m.G0 = h
	r = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = ax
	s = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	az = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = az
	aO = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aO
	aA = *(*int32)(unsafe.Add(a, _consts[131]))
	if aA != 2 {
		goto h
	}
	Fn4273(m, s)
	a = m.M
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = r
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if aC == aB {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = h + 32
	t = 20507156
g:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn9339(m, b+48, aD, u)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aE != 1 {
		goto i
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
j:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	o = 1
d:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o)
	m.G0 = b + 96
	return
h:
	Fn8670(m, aw, h+8)
	a = m.M
	goto c
k:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aq = b + 56
	aI = m.G0
	p = aI - 16
	m.G0 = p
	k = Fn4125(m)
	a = m.M
	if k == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aK = *(*int32)(unsafe.Add(a, _consts[123]))
	if aK == 2 {
		goto n
	}
	Fn8564(m, p+15)
	a = m.M
n:
	aL = *(*int32)(unsafe.Add(a, _consts[124]))
	if aJ == aL {
		goto o
	}
	Fn8565(m, aq, k)
	a = m.M
p:
	m.G0 = p + 16
	aX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	ar = 8
	aM = m.G0
	g = aM - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(g))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + ar
	as = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(as)%64) | base.I64_extend_i32_u(g+ar)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(as)%64) | base.I64_extend_i32_u(g)
	Fn8594(m, 16780435, g+16, 19582020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	j = Fn12723(m, 8)
	a = m.M
	if j == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 70
	*(*int32)(unsafe.Add(a, uint32(j))) = 19598608
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ao)
	o = ap
	goto d
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(n)
	o = 0
	goto d
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = Fn3114(m, i, b+8)
	a = m.M
	if c == l {
		goto l
	}
	f = 1
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch aH + -5 {
	case 0:
		goto r
	default:
		d = l
		e = f
	case 3:
		goto s
	}
a:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto f
	}
	Fn2144(m, i)
	a = m.M
f:
	if e != 0 {
		goto q
	}
	n = d
	goto b
t:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w != 0 {
		i = w
		goto e
	}
	n = 0
	goto b
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v != 0 {
		i = v
		goto e
	}
	if l2 == 0 {
		n = 0
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn9339(m, b+8, aF, u)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aG != 1 {
		goto t
	}
	goto j
s:
	O = 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((P+-65)&255) < 26 {
		goto u
	}
	Q = O
v:
	if (Q|P)&255 != 116 {
		d = O
		e = f
		goto a
	}
	R = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((S+-65)&255) < 26 {
		goto w
	}
	T = R
x:
	if (T|S)&255 != 114 {
		d = R
		e = f
		goto a
	}
	U = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((V+-65)&255) < 26 {
		goto y
	}
	W = U
z:
	if (W|V)&255 != 117 {
		d = U
		e = f
		goto a
	}
	X = 0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32((Y+-65)&255) < 26 {
		goto A
	}
	Z = X
B:
	if (Z|Y)&255 != 110 {
		d = X
		e = f
		goto a
	}
	aa = 0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if uint32((ab+-65)&255) < 26 {
		goto C
	}
	ac = aa
D:
	if (ac|ab)&255 != 99 {
		d = aa
		e = f
		goto a
	}
	ad = 0
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if uint32((ae+-65)&255) < 26 {
		goto E
	}
	af = ad
F:
	if (af|ae)&255 != 97 {
		d = ad
		e = f
		goto a
	}
	ag = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if uint32((ah+-65)&255) < 26 {
		goto G
	}
	ai = ag
H:
	if (ai|ah)&255 != 116 {
		d = ag
		e = f
		goto a
	}
	aj = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if uint32((ak+-65)&255) < 26 {
		goto I
	}
	al = aj
J:
	d = aj
	e = base.B2i32((al|ak)&255 != 101)
	goto a
r:
	x = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((y+-65)&255) < 26 {
		goto K
	}
	z = x
L:
	if (z|y)&255 != 101 {
		d = x
		e = f
		goto a
	}
	A = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((B+-65)&255) < 26 {
		goto M
	}
	C = A
N:
	if (C|B)&255 != 114 {
		d = A
		e = f
		goto a
	}
	D = 0
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((E+-65)&255) < 26 {
		goto O
	}
	F = D
P:
	if (F|E)&255 != 114 {
		d = D
		e = f
		goto a
	}
	G = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32((H+-65)&255) < 26 {
		goto Q
	}
	I = G
R:
	if (I|H)&255 != 111 {
		d = G
		e = f
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if uint32((J+-65)&255) < 26 {
		goto S
	}
	K = 0
T:
	L = (K | J) & 255
	N = 114
	d = base.B2i32(L == N)
	e = base.B2i32(L != N)
	goto a
K:
	z = 32
	goto L
M:
	C = 32
	goto N
O:
	F = 32
	goto P
Q:
	I = 32
	goto R
S:
	K = 32
	goto T
u:
	Q = 32
	goto v
w:
	T = 32
	goto x
y:
	W = 32
	goto z
A:
	Z = 32
	goto B
C:
	ac = 32
	goto D
E:
	af = 32
	goto F
G:
	ai = 32
	goto H
I:
	al = 32
	goto J
o:
	Fn8570(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8566(m, aq)
	a = m.M
	goto p
}
func Fn10201(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aJ, b, aK, aL, X, s, H, aM, Y, Z, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aa, ab, t, ac, ad, ae, af, ag, ah, I, u, J, aV, ai int32
	var aj, aW, K, c, f, d, p, h, k, ak, v, w, aX, al, am, x int32
	var aY, an, ao, ap, y, aq, ar, as, at, au, av, L, z, A, aZ, aw int32
	var N, q, r, a0, l, a1, B, ax, a2, i, O, ay, az, a3, aA, aB int32
	var P, Q, a4, a5, a6, a7, a8, a9, C, D, R, E, S, e, n, g int32
	var o, ba, F, aC, bb, j, T, aD, aE, bc, aF, aG, U, V, bd, be int32
	var bf, bg, bh, bi, G, aH, W, aI int32
	var bj int64
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	if l2 == 0 {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aK == 95 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2+-1))))
	if aL == 95 {
		goto a
	}
	if uint32(l2) < 8 {
		goto p
	}
	X = (l1 + 3) & -4
	if X == l1 {
		goto q
	}
	s = X - l1
	H = 0
r:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+H))))
	if aM == 95 {
		goto b
	}
	Y = H + 1
	if s != Y {
		H = Y
		goto r
	}
	Z = l2 + -8
	if uint32(Z) < uint32(s) {
		u = s
		goto i
	}
	aa = s
	ab = Z
s:
	t = aa
t:
	ac = 16843008
	ad = l1 + t
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = 1600085855
	ag = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ah = -2139062144
	if (ac-(ae^af)|ae)&(ac-(ag^af)|ag)&ah != ah {
		u = t
		goto i
	}
	I = t + 8
	if uint32(I) <= uint32(ab) {
		t = I
		goto t
	}
	u = I
i:
	if l2 == u {
		goto a
	}
	J = u
u:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1+J))))
	if aV == 95 {
		goto b
	}
	ai = J + 1
	if l2 == ai {
		goto a
	}
	J = ai
	goto u
j:
	m.G0 = b + 96
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto j
d:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 4294967296
	c = K
	f = 1
	d = K
v:
	p = d
w:
	h = l1 + p
	k = l2 - p
	if 7 < uint32(k) {
		goto x
	}
	if l2 != p {
		goto y
	}
	e = c
	n = f
	g = d
c:
	o = l2 - g
	ba = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(o) <= uint32(ba-e) {
		goto z
	}
	F = b + 84
	aC = 1
	bb = m.G0
	j = bb - 16
	m.G0 = j
	T = o + e
	if uint32(o) <= uint32(T) {
		goto A
	}
	aD = 0
	Fn8633(m, aD, aD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aj = b + 16
	Fn8629(m, aj, l1, l2, 19599368, 2)
	a = m.M
	Fn8630(m, b+4, aj)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aW != 0 {
		goto a
	}
	goto d
q:
	aa = 0
	ab = l2 + -8
	goto s
p:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aN == 95 {
		goto k
	}
	if l2 == 1 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if aO == 95 {
		goto k
	}
	if l2 == 2 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if aP == 95 {
		goto b
	}
	if l2 == 3 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if aQ == 95 {
		goto b
	}
	if l2 == 4 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aR == 95 {
		goto b
	}
	if l2 == 5 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if aS == 95 {
		goto b
	}
	if l2 == 6 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if aT != 95 {
		goto a
	}
	goto b
k:
	if 2 < uint32(l2) {
		goto b
	}
	if l2 != 2 {
		goto d
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if aU == 24415 {
		goto a
	}
	goto d
B:
	e = c
	n = f
	g = d
	goto c
e:
	q = N + p
	r = q + 1
	if uint32(l2) <= uint32(q) {
		goto l
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+q))))
	if a0 != 95 {
		goto l
	}
	l = q - d
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(l) <= uint32(a1-c) {
		goto C
	}
	B = b + 84
	ax = 1
	a2 = m.G0
	i = a2 - 16
	m.G0 = i
	O = l + c
	if uint32(l) <= uint32(O) {
		goto D
	}
	ay = 0
	Fn8633(m, ay, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if k != z {
		goto E
	}
	e = c
	n = f
	g = d
	goto c
m:
	y = ao
F:
	aq = 16843008
	ar = h + y
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = 1600085855
	au = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	av = -2139062144
	if (aq-(as^at)|as)&(aq-(au^at)|au)&av != av {
		z = y
		goto f
	}
	L = y + 8
	if uint32(L) <= uint32(ap) {
		y = L
		goto F
	}
	z = L
	goto f
G:
	ao = 0
	ap = k + -8
	goto m
y:
	x = 0
H:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(h+x))))
	if aY == 95 {
		N = x
		goto e
	}
	an = x + 1
	if k != an {
		x = an
		goto H
	}
	e = c
	n = f
	g = d
	goto c
x:
	ak = (h + 3) & -4
	if ak == h {
		goto G
	}
	v = ak - h
	w = 0
I:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(h+w))))
	if aX == 95 {
		N = w
		goto e
	}
	al = w + 1
	if v != al {
		w = al
		goto I
	}
	am = k + -8
	if uint32(am) < uint32(v) {
		z = v
		goto f
	}
	ao = v
	ap = am
	goto m
E:
	A = z
J:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h+A))))
	if aZ != 95 {
		goto K
	}
	N = A
	goto e
L:
	e = c
	n = f
	g = d
	goto c
K:
	aw = A + 1
	if k != aw {
		A = aw
		goto J
	}
	goto L
l:
	if uint32(r) <= uint32(l2) {
		p = r
		goto w
	}
	goto B
g:
	S = R + l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	if uint32(r) <= uint32(l2) {
		c = S
		f = E
		d = r
		goto v
	}
	e = S
	n = E
	g = r
	goto c
n:
	if l == 0 {
		R = C
		E = D
		goto g
	}
	base.MemoryCopy(m, D+C, l1+d, l)
	R = C
	E = D
	goto g
C:
	if q == d {
		R = c
		E = f
		goto g
	}
	C = c
	D = f
	goto n
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	C = a9
	D = a8
	goto n
D:
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aA = 8
	aB = az << 1
	if uint32(O) < uint32(aB) {
		goto N
	}
	P = O
O:
	if uint32(P) < uint32(aA) {
		goto P
	}
	Q = P
Q:
	Fn8635(m, i+4, az, a3, Q, ax, ax)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a4 != 1 {
		goto R
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, a5, a6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	P = aB
	goto O
P:
	Q = aA
	goto Q
R:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = Q
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = a7
	m.G0 = i + 16
	goto M
h:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
	aI = W + o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	goto j
o:
	if o == 0 {
		W = G
		goto h
	}
	base.MemoryCopy(m, aH+G, l1+g, o)
	W = G
	goto h
z:
	if l2 == g {
		W = e
		goto h
	}
	G = e
	aH = n
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	G = bi
	aH = bh
	goto o
A:
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	bc = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aF = 8
	aG = aE << 1
	if uint32(T) < uint32(aG) {
		goto T
	}
	U = T
U:
	if uint32(U) < uint32(aF) {
		goto V
	}
	V = U
W:
	Fn8635(m, j+4, aE, bc, V, aC, aC)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bd != 1 {
		goto X
	}
	be = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, be, bf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	U = aG
	goto U
V:
	V = aF
	goto W
X:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = V
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bg
	m.G0 = j + 16
	goto S
}
func Fn10400(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var as, b, at, au, d, av, D, aw, ax, ay, E, F, az, aA, u, aB int32
	var v, G, j, H, I, aC, aD, aE, aF, aG, aH, aI, aJ, aK, w, aL int32
	var f, J, aM, l, K, L, N, O, aN, P, x, aO, aP, Q, n, aQ int32
	var aR, aS, aT, g, R, S, aU, aV, aW, aX, o, T, aY, U, c, aZ int32
	var h, p, V, q, r, a0, k, W, a1, y, s, a2, a3, a4, X, Y int32
	var a5, Z, aa, ab, ac, a6, z, t, a7, a8, a9, ba, ad, ae, bb, bc int32
	var af, ag, A, ah, ai, aj, bd, ak, al, be, i, B, am, bf, bg, bh int32
	var an, ao, bi, e int32
	var C, ap, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, aq, bv int64
	var bw, bx, by, bz, bA, bB, ar int64
	_ = bd
	as = m.G0
	b = as - 128
	m.G0 = b
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if at == 3 {
		goto k
	}
	au = m.G0
	d = au - 16
	m.G0 = d
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(D)
	if av != D {
		goto d
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = aw
	ay = Fn4272(m)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(E)
	if E == F {
		goto l
	}
	Fn4273(m, ay)
	a = m.M
	az = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = ax
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if aA == az {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if C == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = C
	u = *(*int32)(unsafe.Add(a, _consts[132]))
	if 2 < uint32(u) {
		goto n
	}
	aB = Fn11390(m, u)
	a = m.M
	j = aB
o:
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = H + -1
	ap = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if H != 1 {
		goto p
	}
	Fn11391(m, j)
	a = m.M
p:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ap
	if C == ap {
		goto q
	}
m:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(I)
	aC = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = I
	aD = Fn4272(m)
	a = m.M
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if aE == 3 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	Fn11404(m, l1+28, d+8)
	a = m.M
r:
	Fn4273(m, aD)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = aC
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if aG == aF {
		goto s
	}
	Fn8563(m)
	a = m.M
s:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aH != 1 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aI != 0 {
		goto e
	}
	m.G0 = d + 16
	w = l1 + 24
t:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	f = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
u:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(f+85))))
	if aM&2 == 0 {
		goto v
	}
	l = *(*int32)(unsafe.Add(a, uint32(f+440)))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		P = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 1
	x = l
w:
	if x != 0 {
		goto x
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = aP + 88
	n = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aO
	if n == 0 {
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aR = *(*int32)(unsafe.Add(a, _consts[123]))
	if aR == 2 {
		goto z
	}
	aS = 0
	aT = m.G0
	g = aT - 16
	m.G0 = g
	R = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = aS
	S = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b + 127
	aU = *(*int32)(unsafe.Add(a, _consts[123]))
	if aU != 2 {
		goto A
	}
	Fn4273(m, S)
	a = m.M
	aV = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = R
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if aW == aV {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = g + 16
z:
	aX = *(*int32)(unsafe.Add(a, _consts[124]))
	if aQ == aX {
		goto B
	}
	o = b + 88
	T = 0
	aY = m.G0
	U = 48
	c = aY - U
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(T)
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aZ)
	Fn11411(m, c+36, c+47)
	a = m.M
	bj = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = bm
	m.G0 = c + U
C:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = b + 88
	bn = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bq
	r = Fn12723(m, 13)
	a = m.M
	if r != 0 {
		goto D
	}
	Fn8571(m, 1, 13)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bi = m.G0
	e = bi - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 127
	ar = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ar)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ar)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aJ != 1 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aK != 0 {
		goto h
	}
	w = l1 + 24
	goto t
e:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn11405(m, d, d+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10203(m, d+8, 17063712, 20103702, 20103736)
	a = m.M
	goto i
n:
	v = u + -8
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
	if G <= -1 {
		goto i
	}
	j = v
	goto o
b:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto j
	}
	Fn2144(m, f)
	a = m.M
j:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if be == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if B == 0 {
		goto F
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if am == 0 {
		goto G
	}
	m.T0[am].(func(*base.Module, int32))(m, B)
	a = m.M
G:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bf != 0 {
		Fn12726(m, B)
		a = m.M
	}
a:
	m.G0 = b + 128
	return
D:
	aj = 13
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	bd = 0
	bA = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(r)+5)) = bA
	bB = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(r))) = bB
	Fn8816(m, b+40)
	a = m.M
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	k = Fn2152(m, a0)
	a = m.M
	if k != 0 {
		goto H
	}
	W = b + 88
	a1 = m.G0
	y = a1 - 16
	m.G0 = y
	s = Fn4125(m)
	a = m.M
	if s == 0 {
		goto I
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a3 = *(*int32)(unsafe.Add(a, _consts[123]))
	if a3 == 2 {
		goto J
	}
	Fn8564(m, y+15)
	a = m.M
J:
	a4 = *(*int32)(unsafe.Add(a, _consts[124]))
	if a2 == a4 {
		goto K
	}
	Fn8565(m, W, s)
	a = m.M
L:
	m.G0 = y + 16
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	br = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(int32(4643))<<32 | base.I64_extend_i32_u(b+4)
	Fn8591(m, l0, 16998461, b+80)
	a = m.M
	Fn8816(m, b+40)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ai
	if ai != 0 {
		goto b
	}
	Fn2144(m, A)
	a = m.M
	goto b
f:
	x = P
	goto w
v:
	L = *(*int32)(unsafe.Add(a, uint32(f+12)))
	N = Fn12692(m, L, 46)
	a = m.M
	if N != 0 {
		goto M
	}
	O = L
N:
	aN = Fn3052(m, O)
	a = m.M
	P = aN
	goto f
M:
	O = N + 1
	goto N
y:
	h = b + 88
	p = Fn12722(m, 8)
	a = m.M
	if p != 0 {
		goto O
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn11406(m, g+4)
	a = m.M
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(p))) = 19765396
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(V)
	goto C
H:
	Fn8802(m, b+8, k)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X == 0 {
		goto P
	}
	aq = 32
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(int32(4606))<<(uint(aq)%64) | base.I64_extend_i32_u(b+20)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(int32(4643))<<(uint(aq)%64) | base.I64_extend_i32_u(b+4)
	Fn8591(m, l0, 16780435, b+80)
	a = m.M
Q:
	if !(a5 < 1) {
		Fn12726(m, Y)
		a = m.M
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto c
	}
	Fn2144(m, k)
	a = m.M
	goto c
K:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn8566(m, W)
	a = m.M
	goto L
P:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967296
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = Fn2152(m, aa)
	a = m.M
	if ab != 0 {
		goto R
	}
	ac = b + 88
	a6 = m.G0
	z = a6 - 16
	m.G0 = z
	t = Fn4125(m)
	a = m.M
	if t == 0 {
		goto S
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a8 = *(*int32)(unsafe.Add(a, _consts[123]))
	if a8 == 2 {
		goto T
	}
	Fn8564(m, z+15)
	a = m.M
T:
	a9 = *(*int32)(unsafe.Add(a, _consts[124]))
	if a7 == a9 {
		goto U
	}
	Fn8565(m, ac, t)
	a = m.M
V:
	m.G0 = z + 16
	bv = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = by
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = 1
	ae = ba
W:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	bb = Fn8801(m, ae, b+40, b+28, 19618064)
	a = m.M
	if bb != 0 {
		goto E
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bc
	bz = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	ad = Z
	ae = aa
	goto W
U:
	Fn8570(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn8566(m, ac)
	a = m.M
	goto V
F:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[121]))
	if !(bg < bh) {
		Fn8601(m, i)
		a = m.M
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
	goto a
}
func Fn10560(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aX, b, ac, ad, i, ae, af, t, o, aY, ag, G, w, ah, c, f int32
	var ai, aj, aZ, a0, x, a1, y, z, H, ak, l, al, a2, I, J, K int32
	var L, am, N, an, ao, ap, aq, p, ar, j, as, a3, h, at, O, au int32
	var av, aw, a4, a5, a6, ax, ay, az, a7, a8, aA, u, q, a9, aB, P int32
	var aC, A, aD, B, e, aE, ba, C, aF, aG, aH, Q, R, d, g, aI int32
	var aJ, bb, bc, D, bd, E, F, S, aK, n, aL, be, T, U, V, W int32
	var aM, X, aN, aO, r, bf, aP, aQ, s, aR, k, aS, bg, v, aT, bh int32
	var bi, aU, bj, bk, aV, aW, Y, Z, aa, ab int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int64
	var bB, bC float64
	aX = m.G0
	b = aX - 64
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ac < 0 {
		goto q
	}
	ad = 3
r:
	switch ad {
	default:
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
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483648
a:
	m.G0 = b + 64
	return
z:
	Fn8571(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483643
	goto a
A:
	if i != 0 {
		goto B
	}
	aW = 0
	Z = aW
	aa = aW
	ab = 1
	goto e
f:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8571(m, 8, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn11121(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	q = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if 67108864 <= uint32(q) {
		goto f
	}
	if q != 0 {
		goto E
	}
	aQ = 8
F:
	s = Fn12723(m, 20)
	a = m.M
	if s == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(s))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483641
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aR + -1
	if aR != 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aS == 0 {
		goto H
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	v = bg
	aT = aS
I:
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if bh < 1 {
		goto J
	}
	bi = *(*int32)(unsafe.Add(a, uint32(v+4)))
	Fn12725(m, bi)
	a = m.M
J:
	Fn11349(m, v+16)
	a = m.M
	aU = aT + -1
	if aU != 0 {
		v = v + 32
		aT = aU
		goto I
	}
H:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bj == 0 {
		goto K
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn12725(m, bk)
	a = m.M
K:
	if k == -1 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aV + -1
	if aV != 1 {
		goto g
	}
	Fn12725(m, k)
	a = m.M
g:
	goto a
x:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	o = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if 134217728 <= uint32(o) {
		goto f
	}
	if o != 0 {
		goto L
	}
	aq = 8
M:
	p = Fn12723(m, 20)
	a = m.M
	if p == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(p))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483642
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + -1
	if ar != 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+8)))
	as = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if as == 0 {
		goto N
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	h = a3 + 4
	at = as
O:
	O = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	if O < 0 {
		goto P
	}
	au = 3
Q:
	switch au {
	case 0, 1, 2, 4:
		goto b
	case 3:
		goto R
	case 5:
		goto S
	case 6:
		goto T
	default:
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + -1
	if aw != 1 {
		goto b
	}
	Fn9646(m, h)
	a = m.M
b:
	az = at + -1
	if az != 0 {
		h = h + 16
		at = az
		goto O
	}
N:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a7 == 0 {
		goto U
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn12725(m, a8)
	a = m.M
U:
	if j == -1 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aA + -1
	if aA != 1 {
		goto h
	}
	Fn12725(m, j)
	a = m.M
h:
	goto a
w:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if af == -1 {
		goto A
	}
	Z = af
	aa = i
	ab = ae
	goto e
v:
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
	goto a
u:
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	goto a
t:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	goto a
s:
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
	goto a
q:
	ad = ac ^ -2147483648
	goto r
L:
	aY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ag = o << 4
	G = Fn12723(m, ag)
	a = m.M
	if G == 0 {
		goto C
	}
	w = 0
	ah = o
V:
	c = b + 48
	f = aY + w
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if ai < 0 {
		goto W
	}
	aj = 3
X:
	switch aj {
	default:
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	case 6:
		goto ad
	case 7:
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
c:
	Fn10560(m, b+32, b+48)
	a = m.M
	ao = G + w
	bu = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(ao))) = bv
	ap = ah + -1
	if ap != 0 {
		w = w + 16
		ah = ap
		goto V
	}
	aq = G
	goto M
af:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	goto c
i:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn8633(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn8633(m, 4, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
	if an < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	goto c
ad:
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = am + 1
	if 0 <= am {
		goto af
	}
	goto i
ac:
	ak = -1
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a2 != ak {
		goto ai
	}
	J = al
	K = ak
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto c
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	bB = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = bB
	goto c
aa:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if x != 0 {
		goto aj
	}
	H = 4
k:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	goto c
Z:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	bt = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bt
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(aZ)
	goto c
W:
	aj = ai ^ -2147483648
	goto X
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = x << 2
	z = Fn12722(m, y)
	a = m.M
	if z == 0 {
		goto ah
	}
	if y == 0 {
		H = z
		goto k
	}
	base.MemoryCopy(m, z, a1, y)
	H = z
	goto k
ai:
	if l == 0 {
		J = 1
		K = 0
		goto j
	}
	I = Fn12722(m, l)
	a = m.M
	if I == 0 {
		goto ag
	}
	if l == 0 {
		goto ak
	}
	base.MemoryCopy(m, I, al, l)
ak:
	J = I
	K = l
	goto j
T:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay + -1
	if ay != 1 {
		goto b
	}
	Fn9647(m, h)
	a = m.M
	goto b
S:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a5 < 1 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	Fn12725(m, a6)
	a = m.M
	goto b
R:
	if O == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn12725(m, a4)
	a = m.M
	goto b
P:
	au = O ^ -2147483648
	goto Q
al:
	Fn8571(m, 8, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn11121(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aB = q << 5
	P = Fn12723(m, aB)
	a = m.M
	if P == 0 {
		goto al
	}
	aC = b + 16
	A = 0
	aD = q
an:
	B = a9 + A
	e = *(*int32)(unsafe.Add(a, uint32(B+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(B+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if ba == -1 {
		goto ao
	}
	if e == 0 {
		goto l
	}
	C = Fn12723(m, e)
	a = m.M
	if C == 0 {
		goto ap
	}
	if e == 0 {
		goto aq
	}
	base.MemoryCopy(m, C, aE, e)
aq:
	aF = -1
	if e != aF {
		R = C
		goto m
	}
	aG = C
	aH = aF
ar:
	Q = Fn12723(m, aH)
	a = m.M
	if Q == 0 {
		goto am
	}
	if e == 0 {
		goto as
	}
	base.MemoryCopy(m, Q, aG, e)
as:
	R = Q
m:
	d = b + 48
	g = B + 16
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if aI < 0 {
		goto at
	}
	aJ = 3
au:
	switch aJ {
	default:
	case 1:
		goto av
	case 2:
		goto aw
	case 3:
		goto ax
	case 4:
		goto ay
	case 5:
		goto az
	case 6:
		goto aA
	case 7:
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
d:
	aO = 32
	Fn10560(m, b+aO, b+48)
	a = m.M
	bx = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(aC))) = by
	r = P + A
	*(*int32)(unsafe.Add(a, uint32(r+8))) = e
	*(*int32)(unsafe.Add(a, uint32(r+4))) = R
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	bz = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(r+12))) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(r+20))) = bA
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(r+28))) = bf
	aP = aD + -1
	if aP != 0 {
		A = A + aO
		aD = aP
		goto an
	}
	aQ = P
	goto F
ap:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	R = 1
	goto m
ao:
	if e != 0 {
		aG = aE
		aH = e
		goto ar
	}
	goto l
aC:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	goto d
n:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn8633(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn8633(m, 4, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aN + 1
	if aN < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
	goto d
aA:
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aM + 1
	if 0 <= aM {
		goto aC
	}
	goto n
az:
	aK = -1
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if be != aK {
		goto aF
	}
	U = aL
	V = aK
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto d
ay:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	bC = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = bC
	goto d
ax:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if D != 0 {
		goto aG
	}
	S = 4
p:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	goto d
aw:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	bw = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bw
	goto d
av:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bb)
	goto d
at:
	aJ = aI ^ -2147483648
	goto au
aG:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	E = D << 2
	F = Fn12722(m, E)
	a = m.M
	if F == 0 {
		goto aE
	}
	if E == 0 {
		S = F
		goto p
	}
	base.MemoryCopy(m, F, bd, E)
	S = F
	goto p
aF:
	if n == 0 {
		U = 1
		V = 0
		goto o
	}
	T = Fn12722(m, n)
	a = m.M
	if T == 0 {
		goto aD
	}
	if n == 0 {
		goto aH
	}
	base.MemoryCopy(m, T, aL, n)
aH:
	U = T
	V = n
	goto o
B:
	Y = Fn12723(m, i)
	a = m.M
	if Y == 0 {
		goto z
	}
	if i == 0 {
		goto aI
	}
	base.MemoryCopy(m, Y, ae, i)
aI:
	Z = i
	aa = i
	ab = Y
	goto e
}
func Fn10599(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b6, c, b7, x, h, r, aq, y, b8, ar, b9, as, at, au, ca, av int32
	var cb, aw, ax, ay, az, aA, cc, aB, aC, aD, aE, aF, aG, aH, K, aI int32
	var L, aJ, aK, cd, ce, aL, aM, N, aN, aO, i, j, k, cf, cg, O int32
	var z, ch, aP, P, f, aQ, aR, ci, cj, A, ck, B, C, Q, aS, s int32
	var aT, cl, R, S, T, U, aU, V, aV, aW, cm, aX, aY, aZ, a0, a1 int32
	var a2, o, a3, t, W, cn, a4, co, X, Y, a5, cp, a6, a7, a8, a9 int32
	var ba, Z, aa, cq, bb, bc, bd, be, bf, bg, D, u, cr, bh, E, bi int32
	var cs, ct, bj, bk, bl, bm, F, bn, cu, cv, ab, bo, ac, cw, cx, cy int32
	var cz, bp, bq, b, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, d int32
	var e, cA, cB, cC, cD, cE, l, bC, cF, cG, ad, g, bD, bE, cH, cI int32
	var G, cJ, H, I, ae, bF, v, bG, cK, af, ag, ah, ai, bH, aj, bI int32
	var bJ, ak, cL, bK int32
	var cM, cN, cO, cP, cQ, cR, bL, bM, bN, bO, p, J, bP, w, bQ, al int64
	var bR, bS, bT, bU, cS, bV, bW, n, am, cT, bX, bY, bZ, an, q, b0 int64
	var b1, cU, b2, ao, cV, cW, b3, b4, ap, b5, cX int64
	var cY, cZ float64
	_, _ = cm, co
	b6 = m.G0
	c = b6 - 112
	m.G0 = c
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b7 != -2147483643 {
		goto w
	}
	x = c + 24
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 10 <= uint32(r) {
		goto x
	}
	aq = 1
	i = aq
	j = 0
	k = aq
b:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(x+i))) = uint8(j)
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if cf != 0 {
		goto y
	}
	if 10 < uint32(r) {
		z = 1
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+26))
	ak = cg
z:
	cL = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(cL)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bK = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32(ak) >> (uint(bK) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ak << (uint(bK) % 32)
h:
	m.G0 = c + 112
	return
c:
	bC = l & 255
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[135]))))
	cG = *(*int32)(unsafe.Add(a, uint32(bC<<2)+uint32(_consts[136])))
	ad = Fn12723(m, 72)
	a = m.M
	if ad != 0 {
		goto A
	}
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	a4 = cn + -48
	if 9 < uint32(a4&255) {
		l = o
		goto c
	}
	bL = base.I64_extend_i32_u(a4) & 255
	co = base.B2i32(17 < uint32(t))
	if 17 < uint32(t) {
		goto B
	}
	X = t
C:
	if X == 0 {
		bO = bL
		goto D
	}
	Y = W
	a5 = X
	bM = bL
E:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	a6 = cp + -48
	if 9 < uint32(a6&255) {
		l = o
		goto c
	}
	bN = bM*10 + base.I64_extend_i32_u(a6)&255
	a7 = a5 + -1
	if a7 != 0 {
		Y = Y + 1
		a5 = a7
		bM = bN
		goto E
	}
	bO = bN
D:
	if 17 < uint32(t) {
		goto F
	}
	a8 = 1
G:
	a9 = t + -18
	if uint32(t) < uint32(a9) {
		goto H
	}
	ba = a9
I:
	Z = ba
	aa = a8
	p = bO
J:
	if Z == 0 {
		goto K
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bb = cq + -48
	if 9 < uint32(bb&255) {
		l = o
		goto c
	}
	J = 0
	bP = 10
	w = 32
	bQ = int64(uint64(p) >> (uint(w) % 64))
	al = 4294967295
	bR = p & al
	bS = bP * bR
	bT = int64(uint64(bS)>>(uint(w)%64)) + bP*bQ
	bU = bT&al + J*bR
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = J*p + J + J*bQ + int64(uint64(bT)>>(uint(w)%64)) + int64(uint64(bU)>>(uint(w)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = bU<<(uint(w)%64) | bS&al
	cS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if cS != 0 {
		l = o
		goto c
	}
	bV = *(*int64)(unsafe.Add(a, uint32(c)))
	bW = bV + base.I64_extend_i32_u(bb)&255
	if uint64(bV) <= uint64(bW) {
		Z = Z + -1
		aa = aa + 1
		p = bW
		goto J
	}
	l = o
	goto c
j:
	a2 = aY
	o = aZ
	a3 = 0
	t = a0
	W = a1
	goto i
k:
	aY = h
	aZ = aX
	a0 = r + -1
	a1 = h + 1
	goto j
w:
	P = Fn12723(m, 72)
	a = m.M
	if P == 0 {
		goto L
	}
	f = c + 96
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aQ < 0 {
		goto M
	}
	aR = 3
N:
	switch aR {
	default:
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	case 5:
		goto S
	case 6:
		goto T
	case 7:
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483648
d:
	aW = c + 24
	Fn10560(m, aW, c+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = -1
	cm = 0
	cN = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cN
	cO = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cO
	cP = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cP
	cQ = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cQ
	cR = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = cR
	base.MemoryCopy(m, P, aW, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto h
x:
	y = 5
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ar = (b8 + -48) & 255
	if !(uint32(ar) <= 9) {
		i = 1
		j = y
		k = 1
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	as = b9 + -48
	if !(uint32(as&255) <= 9) {
		i = 1
		j = y
		k = 1
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if !(uint32((at+-48)&255) <= 9) {
		i = 1
		j = y
		k = 1
		goto b
	}
	au = 1
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	av = ca + -48
	if 9 < uint32(av&255) {
		i = au
		j = y
		k = au
		goto b
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if cb != 45 {
		i = 1
		j = 3
		k = 1
		goto b
	}
	aw = 6
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if !(uint32((ax+-48)&255) <= 9) {
		i = 1
		j = aw
		k = 1
		goto b
	}
	ay = 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if 9 < uint32((az+-48)&255) {
		i = ay
		j = aw
		k = ay
		goto b
	}
	aA = 1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	if cc != 45 {
		i = aA
		j = 3
		k = aA
		goto b
	}
	aB = 7
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if !(uint32((aC+-48)&255) <= 9) {
		i = 1
		j = aB
		k = 1
		goto b
	}
	aD = 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if 9 < uint32((aE+-48)&255) {
		i = aD
		j = aB
		k = aD
		goto b
	}
	aF = 1
	aG = 20
	aH = ax*10 + az + -16
	K = aH & 255
	if !(uint32(K) <= 12) {
		i = aF
		j = aG
		k = 1
		goto b
	}
	aI = 255
	L = as&aI*100 + ar*1000 + (at*10+32)&254 + av&aI
	aJ = int32(1) << (uint(K) % 32)
	if aJ&5546 != 0 {
		N = 31
		goto l
	}
	if aJ&2640 != 0 {
		goto V
	}
	if K != 2 {
		i = aF
		j = aG
		k = 1
		goto b
	}
	aK = L & 65535
	cd = base.I32_rem_u_s(aK, int32(100))
	if cd == 0 {
		goto W
	}
	aL = L & 3
X:
	if aL != 0 {
		goto Y
	}
	aM = 29
Z:
	N = aM
l:
	aN = aE + aC*10
	if uint32((aN+-17)&255) < uint32(N) {
		goto aa
	}
	aO = 1
	i = aO
	j = 21
	k = aO
	goto b
W:
	ce = base.I32_rem_u_s(aK, int32(400))
	aL = ce
	goto X
V:
	N = 30
	goto l
Y:
	aM = 28
	goto Z
aa:
	*(*uint8)(unsafe.Add(a, uint32(x)+4)) = uint8(aH)
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(L)
	i = 5
	j = aN + -16
	k = 0
	goto b
g:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch ch + -43 {
	case 0:
		goto ab
	default:
		aX = z
		goto k
	case 2:
		goto ac
	}
y:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if 1 < uint32(r) {
		z = O
		goto g
	}
	if r == 0 {
		l = O
		goto c
	}
	aX = O
	goto k
ab:
	aY = h + 1
	aZ = z
	a0 = r + -2
	a1 = h + 2
	goto j
ac:
	aP = 1
	a2 = h + aP
	o = z
	a3 = aP
	t = r + -2
	W = h + 2
	goto i
L:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = U
	goto d
m:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn8633(m, 1, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn8633(m, 4, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aV + 1
	if aV < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = V
	goto d
T:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aU + 1
	if 0 <= aU {
		goto ad
	}
	goto m
S:
	aS = -1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cl != aS {
		goto ag
	}
	S = aT
	T = aS
n:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483644
	cY = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = cY
	goto d
Q:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A != 0 {
		goto ah
	}
	Q = 4
o:
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(cj)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483646
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cM
	goto d
O:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483647
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(ci)
	goto d
M:
	aR = aQ ^ -2147483648
	goto N
ah:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = A << 2
	C = Fn12722(m, B)
	a = m.M
	if C == 0 {
		goto af
	}
	if B == 0 {
		Q = C
		goto o
	}
	base.MemoryCopy(m, C, ck, B)
	Q = C
	goto o
ag:
	if s == 0 {
		S = 1
		T = 0
		goto n
	}
	R = Fn12722(m, s)
	a = m.M
	if R == 0 {
		goto ae
	}
	if s == 0 {
		goto ai
	}
	base.MemoryCopy(m, R, aT, s)
ai:
	S = R
	T = s
	goto n
B:
	X = 18
	goto C
F:
	a8 = W + 18
	goto G
H:
	ba = 0
	goto I
K:
	if a3 != 0 {
		goto aj
	}
	if 0 <= p {
		n = p
		goto p
	}
	l = o
	goto c
p:
	bc = l2 & 255
	switch bc {
	default:
		D = bc
		q = n
	case 1:
		goto ak
	case 2:
		goto al
	}
f:
	u = c + 24
	if q < -62167219200 {
		goto am
	}
	if 253402300799 < q {
		goto an
	}
	b0 = q + 62167219200
	b1 = base.I64_div_u_s(b0, int64(31536000))
	cU = base.I64_div_u_s(b0, int64(86400))
	if q < -62135683200 {
		b3 = 0
		goto ao
	}
	b2 = -1
	ao = b1 + b2
	cV = base.I64_div_u_s(ao, int64(100))
	cW = base.I64_div_u_s(ao, int64(400))
	b3 = int64(uint64(ao)>>2) - cV + cW ^ b2
ao:
	cr = base.I32_rem_u_s(base.I32_wrap_i64(cU), int32(365))
	bh = base.I32_wrap_i64(b3 + base.I64_extend_i32_u(cr))
	E = base.I32_wrap_i64(b1)
	bi = E & 65535
	cs = base.I32_rem_u_s(bi, int32(100))
	if cs == 0 {
		goto ap
	}
	bj = E & 3
aq:
	bk = bh + 1
	if 32767 <= uint32(bh&65535) {
		goto ar
	}
	bp = base.B2i32(bj == 0)
	bq = E
	b = bk
as:
	if bp != 0 {
		goto at
	}
	br = b & 65535
	if uint32(br) < 32 {
		goto au
	}
	if uint32(br) < 60 {
		goto av
	}
	bs = b & 65535
	if uint32(bs) < 91 {
		goto aw
	}
	if uint32(bs) < 121 {
		goto ax
	}
	bt = b & 65535
	if uint32(bt) < 152 {
		goto ay
	}
	if uint32(bt) < 182 {
		goto az
	}
	bu = b & 65535
	if uint32(bu) < 213 {
		goto aA
	}
	if uint32(bu) < 244 {
		goto aB
	}
	bv = b & 65535
	if uint32(bv) < 274 {
		goto aC
	}
	if uint32(bv) < 305 {
		goto aD
	}
	if uint32(b&65535) < 335 {
		goto aE
	}
	d = 786432
	e = b + -78
a:
	b4 = 86400
	ap = base.I64_rem_s(q, b4)
	if ap < 0 {
		goto aF
	}
	b5 = ap
aG:
	*(*uint32)(unsafe.Add(a, uint32(u)+8)) = uint32(b5)
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e<<24 | d | bq&65535
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(cA)
q:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if cB != 1 {
		goto aH
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	l = cC
	goto c
aj:
	if 9223372036854775808 < uint64(p) {
		l = o
		goto c
	}
	n = 0 - p
	goto p
al:
	if -1 < n {
		bX = n
		goto r
	}
	if n != int64(-9223372036854775807-1) {
		goto aI
	}
	l = 37
	goto c
ak:
	am = base.I64_rem_s(n, int64(1000))
	bd = base.I32_wrap_i64(am) * 1000
	if am < 0 {
		goto aJ
	}
	be = bd
aK:
	cT = base.I64_div_s(n, int64(1000))
	D = be
	q = am>>63 + cT
	goto f
aJ:
	be = bd + 1000000
	goto aK
r:
	if uint64(bX) < 20000000001 {
		D = 0
		q = n
		goto f
	}
	bY = 1000
	bZ = base.I64_div_s(n, bY)
	an = n - bZ*bY
	bf = base.I32_wrap_i64(an) * 1000
	if an < 0 {
		goto aL
	}
	bg = bf
aM:
	D = bg
	q = an>>63 + bZ
	goto f
aI:
	bX = 0 - n
	goto r
aL:
	bg = bf + 1000000
	goto aM
an:
	cy = 38
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(cy)
	cz = 1
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(cz)
	goto q
am:
	cw = 37
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(cw)
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(cx)
	goto q
ap:
	ct = base.I32_rem_u_s(bi, int32(400))
	bj = ct
	goto aq
ar:
	bl = E
	bm = bk
aN:
	F = bl + -1
	bn = F & 65535
	cu = base.I32_rem_u_s(bn, int32(100))
	if cu == 0 {
		goto aO
	}
	ab = F & 3
aP:
	if ab != 0 {
		goto aQ
	}
	bo = 366
aR:
	ac = base.I32_extend16_s(bo + bm)
	if ac < 1 {
		bl = F
		bm = ac
		goto aN
	}
	bp = base.B2i32(ab == 0)
	bq = F
	b = ac
	goto as
aO:
	cv = base.I32_rem_u_s(bn, int32(400))
	ab = cv
	goto aP
aQ:
	bo = 365
	goto aR
aS:
	d = 655360
	e = b + -18
	goto a
aT:
	d = 589824
	e = b + 12
	goto a
aU:
	d = 524288
	e = b + 43
	goto a
aV:
	d = 458752
	e = b + 74
	goto a
aW:
	d = 393216
	e = b + 104
	goto a
aX:
	d = 327680
	e = b + -121
	goto a
aY:
	d = 262144
	e = b + -91
	goto a
aZ:
	d = 196608
	e = b + -60
	goto a
a0:
	d = 131072
	e = b + -31
	goto a
a1:
	d = 65536
	e = b
	goto a
aD:
	d = 655360
	e = b + -17
	goto a
aC:
	d = 589824
	e = b + 13
	goto a
aB:
	d = 524288
	e = b + 44
	goto a
aA:
	d = 458752
	e = b + 75
	goto a
az:
	d = 393216
	e = b + 105
	goto a
ay:
	d = 327680
	e = b + -120
	goto a
ax:
	d = 262144
	e = b + -90
	goto a
aw:
	d = 196608
	e = b + -59
	goto a
av:
	d = 131072
	e = b + -31
	goto a
au:
	d = 65536
	e = b
	goto a
s:
	d = 720896
	e = bB
	goto a
at:
	bw = b & 65535
	if uint32(bw) < 32 {
		goto a1
	}
	if uint32(bw) < 61 {
		goto a0
	}
	bx = b & 65535
	if uint32(bx) < 92 {
		goto aZ
	}
	if uint32(bx) < 122 {
		goto aY
	}
	by = b & 65535
	if uint32(by) < 153 {
		goto aX
	}
	if uint32(by) < 183 {
		goto aW
	}
	bz = b & 65535
	if uint32(bz) < 214 {
		goto aV
	}
	if uint32(bz) < 245 {
		goto aU
	}
	bA = b & 65535
	if uint32(bA) < 275 {
		goto aT
	}
	if uint32(bA) < 306 {
		goto aS
	}
	if uint32(b&65535) < 336 {
		goto a2
	}
	d = 786432
	e = b + -79
	goto a
aE:
	bB = b + -48
	goto s
a2:
	bB = b + -49
	goto s
aF:
	b5 = ap + b4
	goto aG
aH:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cD|D == 0 {
		cE = *(*int32)(unsafe.Add(a, uint32(c)+28))
		ak = cE
		goto z
	}
	l = 4
	goto c
A:
	g = c + 96
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bD < 0 {
		goto a3
	}
	bE = 3
a4:
	switch bE {
	default:
	case 1:
		goto a5
	case 2:
		goto a6
	case 3:
		goto a7
	case 4:
		goto a8
	case 5:
		goto a9
	case 6:
		goto ba
	case 7:
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483648
e:
	bJ = c + 24
	Fn10560(m, bJ, c+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cG
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -2147483583
	base.MemoryCopy(m, ad, bJ, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto h
bc:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ai
	goto e
t:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	Fn8633(m, 1, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	Fn8633(m, 4, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bI + 1
	if bI < 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aj
	goto e
ba:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bH + 1
	if 0 <= bH {
		goto bc
	}
	goto t
a9:
	bF = -1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cK != bF {
		goto bf
	}
	ag = bG
	ah = bF
u:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483643
	goto e
a8:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483644
	cZ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = cZ
	goto e
a7:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G != 0 {
		goto bg
	}
	ae = 4
v:
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(cI)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	goto e
a6:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483646
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cX
	goto e
a5:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483647
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(cH)
	goto e
a3:
	bE = bD ^ -2147483648
	goto a4
bg:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = G << 2
	I = Fn12722(m, H)
	a = m.M
	if I == 0 {
		goto be
	}
	if H == 0 {
		ae = I
		goto v
	}
	base.MemoryCopy(m, I, cJ, H)
	ae = I
	goto v
bf:
	if v == 0 {
		ag = 1
		ah = 0
		goto u
	}
	af = Fn12722(m, v)
	a = m.M
	if af == 0 {
		goto bd
	}
	if v == 0 {
		goto bh
	}
	base.MemoryCopy(m, af, bG, v)
bh:
	ag = af
	ah = v
	goto u
}
func Fn11238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bz, n, av, aw, ax, ay, Q, az, aA, R, aB, aC, S, T, U, aD int32
	var aE, c, b, bA, aF, bB, bC, bD, bE, bF, bG, bH, aG, aH, o, bI int32
	var p, bJ, aI, bK, V, aJ, aK, aL, aM, bL, bM, W, bN, aN, aO, bO int32
	var X, bP, bQ, aP, g, bR, q, bS, bT, aQ, r, bU, aR, aS, D, aT int32
	var bV, s, aU, aV, aW, Y, bW, bX, Z, bY, bZ, t, aX, aY, aZ, aa int32
	var b0, b1, b2, a0, ab, a1, b3, a2, ac, a3, ad, a4, u, E, F, G int32
	var h, H, b4, a5, b5, I, ae, a6, a7, a8, i, b6, v, b7, d, b8 int32
	var j, b9, a9, w, k, l, J, ba, bb, bc, bd, K, be, L, bf, af int32
	var ag, ah, e, f, ai, ca, N, x, cb, cc, bg, aj, y, O, ak, al int32
	var am, an, bh, bi, bj, bk, cd, ao, bl, bm, bn, ap, bo, aq, P, bp int32
	var ce, z, bq, br, bs, ar, cf, cg, as, ch, ci, A, bt, bu, bv, at int32
	var cj, ck, cl, bw, au, bx, cm, by, B, C int32
	_, _, _ = bU, b4, b8
	bz = m.G0
	n = bz - 16
	m.G0 = n
	av = int32(uint32(l2&57344) >> 13)
	aw = l3 + (av + 2)
	if uint32(aw) < uint32(l3) {
		goto g
	}
	if uint32(l5) < uint32(aw) {
		goto g
	}
	ax = l4 + l3<<1
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if uint32(ay^-1058816) < 4293855232 {
		goto t
	}
	Q = ay
u:
	az = av + 1
	aA = ax + 2
	if l2&4096 != 0 {
		u = az
		E = aA
		F = Q
		goto h
	}
	R = l1 + 4
	aB = l1 + 72
	aC = 1
	S = aC
	T = 0
	U = aA
	aD = az << (uint(aC) % 32)
v:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if uint32(aE^-1058816) < 4293855232 {
		goto w
	}
	c = aE
x:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if bA != 1 {
		goto y
	}
	if 4095 < uint32(c) {
		goto z
	}
y:
	aF = int32(uint32(c) >> 6)
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(aF) < uint32(bB) {
		goto A
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = bC + -1
d:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(q) < uint32(bT) {
		goto B
	}
	aQ = b
C:
	r = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bU = base.B2i32(r&-256 == 55296)
	if r&-256 == 55296 {
		goto D
	}
	aR = 0
E:
	aS = aR | c
	D = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(D) < 18 {
		goto F
	}
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	if aT != D {
		Z = aT
		goto i
	}
	bV = m.G0
	s = bV - 16
	m.G0 = s
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(aU) < 18 {
		aW = aU
		goto G
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aV < 0 {
		goto H
	}
	aW = aV
G:
	Fn11242(m, s+8, l1, int32(1)<<(uint(32-base.I32_clz(aW))%32))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if Y == -1 {
		goto I
	}
	if Y != 0 {
		goto J
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = n + 16
	return
h:
	G = l1 + 72
	h = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	H = 17
	b4 = base.B2i32(uint32(H) < uint32(h))
	if uint32(H) < uint32(h) {
		goto K
	}
	a5 = H
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(H) < uint32(h) {
		goto M
	}
	I = h
N:
	if uint32(u) <= uint32(a5-I) {
		N = h
		goto j
	}
	ae = I + u
	if uint32(ae) < uint32(I) {
		goto k
	}
	a6 = 0
	a7 = ae - base.B2i32(ae != a6)
	if a7 < a6 {
		goto k
	}
	a8 = n + 8
	i = int32(1) << (uint(32-base.I32_clz(a7)) % 32)
	b6 = m.G0
	v = b6 - 16
	m.G0 = v
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	b8 = base.B2i32(17 < uint32(d))
	if 17 < uint32(d) {
		goto O
	}
	j = d
P:
	if uint32(i) < uint32(j) {
		goto Q
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a9 = l1 + 4
	if 17 < uint32(d) {
		goto R
	}
	w = a9
S:
	if 17 < uint32(d) {
		goto T
	}
	k = 17
U:
	if uint32(i) < 18 {
		goto V
	}
	if d == i {
		af = -1
		goto e
	}
	l = i << 2
	J = 0
	if uint32(i) <= 1073741823 {
		goto W
	}
	e = J
	f = l
a:
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(a8))) = e
	m.G0 = v + 16
	ai = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ai == -1 {
		goto X
	}
	if ai != 0 {
		goto Y
	}
k:
	Fn8594(m, 19759052, 35, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ad = 0
	a4 = 65533
	if l2&4096 == ad {
		B = ad
		C = a4
		goto b
	}
	u = ad
	E = 1
	F = a4
	goto h
t:
	Q = 65533
	goto u
w:
	c = 65533
	goto x
z:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bF) <= uint32(c) {
		goto Z
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if bG != 0 {
		goto aa
	}
	aG = 1020
ab:
	aH = int32(uint32(c)>>14) + aG
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(aH) < uint32(o) {
		goto ac
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = bI + -1
c:
	q = g
	goto d
A:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(bD+aF<<1))))
	q = c&63 + bE
	goto d
Z:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = bR + -2
	goto d
l:
	g = aP + c&15
	goto c
ad:
	X = 1
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(p+W<<(uint(X)%32)))))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(p+aO<<(uint(X)%32)))))
	aP = bP<<(uint(aN<<(uint(X)%32)+2)%32)&196608 | bQ
	goto l
ae:
	Fn8672(m, 19757968, 93, 19758064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bH) <= uint32(c) {
		goto ae
	}
	aG = 64
	goto ab
ac:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(p+aH<<1))))
	aI = int32(uint32(c)>>9)&31 + bJ
	if !(uint32(aI) < uint32(o)) {
		bK = *(*int32)(unsafe.Add(a, uint32(b)+20))
		g = bK + -1
		goto c
	}
	V = int32(uint32(c) >> 4)
	aJ = V & 31
	aK = int32(*(*int16)(unsafe.Add(a, uint32(p+aI<<1))))
	aL = aK & 65535
	if aK < 0 {
		goto af
	}
	aM = aJ + aL
	if uint32(aM) < uint32(o) {
		goto ag
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = bL + -1
	goto c
af:
	W = int32(uint32(aJ)>>3) | V&24 + aL&32767
	if uint32(W) < uint32(o) {
		goto ah
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = bN + -1
	goto c
ag:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(p+aM<<1))))
	aP = bM
	goto l
ah:
	aN = V & 7
	aO = aN + W + 1
	if uint32(aO) < uint32(o) {
		goto ad
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = bO + -1
	goto c
B:
	aQ = bS + q<<2
	goto C
D:
	aR = r << 24
	goto E
m:
	if r&-256 == 55296 {
		goto ai
	}
	a2 = S
aj:
	if r == 2 {
		goto ak
	}
	ac = a2
al:
	a3 = aD + -2
	if a3 != 0 {
		S = S + 1
		T = ac
		U = U + 2
		aD = a3
		goto v
	}
	B = ac
	C = Q
	goto b
F:
	if D != 17 {
		a0 = D
		ab = aB
		a1 = R
		goto n
	}
	bZ = m.G0
	t = bZ - 16
	m.G0 = t
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(aX) < 18 {
		aZ = aX
		goto am
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aY < 0 {
		goto an
	}
	aZ = aY
am:
	Fn11242(m, t+8, l1, int32(1)<<(uint(32-base.I32_clz(aZ))%32))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aa == -1 {
		goto ao
	}
	if aa != 0 {
		goto ap
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Z + 1
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(bY+Z<<2))) = aS
	goto m
aq:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = bX
	goto i
J:
	bW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn8571(m, Y, bW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.G0 = s + 16
	goto aq
n:
	*(*int32)(unsafe.Add(a, uint32(a1+a0<<2))) = aS
	b3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = b3 + 1
	goto m
ar:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = b1
	ab = R
	a1 = b2
	goto n
ap:
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn8571(m, aa, b0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.G0 = t + 16
	goto ar
ai:
	a2 = T
	goto aj
ak:
	ac = T
	goto al
o:
	*(*int32)(unsafe.Add(a, uint32(aj))) = bl
	bm = 0
	bn = E + u<<1
	if ao == bn {
		B = bm
		C = F
		goto b
	}
	ap = ao
as:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if uint32(bo^-1058816) < 4293855232 {
		goto at
	}
	aq = bo | -16777216
au:
	P = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(P) < 18 {
		goto av
	}
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if bp != P {
		as = bp
		goto p
	}
	ce = m.G0
	z = ce - 16
	m.G0 = z
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(bq) < 18 {
		bs = bq
		goto aw
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if br < 0 {
		goto ax
	}
	bs = br
aw:
	Fn11242(m, z+8, l1, int32(1)<<(uint(32-base.I32_clz(bs))%32))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if ar == -1 {
		goto ay
	}
	if ar != 0 {
		goto az
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cd = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn11121(m, cd, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	x = l1 + 4
	if 18 <= uint32(N) {
		goto aA
	}
	bg = x
	aj = G
	y = N
	O = 17
aB:
	if uint32(y) < uint32(O) {
		goto aC
	}
	ao = E
	bl = y
	goto o
K:
	a5 = h
	goto L
M:
	I = b5
	goto N
X:
	ca = *(*int32)(unsafe.Add(a, uint32(G)))
	N = ca
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	e = -1
	f = ah
	goto a
Q:
	Fn8672(m, 19759952, 32, 19759984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	j = b7
	goto P
R:
	w = b9
	goto S
T:
	k = d
	goto U
e:
	e = af
	f = k
	goto a
aD:
	Fn12725(m, w)
	a = m.M
	af = ba
	goto e
W:
	if uint32(l) <= 2147483644 {
		goto aE
	}
	e = J
	f = l
	goto a
V:
	ba = -1
	if uint32(d) < 18 {
		af = ba
		goto e
	}
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = bb
	bc = j << 2
	if bc == bb {
		goto aF
	}
	base.MemoryCopy(m, a9, w, bc)
aF:
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = j
	bd = k << 2
	if 1073741823 < uint32(d) {
		goto aG
	}
	if uint32(bd) < 2147483645 {
		goto aD
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	Fn8600(m, 20105300, 43, v+8, 19697296, 19759036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	if uint32(d) < 18 {
		goto aH
	}
	K = k << 2
	if 1073741823 < uint32(d) {
		e = J
		f = K
		goto a
	}
	if 2147483645 <= uint32(K) {
		e = J
		f = K
		goto a
	}
	be = Fn12728(m, w, l)
	a = m.M
	if be == 0 {
		goto q
	}
	ag = be
	ah = K
	goto f
aI:
	bf = j << 2
	if bf == 0 {
		ag = L
		ah = k
		goto f
	}
	base.MemoryCopy(m, L, w, bf)
	ag = L
	ah = k
	goto f
q:
	e = 4
	f = l
	goto a
aH:
	L = Fn12722(m, l)
	a = m.M
	if L != 0 {
		goto aI
	}
	goto q
aA:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = cc
	aj = x
	y = cb
	O = N
	goto aB
aC:
	ak = u << 1
	al = E
	am = bg + y<<2
	an = y
aJ:
	if ak == 0 {
		goto aK
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if uint32(bh^-1058816) < 4293855232 {
		goto aL
	}
	bi = bh | -16777216
aM:
	*(*int32)(unsafe.Add(a, uint32(am))) = bi
	bj = al + 2
	bk = an + 1
	if O != bk {
		ak = ak + -2
		al = bj
		am = am + 4
		an = bk
		goto aJ
	}
	ao = bj
	bl = O
	goto o
aK:
	*(*int32)(unsafe.Add(a, uint32(aj))) = an
	B = 0
	C = F
	goto b
aL:
	bi = -16711683
	goto aM
aN:
	B = bm
	C = F
	goto b
at:
	aq = -16711683
	goto au
r:
	by = ap + 2
	if by != bn {
		ap = by
		goto as
	}
	goto aN
av:
	if P != 17 {
		bw = P
		au = G
		bx = x
		goto s
	}
	ci = m.G0
	A = ci - 16
	m.G0 = A
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(bt) < 18 {
		bv = bt
		goto aO
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bu < 0 {
		goto aP
	}
	bv = bu
aO:
	Fn11242(m, A+8, l1, int32(1)<<(uint(32-base.I32_clz(bv))%32))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if at == -1 {
		goto aQ
	}
	if at != 0 {
		goto aR
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = as + 1
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(ch+as<<2))) = aq
	goto r
aS:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = cg
	goto p
az:
	cf = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn8571(m, ar, cf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.G0 = z + 16
	goto aS
s:
	*(*int32)(unsafe.Add(a, uint32(bx+bw<<2))) = aq
	cm = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = cm + 1
	goto r
aT:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bw = ck
	au = x
	bx = cl
	goto s
aR:
	cj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Fn8571(m, at, cj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.G0 = A + 16
	goto aT
}
func Fn11380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, S, T, D, U, o, r, V, W, X, Y, Z, aa, ab, ac int32
	var ad, E, ae, F, G, af, ag, ah, ai, aj, ak, al, s, aZ, a0, h int32
	var a1, am, an, H, ao, p, t, ap, aq, ar, as, at, au, av, aw, ax int32
	var I, ay, J, K, az, aA, aB, aC, aD, aE, aF, aG, q, aH, a2, a3 int32
	var l, L, aI, aJ, a4, aK, N, aL, O, a5, a6, a7, a8, a9, ba, n int32
	var u, aM, d, P, aN, aO, aP, aQ, v, aR, aS, bb, i, bc, w, bd int32
	var b, e, f, x, Q, aT, be, y, z, bf, aU, g, R, aV, aW, A int32
	var B, bg, j, bh int32
	var C, aX, aY int64
	k = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(c) < uint32(l2) {
		goto h
	}
	if l2 == 0 {
		goto b
	}
	S = 0
	if l2 == 1 {
		G = S
		af = S
		goto i
	}
	T = 0
	D = T
	U = T
	o = k
	r = l1
j:
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	X = V - W
	*(*int32)(unsafe.Add(a, uint32(o))) = X - D
	Y = 4
	Z = o + Y
	aa = *(*int32)(unsafe.Add(a, uint32(r+Y)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)))
	ac = aa - ab
	ad = base.B2i32(uint32(V) < uint32(W)) | base.B2i32(uint32(X) < uint32(D))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ac - ad
	E = base.B2i32(uint32(aa) < uint32(ab)) | base.B2i32(uint32(ac) < uint32(ad))
	ae = 8
	F = U + 2
	if l2&536870910 != F {
		D = E
		U = F
		o = o + ae
		r = r + ae
		goto j
	}
	if l2&1 == 0 {
		goto k
	}
	G = E
	af = F
i:
	ag = af << 2
	ah = k + ag
	ai = *(*int32)(unsafe.Add(a, uint32(l1+ag)))
	aj = *(*int32)(unsafe.Add(a, uint32(ah)))
	ak = ai - aj
	*(*int32)(unsafe.Add(a, uint32(ah))) = ak - G
	if uint32(ai) < uint32(aj) {
		goto c
	}
	if uint32(G) <= uint32(ak) {
		goto b
	}
c:
	a0 = m.G0
	h = a0 - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 105
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19761600
	a1 = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19761668
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11145(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	Q = 0
	if f == Q {
		g = Q
		goto d
	}
	aT = f << 2
	be = *(*int32)(unsafe.Add(a, uint32(e+aT+-4)))
	if be == 0 {
		goto l
	}
	g = f
d:
	if uint32(g) < uint32(int32(uint32(x)>>2)) {
		goto m
	}
	A = e
	B = x
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	return
h:
	if c != 0 {
		goto n
	}
	aG = 1
o:
	q = l2 - c
	aH = q << 2
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(q) <= uint32(a2-c) {
		n = k
		u = c
		goto g
	}
	a3 = m.G0
	l = a3 - 16
	m.G0 = l
	L = q + c
	if uint32(q) <= uint32(L) {
		goto p
	}
	aI = 0
	Fn8633(m, aI, aI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	al = 2
	s = l2 << (uint(al) % 32)
q:
	if c<<(uint(al)%32) == s {
		e = k
		f = c
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k+s)))
	if aZ == 0 {
		s = s + 4
		goto q
	}
	goto c
k:
	if E != 0 {
		goto c
	}
	goto b
n:
	am = 0
	if c == 1 {
		K = am
		az = am
		goto r
	}
	an = 0
	H = an
	ao = an
	p = k
	t = l1
s:
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	ar = ap - aq
	*(*int32)(unsafe.Add(a, uint32(p))) = ar - H
	as = 4
	at = p + as
	au = *(*int32)(unsafe.Add(a, uint32(t+as)))
	av = *(*int32)(unsafe.Add(a, uint32(at)))
	aw = au - av
	ax = base.B2i32(uint32(ap) < uint32(aq)) | base.B2i32(uint32(ar) < uint32(H))
	*(*int32)(unsafe.Add(a, uint32(at))) = aw - ax
	I = base.B2i32(uint32(au) < uint32(av)) | base.B2i32(uint32(aw) < uint32(ax))
	ay = 8
	J = ao + 2
	if c&536870910 != J {
		H = I
		ao = J
		p = p + ay
		t = t + ay
		goto s
	}
	if c&1 == 0 {
		aF = I
		goto t
	}
	K = I
	az = J
r:
	aA = az << 2
	aB = k + aA
	aC = *(*int32)(unsafe.Add(a, uint32(l1+aA)))
	aD = *(*int32)(unsafe.Add(a, uint32(aB)))
	aE = aC - aD
	*(*int32)(unsafe.Add(a, uint32(aB))) = aE - K
	aF = base.B2i32(uint32(aC) < uint32(aD)) | base.B2i32(uint32(aE) < uint32(K))
t:
	aG = aF ^ 1
	goto o
g:
	if aH == 0 {
		goto u
	}
	aM = 2
	base.MemoryCopy(m, n+u<<(uint(aM)%32), l1+c<<(uint(aM)%32), aH)
u:
	d = u + q
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
	if aG == 0 {
		goto v
	}
	e = n
	f = d
	goto a
w:
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = a9
	u = ba
	goto g
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aK = aJ << 1
	if uint32(L) < uint32(aK) {
		goto x
	}
	N = L
y:
	aL = 4
	if uint32(aL) < uint32(N) {
		goto z
	}
	O = aL
A:
	Fn11364(m, l+4, aJ, a4, O)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if a5 != 1 {
		goto B
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn8633(m, a6, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	N = aK
	goto y
z:
	O = N
	goto A
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = O
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = a8
	m.G0 = l + 16
	goto w
v:
	if uint32(d) < uint32(c) {
		goto C
	}
	if d == c {
		goto f
	}
	P = n + c<<2
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aN + -1
	if aN == 0 {
		goto D
	}
	e = n
	f = d
	goto a
C:
	w = 19762168
	bd = m.G0
	b = bd - 32
	m.G0 = b
	if uint32(d) < uint32(c) {
		goto E
	}
	if uint32(d) < uint32(d) {
		goto F
	}
	C = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(c) <= uint32(d) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bb = m.G0
	i = bb - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 105
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19761600
	bc = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19761652
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn11145(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if uint32(d-c) < 2 {
		goto f
	}
	aO = 2
	aP = base.B2i32(d != c) << (uint(aO) % 32)
	aQ = (u+l2)<<(uint(aO)%32) - aP - c<<3
	v = P + aP
H:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aR + -1
	if aR != 0 {
		goto I
	}
	aS = aQ + -4
	if aS == 0 {
		goto f
	}
	aQ = aS
	v = v + 4
	goto H
I:
	e = n
	f = d
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	aY = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	aX = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	y = aT
	z = f
J:
	if y == 0 {
		g = Q
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e+-4+y)))
	if bf == 0 {
		y = y + -4
		z = z + -1
		goto J
	}
	if uint32(z) < uint32(f) {
		goto K
	}
	aU = f
L:
	g = aU
	goto d
K:
	aU = z
	goto L
M:
	Fn8571(m, 4, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bg = m.G0
	j = bg - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19771872
	bh = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19771908
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn11145(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if uint32(x) < uint32(g) {
		goto N
	}
	R = 0
	if x == R {
		A = e
		B = R
		goto e
	}
	if g == 0 {
		Fn12726(m, e)
		a = m.M
		A = 4
		B = R
		goto e
	}
	aV = g << 2
	aW = Fn12728(m, e, aV)
	a = m.M
	if aW == 0 {
		goto M
	}
	A = aW
	B = g
	goto e
}
func Fn11520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dj, b, b2, X, aE, a9, N, dk, K, dl, D, P, v, Y, b3, ba int32
	var b4, n, Z, b5, bb, o, aF, aG, aH, b6, dm, dn, bc, do, bd, b7 int32
	var b8, dp, aI, be, b9, dq, bf, dr, bg, ds, bh, aa, aJ, dt, ca, ab int32
	var du, cb, dv, cc, Q, E, dw, ac, ad, dx, cd, bi, dy, ce, dz, ae int32
	var af, dA, O, dB, F, R, w, S, aK, dC, c, cf, bj, cg, p, ag int32
	var ch, bk, q, aL, aM, aN, ci, dD, dE, bl, dF, bm, cj, ck, dG, aO int32
	var bn, cl, dH, bo, dI, bp, dJ, bq, ah, aP, dK, cm, ai, dL, cn, dM int32
	var co, T, G, dN, aj, ak, dO, cp, br, dP, cq, dQ, al, am, dR, dS int32
	var k, aQ, bs, cr, dT, bt, cs, dU, bu, ct, dV, bv, cu, dW, bw, cv int32
	var dX, bx, cw, dY, by, cx, cy, dZ, bz, cz, d0, bA, cA, d1, cB, cC int32
	var d2, d3, an, d4, L, aR, d5, d, aS, aT, d6, e, x, f, H, ao int32
	var aU, bB, cD, r, ap, cE, bC, s, aV, aW, aX, cF, d7, d8, bD, d9 int32
	var bE, cG, cH, ea, aY, bF, cI, eb, bG, ec, bH, ed, bI, aq, aZ, ee int32
	var cJ, ar, ef, cK, eg, cL, U, I, eh, as, at, ei, cM, bJ, ej, cN int32
	var ek, au, av, el, bK, cO, t, aw, cP, bL, u, a0, a1, a2, cQ, em int32
	var en, bM, eo, bN, cR, cS, ep, a3, bO, cT, eq, bP, er, bQ, es, bR int32
	var ax, a4, et, cU, ay, eu, cV, ev, cW, V, J, ew, az, aA, ex, cX int32
	var bS, ey, cY, ez, aB, aC, eA, eB, l, a5, bT, cZ, eC, bU, c0, eD int32
	var bV, c1, eE, bW, c2, eF, bX, c3, eG, bY, c4, eH, bZ, c5, c6, eI int32
	var b0, c7, eJ, b1, c8, eK, c9, da, eL, eM, aD, W, y int32
	var db, z, g, a6, dc, dd, A, h, de, a7, df, dg, a8, dh, di, B int64
	var i, C, j int64
	dj = m.G0
	b = dj - 64
	m.G0 = b
	if l2 != 0 {
		goto Q
	}
	x = 0
f:
	if uint32(l1) <= uint32(l2) {
		W = x
		goto g
	}
	f = l0 + l2
	H = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if H <= -1 {
		goto R
	}
	l = H & 255
S:
	if 255 < uint32(l) {
		goto T
	}
	a5 = 1
	if uint32((l+-97)&255) < 26 {
		aD = a5
		goto h
	}
	if l == 95 {
		aD = a5
		goto h
	}
	if uint32((l+-48)&255) < 10 {
		aD = a5
		goto h
	}
	if uint32(l+-65) < 26 {
		aD = a5
		goto h
	}
T:
	if uint32(l) < 63744 {
		goto U
	}
	bT = 398
V:
	cZ = bT + 199
	eC = *(*int32)(unsafe.Add(a, uint32(cZ<<3)+uint32(_consts[142])))
	if uint32(l) < uint32(eC) {
		goto W
	}
	bU = cZ
X:
	c0 = bU + 99
	eD = *(*int32)(unsafe.Add(a, uint32(c0<<3)+uint32(_consts[142])))
	if uint32(l) < uint32(eD) {
		goto Y
	}
	bV = c0
Z:
	c1 = bV + 50
	eE = *(*int32)(unsafe.Add(a, uint32(c1<<3)+uint32(_consts[142])))
	if uint32(l) < uint32(eE) {
		goto aa
	}
	bW = c1
ab:
	c2 = bW + 25
	eF = *(*int32)(unsafe.Add(a, uint32(c2<<3)+uint32(_consts[142])))
	if uint32(l) < uint32(eF) {
		goto ac
	}
	bX = c2
ad:
	c3 = bX + 12
	eG = *(*int32)(unsafe.Add(a, uint32(c3<<3)+uint32(_consts[142])))
	if uint32(l) < uint32(eG) {
		goto ae
	}
	bY = c3
af:
	c4 = bY + 6
	eH = *(*int32)(unsafe.Add(a, uint32(c4<<3)+uint32(_consts[142])))
	if uint32(l) < uint32(eH) {
		goto ag
	}
	bZ = c4
ah:
	c5 = 3
	c6 = bZ + c5
	eI = *(*int32)(unsafe.Add(a, uint32(c6<<(uint(c5)%32))+uint32(_consts[142])))
	if uint32(l) < uint32(eI) {
		goto ai
	}
	b0 = c6
aj:
	c7 = b0 + 2
	eJ = *(*int32)(unsafe.Add(a, uint32(c7<<3)+uint32(_consts[142])))
	if uint32(l) < uint32(eJ) {
		goto ak
	}
	b1 = c7
al:
	c8 = b1 + 1
	eK = *(*int32)(unsafe.Add(a, uint32(c8<<3)+uint32(_consts[142])))
	if uint32(l) < uint32(eK) {
		goto am
	}
	c9 = c8
an:
	da = c9 << 3
	eL = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[142])))
	eM = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[143])))
	aD = base.B2i32(uint32(eL) <= uint32(l)) & base.B2i32(uint32(l) <= uint32(eM))
h:
	W = x ^ aD&255
g:
	y = W ^ 1
e:
	m.G0 = b + 64
	return y
ao:
	Fn8672(m, 19631636, 43, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn8672(m, 19631636, 43, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if uint32(l1) < uint32(l2) {
		goto aq
	}
	b2 = l2 + -4
	if uint32(l2) < uint32(b2) {
		goto ar
	}
	X = b2
as:
	aE = l2 + -1
	if uint32(X) < uint32(aE) {
		goto at
	}
	a9 = aE
au:
	N = aE
av:
	if uint32(X) < uint32(N) {
		goto aw
	}
	D = a9
ax:
	if uint32(l2) < uint32(D) {
		goto ay
	}
	P = 0
	if l2 == D {
		y = P
		goto e
	}
	v = l0 + D
	Y = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if -1 < Y {
		goto D
	}
	if uint32(Y) < 4294967232 {
		y = P
		goto e
	}
	b3 = l2 - D
	if 4294967264 <= uint32(Y) {
		goto az
	}
	ba = 2
aA:
	if uint32(ba) <= uint32(b3) {
		n = ba
		goto E
	}
	y = P
	goto e
aq:
	aS = 0
	aT = 19769856
	d6 = m.G0
	e = d6 - 32
	m.G0 = e
	if uint32(l1) < uint32(aS) {
		goto aB
	}
	if uint32(l1) < uint32(l2) {
		goto aC
	}
	a8 = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(aS) <= uint32(l2) {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a8 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a8 | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778123, e+16, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	X = 0
	goto as
at:
	a9 = X
	goto au
aE:
	D = N + 0
	goto ax
aw:
	if uint32(N) < uint32(l2) {
		goto aF
	}
	dk = m.G0
	K = dk - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = N
	db = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = db | base.I64_extend_i32_u(K+8)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = db | base.I64_extend_i32_u(K+12)
	Fn8594(m, 16778292, K+16, 19774428)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	dl = int32(*(*int8)(unsafe.Add(a, uint32(l0+N))))
	if dl < -64 {
		N = N + -1
		goto av
	}
	goto aE
aG:
	aR = 19774444
	d5 = m.G0
	d = d5 - 32
	m.G0 = d
	if uint32(l2) < uint32(F) {
		goto aH
	}
	if uint32(l2) < uint32(l2) {
		goto aI
	}
	a7 = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(F) <= uint32(l2) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a7 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a7 | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778123, d+16, aR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn8672(m, 19631636, 43, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	d4 = m.G0
	L = d4 - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = O
	de = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = de | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = de | base.I64_extend_i32_u(L+12)
	Fn8594(m, 16778292, L+16, 19774428)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn8672(m, 19631636, 43, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if 255 < uint32(k) {
		goto aN
	}
	aQ = 1
	if uint32((k+-97)&255) < 26 {
		an = aQ
		goto i
	}
	if k == 95 {
		an = aQ
		goto i
	}
	if uint32((k+-48)&255) < 10 {
		an = aQ
		goto i
	}
	if uint32(k+-65) < 26 {
		an = aQ
		goto i
	}
aN:
	if uint32(k) < 63744 {
		goto aO
	}
	bs = 398
aP:
	cr = bs + 199
	dT = *(*int32)(unsafe.Add(a, uint32(cr<<3)+uint32(_consts[142])))
	if uint32(k) < uint32(dT) {
		goto aQ
	}
	bt = cr
aR:
	cs = bt + 99
	dU = *(*int32)(unsafe.Add(a, uint32(cs<<3)+uint32(_consts[142])))
	if uint32(k) < uint32(dU) {
		goto aS
	}
	bu = cs
aT:
	ct = bu + 50
	dV = *(*int32)(unsafe.Add(a, uint32(ct<<3)+uint32(_consts[142])))
	if uint32(k) < uint32(dV) {
		goto aU
	}
	bv = ct
aV:
	cu = bv + 25
	dW = *(*int32)(unsafe.Add(a, uint32(cu<<3)+uint32(_consts[142])))
	if uint32(k) < uint32(dW) {
		goto aW
	}
	bw = cu
aX:
	cv = bw + 12
	dX = *(*int32)(unsafe.Add(a, uint32(cv<<3)+uint32(_consts[142])))
	if uint32(k) < uint32(dX) {
		goto aY
	}
	bx = cv
aZ:
	cw = bx + 6
	dY = *(*int32)(unsafe.Add(a, uint32(cw<<3)+uint32(_consts[142])))
	if uint32(k) < uint32(dY) {
		goto a0
	}
	by = cw
a1:
	cx = 3
	cy = by + cx
	dZ = *(*int32)(unsafe.Add(a, uint32(cy<<(uint(cx)%32))+uint32(_consts[142])))
	if uint32(k) < uint32(dZ) {
		goto a2
	}
	bz = cy
a3:
	cz = bz + 2
	d0 = *(*int32)(unsafe.Add(a, uint32(cz<<3)+uint32(_consts[142])))
	if uint32(k) < uint32(d0) {
		goto a4
	}
	bA = cz
a5:
	cA = bA + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(cA<<3)+uint32(_consts[142])))
	if uint32(k) < uint32(d1) {
		goto a6
	}
	cB = cA
a7:
	cC = cB << 3
	d2 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[142])))
	d3 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[143])))
	an = base.B2i32(uint32(d2) <= uint32(k)) & base.B2i32(uint32(k) <= uint32(d3))
i:
	x = an & 255
	goto f
a8:
	if uint32(S) < 4294967232 {
		x = R
		goto f
	}
	cf = l2 - F
	if 4294967264 <= uint32(S) {
		goto a9
	}
	bj = 2
ba:
	if uint32(cf) < uint32(bj) {
		x = R
		goto f
	}
	p = bj
bb:
	ag = b + 44
	if p == 0 {
		goto G
	}
	ch = p + -7
	if uint32(p) < uint32(ch) {
		goto bc
	}
	bk = ch
bd:
	q = 0
be:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(w+q))))
	aM = base.I32_extend8_s(aL)
	if aM < 0 {
		goto bf
	}
	if ((w+3)&-4-w-q)&3 != 0 {
		goto bg
	}
	if uint32(bk) <= uint32(q) {
		ah = q
		goto H
	}
	aN = q
bh:
	ci = w + aN
	dD = *(*int32)(unsafe.Add(a, uint32(ci+4)))
	dE = *(*int32)(unsafe.Add(a, uint32(ci)))
	if (dD|dE)&-2139062144 != 0 {
		ah = aN
		goto H
	}
	bl = aN + 8
	if uint32(bl) < uint32(bk) {
		aN = bl
		goto bh
	}
	ah = bl
H:
	if uint32(p) <= uint32(ah) {
		ai = ah
		goto j
	}
	aP = ah
bi:
	dK = int32(*(*int8)(unsafe.Add(a, uint32(w+aP))))
	if dK < 0 {
		ai = aP
		goto j
	}
	cm = aP + 1
	if p != cm {
		aP = cm
		goto bi
	}
G:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
bj:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dL == 1 {
		x = R
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cn + dM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cn
	co = b + 24
	T = b + 56
	G = *(*int32)(unsafe.Add(a, uint32(T)))
	dN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if G != dN {
		goto bk
	}
	al = 0
	am = 0
k:
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(co))) = al
	dR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dR&1 == 0 {
		goto aK
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = dS
	goto F
ay:
	aK = 19774444
	dC = m.G0
	c = dC - 32
	m.G0 = c
	if uint32(l2) < uint32(D) {
		goto bl
	}
	if uint32(l2) < uint32(l2) {
		goto bm
	}
	a6 = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(D) <= uint32(l2) {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a6 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a6 | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	O = aE
bo:
	if uint32(O) <= uint32(X) {
		F = a9
		goto bp
	}
	if uint32(l2) <= uint32(O) {
		goto aL
	}
	dB = int32(*(*int8)(unsafe.Add(a, uint32(l0+O))))
	if dB < -64 {
		O = O + -1
		goto bo
	}
	F = O + 0
bp:
	if uint32(l2) < uint32(F) {
		goto aG
	}
	R = 0
	if l2 == F {
		x = R
		goto f
	}
	w = l0 + F
	S = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if S <= -1 {
		goto a8
	}
	k = S & 255
	goto F
E:
	Z = b + 44
	if n == 0 {
		goto I
	}
	b5 = n + -7
	if uint32(n) < uint32(b5) {
		goto bq
	}
	bb = b5
br:
	o = 0
bs:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(v+o))))
	aG = base.I32_extend8_s(aF)
	if aG < 0 {
		goto bt
	}
	if ((v+3)&-4-v-o)&3 != 0 {
		goto bu
	}
	if uint32(bb) <= uint32(o) {
		aa = o
		goto J
	}
	aH = o
bv:
	b6 = v + aH
	dm = *(*int32)(unsafe.Add(a, uint32(b6+4)))
	dn = *(*int32)(unsafe.Add(a, uint32(b6)))
	if (dm|dn)&-2139062144 != 0 {
		aa = aH
		goto J
	}
	bc = aH + 8
	if uint32(bc) < uint32(bb) {
		aH = bc
		goto bv
	}
	aa = bc
J:
	if uint32(n) <= uint32(aa) {
		ab = aa
		goto l
	}
	aJ = aa
bw:
	dt = int32(*(*int8)(unsafe.Add(a, uint32(v+aJ))))
	if dt < 0 {
		ab = aJ
		goto l
	}
	ca = aJ + 1
	if n != ca {
		aJ = ca
		goto bw
	}
I:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
bx:
	du = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if du == 1 {
		y = P
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cb + dv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cb
	cc = b + 32
	Q = b + 56
	E = *(*int32)(unsafe.Add(a, uint32(Q)))
	dw = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if E != dw {
		goto by
	}
	ae = 0
	af = 0
m:
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(cc))) = ae
	dA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if dA&1 == 0 {
		goto aM
	}
	goto D
bz:
	b4 = 4
	if uint32(b3) < uint32(b4) {
		y = P
		goto e
	}
	if 4294967287 < uint32(Y) {
		y = P
		goto e
	}
	n = b4
	goto E
az:
	if 4294967280 <= uint32(Y) {
		goto bz
	}
	ba = 3
	goto aA
bq:
	bb = 0
	goto br
l:
	if uint32(ab) < uint32(n) {
		o = ab
		goto bs
	}
	goto I
bu:
	ab = o + 1
	goto l
bt:
	z = 1103806595072
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[144]))))
	switch do + -2 {
	case 0:
		goto bA
	case 1:
		goto bB
	case 2:
		goto bC
	default:
		g = z
	}
a:
	*(*int64)(unsafe.Add(a, uint32(Z)+4)) = g | base.I64_extend_i32_u(o)
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	goto bx
v:
	ab = bh + 1
	goto l
n:
	bg = o + 2
	if uint32(n) <= uint32(bg) {
		g = 0
		goto a
	}
	ds = int32(*(*int8)(unsafe.Add(a, uint32(v+bg))))
	if ds <= -65 {
		bh = bg
		goto v
	}
	g = 2203318222848
	goto a
bD:
	be = int32(*(*int8)(unsafe.Add(a, uint32(v+b8))))
	switch aF + -240 {
	case 0:
		goto bE
	default:
	case 4:
		goto bF
	}
	if 2 < uint32((aG+15)&255) {
		g = z
		goto a
	}
	if be < -64 {
		goto w
	}
	g = z
	goto a
bG:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(v+b7))))
	switch aF + -224 {
	case 0:
		goto bH
	default:
	case 13:
		goto bI
	}
	if uint32((aG+31)&255) < 12 {
		goto bJ
	}
	if aG&-2 != -18 {
		g = z
		goto a
	}
	if aI < -64 {
		goto n
	}
	g = z
	goto a
bK:
	dp = int32(*(*int8)(unsafe.Add(a, uint32(v+bd))))
	if -65 < dp {
		g = z
		goto a
	}
	bh = bd
	goto v
bC:
	b8 = o + 1
	if uint32(b8) < uint32(n) {
		goto bD
	}
	g = 0
	goto a
bB:
	b7 = o + 1
	if uint32(b7) < uint32(n) {
		goto bG
	}
	g = 0
	goto a
bA:
	bd = o + 1
	if uint32(bd) < uint32(n) {
		goto bK
	}
	g = 0
	goto a
bI:
	if -97 < aI {
		g = z
		goto a
	}
	goto n
bH:
	if aI&-32 == -96 {
		goto n
	}
	g = z
	goto a
bJ:
	if aI < -64 {
		goto n
	}
	g = z
	goto a
w:
	b9 = o + 2
	if uint32(b9) < uint32(n) {
		goto bL
	}
	g = 0
	goto a
bF:
	if -113 < be {
		g = z
		goto a
	}
	goto w
bE:
	if uint32((be+112)&255) < 48 {
		goto w
	}
	g = z
	goto a
bL:
	dq = int32(*(*int8)(unsafe.Add(a, uint32(v+b9))))
	if !(dq <= -65) {
		g = 2203318222848
		goto a
	}
	bf = o + 3
	if uint32(n) <= uint32(bf) {
		g = 0
		goto a
	}
	dr = int32(*(*int8)(unsafe.Add(a, uint32(v+bf))))
	if dr < -64 {
		bh = bf
		goto v
	}
	g = 3302829850624
	goto a
by:
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = E + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if -1 < base.I32_extend8_s(ad) {
		ae = ac
		af = ad
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = E + 2
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	cd = dx & 63
	bi = ad & 31
	if !(223 < uint32(ad)) {
		ae = ac
		af = bi<<6 | cd
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = E + 3
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	ce = cd<<6 | dy&63
	if !(240 <= uint32(ad)) {
		ae = ac
		af = ce | bi<<12
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = E + 4
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	ae = ac
	af = ce<<6 | dz&63 | bi<<18&1835008
	goto m
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a6 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a6 | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	dd = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dd | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dd | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	dc = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dc | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dc | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	cg = 4
	if uint32(cf) < uint32(cg) {
		x = R
		goto f
	}
	if 4294967287 < uint32(S) {
		x = R
		goto f
	}
	p = cg
	goto bb
a9:
	if 4294967280 <= uint32(S) {
		goto bM
	}
	bj = 3
	goto ba
bc:
	bk = 0
	goto bd
j:
	if uint32(ai) < uint32(p) {
		q = ai
		goto be
	}
	goto G
bg:
	ai = q + 1
	goto j
bf:
	A = 1103806595072
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[144]))))
	switch dF + -2 {
	case 0:
		goto bN
	case 1:
		goto bO
	case 2:
		goto bP
	default:
		h = A
	}
b:
	*(*int64)(unsafe.Add(a, uint32(ag)+4)) = h | base.I64_extend_i32_u(q)
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	goto bj
x:
	ai = bq + 1
	goto j
o:
	bp = q + 2
	if uint32(p) <= uint32(bp) {
		h = 0
		goto b
	}
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(w+bp))))
	if dJ <= -65 {
		bq = bp
		goto x
	}
	h = 2203318222848
	goto b
bQ:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(w+ck))))
	switch aL + -240 {
	case 0:
		goto bR
	default:
	case 4:
		goto bS
	}
	if 2 < uint32((aM+15)&255) {
		h = A
		goto b
	}
	if bn < -64 {
		goto y
	}
	h = A
	goto b
bT:
	aO = int32(*(*int8)(unsafe.Add(a, uint32(w+cj))))
	switch aL + -224 {
	case 0:
		goto bU
	default:
	case 13:
		goto bV
	}
	if uint32((aM+31)&255) < 12 {
		goto bW
	}
	if aM&-2 != -18 {
		h = A
		goto b
	}
	if aO < -64 {
		goto o
	}
	h = A
	goto b
bX:
	dG = int32(*(*int8)(unsafe.Add(a, uint32(w+bm))))
	if -65 < dG {
		h = A
		goto b
	}
	bq = bm
	goto x
bP:
	ck = q + 1
	if uint32(ck) < uint32(p) {
		goto bQ
	}
	h = 0
	goto b
bO:
	cj = q + 1
	if uint32(cj) < uint32(p) {
		goto bT
	}
	h = 0
	goto b
bN:
	bm = q + 1
	if uint32(bm) < uint32(p) {
		goto bX
	}
	h = 0
	goto b
bV:
	if -97 < aO {
		h = A
		goto b
	}
	goto o
bU:
	if aO&-32 == -96 {
		goto o
	}
	h = A
	goto b
bW:
	if aO < -64 {
		goto o
	}
	h = A
	goto b
y:
	cl = q + 2
	if uint32(cl) < uint32(p) {
		goto bY
	}
	h = 0
	goto b
bS:
	if -113 < bn {
		h = A
		goto b
	}
	goto y
bR:
	if uint32((bn+112)&255) < 48 {
		goto y
	}
	h = A
	goto b
bY:
	dH = int32(*(*int8)(unsafe.Add(a, uint32(w+cl))))
	if !(dH <= -65) {
		h = 2203318222848
		goto b
	}
	bo = q + 3
	if uint32(p) <= uint32(bo) {
		h = 0
		goto b
	}
	dI = int32(*(*int8)(unsafe.Add(a, uint32(w+bo))))
	if dI < -64 {
		bq = bo
		goto x
	}
	h = 3302829850624
	goto b
bk:
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = G + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if -1 < base.I32_extend8_s(ak) {
		al = aj
		am = ak
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = G + 2
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	cp = dO & 63
	br = ak & 31
	if !(223 < uint32(ak)) {
		al = aj
		am = br<<6 | cp
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = G + 3
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	cq = cp<<6 | dP&63
	if !(240 <= uint32(ak)) {
		al = aj
		am = cq | br<<12
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = G + 4
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	al = aj
	am = cq<<6 | dQ&63 | br<<18&1835008
	goto k
aO:
	bs = 0
	goto aP
aQ:
	bt = bs
	goto aR
aS:
	bu = bt
	goto aT
aU:
	bv = bu
	goto aV
aW:
	bw = bv
	goto aX
aY:
	bx = bw
	goto aZ
a0:
	by = bx
	goto a1
a2:
	bz = by
	goto a3
a4:
	bA = bz
	goto a5
a6:
	cB = bA
	goto a7
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a7 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a7 | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, aR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	dg = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dg | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dg | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, aR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	df = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = df | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = df | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778741, d+16, aR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a8 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a8 | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	di = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = di | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = di | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	dh = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dh | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dh | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778741, e+16, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ao = 0
	if uint32(H) < 4294967232 {
		y = ao
		goto e
	}
	aU = l1 - l2
	if 4294967264 <= uint32(H) {
		goto bZ
	}
	bB = 2
b0:
	if uint32(bB) <= uint32(aU) {
		r = bB
		goto K
	}
	y = ao
	goto e
K:
	ap = b + 44
	if r == 0 {
		goto L
	}
	cE = r + -7
	if uint32(r) < uint32(cE) {
		goto b1
	}
	bC = cE
b2:
	s = 0
b3:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f+s))))
	aW = base.I32_extend8_s(aV)
	if aW < 0 {
		goto b4
	}
	if ((f+3)&-4-f-s)&3 != 0 {
		goto b5
	}
	if uint32(bC) <= uint32(s) {
		aq = s
		goto M
	}
	aX = s
b6:
	cF = f + aX
	d7 = *(*int32)(unsafe.Add(a, uint32(cF+4)))
	d8 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if (d7|d8)&-2139062144 != 0 {
		aq = aX
		goto M
	}
	bD = aX + 8
	if uint32(bD) < uint32(bC) {
		aX = bD
		goto b6
	}
	aq = bD
M:
	if uint32(r) <= uint32(aq) {
		ar = aq
		goto p
	}
	aZ = aq
b7:
	ee = int32(*(*int8)(unsafe.Add(a, uint32(f+aZ))))
	if ee < 0 {
		ar = aZ
		goto p
	}
	cJ = aZ + 1
	if r != cJ {
		aZ = cJ
		goto b7
	}
L:
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
b8:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ef != 0 {
		y = ao
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cK + eg
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cK
	cL = b + 16
	U = b + 56
	I = *(*int32)(unsafe.Add(a, uint32(U)))
	eh = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if I != eh {
		goto b9
	}
	au = 0
	av = 0
q:
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(cL))) = au
	el = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if el&1 == 0 {
		goto ap
	}
	if 4294967264 <= uint32(H) {
		goto ca
	}
	bK = 2
cb:
	if uint32(bK) <= uint32(aU) {
		t = bK
		goto N
	}
	W = x
	goto g
cc:
	cD = 4
	if uint32(aU) < uint32(cD) {
		y = ao
		goto e
	}
	if 4294967287 < uint32(H) {
		y = ao
		goto e
	}
	r = cD
	goto K
bZ:
	if 4294967280 <= uint32(H) {
		goto cc
	}
	bB = 3
	goto b0
b1:
	bC = 0
	goto b2
p:
	if uint32(ar) < uint32(r) {
		s = ar
		goto b3
	}
	goto L
b5:
	ar = s + 1
	goto p
b4:
	B = 1103806595072
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[144]))))
	switch d9 + -2 {
	case 0:
		goto cd
	case 1:
		goto ce
	case 2:
		goto cf
	default:
		i = B
	}
c:
	*(*int64)(unsafe.Add(a, uint32(ap)+4)) = i | base.I64_extend_i32_u(s)
	*(*int32)(unsafe.Add(a, uint32(ap))) = 1
	goto b8
z:
	ar = bI + 1
	goto p
r:
	bH = s + 2
	if uint32(r) <= uint32(bH) {
		i = 0
		goto c
	}
	ed = int32(*(*int8)(unsafe.Add(a, uint32(f+bH))))
	if ed <= -65 {
		bI = bH
		goto z
	}
	i = 2203318222848
	goto c
cg:
	bF = int32(*(*int8)(unsafe.Add(a, uint32(f+cH))))
	switch aV + -240 {
	case 0:
		goto ch
	default:
	case 4:
		goto ci
	}
	if 2 < uint32((aW+15)&255) {
		i = B
		goto c
	}
	if bF < -64 {
		goto A
	}
	i = B
	goto c
cj:
	aY = int32(*(*int8)(unsafe.Add(a, uint32(f+cG))))
	switch aV + -224 {
	case 0:
		goto ck
	default:
	case 13:
		goto cl
	}
	if uint32((aW+31)&255) < 12 {
		goto cm
	}
	if aW&-2 != -18 {
		i = B
		goto c
	}
	if aY < -64 {
		goto r
	}
	i = B
	goto c
cn:
	ea = int32(*(*int8)(unsafe.Add(a, uint32(f+bE))))
	if -65 < ea {
		i = B
		goto c
	}
	bI = bE
	goto z
cf:
	cH = s + 1
	if uint32(cH) < uint32(r) {
		goto cg
	}
	i = 0
	goto c
ce:
	cG = s + 1
	if uint32(cG) < uint32(r) {
		goto cj
	}
	i = 0
	goto c
cd:
	bE = s + 1
	if uint32(bE) < uint32(r) {
		goto cn
	}
	i = 0
	goto c
cl:
	if -97 < aY {
		i = B
		goto c
	}
	goto r
ck:
	if aY&-32 == -96 {
		goto r
	}
	i = B
	goto c
cm:
	if aY < -64 {
		goto r
	}
	i = B
	goto c
A:
	cI = s + 2
	if uint32(cI) < uint32(r) {
		goto co
	}
	i = 0
	goto c
ci:
	if -113 < bF {
		i = B
		goto c
	}
	goto A
ch:
	if uint32((bF+112)&255) < 48 {
		goto A
	}
	i = B
	goto c
co:
	eb = int32(*(*int8)(unsafe.Add(a, uint32(f+cI))))
	if !(eb <= -65) {
		i = 2203318222848
		goto c
	}
	bG = s + 3
	if uint32(r) <= uint32(bG) {
		i = 0
		goto c
	}
	ec = int32(*(*int8)(unsafe.Add(a, uint32(f+bG))))
	if ec < -64 {
		bI = bG
		goto z
	}
	i = 3302829850624
	goto c
b9:
	as = 1
	*(*int32)(unsafe.Add(a, uint32(U))) = I + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if -1 < base.I32_extend8_s(at) {
		au = as
		av = at
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = I + 2
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	cM = ei & 63
	bJ = at & 31
	if !(223 < uint32(at)) {
		au = as
		av = bJ<<6 | cM
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = I + 3
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	cN = cM<<6 | ej&63
	if !(240 <= uint32(at)) {
		au = as
		av = cN | bJ<<12
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = I + 4
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	au = as
	av = cN<<6 | ek&63 | bJ<<18&1835008
	goto q
N:
	aw = b + 44
	if t == 0 {
		goto O
	}
	cP = t + -7
	if uint32(t) < uint32(cP) {
		goto cp
	}
	bL = cP
cq:
	u = 0
cr:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f+u))))
	a1 = base.I32_extend8_s(a0)
	if a1 < 0 {
		goto cs
	}
	if ((f+3)&-4-f-u)&3 != 0 {
		goto ct
	}
	if uint32(bL) <= uint32(u) {
		ax = u
		goto P
	}
	a2 = u
cu:
	cQ = f + a2
	em = *(*int32)(unsafe.Add(a, uint32(cQ+4)))
	en = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if (em|en)&-2139062144 != 0 {
		ax = a2
		goto P
	}
	bM = a2 + 8
	if uint32(bM) < uint32(bL) {
		a2 = bM
		goto cu
	}
	ax = bM
P:
	if uint32(t) <= uint32(ax) {
		ay = ax
		goto s
	}
	a4 = ax
cv:
	et = int32(*(*int8)(unsafe.Add(a, uint32(f+a4))))
	if et < 0 {
		ay = a4
		goto s
	}
	cU = a4 + 1
	if t != cU {
		a4 = cU
		goto cv
	}
O:
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
cw:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if eu != 0 {
		W = x
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cV + ev
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cV
	cW = b + 8
	V = b + 56
	J = *(*int32)(unsafe.Add(a, uint32(V)))
	ew = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if J != ew {
		goto cx
	}
	aB = 0
	aC = 0
t:
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(cW))) = aB
	eA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if eA != 1 {
		goto ao
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = eB
	goto S
cy:
	cO = 4
	if uint32(aU) < uint32(cO) {
		W = x
		goto g
	}
	if 4294967287 < uint32(H) {
		W = x
		goto g
	}
	t = cO
	goto N
ca:
	if 4294967280 <= uint32(H) {
		goto cy
	}
	bK = 3
	goto cb
cp:
	bL = 0
	goto cq
s:
	if uint32(ay) < uint32(t) {
		u = ay
		goto cr
	}
	goto O
ct:
	ay = u + 1
	goto s
cs:
	C = 1103806595072
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[144]))))
	switch eo + -2 {
	case 0:
		goto cz
	case 1:
		goto cA
	case 2:
		goto cB
	default:
		j = C
	}
d:
	*(*int64)(unsafe.Add(a, uint32(aw)+4)) = j | base.I64_extend_i32_u(u)
	*(*int32)(unsafe.Add(a, uint32(aw))) = 1
	goto cw
B:
	ay = bR + 1
	goto s
u:
	bQ = u + 2
	if uint32(t) <= uint32(bQ) {
		j = 0
		goto d
	}
	es = int32(*(*int8)(unsafe.Add(a, uint32(f+bQ))))
	if es <= -65 {
		bR = bQ
		goto B
	}
	j = 2203318222848
	goto d
cC:
	bO = int32(*(*int8)(unsafe.Add(a, uint32(f+cS))))
	switch a0 + -240 {
	case 0:
		goto cD
	default:
	case 4:
		goto cE
	}
	if 2 < uint32((a1+15)&255) {
		j = C
		goto d
	}
	if bO < -64 {
		goto C
	}
	j = C
	goto d
cF:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(f+cR))))
	switch a0 + -224 {
	case 0:
		goto cG
	default:
	case 13:
		goto cH
	}
	if uint32((a1+31)&255) < 12 {
		goto cI
	}
	if a1&-2 != -18 {
		j = C
		goto d
	}
	if a3 < -64 {
		goto u
	}
	j = C
	goto d
cJ:
	ep = int32(*(*int8)(unsafe.Add(a, uint32(f+bN))))
	if -65 < ep {
		j = C
		goto d
	}
	bR = bN
	goto B
cB:
	cS = u + 1
	if uint32(cS) < uint32(t) {
		goto cC
	}
	j = 0
	goto d
cA:
	cR = u + 1
	if uint32(cR) < uint32(t) {
		goto cF
	}
	j = 0
	goto d
cz:
	bN = u + 1
	if uint32(bN) < uint32(t) {
		goto cJ
	}
	j = 0
	goto d
cH:
	if -97 < a3 {
		j = C
		goto d
	}
	goto u
cG:
	if a3&-32 == -96 {
		goto u
	}
	j = C
	goto d
cI:
	if a3 < -64 {
		goto u
	}
	j = C
	goto d
C:
	cT = u + 2
	if uint32(cT) < uint32(t) {
		goto cK
	}
	j = 0
	goto d
cE:
	if -113 < bO {
		j = C
		goto d
	}
	goto C
cD:
	if uint32((bO+112)&255) < 48 {
		goto C
	}
	j = C
	goto d
cK:
	eq = int32(*(*int8)(unsafe.Add(a, uint32(f+cT))))
	if !(eq <= -65) {
		j = 2203318222848
		goto d
	}
	bP = u + 3
	if uint32(t) <= uint32(bP) {
		j = 0
		goto d
	}
	er = int32(*(*int8)(unsafe.Add(a, uint32(f+bP))))
	if er < -64 {
		bR = bP
		goto B
	}
	j = 3302829850624
	goto d
cx:
	az = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = J + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if -1 < base.I32_extend8_s(aA) {
		aB = az
		aC = aA
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = J + 2
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	cX = ex & 63
	bS = aA & 31
	if !(223 < uint32(aA)) {
		aB = az
		aC = bS<<6 | cX
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = J + 3
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	cY = cX<<6 | ey&63
	if !(240 <= uint32(aA)) {
		aB = az
		aC = cY | bS<<12
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = J + 4
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(J)+3)))
	aB = az
	aC = cY<<6 | ez&63 | bS<<18&1835008
	goto t
U:
	bT = 0
	goto V
W:
	bU = bT
	goto X
Y:
	bV = bU
	goto Z
aa:
	bW = bV
	goto ab
ac:
	bX = bW
	goto ad
ae:
	bY = bX
	goto af
ag:
	bZ = bY
	goto ah
ai:
	b0 = bZ
	goto aj
ak:
	b1 = b0
	goto al
am:
	c9 = b1
	goto an
}
func Fn11571(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var al, b, am, j, l, w, an, f, ao, q, n, ap, L, x, aq, N int32
	var ar, o, O, g, p, y, r, P, Q, z, R, S, as, d, s, A int32
	var T, B, U, V, W, t, at, au, C, av, u, aw, h, D, X, ax int32
	var Y, E, ay, az, aA, aB, aC, c, aD, Z, aE, aa, ab, aF, k, ac int32
	var aG, v, F, G, ad, ae, aH, aI, af, ag, e, H, aJ, aK, i, I int32
	var ah, aL, ai, J, aM, aN, aO, aP, aj, aQ, aR, ak int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, K, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp int64
	al = m.G0
	b = al - 144
	m.G0 = b
	am = m.G0
	j = am - 16
	m.G0 = j
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(an)+80))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	if f == 0 {
		goto a
	}
	if uint32(f) < uint32(l) {
		goto j
	}
	if f == l {
		goto a
	}
k:
	Fn8634(m, w, l, f, l, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 40 {
		goto m
	}
	Fn12152(m, b, l1)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aX
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r != -2 {
		goto n
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto o
	}
	z = P
	R = Q
p:
	Fn11578(m, z)
	a = m.M
	S = R + -1
	if S != 0 {
		z = z + 8
		R = S
		goto p
	}
o:
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	if as != 0 {
		Fn12726(m, P)
		a = m.M
	}
d:
	m.G0 = b + 144
	return
a:
	if f == l {
		goto q
	}
	q = w + f
	n = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if n <= -1 {
		goto r
	}
	o = n & 255
b:
	m.G0 = j + 16
	goto l
j:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(w+f))))
	if ao < -64 {
		goto k
	}
	goto a
s:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	o = N<<6 | ar&63 | x<<18&1835008
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(j+4)
	Fn8594(m, 16778016, j+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	L = ap & 63
	x = n & 31
	if !(4294967263 < uint32(n)) {
		o = x<<6 | L
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	N = L<<6 | aq&63
	if 4294967280 <= uint32(n) {
		goto s
	}
	o = N | x<<12
	goto b
t:
	Fn11121(m, 60, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if g == 0 {
		goto e
	}
	F = p + 24
	G = 0
	ad = g * 28
v:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ae == 255 {
		goto w
	}
	if ae != 6 {
		af = G
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = (G ^ -1) & 1
	*(*uint8)(unsafe.Add(a, uint32(aH)+100)) = uint8(aI)
e:
	e = Fn12723(m, 60)
	a = m.M
	if e == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	bg = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = bl
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H != aJ {
		goto g
	}
	aK = m.G0
	i = aK - 16
	m.G0 = i
	I = 4
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ai = ah << 1
	if uint32(I) < uint32(ai) {
		goto x
	}
	J = I
y:
	Fn12063(m, i+I, ah, aL, J, 4, 8)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aM != 1 {
		goto z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, aN, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aG = m.G0
	v = aG - 16
	m.G0 = v
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(v+15)
	Fn8594(m, 16780778, v, 19779512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ab = 0
	aF = m.G0
	k = aF - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19779508
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	ac = 19778732
	Fn9160(m, ab, k+8, ac, k+12, ac, ab, k, 19779528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if r == -1 {
		goto u
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+100)))
	if r != -2147483646 {
		t = s
		goto c
	}
	if g == 0 {
		t = s
		goto c
	}
	A = p + 24
	T = g * 28
	B = 0
B:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if U == 255 {
		goto C
	}
	if U != 6 {
		V = B
		goto h
	}
	t = (B ^ -1) & 1
c:
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if at != 0 {
		goto A
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	C = *(*int32)(unsafe.Add(a, uint32(d)+28))
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if C != av {
		goto i
	}
	u = d + 20
	aw = m.G0
	h = aw - 16
	m.G0 = h
	D = 4
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	ax = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Y = X << 1
	if uint32(D) < uint32(Y) {
		goto D
	}
	E = D
E:
	Fn12063(m, h+D, X, ax, E, 4, 112)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ay != 1 {
		goto F
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, az, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	t = s
	goto c
h:
	W = T + -28
	if W != 0 {
		A = A + 28
		T = W
		B = V
		goto B
	}
	goto G
C:
	V = 1
	goto h
i:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c = aC + C*112
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aD
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = bd
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = O
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C + Z
	*(*uint8)(unsafe.Add(a, uint32(d)+100)) = uint8(t)
	K = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = K
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aE + Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = K
	be = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	bf = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto d
D:
	E = Y
	goto E
F:
	aB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = E
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aB
	m.G0 = h + 16
	goto i
f:
	ag = ad + -28
	if ag != 0 {
		F = F + 28
		G = af
		ad = ag
		goto v
	}
	goto e
w:
	af = 1
	goto f
g:
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = H + aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bo
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ak = aR + H<<3
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bp
	goto d
x:
	J = ai
	goto y
z:
	aP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aP
	m.G0 = i + 16
	goto g
}
func Fn11587(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aH, c, k, Q, aI, l, R, aJ, n, S, aK, o, T, aL, p, U int32
	var aM, q, V, aN, r, W, aO, s, X, aP, t, Y, aQ, u, Z, aR int32
	var v, aa, aS, ab, ac, ad, i, g, d, aT, ae, w, b, af, aU, ag int32
	var aV, e, aW, x, ah, aX, y, ai, aY, z, aj, aZ, A, ak, a0, B int32
	var al, a1, C, am, a2, D, an, a3, E, ao, a4, F, ap, a5, G, aq int32
	var a6, H, ar, a7, h, as, I, at, au, av, a8, aw, a9, J, K, L int32
	var ax, N, ay, ba, f, O, az, bb, aA, P, bc, bd, be, bf, bg, aB int32
	var aC, aD, bh, aE, aF, j int32
	var aG int64
	_ = aT
	aH = m.G0
	c = aH - 32
	m.G0 = c
	if uint32(l1) < uint32(l0) {
		goto d
	}
	if uint32(l1) < 7956 {
		goto e
	}
	k = 1469
f:
	Q = k + 734
	aI = *(*int32)(unsafe.Add(a, uint32(Q*12)+uint32(_consts[145])))
	if uint32(l1) < uint32(aI) {
		goto g
	}
	l = Q
h:
	R = l + 367
	aJ = *(*int32)(unsafe.Add(a, uint32(R*12)+uint32(_consts[145])))
	if uint32(l1) < uint32(aJ) {
		goto i
	}
	n = R
j:
	S = n + 184
	aK = *(*int32)(unsafe.Add(a, uint32(S*12)+uint32(_consts[145])))
	if uint32(l1) < uint32(aK) {
		goto k
	}
	o = S
l:
	T = o + 92
	aL = *(*int32)(unsafe.Add(a, uint32(T*12)+uint32(_consts[145])))
	if uint32(l1) < uint32(aL) {
		goto m
	}
	p = T
n:
	U = p + 46
	aM = *(*int32)(unsafe.Add(a, uint32(U*12)+uint32(_consts[145])))
	if uint32(l1) < uint32(aM) {
		goto o
	}
	q = U
p:
	V = q + 23
	aN = *(*int32)(unsafe.Add(a, uint32(V*12)+uint32(_consts[145])))
	if uint32(l1) < uint32(aN) {
		goto q
	}
	r = V
r:
	W = r + 11
	aO = *(*int32)(unsafe.Add(a, uint32(W*12)+uint32(_consts[145])))
	if uint32(l1) < uint32(aO) {
		goto s
	}
	s = W
t:
	X = s + 6
	aP = *(*int32)(unsafe.Add(a, uint32(X*12)+uint32(_consts[145])))
	if uint32(l1) < uint32(aP) {
		goto u
	}
	t = X
v:
	Y = t + 3
	aQ = *(*int32)(unsafe.Add(a, uint32(Y*12)+uint32(_consts[145])))
	if uint32(l1) < uint32(aQ) {
		goto w
	}
	u = Y
x:
	Z = u + 1
	aR = *(*int32)(unsafe.Add(a, uint32(Z*12)+uint32(_consts[145])))
	if uint32(l1) < uint32(aR) {
		goto y
	}
	v = Z
z:
	aa = v + 1
	aS = *(*int32)(unsafe.Add(a, uint32(aa*12)+uint32(_consts[145])))
	if uint32(l1) < uint32(aS) {
		goto A
	}
	ab = aa
B:
	ac = *(*int32)(unsafe.Add(a, uint32(ab*12)+uint32(_consts[145])))
	if uint32(l1) < uint32(ac) {
		goto a
	}
	if uint32(ac) < uint32(l0) {
		goto a
	}
	ad = l0
	i = -1
	g = 0
C:
	d = ad
D:
	aT = base.B2i32(l1 == d)
	if l1 == d {
		goto E
	}
	ae = d + 1
	if uint32(d^55296+-1114112) < 4293855232 {
		d = ae
		goto D
	}
	if d == -1 {
		goto a
	}
	w = ae
	b = d
F:
	if i == -1 {
		goto G
	}
	if uint32(b) <= uint32(i) {
		goto H
	}
G:
	af = 2938
	if uint32(af) <= uint32(g) {
		j = af
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g*12)+uint32(_consts[145])))
	if aU != b {
		goto I
	}
	I = g
J:
	at = I + 1
	au = I * 12
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[146])))
	if av == 0 {
		j = at
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[147])))
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = a8
	K = aw
	L = aw << 3
	ax = av << 2
	N = a9
K:
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != N {
		aB = N
		goto c
	}
	ba = m.G0
	f = ba - 16
	m.G0 = f
	O = 4
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aA = az << 1
	if uint32(O) < uint32(aA) {
		goto L
	}
	P = O
M:
	Fn12063(m, f+O, az, bb, P, 4, 8)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bc != 1 {
		goto N
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	be = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, bd, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8594(m, 19779412, 61, 19779444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	return
e:
	k = 0
	goto f
g:
	l = k
	goto h
i:
	n = l
	goto j
k:
	o = n
	goto l
m:
	p = o
	goto n
o:
	q = p
	goto p
q:
	r = q
	goto r
s:
	s = r
	goto t
u:
	t = s
	goto v
w:
	u = t
	goto x
y:
	v = u
	goto z
A:
	ab = v
	goto B
E:
	if uint32(l1^55296+-1114112) < 4293855232 {
		goto a
	}
	w = l1
	b = l1
	goto F
b:
	if l1 == d {
		goto a
	}
	if uint32(w) <= uint32(l1) {
		ad = w
		i = b
		g = j
		goto C
	}
	goto a
O:
	Fn8594(m, 19779364, 63, 19779396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if uint32(b) < 7956 {
		goto P
	}
	x = 1469
Q:
	ah = x + 734
	aX = *(*int32)(unsafe.Add(a, uint32(ah*12)+uint32(_consts[145])))
	if uint32(b) < uint32(aX) {
		goto R
	}
	y = ah
S:
	ai = y + 367
	aY = *(*int32)(unsafe.Add(a, uint32(ai*12)+uint32(_consts[145])))
	if uint32(b) < uint32(aY) {
		goto T
	}
	z = ai
U:
	aj = z + 184
	aZ = *(*int32)(unsafe.Add(a, uint32(aj*12)+uint32(_consts[145])))
	if uint32(b) < uint32(aZ) {
		goto V
	}
	A = aj
W:
	ak = A + 92
	a0 = *(*int32)(unsafe.Add(a, uint32(ak*12)+uint32(_consts[145])))
	if uint32(b) < uint32(a0) {
		goto X
	}
	B = ak
Y:
	al = B + 46
	a1 = *(*int32)(unsafe.Add(a, uint32(al*12)+uint32(_consts[145])))
	if uint32(b) < uint32(a1) {
		goto Z
	}
	C = al
aa:
	am = C + 23
	a2 = *(*int32)(unsafe.Add(a, uint32(am*12)+uint32(_consts[145])))
	if uint32(b) < uint32(a2) {
		goto ab
	}
	D = am
ac:
	an = D + 11
	a3 = *(*int32)(unsafe.Add(a, uint32(an*12)+uint32(_consts[145])))
	if uint32(b) < uint32(a3) {
		goto ad
	}
	E = an
ae:
	ao = E + 6
	a4 = *(*int32)(unsafe.Add(a, uint32(ao*12)+uint32(_consts[145])))
	if uint32(b) < uint32(a4) {
		goto af
	}
	F = ao
ag:
	ap = F + 3
	a5 = *(*int32)(unsafe.Add(a, uint32(ap*12)+uint32(_consts[145])))
	if uint32(b) < uint32(a5) {
		goto ah
	}
	G = ap
ai:
	aq = G + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(aq*12)+uint32(_consts[145])))
	if uint32(b) < uint32(a6) {
		goto aj
	}
	H = aq
ak:
	ar = H + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(ar*12)+uint32(_consts[145])))
	if uint32(b) < uint32(a7) {
		goto al
	}
	h = ar
am:
	as = *(*int32)(unsafe.Add(a, uint32(h*12)+uint32(_consts[145])))
	if as == b {
		goto an
	}
	j = h + base.B2i32(uint32(as) < uint32(b))
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	aG = base.I64_extend_i32_u(int32(4960)) << 32
	ag = 12
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aG | base.I64_extend_i32_u(c+ag)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aG | base.I64_extend_i32_u(c+8)
	aV = m.G0
	e = aV - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 16777411
	aW = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aW)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19779348
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + ag
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if uint32(h) <= uint32(g) {
		goto O
	}
	I = h
	goto J
P:
	x = 0
	goto Q
R:
	y = x
	goto S
T:
	z = y
	goto U
V:
	A = z
	goto W
X:
	B = A
	goto Y
Z:
	C = B
	goto aa
ab:
	D = C
	goto ac
ad:
	E = D
	goto ae
af:
	F = E
	goto ag
ah:
	G = F
	goto ai
aj:
	H = G
	goto ak
al:
	h = H
	goto am
c:
	aC = 4
	aD = K + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aD
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aE = bh + L
	*(*int32)(unsafe.Add(a, uint32(aE))) = ay
	*(*int32)(unsafe.Add(a, uint32(aE+aC))) = ay
	aF = ax + -4
	if aF == 0 {
		j = at
		goto b
	}
	J = J + aC
	K = aD
	L = L + 8
	ax = aF
	N = aB
	goto K
ao:
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	aB = bg
	goto c
L:
	P = aA
	goto M
N:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = P
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bf
	m.G0 = f + 16
	goto ao
}
func Fn11589(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var as, bi, w, c, x, bj, at, k, e, l, y, au, Q, R, S, av int32
	var s, t, T, aw, ax, g, z, I, J, b, d, K, n, ay, az, f int32
	var aA, bk, aB, A, L, U, V, W, aC, B, N, X, bl, bm, o, Y int32
	var aD, bn, aE, Z, bo, bp, bq, br, bs, aa, aF, aG, bt, C, ab, ac int32
	var D, E, F, aH, bu, bv, p, ad, aI, bw, aJ, ae, bx, by, bz, bA int32
	var bB, aK, aL, aM, aN, bC, h, aO, aP, aQ, aR, aS, af, G, ag, ah int32
	var ai, bD, bE, q, aj, aT, bF, aU, ak, bG, bH, bI, bJ, aV, bK, aW int32
	var aX, aY, aZ, i, u, O, al, bL, a0, P, H, am, an, a1, a2, bM int32
	var bN, bO, bP, r, ao, a3, bQ, a4, ap, bR, bS, bT, bU, bV, a5, a6 int32
	var a7, aq, a8, a9, v, ba, bb, bc, bW, bX, bd, bY, j, ar, be, bf int32
	var bZ, b0 int32
	var bg, bh int64
	_, _ = bk, bL
	as = 0
	bi = m.G0
	w = bi - 16
	m.G0 = w
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == as {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = 0
	k = at
	e = c
	l = at
	y = as
m:
	if uint32(e) <= uint32(k) {
		goto n
	}
	au = 3
	Q = bj + l<<(uint(au)%32)
	R = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = S + k<<(uint(au)%32)
	s = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(s) <= uint32(R) {
		goto o
	}
	i = k
	u = e
	O = l + 1
	al = y
d:
	bL = base.B2i32(uint32(c) <= uint32(i))
	if uint32(c) <= uint32(i) {
		goto p
	}
	if uint32(O) < uint32(x) {
		k = i
		e = u
		l = O
		y = al
		goto m
	}
p:
	if uint32(c) <= uint32(i) {
		v = u
		goto e
	}
	a0 = 3
	P = i
	H = u
	am = i << (uint(a0) % 32)
	an = u << (uint(a0) % 32)
q:
	if uint32(H) <= uint32(P) {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = a1 + am
	bM = *(*int32)(unsafe.Add(a, uint32(a2)))
	bN = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H != bO {
		a5 = a1
		goto f
	}
	bP = m.G0
	r = bP - 16
	m.G0 = r
	ao = 4
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a4 = a3 << 1
	if uint32(ao) < uint32(a4) {
		goto s
	}
	ap = ao
t:
	Fn12063(m, r+ao, a3, bQ, ap, 4, 8)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bR != 1 {
		goto u
	}
	bS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn8633(m, bS, bT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	ar = w + 4
	be = 19778612
	bf = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bZ != 1 {
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	Fn8618(m, bf, b0, v, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bY = m.G0
	j = bY - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = P
	bh = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bh | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bh | base.I64_extend_i32_u(j+12)
	Fn8594(m, 16778292, j+16, 19778940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = w + 16
	return
g:
	i = k + 1
	u = aX
	O = aY
	al = aZ
	goto d
b:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G != bD {
		goto h
	}
	bE = m.G0
	q = bE - 16
	m.G0 = q
	aj = 4
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = aT << 1
	if uint32(aj) < uint32(aU) {
		goto x
	}
	ak = aj
y:
	Fn12063(m, q+aj, aT, bF, ak, 4, 8)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bG != 1 {
		goto z
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, bH, bI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	af = aP
	G = aO
	ag = aQ
	ah = aR
	ai = aS
	goto b
A:
	Fn8672(m, 19631636, 43, 20089696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8672(m, 19631636, 43, 20089728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8594(m, 19778972, 147, 19779048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bC = m.G0
	h = bC - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	bg = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bg | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bg | base.I64_extend_i32_u(h+12)
	Fn8594(m, 16778292, h+16, 19778956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	t = *(*int32)(unsafe.Add(a, uint32(av+4)))
	T = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(t) < uint32(T) {
		goto D
	}
	if uint32(T) < uint32(s) {
		goto E
	}
	aw = T
F:
	if uint32(t) < uint32(R) {
		goto G
	}
	ax = R
H:
	if uint32(ax) < uint32(aw) {
		goto C
	}
	if uint32(x) <= uint32(l) {
		aO = e
		aP = l
		aQ = t
		aR = s
		aS = y
		goto i
	}
	g = e
	z = l
	I = Q
	J = S
	b = t
	d = s
	K = y
I:
	n = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(n) < uint32(d) {
		goto J
	}
	ay = n
K:
	az = I + 4
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(b) < uint32(f) {
		goto L
	}
	aA = f
M:
	if uint32(aA) < uint32(ay) {
		aO = g
		aP = z
		aQ = b
		aR = d
		aS = K
		goto i
	}
	bk = base.B2i32(uint32(d) < uint32(n))
	if uint32(d) < uint32(n) {
		goto N
	}
	if uint32(b) <= uint32(f) {
		aX = g
		aY = z
		aZ = K
		goto g
	}
N:
	if uint32(d) < uint32(n) {
		goto O
	}
	if uint32(f) < uint32(b) {
		V = -1
		W = K
		goto j
	}
	Fn8594(m, 20090336, 81, 20090376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != bu {
		aK = S
		goto k
	}
	bv = m.G0
	p = bv - 16
	m.G0 = p
	ad = 4
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = aI << 1
	if uint32(ad) < uint32(aJ) {
		goto P
	}
	ae = ad
Q:
	Fn12063(m, p+ad, aI, bw, ae, 4, 8)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bx != 1 {
		goto R
	}
	by = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, by, bz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aw = s
	goto F
G:
	ax = t
	goto H
S:
	af = x
	G = C
	ag = E
	ah = D
	ai = F
	goto b
J:
	ay = d
	goto K
L:
	aA = b
	goto M
c:
	if uint32(ab) <= uint32(b) {
		goto T
	}
	af = z
	G = C
	ag = E
	ah = D
	ai = F
	goto b
j:
	if f == 55295 {
		B = 57344
		goto U
	}
	aC = f + 1
	if uint32(aC^55296+-1114112) <= 4293855231 {
		goto B
	}
	B = aC
U:
	if uint32(b) < uint32(B) {
		goto V
	}
	N = b
W:
	if uint32(B) < uint32(b) {
		goto X
	}
	X = b
Y:
	if V != -1 {
		goto Z
	}
	C = g
	ab = f
	ac = J
	D = X
	E = N
	F = N
	goto c
O:
	if n == 57344 {
		A = 55295
		goto aa
	}
	aB = n + -1
	if uint32(aB^55296+-1114112) <= 4293855231 {
		goto A
	}
	A = aB
aa:
	if uint32(A) < uint32(d) {
		goto ab
	}
	L = A
ac:
	if uint32(d) < uint32(A) {
		goto ad
	}
	U = A
ae:
	if uint32(f) < uint32(b) {
		V = U
		W = L
		goto j
	}
	C = g
	ab = f
	ac = J
	D = U
	E = L
	F = L
	goto c
ab:
	L = d
	goto ac
ad:
	U = d
	goto ae
V:
	N = B
	goto W
X:
	X = B
	goto Y
Z:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != bl {
		aa = J
		goto l
	}
	bm = m.G0
	o = bm - 16
	m.G0 = o
	Y = 4
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = aD << 1
	if uint32(Y) < uint32(aE) {
		goto af
	}
	Z = Y
ag:
	Fn12063(m, o+Y, aD, bn, Z, 4, 8)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bo != 1 {
		goto ah
	}
	bp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, bp, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aF = aa + g<<3
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(aF))) = V
	aG = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aG
	bt = *(*int32)(unsafe.Add(a, uint32(az)))
	C = aG
	ab = bt
	ac = aa
	D = X
	E = N
	F = W
	goto c
ai:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = bs
	goto l
af:
	Z = aE
	goto ag
ah:
	br = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = br
	m.G0 = o + 16
	goto ai
T:
	aH = z + 1
	if x != aH {
		g = C
		z = aH
		I = I + 8
		J = ac
		b = E
		d = D
		K = F
		goto I
	}
	goto S
k:
	aL = 1
	aM = e + aL
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = aK + e<<3
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(aN))) = s
	i = k + aL
	u = aM
	O = l
	al = y
	goto d
aj:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = bB
	goto k
P:
	ae = aJ
	goto Q
R:
	bA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bA
	m.G0 = p + 16
	goto aj
h:
	aV = G + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aV
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = bK + G<<3
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aW))) = ah
	aX = aV
	aY = af
	aZ = ai
	goto g
x:
	ak = aU
	goto y
z:
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bJ
	m.G0 = q + 16
	goto h
e:
	if uint32(v) < uint32(c) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	if v == c {
		goto ak
	}
	ba = v - c
	bb = ba << 3
	if bb == 0 {
		goto al
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bc, bc+c<<3, bb)
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ba
ak:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bX != 0 {
		goto am
	}
	bd = 0
an:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bd)
	goto a
ao:
	v = aq
	goto e
f:
	a6 = a5 + an
	*(*int32)(unsafe.Add(a, uint32(a6))) = bM
	a7 = 1
	aq = H + a7
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(a6+4))) = bN
	a8 = 8
	a9 = P + a7
	if c != a9 {
		P = a9
		H = aq
		am = am + a8
		an = an + a8
		goto q
	}
	goto ao
ap:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = bV
	goto f
s:
	ap = a4
	goto t
u:
	bU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bU
	m.G0 = r + 16
	goto ap
am:
	bd = bW
	goto an
w:
	Fn8618(m, 0, bf, v, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11633(m *base.Module, l0 int32) {
	a := m.M
	var c, U, b, r, d, V, e, f, W, X, H, I, Y, J, K, Z int32
	var y, z, aJ, aa, L, q, A, v, w, ab, ac, x, ad, ae, af, N int32
	var B, ag, ah, O, C, ai, P, Q, aj, ak, al, aK, D, am, R, aL int32
	var an, aM, g, s, E, S, ao, ap, aq, T, ar, as, at, F, G, t int32
	var au, av, aw, ax, aN, ay, aO, aP, u, aQ, h, aR, i, aS, j, aT int32
	var k, aU, l, aV, n, aW, o, aX, p int32
	var az, aY, aA, aZ, a0, a1, aB, aC, aD, aE, aF, aG, aH, aI int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	b = int32(uint32(c) >> (uint(U) % 32))
	if b == 0 {
		goto a
	}
	r = b << 2
	d = Fn12723(m, r)
	a = m.M
	if d == 0 {
		goto b
	}
	V = b & 7
	if uint32(b) < 8 {
		I = 0
		goto c
	}
	e = 0
	f = d
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f+28))) = e + 7
	*(*int32)(unsafe.Add(a, uint32(f+24))) = e + 6
	*(*int32)(unsafe.Add(a, uint32(f+20))) = e + 5
	W = 4
	*(*int32)(unsafe.Add(a, uint32(f+16))) = e + W
	*(*int32)(unsafe.Add(a, uint32(f+12))) = e + 3
	X = 8
	*(*int32)(unsafe.Add(a, uint32(f+X))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(f+W))) = e + 1
	H = e + X
	if H != b&268435448 {
		e = H
		f = f + 32
		goto d
	}
	if V == 0 {
		goto e
	}
	I = H
c:
	Y = V
	J = I
	K = d + I<<2
f:
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	Z = Y + -1
	if Z != 0 {
		Y = Z
		J = J + 1
		K = K + 4
		goto f
	}
e:
	y = U & 31
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	aa = b
	L = b
g:
	q = L + -1
	A = aa
h:
	if A != 0 {
		goto i
	}
	v = Fn12723(m, r)
	a = m.M
	if v == 0 {
		goto j
	}
	if r == 0 {
		goto k
	}
	base.MemoryCopy(m, v, d, r)
k:
	w = 0
l:
	ab = w << 2
	ac = *(*int32)(unsafe.Add(a, uint32(v+ab)))
	if w == ac {
		goto m
	}
	x = ac
n:
	if uint32(b) <= uint32(x) {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v+x<<2)))
	if w != ad {
		x = ad
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d+ab))) = x
m:
	ae = w + 1
	if ae != b {
		w = ae
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if af == 0 {
		goto p
	}
	N = 0
q:
	B = N << (uint(y) % 32)
	if uint32(c) < uint32(B) {
		goto r
	}
	ag = B
s:
	ah = N + 1
	O = B
	C = z + B<<3
	ai = af
	P = ag
t:
	if c == P {
		goto u
	}
	az = *(*int64)(unsafe.Add(a, uint32(C)))
	Q = base.I32_wrap_i64(int64(uint64(az) >> 43))
	if uint32(b) <= uint32(Q) {
		goto v
	}
	aY = int64(*(*uint32)(unsafe.Add(a, uint32(d+Q<<2))))
	*(*int64)(unsafe.Add(a, uint32(C))) = aY<<43 | az&8796093022207
	aj = 1
	ak = ai + -1
	if ak != 0 {
		O = O + aj
		C = C + 8
		ai = ak
		P = P + aj
		goto t
	}
	if ah != b {
		N = ah
		goto q
	}
p:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if al == 0 {
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = aK
	am = al
x:
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(b) <= uint32(R) {
		goto y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+R<<2)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aL
	an = am + -1
	if an != 0 {
		D = D + 4
		am = an
		goto x
	}
w:
	Fn12726(m, v)
	a = m.M
	Fn12726(m, d)
	a = m.M
	return
z:
	aX = m.G0
	p = aX - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = s
	aI = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aI | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aI | base.I64_extend_i32_u(p+12)
	Fn8594(m, 16778292, p+16, 19766424)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aW = m.G0
	o = aW - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = q
	aH = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aH | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aH | base.I64_extend_i32_u(o+12)
	Fn8594(m, 16778292, o+16, 19766424)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aV = m.G0
	n = aV - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = int32(int64(E) + int64(t))
	aG = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aG | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aG | base.I64_extend_i32_u(n+12)
	Fn8594(m, 16778292, n+16, 19771500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aU = m.G0
	l = aU - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = int32(int64(T) + int64(t))
	aF = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aF | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aF | base.I64_extend_i32_u(l+12)
	Fn8594(m, 16778292, l+16, 19771500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aT = m.G0
	k = aT - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = S
	aE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aE | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aE | base.I64_extend_i32_u(k+12)
	Fn8594(m, 16778292, k+16, 19768496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aS = m.G0
	j = aS - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	aD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aD | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aD | base.I64_extend_i32_u(j+12)
	Fn8594(m, 16778292, j+16, 19766440)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aR = m.G0
	i = aR - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Q
	aC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aC | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aC | base.I64_extend_i32_u(i+12)
	Fn8594(m, 16778292, i+16, 19767436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aQ = m.G0
	h = aQ - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	aB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aB | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aB | base.I64_extend_i32_u(h+12)
	Fn8594(m, 16778292, h+16, 19767436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8571(m, 4, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8672(m, 19631636, 43, 19771516)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8571(m, 4, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aP = m.G0
	u = aP - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 52
	*(*int32)(unsafe.Add(a, uint32(u))) = 19768512
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(u)
	Fn8594(m, 16780778, u+8, 19768564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if L == A {
		goto G
	}
	ao = 0
	ap = c - E
	if uint32(c) < uint32(ap) {
		goto H
	}
	aq = ap
I:
	T = q << (uint(y) % 32)
	ar = c - T
	if uint32(c) < uint32(ar) {
		goto J
	}
	as = ar
K:
	at = 3
	F = z + E<<(uint(at)%32)
	G = z + T<<(uint(at)%32)
	t = ao
L:
	if as == t {
		goto C
	}
	if aq == t {
		goto B
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(G)))
	a1 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(G))) = a1
	*(*int64)(unsafe.Add(a, uint32(F))) = a0
	au = 8
	av = t + 1
	if int32(uint32(av)>>(uint(y)%32)) == 0 {
		F = F + au
		G = G + au
		t = av
		goto L
	}
	if uint32(b) <= uint32(q) {
		goto A
	}
	if uint32(b) <= uint32(s) {
		goto z
	}
	aw = 2
	ax = d + q<<(uint(aw)%32)
	aN = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = d + s<<(uint(aw)%32)
	aO = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aO
	*(*int32)(unsafe.Add(a, uint32(ay))) = aN
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q
	if q != 0 {
		aa = s
		L = q
		goto g
	}
	goto E
i:
	s = A + -1
	E = s << (uint(y) % 32)
	S = int32(int64(aJ) + int64(E))
	if uint32(c) <= uint32(S) {
		goto D
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(z+S<<3)))
	if 18446739675663040511 < uint64(aZ) {
		A = s
		goto h
	}
	goto F
u:
	aM = m.G0
	g = aM - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O
	aA = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aA | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aA | base.I64_extend_i32_u(g+12)
	Fn8594(m, 16778292, g+16, 19766664)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ag = c
	goto s
H:
	aq = ao
	goto I
J:
	as = 0
	goto K
}
func Fn11706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bi, b, bj, bk, aa, bl, bm, bn, e, s, B, C, l, bo, d, D int32
	var bp, bq, br, ab, ac, bs, ad, ae, bt, O, q, P, af, bu, bv, ag int32
	var bw, ah, ai, aj, bx, by, bz, Q, ak, al, bA, am, an, bB, ao, ap int32
	var aq, bC, bD, bE, ar, bF, as, bG, f, n, E, o, F, bH, h, i int32
	var bI, at, au, bJ, bK, t, bL, av, R, aw, G, u, v, bM, ax, bN int32
	var H, ay, az, aA, aB, aC, aD, aE, aF, j, bO, aG, aH, bP, bQ, w int32
	var bR, aI, S, aJ, I, x, y, bS, aK, bT, J, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, bU, c, K, bV, bW, bX, bY, aU, aV, bZ, b0, T int32
	var r, U, aW, aX, b1, b2, aY, b3, b4, b5, L, N, b6, b7, b8, aZ int32
	var b9, g, a0, ca, V, z, a1, A, cb, a2, a3, a4, W, X, a5, a6 int32
	var a7, a8, a9, ba, bb, p, cc, k, cd int32
	var bc, Y, bd, ce, be, Z, bf, cf, bg, cg, ch, ci, cj, ck, cl, cm int64
	var cn, co, cp, cq, cr, bh int64
	bi = m.G0
	b = bi - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if bj == -1 {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bk != 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+1416))
	bl = *(*int32)(unsafe.Add(a, uint32(aa)+304))
	bm = *(*int32)(unsafe.Add(a, uint32(aa)+308))
	if bl != bm {
		goto e
	}
k:
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+600))
	if bn == -1 {
		goto l
	}
	e = b + 64
	s = l1 + 1380
	B = l2 + 600
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bo = m.G0
	d = bo - 16
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, uint32(s)+36))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(D)+354)))
	if bp != 1 {
		goto m
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(D)+355)))
	if bq != 0 {
		goto n
	}
m:
	Fn11721(m, e, s, B, l3, C, l)
	a = m.M
b:
	m.G0 = d + 16
	ai = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ai == 2 {
		goto o
	}
	a0 = ai
p:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+68))
	V = a0
	z = ca
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = V
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = z
	a1 = 1
	if V == a1 {
		goto r
	}
	p = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 112
	return
s:
	Fn8594(m, 19762028, 51, 19769216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b8
	aZ = 16
	b9 = m.G0
	g = b9 - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(g))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19769396
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + aZ
	bh = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bh)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bh)%64) | base.I64_extend_i32_u(g)
	Fn8594(m, 16780435, g+aZ, 19772092)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8672(m, 19631636, 43, 19772076)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+1352))
	if aj == 2 {
		goto c
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if bx != 1 {
		goto t
	}
	by = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if 128 < uint32(by) {
		goto c
	}
t:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+1356))
	if aj&1 != 0 {
		goto u
	}
	Q = 2097152
v:
	ak = int32(uint32(Q)>>5) + base.B2i32(Q&24 != 0)
	if 134217728 <= uint32(ak) {
		goto w
	}
	al = ak << 5
x:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+1376))
	am = *(*int32)(unsafe.Add(a, uint32(bA)+336))
	if am == 0 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	ao = an - bB
	if uint32(an) < uint32(ao) {
		goto y
	}
	ap = ao
z:
	aq = base.I32_div_u_s(al, am)
	if uint32(aq-base.B2i32(aq != 0)) < uint32(ap) {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+724))
	if bE != -1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+748)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+740)) = 4
	*(*int64)(unsafe.Add(a, uint32(l2)+732)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+724)) = 17179869184
A:
	Fn11719(m, b+64, l1+1352, l2+724, l3, bD, bC)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ar != 2 {
		a0 = ar
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF
	as = 16
	bG = m.G0
	f = bG - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(f))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19769396
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + as
	bc = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bc)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bc)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+as, 19769412)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	br = *(*int32)(unsafe.Add(a, uint32(D)+324))
	ab = *(*int32)(unsafe.Add(a, uint32(br)+16))
	ac = ab << 1
	if uint32(ac) <= uint32(l) {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)+348))
	if bs != 1 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	ad = 2
	Fn11721(m, d+8, s, B, l3, d, ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae != ad {
		goto D
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bt
	goto b
E:
	Fn8618(m, 0, l, 2, 19769316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8633(m, 4, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn11721(m, e, s, B, l3, C, l)
	a = m.M
	goto b
f:
	Fn12725(m, q)
	a = m.M
	goto b
G:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = l << 2
	if ah == 0 {
		goto H
	}
	base.MemoryCopy(m, C, q, ah)
H:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	goto f
D:
	if 3 <= uint32(l) {
		goto E
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = l << 2
	if ag == 0 {
		goto I
	}
	base.MemoryCopy(m, C, d, ag)
I:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	goto b
C:
	O = ab << 3
	q = Fn12722(m, O)
	a = m.M
	if q == 0 {
		goto F
	}
	P = O + -4
	if P == 0 {
		goto J
	}
	base.MemoryFill(m, q, int32(0), P)
J:
	*(*int32)(unsafe.Add(a, uint32(P+q))) = 0
	Fn11721(m, d+8, s, B, l3, q, ac)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if af != 2 {
		goto G
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bu
	goto f
c:
	n = l1 + 1328
	E = l2 + 616
	o = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	F = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+616))
	if bH != -1 {
		goto K
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	bd = 4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 17179869184
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+336))
	Fn11628(m, h, bI)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(i)+324))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if au != 0 {
		goto L
	}
	t = 0
M:
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = t
	bL = *(*int32)(unsafe.Add(a, uint32(i)+348))
	av = bL << 1
	if uint32(av) < uint32(t) {
		goto N
	}
	R = av
O:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = R
	ce = int64(*(*uint32)(unsafe.Add(a, uint32(i)+336)))
	be = ce * base.I64_extend_i32_u(t)
	if base.I32_wrap_i64(int64(uint64(be)>>32)) != 0 {
		goto g
	}
	aw = base.I32_wrap_i64(be)
	G = aw + R
	if uint32(G) < uint32(aw) {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if uint32(G) <= uint32(u) {
		aF = G
		goto P
	}
	v = G - u
	bM = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if uint32(v) <= uint32(bM-u) {
		H = u
		goto Q
	}
	ax = 4
	Fn11525(m, b+44, u, v, ax, ax)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(h)+36))
	H = bN
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(h)+32))
	az = 2
	aA = ay + H<<(uint(az)%32)
	if uint32(v) < uint32(az) {
		aD = H
		aE = aA
		goto R
	}
	aB = v<<2 + -4
	if aB == 0 {
		goto S
	}
	base.MemoryFill(m, aA, int32(0), aB)
S:
	aC = H + v
	aD = aC + -1
	aE = ay + aC<<2 + -4
R:
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = aD + 1
P:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = aF
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	bf = 4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 17179869184
	j = b + 64
	bO = *(*int32)(unsafe.Add(a, uint32(i)+336))
	Fn11628(m, j, bO)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(i)+324))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if aH != 0 {
		goto T
	}
	w = 0
U:
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = w
	bR = *(*int32)(unsafe.Add(a, uint32(i)+348))
	aI = bR << 1
	if uint32(aI) < uint32(w) {
		goto V
	}
	S = aI
W:
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = S
	cf = int64(*(*uint32)(unsafe.Add(a, uint32(i)+336)))
	bg = cf * base.I64_extend_i32_u(w)
	if base.I32_wrap_i64(int64(uint64(bg)>>32)) != 0 {
		goto h
	}
	aJ = base.I32_wrap_i64(bg)
	I = aJ + S
	if uint32(I) < uint32(aJ) {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if uint32(I) <= uint32(x) {
		aS = I
		goto X
	}
	y = I - x
	bS = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if uint32(y) <= uint32(bS-x) {
		J = x
		goto Y
	}
	aK = 4
	Fn11525(m, b+92, x, y, aK, aK)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(j)+36))
	J = bT
Y:
	aL = *(*int32)(unsafe.Add(a, uint32(j)+32))
	aM = 2
	aN = aL + J<<(uint(aM)%32)
	if uint32(y) < uint32(aM) {
		aQ = J
		aR = aN
		goto Z
	}
	aO = y<<2 + -4
	if aO == 0 {
		goto aa
	}
	base.MemoryFill(m, aN, int32(0), aO)
aa:
	aP = J + y
	aQ = aP + -1
	aR = aL + aP<<2 + -4
Z:
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = aQ + 1
X:
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = aS
	*(*int32)(unsafe.Add(a, uint32(l2)+624)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+616)) = 17179869184
	cg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+628)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+636)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+644)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l2)+652)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l2)+660)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+668)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2)+676)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+684)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l2)+692)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+700)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l2)+708)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l2)+716)) = cr
K:
	aT = b + 8
	bU = m.G0
	c = bU - 32
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(K)+354)))
	if bV != 1 {
		goto ab
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(K)+355)))
	if bW != 0 {
		goto ac
	}
ab:
	Fn11723(m, c+20, n, E, l3, F, o)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bX == 0 {
		goto i
	}
ad:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = b5
	N = 1
d:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(aT))) = N
	m.G0 = c + 32
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = b7
	z = b6
	goto q
w:
	al = -1
	goto x
u:
	Q = bz << 3
	goto v
y:
	ap = 0
	goto z
L:
	bJ = *(*int32)(unsafe.Add(a, uint32(at)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+au<<3+-4)))
	t = bK
	goto M
N:
	R = t
	goto O
g:
	Fn8568(m, 19772824, 34, 19772860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bP = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+aH<<3+-4)))
	w = bQ
	goto U
V:
	S = w
	goto W
h:
	Fn8568(m, 19772824, 34, 19772860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	b0 = *(*int32)(unsafe.Add(a, uint32(K)+348))
	if b0 == 1 {
		goto af
	}
	T = aU << 3
	r = Fn12722(m, T)
	a = m.M
	if r == 0 {
		goto ag
	}
	U = T + -4
	if U == 0 {
		goto ah
	}
	base.MemoryFill(m, r, int32(0), U)
ah:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(U+r))) = aW
	Fn11723(m, c+20, n, E, l3, r, aV)
	a = m.M
	aX = o << 2
	if aX == aW {
		goto ai
	}
	base.MemoryCopy(m, F, r, aX)
ai:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn12725(m, r)
	a = m.M
	L = b2
	N = b1
	goto d
i:
	L = n
	N = 0
	goto d
ac:
	bY = *(*int32)(unsafe.Add(a, uint32(K)+324))
	aU = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	aV = aU << 1
	if uint32(o) < uint32(aV) {
		goto ae
	}
	Fn11723(m, c+20, n, E, l3, F, o)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bZ != 0 {
		goto ad
	}
	goto i
aj:
	Fn8618(m, 0, o, 2, 19770128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn8633(m, 4, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn11723(m, c+20, n, E, l3, c+12, 2)
	a = m.M
	if 3 <= uint32(o) {
		goto aj
	}
	aY = o << 2
	if aY == 0 {
		goto ak
	}
	base.MemoryCopy(m, F, c+12, aY)
ak:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = b4
	N = b3
	goto d
al:
	cc = m.G0
	k = cc - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19767312
	cd = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(cd)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	A = 0
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	if a2 == 1 {
		W = a1
		X = A
		goto j
	}
	if uint32(z) < uint32(a2) {
		goto am
	}
	p = 0
	goto a
j:
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if uint32(a5) <= uint32(X) {
		p = A
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+X<<2)))
	if a7 == 0 {
		p = A
		goto a
	}
	if uint32(a5) <= uint32(W) {
		p = A
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a6+W<<2)))
	if a8 == 0 {
		p = A
		goto a
	}
	a9 = -1
	ba = a7 + a9
	bb = a8 + a9
	if uint32(bb) < uint32(ba) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ba
	p = 1
	goto a
am:
	a3 = 1
	a4 = z << (uint(a3) % 32)
	W = a4 | a3
	X = a4
	goto j
}
func Fn12157(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aB, b, aC, n, r, z, aD, g, aE, u, s, aF, P, A, aG, Q int32
	var aH, t, aI, R, aJ, aK, c, aL, aM, aN, v, aO, e, aP, S, T int32
	var aQ, k, U, aR, h, aS, aT, i, aU, aV, o, V, p, W, B, aW int32
	var X, Y, Z, C, aa, D, j, E, aX, aY, aZ, f, F, ab, ac, ad int32
	var G, ae, af, a0, H, ag, a1, a2, a3, ah, a4, a5, I, ai, w, a6 int32
	var a7, a8, x, a9, l, J, aj, ba, ak, K, bb, bc, bd, be, bf, bg int32
	var al, am, an, ao, d, ap, aq, ar, as, L, at, au, bh, N, av, bi int32
	var bj, bk, aw, ax, bl, O, ay, bm, bn, az, bo, q, aA, bp, y int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, b1 int64
	aB = m.G0
	b = aB - 336
	m.G0 = b
	aC = m.G0
	n = aC - 16
	m.G0 = n
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(aD)+80))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	if g == 0 {
		goto d
	}
	if uint32(g) < uint32(r) {
		goto p
	}
	if g == r {
		goto d
	}
q:
	Fn8634(m, z, r, g, r, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	if t != 93 {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch aI {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aN
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	v = 1114119
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	bH = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bK
	aO = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO
	bL = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn12172(m, b+96, e, b+8)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if aP != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = -1
	S = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if S == 0 {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = T
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	k = aQ + T*152
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	switch U + 3 {
	case 0:
		goto j
	case 1:
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = U
	aV = *(*int32)(unsafe.Add(a, uint32(k)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aV
	bR = *(*int64)(unsafe.Add(a, uint32(k)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(k)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(k)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(k)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bU
	base.MemoryCopy(m, b+224, k+4, int32(112))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(o)+80))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V == p {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)+88))
	B = *(*int32)(unsafe.Add(a, uint32(o)+84))
	aW = Fn11568(m, l1)
	a = m.M
	if aW != 10 {
		goto x
	}
	if B == -1 {
		goto y
	}
	X = 1
	Y = X
	Z = B + X
z:
	C = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(C) {
		goto A
	}
	D = 1
k:
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+84)) = Z
	j = D + V
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = j
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == 0 {
		goto f
	}
	if uint32(j) < uint32(p) {
		goto B
	}
	if j == p {
		goto f
	}
C:
	Fn8634(m, E, p, j, p, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if g == r {
		goto D
	}
	u = z + g
	s = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if s <= -1 {
		goto E
	}
	t = s & 255
g:
	m.G0 = n + 16
	goto r
p:
	aE = int32(*(*int8)(unsafe.Add(a, uint32(z+g))))
	if aE < -64 {
		goto q
	}
	goto d
F:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	t = Q<<6 | aH&63 | A<<18&1835008
	goto g
D:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(n+4)
	Fn8594(m, 16778016, n+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	P = aF & 63
	A = s & 31
	if !(4294967263 < uint32(s)) {
		t = A<<6 | P
		goto g
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	Q = P<<6 | aG&63
	if 4294967280 <= uint32(s) {
		goto F
	}
	t = Q | A<<12
	goto g
G:
	Fn11121(m, 116, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bp = m.G0
	y = bp - 16
	m.G0 = y
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(y+15)
	Fn8594(m, 16780778, y, 19780076)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	az = 0
	bo = m.G0
	q = bo - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 19779972
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 96
	aA = 19778732
	Fn9160(m, az, q+8, aA, q+12, aA, az, q, 19780092)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bt = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bw
	aL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aL
	bx = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bC
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12726(m, c)
	a = m.M
	v = aM
	goto e
t:
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bs
	R = 1114112
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aJ == 0 {
		v = R
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn12726(m, aK)
	a = m.M
	v = R
	goto e
w:
	aT = m.G0
	i = aT - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 51
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19780032
	aU = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19780060
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn11145(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aR = m.G0
	h = aR - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 77
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19779976
	aS = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19780016
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11145(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aZ
	bV = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bV
	f = b + 220
	Fn11657(m, f)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F == -1 {
		goto I
	}
	if 1114111 < uint32(F) {
		goto J
	}
	ab = 2
K:
	switch ab {
	case 0, 1, 2, 3, 5:
		goto a
	case 4:
		goto L
	case 6:
		goto M
	default:
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ad == 0 {
		goto N
	}
	G = ac
	ae = ad
O:
	Fn12139(m, G)
	a = m.M
	af = ae + -1
	if af != 0 {
		G = G + 88
		ae = af
		goto O
	}
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a0 == 0 {
		goto a
	}
	Fn12725(m, ac)
	a = m.M
h:
	base.MemoryCopy(m, b+220, b+96, int32(88))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if a5 == 0 {
		goto P
	}
	I = Fn12723(m, 116)
	a = m.M
	if I == 0 {
		goto G
	}
	ai = b + 320
	base.MemoryCopy(m, I, b+220, int32(116))
	w = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if w != 0 {
		goto Q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a6
	bW = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = bW
Q:
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = a7
	bX = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bX
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if w != a8 {
		goto l
	}
	x = b + 184
	a9 = m.G0
	l = a9 - 16
	m.G0 = l
	J = 4
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	ba = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ak = aj << 1
	if uint32(J) < uint32(ak) {
		goto R
	}
	K = J
S:
	Fn12063(m, l+J, aj, ba, K, 4, 88)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bb != 1 {
		goto T
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn8633(m, bc, bd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto H
y:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if W != -1 {
		Y = W + 1
		Z = B
		goto z
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if !(2048 <= uint32(C)) {
		D = 2
		goto k
	}
	if uint32(C) < 65536 {
		goto U
	}
	aa = 4
V:
	D = aa
	goto k
U:
	aa = 3
	goto V
f:
	if j == p {
		goto c
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(E+j))))
	if -1 < aY {
		goto c
	}
	goto c
B:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(E+j))))
	if aX < -64 {
		goto C
	}
	goto f
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(b+224+ah)))
	Fn12725(m, a4)
	a = m.M
	goto h
a:
	goto h
I:
	Fn12142(m, b+224)
	a = m.M
	Fn12142(m, b+228)
	a = m.M
	goto a
M:
	Fn12141(m, b+224)
	a = m.M
	goto h
L:
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if H < 0 {
		goto W
	}
	ag = 2
X:
	switch ag {
	case 0:
		goto a
	case 1:
		goto Y
	default:
	}
	if H == 0 {
		goto Z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn12725(m, a1)
	a = m.M
Z:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if a2 == 0 {
		goto a
	}
	ah = 16
	goto m
J:
	ab = F + -1114112
	goto K
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a3 == 0 {
		goto a
	}
	ah = 8
	goto m
W:
	ag = H ^ -2147483648
	goto X
i:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bn + 1
	m.G0 = b + 336
	return
P:
	base.MemoryCopy(m, l0, b+220, int32(116))
	am = *(*int32)(unsafe.Add(a, uint32(b)+188))
	an = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if an == 0 {
		goto aa
	}
	ao = an
	d = am
ab:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1114111 < uint32(ap) {
		goto ac
	}
	aq = 2
ad:
	switch aq {
	case 0, 1, 2, 3, 5:
		goto b
	case 4:
		goto ae
	case 6:
		goto af
	default:
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if as == 0 {
		goto ag
	}
	L = ar
	at = as
ah:
	Fn12139(m, L)
	a = m.M
	au = at + -1
	if au != 0 {
		L = L + 88
		at = au
		goto ah
	}
ag:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bh == 0 {
		goto b
	}
	O = ar
n:
	Fn12725(m, O)
	a = m.M
b:
	ay = ao + -1
	if ay != 0 {
		ao = ay
		d = d + 88
		goto ab
	}
aa:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bm == 0 {
		goto i
	}
	Fn12726(m, am)
	a = m.M
	goto i
l:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b0
	bf = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	bg = *(*int32)(unsafe.Add(a, uint32(b)+188))
	al = bg + w*88
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(al))) = 1114118
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = w + 1
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b1
	goto i
R:
	K = ak
	goto S
T:
	be = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = K
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = be
	m.G0 = l + 16
	goto l
o:
	bl = *(*int32)(unsafe.Add(a, uint32(d+4+ax)))
	O = bl
	goto n
af:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn12140(m, aw)
	a = m.M
	O = aw
	goto n
ae:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N < 0 {
		goto ai
	}
	av = 2
aj:
	switch av {
	case 0:
		goto b
	case 1:
		goto ak
	default:
	}
	if N == 0 {
		goto al
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn12725(m, bi)
	a = m.M
al:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bj == 0 {
		goto b
	}
	ax = 16
	goto o
ac:
	aq = ap + -1114112
	goto ad
ak:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bk == 0 {
		goto b
	}
	ax = 8
	goto o
ai:
	av = N ^ -2147483648
	goto aj
}
func Fn12592(m *base.Module, l0 float64, l1 float64) float64 {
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
	aj = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[148])))
	C = base.F64_add(base.F64_mul(ai, aj), float64(-1))
	aF = 0
	ak = *(*float64)(unsafe.Add(a, _consts[149]))
	al = base.F64_mul(C, ak)
	am = base.F64_mul(C, al)
	S = 52
	an = base.F64_convert_i64_s(r >> (uint(S) % 64))
	aJ = *(*float64)(unsafe.Add(a, _consts[150]))
	aK = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[151])))
	ao = base.F64_add(base.F64_mul(an, aJ), aK)
	ap = base.F64_mul(aj, base.F64_sub(base.F64_reinterpret_i64(R), ai))
	d = base.F64_add(C, ap)
	D = base.F64_add(ao, d)
	E = base.F64_add(am, D)
	aq = base.F64_mul(ak, d)
	aL = *(*float64)(unsafe.Add(a, _consts[152]))
	aM = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[153])))
	F = base.F64_mul(d, aq)
	aN = *(*float64)(unsafe.Add(a, _consts[154]))
	aO = *(*float64)(unsafe.Add(a, _consts[155]))
	aP = *(*float64)(unsafe.Add(a, _consts[156]))
	aQ = *(*float64)(unsafe.Add(a, _consts[157]))
	aR = *(*float64)(unsafe.Add(a, _consts[158]))
	aS = *(*float64)(unsafe.Add(a, _consts[159]))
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
	aH = Fn12571(m, 0, float64(3.105036184601418e+231))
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
	aI = Fn12571(m, 0, float64(1.2882297539194267e-231))
	a = m.M
	return aI
e:
	aG = 0
	aV = *(*float64)(unsafe.Add(a, _consts[160]))
	at = *(*float64)(unsafe.Add(a, _consts[161]))
	au = base.F64_add(base.F64_mul(I, aV), at)
	av = base.F64_sub(au, at)
	aW = *(*float64)(unsafe.Add(a, _consts[162]))
	aX = *(*float64)(unsafe.Add(a, _consts[163]))
	i = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, ah), H), base.F64_mul(l1, base.F64_add(base.F64_add(ar, base.F64_sub(E, G)), base.F64_sub(G, H)))), base.F64_add(base.F64_mul(av, aW), base.F64_add(base.F64_mul(av, aX), I)))
	J = base.F64_mul(i, i)
	aY = *(*float64)(unsafe.Add(a, _consts[164]))
	aZ = *(*float64)(unsafe.Add(a, _consts[165]))
	a0 = *(*float64)(unsafe.Add(a, _consts[166]))
	a1 = *(*float64)(unsafe.Add(a, _consts[167]))
	s = base.I64_reinterpret_f64(au)
	ac = base.I32_wrap_i64(s) << 4 & 2032
	a2 = *(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[168])))
	K = base.F64_add(base.F64_mul(base.F64_mul(J, J), base.F64_add(base.F64_mul(i, aY), aZ)), base.F64_add(base.F64_mul(J, base.F64_add(base.F64_mul(i, a0), a1)), base.F64_add(a2, i)))
	aE = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[169])))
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
	aT = Fn12571(m, f, float64(1.2882297539194267e-231))
	a = m.M
	return aT
l:
	as = float64(-1)
	goto m
F:
	aU = Fn12571(m, f, float64(3.105036184601418e+231))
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
func Fn12603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[62])) = 25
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
	as = *(*int32)(unsafe.Add(a, _consts[170]))
	if as != 0 {
		au = as
		goto C
	}
	at = 20540192
	*(*int32)(unsafe.Add(a, _consts[170])) = at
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
	bq = *(*int32)(unsafe.Add(a, uint32(aR<<2)+uint32(_consts[171])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(a2<<2)+uint32(_consts[171])))
	n = ag
	o = ah
	d = ai + a3
	C = bv
	V = a3
	goto l
q:
	*(*int32)(unsafe.Add(a, _consts[62])) = 25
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
