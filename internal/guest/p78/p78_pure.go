//go:build !arm64 && !amd64

package p78

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77"
	"math"
	"unsafe"
)

func Fn281(m *base.Module, l0 int32) {
	a := m.M
	var bq, d, J, K, e, h, L, N, br, O, P, Q, R, bs, bt, S int32
	var T, i, f, j, U, V, bu, W, X, Y, Z, bv, bw, aa, k, bx int32
	var by, bz, q, bA, ab, bB, ac, r, bC, ad, bD, bE, bF, s, bG, ae int32
	var bH, af, t, bI, ag, bJ, bK, bL, u, bM, ah, bN, ai, v, aj, bO int32
	var g, ak, bP, al, bQ, bR, bS, w, bT, am, bU, an, l, ao, bV, x int32
	var ap, bW, bX, bY, bZ, y, aq, ar, as, at, b0, au, b1, av, b2, aw int32
	var b3, ax, b4, b5, b6, z, b7, b, b8, b9, ay, az, ca, cb, aA, cc int32
	var cd, ce, cf, aB, c, aC, cg, ch, ci, A, cj, aD, ck, aE, n, cl int32
	var cm, aF, cn, aG, co, aH, aI, cp, aJ, cq, B, aK, aL, aM, aN, cr int32
	var aO, cs, aP, ct, aQ, cu, aR, cv, C, aS, cw, cx, cy, D, cz, aT int32
	var cA, aU, o, aV, cB, aW, cC, aX, aY, cD, aZ, cE, E, a0, a1, a2 int32
	var a3, cF, a4, cG, a5, cH, a6, cI, a7, cJ, cK, cL, F, cM, a8, cN int32
	var a9, p, cO, ba, cP, cQ, cR, G, cS, bb, cT, bc, bd, H, be, cU int32
	var cV, bf, bg, cW, bh, cX, I, bi, bj, bk, bl, cY, bm, cZ, bn, c0 int32
	var bo, bp, c1 int32
	_, _, _, _ = b0, cr, cF, cY
	bq = m.G0
	d = bq - 16
	m.G0 = d
	J = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
	if K == 4000 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto m
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bt != 0 {
		goto a
	}
	S = l0 + 88
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if T == 4000 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto n
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bs, 16915269)
	a = m.M
	goto i
m:
	h = m.G0
	L = *(*int32)(unsafe.Add(a, uint32(e+788)))
	N = 8192
	if uint32(L+N) < uint32(h) {
		R = 0
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if br != 0 {
		P = 1
		Q = L
		goto p
	}
	Fn3722(m, e)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(e+788)))
	P = base.B2i32(uint32(h) <= uint32(O+N))
	Q = O
p:
	R = P & base.B2i32(uint32(Q+-16384) <= uint32(h))
o:
	m.G0 = h
	if R == 0 {
		goto i
	}
	goto h
a:
	bp = l0 + 88
	c1 = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = c1 + -1
	m.G0 = d + 16
	return
k:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bw != 0 {
		goto d
	}
	aa = l0 + 8
	k = *(*int32)(unsafe.Add(a, uint32(aa)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k != bx {
		q = k
		goto q
	}
	by = Fn64(m, l0)
	a = m.M
	if by < 0 {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = bz
q:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(bA+q<<2)))
	bB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bB != 627 {
		ac = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	ac = ab
s:
	r = ac
t:
	if r != 0 {
		g = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = k
	bC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bC != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ad != bD {
		s = ad
		goto u
	}
	bE = Fn64(m, l0)
	a = m.M
	if bE < 0 {
		goto v
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = bF
u:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(bG+s<<2)))
	bH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bH != 629 {
		af = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s + 1
	af = ae
w:
	t = af
x:
	if t != 0 {
		g = t
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	bI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bI != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ag != bJ {
		u = ag
		goto y
	}
	bK = Fn64(m, l0)
	a = m.M
	if bK < 0 {
		goto z
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = bL
y:
	bM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(bM+u<<2)))
	bN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bN != 628 {
		ai = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	ai = ah
A:
	v = ai
B:
	if v != 0 {
		g = v
		goto e
	}
d:
	aj = l0 + 88
	bO = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bO + -1
C:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b3 != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ax != b4 {
		z = ax
		goto D
	}
	b5 = Fn64(m, l0)
	a = m.M
	if b5 < 0 {
		goto E
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = b6
D:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = *(*int32)(unsafe.Add(a, uint32(b7+z<<2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b8 != 1 {
		aB = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ay = Fn759(m, b9)
	a = m.M
	if ay != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
f:
	if c == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cg = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aC != cg {
		A = aC
		goto G
	}
	ch = Fn64(m, l0)
	a = m.M
	if ch < 0 {
		goto H
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = ci
G:
	cj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(cj+A<<2)))
	ck = *(*int32)(unsafe.Add(a, uint32(aD)))
	if ck != 22 {
		aE = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A + 1
	aE = aD
I:
	n = aE
J:
	if n == 0 {
		goto b
	}
	cl = Fn165(m, l0)
	a = m.M
	if cl == 0 {
		goto b
	}
	cm = Fn242(m, l0)
	a = m.M
	if cm == 0 {
		goto b
	}
	aF = 0
	cn = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = 20
	co = *(*int32)(unsafe.Add(a, uint32(c+aG)))
	aH = 24
	aI = *(*int32)(unsafe.Add(a, uint32(c+aH)))
	cp = *(*int32)(unsafe.Add(a, uint32(n+aG)))
	aJ = *(*int32)(unsafe.Add(a, uint32(n+aH)))
	cq = m.G0
	B = cq - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aF
	aK = -5
	if aI == aK {
		goto K
	}
	aL = aI + 1
L:
	aM = -5
	if aJ == aM {
		goto M
	}
	aN = aJ + 1
N:
	cr = Fn89(m, l0, cn, co, aL, cp, aN, 16996639, aF)
	a = m.M
	m.G0 = B + 16
	aO = 0
	cs = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = *(*int32)(unsafe.Add(a, uint32(cs+88)))
	if aP == aO {
		aQ = aO
		goto O
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	aQ = ct
O:
	if aQ == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bv, 16915269)
	a = m.M
	goto k
n:
	j = m.G0
	U = *(*int32)(unsafe.Add(a, uint32(f+788)))
	V = 8192
	if uint32(U+V) < uint32(j) {
		Z = 0
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if bu != 0 {
		X = 1
		Y = U
		goto Q
	}
	Fn3722(m, f)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(f+788)))
	X = base.B2i32(uint32(j) <= uint32(W+V))
	Y = W
Q:
	Z = X & base.B2i32(uint32(Y+-16384) <= uint32(j))
P:
	m.G0 = j
	if Z == 0 {
		goto k
	}
	goto j
e:
	ak = l0 + 88
	bP = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bP + -1
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if al != bQ {
		w = al
		goto R
	}
	bR = Fn64(m, l0)
	a = m.M
	if bR < 0 {
		goto S
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = bS
R:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	am = *(*int32)(unsafe.Add(a, uint32(bT+w<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(am)))
	if bU != 22 {
		an = 0
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = w + 1
	an = am
T:
	l = an
U:
	if l == 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l+24)))
	bV = *(*int32)(unsafe.Add(a, uint32(l+20)))
	x = 16
	ap = *(*int32)(unsafe.Add(a, uint32(g+x)))
	bW = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bX = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bX + x
	bY = *(*int32)(unsafe.Add(a, _consts[2]))
	bZ = m.G0
	y = bZ - x
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = d
	aq = -5
	if ap == aq {
		goto V
	}
	ar = ap + 1
W:
	as = -5
	if ao == as {
		goto X
	}
	at = ao + 1
Y:
	b0 = Fn89(m, l0, bY, bW, ar, bV, at, 16858568, d)
	a = m.M
	m.G0 = y + 16
	au = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	av = *(*int32)(unsafe.Add(a, uint32(b1+88)))
	if av == au {
		aw = au
		goto Z
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(av+4)))
	aw = b2
Z:
	if aw == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	r = 0
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	t = 0
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	v = 0
	goto B
S:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	l = 0
	goto U
V:
	ar = aq
	goto W
X:
	at = as
	goto Y
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	cu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cu != 0 {
		goto a
	}
	aR = 0
	cv = Fn66(m, aR, 23, l0)
	a = m.M
	if cv == aR {
		goto g
	}
	C = Fn165(m, l0)
	a = m.M
	if C == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aS != cw {
		D = aS
		goto aa
	}
	cx = Fn64(m, l0)
	a = m.M
	if cx < 0 {
		goto ab
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = cy
aa:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aT = *(*int32)(unsafe.Add(a, uint32(cz+D<<2)))
	cA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cA != 22 {
		aU = 0
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	aU = aT
ac:
	o = aU
ad:
	if o == 0 {
		goto g
	}
	aV = 0
	cB = *(*int32)(unsafe.Add(a, _consts[2]))
	aW = 20
	cC = *(*int32)(unsafe.Add(a, uint32(C+aW)))
	aX = 24
	aY = *(*int32)(unsafe.Add(a, uint32(C+aX)))
	cD = *(*int32)(unsafe.Add(a, uint32(o+aW)))
	aZ = *(*int32)(unsafe.Add(a, uint32(o+aX)))
	cE = m.G0
	E = cE - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aV
	a0 = -5
	if aY == a0 {
		goto ae
	}
	a1 = aY + 1
af:
	a2 = -5
	if aZ == a2 {
		goto ag
	}
	a3 = aZ + 1
ah:
	cF = Fn89(m, l0, cB, cC, a1, cD, a3, 16996851, aV)
	a = m.M
	m.G0 = E + 16
	a4 = 0
	cG = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = *(*int32)(unsafe.Add(a, uint32(cG+88)))
	if a5 == a4 {
		a6 = a4
		goto ai
	}
	cH = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	a6 = cH
ai:
	if a6 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto f
l:
	c = aB
	goto f
F:
	az = Fn75(m, l0, ay)
	a = m.M
	if az == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		c = 0
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b+12)))
	cb = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aA = 20
	cc = *(*int32)(unsafe.Add(a, uint32(b+aA)))
	cd = *(*int32)(unsafe.Add(a, uint32(b+24)))
	ce = *(*int32)(unsafe.Add(a, uint32(l0+aA)))
	cf = Fn3510(m, az, 1, ca, cb, cc, cd, ce)
	a = m.M
	aB = cf
	goto l
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	n = 0
	goto J
K:
	aL = aK
	goto L
M:
	aN = aM
	goto N
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	cI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cI != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a7 != cJ {
		F = a7
		goto aj
	}
	cK = Fn64(m, l0)
	a = m.M
	if cK < 0 {
		goto ak
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = cL
aj:
	cM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(cM+F<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cN != 35 {
		a9 = 0
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = F + 1
	a9 = a8
al:
	p = a9
am:
	if p == 0 {
		goto c
	}
	cO = Fn165(m, l0)
	a = m.M
	if cO == 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ba != cP {
		G = ba
		goto an
	}
	cQ = Fn64(m, l0)
	a = m.M
	if cQ < 0 {
		goto ao
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = cR
an:
	cS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(cS+G<<2)))
	cT = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cT != 22 {
		bc = 0
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + 1
	bc = bb
ap:
	bd = bc
aq:
	if bd == 0 {
		goto c
	}
	H = Fn165(m, l0)
	a = m.M
	if H == 0 {
		goto c
	}
	be = 0
	cU = *(*int32)(unsafe.Add(a, _consts[2]))
	cV = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bf = 16
	bg = *(*int32)(unsafe.Add(a, uint32(p+bf)))
	cW = *(*int32)(unsafe.Add(a, uint32(H+28)))
	bh = *(*int32)(unsafe.Add(a, uint32(H+32)))
	cX = m.G0
	I = cX - bf
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = be
	bi = -5
	if bg == bi {
		goto ar
	}
	bj = bg + 1
as:
	bk = -5
	if bh == bk {
		goto at
	}
	bl = bh + 1
au:
	cY = Fn89(m, l0, cU, cV, bj, cW, bl, 16904364, be)
	a = m.M
	m.G0 = I + 16
	bm = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = *(*int32)(unsafe.Add(a, uint32(cZ+88)))
	if bn == bm {
		bo = bm
		goto av
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	bo = c0
av:
	if bo == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	o = 0
	goto ad
ae:
	a1 = a0
	goto af
ag:
	a3 = a2
	goto ah
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	p = 0
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bd = 0
	goto aq
ar:
	bj = bi
	goto as
at:
	bl = bk
	goto au
}
func Fn639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, b, W, B, n, d, f, g, h, o, aA, C, X, D, Y int32
	var i, aB, q, E, Z, p, r, s, F, G, j, aC, aD, aa, ab, t int32
	var aE, aF, ac, H, aG, u, ad, ae, af, I, J, K, ag, v, aH, ah int32
	var k, ai, w, L, N, aj, x, aI, aJ, ak, al, am, an, O, P, ao int32
	var aK, aL, ap, aq, Q, R, aM, ar, S, T, as, y, aN, at, z, au int32
	var av, U, V, aw, aO, aP, ax, ay, az, e, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	l = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	b = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	W = l + b
	if c < W {
		goto j
	}
	B = W
k:
	n = l2 + 24
	d = l0 + l1
	f = -1
	g = l0 + c + f
	h = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	aA = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if aA == 0 {
		goto l
	}
	if uint32(d) <= uint32(g) {
		e = f
		goto a
	}
	C = c - h
	if C < b {
		goto m
	}
	X = C
n:
	D = 1
	Y = X - b + D
	i = g
c:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(n+aB&63))))
	E = i + q
	if q != 0 {
		goto o
	}
	Z = 5
p:
	switch Z {
	case 0:
		i = E
		goto c
	default:
		e = f
	case 5:
		goto q
	}
a:
	return e
j:
	B = c
	goto k
d:
	return r + (0 - c) + 1 - l0
b:
	return A - l0
l:
	if uint32(d) <= uint32(g) {
		e = f
		goto a
	}
	if h < l {
		goto r
	}
	J = h
s:
	K = 0 - c
	if c <= b {
		goto t
	}
	ag = -1
	v = g
e:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n+aH&63))))
	k = v + ah
	if ah != 0 {
		goto u
	}
	ai = 17
v:
	switch ai {
	case 0:
		v = k
		goto e
	default:
		e = ag
		goto a
	case 17:
		goto w
	}
m:
	X = b
	goto n
q:
	p = 0
	r = E
	s = i + (D - c) + q
	F = i + (D - b) + q
x:
	if p < b {
		goto y
	}
	G = p
z:
	if c <= G {
		goto f
	}
	j = G
A:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o+j))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s+j))))
	if aC != aD {
		goto B
	}
	aa = j + 1
	if c == aa {
		goto f
	}
	j = aa
	goto A
o:
	Z = base.B2i32(uint32(d) <= uint32(E))
	goto p
g:
	if uint32(I) < uint32(d) {
		i = I
		goto c
	}
	e = f
	goto a
C:
	I = af
	goto g
f:
	if b <= p {
		goto d
	}
	t = p
D:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(o+t))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	if aE != aF {
		goto E
	}
	ac = t + 1
	if b == ac {
		goto d
	}
	t = ac
	goto D
y:
	G = b
	goto z
B:
	if j < B {
		goto F
	}
	ab = F + j
G:
	I = ab
	goto g
F:
	ab = r + l
	goto G
E:
	H = r + h
	if uint32(d) <= uint32(H) {
		e = f
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n+aG&63))))
	if u < Y {
		goto H
	}
	ad = u
I:
	if u != 0 {
		goto J
	}
	ae = 0
K:
	af = H + ae
	if u == 0 {
		p = C
		r = af
		s = s + h
		F = F + h
		goto x
	}
	goto C
H:
	ad = Y
	goto I
J:
	ae = ad
	goto K
r:
	J = l
	goto s
t:
	if 0 < b {
		goto L
	}
	R = g
M:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n+aM&63))))
	S = R + ar
	if ar != 0 {
		goto N
	}
	T = 17
O:
	if T == 0 {
		R = S
		goto M
	}
	if T != 17 {
		e = f
		goto a
	}
	A = S + K + 1
	goto b
w:
	w = k + K + 1
	L = w
	N = o
	aj = c
	x = 0
P:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(N+b))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(L+b))))
	if aI == aJ {
		goto Q
	}
	if b-x < B {
		goto R
	}
	ak = k - x + 1
S:
	Q = ak
T:
	if uint32(Q) < uint32(d) {
		v = Q
		goto e
	}
	e = ag
	goto a
u:
	ai = base.B2i32(uint32(d) <= uint32(k))
	goto v
U:
	if b < 1 {
		A = w
		goto b
	}
	O = w
	P = o
	ao = b
V:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aK != aL {
		goto W
	}
	ap = 1
	aq = ao + -1
	if aq == 0 {
		A = w
		goto b
	}
	O = O + ap
	P = P + ap
	ao = aq
	goto V
Q:
	al = 1
	am = -1
	an = aj + am
	if b != an {
		L = L + al
		N = N + al
		aj = an
		x = x + am
		goto P
	}
	goto U
R:
	ak = k + l
	goto S
W:
	Q = k + J
	goto T
L:
	as = -1
	y = g
h:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n+aN&63))))
	z = y + at
	if at != 0 {
		goto X
	}
	au = 17
Y:
	switch au {
	case 0:
		y = z
		goto h
	default:
		e = as
		goto a
	case 17:
		goto Z
	}
N:
	T = base.B2i32(uint32(d) <= uint32(S))
	goto O
i:
	e = as
	goto a
Z:
	av = z + K + 1
	U = av
	V = o
	aw = b
aa:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aO != aP {
		goto ab
	}
	ax = 1
	ay = aw + -1
	if ay == 0 {
		A = av
		goto b
	}
	U = U + ax
	V = V + ax
	aw = ay
	goto aa
X:
	au = base.B2i32(uint32(d) <= uint32(z))
	goto Y
ab:
	az = z + J
	if uint32(az) < uint32(d) {
		y = az
		goto h
	}
	goto i
	goto i
}
func Fn736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, b, W, B, n, d, f, g, h, o, aA, C, X, D, Y int32
	var i, aB, q, E, Z, p, r, s, F, G, j, aC, aD, aa, ab, t int32
	var aE, aF, ac, H, aG, u, ad, ae, af, I, J, K, ag, v, aH, ah int32
	var k, ai, w, L, N, aj, x, aI, aJ, ak, al, am, an, O, P, ao int32
	var aK, aL, ap, aq, Q, R, aM, ar, S, T, as, y, aN, at, z, au int32
	var av, U, V, aw, aO, aP, ax, ay, az, e, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	l = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	b = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	W = l + b
	if c < W {
		goto j
	}
	B = W
k:
	n = l2 + 24
	d = l0 + l1
	f = -1
	g = l0 + c + f
	h = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	aA = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if aA == 0 {
		goto l
	}
	if uint32(d) <= uint32(g) {
		e = f
		goto a
	}
	C = c - h
	if C < b {
		goto m
	}
	X = C
n:
	D = 1
	Y = X - b + D
	i = g
c:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(n+aB&63))))
	E = i + q
	if q != 0 {
		goto o
	}
	Z = 5
p:
	switch Z {
	case 0:
		i = E
		goto c
	default:
		e = f
	case 5:
		goto q
	}
a:
	return e
j:
	B = c
	goto k
d:
	return r + (0 - c) + 1 - l0
b:
	return A - l0
l:
	if uint32(d) <= uint32(g) {
		e = f
		goto a
	}
	if h < l {
		goto r
	}
	J = h
s:
	K = 0 - c
	if c <= b {
		goto t
	}
	ag = -1
	v = g
e:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n+aH&63))))
	k = v + ah
	if ah != 0 {
		goto u
	}
	ai = 17
v:
	switch ai {
	case 0:
		v = k
		goto e
	default:
		e = ag
		goto a
	case 17:
		goto w
	}
m:
	X = b
	goto n
q:
	p = 0
	r = E
	s = i + (D - c) + q
	F = i + (D - b) + q
x:
	if p < b {
		goto y
	}
	G = p
z:
	if c <= G {
		goto f
	}
	j = G
A:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o+j))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s+j))))
	if aC != aD {
		goto B
	}
	aa = j + 1
	if c == aa {
		goto f
	}
	j = aa
	goto A
o:
	Z = base.B2i32(uint32(d) <= uint32(E))
	goto p
g:
	if uint32(I) < uint32(d) {
		i = I
		goto c
	}
	e = f
	goto a
C:
	I = af
	goto g
f:
	if b <= p {
		goto d
	}
	t = p
D:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(o+t))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	if aE != aF {
		goto E
	}
	ac = t + 1
	if b == ac {
		goto d
	}
	t = ac
	goto D
y:
	G = b
	goto z
B:
	if j < B {
		goto F
	}
	ab = F + j
G:
	I = ab
	goto g
F:
	ab = r + l
	goto G
E:
	H = r + h
	if uint32(d) <= uint32(H) {
		e = f
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n+aG&63))))
	if u < Y {
		goto H
	}
	ad = u
I:
	if u != 0 {
		goto J
	}
	ae = 0
K:
	af = H + ae
	if u == 0 {
		p = C
		r = af
		s = s + h
		F = F + h
		goto x
	}
	goto C
H:
	ad = Y
	goto I
J:
	ae = ad
	goto K
r:
	J = l
	goto s
t:
	if 0 < b {
		goto L
	}
	R = g
M:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n+aM&63))))
	S = R + ar
	if ar != 0 {
		goto N
	}
	T = 17
O:
	if T == 0 {
		R = S
		goto M
	}
	if T != 17 {
		e = f
		goto a
	}
	A = S + K + 1
	goto b
w:
	w = k + K + 1
	L = w
	N = o
	aj = c
	x = 0
P:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(N+b))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(L+b))))
	if aI == aJ {
		goto Q
	}
	if b-x < B {
		goto R
	}
	ak = k - x + 1
S:
	Q = ak
T:
	if uint32(Q) < uint32(d) {
		v = Q
		goto e
	}
	e = ag
	goto a
u:
	ai = base.B2i32(uint32(d) <= uint32(k))
	goto v
U:
	if b < 1 {
		A = w
		goto b
	}
	O = w
	P = o
	ao = b
V:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aK != aL {
		goto W
	}
	ap = 1
	aq = ao + -1
	if aq == 0 {
		A = w
		goto b
	}
	O = O + ap
	P = P + ap
	ao = aq
	goto V
Q:
	al = 1
	am = -1
	an = aj + am
	if b != an {
		L = L + al
		N = N + al
		aj = an
		x = x + am
		goto P
	}
	goto U
R:
	ak = k + l
	goto S
W:
	Q = k + J
	goto T
L:
	as = -1
	y = g
h:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n+aN&63))))
	z = y + at
	if at != 0 {
		goto X
	}
	au = 17
Y:
	switch au {
	case 0:
		y = z
		goto h
	default:
		e = as
		goto a
	case 17:
		goto Z
	}
N:
	T = base.B2i32(uint32(d) <= uint32(S))
	goto O
i:
	e = as
	goto a
Z:
	av = z + K + 1
	U = av
	V = o
	aw = b
aa:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aO != aP {
		goto ab
	}
	ax = 1
	ay = aw + -1
	if ay == 0 {
		A = av
		goto b
	}
	U = U + ax
	V = V + ax
	aw = ay
	goto aa
X:
	au = base.B2i32(uint32(d) <= uint32(z))
	goto Y
ab:
	az = z + J
	if uint32(az) < uint32(d) {
		y = az
		goto h
	}
	goto i
	goto i
}
func Fn792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, b, W, B, n, d, f, g, h, o, aA, C, X, D, Y int32
	var i, aB, q, E, Z, p, r, s, F, G, j, aC, aD, aa, ab, t int32
	var aE, aF, ac, H, aG, u, ad, ae, af, I, J, K, ag, v, aH, ah int32
	var k, ai, w, L, N, aj, x, aI, aJ, ak, al, am, an, O, P, ao int32
	var aK, aL, ap, aq, Q, R, aM, ar, S, T, as, y, aN, at, z, au int32
	var av, U, V, aw, aO, aP, ax, ay, az, e, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	l = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	b = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	W = l + b
	if c < W {
		goto j
	}
	B = W
k:
	n = l2 + 24
	d = l0 + l1
	f = -1
	g = l0 + c + f
	h = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	aA = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if aA == 0 {
		goto l
	}
	if uint32(d) <= uint32(g) {
		e = f
		goto a
	}
	C = c - h
	if C < b {
		goto m
	}
	X = C
n:
	D = 1
	Y = X - b + D
	i = g
c:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(n+aB&63))))
	E = i + q
	if q != 0 {
		goto o
	}
	Z = 5
p:
	switch Z {
	case 0:
		i = E
		goto c
	default:
		e = f
	case 5:
		goto q
	}
a:
	return e
j:
	B = c
	goto k
d:
	return r + (0 - c) + 1 - l0
b:
	return A - l0
l:
	if uint32(d) <= uint32(g) {
		e = f
		goto a
	}
	if h < l {
		goto r
	}
	J = h
s:
	K = 0 - c
	if c <= b {
		goto t
	}
	ag = -1
	v = g
e:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n+aH&63))))
	k = v + ah
	if ah != 0 {
		goto u
	}
	ai = 17
v:
	switch ai {
	case 0:
		v = k
		goto e
	default:
		e = ag
		goto a
	case 17:
		goto w
	}
m:
	X = b
	goto n
q:
	p = 0
	r = E
	s = i + (D - c) + q
	F = i + (D - b) + q
x:
	if p < b {
		goto y
	}
	G = p
z:
	if c <= G {
		goto f
	}
	j = G
A:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o+j))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s+j))))
	if aC != aD {
		goto B
	}
	aa = j + 1
	if c == aa {
		goto f
	}
	j = aa
	goto A
o:
	Z = base.B2i32(uint32(d) <= uint32(E))
	goto p
g:
	if uint32(I) < uint32(d) {
		i = I
		goto c
	}
	e = f
	goto a
C:
	I = af
	goto g
f:
	if b <= p {
		goto d
	}
	t = p
D:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(o+t))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	if aE != aF {
		goto E
	}
	ac = t + 1
	if b == ac {
		goto d
	}
	t = ac
	goto D
y:
	G = b
	goto z
B:
	if j < B {
		goto F
	}
	ab = F + j
G:
	I = ab
	goto g
F:
	ab = r + l
	goto G
E:
	H = r + h
	if uint32(d) <= uint32(H) {
		e = f
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n+aG&63))))
	if u < Y {
		goto H
	}
	ad = u
I:
	if u != 0 {
		goto J
	}
	ae = 0
K:
	af = H + ae
	if u == 0 {
		p = C
		r = af
		s = s + h
		F = F + h
		goto x
	}
	goto C
H:
	ad = Y
	goto I
J:
	ae = ad
	goto K
r:
	J = l
	goto s
t:
	if 0 < b {
		goto L
	}
	R = g
M:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n+aM&63))))
	S = R + ar
	if ar != 0 {
		goto N
	}
	T = 17
O:
	if T == 0 {
		R = S
		goto M
	}
	if T != 17 {
		e = f
		goto a
	}
	A = S + K + 1
	goto b
w:
	w = k + K + 1
	L = w
	N = o
	aj = c
	x = 0
P:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(N+b))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(L+b))))
	if aI == aJ {
		goto Q
	}
	if b-x < B {
		goto R
	}
	ak = k - x + 1
S:
	Q = ak
T:
	if uint32(Q) < uint32(d) {
		v = Q
		goto e
	}
	e = ag
	goto a
u:
	ai = base.B2i32(uint32(d) <= uint32(k))
	goto v
U:
	if b < 1 {
		A = w
		goto b
	}
	O = w
	P = o
	ao = b
V:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aK != aL {
		goto W
	}
	ap = 1
	aq = ao + -1
	if aq == 0 {
		A = w
		goto b
	}
	O = O + ap
	P = P + ap
	ao = aq
	goto V
Q:
	al = 1
	am = -1
	an = aj + am
	if b != an {
		L = L + al
		N = N + al
		aj = an
		x = x + am
		goto P
	}
	goto U
R:
	ak = k + l
	goto S
W:
	Q = k + J
	goto T
L:
	as = -1
	y = g
h:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n+aN&63))))
	z = y + at
	if at != 0 {
		goto X
	}
	au = 17
Y:
	switch au {
	case 0:
		y = z
		goto h
	default:
		e = as
		goto a
	case 17:
		goto Z
	}
N:
	T = base.B2i32(uint32(d) <= uint32(S))
	goto O
i:
	e = as
	goto a
Z:
	av = z + K + 1
	U = av
	V = o
	aw = b
aa:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aO != aP {
		goto ab
	}
	ax = 1
	ay = aw + -1
	if ay == 0 {
		A = av
		goto b
	}
	U = U + ax
	V = V + ax
	aw = ay
	goto aa
X:
	au = base.B2i32(uint32(d) <= uint32(z))
	goto Y
ab:
	az = z + J
	if uint32(az) < uint32(d) {
		y = az
		goto h
	}
	goto i
	goto i
}
func Fn931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1452(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, ai, q, aj, r, b, s, t, u, v, c, w, x, y, z, d int32
	var A, B, C, e, D, E, F, f, G, H, I, g, J, K, L, h int32
	var N, O, P, i, Q, R, S, j, T, U, V, k, W, X, Y, l int32
	var Z, aa, ab, n, ac, ad, ae, af, o, ag, ah int32
	p = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if uint32(p) < 2 {
	} else {
		ai = *(*int32)(unsafe.Add(a, _consts[3]))
		q = ai + p&4095<<3
		aj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4])))
		if aj != l0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4]))) = 0
		}
		*(*int32)(unsafe.Add(a, uint32(l0+72))) = 1
	}
	r = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if b == s {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = u
			if u != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	v = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if c == w {
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = y
			if y != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	z = l0 + 52
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(z))) = 0
		A = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = B
			if B != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	C = l0 + 28
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(C))) = 0
		D = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = E
			if E != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	F = l0 + 32
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(F))) = 0
		G = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = H
			if H != 0 {
			} else {
				Fn2144(m, f)
				a = m.M
			}
		}
	}
	I = l0 + 40
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(I))) = 0
		J = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < J {
		} else {
			K = J + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = K
			if K != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	L = l0 + 44
	h = *(*int32)(unsafe.Add(a, uint32(L)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(L))) = 0
		N = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < N {
		} else {
			O = N + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = O
			if O != 0 {
			} else {
				Fn2144(m, h)
				a = m.M
			}
		}
	}
	P = l0 + 36
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(P))) = 0
		Q = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < Q {
		} else {
			R = Q + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = R
			if R != 0 {
			} else {
				Fn2144(m, i)
				a = m.M
			}
		}
	}
	S = l0 + 56
	j = *(*int32)(unsafe.Add(a, uint32(S)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(S))) = 0
		T = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < T {
		} else {
			U = T + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = U
			if U != 0 {
			} else {
				Fn2144(m, j)
				a = m.M
			}
		}
	}
	V = l0 + 60
	k = *(*int32)(unsafe.Add(a, uint32(V)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(V))) = 0
		W = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < W {
		} else {
			X = W + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = X
			if X != 0 {
			} else {
				Fn2144(m, k)
				a = m.M
			}
		}
	}
	Y = l0 + 64
	l = *(*int32)(unsafe.Add(a, uint32(Y)))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(Y))) = 0
		Z = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < Z {
		} else {
			aa = Z + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = aa
			if aa != 0 {
			} else {
				Fn2144(m, l)
				a = m.M
			}
		}
	}
	ab = l0 + 16
	n = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = 20275416
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
	} else {
		ae = ad + -1
		*(*int32)(unsafe.Add(a, uint32(n))) = ae
		if ae != 0 {
		} else {
			Fn2144(m, n)
			a = m.M
		}
	}
	af = l0 + 20
	o = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ac
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
	} else {
		ah = ag + -1
		*(*int32)(unsafe.Add(a, uint32(o))) = ah
		if ah != 0 {
		} else {
			Fn2144(m, o)
			a = m.M
		}
	}
	return 0
}
func Fn1569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, x, g, h, ag, ah, y, z, n, A, B, ai, aj, C, D int32
	var d, E, ak, e, al, F, G, H, I, o, J, am, K, an, L, i int32
	var j, ao, ap, N, b, aq, O, P, Q, R, p, S, ar, T, as, U int32
	var V, W, at, X, f, Y, au, Z, aa, ab, k, l, q, ac, r, ad int32
	var ae, s, t, u, af, v int32
	w = 0
	c = l2 - l1
	if w < c {
		goto e
	}
	x = 0
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	if h == x {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6]))) = ah + -1
	Fn2197(m, h)
	a = m.M
	e = h
g:
	al = 0
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(F+3836)))
	H = G + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	o = e + -8
	*(*int32)(unsafe.Add(a, uint32(I))) = o
	J = e + -4
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I | am&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = al
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 0
	K = F + 3824
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = an + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	*(*int32)(unsafe.Add(a, uint32(H))) = o
	return e
a:
	return v
e:
	L = 0
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	if j == L {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6]))) = ap + -1
	Fn2197(m, j)
	a = m.M
	b = j
i:
	aq = 0
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = *(*int32)(unsafe.Add(a, uint32(O+3836)))
	Q = P + 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	p = b + -8
	*(*int32)(unsafe.Add(a, uint32(R))) = p
	S = b + -4
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R | ar&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aq
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	T = O + 3824
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = as + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	*(*int32)(unsafe.Add(a, uint32(Q))) = p
	if 536870911 < uint32(c) {
		goto j
	}
	U = Fn2362(m, c<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = U
	if U != 0 {
		goto k
	}
j:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
b:
	at = Fn4137(m)
	a = m.M
	f = at
l:
	if f == 0 {
		v = w
		goto a
	}
	Y = 12
	au = *(*int32)(unsafe.Add(a, uint32(l0+Y)))
	Z = au + l1<<2
	aa = *(*int32)(unsafe.Add(a, uint32(f+Y)))
	if l2 == l1+1 {
		t = 0
		goto m
	}
	ab = 0
	k = aa
	l = Z
n:
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
o:
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	r = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
p:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = r
	ae = 8
	s = ab + 2
	if c&2147483646 != s {
		ab = s
		k = k + ae
		l = l + ae
		goto n
	}
	if c&1 == 0 {
		goto q
	}
	t = s
m:
	u = *(*int32)(unsafe.Add(a, uint32(Z+t<<2)))
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = af + 1
r:
	*(*int32)(unsafe.Add(a, uint32(aa+t<<2))) = u
q:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = c
	v = f
	goto a
f:
	y = 20187664
	z = 0
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	if n&4 == z {
		D = A
		goto s
	}
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	ai = *(*int32)(unsafe.Add(a, uint32(B+16)))
	aj = *(*int32)(unsafe.Add(a, uint32(B+12)))
	C = ai + aj
	D = A + C<<2 + (C+3)&-4 + 4
s:
	d = Fn4221(m, D, (int32(uint32(n)>>14)&1+base.B2i32(n&24 != z))<<3)
	a = m.M
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = y
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = E + 1
t:
	Fn2197(m, d)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if ak&4 == 0 {
		goto c
	}
	Fn1893(m, d, y)
	a = m.M
c:
	if d == 0 {
		v = x
		goto a
	}
	e = d
	goto g
d:
	f = X
	goto l
h:
	N = Fn4220(m, 20187664)
	a = m.M
	if N == 0 {
		X = L
		goto d
	}
	b = N
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
	X = b
	goto d
}
func Fn1664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aG = 16952077
i:
	a5 = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, a5, aG)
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
	aG = 16789587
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
func Fn1706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aE, h, L, o, p, z, i, c, N, A, O, aF, P, aG, Q, R int32
	var S, q, aH, T, aI, aJ, aK, U, aL, V, W, X, Y, aM, aN, aO int32
	var aP, r, s, aQ, aR, Z, l, aS, aa, B, j, ab, ac, C, ad, ae int32
	var af, t, ag, ah, aT, ai, d, aU, aj, D, aV, aW, aX, u, v, aY int32
	var aZ, n, a0, ak, w, E, al, am, F, x, G, k, an, ao, b, a1 int32
	var a2, a3, ap, H, I, aq, a4, ar, as, a5, a6, at, au, J, av, aw int32
	var a7, a8, a9, f, ax, ay, ba, y, e int32
	var bb, az, bc, aA, g, aB, aC, K, aD int64
	_, _, _ = aO, aS, a0
	aE = m.G0
	h = aE - 16
	m.G0 = h
	L = 8
	o = l1 + L
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	z = l0 + L
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	c = int32(uint32(i) >> 3)
	if c != 1 {
		goto g
	}
	if p&-8 != 8 {
		goto g
	}
	N = 12
	A = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	if (p^i)&3 != 0 {
		goto q
	}
	aF = base.I32_rem_s(O, A)
	Q = aF
r:
	R = Fn1648(m, Q*(1-p&3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = R
	if R != 0 {
		goto s
	}
	S = -1
t:
	e = S
a:
	m.G0 = h + 16
	return e
g:
	q = int32(uint32(p) >> 3)
	if q != 0 {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4116(m, aH, 16875756)
	a = m.M
	e = -1
	goto a
q:
	P = -1
	aG = base.I32_rem_s(O+P, A)
	Q = A + (aG ^ P)
	goto r
s:
	S = 0
	goto t
u:
	if uint32(c) < uint32(q) {
		goto v
	}
	if c != q {
		goto h
	}
	T = c << 2
	aI = *(*int32)(unsafe.Add(a, uint32(z+T)))
	aJ = *(*int32)(unsafe.Add(a, uint32(o+T)))
	if uint32(aJ) <= uint32(aI) {
		goto h
	}
v:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aK != 20189268 {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < U {
		b = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = U + 1
	b = l0
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch a1 & 3 {
	case 0:
		goto x
	default:
		y = b
	case 2:
		goto y
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	e = 0
	goto a
h:
	if q != 1 {
		goto z
	}
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(l1+12))))
	C = c<<2 + l0 + 8
	ad = c + 1
	az = 0
A:
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	aA = base.I64_rem_u_s(az<<30|bc, bb)
	ae = ad + -1
	if 1 < uint32(ae) {
		C = C + -4
		ad = ae
		az = aA
		goto A
	}
	af = Fn1648(m, base.I32_wrap_i64(aA))
	a = m.M
	if af != 0 {
		d = af
		goto i
	}
	e = -1
	goto a
w:
	if 15 < uint32(i) {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	V = i & 3
	W = aL * (1 - V)
	if uint32(W+-1025) < 4294966266 {
		Y = V
		goto j
	}
	X = W<<4 + 20252432
	if X != 0 {
		b = X
		goto b
	}
	e = -1
	goto a
j:
	if c < 536870909 {
		goto C
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, aN, 16870112)
	a = m.M
	j = aM
k:
	if j != 0 {
		goto D
	}
	e = -1
	goto a
B:
	Y = i & 3
	goto j
D:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = Y | i&-8
	ab = c << 2
	if ab == 0 {
		goto E
	}
	ac = 12
	base.MemoryCopy(m, j+ac, l0+ac, ab)
E:
	b = j
	goto b
C:
	aO = base.B2i32(1 < uint32(c))
	if 1 < uint32(c) {
		goto l
	}
	aP = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[13])))
	if s == aP {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[13]))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15]))) = aR + -1
	Fn2197(m, s)
	a = m.M
	B = s
F:
	*(*int32)(unsafe.Add(a, uint32(B+8))) = c<<3 | base.B2i32(c == 0)
	j = B
	goto k
l:
	if 1 < uint32(c) {
		goto G
	}
	Z = 1
H:
	l = Fn2372(m, Z<<2+12)
	a = m.M
	if l == 0 {
		aS = Fn4137(m)
		a = m.M
		j = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 20189268
	aa = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < aa {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = aa + 1
I:
	Fn2197(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 1
	B = l
	goto F
G:
	Z = c
	goto H
i:
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if aU&3 != 2 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	D = aj & 3
	if D == 1 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if aV != 1 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 2 - D | aj&-8
m:
	b = d
	goto b
z:
	t = Fn1707(m, l0, l1, h+12)
	a = m.M
	if t == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		goto f
	}
	Fn2144(m, t)
	a = m.M
f:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = Fn1662(m, aT)
	a = m.M
	if ai != 0 {
		d = ai
		goto i
	}
	e = -1
	goto a
J:
	aW = *(*int32)(unsafe.Add(a, uint32(d+12)))
	g = 0 - base.I64_extend_i32_s(aW*(1-D))
	if 1029 < uint64(g+5) {
		goto K
	}
	k = base.I32_wrap_i64(g)<<4 + 20252432
d:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto n
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto n
	}
	Fn2144(m, d)
	a = m.M
n:
	if k != 0 {
		b = k
		goto b
	}
	e = -1
	goto a
K:
	if uint64(g+-1073741824) < 18446744071562067969 {
		goto L
	}
	aX = 0
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13])))
	if v == aX {
		goto M
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13]))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15]))) = aZ + -1
	Fn2197(m, v)
	a = m.M
	w = v
N:
	E = base.I32_wrap_i64(g)
	al = E >> 31
	*(*int32)(unsafe.Add(a, uint32(w+12))) = E ^ al - al
	am = 8
	*(*int32)(unsafe.Add(a, uint32(w+am))) = int32(uint32(E)>>30)&2 | am
	k = w
	goto d
L:
	aB = g >> 63
	aC = g ^ aB - aB
	if uint64(aC) < 1152921504606846976 {
		goto O
	}
	F = 3
P:
	x = Fn1646(m, F)
	a = m.M
	if x != 0 {
		goto Q
	}
	k = 0
	goto d
M:
	n = Fn2372(m, 16)
	a = m.M
	if n == 0 {
		a0 = Fn4137(m)
		a = m.M
		k = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20189268
	ak = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = ak + 1
R:
	Fn2197(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 1
	w = n
	goto N
Q:
	*(*int32)(unsafe.Add(a, uint32(x+8))) = F<<3 | base.I32_wrap_i64(int64(uint64(g)>>62))&2
	G = x + 12
	K = aC
S:
	*(*int32)(unsafe.Add(a, uint32(G))) = base.I32_wrap_i64(K) & 1073741823
	aD = int64(uint64(K) >> 30)
	if aD != 0 {
		G = G + 4
		K = aD
		goto S
	}
	k = x
	goto d
O:
	F = 2
	goto P
o:
	ap = 8
	H = *(*int32)(unsafe.Add(a, uint32(l1+ap)))
	I = *(*int32)(unsafe.Add(a, uint32(b+ap)))
	if 15 < uint32(H|I) {
		goto T
	}
	aq = 12
	a4 = *(*int32)(unsafe.Add(a, uint32(l1+aq)))
	ar = 1
	as = 3
	a5 = *(*int32)(unsafe.Add(a, uint32(b+aq)))
	a6 = Fn1690(m, base.I64_extend_i32_s(a4*(ar-H&as))+base.I64_extend_i32_s(a5*(ar-I&as)))
	a = m.M
	f = a6
c:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	if ay != 0 {
		goto p
	}
	Fn2144(m, b)
	a = m.M
p:
	if f != 0 {
		goto U
	}
	e = -1
	goto a
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a3&3 != 2 {
		y = b
		goto e
	}
	goto o
y:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if a2&3 == 0 {
		goto o
	}
	y = b
	goto e
T:
	at = 3
	au = H & at
	if I&at != 2 {
		goto V
	}
	if au != 2 {
		goto W
	}
	J = Fn1713(m, b, l1)
	a = m.M
	if J != 0 {
		goto X
	}
	f = 0
	goto c
V:
	if au != 2 {
		goto Y
	}
	a8 = Fn1712(m, b, l1)
	a = m.M
	f = a8
	goto c
W:
	a7 = Fn1712(m, l1, b)
	a = m.M
	f = a7
	goto c
X:
	av = J + 8
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 2 - aw&3 | aw&-8
	f = J
	goto c
Y:
	a9 = Fn1713(m, b, l1)
	a = m.M
	f = a9
	goto c
U:
	ba = *(*int32)(unsafe.Add(a, uint32(h)+12))
	y = ba
	goto e
}
func Fn2019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aQ = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, aQ, 16916619)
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
	c = Fn862(m, aJ, aK)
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
	d = Fn862(m, aN, aO)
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
	r = Fn2162(m, b, e, 2)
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
	Fn2144(m, b)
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
	X = Fn12583(m, W, x)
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
	ac = Fn12583(m, ab, z)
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
	Fn2144(m, c)
	a = m.M
	b = g
	goto b
e:
	Fn2144(m, R)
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
	Fn2144(m, d)
	a = m.M
	e = h
	goto c
}
func Fn2035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var as, at, au, av, D, E, aw, F, G, H, ax, I, q, h, J, r int32
	var s, t, i, K, j, k, L, f, ay, N, c, az, O, aA, aB, u int32
	var v, w, P, aC, Q, R, aD, S, aE, aF, T, aG, aH, aI, U, aJ int32
	var aK, d, aL, aM, g, aN, V, W, X, Y, Z, b, aa, ab, ac, l int32
	var x, ad, ae, aO, af, aP, ag, ah, y, z, ai, aQ, aj, ak, al, A int32
	var am, n, an, aR, ao, aS, ap, aT, o, aU, aV, e, p, B, aq, C int32
	var aW, ar, aX, aY int32
	_ = aM
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if as&1 != 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+8))))
	if au&1 == 0 {
		goto h
	}
g:
	av = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, av, 16798968)
	a = m.M
	return -1
h:
	D = 24
	E = *(*int32)(unsafe.Add(a, uint32(l1+D)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	F = 64
	G = E + base.B2i32(aw == F)
	H = *(*int32)(unsafe.Add(a, uint32(l2+D)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = H + base.B2i32(ax == F)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if h == 0 {
		j = q
		k = h
		goto c
	}
	if h != q&255 {
		j = q
		k = h
		goto c
	}
	J = 1
	r = G + J
	s = I + J
i:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if i == 0 {
		j = t
		k = i
		goto c
	}
	K = 1
	if i == t&255 {
		r = r + K
		s = s + K
		goto i
	}
	j = t
	k = i
c:
	if k-j&255 != 0 {
		goto a
	}
	L = 12
	f = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	ay = *(*int32)(unsafe.Add(a, uint32(l2+L)))
	if f != ay {
		goto a
	}
	N = 20
	c = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	az = *(*int32)(unsafe.Add(a, uint32(l2+N)))
	if c != az {
		goto a
	}
	if c < 1 {
		goto f
	}
	O = 28
	aA = *(*int32)(unsafe.Add(a, uint32(l2+O)))
	aB = *(*int32)(unsafe.Add(a, uint32(l1+O)))
	u = aA
	v = c + -1
	w = aB
j:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if P != aC {
		goto a
	}
	if P == 0 {
		goto f
	}
	Q = 4
	if v != 0 {
		u = u + Q
		v = v + -1
		w = w + Q
		goto j
	}
f:
	R = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if R == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(R+c<<2+-4)))
	if -1 < aD {
		goto d
	}
k:
	S = *(*int32)(unsafe.Add(a, uint32(l2+36)))
	if S == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(S+c<<2+-4)))
	if -1 < aE {
		goto d
	}
l:
	aF = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	T = c << 2
	aG = *(*int32)(unsafe.Add(a, uint32(aF+T+-4)))
	if aG != f {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+T+-4)))
	if aI == f {
		goto m
	}
d:
	U = l1 + 28
	aJ = *(*int32)(unsafe.Add(a, uint32(U)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	d = Fn2362(m, f*aK)
	a = m.M
	if d != 0 {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = Fn1132(m, aL)
	a = m.M
	return -1
a:
	aY = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, aY, 16842809)
	a = m.M
	return -1
e:
	return 0
b:
	Fn2365(m, d)
	a = m.M
	goto e
o:
	B = d
	aq = 0
	C = aa
p:
	if b == 0 {
		goto q
	}
	base.MemoryCopy(m, C, B, b)
q:
	aW = *(*int32)(unsafe.Add(a, uint32(Z)))
	ar = aq + 1
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if ar < aX {
		B = B + b
		aq = ar
		C = C + aW
		goto p
	}
	goto b
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	e = aV * f
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(o+e) < uint32(p) {
		goto r
	}
	if uint32(o) <= uint32(p+e) {
		goto s
	}
r:
	if e == 0 {
		goto e
	}
	base.MemoryCopy(m, o, p, e)
	return 0
n:
	g = *(*int32)(unsafe.Add(a, uint32(U)))
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if aN < 1 {
		goto b
	}
	V = 32
	W = *(*int32)(unsafe.Add(a, uint32(l2+V)))
	X = 36
	Y = *(*int32)(unsafe.Add(a, uint32(l1+X)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1+V)))
	b = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = *(*int32)(unsafe.Add(a, uint32(l2+X)))
	if ac == 0 {
		goto t
	}
	l = ab
	x = d
	ad = 0
u:
	ae = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ae < 0 {
		af = l
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	af = aO + ae
v:
	if b == 0 {
		goto w
	}
	base.MemoryCopy(m, x, af, b)
w:
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	ag = ad + 1
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if ag < ah {
		l = l + aP
		x = x + b
		ad = ag
		goto u
	}
	al = ah
x:
	if al < 1 {
		goto b
	}
	if Y == 0 {
		goto o
	}
	A = d
	am = 0
	n = aa
y:
	an = *(*int32)(unsafe.Add(a, uint32(Y)))
	if an < 0 {
		ao = n
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = aR + an
z:
	if b == 0 {
		goto A
	}
	base.MemoryCopy(m, ao, A, b)
A:
	aS = *(*int32)(unsafe.Add(a, uint32(Z)))
	ap = am + 1
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap < aT {
		A = A + b
		am = ap
		n = n + aS
		goto y
	}
	goto b
t:
	y = ab
	z = d
	ai = 0
B:
	if b == 0 {
		goto C
	}
	base.MemoryCopy(m, z, y, b)
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(W)))
	aj = ai + 1
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if aj < ak {
		y = y + aQ
		z = z + b
		ai = aj
		goto B
	}
	al = ak
	goto x
s:
	if e == 0 {
		goto e
	}
	base.MemoryCopy(m, o, p, e)
	return 0
}
func Fn2180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a8 = *(*int32)(unsafe.Add(a, _consts[22]))
	a9 = Fn4103(m, a8, 17044123, c)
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
	bb = *(*int32)(unsafe.Add(a, _consts[3]))
	bc = *(*int32)(unsafe.Add(a, uint32(b+180)))
	V = bc + -1
	D = bb + V*28
	W = D + 91548
	if 10 < uint32(V) {
		goto B
	}
	X = D + 97240
C:
	bd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[18])))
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
	Fn2199(m, b)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bg
H:
	if ac&4096 != 0 {
		E = aa
		goto m
	}
	ad = 1
	bh = Fn2667(m, b, ad, ad)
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
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(b+192)))
	j = ag + (i^int32(uint32(l1)>>3))&4095*12
	bi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	if bi != i {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	if bj != l1 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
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
	Fn2144(m, C)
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
	Fn2144(m, b)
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
	Fn2144(m, l1)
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
	if bl != 20225472 {
		k = i
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < bm {
		k = i
		goto d
	}
	bn = Fn2617(m, ag, b)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b+192)))
	k = bo
d:
	bp = Fn2632(m, b, l1, u)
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
	if bq != 20225472 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < br {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20]))) = bs & -2
	G = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai + 1
M:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19]))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21]))) = l1
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ak
	if ak != 0 {
		goto b
	}
	Fn2144(m, G)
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
	l = Fn1899(m, l0, l0)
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
	ci = *(*int32)(unsafe.Add(a, _consts[23]))
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*int32)(unsafe.Add(a, uint32(cj+88)))
	if aW == aV {
		aX = aV
		goto R
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	aX = ck
R:
	cl = Fn4118(m, aX, ci)
	a = m.M
	if cl == 0 {
		h = g
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l1
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[24]))
	cp = Fn4103(m, co, 17049664, c+48)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, _consts[24]))
	cr = Fn4122(m, cq)
	a = m.M
	if cr == cn {
		goto f
	}
	cs = 0
	f = Fn4125(m)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, _consts[24]))
	cu = Fn4118(m, f, ct)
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
	cx = Fn2171(m, f, 20294932, l1)
	a = m.M
	if cx != 0 {
		goto S
	}
	cy = Fn2171(m, f, 20295528, l0)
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
	Fn2144(m, f)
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
	if b8 != 20225472 {
		goto W
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if aH != -1 {
		aQ = aH
		goto u
	}
W:
	aI = Fn2165(m, l1)
	a = m.M
	if aI != -1 {
		aQ = aI
		goto u
	}
	n = Fn4125(m)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aJ = *(*int32)(unsafe.Add(a, _consts[22]))
	if b9 == aJ {
		goto X
	}
	Fn4105(m, n)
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
	Fn2144(m, l3)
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
	bL = *(*int32)(unsafe.Add(a, _consts[24]))
	if bJ == 231 {
		goto ac
	}
	as = 17049664
ad:
	bM = Fn4103(m, bL, as, c+16)
	a = m.M
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[24]))
	bP = Fn4122(m, bO)
	a = m.M
	if bP == bN {
		goto i
	}
	bQ = 0
	d = Fn4125(m)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, _consts[24]))
	bS = Fn4118(m, d, bR)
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
	bV = Fn2171(m, d, 20294932, l1)
	a = m.M
	if bV != 0 {
		goto ae
	}
	bW = Fn2171(m, d, 20295528, l0)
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
	Fn2144(m, d)
	a = m.M
af:
	h = -1
	goto a
l:
	x = J
	goto k
t:
	bG = Fn1900(m, l0, H, l1, l2)
	a = m.M
	J = bG
	goto l
P:
	bE = *(*int32)(unsafe.Add(a, uint32(I+28)))
	if bE == H {
		goto t
	}
	bF = Fn1897(m, I, l1, l2)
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
	bC = Fn1900(m, l0, an, l1, l2)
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
	Fn2144(m, l)
	a = m.M
	x = w
	goto k
ag:
	bD = Fn1897(m, l, l1, l2)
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
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[25])))
	if A == b1 {
		goto ak
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[25]))) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[26]))) = b3 + -1
	Fn2197(m, A)
	a = m.M
	e = A
al:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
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
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = az
	aF = aA + 3824
	b5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = aB
	*(*int32)(unsafe.Add(a, uint32(aC))) = O
	P = e
w:
	b6 = Fn1897(m, P, l1, l2)
	a = m.M
	Q = b6
x:
	g = Q
	goto e
ab:
	bX = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	bY = *(*int32)(unsafe.Add(a, _consts[24]))
	bZ = Fn4103(m, bY, 16783566, c+32)
	a = m.M
	h = -1
	goto a
ac:
	as = 16841899
	goto ad
i:
	goto af
j:
	Fn4105(m, d)
	a = m.M
	goto i
aj:
	N = Fn1901(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		P = N
		goto w
	}
	Q = -1
	goto x
ak:
	ay = Fn4220(m, 20190240)
	a = m.M
	if ay != 0 {
		e = ay
		goto al
	}
	Fn1777(m, 20193444)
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
	if S == 20193232 {
		goto an
	}
	cf = Fn2627(m, S, 20193232)
	a = m.M
	if cf == 0 {
		goto ao
	}
an:
	cg = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, cg, 16792923)
	a = m.M
	T = -1
y:
	B = T
	goto Y
u:
	cd = Fn1813(m, l3, l1, aQ)
	a = m.M
	r = cd
	goto h
X:
	aK = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if aK != 20193232 {
		goto ap
	}
	aM = 17036955
	aN = aJ
aq:
	*(*int32)(unsafe.Add(a, uint32(q))) = l1
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n
	cc = Fn4103(m, aN, aM, q)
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
	Fn2144(m, n)
	a = m.M
	r = R
	goto h
ap:
	ca = Fn2627(m, aK, 20193232)
	a = m.M
	if ca != 0 {
		goto ar
	}
	aL = 17036996
as:
	cb = *(*int32)(unsafe.Add(a, _consts[22]))
	aM = aL
	aN = cb
	goto aq
ar:
	aL = 17036955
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
	ch = Fn1792(m, l3, l1, l2)
	a = m.M
	T = ch
	goto y
ao:
	Fn4147(m, 16960634, 2799)
	a = m.M
	T = -1
	goto y
f:
	goto T
g:
	Fn4105(m, f)
	a = m.M
	goto f
}
func Fn2437(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, e, v, j, l, b, ao, ap, w, aq, ar, f, g, x, k, y int32
	var as, z, A, n, B, s, C, D, at, o, E, h, F, au, G, av int32
	var H, aw, I, ax, J, ay, K, az, L, aA, N, aB, O, aC, P, Q int32
	var R, S, aD, c, T, U, p, t, u, V, W, aE, q, X, i, Y int32
	var aF, Z, aG, aa, aH, ab, aI, ac, aJ, ad, aK, ae, aL, af, aM, ag int32
	var aN, ah, ai, aj, ak, aO, d, al, am, r int32
	var aP, aQ, aR, aS, aT, aU, aV, aW int64
	_ = ar
	an = m.G0
	e = an - 64
	m.G0 = e
	v = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	j = 8
g:
	if uint32(j) <= uint32(l1) {
		j = j << 1
		goto g
	}
	l = l0 + 32
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if j != 8 {
		goto h
	}
	if b != l {
		f = l
		g = b
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ao == ap {
		r = 0
		goto d
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aW
	f = l
	g = e
e:
	x = j << 3
	if x == 0 {
		goto i
	}
	base.MemoryFill(m, f, int32(0), x)
i:
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = k
	y = l0 + 8
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if as != z {
		goto j
	}
	A = g + v<<3
	if uint32(A) < uint32(g) {
		goto c
	}
	n = g
k:
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if B == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(n+4)))
	C = s & k
	D = f + C<<3
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	if at == 0 {
		c = D
		goto a
	}
	o = C
	E = s
m:
	if uint32(k) < uint32(o+9) {
		goto n
	}
	h = f + o<<3
	F = h + 8
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if au == 0 {
		c = F
		goto a
	}
	G = h + 16
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	if av == 0 {
		c = G
		goto a
	}
	H = h + 24
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	if aw == 0 {
		c = H
		goto a
	}
	I = h + 32
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if ax == 0 {
		c = I
		goto a
	}
	J = h + 40
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if ay == 0 {
		c = J
		goto a
	}
	K = h + 48
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if az == 0 {
		c = K
		goto a
	}
	L = h + 56
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	if aA == 0 {
		c = L
		goto a
	}
	N = h + 64
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	if aB == 0 {
		c = N
		goto a
	}
	O = h + 72
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	if aC == 0 {
		c = O
		goto a
	}
n:
	P = 5
	Q = int32(uint32(E) >> (uint(P) % 32))
	R = (o*P + Q + 1) & k
	S = f + R<<3
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	if aD != 0 {
		o = R
		E = Q
		goto m
	}
	c = S
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	*(*int32)(unsafe.Add(a, uint32(c+4))) = s
l:
	T = n + 8
	if uint32(T) <= uint32(A) {
		n = T
		goto k
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = f
	am = 0
	if b == l {
		r = am
		goto d
	}
	Fn2365(m, g)
	a = m.M
	r = am
d:
	m.G0 = e + 64
	return r
h:
	if 268435455 < uint32(j) {
		goto o
	}
	w = Fn2362(m, j<<3)
	a = m.M
	if w != 0 {
		f = w
		g = b
		goto e
	}
o:
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = Fn1132(m, aq)
	a = m.M
	r = -1
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	U = g + v<<3
	if uint32(U) < uint32(g) {
		goto c
	}
	p = g
p:
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	if t == 0 {
		goto f
	}
	if t == 20214372 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(p+4)))
	V = u & k
	W = f + V<<3
	aE = *(*int32)(unsafe.Add(a, uint32(W)))
	if aE == 0 {
		d = W
		goto b
	}
	q = V
	X = u
q:
	if uint32(k) < uint32(q+9) {
		goto r
	}
	i = f + q<<3
	Y = i + 8
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aF == 0 {
		d = Y
		goto b
	}
	Z = i + 16
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aG == 0 {
		d = Z
		goto b
	}
	aa = i + 24
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aH == 0 {
		d = aa
		goto b
	}
	ab = i + 32
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aI == 0 {
		d = ab
		goto b
	}
	ac = i + 40
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aJ == 0 {
		d = ac
		goto b
	}
	ad = i + 48
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aK == 0 {
		d = ad
		goto b
	}
	ae = i + 56
	aL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aL == 0 {
		d = ae
		goto b
	}
	af = i + 64
	aM = *(*int32)(unsafe.Add(a, uint32(af)))
	if aM == 0 {
		d = af
		goto b
	}
	ag = i + 72
	aN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aN == 0 {
		d = ag
		goto b
	}
r:
	ah = 5
	ai = int32(uint32(X) >> (uint(ah) % 32))
	aj = (q*ah + ai + 1) & k
	ak = f + aj<<3
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aO != 0 {
		q = aj
		X = ai
		goto q
	}
	d = ak
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(d+4))) = u
f:
	al = p + 8
	if uint32(al) <= uint32(U) {
		p = al
		goto p
	}
	goto c
	goto c
}
func Fn2458(m *base.Module, l0 int32, l1 int32) int32 {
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
	if l0 == 20214160 {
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
	v = Fn2372(m, u+P)
	a = m.M
	if v != 0 {
		goto j
	}
	a0 = Fn4137(m)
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
	if w == 20213584 {
		goto b
	}
	if w == 20214160 {
		goto b
	}
	a4 = Fn2627(m, w, 20213584)
	a = m.M
	if a4 != 0 {
		goto b
	}
	V = l1 + 4
	a5 = *(*int32)(unsafe.Add(a, uint32(V)))
	a6 = Fn2627(m, a5, 20214160)
	a = m.M
	if a6 == 0 {
		goto l
	}
b:
	a7 = Fn2476(m, b, l1)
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
	Fn2144(m, b)
	a = m.M
	return 0
a:
	return e
h:
	if l1 != 0 {
		goto m
	}
	o = 0
	ag = 20214160
	y = *(*int32)(unsafe.Add(a, _consts[27]))
	ah = 1
	ai = int32(uint32(y)>>14)&ah + base.B2i32(y&24 != o)
	aj = 3
	ak = ai << (uint(aj) % 32)
	bd = *(*int32)(unsafe.Add(a, _consts[28]))
	be = *(*int32)(unsafe.Add(a, _consts[29]))
	al = (bd + be*ah + aj) & -4
	if y&4 == o {
		z = al
		goto n
	}
	am = *(*int32)(unsafe.Add(a, _consts[30]))
	bf = *(*int32)(unsafe.Add(a, uint32(am+16)))
	bg = *(*int32)(unsafe.Add(a, uint32(am+12)))
	an = bf + bg
	z = al + an<<2 + (an+3)&-4 + 4
n:
	A = Fn2372(m, z+ak)
	a = m.M
	if A != 0 {
		goto o
	}
	bh = Fn4137(m)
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
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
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
	if bD != 20214160 {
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
	if j != 20214372 {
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
	bL = *(*int32)(unsafe.Add(a, _consts[3]))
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
	Fn4218(m, g)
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
	Fn2197(m, g)
	a = m.M
A:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if a3&4 == 0 {
		goto B
	}
	Fn1893(m, g, l0)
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
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = k
	goto A
g:
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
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
	if W == 20190240 {
		a8 = Fn2477(m, b, l1)
		a = m.M
		n = a8
		goto c
	}
	if W == 20193232 {
		a9 = Fn2477(m, b, l1)
		a = m.M
		n = a9
		goto c
	}
	ba = Fn2478(m, b, l1)
	a = m.M
	n = ba
	goto c
m:
	bl = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bl == 20214160 {
		goto D
	}
	q = 0
	ap = 20214160
	B = *(*int32)(unsafe.Add(a, _consts[27]))
	aq = 1
	ar = int32(uint32(B)>>14)&aq + base.B2i32(B&24 != q)
	as = 3
	at = ar << (uint(as) % 32)
	bm = *(*int32)(unsafe.Add(a, _consts[28]))
	bn = *(*int32)(unsafe.Add(a, _consts[29]))
	au = (bm + bn*aq + as) & -4
	if B&4 == q {
		C = au
		goto E
	}
	av = *(*int32)(unsafe.Add(a, _consts[30]))
	bo = *(*int32)(unsafe.Add(a, uint32(av+16)))
	bp = *(*int32)(unsafe.Add(a, uint32(av+12)))
	aw = bo + bp
	C = au + aw<<2 + (aw+3)&-4 + 4
E:
	D = Fn2372(m, C+at)
	a = m.M
	if D != 0 {
		goto F
	}
	bq = Fn4137(m)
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
	if F == 20213584 {
		goto e
	}
	if F == 20214160 {
		goto e
	}
	bu = Fn2627(m, F, 20213584)
	a = m.M
	if bu != 0 {
		goto e
	}
	ay = l1 + 4
	bv = *(*int32)(unsafe.Add(a, uint32(ay)))
	bw = Fn2627(m, bv, 20214160)
	a = m.M
	if bw == 0 {
		goto H
	}
e:
	bx = Fn2476(m, c, l1)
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
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if bi&64 == 0 {
		goto K
	}
	Fn4218(m, h)
	a = m.M
K:
	ao = z + -8
	if ao == 0 {
		goto L
	}
	base.MemoryFill(m, h+8, int32(0), ao)
L:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = ag
	p = *(*int32)(unsafe.Add(a, _consts[32]))
	bj = *(*int32)(unsafe.Add(a, _consts[29]))
	if bj != 0 {
		goto M
	}
	if 1073741823 < p {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = p + 1
N:
	Fn2197(m, h)
	a = m.M
O:
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if bk&4 == 0 {
		goto P
	}
	Fn1893(m, h, ag)
	a = m.M
P:
	f = h
	goto p
M:
	if 1073741823 < p {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = p + 1
Q:
	Fn2197(m, h)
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
	br = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if br&64 == 0 {
		goto T
	}
	Fn4218(m, i)
	a = m.M
T:
	ax = C + -8
	if ax == 0 {
		goto U
	}
	base.MemoryFill(m, i+8, int32(0), ax)
U:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = ap
	r = *(*int32)(unsafe.Add(a, _consts[32]))
	bs = *(*int32)(unsafe.Add(a, _consts[29]))
	if bs != 0 {
		goto V
	}
	if 1073741823 < r {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = r + 1
W:
	Fn2197(m, i)
	a = m.M
X:
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if bt&4 == 0 {
		goto Y
	}
	Fn1893(m, i, ap)
	a = m.M
Y:
	c = i
	goto G
V:
	if 1073741823 < r {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = r + 1
Z:
	Fn2197(m, i)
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
	Fn2144(m, c)
	a = m.M
	return 0
H:
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az == 20190240 {
		by = Fn2477(m, c, l1)
		a = m.M
		s = by
		goto f
	}
	if az == 20193232 {
		bz = Fn2477(m, c, l1)
		a = m.M
		s = bz
		goto f
	}
	bA = Fn2478(m, c, l1)
	a = m.M
	s = bA
	goto f
R:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC + 1
	return l1
u:
	bF = Fn4217(m, j)
	a = m.M
	if bF == 0 {
		goto aa
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bG != 20216096 {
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
func Fn2552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bi, c, bj, r, ad, bk, bl, bm, bn, bo, s, E, j, bp, bq, h int32
	var br, bs, bt, ae, F, af, ag, bu, ah, bv, bw, t, G, bx, i, H int32
	var by, bz, bA, ai, aj, u, k, bB, ak, al, bC, am, bD, an, ao, bE int32
	var ap, aq, ar, bF, bG, d, as, bH, at, bI, au, bJ, bK, bL, bM, bN int32
	var bO, bP, v, bQ, av, aw, ax, ay, bR, I, J, az, bS, w, aA, aB int32
	var bT, aC, x, bU, bV, bW, bX, bY, o, bZ, e, b0, aD, b1, b2, b3 int32
	var b4, b5, K, y, b6, aE, b7, b8, b9, ca, cb, L, aF, p, aG, b int32
	var aH, N, O, aI, P, cc, cd, ce, Q, q, R, aJ, aK, z, aL, aM int32
	var A, aN, S, aO, aP, cf, cg, f, T, ch, ci, U, V, aQ, aR, l int32
	var aS, cj, aT, aU, aV, aW, B, ck, W, X, aX, cl, aY, cm, g, cn int32
	var co, aZ, a0, a1, a2, a3, C, D, a4, Y, a5, Z, a6, a7, aa, a8 int32
	var a9, ba, ab, bb, bc, bd, be, bf, ac, bg, cp, bh, cq, n int32
	_, _, _, _, _, _, _, _ = bo, bE, bF, bM, bY, b5, cb, co
	bi = m.G0
	c = bi - 48
	m.G0 = c
	if l1 == 0 {
		goto s
	}
	bj = m.G0
	r = bj - 16
	m.G0 = r
	ad = 1
	if l1 == 0 {
		s = ad
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bk == 20216096 {
		goto t
	}
	Fn4147(m, 16961155, 2967)
	a = m.M
	s = 0
h:
	m.G0 = r + 16
	if s == 0 {
		goto b
	}
s:
	E = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = int32(uint32(bp+-16)>>2) + bq
	if h < E {
		n = E
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(j+84))))
	if br&2 == 0 {
		goto u
	}
	bs = *(*int32)(unsafe.Add(a, _consts[3]))
	bt = *(*int32)(unsafe.Add(a, uint32(j+180)))
	ae = bt + -1
	F = bs + ae*28
	af = F + 91548
	if 10 < uint32(ae) {
		goto v
	}
	ag = F + 97240
w:
	bu = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[18])))
	if bu == j {
		goto x
	}
	ah = ag
y:
	bv = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	t = bv
z:
	G = 20294892
	bx = m.G0
	i = bx - 16
	m.G0 = i
	H = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if H == 20193232 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(H+84)))
	if by&536870912 != 0 {
		goto i
	}
	bz = Fn2627(m, H, 20193232)
	a = m.M
	if bz != 0 {
		goto i
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	d = 0
d:
	m.G0 = i + 16
	if d != 0 {
		goto A
	}
	as = 0
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	at = *(*int32)(unsafe.Add(a, uint32(bH+88)))
	if at == as {
		au = as
		goto B
	}
	bI = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = bI
B:
	if au != 0 {
		n = E
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 20294892
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bJ
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[22]))
	bM = Fn4103(m, bL, 16858998, c)
	a = m.M
	n = bK
c:
	m.G0 = c + 48
	return n
e:
	bc = *(*int32)(unsafe.Add(a, _consts[3]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+3836)))
	be = bd + 4
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ac = b + -8
	*(*int32)(unsafe.Add(a, uint32(bf))) = ac
	bg = b + -4
	cp = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf | cp&3
	bh = bc + 3824
	cq = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = cq + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bd
	*(*int32)(unsafe.Add(a, uint32(be))) = ac
	n = b
	goto c
C:
	if h == 0 {
		goto e
	}
	if h == 1 {
		a8 = 0
		goto D
	}
	a3 = 20
	C = b + a3
	D = l0 + a3
	a4 = 0
E:
	Y = *(*int32)(unsafe.Add(a, uint32(D+-4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a5 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a5 + 1
F:
	*(*int32)(unsafe.Add(a, uint32(C+-4))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	a6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a6 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a6 + 1
G:
	*(*int32)(unsafe.Add(a, uint32(C))) = Z
	a7 = 8
	aa = a4 + 2
	if h&2147483646 != aa {
		C = C + a7
		D = D + a7
		a4 = aa
		goto E
	}
	if h&1 == 0 {
		goto e
	}
	a8 = aa
D:
	a9 = 16
	ba = a8 << 2
	ab = *(*int32)(unsafe.Add(a, uint32(l0+a9+ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bb {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bb + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b+a9+ba))) = ab
	goto e
b:
	n = 0
	goto c
t:
	bl = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bl == 0 {
		s = ad
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 16966711
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[22]))
	bo = Fn4103(m, bn, 16806393, r)
	a = m.M
	s = bm
	goto h
A:
	if d != 0 {
		goto I
	}
	Fn4147(m, 16960771, 714)
	a = m.M
m:
	aC = -1
J:
	x = aC
n:
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto K
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bV
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[22]))
	bY = Fn4103(m, bX, 17027239, c+32)
	a = m.M
	n = bW
	goto c
u:
	bw = *(*int32)(unsafe.Add(a, uint32(j+132)))
	t = bw
	goto z
v:
	ag = af
	goto w
x:
	ah = af
	goto y
i:
	bA = *(*int32)(unsafe.Add(a, _consts[33]))
	if bA != 20225472 {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, _consts[34]))
	if ai != -1 {
		ar = ai
		goto o
	}
L:
	aj = Fn2165(m, G)
	a = m.M
	if aj != -1 {
		ar = aj
		goto o
	}
	u = 0
	k = Fn4125(m)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ak = *(*int32)(unsafe.Add(a, _consts[22]))
	if bB == ak {
		goto M
	}
	Fn4105(m, k)
	a = m.M
	d = u
	goto d
o:
	bF = Fn1781(m, t, G, ar, i+12)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = bG
	goto d
M:
	al = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if al != 20193232 {
		goto N
	}
	an = 17036955
	ao = ak
O:
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	bE = Fn4103(m, ao, an, i)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		d = u
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		d = u
		goto d
	}
	Fn2144(m, k)
	a = m.M
	d = u
	goto d
N:
	bC = Fn2627(m, al, 20193232)
	a = m.M
	if bC != 0 {
		goto P
	}
	am = 17036996
Q:
	bD = *(*int32)(unsafe.Add(a, _consts[22]))
	an = am
	ao = bD
	goto O
P:
	am = 17036955
	goto Q
I:
	bN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN+87))))
	if bO&1 == 0 {
		bP = *(*int32)(unsafe.Add(a, _consts[22]))
		Fn4116(m, bP, 16951298)
		a = m.M
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(v)) {
		bQ = *(*int32)(unsafe.Add(a, uint32(d+12)))
		x = bQ * (1 - v&3)
		goto n
	}
	av = 3
	aw = int32(uint32(v) >> (uint(av) % 32))
	ax = v & av
	ay = aw<<2 + d
	bR = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	I = bR
	J = ay + 4
	az = aw + -1
R:
	if 3 < uint32(I) {
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	w = bS | I<<30
	aA = az + -1
	if 0 < aA {
		I = w
		J = J + -4
		az = aA
		goto R
	}
	if w < 0 {
		goto S
	}
	x = w * (1 - ax)
	goto n
j:
	bT = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, bT, 16803312)
	a = m.M
	goto m
S:
	if uint32(ax) < 2 {
		goto j
	}
	aB = -2147483648
	if w == aB {
		aC = aB
		goto J
	}
	goto j
K:
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bZ = m.G0
	e = bZ - 32
	m.G0 = e
	b0 = Fn2608(m, o)
	a = m.M
	aD = Fn1801(m, b0, 20294820)
	a = m.M
	if aD != 0 {
		goto T
	}
	b1 = Fn4117(m)
	a = m.M
	if b1 != 0 {
		b = 0
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 20294820
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b2
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[22]))
	b5 = Fn4103(m, b4, 16858998, e)
	a = m.M
	b = b3
a:
	m.G0 = e + 32
	if b == 0 {
		goto b
	}
	if l2 == 0 {
		goto C
	}
	if h == 0 {
		goto U
	}
	aH = 16
	N = 0
	O = b + aH
	aI = h
	P = l0 + aH
V:
	cc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+120)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+N)))
	Q = c + 44
	q = Fn3052(m, ce)
	a = m.M
	if q != 0 {
		goto W
	}
	if Q == 0 {
		z = -1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	aL = -1
X:
	if aL < 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aM != 0 {
		S = aM
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(P)))
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		S = A
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aN + 1
	S = A
p:
	*(*int32)(unsafe.Add(a, uint32(O))) = S
	aO = 4
	aP = aI + -1
	if aP != 0 {
		N = N + 20
		O = O + aO
		aI = aP
		P = P + aO
		goto V
	}
U:
	cf = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if cf < 1 {
		goto e
	}
	cg = m.G0
	f = cg - 16
	m.G0 = f
	if l2 == 0 {
		goto Y
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if T == 20193232 {
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(T+84)))
	if ch&536870912 != 0 {
		goto k
	}
	ci = Fn2627(m, T, 20193232)
	a = m.M
	if ci != 0 {
		goto k
	}
Y:
	Fn4147(m, 16960634, 3817)
	a = m.M
	g = 0
l:
	m.G0 = f + 16
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	cn = *(*int32)(unsafe.Add(a, _consts[22]))
	co = Fn4103(m, cn, 16983864, c+16)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto g
	}
	Fn2144(m, g)
	a = m.M
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	if a2 != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
	goto b
T:
	K = 0
	y = Fn1656(m, aD)
	a = m.M
	if y < K {
		b = K
		goto a
	}
	b6 = Fn2608(m, o)
	a = m.M
	aE = Fn1801(m, b6, 20294852)
	a = m.M
	if aE != 0 {
		goto Z
	}
	b7 = Fn4117(m)
	a = m.M
	if b7 != 0 {
		b = K
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 20294852
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b8
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[22]))
	cb = Fn4103(m, ca, 16858998, e+16)
	a = m.M
	b = b9
	goto a
Z:
	L = 0
	aF = Fn1656(m, aE)
	a = m.M
	if aF < L {
		b = L
		goto a
	}
	p = Fn4222(m, o, y)
	a = m.M
	if p == 0 {
		b = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p+8))) = aF
	*(*int32)(unsafe.Add(a, uint32(p+12))) = -1
	if y == 0 {
		goto q
	}
	aG = y << 2
	if aG == 0 {
		goto q
	}
	base.MemoryFill(m, p+16, int32(0), aG)
q:
	b = p
	goto a
f:
	aL = z
	goto X
W:
	R = Fn1822(m, l2, q, Q)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		z = R
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		z = R
		goto f
	}
	Fn2144(m, q)
	a = m.M
	z = R
	goto f
k:
	U = 0
	V = l2 + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(V)))
	aR = Fn1558(m, aQ)
	a = m.M
	if aR == U {
		g = U
		goto l
	}
	l = aR
	aS = aQ
aa:
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	if aS == cj {
		goto ab
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto r
	}
	Fn2144(m, l)
	a = m.M
r:
	aV = *(*int32)(unsafe.Add(a, uint32(V)))
	aW = Fn1558(m, aV)
	a = m.M
	if aW != 0 {
		l = aW
		aS = aV
		goto aa
	}
	g = U
	goto l
ab:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	ck = Fn1785(m, l2, f+12, f+8, B, B)
	a = m.M
	if ck == B {
		goto ac
	}
	W = 0
ad:
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aX {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aX + 1
ae:
	cl = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*int32)(unsafe.Add(a, uint32(cl+W))) = X
	aY = 0
	cm = Fn1785(m, l2, f+12, f+8, aY, aY)
	a = m.M
	if cm != 0 {
		W = W + 4
		goto ad
	}
ac:
	g = l
	goto l
}
func Fn2647(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn2676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, b, J, ao, ap, aq, ar, k, as, at, K, x, L, N, au, O int32
	var P, d, av, Q, aw, ax, R, y, ay, S, q, T, e, f, az, aA int32
	var l, U, z, aB, aC, aD, aE, aF, i, aG, aH, aI, aJ, A, V, W int32
	var X, Y, Z, B, aK, C, aL, aM, r, s, aa, g, h, aN, aO, n int32
	var ab, D, aP, aQ, aR, aS, aT, j, aU, aV, aW, aX, E, ac, ad, ae int32
	var af, t, aY, ag, u, ah, aZ, ai, a0, o, aj, F, a1, G, a2, a3 int32
	var H, I, a4, a5, a6, a7, ak, c, v, a8, al, w, a9, am, p int32
	_, _, _, _ = ar, aE, aS, a7
	an = m.G0
	b = an - 32
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if ao&16 != 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(J+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int32)(unsafe.Add(a, _consts[22]))
	ar = Fn4103(m, aq, 17044123, b)
	a = m.M
	p = 1
d:
	m.G0 = b + 32
	return p
r:
	k = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if k&2 == 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	at = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	K = at + -1
	x = as + K*28
	L = x + 91548
	if 10 < uint32(K) {
		goto t
	}
	N = x + 97240
u:
	au = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[18])))
	if au == l0 {
		goto v
	}
	O = N
w:
	P = O + 16
x:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k&4096 != 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if av != 0 {
		goto g
	}
	if k&512 != 0 {
		R = k
		goto y
	}
	Q = l0 + 84
	*(*int32)(unsafe.Add(a, uint32(Q))) = k | 256
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aw {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1342177280
z:
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = ax
y:
	if R&4096 != 0 {
		goto g
	}
	y = 1
	ay = Fn2667(m, l0, y, y)
	a = m.M
	if ay < 0 {
		p = y
		goto d
	}
g:
	S = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	q = b + 28
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	e = *(*int32)(unsafe.Add(a, uint32(d+192)))
	f = T + (e^int32(uint32(l1)>>3))&4095*12
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	if az != e {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	if aA != l1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	if l != 0 {
		goto A
	}
	z = 1
i:
	*(*int32)(unsafe.Add(a, uint32(q))) = z
j:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Z == 1 {
		r = Y
		goto k
	}
	B = Z & -2
	aK = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = *(*int32)(unsafe.Add(a, uint32(aK+136)))
	if C == 0 {
		r = Y
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+140)))
	if aM != 0 {
		goto B
	}
	r = C
k:
	s = b + 24
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	g = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	h = aa + (g^int32(uint32(l1)>>3))&4095*12
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	if aN != g {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	if aO != l1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	if n != 0 {
		goto C
	}
	D = 1
m:
	*(*int32)(unsafe.Add(a, uint32(s))) = D
n:
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if af == 1 {
		goto D
	}
	t = af & -2
	aY = *(*int32)(unsafe.Add(a, uint32(t+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(aY+136)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ah
	if u&ah != 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	ai = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto o
	}
	Fn2144(m, u)
	a = m.M
o:
	if ag == 0 {
		goto E
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if a0 != 20185492 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if o == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if aj < 1073741824 {
		goto F
	}
	c = o | 1
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if v&1 != 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	al = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto q
	}
	Fn2144(m, v)
	a = m.M
q:
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if w&1 != 0 {
		p = c
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	am = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	if am != 0 {
		p = c
		goto d
	}
	Fn2144(m, w)
	a = m.M
	p = c
	goto d
s:
	P = l0 + 132
	goto x
t:
	N = L
	goto u
v:
	O = L
	goto w
h:
	if e != 0 {
		i = e
		goto e
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(d+206))))
	if 999 < uint32(aB) {
		i = e
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aC != 20225472 {
		i = e
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < aD {
		i = e
		goto e
	}
	aE = Fn2617(m, T, d)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d+192)))
	i = aF
e:
	aG = Fn2632(m, d, l1, q)
	a = m.M
	if -1 < aG {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	goto j
A:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(U < 1073741824) {
		z = l | 1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = U + 1
	z = l
	goto i
G:
	if i == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aH != 20225472 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < aI {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))) = aJ & -2
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = X
	if X != 0 {
		goto b
	}
	Fn2144(m, A)
	a = m.M
b:
	goto j
D:
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if r == 0 {
		goto I
	}
	I = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, H&-2, l0, d)
	a = m.M
	if I != 0 {
		goto J
	}
	c = 1
	goto a
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	c = a3
	goto a
p:
	G = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, t, 0, l0)
	a = m.M
	if G != 0 {
		goto K
	}
	c = 1
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(o))) = aj + 1
	c = o
	goto a
B:
	F = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, B, l0, d)
	a = m.M
	if F != 0 {
		goto L
	}
	c = 1
	goto a
l:
	if g != 0 {
		j = g
		goto f
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l0+206))))
	if 999 < uint32(aP) {
		j = g
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aQ != 20225472 {
		j = g
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < aR {
		j = g
		goto f
	}
	aS = Fn2617(m, aa, l0)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	j = aT
f:
	aU = Fn2632(m, l0, l1, s)
	a = m.M
	if -1 < aU {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	goto n
C:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(ab < 1073741824) {
		D = n | 1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
	D = n
	goto m
M:
	if j == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aV != 20225472 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < aW {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20]))) = aX & -2
	E = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21]))) = l1
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ae
	if ae != 0 {
		goto c
	}
	Fn2144(m, E)
	a = m.M
c:
	goto n
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	c = base.B2i32(1073741823 < a1) | F
	goto a
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	c = base.B2i32(1073741823 < a2) | G
	goto a
I:
	if H == 1 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	c = H
	goto a
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	c = base.B2i32(1073741823 < a4) | I
	goto a
O:
	if l2 == 0 {
		a5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
		a6 = *(*int32)(unsafe.Add(a, _consts[24]))
		a7 = Fn4103(m, a6, 17049773, b+16)
		a = m.M
		c = 1
		goto a
	}
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak
	c = ak
	goto a
}
func Fn2710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aF, e, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, C, D int32
	var aS, aT, aU, aV, aW, E, v, F, G, aX, H, I, w, q, x, aY int32
	var h, y, aZ, a0, a1, J, K, i, a2, L, N, a3, O, a4, P, Q int32
	var a5, R, S, T, a6, n, U, V, W, r, s, z, a7, a8, a9, d int32
	var j, X, Y, Z, ba, bb, bc, o, k, t, aa, ab, ac, ad, p, c int32
	var ae, af, bd, be, ag, u, ah, ai, A, aj, ak, al, am, bf, bg, an int32
	var bh, l, ao, ap, g, bi, bj, bk, aq, bl, bm, ar, as, f, at, au int32
	var av, aw, ax, ay, az, aA, aB, bn, aC, B, bo, bp, aD, aE, bq, br int32
	var b int32
	_, _, _, _, _ = aR, aS, a5, a7, bp
	aF = m.G0
	e = aF - 32
	m.G0 = e
	aG = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aG != 0 {
		goto q
	}
	if l2 == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+87))))
	if aI&32 == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if aJ == 0 {
		goto c
	}
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+156)))
	if aK == 1176 {
		goto r
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, aM, 17031690)
	a = m.M
	b = aL
a:
	m.G0 = e + 32
	return b
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if C&1048576 == 0 {
		goto s
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = D
	if l0 != 20217284 {
		goto t
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[24]))
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4107(m, aU, aT, 20276660)
	a = m.M
	b = D
	goto a
r:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+148)))
	if aN != 1175 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aO
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[22]))
	aR = Fn4103(m, aQ, 16805767, e+16)
	a = m.M
	b = aP
	goto a
s:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	br = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	b = br
	goto a
t:
	if C&2 == 0 {
		goto u
	}
	aV = *(*int32)(unsafe.Add(a, _consts[3]))
	aW = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	E = aW + -1
	v = aV + E*28
	F = v + 91548
	if 10 < uint32(E) {
		goto v
	}
	G = v + 97240
w:
	aX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[18])))
	if aX == l0 {
		goto x
	}
	H = G
y:
	I = H + 16
z:
	w = *(*int32)(unsafe.Add(a, uint32(I)))
	q = 20276660
	x = e + 28
	aY = m.G0
	h = aY - 16
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if y == 20193232 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y+84)))
	if aZ&536870912 != 0 {
		goto d
	}
	a0 = Fn2627(m, y, 20193232)
	a = m.M
	if a0 != 0 {
		goto d
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	z = -1
g:
	m.G0 = h + 16
	if z == 0 {
		a7 = 0
		a8 = *(*int32)(unsafe.Add(a, _consts[24]))
		a9 = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4107(m, a9, a8, q)
		a = m.M
	}
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if j == d {
		b = d
		goto a
	}
	if j != 0 {
		goto A
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+88)))
	if Z == X {
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if ba != 0 {
		p = X
		goto b
	}
B:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn4115(m, Y, bc, 16920368)
	a = m.M
	c = bb
h:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto i
	}
	Fn2144(m, j)
	a = m.M
i:
	if c == 0 {
		b = d
		goto a
	}
	if c == 0 {
		goto C
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+4)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd+87))))
	if be&2 != 0 {
		goto D
	}
C:
	Fn4147(m, 16960581, 3235)
	a = m.M
	A = -1
j:
	if A == 0 {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		b = d
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		b = d
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = d
	goto a
u:
	I = l0 + 132
	goto z
v:
	G = F
	goto w
x:
	H = F
	goto y
d:
	a1 = *(*int32)(unsafe.Add(a, _consts[35]))
	if a1 != 20225472 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, _consts[36]))
	if J != -1 {
		T = J
		goto k
	}
F:
	K = Fn2165(m, q)
	a = m.M
	if K != -1 {
		T = K
		goto k
	}
	i = Fn4125(m)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	L = *(*int32)(unsafe.Add(a, _consts[22]))
	if a2 == L {
		goto G
	}
	Fn4105(m, i)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	z = -1
	goto g
k:
	a6 = Fn1781(m, w, q, T, h+12)
	a = m.M
	if a6 != -3 {
		goto H
	}
	r = 0
	s = -1
f:
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	z = s
	goto g
G:
	N = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if N != 20193232 {
		goto I
	}
	P = 17036955
	Q = L
J:
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	a5 = Fn4103(m, Q, P, h)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto e
	}
	Fn2144(m, i)
	a = m.M
	goto e
I:
	a3 = Fn2627(m, N, 20193232)
	a = m.M
	if a3 != 0 {
		goto K
	}
	O = 17036996
L:
	a4 = *(*int32)(unsafe.Add(a, _consts[22]))
	P = O
	Q = a4
	goto J
K:
	O = 17036955
	goto L
H:
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if n == 0 {
		U = 0
		r = U
		s = U
		goto f
	}
	V = 1
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		r = n
		s = V
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = W + 1
	r = n
	s = V
	goto f
b:
	c = p
	goto h
A:
	o = 0
	k = Fn1558(m, o)
	a = m.M
	if k == o {
		p = o
		goto b
	}
	t = Fn1575(m, k, j)
	a = m.M
	if t != 0 {
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		p = o
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		p = o
		goto b
	}
	Fn2144(m, k)
	a = m.M
	c = 0
	goto h
M:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	if ad != 0 {
		goto l
	}
	Fn2144(m, t)
	a = m.M
l:
	p = k
	goto b
E:
	al = 17051009
	am = Fn12685(m, al)
	a = m.M
	if -1 < am {
		goto N
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, bg, 16900328)
	a = m.M
	l = bf
O:
	if l != 0 {
		goto P
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		b = d
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		b = d
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = d
	goto a
D:
	ag = 0
	u = Fn1586(m, c, ag, ag)
	a = m.M
	if u == 0 {
		A = -1
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto m
	}
	Fn2144(m, u)
	a = m.M
m:
	A = 0
	goto j
P:
	g = Fn574(m, c, 16927446)
	a = m.M
	if g != 0 {
		goto Q
	}
	f = 0
R:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		goto n
	}
	Fn2144(m, l)
	a = m.M
n:
	if f != 0 {
		goto S
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		b = d
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		b = d
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = d
	goto a
N:
	an = 0
	bh = Fn3050(m, al, am, 1, an, an)
	a = m.M
	l = bh
	goto O
Q:
	bi = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+87))))
	if bj&2 == 0 {
		goto T
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aq = bk
U:
	bl = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bm = Fn3163(m, l, aq, bl)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto o
	}
	Fn2144(m, g)
	a = m.M
o:
	f = bm
	goto R
T:
	aq = g + 16
	goto U
S:
	ax = Fn501(m, c)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto p
	}
	Fn2144(m, c)
	a = m.M
p:
	if ax != -1 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		b = d
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		b = d
		goto a
	}
	Fn2144(m, f)
	a = m.M
	b = d
	goto a
V:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if 1 < ax {
		goto W
	}
	aC = 17063712
X:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	B = 0
	bo = *(*int32)(unsafe.Add(a, _consts[22]))
	bp = Fn4103(m, bo, 17049454, e)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		b = B
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		b = B
		goto a
	}
	Fn2144(m, f)
	a = m.M
	b = B
	goto a
W:
	aC = 16859381
	goto X
}
func Fn3230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, b, W, B, n, d, f, g, h, o, aA, C, X, D, Y int32
	var i, aB, q, E, Z, p, r, s, F, G, j, aC, aD, aa, ab, t int32
	var aE, aF, ac, H, aG, u, ad, ae, af, I, J, K, ag, v, aH, ah int32
	var k, ai, w, L, N, aj, x, aI, aJ, ak, al, am, an, O, P, ao int32
	var aK, aL, ap, aq, Q, R, aM, ar, S, T, as, y, aN, at, z, au int32
	var av, U, V, aw, aO, aP, ax, ay, az, e, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	l = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	b = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	W = l + b
	if c < W {
		goto j
	}
	B = W
k:
	n = l2 + 24
	d = l0 + l1
	f = -1
	g = l0 + c + f
	h = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	aA = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if aA == 0 {
		goto l
	}
	if uint32(d) <= uint32(g) {
		e = f
		goto a
	}
	C = c - h
	if C < b {
		goto m
	}
	X = C
n:
	D = 1
	Y = X - b + D
	i = g
c:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(n+aB&63))))
	E = i + q
	if q != 0 {
		goto o
	}
	Z = 5
p:
	switch Z {
	case 0:
		i = E
		goto c
	default:
		e = f
	case 5:
		goto q
	}
a:
	return e
j:
	B = c
	goto k
d:
	return r + (0 - c) + 1 - l0
b:
	return A - l0
l:
	if uint32(d) <= uint32(g) {
		e = f
		goto a
	}
	if h < l {
		goto r
	}
	J = h
s:
	K = 0 - c
	if c <= b {
		goto t
	}
	ag = -1
	v = g
e:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n+aH&63))))
	k = v + ah
	if ah != 0 {
		goto u
	}
	ai = 17
v:
	switch ai {
	case 0:
		v = k
		goto e
	default:
		e = ag
		goto a
	case 17:
		goto w
	}
m:
	X = b
	goto n
q:
	p = 0
	r = E
	s = i + (D - c) + q
	F = i + (D - b) + q
x:
	if p < b {
		goto y
	}
	G = p
z:
	if c <= G {
		goto f
	}
	j = G
A:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o+j))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s+j))))
	if aC != aD {
		goto B
	}
	aa = j + 1
	if c == aa {
		goto f
	}
	j = aa
	goto A
o:
	Z = base.B2i32(uint32(d) <= uint32(E))
	goto p
g:
	if uint32(I) < uint32(d) {
		i = I
		goto c
	}
	e = f
	goto a
C:
	I = af
	goto g
f:
	if b <= p {
		goto d
	}
	t = p
D:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(o+t))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	if aE != aF {
		goto E
	}
	ac = t + 1
	if b == ac {
		goto d
	}
	t = ac
	goto D
y:
	G = b
	goto z
B:
	if j < B {
		goto F
	}
	ab = F + j
G:
	I = ab
	goto g
F:
	ab = r + l
	goto G
E:
	H = r + h
	if uint32(d) <= uint32(H) {
		e = f
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n+aG&63))))
	if u < Y {
		goto H
	}
	ad = u
I:
	if u != 0 {
		goto J
	}
	ae = 0
K:
	af = H + ae
	if u == 0 {
		p = C
		r = af
		s = s + h
		F = F + h
		goto x
	}
	goto C
H:
	ad = Y
	goto I
J:
	ae = ad
	goto K
r:
	J = l
	goto s
t:
	if 0 < b {
		goto L
	}
	R = g
M:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n+aM&63))))
	S = R + ar
	if ar != 0 {
		goto N
	}
	T = 17
O:
	if T == 0 {
		R = S
		goto M
	}
	if T != 17 {
		e = f
		goto a
	}
	A = S + K + 1
	goto b
w:
	w = k + K + 1
	L = w
	N = o
	aj = c
	x = 0
P:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(N+b))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(L+b))))
	if aI == aJ {
		goto Q
	}
	if b-x < B {
		goto R
	}
	ak = k - x + 1
S:
	Q = ak
T:
	if uint32(Q) < uint32(d) {
		v = Q
		goto e
	}
	e = ag
	goto a
u:
	ai = base.B2i32(uint32(d) <= uint32(k))
	goto v
U:
	if b < 1 {
		A = w
		goto b
	}
	O = w
	P = o
	ao = b
V:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aK != aL {
		goto W
	}
	ap = 1
	aq = ao + -1
	if aq == 0 {
		A = w
		goto b
	}
	O = O + ap
	P = P + ap
	ao = aq
	goto V
Q:
	al = 1
	am = -1
	an = aj + am
	if b != an {
		L = L + al
		N = N + al
		aj = an
		x = x + am
		goto P
	}
	goto U
R:
	ak = k + l
	goto S
W:
	Q = k + J
	goto T
L:
	as = -1
	y = g
h:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n+aN&63))))
	z = y + at
	if at != 0 {
		goto X
	}
	au = 17
Y:
	switch au {
	case 0:
		y = z
		goto h
	default:
		e = as
		goto a
	case 17:
		goto Z
	}
N:
	T = base.B2i32(uint32(d) <= uint32(S))
	goto O
i:
	e = as
	goto a
Z:
	av = z + K + 1
	U = av
	V = o
	aw = b
aa:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aO != aP {
		goto ab
	}
	ax = 1
	ay = aw + -1
	if ay == 0 {
		A = av
		goto b
	}
	U = U + ax
	V = V + ax
	aw = ay
	goto aa
X:
	au = base.B2i32(uint32(d) <= uint32(z))
	goto Y
ab:
	az = z + J
	if uint32(az) < uint32(d) {
		y = az
		goto h
	}
	goto i
	goto i
}
func Fn3243(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, O, aL, P, Q, R, S, T, U, V, o, W, X, aM, Y, A int32
	var Z, aN, aa, ab, p, ac, aO, aP, aQ, d, ad, ae, af, ag, ah, i int32
	var ai, B, aj, ak, al, C, q, t, u, v, j, aR, aS, aT, c, aU int32
	var am, an, aV, aW, D, aX, aY, aZ, a0, b, r, E, ao, ap, a1, w int32
	var x, F, aq, a2, ar, a3, as, a4, G, g, at, e, au, av, H, aw int32
	var I, ax, ay, az, a5, J, h, aA, f, aB, aC, K, aD, L, aE, aF int32
	var aG, aH, a6, k, l, aI, a7, y, s, a8, n, aJ, z, aK int32
	if !(1 <= l1) {
		return 20275416
	}
	if l1 != 1 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if N != 20225472 {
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
	Fn4116(m, aQ, 16900485)
	a = m.M
	return aP
h:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if aL&16 != 0 {
		goto k
	}
	Fn4147(m, 16960939, 2441)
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
	o = Fn3042(m, P, V)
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
	b = 20275416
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
	aS = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn4116(m, aS, 16786371)
	a = m.M
	b = aR
	goto a
X:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn4116(m, a0, 16786321)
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
		aT = Fn4137(m)
		a = m.M
		b = aT
		goto a
	}
	c = Fn2372(m, q+j*(d+1))
	a = m.M
	if c == 0 {
		aU = Fn4137(m)
		a = m.M
		b = aU
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20225472
	am = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = am + 1
Y:
	Fn2197(m, c)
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
func Fn3245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bO, c, Z, aB, bP, bQ, aC, bR, F, p, aD, bS, aa, aE, aF, bT int32
	var bU, bV, bW, aG, bX, bY, bZ, w, aH, aI, l, aJ, b0, aK, b1, aL int32
	var b2, q, b3, b4, b5, b6, b7, b8, ab, aM, b9, G, ca, cb, cc, j int32
	var H, aN, h, x, aO, cd, aP, ce, k, aQ, aR, aS, I, aT, cf, ac int32
	var cg, ad, aU, aV, ch, aW, ci, cj, aX, ae, aY, r, J, af, n, ag int32
	var aZ, a0, K, ah, ai, s, L, ck, cl, b, y, f, cm, a1, a2, cn int32
	var a3, a4, a5, a6, a7, a8, a9, z, ba, bb, co, bc, aj, bd, cp, be int32
	var bf, A, N, O, cq, ak, cr, cs, bg, B, P, ct, bh, bi, bj, bk int32
	var bl, t, bm, bn, cu, bo, bp, bq, cv, br, cw, Q, u, R, bs, bt int32
	var cx, bu, o, bv, al, am, bw, S, an, bx, by, ao, ap, bz, T, aq int32
	var bA, bB, ar, as, bC, U, at, bD, g, bE, au, bF, bG, bH, av, C int32
	var V, W, X, v, cy, cz, cA, d, cB, bI, bJ, cC, cD, aw, cE, cF int32
	var cG, cH, e, ax, bK, cI, Y, cJ, bL, ay, D, az, bM, aA, cK, cL int32
	var cM, E, cN, bN, cO, cP, cQ, cR, i int32
	_, _, _ = bZ, b5, cR
	bO = m.G0
	c = bO - 16
	m.G0 = c
	Z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(Z+48)))
	if aB == 0 {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aB+132)))
	if bP == 0 {
		goto l
	}
	bQ = 0
	aC = *(*int32)(unsafe.Add(a, _consts[39]))
	bR = m.G0
	F = bR - 16
	m.G0 = F
	p = Fn507(m, l1)
	a = m.M
	if p != 0 {
		goto z
	}
	l = -1
i:
	m.G0 = F + 16
	if l != -1 {
		goto A
	}
	aJ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = *(*int32)(unsafe.Add(a, uint32(b0+88)))
	if aK == aJ {
		aL = aJ
		goto B
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	aL = b1
B:
	if aL == 0 {
		goto m
	}
	i = bQ
a:
	m.G0 = c + 16
	return i
l:
	if Z != 20214992 {
		goto C
	}
	aQ = 0
	aR = c + 12
	aS = c + 8
	I = c + 4
	aT = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aT != 20198636 {
		goto D
	}
	ad = 1
E:
	*(*int32)(unsafe.Add(a, uint32(I))) = ad
	aU = ad
F:
	aV = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aV != 20198636 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = aU >> 31 & 2147483647
H:
	aW = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if aW != 20198636 {
		goto I
	}
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = ci>>31 ^ 2147483647
J:
	ae = 0
n:
	if ae < 0 {
		i = aQ
		goto a
	}
	aY = 8
	r = *(*int32)(unsafe.Add(a, uint32(l0+aY)))
	J = c + 12
	af = c + aY
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if -1 < ag {
		goto K
	}
	aZ = ag + r
	*(*int32)(unsafe.Add(a, uint32(J))) = aZ
	if -1 < aZ {
		goto o
	}
	a0 = n >> 31
L:
	*(*int32)(unsafe.Add(a, uint32(J))) = a0
o:
	K = *(*int32)(unsafe.Add(a, uint32(af)))
	if -1 < K {
		goto M
	}
	ah = K + r
	*(*int32)(unsafe.Add(a, uint32(af))) = ah
	if -1 < ah {
		s = ah
		goto p
	}
	ai = n >> 31
N:
	*(*int32)(unsafe.Add(a, uint32(af))) = ai
	s = ai
p:
	L = *(*int32)(unsafe.Add(a, uint32(J)))
	if -1 < n {
		goto O
	}
	if s < L {
		goto P
	}
	b = 0
j:
	if 1 <= b {
		goto Q
	}
	i = 20275416
	goto a
q:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+87))))
	if b4&16 != 0 {
		goto R
	}
	b5 = Fn4136(m)
	a = m.M
	k = 0
c:
	i = k
	goto a
m:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = b2 + l
	goto q
A:
	if -1 < l {
		q = l
		goto q
	}
	goto m
z:
	aD = Fn1656(m, p)
	a = m.M
	if aD != -1 {
		w = aD
		goto r
	}
	bS = 0
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if aE == bS {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if aF == 0 {
		goto f
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[11]))
	bV = Fn4118(m, aF, bU)
	a = m.M
	if bV == bT {
		goto f
	}
	Fn4109(m, aa)
	a = m.M
	if aC != 0 {
		goto S
	}
	bW = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bW&3 == 2 {
		goto T
	}
	aG = 2147483647
U:
	w = aG
r:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		l = w
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		l = w
		goto i
	}
	Fn2144(m, p)
	a = m.M
	l = w
	goto i
f:
	w = -1
	goto r
S:
	bX = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+12)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bY
	bZ = Fn4108(m, aa, aC, 16871016, F)
	a = m.M
	goto f
T:
	aG = -2147483648
	goto U
R:
	if q < 0 {
		goto V
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if q < b6 {
		goto W
	}
V:
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn4116(m, b8, 16929449)
	a = m.M
	k = b7
	goto c
W:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ab&32 == 0 {
		goto X
	}
	if ab&64 != 0 {
		goto Y
	}
	aM = 28
Z:
	G = l0 + aM
aa:
	switch int32(uint32(ab)>>2)&7 + -1 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
	cc = *(*int32)(unsafe.Add(a, uint32(G+q<<2)))
	j = cc
ad:
	if 255 < uint32(j) {
		goto ae
	}
	H = j
af:
	if uint32(H) < 128 {
		goto ag
	}
	aN = H<<5 + 20301252
ah:
	k = aN
	goto c
X:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	G = b9
	goto aa
Y:
	aM = 20
	goto Z
ae:
	h = Fn3042(m, 1, j)
	a = m.M
	if h != 0 {
		goto ai
	}
	k = 0
	goto c
ac:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(G+q<<1))))
	j = cb
	goto ad
ab:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(G+q))))
	H = ca
	goto af
ag:
	aN = H*24 + 20302276
	goto ah
ai:
	x = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if x&28 != 8 {
		goto aj
	}
	if x&32 == 0 {
		goto ak
	}
	if x&64 != 0 {
		goto al
	}
	aO = 28
am:
	*(*uint16)(unsafe.Add(a, uint32(h+aO))) = uint16(j)
	k = h
	goto c
aj:
	if x&32 == 0 {
		goto an
	}
	if x&64 != 0 {
		goto ao
	}
	aP = 28
ap:
	*(*int32)(unsafe.Add(a, uint32(h+aP))) = j
	k = h
	goto c
ak:
	cd = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*uint16)(unsafe.Add(a, uint32(cd))) = uint16(j)
	k = h
	goto c
al:
	aO = 20
	goto am
an:
	ce = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = j
	k = h
	goto c
ao:
	aP = 20
	goto ap
C:
	cO = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[22]))
	cR = Fn4103(m, cQ, 17043837, c)
	a = m.M
	i = cP
	goto a
s:
	ae = aX
	goto n
D:
	cf = Fn3784(m, aT, I)
	a = m.M
	if cf == 0 {
		aX = -1
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if ac == -2147483648 {
		ad = -2147483647
		goto E
	}
	if ac != 0 {
		aU = ac
		goto F
	}
	cg = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, cg, 16875844)
	a = m.M
	ae = -1
	goto n
t:
	aX = -1
	goto s
G:
	ch = Fn3784(m, aV, aR)
	a = m.M
	if ch == 0 {
		goto t
	}
	goto H
I:
	cj = Fn3784(m, aW, aS)
	a = m.M
	if cj != 0 {
		goto J
	}
	goto t
Q:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != 0 {
		goto u
	}
	if y != 1 {
		goto u
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b != cm {
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a1 != 20225472 {
		goto aq
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a2 <= 1073741823 {
		goto ar
	}
	A = l0
g:
	i = A
	goto a
K:
	if ag < r {
		goto o
	}
	a0 = n>>31 + r
	goto L
M:
	if K < r {
		s = K
		goto p
	}
	ai = n>>31 + r
	goto N
O:
	if L < s {
		goto as
	}
	b = 0
	goto j
P:
	ck = base.I32_div_s(L+(s^-1), 0-n)
	b = ck + 1
	goto j
as:
	cl = base.I32_div_s(s+(L^-1), n)
	b = cl + 1
	goto j
at:
	R = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if R&32 == 0 {
		goto au
	}
	bs = R & 64
	if bs != 0 {
		goto av
	}
	bt = 28
aw:
	bu = bs
	o = l0 + bt
ax:
	bv = int32(uint32(R)>>2) & 7
	if bu != 0 {
		g = 127
		goto d
	}
	switch bv + -1 {
	default:
	case 1:
		goto ay
	case 2:
		goto az
	case 3:
		goto aA
	}
	al = o + f
	am = 0
	bw = b
aB:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if uint32(S) <= uint32(am) {
		an = am
		goto aC
	}
	if base.I32_extend8_s(S) < 0 {
		g = S
		goto d
	}
	an = S
aC:
	bx = bw + -1
	if bx != 0 {
		al = al + y
		am = an
		bw = bx
		goto aB
	}
	g = an
d:
	if b != 0 {
		goto aD
	}
	e = 20275416
b:
	if e == 0 {
		i = aQ
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if ax&32 == 0 {
		goto aE
	}
	if ax&64 != 0 {
		goto aF
	}
	bK = 28
aG:
	Y = e + bK
aH:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bL = -1
	ay = Y
	D = cJ
	az = Y
	bM = b
	aA = Y
aI:
	switch bv + bL {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
	}
	cM = *(*int32)(unsafe.Add(a, uint32(o+D<<2)))
	E = cM
w:
	switch int32(uint32(ax)>>2)&7 + bL {
	case 0:
		goto aL
	case 1:
		goto aM
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = E
x:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = bM + -1
	if bN != 0 {
		ay = ay + 2
		D = cN + D
		az = az + 1
		bM = bN
		aA = aA + 4
		goto aI
	}
	i = e
	goto a
v:
	N = f + b
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f != 0 {
		goto y
	}
	if N < O {
		goto y
	}
	cq = Fn3182(m, l0)
	a = m.M
	u = cq
e:
	i = u
	goto a
u:
	if y != 1 {
		goto at
	}
	goto v
aq:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a1+87))))
	if cn&16 != 0 {
		goto aN
	}
	Fn4147(m, 16960939, 2441)
	a = m.M
	A = 0
	goto g
ar:
	*(*int32)(unsafe.Add(a, uint32(l0))) = a2 + 1
	A = l0
	goto g
aN:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if a4&64 != 0 {
		a9 = 127
		goto aO
	}
	a5 = 2
	a6 = int32(uint32(a4)>>(uint(a5)%32)) & 7
	if a6 == a5 {
		goto aP
	}
	a7 = 1114111
aQ:
	if a6 == 1 {
		goto aR
	}
	a8 = a7
aS:
	a9 = a8
aO:
	z = Fn3042(m, a3, a9)
	a = m.M
	if z != 0 {
		goto aT
	}
	A = 0
	goto g
aP:
	a7 = 65535
	goto aQ
aR:
	a8 = 255
	goto aS
aT:
	ba = *(*int32)(unsafe.Add(a, uint32(z+16)))
	if ba&32 == 0 {
		goto aU
	}
	if ba&64 != 0 {
		goto aV
	}
	bb = 28
aW:
	bc = z + bb
aX:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aj&32 == 0 {
		goto aY
	}
	if aj&64 != 0 {
		goto aZ
	}
	bd = 28
a0:
	be = l0 + bd
a1:
	bf = int32(uint32(aj)>>2) & 7 * a3
	if bf == 0 {
		goto a2
	}
	base.MemoryCopy(m, bc, be, bf)
a2:
	A = z
	goto g
aU:
	co = *(*int32)(unsafe.Add(a, uint32(z+28)))
	bc = co
	goto aX
aV:
	bb = 20
	goto aW
aY:
	cp = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	be = cp
	goto a1
aZ:
	bd = 20
	goto a0
y:
	if f < 0 {
		goto a3
	}
	if N < O {
		goto a4
	}
	ak = O
a5:
	if -1 < ak {
		goto a6
	}
a3:
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn4116(m, cs, 16929449)
	a = m.M
	u = cr
	goto e
a6:
	bg = 20275416
	if N < f {
		Q = bg
		goto h
	}
	if O <= f {
		Q = bg
		goto h
	}
	B = ak - f
	P = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if P&64 == 0 {
		goto a7
	}
	if P&32 == 0 {
		goto a8
	}
	bh = l0 + 20
a9:
	bi = bh + f
	if B != 1 {
		goto ba
	}
	bj = int32(*(*int8)(unsafe.Add(a, uint32(bi))))
	bk = bj & 255
	if bj < 0 {
		goto bb
	}
	bl = bk*24 + 20302276
bc:
	u = bl
	goto e
a4:
	ak = N
	goto a5
h:
	u = Q
	goto e
a7:
	bp = l0 + 28
	bq = int32(uint32(P)>>2) & 7
	if P&32 != 0 {
		br = bp
		goto bd
	}
	cv = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = cv
bd:
	cw = Fn3056(m, bq, br+bq*f, B)
	a = m.M
	Q = cw
	goto h
a8:
	ct = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bh = ct
	goto a9
ba:
	t = Fn3042(m, B, 127)
	a = m.M
	if t != 0 {
		goto be
	}
	u = 0
	goto e
bb:
	bl = bk<<5 + 20301252
	goto bc
be:
	bm = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if bm&32 == 0 {
		goto bf
	}
	if bm&64 != 0 {
		goto bg
	}
	bn = 28
bh:
	bo = t + bn
bi:
	if B == 0 {
		Q = t
		goto h
	}
	base.MemoryCopy(m, bo, bi, B)
	u = t
	goto e
bf:
	cu = *(*int32)(unsafe.Add(a, uint32(t+28)))
	bo = cu
	goto bi
bg:
	bn = 20
	goto bh
au:
	cx = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bu = R & 64
	o = cx
	goto ax
av:
	bt = 20
	goto aw
aA:
	bB = 2
	ar = o + f<<(uint(bB)%32)
	as = 0
	bC = b
bj:
	U = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(U) <= uint32(as) {
		at = as
		goto bk
	}
	if 65535 < uint32(U) {
		g = U
		goto d
	}
	at = U
bk:
	bD = bC + -1
	if bD != 0 {
		ar = ar + y<<(uint(bB)%32)
		as = at
		bC = bD
		goto bj
	}
	g = at
	goto d
ay:
	by = 1
	ao = o + f<<(uint(by)%32)
	ap = 0
	bz = b
bl:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	if uint32(T) <= uint32(ap) {
		aq = ap
		goto bm
	}
	if 255 < uint32(T) {
		g = T
		goto d
	}
	aq = T
bm:
	bA = bz + -1
	if bA != 0 {
		ao = ao + y<<(uint(by)%32)
		ap = aq
		bz = bA
		goto bl
	}
	g = aq
	goto d
az:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	if 128 <= uint32(g) {
		goto bn
	}
	bE = 1
	C = 20
	V = bE
	W = 0
	X = 64
	v = bE
k:
	if -1 < b {
		goto bo
	}
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn4116(m, cz, 16786371)
	a = m.M
	e = cy
	goto b
bp:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn4116(m, cH, 16786321)
	a = m.M
	e = cG
	goto b
bn:
	au = 28
	if !(256 <= uint32(g)) {
		bF = 1
		bG = 0
		C = au
		V = bF
		W = bG
		X = bG
		v = bF
		goto k
	}
	if !(65536 <= uint32(g)) {
		bH = 0
		C = au
		V = bH
		W = 1
		X = bH
		v = 2
		goto k
	}
	if 1114112 <= uint32(g) {
		goto bp
	}
	av = 0
	C = au
	V = av
	W = av
	X = av
	v = 4
	goto k
bo:
	if !(uint32(b) < uint32(int32(uint32(C^2147483647)>>(uint(base.I32_ctz(v))%32)))) {
		cA = Fn4137(m)
		a = m.M
		e = cA
		goto b
	}
	d = Fn2372(m, C+v*(b+1))
	a = m.M
	if d == 0 {
		cB = Fn4137(m)
		a = m.M
		e = cB
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20225472
	bI = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < bI {
		goto bq
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = bI + 1
bq:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = b
	bJ = d + 16
	cC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cC&-256 | v<<2 | X | 32
	if !(127 < uint32(g)) {
		cD = 0
		*(*uint8)(unsafe.Add(a, uint32(d+20+b))) = uint8(cD)
		e = d
		goto b
	}
	aw = d + 28
	if V != 0 {
		cE = 0
		*(*uint8)(unsafe.Add(a, uint32(aw+b))) = uint8(cE)
		*(*int64)(unsafe.Add(a, uint32(d+20))) = 0
		e = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d+20))) = 0
	if W != 0 {
		cF = 0
		*(*uint16)(unsafe.Add(a, uint32(aw+b<<1))) = uint16(cF)
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aw+b<<2))) = 0
	e = d
	goto b
aE:
	cI = *(*int32)(unsafe.Add(a, uint32(e+28)))
	Y = cI
	goto aH
aF:
	bK = 20
	goto aG
aK:
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(o+D<<1))))
	E = cL
	goto w
aJ:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(o+D))))
	E = cK
	goto w
aM:
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(E)
	goto x
aL:
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(E)
	goto x
}
func Fn3729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var Z, c, aa, d, v, ab, ac, b, w, e, x, f, g, y, z, h int32
	var A, B, C, t, D, E, i, F, G, H, I, J, ad, j, K, k int32
	var L, l, n, N, O, o, P, Q, R, u, S, T, p, U, V, W int32
	var X, ae, q, af, Y, ag, ah, r int32
	var s int64
	Z = m.G0
	c = Z - 32
	m.G0 = c
	if l5 == 0 {
		d = l4
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l5+8)))
	d = aa + l4
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(c))) = s
	if uint32(d) < 9 {
		b = c
		goto b
	}
	v = Fn2362(m, d<<2)
	a = m.M
	if v != 0 {
		b = v
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = Fn1132(m, ab)
	a = m.M
	r = ac
a:
	m.G0 = c + 32
	return r
b:
	if l2 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < w {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w + 1
c:
	if l4 == 0 {
		goto d
	}
	if l4 == 1 {
		D = 0
		goto g
	}
	e = l3
	x = 0
	f = b
h:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y < 1073741824 {
		goto i
	}
	z = g | 1
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	h = *(*int32)(unsafe.Add(a, uint32(e+4)))
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if A < 1073741824 {
		goto k
	}
	B = h | 1
l:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = B
	C = 8
	t = x + 2
	if l4&-2 != t {
		e = e + C
		x = t
		f = f + C
		goto h
	}
	if l4&1 == 0 {
		goto d
	}
	D = t
g:
	E = D << 2
	i = *(*int32)(unsafe.Add(a, uint32(l3+E)))
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if F < 1073741824 {
		goto m
	}
	G = i | 1
n:
	*(*int32)(unsafe.Add(a, uint32(b+E))) = G
d:
	if l5 != 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H < 1073741824 {
		goto p
	}
	I = l1 | 1
q:
	J = 0
	ad = Fn3727(m, l0, I, l2, b, l4, J, J)
	a = m.M
	q = ad
r:
	if uint32(d) < 9 {
		goto s
	}
	Fn2365(m, b)
	a = m.M
s:
	if q != 0 {
		goto t
	}
	r = 0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
	z = g
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
	B = h
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
	G = i
	goto n
o:
	j = *(*int32)(unsafe.Add(a, uint32(l5+8)))
	if j < 1 {
		goto e
	}
	if j == 1 {
		S = 0
		goto u
	}
	K = l4 << 2
	k = b + K
	L = 0
	l = l3 + K
v:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if N < 1073741824 {
		goto w
	}
	O = n | 1
x:
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	o = *(*int32)(unsafe.Add(a, uint32(l+4)))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if P < 1073741824 {
		goto y
	}
	Q = o | 1
z:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = Q
	R = 8
	u = L + 2
	if j&2147483646 != u {
		k = k + R
		L = u
		l = l + R
		goto v
	}
	if j&1 == 0 {
		goto e
	}
	S = u
u:
	T = (S + l4) << 2
	p = *(*int32)(unsafe.Add(a, uint32(l3+T)))
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if U < 1073741824 {
		goto A
	}
	V = p | 1
B:
	*(*int32)(unsafe.Add(a, uint32(b+T))) = V
e:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if W < 1073741824 {
		goto C
	}
	X = l1 | 1
D:
	ae = Fn3727(m, l0, X, l2, b, l4, l5, 0)
	a = m.M
	q = ae
	goto r
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = H + 1
	I = l1
	goto q
w:
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
	O = n
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(o))) = P + 1
	Q = o
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(p))) = U + 1
	V = p
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = W + 1
	X = l1
	goto D
t:
	af = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[40])))
	if Y == 0 {
		ag = Fn3728(m, l0, q, 0)
		a = m.M
		r = ag
		goto a
	}
	ah = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, l0, q, 0)
	a = m.M
	r = ah
	goto a
}
func Fn3853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn4997(m, bp, bq, l2)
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
	bv = Fn1799(m, bu, d, k+ac)
	a = m.M
	if bv < ab {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ad == 0 {
		ah = ab
		goto j
	}
	ae = Fn1654(m, ad)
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
	Fn2144(m, D)
	a = m.M
k:
	if -1 < ae {
		ah = ae
		goto j
	}
	bw = Fn4117(m)
	a = m.M
	if bw != 0 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn4116(m, bx, 16892806)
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
	ao = Fn3914(m, G, d)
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
	Fn2144(m, d)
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
	Fn2144(m, d)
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
	cu = Fn3828(m, j, ct+1)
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
	bF = Fn4995(m, bE)
	a = m.M
	if bF != 0 {
		E = u
		F = aj
		goto f
	}
	goto d
y:
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	bA = Fn4995(m, bz)
	a = m.M
	if bA != 0 {
		ak = 0
		*(*int32)(unsafe.Add(a, uint32(n))) = ak
		v = ak
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+748)))
	bD = Fn1799(m, bC, d, s+12)
	a = m.M
	if bD == -1 {
		goto K
	}
	o = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if o != 20150616 {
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
	Fn2144(m, o)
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
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[41]))))
	aH = b1
T:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	N = *(*int32)(unsafe.Add(a, uint32(b2+736)))
	b3 = m.G0
	h = b3 - 16
	m.G0 = h
	aI = -1
	b4 = Fn1799(m, N, d, h+12)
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
	O = Fn1670(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = O
	if O == 0 {
		f = aI
		goto c
	}
	aL = -1
	b5 = Fn1807(m, N, d, O)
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
	ca = Fn3828(m, i, b9+1)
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
	bR = Fn3828(m, g, bQ+1)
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
	bX = Fn3952(m, l0)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(bX+24)))
	az = Fn3914(m, bY, 20277540)
	a = m.M
	if az == ay {
		aC = ay
		goto aa
	}
	bZ = Fn3941(m, l0)
	a = m.M
	cD = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(p))) = cE
	aA = -1
	b0 = Fn4542(m, bZ, 82, az, p)
	a = m.M
	if b0 == aA {
		goto ab
	}
	aB = 0
ac:
	aC = aB
aa:
	aD = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, _consts[42])) = aE
	if aE != 0 {
		goto u
	}
	Fn2144(m, 20277540)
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
	Fn2144(m, aQ)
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
	b6 = Fn1654(m, aJ)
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
	cg = Fn3952(m, l0)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(cg+24)))
	a4 = Fn3914(m, ch, 20277540)
	a = m.M
	if a4 == a3 {
		a7 = a3
		goto ae
	}
	ci = Fn3941(m, l0)
	a = m.M
	cM = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(q))) = cN
	a5 = -1
	cj = Fn4542(m, ci, 82, a4, q)
	a = m.M
	if cj == a5 {
		goto af
	}
	a6 = 0
ag:
	a7 = a6
ae:
	a8 = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, _consts[42])) = a9
	if a9 != 0 {
		goto v
	}
	Fn2144(m, 20277540)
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
func Fn4054(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, d, y, b, n, z, aw, ax, A, ay, g, az, B, C, s, D int32
	var aA, aB, E, aC, h, aD, F, G, H, I, t, J, aE, aF, K, aG int32
	var i, aH, L, N, O, P, Q, R, S, aI, T, aJ, U, V, W, f int32
	var aK, X, Y, u, Z, aa, ab, aL, aM, ac, aN, v, j, aO, ad, ae int32
	var aP, c, af, ag, l, o, aQ, aR, ah, aS, aT, ai, aU, aV, aj, aW int32
	var e, aX, ak, al, w, am, aY, aZ, an, a0, k, ao, a1, ap, p, aq int32
	var ar, a2, as, at, x, au, av, q int32
	r = 0
	d = Fn2138(m, r)
	a = m.M
	if d == r {
		q = r
		goto e
	}
	y = 0
	b = Fn2138(m, y)
	a = m.M
	if b == y {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 0 {
		goto s
	}
	z = Fn12685(m, n)
	a = m.M
	if -1 < z {
		goto t
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, ax, 16900328)
	a = m.M
	g = aw
u:
	if g == 0 {
		goto c
	}
	az = Fn2170(m, b, 16966629, g)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto h
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto h
	}
	Fn2144(m, g)
	a = m.M
h:
	if az < 0 {
		goto c
	}
s:
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if s == 0 {
		goto v
	}
	D = Fn12685(m, s)
	a = m.M
	if -1 < D {
		goto w
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, aB, 16900328)
	a = m.M
	h = aA
x:
	if h == 0 {
		goto c
	}
	aD = Fn2170(m, b, 16966590, h)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto i
	}
	Fn2144(m, h)
	a = m.M
i:
	if aD < 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if H != 0 {
		t = H
		goto j
	}
	f = b
f:
	aK = Fn2170(m, d, 16917849, f)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto k
	}
	Fn2144(m, f)
	a = m.M
k:
	if aK < 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if u != 0 {
		goto y
	}
	Z = 20198636
	aa = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < aa {
		j = Z
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = aa + 1
	j = Z
l:
	aO = Fn2170(m, d, 16899916, j)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto m
	}
	Fn2144(m, j)
	a = m.M
m:
	if aO < 0 {
		goto a
	}
	aP = m.G0
	c = aP - 48
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if af == 0 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ag != 0 {
		goto A
	}
	l = af
B:
	o = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aQ = Fn12679(m, o, 16835801)
	a = m.M
	if aQ == 0 {
		goto n
	}
	aR = Fn12679(m, o, 16965734)
	a = m.M
	if aR == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ah == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	aS = Fn3070(m, 16859248, c+32)
	a = m.M
	e = aS
d:
	m.G0 = c + 48
	if e == 0 {
		goto a
	}
	aX = Fn2170(m, d, 16947913, e)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto o
	}
	Fn2144(m, e)
	a = m.M
o:
	if aX < 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if w != 0 {
		goto D
	}
	return d
e:
	return q
a:
	x = 0
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		q = x
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		q = x
		goto e
	}
	Fn2144(m, d)
	a = m.M
	q = x
	goto e
b:
	S = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, uint32(aI+88)))
	if T == S {
		U = S
		goto E
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = aJ
E:
	if U != 0 {
		goto a
	}
	V = 20198636
	W = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < W {
		f = V
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = W + 1
	f = V
	goto f
p:
	Fn2144(m, b)
	a = m.M
	goto b
F:
	if n != 0 {
		f = b
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto b
	}
	goto p
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P == 0 {
		goto p
	}
	goto b
t:
	A = 0
	ay = Fn3050(m, n, z, 1, A, A)
	a = m.M
	g = ay
	goto u
j:
	J = Fn12685(m, t)
	a = m.M
	if -1 < J {
		goto G
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, aF, 16900328)
	a = m.M
	i = aE
H:
	if i == 0 {
		goto c
	}
	aH = Fn2170(m, b, 16966638, i)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto q
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto q
	}
	Fn2144(m, i)
	a = m.M
q:
	if 0 <= aH {
		f = b
		goto f
	}
	goto c
v:
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if I == 0 {
		goto F
	}
	t = I
	goto j
w:
	E = 0
	aC = Fn3050(m, s, D, 1, E, E)
	a = m.M
	h = aC
	goto x
G:
	K = 0
	aG = Fn3050(m, t, J, 1, K, K)
	a = m.M
	i = aG
	goto H
y:
	ab = Fn12685(m, u)
	a = m.M
	if -1 < ab {
		goto I
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, aM, 16900328)
	a = m.M
	v = aL
J:
	if v == 0 {
		goto a
	}
	j = v
	goto l
I:
	ac = 0
	aN = Fn3050(m, u, ab, 1, ac, ac)
	a = m.M
	v = aN
	goto J
z:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aj != 0 {
		goto K
	}
	e = 20198636
	goto d
A:
	l = ag
	goto B
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ai == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	aU = Fn3070(m, 16859251, c)
	a = m.M
	e = aU
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	aT = Fn3070(m, 16857136, c+16)
	a = m.M
	e = aT
	goto d
L:
	aV = Fn3052(m, l)
	a = m.M
	e = aV
	goto d
K:
	aW = Fn3052(m, aj)
	a = m.M
	e = aW
	goto d
D:
	am = Fn12685(m, w)
	a = m.M
	if -1 < am {
		goto M
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, aZ, 16900328)
	a = m.M
	k = aY
N:
	if k != 0 {
		goto O
	}
	ao = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = a1 + 88
	p = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	if p == ao {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto g
	}
	Fn2144(m, p)
	a = m.M
g:
	return d
O:
	a2 = Fn2170(m, d, 16784748, k)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto r
	}
	Fn2144(m, k)
	a = m.M
r:
	if a2 <= -1 {
		goto a
	}
	return d
M:
	an = 0
	a0 = Fn3050(m, w, am, 1, an, an)
	a = m.M
	k = a0
	goto N
}
func Fn4410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a4, f, N, O, P, a5, Q, z, a6, R, S, a7, a8, t, T, a9 int32
	var ba, bb, U, n, bc, V, W, X, Y, bd, be, Z, bf, h, aa, bg int32
	var k, bh, A, bi, bj, bk, B, ab, bl, o, ac, ad, C, bm, u, ae int32
	var af, i, ag, ah, ai, bn, aj, D, bo, ak, al, bp, bq, am, br, d int32
	var an, ao, ap, E, bs, e, v, bt, bu, bv, j, p, aq, ar, as, bw int32
	var c, bx, at, au, by, bz, bA, bB, av, aw, ax, w, bC, bD, ay, bE int32
	var az, bF, bG, bH, bI, bJ, q, b, aA, aB, aC, aD, F, aE, G, H int32
	var aF, aG, aH, I, aI, bK, aJ, J, K, aK, bL, bM, bN, aL, bO, aM int32
	var aN, aO, aP, bP, bQ, bR, aQ, r, bS, aR, aS, aT, aU, aV, L, bT int32
	var bU, s, x, aW, bV, bW, bX, l, bY, bZ, b0, b1, b2, b3, b4, y int32
	var aX, aY, g, aZ, a0, a1, a2, b5, b6 int32
	var a3 int64
	_, _, _ = bE, bM, b3
	a4 = m.G0
	f = a4 - 32
	m.G0 = f
	if l3 == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[44])))
	if O != 0 {
		P = 0
		a5 = m.G0
		Q = 16
		z = a5 - Q
		m.G0 = z
		*(*int32)(unsafe.Add(a, uint32(z)+12)) = P
		a6 = *(*int32)(unsafe.Add(a, _consts[45]))
		Fn5038(m, 20299796, a6, 17055046, P)
		a = m.M
		m.G0 = z + Q
	}
	R = 16961647
	S = Fn12685(m, R)
	a = m.M
	if -1 < S {
		goto v
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, a8, 16900328)
	a = m.M
	n = a7
w:
	if n == 0 {
		goto a
	}
	bc = Fn4385(m, n)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto l
	}
	Fn2144(m, n)
	a = m.M
l:
	if bc < 1 {
		goto a
	}
	X = 16961647
	Y = Fn12685(m, X)
	a = m.M
	if -1 < Y {
		goto x
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, be, 16900328)
	a = m.M
	h = bd
y:
	if h == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	bg = m.G0
	k = bg - 16
	m.G0 = k
	bh = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	A = *(*int32)(unsafe.Add(a, uint32(bh+3848)))
	if A != 0 {
		goto z
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4115(m, aa, bj, 16844668)
	a = m.M
	i = bi
d:
	m.G0 = k + 16
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto m
	}
	Fn2144(m, h)
	a = m.M
m:
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(N+3856))) = i
	if O != 0 {
		ai = 0
		bn = m.G0
		aj = 16
		D = bn - aj
		m.G0 = D
		*(*int32)(unsafe.Add(a, uint32(D)+12)) = ai
		bo = *(*int32)(unsafe.Add(a, _consts[45]))
		Fn5038(m, 20299796, bo, 17055023, ai)
		a = m.M
		m.G0 = D + aj
	}
	ak = 16874396
	al = Fn12685(m, ak)
	a = m.M
	if -1 < al {
		goto A
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, bq, 16900328)
	a = m.M
	d = bp
B:
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 16922543
	an = 16781220
	ao = 16
	ap = f + ao
	E = 0
	bs = m.G0
	e = bs - ao
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = an
	v = Fn4648(m, an, E)
	a = m.M
	if v < E {
		j = E
		goto h
	}
	if v != 0 {
		goto C
	}
	j = 20198636
h:
	m.G0 = e + 16
	if j == 0 {
		goto n
	}
	p = Fn2138(m, j)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto o
	}
	Fn2144(m, j)
	a = m.M
o:
	if p == 0 {
		goto n
	}
	as = 0
	bw = m.G0
	c = bw - 48
	m.G0 = c
	bx = Fn4448(m, c+16, d)
	a = m.M
	if bx < as {
		b = as
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	at = Fn4377(m, l1, c+16, c+12)
	a = m.M
	if at != 0 {
		q = at
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	if au == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(au+4)))
	if by != 0 {
		q = 0
		goto e
	}
E:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bz == 0 {
		goto F
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn4368(m, bA, bB)
	a = m.M
F:
	av = *(*int32)(unsafe.Add(a, _consts[46]))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw == 0 {
		goto G
	}
	ax = aw
	w = av + 4
H:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bD = Fn3172(m, bC, ax)
	a = m.M
	if bD != 0 {
		goto I
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if ay != 0 {
		ax = ay
		w = w + 8
		goto H
	}
G:
	bE = Fn4146(m, d)
	a = m.M
	q = 0
e:
	Fn4446(m, c+16)
	a = m.M
	b = q
D:
	m.G0 = c + 48
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto p
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto p
	}
	Fn2144(m, d)
	a = m.M
p:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto q
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto q
	}
	Fn2144(m, p)
	a = m.M
q:
	if b == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if F == 20198044 {
		goto J
	}
	aE = 20198044
	G = *(*int32)(unsafe.Add(a, uint32(F+172)))
	if G != 0 {
		goto K
	}
	H = F
L:
	if H != aE {
		goto M
	}
	K = 1
r:
	if K == 0 {
		goto i
	}
J:
	aK = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aK == 20198044 {
		goto s
	}
	bL = Fn2627(m, aK, 20198044)
	a = m.M
	if bL != 0 {
		goto s
	}
	bM = Fn4136(m)
	a = m.M
	aL = 0
N:
	if aL != 0 {
		goto i
	}
	bO = Fn2103(m, b)
	a = m.M
	if -1 < bO {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aM {
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	if aN == 0 {
		L = b
		goto j
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16961684
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16916308
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
O:
	m.G0 = f + 32
	return
P:
	b5 = *(*int32)(unsafe.Add(a, _consts[45]))
	b6 = Fn12625(m, b5)
	a = m.M
	Fn4723(m, b6, 1, 16798323, 16782772, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	goto O
v:
	t = 0
	T = Fn3050(m, R, S, 1, t, t)
	a = m.M
	if T == t {
		U = t
		goto Q
	}
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[3]))
	bb = Fn3053(m, ba, T, a9)
	a = m.M
	U = bb
Q:
	n = U
	goto w
x:
	Z = 0
	bf = Fn3050(m, X, Y, 1, Z, Z)
	a = m.M
	h = bf
	goto y
z:
	bk = Fn508(m, A, h, k+12)
	a = m.M
	if bk < 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if B == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if ab == 20198044 {
		i = B
		goto d
	}
	bl = Fn2627(m, ab, 20198044)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bl != 0 {
		i = o
		goto d
	}
	if o == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto g
	}
	Fn2144(m, o)
	a = m.M
g:
	C = Fn2091(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	if C == 0 {
		goto f
	}
	bm = Fn510(m, A, h, C)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bm == 0 {
		i = u
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto f
	}
	Fn2144(m, u)
	a = m.M
f:
	i = 0
	goto d
A:
	am = 0
	br = Fn3050(m, ak, al, 1, am, am)
	a = m.M
	d = br
	goto B
R:
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	bT = 0
	bU = m.G0
	s = bU - 16
	m.G0 = s
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if i == bT {
		goto S
	}
	l = Fn2166(m, i, 16892957)
	a = m.M
	if l != 0 {
		goto T
	}
	g = 0
b:
	m.G0 = s + 16
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aZ {
		goto t
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	if a0 != 0 {
		goto t
	}
	Fn2144(m, b)
	a = m.M
t:
	if g == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
	goto c
j:
	Fn2144(m, L)
	a = m.M
	goto a
i:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	aQ = *(*int32)(unsafe.Add(a, uint32(bR+3848)))
	if aQ == bP {
		goto P
	}
	r = Fn3052(m, 16874396)
	a = m.M
	if r != 0 {
		goto U
	}
	aT = -1
V:
	if -1 < aT {
		goto R
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aU {
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	if aV != 0 {
		goto a
	}
	L = b
	goto j
n:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto a
	}
	L = d
	goto j
C:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bt
	if v == 1 {
		bu = Fn4649(m, e+8, e+4)
		a = m.M
		j = bu
		goto h
	}
	bv = Fn4650(m, e+8, e+4, 0, v)
	a = m.M
	j = bv
	goto h
W:
	Fn4734(m, 16798323, 16782772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bH = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+3848)))
	if bI == 0 {
		goto W
	}
	bJ = Fn4378(m, l1, az, c+16, p)
	a = m.M
	q = bJ
	goto e
I:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if az != 0 {
		goto X
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bG = Fn4359(m, l1, bF)
	a = m.M
	q = bG
	goto e
k:
	K = J
	goto r
K:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if aH < 1 {
		J = aG
		goto k
	}
	I = G + 16
	aI = aH
Y:
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if bK == aE {
		goto Z
	}
	aJ = aI + -1
	if aJ == 0 {
		J = aG
		goto k
	}
	I = I + 4
	aI = aJ
	goto Y
aa:
	J = 0
	goto k
M:
	aF = *(*int32)(unsafe.Add(a, uint32(H+128)))
	if aF != 0 {
		H = aF
		goto L
	}
	goto aa
Z:
	K = 1
	goto r
s:
	bN = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aL = bN
	goto N
U:
	bS = Fn510(m, aQ, r, b)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto u
	}
	Fn2144(m, r)
	a = m.M
u:
	aT = bS
	goto V
S:
	aW = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if aW == 0 {
		goto ab
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	if bV != 0 {
		g = 0
		goto b
	}
ab:
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn4115(m, x, bX, 16920368)
	a = m.M
	g = bW
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = f
	bY = Fn2184(m, l)
	a = m.M
	if bY != 0 {
		goto ac
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l+4)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+12)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[22]))
	b3 = Fn4108(m, x, b2, 16927714, s)
	a = m.M
	y = b1
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		g = y
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		g = y
		goto b
	}
	Fn2144(m, l)
	a = m.M
	g = y
	goto b
ac:
	b4 = Fn868(m, x, l, 16984738, f)
	a = m.M
	y = b4
	goto ad
}
func Fn4836(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, bw, b, bx, Z, aa, c, d, ab, l, ac, ad, ae, e, af, by int32
	var z, bz, bA, bB, A, ag, ah, n, ai, aj, ak, bC, B, bD, bE, bF int32
	var C, al, am, o, an, ao, ap, bG, D, bH, bI, bJ, E, aq, ar, p int32
	var as, at, au, bK, F, bL, bM, bN, G, av, aw, q, ax, ay, az, H int32
	var bO, aA, r, bP, bQ, bR, bS, bT, bU, bV, bW, aB, bX, I, aC, bY int32
	var aD, s, aE, aF, aG, aH, bZ, aI, J, b0, aJ, b1, b2, aK, b3, aL int32
	var b4, aM, b5, aN, t, aO, aP, K, b6, aQ, L, aR, u, b7, aS, h int32
	var aT, b8, b9, ca, aU, N, cb, cc, i, cd, v, ce, cf, aV, aW, O int32
	var cg, ch, aX, aY, P, aZ, a0, a1, ci, a2, Q, cj, ck, j, cl, w int32
	var cm, cn, a3, a4, R, co, cp, a5, a6, S, a7, a8, a9, ba, bb, bc int32
	var bd, be, cq, bf, T, cr, cs, k, ct, x, cu, cv, bg, bh, U, cw int32
	var cx, bi, bj, V, bk, bl, f, g, y, bm, bn, bo, bp, bq, br, bs int32
	var bt, cy, cz, W, cA, cB, cC, bu, cD, cE, X, cF, cG, cH, bv int32
	_, _, _, _, _, _, _, _ = bT, b9, cf, ch, cn, cp, cv, cx
	Y = 0
	bw = m.G0
	b = bw - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	bx = Fn4845(m, b+28)
	a = m.M
	if bx != 0 {
		goto z
	}
	Z = 0
	aa = l0 + 88
	c = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	if c == 0 {
		f = Y
		g = Z
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
A:
	l = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if l == 0 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
o:
	if l != 0 {
		e = l
		goto p
	}
	ad = 20198636
	ae = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < ae {
		e = ad
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = ae + 1
	e = ad
p:
	if l1 == 0 {
		goto e
	}
	af = 20293120
	by = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(by+3840)))
	if z != 0 {
		goto B
	}
	bz = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, bz, 16922840)
	a = m.M
	A = -1
q:
	if -1 < A {
		goto f
	}
	ag = 0
	ah = l0 + 88
	n = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag
	if n == ag {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto f
	}
	Fn2144(m, n)
	a = m.M
f:
	ak = 20293220
	bC = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(bC+3840)))
	if B != 0 {
		goto C
	}
	bD = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, bD, 16922840)
	a = m.M
	C = -1
r:
	if -1 < C {
		goto g
	}
	al = 0
	am = l0 + 88
	o = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = al
	if o == al {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	Fn2144(m, o)
	a = m.M
g:
	ap = 20293252
	bG = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(bG+3840)))
	if D != 0 {
		goto D
	}
	bH = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, bH, 16922840)
	a = m.M
	E = -1
s:
	if -1 < E {
		goto h
	}
	aq = 0
	ar = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	if p == aq {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto h
	}
	Fn2144(m, p)
	a = m.M
h:
	au = 20293184
	bK = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(bK+3840)))
	if F != 0 {
		goto E
	}
	bL = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, bL, 16922840)
	a = m.M
	G = -1
t:
	if -1 < G {
		goto e
	}
	av = 0
	aw = l0 + 88
	q = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = av
	if q == av {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto e
	}
	Fn2144(m, q)
	a = m.M
e:
	az = 20289200
	H = b + 40
	bO = m.G0
	aA = 16
	r = bO - aA
	m.G0 = r
	bP = *(*int32)(unsafe.Add(a, _consts[47]))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+87))))
	if bQ&aA != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[22]))
	bT = Fn4103(m, bS, 17050044, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = bR
	I = -1
u:
	m.G0 = r + 16
	if -1 < I {
		goto i
	}
	aC = 0
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = bY + 88
	s = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC
	if s == aC {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto i
	}
	Fn2144(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	aG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aG != 0 {
		goto G
	}
	aH = 20198636
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	bZ = m.G0
	aI = 16
	J = bZ - aI
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = b
	b0 = Fn5018(m, l0, 16895610, 16984726, b)
	a = m.M
	m.G0 = J + aI
	if -1 < b0 {
		goto v
	}
	aJ = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[16]))
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = *(*int32)(unsafe.Add(a, uint32(b2+88)))
	if aK == aJ {
		aL = aJ
		goto I
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	aL = b3
I:
	b4 = Fn4118(m, aL, b1)
	a = m.M
	if b4 == 0 {
		goto J
	}
	aM = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = b5 + 88
	t = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM
	if t == aM {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto j
	}
	Fn2144(m, t)
	a = m.M
j:
	f = e
	g = d
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bn
	if bn != 0 {
		goto k
	}
	Fn2144(m, y)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto l
	}
	Fn2144(m, g)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto m
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto m
	}
	Fn2144(m, c)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto n
	}
	Fn2144(m, f)
	a = m.M
n:
	m.G0 = b + 48
	return
K:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cE = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if X == cE {
		goto w
	}
	cF = Fn4769(m, X)
	a = m.M
	if cF == 0 {
		goto w
	}
	cG = *(*int32)(unsafe.Add(a, uint32(X+8)))
	Fn4767(m, cG)
	a = m.M
w:
	cH = Fn4724(m)
	a = m.M
	if cH < 0 {
		goto L
	}
	bv = cD
M:
	Fn12462(m, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cz = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	if W == cz {
		goto x
	}
	cA = Fn4769(m, W)
	a = m.M
	if cA == 0 {
		goto x
	}
	cB = *(*int32)(unsafe.Add(a, uint32(W+8)))
	Fn4767(m, cB)
	a = m.M
x:
	cC = Fn4724(m)
	a = m.M
	if cC < 0 {
		goto N
	}
	bu = cy
O:
	Fn12462(m, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	A = bB
	goto q
B:
	if c == 0 {
		bA = Fn1822(m, z, af, 0)
		a = m.M
		A = bA >> 31
		goto q
	}
	bB = Fn1807(m, z, af, c)
	a = m.M
	goto P
Q:
	C = bF
	goto r
C:
	if d == 0 {
		bE = Fn1822(m, B, ak, 0)
		a = m.M
		C = bE >> 31
		goto r
	}
	bF = Fn1807(m, B, ak, d)
	a = m.M
	goto Q
R:
	E = bJ
	goto s
D:
	if c == 0 {
		bI = Fn1822(m, D, ap, 0)
		a = m.M
		E = bI >> 31
		goto s
	}
	bJ = Fn1807(m, D, ap, c)
	a = m.M
	goto R
S:
	G = bN
	goto t
E:
	if e == 0 {
		bM = Fn1822(m, F, au, 0)
		a = m.M
		G = bM >> 31
		goto t
	}
	bN = Fn1807(m, F, au, e)
	a = m.M
	goto S
F:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+8)))
	aB = *(*int32)(unsafe.Add(a, uint32(bW+3840)))
	if aB == 0 {
		*(*int32)(unsafe.Add(a, uint32(H))) = 0
		I = bU
		goto u
	}
	bX = Fn1799(m, aB, az, H)
	a = m.M
	I = bX
	goto u
G:
	aH = aG
	goto H
v:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aR == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	u = Fn859(m, aR, b+28, 3, 0)
	a = m.M
	if u != 0 {
		goto U
	}
	b7 = Fn4845(m, b+44)
	a = m.M
	if b7 != 0 {
		goto K
	}
	aS = l0 + 88
	h = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[48]))
	b9 = Fn12620(m, b8)
	a = m.M
	ca = m.G0
	aU = 16
	N = ca - aU
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aT
	cb = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn5016(m, 20299796, cb, 17056519, aT)
	a = m.M
	m.G0 = N + aU
	cc = m.G0
	i = cc - 16
	m.G0 = i
	cd = Fn5009(m, 20299796, i+12)
	a = m.M
	if -1 < cd {
		goto V
	}
	v = Fn4125(m)
	a = m.M
	Fn2143(m, h)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, _consts[45]))
	cf = Fn12646(m, 17054656, 16, 1, ce)
	a = m.M
	Fn2143(m, v)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto a
	}
	Fn2144(m, v)
	a = m.M
a:
	m.G0 = i + 16
	a1 = 0
	ci = m.G0
	a2 = 16
	Q = ci - a2
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a1
	cj = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn5016(m, 20299796, cj, 17056465, a1)
	a = m.M
	m.G0 = Q + a2
	ck = m.G0
	j = ck - 16
	m.G0 = j
	cl = Fn5009(m, 20299796, j+12)
	a = m.M
	if -1 < cl {
		goto W
	}
	w = Fn4125(m)
	a = m.M
	Fn2143(m, c)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, _consts[45]))
	cn = Fn12646(m, 17054656, 16, 1, cm)
	a = m.M
	Fn2143(m, w)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto b
	}
	Fn2144(m, w)
	a = m.M
b:
	m.G0 = j + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		f = e
		g = d
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba == 0 {
		bd = h
		goto y
	}
	f = e
	g = d
	goto d
J:
	K = 0
	b6 = m.G0
	aQ = 16
	L = b6 - aQ
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = K
	Fn4120(m, 16895738, K, K)
	a = m.M
	m.G0 = L + aQ
	goto v
T:
	be = 0
	cq = m.G0
	bf = 16
	T = cq - bf
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = be
	cr = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn5016(m, 20299796, cr, 17055317, be)
	a = m.M
	m.G0 = T + bf
	cs = m.G0
	k = cs - 16
	m.G0 = k
	ct = Fn5009(m, 20299796, k+12)
	a = m.M
	if -1 < ct {
		goto X
	}
	x = Fn4125(m)
	a = m.M
	Fn2143(m, c)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, _consts[45]))
	cv = Fn12646(m, 17054656, 16, 1, cu)
	a = m.M
	Fn2143(m, x)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bg {
		goto c
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bh
	if bh != 0 {
		goto c
	}
	Fn2144(m, x)
	a = m.M
c:
	m.G0 = k + 16
	f = e
	g = d
	goto d
y:
	Fn2144(m, bd)
	a = m.M
	f = e
	g = d
	goto d
U:
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		f = e
		g = d
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		f = e
		g = d
		goto d
	}
	bd = u
	goto y
V:
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if O == 0 {
		Fn2143(m, h)
		a = m.M
		cg = *(*int32)(unsafe.Add(a, _consts[45]))
		ch = Fn12646(m, 17054656, 16, 1, cg)
		a = m.M
		goto a
	}
	if O != 20198636 {
		goto Y
	}
	aX = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < aX {
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, _consts[43])) = aY
	if aY != 0 {
		goto a
	}
	Fn2144(m, 20198636)
	a = m.M
	goto a
Y:
	Fn4849(m, O, i, h, 0)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aZ {
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a0
	if a0 != 0 {
		goto a
	}
	Fn2144(m, P)
	a = m.M
	goto a
W:
	R = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if R == 0 {
		Fn2143(m, c)
		a = m.M
		co = *(*int32)(unsafe.Add(a, _consts[45]))
		cp = Fn12646(m, 17054656, 16, 1, co)
		a = m.M
		goto b
	}
	if R != 20198636 {
		goto Z
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < a5 {
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, _consts[43])) = a6
	if a6 != 0 {
		goto b
	}
	Fn2144(m, 20198636)
	a = m.M
	goto b
Z:
	Fn4849(m, R, j, c, 0)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a8
	if a8 != 0 {
		goto b
	}
	Fn2144(m, S)
	a = m.M
	goto b
X:
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if U == 0 {
		Fn2143(m, c)
		a = m.M
		cw = *(*int32)(unsafe.Add(a, _consts[45]))
		cx = Fn12646(m, 17054656, 16, 1, cw)
		a = m.M
		goto c
	}
	if U != 20198636 {
		goto aa
	}
	bi = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < bi {
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, _consts[43])) = bj
	if bj != 0 {
		goto c
	}
	Fn2144(m, 20198636)
	a = m.M
	goto c
aa:
	Fn4849(m, U, k, c, 0)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bk {
		goto c
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bl
	if bl != 0 {
		goto c
	}
	Fn2144(m, V)
	a = m.M
	goto c
N:
	bu = 120
	goto O
L:
	bv = 120
	goto M
}
func Fn5177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn4337(m, l1, l0)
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
	b = 20309452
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
	aG = 20275248
	af = aF
	C = l0 + 12
	aH = 0
y:
	c = *(*int32)(unsafe.Add(a, uint32(C+-4)))
	D = Fn4337(m, l2, c)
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
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[49])))
	if K == bZ {
		goto A
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[49]))) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[50]))) = b1 + -1
	Fn2197(m, K)
	a = m.M
	h = K
B:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	base.MemoryFill(m, h+16, int32(0), int32(8))
	aZ = *(*int32)(unsafe.Add(a, _consts[3]))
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
	k = u<<4 + 20252432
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
	cq = Fn4336(m, l1, l0, b)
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
	Fn2144(m, b)
	a = m.M
r:
	cr = *(*int32)(unsafe.Add(a, _consts[1]))
	cs = Fn1132(m, cr)
	a = m.M
	return 0
w:
	if !(-1 < f) {
		Fn4147(m, 16960884, 40)
		a = m.M
		b = 0
		goto i
	}
	if 20 < uint32(f) {
		goto F
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[3]))
	A = bL + f<<3
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[13])))
	if B == bK {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[13]))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15]))) = bN + -1
	Fn2197(m, B)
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
	az = *(*int32)(unsafe.Add(a, _consts[3]))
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
	ax = Fn4137(m)
	a = m.M
	if ax != 0 {
		s = ax
		goto H
	}
	goto t
s:
	aw = Fn4222(m, 20216096, f)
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
	Fn2144(m, b)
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
	Fn2144(m, aa)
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
	Fn2144(m, Z)
	a = m.M
	goto a
x:
	bb = 20275248
	bc = 0
	an = aF
	P = l0 + 12
K:
	d = *(*int32)(unsafe.Add(a, uint32(P+-4)))
	if d == 17503524 {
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
	bo = Fn3050(m, d, bn, 0, 16809078, 0)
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
	if c != 17503524 {
		goto O
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[51]))
	if 1073741823 < aJ {
		e = aG
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = aJ + 1
	e = aG
u:
	bW = Fn4336(m, l2, c, e)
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
	Fn2144(m, e)
	a = m.M
v:
	bX = *(*int32)(unsafe.Add(a, _consts[1]))
	bY = Fn1132(m, bX)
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
	aV = Fn3050(m, c, aU, 0, 16809078, 0)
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
	aY = Fn4222(m, 20216096, 2)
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
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[13])))
	if N == b4 {
		goto W
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[13]))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[15]))) = b6 + -1
	Fn2197(m, N)
	a = m.M
	O = N
X:
	*(*int32)(unsafe.Add(a, uint32(O+12))) = u
	a6 = 8
	*(*int32)(unsafe.Add(a, uint32(O+a6))) = a6
	k = O
	goto g
V:
	j = Fn2372(m, 20)
	a = m.M
	if j != 0 {
		goto Y
	}
	b8 = Fn4137(m)
	a = m.M
	k = 0
	goto g
W:
	v = Fn2372(m, 16)
	a = m.M
	if v == 0 {
		b7 = Fn4137(m)
		a = m.M
		k = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = 20189268
	a5 = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < a5 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = a5 + 1
Z:
	Fn2197(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v+8))) = 1
	O = v
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20189268
	a7 = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < a7 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = a7 + 1
aa:
	Fn2197(m, j)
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
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[49])))
	if V == cf {
		goto ac
	}
	cg = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[49]))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[50]))) = ch + -1
	Fn2197(m, V)
	a = m.M
	n = V
ad:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = -1
	base.MemoryFill(m, n+16, int32(0), int32(8))
	br = *(*int32)(unsafe.Add(a, _consts[3]))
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
	q = x<<4 + 20252432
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
	bp = *(*int32)(unsafe.Add(a, _consts[51]))
	if 1073741823 < bp {
		T = bb
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = bp + 1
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
	bq = Fn4222(m, 20216096, 2)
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
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[13])))
	if X == ck {
		goto ak
	}
	cl = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[13]))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[15]))) = cm + -1
	Fn2197(m, X)
	a = m.M
	Y = X
al:
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = x
	by = 8
	*(*int32)(unsafe.Add(a, uint32(Y+by))) = by
	q = Y
	goto h
aj:
	p = Fn2372(m, 20)
	a = m.M
	if p != 0 {
		goto am
	}
	co = Fn4137(m)
	a = m.M
	q = 0
	goto h
ak:
	y = Fn2372(m, 16)
	a = m.M
	if y == 0 {
		cn = Fn4137(m)
		a = m.M
		q = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 20189268
	bx = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < bx {
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = bx + 1
an:
	Fn2197(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y+8))) = 1
	Y = y
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20189268
	bz = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < bz {
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = bz + 1
ao:
	Fn2197(m, p)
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
func Fn5514(m *base.Module, l0 int32) int32 {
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
	K = 20437008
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
	aS = *(*int32)(unsafe.Add(a, _consts[22]))
	aT = Fn4103(m, aS, 16923199, l)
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
	if R == 20198044 {
		goto j
	}
	aU = Fn2627(m, R, 20198044)
	a = m.M
	if aU != 0 {
		goto j
	}
	aV = Fn4136(m)
	a = m.M
	d = 0
u:
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(g))) = 16963920
		aX = 0
		aY = *(*int32)(unsafe.Add(a, _consts[37]))
		aZ = Fn4103(m, aY, 16944314, g)
		a = m.M
		c = aX
		goto a
	}
	S = l0 + 16
	n = *(*int32)(unsafe.Add(a, uint32(S)))
	x = 0
	T = 0
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	if p == T {
		goto v
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5]))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6]))) = a1 + -1
	Fn2197(m, p)
	a = m.M
	f = p
w:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 0
	V = *(*int32)(unsafe.Add(a, _consts[3]))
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
	Fn2144(m, n)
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
	b = Fn572(m, a5)
	a = m.M
	if b != 0 {
		goto A
	}
	h = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn4116(m, bc, 16962507)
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
	U = Fn4220(m, 20187664)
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
	bn = Fn4103(m, bl, 17032893, g+16)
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
	ak = 20198636
	al = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < al {
		i = ak
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = al + 1
	i = ak
m:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bj = Fn1567(m, bi, i)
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
	Fn2144(m, i)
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
	e = Fn3056(m, 4, bf, ah)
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
	an = Fn562(m, e)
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
	Fn2144(m, e)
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
	Fn2144(m, b)
	a = m.M
q:
	aI = 0
	by = Fn5516(m, l0, d, -2)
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
	Fn2144(m, b)
	a = m.M
	c = J
	goto a
F:
	bo = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bo != 0 {
		goto H
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn4116(m, bp, 16871977)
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
	bx = Fn5516(m, l0, d, bw)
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
	bv = Fn5516(m, l0, d, bu)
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
	bt = Fn5516(m, l0, d, bs)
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
func Fn6006(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bj, b, bk, aq, ar, bl, as, N, at, au, av, O, aw, ax, ay, bm int32
	var X, az, aA, P, z, Q, bn, R, Y, aB, aC, S, A, T, aD int32
	var c, g, aE, aF, q, aG, aH, bo, bp, bq, br, B, aI, r, s, t float64
	var j, aJ, aK, k, l, Z, aL, aM, aN, aO, C, aa, aP, D, ab, aQ float64
	var E, h, F, bs, bt, bu, G, bv, ac, e, u, v, w, n, aR, aS float64
	var o, p, ad, aT, aU, aV, aW, H, ae, aX, I, af, aY, U, bw, ag float64
	var aZ, d, V, a0, a1, a2, x, a3, a4, ah, a5, ai, y, a6, W, a7 float64
	var i, J, bx, by, bz, K, bA, aj, f, ak, al, a8, a9 float64
	var bB, bC, bD, bE, bF, bG, bH, bI, am, ba, bb, bc, bd, an, ao, be int64
	var bf, bg, L, bh, bi, ap int64
	_, _ = bm, bn
	bj = m.G0
	b = bj - 80
	m.G0 = b
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto t
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto u
	}
	bk = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = bk
	aE = base.F64_copysign(float64(1), c)
	if base.F64_eq(c, float64(0)) != 0 {
		goto v
	}
	if base.F64_eq(aE, float64(1)) != 0 {
		goto w
	}
	aq = 1
x:
	N = aq
c:
	q = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(q)<<1) {
		goto y
	}
	aG = base.F64_copysign(float64(1), q)
	if base.F64_eq(q, float64(0)) != 0 {
		goto z
	}
	if base.F64_eq(aG, float64(1)) != 0 {
		goto A
	}
	at = 1
B:
	O = at
d:
	aw = N*112 + 17577680 + O<<4
	bB = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
h:
	m.G0 = b + 80
	return
u:
	if base.F64_lt(c, float64(0)) == 0 {
		goto C
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	ax = b + 48
	ay = b + 32
	bo = *(*float64)(unsafe.Add(a, uint32(ay)))
	*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_neg(bo)
	bp = *(*float64)(unsafe.Add(a, uint32(ay)+8))
	*(*float64)(unsafe.Add(a, uint32(ax)+8)) = base.F64_neg(bp)
	bF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	Fn6006(m, b+64, b+16)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = bI
	bq = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_neg(bq)
	br = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_neg(br)
	goto h
t:
	bl = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = bl
	if base.F64_eq(c, c) != 0 {
		goto D
	}
	N = 6
	goto c
v:
	if base.F64_eq(aE, float64(1)) != 0 {
		goto E
	}
	ar = 2
F:
	N = ar
	goto c
w:
	aq = 4
	goto x
E:
	ar = 3
	goto F
D:
	aF = float64(1)
	if base.F64_eq(base.F64_copysign(aF, c), aF) != 0 {
		goto G
	}
	as = 0
H:
	N = as
	goto c
G:
	as = 5
	goto H
y:
	if base.F64_eq(q, q) != 0 {
		goto I
	}
	O = 6
	goto d
z:
	if base.F64_eq(aG, float64(1)) != 0 {
		goto J
	}
	au = 2
K:
	O = au
	goto d
A:
	at = 4
	goto B
J:
	au = 3
	goto K
I:
	aH = float64(1)
	if base.F64_eq(base.F64_copysign(aH, q), aH) != 0 {
		goto L
	}
	av = 0
M:
	O = av
	goto d
L:
	av = 5
	goto M
C:
	if base.F64_gt(c, float64(6.703903964971298e+153)) != 0 {
		goto N
	}
	B = base.F64_abs(g)
	if base.F64_gt(B, float64(6.703903964971298e+153)) == 0 {
		goto O
	}
N:
	aI = float64(0.5)
	r = base.F64_abs(base.F64_mul(c, aI))
	s = base.F64_abs(base.F64_mul(g, aI))
	bm = base.B2i32(uint64(base.I64_reinterpret_f64(r)) < uint64(base.I64_reinterpret_f64(s)))
	if uint64(base.I64_reinterpret_f64(r)) < uint64(base.I64_reinterpret_f64(s)) {
		goto P
	}
	t = s
Q:
	am = base.I64_reinterpret_f64(t)
	ba = int64(uint64(am) >> 52)
	if ba == 2047 {
		aQ = t
		goto i
	}
	if uint64(base.I64_reinterpret_f64(r)) < uint64(base.I64_reinterpret_f64(s)) {
		goto R
	}
	j = r
S:
	if base.B2i32(am == 0) == 0 {
		goto T
	}
	E = j
e:
	ak = base.F64_div(base.F64_div(base.F64_mul(c, float64(0.25)), E), E)
	al = base.F64_copysign(float64(1.5707963267948966), g)
j:
	aD = 0
	a8 = ak
	a9 = al
U:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = a9
	*(*float64)(unsafe.Add(a, uint32(l0))) = a8
	*(*int32)(unsafe.Add(a, _consts[52])) = aD
	goto h
O:
	if base.F64_ne(c, float64(1)) != 0 {
		goto k
	}
	if base.F64_lt(B, float64(1.4916681462400413e-154)) == 0 {
		goto k
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto V
	}
	aD = 18
	a8 = math.Float64frombits(uint64(0x7ff0000000000000))
	a9 = g
	goto U
i:
	E = aQ
	goto e
P:
	t = r
	goto Q
R:
	j = s
	goto S
T:
	bb = base.I64_reinterpret_f64(j)
	bc = int64(uint64(bb) >> 52)
	if bc == 2047 {
		E = j
		goto e
	}
	if !(base.I32_wrap_i64(bc)-base.I32_wrap_i64(ba) < 65) {
		E = base.F64_add(r, s)
		goto e
	}
	if uint64(bb) < 6908521828386340864 {
		goto W
	}
	aJ = float64(1.90109156629516e-211)
	k = base.F64_mul(t, aJ)
	l = base.F64_mul(j, aJ)
	Z = float64(5.260135901548374e+210)
l:
	aL = base.F64_mul(l, l)
	aM = base.F64_mul(k, k)
	aN = float64(1.34217729e+08)
	aO = base.F64_mul(k, aN)
	C = base.F64_add(aO, base.F64_sub(k, aO))
	aa = base.F64_sub(k, C)
	aP = base.F64_mul(l, aN)
	D = base.F64_add(aP, base.F64_sub(l, aP))
	ab = base.F64_sub(l, D)
	aQ = base.F64_mul(Z, base.F64_sqrt(base.F64_add(aL, base.F64_add(aM, base.F64_add(base.F64_add(base.F64_mul(aa, aa), base.F64_add(base.F64_mul(base.F64_add(C, C), aa), base.F64_sub(base.F64_mul(C, C), aM))), base.F64_add(base.F64_mul(ab, ab), base.F64_add(base.F64_mul(base.F64_add(D, D), ab), base.F64_sub(base.F64_mul(D, D), aL))))))))
	goto i
W:
	if 2580562586483294207 < uint64(am) {
		k = t
		l = j
		Z = float64(1)
		goto l
	}
	aK = float64(5.260135901548374e+210)
	k = base.F64_mul(t, aK)
	l = base.F64_mul(j, aK)
	Z = float64(1.90109156629516e-211)
	goto l
k:
	ag = base.F64_sub(float64(1), c)
	aZ = base.F64_mul(g, g)
	d = base.F64_div(base.F64_mul(c, float64(4)), base.F64_add(base.F64_mul(ag, ag), aZ))
	if base.F64_eq(d, float64(0)) != 0 {
		a7 = d
		goto X
	}
	L = base.I64_reinterpret_f64(d)
	if 4601133429810003967 < L {
		goto Y
	}
	if uint64(L) < 13830554455654793216 {
		goto Z
	}
	if base.F64_eq(d, float64(-1)) != 0 {
		a6 = math.Float64frombits(uint64(0xfff0000000000000))
		goto m
	}
	W = base.F64_div(base.F64_sub(d, d), float64(0))
f:
	a7 = W
X:
	i = base.F64_mul(g, float64(-2))
	J = base.F64_sub(base.F64_mul(ag, base.F64_add(c, float64(1))), aZ)
	if base.F64_eq(J, J)&base.F64_eq(i, i) != 0 {
		goto aa
	}
	f = base.F64_add(i, J)
a:
	ak = base.F64_mul(a7, float64(0.25))
	al = base.F64_mul(f, float64(-0.5))
	goto j
V:
	h = float64(2)
	F = base.F64_neg(B)
	if base.F64_eq(F, F)&base.F64_eq(h, h) != 0 {
		goto ab
	}
	e = base.F64_add(h, F)
b:
	u = base.F64_abs(B)
	v = base.F64_abs(float64(2))
	bn = base.B2i32(uint64(base.I64_reinterpret_f64(u)) < uint64(base.I64_reinterpret_f64(v)))
	if uint64(base.I64_reinterpret_f64(u)) < uint64(base.I64_reinterpret_f64(v)) {
		goto ac
	}
	w = v
ad:
	ao = base.I64_reinterpret_f64(w)
	be = int64(uint64(ao) >> 52)
	if be == 2047 {
		aY = w
		goto n
	}
	if uint64(base.I64_reinterpret_f64(u)) < uint64(base.I64_reinterpret_f64(v)) {
		goto ae
	}
	n = u
af:
	if base.B2i32(ao == 0) == 0 {
		goto ag
	}
	U = n
g:
	bw = Fn12586(m, base.F64_div(base.F64_sqrt(B), base.F64_sqrt(U)))
	a = m.M
	ak = base.F64_neg(bw)
	al = base.F64_copysign(base.F64_mul(e, float64(0.5)), g)
	goto j
ab:
	bd = base.I64_reinterpret_f64(F)
	X = base.I32_wrap_i64(int64(uint64(bd) >> 32))
	az = base.I32_wrap_i64(bd)
	if X+-1072693248|az == 0 {
		bs = Fn12557(m, h)
		a = m.M
		e = bs
		goto b
	}
	aA = int32(uint32(X)>>30) & 2
	an = base.I64_reinterpret_f64(h)
	P = aA | base.I32_wrap_i64(int64(uint64(an)>>63))
	z = base.I32_wrap_i64(int64(uint64(an)>>32)) & 2147483647
	if z|base.I32_wrap_i64(an) != 0 {
		goto ah
	}
	switch P {
	default:
		ac = h
	case 2:
		goto ai
	case 3:
		goto aj
	}
o:
	e = ac
	goto b
ak:
	bv = *(*float64)(unsafe.Add(a, uint32(P<<3)+uint32(_consts[53])))
	ac = bv
	goto o
al:
	if z == 2146435072 {
		goto am
	}
	if uint32(z) <= uint32(Q+67108864) {
		goto an
	}
am:
	e = base.F64_copysign(float64(1.5707963267948966), h)
	goto b
aj:
	e = float64(-3.141592653589793)
	goto b
ai:
	e = float64(3.141592653589793)
	goto b
ah:
	Q = X & 2147483647
	if Q|az == 0 {
		e = base.F64_copysign(float64(1.5707963267948966), h)
		goto b
	}
	if Q != 2146435072 {
		goto al
	}
	if z != 2146435072 {
		goto ak
	}
	bt = *(*float64)(unsafe.Add(a, uint32(P<<3)+uint32(_consts[54])))
	e = bt
	goto b
an:
	if aA == 0 {
		goto ao
	}
	if uint32(z+67108864) < uint32(Q) {
		G = float64(0)
		goto ap
	}
ao:
	bu = Fn12557(m, base.F64_abs(base.F64_div(h, F)))
	a = m.M
	G = bu
ap:
	switch P {
	default:
		ac = G
		goto o
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
	}
	e = base.F64_add(base.F64_add(G, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto b
ar:
	e = base.F64_sub(float64(3.141592653589793), base.F64_add(G, float64(-1.2246467991473532e-16)))
	goto b
aq:
	e = base.F64_neg(G)
	goto b
n:
	U = aY
	goto g
ac:
	w = u
	goto ad
ae:
	n = v
	goto af
ag:
	bf = base.I64_reinterpret_f64(n)
	bg = int64(uint64(bf) >> 52)
	if bg == 2047 {
		U = n
		goto g
	}
	if !(base.I32_wrap_i64(bg)-base.I32_wrap_i64(be) < 65) {
		U = base.F64_add(u, v)
		goto g
	}
	if uint64(bf) < 6908521828386340864 {
		goto as
	}
	aR = float64(1.90109156629516e-211)
	o = base.F64_mul(w, aR)
	p = base.F64_mul(n, aR)
	ad = float64(5.260135901548374e+210)
p:
	aT = base.F64_mul(p, p)
	aU = base.F64_mul(o, o)
	aV = float64(1.34217729e+08)
	aW = base.F64_mul(o, aV)
	H = base.F64_add(aW, base.F64_sub(o, aW))
	ae = base.F64_sub(o, H)
	aX = base.F64_mul(p, aV)
	I = base.F64_add(aX, base.F64_sub(p, aX))
	af = base.F64_sub(p, I)
	aY = base.F64_mul(ad, base.F64_sqrt(base.F64_add(aT, base.F64_add(aU, base.F64_add(base.F64_add(base.F64_mul(ae, ae), base.F64_add(base.F64_mul(base.F64_add(H, H), ae), base.F64_sub(base.F64_mul(H, H), aU))), base.F64_add(base.F64_mul(af, af), base.F64_add(base.F64_mul(base.F64_add(I, I), af), base.F64_sub(base.F64_mul(I, I), aT))))))))
	goto n
as:
	if 2580562586483294207 < uint64(ao) {
		o = w
		p = n
		ad = float64(1)
		goto p
	}
	aS = float64(5.260135901548374e+210)
	o = base.F64_mul(w, aS)
	p = base.F64_mul(n, aS)
	ad = float64(1.90109156629516e-211)
	goto p
m:
	W = a6
	goto f
q:
	ah = base.F64_div(x, base.F64_add(x, float64(2)))
	a5 = base.F64_mul(x, base.F64_mul(x, float64(0.5)))
	ai = base.F64_mul(ah, ah)
	y = base.F64_mul(ai, ai)
	a6 = base.F64_add(base.F64_mul(a3, float64(0.6931471803691238)), base.F64_add(x, base.F64_sub(base.F64_add(base.F64_mul(ah, base.F64_add(a5, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(ai, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), a4), a5)))
	goto m
r:
	V = base.F64_add(d, float64(1))
	bh = base.I64_reinterpret_f64(V)
	R = base.I32_wrap_i64(int64(uint64(bh)>>32)) + 614242
	if 1129316351 < uint32(R) {
		a1 = float64(0)
		goto at
	}
	if 1074790399 < uint32(R) {
		goto au
	}
	a0 = base.F64_sub(d, base.F64_add(V, float64(-1)))
av:
	a1 = base.F64_div(a0, V)
at:
	a2 = base.F64_convert_i32_s(int32(uint32(R)>>20) + -1023)
	x = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(R&1048575+1072079006)<<32|bh&4294967295), float64(-1))
	a3 = a2
	a4 = base.F64_add(base.F64_mul(a2, float64(1.9082149292705877e-10)), a1)
	goto q
Y:
	if uint64(L) <= 9218868437227405311 {
		goto r
	}
	W = d
	goto f
Z:
	if !(2034237440 <= uint32(base.I32_wrap_i64(int64(uint64(L)>>31)))) {
		W = d
		goto f
	}
	if 13822319959671308288 <= uint64(L) {
		goto r
	}
	x = d
	a3 = float64(0)
	a4 = float64(0)
	goto q
au:
	a0 = base.F64_add(base.F64_sub(d, V), float64(1))
	goto av
aa:
	bi = base.I64_reinterpret_f64(J)
	Y = base.I32_wrap_i64(int64(uint64(bi) >> 32))
	aB = base.I32_wrap_i64(bi)
	if Y+-1072693248|aB == 0 {
		bx = Fn12557(m, i)
		a = m.M
		f = bx
		goto a
	}
	aC = int32(uint32(Y)>>30) & 2
	ap = base.I64_reinterpret_f64(i)
	S = aC | base.I32_wrap_i64(int64(uint64(ap)>>63))
	A = base.I32_wrap_i64(int64(uint64(ap)>>32)) & 2147483647
	if A|base.I32_wrap_i64(ap) != 0 {
		goto aw
	}
	switch S {
	default:
		aj = i
	case 2:
		goto ax
	case 3:
		goto ay
	}
s:
	f = aj
	goto a
az:
	bA = *(*float64)(unsafe.Add(a, uint32(S<<3)+uint32(_consts[53])))
	aj = bA
	goto s
aA:
	if A == 2146435072 {
		goto aB
	}
	if uint32(A) <= uint32(T+67108864) {
		goto aC
	}
aB:
	f = base.F64_copysign(float64(1.5707963267948966), i)
	goto a
ay:
	f = float64(-3.141592653589793)
	goto a
ax:
	f = float64(3.141592653589793)
	goto a
aw:
	T = Y & 2147483647
	if T|aB == 0 {
		f = base.F64_copysign(float64(1.5707963267948966), i)
		goto a
	}
	if T != 2146435072 {
		goto aA
	}
	if A != 2146435072 {
		goto az
	}
	by = *(*float64)(unsafe.Add(a, uint32(S<<3)+uint32(_consts[54])))
	f = by
	goto a
aC:
	if aC == 0 {
		goto aD
	}
	if uint32(A+67108864) < uint32(T) {
		K = float64(0)
		goto aE
	}
aD:
	bz = Fn12557(m, base.F64_abs(base.F64_div(i, J)))
	a = m.M
	K = bz
aE:
	switch S {
	default:
		aj = K
		goto s
	case 1:
		goto aF
	case 2:
		goto aG
	case 3:
	}
	f = base.F64_add(base.F64_add(K, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
aG:
	f = base.F64_sub(float64(3.141592653589793), base.F64_add(K, float64(-1.2246467991473532e-16)))
	goto a
aF:
	f = base.F64_neg(K)
	goto a
}
func Fn6011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a2, d, e, ao, a3, o, ap, aq, a4, X, a5, ar, a6, as, a7, q int32
	var Y, a8, a9, r, Z, ba, at, au, av, A, aw, ax, ay, B, az, bb int32
	var bc, s, aA, bd, aB, be, t, aa, bf, bg, u, ab, bh, v, aC, bi int32
	var aD, bj, w, ac, bk, bl, x, ad, bm, bn, bo, aE, C, ae, bp, bq int32
	var D, br, aF, p, aG, E int32
	var bs, bt, af, aH, aI, ag, ah, bu, aJ, ai, aj, bv, aK, bw, bx int64
	var by, bz, bA, b, c, bB, F, G, bC, bD, bE, bF, f, bG, H, I float64
	var bH, bI, bJ, bK, g, aL, aM, aN, aO, aP, aQ, bL, bM, J, K, aR float64
	var L, bN, bO, bP, aS, aT, aU, bQ, bR, y, ak, bS, bT, bU, bV, bW float64
	var aV, bX, aW, h, bY, N, O, bZ, b0, b1, b2, j, b3, P, Q, b4 float64
	var b5, b6, b7, k, b8, b9, ca, aX, aY, aZ, cb, cc, z, al, cd, ce float64
	var cf, cg, ch, a0, ci, a1, i, cj, R, S, ck, cl, cm, cn, l, co float64
	var T, U, cp, cq, cr, cs, n, am, an, V, W float64
	_, _ = bd, bi
	a2 = m.G0
	d = a2 - 32
	m.G0 = d
	e = d + 16
	ao = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ao == 20158236 {
		goto r
	}
	a3 = Fn2627(m, ao, 20158236)
	a = m.M
	if a3 == 0 {
		goto s
	}
r:
	bs = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bt
i:
	b = *(*float64)(unsafe.Add(a, uint32(d)+24))
	c = *(*float64)(unsafe.Add(a, uint32(d)+16))
	X = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = *(*int32)(unsafe.Add(a, uint32(a5+88)))
	if ar == X {
		as = X
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	as = a6
t:
	if as != 0 {
		E = X
		goto j
	}
	af = base.I64_reinterpret_f64(b)
	aH = base.I64_reinterpret_f64(c)
	if 18437736874454810623 < uint64(aH<<1) {
		goto u
	}
	if uint64(af<<1) <= 18437736874454810623 {
		goto v
	}
u:
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto n
	}
	aI = af & 9223372036854775807
	if base.B2i32(4503599627370494 < uint64(aI+-1))&base.B2i32(9214364837600034815 < uint64(aI+-4503599627370496)) != 0 {
		goto n
	}
	a7 = m.G0
	q = a7 - 16
	m.G0 = q
	Y = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < uint32(Y) {
		goto w
	}
	if uint32(Y) < 1045430272 {
		f = b
		goto a
	}
	bB = Fn12564(m, b, float64(0), 0)
	a = m.M
	f = bB
a:
	m.G0 = q + 16
	a9 = m.G0
	r = a9 - 16
	m.G0 = r
	Z = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < uint32(Z) {
		goto x
	}
	if uint32(Z) < 1044816030 {
		g = float64(1)
		goto b
	}
	bG = Fn12561(m, b, float64(0))
	a = m.M
	g = bG
b:
	m.G0 = r + 16
	if base.F64_gt(c, float64(0)) == 0 {
		goto y
	}
	aL = math.Float64frombits(uint64(0x7ff0000000000000))
	J = base.F64_copysign(aL, g)
	K = base.F64_copysign(aL, f)
o:
	if base.F64_ne(base.F64_abs(b), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		V = J
		W = K
		goto k
	}
	aR = math.Float64frombits(uint64(0xfff0000000000000))
	if base.F64_gt(c, aR)|base.F64_lt(c, aR) != 1 {
		V = J
		W = K
		goto k
	}
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = 18
	bc = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, bc, 16862517)
	a = m.M
	E = bb
j:
	m.G0 = d + 32
	return E
s:
	o = Fn974(m, l1)
	a = m.M
	if o == 0 {
		goto z
	}
	by = *(*float64)(unsafe.Add(a, uint32(o+16)))
	bz = *(*float64)(unsafe.Add(a, uint32(o+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto p
	}
	Fn2144(m, o)
	a = m.M
p:
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = by
	*(*float64)(unsafe.Add(a, uint32(e))) = bz
	goto i
z:
	a4 = Fn4117(m)
	a = m.M
	if a4 != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(e))) = -4616189618054758400
		goto i
	}
	bA = Fn1341(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(e))) = bA
	goto i
k:
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = W
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = V
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = aE
	*(*float64)(unsafe.Add(a, uint32(d))) = V
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = W
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[55])))
	if ae == aE {
		goto A
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[55]))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[56]))) = bq + -1
	p = ae
q:
	Fn2197(m, p)
	a = m.M
	bw = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(p+16))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(p+8))) = bx
	aG = p
B:
	E = aG
	goto j
v:
	if base.F64_gt(c, float64(708.3964185322641)) == 0 {
		goto C
	}
	L = base.F64_add(c, float64(-1))
	ag = base.I64_reinterpret_f64(L)
	s = base.I32_wrap_i64(int64(uint64(ag)>>52)) & 2047
	if 63 <= uint32(s+-969) {
		goto D
	}
	aA = s
E:
	bd = 0
	bP = *(*float64)(unsafe.Add(a, _consts[57]))
	aS = *(*float64)(unsafe.Add(a, _consts[58]))
	aT = base.F64_add(base.F64_mul(L, bP), aS)
	aU = base.F64_sub(aT, aS)
	bQ = *(*float64)(unsafe.Add(a, _consts[59]))
	bR = *(*float64)(unsafe.Add(a, _consts[60]))
	y = base.F64_add(base.F64_mul(aU, bQ), base.F64_add(base.F64_mul(aU, bR), L))
	ak = base.F64_mul(y, y)
	bS = *(*float64)(unsafe.Add(a, _consts[61]))
	bT = *(*float64)(unsafe.Add(a, _consts[62]))
	bU = *(*float64)(unsafe.Add(a, _consts[63]))
	bV = *(*float64)(unsafe.Add(a, _consts[64]))
	ah = base.I64_reinterpret_f64(aT)
	aB = base.I32_wrap_i64(ah) << 4 & 2032
	bW = *(*float64)(unsafe.Add(a, uint32(aB)+uint32(_consts[65])))
	aV = base.F64_add(base.F64_mul(base.F64_mul(ak, ak), base.F64_add(base.F64_mul(y, bS), bT)), base.F64_add(base.F64_mul(ak, base.F64_add(base.F64_mul(y, bU), bV)), base.F64_add(bW, y)))
	bu = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[66])))
	aJ = bu + ah<<45
	if aA != 0 {
		goto F
	}
	bX = Fn12575(m, aV, aJ, ah)
	a = m.M
	h = bX
c:
	be = m.G0
	t = be - 16
	m.G0 = t
	aa = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < uint32(aa) {
		goto G
	}
	if uint32(aa) < 1045430272 {
		j = b
		goto d
	}
	bY = Fn12564(m, b, float64(0), 0)
	a = m.M
	j = bY
d:
	m.G0 = t + 16
	bg = m.G0
	u = bg - 16
	m.G0 = u
	ab = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < uint32(ab) {
		goto H
	}
	if uint32(ab) < 1044816030 {
		k = float64(1)
		goto e
	}
	b3 = Fn12561(m, b, float64(0))
	a = m.M
	k = b3
e:
	m.G0 = u + 16
	am = base.F64_mul(base.F64_mul(h, k), float64(2.718281828459045))
	an = base.F64_mul(base.F64_mul(h, j), float64(2.718281828459045))
I:
	if base.F64_eq(base.F64_abs(am), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto J
	}
	if base.F64_ne(base.F64_abs(an), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		V = am
		W = an
		goto k
	}
J:
	bn = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = 68
	bo = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, bo, 16862776)
	a = m.M
	E = bn
	goto j
n:
	if 18437736874454810623 < uint64(aH<<1) {
		goto K
	}
	aN = base.F64_copysign(float64(1), c)
	if base.F64_eq(c, float64(0)) != 0 {
		goto L
	}
	if base.F64_eq(aN, float64(1)) != 0 {
		goto M
	}
	at = 1
N:
	A = at
l:
	if 18437736874454810623 < uint64(af<<1) {
		goto O
	}
	aP = base.F64_copysign(float64(1), b)
	if base.F64_eq(b, float64(0)) != 0 {
		goto P
	}
	if base.F64_eq(aP, float64(1)) != 0 {
		goto Q
	}
	aw = 1
R:
	B = aw
m:
	az = A*112 + 17579248 + B<<4
	bL = *(*float64)(unsafe.Add(a, uint32(az)+8))
	bM = *(*float64)(unsafe.Add(a, uint32(az)))
	J = bM
	K = bL
	goto o
w:
	if !(uint32(Y) < 2146435072) {
		f = base.F64_sub(b, b)
		goto a
	}
	a8 = Fn12563(m, b, q)
	a = m.M
	F = *(*float64)(unsafe.Add(a, uint32(q)+8))
	G = *(*float64)(unsafe.Add(a, uint32(q)))
	switch a8 & 3 {
	default:
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	}
	bC = Fn12564(m, G, F, 1)
	a = m.M
	f = bC
	goto a
U:
	bF = Fn12561(m, G, F)
	a = m.M
	f = base.F64_neg(bF)
	goto a
T:
	bE = Fn12564(m, G, F, 1)
	a = m.M
	f = base.F64_neg(bE)
	goto a
S:
	bD = Fn12561(m, G, F)
	a = m.M
	f = bD
	goto a
x:
	if !(uint32(Z) < 2146435072) {
		g = base.F64_sub(b, b)
		goto b
	}
	ba = Fn12563(m, b, r)
	a = m.M
	H = *(*float64)(unsafe.Add(a, uint32(r)+8))
	I = *(*float64)(unsafe.Add(a, uint32(r)))
	switch ba & 3 {
	default:
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	}
	bH = Fn12561(m, I, H)
	a = m.M
	g = bH
	goto b
X:
	bK = Fn12564(m, I, H, 1)
	a = m.M
	g = bK
	goto b
W:
	bJ = Fn12561(m, I, H)
	a = m.M
	g = base.F64_neg(bJ)
	goto b
V:
	bI = Fn12564(m, I, H, 1)
	a = m.M
	g = base.F64_neg(bI)
	goto b
y:
	aM = float64(0)
	J = base.F64_copysign(aM, g)
	K = base.F64_copysign(aM, f)
	goto o
K:
	if base.F64_eq(c, c) != 0 {
		goto Y
	}
	A = 6
	goto l
L:
	if base.F64_eq(aN, float64(1)) != 0 {
		goto Z
	}
	au = 2
aa:
	A = au
	goto l
M:
	at = 4
	goto N
Z:
	au = 3
	goto aa
Y:
	aO = float64(1)
	if base.F64_eq(base.F64_copysign(aO, c), aO) != 0 {
		goto ab
	}
	av = 0
ac:
	A = av
	goto l
ab:
	av = 5
	goto ac
O:
	if base.F64_eq(b, b) != 0 {
		goto ad
	}
	B = 6
	goto m
P:
	if base.F64_eq(aP, float64(1)) != 0 {
		goto ae
	}
	ax = 2
af:
	B = ax
	goto m
Q:
	aw = 4
	goto R
ae:
	ax = 3
	goto af
ad:
	aQ = float64(1)
	if base.F64_eq(base.F64_copysign(aQ, b), aQ) != 0 {
		goto ag
	}
	ay = 0
ah:
	B = ay
	goto m
ag:
	ay = 5
	goto ah
C:
	ai = base.I64_reinterpret_f64(c)
	v = base.I32_wrap_i64(int64(uint64(ai)>>52)) & 2047
	if 63 <= uint32(v+-969) {
		goto ai
	}
	aC = v
aj:
	bi = 0
	ca = *(*float64)(unsafe.Add(a, _consts[57]))
	aX = *(*float64)(unsafe.Add(a, _consts[58]))
	aY = base.F64_add(base.F64_mul(c, ca), aX)
	aZ = base.F64_sub(aY, aX)
	cb = *(*float64)(unsafe.Add(a, _consts[59]))
	cc = *(*float64)(unsafe.Add(a, _consts[60]))
	z = base.F64_add(base.F64_mul(aZ, cb), base.F64_add(base.F64_mul(aZ, cc), c))
	al = base.F64_mul(z, z)
	cd = *(*float64)(unsafe.Add(a, _consts[61]))
	ce = *(*float64)(unsafe.Add(a, _consts[62]))
	cf = *(*float64)(unsafe.Add(a, _consts[63]))
	cg = *(*float64)(unsafe.Add(a, _consts[64]))
	aj = base.I64_reinterpret_f64(aY)
	aD = base.I32_wrap_i64(aj) << 4 & 2032
	ch = *(*float64)(unsafe.Add(a, uint32(aD)+uint32(_consts[65])))
	a0 = base.F64_add(base.F64_mul(base.F64_mul(al, al), base.F64_add(base.F64_mul(z, cd), ce)), base.F64_add(base.F64_mul(al, base.F64_add(base.F64_mul(z, cf), cg)), base.F64_add(ch, z)))
	bv = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[66])))
	aK = bv + aj<<45
	if aC != 0 {
		goto ak
	}
	ci = Fn12575(m, a0, aK, aj)
	a = m.M
	i = ci
f:
	bj = m.G0
	w = bj - 16
	m.G0 = w
	ac = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < uint32(ac) {
		goto al
	}
	if uint32(ac) < 1045430272 {
		l = b
		goto g
	}
	cj = Fn12564(m, b, float64(0), 0)
	a = m.M
	l = cj
g:
	m.G0 = w + 16
	bl = m.G0
	x = bl - 16
	m.G0 = x
	ad = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < uint32(ad) {
		goto am
	}
	if uint32(ad) < 1044816030 {
		n = float64(1)
		goto h
	}
	co = Fn12561(m, b, float64(0))
	a = m.M
	n = co
h:
	m.G0 = x + 16
	am = base.F64_mul(i, n)
	an = base.F64_mul(i, l)
	goto I
D:
	if !(969 <= uint32(s)) {
		h = float64(1)
		goto c
	}
	if uint32(s) < 1033 {
		aA = 0
		goto E
	}
	if ag == -4503599627370496 {
		h = float64(0)
		goto c
	}
	if s == 2047 {
		h = base.F64_add(L, float64(1))
		goto c
	}
	if !(-1 < ag) {
		bN = Fn12572(m, 0)
		a = m.M
		h = bN
		goto c
	}
	bO = Fn12573(m, 0)
	a = m.M
	h = bO
	goto c
F:
	aW = base.F64_reinterpret_i64(aJ)
	h = base.F64_add(base.F64_mul(aW, aV), aW)
	goto c
G:
	if !(uint32(aa) < 2146435072) {
		j = base.F64_sub(b, b)
		goto d
	}
	bf = Fn12563(m, b, t)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(t)+8))
	O = *(*float64)(unsafe.Add(a, uint32(t)))
	switch bf & 3 {
	default:
	case 1:
		goto an
	case 2:
		goto ao
	case 3:
		goto ap
	}
	bZ = Fn12564(m, O, N, 1)
	a = m.M
	j = bZ
	goto d
ap:
	b2 = Fn12561(m, O, N)
	a = m.M
	j = base.F64_neg(b2)
	goto d
ao:
	b1 = Fn12564(m, O, N, 1)
	a = m.M
	j = base.F64_neg(b1)
	goto d
an:
	b0 = Fn12561(m, O, N)
	a = m.M
	j = b0
	goto d
H:
	if !(uint32(ab) < 2146435072) {
		k = base.F64_sub(b, b)
		goto e
	}
	bh = Fn12563(m, b, u)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(u)+8))
	Q = *(*float64)(unsafe.Add(a, uint32(u)))
	switch bh & 3 {
	default:
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
		goto as
	}
	b4 = Fn12561(m, Q, P)
	a = m.M
	k = b4
	goto e
as:
	b7 = Fn12564(m, Q, P, 1)
	a = m.M
	k = b7
	goto e
ar:
	b6 = Fn12561(m, Q, P)
	a = m.M
	k = base.F64_neg(b6)
	goto e
aq:
	b5 = Fn12564(m, Q, P, 1)
	a = m.M
	k = base.F64_neg(b5)
	goto e
ai:
	if !(969 <= uint32(v)) {
		i = float64(1)
		goto f
	}
	if uint32(v) < 1033 {
		aC = 0
		goto aj
	}
	if ai == -4503599627370496 {
		i = float64(0)
		goto f
	}
	if v == 2047 {
		i = base.F64_add(c, float64(1))
		goto f
	}
	if !(-1 < ai) {
		b8 = Fn12572(m, 0)
		a = m.M
		i = b8
		goto f
	}
	b9 = Fn12573(m, 0)
	a = m.M
	i = b9
	goto f
ak:
	a1 = base.F64_reinterpret_i64(aK)
	i = base.F64_add(base.F64_mul(a1, a0), a1)
	goto f
al:
	if !(uint32(ac) < 2146435072) {
		l = base.F64_sub(b, b)
		goto g
	}
	bk = Fn12563(m, b, w)
	a = m.M
	R = *(*float64)(unsafe.Add(a, uint32(w)+8))
	S = *(*float64)(unsafe.Add(a, uint32(w)))
	switch bk & 3 {
	default:
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	}
	ck = Fn12564(m, S, R, 1)
	a = m.M
	l = ck
	goto g
av:
	cn = Fn12561(m, S, R)
	a = m.M
	l = base.F64_neg(cn)
	goto g
au:
	cm = Fn12564(m, S, R, 1)
	a = m.M
	l = base.F64_neg(cm)
	goto g
at:
	cl = Fn12561(m, S, R)
	a = m.M
	l = cl
	goto g
am:
	if !(uint32(ad) < 2146435072) {
		n = base.F64_sub(b, b)
		goto h
	}
	bm = Fn12563(m, b, x)
	a = m.M
	T = *(*float64)(unsafe.Add(a, uint32(x)+8))
	U = *(*float64)(unsafe.Add(a, uint32(x)))
	switch bm & 3 {
	default:
	case 1:
		goto aw
	case 2:
		goto ax
	case 3:
		goto ay
	}
	cp = Fn12561(m, U, T)
	a = m.M
	n = cp
	goto h
ay:
	cs = Fn12564(m, U, T, 1)
	a = m.M
	n = cs
	goto h
ax:
	cr = Fn12561(m, U, T)
	a = m.M
	n = base.F64_neg(cr)
	goto h
aw:
	cq = Fn12564(m, U, T, 1)
	a = m.M
	n = base.F64_neg(cq)
	goto h
A:
	D = Fn2372(m, 24)
	a = m.M
	if D == 0 {
		br = Fn4137(m)
		a = m.M
		aG = br
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 20158236
	aF = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < aF {
		p = D
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = aF + 1
	p = D
	goto q
}
func Fn6038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, aQ, b, aR, ad, ae, k, af, ag, E, ah, aS, aT, ai, aU, aj int32
	var F, e, ak, al, aV, aW, aX, G, aY, am, H, aZ, c, I, a0, a1 int32
	var an, J, ao, ap, aq, ar, K, as, v, g, L, N, l, O, at, a2 int32
	var h, au, n, a3, av, aw, P, ax, w, x, Q, ay, az, aA, aB, aC int32
	var o, p, aD, y, aE, aF, z, q, R, S, r, T, aG, a4, d, U int32
	var aH, a5, aI, V, aJ, aK, W, a6, aL, aM, X, Y, i, j, Z, A int32
	var B, a7, a8, a9, ba, aN, s, t, aO, C, aP, D, bb, aa, bc, bd int32
	var ab, be, f, bf int32
	var u int64
	_ = aW
	ac = 0
	aQ = m.G0
	b = aQ - 64
	m.G0 = b
	if l3 == ac {
		ad = ac
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	ad = aR
k:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	if l1 == ae {
		goto b
	}
	if l2 != 1 {
		goto b
	}
	if l3 == 0 {
		E = l1
		goto l
	}
b:
	k = 0
	af = 1
	ag = Fn4244(m, l1, l2, k, l3, 20447716, af, af, k, k, b+56)
	a = m.M
	if ag == k {
		f = k
		goto a
	}
	E = ag
l:
	ah = 0
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	aT = Fn516(m, aS, b+8, ah)
	a = m.M
	if aT != 0 {
		f = ah
		goto a
	}
	if ad+l2 == 1 {
		F = 0
		goto m
	}
	ai = 0
	aU = *(*int32)(unsafe.Add(a, uint32(E+4)))
	aj = Fn2163(m, aU)
	a = m.M
	if aj < ai {
		f = ai
		goto a
	}
	F = aj
m:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e < 46 {
		goto n
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if al == 20198044 {
		goto c
	}
	aV = Fn2627(m, al, 20198044)
	a = m.M
	if aV != 0 {
		goto c
	}
	aW = Fn4136(m)
	a = m.M
	G = 0
o:
	if G == 0 {
		f = ak
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	Fn4116(m, aY, 16934924)
	a = m.M
	f = ak
a:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bf == 0 {
		goto p
	}
	Fn515(m, b+8)
	a = m.M
p:
	m.G0 = b + 64
	return f
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = 2
	aZ = base.I32_div_s(e+H, int32(3))
	c = Fn743(m, aZ<<(uint(H)%32)|H, 0)
	a = m.M
	if c != 0 {
		goto q
	}
	f = 0
	goto a
c:
	aX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	G = aX
	goto o
q:
	I = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if I == 0 {
		an = c
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if a0 == 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(I+20)))
	J = a1
s:
	ao = e + 32
	if e != 0 {
		goto t
	}
	ap = 96
u:
	if F != 0 {
		goto v
	}
	aq = ao
w:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aq)
	ar = 1
	K = J + ar
	if e < ar {
		D = K
		goto e
	}
	if F == 0 {
		goto x
	}
	as = 0
	v = am
	g = K
	L = as
	N = 1
	l = as
	O = e
f:
	at = L << 8
	if N&1 == 0 {
		h = at
		goto y
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	h = at | a2
y:
	au = l + 8
	if -2 <= l {
		goto z
	}
	o = g
	p = au
g:
	aD = v + 1
	y = O + -1
	aE = base.B2i32(0 < y)
	if 0 < y {
		v = aD
		g = o
		L = h
		N = aE
		l = p
		O = y
		goto f
	}
	if p != 0 {
		v = aD
		g = o
		L = h
		N = aE
		l = p
		O = y
		goto f
	}
	D = o
e:
	bb = 10
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(bb)
	aa = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if aa == 0 {
		ab = c
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if bc == 0 {
		goto A
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aa+20)))
	ab = bd
h:
	be = Fn744(m, c, D+1-ab)
	a = m.M
	f = be
	goto a
d:
	J = an
	goto s
r:
	an = I + 16
	goto d
t:
	ap = ao
	goto u
v:
	aq = ap
	goto w
x:
	aF = 0
	z = am
	q = K
	R = 1
	S = aF
	r = aF
	T = e
i:
	aG = S << 8
	if R&1 == 0 {
		d = aG
		goto B
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	d = aG | a4
B:
	U = r + 8
	if -2 <= r {
		goto C
	}
	s = q
	t = U
j:
	aO = z + 1
	C = T + -1
	aP = base.B2i32(0 < C)
	if 0 < C {
		z = aO
		q = s
		R = aP
		S = d
		r = t
		T = C
		goto i
	}
	if t != 0 {
		z = aO
		q = s
		R = aP
		S = d
		r = t
		T = C
		goto i
	}
	D = s
	goto e
z:
	n = l + 2
	a3 = base.I32_div_u_s(n, int32(6))
	if a3&1 != 0 {
		P = g
		ax = au
		goto D
	}
	av = int32(uint32(h)>>(uint(n)%32)) & 63
	if av != 0 {
		goto E
	}
	aw = 96
F:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aw)
	P = g + 1
	ax = n
D:
	if uint32(n) < 6 {
		o = P
		p = n
		goto g
	}
	w = P
	x = ax
G:
	Q = x + -12
	ay = int32(uint32(h)>>(uint(Q)%32)) & 63
	if ay != 0 {
		goto H
	}
	az = 96
I:
	*(*uint8)(unsafe.Add(a, uint32(w+1))) = uint8(az)
	aA = int32(uint32(h)>>(uint(x+-6)%32)) & 63
	if aA != 0 {
		goto J
	}
	aB = 96
K:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aB)
	aC = w + 2
	if 17 < x {
		w = aC
		x = Q
		goto G
	}
	o = aC
	p = Q
	goto g
E:
	aw = av + 32
	goto F
H:
	az = ay + 32
	goto I
J:
	aB = aA + 32
	goto K
C:
	aH = r + 2
	a5 = base.I32_div_u_s(aH, int32(6))
	aI = (a5 + 1) & 3
	if aI != 0 {
		goto L
	}
	X = q
	Y = U
M:
	if uint32(aH) < 18 {
		s = X
		t = Y
		goto j
	}
	i = X
	j = Y
N:
	Z = j + -24
	A = 63
	B = 32
	a7 = int32(uint32(d)>>(uint(Z)%32))&A + B
	*(*uint8)(unsafe.Add(a, uint32(i+3))) = uint8(a7)
	a8 = int32(uint32(d)>>(uint(j+-18)%32))&A + B
	*(*uint8)(unsafe.Add(a, uint32(i+2))) = uint8(a8)
	a9 = int32(uint32(d)>>(uint(j+-12)%32))&A + B
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(a9)
	ba = int32(uint32(d)>>(uint(j+-6)%32))&A + B
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ba)
	aN = i + 4
	if 29 < j {
		i = aN
		j = Z
		goto N
	}
	s = aN
	t = Z
	goto j
L:
	V = q
	aJ = aI
	aK = U
O:
	W = aK + -6
	a6 = int32(uint32(d)>>(uint(W)%32))&63 + 32
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(a6)
	aL = V + 1
	aM = aJ + -1
	if aM != 0 {
		V = aL
		aJ = aM
		aK = W
		goto O
	}
	X = aL
	Y = W
	goto M
A:
	ab = aa + 16
	goto h
}
func Fn6269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aQ, b, i, J, K, L, aR, aS, aT, aU, N, aV, r, aW, O, P int32
	var aX, aY, aZ, a0, a1, j, a2, a3, a4, Q, a5, R, k, S, T, v int32
	var a6, U, a7, V, W, X, a8, w, Y, a9, g, ba, l, bb, e, Z int32
	var aa, n, bc, ab, ac, o, bd, ad, ae, p, be, af, ag, bf, ah, ai int32
	var aj, bg, ak, x, bh, d, al, s, bi, am, y, z, an, ao, ap, A int32
	var aq, bj, ar, B, C, bk, as, f, bl, bm, at, au, bn, bo, bp, bq int32
	var av, aw, ax, ay, h, D, E, az, aA, br, F, G, bs, aB, bt, aC int32
	var q, t, aD, aE, u, aF, aG, bu, aH, bv, bw, aI, aJ, aK, aL, aM int32
	var H, bx, by, I, aN, bz, bA, c int32
	var aO, aP, bB, bC int64
	_, _, _ = a0, bm, bq
	aQ = m.G0
	b = aQ - 48
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	if l3 != 1 {
		goto i
	}
	if l4 == 0 {
		L = l2
		goto q
	}
i:
	i = 0
	J = 1
	K = Fn4244(m, l2, l3, i, l4, 20456660, J, J, i, i, b+40)
	a = m.M
	if K == i {
		c = i
		goto a
	}
	L = K
q:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aR == 0 {
		goto r
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, aT, 16868560)
	a = m.M
	c = aS
a:
	m.G0 = b + 48
	return c
r:
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	aV = m.G0
	r = aV - 16
	m.G0 = r
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if aW&2 != 0 {
		goto s
	}
	P = 16917258
t:
	aX = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[22]))
	a0 = Fn4103(m, aZ, P, r)
	a = m.M
	j = aY
u:
	m.G0 = r + 16
	a2 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	a3 = Fn2158(m, aU, a2, b+44)
	a = m.M
	if a3 < 0 {
		c = N
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a4 == 0 {
		goto v
	}
	Q = l0 + 8
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = Fn8300(m, a5, 2048)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if R != 0 {
		goto x
	}
	if k == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
d:
	v = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, uint32(a6+88)))
	if U == v {
		V = v
		goto y
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = a7
y:
	if V != 0 {
		c = v
		goto a
	}
	W = l0 + 8
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X != 0 {
		goto z
	}
	w = 41
A:
	Y = *(*int32)(unsafe.Add(a, uint32(W)))
	aO = Fn8309(m, Y)
	a = m.M
	aP = Fn8311(m, Y)
	a = m.M
	a9 = m.G0
	g = a9 - 32
	m.G0 = g
	ba = Fn8315(m, w)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g+16))) = aP
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	l = Fn3070(m, 16786889, g)
	a = m.M
	if l == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j+4)))
	e = Fn862(m, bb, l)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto j
	}
	Fn2144(m, l)
	a = m.M
j:
	if e == 0 {
		goto c
	}
	n = Fn1648(m, w)
	a = m.M
	if n == 0 {
		goto b
	}
	bc = Fn2171(m, e, 20286924, n)
	a = m.M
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
	if bc == -1 {
		goto b
	}
	o = Fn1650(m, aO)
	a = m.M
	if o == 0 {
		goto b
	}
	bd = Fn2170(m, e, 16876008, o)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto l
	}
	Fn2144(m, o)
	a = m.M
l:
	if bd == -1 {
		goto b
	}
	p = Fn1650(m, aP)
	a = m.M
	if p == 0 {
		goto b
	}
	be = Fn2170(m, e, 16796873, p)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto m
	}
	Fn2144(m, p)
	a = m.M
m:
	if be == -1 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Fn4111(m, bf, e)
	a = m.M
b:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
c:
	m.G0 = g + 32
	c = 0
	goto a
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(O+12)))
	j = a1
	goto u
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if O != 0 {
		goto B
	}
	P = 16923433
	goto t
v:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, bA, 16913287)
	a = m.M
	c = bz
	goto a
C:
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if u == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto e
	}
	Fn2144(m, u)
	a = m.M
e:
	bu = Fn4117(m)
	a = m.M
	if bu != 0 {
		I = 0
		goto f
	}
	if G != 0 {
		goto D
	}
	aH = l0 + 8
	bv = *(*int32)(unsafe.Add(a, uint32(aH)))
	bw = Fn8306(m, bv)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	bB = Fn8309(m, aI)
	a = m.M
	bC = Fn8311(m, aI)
	a = m.M
	aJ = 0
	Fn6270(m, j, bw, bB, bC, aJ)
	a = m.M
	aN = aJ
E:
	c = aN
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2048
	aj = b + 32
	bg = m.G0
	ak = 16
	x = bg - ak
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aj
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn868(m, bh, k, 16898522, aj)
	a = m.M
	m.G0 = x + ak
	if d == 0 {
		goto g
	}
	al = d + 4
	s = *(*int32)(unsafe.Add(a, uint32(al)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if bi&8 == 0 {
		goto F
	}
	as = d + 16
G:
	f = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if f < 2049 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2048
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	bl = *(*int32)(unsafe.Add(a, _consts[17]))
	bm = Fn4103(m, bl, 16951789, b)
	a = m.M
I:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto g
	}
	aw = -1
	ax = av + aw
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto g
	}
	ay = aw
J:
	Fn2144(m, d)
	a = m.M
	h = ay
n:
	if -1 < h {
		goto K
	}
g:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < az {
		c = D
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aA
	if aA != 0 {
		c = D
		goto a
	}
	Fn2144(m, E)
	a = m.M
	c = D
	goto a
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(X+304)))
	w = a8
	goto A
K:
	br = *(*int32)(unsafe.Add(a, uint32(Q)))
	F = 0
	G = Fn8301(m, br, h, base.B2i32(h == F))
	a = m.M
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = *(*int32)(unsafe.Add(a, uint32(bs+88)))
	if aB == F {
		aC = F
		goto L
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	aC = bt
L:
	if aC == 0 {
		goto M
	}
	q = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if t == q {
		c = q
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		c = q
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		c = q
		goto a
	}
	Fn2144(m, t)
	a = m.M
	c = q
	goto a
N:
	bn = *(*int32)(unsafe.Add(a, uint32(al)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int32)(unsafe.Add(a, _consts[22]))
	bq = Fn4103(m, bp, 17026874, b+16)
	a = m.M
	goto I
F:
	if s == 20152128 {
		goto O
	}
	am = 20152128
	y = *(*int32)(unsafe.Add(a, uint32(s+172)))
	if y != 0 {
		goto P
	}
	z = s
Q:
	if z != am {
		goto R
	}
	C = 1
o:
	if C == 0 {
		goto N
	}
O:
	bk = *(*int32)(unsafe.Add(a, uint32(d+20)))
	as = bk
	goto G
h:
	C = B
	goto o
P:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if ap < 1 {
		B = ao
		goto h
	}
	A = y + 16
	aq = ap
S:
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	if bj == am {
		goto T
	}
	ar = aq + -1
	if ar == 0 {
		B = ao
		goto h
	}
	A = A + 4
	aq = ar
	goto S
U:
	B = 0
	goto h
R:
	an = *(*int32)(unsafe.Add(a, uint32(z+128)))
	if an != 0 {
		z = an
		goto Q
	}
	goto U
T:
	C = 1
	goto o
H:
	if f == 0 {
		goto V
	}
	base.MemoryCopy(m, R, as, f)
V:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		h = f
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au == 0 {
		ay = f
		goto J
	}
	h = f
	goto n
M:
	if h == 0 {
		goto W
	}
	if G != 0 {
		goto w
	}
W:
	goto C
f:
	aN = I
	goto E
D:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aK == 0 {
		goto p
	}
	aL = l0 + 40
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM == 0 {
		goto p
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = H
	bx = Fn6206(m, l0, aK, aM)
	a = m.M
	if bx < H {
		I = H
		goto f
	}
p:
	by = Fn1648(m, G)
	a = m.M
	I = by
	goto f
}
func Fn6388(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, a0, i, a1, J, a2, K, b, a3, a4, r, s, a5, a6, L, f int32
	var N, O, P, Q, R, y, S, a7, T, a8, c, U, V, W, X, p int32
	var a9, e, Y, Z, aa, ab, d, ba, t, bb, u, bc, ac, v, bd, z int32
	var k, ad, ae, af, ag, A, ah, ai, aj, B, ak, al, be, q, am, j int32
	var an, ao, ap, aq, ar, as, C, bf, bg, bh, at, au, bi, D, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, g, aE, bj, aF, bk, bl, bm, aG, bn int32
	var w, x, bo, bp, aH, h, aI, aJ, aK, aL, aM, E, aN, bq, aO, br int32
	var F, bs, aP, G, aQ, bt, aR, H, bu, bv, l, n, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, o int32
	I = 0
	a0 = m.G0
	i = a0 - 16
	m.G0 = i
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(a1+88)))
	if J == I {
		K = I
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = a2
p:
	if K != 0 {
		goto a
	}
	b = Fn6404(m, l0, l1)
	a = m.M
	if b == 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a3 != 0 {
		goto q
	}
	g = 0
e:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bj = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	aF = 60
	bk = *(*int32)(unsafe.Add(a, uint32(l0+aF)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+aF)))
	if bj != bl {
		goto r
	}
	bm = Fn6325(m, aE, b, g)
	a = m.M
	l = bm
	n = g
g:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	if n == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		goto f
	}
	Fn2144(m, n)
	a = m.M
f:
	if l == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX == 0 {
		o = l
		goto b
	}
a:
	m.G0 = i + 16
	return
b:
	Fn2144(m, o)
	a = m.M
	goto a
q:
	a4 = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[25])))
	if s == a4 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[25]))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[26]))) = a6 + -1
	Fn2197(m, s)
	a = m.M
	f = s
t:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = *(*int32)(unsafe.Add(a, uint32(O+3836)))
	Q = P + 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	y = f + -8
	*(*int32)(unsafe.Add(a, uint32(R))) = y
	S = f + -4
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R | a7&3
	*(*int32)(unsafe.Add(a, uint32(f+28))) = N
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+8))) = N
	T = O + 3824
	a8 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = P
	*(*int32)(unsafe.Add(a, uint32(Q))) = y
	c = f
u:
	if c == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if U == 0 {
		g = c
		goto e
	}
	X = U
	p = l2 + 4
w:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a9 == 0 {
		g = c
		goto e
	}
	e = Fn6404(m, l0, X)
	a = m.M
	if e != 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto i
	}
	Fn2144(m, c)
	a = m.M
i:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab == 0 {
		o = b
		goto b
	}
	goto a
v:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W == 0 {
		o = b
		goto b
	}
	goto a
s:
	L = Fn4220(m, 20190240)
	a = m.M
	if L != 0 {
		f = L
		goto t
	}
	Fn1777(m, 20193444)
	a = m.M
	c = 0
	goto u
y:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	if aD == 0 {
		o = b
		goto b
	}
	goto a
x:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if d&3 == 0 {
		k = d
		goto c
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ba != 0 {
		goto z
	}
	am = d - d
A:
	j = Fn3050(m, d, am, 0, 16798100, 0)
	a = m.M
	if j != 0 {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto k
	}
	Fn2144(m, e)
	a = m.M
k:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto l
	}
	Fn2144(m, c)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if as == 0 {
		o = b
		goto b
	}
	goto a
B:
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if bf&32 != 0 {
		goto C
	}
	if C == 20193232 {
		goto D
	}
	bg = Fn2627(m, C, 20193232)
	a = m.M
	if bg == 0 {
		goto E
	}
D:
	bh = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, bh, 16792923)
	a = m.M
	D = -1
m:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto n
	}
	Fn2144(m, j)
	a = m.M
n:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto o
	}
	Fn2144(m, e)
	a = m.M
o:
	if D <= -1 {
		goto y
	}
	az = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if az == 0 {
		g = c
		goto e
	}
	X = az
	p = p + 8
	goto w
d:
	am = q - d
	goto A
c:
	ad = k + -5
	ae = k + -4
F:
	af = 4
	ag = ad + af
	A = ae + af
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	ai = -2139062144
	if (16843008-ah|ah)&ai == ai {
		ad = ag
		ae = A
		goto F
	}
	aj = ag
	B = A
G:
	ak = 1
	al = aj + ak
	be = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if be != 0 {
		aj = al
		B = B + ak
		goto G
	}
	q = al
	goto d
z:
	t = d + 1
	if t&3 == 0 {
		k = t
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bb == 0 {
		q = t
		goto d
	}
	u = d + 2
	if u&3 == 0 {
		k = u
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bc == 0 {
		q = u
		goto d
	}
	ac = 3
	v = d + ac
	if v&ac == 0 {
		k = v
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bd == 0 {
		q = v
		goto d
	}
	z = d + 4
	if z&3 != 0 {
		q = z
		goto d
	}
	k = z
	goto c
C:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = at + 1
H:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = au + 1
I:
	bi = Fn1792(m, c, e, j)
	a = m.M
	D = bi
	goto m
E:
	Fn4147(m, 16960634, 2799)
	a = m.M
	D = -1
	goto m
J:
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	if aZ != 0 {
		goto a
	}
	o = b
	goto b
r:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aG == 0 {
		l = 0
		n = g
		goto g
	}
	if g != 0 {
		aP = aG
		G = g
		goto K
	}
	bn = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[25])))
	if x == bn {
		goto L
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[25]))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[26]))) = bp + -1
	Fn2197(m, x)
	a = m.M
	h = x
M:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[3]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+3836)))
	aL = aK + 4
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	E = h + -8
	*(*int32)(unsafe.Add(a, uint32(aM))) = E
	aN = h + -4
	bq = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM | bq&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = aI
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = aI
	aO = aJ + 3824
	br = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = br + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = aK
	*(*int32)(unsafe.Add(a, uint32(aL))) = E
	F = h
N:
	if F == 0 {
		goto J
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aP = bs
	G = F
K:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	bt = m.G0
	aR = 16
	H = bt - aR
	m.G0 = H
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = i
	bv = Fn875(m, bu, aQ, aP, i)
	a = m.M
	m.G0 = H + aR
	l = bv
	n = G
	goto g
L:
	aH = Fn4220(m, 20190240)
	a = m.M
	if aH != 0 {
		h = aH
		goto M
	}
	Fn1777(m, 20193444)
	a = m.M
	F = 0
	goto N
}
func Fn6597(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, k, t, u, H, aq, l, I, i, J, K, ar, L, as, N, at int32
	var O, au, c, f, v, w, x, n, y, av, aw, P, o, ax, ay, g int32
	var z, d, az, Q, R, S, j, T, U, V, W, X, Y, h, Z, A int32
	var B, C, D, E, aA, p, aB, aa, ab, aC, aD, aE, aF, ac, aG, e int32
	var ad, F, ae, af, aH, aI, ag, ah, b, ai, aJ, G, aj, q, aK, ak int32
	var al, am, an, ao, aL, ap, aM, r int32
	_ = aF
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if k <= s {
		r = 0
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if u&32 == 0 {
		goto i
	}
	if u&64 != 0 {
		goto j
	}
	H = 28
k:
	l = t + H
l:
	I = l0 + 16
	i = *(*int32)(unsafe.Add(a, uint32(I)))
	if k <= i {
		B = i
		goto m
	}
	J = 2
	K = l0 + 36
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	L = l0 + 24
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	N = l0 + 32
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	O = l0 + 28
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	c = as
	f = i
	v = i << 1
	w = l + i<<(uint(J)%32)
	x = ar
	n = at
	y = au
n:
	switch int32(uint32(u)>>(uint(J)%32))&7 + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1114111 < uint32(P) {
		g = 0
		goto q
	}
	o = P
f:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>6)&67108862)+uint32(_consts[68]))))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<8|o&127<<1)+uint32(_consts[69]))))
	g = ay
q:
	z = g * 9
	d = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[70]))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[71]))))
	if az == 0 {
		goto r
	}
	if y == 2 {
		goto s
	}
	Q = 1
t:
	j = Q
g:
	*(*int32)(unsafe.Add(a, uint32(O))) = j
	T = base.B2i32(g == 392)
	U = T & (x ^ 1)
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[72]))))
	if V != 2 {
		goto u
	}
	if n == 2 {
		goto v
	}
	W = 1
w:
	h = W
d:
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	*(*int32)(unsafe.Add(a, uint32(N))) = h
	if s == f {
		goto a
	}
	if c != 2 {
		goto x
	}
	if g == 3 {
		goto a
	}
x:
	if uint32(c+-2) < 3 {
		goto c
	}
	if d == 4 {
		goto c
	}
	Z = d & 254
	if Z == 2 {
		goto c
	}
	if c != 8 {
		goto y
	}
	if uint32((d+-11)&255) < 2 {
		goto a
	}
	if Z != 8 {
		goto e
	}
a:
	A = f + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = A
	if k != A {
		c = d
		f = A
		v = v + 2
		w = w + 4
		x = U
		n = h
		y = j
		goto n
	}
	B = k
m:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = B
	C = B
z:
	D = 0
	if C < D {
		r = D
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aA = m.G0
	p = aA - 16
	m.G0 = p
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(E+85))))
	if aB&2 != 0 {
		goto A
	}
	ab = 16917258
B:
	aC = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[22]))
	aF = Fn4103(m, aE, ab, p)
	a = m.M
	ac = aD
C:
	m.G0 = p + 16
	aG = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	ad = 0
	F = *(*int32)(unsafe.Add(a, uint32(e+84)))
	ae = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if F&4 == ad {
		ah = ae
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+444)))
	aH = *(*int32)(unsafe.Add(a, uint32(af+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(af+12)))
	ag = aH + aI
	ah = ae + ag<<2 + (ag+3)&-4 + 4
D:
	b = Fn4221(m, ah, (int32(uint32(F)>>14)&1+base.B2i32(F&24 != ad))<<3)
	a = m.M
	if b == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ai + 1
E:
	Fn2197(m, b)
	a = m.M
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if aJ&4 == 0 {
		goto h
	}
	Fn1893(m, b, e)
	a = m.M
h:
	if b == 0 {
		r = D
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aj + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = C
	*(*int32)(unsafe.Add(a, uint32(b+12))) = s
	*(*int32)(unsafe.Add(a, uint32(b+8))) = G
	q = b + -8
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if aK == 0 {
		goto G
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return r
i:
	aq = *(*int32)(unsafe.Add(a, uint32(t+28)))
	l = aq
	goto l
j:
	H = 20
	goto k
p:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l+v))))
	o = aw
	goto f
o:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l+f))))
	o = av
	goto f
r:
	if y&-3 != 1 {
		j = 0
		goto g
	}
	if g == 212 {
		goto H
	}
	R = 0
I:
	if d == 5 {
		goto J
	}
	S = R
K:
	j = S
	goto g
s:
	Q = 3
	goto t
H:
	R = 2
	goto I
J:
	S = 1
	goto K
u:
	if n == 0 {
		goto L
	}
	switch V + -1 {
	case 0:
		h = 2
		goto d
	default:
	case 2:
		goto M
	}
L:
	h = 0
	goto d
v:
	W = 3
	goto w
M:
	X = 2
	if n == X {
		goto N
	}
	Y = 1
O:
	h = Y
	goto d
N:
	Y = X
	goto O
c:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = f
	C = f
	goto z
e:
	if j == 3 {
		goto a
	}
	if c == 1 {
		goto a
	}
	if d == 7 {
		goto a
	}
	if (base.B2i32(c == 12)|base.B2i32(c == 10))&base.B2i32(g&65534 == 190) != 0 {
		goto a
	}
	if d&247 == 5 {
		goto a
	}
	if h == 3 {
		goto a
	}
	if x&(base.B2i32(c == 6)&T) != 0 {
		goto a
	}
	goto c
y:
	if c&-3 != 9 {
		goto e
	}
	if uint32((d+-9)&255) < 2 {
		goto a
	}
	goto e
A:
	aa = *(*int32)(unsafe.Add(a, uint32(E+448)))
	if aa != 0 {
		ac = aa
		goto C
	}
	ab = 16923433
	goto B
P:
	r = b
	goto b
G:
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+3836)))
	am = al + 4
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = q
	ao = b + -4
	aL = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an | aL&3
	ap = ak + 3824
	aM = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aM + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	*(*int32)(unsafe.Add(a, uint32(am))) = q
	goto P
}
func Fn6826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aj, b, ak, z, al, am, an, A, g, B, C, h, i, ao, ap int32
	var aq, ar, p, D, f, as, E, at, F, au, av, aw, G, H, I, ax int32
	var ay, q, az, aA, aB, aC, j, aD, J, K, L, aE, aF, aG, aH, k int32
	var l, aI, N, aJ, O, aK, aL, aM, P, Q, R, aN, aO, r, aP, aQ int32
	var aR, aS, n, aT, S, T, U, aU, aV, aW, aX, o, aY, d, s, aZ int32
	var e, a0, a1, V, W, X, a2, a3, Y, Z, a4, a5, aa, a6, a7, a8 int32
	var a9, x, c, ba, t, ab, ac, u, ad, ae, bb, v, af, ag, w, ah int32
	var ai int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	_, _ = ax, aN
	y = 0
	aj = m.G0
	b = aj - 176
	m.G0 = b
	if l3 == y {
		z = y
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	z = ak
m:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = am
	bc = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	be = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bh
	bi = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	an = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	bj = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	bm = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	bn = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	bp = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	A = -2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	if l1 == al {
		goto i
	}
	if l2 != 2 {
		goto i
	}
	if l3 == 0 {
		h = l1
		goto n
	}
i:
	g = 0
	B = 2
	C = Fn4244(m, l1, l2, g, l3, 20470044, B, B, g, g, b+160)
	a = m.M
	if C == g {
		c = g
		goto a
	}
	h = C
n:
	i = 0
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = Fn6812(m, ao, b+96)
	a = m.M
	if ap == i {
		c = i
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ar = Fn6812(m, aq, b+32)
	a = m.M
	if ar == 0 {
		c = i
		goto a
	}
	p = -2
	D = l2 + z + p
	if D == 0 {
		d = p
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if f == 0 {
		goto o
	}
	if f != 20198636 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -2
q:
	if D == 1 {
		d = p
		goto b
	}
o:
	l = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if l == 20198636 {
		d = p
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l+4)))
	N = *(*int32)(unsafe.Add(a, uint32(aI+48)))
	if N != 0 {
		goto r
	}
	O = 0
s:
	if O != 0 {
		goto t
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[22]))
	aM = *(*int32)(unsafe.Add(a, uint32(l+4)))
	P = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	Q = Fn12692(m, P, 46)
	a = m.M
	if Q != 0 {
		goto u
	}
	R = P
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	aN = Fn4103(m, aL, 16850624, b)
	a = m.M
	c = aK
a:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn2365(m, ba)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if t == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ac
	if ac != 0 {
		goto e
	}
	Fn2144(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if u == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	if ae != 0 {
		goto f
	}
	Fn2144(m, u)
	a = m.M
f:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2365(m, bb)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	if ag != 0 {
		goto g
	}
	Fn2144(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	if ai != 0 {
		goto h
	}
	Fn2144(m, w)
	a = m.M
h:
	m.G0 = b + 176
	return c
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aZ = m.G0
	e = aZ - 16
	m.G0 = e
	a0 = *(*int32)(unsafe.Add(a, uint32(b+148)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if d == -2 {
		goto w
	}
	V = d
x:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	if s == -2 {
		goto y
	}
	W = s
z:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	X = 0
	a2 = Fn5019(m, 16921643, 16897996, e)
	a = m.M
	if a2 < X {
		x = X
		goto j
	}
	a3 = Fn4272(m)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b+64)))
	Z = *(*int32)(unsafe.Add(a, uint32(b+128)))
	if s != -2 {
		goto A
	}
	if d == -2 {
		goto B
	}
A:
	a4 = Fn12401(m, s, Z, d, Y)
	a = m.M
	aa = a4
C:
	Fn4273(m, a3)
	a = m.M
	if aa != 0 {
		goto D
	}
	x = 20198636
j:
	m.G0 = e + 16
	c = x
	goto a
p:
	as = *(*int32)(unsafe.Add(a, uint32(f+4)))
	E = *(*int32)(unsafe.Add(a, uint32(as+48)))
	if E != 0 {
		goto E
	}
	F = 0
F:
	if F != 0 {
		goto G
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[22]))
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	G = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	H = Fn12692(m, G, 46)
	a = m.M
	if H != 0 {
		goto H
	}
	I = G
I:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	ax = Fn4103(m, av, 16850624, b+16)
	a = m.M
	c = au
	goto a
G:
	ay = m.G0
	q = ay - 16
	m.G0 = q
	az = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if az != 20150792 {
		goto J
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[89]))
	aC = Fn3418(m, aB, 16860708, 1)
	a = m.M
	if aC != 0 {
		k = aA
		goto c
	}
J:
	j = Fn507(m, f)
	a = m.M
	if j != 0 {
		goto K
	}
	k = 0
c:
	m.G0 = q + 16
	if k == 0 {
		c = i
		goto a
	}
	goto q
E:
	at = *(*int32)(unsafe.Add(a, uint32(E+132)))
	F = base.B2i32(at != 0)
	goto F
H:
	I = H + 1
	goto I
K:
	aD = Fn1653(m, j, q+12)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto k
	}
	Fn2144(m, j)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if !(L < 1) {
		aE = 0
		aF = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, aF, 16890969)
		a = m.M
		k = aE
		goto c
	}
	if !(-1 < L) {
		aG = 0
		aH = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, aH, 16891150)
		a = m.M
		k = aG
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aD
	k = 1
	goto c
t:
	aO = m.G0
	r = aO - 16
	m.G0 = r
	aP = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aP != 20150792 {
		goto L
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[89]))
	aS = Fn3418(m, aR, 16860708, 1)
	a = m.M
	if aS != 0 {
		o = aQ
		goto d
	}
L:
	n = Fn507(m, l)
	a = m.M
	if n != 0 {
		goto M
	}
	o = 0
d:
	m.G0 = r + 16
	if o == 0 {
		c = i
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = aY
	goto b
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(N+132)))
	O = base.B2i32(aJ != 0)
	goto s
u:
	R = Q + 1
	goto v
M:
	aT = Fn1653(m, n, r+12)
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
	Fn2144(m, n)
	a = m.M
l:
	U = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if !(U < 1) {
		aU = 0
		aV = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, aV, 16890969)
		a = m.M
		o = aU
		goto d
	}
	if !(-1 < U) {
		aW = 0
		aX = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, aX, 16891150)
		a = m.M
		o = aW
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aT
	o = 1
	goto d
w:
	V = -1
	goto x
y:
	W = -1
	goto z
B:
	a5 = Fn12432(m, Z, Y)
	a = m.M
	aa = a5
	goto C
D:
	a6 = *(*int32)(unsafe.Add(a, _consts[90]))
	a7 = *(*int32)(unsafe.Add(a, uint32(b+148)))
	a8 = *(*int32)(unsafe.Add(a, uint32(b+84)))
	a9 = Fn4139(m, a6, a7, a8)
	a = m.M
	x = a9
	goto j
}
func Fn6828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aj, b, ak, z, al, am, an, A, g, B, C, h, i, ao, ap int32
	var aq, ar, p, D, f, as, E, at, F, au, av, aw, G, H, I, ax int32
	var ay, q, az, aA, aB, aC, j, aD, J, K, L, aE, aF, aG, aH, k int32
	var l, aI, N, aJ, O, aK, aL, aM, P, Q, R, aN, aO, r, aP, aQ int32
	var aR, aS, n, aT, S, T, U, aU, aV, aW, aX, o, aY, d, s, aZ int32
	var e, a0, a1, V, W, X, a2, a3, Y, Z, a4, a5, aa, a6, a7, a8 int32
	var a9, x, c, ba, t, ab, ac, u, ad, ae, bb, v, af, ag, w, ah int32
	var ai int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	_, _ = ax, aN
	y = 0
	aj = m.G0
	b = aj - 176
	m.G0 = b
	if l3 == y {
		z = y
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	z = ak
m:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = am
	bc = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	be = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bh
	bi = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	an = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	bj = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	bm = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	bn = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	bp = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	A = -2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	if l1 == al {
		goto i
	}
	if l2 != 2 {
		goto i
	}
	if l3 == 0 {
		h = l1
		goto n
	}
i:
	g = 0
	B = 2
	C = Fn4244(m, l1, l2, g, l3, 20470128, B, B, g, g, b+160)
	a = m.M
	if C == g {
		c = g
		goto a
	}
	h = C
n:
	i = 0
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = Fn6812(m, ao, b+96)
	a = m.M
	if ap == i {
		c = i
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ar = Fn6812(m, aq, b+32)
	a = m.M
	if ar == 0 {
		c = i
		goto a
	}
	p = -2
	D = l2 + z + p
	if D == 0 {
		d = p
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if f == 0 {
		goto o
	}
	if f != 20198636 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -2
q:
	if D == 1 {
		d = p
		goto b
	}
o:
	l = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if l == 20198636 {
		d = p
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l+4)))
	N = *(*int32)(unsafe.Add(a, uint32(aI+48)))
	if N != 0 {
		goto r
	}
	O = 0
s:
	if O != 0 {
		goto t
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[22]))
	aM = *(*int32)(unsafe.Add(a, uint32(l+4)))
	P = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	Q = Fn12692(m, P, 46)
	a = m.M
	if Q != 0 {
		goto u
	}
	R = P
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	aN = Fn4103(m, aL, 16850624, b)
	a = m.M
	c = aK
a:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn2365(m, ba)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if t == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ac
	if ac != 0 {
		goto e
	}
	Fn2144(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if u == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	if ae != 0 {
		goto f
	}
	Fn2144(m, u)
	a = m.M
f:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2365(m, bb)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	if ag != 0 {
		goto g
	}
	Fn2144(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	if ai != 0 {
		goto h
	}
	Fn2144(m, w)
	a = m.M
h:
	m.G0 = b + 176
	return c
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aZ = m.G0
	e = aZ - 16
	m.G0 = e
	a0 = *(*int32)(unsafe.Add(a, uint32(b+148)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if d == -2 {
		goto w
	}
	V = d
x:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	if s == -2 {
		goto y
	}
	W = s
z:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	X = 0
	a2 = Fn5019(m, 16921643, 16897996, e)
	a = m.M
	if a2 < X {
		x = X
		goto j
	}
	a3 = Fn4272(m)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b+64)))
	Z = *(*int32)(unsafe.Add(a, uint32(b+128)))
	if s != -2 {
		goto A
	}
	if d == -2 {
		goto B
	}
A:
	a4 = Fn12401(m, s, Z, d, Y)
	a = m.M
	aa = a4
C:
	Fn4273(m, a3)
	a = m.M
	if aa != 0 {
		goto D
	}
	x = 20198636
j:
	m.G0 = e + 16
	c = x
	goto a
p:
	as = *(*int32)(unsafe.Add(a, uint32(f+4)))
	E = *(*int32)(unsafe.Add(a, uint32(as+48)))
	if E != 0 {
		goto E
	}
	F = 0
F:
	if F != 0 {
		goto G
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[22]))
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	G = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	H = Fn12692(m, G, 46)
	a = m.M
	if H != 0 {
		goto H
	}
	I = G
I:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	ax = Fn4103(m, av, 16850624, b+16)
	a = m.M
	c = au
	goto a
G:
	ay = m.G0
	q = ay - 16
	m.G0 = q
	az = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if az != 20150792 {
		goto J
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[89]))
	aC = Fn3418(m, aB, 16860708, 1)
	a = m.M
	if aC != 0 {
		k = aA
		goto c
	}
J:
	j = Fn507(m, f)
	a = m.M
	if j != 0 {
		goto K
	}
	k = 0
c:
	m.G0 = q + 16
	if k == 0 {
		c = i
		goto a
	}
	goto q
E:
	at = *(*int32)(unsafe.Add(a, uint32(E+132)))
	F = base.B2i32(at != 0)
	goto F
H:
	I = H + 1
	goto I
K:
	aD = Fn1653(m, j, q+12)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto k
	}
	Fn2144(m, j)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if !(L < 1) {
		aE = 0
		aF = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, aF, 16890969)
		a = m.M
		k = aE
		goto c
	}
	if !(-1 < L) {
		aG = 0
		aH = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, aH, 16891150)
		a = m.M
		k = aG
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aD
	k = 1
	goto c
t:
	aO = m.G0
	r = aO - 16
	m.G0 = r
	aP = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aP != 20150792 {
		goto L
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[89]))
	aS = Fn3418(m, aR, 16860708, 1)
	a = m.M
	if aS != 0 {
		o = aQ
		goto d
	}
L:
	n = Fn507(m, l)
	a = m.M
	if n != 0 {
		goto M
	}
	o = 0
d:
	m.G0 = r + 16
	if o == 0 {
		c = i
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = aY
	goto b
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(N+132)))
	O = base.B2i32(aJ != 0)
	goto s
u:
	R = Q + 1
	goto v
M:
	aT = Fn1653(m, n, r+12)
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
	Fn2144(m, n)
	a = m.M
l:
	U = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if !(U < 1) {
		aU = 0
		aV = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, aV, 16890969)
		a = m.M
		o = aU
		goto d
	}
	if !(-1 < U) {
		aW = 0
		aX = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, aX, 16891150)
		a = m.M
		o = aW
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aT
	o = 1
	goto d
w:
	V = -1
	goto x
y:
	W = -1
	goto z
B:
	a5 = Fn12432(m, Z, Y)
	a = m.M
	aa = a5
	goto C
D:
	a6 = *(*int32)(unsafe.Add(a, _consts[90]))
	a7 = *(*int32)(unsafe.Add(a, uint32(b+148)))
	a8 = *(*int32)(unsafe.Add(a, uint32(b+84)))
	a9 = Fn4139(m, a6, a7, a8)
	a = m.M
	x = a9
	goto j
}
func Fn6843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aC, b, aD, Q, aE, aF, h, R, i, j, aG, aH, aI, aJ, t int32
	var aK, aL, aM, e, S, aN, T, aO, U, D, V, W, aP, u, aQ, aR int32
	var aS, v, X, aT, Y, aU, Z, E, k, aV, aa, aW, ab, aX, aY, aZ int32
	var ac, ad, ae, a0, a1, w, a2, a3, a4, a5, l, a6, af, ag, ah, a7 int32
	var a8, a9, ba, n, bb, o, f, ai, x, bc, aj, bd, ak, F, be, bf int32
	var G, bg, bh, bi, p, al, bj, bk, q, H, am, bl, bm, bn, bo, bp int32
	var bq, I, J, br, K, an, ao, bs, bt, r, ap, bu, bv, s, L, aq int32
	var bw, bx, by, bz, bA, bB, N, c, y, bC, bD, bE, bF, bG, g, bH int32
	var ar, bI, z, O, as, bJ, bK, bL, A, at, au, bM, av, bN, aw, ax int32
	var bO, d, bP, B, ay, az, C, aA, aB int32
	var bQ, bR, bS, bT, bU, bV, bW int64
	_, _, _, _, _ = aE, a0, bE, bF, bL
	P = 0
	aC = m.G0
	b = aC - 144
	m.G0 = b
	if l3 == P {
		Q = P
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	Q = aD
t:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	bQ = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	bR = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	bT = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bT
	bU = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = -2
	if l3 != 0 {
		goto i
	}
	if l1 == 0 {
		goto i
	}
	if l2&-2 == 2 {
		i = l1
		goto u
	}
i:
	h = 0
	R = Fn4244(m, l1, l2, h, l3, 20470684, 2, 3, h, h, b+128)
	a = m.M
	if R == h {
		d = h
		goto a
	}
	i = R
u:
	j = 0
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	aH = Fn6812(m, aG, b+64)
	a = m.M
	if aH == j {
		d = j
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aJ = m.G0
	t = aJ - 16
	m.G0 = t
	aK = Fn1653(m, aI, t+12)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aL == 0 {
		e = aK
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, aM, 16791302)
	a = m.M
	e = -1
v:
	m.G0 = t + 16
	if e != -1 {
		goto w
	}
	S = 0
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, uint32(aN+88)))
	if T == S {
		U = S
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = aO
x:
	if U != 0 {
		d = j
		goto a
	}
w:
	D = -2
	V = Q + l2
	if V == 2 {
		o = 511
		f = D
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if W != 0 {
		goto y
	}
	E = 511
z:
	k = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if k == 20198636 {
		o = E
		f = D
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(aV+48)))
	if aa != 0 {
		goto A
	}
	ab = 0
B:
	if ab != 0 {
		goto C
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[22]))
	aZ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	ad = Fn12692(m, ac, 46)
	a = m.M
	if ad != 0 {
		goto D
	}
	ae = ac
E:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae
	a0 = Fn4103(m, aY, 16850624, b+48)
	a = m.M
	d = aX
a:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn2365(m, bP)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if B == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = az
	if az != 0 {
		goto f
	}
	Fn2144(m, B)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if C == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aB
	if aB != 0 {
		goto g
	}
	Fn2144(m, C)
	a = m.M
g:
	m.G0 = b + 144
	return d
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bc = 0
	aj = b + 32
	bd = m.G0
	ak = 16
	F = bd - ak
	m.G0 = F
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aj
	bf = Fn5018(m, be, 16889973, 16898117, aj)
	a = m.M
	m.G0 = F + ak
	if bf < 0 {
		goto b
	}
	if f == -2 {
		goto j
	}
F:
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if f == -2 {
		goto G
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bg != 47 {
		goto H
	}
G:
	bh = Fn12420(m, x, e, 0)
	a = m.M
	p = bh
I:
	if G != 0 {
		goto J
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aP = m.G0
	u = aP - 16
	m.G0 = u
	aQ = Fn1653(m, W, u+12)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aR == 0 {
		v = aQ
		goto K
	}
	aS = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, aS, 16791302)
	a = m.M
	v = -1
K:
	m.G0 = u + 16
	if v != -1 {
		goto L
	}
	X = 0
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*int32)(unsafe.Add(a, uint32(aT+88)))
	if Y == X {
		Z = X
		goto M
	}
	aU = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = aU
M:
	if Z != 0 {
		d = j
		goto a
	}
L:
	if V == 3 {
		o = v
		f = D
		goto c
	}
	E = v
	goto z
C:
	a1 = m.G0
	w = a1 - 16
	m.G0 = w
	a2 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a2 != 20150792 {
		goto N
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[89]))
	a5 = Fn3418(m, a4, 16860708, 1)
	a = m.M
	if a5 != 0 {
		n = a3
		goto d
	}
N:
	l = Fn507(m, k)
	a = m.M
	if l != 0 {
		goto O
	}
	n = 0
d:
	m.G0 = w + 16
	if n == 0 {
		d = j
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o = E
	f = bb
	goto c
A:
	aW = *(*int32)(unsafe.Add(a, uint32(aa+132)))
	ab = base.B2i32(aW != 0)
	goto B
D:
	ae = ad + 1
	goto E
O:
	a6 = Fn1653(m, l, w+12)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto k
	}
	Fn2144(m, l)
	a = m.M
k:
	ah = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if !(ah < 1) {
		a7 = 0
		a8 = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, a8, 16890969)
		a = m.M
		n = a7
		goto d
	}
	if !(-1 < ah) {
		a9 = 0
		ba = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, ba, 16891150)
		a = m.M
		n = a9
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+60))) = a6
	n = 1
	goto d
l:
	bO = Fn1648(m, ax)
	a = m.M
	d = bO
	goto a
b:
	au = 0
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	av = *(*int32)(unsafe.Add(a, uint32(bM+88)))
	if av == au {
		aw = au
		goto P
	}
	bN = *(*int32)(unsafe.Add(a, uint32(av+4)))
	aw = bN
P:
	if aw != 0 {
		d = bc
		goto a
	}
	ax = -1
	goto l
e:
	if y == 0 {
		goto Q
	}
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[90]))
	bE = Fn4139(m, bD, ai, bC)
	a = m.M
	goto b
j:
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	br = m.G0
	K = br - 16
	m.G0 = K
	an = Fn12405(m, x, K+12, 20539868, 20539872, 1)
	a = m.M
	ao = -1
	if an != ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = 44
	r = ao
S:
	m.G0 = K + 16
	if J != 0 {
		goto T
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bi = Fn12381(m, f, x, e)
	a = m.M
	p = bi
	goto I
U:
	al = int32(uint32(p) >> 31)
	if -1 < p {
		c = p
		y = al
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, _consts[52]))
	if bj != 27 {
		c = p
		y = al
		goto e
	}
	bk = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	H = q + 12
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	if am&16 == bk {
		goto V
	}
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bl & -17
	Fn4219(m, q)
	a = m.M
V:
	if am&8 == 0 {
		goto m
	}
	bm = Fn4282(m, q)
	a = m.M
	if 0 <= bm {
		goto m
	}
	I = -1
n:
	if I == 0 {
		goto F
	}
	goto b
J:
	Fn4781(m, G)
	a = m.M
	goto U
m:
	bn = *(*int32)(unsafe.Add(a, uint32(q+8)))
	bo = Fn4829(m)
	a = m.M
	if bo == 0 {
		goto o
	}
	bp = Fn4809(m)
	a = m.M
	if bn != bp {
		goto o
	}
	bq = Fn6924(m, q)
	a = m.M
	if !(0 <= bq) {
		I = -1
		goto n
	}
o:
	I = 0
	goto n
R:
	bs = *(*int32)(unsafe.Add(a, _consts[115]))
	bt = Fn12381(m, an, bs, e)
	a = m.M
	r = bt
	goto S
W:
	ap = int32(uint32(r) >> 31)
	if -1 < r {
		c = r
		y = ap
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, _consts[52]))
	if bu != 27 {
		c = r
		y = ap
		goto e
	}
	bv = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	L = s + 12
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	if aq&16 == bv {
		goto X
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bw & -17
	Fn4219(m, s)
	a = m.M
X:
	if aq&8 == 0 {
		goto p
	}
	bx = Fn4282(m, s)
	a = m.M
	if 0 <= bx {
		goto p
	}
	N = -1
q:
	if N == 0 {
		goto j
	}
	goto b
T:
	Fn4781(m, J)
	a = m.M
	goto W
p:
	by = *(*int32)(unsafe.Add(a, uint32(s+8)))
	bz = Fn4829(m)
	a = m.M
	if bz == 0 {
		goto r
	}
	bA = Fn4809(m)
	a = m.M
	if by != bA {
		goto r
	}
	bB = Fn6924(m, s)
	a = m.M
	if !(0 <= bB) {
		N = -1
		goto q
	}
r:
	N = 0
	goto q
Q:
	bF = 20429488
	bG = m.G0
	g = bG - 32
	m.G0 = g
	bH = *(*int32)(unsafe.Add(a, _consts[116]))
	if bH != -1 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = Fn12311(m, c, 1, g+16)
	a = m.M
	if ar == -1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = ar & 1
Y:
	bI = *(*int32)(unsafe.Add(a, _consts[116]))
	if bI != 0 {
		A = 0
		goto h
	}
	z = 0
	O = Fn12311(m, c, 1, z)
	a = m.M
	if O < z {
		goto s
	}
	as = O | 1
	if as == O {
		A = z
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	bJ = Fn12311(m, c, 2, g)
	a = m.M
	if -1 < bJ {
		A = z
		goto h
	}
s:
	bK = *(*int32)(unsafe.Add(a, _consts[90]))
	bL = Fn4141(m, bK)
	a = m.M
	A = -1
h:
	m.G0 = g + 32
	if -1 < A {
		goto Z
	}
	Fn12440(m)
	a = m.M
	at = Fn12344(m, c)
	a = m.M
	if at != 0 {
		goto aa
	}
ab:
	goto b
Z:
	if c != -1 {
		ax = c
		goto l
	}
	goto b
aa:
	*(*int32)(unsafe.Add(a, _consts[52])) = at
	goto ab
}
func Fn6927(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, f, h, b, n, o, c, p, i, j, d, k, l, e int32
	_, _ = n, o
	g = Fn1649(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[117])) = g
	f = -1
	if g == 0 {
		e = f
		goto a
	}
	h = Fn1649(m, 1913)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[118])) = h
	if h == 0 {
		e = f
		goto a
	}
	b = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = b
	*(*int32)(unsafe.Add(a, _consts[120])) = b
	*(*int32)(unsafe.Add(a, _consts[121])) = b
	*(*int32)(unsafe.Add(a, _consts[122])) = b
	*(*int32)(unsafe.Add(a, _consts[123])) = b
	*(*int32)(unsafe.Add(a, _consts[124])) = b
	*(*int32)(unsafe.Add(a, _consts[125])) = b
	*(*int32)(unsafe.Add(a, _consts[126])) = b
	*(*int32)(unsafe.Add(a, _consts[127])) = b
	*(*int32)(unsafe.Add(a, _consts[128])) = b
	*(*int32)(unsafe.Add(a, _consts[129])) = b
	*(*int32)(unsafe.Add(a, _consts[130])) = b
	*(*int32)(unsafe.Add(a, _consts[131])) = b
	*(*int32)(unsafe.Add(a, _consts[132])) = b
	*(*int32)(unsafe.Add(a, _consts[133])) = b
	*(*int32)(unsafe.Add(a, _consts[134])) = b
	*(*int32)(unsafe.Add(a, _consts[135])) = b
	*(*int32)(unsafe.Add(a, _consts[136])) = b
	*(*int32)(unsafe.Add(a, _consts[137])) = b
	*(*int32)(unsafe.Add(a, _consts[138])) = b
	*(*int32)(unsafe.Add(a, _consts[139])) = b
	*(*int32)(unsafe.Add(a, _consts[140])) = b
	*(*int32)(unsafe.Add(a, _consts[141])) = b
	*(*int32)(unsafe.Add(a, _consts[142])) = b
	*(*int32)(unsafe.Add(a, _consts[143])) = b
	*(*int32)(unsafe.Add(a, _consts[144])) = b
	*(*int32)(unsafe.Add(a, _consts[145])) = b
	*(*int32)(unsafe.Add(a, _consts[146])) = b
	*(*int32)(unsafe.Add(a, _consts[147])) = b
	*(*int32)(unsafe.Add(a, _consts[148])) = b
	*(*int32)(unsafe.Add(a, _consts[149])) = b
	*(*int32)(unsafe.Add(a, _consts[150])) = b
	*(*int32)(unsafe.Add(a, _consts[151])) = b
	*(*int32)(unsafe.Add(a, _consts[152])) = b
	*(*int32)(unsafe.Add(a, _consts[153])) = b
	*(*int32)(unsafe.Add(a, _consts[154])) = b
	*(*int32)(unsafe.Add(a, _consts[155])) = b
	*(*int32)(unsafe.Add(a, _consts[156])) = b
	*(*int32)(unsafe.Add(a, _consts[157])) = b
	*(*int32)(unsafe.Add(a, _consts[158])) = b
	*(*int32)(unsafe.Add(a, _consts[159])) = b
	*(*int32)(unsafe.Add(a, _consts[160])) = b
	*(*int32)(unsafe.Add(a, _consts[161])) = b
	*(*int32)(unsafe.Add(a, _consts[162])) = b
	*(*int32)(unsafe.Add(a, _consts[163])) = b
	*(*int32)(unsafe.Add(a, _consts[164])) = b
	*(*int32)(unsafe.Add(a, _consts[165])) = b
	*(*int32)(unsafe.Add(a, _consts[166])) = b
	*(*int32)(unsafe.Add(a, _consts[167])) = b
	*(*int32)(unsafe.Add(a, _consts[168])) = b
	*(*int32)(unsafe.Add(a, _consts[169])) = b
	*(*int32)(unsafe.Add(a, _consts[170])) = b
	*(*int32)(unsafe.Add(a, _consts[171])) = b
	*(*int32)(unsafe.Add(a, _consts[172])) = b
	*(*int32)(unsafe.Add(a, _consts[173])) = b
	*(*int32)(unsafe.Add(a, _consts[174])) = b
	*(*int32)(unsafe.Add(a, _consts[175])) = b
	*(*int32)(unsafe.Add(a, _consts[176])) = b
	*(*int32)(unsafe.Add(a, _consts[177])) = b
	*(*int32)(unsafe.Add(a, _consts[178])) = b
	*(*int32)(unsafe.Add(a, _consts[179])) = b
	*(*int32)(unsafe.Add(a, _consts[180])) = b
	*(*int32)(unsafe.Add(a, _consts[181])) = b
	*(*int32)(unsafe.Add(a, _consts[182])) = b
	if l0 == b {
		goto b
	}
	n = Fn8062(m, 13, 1913)
	a = m.M
	o = Fn8062(m, 25, 1913)
	a = m.M
	c = Fn3052(m, 16894756)
	a = m.M
	if c != 0 {
		goto d
	}
	d = 0
e:
	if d == 0 {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
b:
	e = 0
a:
	return e
d:
	p = Fn4396(m, c)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	d = p
	goto e
}
func Fn7037(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, an, ao, z, ap, aq, ar, as, at, au, av, A, aw, B, C, f int32
	var ax, ay, q, D, r, az, e, c, E, aA, F, aB, aC, G, aD, aE int32
	var H, I, aF, aG, J, aH, aI, K, L, b, N, O, s, P, k, Q int32
	var R, aJ, aK, aL, S, aM, T, aN, aO, l, U, V, W, X, h, t int32
	var Y, Z, aa, ab, u, v, aP, ac, aQ, g, i, j, ad, ae, af, w int32
	var ag, ah, x, ai, n, aj, ak, al, am, o, p, d int32
	_, _ = aE, aI
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if y != -1 {
		d = y
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	if an == 0 {
		goto j
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	z = 16
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0+z))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if au != 0 {
		goto k
	}
	A = 20198636
l:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = Fn6957(m, at, as, ar, ao<<8|ap<<(uint(z)%32)|aq, A, 0, aw)
	a = m.M
	if B != 0 {
		f = B
		goto c
	}
	return -1
a:
	return d
c:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	if ax == 0 {
		q = 20198636
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+20)))
	q = ay
m:
	D = 16796775
	r = 20198636
	az = m.G0
	e = az - 48
	m.G0 = e
	if q == r {
		b = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = r
	c = Fn869(m, q, D, 16985065, e+32)
	a = m.M
	if c != 20198636 {
		goto n
	}
	b = c
b:
	m.G0 = e + 48
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
e:
	s = -1
	if b == 0 {
		d = s
		goto a
	}
	P = l0 + 13
	if b != 20198636 {
		goto o
	}
	k = Fn4703(m, P, 6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	Q = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < Q {
		d = k
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, _consts[43])) = R
	if R != 0 {
		d = k
		goto a
	}
	o = k
	p = 20198636
d:
	Fn2144(m, p)
	a = m.M
	d = o
	goto a
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < C {
		f = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = C + 1
	f = l0
	goto c
k:
	av = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	A = av
	goto l
n:
	if c == 0 {
		b = c
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if E == 20474960 {
		goto p
	}
	aA = Fn2627(m, E, 20474960)
	a = m.M
	if aA == 0 {
		goto q
	}
p:
	F = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if F != -1 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aB == 0 {
		goto s
	}
	b = c
	goto b
f:
	Fn2144(m, c)
	a = m.M
	b = 0
	goto b
q:
	aF = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aG
	J = 0
	aH = *(*int32)(unsafe.Add(a, _consts[22]))
	aI = Fn4103(m, aH, 17044639, e+16)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		b = J
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		b = J
		goto b
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	G = 0
	aD = *(*int32)(unsafe.Add(a, _consts[17]))
	aE = Fn4103(m, aD, 16980265, e)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		b = G
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		goto f
	}
	b = G
	goto b
r:
	if uint32(F+-1) <= 4294967293 {
		goto g
	}
	b = c
	goto b
s:
	aC = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aC < 1 {
		goto g
	}
	b = c
	goto b
o:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	S = aJ*60 + aK*3600 + aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	T = 16
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+T))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	l = aM<<8 | aN<<(uint(T)%32) | aO
	if uint32(l) < 1000000 {
		h = S
		t = l
		goto t
	}
	U = 1000000
	V = base.I32_div_u_s(l, U)
	W = V*-1000000 + l
	X = W >> 31
	h = V + S + X
	t = X&U + W
t:
	if 86400 <= uint32(h) {
		goto u
	}
	u = h
	v = 0
v:
	if u|t|v != 0 {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, _consts[183]))
	if aP == 20474960 {
		i = 20475268
		goto x
	}
w:
	ac = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[184]))
	g = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, 20474960, ac)
	a = m.M
	if g == ac {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g+20))) = t
	*(*int32)(unsafe.Add(a, uint32(g+16))) = u
	*(*int32)(unsafe.Add(a, uint32(g+12))) = v
	*(*int32)(unsafe.Add(a, uint32(g+8))) = -1
	i = g
x:
	j = Fn6964(m, i, b)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto h
	}
	Fn2144(m, i)
	a = m.M
h:
	if j != 0 {
		goto z
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		d = s
		goto a
	}
	w = -1
	ag = af + w
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag == 0 {
		o = w
		p = b
		goto d
	}
	d = w
	goto a
u:
	Y = 86400
	Z = base.I32_div_u_s(h, Y)
	aa = Z*-86400 + h
	ab = aa >> 31
	u = ab&Y + aa
	v = ab + Z
	goto v
z:
	n = Fn2165(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto i
	}
	Fn2144(m, j)
	a = m.M
i:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		d = n
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		d = n
		goto a
	}
	o = n
	p = b
	goto d
y:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		d = s
		goto a
	}
	x = -1
	ai = ah + x
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai == 0 {
		o = x
		p = b
		goto d
	}
	d = x
	goto a
}
func Fn7268(m *base.Module, l0 int32) int32 {
	a := m.M
	var aq, e, d, c, u, ar, E, F, as, at, au, av, G, z, aw, A int32
	var ax, H, I, ay, x, J, az, aA, K, aB, aC, L, aD, aE, aF, aG int32
	var v, N, aH, y, O, aI, aJ, P, aK, aL, Q, aM, aN, aO, aP, w int32
	var B, f, aQ, aR, aS, aT, R, C, g, aU, aV, aW, aX, S, D, h int32
	var aY, aZ, a0, a1, T, a2, U, i, a3, a4, a5, a6, V, a7, W, j int32
	var a8, a9, ba, bb, X, bc, Y, k, bd, be, bf, bg, Z, bh, aa, l int32
	var bi, bj, bk, bl, ab, bm, ac, n, bn, bo, bp, bq, ad, br, ae, o int32
	var bs, bt, bu, bv, af, bw, ag, p, bx, by, bz, bA, ah, bB, ai, q int32
	var bC, bD, bE, bF, aj, bG, ak, r, bH, bI, bJ, bK, al, bL, am, s int32
	var bM, bN, bO, bP, an, bQ, ao, t, bR, bS, bT, bU, ap, b int32
	_, _, _ = as, aF, aO
	aq = m.G0
	e = aq - 16
	m.G0 = e
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = -1
	u = Fn1648(m, 131072)
	a = m.M
	ar = Fn4654(m, l0, 16989736, u)
	a = m.M
	if u == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = F
	if F != 0 {
		goto d
	}
	Fn2144(m, u)
	a = m.M
d:
	if ar < 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 16885759
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = at
	au = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = au
	av = m.G0
	G = 16
	z = av - G
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = e
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	A = Fn868(m, aw, 20217284, 16781166, e)
	a = m.M
	m.G0 = z + G
	*(*int32)(unsafe.Add(a, uint32(d+4))) = A
	if A == 0 {
		b = c
		goto a
	}
	ax = Fn2170(m, A, 16966638, 20292284)
	a = m.M
	if ax < 0 {
		b = c
		goto a
	}
	H = 4
	I = *(*int32)(unsafe.Add(a, uint32(d+H)))
	ay = m.G0
	x = ay - 16
	m.G0 = x
	J = *(*int32)(unsafe.Add(a, uint32(l0+H)))
	if J == 20198044 {
		goto e
	}
	az = Fn2627(m, J, 20198044)
	a = m.M
	if az != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, aA, 16923486)
	a = m.M
	v = -1
b:
	m.G0 = x + 16
	if v < 0 {
		b = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[185]))
	aH = m.G0
	y = aH - 16
	m.G0 = y
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if O == 20198044 {
		goto f
	}
	aI = Fn2627(m, O, 20198044)
	a = m.M
	if aI != 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, aJ, 16923486)
	a = m.M
	w = -1
c:
	m.G0 = y + 16
	if w < 0 {
		b = c
		goto a
	}
	B = 0
	f = Fn2642(m, B, 20487808, B, l0, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = f
	if f == 0 {
		b = c
		goto a
	}
	aQ = Fn2608(m, f)
	a = m.M
	if aQ != 0 {
		goto g
	}
	aR = Fn2678(m, f)
	a = m.M
	if 0 <= aR {
		goto g
	}
	R = -1
u:
	if R < 0 {
		b = c
		goto a
	}
	C = 0
	g = Fn2642(m, C, 20484312, C, l0, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+40))) = g
	if g == 0 {
		b = c
		goto a
	}
	aU = Fn2608(m, g)
	a = m.M
	if aU != 0 {
		goto h
	}
	aV = Fn2678(m, g)
	a = m.M
	if 0 <= aV {
		goto h
	}
	S = -1
v:
	if S < 0 {
		b = c
		goto a
	}
	D = 0
	h = Fn2642(m, D, 20482616, D, l0, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = h
	if h == 0 {
		b = c
		goto a
	}
	aY = Fn2608(m, h)
	a = m.M
	if aY != 0 {
		goto i
	}
	aZ = Fn2678(m, h)
	a = m.M
	if 0 <= aZ {
		goto i
	}
	T = -1
w:
	if T < 0 {
		b = c
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	U = 0
	i = Fn2642(m, U, 20487712, U, l0, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+56))) = i
	if i == 0 {
		b = c
		goto a
	}
	a3 = Fn2608(m, i)
	a = m.M
	if a3 != 0 {
		goto j
	}
	a4 = Fn2678(m, i)
	a = m.M
	if 0 <= a4 {
		goto j
	}
	V = -1
x:
	if V < 0 {
		b = c
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	W = 0
	j = Fn2642(m, W, 20484888, W, l0, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+20))) = j
	if j == 0 {
		b = c
		goto a
	}
	a8 = Fn2608(m, j)
	a = m.M
	if a8 != 0 {
		goto k
	}
	a9 = Fn2678(m, j)
	a = m.M
	if 0 <= a9 {
		goto k
	}
	X = -1
y:
	if X < 0 {
		b = c
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Y = 0
	k = Fn2642(m, Y, 20482664, Y, l0, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+16))) = k
	if k == 0 {
		b = c
		goto a
	}
	bd = Fn2608(m, k)
	a = m.M
	if bd != 0 {
		goto l
	}
	be = Fn2678(m, k)
	a = m.M
	if 0 <= be {
		goto l
	}
	Z = -1
z:
	if Z < 0 {
		b = c
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aa = 0
	l = Fn2642(m, aa, 20484240, aa, l0, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+44))) = l
	if l == 0 {
		b = c
		goto a
	}
	bi = Fn2608(m, l)
	a = m.M
	if bi != 0 {
		goto m
	}
	bj = Fn2678(m, l)
	a = m.M
	if 0 <= bj {
		goto m
	}
	ab = -1
A:
	if ab < 0 {
		b = c
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ac = 0
	n = Fn2642(m, ac, 20485104, ac, l0, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+36))) = n
	if n == 0 {
		b = c
		goto a
	}
	bn = Fn2608(m, n)
	a = m.M
	if bn != 0 {
		goto n
	}
	bo = Fn2678(m, n)
	a = m.M
	if 0 <= bo {
		goto n
	}
	ad = -1
B:
	if ad < 0 {
		b = c
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ae = 0
	o = Fn2642(m, ae, 20485000, ae, l0, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+32))) = o
	if o == 0 {
		b = c
		goto a
	}
	bs = Fn2608(m, o)
	a = m.M
	if bs != 0 {
		goto o
	}
	bt = Fn2678(m, o)
	a = m.M
	if 0 <= bt {
		goto o
	}
	af = -1
C:
	if af < 0 {
		b = c
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ag = 0
	p = Fn2642(m, ag, 20485208, ag, l0, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+24))) = p
	if p == 0 {
		b = c
		goto a
	}
	bx = Fn2608(m, p)
	a = m.M
	if bx != 0 {
		goto p
	}
	by = Fn2678(m, p)
	a = m.M
	if 0 <= by {
		goto p
	}
	ah = -1
D:
	if ah < 0 {
		b = c
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ai = 0
	q = Fn2642(m, ai, 20485320, ai, l0, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+28))) = q
	if q == 0 {
		b = c
		goto a
	}
	bC = Fn2608(m, q)
	a = m.M
	if bC != 0 {
		goto q
	}
	bD = Fn2678(m, q)
	a = m.M
	if 0 <= bD {
		goto q
	}
	aj = -1
E:
	if aj < 0 {
		b = c
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ak = 0
	r = Fn2642(m, ak, 20483400, ak, l0, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+48))) = r
	if r == 0 {
		b = c
		goto a
	}
	bH = Fn2608(m, r)
	a = m.M
	if bH != 0 {
		goto r
	}
	bI = Fn2678(m, r)
	a = m.M
	if 0 <= bI {
		goto r
	}
	al = -1
F:
	if al < 0 {
		b = c
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d+56)))
	am = 0
	s = Fn2642(m, am, 20489368, am, l0, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+52))) = s
	if s == 0 {
		b = c
		goto a
	}
	bM = Fn2608(m, s)
	a = m.M
	if bM != 0 {
		goto s
	}
	bN = Fn2678(m, s)
	a = m.M
	if 0 <= bN {
		goto s
	}
	an = -1
G:
	if an < 0 {
		b = c
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d+56)))
	ao = 0
	t = Fn2642(m, ao, 20487928, ao, l0, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+60))) = t
	if t == 0 {
		b = c
		goto a
	}
	bR = Fn2608(m, t)
	a = m.M
	if bR != 0 {
		goto t
	}
	bS = Fn2678(m, t)
	a = m.M
	if 0 <= bS {
		goto t
	}
	ap = -1
H:
	b = ap >> 31
a:
	m.G0 = e + 16
	return b
e:
	if I != 0 {
		goto I
	}
	K = -1
	aB = Fn4117(m)
	a = m.M
	if aB != 0 {
		v = K
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn4116(m, aC, 16986391)
	a = m.M
	v = K
	goto b
I:
	L = Fn2105(m, l0)
	a = m.M
	if L == 0 {
		aD = *(*int32)(unsafe.Add(a, _consts[37]))
		aE = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(x))) = aE
		aF = Fn4103(m, aD, 16964383, x)
		a = m.M
		v = -1
		goto b
	}
	aG = Fn1870(m, L, 16885759, I)
	a = m.M
	v = aG
	goto b
f:
	if N != 0 {
		goto J
	}
	P = -1
	aK = Fn4117(m)
	a = m.M
	if aK != 0 {
		w = P
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn4116(m, aL, 16986391)
	a = m.M
	w = P
	goto c
J:
	Q = Fn2105(m, l0)
	a = m.M
	if Q == 0 {
		aM = *(*int32)(unsafe.Add(a, _consts[37]))
		aN = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(y))) = aN
		aO = Fn4103(m, aM, 16964383, y)
		a = m.M
		w = -1
		goto c
	}
	aP = Fn1870(m, Q, 16864102, N)
	a = m.M
	w = aP
	goto c
g:
	aS = Fn2619(m, f)
	a = m.M
	aT = Fn4654(m, l0, aS, f)
	a = m.M
	R = aT
	goto u
h:
	aW = Fn2619(m, g)
	a = m.M
	aX = Fn4654(m, l0, aW, g)
	a = m.M
	S = aX
	goto v
i:
	a0 = Fn2619(m, h)
	a = m.M
	a1 = Fn4654(m, l0, a0, h)
	a = m.M
	T = a1
	goto w
j:
	a5 = Fn2619(m, i)
	a = m.M
	a6 = Fn4654(m, l0, a5, i)
	a = m.M
	V = a6
	goto x
k:
	ba = Fn2619(m, j)
	a = m.M
	bb = Fn4654(m, l0, ba, j)
	a = m.M
	X = bb
	goto y
l:
	bf = Fn2619(m, k)
	a = m.M
	bg = Fn4654(m, l0, bf, k)
	a = m.M
	Z = bg
	goto z
m:
	bk = Fn2619(m, l)
	a = m.M
	bl = Fn4654(m, l0, bk, l)
	a = m.M
	ab = bl
	goto A
n:
	bp = Fn2619(m, n)
	a = m.M
	bq = Fn4654(m, l0, bp, n)
	a = m.M
	ad = bq
	goto B
o:
	bu = Fn2619(m, o)
	a = m.M
	bv = Fn4654(m, l0, bu, o)
	a = m.M
	af = bv
	goto C
p:
	bz = Fn2619(m, p)
	a = m.M
	bA = Fn4654(m, l0, bz, p)
	a = m.M
	ah = bA
	goto D
q:
	bE = Fn2619(m, q)
	a = m.M
	bF = Fn4654(m, l0, bE, q)
	a = m.M
	aj = bF
	goto E
r:
	bJ = Fn2619(m, r)
	a = m.M
	bK = Fn4654(m, l0, bJ, r)
	a = m.M
	al = bK
	goto F
s:
	bO = Fn2619(m, s)
	a = m.M
	bP = Fn4654(m, l0, bO, s)
	a = m.M
	an = bP
	goto G
t:
	bT = Fn2619(m, t)
	a = m.M
	bU = Fn4654(m, l0, bT, t)
	a = m.M
	ap = bU
	goto H
}
func Fn7393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aM, b, aN, aO, K, aP, aQ, aR, aS, e, aT, aU, aV, aW, aX, aY int32
	var aZ, L, N, O, a0, a1, P, Q, a2, R, x, a3, y, a4, a5, a6 int32
	var z, a7, a8, S, a9, ba, T, bb, bc, U, bd, A, V, be, bf, h int32
	var B, W, X, i, Y, Z, aa, bg, bh, ab, ac, o, ad, ae, af, bi int32
	var ag, p, ah, ai, aj, ak, C, al, am, D, q, bj, an, r, bk, s int32
	var t, ao, ap, u, bl, bm, bn, f, bo, bp, bq, br, bs, bt, bu, aq int32
	var ar, as, bv, bw, at, au, bx, av, E, by, F, bz, bA, bB, G, bC int32
	var bD, aw, bE, bF, ax, bG, g, bH, ay, j, az, aA, H, aB, c, bI int32
	var I, aC, v, aD, aE, aF, aG, k, aH, aI, l, d, aJ, J, w, bJ int32
	var aK, n int32
	var bK, bL, aL int64
	_, _, _, _, _, _, _, _ = aX, a0, a7, bj, bs, bv, bC, bJ
	aM = m.G0
	b = aM - 16
	m.G0 = b
	aN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < aN {
		goto q
	}
	aO = 0
	K = *(*int32)(unsafe.Add(a, _consts[17]))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aP == aO {
		goto r
	}
	Fn4116(m, K, 16954067)
	a = m.M
	n = 0
d:
	m.G0 = b + 16
	return n
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	bK = Fn4870(m, 0)
	a = m.M
	aR = Fn4595(m, aQ, bK, 0)
	a = m.M
	if aR != 0 {
		goto j
	}
	aS = m.G0
	e = aS - 32
	m.G0 = e
	aT = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	aU = Fn5115(m)
	a = m.M
	if aT != aU {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[16]))
	aX = Fn4103(m, aW, 16983070, e)
	a = m.M
	x = aV
k:
	m.G0 = e + 32
	if x != 0 {
		goto j
	}
	n = 0
	goto d
r:
	Fn4116(m, K, 16801249)
	a = m.M
	n = 0
	goto d
j:
	a3 = m.G0
	y = a3 - 16
	m.G0 = y
	a4 = *(*int32)(unsafe.Add(a, _consts[186]))
	if a4 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[186])) = 1
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if a5 != 0 {
		goto t
	}
	a6 = 1
	*(*uint8)(unsafe.Add(a, _consts[187])) = uint8(a6)
t:
	z = 20244208
	a7 = Fn12477(m, z)
	a = m.M
	a8 = Fn12478(m, z, 20130272)
	a = m.M
	if a8 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = z
l:
	S = Fn12488(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = S
	m.G0 = y + 16
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = S
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if a9 == 0 {
		goto u
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if ba == 0 {
		goto v
	}
	T = 8
	bb = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+T)))
	i = int32(uint32(bc) >> 31)
f:
	Y = 0
	if i < Y {
		d = Y
		goto b
	}
	if i == 0 {
		goto w
	}
u:
	Z = 20198636
	aa = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < aa {
		d = Z
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = aa + 1
	d = Z
b:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = aJ
	J = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bJ = base.B2i32(w == 1)
	if w == 1 {
		goto x
	}
	aK = w
y:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aK)
	if w == 1 {
		goto z
	}
	Fn4611(m, J)
	a = m.M
z:
	n = d
	goto d
s:
	aY = *(*int32)(unsafe.Add(a, _consts[3]))
	aZ = Fn4735(m, aY)
	a = m.M
	L = Fn4272(m)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if aZ == 0 {
		O = 1
		a0 = Fn5125(m, N, O)
		a = m.M
		Fn4273(m, L)
		a = m.M
		x = O
		goto k
	}
	a1 = Fn5123(m, N, 1000000, 0)
	a = m.M
	Fn4273(m, L)
	a = m.M
	P = 1
	if a1 == P {
		x = P
		goto k
	}
	Q = Fn2154(m, l0)
	a = m.M
	if Q == 0 {
		R = 16998440
		goto A
	}
	a2 = Fn3115(m, Q)
	a = m.M
	R = a2
A:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = R
	Fn4738(m, 16782082, 16846685, e+16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0+28))))
	if bg == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bh == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ab == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	ac = 0
	o = Fn873(m, 20282544, b+4, -2147483646, ac)
	a = m.M
	if o == ac {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto c
	}
	Fn2144(m, o)
	a = m.M
c:
	aj = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, _consts[43])) = ak
	if ak != 0 {
		goto g
	}
	Fn2144(m, 20198636)
	a = m.M
g:
	C = 0
	al = l0 + 100
	*(*int32)(unsafe.Add(a, uint32(al))) = C
	am = l0 + 96
	D = *(*int32)(unsafe.Add(a, uint32(am)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bj = base.B2i32(q == 1)
	if q == 1 {
		goto C
	}
	an = q
D:
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(an)
	if q == 1 {
		goto E
	}
	Fn4611(m, D)
	a = m.M
E:
	r = 0
	bk = m.G0
	s = bk - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l0
	t = Fn873(m, 20290124, s+12, -2147483647, r)
	a = m.M
	if t != 0 {
		goto F
	}
	u = -1
h:
	m.G0 = s + 16
	bl = *(*int32)(unsafe.Add(a, uint32(am)))
	bL = Fn4870(m, 0)
	a = m.M
	bm = Fn4595(m, bl, bL, 0)
	a = m.M
	if bm != 0 {
		goto m
	}
	bn = m.G0
	f = bn - 32
	m.G0 = f
	bo = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	bp = Fn5115(m)
	a = m.M
	if bo != bp {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[16]))
	bs = Fn4103(m, br, 16983070, f)
	a = m.M
	E = bq
n:
	m.G0 = f + 32
	if E != 0 {
		goto m
	}
	n = 0
	goto d
v:
	U = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if U < bd {
		goto H
	}
	A = 0
	V = *(*int32)(unsafe.Add(a, _consts[17]))
	be = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if be == A {
		goto I
	}
	Fn4116(m, V, 16954067)
	a = m.M
	d = A
	goto b
H:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = Fn2167(m, bf, 20286236)
	a = m.M
	if h == 0 {
		d = U
		goto b
	}
	B = Fn2163(m, h)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		i = B
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		i = B
		goto f
	}
	Fn2144(m, h)
	a = m.M
	i = B
	goto f
I:
	Fn4116(m, V, 16801249)
	a = m.M
	d = A
	goto b
B:
	af = 0
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = bi + 88
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	if p == af {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto i
	}
	Fn2144(m, p)
	a = m.M
i:
	goto c
C:
	an = C
	goto D
F:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		u = r
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		u = r
		goto h
	}
	Fn2144(m, t)
	a = m.M
	u = r
	goto h
m:
	by = m.G0
	F = by - 16
	m.G0 = F
	bz = *(*int32)(unsafe.Add(a, _consts[186]))
	if bz != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[186])) = 1
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if bA != 0 {
		goto J
	}
	bB = 1
	*(*uint8)(unsafe.Add(a, _consts[187])) = uint8(bB)
J:
	G = 20244208
	bC = Fn12477(m, G)
	a = m.M
	bD = Fn12478(m, G, 20130272)
	a = m.M
	if bD != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = G
o:
	aw = Fn12488(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aw
	m.G0 = F + 16
	*(*int32)(unsafe.Add(a, uint32(al))) = aw
	if -1 < u {
		g = C
		goto K
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = bF + 88
	bG = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bE
	g = bG
K:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bH
	ay = 0
	j = Fn873(m, 20286208, b+12, -2147483647, ay)
	a = m.M
	az = l0 + 48
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA == ay {
		goto L
	}
	Fn2365(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
L:
	if g != 0 {
		goto M
	}
	l = j
e:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = aL
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = aL
	d = l
	goto b
G:
	bt = *(*int32)(unsafe.Add(a, _consts[3]))
	bu = Fn4735(m, bt)
	a = m.M
	aq = Fn4272(m)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if bu == 0 {
		as = 1
		bv = Fn5125(m, ar, as)
		a = m.M
		Fn4273(m, aq)
		a = m.M
		E = as
		goto n
	}
	bw = Fn5123(m, ar, 1000000, 0)
	a = m.M
	Fn4273(m, aq)
	a = m.M
	at = 1
	if bw == at {
		E = at
		goto n
	}
	au = Fn2154(m, l0)
	a = m.M
	if au == 0 {
		av = 16998440
		goto N
	}
	bx = Fn3115(m, au)
	a = m.M
	av = bx
N:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = av
	Fn4738(m, 16782082, 16846685, f+16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if g == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = H + 88
	c = *(*int32)(unsafe.Add(a, uint32(aB)))
	if c != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = g
p:
	k = 0
	if j == k {
		l = k
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		l = k
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		l = k
		goto e
	}
	Fn2144(m, j)
	a = m.M
	l = k
	goto e
a:
	goto p
O:
	bI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bI == 0 {
		goto P
	}
	I = H + 88
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = aC
	Fn1104(m, c, g)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	if v == aC {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto a
	}
	Fn2144(m, v)
	a = m.M
	goto p
P:
	*(*int32)(unsafe.Add(a, uint32(H+88))) = g
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
x:
	aK = aJ
	goto y
}
func Fn7466(m *base.Module, l0 int32) int32 {
	a := m.M
	var aw, c, b, ax, H, I, J, K, ay, o, g, az, aA, aB, aC, aD int32
	var i, L, aE, N, p, v, j, q, n, aF, aG, aH, aI, k, O, aJ int32
	var P, Q, R, e, aK, s, S, aL, aM, aN, aO, aP, T, U, aQ, w int32
	var x, V, y, aR, h, aS, aT, W, X, aU, z, Y, Z, aa, aV, t int32
	var ab, aW, aX, aY, aZ, ac, a0, a1, a2, a3, A, a4, a5, ad, ae, B int32
	var af, a6, ag, a7, f, ah, ai, l, a8, a9, aj, ak, u, al, am, C int32
	var ba, D, bb, bc, r, an, bd, ao, ap, E, F, aq, ar, as, at, G int32
	var au, av, d int32
	_, _ = aP, aZ
	aw = m.G0
	c = aw - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	if b != 0 {
		goto n
	}
	d = 0
a:
	m.G0 = c + 16
	return d
n:
	ax = *(*int32)(unsafe.Add(a, uint32(b+4)))
	H = *(*int32)(unsafe.Add(a, uint32(ax+84)))
	if H&134217728 == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		f = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 1
	f = b
c:
	*(*int64)(unsafe.Add(a, uint32(l0+76))) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if l != 0 {
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[17]))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if a9 < 1 {
		goto q
	}
	aj = 16954031
r:
	Fn4116(m, a8, aj)
	a = m.M
s:
	C = 0
	ba = m.G0
	D = ba - 16
	m.G0 = D
	bb = *(*int32)(unsafe.Add(a, _consts[90]))
	bc = Fn4122(m, bb)
	a = m.M
	if bc == C {
		E = C
		goto g
	}
	r = Fn4125(m)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(r+36)))
	if an == 0 {
		goto h
	}
	bd = Fn1653(m, an, D+12)
	a = m.M
	Fn4127(m)
	a = m.M
	if bd != 27 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto i
	}
	Fn2144(m, r)
	a = m.M
i:
	E = 1
g:
	m.G0 = D + 16
	if E != 0 {
		goto d
	}
	F = -1
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		d = F
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		d = F
		goto a
	}
	Fn2144(m, f)
	a = m.M
	d = F
	goto a
o:
	if H&268435456 == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if J&32 == 0 {
		goto u
	}
	if J&64 != 0 {
		goto v
	}
	K = 28
w:
	o = b + K
x:
	g = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if -1 < g {
		goto y
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn4116(m, aA, 16907759)
	a = m.M
	j = az
b:
	if j != 0 {
		f = j
		goto c
	}
	d = -1
	goto a
t:
	q = -1
	n = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if q < n {
		goto z
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn4116(m, aG, 16907759)
	a = m.M
	e = aF
e:
	if e == 0 {
		d = q
		goto a
	}
	aK = m.G0
	s = aK - 16
	m.G0 = s
	S = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(S+87))))
	if aL&8 != 0 {
		goto A
	}
	aM = *(*int32)(unsafe.Add(a, uint32(S+12)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[22]))
	aP = Fn4103(m, aO, 16944285, s)
	a = m.M
	T = aN
B:
	m.G0 = s + 16
	U = b + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if aQ < 1 {
		f = e
		goto c
	}
	w = 0
	x = w
	V = w
	y = w
C:
	aR = *(*int32)(unsafe.Add(a, uint32(b+12)))
	h = *(*int32)(unsafe.Add(a, uint32(aR+x)))
	aS = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+87))))
	if aT&16 == 0 {
		goto D
	}
	W = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if W&32 == 0 {
		goto E
	}
	if W&64 != 0 {
		goto F
	}
	X = 28
G:
	z = h + X
H:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	Y = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	B = Y
	af = z
I:
	if B == 0 {
		goto J
	}
	base.MemoryCopy(m, T+y, af, B)
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = V + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if ag < a7 {
		x = x + 4
		V = ag
		y = a6 + y
		goto C
	}
	f = e
	goto c
u:
	ay = *(*int32)(unsafe.Add(a, uint32(b+28)))
	o = ay
	goto x
v:
	K = 20
	goto w
y:
	if o == 0 {
		goto K
	}
	if g == 1 {
		aB = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
		j = aB*24 + 20268852
		goto b
	}
K:
	if g == 0 {
		j = 20268832
		goto b
	}
	if !(uint32(g) < 2147483631) {
		aC = 0
		aD = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, aD, 16928966)
		a = m.M
		j = aC
		goto b
	}
	i = Fn2372(m, g+17)
	a = m.M
	if i == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20154224
	L = *(*int32)(unsafe.Add(a, _consts[189]))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = L + 1
M:
	Fn2197(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = g
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(i+g+16))) = uint8(aE)
	p = i
N:
	if o == 0 {
		v = p
		goto f
	}
	if g == 0 {
		v = p
		goto f
	}
	base.MemoryCopy(m, p+16, o, g)
	j = p
	goto b
f:
	j = v
	goto b
L:
	N = Fn4137(m)
	a = m.M
	if N != 0 {
		p = N
		goto N
	}
	v = 0
	goto f
z:
	if n == 0 {
		e = 20268832
		goto e
	}
	if !(uint32(n) < 2147483631) {
		aH = 0
		aI = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, aI, 16928966)
		a = m.M
		e = aH
		goto e
	}
	k = Fn2372(m, n+17)
	a = m.M
	if k == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20154224
	O = *(*int32)(unsafe.Add(a, _consts[189]))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = O + 1
P:
	Fn2197(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(k+8))) = n
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(k+n+16))) = uint8(aJ)
	Q = k
Q:
	R = Q
R:
	e = R
	goto e
O:
	P = Fn4137(m)
	a = m.M
	if P != 0 {
		Q = P
		goto Q
	}
	R = 0
	goto R
A:
	T = e + 16
	goto B
D:
	Z = c + 8
	aa = c + 4
	aV = m.G0
	t = aV - 16
	m.G0 = t
	if Z != 0 {
		goto S
	}
	Fn4147(m, 16960689, 1352)
	a = m.M
j:
	A = -1
k:
	m.G0 = t + 16
	if A < 0 {
		goto T
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = a4
	af = a5
	goto I
E:
	aU = *(*int32)(unsafe.Add(a, uint32(h+28)))
	z = aU
	goto H
F:
	X = 20
	goto G
T:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		d = q
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		d = q
		goto a
	}
	Fn2144(m, e)
	a = m.M
	d = q
	goto a
S:
	ab = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ab+87))))
	if aW&8 == 0 {
		aX = *(*int32)(unsafe.Add(a, uint32(ab+12)))
		*(*int32)(unsafe.Add(a, uint32(t))) = aX
		aY = *(*int32)(unsafe.Add(a, _consts[22]))
		aZ = Fn4103(m, aY, 16944285, t)
		a = m.M
		goto j
	}
	ac = h + 16
	*(*int32)(unsafe.Add(a, uint32(Z))) = ac
	if aa != 0 {
		a0 = *(*int32)(unsafe.Add(a, uint32(h+8)))
		*(*int32)(unsafe.Add(a, uint32(aa))) = a0
		A = 0
		goto k
	}
	a1 = Fn12685(m, ac)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a1 == a2 {
		A = 0
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, a3, 16912549)
	a = m.M
	goto j
U:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto l
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto l
	}
	Fn2144(m, f)
	a = m.M
l:
	G = 0
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		d = G
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		d = G
		goto a
	}
	Fn2144(m, u)
	a = m.M
	d = G
	goto a
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	u = Fn873(m, 20302124, c+8, -2147483646, 0)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto m
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto m
	}
	Fn2144(m, l)
	a = m.M
m:
	if u != 0 {
		goto U
	}
	goto s
q:
	aj = 16801249
	goto r
h:
	Fn4105(m, r)
	a = m.M
	E = C
	goto g
}
func Fn7821(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ch, b, ci, D, a1, cj, ck, cl, cm, cn, co, a2, k, aj, E, ak int32
	var al, am, F, a3, G, H, a4, a5, a6, a7, cp, l, cq, cr, cs, an int32
	var ao, ct, cu, cv, ap, aq, I, ar, as, at, J, a8, K, L, a9, ba int32
	var bb, bc, cw, n, cx, cy, cz, au, av, cA, cB, cC, cD, cE, aw, ax int32
	var N, ay, az, aA, O, bd, P, Q, cF, aB, R, aC, aD, aE, S, be int32
	var T, U, aF, bf, cG, cH, bg, v, cI, cJ, cK, bh, V, W, cL, cM int32
	var bi, o, bj, bk, bl, bm, bn, aG, bo, cN, bp, cO, c, X, bq, br int32
	var cP, cQ, bs, cR, g, cS, q, bt, cT, aH, cU, cV, cW, aI, bu, bv int32
	var cX, w, aJ, bw, bx, Y, cY, cZ, c0, c1, by, bz, c2, h, c3, r int32
	var bA, c4, aK, c5, c6, c7, aL, bB, bC, c8, x, aM, bD, bE, Z, bF int32
	var bG, c9, i, da, s, bH, db, aN, dc, dd, de, aO, bI, bJ, df, y int32
	var aP, bK, bL, aa, bM, bN, dg, ab, aQ, dh, di, ac, dj, bO, z, j int32
	var dk, t, bP, dl, aR, dm, dn, do, aS, bQ, bR, dp, A, aT, bS, bT int32
	var ad, bU, bV, aU, bW, bX, e, bY, bZ, B, b0, b1, d int32
	var b2, aV, b3, ae, aW, b4, b5, dq, b6, aX, b7, af, aY, b8, b9, dr int64
	var ds, dt, du, dv, p, f, ag, dw, dx, C, ah, ca, dy, cb, cc, dz int64
	var cd, u, ai, ce, cf, aZ, a0 int64
	var cg, dA float64
	_, _, _, _, _ = cs, cz, cE, cG, cI
	ch = m.G0
	b = ch - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	ci = m.G0
	D = ci - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = b
	a1 = 4
	cj = *(*int32)(unsafe.Add(a, uint32(l1+a1)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(cj+87))))
	if ck&a1 != 0 {
		goto I
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn4116(m, cm, 16924329)
	a = m.M
	a2 = cl
J:
	m.G0 = D + 16
	if a2 == 0 {
		d = 0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17063712
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[190])))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if E == 0 {
		G = aj
		H = E
		goto d
	}
	if E != aj&255 {
		G = aj
		H = E
		goto d
	}
	ak = k + 1
	al = 16921110
K:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if F == 0 {
		G = am
		H = F
		goto d
	}
	a3 = 1
	if F == am&255 {
		ak = ak + a3
		al = al + a3
		goto K
	}
	G = am
	H = F
d:
	if H-G&255 != 0 {
		goto L
	}
	a4 = 0
	a5 = b + 8
	a6 = 16
	a7 = b + a6
	cp = m.G0
	l = cp - 32
	m.G0 = l
	cq = Fn12324(m, 20130276, l+a6)
	a = m.M
	if cq == a4 {
		goto M
	}
	cr = *(*int32)(unsafe.Add(a, _consts[90]))
	cs = Fn4141(m, cr)
	a = m.M
N:
	ap = -1
m:
	m.G0 = l + 32
	if 0 <= ap {
		goto c
	}
	d = a4
a:
	m.G0 = b + 48
	return d
I:
	cn = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	co = Fn4230(m, l1, l1+16, cn, 16876378, D+12, 0)
	a = m.M
	a2 = co
	goto J
b:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto n
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto n
	}
	Fn2144(m, c)
	a = m.M
n:
	B = 0
	if e == B {
		d = B
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		d = B
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		d = B
		goto a
	}
	Fn2144(m, e)
	a = m.M
	d = B
	goto a
O:
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto o
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto o
	}
	Fn2144(m, g)
	a = m.M
o:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c2 != 0 {
		goto P
	}
	h = 20150632
Q:
	if h == 0 {
		e = X
		goto b
	}
	c3 = m.G0
	r = c3 - 16
	m.G0 = r
	bA = Fn3052(m, 16959679)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bA
	if bA != 0 {
		goto R
	}
	Z = -1
e:
	m.G0 = r + 16
	if Z != -1 {
		goto S
	}
	e = h
	goto b
T:
	c0 = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, c1, 16895917)
	a = m.M
	d = c0
	goto a
U:
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, cZ, 16948698)
	a = m.M
	d = cY
	goto a
c:
	bh = 0
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[25])))
	if W == bh {
		goto V
	}
	cL = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[25]))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[26]))) = cM + -1
	Fn2197(m, W)
	a = m.M
	o = W
W:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[3]))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+3836)))
	bm = bl + 4
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	aG = o + -8
	*(*int32)(unsafe.Add(a, uint32(bn))) = aG
	bo = o + -4
	cN = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn | cN&3
	*(*int32)(unsafe.Add(a, uint32(o+28))) = bj
	*(*int32)(unsafe.Add(a, uint32(o+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(o+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(o+8))) = bj
	bp = bk + 3824
	cO = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = cO + 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bl
	*(*int32)(unsafe.Add(a, uint32(bm))) = aG
	c = o
X:
	if c == 0 {
		d = bh
		goto a
	}
	X = 0
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	br = Fn12685(m, bq)
	a = m.M
	if -1 < br {
		goto Y
	}
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, cQ, 16900328)
	a = m.M
	g = cP
Z:
	if g == 0 {
		e = X
		goto b
	}
	cS = m.G0
	q = cS - 16
	m.G0 = q
	bt = Fn3052(m, 16881155)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bt
	if bt != 0 {
		goto aa
	}
	Y = -1
f:
	m.G0 = q + 16
	if Y != -1 {
		goto O
	}
	e = g
	goto b
L:
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[191])))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if I == 0 {
		K = aq
		L = I
		goto g
	}
	if I != aq&255 {
		K = aq
		L = I
		goto g
	}
	ar = k + 1
	as = 16959680
ab:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if J == 0 {
		K = at
		L = J
		goto g
	}
	a8 = 1
	if J == at&255 {
		ar = ar + a8
		as = as + a8
		goto ab
	}
	K = at
	L = J
g:
	if L-K&255 != 0 {
		goto ac
	}
	a9 = 0
	ba = b + 8
	bb = 16
	bc = b + bb
	cw = m.G0
	n = cw - 32
	m.G0 = n
	cx = Fn12324(m, 20130272, n+bb)
	a = m.M
	if cx == a9 {
		goto ad
	}
	cy = *(*int32)(unsafe.Add(a, _consts[90]))
	cz = Fn4141(m, cy)
	a = m.M
p:
	aw = -1
q:
	m.G0 = n + 32
	if 0 <= aw {
		goto c
	}
	d = a9
	goto a
M:
	b2 = 9223372036854775807
	aV = *(*int64)(unsafe.Add(a, uint32(l)+16))
	b3 = aV + 9223372036
	if uint64(b3) < 18446744073 {
		goto ae
	}
	ae = aV>>63 ^ b2
af:
	an = *(*int32)(unsafe.Add(a, uint32(l)+24))
	aW = base.I64_extend_i32_s(an)
	if an < 1 {
		goto ag
	}
	if aW^9223372036854775807 < ae {
		b5 = b2
		goto r
	}
s:
	*(*int64)(unsafe.Add(a, uint32(a5))) = ae + aW
	if 18446744073 <= uint64(b3) {
		goto t
	}
	ao = 0
	if a7 == ao {
		ap = ao
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = 17037992
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 4294967296
	ct = Fn12323(m, 20130276, l)
	a = m.M
	if ct != 0 {
		cg = float64(1e-09)
		goto ah
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dq = *(*int64)(unsafe.Add(a, uint32(l)))
	cg = base.F64_add(base.F64_mul(base.F64_convert_i32_s(cu), float64(1e-09)), base.F64_convert_i64_s(dq))
ah:
	*(*float64)(unsafe.Add(a, uint32(b+32))) = cg
	ap = ao
	goto m
ae:
	ae = aV * 1000000000
	goto af
t:
	cv = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, cv, 16803517)
	a = m.M
	goto N
r:
	*(*int64)(unsafe.Add(a, uint32(a5))) = b5
	goto t
ag:
	if an == 0 {
		goto s
	}
	b4 = int64(-9223372036854775807 - 1)
	if b4-aW <= ae {
		goto s
	}
	b5 = b4
	goto r
ac:
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[192])))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if N == 0 {
		P = ax
		Q = N
		goto h
	}
	if N != ax&255 {
		P = ax
		Q = N
		goto h
	}
	ay = k + 1
	az = 16865307
ai:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if O == 0 {
		P = aA
		Q = O
		goto h
	}
	bd = 1
	if O == aA&255 {
		ay = ay + bd
		az = az + bd
		goto ai
	}
	P = aA
	Q = O
h:
	if Q-P&255 != 0 {
		goto aj
	}
	cF = Fn4890(m, b+8, b+16)
	a = m.M
	if 0 <= cF {
		goto c
	}
	d = 0
	goto a
ad:
	b6 = 9223372036854775807
	aX = *(*int64)(unsafe.Add(a, uint32(n)+16))
	b7 = aX + 9223372036
	if uint64(b7) < 18446744073 {
		goto ak
	}
	af = aX>>63 ^ b6
al:
	au = *(*int32)(unsafe.Add(a, uint32(n)+24))
	aY = base.I64_extend_i32_s(au)
	if au < 1 {
		goto am
	}
	if aY^9223372036854775807 < af {
		b9 = b6
		goto u
	}
v:
	*(*int64)(unsafe.Add(a, uint32(ba))) = af + aY
	if 18446744073 <= uint64(b7) {
		goto w
	}
	av = 0
	if bc == av {
		aw = av
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = 17038022
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 1
	cA = Fn12323(m, 20130272, n)
	a = m.M
	if cA != 0 {
		goto an
	}
	cB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dr = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b+32))) = base.F64_add(base.F64_mul(base.F64_convert_i32_s(cB), float64(1e-09)), base.F64_convert_i64_s(dr))
	aw = av
	goto q
ak:
	af = aX * 1000000000
	goto al
an:
	cD = *(*int32)(unsafe.Add(a, _consts[90]))
	cE = Fn4141(m, cD)
	a = m.M
	goto p
w:
	cC = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, cC, 16803517)
	a = m.M
	goto p
u:
	*(*int64)(unsafe.Add(a, uint32(ba))) = b9
	goto w
am:
	if au == 0 {
		goto v
	}
	b8 = int64(-9223372036854775807 - 1)
	if b8-aY <= af {
		goto v
	}
	b9 = b8
	goto u
aj:
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[193])))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if R == 0 {
		T = aB
		U = R
		goto i
	}
	if R != aB&255 {
		T = aB
		U = R
		goto i
	}
	aC = k + 1
	aD = 16920998
ao:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if S == 0 {
		T = aE
		U = S
		goto i
	}
	be = 1
	if S == aE&255 {
		aC = aC + be
		aD = aD + be
		goto ao
	}
	T = aE
	U = S
i:
	if U-T&255 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17039499
	aF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bf = aF + 8
	ds = *(*int64)(unsafe.Add(a, uint32(bf)))
	dt = *(*int64)(unsafe.Add(a, uint32(aF+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_div(base.F64_div(base.F64_convert_i64_s(ds), base.F64_convert_i64_s(dt)), float64(1e+09))
	cG = 0
	cH = m.G0
	bg = 16
	v = cH - bg
	m.G0 = v
	cI = Fn12324(m, 20130272, v)
	a = m.M
	du = *(*int64)(unsafe.Add(a, _consts[194]))
	dv = *(*int64)(unsafe.Add(a, uint32(v)))
	cJ = *(*int32)(unsafe.Add(a, _consts[195]))
	cK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.G0 = v + bg
	p = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(dv-du), float64(1e+09)), base.F64_convert_i32_s(cJ)), base.F64_convert_i32_s(cK)))
	if p == -1 {
		goto U
	}
	f = *(*int64)(unsafe.Add(a, uint32(bf)))
	ag = *(*int64)(unsafe.Add(a, uint32(aF+16)))
	if ag != 1 {
		goto ap
	}
	if f == 0 {
		goto x
	}
	dw = base.I64_div_s(int64(-9223372036854775807-1), f)
	if p < dw {
		goto aq
	}
	dx = base.I64_div_s(int64(9223372036854775807), f)
	if p <= dx {
		goto x
	}
aq:
	a0 = p>>63 ^ 9223372036854775807
y:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	goto c
ap:
	C = base.I64_div_s(p, ag)
	if base.B2i32(f == 0) == 0 {
		goto ar
	}
	cd = 0
as:
	u = cd
	ai = C * f
at:
	if u < 1 {
		goto au
	}
	ce = 9223372036854775807
	if ai <= u^ce {
		goto j
	}
	aZ = ce
z:
	a0 = aZ
	goto y
x:
	a0 = f * p
	goto y
ar:
	ah = p - C*ag
	ca = base.I64_div_s(int64(-9223372036854775807-1), f)
	if ah < ca {
		goto av
	}
	dy = base.I64_div_s(int64(9223372036854775807), f)
	if ah <= dy {
		goto aw
	}
av:
	cb = ah>>63 ^ 9223372036854775807
ax:
	cc = base.I64_div_s(cb, ag)
	if C < ca {
		goto ay
	}
	dz = base.I64_div_s(int64(9223372036854775807), f)
	if C <= dz {
		cd = cc
		goto as
	}
ay:
	u = cc
	ai = C>>63 ^ 9223372036854775807
	goto at
aw:
	cb = ah * f
	goto ax
j:
	aZ = ai + u
	goto z
au:
	if u == 0 {
		goto j
	}
	cf = int64(-9223372036854775807 - 1)
	if ai < cf-u {
		aZ = cf
		goto z
	}
	goto j
V:
	bi = Fn4220(m, 20190240)
	a = m.M
	if bi != 0 {
		o = bi
		goto W
	}
	Fn1777(m, 20193444)
	a = m.M
	c = 0
	goto X
Y:
	bs = 0
	cR = Fn3050(m, bq, br, 1, bs, bs)
	a = m.M
	g = cR
	goto Z
aa:
	cT = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn3054(m, cT, q+12)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aH+87))))
	if cU&32 != 0 {
		goto az
	}
	if aH == 20193232 {
		goto aA
	}
	cV = Fn2627(m, aH, 20193232)
	a = m.M
	if cV == 0 {
		goto aB
	}
aA:
	cW = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, cW, 16792923)
	a = m.M
	w = -1
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bw {
		Y = w
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bx
	if bx != 0 {
		Y = w
		goto f
	}
	Fn2144(m, aJ)
	a = m.M
	Y = w
	goto f
az:
	aI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bu {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bu + 1
aC:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bv + 1
aD:
	cX = Fn1792(m, c, aI, g)
	a = m.M
	w = cX
	goto A
aB:
	Fn4147(m, 16960634, 2799)
	a = m.M
	w = -1
	goto A
P:
	h = 20150616
	goto Q
S:
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto B
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bG
	if bG != 0 {
		goto B
	}
	Fn2144(m, h)
	a = m.M
B:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c9 != 0 {
		goto aE
	}
	i = 20150632
aF:
	if i == 0 {
		e = X
		goto b
	}
	da = m.G0
	s = da - 16
	m.G0 = s
	bH = Fn3052(m, 16926717)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bH
	if bH != 0 {
		goto aG
	}
	aa = -1
k:
	m.G0 = s + 16
	if aa != -1 {
		goto aH
	}
	e = i
	goto b
R:
	c4 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn3054(m, c4, r+12)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c+4)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aK+87))))
	if c5&32 != 0 {
		goto aI
	}
	if aK == 20193232 {
		goto aJ
	}
	c6 = Fn2627(m, aK, 20193232)
	a = m.M
	if c6 == 0 {
		goto aK
	}
aJ:
	c7 = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, c7, 16792923)
	a = m.M
	x = -1
C:
	aM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bD {
		Z = x
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = bE
	if bE != 0 {
		Z = x
		goto e
	}
	Fn2144(m, aM)
	a = m.M
	Z = x
	goto e
aI:
	aL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bB + 1
aL:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bC + 1
aM:
	c8 = Fn1792(m, c, aL, h)
	a = m.M
	x = c8
	goto C
aK:
	Fn4147(m, 16960634, 2799)
	a = m.M
	x = -1
	goto C
aE:
	i = 20150616
	goto aF
aH:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto D
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto D
	}
	Fn2144(m, i)
	a = m.M
D:
	dA = *(*float64)(unsafe.Add(a, uint32(b)+32))
	dg = 0
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[196])))
	if aQ == dg {
		goto aN
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[196]))) = dh
	di = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[197]))) = di + -1
	z = aQ
E:
	Fn2197(m, z)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(z+8))) = dA
	j = z
aO:
	if j == 0 {
		e = X
		goto b
	}
	dk = m.G0
	t = dk - 16
	m.G0 = t
	bP = Fn3052(m, 16878058)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bP
	if bP != 0 {
		goto aP
	}
	ad = -1
l:
	m.G0 = t + 16
	if ad != -1 {
		goto aQ
	}
	e = j
	goto b
aG:
	db = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn3054(m, db, s+12)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aN+87))))
	if dc&32 != 0 {
		goto aR
	}
	if aN == 20193232 {
		goto aS
	}
	dd = Fn2627(m, aN, 20193232)
	a = m.M
	if dd == 0 {
		goto aT
	}
aS:
	de = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, de, 16792923)
	a = m.M
	y = -1
F:
	aP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bK {
		aa = y
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = bL
	if bL != 0 {
		aa = y
		goto k
	}
	Fn2144(m, aP)
	a = m.M
	aa = y
	goto k
aR:
	aO = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bI {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bI + 1
aU:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ + 1
aV:
	df = Fn1792(m, c, aO, i)
	a = m.M
	y = df
	goto F
aT:
	Fn4147(m, 16960634, 2799)
	a = m.M
	y = -1
	goto F
aN:
	ac = Fn2372(m, 16)
	a = m.M
	if ac == 0 {
		dj = Fn4137(m)
		a = m.M
		j = dj
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = 20182860
	bO = *(*int32)(unsafe.Add(a, _consts[198]))
	if 1073741823 < bO {
		z = ac
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[198])) = bO + 1
	z = ac
	goto E
aQ:
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bU {
		goto G
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bV
	if bV != 0 {
		goto G
	}
	Fn2144(m, j)
	a = m.M
G:
	aU = Fn2138(m, c)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		d = aU
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		d = aU
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = aU
	goto a
aP:
	dl = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn3054(m, dl, t+12)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aR+87))))
	if dm&32 != 0 {
		goto aW
	}
	if aR == 20193232 {
		goto aX
	}
	dn = Fn2627(m, aR, 20193232)
	a = m.M
	if dn == 0 {
		goto aY
	}
aX:
	do = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, do, 16792923)
	a = m.M
	A = -1
H:
	aT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bS {
		ad = A
		goto l
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = bT
	if bT != 0 {
		ad = A
		goto l
	}
	Fn2144(m, aT)
	a = m.M
	ad = A
	goto l
aW:
	aS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bQ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bQ + 1
aZ:
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bR + 1
a0:
	dp = Fn1792(m, c, aS, j)
	a = m.M
	A = dp
	goto H
aY:
	Fn4147(m, 16960634, 2799)
	a = m.M
	A = -1
	goto H
}
func Fn8087(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, aj, l, ak, al, q, r, k, am, s, an, t, ao, u, ap, aq int32
	var ar, as, v, at, au, w, n, av, x, aw, h, b, y, z, A, ax int32
	var ay, B, az, aA, C, D, aB, aC, aD, aE, E, F, G, e, aF, aG int32
	var aH, aI, aJ, aK, H, aL, aM, aN, I, o, aO, J, aP, aQ, i, c int32
	var K, L, N, aR, aS, O, aT, aU, P, Q, aV, aW, aX, aY, R, S int32
	var T, f, aZ, a0, a1, a2, a3, a4, U, a5, a6, a7, V, a8, W, p int32
	var a9, X, ba, bb, j, d, Y, Z, aa, bc, bd, ab, be, bf, ac, ad int32
	var bg, bh, bi, bj, ae, af, ag, g, bk, bl, bm, bn, bo, bp, ah, bq int32
	var br, bs int32
a:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ai != 0 {
		goto b
	}
	Fn8083(m, l0)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if aj != 0 {
		goto b
	}
	if l1 == 0 {
		return 0
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = I
	if l1 != 4 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if o < 0 {
		J = I
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	J = aO + o
h:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Fn8105(m, l0, J, aP-o, 1)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aQ
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(i)+28))
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
	if K != 16 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L + N
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[200]))))
	*(*uint8)(unsafe.Add(a, uint32(L+aR))) = uint8(aS)
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O + N
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[201]))))
	*(*uint8)(unsafe.Add(a, uint32(O+aT))) = uint8(aU)
	P = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[200]))) = uint16(P)
	R = P
j:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199]))) = R
k:
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	T = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(S) < uint32(T) {
		goto l
	}
	f = T
m:
	if f == 0 {
		goto c
	}
	if f == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, aZ, a0, f)
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a1 + f
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a2 + f
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = a3 + f
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a4 - f
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U - f
	if U != f {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a5
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if a7 != 0 {
		goto o
	}
	V = 2
p:
	return V
q:
	return 0
b:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = l
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(ak+al))))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[196])))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[196]))) = r + k
	am = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[202])))
	*(*uint8)(unsafe.Add(a, uint32(r+am))) = uint8(l)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[196]))) = s + k
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[202])))
	*(*uint8)(unsafe.Add(a, uint32(s+an))) = uint8(l)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[196]))) = t + k
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[202])))
	*(*uint8)(unsafe.Add(a, uint32(t+ao))) = uint8(q)
	u = l0 + 148 + q<<2
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	aq = ap + k
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ar + -1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	v = as + k
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = v
	at = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[196])))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[197])))
	if at != au {
		goto a
	}
	w = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if n < w {
		x = w
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = av + n
r:
	Fn8105(m, l0, x, v-n, 0)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aw
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(h)+28))
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	if y != 16 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + A
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))))
	*(*uint8)(unsafe.Add(a, uint32(z+ax))) = uint8(ay)
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + A
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))))
	*(*uint8)(unsafe.Add(a, uint32(B+az))) = uint8(aA)
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = uint16(C)
	E = C
t:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = E
u:
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(F) < uint32(G) {
		goto v
	}
	e = G
w:
	if e == 0 {
		goto d
	}
	if e == 0 {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, aF, aG, e)
x:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aH + e
	aI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI + e
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aJ + e
	aK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aK - e
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H - e
	if H != e {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
d:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if aN != 0 {
		goto a
	}
	goto q
s:
	if y < 8 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D + 1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))))
	*(*uint8)(unsafe.Add(a, uint32(D+aB))) = uint8(aC)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = uint16(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	E = aE + -8
	goto t
v:
	e = F
	goto w
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[196])))
	if a8 == 0 {
		goto e
	}
	W = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if p < W {
		X = W
		goto y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	X = a9 + p
y:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Fn8105(m, l0, X, ba-p, 0)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bb
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(j)+28))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	if Y != 16 {
		goto z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Z + aa
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[200]))))
	*(*uint8)(unsafe.Add(a, uint32(Z+bc))) = uint8(bd)
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ab + aa
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[201]))))
	*(*uint8)(unsafe.Add(a, uint32(ab+be))) = uint8(bf)
	ac = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[200]))) = uint16(ac)
	ae = ac
A:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199]))) = ae
B:
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(af) < uint32(ag) {
		goto C
	}
	g = ag
D:
	if g == 0 {
		goto f
	}
	if g == 0 {
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, bk, bl, g)
E:
	bm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bm + g
	bn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bn + g
	bo = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bo + g
	bp = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bp - g
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ah - g
	if ah != g {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bq
f:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+16))
	if bs != 0 {
		goto e
	}
	return 0
i:
	if K < 8 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q + 1
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[200]))))
	*(*uint8)(unsafe.Add(a, uint32(Q+aV))) = uint8(aW)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[201]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[200]))) = uint16(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
	R = aY + -8
	goto j
l:
	f = S
	goto m
o:
	V = 3
	goto p
e:
	return 1
z:
	if Y < 8 {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ad + 1
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[200]))))
	*(*uint8)(unsafe.Add(a, uint32(ad+bg))) = uint8(bh)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[201]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[200]))) = uint16(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	ae = bj + -8
	goto A
C:
	g = af
	goto D
}
func Fn8184(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int64
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, b1, d1, d2, d3, d4 int64
	var d5, b2, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int64
	var ek, el, em, en, eo, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, b3, b4, b5, b6, s, t int64
	var b7, b8, b9, u, ca, cb, cc, v, w, x, cd, ep, eq, er, es, aP int64
	var aQ, aR, c, aS, aT, aU, aV, aW, ce, aX, cf, aY, cg, ch, ci, aZ int64
	var a0, a1, a2, a3, cj, ck, cl, cm, cn, a4, a5, a6, a7, a8, co, cp int64
	var cq, cr, cs, a9, ba, bb, bc, bd, ct, cu, cv, cw, cx, et, cy, eu int64
	var ev, ew, ex, ey, ez, eA, eB, eC, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int64
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int64
	var fE, fF, fG, fH, cI, fI, fJ, fK, fL, fM, cJ, fN, fO, fP, fQ, fR int64
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, be, bf int64
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, cK, cL, cM, cN, y, z, cO, cP, cQ, A, cR, cS, cT int64
	var B, C, D, cU, f6, f7, f8, f9, bz, bA, bB, d, bC, bD, bE, bF int64
	var bG, cV, bH, cW, bI, cX, cY, cZ, bJ, bK, bL, bM, bN, c0, c1, c2 int64
	var c3, c4, bO, bP, bQ, bR, bS, c5, c6, c7, c8, c9, bT, bU, bV, bW int64
	var bX, da, db, dc, dd, de, ga, df, gb, gc, gd int64
	var ge, b, dg, dh, bY, di, dj, dk, f, h, i, j, k, E, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, bZ, l, gf, dl, dm, gg, dn, do, dp, dq, dr, ds, aa, dt, gh int32
	var du, dv, g, n, o, p, q, F, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, b0, r, gi, dw, dx int32
	var gj, dy, dz, dA, gk int32
	e = 0
	ge = m.G0
	b = ge - 720
	m.G0 = b
	base.MemoryFill(m, b+512, int32(0), int32(200))
	dg = 144
	dh = base.I32_div_u_s(l2, dg)
	if uint32(l2) < uint32(dg) {
		cz = e
		cA = e
		cB = e
		cC = e
		cD = e
		cE = e
		cF = e
		cG = e
		cH = e
	} else {
		bY = l1
		di = dh
		for {
			dj = 0
			base.MemoryFill(m, b+400, dj, int32(112))
			dk = b + 256
			base.MemoryCopy(m, dk, bY, int32(144))
			f = b + 512
			dB = *(*int64)(unsafe.Add(a, uint32(b+304)))
			dC = *(*int64)(unsafe.Add(a, uint32(b+312)))
			dD = *(*int64)(unsafe.Add(a, uint32(b+320)))
			dE = *(*int64)(unsafe.Add(a, uint32(b+328)))
			dF = *(*int64)(unsafe.Add(a, uint32(b+336)))
			dG = *(*int64)(unsafe.Add(a, uint32(b+344)))
			dH = *(*int64)(unsafe.Add(a, uint32(b+352)))
			dI = *(*int64)(unsafe.Add(a, uint32(b+360)))
			dJ = *(*int64)(unsafe.Add(a, uint32(b+368)))
			dK = *(*int64)(unsafe.Add(a, uint32(b+376)))
			dL = *(*int64)(unsafe.Add(a, uint32(b+384)))
			dM = *(*int64)(unsafe.Add(a, uint32(b+392)))
			dN = *(*int64)(unsafe.Add(a, uint32(b+400)))
			dO = *(*int64)(unsafe.Add(a, uint32(b+408)))
			dP = *(*int64)(unsafe.Add(a, uint32(b+416)))
			dQ = *(*int64)(unsafe.Add(a, uint32(b+424)))
			dR = *(*int64)(unsafe.Add(a, uint32(b+432)))
			dS = *(*int64)(unsafe.Add(a, uint32(b+440)))
			dT = *(*int64)(unsafe.Add(a, uint32(b+448)))
			dU = *(*int64)(unsafe.Add(a, uint32(b+296)))
			dV = *(*int64)(unsafe.Add(a, uint32(b+288)))
			dW = *(*int64)(unsafe.Add(a, uint32(b+280)))
			dX = *(*int64)(unsafe.Add(a, uint32(b+272)))
			dY = *(*int64)(unsafe.Add(a, uint32(b+264)))
			dZ = *(*int64)(unsafe.Add(a, uint32(dk)))
			d0 = *(*int64)(unsafe.Add(a, uint32(f)))
			b1 = dZ ^ d0
			*(*int64)(unsafe.Add(a, uint32(f))) = b1
			h = b + 520
			d1 = *(*int64)(unsafe.Add(a, uint32(h)))
			*(*int64)(unsafe.Add(a, uint32(h))) = dY ^ d1
			i = b + 528
			d2 = *(*int64)(unsafe.Add(a, uint32(i)))
			*(*int64)(unsafe.Add(a, uint32(i))) = dX ^ d2
			j = b + 536
			d3 = *(*int64)(unsafe.Add(a, uint32(j)))
			*(*int64)(unsafe.Add(a, uint32(j))) = dW ^ d3
			k = b + 544
			d4 = *(*int64)(unsafe.Add(a, uint32(k)))
			*(*int64)(unsafe.Add(a, uint32(k))) = dV ^ d4
			E = b + 552
			d5 = *(*int64)(unsafe.Add(a, uint32(E)))
			b2 = dU ^ d5
			*(*int64)(unsafe.Add(a, uint32(E))) = b2
			G = b + 704
			d6 = *(*int64)(unsafe.Add(a, uint32(G)))
			H = b + 696
			d7 = *(*int64)(unsafe.Add(a, uint32(H)))
			I = b + 688
			d8 = *(*int64)(unsafe.Add(a, uint32(I)))
			J = b + 680
			d9 = *(*int64)(unsafe.Add(a, uint32(J)))
			K = b + 672
			ea = *(*int64)(unsafe.Add(a, uint32(K)))
			L = b + 664
			eb = *(*int64)(unsafe.Add(a, uint32(L)))
			N = b + 656
			ec = *(*int64)(unsafe.Add(a, uint32(N)))
			O = b + 648
			ed = *(*int64)(unsafe.Add(a, uint32(O)))
			P = b + 640
			ee = *(*int64)(unsafe.Add(a, uint32(P)))
			Q = b + 632
			ef = *(*int64)(unsafe.Add(a, uint32(Q)))
			R = b + 624
			eg = *(*int64)(unsafe.Add(a, uint32(R)))
			S = b + 616
			eh = *(*int64)(unsafe.Add(a, uint32(S)))
			T = b + 608
			ei = *(*int64)(unsafe.Add(a, uint32(T)))
			U = b + 600
			ej = *(*int64)(unsafe.Add(a, uint32(U)))
			V = b + 592
			ek = *(*int64)(unsafe.Add(a, uint32(V)))
			W = b + 584
			el = *(*int64)(unsafe.Add(a, uint32(W)))
			X = b + 576
			em = *(*int64)(unsafe.Add(a, uint32(X)))
			Y = b + 568
			en = *(*int64)(unsafe.Add(a, uint32(Y)))
			Z = b + 560
			eo = *(*int64)(unsafe.Add(a, uint32(Z)))
			au = dC ^ en
			av = dD ^ em
			aw = dE ^ el
			ax = dF ^ ek
			ay = dG ^ ej
			az = dH ^ ei
			aA = dI ^ eh
			aB = dJ ^ eg
			aC = dK ^ ef
			aD = dL ^ ee
			aE = dM ^ ed
			aF = dN ^ ec
			aG = dO ^ eb
			aH = dP ^ ea
			aI = dQ ^ d9
			aJ = dR ^ d8
			aK = dS ^ d7
			aL = dT ^ d6
			aM = b2
			aN = dB ^ eo
			aO = b1
			bZ = dj
			for {
				b3 = *(*int64)(unsafe.Add(a, uint32(k)))
				b4 = aw ^ b3 ^ aB ^ aG ^ aL
				b5 = *(*int64)(unsafe.Add(a, uint32(h)))
				b6 = aN ^ b5 ^ ay ^ aD ^ aI
				s = 1
				t = b4 ^ base.I64_rotl(b6, s)
				*(*int64)(unsafe.Add(a, uint32(K))) = t ^ aH
				*(*int64)(unsafe.Add(a, uint32(Q))) = t ^ aC
				*(*int64)(unsafe.Add(a, uint32(V))) = t ^ ax
				*(*int64)(unsafe.Add(a, uint32(E))) = t ^ aM
				*(*int64)(unsafe.Add(a, uint32(f))) = t ^ aO
				b7 = *(*int64)(unsafe.Add(a, uint32(i)))
				b8 = au ^ b7 ^ az ^ aE ^ aJ
				b9 = aM ^ aO ^ ax ^ aC ^ aH
				u = base.I64_rotl(b8, s) ^ b9
				*(*int64)(unsafe.Add(a, uint32(J))) = u ^ aI
				*(*int64)(unsafe.Add(a, uint32(P))) = u ^ aD
				*(*int64)(unsafe.Add(a, uint32(U))) = u ^ ay
				*(*int64)(unsafe.Add(a, uint32(Z))) = u ^ aN
				ca = u ^ b5
				*(*int64)(unsafe.Add(a, uint32(h))) = ca
				cb = *(*int64)(unsafe.Add(a, uint32(j)))
				cc = av ^ cb ^ aA ^ aF ^ aK
				v = base.I64_rotl(cc, s) ^ b6
				*(*int64)(unsafe.Add(a, uint32(I))) = v ^ aJ
				*(*int64)(unsafe.Add(a, uint32(O))) = v ^ aE
				*(*int64)(unsafe.Add(a, uint32(T))) = v ^ az
				*(*int64)(unsafe.Add(a, uint32(Y))) = v ^ au
				*(*int64)(unsafe.Add(a, uint32(i))) = v ^ b7
				w = base.I64_rotl(b4, s) ^ b8
				*(*int64)(unsafe.Add(a, uint32(H))) = w ^ aK
				*(*int64)(unsafe.Add(a, uint32(N))) = w ^ aF
				*(*int64)(unsafe.Add(a, uint32(S))) = w ^ aA
				*(*int64)(unsafe.Add(a, uint32(X))) = w ^ av
				*(*int64)(unsafe.Add(a, uint32(j))) = w ^ cb
				x = cc ^ base.I64_rotl(b9, s)
				*(*int64)(unsafe.Add(a, uint32(k))) = b3 ^ x
				*(*int64)(unsafe.Add(a, uint32(W))) = x ^ aw
				*(*int64)(unsafe.Add(a, uint32(R))) = x ^ aB
				*(*int64)(unsafe.Add(a, uint32(L))) = x ^ aG
				*(*int64)(unsafe.Add(a, uint32(G))) = aL ^ x
				l = -96
				cd = ca
				for {
					gf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[203])))
					dl = 3
					dm = f + gf<<(uint(dl)%32)
					ep = *(*int64)(unsafe.Add(a, uint32(dm)))
					eq = int64(*(*uint32)(unsafe.Add(a, uint32(l)+uint32(_consts[204]))))
					*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_rotl(cd, eq)
					gg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[205])))
					dn = f + gg<<(uint(dl)%32)
					er = *(*int64)(unsafe.Add(a, uint32(dn)))
					es = int64(*(*uint32)(unsafe.Add(a, uint32(l)+uint32(_consts[206]))))
					*(*int64)(unsafe.Add(a, uint32(dn))) = base.I64_rotl(ep, es)
					do = l + 8
					if do != 0 {
						l = do
						cd = er
						continue
					}
					break
					break
				}
				aP = *(*int64)(unsafe.Add(a, uint32(k)))
				aQ = *(*int64)(unsafe.Add(a, uint32(h)))
				aR = *(*int64)(unsafe.Add(a, uint32(f)))
				c = -1
				*(*int64)(unsafe.Add(a, uint32(k))) = aP ^ aQ&(aR^c)
				aS = *(*int64)(unsafe.Add(a, uint32(j)))
				*(*int64)(unsafe.Add(a, uint32(j))) = aR&(aP^c) ^ aS
				aT = *(*int64)(unsafe.Add(a, uint32(i)))
				*(*int64)(unsafe.Add(a, uint32(i))) = aP&(aS^c) ^ aT
				*(*int64)(unsafe.Add(a, uint32(h))) = aQ ^ aS&(aT^c)
				aU = *(*int64)(unsafe.Add(a, uint32(Y)))
				aV = *(*int64)(unsafe.Add(a, uint32(Z)))
				aW = *(*int64)(unsafe.Add(a, uint32(E)))
				ce = aU&(aV^c) ^ aW
				*(*int64)(unsafe.Add(a, uint32(E))) = ce
				aX = *(*int64)(unsafe.Add(a, uint32(X)))
				cf = aV ^ aX&(aU^c)
				*(*int64)(unsafe.Add(a, uint32(Z))) = cf
				aY = *(*int64)(unsafe.Add(a, uint32(W)))
				cg = aU ^ aY&(aX^c)
				*(*int64)(unsafe.Add(a, uint32(Y))) = cg
				ch = aX ^ aW&(aY^c)
				*(*int64)(unsafe.Add(a, uint32(X))) = ch
				ci = aY ^ aV&(aW^c)
				*(*int64)(unsafe.Add(a, uint32(W))) = ci
				aZ = *(*int64)(unsafe.Add(a, uint32(T)))
				a0 = *(*int64)(unsafe.Add(a, uint32(S)))
				a1 = *(*int64)(unsafe.Add(a, uint32(R)))
				a2 = *(*int64)(unsafe.Add(a, uint32(U)))
				a3 = *(*int64)(unsafe.Add(a, uint32(V)))
				cj = a1 ^ a2&(a3^c)
				*(*int64)(unsafe.Add(a, uint32(R))) = cj
				ck = a0 ^ a3&(a1^c)
				*(*int64)(unsafe.Add(a, uint32(S))) = ck
				cl = aZ ^ a1&(a0^c)
				*(*int64)(unsafe.Add(a, uint32(T))) = cl
				cm = a2 ^ a0&(aZ^c)
				*(*int64)(unsafe.Add(a, uint32(U))) = cm
				cn = a3 ^ aZ&(a2^c)
				*(*int64)(unsafe.Add(a, uint32(V))) = cn
				a4 = *(*int64)(unsafe.Add(a, uint32(O)))
				a5 = *(*int64)(unsafe.Add(a, uint32(N)))
				a6 = *(*int64)(unsafe.Add(a, uint32(L)))
				a7 = *(*int64)(unsafe.Add(a, uint32(P)))
				a8 = *(*int64)(unsafe.Add(a, uint32(Q)))
				co = a6 ^ a7&(a8^c)
				*(*int64)(unsafe.Add(a, uint32(L))) = co
				cp = a5 ^ a8&(a6^c)
				*(*int64)(unsafe.Add(a, uint32(N))) = cp
				cq = a4 ^ a6&(a5^c)
				*(*int64)(unsafe.Add(a, uint32(O))) = cq
				cr = a7 ^ a5&(a4^c)
				*(*int64)(unsafe.Add(a, uint32(P))) = cr
				cs = a8 ^ a4&(a7^c)
				*(*int64)(unsafe.Add(a, uint32(Q))) = cs
				a9 = *(*int64)(unsafe.Add(a, uint32(I)))
				ba = *(*int64)(unsafe.Add(a, uint32(H)))
				bb = *(*int64)(unsafe.Add(a, uint32(G)))
				bc = *(*int64)(unsafe.Add(a, uint32(J)))
				bd = *(*int64)(unsafe.Add(a, uint32(K)))
				ct = bb ^ bc&(bd^c)
				*(*int64)(unsafe.Add(a, uint32(G))) = ct
				cu = ba ^ bd&(bb^c)
				*(*int64)(unsafe.Add(a, uint32(H))) = cu
				cv = a9 ^ bb&(ba^c)
				*(*int64)(unsafe.Add(a, uint32(I))) = cv
				cw = bc ^ ba&(a9^c)
				*(*int64)(unsafe.Add(a, uint32(J))) = cw
				cx = bd ^ a9&(bc^c)
				*(*int64)(unsafe.Add(a, uint32(K))) = cx
				et = *(*int64)(unsafe.Add(a, uint32(bZ<<3)+uint32(_consts[203])))
				cy = aR ^ (aT&(aQ^c) ^ et)
				*(*int64)(unsafe.Add(a, uint32(f))) = cy
				dp = bZ + 1
				if dp != 24 {
					au = cg
					av = ch
					aw = ci
					ax = cn
					ay = cm
					az = cl
					aA = ck
					aB = cj
					aC = cs
					aD = cr
					aE = cq
					aF = cp
					aG = co
					aH = cx
					aI = cw
					aJ = cv
					aK = cu
					aL = ct
					aM = ce
					aN = cf
					aO = cy
					bZ = dp
					continue
				}
				break
				break
			}
			dq = di + -1
			if dq != 0 {
				bY = bY + 144
				di = dq
				continue
			}
			break
			break
		}
		eu = *(*int64)(unsafe.Add(a, uint32(b)+576))
		ev = *(*int64)(unsafe.Add(a, uint32(b)+568))
		ew = *(*int64)(unsafe.Add(a, uint32(b)+560))
		ex = *(*int64)(unsafe.Add(a, uint32(b)+552))
		ey = *(*int64)(unsafe.Add(a, uint32(b)+544))
		ez = *(*int64)(unsafe.Add(a, uint32(b)+536))
		eA = *(*int64)(unsafe.Add(a, uint32(b)+528))
		eB = *(*int64)(unsafe.Add(a, uint32(b)+520))
		eC = *(*int64)(unsafe.Add(a, uint32(b)+512))
		cz = eu
		cA = ev
		cB = ew
		cC = ex
		cD = ey
		cE = ez
		cF = eA
		cG = eB
		cH = eC
	}
	dr = 256
	ds = 0
	base.MemoryFill(m, b+dr, ds, dr)
	aa = l2 - dh*144
	if aa == ds {
	} else {
		base.MemoryCopy(m, b+256, l1+l2-aa, aa)
	}
	dt = 256
	gh = 6
	*(*uint8)(unsafe.Add(a, uint32(b+dt+aa))) = uint8(gh)
	eD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	eE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	eF = *(*int64)(unsafe.Add(a, uint32(b)+432))
	eG = *(*int64)(unsafe.Add(a, uint32(b)+424))
	eH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	eI = *(*int64)(unsafe.Add(a, uint32(b)+408))
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	eK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	eL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	eM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	eN = *(*int64)(unsafe.Add(a, uint32(b)+368))
	eO = *(*int64)(unsafe.Add(a, uint32(b)+360))
	eP = *(*int64)(unsafe.Add(a, uint32(b)+352))
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	eR = *(*int64)(unsafe.Add(a, uint32(b)+336))
	eS = *(*int64)(unsafe.Add(a, uint32(b)+328))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+256))
	eU = *(*int64)(unsafe.Add(a, uint32(b)+264))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+272))
	eW = *(*int64)(unsafe.Add(a, uint32(b)+280))
	eX = *(*int64)(unsafe.Add(a, uint32(b)+288))
	eY = *(*int64)(unsafe.Add(a, uint32(b)+296))
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e1 ^ cz
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e0 ^ cA
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eZ ^ cB
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eY ^ cC
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eX ^ cD
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eW ^ cE
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eV ^ cF
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eU ^ cG
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eT ^ cH
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eS ^ e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eR ^ e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eQ ^ e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eP ^ e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eO ^ e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eN ^ e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eM ^ e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eL ^ e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eK ^ fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eJ ^ fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eI ^ fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eH ^ fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eG ^ fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eF ^ ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eE ^ fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eD ^ fh
	du = 0
	base.MemoryFill(m, b, du, dt)
	dv = 128
	*(*uint8)(unsafe.Add(a, uint32(b)+143)) = uint8(dv)
	g = b + 512
	fi = *(*int64)(unsafe.Add(a, uint32(b+48)))
	fj = *(*int64)(unsafe.Add(a, uint32(b+56)))
	fk = *(*int64)(unsafe.Add(a, uint32(b+64)))
	fl = *(*int64)(unsafe.Add(a, uint32(b+72)))
	fm = *(*int64)(unsafe.Add(a, uint32(b+80)))
	fn = *(*int64)(unsafe.Add(a, uint32(b+88)))
	fo = *(*int64)(unsafe.Add(a, uint32(b+96)))
	fp = *(*int64)(unsafe.Add(a, uint32(b+104)))
	fq = *(*int64)(unsafe.Add(a, uint32(b+112)))
	fr = *(*int64)(unsafe.Add(a, uint32(b+120)))
	fs = *(*int64)(unsafe.Add(a, uint32(b+dv)))
	ft = *(*int64)(unsafe.Add(a, uint32(b+136)))
	fu = *(*int64)(unsafe.Add(a, uint32(b+144)))
	fv = *(*int64)(unsafe.Add(a, uint32(b+152)))
	fw = *(*int64)(unsafe.Add(a, uint32(b+160)))
	fx = *(*int64)(unsafe.Add(a, uint32(b+168)))
	fy = *(*int64)(unsafe.Add(a, uint32(b+176)))
	fz = *(*int64)(unsafe.Add(a, uint32(b+184)))
	fA = *(*int64)(unsafe.Add(a, uint32(b+192)))
	fB = *(*int64)(unsafe.Add(a, uint32(b+40)))
	fC = *(*int64)(unsafe.Add(a, uint32(b+32)))
	fD = *(*int64)(unsafe.Add(a, uint32(b+24)))
	fE = *(*int64)(unsafe.Add(a, uint32(b+16)))
	fF = *(*int64)(unsafe.Add(a, uint32(b+8)))
	fG = *(*int64)(unsafe.Add(a, uint32(b)))
	fH = *(*int64)(unsafe.Add(a, uint32(g)))
	cI = fG ^ fH
	*(*int64)(unsafe.Add(a, uint32(g))) = cI
	n = b + 520
	fI = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(n))) = fF ^ fI
	o = b + 528
	fJ = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(o))) = fE ^ fJ
	p = b + 536
	fK = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p))) = fD ^ fK
	q = b + 544
	fL = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(q))) = fC ^ fL
	F = b + 552
	fM = *(*int64)(unsafe.Add(a, uint32(F)))
	cJ = fB ^ fM
	*(*int64)(unsafe.Add(a, uint32(F))) = cJ
	ab = b + 704
	fN = *(*int64)(unsafe.Add(a, uint32(ab)))
	ac = b + 696
	fO = *(*int64)(unsafe.Add(a, uint32(ac)))
	ad = b + 688
	fP = *(*int64)(unsafe.Add(a, uint32(ad)))
	ae = b + 680
	fQ = *(*int64)(unsafe.Add(a, uint32(ae)))
	af = b + 672
	fR = *(*int64)(unsafe.Add(a, uint32(af)))
	ag = b + 664
	fS = *(*int64)(unsafe.Add(a, uint32(ag)))
	ah = b + 656
	fT = *(*int64)(unsafe.Add(a, uint32(ah)))
	ai = b + 648
	fU = *(*int64)(unsafe.Add(a, uint32(ai)))
	aj = b + 640
	fV = *(*int64)(unsafe.Add(a, uint32(aj)))
	ak = b + 632
	fW = *(*int64)(unsafe.Add(a, uint32(ak)))
	al = b + 624
	fX = *(*int64)(unsafe.Add(a, uint32(al)))
	am = b + 616
	fY = *(*int64)(unsafe.Add(a, uint32(am)))
	an = b + 608
	fZ = *(*int64)(unsafe.Add(a, uint32(an)))
	ao = b + 600
	f0 = *(*int64)(unsafe.Add(a, uint32(ao)))
	ap = b + 592
	f1 = *(*int64)(unsafe.Add(a, uint32(ap)))
	aq = b + 584
	f2 = *(*int64)(unsafe.Add(a, uint32(aq)))
	ar = b + 576
	f3 = *(*int64)(unsafe.Add(a, uint32(ar)))
	as = b + 568
	f4 = *(*int64)(unsafe.Add(a, uint32(as)))
	at = b + 560
	f5 = *(*int64)(unsafe.Add(a, uint32(at)))
	be = fj ^ f4
	bf = fk ^ f3
	bg = fl ^ f2
	bh = fm ^ f1
	bi = fn ^ f0
	bj = fo ^ fZ
	bk = fp ^ fY
	bl = fq ^ fX
	bm = fr ^ fW
	bn = fs ^ fV
	bo = ft ^ fU
	bp = fu ^ fT
	bq = fv ^ fS
	br = fw ^ fR
	bs = fx ^ fQ
	bt = fy ^ fP
	bu = fz ^ fO
	bv = fA ^ fN
	bw = cJ
	bx = fi ^ f5
	by = cI
	b0 = du
	for {
		cK = *(*int64)(unsafe.Add(a, uint32(q)))
		cL = bg ^ cK ^ bl ^ bq ^ bv
		cM = *(*int64)(unsafe.Add(a, uint32(n)))
		cN = bx ^ cM ^ bi ^ bn ^ bs
		y = 1
		z = cL ^ base.I64_rotl(cN, y)
		*(*int64)(unsafe.Add(a, uint32(af))) = z ^ br
		*(*int64)(unsafe.Add(a, uint32(ak))) = z ^ bm
		*(*int64)(unsafe.Add(a, uint32(ap))) = z ^ bh
		*(*int64)(unsafe.Add(a, uint32(F))) = z ^ bw
		*(*int64)(unsafe.Add(a, uint32(g))) = z ^ by
		cO = *(*int64)(unsafe.Add(a, uint32(o)))
		cP = be ^ cO ^ bj ^ bo ^ bt
		cQ = bw ^ by ^ bh ^ bm ^ br
		A = base.I64_rotl(cP, y) ^ cQ
		*(*int64)(unsafe.Add(a, uint32(ae))) = A ^ bs
		*(*int64)(unsafe.Add(a, uint32(aj))) = A ^ bn
		*(*int64)(unsafe.Add(a, uint32(ao))) = A ^ bi
		*(*int64)(unsafe.Add(a, uint32(at))) = A ^ bx
		cR = A ^ cM
		*(*int64)(unsafe.Add(a, uint32(n))) = cR
		cS = *(*int64)(unsafe.Add(a, uint32(p)))
		cT = bf ^ cS ^ bk ^ bp ^ bu
		B = base.I64_rotl(cT, y) ^ cN
		*(*int64)(unsafe.Add(a, uint32(ad))) = B ^ bt
		*(*int64)(unsafe.Add(a, uint32(ai))) = B ^ bo
		*(*int64)(unsafe.Add(a, uint32(an))) = B ^ bj
		*(*int64)(unsafe.Add(a, uint32(as))) = B ^ be
		*(*int64)(unsafe.Add(a, uint32(o))) = B ^ cO
		C = base.I64_rotl(cL, y) ^ cP
		*(*int64)(unsafe.Add(a, uint32(ac))) = C ^ bu
		*(*int64)(unsafe.Add(a, uint32(ah))) = C ^ bp
		*(*int64)(unsafe.Add(a, uint32(am))) = C ^ bk
		*(*int64)(unsafe.Add(a, uint32(ar))) = C ^ bf
		*(*int64)(unsafe.Add(a, uint32(p))) = C ^ cS
		D = cT ^ base.I64_rotl(cQ, y)
		*(*int64)(unsafe.Add(a, uint32(q))) = cK ^ D
		*(*int64)(unsafe.Add(a, uint32(aq))) = D ^ bg
		*(*int64)(unsafe.Add(a, uint32(al))) = D ^ bl
		*(*int64)(unsafe.Add(a, uint32(ag))) = D ^ bq
		*(*int64)(unsafe.Add(a, uint32(ab))) = bv ^ D
		r = -96
		cU = cR
		for {
			gi = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[203])))
			dw = 3
			dx = g + gi<<(uint(dw)%32)
			f6 = *(*int64)(unsafe.Add(a, uint32(dx)))
			f7 = int64(*(*uint32)(unsafe.Add(a, uint32(r)+uint32(_consts[204]))))
			*(*int64)(unsafe.Add(a, uint32(dx))) = base.I64_rotl(cU, f7)
			gj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[205])))
			dy = g + gj<<(uint(dw)%32)
			f8 = *(*int64)(unsafe.Add(a, uint32(dy)))
			f9 = int64(*(*uint32)(unsafe.Add(a, uint32(r)+uint32(_consts[206]))))
			*(*int64)(unsafe.Add(a, uint32(dy))) = base.I64_rotl(f6, f9)
			dz = r + 8
			if dz != 0 {
				r = dz
				cU = f8
				continue
			}
			break
			break
		}
		bz = *(*int64)(unsafe.Add(a, uint32(q)))
		bA = *(*int64)(unsafe.Add(a, uint32(n)))
		bB = *(*int64)(unsafe.Add(a, uint32(g)))
		d = -1
		*(*int64)(unsafe.Add(a, uint32(q))) = bz ^ bA&(bB^d)
		bC = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(p))) = bB&(bz^d) ^ bC
		bD = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(o))) = bz&(bC^d) ^ bD
		*(*int64)(unsafe.Add(a, uint32(n))) = bA ^ bC&(bD^d)
		bE = *(*int64)(unsafe.Add(a, uint32(as)))
		bF = *(*int64)(unsafe.Add(a, uint32(at)))
		bG = *(*int64)(unsafe.Add(a, uint32(F)))
		cV = bE&(bF^d) ^ bG
		*(*int64)(unsafe.Add(a, uint32(F))) = cV
		bH = *(*int64)(unsafe.Add(a, uint32(ar)))
		cW = bF ^ bH&(bE^d)
		*(*int64)(unsafe.Add(a, uint32(at))) = cW
		bI = *(*int64)(unsafe.Add(a, uint32(aq)))
		cX = bE ^ bI&(bH^d)
		*(*int64)(unsafe.Add(a, uint32(as))) = cX
		cY = bH ^ bG&(bI^d)
		*(*int64)(unsafe.Add(a, uint32(ar))) = cY
		cZ = bI ^ bF&(bG^d)
		*(*int64)(unsafe.Add(a, uint32(aq))) = cZ
		bJ = *(*int64)(unsafe.Add(a, uint32(an)))
		bK = *(*int64)(unsafe.Add(a, uint32(am)))
		bL = *(*int64)(unsafe.Add(a, uint32(al)))
		bM = *(*int64)(unsafe.Add(a, uint32(ao)))
		bN = *(*int64)(unsafe.Add(a, uint32(ap)))
		c0 = bL ^ bM&(bN^d)
		*(*int64)(unsafe.Add(a, uint32(al))) = c0
		c1 = bK ^ bN&(bL^d)
		*(*int64)(unsafe.Add(a, uint32(am))) = c1
		c2 = bJ ^ bL&(bK^d)
		*(*int64)(unsafe.Add(a, uint32(an))) = c2
		c3 = bM ^ bK&(bJ^d)
		*(*int64)(unsafe.Add(a, uint32(ao))) = c3
		c4 = bN ^ bJ&(bM^d)
		*(*int64)(unsafe.Add(a, uint32(ap))) = c4
		bO = *(*int64)(unsafe.Add(a, uint32(ai)))
		bP = *(*int64)(unsafe.Add(a, uint32(ah)))
		bQ = *(*int64)(unsafe.Add(a, uint32(ag)))
		bR = *(*int64)(unsafe.Add(a, uint32(aj)))
		bS = *(*int64)(unsafe.Add(a, uint32(ak)))
		c5 = bQ ^ bR&(bS^d)
		*(*int64)(unsafe.Add(a, uint32(ag))) = c5
		c6 = bP ^ bS&(bQ^d)
		*(*int64)(unsafe.Add(a, uint32(ah))) = c6
		c7 = bO ^ bQ&(bP^d)
		*(*int64)(unsafe.Add(a, uint32(ai))) = c7
		c8 = bR ^ bP&(bO^d)
		*(*int64)(unsafe.Add(a, uint32(aj))) = c8
		c9 = bS ^ bO&(bR^d)
		*(*int64)(unsafe.Add(a, uint32(ak))) = c9
		bT = *(*int64)(unsafe.Add(a, uint32(ad)))
		bU = *(*int64)(unsafe.Add(a, uint32(ac)))
		bV = *(*int64)(unsafe.Add(a, uint32(ab)))
		bW = *(*int64)(unsafe.Add(a, uint32(ae)))
		bX = *(*int64)(unsafe.Add(a, uint32(af)))
		da = bV ^ bW&(bX^d)
		*(*int64)(unsafe.Add(a, uint32(ab))) = da
		db = bU ^ bX&(bV^d)
		*(*int64)(unsafe.Add(a, uint32(ac))) = db
		dc = bT ^ bV&(bU^d)
		*(*int64)(unsafe.Add(a, uint32(ad))) = dc
		dd = bW ^ bU&(bT^d)
		*(*int64)(unsafe.Add(a, uint32(ae))) = dd
		de = bX ^ bT&(bW^d)
		*(*int64)(unsafe.Add(a, uint32(af))) = de
		ga = *(*int64)(unsafe.Add(a, uint32(b0<<3)+uint32(_consts[203])))
		df = bB ^ (bD&(bA^d) ^ ga)
		*(*int64)(unsafe.Add(a, uint32(g))) = df
		dA = b0 + 1
		if dA != 24 {
			be = cX
			bf = cY
			bg = cZ
			bh = c4
			bi = c3
			bj = c2
			bk = c1
			bl = c0
			bm = c9
			bn = c8
			bo = c7
			bp = c6
			bq = c5
			br = de
			bs = dd
			bt = dc
			bu = db
			bv = da
			bw = cV
			bx = cW
			by = df
			b0 = dA
			continue
		}
		break
		break
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+536))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = gk
	gb = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gd
	m.G0 = b + 720
	return
}
func Fn8185(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int64
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, b1, d1, d2, d3, d4 int64
	var d5, b2, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int64
	var ek, el, em, en, eo, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, b3, b4, b5, b6, s, t int64
	var b7, b8, b9, u, ca, cb, cc, v, w, x, cd, ep, eq, er, es, aP int64
	var aQ, aR, c, aS, aT, aU, aV, aW, ce, aX, cf, aY, cg, ch, ci, aZ int64
	var a0, a1, a2, a3, cj, ck, cl, cm, cn, a4, a5, a6, a7, a8, co, cp int64
	var cq, cr, cs, a9, ba, bb, bc, bd, ct, cu, cv, cw, cx, et, cy, eu int64
	var ev, ew, ex, ey, ez, eA, eB, eC, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int64
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int64
	var fE, fF, fG, fH, cI, fI, fJ, fK, fL, fM, cJ, fN, fO, fP, fQ, fR int64
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, be, bf int64
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, cK, cL, cM, cN, y, z, cO, cP, cQ, A, cR, cS, cT int64
	var B, C, D, cU, f6, f7, f8, f9, bz, bA, bB, d, bC, bD, bE, bF int64
	var bG, cV, bH, cW, bI, cX, cY, cZ, bJ, bK, bL, bM, bN, c0, c1, c2 int64
	var c3, c4, bO, bP, bQ, bR, bS, c5, c6, c7, c8, c9, bT, bU, bV, bW int64
	var bX, da, db, dc, dd, de, ga, df, gb, gc, gd, ge int64
	var gf, b, dg, dh, bY, di, dj, dk, f, h, i, j, k, E, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, bZ, l, gg, dl, dm, gh, dn, do, dp, dq, dr, ds, aa, dt, gi int32
	var du, dv, g, n, o, p, q, F, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, b0, r, gj, dw, dx int32
	var gk, dy, dz, dA int32
	e = 0
	gf = m.G0
	b = gf - 720
	m.G0 = b
	base.MemoryFill(m, b+512, int32(0), int32(200))
	dg = 136
	dh = base.I32_div_u_s(l2, dg)
	if uint32(l2) < uint32(dg) {
		cz = e
		cA = e
		cB = e
		cC = e
		cD = e
		cE = e
		cF = e
		cG = e
		cH = e
	} else {
		bY = l1
		di = dh
		for {
			dj = 0
			base.MemoryFill(m, b+392, dj, int32(120))
			dk = b + 256
			base.MemoryCopy(m, dk, bY, int32(136))
			f = b + 512
			dB = *(*int64)(unsafe.Add(a, uint32(b+304)))
			dC = *(*int64)(unsafe.Add(a, uint32(b+312)))
			dD = *(*int64)(unsafe.Add(a, uint32(b+320)))
			dE = *(*int64)(unsafe.Add(a, uint32(b+328)))
			dF = *(*int64)(unsafe.Add(a, uint32(b+336)))
			dG = *(*int64)(unsafe.Add(a, uint32(b+344)))
			dH = *(*int64)(unsafe.Add(a, uint32(b+352)))
			dI = *(*int64)(unsafe.Add(a, uint32(b+360)))
			dJ = *(*int64)(unsafe.Add(a, uint32(b+368)))
			dK = *(*int64)(unsafe.Add(a, uint32(b+376)))
			dL = *(*int64)(unsafe.Add(a, uint32(b+384)))
			dM = *(*int64)(unsafe.Add(a, uint32(b+392)))
			dN = *(*int64)(unsafe.Add(a, uint32(b+400)))
			dO = *(*int64)(unsafe.Add(a, uint32(b+408)))
			dP = *(*int64)(unsafe.Add(a, uint32(b+416)))
			dQ = *(*int64)(unsafe.Add(a, uint32(b+424)))
			dR = *(*int64)(unsafe.Add(a, uint32(b+432)))
			dS = *(*int64)(unsafe.Add(a, uint32(b+440)))
			dT = *(*int64)(unsafe.Add(a, uint32(b+448)))
			dU = *(*int64)(unsafe.Add(a, uint32(b+296)))
			dV = *(*int64)(unsafe.Add(a, uint32(b+288)))
			dW = *(*int64)(unsafe.Add(a, uint32(b+280)))
			dX = *(*int64)(unsafe.Add(a, uint32(b+272)))
			dY = *(*int64)(unsafe.Add(a, uint32(b+264)))
			dZ = *(*int64)(unsafe.Add(a, uint32(dk)))
			d0 = *(*int64)(unsafe.Add(a, uint32(f)))
			b1 = dZ ^ d0
			*(*int64)(unsafe.Add(a, uint32(f))) = b1
			h = b + 520
			d1 = *(*int64)(unsafe.Add(a, uint32(h)))
			*(*int64)(unsafe.Add(a, uint32(h))) = dY ^ d1
			i = b + 528
			d2 = *(*int64)(unsafe.Add(a, uint32(i)))
			*(*int64)(unsafe.Add(a, uint32(i))) = dX ^ d2
			j = b + 536
			d3 = *(*int64)(unsafe.Add(a, uint32(j)))
			*(*int64)(unsafe.Add(a, uint32(j))) = dW ^ d3
			k = b + 544
			d4 = *(*int64)(unsafe.Add(a, uint32(k)))
			*(*int64)(unsafe.Add(a, uint32(k))) = dV ^ d4
			E = b + 552
			d5 = *(*int64)(unsafe.Add(a, uint32(E)))
			b2 = dU ^ d5
			*(*int64)(unsafe.Add(a, uint32(E))) = b2
			G = b + 704
			d6 = *(*int64)(unsafe.Add(a, uint32(G)))
			H = b + 696
			d7 = *(*int64)(unsafe.Add(a, uint32(H)))
			I = b + 688
			d8 = *(*int64)(unsafe.Add(a, uint32(I)))
			J = b + 680
			d9 = *(*int64)(unsafe.Add(a, uint32(J)))
			K = b + 672
			ea = *(*int64)(unsafe.Add(a, uint32(K)))
			L = b + 664
			eb = *(*int64)(unsafe.Add(a, uint32(L)))
			N = b + 656
			ec = *(*int64)(unsafe.Add(a, uint32(N)))
			O = b + 648
			ed = *(*int64)(unsafe.Add(a, uint32(O)))
			P = b + 640
			ee = *(*int64)(unsafe.Add(a, uint32(P)))
			Q = b + 632
			ef = *(*int64)(unsafe.Add(a, uint32(Q)))
			R = b + 624
			eg = *(*int64)(unsafe.Add(a, uint32(R)))
			S = b + 616
			eh = *(*int64)(unsafe.Add(a, uint32(S)))
			T = b + 608
			ei = *(*int64)(unsafe.Add(a, uint32(T)))
			U = b + 600
			ej = *(*int64)(unsafe.Add(a, uint32(U)))
			V = b + 592
			ek = *(*int64)(unsafe.Add(a, uint32(V)))
			W = b + 584
			el = *(*int64)(unsafe.Add(a, uint32(W)))
			X = b + 576
			em = *(*int64)(unsafe.Add(a, uint32(X)))
			Y = b + 568
			en = *(*int64)(unsafe.Add(a, uint32(Y)))
			Z = b + 560
			eo = *(*int64)(unsafe.Add(a, uint32(Z)))
			au = dC ^ en
			av = dD ^ em
			aw = dE ^ el
			ax = dF ^ ek
			ay = dG ^ ej
			az = dH ^ ei
			aA = dI ^ eh
			aB = dJ ^ eg
			aC = dK ^ ef
			aD = dL ^ ee
			aE = dM ^ ed
			aF = dN ^ ec
			aG = dO ^ eb
			aH = dP ^ ea
			aI = dQ ^ d9
			aJ = dR ^ d8
			aK = dS ^ d7
			aL = dT ^ d6
			aM = b2
			aN = dB ^ eo
			aO = b1
			bZ = dj
			for {
				b3 = *(*int64)(unsafe.Add(a, uint32(k)))
				b4 = aw ^ b3 ^ aB ^ aG ^ aL
				b5 = *(*int64)(unsafe.Add(a, uint32(h)))
				b6 = aN ^ b5 ^ ay ^ aD ^ aI
				s = 1
				t = b4 ^ base.I64_rotl(b6, s)
				*(*int64)(unsafe.Add(a, uint32(K))) = t ^ aH
				*(*int64)(unsafe.Add(a, uint32(Q))) = t ^ aC
				*(*int64)(unsafe.Add(a, uint32(V))) = t ^ ax
				*(*int64)(unsafe.Add(a, uint32(E))) = t ^ aM
				*(*int64)(unsafe.Add(a, uint32(f))) = t ^ aO
				b7 = *(*int64)(unsafe.Add(a, uint32(i)))
				b8 = au ^ b7 ^ az ^ aE ^ aJ
				b9 = aM ^ aO ^ ax ^ aC ^ aH
				u = base.I64_rotl(b8, s) ^ b9
				*(*int64)(unsafe.Add(a, uint32(J))) = u ^ aI
				*(*int64)(unsafe.Add(a, uint32(P))) = u ^ aD
				*(*int64)(unsafe.Add(a, uint32(U))) = u ^ ay
				*(*int64)(unsafe.Add(a, uint32(Z))) = u ^ aN
				ca = u ^ b5
				*(*int64)(unsafe.Add(a, uint32(h))) = ca
				cb = *(*int64)(unsafe.Add(a, uint32(j)))
				cc = av ^ cb ^ aA ^ aF ^ aK
				v = base.I64_rotl(cc, s) ^ b6
				*(*int64)(unsafe.Add(a, uint32(I))) = v ^ aJ
				*(*int64)(unsafe.Add(a, uint32(O))) = v ^ aE
				*(*int64)(unsafe.Add(a, uint32(T))) = v ^ az
				*(*int64)(unsafe.Add(a, uint32(Y))) = v ^ au
				*(*int64)(unsafe.Add(a, uint32(i))) = v ^ b7
				w = base.I64_rotl(b4, s) ^ b8
				*(*int64)(unsafe.Add(a, uint32(H))) = w ^ aK
				*(*int64)(unsafe.Add(a, uint32(N))) = w ^ aF
				*(*int64)(unsafe.Add(a, uint32(S))) = w ^ aA
				*(*int64)(unsafe.Add(a, uint32(X))) = w ^ av
				*(*int64)(unsafe.Add(a, uint32(j))) = w ^ cb
				x = cc ^ base.I64_rotl(b9, s)
				*(*int64)(unsafe.Add(a, uint32(k))) = b3 ^ x
				*(*int64)(unsafe.Add(a, uint32(W))) = x ^ aw
				*(*int64)(unsafe.Add(a, uint32(R))) = x ^ aB
				*(*int64)(unsafe.Add(a, uint32(L))) = x ^ aG
				*(*int64)(unsafe.Add(a, uint32(G))) = aL ^ x
				l = -96
				cd = ca
				for {
					gg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[203])))
					dl = 3
					dm = f + gg<<(uint(dl)%32)
					ep = *(*int64)(unsafe.Add(a, uint32(dm)))
					eq = int64(*(*uint32)(unsafe.Add(a, uint32(l)+uint32(_consts[204]))))
					*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_rotl(cd, eq)
					gh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[205])))
					dn = f + gh<<(uint(dl)%32)
					er = *(*int64)(unsafe.Add(a, uint32(dn)))
					es = int64(*(*uint32)(unsafe.Add(a, uint32(l)+uint32(_consts[206]))))
					*(*int64)(unsafe.Add(a, uint32(dn))) = base.I64_rotl(ep, es)
					do = l + 8
					if do != 0 {
						l = do
						cd = er
						continue
					}
					break
					break
				}
				aP = *(*int64)(unsafe.Add(a, uint32(k)))
				aQ = *(*int64)(unsafe.Add(a, uint32(h)))
				aR = *(*int64)(unsafe.Add(a, uint32(f)))
				c = -1
				*(*int64)(unsafe.Add(a, uint32(k))) = aP ^ aQ&(aR^c)
				aS = *(*int64)(unsafe.Add(a, uint32(j)))
				*(*int64)(unsafe.Add(a, uint32(j))) = aR&(aP^c) ^ aS
				aT = *(*int64)(unsafe.Add(a, uint32(i)))
				*(*int64)(unsafe.Add(a, uint32(i))) = aP&(aS^c) ^ aT
				*(*int64)(unsafe.Add(a, uint32(h))) = aQ ^ aS&(aT^c)
				aU = *(*int64)(unsafe.Add(a, uint32(Y)))
				aV = *(*int64)(unsafe.Add(a, uint32(Z)))
				aW = *(*int64)(unsafe.Add(a, uint32(E)))
				ce = aU&(aV^c) ^ aW
				*(*int64)(unsafe.Add(a, uint32(E))) = ce
				aX = *(*int64)(unsafe.Add(a, uint32(X)))
				cf = aV ^ aX&(aU^c)
				*(*int64)(unsafe.Add(a, uint32(Z))) = cf
				aY = *(*int64)(unsafe.Add(a, uint32(W)))
				cg = aU ^ aY&(aX^c)
				*(*int64)(unsafe.Add(a, uint32(Y))) = cg
				ch = aX ^ aW&(aY^c)
				*(*int64)(unsafe.Add(a, uint32(X))) = ch
				ci = aY ^ aV&(aW^c)
				*(*int64)(unsafe.Add(a, uint32(W))) = ci
				aZ = *(*int64)(unsafe.Add(a, uint32(T)))
				a0 = *(*int64)(unsafe.Add(a, uint32(S)))
				a1 = *(*int64)(unsafe.Add(a, uint32(R)))
				a2 = *(*int64)(unsafe.Add(a, uint32(U)))
				a3 = *(*int64)(unsafe.Add(a, uint32(V)))
				cj = a1 ^ a2&(a3^c)
				*(*int64)(unsafe.Add(a, uint32(R))) = cj
				ck = a0 ^ a3&(a1^c)
				*(*int64)(unsafe.Add(a, uint32(S))) = ck
				cl = aZ ^ a1&(a0^c)
				*(*int64)(unsafe.Add(a, uint32(T))) = cl
				cm = a2 ^ a0&(aZ^c)
				*(*int64)(unsafe.Add(a, uint32(U))) = cm
				cn = a3 ^ aZ&(a2^c)
				*(*int64)(unsafe.Add(a, uint32(V))) = cn
				a4 = *(*int64)(unsafe.Add(a, uint32(O)))
				a5 = *(*int64)(unsafe.Add(a, uint32(N)))
				a6 = *(*int64)(unsafe.Add(a, uint32(L)))
				a7 = *(*int64)(unsafe.Add(a, uint32(P)))
				a8 = *(*int64)(unsafe.Add(a, uint32(Q)))
				co = a6 ^ a7&(a8^c)
				*(*int64)(unsafe.Add(a, uint32(L))) = co
				cp = a5 ^ a8&(a6^c)
				*(*int64)(unsafe.Add(a, uint32(N))) = cp
				cq = a4 ^ a6&(a5^c)
				*(*int64)(unsafe.Add(a, uint32(O))) = cq
				cr = a7 ^ a5&(a4^c)
				*(*int64)(unsafe.Add(a, uint32(P))) = cr
				cs = a8 ^ a4&(a7^c)
				*(*int64)(unsafe.Add(a, uint32(Q))) = cs
				a9 = *(*int64)(unsafe.Add(a, uint32(I)))
				ba = *(*int64)(unsafe.Add(a, uint32(H)))
				bb = *(*int64)(unsafe.Add(a, uint32(G)))
				bc = *(*int64)(unsafe.Add(a, uint32(J)))
				bd = *(*int64)(unsafe.Add(a, uint32(K)))
				ct = bb ^ bc&(bd^c)
				*(*int64)(unsafe.Add(a, uint32(G))) = ct
				cu = ba ^ bd&(bb^c)
				*(*int64)(unsafe.Add(a, uint32(H))) = cu
				cv = a9 ^ bb&(ba^c)
				*(*int64)(unsafe.Add(a, uint32(I))) = cv
				cw = bc ^ ba&(a9^c)
				*(*int64)(unsafe.Add(a, uint32(J))) = cw
				cx = bd ^ a9&(bc^c)
				*(*int64)(unsafe.Add(a, uint32(K))) = cx
				et = *(*int64)(unsafe.Add(a, uint32(bZ<<3)+uint32(_consts[203])))
				cy = aR ^ (aT&(aQ^c) ^ et)
				*(*int64)(unsafe.Add(a, uint32(f))) = cy
				dp = bZ + 1
				if dp != 24 {
					au = cg
					av = ch
					aw = ci
					ax = cn
					ay = cm
					az = cl
					aA = ck
					aB = cj
					aC = cs
					aD = cr
					aE = cq
					aF = cp
					aG = co
					aH = cx
					aI = cw
					aJ = cv
					aK = cu
					aL = ct
					aM = ce
					aN = cf
					aO = cy
					bZ = dp
					continue
				}
				break
				break
			}
			dq = di + -1
			if dq != 0 {
				bY = bY + 136
				di = dq
				continue
			}
			break
			break
		}
		eu = *(*int64)(unsafe.Add(a, uint32(b)+576))
		ev = *(*int64)(unsafe.Add(a, uint32(b)+568))
		ew = *(*int64)(unsafe.Add(a, uint32(b)+560))
		ex = *(*int64)(unsafe.Add(a, uint32(b)+552))
		ey = *(*int64)(unsafe.Add(a, uint32(b)+544))
		ez = *(*int64)(unsafe.Add(a, uint32(b)+536))
		eA = *(*int64)(unsafe.Add(a, uint32(b)+528))
		eB = *(*int64)(unsafe.Add(a, uint32(b)+520))
		eC = *(*int64)(unsafe.Add(a, uint32(b)+512))
		cz = eu
		cA = ev
		cB = ew
		cC = ex
		cD = ey
		cE = ez
		cF = eA
		cG = eB
		cH = eC
	}
	dr = 256
	ds = 0
	base.MemoryFill(m, b+dr, ds, dr)
	aa = l2 - dh*136
	if aa == ds {
	} else {
		base.MemoryCopy(m, b+256, l1+l2-aa, aa)
	}
	dt = 256
	gi = 6
	*(*uint8)(unsafe.Add(a, uint32(b+dt+aa))) = uint8(gi)
	eD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	eE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	eF = *(*int64)(unsafe.Add(a, uint32(b)+432))
	eG = *(*int64)(unsafe.Add(a, uint32(b)+424))
	eH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	eI = *(*int64)(unsafe.Add(a, uint32(b)+408))
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	eK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	eL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	eM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	eN = *(*int64)(unsafe.Add(a, uint32(b)+368))
	eO = *(*int64)(unsafe.Add(a, uint32(b)+360))
	eP = *(*int64)(unsafe.Add(a, uint32(b)+352))
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	eR = *(*int64)(unsafe.Add(a, uint32(b)+336))
	eS = *(*int64)(unsafe.Add(a, uint32(b)+328))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+256))
	eU = *(*int64)(unsafe.Add(a, uint32(b)+264))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+272))
	eW = *(*int64)(unsafe.Add(a, uint32(b)+280))
	eX = *(*int64)(unsafe.Add(a, uint32(b)+288))
	eY = *(*int64)(unsafe.Add(a, uint32(b)+296))
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e1 ^ cz
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e0 ^ cA
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eZ ^ cB
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eY ^ cC
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eX ^ cD
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eW ^ cE
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eV ^ cF
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eU ^ cG
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eT ^ cH
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eS ^ e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eR ^ e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eQ ^ e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eP ^ e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eO ^ e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eN ^ e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eM ^ e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eL ^ e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eK ^ fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eJ ^ fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eI ^ fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eH ^ fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eG ^ fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eF ^ ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eE ^ fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eD ^ fh
	du = 0
	base.MemoryFill(m, b, du, dt)
	dv = 128
	*(*uint8)(unsafe.Add(a, uint32(b)+135)) = uint8(dv)
	g = b + 512
	fi = *(*int64)(unsafe.Add(a, uint32(b+48)))
	fj = *(*int64)(unsafe.Add(a, uint32(b+56)))
	fk = *(*int64)(unsafe.Add(a, uint32(b+64)))
	fl = *(*int64)(unsafe.Add(a, uint32(b+72)))
	fm = *(*int64)(unsafe.Add(a, uint32(b+80)))
	fn = *(*int64)(unsafe.Add(a, uint32(b+88)))
	fo = *(*int64)(unsafe.Add(a, uint32(b+96)))
	fp = *(*int64)(unsafe.Add(a, uint32(b+104)))
	fq = *(*int64)(unsafe.Add(a, uint32(b+112)))
	fr = *(*int64)(unsafe.Add(a, uint32(b+120)))
	fs = *(*int64)(unsafe.Add(a, uint32(b+dv)))
	ft = *(*int64)(unsafe.Add(a, uint32(b+136)))
	fu = *(*int64)(unsafe.Add(a, uint32(b+144)))
	fv = *(*int64)(unsafe.Add(a, uint32(b+152)))
	fw = *(*int64)(unsafe.Add(a, uint32(b+160)))
	fx = *(*int64)(unsafe.Add(a, uint32(b+168)))
	fy = *(*int64)(unsafe.Add(a, uint32(b+176)))
	fz = *(*int64)(unsafe.Add(a, uint32(b+184)))
	fA = *(*int64)(unsafe.Add(a, uint32(b+192)))
	fB = *(*int64)(unsafe.Add(a, uint32(b+40)))
	fC = *(*int64)(unsafe.Add(a, uint32(b+32)))
	fD = *(*int64)(unsafe.Add(a, uint32(b+24)))
	fE = *(*int64)(unsafe.Add(a, uint32(b+16)))
	fF = *(*int64)(unsafe.Add(a, uint32(b+8)))
	fG = *(*int64)(unsafe.Add(a, uint32(b)))
	fH = *(*int64)(unsafe.Add(a, uint32(g)))
	cI = fG ^ fH
	*(*int64)(unsafe.Add(a, uint32(g))) = cI
	n = b + 520
	fI = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(n))) = fF ^ fI
	o = b + 528
	fJ = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(o))) = fE ^ fJ
	p = b + 536
	fK = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p))) = fD ^ fK
	q = b + 544
	fL = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(q))) = fC ^ fL
	F = b + 552
	fM = *(*int64)(unsafe.Add(a, uint32(F)))
	cJ = fB ^ fM
	*(*int64)(unsafe.Add(a, uint32(F))) = cJ
	ab = b + 704
	fN = *(*int64)(unsafe.Add(a, uint32(ab)))
	ac = b + 696
	fO = *(*int64)(unsafe.Add(a, uint32(ac)))
	ad = b + 688
	fP = *(*int64)(unsafe.Add(a, uint32(ad)))
	ae = b + 680
	fQ = *(*int64)(unsafe.Add(a, uint32(ae)))
	af = b + 672
	fR = *(*int64)(unsafe.Add(a, uint32(af)))
	ag = b + 664
	fS = *(*int64)(unsafe.Add(a, uint32(ag)))
	ah = b + 656
	fT = *(*int64)(unsafe.Add(a, uint32(ah)))
	ai = b + 648
	fU = *(*int64)(unsafe.Add(a, uint32(ai)))
	aj = b + 640
	fV = *(*int64)(unsafe.Add(a, uint32(aj)))
	ak = b + 632
	fW = *(*int64)(unsafe.Add(a, uint32(ak)))
	al = b + 624
	fX = *(*int64)(unsafe.Add(a, uint32(al)))
	am = b + 616
	fY = *(*int64)(unsafe.Add(a, uint32(am)))
	an = b + 608
	fZ = *(*int64)(unsafe.Add(a, uint32(an)))
	ao = b + 600
	f0 = *(*int64)(unsafe.Add(a, uint32(ao)))
	ap = b + 592
	f1 = *(*int64)(unsafe.Add(a, uint32(ap)))
	aq = b + 584
	f2 = *(*int64)(unsafe.Add(a, uint32(aq)))
	ar = b + 576
	f3 = *(*int64)(unsafe.Add(a, uint32(ar)))
	as = b + 568
	f4 = *(*int64)(unsafe.Add(a, uint32(as)))
	at = b + 560
	f5 = *(*int64)(unsafe.Add(a, uint32(at)))
	be = fj ^ f4
	bf = fk ^ f3
	bg = fl ^ f2
	bh = fm ^ f1
	bi = fn ^ f0
	bj = fo ^ fZ
	bk = fp ^ fY
	bl = fq ^ fX
	bm = fr ^ fW
	bn = fs ^ fV
	bo = ft ^ fU
	bp = fu ^ fT
	bq = fv ^ fS
	br = fw ^ fR
	bs = fx ^ fQ
	bt = fy ^ fP
	bu = fz ^ fO
	bv = fA ^ fN
	bw = cJ
	bx = fi ^ f5
	by = cI
	b0 = du
	for {
		cK = *(*int64)(unsafe.Add(a, uint32(q)))
		cL = bg ^ cK ^ bl ^ bq ^ bv
		cM = *(*int64)(unsafe.Add(a, uint32(n)))
		cN = bx ^ cM ^ bi ^ bn ^ bs
		y = 1
		z = cL ^ base.I64_rotl(cN, y)
		*(*int64)(unsafe.Add(a, uint32(af))) = z ^ br
		*(*int64)(unsafe.Add(a, uint32(ak))) = z ^ bm
		*(*int64)(unsafe.Add(a, uint32(ap))) = z ^ bh
		*(*int64)(unsafe.Add(a, uint32(F))) = z ^ bw
		*(*int64)(unsafe.Add(a, uint32(g))) = z ^ by
		cO = *(*int64)(unsafe.Add(a, uint32(o)))
		cP = be ^ cO ^ bj ^ bo ^ bt
		cQ = bw ^ by ^ bh ^ bm ^ br
		A = base.I64_rotl(cP, y) ^ cQ
		*(*int64)(unsafe.Add(a, uint32(ae))) = A ^ bs
		*(*int64)(unsafe.Add(a, uint32(aj))) = A ^ bn
		*(*int64)(unsafe.Add(a, uint32(ao))) = A ^ bi
		*(*int64)(unsafe.Add(a, uint32(at))) = A ^ bx
		cR = A ^ cM
		*(*int64)(unsafe.Add(a, uint32(n))) = cR
		cS = *(*int64)(unsafe.Add(a, uint32(p)))
		cT = bf ^ cS ^ bk ^ bp ^ bu
		B = base.I64_rotl(cT, y) ^ cN
		*(*int64)(unsafe.Add(a, uint32(ad))) = B ^ bt
		*(*int64)(unsafe.Add(a, uint32(ai))) = B ^ bo
		*(*int64)(unsafe.Add(a, uint32(an))) = B ^ bj
		*(*int64)(unsafe.Add(a, uint32(as))) = B ^ be
		*(*int64)(unsafe.Add(a, uint32(o))) = B ^ cO
		C = base.I64_rotl(cL, y) ^ cP
		*(*int64)(unsafe.Add(a, uint32(ac))) = C ^ bu
		*(*int64)(unsafe.Add(a, uint32(ah))) = C ^ bp
		*(*int64)(unsafe.Add(a, uint32(am))) = C ^ bk
		*(*int64)(unsafe.Add(a, uint32(ar))) = C ^ bf
		*(*int64)(unsafe.Add(a, uint32(p))) = C ^ cS
		D = cT ^ base.I64_rotl(cQ, y)
		*(*int64)(unsafe.Add(a, uint32(q))) = cK ^ D
		*(*int64)(unsafe.Add(a, uint32(aq))) = D ^ bg
		*(*int64)(unsafe.Add(a, uint32(al))) = D ^ bl
		*(*int64)(unsafe.Add(a, uint32(ag))) = D ^ bq
		*(*int64)(unsafe.Add(a, uint32(ab))) = bv ^ D
		r = -96
		cU = cR
		for {
			gj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[203])))
			dw = 3
			dx = g + gj<<(uint(dw)%32)
			f6 = *(*int64)(unsafe.Add(a, uint32(dx)))
			f7 = int64(*(*uint32)(unsafe.Add(a, uint32(r)+uint32(_consts[204]))))
			*(*int64)(unsafe.Add(a, uint32(dx))) = base.I64_rotl(cU, f7)
			gk = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[205])))
			dy = g + gk<<(uint(dw)%32)
			f8 = *(*int64)(unsafe.Add(a, uint32(dy)))
			f9 = int64(*(*uint32)(unsafe.Add(a, uint32(r)+uint32(_consts[206]))))
			*(*int64)(unsafe.Add(a, uint32(dy))) = base.I64_rotl(f6, f9)
			dz = r + 8
			if dz != 0 {
				r = dz
				cU = f8
				continue
			}
			break
			break
		}
		bz = *(*int64)(unsafe.Add(a, uint32(q)))
		bA = *(*int64)(unsafe.Add(a, uint32(n)))
		bB = *(*int64)(unsafe.Add(a, uint32(g)))
		d = -1
		*(*int64)(unsafe.Add(a, uint32(q))) = bz ^ bA&(bB^d)
		bC = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(p))) = bB&(bz^d) ^ bC
		bD = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(o))) = bz&(bC^d) ^ bD
		*(*int64)(unsafe.Add(a, uint32(n))) = bA ^ bC&(bD^d)
		bE = *(*int64)(unsafe.Add(a, uint32(as)))
		bF = *(*int64)(unsafe.Add(a, uint32(at)))
		bG = *(*int64)(unsafe.Add(a, uint32(F)))
		cV = bE&(bF^d) ^ bG
		*(*int64)(unsafe.Add(a, uint32(F))) = cV
		bH = *(*int64)(unsafe.Add(a, uint32(ar)))
		cW = bF ^ bH&(bE^d)
		*(*int64)(unsafe.Add(a, uint32(at))) = cW
		bI = *(*int64)(unsafe.Add(a, uint32(aq)))
		cX = bE ^ bI&(bH^d)
		*(*int64)(unsafe.Add(a, uint32(as))) = cX
		cY = bH ^ bG&(bI^d)
		*(*int64)(unsafe.Add(a, uint32(ar))) = cY
		cZ = bI ^ bF&(bG^d)
		*(*int64)(unsafe.Add(a, uint32(aq))) = cZ
		bJ = *(*int64)(unsafe.Add(a, uint32(an)))
		bK = *(*int64)(unsafe.Add(a, uint32(am)))
		bL = *(*int64)(unsafe.Add(a, uint32(al)))
		bM = *(*int64)(unsafe.Add(a, uint32(ao)))
		bN = *(*int64)(unsafe.Add(a, uint32(ap)))
		c0 = bL ^ bM&(bN^d)
		*(*int64)(unsafe.Add(a, uint32(al))) = c0
		c1 = bK ^ bN&(bL^d)
		*(*int64)(unsafe.Add(a, uint32(am))) = c1
		c2 = bJ ^ bL&(bK^d)
		*(*int64)(unsafe.Add(a, uint32(an))) = c2
		c3 = bM ^ bK&(bJ^d)
		*(*int64)(unsafe.Add(a, uint32(ao))) = c3
		c4 = bN ^ bJ&(bM^d)
		*(*int64)(unsafe.Add(a, uint32(ap))) = c4
		bO = *(*int64)(unsafe.Add(a, uint32(ai)))
		bP = *(*int64)(unsafe.Add(a, uint32(ah)))
		bQ = *(*int64)(unsafe.Add(a, uint32(ag)))
		bR = *(*int64)(unsafe.Add(a, uint32(aj)))
		bS = *(*int64)(unsafe.Add(a, uint32(ak)))
		c5 = bQ ^ bR&(bS^d)
		*(*int64)(unsafe.Add(a, uint32(ag))) = c5
		c6 = bP ^ bS&(bQ^d)
		*(*int64)(unsafe.Add(a, uint32(ah))) = c6
		c7 = bO ^ bQ&(bP^d)
		*(*int64)(unsafe.Add(a, uint32(ai))) = c7
		c8 = bR ^ bP&(bO^d)
		*(*int64)(unsafe.Add(a, uint32(aj))) = c8
		c9 = bS ^ bO&(bR^d)
		*(*int64)(unsafe.Add(a, uint32(ak))) = c9
		bT = *(*int64)(unsafe.Add(a, uint32(ad)))
		bU = *(*int64)(unsafe.Add(a, uint32(ac)))
		bV = *(*int64)(unsafe.Add(a, uint32(ab)))
		bW = *(*int64)(unsafe.Add(a, uint32(ae)))
		bX = *(*int64)(unsafe.Add(a, uint32(af)))
		da = bV ^ bW&(bX^d)
		*(*int64)(unsafe.Add(a, uint32(ab))) = da
		db = bU ^ bX&(bV^d)
		*(*int64)(unsafe.Add(a, uint32(ac))) = db
		dc = bT ^ bV&(bU^d)
		*(*int64)(unsafe.Add(a, uint32(ad))) = dc
		dd = bW ^ bU&(bT^d)
		*(*int64)(unsafe.Add(a, uint32(ae))) = dd
		de = bX ^ bT&(bW^d)
		*(*int64)(unsafe.Add(a, uint32(af))) = de
		ga = *(*int64)(unsafe.Add(a, uint32(b0<<3)+uint32(_consts[203])))
		df = bB ^ (bD&(bA^d) ^ ga)
		*(*int64)(unsafe.Add(a, uint32(g))) = df
		dA = b0 + 1
		if dA != 24 {
			be = cX
			bf = cY
			bg = cZ
			bh = c4
			bi = c3
			bj = c2
			bk = c1
			bl = c0
			bm = c9
			bn = c8
			bo = c7
			bp = c6
			bq = c5
			br = de
			bs = dd
			bt = dc
			bu = db
			bv = da
			bw = cV
			bx = cW
			by = df
			b0 = dA
			continue
		}
		break
		break
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ge
	m.G0 = b + 720
	return
}
func Fn8216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	d2 = *(*int32)(unsafe.Add(a, _consts[210]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d2
	eJ = *(*int64)(unsafe.Add(a, _consts[211]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eJ
	eK = *(*int64)(unsafe.Add(a, _consts[212]))
	*(*int64)(unsafe.Add(a, uint32(b))) = eK
	if l4 != 0 {
		goto k
	}
	bU = 0
	d3 = m.G0
	bV = 128
	v = d3 - bV
	m.G0 = v
	Fn8124(m, b, b+96, 1)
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
	Fn8124(m, b, v, int32(uint32(E+9)>>6))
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
	Fn8124(m, b, b+96, do)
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
	Fn8124(m, b, t, int32(uint32(O+29)>>6))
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
	dC = *(*int32)(unsafe.Add(a, _consts[207]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dC
	eH = *(*int64)(unsafe.Add(a, _consts[208]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eH
	eI = *(*int64)(unsafe.Add(a, _consts[209]))
	*(*int64)(unsafe.Add(a, uint32(c))) = eI
	bz = 6
	bA = int32(uint32(l2) >> (uint(bz) % 32))
	bB = bA - base.B2i32(l2&63 == bx)&base.B2i32(bA != bx)
	Fn8124(m, c, l1, bB)
	a = m.M
	ah = bB << (uint(bz) % 32)
	Fn8125(m, c, base.I64_extend_i32_u(ah), l1+ah, l2-ah)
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
	Fn8124(m, b, cR, int32(uint32(H)>>6))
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
	Fn8124(m, b, y, int32(uint32(ac+J+9)>>6))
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
func Fn8217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aX, b, r, s, X, Y, t, aY, aZ, a0, Z, aa, a1, a2, a3, ab int32
	var ac, a4, a5, a6, ad, ae, a7, a8, a9, af, u, v, ag, ah, w, ba int32
	var bb, bc, ai, aj, bd, be, bf, ak, al, bg, bh, bi, am, an, bj, bk int32
	var bl, ao, ap, bm, aq, e, bn, x, ar, as, y, at, au, av, D, aw int32
	var E, ax, ay, az, aA, aB, aC, F, aD, aE, G, aF, q, aG, bo, aH int32
	var f, bp, aI, aJ, z, aK, aL, A, aM, aN, l, H, c, I, J, g int32
	var K, L, N, O, n, aO, P, aP, aQ, bq, aR, o, br, B, aS, aT int32
	var C, aU, aV, Q, d, R, S, h, T, U, V, W, p int32
	var i, j, k, aW int64
	aX = m.G0
	b = aX - 224
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	if 64 < uint32(l2) {
		Fn8158(m, b+160, l1, l2)
		a = m.M
	} else {
		if l2 == 0 {
		} else {
			base.MemoryCopy(m, b+160, l1, l2)
		}
	}
	j = 3906369333256140342
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	r = -64
	for {
		s = b + 96 + r
		X = 64
		Y = s + X
		t = b + 160 + r
		aY = int32(*(*uint8)(unsafe.Add(a, uint32(t+X))))
		aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
		a0 = aY ^ aZ
		*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(a0)
		Z = 65
		aa = s + Z
		a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t+Z))))
		a2 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
		a3 = a1 ^ a2
		*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(a3)
		ab = 66
		ac = s + ab
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(t+ab))))
		a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
		a6 = a4 ^ a5
		*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(a6)
		ad = 67
		ae = s + ad
		a7 = int32(*(*uint8)(unsafe.Add(a, uint32(t+ad))))
		a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
		a9 = a7 ^ a8
		*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(a9)
		af = r + 4
		if af != 0 {
			r = af
			continue
		}
		break
		break
	}
	k = 6655295901103053916
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	u = -64
	for {
		v = b + 32 + u
		ag = 64
		ah = v + ag
		w = b + 160 + u
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(w+ag))))
		bb = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
		bc = ba ^ bb
		*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bc)
		ai = 65
		aj = v + ai
		bd = int32(*(*uint8)(unsafe.Add(a, uint32(w+ai))))
		be = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
		bf = bd ^ be
		*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bf)
		ak = 66
		al = v + ak
		bg = int32(*(*uint8)(unsafe.Add(a, uint32(w+ak))))
		bh = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
		bi = bg ^ bh
		*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(bi)
		am = 67
		an = v + am
		bj = int32(*(*uint8)(unsafe.Add(a, uint32(w+am))))
		bk = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
		bl = bj ^ bk
		*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(bl)
		ao = u + 4
		if ao != 0 {
			u = ao
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -4685344894838272089
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 7518782744944446257
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -644479594506691305
	*(*int64)(unsafe.Add(a, uint32(b))) = 3926247204440088280
	if l4 != 0 {
		av = 1
		D = b + 96
		for {
			Fn8134(m, D, b)
			a = m.M
			aw = av + -1
			if aw != 0 {
				av = aw
				D = D + 64
				continue
			}
			break
			break
		}
		E = int32(uint32(l4) >> 6)
		ax = E + -1
		ay = 0
		az = l4 & 63
		aA = base.B2i32(E != ay) & base.B2i32(az == ay)
		if aA != 0 {
			aB = ax
		} else {
			aB = E
		}
		aC = 6
		F = aB << (uint(aC) % 32)
		aD = int32(uint32(F) >> (uint(aC) % 32))
		if aD == 0 {
		} else {
			aE = aD
			G = l3
			for {
				Fn8134(m, G, b)
				a = m.M
				aF = aE + -1
				if aF != 0 {
					aE = aF
					G = G + 64
					continue
				}
				break
				break
			}
		}
		if aA != 0 {
			q = l4 - ax<<6
		} else {
			q = az
		}
		aW = base.I64_extend_i32_u(F) + base.I64_extend_i32_u(q) + 64
		aG = 0
		bo = m.G0
		aH = 128
		f = bo - aH
		m.G0 = f
		base.MemoryFill(m, f, aG, aH)
		if q == aG {
		} else {
			base.MemoryCopy(m, f, l3+F, q)
		}
		bp = 128
		*(*uint8)(unsafe.Add(a, uint32(f+q))) = uint8(bp)
		aI = q + -56
		if uint32(aI) < 4294967231 {
			aJ = 120
		} else {
			aJ = 56
		}
		z = base.I32_wrap_i64(aW)
		aK = 65280
		aL = 16711680
		A = base.I32_wrap_i64(int64(uint64(aW) >> 29))
		aM = 24
		aN = 8
		*(*int64)(unsafe.Add(a, uint32(f+aJ))) = base.I64_extend_i32_u(z<<27|int32(uint32(z)>>21)&255|int32(uint32(z)>>5)&aK|z<<11&aL)<<32 | base.I64_extend_i32_u(A<<(uint(aM)%32)|int32(uint32(A)>>(uint(aM)%32))|int32(uint32(A)>>(uint(aN)%32))&aK|A<<(uint(aN)%32)&aL)
		Fn8134(m, f, b)
		a = m.M
		if 4294967230 < uint32(aI) {
		} else {
			Fn8134(m, f+64, b)
			a = m.M
		}
		m.G0 = f + 128
	} else {
		ap = 64
		bm = m.G0
		aq = 128
		e = bm - aq
		m.G0 = e
		base.MemoryFill(m, e, int32(0), aq)
		base.MemoryCopy(m, e, b+96, ap)
		bn = 128
		*(*uint8)(unsafe.Add(a, uint32(e+ap))) = uint8(bn)
		x = base.I32_wrap_i64(int64(64))
		ar = 65280
		as = 16711680
		y = base.I32_wrap_i64(int64(0))
		at = 24
		au = 8
		*(*int64)(unsafe.Add(a, uint32(e+120))) = base.I64_extend_i32_u(x<<27|int32(uint32(x)>>21)&255|int32(uint32(x)>>5)&ar|x<<11&as)<<32 | base.I64_extend_i32_u(y<<(uint(at)%32)|int32(uint32(y)>>(uint(at)%32))|int32(uint32(y)>>(uint(au)%32))&ar|y<<(uint(au)%32)&as)
		Fn8134(m, e, b)
		a = m.M
		Fn8134(m, e+64, b)
		a = m.M
		m.G0 = e + 128
	}
	l = b + 96
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	c = 8
	I = *(*int32)(unsafe.Add(a, uint32(b+c)))
	J = *(*int32)(unsafe.Add(a, uint32(b+12)))
	g = 16
	K = *(*int32)(unsafe.Add(a, uint32(b+g)))
	L = *(*int32)(unsafe.Add(a, uint32(b+20)))
	N = *(*int32)(unsafe.Add(a, uint32(b+24)))
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	n = -16711936
	*(*int32)(unsafe.Add(a, uint32(l))) = int32(uint32((O^base.I32_rotr(O, g))&n)>>(uint(c)%32)) ^ base.I32_rotr(O, c)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = int32(uint32((N^base.I32_rotr(N, g))&n)>>(uint(c)%32)) ^ base.I32_rotr(N, c)
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = int32(uint32((L^base.I32_rotr(L, g))&n)>>(uint(c)%32)) ^ base.I32_rotr(L, c)
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = int32(uint32((K^base.I32_rotr(K, g))&n)>>(uint(c)%32)) ^ base.I32_rotr(K, c)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = int32(uint32((J^base.I32_rotr(J, g))&n)>>(uint(c)%32)) ^ base.I32_rotr(J, c)
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = int32(uint32((I^base.I32_rotr(I, g))&n)>>(uint(c)%32)) ^ base.I32_rotr(I, c)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = int32(uint32((H^base.I32_rotr(H, g))&n)>>(uint(c)%32)) ^ base.I32_rotr(H, c)
	*(*int64)(unsafe.Add(a, uint32(b))) = 3926247204440088280
	*(*int64)(unsafe.Add(a, uint32(b+24))) = -4685344894838272089
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 7518782744944446257
	*(*int64)(unsafe.Add(a, uint32(b+8))) = -644479594506691305
	aO = 1
	P = b + 32
	for {
		Fn8134(m, P, b)
		a = m.M
		aP = aO + -1
		if aP != 0 {
			aO = aP
			P = P + 64
			continue
		}
		break
		break
	}
	aQ = 28
	bq = m.G0
	aR = 128
	o = bq - aR
	m.G0 = o
	base.MemoryFill(m, o, int32(0), aR)
	base.MemoryCopy(m, o, b+96, aQ)
	br = 128
	*(*uint8)(unsafe.Add(a, uint32(o+aQ))) = uint8(br)
	B = base.I32_wrap_i64(int64(92))
	aS = 65280
	aT = 16711680
	C = base.I32_wrap_i64(int64(0))
	aU = 24
	aV = 8
	*(*int64)(unsafe.Add(a, uint32(o+56))) = base.I64_extend_i32_u(B<<27|int32(uint32(B)>>21)&255|int32(uint32(B)>>5)&aS|B<<11&aT)<<32 | base.I64_extend_i32_u(C<<(uint(aU)%32)|int32(uint32(C)>>(uint(aU)%32))|int32(uint32(C)>>(uint(aV)%32))&aS|C<<(uint(aV)%32)&aT)
	Fn8134(m, o, b)
	a = m.M
	m.G0 = o + 128
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	d = 8
	R = *(*int32)(unsafe.Add(a, uint32(b+d)))
	S = *(*int32)(unsafe.Add(a, uint32(b+12)))
	h = 16
	T = *(*int32)(unsafe.Add(a, uint32(b+h)))
	U = *(*int32)(unsafe.Add(a, uint32(b+20)))
	V = *(*int32)(unsafe.Add(a, uint32(b+24)))
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	p = -16711936
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32((W^base.I32_rotr(W, h))&p)>>(uint(d)%32)) ^ base.I32_rotr(W, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = int32(uint32((V^base.I32_rotr(V, h))&p)>>(uint(d)%32)) ^ base.I32_rotr(V, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = int32(uint32((U^base.I32_rotr(U, h))&p)>>(uint(d)%32)) ^ base.I32_rotr(U, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = int32(uint32((T^base.I32_rotr(T, h))&p)>>(uint(d)%32)) ^ base.I32_rotr(T, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((S^base.I32_rotr(S, h))&p)>>(uint(d)%32)) ^ base.I32_rotr(S, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32((R^base.I32_rotr(R, h))&p)>>(uint(d)%32)) ^ base.I32_rotr(R, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(uint32((Q^base.I32_rotr(Q, h))&p)>>(uint(d)%32)) ^ base.I32_rotr(Q, d)
	m.G0 = b + 224
	return
}
func Fn8218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aZ, b, r, s, Z, aa, t, a0, a1, a2, ab, ac, a3, a4, a5, ad int32
	var ae, a6, a7, a8, af, ag, a9, ba, bb, ah, u, v, ai, aj, w, bc int32
	var bd, be, ak, al, bf, bg, bh, am, an, bi, bj, bk, ao, ap, bl, bm int32
	var bn, aq, ar, bo, as, g, bp, x, at, au, y, av, aw, ax, D, ay int32
	var E, az, aA, aB, aC, aD, aE, F, aF, aG, G, aH, q, aI, bq, aJ int32
	var h, br, aK, aL, z, aM, aN, A, aO, aP, i, H, c, I, J, e int32
	var K, L, N, O, P, j, aQ, Q, aR, aS, bs, aT, p, bt, B, aU int32
	var aV, C, aW, aX, R, d, S, T, f, U, V, W, X, Y, k int32
	var l, n, o, aY int64
	aZ = m.G0
	b = aZ - 224
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	if 64 < uint32(l2) {
		Fn8156(m, b+160, l1, l2)
		a = m.M
	} else {
		if l2 == 0 {
		} else {
			base.MemoryCopy(m, b+160, l1, l2)
		}
	}
	n = 3906369333256140342
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	r = -64
	for {
		s = b + 96 + r
		Z = 64
		aa = s + Z
		t = b + 160 + r
		a0 = int32(*(*uint8)(unsafe.Add(a, uint32(t+Z))))
		a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
		a2 = a0 ^ a1
		*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(a2)
		ab = 65
		ac = s + ab
		a3 = int32(*(*uint8)(unsafe.Add(a, uint32(t+ab))))
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
		a5 = a3 ^ a4
		*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(a5)
		ad = 66
		ae = s + ad
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(t+ad))))
		a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
		a8 = a6 ^ a7
		*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(a8)
		af = 67
		ag = s + af
		a9 = int32(*(*uint8)(unsafe.Add(a, uint32(t+af))))
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
		bb = a9 ^ ba
		*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(bb)
		ah = r + 4
		if ah != 0 {
			r = ah
			continue
		}
		break
		break
	}
	o = 6655295901103053916
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	u = -64
	for {
		v = b + 32 + u
		ai = 64
		aj = v + ai
		w = b + 160 + u
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(w+ai))))
		bd = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
		be = bc ^ bd
		*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(be)
		ak = 65
		al = v + ak
		bf = int32(*(*uint8)(unsafe.Add(a, uint32(w+ak))))
		bg = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
		bh = bf ^ bg
		*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(bh)
		am = 66
		an = v + am
		bi = int32(*(*uint8)(unsafe.Add(a, uint32(w+am))))
		bj = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
		bk = bi ^ bj
		*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(bk)
		ao = 67
		ap = v + ao
		bl = int32(*(*uint8)(unsafe.Add(a, uint32(w+ao))))
		bm = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
		bn = bl ^ bm
		*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(bn)
		aq = u + 4
		if aq != 0 {
			u = aq
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(b))) = -4942790177982912921
	if l4 != 0 {
		ax = 1
		D = b + 96
		for {
			Fn8134(m, D, b)
			a = m.M
			ay = ax + -1
			if ay != 0 {
				ax = ay
				D = D + 64
				continue
			}
			break
			break
		}
		E = int32(uint32(l4) >> 6)
		az = E + -1
		aA = 0
		aB = l4 & 63
		aC = base.B2i32(E != aA) & base.B2i32(aB == aA)
		if aC != 0 {
			aD = az
		} else {
			aD = E
		}
		aE = 6
		F = aD << (uint(aE) % 32)
		aF = int32(uint32(F) >> (uint(aE) % 32))
		if aF == 0 {
		} else {
			aG = aF
			G = l3
			for {
				Fn8134(m, G, b)
				a = m.M
				aH = aG + -1
				if aH != 0 {
					aG = aH
					G = G + 64
					continue
				}
				break
				break
			}
		}
		if aC != 0 {
			q = l4 - az<<6
		} else {
			q = aB
		}
		aY = base.I64_extend_i32_u(F) + base.I64_extend_i32_u(q) + 64
		aI = 0
		bq = m.G0
		aJ = 128
		h = bq - aJ
		m.G0 = h
		base.MemoryFill(m, h, aI, aJ)
		if q == aI {
		} else {
			base.MemoryCopy(m, h, l3+F, q)
		}
		br = 128
		*(*uint8)(unsafe.Add(a, uint32(h+q))) = uint8(br)
		aK = q + -56
		if uint32(aK) < 4294967231 {
			aL = 120
		} else {
			aL = 56
		}
		z = base.I32_wrap_i64(aY)
		aM = 65280
		aN = 16711680
		A = base.I32_wrap_i64(int64(uint64(aY) >> 29))
		aO = 24
		aP = 8
		*(*int64)(unsafe.Add(a, uint32(h+aL))) = base.I64_extend_i32_u(z<<27|int32(uint32(z)>>21)&255|int32(uint32(z)>>5)&aM|z<<11&aN)<<32 | base.I64_extend_i32_u(A<<(uint(aO)%32)|int32(uint32(A)>>(uint(aO)%32))|int32(uint32(A)>>(uint(aP)%32))&aM|A<<(uint(aP)%32)&aN)
		Fn8134(m, h, b)
		a = m.M
		if 4294967230 < uint32(aK) {
		} else {
			Fn8134(m, h+64, b)
			a = m.M
		}
		m.G0 = h + 128
	} else {
		ar = 64
		bo = m.G0
		as = 128
		g = bo - as
		m.G0 = g
		base.MemoryFill(m, g, int32(0), as)
		base.MemoryCopy(m, g, b+96, ar)
		bp = 128
		*(*uint8)(unsafe.Add(a, uint32(g+ar))) = uint8(bp)
		x = base.I32_wrap_i64(int64(64))
		at = 65280
		au = 16711680
		y = base.I32_wrap_i64(int64(0))
		av = 24
		aw = 8
		*(*int64)(unsafe.Add(a, uint32(g+120))) = base.I64_extend_i32_u(x<<27|int32(uint32(x)>>21)&255|int32(uint32(x)>>5)&at|x<<11&au)<<32 | base.I64_extend_i32_u(y<<(uint(av)%32)|int32(uint32(y)>>(uint(av)%32))|int32(uint32(y)>>(uint(aw)%32))&at|y<<(uint(aw)%32)&au)
		Fn8134(m, g, b)
		a = m.M
		Fn8134(m, g+64, b)
		a = m.M
		m.G0 = g + 128
	}
	i = b + 96
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	c = 8
	I = *(*int32)(unsafe.Add(a, uint32(b+c)))
	J = *(*int32)(unsafe.Add(a, uint32(b+12)))
	e = 16
	K = *(*int32)(unsafe.Add(a, uint32(b+e)))
	L = *(*int32)(unsafe.Add(a, uint32(b+20)))
	N = *(*int32)(unsafe.Add(a, uint32(b+24)))
	O = *(*int32)(unsafe.Add(a, uint32(b+28)))
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	j = -16711936
	*(*int32)(unsafe.Add(a, uint32(i))) = int32(uint32((P^base.I32_rotr(P, e))&j)>>(uint(c)%32)) ^ base.I32_rotr(P, c)
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = int32(uint32((O^base.I32_rotr(O, e))&j)>>(uint(c)%32)) ^ base.I32_rotr(O, c)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = int32(uint32((N^base.I32_rotr(N, e))&j)>>(uint(c)%32)) ^ base.I32_rotr(N, c)
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = int32(uint32((L^base.I32_rotr(L, e))&j)>>(uint(c)%32)) ^ base.I32_rotr(L, c)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = int32(uint32((K^base.I32_rotr(K, e))&j)>>(uint(c)%32)) ^ base.I32_rotr(K, c)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = int32(uint32((J^base.I32_rotr(J, e))&j)>>(uint(c)%32)) ^ base.I32_rotr(J, c)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = int32(uint32((I^base.I32_rotr(I, e))&j)>>(uint(c)%32)) ^ base.I32_rotr(I, c)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = int32(uint32((H^base.I32_rotr(H, e))&j)>>(uint(c)%32)) ^ base.I32_rotr(H, c)
	*(*int64)(unsafe.Add(a, uint32(b))) = -4942790177982912921
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(b+16))) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(b+8))) = -6534734903820487822
	aQ = 1
	Q = b + 32
	for {
		Fn8134(m, Q, b)
		a = m.M
		aR = aQ + -1
		if aR != 0 {
			aQ = aR
			Q = Q + 64
			continue
		}
		break
		break
	}
	aS = 32
	bs = m.G0
	aT = 128
	p = bs - aT
	m.G0 = p
	base.MemoryFill(m, p, int32(0), aT)
	base.MemoryCopy(m, p, b+96, aS)
	bt = 128
	*(*uint8)(unsafe.Add(a, uint32(p+aS))) = uint8(bt)
	B = base.I32_wrap_i64(int64(96))
	aU = 65280
	aV = 16711680
	C = base.I32_wrap_i64(int64(0))
	aW = 24
	aX = 8
	*(*int64)(unsafe.Add(a, uint32(p+56))) = base.I64_extend_i32_u(B<<27|int32(uint32(B)>>21)&255|int32(uint32(B)>>5)&aU|B<<11&aV)<<32 | base.I64_extend_i32_u(C<<(uint(aW)%32)|int32(uint32(C)>>(uint(aW)%32))|int32(uint32(C)>>(uint(aX)%32))&aU|C<<(uint(aX)%32)&aV)
	Fn8134(m, p, b)
	a = m.M
	m.G0 = p + 128
	R = *(*int32)(unsafe.Add(a, uint32(b+4)))
	d = 8
	S = *(*int32)(unsafe.Add(a, uint32(b+d)))
	T = *(*int32)(unsafe.Add(a, uint32(b+12)))
	f = 16
	U = *(*int32)(unsafe.Add(a, uint32(b+f)))
	V = *(*int32)(unsafe.Add(a, uint32(b+20)))
	W = *(*int32)(unsafe.Add(a, uint32(b+24)))
	X = *(*int32)(unsafe.Add(a, uint32(b+28)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	k = -16711936
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32((Y^base.I32_rotr(Y, f))&k)>>(uint(d)%32)) ^ base.I32_rotr(Y, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = int32(uint32((X^base.I32_rotr(X, f))&k)>>(uint(d)%32)) ^ base.I32_rotr(X, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = int32(uint32((W^base.I32_rotr(W, f))&k)>>(uint(d)%32)) ^ base.I32_rotr(W, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = int32(uint32((V^base.I32_rotr(V, f))&k)>>(uint(d)%32)) ^ base.I32_rotr(V, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = int32(uint32((U^base.I32_rotr(U, f))&k)>>(uint(d)%32)) ^ base.I32_rotr(U, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((T^base.I32_rotr(T, f))&k)>>(uint(d)%32)) ^ base.I32_rotr(T, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32((S^base.I32_rotr(S, f))&k)>>(uint(d)%32)) ^ base.I32_rotr(S, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(uint32((R^base.I32_rotr(R, f))&k)>>(uint(d)%32)) ^ base.I32_rotr(R, d)
	m.G0 = b + 224
	return
}
func Fn8850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bh, b, x, ay, y, az, z, bi, aA, aB, bj, aC, aD, bk, bl, bm int32
	var bn, k, A, l, aE, f, L, N, O, aF, bo, bp, ad, bq, ae, aG int32
	var aH, br, P, af, aI, bs, ag, bt, ah, bu, ai, B, Q, bv, aJ, C int32
	var bw, aK, bx, by, bz, aL, bA, bB, bC, aM, i, aN, j, bD, aO, aP int32
	var bE, aQ, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var aR, aS, bT, bU, bV, bW, bX, D, n, s, aT, g, R, S, T, aU int32
	var bY, bZ, aj, b0, ak, aV, aW, b1, U, al, aX, b2, am, b3, an, b4 int32
	var ao, E, V, b5, aY, F, b6, aZ, b7, b8, b9, a0, ca, cb, t, cc int32
	var u, ap, aq, cd, G, ce, a1, a2, cf, a3, cg, ar, W, a4, X, ch int32
	var a5, a6, a7, ci, cj, ck, H, o, v, a8, h, Y, Z, aa, a9, cl int32
	var cm, as, cn, at, ba, bb, co, ab, au, bc, cp, av, cq, aw, cr, ax int32
	var I, ac, cs, bd, J, ct, cu, cv, cw, K, cx, w int32
	var p, c, cy, q, d, cz, be, cA, bf, r, e, cB, bg int64
	_ = bB
	bh = m.G0
	b = bh - 48
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 3472339291344613424
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	y = 10
	az = base.I32_div_u_s(ay, y)
	z = 48
	bi = az + z
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(bi)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	aB = base.I32_div_u_s(aA, y)
	bj = aB + z
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(bj)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	aD = base.I32_div_u_s(aC, y)
	bk = aD + z
	*(*uint8)(unsafe.Add(a, uint32(b)+46)) = uint8(bk)
	bl = ay - az*y | z
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(bl)
	bm = aA - aB*y | z
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bm)
	bn = aC - aD*y | z
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(bn)
	k = 8
	A = b + k
	l = b + 40
	aE = 1
	f = 0
v:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l+f))))
	N = base.I32_extend8_s(L)
	if N < 0 {
		goto w
	}
	if ((b+43)&-4-l-f)&3 != 0 {
		goto x
	}
	if uint32(aE) <= uint32(f) {
		B = f
		goto q
	}
	O = f
y:
	aF = l + O
	bo = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if (bo|bp)&-2139062144 != 0 {
		B = O
		goto q
	}
	ad = O + 8
	if uint32(ad) < uint32(aE) {
		O = ad
		goto y
	}
	B = ad
q:
	if uint32(k) <= uint32(B) {
		C = B
		goto d
	}
	Q = B
z:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(l+Q))))
	if bv < 0 {
		C = Q
		goto d
	}
	aJ = Q + 1
	if k != aJ {
		Q = aJ
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
B:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bw != 0 {
		goto C
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	by = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bA = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, aK, bx, by)
	a = m.M
	if bA == 0 {
		ap = aL
		aq = aK
		goto r
	}
	K = 1
e:
	m.G0 = b + 48
	return K
D:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cB
	cx = m.G0
	w = cx - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(w))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 20102416
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b + 24
	bg = 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bg)%64) | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bg)%64) | base.I64_extend_i32_u(w)
	Fn8594(m, 16780435, w+16, 20102468)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cd != 0 {
		goto E
	}
	K = 0
	goto e
F:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cA
	cc = m.G0
	u = cc - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(u))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 20102416
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 40
	bf = 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bf)%64) | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bf)%64) | base.I64_extend_i32_u(u)
	Fn8594(m, 16780435, u+16, 20102484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cz
	cb = m.G0
	t = cb - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(t))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 20102416
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 24
	be = 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(be)%64) | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(be)%64) | base.I64_extend_i32_u(t)
	Fn8594(m, 16780435, t+16, 20102448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bB = 0
	cy = *(*int64)(unsafe.Add(a, _consts[213]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cy
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[214])))
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bC)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	i = 10
	aN = base.I32_div_u_s(aM, i)
	j = 48
	bD = aN + j
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(bD)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	aP = base.I32_div_u_s(aO, i)
	bE = aP + j
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(bE)
	aQ = base.I32_div_u_s(x, i)
	bF = base.I32_rem_u_s(aQ, i)
	bG = bF | j
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(bG)
	bH = base.I32_div_u_s(x, int32(100))
	bI = base.I32_rem_u_s(bH, i)
	bJ = bI | j
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bJ)
	bK = base.I32_div_u_s(x, int32(1000))
	bL = base.I32_rem_u_s(bK, i)
	bM = bL | j
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(bM)
	bN = base.I32_div_u_s(x, int32(10000))
	bO = base.I32_rem_u_s(bN, i)
	bP = bO | j
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(bP)
	bQ = base.I32_div_u_s(x, int32(100000))
	bR = base.I32_rem_u_s(bQ, i)
	bS = bR | j
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(bS)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	aS = base.I32_div_u_s(aR, i)
	bT = aS + j
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(bT)
	bU = x - aQ*i | j
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(bU)
	bV = aM - aN*i | j
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(bV)
	bW = aO - aP*i | j
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bW)
	bX = aR - aS*i | j
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bX)
	D = b + 24
	n = b + 8
	s = 15
	aT = 8
	g = 0
G:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n+g))))
	S = base.I32_extend8_s(R)
	if S < 0 {
		goto H
	}
	if ((b+11)&-4-n-g)&3 != 0 {
		goto I
	}
	if uint32(aT) <= uint32(g) {
		E = g
		goto s
	}
	T = g
J:
	aU = n + T
	bY = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if (bY|bZ)&-2139062144 != 0 {
		E = T
		goto s
	}
	aj = T + 8
	if uint32(aj) < uint32(aT) {
		T = aj
		goto J
	}
	E = aj
s:
	if uint32(s) <= uint32(E) {
		F = E
		goto f
	}
	V = E
K:
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(n+V))))
	if b5 < 0 {
		F = V
		goto f
	}
	aY = V + 1
	if s != aY {
		V = aY
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
M:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if b6 != 0 {
		goto F
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	ca = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, aZ, b7, b8)
	a = m.M
	if ca == 0 {
		ap = a0
		aq = aZ
		goto r
	}
	K = 1
	goto e
d:
	if uint32(C) < uint32(k) {
		f = C
		goto v
	}
	goto A
x:
	C = f + 1
	goto d
w:
	p = 1103806595072
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[215]))))
	switch bq + -2 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
		c = p
	}
a:
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = c | base.I64_extend_i32_u(f)
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	goto B
k:
	C = ai + 1
	goto d
g:
	ah = f + 2
	if uint32(k) <= uint32(ah) {
		c = 0
		goto a
	}
	bu = int32(*(*int8)(unsafe.Add(a, uint32(l+ah))))
	if bu <= -65 {
		ai = ah
		goto k
	}
	c = 2203318222848
	goto a
Q:
	af = int32(*(*int8)(unsafe.Add(a, uint32(l+aH))))
	switch L + -240 {
	case 0:
		goto R
	default:
	case 4:
		goto S
	}
	if 2 < uint32((N+15)&255) {
		c = p
		goto a
	}
	if af < -64 {
		goto l
	}
	c = p
	goto a
T:
	P = int32(*(*int8)(unsafe.Add(a, uint32(l+aG))))
	switch L + -224 {
	case 0:
		goto U
	default:
	case 13:
		goto V
	}
	if uint32((N+31)&255) < 12 {
		goto W
	}
	if N&-2 != -18 {
		c = p
		goto a
	}
	if P < -64 {
		goto g
	}
	c = p
	goto a
X:
	br = int32(*(*int8)(unsafe.Add(a, uint32(l+ae))))
	if -65 < br {
		c = p
		goto a
	}
	ai = ae
	goto k
P:
	aH = f + 1
	if uint32(aH) < uint32(k) {
		goto Q
	}
	c = 0
	goto a
O:
	aG = f + 1
	if uint32(aG) < uint32(k) {
		goto T
	}
	c = 0
	goto a
N:
	ae = f + 1
	if uint32(ae) < uint32(k) {
		goto X
	}
	c = 0
	goto a
V:
	if -97 < P {
		c = p
		goto a
	}
	goto g
U:
	if P&-32 == -96 {
		goto g
	}
	c = p
	goto a
W:
	if P < -64 {
		goto g
	}
	c = p
	goto a
l:
	aI = f + 2
	if uint32(aI) < uint32(k) {
		goto Y
	}
	c = 0
	goto a
S:
	if -113 < af {
		c = p
		goto a
	}
	goto l
R:
	if uint32((af+112)&255) < 48 {
		goto l
	}
	c = p
	goto a
Y:
	bs = int32(*(*int8)(unsafe.Add(a, uint32(l+aI))))
	if !(bs <= -65) {
		c = 2203318222848
		goto a
	}
	ag = f + 3
	if uint32(k) <= uint32(ag) {
		c = 0
		goto a
	}
	bt = int32(*(*int8)(unsafe.Add(a, uint32(l+ag))))
	if bt < -64 {
		ai = ag
		goto k
	}
	c = 3302829850624
	goto a
f:
	if uint32(F) < uint32(s) {
		g = F
		goto G
	}
	goto L
I:
	F = g + 1
	goto f
H:
	q = 1103806595072
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[215]))))
	switch b0 + -2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	default:
		d = q
	}
b:
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = d | base.I64_extend_i32_u(g)
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	goto M
m:
	F = ao + 1
	goto f
h:
	an = g + 2
	if uint32(s) <= uint32(an) {
		d = 0
		goto b
	}
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(n+an))))
	if b4 <= -65 {
		ao = an
		goto m
	}
	d = 2203318222848
	goto b
ac:
	al = int32(*(*int8)(unsafe.Add(a, uint32(n+aW))))
	switch R + -240 {
	case 0:
		goto ad
	default:
	case 4:
		goto ae
	}
	if 2 < uint32((S+15)&255) {
		d = q
		goto b
	}
	if al < -64 {
		goto n
	}
	d = q
	goto b
af:
	U = int32(*(*int8)(unsafe.Add(a, uint32(n+aV))))
	switch R + -224 {
	case 0:
		goto ag
	default:
	case 13:
		goto ah
	}
	if uint32((S+31)&255) < 12 {
		goto ai
	}
	if S&-2 != -18 {
		d = q
		goto b
	}
	if U < -64 {
		goto h
	}
	d = q
	goto b
aj:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(n+ak))))
	if -65 < b1 {
		d = q
		goto b
	}
	ao = ak
	goto m
ab:
	aW = g + 1
	if uint32(aW) < uint32(s) {
		goto ac
	}
	d = 0
	goto b
aa:
	aV = g + 1
	if uint32(aV) < uint32(s) {
		goto af
	}
	d = 0
	goto b
Z:
	ak = g + 1
	if uint32(ak) < uint32(s) {
		goto aj
	}
	d = 0
	goto b
ah:
	if -97 < U {
		d = q
		goto b
	}
	goto h
ag:
	if U&-32 == -96 {
		goto h
	}
	d = q
	goto b
ai:
	if U < -64 {
		goto h
	}
	d = q
	goto b
n:
	aX = g + 2
	if uint32(aX) < uint32(s) {
		goto ak
	}
	d = 0
	goto b
ae:
	if -113 < al {
		d = q
		goto b
	}
	goto n
ad:
	if uint32((al+112)&255) < 48 {
		goto n
	}
	d = q
	goto b
ak:
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(n+aX))))
	if !(b2 <= -65) {
		d = 2203318222848
		goto b
	}
	am = g + 3
	if uint32(s) <= uint32(am) {
		d = 0
		goto b
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(n+am))))
	if b3 < -64 {
		ao = am
		goto m
	}
	d = 3302829850624
	goto b
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if G == 0 {
		ce = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, aq, 20102464, 1)
		a = m.M
		K = ce
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 976236587
	a1 = base.I32_div_s(G, int32(3600))
	a2 = 60
	cf = base.I32_div_s(G, a2)
	a3 = base.I32_rem_s(cf, a2)
	if 0 <= G {
		goto al
	}
	cg = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(cg)
al:
	if G < -3599 {
		goto am
	}
	ar = a1
an:
	W = 10
	a4 = base.I32_div_u_s(ar, W)
	X = 48
	ch = a4 + X
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(ch)
	a5 = a3 >> 31
	a6 = a3 ^ a5 - a5
	a7 = base.I32_div_u_s(a6&255, W)
	ci = a7 + X
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(ci)
	cj = ar - a4*W | X
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(cj)
	ck = a6 - a7*W | X
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(ck)
	H = b + 8
	o = b + 40
	v = 6
	a8 = 0
	h = 0
ao:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o+h))))
	Z = base.I32_extend8_s(Y)
	if Z < 0 {
		goto ap
	}
	if ((b+43)&-4-o-h)&3 != 0 {
		goto aq
	}
	if uint32(a8) <= uint32(h) {
		I = h
		goto t
	}
	aa = h
ar:
	a9 = o + aa
	cl = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	cm = *(*int32)(unsafe.Add(a, uint32(a9)))
	if (cl|cm)&-2139062144 != 0 {
		I = aa
		goto t
	}
	as = aa + 8
	if uint32(as) < uint32(a8) {
		aa = as
		goto ar
	}
	I = as
t:
	if uint32(v) <= uint32(I) {
		J = I
		goto i
	}
	ac = I
as:
	cs = int32(*(*int8)(unsafe.Add(a, uint32(o+ac))))
	if cs < 0 {
		J = ac
		goto i
	}
	bd = ac + 1
	if v != bd {
		ac = bd
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
au:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ct != 0 {
		goto D
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cw = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, aq, cu, cv)
	a = m.M
	K = cw
	goto e
am:
	ar = 0 - a1
	goto an
i:
	if uint32(J) < uint32(v) {
		h = J
		goto ao
	}
	goto at
aq:
	J = h + 1
	goto i
ap:
	r = 1103806595072
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[215]))))
	switch cn + -2 {
	case 0:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	default:
		e = r
	}
c:
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = e | base.I64_extend_i32_u(h)
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	goto au
o:
	J = ax + 1
	goto i
j:
	aw = h + 2
	if uint32(v) <= uint32(aw) {
		e = 0
		goto c
	}
	cr = int32(*(*int8)(unsafe.Add(a, uint32(o+aw))))
	if cr <= -65 {
		ax = aw
		goto o
	}
	e = 2203318222848
	goto c
ay:
	au = int32(*(*int8)(unsafe.Add(a, uint32(o+bb))))
	switch Y + -240 {
	case 0:
		goto az
	default:
	case 4:
		goto aA
	}
	if 2 < uint32((Z+15)&255) {
		e = r
		goto c
	}
	if au < -64 {
		goto p
	}
	e = r
	goto c
aB:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(o+ba))))
	switch Y + -224 {
	case 0:
		goto aC
	default:
	case 13:
		goto aD
	}
	if uint32((Z+31)&255) < 12 {
		goto aE
	}
	if Z&-2 != -18 {
		e = r
		goto c
	}
	if ab < -64 {
		goto j
	}
	e = r
	goto c
aF:
	co = int32(*(*int8)(unsafe.Add(a, uint32(o+at))))
	if -65 < co {
		e = r
		goto c
	}
	ax = at
	goto o
ax:
	bb = h + 1
	if uint32(bb) < uint32(v) {
		goto ay
	}
	e = 0
	goto c
aw:
	ba = h + 1
	if uint32(ba) < uint32(v) {
		goto aB
	}
	e = 0
	goto c
av:
	at = h + 1
	if uint32(at) < uint32(v) {
		goto aF
	}
	e = 0
	goto c
aD:
	if -97 < ab {
		e = r
		goto c
	}
	goto j
aC:
	if ab&-32 == -96 {
		goto j
	}
	e = r
	goto c
aE:
	if ab < -64 {
		goto j
	}
	e = r
	goto c
p:
	bc = h + 2
	if uint32(bc) < uint32(v) {
		goto aG
	}
	e = 0
	goto c
aA:
	if -113 < au {
		e = r
		goto c
	}
	goto p
az:
	if uint32((au+112)&255) < 48 {
		goto p
	}
	e = r
	goto c
aG:
	cp = int32(*(*int8)(unsafe.Add(a, uint32(o+bc))))
	if !(cp <= -65) {
		e = 2203318222848
		goto c
	}
	av = h + 3
	if uint32(v) <= uint32(av) {
		e = 0
		goto c
	}
	cq = int32(*(*int8)(unsafe.Add(a, uint32(o+av))))
	if cq < -64 {
		ax = av
		goto o
	}
	e = 3302829850624
	goto c
}
func Fn8857(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aw, b, w, G, ax, ay, az, H, aA, aB, e, I, J, aC, aD, aE int32
	var aF, K, aG, g, L, d, aH, aI, N, q, aJ, aK, aL, aM, h, O int32
	var P, aN, aO, aP, aQ, r, Q, aR, R, c, aS, x, S, y, T, i int32
	var s, U, V, W, t, f, aT, u, aU, j, v, aV, aW, aX, k, X int32
	var Y, Z, aa int32
	var aY, aZ, a0, a1, a2, a3, ab, ac, ad, ae, l, z, A, n, af, B int64
	var ag, ah, ai, aj, ak, C, a4, al, a5, a6, o, D, E, p, am, F int64
	var an, ao, ap, aq, a7, ar, a8, a9, ba, bb, bc, bd, be, bf, as, bg int64
	var bh, bi, bj int64
	var at, au, bk, av float64
	_ = ax
	aw = m.G0
	b = aw - 144
	m.G0 = b
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if 1 < uint32(w) {
		goto h
	}
	G = 0
i:
	switch G {
	default:
	case 1:
		goto j
	case 2:
		goto k
	}
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	x = w & 1
	if x != 0 {
		goto l
	}
	ac = 0 - ab
m:
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	if x != 0 {
		goto n
	}
	ae = 0 - ad
o:
	l = ac*86400 + ae
	z = 1000000
	A = 0
	n = 32
	af = int64(uint64(l) >> (uint(n) % 64))
	B = 4294967295
	ag = l & B
	ah = z * ag
	ai = int64(uint64(ah)>>(uint(n)%64)) + z*af
	aj = ai&B + A*ag
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A*l + l>>63*z + A*af + int64(uint64(ai)>>(uint(n)%64)) + int64(uint64(aj)>>(uint(n)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj<<(uint(n)%64) | ah&B
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if x != 0 {
		goto p
	}
	C = 0 - ak
q:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	al = *(*int64)(unsafe.Add(a, uint32(b)))
	if a4 != al>>63 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_div(base.F64_convert_i64_s(al+C), float64(1000))
a:
	m.G0 = b + 144
	return
b:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
d:
	if d != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	t = b + 104
	a8 = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	goto a
t:
	Fn8570(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	i = b + 104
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
j:
	S = b + 16
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = int64(*(*int32)(unsafe.Add(a, uint32(y)+12)))
	a6 = int64(*(*int32)(unsafe.Add(a, uint32(y)+16)))
	o = a5*86400 + a6
	D = 1000000
	E = 0
	p = 32
	am = int64(uint64(o) >> (uint(p) % 64))
	F = 4294967295
	an = o & F
	ao = D * an
	ap = int64(uint64(ao)>>(uint(p)%64)) + D*am
	aq = ap&F + E*an
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = E*o + o>>63*D + E*am + int64(uint64(ap)>>(uint(p)%64)) + int64(uint64(aq)>>(uint(p)%64))
	*(*int64)(unsafe.Add(a, uint32(S))) = aq<<(uint(p)%64) | ao&F
	T = *(*int32)(unsafe.Add(a, uint32(y)+20))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if a7 != ar>>63 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_div(base.F64_convert_i64_s(ar+base.I64_extend_i32_s(T)), float64(1000))
	goto a
k:
	ax = 0
	aY = *(*int64)(unsafe.Add(a, _consts[216]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	ay = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 143
	if ay == 2 {
		K = 20505900
		goto x
	}
	az = 20505896
	H = b + 84
	aA = 0
	aB = m.G0
	e = aB - 32
	m.G0 = e
	I = *(*int32)(unsafe.Add(a, _consts[218]))
	*(*int32)(unsafe.Add(a, _consts[218])) = aA
	J = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	aC = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aC
	aZ = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aZ
	aD = *(*int32)(unsafe.Add(a, _consts[217]))
	if aD != 2 {
		goto y
	}
	Fn4273(m, J)
	a = m.M
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[218])) = I
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[219])))
	if aF == aE {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = e + 32
	K = 20505900
x:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	d = Fn873(m, g, b+84, -2147483647, 0)
	a = m.M
	if d != 0 {
		goto b
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	N = aI + 88
	q = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aH
	if q == 0 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aK = *(*int32)(unsafe.Add(a, _consts[220]))
	if aK == 2 {
		goto A
	}
	aL = 0
	aM = m.G0
	h = aM - 16
	m.G0 = h
	O = *(*int32)(unsafe.Add(a, _consts[218]))
	*(*int32)(unsafe.Add(a, _consts[218])) = aL
	P = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b + 143
	aN = *(*int32)(unsafe.Add(a, _consts[220]))
	if aN != 2 {
		goto B
	}
	Fn4273(m, P)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, _consts[218])) = O
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[219])))
	if aP == aO {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = h + 16
A:
	aQ = *(*int32)(unsafe.Add(a, _consts[221]))
	if aJ == aQ {
		goto t
	}
	r = b + 104
	Q = 0
	aR = m.G0
	R = 48
	c = aR - R
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(Q)
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aS)
	Fn11411(m, c+36, c+47)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = a3
	m.G0 = c + R
	goto b
h:
	G = w + -1
	goto i
y:
	Fn8670(m, az, e+8)
	a = m.M
	goto e
B:
	Fn11406(m, h+4)
	a = m.M
	goto f
l:
	ac = ab
	goto m
n:
	ae = ad
	goto o
p:
	C = ak
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(base.F64_div(base.F64_convert_i64_s(C), float64(1000)), base.F64_convert_i64_s(l))
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	at = float64(1000)
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(base.F64_div(base.F64_convert_i32_s(T), at), base.F64_mul(base.F64_convert_i64_s(o), at))
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(s))) = 19765396
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(U)
	goto b
s:
	f = b + 40
	aT = m.G0
	u = aT - 48
	m.G0 = u
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aU == 20182860 {
		goto C
	}
	j = *(*int32)(unsafe.Add(a, _consts[198]))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[198])) = j + 1
	if j == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[198])) = j
	if j != 0 {
		goto c
	}
	Fn2144(m, 20182860)
	a = m.M
c:
	au = Fn1341(m, d)
	a = m.M
	if base.F64_eq(au, float64(-1)) != 0 {
		goto D
	}
E:
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = au
F:
	as = 0
G:
	*(*int64)(unsafe.Add(a, uint32(f))) = as
	m.G0 = u + 48
	av = *(*float64)(unsafe.Add(a, uint32(b)+48))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if bg != 1 {
		goto H
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bj
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = av
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
D:
	v = Fn4125(m)
	a = m.M
	if v == 0 {
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = *(*int32)(unsafe.Add(a, _consts[220]))
	if aW == 2 {
		goto I
	}
	Fn8564(m, u+47)
	a = m.M
I:
	aX = *(*int32)(unsafe.Add(a, _consts[221]))
	if aV != aX {
		goto J
	}
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bk = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = bk
	goto F
J:
	k = u + 8
	Fn8565(m, k, v)
	a = m.M
	bc = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bf
	as = 1
	goto G
H:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto g
	}
	Fn2144(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_div(av, float64(1000))
	goto a
}
func Fn9305(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aC, b, q, aD, r, h, af, k, aE, aF, s, aG, aH, aI, t, aJ int32
	var aK, aL, ag, i, ah, l, aM, aN, u, aO, aP, d, v, ai, aQ, aR int32
	var w, x, aS, y, aj, aT, aU, z, A, aV, B, ak, aW, C, aX, aY int32
	var aZ, a0, D, al, n, a1, e, E, am, a2, a3, F, G, a4, H, an int32
	var a5, a6, I, J, a7, K, ao, a8, L, a9, ba, bb, bc, ap, aq, bd int32
	var ar, j, as, o, be, bf, N, bg, bh, f, O, at, bi, bj, P, Q int32
	var bk, R, au, bl, bm, S, T, bn, U, av, bo, V, bp, bq, br, bs int32
	var W, aw, p, bt, g, X, ax, bu, bv, Y, Z, bw, aa, ay, bx, by int32
	var ab, ac, bz, ad, az, bA, ae, bB, bC, bD, bE, aA, aB, bF, c int32
	var bG, bH, bI int64
	aC = m.G0
	b = aC - 48
	m.G0 = b
	q = l0 + 4
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch aD {
	default:
	case 1:
		goto g
	case 2:
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	r = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aE = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, h, 20102510, r)
	a = m.M
	if aE != 0 {
		c = r
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aF&128 != 0 {
		goto i
	}
	s = 1
	aG = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, h, 19630311, s)
	a = m.M
	if aG != 0 {
		c = s
		goto a
	}
	aH = Fn9306(m, b+12, l1)
	a = m.M
	if aH == 0 {
		goto b
	}
	c = s
a:
	m.G0 = b + 48
	return c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	ar = 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(as)+12))
	be = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, j, 19619326, 3)
	a = m.M
	if be != 0 {
		c = ar
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bf&128 != 0 {
		goto j
	}
	N = 1
	bg = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, j, 19630311, N)
	a = m.M
	if bg != 0 {
		c = N
		goto a
	}
	bh = m.G0
	f = bh - 16
	m.G0 = f
	O = *(*int32)(unsafe.Add(a, uint32(b+12)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if at&33554432 != 0 {
		goto k
	}
	if at&67108864 != 0 {
		goto l
	}
	bi = Fn8900(m, O, l1)
	a = m.M
	V = bi
c:
	m.G0 = f + 16
	if V != 0 {
		c = N
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	aA = bp
	aB = br
m:
	bF = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, aA, 19775928, 1)
	a = m.M
	c = bF
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	ag = 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aM = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, i, 19619323, 3)
	a = m.M
	if aM != 0 {
		c = ag
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aN&128 != 0 {
		goto n
	}
	u = 1
	aO = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, i, 19630311, u)
	a = m.M
	if aO != 0 {
		c = u
		goto a
	}
	aP = m.G0
	d = aP - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ai&33554432 != 0 {
		goto o
	}
	if ai&67108864 != 0 {
		goto p
	}
	aQ = Fn8900(m, v, l1)
	a = m.M
	C = aQ
d:
	m.G0 = d + 16
	if C != 0 {
		c = u
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ap = aX
	aq = aZ
q:
	bd = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, ap, 19775928, 1)
	a = m.M
	c = bd
	goto a
b:
	aL = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, h, 19775928, 1)
	a = m.M
	c = aL
	goto a
i:
	aI = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, h, 19630312, 2)
	a = m.M
	if aI != 0 {
		c = r
		goto a
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	aJ = Fn9306(m, b+12, b+32)
	a = m.M
	if aJ != 0 {
		c = t
		goto a
	}
	aK = Fn9216(m, b+16, 19630309, 2)
	a = m.M
	if aK != 0 {
		c = t
		goto a
	}
	goto b
n:
	a0 = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, i, 19630312, 2)
	a = m.M
	if a0 != 0 {
		c = ag
		goto a
	}
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	al = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + al
	n = b + 32
	a1 = m.G0
	e = a1 - al
	m.G0 = e
	E = *(*int32)(unsafe.Add(a, uint32(b+12)))
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if am&33554432 != 0 {
		goto r
	}
	if am&67108864 != 0 {
		goto s
	}
	a2 = Fn8900(m, E, n)
	a = m.M
	L = a2
e:
	m.G0 = e + 16
	if L != 0 {
		c = D
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, a9, 19630309, 2)
	a = m.M
	if bc != 0 {
		c = D
		goto a
	}
	ap = i
	aq = l
	goto q
p:
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	z = 9
	A = aU
t:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(A&15)+uint32(_consts[222]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+z+-2))) = uint8(aV)
	B = z + -1
	ak = int32(uint32(A) >> 4)
	if ak != 0 {
		z = B
		A = ak
		goto t
	}
	aW = Fn9165(m, l1, 1, 20106596, 2, d+8+B+-1, 9-B)
	a = m.M
	C = aW
	goto d
o:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	w = 9
	x = aR
u:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(x&15)+uint32(_consts[223]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+w+-2))) = uint8(aS)
	y = w + -1
	aj = int32(uint32(x) >> 4)
	if aj != 0 {
		w = y
		x = aj
		goto u
	}
	aT = Fn9165(m, l1, 1, 20106596, 2, d+8+y+-1, 9-y)
	a = m.M
	C = aT
	goto d
s:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	I = 9
	J = a6
v:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(J&15)+uint32(_consts[222]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+I+-2))) = uint8(a7)
	K = I + -1
	ao = int32(uint32(J) >> 4)
	if ao != 0 {
		I = K
		J = ao
		goto v
	}
	a8 = Fn9165(m, n, 1, 20106596, 2, e+8+K+-1, 9-K)
	a = m.M
	L = a8
	goto e
r:
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	F = 9
	G = a3
w:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(G&15)+uint32(_consts[223]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+F+-2))) = uint8(a4)
	H = F + -1
	an = int32(uint32(G) >> 4)
	if an != 0 {
		F = H
		G = an
		goto w
	}
	a5 = Fn9165(m, n, 1, 20106596, 2, e+8+H+-1, 9-H)
	a = m.M
	L = a5
	goto e
j:
	bs = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, j, 19630312, 2)
	a = m.M
	if bs != 0 {
		c = ar
		goto a
	}
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	aw = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + aw
	p = b + 32
	bt = m.G0
	g = bt - aw
	m.G0 = g
	X = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ax = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ax&33554432 != 0 {
		goto x
	}
	if ax&67108864 != 0 {
		goto y
	}
	bu = Fn8900(m, X, p)
	a = m.M
	ae = bu
f:
	m.G0 = g + 16
	if ae != 0 {
		c = W
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	bE = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, bB, 19630309, 2)
	a = m.M
	if bE != 0 {
		c = W
		goto a
	}
	aA = j
	aB = o
	goto m
l:
	bm = *(*int32)(unsafe.Add(a, uint32(O)))
	S = 9
	T = bm
z:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(T&15)+uint32(_consts[222]))))
	*(*uint8)(unsafe.Add(a, uint32(f+8+S+-2))) = uint8(bn)
	U = S + -1
	av = int32(uint32(T) >> 4)
	if av != 0 {
		S = U
		T = av
		goto z
	}
	bo = Fn9165(m, l1, 1, 20106596, 2, f+8+U+-1, 9-U)
	a = m.M
	V = bo
	goto c
k:
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	P = 9
	Q = bj
A:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(Q&15)+uint32(_consts[223]))))
	*(*uint8)(unsafe.Add(a, uint32(f+8+P+-2))) = uint8(bk)
	R = P + -1
	au = int32(uint32(Q) >> 4)
	if au != 0 {
		P = R
		Q = au
		goto A
	}
	bl = Fn9165(m, l1, 1, 20106596, 2, f+8+R+-1, 9-R)
	a = m.M
	V = bl
	goto c
y:
	by = *(*int32)(unsafe.Add(a, uint32(X)))
	ab = 9
	ac = by
B:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ac&15)+uint32(_consts[222]))))
	*(*uint8)(unsafe.Add(a, uint32(g+8+ab+-2))) = uint8(bz)
	ad = ab + -1
	az = int32(uint32(ac) >> 4)
	if az != 0 {
		ab = ad
		ac = az
		goto B
	}
	bA = Fn9165(m, p, 1, 20106596, 2, g+8+ad+-1, 9-ad)
	a = m.M
	ae = bA
	goto f
x:
	bv = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = 9
	Z = bv
C:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(Z&15)+uint32(_consts[223]))))
	*(*uint8)(unsafe.Add(a, uint32(g+8+Y+-2))) = uint8(bw)
	aa = Y + -1
	ay = int32(uint32(Z) >> 4)
	if ay != 0 {
		Y = aa
		Z = ay
		goto C
	}
	bx = Fn9165(m, p, 1, 20106596, 2, g+8+aa+-1, 9-aa)
	a = m.M
	ae = bx
	goto f
}
func Fn9903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, g, d, i, B, C, D, j, E, k, F, G, H, I, l int32
	var n, o, J, K, L, N, O, p, q, P, e, r, c, s, t, Q int32
	var R, u, v, S, T, U, V, W, w, x, X, Y, Z, aa, ab, f int32
	var y, h, ac, ad, ae, af, z int32
	var ag, ah, ai, aj int64
	A = m.G0
	b = A - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	j = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 20106744, i)
	a = m.M
	if g != 0 {
		if j != 0 {
			e = i
		} else {
			E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if E&128 == 0 {
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + 68
				p = 9
				q = 4
				P = Fn9276(m, l1, 19614456, p, 20110390, q, d+56, 4717, 19775827, q, d+72, 4858, 19610582, 22, d, 4859, 19610604, p, b+28, 4839)
				a = m.M
				e = P
			} else {
				k = 1
				F = *(*int32)(unsafe.Add(a, uint32(l1)))
				G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				H = *(*int32)(unsafe.Add(a, uint32(G)+12))
				I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 19775650, k)
				a = m.M
				if I != 0 {
					e = k
				} else {
					ag = *(*int64)(unsafe.Add(a, uint32(l1)))
					l = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(l)
					*(*int64)(unsafe.Add(a, uint32(b)+12)) = ag
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
					ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+36)) = ah
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
					*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
					*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + 68
					n = 9
					o = 4
					J = Fn9276(m, b+28, 19614456, n, 20110390, o, d+56, 4717, 19775827, o, d+72, 4858, 19610582, 22, d, 4859, 19610604, n, b+44, 4839)
					a = m.M
					if J != 0 {
						e = l
					} else {
						K = *(*int32)(unsafe.Add(a, uint32(b)+28))
						L = *(*int32)(unsafe.Add(a, uint32(b)+32))
						N = *(*int32)(unsafe.Add(a, uint32(L)+12))
						O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, 19630309, 2)
						a = m.M
						e = O
					}
				}
			}
		}
		if g == 1 {
			h = e
		} else {
			r = 76
			c = d + r
			s = g*r + -76
			t = e
			for {
				if t&1 == 0 {
					Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if Q&128 == 0 {
						T = *(*int32)(unsafe.Add(a, uint32(l1)))
						U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						V = *(*int32)(unsafe.Add(a, uint32(U)+12))
						W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 19774836, 2)
						a = m.M
						if W != 0 {
							f = 1
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + 68
							w = 9
							x = 4
							X = Fn9276(m, l1, 19614456, w, 20110390, x, c+56, 4717, 19775827, x, c+72, 4858, 19610582, 22, c, 4859, 19610604, w, b+28, 4839)
							a = m.M
							f = X
						}
					} else {
						ai = *(*int64)(unsafe.Add(a, uint32(l1)))
						R = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(R)
						*(*int64)(unsafe.Add(a, uint32(b)+12)) = ai
						*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
						aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+36)) = aj
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
						*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
						*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + 68
						u = 9
						v = 4
						S = Fn9276(m, b+28, 19614456, u, 20110390, v, c+56, 4717, 19775827, v, c+72, 4858, 19610582, 22, c, 4859, 19610604, u, b+44, 4839)
						a = m.M
						if S == 0 {
							Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
							Z = *(*int32)(unsafe.Add(a, uint32(b)+32))
							aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
							ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, 19630309, 2)
							a = m.M
							f = ab
						} else {
							f = 1
						}
					}
				} else {
					f = 1
				}
				y = s + -76
				if y != 0 {
					c = c + 76
					s = y
					t = f
					continue
				}
				break
				break
			}
			h = f
		}
	} else {
		h = j
	}
	if h != 0 {
		z = 1
	} else {
		ac = *(*int32)(unsafe.Add(a, uint32(l1)))
		ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
		af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, 20106745, 1)
		a = m.M
		z = af
	}
	m.G0 = b + 48
	return z
}
func Fn9986(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, g, d, i, t, u, v, j, w, k, x, y, z, A, l int32
	var B, C, D, E, F, G, e, n, c, o, p, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, f, q, h, U, V, W, X, r int32
	var Y, Z, aa, ab int64
	s = m.G0
	b = s - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 20106744, i)
	a = m.M
	if g != 0 {
		if j != 0 {
			e = i
		} else {
			w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if w&128 == 0 {
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + 72
				G = Fn9276(m, l1, 19613002, 5, 20110390, 4, d+56, 4717, 19610582, 22, d, 4859, 19610604, 9, d+68, 4766, 19601155, 6, b+28, 4688)
				a = m.M
				e = G
			} else {
				k = 1
				x = *(*int32)(unsafe.Add(a, uint32(l1)))
				y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19775650, k)
				a = m.M
				if A != 0 {
					e = k
				} else {
					Y = *(*int64)(unsafe.Add(a, uint32(l1)))
					l = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(l)
					*(*int64)(unsafe.Add(a, uint32(b)+12)) = Y
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
					Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+36)) = Z
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
					*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
					*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + 72
					B = Fn9276(m, b+28, 19613002, 5, 20110390, 4, d+56, 4717, 19610582, 22, d, 4859, 19610604, 9, d+68, 4766, 19601155, 6, b+44, 4688)
					a = m.M
					if B != 0 {
						e = l
					} else {
						C = *(*int32)(unsafe.Add(a, uint32(b)+28))
						D = *(*int32)(unsafe.Add(a, uint32(b)+32))
						E = *(*int32)(unsafe.Add(a, uint32(D)+12))
						F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 19630309, 2)
						a = m.M
						e = F
					}
				}
			}
		}
		if g == 1 {
			h = e
		} else {
			n = 76
			c = d + n
			o = g*n + -76
			p = e
			for {
				if p&1 == 0 {
					H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if H&128 == 0 {
						K = *(*int32)(unsafe.Add(a, uint32(l1)))
						L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						N = *(*int32)(unsafe.Add(a, uint32(L)+12))
						O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, 19774836, 2)
						a = m.M
						if O != 0 {
							f = 1
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + 72
							P = Fn9276(m, l1, 19613002, 5, 20110390, 4, c+56, 4717, 19610582, 22, c, 4859, 19610604, 9, c+68, 4766, 19601155, 6, b+28, 4688)
							a = m.M
							f = P
						}
					} else {
						aa = *(*int64)(unsafe.Add(a, uint32(l1)))
						I = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(I)
						*(*int64)(unsafe.Add(a, uint32(b)+12)) = aa
						*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
						ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+36)) = ab
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
						*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
						*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + 72
						J = Fn9276(m, b+28, 19613002, 5, 20110390, 4, c+56, 4717, 19610582, 22, c, 4859, 19610604, 9, c+68, 4766, 19601155, 6, b+44, 4688)
						a = m.M
						if J == 0 {
							Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
							R = *(*int32)(unsafe.Add(a, uint32(b)+32))
							S = *(*int32)(unsafe.Add(a, uint32(R)+12))
							T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, 19630309, 2)
							a = m.M
							f = T
						} else {
							f = 1
						}
					}
				} else {
					f = 1
				}
				q = o + -76
				if q != 0 {
					c = c + 76
					o = q
					p = f
					continue
				}
				break
				break
			}
			h = f
		}
	} else {
		h = j
	}
	if h != 0 {
		r = 1
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(l1)))
		V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		W = *(*int32)(unsafe.Add(a, uint32(V)+12))
		X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, 20106745, 1)
		a = m.M
		r = X
	}
	m.G0 = b + 48
	return r
}
func Fn9995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, g, d, i, t, u, v, j, w, k, x, y, z, A, l int32
	var B, C, D, E, F, G, e, n, c, o, p, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, f, q, h, U, V, W, X, r int32
	var Y, Z, aa, ab int64
	s = m.G0
	b = s - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 20106744, i)
	a = m.M
	if g != 0 {
		if j != 0 {
			e = i
		} else {
			w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if w&128 == 0 {
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + 68
				G = Fn9276(m, l1, 19610568, 14, 20110390, 4, d+56, 4717, 19610582, 22, d, 4859, 19601053, 8, d+72, 4693, 19610604, 9, b+28, 4839)
				a = m.M
				e = G
			} else {
				k = 1
				x = *(*int32)(unsafe.Add(a, uint32(l1)))
				y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19775650, k)
				a = m.M
				if A != 0 {
					e = k
				} else {
					Y = *(*int64)(unsafe.Add(a, uint32(l1)))
					l = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(l)
					*(*int64)(unsafe.Add(a, uint32(b)+12)) = Y
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
					Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+36)) = Z
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
					*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
					*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + 68
					B = Fn9276(m, b+28, 19610568, 14, 20110390, 4, d+56, 4717, 19610582, 22, d, 4859, 19601053, 8, d+72, 4693, 19610604, 9, b+44, 4839)
					a = m.M
					if B != 0 {
						e = l
					} else {
						C = *(*int32)(unsafe.Add(a, uint32(b)+28))
						D = *(*int32)(unsafe.Add(a, uint32(b)+32))
						E = *(*int32)(unsafe.Add(a, uint32(D)+12))
						F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 19630309, 2)
						a = m.M
						e = F
					}
				}
			}
		}
		if g == 1 {
			h = e
		} else {
			n = 76
			c = d + n
			o = g*n + -76
			p = e
			for {
				if p&1 == 0 {
					H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if H&128 == 0 {
						K = *(*int32)(unsafe.Add(a, uint32(l1)))
						L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						N = *(*int32)(unsafe.Add(a, uint32(L)+12))
						O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, 19774836, 2)
						a = m.M
						if O != 0 {
							f = 1
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + 68
							P = Fn9276(m, l1, 19610568, 14, 20110390, 4, c+56, 4717, 19610582, 22, c, 4859, 19601053, 8, c+72, 4693, 19610604, 9, b+28, 4839)
							a = m.M
							f = P
						}
					} else {
						aa = *(*int64)(unsafe.Add(a, uint32(l1)))
						I = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(I)
						*(*int64)(unsafe.Add(a, uint32(b)+12)) = aa
						*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
						ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+36)) = ab
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
						*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
						*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + 68
						J = Fn9276(m, b+28, 19610568, 14, 20110390, 4, c+56, 4717, 19610582, 22, c, 4859, 19601053, 8, c+72, 4693, 19610604, 9, b+44, 4839)
						a = m.M
						if J == 0 {
							Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
							R = *(*int32)(unsafe.Add(a, uint32(b)+32))
							S = *(*int32)(unsafe.Add(a, uint32(R)+12))
							T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, 19630309, 2)
							a = m.M
							f = T
						} else {
							f = 1
						}
					}
				} else {
					f = 1
				}
				q = o + -76
				if q != 0 {
					c = c + 76
					o = q
					p = f
					continue
				}
				break
				break
			}
			h = f
		}
	} else {
		h = j
	}
	if h != 0 {
		r = 1
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(l1)))
		V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		W = *(*int32)(unsafe.Add(a, uint32(V)+12))
		X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, 20106745, 1)
		a = m.M
		r = X
	}
	m.G0 = b + 48
	return r
}
func Fn10261(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a1, b, J, W, a2, w, x, a3, a4, q, a5, X, y, K, Y, Z int32
	var L, z, N, p, a6, a7, a8, A, O, a9, ba, B, bb, aa, r, P int32
	var bc, Q, R, bd, be, ab, bf, bg, bh, s, t, bi, C, D, bj, bk int32
	var ac, h, ad, ae, af, ag, ah, S, ai, bl, aj, bm, E, ak, al, am int32
	var bn, F, an, bo, l, ao, bp, bq, br, ap, i, aq, bs, d, ar, T int32
	var as, at, au, bt, bu, bv, av, aw, ax, bw, bx, ay, u, e, by, c int32
	var bz, bA, n, bB, az, aA, bC, G, bD, H, bE, bF, bG, I, aB, aC int32
	var aD, aE, bH, aF, bI, f, aG, j, aH, bJ, v, aI, bK, bL, aJ, bM int32
	var bN, aK, aL, aM, k, aN, bO, g, aO, U, aP, aQ, aR, bP, bQ, bR int32
	var aS, aT, aU, bS, bT, aV int32
	var o, aW, aX, V, aY, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var b5, aZ, b6, b7, b8, b9, a0, ca, cb, cc, cd int64
	var ce float64
	_ = a5
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J < 0 {
		goto n
	}
	W = 3
o:
	switch W {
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
	am = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741824 <= am {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = am + 1
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20198636
a:
	m.G0 = b + 80
	return
x:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cd
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aM + -1
	if aM != aL {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+48)))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aN == 0 {
		goto y
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = bO + 4
	aO = aN
z:
	U = *(*int32)(unsafe.Add(a, uint32(g+-4)))
	if U < 0 {
		goto A
	}
	aP = 3
B:
	switch aP {
	case 0, 1, 2, 4:
		goto b
	case 3:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	default:
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR + -1
	if aR != 1 {
		goto b
	}
	Fn9646(m, g)
	a = m.M
b:
	aU = aO + -1
	if aU != 0 {
		g = g + 16
		aO = aU
		goto z
	}
y:
	bS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bS == 0 {
		goto F
	}
	bT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn12725(m, bT)
	a = m.M
F:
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
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aG + -1
	if aG != 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aH == 0 {
		goto G
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	v = bJ
	aI = aH
H:
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	if bK < 1 {
		goto I
	}
	bL = *(*int32)(unsafe.Add(a, uint32(v+4)))
	Fn12725(m, bL)
	a = m.M
I:
	Fn11349(m, v+16)
	a = m.M
	aJ = aI + -1
	if aJ != 0 {
		v = v + 32
		aI = aJ
		goto H
	}
G:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bM == 0 {
		goto J
	}
	bN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn12725(m, bN)
	a = m.M
J:
	if j == -1 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aK + -1
	if aK != 1 {
		goto i
	}
	Fn12725(m, j)
	a = m.M
i:
	goto a
K:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	u = al
P:
	e = b + 8
	by = m.G0
	c = by - 96
	m.G0 = c
	bz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	n = Fn3049(m, bz, bA)
	a = m.M
	if n == 0 {
		goto Q
	}
	Fn10563(m, c+8, u+16)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bB != 1 {
		goto R
	}
	bY = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b1
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA == 0 {
		goto j
	}
d:
	m.G0 = c + 96
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bH != 0 {
		goto S
	}
	aF = u + 32
	if aF == al+ak<<5 {
		goto h
	}
	u = aF
	goto P
u:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	ao = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+16))
	Fn11358(m, b+8, ao, ao+bp<<4, 19760860)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bq != 0 {
		goto x
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = br
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ap + -1
	if ap != 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+48)))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aq == 0 {
		goto T
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = bs + 4
	ar = aq
U:
	T = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	if T < 0 {
		goto V
	}
	as = 3
W:
	switch as {
	case 0, 1, 2, 4:
		goto c
	case 3:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	default:
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = au + -1
	if au != 1 {
		goto c
	}
	Fn9646(m, d)
	a = m.M
c:
	ax = ar + -1
	if ax != 0 {
		d = d + 16
		ar = ax
		goto U
	}
T:
	bw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bw == 0 {
		goto aa
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn12725(m, bx)
	a = m.M
aa:
	if i == -1 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ay + -1
	if ay != 1 {
		goto k
	}
	Fn12725(m, i)
	a = m.M
k:
	goto a
ab:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bo
	goto a
p:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bn != 0 {
		goto ac
	}
	F = 20150632
ad:
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741824 <= an {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = an + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	goto a
v:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	bi = 0
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[25])))
	if D == bi {
		goto af
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[25]))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[26]))) = bk + -1
	Fn2197(m, D)
	a = m.M
	h = D
ag:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+3836)))
	ag = af + 4
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	S = h + -8
	*(*int32)(unsafe.Add(a, uint32(ah))) = S
	ai = h + -4
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah | bl&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = ad
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = ad
	aj = ae + 3824
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bm + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = af
	*(*int32)(unsafe.Add(a, uint32(ag))) = S
	E = h
ah:
	if E == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	ak = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if ak == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)+12))
	goto O
t:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if -1 < R {
		goto ai
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn4116(m, be, 16907809)
	a = m.M
	s = bd
f:
	if s == 0 {
		goto L
	}
	if !(4294967293 < uint32(bc+-1)) {
		Fn12726(m, Q)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	goto a
s:
	ce = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	a8 = 0
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[196])))
	if O == a8 {
		goto aj
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[196]))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[197]))) = ba + -1
	r = O
l:
	Fn2197(m, r)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(r+8))) = ce
	P = r
ak:
	if P == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	goto a
r:
	Fn8835(m, b+8, l1)
	a = m.M
	if J != 0 {
		a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		Fn12726(m, a6)
		a = m.M
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a7 == 0 {
		goto ab
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
q:
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1029 < uint64(o+5) {
		goto al
	}
	p = base.I32_wrap_i64(o)<<4 + 20252432
e:
	if p == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto a
n:
	W = J ^ -2147483648
	goto o
al:
	if 2147483646 < uint64(o+1073741823) {
		goto am
	}
	a2 = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[13])))
	if x == a2 {
		goto an
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[13]))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15]))) = a4 + -1
	Fn2197(m, x)
	a = m.M
	y = x
ao:
	K = base.I32_wrap_i64(o)
	Y = K >> 31
	*(*int32)(unsafe.Add(a, uint32(y+12))) = K ^ Y - Y
	Z = 8
	*(*int32)(unsafe.Add(a, uint32(y+Z))) = int32(uint32(K)>>30)&2 | Z
	p = y
	goto e
am:
	aW = o >> 63
	aX = o ^ aW - aW
	if uint64(aX) < 1152921504606846976 {
		goto ap
	}
	L = 3
aq:
	z = Fn1646(m, L)
	a = m.M
	if z != 0 {
		goto ar
	}
	p = 0
	goto e
an:
	q = Fn2372(m, 16)
	a = m.M
	if q == 0 {
		a5 = Fn4137(m)
		a = m.M
		p = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 20189268
	X = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < X {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = X + 1
as:
	Fn2197(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+8))) = 1
	y = q
	goto ao
ar:
	*(*int32)(unsafe.Add(a, uint32(z+8))) = L<<3 | base.I32_wrap_i64(int64(uint64(o)>>62))&2
	N = z + 12
	V = aX
at:
	*(*int32)(unsafe.Add(a, uint32(N))) = base.I32_wrap_i64(V) & 1073741823
	aY = int64(uint64(V) >> 30)
	if aY != 0 {
		N = N + 4
		V = aY
		goto at
	}
	p = z
	goto e
ap:
	L = 2
	goto aq
aj:
	B = Fn2372(m, 16)
	a = m.M
	if B == 0 {
		bb = Fn4137(m)
		a = m.M
		P = bb
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 20182860
	aa = *(*int32)(unsafe.Add(a, _consts[198]))
	if 1073741823 < aa {
		r = B
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[198])) = aa + 1
	r = B
	goto l
ai:
	if Q != 0 {
		ab = 0
		bf = Fn3050(m, Q, R, 1, ab, ab)
		a = m.M
		s = bf
		goto f
	}
	if R == 0 {
		s = 20275416
		goto f
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn4116(m, bh, 16907861)
	a = m.M
	s = bg
	goto f
af:
	ac = Fn4220(m, 20190240)
	a = m.M
	if ac != 0 {
		h = ac
		goto ag
	}
	Fn1777(m, 20193444)
	a = m.M
	E = 0
	goto ah
ac:
	F = 20150616
	goto ad
Z:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + -1
	if aw != 1 {
		goto c
	}
	Fn9647(m, d)
	a = m.M
	goto c
Y:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if bu < 1 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Fn12725(m, bv)
	a = m.M
	goto c
X:
	if T == 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn12725(m, bt)
	a = m.M
	goto c
V:
	as = T ^ -2147483648
	goto W
S:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	bI = m.G0
	f = bI - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(f))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19759560
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 48
	a0 = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(a0)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(a0)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+16, 19760876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn8570(m, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2144(m, n)
	a = m.M
	goto d
R:
	bC = *(*int32)(unsafe.Add(a, uint32(b+4)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bD = Fn1807(m, bC, n, G)
	a = m.M
	if -1 < bD {
		aZ = 0
		goto av
	}
	H = Fn4125(m)
	a = m.M
	if H == 0 {
		goto aw
	}
	bE = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bF = *(*int32)(unsafe.Add(a, _consts[220]))
	if bF == 2 {
		goto ax
	}
	Fn8564(m, c+95)
	a = m.M
ax:
	bG = *(*int32)(unsafe.Add(a, _consts[221]))
	if bE == bG {
		goto au
	}
	Fn8565(m, c+56, H)
	a = m.M
ay:
	I = c + 56
	b2 = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b5
	aZ = 1
av:
	*(*int64)(unsafe.Add(a, uint32(e))) = aZ
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aB {
		goto m
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aC
	if aC != 0 {
		goto m
	}
	Fn2144(m, G)
	a = m.M
m:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto d
	}
	goto j
aw:
	Fn8566(m, c+56)
	a = m.M
	goto ay
E:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT + -1
	if aT != 1 {
		goto b
	}
	Fn9647(m, g)
	a = m.M
	goto b
D:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if bQ < 1 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Fn12725(m, bR)
	a = m.M
	goto b
C:
	if U == 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn12725(m, bP)
	a = m.M
	goto b
A:
	aP = U ^ -2147483648
	goto B
}
func Fn10357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, i, K, o, j, p, q, r, s, k, c, t, L, N, u int32
	var v, f, w, x, l, y, n, z, g, A, O, P, e, Q, d, B int32
	var h, R, C, S, T, U, D, E, F, G, H int32
	var V, W, X, Y, Z, aa, ab, ac, I, ad, ae, af, ag, ah, ai, aj int64
	var ak, al int64
	J = m.G0
	b = J - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if K != 8 {
		goto c
	}
	Fn10363(m, b, i+16, l2, l3)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == -1 {
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
a:
	m.G0 = b + 80
	return
c:
	Fn10267(m, b, i+8, l2, l3)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t == -1 {
		goto e
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	goto a
d:
	if j != 0 {
		k = j
		goto b
	}
	r = 20198636
	s = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < s {
		k = r
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = s + 1
	k = r
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
e:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if N&4 != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, _consts[224]))
	if 1073741823 < u {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[224])) = u + 1
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
h:
	f = Fn12723(m, 8)
	a = m.M
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 20216096
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(w)
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ae = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = al
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = S
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[218]))
	if T < U {
		goto k
	}
	Fn8601(m, c)
	a = m.M
	goto a
i:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
f:
	x = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if x != 3 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
n:
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
o:
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	ac = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[218]))
	if O < P {
		goto l
	}
	Fn8601(m, c)
	a = m.M
	goto a
m:
	H = 48
	e = b + H
	Q = m.G0
	d = Q - H
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	I = base.I64_extend_i32_u(int32(4630)) << 32
	B = 12
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = I | base.I64_extend_i32_u(d+B)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I | base.I64_extend_i32_u(d+8)
	Fn8591(m, d+36, 16778685, d+16)
	a = m.M
	h = Fn12722(m, B)
	a = m.M
	if h != 0 {
		goto q
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	goto j
q:
	R = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	ad = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(h))) = ad
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765564
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(C)
	m.G0 = d + 48
	goto r
k:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
}
func Fn10396(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var at, c, e, n, o, i, L, au, f, p, j, av, g, N, t, u int32
	var O, P, Q, v, R, aw, S, w, x, k, y, T, z, A, U, V int32
	var W, B, X, ax, Y, C, D, l, q, ay, Z, E, F, aa, ab, ac int32
	var G, ad, az, ae, H, I, aA, aB, aC, b, af, aD, aE, aF, aG, ag int32
	var J, ah, aH, K, ai, aj, aI, h, ak, r, aJ, aK, aL, s, al, aM int32
	var aN, d, am, an, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, ao, ap, aq, ar, as int64
	_ = aO
	at = m.G0
	c = at - 48
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+84))
	if o&33554432 != 0 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < i {
		f = n
		p = o
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = i + 1
	if i == 1073741823 {
		f = n
		p = o
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = i
	if i != 0 {
		f = n
		p = o
		goto c
	}
	Fn2144(m, 20187664)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(L)+84))
	f = L
	p = au
c:
	if p&67108864 != 0 {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, _consts[224]))
	if 1073741824 <= j {
		g = f
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[224])) = j + 1
	if j == 1073741823 {
		g = f
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[224])) = j
	if j != 0 {
		g = f
		goto d
	}
	Fn2144(m, 20216096)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = av
d:
	if g == 20213584 {
		goto j
	}
	N = 20213584
	t = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if t != 0 {
		goto r
	}
	u = g
s:
	if u != N {
		goto t
	}
	x = 1
k:
	if x != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, _consts[225]))
	if 1073741824 <= k {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[225])) = k + 1
	if k == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[225])) = k
	if k != 0 {
		goto e
	}
	Fn2144(m, 20213584)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y == 20214160 {
		goto l
	}
	T = 20214160
	z = *(*int32)(unsafe.Add(a, uint32(y+172)))
	if z != 0 {
		goto u
	}
	A = y
v:
	if A != T {
		goto w
	}
	D = 1
m:
	if D != 0 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741824 <= l {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = l + 1
	if l == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = l
	if l != 0 {
		goto f
	}
	Fn2144(m, 20214160)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q == 20152128 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if ay&402653184 != 0 {
		goto a
	}
	Z = 20152128
	E = *(*int32)(unsafe.Add(a, uint32(q+172)))
	if E != 0 {
		goto x
	}
	F = q
y:
	if F != Z {
		goto z
	}
	I = 1
n:
	if I != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+87)))
	if aB&32 != 0 {
		goto a
	}
	aC = m.G0
	b = aC - 96
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = Fn8824(m, af)
	a = m.M
	if aD != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19608888
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19759534
	aE = *(*int32)(unsafe.Add(a, _consts[226]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 95
	if aE != 2 {
		goto B
	}
	ag = 20539704
C:
	J = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(c))) = af
E:
	m.G0 = b + 96
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aj
	if aj != 0 {
		goto o
	}
	Fn2144(m, K)
	a = m.M
o:
	aI = m.G0
	h = aI - 48
	m.G0 = h
	ak = Fn571(m, e)
	a = m.M
	if ak == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	al = 0
G:
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	m.G0 = h + 48
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM != 0 {
		goto H
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(l0))) = 25769803775
b:
	m.G0 = c + 48
	return
a:
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto I
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
J:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	an = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	aX = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aX
	aO = 0
	ao = *(*int64)(unsafe.Add(a, _consts[227]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[228]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, _consts[229]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, _consts[230]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ar
	as = *(*int64)(unsafe.Add(a, _consts[231]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
H:
	Fn8816(m, c)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 17179869183
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 12884901887
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934591
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto b
g:
	x = w
	goto k
r:
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if Q < 1 {
		w = P
		goto g
	}
	v = t + 16
	R = Q
K:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if aw == N {
		goto L
	}
	S = R + -1
	if S == 0 {
		w = P
		goto g
	}
	v = v + 4
	R = S
	goto K
M:
	w = 0
	goto g
t:
	O = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if O != 0 {
		u = O
		goto s
	}
	goto M
L:
	x = 1
	goto k
h:
	D = C
	goto m
u:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if W < 1 {
		C = V
		goto h
	}
	B = z + 16
	X = W
N:
	ax = *(*int32)(unsafe.Add(a, uint32(B)))
	if ax == T {
		goto O
	}
	Y = X + -1
	if Y == 0 {
		C = V
		goto h
	}
	B = B + 4
	X = Y
	goto N
P:
	C = 0
	goto h
w:
	U = *(*int32)(unsafe.Add(a, uint32(A+128)))
	if U != 0 {
		A = U
		goto v
	}
	goto P
O:
	D = 1
	goto m
i:
	I = H
	goto n
x:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if ac < 1 {
		H = ab
		goto i
	}
	G = E + 16
	ad = ac
Q:
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	if az == Z {
		goto R
	}
	ae = ad + -1
	if ae == 0 {
		H = ab
		goto i
	}
	G = G + 4
	ad = ae
	goto Q
S:
	H = 0
	goto i
z:
	aa = *(*int32)(unsafe.Add(a, uint32(F+128)))
	if aa != 0 {
		F = aa
		goto y
	}
	goto S
R:
	I = 1
	goto n
T:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	Fn8600(m, 20105300, 43, b, 19575860, 19608896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	goto E
B:
	Fn8825(m, b+48, 20539700, b)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aF != 0 {
		goto T
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ag = aG
	goto C
U:
	Fn8570(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	r = Fn4125(m)
	a = m.M
	if r == 0 {
		goto V
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aK = *(*int32)(unsafe.Add(a, _consts[220]))
	if aK == 2 {
		goto W
	}
	Fn8564(m, h+47)
	a = m.M
W:
	aL = *(*int32)(unsafe.Add(a, _consts[221]))
	if aJ == aL {
		goto U
	}
	Fn8565(m, h+8, r)
	a = m.M
X:
	s = h + 8
	aT = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aW
	al = 1
	goto G
V:
	Fn8566(m, h+8)
	a = m.M
	goto X
I:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, s, G, w, H, I, t, r, x, y, u, z, J, A, K int32
	var n int32
	var L, N, O, P, Q, B, k, c, d, e, f, g, h, i, o, j int64
	var l, p, C, v, D, q, R, E int64
	F = m.G0
	b = F - 80
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s == 0 {
		goto a
	}
	Fn10190(m, b+40, l2, l3)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if G != -1 {
		goto c
	}
	Fn10596(m, b, b+48)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w == -1 {
		goto d
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = O
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
b:
	m.G0 = b + 80
	return
e:
	K = m.G0
	n = K - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	E = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = E | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = E | base.I64_extend_i32_u(n+12)
	Fn8594(m, 16778292, n+16, 19575940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto b
c:
	Fn9637(m, b+40)
	a = m.M
	goto a
d:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if I == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	k = Q ^ B
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	o = (k<<(uint(c)%64) | k&d<<(uint(e)%64) | (k&f<<(uint(g)%64) | k&h<<(uint(i)%64)) | (int64(uint64(k)>>(uint(i)%64))&h | int64(uint64(k)>>(uint(g)%64))&f | (int64(uint64(k)>>(uint(e)%64))&d | int64(uint64(k)>>(uint(c)%64))))) * -6364136223846793006
	j = o<<(uint(c)%64) | o&d<<(uint(e)%64) | (o&f<<(uint(g)%64) | o&h<<(uint(i)%64)) | (int64(uint64(o)>>(uint(i)%64))&h | int64(uint64(o)>>(uint(g)%64))&f | (int64(uint64(o)>>(uint(e)%64))&d | int64(uint64(o)>>(uint(c)%64)))) ^ k*3278503208170049880
	l = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	p = (j<<(uint(c)%64) | j&d<<(uint(e)%64) | (j&f<<(uint(g)%64) | j&h<<(uint(i)%64)) | (int64(uint64(j)>>(uint(i)%64))&h | int64(uint64(j)>>(uint(g)%64))&f | (int64(uint64(j)>>(uint(e)%64))&d | int64(uint64(j)>>(uint(c)%64))))) * (l ^ -1)
	C = base.I64_rotl(p<<(uint(c)%64)|p&d<<(uint(e)%64)|(p&f<<(uint(g)%64)|p&h<<(uint(i)%64))|(int64(uint64(p)>>(uint(i)%64))&h|int64(uint64(p)>>(uint(g)%64))&f|(int64(uint64(p)>>(uint(e)%64))&d|int64(uint64(p)>>(uint(c)%64))))^j*(l<<(uint(c)%64)|l&d<<(uint(e)%64)|(l&f<<(uint(g)%64)|l&h<<(uint(i)%64))|(int64(uint64(l)>>(uint(i)%64))&h|int64(uint64(l)>>(uint(g)%64))&f|(int64(uint64(l)>>(uint(e)%64))&d|int64(uint64(l)>>(uint(c)%64))))), j)
	r = t & base.I32_wrap_i64(C)
	x = 0
f:
	v = *(*int64)(unsafe.Add(a, uint32(s+r)))
	D = v ^ int64(uint64(C)>>25)&127*72340172838076673
	q = (D ^ -1) & (D + -72340172838076673) & -9187201950435737472
g:
	if q == 0 {
		goto h
	}
	y = s - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(q)))>>3)+r)&t<<4
	R = *(*int64)(unsafe.Add(a, uint32(y+-16)))
	if B != R {
		q = (q + -1) & q
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(y+-8)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(z) <= uint32(u) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J + u<<2
	goto b
h:
	if v&(v<<1)&-9187201950435737472 != 0 {
		goto a
	}
	A = x + 8
	r = (r + A) & t
	x = A
	goto f
}
func Fn10568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, i, K, o, j, p, q, r, s, k, c, t, L, N, u int32
	var v, f, w, x, l, y, n, z, g, A, O, P, e, Q, d, B int32
	var h, R, C, S, T, U, D, E, F, G, H int32
	var V, W, X, Y, Z, aa, ab, ac, I, ad, ae, af, ag, ah, ai, aj int64
	var ak, al int64
	J = m.G0
	b = J - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if K != 8 {
		goto c
	}
	Fn10574(m, b, i+16, l2, l3)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == -1 {
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
a:
	m.G0 = b + 80
	return
c:
	Fn10249(m, b, i+8, l2, l3)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t == -1 {
		goto e
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	goto a
d:
	if j != 0 {
		k = j
		goto b
	}
	r = 20198636
	s = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < s {
		k = r
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = s + 1
	k = r
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
e:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if N&4 != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, _consts[224]))
	if 1073741823 < u {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[224])) = u + 1
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
h:
	f = Fn12723(m, 8)
	a = m.M
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 20216096
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(w)
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ae = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = al
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = S
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[218]))
	if T < U {
		goto k
	}
	Fn8601(m, c)
	a = m.M
	goto a
i:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
f:
	x = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if x != 3 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
n:
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
o:
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	ac = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[218]))
	if O < P {
		goto l
	}
	Fn8601(m, c)
	a = m.M
	goto a
m:
	H = 48
	e = b + H
	Q = m.G0
	d = Q - H
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	I = base.I64_extend_i32_u(int32(4630)) << 32
	B = 12
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = I | base.I64_extend_i32_u(d+B)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I | base.I64_extend_i32_u(d+8)
	Fn8591(m, d+36, 16778685, d+16)
	a = m.M
	h = Fn12722(m, B)
	a = m.M
	if h != 0 {
		goto q
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	goto j
q:
	R = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	ad = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(h))) = ad
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765564
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(C)
	m.G0 = d + 48
	goto r
k:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
}
func Fn10586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, ar, b, as, s, e, at, j, au, av, L, N, g, aw, t, A int32
	var ax, ay, O, az, c, P, aA, aB, aC, Q, aD, aE, aF, aG, l, B int32
	var R, S, C, n, u, T, U, v, f, aH, k, aI, aJ, V, W, h int32
	var aK, w, D, aL, aM, X, aN, d, Y, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, x, Z, aa, aW, i, E, ab, F, ac, aX, ad, G, H, aY, aZ int32
	var a0, a1, a2, I, J, ae, a3, a4, af, ag, ah, ai, aj, a5, K, y int32
	var a6, a7, ak, al, am, an, ao, ap, aq, o, p, q, r int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	z = 0
	ar = m.G0
	b = ar - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	as = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ba
	if l2 != 0 {
		goto g
	}
	o = 0
	p = z
	q = 4
	r = -1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	bx = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bz
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 112
	return
g:
	s = b + 72
	e = b + 4
	at = m.G0
	j = at - 32
	m.G0 = j
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if au != 1 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+28))
	L = av + 1
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(N) < uint32(L) {
		goto i
	}
h:
	*(*int32)(unsafe.Add(a, uint32(s))) = -1
j:
	m.G0 = j + 32
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == -1 {
		goto k
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	aA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	an = aA
	ao = aC
	ap = aB
	aq = P
l:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	o = an
	p = ao
	q = ap
	r = aq
	goto a
m:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8633(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if g != 0 {
		goto o
	}
	A = 1
c:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = j + 16
	az = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Fn10559(m, O, az)
	a = m.M
	Fn10560(m, j, O)
	a = m.M
	c = Fn12722(m, 72)
	a = m.M
	if c == 0 {
		goto m
	}
	bb = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(s))) = 4294967296
	goto j
o:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = Fn12722(m, g)
	a = m.M
	if t == 0 {
		goto n
	}
	if g == 0 {
		A = t
		goto c
	}
	base.MemoryCopy(m, t, aw, g)
	A = t
	goto c
k:
	Fn10563(m, b+72, l1)
	a = m.M
	Q = 1
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aD == Q {
		bg = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = bg
		bh = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
		bi = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
		aE = *(*int32)(unsafe.Add(a, uint32(b)+84))
		aF = *(*int32)(unsafe.Add(a, uint32(b)+80))
		an = aE
		ao = z
		ap = aF
		aq = Q
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = Fn12723(m, 16)
	a = m.M
	if l == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	B = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	R = 4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	if l2 != B {
		goto q
	}
	o = B
	p = R
	q = l
	r = -1
	goto a
d:
	br = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bt
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	K = 0
r:
	y = *(*int32)(unsafe.Add(a, uint32(aj+K)))
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[218]))
	if a6 < a7 {
		goto s
	}
	Fn8601(m, y)
	a = m.M
b:
	am = K + 4
	if n<<2 != am {
		K = am
		goto r
	}
	if a5 != 0 {
		Fn12726(m, aj)
		a = m.M
	}
	o = ai
	p = af
	q = ag
	r = ah
	goto a
p:
	Fn8571(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	S = 4
	C = S
	n = 1
	u = l1 + 16
	T = l2<<(uint(S)%32) + -16
	U = l
t:
	v = b + 72
	f = b + 4
	aH = m.G0
	k = aH - 32
	m.G0 = k
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if aI != 1 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	V = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = V
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(W) < uint32(V) {
		goto v
	}
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = -1
w:
	m.G0 = k + 32
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == -1 {
		goto x
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	aO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	af = aQ
	ag = aP
	ah = Y
	ai = aO
	goto d
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	o = J
	p = a4
	q = a3
	r = -1
	goto a
z:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8633(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	h = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if h != 0 {
		goto B
	}
	D = 1
e:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = k + 16
	aN = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Fn10559(m, X, aN)
	a = m.M
	Fn10560(m, k, X)
	a = m.M
	d = Fn12722(m, 72)
	a = m.M
	if d == 0 {
		goto z
	}
	bj = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bk
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(v))) = 4294967296
	goto w
B:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = Fn12722(m, h)
	a = m.M
	if w == 0 {
		goto A
	}
	if h == 0 {
		D = w
		goto e
	}
	base.MemoryCopy(m, w, aK, h)
	D = w
	goto e
x:
	Fn10563(m, b+72, u)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aR == 1 {
		bo = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = bo
		bp = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
		bq = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
		aS = *(*int32)(unsafe.Add(a, uint32(b)+84))
		aT = *(*int32)(unsafe.Add(a, uint32(b)+80))
		af = u
		ag = aT
		ah = 1
		ai = aS
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if n != aV {
		I = U
		goto f
	}
	x = b + 36
	Z = 1
	aa = 4
	aW = m.G0
	i = aW - 16
	m.G0 = i
	E = Z + n
	if uint32(Z) <= uint32(E) {
		goto C
	}
	ab = 0
	Fn8633(m, ab, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(I+C))) = aU
	J = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	ae = T + -16
	if ae != 0 {
		C = C + 4
		n = J
		u = u + 16
		T = ae
		U = I
		goto t
	}
	goto y
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	I = a2
	goto f
C:
	F = 4
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	aX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ad = ac << 1
	if uint32(E) < uint32(ad) {
		goto E
	}
	G = E
F:
	if uint32(G) < uint32(F) {
		goto G
	}
	H = G
H:
	Fn8635(m, i+F, ac, aX, H, aa, aa)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aY != 1 {
		goto I
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, aZ, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	G = ad
	goto F
G:
	H = F
	goto H
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = H
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = a1
	m.G0 = i + 16
	goto D
s:
	ak = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = al
	if al != 0 {
		goto b
	}
	Fn2144(m, y)
	a = m.M
	goto b
}
func Fn10719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var J, b, i, K, o, j, p, q, r, s, k, c, t, L, N, u int32
	var v, f, w, x, l, y, n, z, g, A, O, P, e, Q, d, B int32
	var h, R, C, S, T, U, D, E, F, G, H int32
	var V, W, X, Y, Z, aa, ab, ac, I, ad, ae, af, ag, ah, ai, aj int64
	var ak, al int64
	J = m.G0
	b = J - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if K != 8 {
		goto c
	}
	Fn10721(m, b, i+16, l2, l3, l4)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == -1 {
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
a:
	m.G0 = b + 80
	return
c:
	Fn10592(m, b, i+8, l2, l3, l4)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t == -1 {
		goto e
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	goto a
d:
	if j != 0 {
		k = j
		goto b
	}
	r = 20198636
	s = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < s {
		k = r
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = s + 1
	k = r
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
e:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if N&4 != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, _consts[224]))
	if 1073741823 < u {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[224])) = u + 1
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
h:
	f = Fn12723(m, 8)
	a = m.M
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 20216096
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(w)
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ae = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = al
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = S
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[218]))
	if T < U {
		goto k
	}
	Fn8601(m, c)
	a = m.M
	goto a
i:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
f:
	x = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if x != 3 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
n:
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
o:
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	ac = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[218]))
	if O < P {
		goto l
	}
	Fn8601(m, c)
	a = m.M
	goto a
m:
	H = 48
	e = b + H
	Q = m.G0
	d = Q - H
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	I = base.I64_extend_i32_u(int32(4630)) << 32
	B = 12
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = I | base.I64_extend_i32_u(d+B)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I | base.I64_extend_i32_u(d+8)
	Fn8591(m, d+36, 16778685, d+16)
	a = m.M
	h = Fn12722(m, B)
	a = m.M
	if h != 0 {
		goto q
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	goto j
q:
	R = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	ad = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(h))) = ad
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765564
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(C)
	m.G0 = d + 48
	goto r
k:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
}
func Fn10901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, i, K, o, j, p, q, r, s, k, c, t, L, N, u int32
	var v, f, w, x, l, y, n, z, g, A, O, P, e, Q, d, B int32
	var h, R, C, S, T, U, D, E, F, G, H int32
	var V, W, X, Y, Z, aa, ab, ac, I, ad, ae, af, ag, ah, ai, aj int64
	var ak, al int64
	J = m.G0
	b = J - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if K != 8 {
		goto c
	}
	Fn10902(m, b, i+16, l2, l3)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == -1 {
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
a:
	m.G0 = b + 80
	return
c:
	Fn10252(m, b, i+8, l2, l3)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t == -1 {
		goto e
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	goto a
d:
	if j != 0 {
		k = j
		goto b
	}
	r = 20198636
	s = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < s {
		k = r
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = s + 1
	k = r
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
e:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if N&4 != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, _consts[224]))
	if 1073741823 < u {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[224])) = u + 1
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
h:
	f = Fn12723(m, 8)
	a = m.M
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 20216096
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(w)
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ae = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = al
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = S
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[218]))
	if T < U {
		goto k
	}
	Fn8601(m, c)
	a = m.M
	goto a
i:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
f:
	x = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if x != 3 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
n:
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
o:
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	ac = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[218]))
	if O < P {
		goto l
	}
	Fn8601(m, c)
	a = m.M
	goto a
m:
	H = 48
	e = b + H
	Q = m.G0
	d = Q - H
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	I = base.I64_extend_i32_u(int32(4630)) << 32
	B = 12
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = I | base.I64_extend_i32_u(d+B)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I | base.I64_extend_i32_u(d+8)
	Fn8591(m, d+36, 16778685, d+16)
	a = m.M
	h = Fn12722(m, B)
	a = m.M
	if h != 0 {
		goto q
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	goto j
q:
	R = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	ad = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(h))) = ad
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765564
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(C)
	m.G0 = d + 48
	goto r
k:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
}
func Fn11378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, i, O, P, Q, R, o, j, S, aV, v, T, U, V, W, aW int32
	var w, X, Y, Z, aa, ab, x, ac, ad, ae, af, ag, aX, y, ah, ai int32
	var z, aj, aY, ak, al, A, am, an, ao, ap, p, k, aq, aZ, B, ar int32
	var as, at, au, a0, C, av, aw, D, ax, E, ay, az, aA, aB, aC, a1 int32
	var F, aD, G, l, aE, a2, a3, f, H, aF, aG, a4, aH, I, aI, J int32
	var a5, a6, a7, a8, a9, ba, n, q, aJ, d, K, aK, aL, r, aM, bb int32
	var aN, aO, s, bc, b, bd, e, be, h, t, bf, bg, g, L, aP, bh int32
	var aQ, N, bi, bj, bk, bl, bm, aR, aS, bn int32
	var u, aT, aU, bo int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c) < uint32(l3) {
		goto g
	}
	if l3 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = 0
	if l3 == 1 {
		ac = O
		ad = O
		goto h
	}
	P = 0
	Q = P
	R = P
	o = l2
	j = i
i:
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	v = S + aV
	T = v + Q
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	U = 4
	V = j + U
	W = *(*int32)(unsafe.Add(a, uint32(o+U)))
	aW = *(*int32)(unsafe.Add(a, uint32(V)))
	w = W + aW
	X = 1
	Y = w + (base.B2i32(uint32(v) < uint32(S))|base.B2i32(uint32(T) < uint32(v)))&X
	*(*int32)(unsafe.Add(a, uint32(V))) = Y
	Z = base.B2i32(uint32(w) < uint32(W)) | base.B2i32(uint32(Y) < uint32(w))
	aa = Z & X
	ab = 8
	x = R + 2
	if l3&536870910 != x {
		Q = aa
		R = x
		o = o + ab
		j = j + ab
		goto i
	}
	if l3&1 == 0 {
		goto j
	}
	ac = aa
	ad = x
h:
	ae = ad << 2
	af = i + ae
	ag = *(*int32)(unsafe.Add(a, uint32(l2+ae)))
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	y = ag + aX
	ah = y + ac
	*(*int32)(unsafe.Add(a, uint32(af))) = ah
	if uint32(y) < uint32(ag) {
		goto c
	}
	if uint32(ah) < uint32(y) {
		goto c
	}
a:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	return
b:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h != bf {
		aR = t
		goto d
	}
	bg = m.G0
	g = bg - 16
	m.G0 = g
	L = 4
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = aP << 1
	if uint32(L) < uint32(aQ) {
		goto k
	}
	N = L
l:
	Fn11364(m, g+L, aP, bh, N)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bi != 1 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, bj, bk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c != 0 {
		goto n
	}
	G = 0
e:
	l = l3 - c
	aE = l << 2
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l) <= uint32(a2-c) {
		n = A
		q = c
		goto f
	}
	a3 = m.G0
	f = a3 - 16
	m.G0 = f
	H = l + c
	if uint32(l) <= uint32(H) {
		goto o
	}
	aF = 0
	Fn8633(m, aF, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l3 == c {
		h = l3
		t = i
		goto b
	}
	ai = 2
	z = l3 << (uint(ai) % 32)
p:
	aj = i + z
	aY = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = aY + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto a
	}
	al = z + 4
	if c<<(uint(ai)%32) != al {
		z = al
		goto p
	}
	h = c
	t = i
	goto b
j:
	if Z == 0 {
		goto a
	}
	goto c
n:
	am = 0
	if c == 1 {
		ay = am
		az = am
		goto q
	}
	an = 0
	ao = an
	ap = an
	p = l2
	k = A
r:
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	B = aq + aZ
	ar = B + ao
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	as = 4
	at = k + as
	au = *(*int32)(unsafe.Add(a, uint32(p+as)))
	a0 = *(*int32)(unsafe.Add(a, uint32(at)))
	C = au + a0
	av = 1
	aw = C + (base.B2i32(uint32(B) < uint32(aq))|base.B2i32(uint32(ar) < uint32(B)))&av
	*(*int32)(unsafe.Add(a, uint32(at))) = aw
	D = (base.B2i32(uint32(C) < uint32(au)) | base.B2i32(uint32(aw) < uint32(C))) & av
	ax = 8
	E = ap + 2
	if c&536870910 != E {
		ao = D
		ap = E
		p = p + ax
		k = k + ax
		goto r
	}
	if c&1 == 0 {
		G = D
		goto e
	}
	ay = D
	az = E
q:
	aA = az << 2
	aB = A + aA
	aC = *(*int32)(unsafe.Add(a, uint32(l2+aA)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	F = aC + a1
	aD = F + ay
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD
	G = (base.B2i32(uint32(F) < uint32(aC)) | base.B2i32(uint32(aD) < uint32(F))) & 1
	goto e
f:
	if aE == 0 {
		goto s
	}
	aJ = 2
	base.MemoryCopy(m, n+q<<(uint(aJ)%32), l2+c<<(uint(aJ)%32), aE)
s:
	d = q + l
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	if uint32(d) < uint32(c) {
		goto t
	}
	if d == c {
		goto u
	}
	K = n + c<<2
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	aL = aK + G
	*(*int32)(unsafe.Add(a, uint32(K))) = aL
	if uint32(aK) <= uint32(aL) {
		goto a
	}
	if d-c != 1 {
		goto v
	}
	h = d
	t = n
	goto b
w:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = a9
	q = ba
	goto f
o:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = aG << 1
	if uint32(H) < uint32(aH) {
		goto x
	}
	I = H
y:
	aI = 4
	if uint32(aI) < uint32(I) {
		goto z
	}
	J = aI
A:
	Fn11364(m, f+4, aG, a4, J)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a5 != 1 {
		goto B
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, a6, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	I = aH
	goto y
z:
	J = I
	goto A
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a8
	m.G0 = f + 16
	goto w
u:
	bd = m.G0
	e = bd - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19778828
	be = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(be)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19762012
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	s = 19762184
	bc = m.G0
	b = bc - 32
	m.G0 = b
	if uint32(d) < uint32(c) {
		goto C
	}
	if uint32(d) < uint32(d) {
		goto D
	}
	u = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(c) <= uint32(d) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	r = K + 4
	aM = (q+l3)<<2 - c<<3 + -4
F:
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	aN = bb + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto a
	}
	aO = aM + -4
	if aO != 0 {
		r = r + 4
		aM = aO
		goto F
	}
	h = d
	t = n
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	aU = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	aT = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h + aS
	*(*int32)(unsafe.Add(a, uint32(aR+h<<2))) = aS
	goto a
G:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = bm
	goto d
k:
	N = aQ
	goto l
m:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bl
	m.G0 = g + 16
	goto G
}
func Fn11648(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, Z, aa, A, B, C, D, ab, ac, E, ad, c, ae, j, af int32
	var k, ag, l, F, ah, q, r, ai, G, H, aj, ak, I, n, J, al int32
	var am, s, K, an, ao, ap, t, L, h, u, aq, ar, as, v, N, O int32
	var w, P, at, o, Q, R, S, au, av, aw, ax, T int32
	var U, p, x, V, ay, az, f, y, z, g, W, X, i, d, e int64
	Y = m.G0
	b = Y - 1392
	m.G0 = b
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+77)))
	if Z != 0 {
		goto e
	}
	d = 0
	e = 2
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	base.MemoryCopy(m, l0+16, b, int32(640))
	m.G0 = b + 1392
	return
e:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = U
	aa = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+728)) = uint16(aa)
	A = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+700)) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+81)))
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+731)) = uint16(C)
	if B == A {
		goto f
	}
	D = B
g:
	*(*uint8)(unsafe.Add(a, uint32(b)+730)) = uint8(D)
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab != 1 {
		E = 2097152
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = ac
h:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+733)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 42949672961
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 12884901889
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = p
	x = 4
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = p
	V = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = V
	c = b + 736
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(j) <= uint32(af-k) {
		goto i
	}
	Fn11525(m, b+748, k, j, 4, 12)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = ag
j:
	F = j * 12
	if F == 0 {
		q = l
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, ah+l*12, ae, F)
	q = l
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	r = q + j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	if r != 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai != 0 {
		goto l
	}
	Fn11518(m, c)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(G))) = 17179869184
	n = G
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if J != 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al != 1 {
		s = n
		goto o
	}
	Fn11518(m, c)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = am
o:
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = 17179869184
	L = s
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+188)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 33686018
	u = 2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aq = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(aq)
	ar = 514
	*(*uint16)(unsafe.Add(a, uint32(b)+92)) = uint16(ar)
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	y = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	*(*uint16)(unsafe.Add(a, uint32(b)+212)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 10000
	z = 4
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	as = 10
	*(*uint8)(unsafe.Add(a, uint32(b)+190)) = uint8(as)
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 250
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 721141097979576833
	*(*int32)(unsafe.Add(a, uint32(b)+106)) = -16645630
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	base.MemoryCopy(m, b+232, b+736, int32(80))
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 1000
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	v = Fn11636(m, b, b+640)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = N + 1
	if N < h {
		goto q
	}
	Fn11637(m, b+736, v, l2)
	a = m.M
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if O == 255 {
		goto b
	}
	if O == 2 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+48))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = P + -1
	if P != 1 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)+52))
	Fn11505(m, w, at)
	a = m.M
b:
	Fn11627(m, b+96)
	a = m.M
	g = 2
	W = *(*int64)(unsafe.Add(a, uint32(b)+736))
	X = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if base.B2i32(W^g|X == 0) == 0 {
		goto r
	}
	i = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+752))
	if 40 < o {
		d = i
		e = g
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+760))
	R = 33
	if R < o {
		goto s
	}
	S = R
t:
	switch S + -33 {
	case 0:
		goto u
	case 1:
		goto v
	default:
		d = i
		e = g
		goto a
	}
f:
	D = C
	goto g
i:
	if j == 0 {
		q = k
		goto c
	}
	l = k
	goto j
k:
	H = r + -1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int64)(unsafe.Add(a, uint32(aj+H*12)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak != 0 {
		goto w
	}
	Fn11518(m, c)
	a = m.M
w:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(I))) = ay
	n = I
	goto m
n:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int64)(unsafe.Add(a, uint32(an+K*12)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao != 1 {
		t = n
		goto x
	}
	Fn11518(m, c)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = ap
x:
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = az
	L = t
	goto p
d:
	Fn12726(m, T)
	a = m.M
	d = i
	e = g
	goto a
q:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.MemoryCopy(m, b, b+752, int32(640))
	d = X
	e = W
	goto a
v:
	if Q <= 0 {
		d = i
		e = g
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+764))
	Fn12726(m, ax)
	a = m.M
	d = i
	e = g
	goto a
u:
	if o == -1 {
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+780))
	if au == 0 {
		d = i
		e = g
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+784))
	T = av
	goto d
s:
	S = o
	goto t
y:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+756))
	if aw != 0 {
		T = Q
		goto d
	}
	d = i
	e = g
	goto a
}
func Fn11768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, g, s, h, t, u, i, v, w, x, y, z, A, B, C int32
	var D, j, E, F, e, k, G, H, l, I, J, K, L, N, c, n int32
	var O, o, p, q, d, P, Q, R, S, T, U, V, W, X, f int32
	var Y, Z int64
	r = m.G0
	b = r - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 656
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19776408, 5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	if t != 0 {
		c = 1
	} else {
		u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if u&128 != 0 {
			F = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630306, 3)
			a = m.M
			if F != 0 {
				c = 1
			} else {
				Y = *(*int64)(unsafe.Add(a, uint32(l1)))
				e = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(e)
				*(*int64)(unsafe.Add(a, uint32(b)+20)) = Y
				*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19630584
				Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
				*(*int64)(unsafe.Add(a, uint32(b)+44)) = Z
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 35
				k = b + 20
				*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
				G = Fn9216(m, k, 19776413, 7)
				a = m.M
				if G != 0 {
					c = e
				} else {
					H = Fn9216(m, b+20, 19776222, 2)
					a = m.M
					if H != 0 {
						c = e
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+108)) = 19775196
						*(*int32)(unsafe.Add(a, uint32(b)+100)) = 19776948
						*(*int32)(unsafe.Add(a, uint32(b)+92)) = 19776932
						*(*int32)(unsafe.Add(a, uint32(b)+84)) = 19776916
						*(*int32)(unsafe.Add(a, uint32(b)+76)) = 19775180
						*(*int32)(unsafe.Add(a, uint32(b)+68)) = 19776900
						*(*int32)(unsafe.Add(a, uint32(b)+60)) = 19776884
						*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
						*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0 + 608
						*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0 + 352
						*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0 + 96
						*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0 + 644
						*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0 + 640
						*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 648
						*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 52
						l = 7
						I = Fn9323(m, b+36, 19777076, 3, 19777020, l, b+56, l)
						a = m.M
						if I != 0 {
							c = e
						} else {
							J = *(*int32)(unsafe.Add(a, uint32(b)+36))
							K = *(*int32)(unsafe.Add(a, uint32(b)+40))
							L = *(*int32)(unsafe.Add(a, uint32(K)+12))
							N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 19630309, 2)
							a = m.M
							c = N
						}
					}
				}
			}
		} else {
			i = 1
			v = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630303, 3)
			a = m.M
			if v != 0 {
				c = i
			} else {
				w = *(*int32)(unsafe.Add(a, uint32(l1)))
				x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19776413, 7)
				a = m.M
				if z != 0 {
					c = i
				} else {
					A = *(*int32)(unsafe.Add(a, uint32(l1)))
					B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
					C = *(*int32)(unsafe.Add(a, uint32(B)+12))
					D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 19776222, 2)
					a = m.M
					if D != 0 {
						c = i
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+108)) = 19775196
						*(*int32)(unsafe.Add(a, uint32(b)+100)) = 19776948
						*(*int32)(unsafe.Add(a, uint32(b)+92)) = 19776932
						*(*int32)(unsafe.Add(a, uint32(b)+84)) = 19776916
						*(*int32)(unsafe.Add(a, uint32(b)+76)) = 19775180
						*(*int32)(unsafe.Add(a, uint32(b)+68)) = 19776900
						*(*int32)(unsafe.Add(a, uint32(b)+60)) = 19776884
						*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
						*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0 + 608
						*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0 + 352
						*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0 + 96
						*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0 + 644
						*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0 + 640
						*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 648
						*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 36
						j = 7
						E = Fn9323(m, l1, 19777076, 3, 19777020, j, b+56, j)
						a = m.M
						c = E
					}
				}
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(c)
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(n)
	O = Fn8678(m, b+12, 19776420, 7, b+8, 4978)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	q = o | p
	if o != n {
		f = q
	} else {
		if p&1 != 0 {
			f = q
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(O)))
			P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
			if P&128 != 0 {
				U = *(*int32)(unsafe.Add(a, uint32(d)))
				V = *(*int32)(unsafe.Add(a, uint32(d)+4))
				W = *(*int32)(unsafe.Add(a, uint32(V)+12))
				X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, 19774971, 1)
				a = m.M
				f = X
			} else {
				Q = *(*int32)(unsafe.Add(a, uint32(d)))
				R = *(*int32)(unsafe.Add(a, uint32(d)+4))
				S = *(*int32)(unsafe.Add(a, uint32(R)+12))
				T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, 19630533, 2)
				a = m.M
				f = T
			}
		}
	}
	m.G0 = b + 112
	return f & 1
}
func Fn11834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, j, u, v, w, x, y, z, A, B, C, h, d, n, f int32
	var D, E, F, G, H, o, I, J, K, L, N, k, O, P, p, Q int32
	var R, S, T, U, i, e, q, g, V, W, X, Y, Z, r, aa, ab int32
	var ac, ad, ae, l, af, ag, s, ah, ai, aj, ak, al, am, an, ao, ap int32
	var b int32
	t = m.G0
	c = t - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch u {
	default:
		v = *(*int32)(unsafe.Add(a, uint32(l1)))
		w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		x = *(*int32)(unsafe.Add(a, uint32(w)+12))
		y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 19777476, 20)
		a = m.M
		b = y
	case 1:
		z = *(*int32)(unsafe.Add(a, uint32(l1)))
		A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		B = *(*int32)(unsafe.Add(a, uint32(A)+12))
		C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, 19777496, 22)
		a = m.M
		b = C
	case 2:
		h = 1
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		f = *(*int32)(unsafe.Add(a, uint32(n)+12))
		D = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19777518, 17)
		a = m.M
		if D != 0 {
			b = h
		} else {
			E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if E&128 != 0 {
				N = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630306, 3)
				a = m.M
				if N != 0 {
					b = h
				} else {
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
					*(*int32)(unsafe.Add(a, uint32(c))) = d
					k = 1
					*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(k)
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
					O = Fn9216(m, c, 19777535, 3)
					a = m.M
					if O != 0 {
						b = k
					} else {
						P = Fn9216(m, c, 19776222, 2)
						a = m.M
						if P != 0 {
							b = k
						} else {
							p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
							Q = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[232])))
							R = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[233]))))
							S = Fn9216(m, c, Q, R)
							a = m.M
							if S != 0 {
								b = k
							} else {
								T = Fn9216(m, c, 19630309, 2)
								a = m.M
								if T == 0 {
									U = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19774971, 1)
									a = m.M
									b = U
								} else {
									b = 1
								}
							}
						}
					}
				}
			} else {
				F = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630303, 3)
				a = m.M
				if F != 0 {
					b = h
				} else {
					G = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19777535, 3)
					a = m.M
					if G != 0 {
						b = h
					} else {
						H = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19776222, 2)
						a = m.M
						if H != 0 {
							b = h
						} else {
							o = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
							I = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[234])))
							J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[235]))))
							K = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, I, J)
							a = m.M
							if K != 0 {
								b = h
							} else {
								L = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630533, 2)
								a = m.M
								b = L
							}
						}
					}
				}
			}
		}
	case 3:
		i = 1
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		g = *(*int32)(unsafe.Add(a, uint32(q)+12))
		V = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, 19777538, 22)
		a = m.M
		if V != 0 {
			b = i
		} else {
			W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if W&128 != 0 {
				ae = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, 19630306, 3)
				a = m.M
				if ae != 0 {
					b = i
				} else {
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					l = 1
					*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(l)
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
					af = Fn9216(m, c, 19777535, 3)
					a = m.M
					if af != 0 {
						b = l
					} else {
						ag = Fn9216(m, c, 19776222, 2)
						a = m.M
						if ag != 0 {
							b = l
						} else {
							s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
							ah = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[236])))
							ai = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[237]))))
							aj = Fn9216(m, c, ah, ai)
							a = m.M
							if aj != 0 {
								b = l
							} else {
								ak = Fn9216(m, c, 19630309, 2)
								a = m.M
								if ak == 0 {
									al = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, 19774971, 1)
									a = m.M
									b = al
								} else {
									b = 1
								}
							}
						}
					}
				}
			} else {
				X = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, 19630303, 3)
				a = m.M
				if X != 0 {
					b = i
				} else {
					Y = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, 19777535, 3)
					a = m.M
					if Y != 0 {
						b = i
					} else {
						Z = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, 19776222, 2)
						a = m.M
						if Z != 0 {
							b = i
						} else {
							r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
							aa = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[238])))
							ab = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[239]))))
							ac = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, aa, ab)
							a = m.M
							if ac != 0 {
								b = i
							} else {
								ad = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, 19630533, 2)
								a = m.M
								b = ad
							}
						}
					}
				}
			}
		}
	case 4:
		am = *(*int32)(unsafe.Add(a, uint32(l1)))
		an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
		ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, am, 19777560, 16)
		a = m.M
		b = ap
	}
	m.G0 = c + 16
	return b
}
func Fn12131(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, C, ak, k, al, am, an, l, n, o, D, E, F, G, H, p int32
	var I, ao, J, f, ap, aq, ar, as, K, g, h, at, au, L, av, aw int32
	var N, O, P, i, j, ax, ay, Q, az, R, aA, S, T, aB, aC, aD int32
	var aE, U, aF, aG, aH, aI, aJ, aK, aL, aM, q, V, r, aN, s, t int32
	var u, W, X, Y, Z, aa, v, aO, aP, aQ, w, aR, aS, aT, x, y int32
	var ab, aU, ac, ad, z, aV, aW, aX, A, B, ae, aY, af, ag, aZ, a0 int32
	var d, a1, e, a2, a3, a4, a5, a6, ah, a7, a8, a9, ai, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, aj, bp, bq, br int32
	var b int32
	c = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C != ak {
		b = c
		goto a
	}
	switch C {
	default:
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	if a1 != a2 {
		b = c
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+49)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+49)))
	if a3 != a4 {
		b = c
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+50)))
	if a5 != a6 {
		b = c
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a7 != 1 {
		goto p
	}
	if ah == 0 {
		b = c
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a8 == a9 {
		goto d
	}
	b = c
a:
	return b
q:
	return aj ^ 1
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aZ != a0 {
		b = c
		goto a
	}
	goto b
o:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if z != aV {
		b = c
		goto a
	}
	if z == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = aW
	B = aX
	ae = z
r:
	aY = Fn12131(m, A, B)
	a = m.M
	if aY == 0 {
		b = c
		goto a
	}
	af = 28
	ag = ae + -1
	if ag == 0 {
		goto b
	}
	A = A + af
	B = B + af
	ae = ag
	goto r
n:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w != aR {
		b = c
		goto a
	}
	if w == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = aS
	y = aT
	ab = w
s:
	aU = Fn12131(m, x, y)
	a = m.M
	if aU == 0 {
		b = c
		goto a
	}
	ac = 28
	ad = ab + -1
	if ad == 0 {
		goto b
	}
	x = x + ac
	y = y + ac
	ab = ad
	goto s
m:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aL != aM {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if V == 0 {
		goto t
	}
	if q == 0 {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if r != aN {
		b = c
		goto a
	}
	s = 0
	if r == s {
		v = s
		goto e
	}
	t = V
	u = q
	W = r
u:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if X != Y {
		goto v
	}
	Z = 1
	aa = W + -1
	if aa != 0 {
		t = t + Z
		u = u + Z
		W = aa
		goto u
	}
	v = s
e:
	if v == 0 {
		goto f
	}
	b = c
	goto a
l:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aB != aC {
		b = c
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if aD != aE {
		b = c
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aF != 1 {
		goto w
	}
	if U == 0 {
		b = c
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aG == aH {
		goto g
	}
	b = c
	goto a
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if I != ao {
		b = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == 0 {
		goto x
	}
	if f != J {
		b = c
		goto a
	}
	if f == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = f
	i = ap
	j = aq
y:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ax != ay {
		b = c
		goto a
	}
	Q = 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i+Q))))
	R = 255
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j+Q))))
	if az&R != aA&R {
		b = c
		goto a
	}
	S = 2
	T = P + -1
	if T == 0 {
		goto b
	}
	P = T
	i = i + S
	j = j + S
	goto y
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != al {
		b = c
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = 0
	if k == l {
		p = l
		goto h
	}
	n = am
	o = an
	D = k
z:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if E != F {
		goto A
	}
	G = 1
	H = D + -1
	if H != 0 {
		n = n + G
		o = o + G
		D = H
		goto z
	}
	p = l
h:
	if p == 0 {
		goto b
	}
	b = c
	goto a
A:
	p = E - F
	goto h
x:
	if f != J {
		b = c
		goto a
	}
	if f == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = f
	g = ar
	h = as
B:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if at != au {
		b = c
		goto a
	}
	L = 4
	av = *(*int32)(unsafe.Add(a, uint32(g+L)))
	aw = *(*int32)(unsafe.Add(a, uint32(h+L)))
	if av != aw {
		b = c
		goto a
	}
	N = 8
	O = K + -1
	if O == 0 {
		goto b
	}
	K = O
	g = g + N
	h = h + N
	goto B
g:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = Fn12131(m, aI, aJ)
	a = m.M
	if aK != 0 {
		goto b
	}
	b = c
	goto a
w:
	if U != 0 {
		b = c
		goto a
	}
	goto g
f:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = Fn12131(m, aO, aP)
	a = m.M
	if aQ != 0 {
		goto b
	}
	b = c
	goto a
t:
	if q != 0 {
		b = c
		goto a
	}
	goto f
v:
	v = X - Y
	goto e
d:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ba != 1 {
		goto C
	}
	if ai == 0 {
		b = c
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bb == bc {
		goto c
	}
	b = c
	goto a
p:
	if ah != 0 {
		b = c
		goto a
	}
	goto d
c:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	be = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bd != be {
		b = c
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bf != bg {
		b = c
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if bh != bi {
		b = c
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if bj != bk {
		b = c
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if bl != bm {
		b = c
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if bn != bo {
		b = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bp != 1 {
		goto q
	}
	if aj == 0 {
		b = c
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	br = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b = base.B2i32(bq == br)
	goto a
C:
	if ai != 0 {
		b = c
		goto a
	}
	goto c
	goto c
}
func Fn12185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, a4, a5, a6, a7, l, H, ag, a8, ah, I, a9, ba, bb, bc, ai int32
	var J, bd, w, be, n, K, aj, bf, ak, L, al, bg, bh, bi, bj, am int32
	var bk, x, N, an, bl, O, v, P, s, c, y, ao, ap, aq, z, Q int32
	var ar, R, S, as, at, bm, A, au, av, aw, ax, ay, B, az, bn, d int32
	var bo, e, aA, aB, t, bp, bq, o, T, aC, br, aD, U, bs, bt, bu int32
	var bv, bw, bx, C, aE, aF, aG, by, D, bz, p, V, aH, bA, aI, W int32
	var aJ, bB, bC, bD, bE, bF, E, aK, aL, bG, f, bH, g, u, bI, bJ int32
	var q, X, aM, bK, aN, Y, bL, bM, bN, bO, bP, F, aO, bQ, h, Z int32
	var aa, ab, aP, aQ, ac, aR, G, aS, bR, i, aT, bS, j, aU, bT, bU int32
	var k, ad, bV, bW, r, ae, aV, bX, aW, af, aX, bY, bZ, b0, b1, b2 int32
	var aY, aZ, a0, a1, a2, a3 int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a4 == 0 {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = a5
m:
	if x == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if an != 0 {
		aU = an
		goto a
	}
	if l2 != 0 {
		goto o
	}
	ac = x
	aR = N
	G = 0
p:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aS + 1
	if uint32(G) < uint32(ac) {
		goto q
	}
	bR = m.G0
	i = bR - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = G
	a2 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = a2 | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = a2 | base.I64_extend_i32_u(i+12)
	Fn8594(m, 16778292, i+16, 19830676)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a6 != 0 {
		goto b
	}
	a7 = m.G0
	l = a7 - 16
	m.G0 = l
	H = 4
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = ag << 1
	if uint32(H) < uint32(ah) {
		goto r
	}
	I = H
s:
	Fn12063(m, l+H, ag, a8, I, 4, 12)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if a9 != 1 {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn8633(m, ba, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ai))) = 17179869184
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if J != bd {
		goto c
	}
	w = b + 12
	be = m.G0
	n = be - 16
	m.G0 = n
	K = 4
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	bf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ak = aj << 1
	if uint32(K) < uint32(ak) {
		goto u
	}
	L = K
v:
	al = 4
	Fn12063(m, n+K, aj, bf, L, al, al)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bg != 1 {
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn8633(m, bh, bi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto b
r:
	I = ah
	goto s
t:
	bc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	m.G0 = l + 16
	goto x
c:
	am = J + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	bk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bk+J<<2))) = 0
	x = am
	goto m
u:
	L = ak
	goto v
w:
	bj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bj
	m.G0 = n + 16
	goto c
a:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if bU == 1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if ad != bV {
		goto e
	}
	bW = m.G0
	r = bW - 16
	m.G0 = r
	ae = 4
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	bX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aW = aV << 1
	if uint32(ae) < uint32(aW) {
		goto y
	}
	af = ae
z:
	aX = 4
	Fn12063(m, r+ae, aV, bX, af, aX, aX)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bY != 1 {
		goto A
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn8633(m, bZ, b0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aT = 0
	bS = m.G0
	j = bS - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aT
	a3 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = a3 | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a3 | base.I64_extend_i32_u(j+12)
	Fn8594(m, 16778292, j+16, 19830596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = l1
	v = x
	P = N
	s = 0
	c = bl
B:
	if uint32(c) <= uint32(s) {
		goto C
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = s * 12
	aq = ao + ap
	z = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	switch Q {
	case 0:
		t = Q
		goto D
	case 1:
		goto E
	default:
	}
	ar = y & 255
	R = 0
	S = Q
F:
	as = int32(uint32(S) >> 1)
	at = as + R
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(z+at<<3))))
	if uint32(ar) < uint32(bm) {
		goto G
	}
	A = at
H:
	au = S - as
	if 1 < uint32(au) {
		R = A
		S = au
		goto F
	}
	av = z + A<<3
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if aw == ar {
		ay = av
		goto f
	}
	aA = A
	aB = aw
I:
	t = aA + base.B2i32(uint32(aB) < uint32(y&255))
D:
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != bp {
		C = v
		aE = ao
		goto g
	}
	bq = m.G0
	o = bq - 16
	m.G0 = o
	T = 4
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = aC << 1
	if uint32(T) < uint32(aD) {
		goto J
	}
	U = T
K:
	Fn12063(m, o+T, aC, br, U, 4, 12)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bs != 1 {
		goto L
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, bt, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ac = Z
	aR = aa
	G = ab
	goto p
h:
	aQ = O + 1
	if aQ != l1+l2 {
		O = aQ
		v = Z
		P = aa
		s = ab
		c = aP
		goto B
	}
	goto M
N:
	bo = m.G0
	e = bo - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	aZ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aZ | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aZ | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19830628)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bn = m.G0
	d = bn - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	aY = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aY | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aY | base.I64_extend_i32_u(d+12)
	Fn8594(m, 16778292, d+16, 19830612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if uint32(v) <= uint32(B) {
		goto N
	}
	az = *(*int32)(unsafe.Add(a, uint32(P+B<<2)))
	if az != 0 {
		aU = az
		goto a
	}
	Z = v
	aa = P
	ab = B
	aP = c
	goto h
E:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ax != y&255 {
		aA = 0
		aB = ax
		goto I
	}
	ay = z
	goto f
G:
	A = R
	goto H
g:
	aF = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	aG = aE + c*12
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aG))) = 17179869184
	by = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C != by {
		E = aF
		goto i
	}
	D = b + 12
	bz = m.G0
	p = bz - 16
	m.G0 = p
	V = 4
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	bA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aI = aH << 1
	if uint32(V) < uint32(aI) {
		goto O
	}
	W = V
P:
	aJ = 4
	Fn12063(m, p+V, aH, bA, W, aJ, aJ)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bB != 1 {
		goto Q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, bC, bD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = bw
	aE = bx
	goto g
J:
	U = aD
	goto K
L:
	bv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	m.G0 = o + 16
	goto R
i:
	aK = C + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aL+C<<2))) = 0
	if uint32(s) < uint32(E) {
		goto S
	}
	bG = m.G0
	f = bG - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	a0 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a0 | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a0 | base.I64_extend_i32_u(f+12)
	Fn8594(m, 16778292, f+16, 19830644)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = bF
	goto i
O:
	W = aI
	goto P
Q:
	bE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = W
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bE
	m.G0 = p + 16
	goto T
S:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = bH + ap
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(u) < uint32(t) {
		goto U
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if u != bI {
		goto j
	}
	bJ = m.G0
	q = bJ - 16
	m.G0 = q
	X = 4
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = aM << 1
	if uint32(X) < uint32(aN) {
		goto V
	}
	Y = X
W:
	Fn12063(m, q+X, aM, bK, Y, 4, 8)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bL != 1 {
		goto X
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, bM, bN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bQ = m.G0
	h = bQ - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	a1 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = a1 | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = a1 | base.I64_extend_i32_u(h+8)
	Fn8594(m, 17041686, h+16, 19830660)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = bP + t<<3
	if uint32(u) <= uint32(t) {
		goto k
	}
	aO = (u - t) << 3
	if aO == 0 {
		goto k
	}
	base.MemoryCopy(m, F+8, F, aO)
k:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u + 1
	Z = aK
	aa = aL
	ab = c
	aP = E
	goto h
V:
	Y = aN
	goto W
X:
	bO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bO
	m.G0 = q + 16
	goto j
q:
	*(*int32)(unsafe.Add(a, uint32(aR+G<<2))) = aS
	return 1
d:
	return 0
e:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b2+ad<<2))) = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ad + 1
	goto d
y:
	af = aW
	goto z
A:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b1
	m.G0 = r + 16
	goto e
}
func Fn12284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	d := m.M
	var b, i, z, q, o, A, r, B, g, e, s, f, n, j, c, k int32
	var C, t, p, D, u, E, l, a, v, w, x, y, h int32
	if l2 != 37 {
		goto g
	}
	if l3 == l4 {
		s = l3
		goto h
	}
	b = l3
i:
	i = int32(*(*int8)(unsafe.Add(d, uint32(b))))
	if i <= -1 {
		goto j
	}
	g = i & 255
	e = b + 1
c:
	if 13 < uint32(g) {
		f = g
		n = e
		goto e
	}
	if int32(1)<<(uint(g)%32)&9728 == 0 {
		f = g
		n = e
		goto e
	}
	if e != l4 {
		b = e
		goto i
	}
	s = e
h:
	f = -1
	n = s
e:
	j = 8
	if n == l4 {
		h = j
		goto b
	}
	c = n
k:
	k = int32(*(*int8)(unsafe.Add(d, uint32(c))))
	if k <= -1 {
		goto l
	}
	l = c + 1
	a = k & 255
d:
	if 13 < uint32(a) {
		goto f
	}
	if int32(1)<<(uint(a)%32)&9728 == 0 {
		goto f
	}
	if l != l4 {
		c = l
		goto k
	}
	h = j
b:
	m.T0[l1].(func(*base.Module, int32, int32))(m, l0, h)
	d = m.M
a:
	return
g:
	if uint32(l2&2097119+-65) < 26 {
		goto a
	}
	if uint32(l2+-48) < 10 {
		goto a
	}
	switch l2 + -33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 25, 26, 28, 30, 31, 62, 93:
		goto a
	default:
	}
	if uint32(l2+-160) < 55136 {
		goto a
	}
	if uint32(l2+-57344) < 7632 {
		goto a
	}
	if uint32(l2+-65008) < 526 {
		goto a
	}
	if uint32(l2+-65536) < 65534 {
		goto a
	}
	if uint32(l2+-131072) < 65534 {
		goto a
	}
	if uint32(l2+-196608) < 65534 {
		goto a
	}
	if uint32(l2+-262144) < 65534 {
		goto a
	}
	if uint32(l2+-327680) < 65534 {
		goto a
	}
	if uint32(l2+-393216) < 65534 {
		goto a
	}
	if uint32(l2+-458752) < 65534 {
		goto a
	}
	if uint32(l2+-524288) < 65534 {
		goto a
	}
	if uint32(l2+-589824) < 65534 {
		goto a
	}
	if uint32(l2+-655360) < 65534 {
		goto a
	}
	if uint32(l2+-720896) < 65534 {
		goto a
	}
	if uint32(l2+-786432) < 65534 {
		goto a
	}
	if uint32(l2+-851968) < 65534 {
		goto a
	}
	if uint32(l2+-921600) < 61438 {
		goto a
	}
	if uint32(l2+-983040) < 65534 {
		goto a
	}
	if uint32(l2+-1048576) < 65534 {
		goto a
	}
	h = 6
	goto b
j:
	z = int32(*(*uint8)(unsafe.Add(d, uint32(b)+1)))
	q = z & 63
	o = i & 31
	if !(4294967263 < uint32(i)) {
		g = o<<6 | q
		e = b + 2
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(d, uint32(b)+2)))
	r = q<<6 | A&63
	if !(4294967280 <= uint32(i)) {
		g = r | o<<12
		e = b + 3
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(d, uint32(b)+3)))
	g = r<<6 | B&63 | o<<18&1835008
	e = b + 4
	goto c
m:
	if f == -1 {
		h = j
		goto b
	}
	if 64 < uint32(f) {
		goto n
	}
	v = base.B2i32(uint32(f+-48) < 10)
o:
	if 96 < uint32(f) {
		goto p
	}
	w = v
q:
	if w != 1 {
		h = j
		goto b
	}
	if 64 < uint32(a) {
		goto r
	}
	x = base.B2i32(uint32(a+-48) < 10)
s:
	if 96 < uint32(a) {
		goto t
	}
	y = x
u:
	if y == 0 {
		h = j
		goto b
	}
	goto a
l:
	C = int32(*(*uint8)(unsafe.Add(d, uint32(c)+1)))
	t = C & 63
	p = k & 31
	if !(4294967263 < uint32(k)) {
		l = c + 2
		a = p<<6 | t
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(d, uint32(c)+2)))
	u = t<<6 | D&63
	if !(4294967280 <= uint32(k)) {
		l = c + 3
		a = u | p<<12
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(d, uint32(c)+3)))
	l = c + 4
	a = u<<6 | E&63 | p<<18&1835008
	goto d
f:
	goto m
n:
	v = base.B2i32(uint32(f) < 71)
	goto o
p:
	w = base.B2i32(uint32(f) < 103)
	goto q
r:
	x = base.B2i32(uint32(a) < 71)
	goto s
t:
	y = base.B2i32(uint32(a) < 103)
	goto u
}
