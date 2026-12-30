//go:build !arm64 && !amd64

package p74

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73"
	"unsafe"
)

func Fn171(m *base.Module, l0 int32) int32 {
	a := m.M
	var bf, b, F, G, h, k, H, I, bg, J, K, L, N, bh, bi, O int32
	var q, P, Q, bj, R, r, i, l, S, T, bk, U, V, W, X, bl int32
	var Y, Z, bm, aa, bn, bo, bp, ab, bq, br, ac, j, bs, ad, bt, bu int32
	var ae, s, af, n, c, ag, bv, bw, bx, t, by, ah, bz, ai, aj, bA int32
	var ak, bB, al, bC, bD, bE, am, an, bF, u, ao, ap, aq, ar, bG, v int32
	var bH, as, bI, at, au, av, bJ, bK, bL, w, bM, d, bN, bO, aw, ax int32
	var bP, bQ, ay, bR, bS, bT, bU, az, e, aA, bV, bW, bX, x, bY, aB int32
	var bZ, aC, aD, y, aE, b0, aF, b1, b2, aG, b3, aH, b4, z, aI, aJ int32
	var aK, aL, b5, A, b6, aM, b7, aN, aO, aP, b8, f, aQ, b9, ca, cb int32
	var B, cc, aR, cd, aS, aT, ce, aU, cf, aV, cg, aW, ch, ci, cj, ck int32
	var C, aX, aY, aZ, a0, cl, D, cm, a1, cn, a2, co, cp, g, a3, cq int32
	var a4, cr, a5, cs, a6, ct, cu, a7, cv, a8, cw, a9, o, ba, cx, E int32
	var bb, bc, cy, p, cz, bd, be int32
	_, _, _ = bG, b5, cl
	bf = m.G0
	b = bf - 32
	m.G0 = b
	F = l0 + 88
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
	if G == 4000 {
		goto i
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
j:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bi != 0 {
		goto e
	}
	O = l0 + 8
	q = *(*int32)(unsafe.Add(a, uint32(O)))
	P = Fn209(m, l0)
	a = m.M
	if P != 0 {
		p = P
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = q
	Q = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bj == 0 {
		bb = Q
		goto k
	}
	R = l0 + 88
	r = *(*int32)(unsafe.Add(a, uint32(R)))
	if Q != 0 {
		bd = 0
		be = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = r + 1
	if r == 4000 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto v
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bh, 16915269)
	a = m.M
	goto j
u:
	k = m.G0
	H = *(*int32)(unsafe.Add(a, uint32(h+788)))
	I = 8192
	if uint32(H+I) < uint32(k) {
		N = 0
		goto w
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if bg != 0 {
		K = 1
		L = H
		goto x
	}
	Fn3722(m, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h+788)))
	K = base.B2i32(uint32(k) <= uint32(J+I))
	L = J
x:
	N = K & base.B2i32(uint32(L+-16384) <= uint32(k))
w:
	m.G0 = k
	if N == 0 {
		goto j
	}
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = be + -1
	m.G0 = b + 32
	return bd
b:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	bd = p
	be = cz
	goto l
e:
	p = 0
	goto b
k:
	if bb != 0 {
		goto e
	}
	bc = Fn165(m, l0)
	a = m.M
	if bc == 0 {
		goto y
	}
	cy = Fn68(m, 0, 6, l0, 53)
	a = m.M
	if cy != 0 {
		p = bc
		goto b
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q
	goto e
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Y == 0 {
		goto z
	}
	Z = l0 + 88
	bm = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bm + -1
	E = Y
o:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q
	bb = E
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bl, 16915269)
	a = m.M
	goto n
v:
	l = m.G0
	S = *(*int32)(unsafe.Add(a, uint32(i+788)))
	T = 8192
	if uint32(S+T) < uint32(l) {
		X = 0
		goto A
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if bk != 0 {
		V = 1
		W = S
		goto B
	}
	Fn3722(m, i)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(i+788)))
	V = base.B2i32(uint32(l) <= uint32(U+T))
	W = U
B:
	X = V & base.B2i32(uint32(W+-16384) <= uint32(l))
A:
	m.G0 = l
	if X == 0 {
		goto n
	}
	goto m
z:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bn = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aa != bn {
		ab = aa
		goto C
	}
	bo = Fn64(m, l0)
	a = m.M
	if bo < 0 {
		goto D
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = bp
C:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+ab<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(br+28)))
	if ac == 0 {
		goto p
	}
	j = ac
E:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if bs != 1215 {
		goto F
	}
	ad = 8
	bt = *(*int32)(unsafe.Add(a, uint32(j+ad)))
	*(*int32)(unsafe.Add(a, uint32(l0+ad))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = bu
	s = 1
q:
	if s != 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if af != 0 {
		o = af
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = Fn165(m, l0)
	a = m.M
	if c == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bv = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ag != bv {
		t = ag
		goto G
	}
	bw = Fn64(m, l0)
	a = m.M
	if bw < 0 {
		goto H
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = bx
G:
	by = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(by+t<<2)))
	bz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bz != 53 {
		ai = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	ai = ah
I:
	aj = ai
J:
	if aj == 0 {
		goto g
	}
	bA = Fn165(m, l0)
	a = m.M
	if bA == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+32)))
	bB = *(*int32)(unsafe.Add(a, uint32(c+28)))
	al = *(*int32)(unsafe.Add(a, uint32(c+24)))
	bC = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bD = *(*int32)(unsafe.Add(a, _consts[2]))
	bE = Fn142(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bE
	am = 16
	an = b + am
	bF = m.G0
	u = bF - am
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = an
	ao = -5
	if al == ao {
		goto K
	}
	ap = al + 1
L:
	aq = -5
	if ak == aq {
		goto M
	}
	ar = ak + 1
N:
	bG = Fn89(m, l0, bD, bC, ap, bB, ar, 16858738, an)
	a = m.M
	m.G0 = u + 16
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*int32)(unsafe.Add(a, uint32(bH+88)))
	if as == v {
		at = v
		goto O
	}
	bI = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = bI
O:
	if at == 0 {
		goto c
	}
s:
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = a9
	o = a9
f:
	ba = l0 + 88
	cx = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = cx + -1
	E = o
	goto o
r:
	a7 = l0 + 88
	cv = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = cv + -1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a8 != 0 {
		p = a8
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	E = cw
	goto o
D:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	s = -1
	goto q
p:
	s = 0
	goto q
F:
	ae = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if ae != 0 {
		j = ae
		goto E
	}
	goto p
c:
	co = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn4698(m, cp, 16)
	a = m.M
	if g != 0 {
		goto P
	}
Q:
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	au = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if au != 0 {
		o = au
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if av != bJ {
		w = av
		goto R
	}
	bK = Fn64(m, l0)
	a = m.M
	if bK < 0 {
		goto S
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = bL
R:
	bM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(bM+w<<2)))
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if bN != 1 {
		az = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = w + 1
	bO = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aw = Fn759(m, bO)
	a = m.M
	if aw != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
h:
	if e == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aA != bV {
		x = aA
		goto U
	}
	bW = Fn64(m, l0)
	a = m.M
	if bW < 0 {
		goto V
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = bX
U:
	bY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(bY+x<<2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bZ != 22 {
		aC = 0
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	aC = aB
W:
	aD = aC
X:
	if aD == 0 {
		goto d
	}
	y = Fn210(m, l0)
	a = m.M
	if y == 0 {
		goto d
	}
	aE = 0
	b0 = Fn66(m, aE, 13, l0)
	a = m.M
	if b0 == aE {
		goto d
	}
	aF = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[2]))
	b2 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aG = *(*int32)(unsafe.Add(a, uint32(e+24)))
	b3 = *(*int32)(unsafe.Add(a, uint32(y+28)))
	aH = *(*int32)(unsafe.Add(a, uint32(y+32)))
	b4 = m.G0
	z = b4 - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aF
	aI = -5
	if aG == aI {
		goto Y
	}
	aJ = aG + 1
Z:
	aK = -5
	if aH == aK {
		goto aa
	}
	aL = aH + 1
ab:
	b5 = Fn89(m, l0, b1, b2, aJ, b3, aL, 16996639, aF)
	a = m.M
	m.G0 = z + 16
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*int32)(unsafe.Add(a, uint32(b6+88)))
	if aM == A {
		aN = A
		goto ac
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	aN = b7
ac:
	if aN != 0 {
		goto s
	}
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aj = 0
	goto J
K:
	ap = ao
	goto L
M:
	ar = aq
	goto N
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO != 0 {
		o = aO
		goto f
	}
	aP = 0
	b8 = Fn66(m, aP, 14, l0)
	a = m.M
	if b8 == aP {
		goto a
	}
	f = Fn210(m, l0)
	a = m.M
	if f == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aQ != b9 {
		B = aQ
		goto ad
	}
	ca = Fn64(m, l0)
	a = m.M
	if ca < 0 {
		goto ae
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = cb
ad:
	cc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(cc+B<<2)))
	cd = *(*int32)(unsafe.Add(a, uint32(aR)))
	if cd != 22 {
		aS = 0
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	aS = aR
af:
	aT = aS
ag:
	if aT == 0 {
		goto a
	}
	ce = Fn210(m, l0)
	a = m.M
	if ce == 0 {
		goto a
	}
	aU = 0
	cf = Fn66(m, aU, 13, l0)
	a = m.M
	if cf == aU {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f+32)))
	cg = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aW = *(*int32)(unsafe.Add(a, uint32(f+24)))
	ch = *(*int32)(unsafe.Add(a, uint32(f+20)))
	ci = *(*int32)(unsafe.Add(a, _consts[2]))
	cj = Fn142(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	ck = m.G0
	C = ck - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = b
	aX = -5
	if aW == aX {
		goto ah
	}
	aY = aW + 1
ai:
	aZ = -5
	if aV == aZ {
		goto aj
	}
	a0 = aV + 1
ak:
	cl = Fn89(m, l0, ci, ch, aY, cg, a0, 16996576, b)
	a = m.M
	m.G0 = C + 16
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*int32)(unsafe.Add(a, uint32(cm+88)))
	if a1 == D {
		a2 = D
		goto al
	}
	cn = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	a2 = cn
al:
	if a2 != 0 {
		goto s
	}
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
	goto h
t:
	e = az
	goto h
T:
	ax = Fn75(m, l0, aw)
	a = m.M
	if ax == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		e = 0
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bQ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ay = 20
	bR = *(*int32)(unsafe.Add(a, uint32(d+ay)))
	bS = *(*int32)(unsafe.Add(a, uint32(d+24)))
	bT = *(*int32)(unsafe.Add(a, uint32(l0+ay)))
	bU = Fn3510(m, ax, 1, bP, bQ, bR, bS, bT)
	a = m.M
	az = bU
	goto t
V:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aD = 0
	goto X
Y:
	aJ = aI
	goto Z
aa:
	aL = aK
	goto ab
a:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aT = 0
	goto ag
ah:
	aY = aX
	goto ai
aj:
	a0 = aZ
	goto ak
P:
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(g+a3))) = co
	cq = *(*int32)(unsafe.Add(a, uint32(l0+a3)))
	a4 = cq + n<<2
	cr = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = 28
	cs = *(*int32)(unsafe.Add(a, uint32(cr+a5)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = cs
	*(*int32)(unsafe.Add(a, uint32(g))) = 1215
	a6 = 8
	ct = *(*int32)(unsafe.Add(a, uint32(l0+a6)))
	*(*int32)(unsafe.Add(a, uint32(g+a6))) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(cu+a5))) = g
	goto Q
}
func Fn191(m *base.Module, l0 int32) int32 {
	a := m.M
	var aa, ab, j, s, ac, ad, bd, ae, af, ag, ah, be, k, bf, t, bg int32
	var bh, bi, bj, ai, bk, bl, D, aj, bm, bn, ak, bo, al, bp, am, bq int32
	var E, an, ao, l, u, ap, aq, br, ar, as, at, au, bs, bt, bu, F int32
	var bv, av, aw, bw, bx, by, ax, bz, bA, G, bB, bC, n, ay, bD, v int32
	var az, H, I, J, K, L, w, aA, x, aB, aC, aD, aE, bE, aF, aG int32
	var bF, bG, bH, aH, bI, bJ, N, bK, bL, o, aI, bM, p, aJ, d, bN int32
	var bO, O, bP, P, g, bQ, c, aK, bR, bS, aL, bT, aM, aN, aO, f int32
	var y, z, bU, A, bV, bW, bX, bY, aP, bZ, b0, aQ, b1, Q, aR, B int32
	var aS, aT, b2, b3, aU, aV, b4, aW, aX, b5, b6, b7, R, b8, b9, ca int32
	var cb, S, T, cc, U, aY, V, aZ, a0, q, cd, ce, cf, W, cg, ch int32
	var ci, h, cj, X, a1, i, Y, Z, a2, ck, a3, cl, cm, cn, co, cp int32
	var a4, a5, a6, cq, a7, cr, cs, r, ct, e, a8, C, cu, a9, cv, ba int32
	var cw, bb, b, bc, cx int32
	_, _, _, _ = bO, bP, bQ, bS
	aa = l0 + 88
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab + 1
	if ab == 4000 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 0 {
		goto u
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	k = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bf != 0 {
		b = k
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if t != bg {
		goto i
	}
	bh = Fn64(m, l0)
	a = m.M
	if -1 < bh {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = k
a:
	bc = l0 + 88
	cx = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = cx + -1
	return b
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, be, 16915269)
	a = m.M
	goto h
u:
	s = m.G0
	ac = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ad = 8192
	if uint32(ac+ad) < uint32(s) {
		ah = 0
		goto w
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if bd != 0 {
		af = 1
		ag = ac
		goto x
	}
	Fn3722(m, j)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(j+788)))
	af = base.B2i32(uint32(s) <= uint32(ae+ad))
	ag = ae
x:
	ah = af & base.B2i32(uint32(ag+-16384) <= uint32(s))
w:
	m.G0 = s
	if ah == 0 {
		goto h
	}
	goto g
i:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(bj+t<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	bl = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	D = Fn261(m, l0)
	a = m.M
	if D == 0 {
		goto j
	}
	aj = 0
	bm = Fn68(m, aj, 6, l0, 12)
	a = m.M
	if bm == aj {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bn != 0 {
		goto y
	}
	b = D
	goto a
v:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bi != 0 {
		b = k
		goto a
	}
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t
	b = k
	goto a
k:
	b = 0
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t
	bq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bq != 0 {
		b = k
		goto a
	}
	E = Fn261(m, l0)
	a = m.M
	if E == 0 {
		goto b
	}
	an = l0 + 88
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao + 1
	if ao == 4000 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l != 0 {
		goto z
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ak = 0
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*int32)(unsafe.Add(a, uint32(bo+88)))
	if al == ak {
		am = ak
		goto A
	}
	bp = *(*int32)(unsafe.Add(a, uint32(al+4)))
	am = bp
A:
	if am == 0 {
		b = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto k
m:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bt != 0 {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = Fn2362(m, 4)
	a = m.M
	if F == 0 {
		goto B
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bv != 0 {
		goto n
	}
	av = l0 + 88
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + 1
	if aw == 4000 {
		goto C
	}
	bw = Fn4805(m)
	a = m.M
	bx = Fn3721(m, bw, 1)
	a = m.M
	if bx == 0 {
		goto D
	}
C:
	Fn95(m, l0)
	a = m.M
D:
	by = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if by != 0 {
		n = 0
		goto c
	}
	ax = l0 + 8
	bz = *(*int32)(unsafe.Add(a, uint32(ax)))
	bA = Fn70(m, l0, 12)
	a = m.M
	if bA == 0 {
		goto o
	}
	G = Fn261(m, l0)
	a = m.M
	if G == 0 {
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bB == 0 {
		n = G
		goto c
	}
	bC = Fn4117(m)
	a = m.M
	if bC == 0 {
		n = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
E:
	n = 0
c:
	ay = l0 + 88
	bD = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bD + -1
	if n != 0 {
		goto F
	}
	p = F
	aJ = bu
	d = 0
G:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aJ
	bN = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(d) < 1073741825 {
		goto H
	}
	bO = Fn4137(m)
	a = m.M
	c = 0
d:
	if c != 0 {
		goto I
	}
	aK = p
J:
	Fn2365(m, aK)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = Fn1132(m, bR)
	a = m.M
n:
	aL = l0 + 88
	bT = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bT + -1
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bs, 16915269)
	a = m.M
	goto m
z:
	u = m.G0
	ap = *(*int32)(unsafe.Add(a, uint32(l+788)))
	aq = 8192
	if uint32(ap+aq) < uint32(u) {
		au = 0
		goto K
	}
	br = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if br != 0 {
		as = 1
		at = ap
		goto L
	}
	Fn3722(m, l)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l+788)))
	as = base.B2i32(uint32(u) <= uint32(ar+aq))
	at = ar
L:
	au = as & base.B2i32(uint32(at+-16384) <= uint32(u))
K:
	m.G0 = u
	if au == 0 {
		goto m
	}
	goto l
I:
	if d < 1 {
		goto p
	}
	aM = d & 3
	if uint32(d) < 4 {
		aR = 0
		goto M
	}
	aN = 0
	aO = aN
	f = aN
N:
	y = 4
	z = c + y
	bU = *(*int32)(unsafe.Add(a, uint32(z)))
	A = p + f
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(bU+f))) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	bX = *(*int32)(unsafe.Add(a, uint32(A+y)))
	*(*int32)(unsafe.Add(a, uint32(bW+f+y))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	aP = 8
	bZ = *(*int32)(unsafe.Add(a, uint32(A+aP)))
	*(*int32)(unsafe.Add(a, uint32(bY+f+aP))) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	aQ = 12
	b1 = *(*int32)(unsafe.Add(a, uint32(A+aQ)))
	*(*int32)(unsafe.Add(a, uint32(b0+f+aQ))) = b1
	Q = aO + y
	if d&2147483644 != Q {
		aO = Q
		f = f + 16
		goto N
	}
	if aM == 0 {
		goto p
	}
	aR = Q
M:
	B = aR << 2
	aS = aM
O:
	aT = 4
	b2 = *(*int32)(unsafe.Add(a, uint32(c+aT)))
	b3 = *(*int32)(unsafe.Add(a, uint32(p+B)))
	*(*int32)(unsafe.Add(a, uint32(b2+B))) = b3
	aU = aS + -1
	if aU != 0 {
		B = B + aT
		aS = aU
		goto O
	}
p:
	Fn2365(m, p)
	a = m.M
	aV = l0 + 88
	b4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = b4 + -1
	aW = 12
	aX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+aW)))
	if aX != b5 {
		R = aX
		goto P
	}
	b6 = Fn64(m, l0)
	a = m.M
	if b6 < 0 {
		goto Q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = b7
P:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+R<<2)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ca != aW {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = R + 1
q:
	cb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cb != 0 {
		goto b
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if T+-1 < S {
		q = S
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	U = T<<2 + cc + -4
	aY = T
R:
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	aZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(aZ+-4) < 3 {
		goto S
	}
	if aZ != 0 {
		q = V
		goto r
	}
S:
	a0 = aY + -1
	if 0 < a0 {
		U = U + -4
		aY = a0
		goto R
	}
	q = V
r:
	if q == 0 {
		b = S
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(q+24)))
	ce = *(*int32)(unsafe.Add(a, uint32(q+20)))
	if c != 0 {
		goto T
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	W = Fn3603(m, 1, cf)
	a = m.M
	if W != 0 {
		goto U
	}
	r = 0
e:
	if r != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
V:
	ct = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = Fn4698(m, ct, 36)
	a = m.M
	if e != 0 {
		goto W
	}
	C = 0
X:
	if C == 0 {
		goto Y
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cu == 0 {
		b = C
		goto a
	}
Y:
	a9 = 0
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = *(*int32)(unsafe.Add(a, uint32(cv+88)))
	if ba == a9 {
		bb = a9
		goto Z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	bb = cw
Z:
	if bb == 0 {
		b = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto k
F:
	v = 0
	az = n
	H = v
	I = v
	J = v
	K = v
	L = 1
	w = F
aa:
	if H == L {
		goto ab
	}
	x = w
	aB = L
ac:
	*(*int32)(unsafe.Add(a, uint32(x+J))) = az
	aC = 8
	aD = 1
	aE = H + aD
	bE = *(*int32)(unsafe.Add(a, uint32(l0+aC)))
	aF = l0 + 88
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG + aD
	if aG == 4000 {
		goto ad
	}
	bF = Fn4805(m)
	a = m.M
	bG = Fn3721(m, bF, 1)
	a = m.M
	if bG == 0 {
		goto ae
	}
ad:
	Fn95(m, l0)
	a = m.M
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bH != 0 {
		o = 0
		goto f
	}
	aH = l0 + 8
	bI = *(*int32)(unsafe.Add(a, uint32(aH)))
	bJ = Fn70(m, l0, 12)
	a = m.M
	if bJ == 0 {
		goto s
	}
	N = Fn261(m, l0)
	a = m.M
	if N == 0 {
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bK == 0 {
		o = N
		goto f
	}
	bL = Fn4117(m)
	a = m.M
	if bL == 0 {
		o = N
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
af:
	o = 0
f:
	aI = l0 + 88
	bM = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bM + -1
	if o != 0 {
		az = o
		H = aE
		I = I + 2
		J = J + 4
		K = K + aC
		L = aB
		w = x
		goto aa
	}
	p = x
	aJ = bE
	d = aE
	goto G
o:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bz
	goto E
ab:
	aA = Fn2364(m, w, K)
	a = m.M
	if aA == 0 {
		aK = w
		goto J
	}
	x = aA
	aB = I
	goto ac
s:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bI
	goto af
H:
	if d != 0 {
		goto ag
	}
	O = 0
ah:
	if !(uint32(O) < 4294967284) {
		bP = Fn4137(m)
		a = m.M
		c = 0
		goto d
	}
	P = O + 12
	g = Fn4698(m, bN, P)
	a = m.M
	if g != 0 {
		goto ai
	}
	bQ = Fn4137(m)
	a = m.M
	c = 0
	goto d
ag:
	O = d<<2 + -4
	goto ah
ai:
	if P == 0 {
		goto aj
	}
	base.MemoryFill(m, g, int32(0), P)
aj:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	c = g
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto q
T:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	ci = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = Fn3603(m, ch+1, ci)
	a = m.M
	if h != 0 {
		goto ak
	}
	r = 0
	goto e
U:
	cg = *(*int32)(unsafe.Add(a, uint32(W+4)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = E
	r = W
	goto e
ak:
	cj = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = E
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if X < 2 {
		goto t
	}
	if X == 2 {
		a5 = 1
		goto al
	}
	a1 = X + -1
	i = 4
	Y = 0
am:
	Z = 4
	a2 = h + Z
	ck = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = c + Z
	cl = *(*int32)(unsafe.Add(a, uint32(a3)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+i+-4)))
	*(*int32)(unsafe.Add(a, uint32(ck+i))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(a2)))
	co = *(*int32)(unsafe.Add(a, uint32(a3)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+i)))
	*(*int32)(unsafe.Add(a, uint32(cn+i+Z))) = cp
	a4 = Y + 2
	if a1&-2 != a4 {
		i = i + 8
		Y = a4
		goto am
	}
	if a1&1 == 0 {
		goto t
	}
	a5 = Y + 3
al:
	a6 = 4
	cq = *(*int32)(unsafe.Add(a, uint32(h+a6)))
	a7 = a5 << 2
	cr = *(*int32)(unsafe.Add(a, uint32(c+a6)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+a7+-4)))
	*(*int32)(unsafe.Add(a, uint32(cq+a7))) = cs
t:
	r = h
	goto e
W:
	a8 = 28
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	*(*int32)(unsafe.Add(a, uint32(e+32))) = cd
	*(*int32)(unsafe.Add(a, uint32(e+a8))) = ce
	*(*int32)(unsafe.Add(a, uint32(e+24))) = bk
	*(*int32)(unsafe.Add(a, uint32(e+20))) = bl
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 2
	*(*int32)(unsafe.Add(a, uint32(e+4))) = r
	C = e
	goto X
}
func Fn468(m *base.Module, l0 int32) int32 {
	a := m.M
	var bD, f, bE, bF, bG, bH, ad, y, bI, bJ, bK, ae, af, ag, ah, bL int32
	var bM, ai, g, n, bN, bO, aj, bP, bQ, N, ak, bR, bS, bT, al, am int32
	var bU, an, ao, O, ap, aq, bV, ar, as, z, at, bW, bX, au, av, aw int32
	var P, Q, bY, o, bZ, ax, t, ay, j, R, az, b0, b1, aA, aB, k int32
	var aC, p, b2, aD, aE, S, aF, aG, b3, aH, aI, A, aJ, b4, b5, aK int32
	var b6, b7, T, b8, b9, B, aL, ca, cb, aM, aN, cc, cd, ce, aO, cf int32
	var aP, cg, d, ch, C, ci, D, cj, aQ, E, ck, U, q, aR, aS, aT int32
	var aU, V, aV, aW, aX, W, aY, aZ, cl, u, a0, cm, X, r, cn, co int32
	var a1, b, a2, a3, cp, h, a4, F, G, v, c, i, Y, cq, a5, cr int32
	var a6, cs, l, w, ct, cu, cv, H, a7, cw, a8, a9, ba, bb, cx, bc int32
	var bd, be, cy, Z, cz, cA, bf, bg, cB, I, cC, J, cD, bh, K, cE int32
	var aa, s, bi, bj, bk, bl, ab, bm, bn, bo, ac, bp, bq, cF, x, br int32
	var bs, L, bt, bu, cG, cH, cI, bv, bw, bx, e int32
	var by, bz, bA, bB, bC int64
	_, _, _ = b0, co, cy
	bD = m.G0
	f = bD - 16
	m.G0 = f
	bE = *(*int32)(unsafe.Add(a, uint32(l0+2692)))
	if bE != 0 {
		goto n
	}
	bF = Fn495(m, 38, 39, 40, l0)
	a = m.M
	if bF != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2696))) = 1
	bG = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if bG != 0 {
		goto B
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if bH == 0 {
		goto o
	}
B:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad == 0 {
		goto o
	}
	Fn2365(m, ad)
	a = m.M
o:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = by
	e = 0
a:
	m.G0 = f + 16
	return e
n:
	y = *(*int32)(unsafe.Add(a, uint32(l0+2716)))
	if y != 0 {
		goto C
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0+2692)))
	if bI != 2 {
		goto p
	}
C:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if bJ != 0 {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	if 0 < bK {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ae
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = ae
q:
	if y == 0 {
		goto p
	}
	af = l0 + 2720
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag != 0 {
		goto D
	}
	ah = Fn849(m, y)
	a = m.M
	if ah != 0 {
		g = ah
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2696))) = 1
	bL = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if bL != 0 {
		goto E
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if bM == 0 {
		goto s
	}
E:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai == 0 {
		goto s
	}
	Fn2365(m, ai)
	a = m.M
s:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = bz
	e = 0
	goto a
k:
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		goto t
	}
	Fn2144(m, g)
	a = m.M
t:
	e = 0
	goto a
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aL = l0 + 4
	ca = *(*int32)(unsafe.Add(a, uint32(aL)))
	if B != ca {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 11
	e = 0
	goto a
p:
	P = l0 + 8
	Q = 0
G:
	bY = Fn450(m, l0, 1024)
	a = m.M
	if bY == 0 {
		e = Q
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(P)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ax = bZ - o
	t = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	Fn12626(m, t)
	a = m.M
	if ax+-1 < 1 {
		k = o
		goto e
	}
	ay = ax
	j = o
H:
	R = Fn12648(m, t)
	a = m.M
	switch R + 1 {
	case 0:
		k = j
		goto e
	default:
	case 14:
		goto I
	}
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(R)
	if R == 10 {
		goto J
	}
	aA = j + 1
	aB = ay + -1
	if aB < 2 {
		k = aA
		goto e
	}
	ay = aB
	j = aA
	goto H
r:
	n = Fn3114(m, g, f+8)
	a = m.M
	if n != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2696))) = 1
	bN = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if bN != 0 {
		goto L
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if bO == 0 {
		goto u
	}
L:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj == 0 {
		goto u
	}
	Fn2365(m, aj)
	a = m.M
u:
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = bA
	goto k
D:
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	g = ag
	goto r
K:
	bP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bQ = Fn450(m, l0, bP+2)
	a = m.M
	if bQ == 0 {
		goto k
	}
	N = l0 + 8
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ak == 0 {
		goto M
	}
	bR = *(*int32)(unsafe.Add(a, uint32(N)))
	base.MemoryCopy(m, bR, n, ak)
M:
	bS = *(*int32)(unsafe.Add(a, uint32(N)))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = bS + bT
	*(*int32)(unsafe.Add(a, uint32(N))) = al
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(am)
	bU = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bU == am {
		goto N
	}
	if n == 0 {
		goto v
	}
	an = l0 + 16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	O = Fn12685(m, n)
	a = m.M
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n+O-base.B2i32(0 < O)))))
	aq = O + base.B2i32(ap != 10)
	bV = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ar = bV - ao
	as = aq + ar
	z = Fn2364(m, ao, as+1)
	a = m.M
	if z != 0 {
		goto O
	}
	at = *(*int32)(unsafe.Add(a, uint32(an)))
	if at == 0 {
		goto P
	}
	Fn2365(m, at)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 15
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = 0
	au = -1
Q:
	if au == -1 {
		goto k
	}
N:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
	goto d
v:
	au = 0
	goto Q
O:
	bW = Fn12681(m, z+ar, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4]))) = 0
	if ap == 10 {
		goto R
	}
	bX = 10
	*(*uint16)(unsafe.Add(a, uint32(z+as+-1))) = uint16(bX)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4]))) = 1
R:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bW + aq
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = z
	goto v
S:
	if p == 0 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b2 == 0 {
		goto T
	}
	if p == 0 {
		goto w
	}
	aD = l0 + 16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	S = Fn12685(m, p)
	a = m.M
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(p+S-base.B2i32(0 < S)))))
	aG = S + base.B2i32(aF != 10)
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aH = b3 - aE
	aI = aG + aH
	A = Fn2364(m, aE, aI+1)
	a = m.M
	if A != 0 {
		goto U
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aJ == 0 {
		goto V
	}
	Fn2365(m, aJ)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 15
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = 0
	aK = -1
W:
	if aK == -1 {
		e = Q
		goto a
	}
T:
	b6 = *(*int32)(unsafe.Add(a, uint32(P)))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = b6 + b7
	*(*int32)(unsafe.Add(a, uint32(P))) = T
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T == b8 {
		e = Q
		goto a
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(T+-1))))
	if b9 != 10 {
		goto G
	}
	goto d
e:
	Fn12644(m, t)
	a = m.M
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aC)
	if k == o {
		p = aC
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f+12))) = k - o
	p = o
X:
	goto S
J:
	k = j + 1
	goto e
I:
	az = Fn12648(m, t)
	a = m.M
	if az == 10 {
		goto Y
	}
	b0 = Fn12660(m, az, t)
	a = m.M
Y:
	b1 = 10
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(b1)
	k = j + 1
	goto e
w:
	aK = 0
	goto W
U:
	b4 = Fn12681(m, A+aH, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4]))) = 0
	if aF == 10 {
		goto Z
	}
	b5 = 10
	*(*uint16)(unsafe.Add(a, uint32(A+aI+-1))) = uint16(b5)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4]))) = 1
Z:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = b4 + aG
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = A
	goto w
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4]))) = 0
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(B+-1))))
	if cb == 10 {
		goto aa
	}
	aM = l0 + 8
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = B + aN
	cc = 10
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(aM)))
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(cd))) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4]))) = aN
aa:
	*(*int32)(unsafe.Add(a, uint32(l0+476))) = 0
	aO = l0 + 464
	cf = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = cf + 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	cg = *(*int32)(unsafe.Add(a, uint32(l0+2692)))
	if cg == 2 {
		r = aP
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d&3 == 0 {
		q = d
		goto f
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ch != 0 {
		goto ab
	}
	a0 = d - d
ac:
	cm = Fn496(m, d, a0, l0, 40)
	a = m.M
	if cm != 0 {
		goto ad
	}
	e = 0
	goto a
l:
	if y != 0 {
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0+2692)))
	if cn != 2 {
		goto c
	}
	co = base.B2i32(r < 3)
	if r < 3 {
		goto ae
	}
	a1 = aL
af:
	b = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+2700)))
	if a2 != 0 {
		goto ag
	}
	if r < 3 {
		goto ah
	}
	a3 = r
ai:
	cp = m.G0
	h = cp - 32
	m.G0 = h
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a4 != 0 {
		goto aj
	}
	Z = 1
x:
	m.G0 = h + 32
	if Z != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2696))) = 1
	cz = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if cz != 0 {
		goto ak
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if cA == 0 {
		goto y
	}
ak:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bf == 0 {
		goto y
	}
	Fn2365(m, bf)
	a = m.M
y:
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = bB
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = bB
	e = 0
	goto a
ad:
	X = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	if X < 2 {
		r = X
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2692))) = 2
	r = X
	goto l
g:
	a0 = u - d
	goto ac
f:
	aR = q + -5
	aS = q + -4
al:
	aT = 4
	aU = aR + aT
	V = aS + aT
	aV = *(*int32)(unsafe.Add(a, uint32(V)))
	aW = -2139062144
	if (16843008-aV|aV)&aW == aW {
		aR = aU
		aS = V
		goto al
	}
	aX = aU
	W = V
am:
	aY = 1
	aZ = aX + aY
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cl != 0 {
		aX = aZ
		W = W + aY
		goto am
	}
	u = aZ
	goto g
ab:
	C = d + 1
	if C&3 == 0 {
		q = C
		goto f
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ci == 0 {
		u = C
		goto g
	}
	D = d + 2
	if D&3 == 0 {
		q = D
		goto f
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cj == 0 {
		u = D
		goto g
	}
	aQ = 3
	E = d + aQ
	if E&aQ == 0 {
		q = E
		goto f
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ck == 0 {
		u = E
		goto g
	}
	U = d + 4
	if U&3 != 0 {
		u = U
		goto g
	}
	q = U
	goto f
an:
	*(*int32)(unsafe.Add(a, uint32(l0+2696))) = 1
	cH = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if cH != 0 {
		goto ao
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if cI == 0 {
		goto z
	}
ao:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bv == 0 {
		goto z
	}
	Fn2365(m, bv)
	a = m.M
z:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = bC
	e = bg
	goto a
c:
	cG = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	e = base.B2i32(cG == 10)
	goto a
ae:
	a1 = l0
	goto af
ag:
	bg = 0
	if b&3 == bg {
		s = b
		goto h
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cB != 0 {
		goto ap
	}
	br = b - b
aq:
	bs = 0
	L = Fn3079(m, b, br, a2, bs)
	a = m.M
	if L == bs {
		goto an
	}
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bt {
		goto c
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bu
	if bu != 0 {
		goto c
	}
	Fn2144(m, L)
	a = m.M
	goto c
ah:
	a3 = 1
	goto ai
aj:
	F = b
	G = a3
	v = a4
	c = b
ar:
	if -1 < base.I32_extend8_s(v) {
		H = 1
		goto m
	}
	i = v & 255
	if 223 < uint32(i) {
		goto as
	}
	if uint32(i) < 194 {
		goto b
	}
	l = 2
	w = 0
j:
	ct = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	if -65 < ct {
		goto b
	}
	if uint32(i) < 224 {
		H = l
		goto m
	}
	cu = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	if -65 < cu {
		goto b
	}
	if w != 0 {
		H = l
		goto m
	}
	cv = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	if -65 < cv {
		goto b
	}
	H = l
m:
	a7 = 1
	cw = base.B2i32(v&255 == 10)
	if v&255 == 10 {
		goto at
	}
	a8 = F
au:
	a9 = c + H
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if ba != 0 {
		F = a8
		G = G + cw
		v = ba
		c = a9
		goto ar
	}
	Z = a7
	goto x
b:
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = F
	*(*int32)(unsafe.Add(a, uint32(l0+464))) = G
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = c
	bb = *(*int32)(unsafe.Add(a, uint32(l0+2284)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = G
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	bc = 17063712
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bc
	if bb != 0 {
		goto av
	}
	bd = bc
aw:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bd
	be = c - F + 1
	cy = Fn486(m, l0, be, be, 16837047, h)
	a = m.M
	Z = 0
	goto x
as:
	if 239 < uint32(i) {
		goto ax
	}
	Y = 3
	switch i + -224 {
	case 0:
		goto ay
	default:
		l = Y
		w = 1
		goto j
	case 13:
		goto az
	}
A:
	l = 4
	w = 0
	goto j
ay:
	a6 = 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c+a6))))
	if 160 <= uint32(cs) {
		l = Y
		w = a6
		goto j
	}
	goto b
az:
	a5 = 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c+a5))))
	if 159 < uint32(cr) {
		goto b
	}
	l = Y
	w = a5
	goto j
ax:
	if 244 < uint32(i) {
		goto b
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if 143 < uint32(cq) {
		goto aA
	}
	if i == 240 {
		goto b
	}
	goto A
aA:
	if i != 244 {
		goto A
	}
	goto b
at:
	a8 = c + a7
	goto au
av:
	bd = 17052385
	goto aw
i:
	br = x - b
	goto aq
h:
	bi = s + -5
	bj = s + -4
aB:
	bk = 4
	bl = bi + bk
	ab = bj + bk
	bm = *(*int32)(unsafe.Add(a, uint32(ab)))
	bn = -2139062144
	if (16843008-bm|bm)&bn == bn {
		bi = bl
		bj = ab
		goto aB
	}
	bo = bl
	ac = ab
aC:
	bp = 1
	bq = bo + bp
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cF != 0 {
		bo = bq
		ac = ac + bp
		goto aC
	}
	x = bq
	goto i
ap:
	I = b + 1
	if I&3 == 0 {
		s = I
		goto h
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cC == 0 {
		x = I
		goto i
	}
	J = b + 2
	if J&3 == 0 {
		s = J
		goto h
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cD == 0 {
		x = J
		goto i
	}
	bh = 3
	K = b + bh
	if K&bh == 0 {
		s = K
		goto h
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cE == 0 {
		x = K
		goto i
	}
	aa = b + 4
	if aa&3 != 0 {
		x = aa
		goto i
	}
	s = aa
	goto h
}
func Fn766(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, as, b, at, au, C, Q, e, R, av, q, S, T, r, aw, U int32
	var V, D, E, ax, W, X, F, G, ay, Y, az, Z, aA, aa, ab, aB int32
	var aC, aD, aE, aF, aG, aH, s, f, g, H, aI, aJ, aK, t, I, aL int32
	var aM, ac, aN, d, ad, ae, u, aO, aP, af, c, J, aQ, aR, v, k int32
	var w, l, ag, aS, ah, x, ai, aT, aj, y, ak, al, K, aU, am, aV int32
	var an, ao, z, aW, L, aX, aY, N, aZ, h, i, ap, a0, n, o, a1 int32
	var a2, j, A, aq, ar, B, a3, a4, O, a5, p int32
	_, _, _ = aG, aN, a2
	P = 0
	as = m.G0
	b = as - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	at = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+87))))
	if au&16 == P {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Q = C & 32
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if C&64 != 0 {
		goto p
	}
	R = l0 + 28
	if Q != 0 {
		q = R
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	q = av
q:
	if 1 <= e {
		goto r
	}
	S = 0
	n = S
	o = S
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	a1 = *(*int32)(unsafe.Add(a, _consts[5]))
	a2 = Fn4103(m, a1, 16938439, b+16)
	a = m.M
	j = n
s:
	if j == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(j+256)))
	if A == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	if ar != 0 {
		goto f
	}
	Fn2144(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	if a3 != 0 {
		goto t
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7]))) = 1
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8]))) = j
e:
	O = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a5 == O {
		p = O
		goto c
	}
	Fn515(m, b+20)
	a = m.M
	p = O
c:
	m.G0 = b + 64
	return p
i:
	a0 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, a0, 16808013)
	a = m.M
	j = ap
	goto s
a:
	if i != -1 {
		n = h
		o = i
		goto b
	}
	ap = h
	goto i
g:
	g = base.I32_div_s(s, int32(2))
	H = base.B2i32(l1 != 0)
	if -1 < g {
		goto u
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aJ, 17003519)
	a = m.M
	c = aI
j:
	if c == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if J == 0 {
		v = c
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if aQ == 0 {
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(J+20)))
	v = aR
k:
	k = f + s
	if uint32(k) <= uint32(f) {
		z = v
		goto d
	}
	w = f
	l = v
w:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[9]))))
	if aS&8 == 0 {
		y = w
		ak = ag
		goto l
	}
	ah = w + 1
	if uint32(k) <= uint32(ah) {
		z = l
		goto d
	}
	x = ah
x:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[9]))))
	if aT&8 == 0 {
		y = x
		ak = ai
		goto l
	}
	aj = x + 1
	if uint32(k) <= uint32(aj) {
		z = l
		goto d
	}
	x = aj
	goto x
y:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	s = e
	f = aH
	goto g
o:
	az = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(az+80)))
	if Z != 0 {
		goto z
	}
	aa = 0
A:
	if aa == 0 {
		goto B
	}
	ab = 0
	aB = Fn516(m, l0, b+20, ab)
	a = m.M
	if aB != 0 {
		p = ab
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	s = aD
	f = aC
	goto g
p:
	if Q == 0 {
		goto y
	}
	s = e
	f = l0 + 20
	goto g
r:
	switch int32(uint32(C)>>2)&7 + -1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	X = 0
	F = q
	G = X
E:
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(ay) <= 127 {
		goto F
	}
	n = X
	o = G
	goto b
D:
	V = 0
	D = q
	E = V
G:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if uint32(ax) <= 127 {
		goto H
	}
	n = V
	o = E
	goto b
C:
	T = 0
	r = T
I:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(q+r))))
	if 0 <= aw {
		goto J
	}
	n = T
	o = r
	goto b
K:
	h = 0
	i = e
	goto a
J:
	U = r + 1
	if e != U {
		r = U
		goto I
	}
	goto K
L:
	h = 0
	i = e
	goto a
H:
	W = E + 1
	if e != W {
		D = D + 2
		E = W
		goto G
	}
	goto L
M:
	h = 0
	i = e
	goto a
F:
	Y = G + 1
	if e != Y {
		F = F + 4
		G = Y
		goto E
	}
	goto M
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[10]))
	aG = Fn4103(m, aF, 16976532, b)
	a = m.M
	p = aE
	goto c
z:
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = base.B2i32(aA != 0)
	goto A
u:
	aK = 0
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	I = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[8])))
	if I == aK {
		goto N
	}
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[8]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7]))) = aM + -1
	d = I
O:
	*(*int32)(unsafe.Add(a, uint32(d+268))) = H ^ 1
	*(*int32)(unsafe.Add(a, uint32(d+264))) = H
	*(*int64)(unsafe.Add(a, uint32(d+256))) = 0
	if g == 0 {
		af = d
		goto P
	}
	if uint32(g) < 257 {
		goto h
	}
	if H == 0 {
		goto Q
	}
	ad = Fn640(m, 0, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+256))) = ad
	if ad != 0 {
		goto h
	}
R:
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	aO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	if aO != 0 {
		goto S
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7]))) = 1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8]))) = d
m:
	af = 0
P:
	c = af
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(d+260))) = g
	c = d
	goto j
N:
	ac = Fn2362(m, 272)
	a = m.M
	if ac != 0 {
		d = ac
		goto O
	}
	aN = Fn4137(m)
	a = m.M
	goto m
Q:
	ae = Fn740(m, 0, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+256))) = ae
	if ae != 0 {
		goto h
	}
	goto R
S:
	Fn2365(m, d)
	a = m.M
	goto m
v:
	v = J + 16
	goto k
d:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aW == 0 {
		goto T
	}
	Fn515(m, b+20)
	a = m.M
T:
	L = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if L == 0 {
		N = c
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if aX == 0 {
		goto U
	}
	aY = *(*int32)(unsafe.Add(a, uint32(L+20)))
	N = aY
n:
	aZ = Fn744(m, c, z-N)
	a = m.M
	p = aZ
	goto c
V:
	z = an
	goto d
l:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[11]))))
	if !(uint32(al) < 16) {
		h = c
		i = y - f
		goto a
	}
	K = y + 1
	if uint32(k) <= uint32(K) {
		ap = c
		goto i
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[11]))))
	if !(uint32(am) < 16) {
		h = c
		i = K - f
		goto a
	}
	aV = am | al<<4
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aV)
	an = l + 1
	ao = y + 2
	if uint32(ao) < uint32(k) {
		w = ao
		l = an
		goto w
	}
	goto V
U:
	N = L + 16
	goto n
t:
	Fn2365(m, j)
	a = m.M
	goto e
}
func Fn949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, aI, aJ, aK, o, R, aL, aM, aN, aO, aP, p, S, aQ, T, aR int32
	var aS, q, aT, aU, aV, H, U, aW, V, aX, W, aY, aZ, r, a0, a1 int32
	var a2, I, X, a3, Y, a4, Z, a5, a6, s, a7, a8, a9, J, aa, ba int32
	var ab, bb, ac, bc, bd, t, be, bf, bg, K, ad, bh, ae, bi, af, bj int32
	var bk, u, bl, bm, bn, L, ag, bo, ah, bp, ai, bq, br, v, bs, bt int32
	var bu, N, aj, bv, ak, bw, al, w, bx, by, bz, b, bA, bB, bC, am int32
	var bD, x, an, bE, bF, bG, c, bH, bI, bJ, ao, bK, y, ap, bL, bM int32
	var bN, d, bO, bP, bQ, aq, bR, z, ar, bS, bT, bU, e, bV, bW, bX int32
	var as, bY, A, bZ, b0, b1, f, b2, b3, b4, at, b5, B, b6, b7, b8 int32
	var g, b9, ca, cb, au, cc, C, cd, ce, cf, h, cg, ch, ci, av, cj int32
	var ck, cl, D, cm, cn, co, O, aw, cp, ax, cq, ay, E, cr, cs, ct int32
	var i, cu, cv, cw, az, cx, F, cy, cz, cA, j, cB, cC, cD, aA, cE int32
	var aB, aC, n, aD, cF, cG, cH, k, cI, cJ, cK, aE, cL, G, aF, cM int32
	var cN, cO, l, cP, cQ, cR, aG, cS, P, Q, cT int32
	_, _, _, _, _, _, _, _, _, _, _, _ = aP, bD, bK, bR, bY, b5, cc, cj, cx, cE, cL, cS
	if l0 == 20157512 {
		goto f
	}
	if l2 == 0 {
		goto b
	}
	aH = 148
	aI = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	aJ = *(*int32)(unsafe.Add(a, _consts[13]))
	if aI == aJ {
		goto e
	}
b:
	S = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if uint32(S+-16) < 3 {
		goto g
	}
	aQ = Fn4245(m, 16934727, S, 16, 18)
	a = m.M
	if aQ == 0 {
		goto a
	}
g:
	T = 16
	aR = *(*int32)(unsafe.Add(a, uint32(l1+T)))
	aS = m.G0
	q = aS - T
	m.G0 = q
	aT = Fn1653(m, aR, q+12)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aU == 0 {
		H = aT
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aV, 16791302)
	a = m.M
	H = -1
h:
	m.G0 = q + 16
	if H != -1 {
		goto i
	}
	U = 0
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(aW+88)))
	if V == U {
		W = U
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = aX
j:
	if W != 0 {
		goto a
	}
i:
	aY = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	aZ = m.G0
	r = aZ - 16
	m.G0 = r
	a0 = Fn1653(m, aY, r+12)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if a1 == 0 {
		I = a0
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, a2, 16791302)
	a = m.M
	I = -1
k:
	m.G0 = r + 16
	if I != -1 {
		goto l
	}
	X = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(a3+88)))
	if Y == X {
		Z = X
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = a4
m:
	if Z != 0 {
		goto a
	}
l:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	a6 = m.G0
	s = a6 - 16
	m.G0 = s
	a7 = Fn1653(m, a5, s+12)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if a8 == 0 {
		J = a7
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, a9, 16791302)
	a = m.M
	J = -1
n:
	m.G0 = s + 16
	if J != -1 {
		goto o
	}
	aa = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, uint32(ba+88)))
	if ab == aa {
		ac = aa
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = bb
p:
	if ac != 0 {
		goto a
	}
o:
	bc = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bd = m.G0
	t = bd - 16
	m.G0 = t
	be = Fn1653(m, bc, t+12)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bf == 0 {
		K = be
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bg, 16791302)
	a = m.M
	K = -1
q:
	m.G0 = t + 16
	if K != -1 {
		goto r
	}
	ad = 0
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int32)(unsafe.Add(a, uint32(bh+88)))
	if ae == ad {
		af = ad
		goto s
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = bi
s:
	if af != 0 {
		goto a
	}
r:
	bj = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	bk = m.G0
	u = bk - 16
	m.G0 = u
	bl = Fn1653(m, bj, u+12)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bm == 0 {
		L = bl
		goto t
	}
	bn = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bn, 16791302)
	a = m.M
	L = -1
t:
	m.G0 = u + 16
	if L != -1 {
		goto u
	}
	ag = 0
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(bo+88)))
	if ah == ag {
		ai = ag
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = bp
v:
	if ai != 0 {
		goto a
	}
u:
	bq = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	br = m.G0
	v = br - 16
	m.G0 = v
	bs = Fn1653(m, bq, v+12)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if bt == 0 {
		N = bs
		goto w
	}
	bu = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bu, 16791302)
	a = m.M
	N = -1
w:
	m.G0 = v + 16
	if N != -1 {
		goto x
	}
	aj = 0
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = *(*int32)(unsafe.Add(a, uint32(bv+88)))
	if ak == aj {
		al = aj
		goto y
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	al = bw
y:
	if al != 0 {
		goto a
	}
x:
	w = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	bx = *(*int32)(unsafe.Add(a, uint32(w+4)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx+87))))
	if by&8 != 0 {
		goto z
	}
	bz = m.G0
	b = bz - 16
	m.G0 = b
	bA = *(*int32)(unsafe.Add(a, _consts[10]))
	if w != 20198636 {
		goto A
	}
	am = 16920033
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16841824
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16999783
	*(*int32)(unsafe.Add(a, uint32(b))) = 16934727
	bD = Fn4103(m, bA, 16847981, b)
	a = m.M
	m.G0 = b + 16
	return 0
c:
	cT = Fn950(m, H, I, J, K, L, N, w, x, y, z, A, B, C, O, E, F, Q, P)
	a = m.M
	return cT
a:
	return 0
e:
	aK = m.G0
	o = aK - 16
	m.G0 = o
	R = 1
	if l2 == 0 {
		p = R
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aL == 20190240 {
		goto C
	}
	Fn4147(m, 16961155, 2949)
	a = m.M
	p = 0
d:
	m.G0 = o + 16
	if p == 0 {
		goto a
	}
	goto b
f:
	if l2 == 0 {
		goto b
	}
	goto e
C:
	aM = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if aM == 0 {
		p = R
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 16934727
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[10]))
	aP = Fn4103(m, aO, 16806929, o)
	a = m.M
	p = aN
	goto d
z:
	x = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	an = 4
	bE = *(*int32)(unsafe.Add(a, uint32(x+an)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE+87))))
	if bF&an != 0 {
		goto D
	}
	bG = m.G0
	c = bG - 16
	m.G0 = c
	bH = *(*int32)(unsafe.Add(a, _consts[10]))
	if x != 20198636 {
		goto E
	}
	ao = 16920033
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16924954
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16999580
	*(*int32)(unsafe.Add(a, uint32(c))) = 16934727
	bK = Fn4103(m, bH, 16847981, c)
	a = m.M
	m.G0 = c + 16
	return 0
A:
	bB = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+12)))
	am = bC
	goto B
D:
	y = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	ap = 4
	bL = *(*int32)(unsafe.Add(a, uint32(y+ap)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL+87))))
	if bM&ap != 0 {
		goto G
	}
	bN = m.G0
	d = bN - 16
	m.G0 = d
	bO = *(*int32)(unsafe.Add(a, _consts[10]))
	if y != 20198636 {
		goto H
	}
	aq = 16920033
I:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16924954
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16999421
	*(*int32)(unsafe.Add(a, uint32(d))) = 16934727
	bR = Fn4103(m, bO, 16847981, d)
	a = m.M
	m.G0 = d + 16
	return 0
E:
	bI = *(*int32)(unsafe.Add(a, uint32(x+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	ao = bJ
	goto F
G:
	z = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	ar = 4
	bS = *(*int32)(unsafe.Add(a, uint32(z+ar)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS+87))))
	if bT&ar != 0 {
		goto J
	}
	bU = m.G0
	e = bU - 16
	m.G0 = e
	bV = *(*int32)(unsafe.Add(a, _consts[10]))
	if z != 20198636 {
		goto K
	}
	as = 16920033
L:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16924954
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17002875
	*(*int32)(unsafe.Add(a, uint32(e))) = 16934727
	bY = Fn4103(m, bV, 16847981, e)
	a = m.M
	m.G0 = e + 16
	return 0
H:
	bP = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	aq = bQ
	goto I
J:
	A = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	bZ = *(*int32)(unsafe.Add(a, uint32(A+4)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+87))))
	if b0&16 != 0 {
		goto M
	}
	b1 = m.G0
	f = b1 - 16
	m.G0 = f
	b2 = *(*int32)(unsafe.Add(a, _consts[10]))
	if A != 20198636 {
		goto N
	}
	at = 16920033
O:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17002172
	*(*int32)(unsafe.Add(a, uint32(f))) = 16934727
	b5 = Fn4103(m, b2, 16847981, f)
	a = m.M
	m.G0 = f + 16
	return 0
K:
	bW = *(*int32)(unsafe.Add(a, uint32(z+4)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	as = bX
	goto L
M:
	B = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	b6 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+87))))
	if b7&16 != 0 {
		goto P
	}
	b8 = m.G0
	g = b8 - 16
	m.G0 = g
	b9 = *(*int32)(unsafe.Add(a, _consts[10]))
	if B != 20198636 {
		goto Q
	}
	au = 16920033
R:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 17001828
	*(*int32)(unsafe.Add(a, uint32(g))) = 16934727
	cc = Fn4103(m, b9, 16847981, g)
	a = m.M
	m.G0 = g + 16
	return 0
N:
	b3 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+12)))
	at = b4
	goto O
P:
	C = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	cd = *(*int32)(unsafe.Add(a, uint32(C+4)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd+87))))
	if ce&16 != 0 {
		goto S
	}
	cf = m.G0
	h = cf - 16
	m.G0 = h
	cg = *(*int32)(unsafe.Add(a, _consts[10]))
	if C != 20198636 {
		goto T
	}
	av = 16920033
U:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 17001352
	*(*int32)(unsafe.Add(a, uint32(h))) = 16934727
	cj = Fn4103(m, cg, 16847981, h)
	a = m.M
	m.G0 = h + 16
	return 0
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(B+4)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	au = cb
	goto R
S:
	ck = *(*int32)(unsafe.Add(a, uint32(l1+68)))
	cl = m.G0
	D = cl - 16
	m.G0 = D
	cm = Fn1653(m, ck, D+12)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if cn == 0 {
		O = cm
		goto V
	}
	co = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, co, 16791302)
	a = m.M
	O = -1
V:
	m.G0 = D + 16
	if O != -1 {
		goto W
	}
	aw = 0
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*int32)(unsafe.Add(a, uint32(cp+88)))
	if ax == aw {
		ay = aw
		goto X
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	ay = cq
X:
	if ay != 0 {
		goto a
	}
W:
	E = *(*int32)(unsafe.Add(a, uint32(l1+72)))
	cr = *(*int32)(unsafe.Add(a, uint32(E+4)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr+87))))
	if cs&8 != 0 {
		goto Y
	}
	ct = m.G0
	i = ct - 16
	m.G0 = i
	cu = *(*int32)(unsafe.Add(a, _consts[10]))
	if E != 20198636 {
		goto Z
	}
	az = 16920033
aa:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16841824
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17000542
	*(*int32)(unsafe.Add(a, uint32(i))) = 16934727
	cx = Fn4103(m, cu, 16847981, i)
	a = m.M
	m.G0 = i + 16
	return 0
T:
	ch = *(*int32)(unsafe.Add(a, uint32(C+4)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+12)))
	av = ci
	goto U
Y:
	F = *(*int32)(unsafe.Add(a, uint32(l1+76)))
	cy = *(*int32)(unsafe.Add(a, uint32(F+4)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy+87))))
	if cz&8 != 0 {
		goto ab
	}
	cA = m.G0
	j = cA - 16
	m.G0 = j
	cB = *(*int32)(unsafe.Add(a, _consts[10]))
	if F != 20198636 {
		goto ac
	}
	aA = 16920033
ad:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16841824
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 17000170
	*(*int32)(unsafe.Add(a, uint32(j))) = 16934727
	cE = Fn4103(m, cB, 16847981, j)
	a = m.M
	m.G0 = j + 16
	return 0
Z:
	cv = *(*int32)(unsafe.Add(a, uint32(E+4)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+12)))
	az = cw
	goto aa
ab:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 17 <= aC {
		goto ae
	}
	P = aB
	Q = 0
	goto c
ac:
	cC = *(*int32)(unsafe.Add(a, uint32(F+4)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+12)))
	aA = cD
	goto ad
ae:
	n = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	aD = 4
	cF = *(*int32)(unsafe.Add(a, uint32(n+aD)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF+87))))
	if cG&aD != 0 {
		goto af
	}
	cH = m.G0
	k = cH - 16
	m.G0 = k
	cI = *(*int32)(unsafe.Add(a, _consts[10]))
	if n != 20198636 {
		goto ag
	}
	aE = 16920033
ah:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16924954
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 16999771
	*(*int32)(unsafe.Add(a, uint32(k))) = 16934727
	cL = Fn4103(m, cI, 16847981, k)
	a = m.M
	m.G0 = k + 16
	return 0
af:
	if aC == 17 {
		P = aB
		Q = n
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	aF = 4
	cM = *(*int32)(unsafe.Add(a, uint32(G+aF)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM+87))))
	if cN&aF != 0 {
		P = G
		Q = n
		goto c
	}
	cO = m.G0
	l = cO - 16
	m.G0 = l
	cP = *(*int32)(unsafe.Add(a, _consts[10]))
	if G != 20198636 {
		goto ai
	}
	aG = 16920033
aj:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16924954
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 16999531
	*(*int32)(unsafe.Add(a, uint32(l))) = 16934727
	cS = Fn4103(m, cP, 16847981, l)
	a = m.M
	m.G0 = l + 16
	goto a
ag:
	cJ = *(*int32)(unsafe.Add(a, uint32(n+4)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+12)))
	aE = cK
	goto ah
ai:
	cQ = *(*int32)(unsafe.Add(a, uint32(G+4)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+12)))
	aG = cR
	goto aj
}
func Fn1257(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, N, aX, e, aY, O, aZ, s, a0, a1, P, Q, n, R, S, d int32
	var a2, t, T, u, U, V, W, X, Y, v, Z, a3, aa, a4, a5, w int32
	var a6, a7, ab, ac, o, ad, ae, c, a8, x, af, y, ag, ah, a9, ai int32
	var aj, ak, al, am, z, an, ba, bb, A, bc, bd, ao, ap, p, aq, ar int32
	var b, be, B, as, C, at, au, av, aw, ax, ay, D, az, bf, aA, bg int32
	var aB, E, bh, aC, f, aD, bi, bj, aE, bk, aF, i, bl, j, F, aG int32
	var aH, k, aI, bm, bn, aJ, bo, aK, G, H, l, bp, I, q, bq, br int32
	var aL, bs, bt, aM, J, aN, aO, K, aP, g, aQ, bu, bv, aR, bw, aS int32
	var r, aT, h, aU, aV, aW int32
	L = 24
	N = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	aX = *(*int32)(unsafe.Add(a, uint32(N+52)))
	e = aX + -10
	aY = *(*int32)(unsafe.Add(a, uint32(N+L)))
	O = aY & 672
	if O == 512 {
		goto j
	}
	if O != 32 {
		goto k
	}
	aZ = 20179604
	if -1 < e {
		goto l
	}
	Fn4147(m, 16961392, 2056)
	a = m.M
	d = 0
m:
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+36))) = 20198637
	*(*int64)(unsafe.Add(a, uint32(d+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 0
	a2 = 5
	*(*uint8)(unsafe.Add(a, uint32(d+35))) = uint8(a2)
	t = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = T + 1
n:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < U {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = U + 1
o:
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	W = *(*int32)(unsafe.Add(a, uint32(V+3836)))
	X = W + 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	v = d + -8
	*(*int32)(unsafe.Add(a, uint32(Y))) = v
	Z = d + -4
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y | a3&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = u
	aa = V + 3824
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	*(*int32)(unsafe.Add(a, uint32(X))) = v
	return d
e:
	return aW
a:
	aW = 0
	goto e
k:
	bb = 20180164
	if -1 < e {
		goto p
	}
	Fn4147(m, 16961392, 2056)
	a = m.M
	b = 0
q:
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+36))) = 20198637
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
	be = 5
	*(*uint8)(unsafe.Add(a, uint32(b+35))) = uint8(be)
	B = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < as {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = as + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < at {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = at + 1
s:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	aw = *(*int32)(unsafe.Add(a, uint32(av+3836)))
	ax = aw + 4
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	D = b + -8
	*(*int32)(unsafe.Add(a, uint32(ay))) = D
	az = b + -4
	bf = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay | bf&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = C
	aA = av + 3824
	bg = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bg + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax))) = D
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(aB+124)))
	if E != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 0
	return b
j:
	a5 = 20180992
	if -1 < e {
		goto u
	}
	Fn4147(m, 16961392, 2056)
	a = m.M
	c = 0
v:
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+36))) = 20198637
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	a8 = 5
	*(*uint8)(unsafe.Add(a, uint32(c+35))) = uint8(a8)
	x = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < af {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = af + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
x:
	ah = c + -4
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+3836)))
	al = ak + 4
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a9&3 | am
	z = c + -8
	*(*int32)(unsafe.Add(a, uint32(am))) = z
	an = aj + 3824
	ba = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ba + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = z
	*(*int32)(unsafe.Add(a, uint32(c+16))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = ak
	*(*int32)(unsafe.Add(a, uint32(c+31))) = ai
	*(*int32)(unsafe.Add(a, uint32(c+28))) = ai
	return c
l:
	s = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[14]))
	a1 = *(*int32)(unsafe.Add(a, _consts[15]))
	P = 3
	Q = *(*int32)(unsafe.Add(a, _consts[16]))
	n = Fn4221(m, (a0+a1*e+P)&-4, (int32(uint32(Q)>>14)&1+base.B2i32(Q&24 != s))<<(uint(P)%32))
	a = m.M
	if n == s {
		S = s
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = aZ
	R = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < R {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = R + 1
z:
	Fn2197(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = e
	S = n
y:
	d = S
	goto m
u:
	w = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[18]))
	a7 = *(*int32)(unsafe.Add(a, _consts[19]))
	ab = 3
	ac = *(*int32)(unsafe.Add(a, _consts[20]))
	o = Fn4221(m, (a6+a7*e+ab)&-4, (int32(uint32(ac)>>14)&1+base.B2i32(ac&24 != w))<<(uint(ab)%32))
	a = m.M
	if o == w {
		ae = w
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = a5
	ad = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = ad + 1
B:
	Fn2197(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = e
	ae = o
A:
	c = ae
	goto v
p:
	A = 0
	bc = *(*int32)(unsafe.Add(a, _consts[22]))
	bd = *(*int32)(unsafe.Add(a, _consts[23]))
	ao = 3
	ap = *(*int32)(unsafe.Add(a, _consts[24]))
	p = Fn4221(m, (bc+bd*e+ao)&-4, (int32(uint32(ap)>>14)&1+base.B2i32(ap&24 != A))<<(uint(ao)%32))
	a = m.M
	if p == A {
		ar = A
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = bb
	aq = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < aq {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = aq + 1
D:
	Fn2197(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = e
	ar = p
C:
	b = ar
	goto q
t:
	bh = *(*int32)(unsafe.Add(a, uint32(aB+56)))
	aC = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	if aC == 0 {
		i = au
		goto c
	}
	f = aC
E:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(f+38))))
	if 2 < aD {
		goto f
	}
	if aD != 1 {
		goto F
	}
	i = f
c:
	bl = m.G0
	j = bl - 16
	m.G0 = j
	if i == 0 {
		goto g
	}
	if E < 1 {
		goto g
	}
	F = 0
	aG = i
G:
	aH = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	if aH == 0 {
		goto H
	}
	k = aH
I:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(k+38))))
	if 2 < aI {
		goto J
	}
	if aI == 1 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k+28)))
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	aJ = bn & -2
	bo = *(*int32)(unsafe.Add(a, uint32(aJ+120)))
	if uint32(aJ+bo<<1+128) <= uint32(bm) {
		goto h
	}
J:
	aK = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aK != 0 {
		k = aK
		goto I
	}
H:
	H = F + 1
K:
	l = Fn2567(m, H)
	a = m.M
	if l != 0 {
		goto L
	}
	h = 0
b:
	m.G0 = j + 16
	*(*int32)(unsafe.Add(a, uint32(b+28))) = h
	if h != 0 {
		aW = b
		goto e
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
	Fn2144(m, b)
	a = m.M
	goto a
M:
	i = au
	goto c
f:
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		f = aF
		goto E
	}
	goto M
F:
	bi = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = bj & -2
	bk = *(*int32)(unsafe.Add(a, uint32(aE+120)))
	if uint32(bi) < uint32(aE+bk<<1+128) {
		goto f
	}
	i = f
	goto c
L:
	I = 0
	q = i
N:
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	br = Fn4190(m, q)
	a = m.M
	aL = bq & -2
	bs = *(*int32)(unsafe.Add(a, uint32(aL+80)))
	bt = *(*int32)(unsafe.Add(a, uint32(aL+84)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(j))) = bs
	aM = Fn4647(m, 16984614, j)
	a = m.M
	if aM != 0 {
		goto O
	}
	J = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		h = J
		goto b
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		h = J
		goto b
	}
	Fn2144(m, l)
	a = m.M
	h = J
	goto b
g:
	bp = Fn2567(m, 0)
	a = m.M
	h = bp
	goto b
P:
	H = G
	goto K
h:
	G = F + 1
	if G < E {
		F = G
		aG = k
		goto G
	}
	goto P
Q:
	h = l
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(l+16+I<<2))) = aM
	K = 0
	aP = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if aP == K {
		r = K
		goto d
	}
	g = aP
R:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(g+38))))
	if 2 < aQ {
		goto i
	}
	if aQ != 1 {
		goto S
	}
	r = g
d:
	aT = I + 1
	if aT != H {
		I = aT
		q = r
		goto N
	}
	goto Q
T:
	r = K
	goto d
i:
	aS = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aS != 0 {
		g = aS
		goto R
	}
	goto T
S:
	bu = *(*int32)(unsafe.Add(a, uint32(g+28)))
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = bv & -2
	bw = *(*int32)(unsafe.Add(a, uint32(aR+120)))
	if uint32(bu) < uint32(aR+bw<<1+128) {
		goto i
	}
	r = g
	goto d
}
func Fn1380(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bc, b, x, N, y, z, O, P, Q, A, R, bd, S, B, C, be int32
	var bf, bg, t, bh, bi, bj, T, bk, bl, D, bm, U, bn, V, W, X int32
	var Y, c, bo, bp, bq, u, br, v, bs, Z, w, bt, E, g, aa, ab int32
	var ac, ad, F, ae, af, ag, G, ah, ai, bu, o, p, aj, ak, al, q int32
	var am, an, bv, ao, H, ap, aq, bw, bx, ar, by, as, at, au, bz, bA int32
	var av, bB, aw, r, ax, I, bC, ay, az, aA, aB, aC, s, d, aD, bD int32
	var bE, aE, bF, aF, bG, aG, bH, aH, bI, aI, bJ, aJ, bK, aK, bL, aL int32
	var bM, aM, bN, aN, bO, aO, bP, aP, bQ, bR, h, bS, J, K, bT, i int32
	var aQ, bU, bV, aR, aS, bW, j, aT, bX, bY, aU, f int32
	var bZ, b0, b1, k, l, b2, aV, n, b3, aW, L, aX, e, aY, aZ, a0 float64
	var a1, a2, a3, a4, a5, a6, a7, a8, a9 float64
	var ba, bb int64
	_ = bS
	bc = m.G0
	b = bc - 64
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if x == 20182860 {
		goto k
	}
	N = 20182860
	y = *(*int32)(unsafe.Add(a, uint32(x+172)))
	if y != 0 {
		goto l
	}
	z = x
m:
	if z != N {
		goto n
	}
	C = 1
f:
	if C == 0 {
		goto o
	}
k:
	bZ = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	l = bZ
p:
	if uint64(base.I64_reinterpret_f64(l)<<1) < 18437736874454810624 {
		goto q
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	Y = 0
	c = Fn5197(m, b2, 114, Y, 2, Y)
	a = m.M
	if c != 0 {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = Fn1132(m, bo)
	a = m.M
	f = bp
a:
	m.G0 = b + 64
	return f
g:
	r = b + 60
	bb = base.I64_reinterpret_f64(n)
	ax = 2047
	I = base.I32_wrap_i64(int64(uint64(bb)>>52)) & ax
	if I == ax {
		aW = n
		goto h
	}
	if I != 0 {
		goto s
	}
	if base.F64_ne(n, float64(0)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	L = n
i:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	az = -1021 - ay
	aA = 0
	if aA < az {
		goto u
	}
	aB = aA
v:
	aC = 1 - aB
	aX = Fn12596(m, L, aC)
	a = m.M
	s = 0
	d = *(*int32)(unsafe.Add(a, _consts[26]))
	aD = base.I32_trunc_sat_f64_s(aX)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d+aD))))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bD)
	bE = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bE)
	e = float64(16)
	aY = base.F64_mul(base.F64_sub(aX, base.F64_convert_i32_s(aD)), e)
	aE = base.I32_trunc_sat_f64_s(aY)
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d+aE))))
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(bF)
	aZ = base.F64_mul(base.F64_sub(aY, base.F64_convert_i32_s(aE)), e)
	aF = base.I32_trunc_sat_f64_s(aZ)
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d+aF))))
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(bG)
	a0 = base.F64_mul(base.F64_sub(aZ, base.F64_convert_i32_s(aF)), e)
	aG = base.I32_trunc_sat_f64_s(a0)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d+aG))))
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bH)
	a1 = base.F64_mul(base.F64_sub(a0, base.F64_convert_i32_s(aG)), e)
	aH = base.I32_trunc_sat_f64_s(a1)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d+aH))))
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(bI)
	a2 = base.F64_mul(base.F64_sub(a1, base.F64_convert_i32_s(aH)), e)
	aI = base.I32_trunc_sat_f64_s(a2)
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+aI))))
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(bJ)
	a3 = base.F64_mul(base.F64_sub(a2, base.F64_convert_i32_s(aI)), e)
	aJ = base.I32_trunc_sat_f64_s(a3)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d+aJ))))
	*(*uint8)(unsafe.Add(a, uint32(b)+39)) = uint8(bK)
	a4 = base.F64_mul(base.F64_sub(a3, base.F64_convert_i32_s(aJ)), e)
	aK = base.I32_trunc_sat_f64_s(a4)
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d+aK))))
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(bL)
	a5 = base.F64_mul(base.F64_sub(a4, base.F64_convert_i32_s(aK)), e)
	aL = base.I32_trunc_sat_f64_s(a5)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d+aL))))
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(bM)
	a6 = base.F64_mul(base.F64_sub(a5, base.F64_convert_i32_s(aL)), e)
	aM = base.I32_trunc_sat_f64_s(a6)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d+aM))))
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(bN)
	a7 = base.F64_mul(base.F64_sub(a6, base.F64_convert_i32_s(aM)), e)
	aN = base.I32_trunc_sat_f64_s(a7)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d+aN))))
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(bO)
	a8 = base.F64_mul(base.F64_sub(a7, base.F64_convert_i32_s(aN)), e)
	aO = base.I32_trunc_sat_f64_s(a8)
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d+aO))))
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bP)
	a9 = base.F64_mul(base.F64_sub(a8, base.F64_convert_i32_s(aO)), e)
	aP = base.I32_trunc_sat_f64_s(a9)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+aP))))
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(bQ)
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_sub(a9, base.F64_convert_i32_s(aP)), e))))))
	*(*uint8)(unsafe.Add(a, uint32(b)+46)) = uint8(bR)
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(s)
	h = ay - aC
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	bS = base.B2i32(h < s)
	if h < s {
		goto w
	}
	J = h
x:
	if h < s {
		goto y
	}
	K = 43
z:
	if base.F64_lt(aV, float64(0)) == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	bT = m.G0
	i = bT - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	aQ = i + 12
	Fn2994(m, aQ)
	a = m.M
	bU = Fn3065(m, aQ, 16956601, b)
	a = m.M
	if -1 < bU {
		goto B
	}
	Fn2998(m, i+12)
	a = m.M
	aR = 0
C:
	m.G0 = i + 48
	f = aR
	goto a
o:
	be = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+87))))
	if bf&1 == 0 {
		goto D
	}
	bg = m.G0
	t = bg - 16
	m.G0 = t
	if l0 != 0 {
		goto E
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	k = float64(-1)
d:
	m.G0 = t + 16
	if base.F64_ne(k, float64(-1)) != 0 {
		l = k
		goto p
	}
	D = 0
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*int32)(unsafe.Add(a, uint32(bm+88)))
	if U == D {
		V = D
		goto F
	}
	bn = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = bn
F:
	if V != 0 {
		f = D
		goto a
	}
	aV = float64(-1)
	n = float64(1)
	goto g
e:
	C = B
	goto f
l:
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if Q < 1 {
		B = P
		goto e
	}
	A = y + 16
	R = Q
G:
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if bd == N {
		goto H
	}
	S = R + -1
	if S == 0 {
		B = P
		goto e
	}
	A = A + 4
	R = S
	goto G
I:
	B = 0
	goto e
n:
	O = *(*int32)(unsafe.Add(a, uint32(z+128)))
	if O != 0 {
		z = O
		goto m
	}
	goto I
H:
	C = 1
	goto f
D:
	W = 20199428
	X = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < X {
		f = W
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = X + 1
	f = W
	goto a
E:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+87))))
	if bi&1 == 0 {
		bj = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, bj, 16951298)
		a = m.M
		k = float64(-1)
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(T)) {
		bk = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		k = base.F64_convert_i32_s(bk * (1 - T&3))
		goto d
	}
	b0 = Fn1695(m, l0, t+8)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if !(ba < 1025) {
		bl = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, bl, 16802109)
		a = m.M
		k = float64(-1)
		goto d
	}
	b1 = Fn12583(m, b0, base.I32_wrap_i64(ba))
	a = m.M
	k = b1
	goto d
q:
	if base.F64_eq(l, float64(0)) != 0 {
		goto J
	}
	aV = l
	n = base.F64_abs(l)
	goto g
r:
	if c&3 == 0 {
		g = c
		goto b
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bq != 0 {
		goto K
	}
	p = c - c
L:
	if p != 1 {
		goto M
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	ak = aj & 255
	if aj < 0 {
		goto N
	}
	al = ak*24 + 20302276
O:
	H = al
j:
	Fn2365(m, c)
	a = m.M
	f = H
	goto a
c:
	p = o - c
	goto L
b:
	aa = g + -5
	ab = g + -4
P:
	ac = 4
	ad = aa + ac
	F = ab + ac
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	af = -2139062144
	if (16843008-ae|ae)&af == af {
		aa = ad
		ab = F
		goto P
	}
	ag = ad
	G = F
Q:
	ah = 1
	ai = ag + ah
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bu != 0 {
		ag = ai
		G = G + ah
		goto Q
	}
	o = ai
	goto c
K:
	u = c + 1
	if u&3 == 0 {
		g = u
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if br == 0 {
		o = u
		goto c
	}
	v = c + 2
	if v&3 == 0 {
		g = v
		goto b
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bs == 0 {
		o = v
		goto c
	}
	Z = 3
	w = c + Z
	if w&Z == 0 {
		g = w
		goto b
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bt == 0 {
		o = w
		goto c
	}
	E = c + 4
	if E&3 != 0 {
		o = E
		goto c
	}
	g = E
	goto b
M:
	q = Fn3042(m, p, 127)
	a = m.M
	if q != 0 {
		goto R
	}
	H = 0
	goto j
N:
	al = ak<<5 + 20301252
	goto O
R:
	am = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if am&32 == 0 {
		goto S
	}
	if am&64 != 0 {
		goto T
	}
	an = 28
U:
	ao = q + an
V:
	if p == 0 {
		goto W
	}
	base.MemoryCopy(m, ao, c, p)
W:
	H = q
	goto j
S:
	bv = *(*int32)(unsafe.Add(a, uint32(q+28)))
	ao = bv
	goto V
T:
	an = 20
	goto U
J:
	if base.F64_ne(base.F64_copysign(float64(1), l), float64(-1)) != 0 {
		goto X
	}
	ap = 17002952
	aq = Fn12685(m, ap)
	a = m.M
	if -1 < aq {
		goto Y
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bx, 16900328)
	a = m.M
	as = bw
Z:
	f = as
	goto a
X:
	at = 17002953
	au = Fn12685(m, at)
	a = m.M
	if -1 < au {
		goto aa
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bA, 16900328)
	a = m.M
	aw = bz
ab:
	f = aw
	goto a
Y:
	ar = 0
	by = Fn3050(m, ap, aq, 1, ar, ar)
	a = m.M
	as = by
	goto Z
aa:
	av = 0
	bB = Fn3050(m, at, au, 1, av, av)
	a = m.M
	aw = bB
	goto ab
h:
	L = aW
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = I + -1022
	aW = base.F64_reinterpret_i64(bb&-9218868437227405313 | 4602678819172646912)
	goto h
t:
	b3 = Fn12581(m, base.F64_mul(n, float64(1.8446744073709552e+19)), r)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bC + -64
	L = b3
	goto i
u:
	aB = az
	goto v
w:
	J = s - h
	goto x
y:
	K = 45
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	aS = b + 16
	bW = m.G0
	j = bW - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aS
	aT = j + 12
	Fn2994(m, aT)
	a = m.M
	bX = Fn3065(m, aT, 16956602, aS)
	a = m.M
	if -1 < bX {
		goto ac
	}
	Fn2998(m, j+12)
	a = m.M
	aU = 0
ad:
	m.G0 = j + 48
	f = aU
	goto a
B:
	bV = Fn3011(m, i+12)
	a = m.M
	aR = bV
	goto C
ac:
	bY = Fn3011(m, j+12)
	a = m.M
	aU = bY
	goto ad
}
func Fn1443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aU, c, N, O, i, P, aV, e, Q, aW, y, R, aX, aY, aZ, a0 int32
	var a1, a2, r, a3, a4, S, f, T, U, z, A, a5, g, B, a6, a7 int32
	var a8, V, W, j, a9, X, Y, ba, Z, bb, aa, ab, bc, ac, ad, ae int32
	var bd, o, af, ag, ah, s, t, C, be, u, D, bf, bg, bh, ai, p int32
	var aj, h, v, ak, E, al, bi, bj, k, am, bk, an, d, ao, ap, F int32
	var aq, ar, bl, bm, as, at, b, au, bn, l, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, w, aF, aG, q, aH, aI, G, aJ, aK, bo, bp, bq int32
	var x, aL, aM, aN, H, aO, br, aP, bs, aQ, I, J, aR, bt, bu, bv int32
	var bw, aS, K, aT, n int32
	var L int64
	_ = bc
	aU = m.G0
	c = aU - 16
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < N {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + 1
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = O + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = P + 1
u:
	if l2 != 0 {
		e = l2
		goto v
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	e = aV
v:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 1
w:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+27))))
	if aW&4 == 0 {
		f = 20198636
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	R = 4
	aX = *(*int32)(unsafe.Add(a, uint32(y+R)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+87))))
	if aY&R != 0 {
		goto y
	}
	Fn4147(m, 16960884, 107)
	a = m.M
	r = 0
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+87))))
	if a4&16 != 0 {
		goto z
	}
	S = 20198636
A:
	f = S
x:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
B:
	U = 0
	z = 20280032
	A = c + 12
	a5 = m.G0
	g = a5 - 16
	m.G0 = g
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if B == 20193232 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B+84)))
	if a6&536870912 != 0 {
		goto c
	}
	a7 = Fn2627(m, B, 20193232)
	a = m.M
	if a7 != 0 {
		goto c
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	C = -1
i:
	m.G0 = g + 16
	if C < 0 {
		l = U
		goto j
	}
	be = m.G0
	u = be - 16
	m.G0 = u
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if D == 20193232 {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D+84)))
	if bf&536870912 != 0 {
		goto d
	}
	bg = Fn2627(m, D, 20193232)
	a = m.M
	if bg != 0 {
		goto d
	}
	Fn4147(m, 16960634, 2698)
	a = m.M
	d = 0
a:
	m.G0 = u + 16
	if d == 0 {
		l = U
		goto j
	}
	ao = 20184656
	ap = 0
	F = *(*int32)(unsafe.Add(a, _consts[31]))
	aq = *(*int32)(unsafe.Add(a, _consts[32]))
	if F&4 == ap {
		at = aq
		goto C
	}
	ar = *(*int32)(unsafe.Add(a, _consts[33]))
	bl = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	bm = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	as = bl + bm
	at = aq + as<<2 + (as+3)&-4 + 4
C:
	b = Fn4221(m, at, (int32(uint32(F)>>14)&1+base.B2i32(F&24 != ap))<<3)
	a = m.M
	if b == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = ao
	au = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = au + 1
D:
	Fn2197(m, b)
	a = m.M
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if bn&4 == 0 {
		goto k
	}
	Fn1893(m, b, ao)
	a = m.M
k:
	if b != 0 {
		goto E
	}
	l = d
j:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aw
	if aw != 0 {
		goto l
	}
	Fn2144(m, l1)
	a = m.M
l:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay
	if ay != 0 {
		goto m
	}
	Fn2144(m, l0)
	a = m.M
m:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto n
	}
	Fn2144(m, i)
	a = m.M
n:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto o
	}
	Fn2144(m, e)
	a = m.M
o:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto p
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto p
	}
	Fn2144(m, f)
	a = m.M
p:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto e
	}
	Fn2144(m, w)
	a = m.M
e:
	q = 0
	if l == q {
		n = q
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		n = q
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		n = q
		goto b
	}
	Fn2144(m, l)
	a = m.M
	n = q
b:
	m.G0 = c + 16
	return n
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if !(0 < aZ) {
		a0 = 0
		a1 = *(*int32)(unsafe.Add(a, _consts[28]))
		Fn4116(m, a1, 16929500)
		a = m.M
		r = a0
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y+16)))
	r = a2
	goto h
z:
	S = r
	goto A
E:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = f
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b+36))) = G
	aJ = 24
	*(*int32)(unsafe.Add(a, uint32(b+aJ))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = e
	aK = 16
	*(*int32)(unsafe.Add(a, uint32(b+aK))) = i
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b+44))) = L
	*(*int64)(unsafe.Add(a, uint32(b+28))) = L
	*(*int64)(unsafe.Add(a, uint32(b+56))) = L
	*(*int32)(unsafe.Add(a, uint32(b+72))) = G
	*(*int32)(unsafe.Add(a, uint32(b+68))) = 626
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = bo
	*(*int32)(unsafe.Add(a, uint32(b+64))) = G
	bp = *(*int32)(unsafe.Add(a, uint32(l0+aJ)))
	if bp&134217744 != aK {
	}
	bq = 0
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	aL = *(*int32)(unsafe.Add(a, uint32(x+3836)))
	aM = aL + 4
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	H = b + -8
	*(*int32)(unsafe.Add(a, uint32(aN))) = H
	aO = b + -4
	br = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN | br&3
	aP = x + 3824
	bs = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bs + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = aL
	*(*int32)(unsafe.Add(a, uint32(aM))) = H
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[35]))))
	if aQ == bq {
		n = b
		goto b
	}
	I = aQ
	J = x + 4464
F:
	if I&1 == 0 {
		goto G
	}
	aR = 0
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, aR, b, aR)
	a = m.M
	if !(-1 < bu) {
		bv = *(*int32)(unsafe.Add(a, uint32(b+20)))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = bv
		*(*int32)(unsafe.Add(a, uint32(c))) = 16990247
		bw = m.G0
		aS = 16
		K = bw - aS
		m.G0 = K
		*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
		Fn4120(m, 16875422, c, 0)
		a = m.M
		m.G0 = K + aS
	}
G:
	aT = int32(uint32(I)>>1) & 127
	if aT != 0 {
		I = aT
		J = J + 4
		goto F
	}
	n = b
	goto b
c:
	a8 = *(*int32)(unsafe.Add(a, _consts[29]))
	if a8 != 20225472 {
		goto H
	}
	V = *(*int32)(unsafe.Add(a, _consts[30]))
	if V != -1 {
		ae = V
		goto q
	}
H:
	W = Fn2165(m, z)
	a = m.M
	if W != -1 {
		ae = W
		goto q
	}
	j = Fn4125(m)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	if a9 == X {
		goto I
	}
	Fn4105(m, j)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	C = -1
	goto i
q:
	bd = Fn1781(m, l1, z, ae, g+12)
	a = m.M
	if bd != -3 {
		goto J
	}
	s = 0
	t = -1
g:
	*(*int32)(unsafe.Add(a, uint32(A))) = s
	C = t
	goto i
I:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if Y != 20193232 {
		goto K
	}
	aa = 17036955
	ab = X
L:
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	bc = Fn4103(m, ab, aa, g)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto f
	}
	Fn2144(m, j)
	a = m.M
	goto f
K:
	ba = Fn2627(m, Y, 20193232)
	a = m.M
	if ba != 0 {
		goto M
	}
	Z = 17036996
N:
	bb = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = Z
	ab = bb
	goto L
M:
	Z = 17036955
	goto N
J:
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if o == 0 {
		af = 0
		s = af
		t = af
		goto g
	}
	ag = 1
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		s = o
		t = ag
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	s = o
	t = ag
	goto g
d:
	bh = *(*int32)(unsafe.Add(a, _consts[36]))
	ai = Fn1781(m, l1, 20277264, bh, u+12)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if p == 0 {
		goto O
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if aj < 1073741824 {
		goto P
	}
	h = p | 1
Q:
	if ai != -3 {
		goto R
	}
	d = 0
	goto a
S:
	E = h & -2
	al = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if al == 20198044 {
		goto T
	}
	bi = Fn2627(m, al, 20198044)
	a = m.M
	if bi == 0 {
		k = E
		goto U
	}
T:
	bj = *(*int32)(unsafe.Add(a, uint32(E+8)))
	k = bj
U:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = am + 1
V:
	if h&1 != 0 {
		d = k
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	an = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		d = k
		goto a
	}
	Fn2144(m, h)
	a = m.M
	d = k
	goto a
r:
	v = Fn3776(m)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		d = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ak + 1
	d = v
	goto a
R:
	if h != 1 {
		goto S
	}
	goto r
O:
	if ai != -3 {
		goto r
	}
	d = 0
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + 1
	h = p
	goto Q
}
func Fn1709(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, bY, d, bZ, b0, b1, b2, b3, Y, b4, b5, b6, b7, e, ax, ay int32
	var Z, o, b8, b9, B, C, ca, cb, u, cc, az, D, aa, aA, aB, ab int32
	var E, ac, v, f, cd, ce, cf, cg, F, G, ch, ci, aC, w, cj, aD int32
	var ad, p, aE, aF, aG, H, aH, aI, k, aJ, I, J, aK, ck, aL, cl int32
	var K, aM, L, aN, aO, aP, ae, af, aQ, cm, cn, aR, aS, aT, N, aU int32
	var x, aV, aW, b, co, cp, y, cq, O, P, cr, cs, aX, aY, aZ, ag int32
	var a0, a1, g, ct, cu, cv, cw, a2, a3, a4, a5, ah, a6, cx, a7, cy int32
	var Q, a8, R, ai, aj, cz, a9, ba, cA, cB, bb, bc, cC, ak, bd, be int32
	var cD, cE, q, S, al, am, cF, bf, bg, cG, cH, bh, bi, an, bj, bk int32
	var cI, cJ, cK, r, h, bl, bm, c, bn, ao, ap, bo, cL, bp, bq, cM int32
	var cN, br, bs, aq, bt, bu, cO, cP, cQ, s, bv, ar, as, bw, cR, bx int32
	var by, cS, cT, bz, bA, cU, at, bB, bC, cV, cW, t, i, bD, bE, cX int32
	var T, U, cY, cZ, bF, bG, bH, au, bI, bJ, j, c0, c1, c2, c3, bK int32
	var bL, bM, bN, av, bO, c4, bP, c5, V, bQ, W, bR, bS, z, X, bT int32
	var bU, l int32
	var n, bV, bW, aw, bX int64
	_, _, _ = cc, cf, cj
	A = 0
	bY = m.G0
	d = bY - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+87))))
	if b0&1 == A {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+87))))
	if b2&1 != 0 {
		goto y
	}
x:
	b3 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, b3, 16887997)
	a = m.M
	l = A
a:
	m.G0 = d + 16
	return l
y:
	Y = 8
	b4 = *(*int32)(unsafe.Add(a, uint32(l1+Y)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+Y)))
	b6 = Fn1710(m, l0, l1, d+12, d+Y)
	a = m.M
	if b6 < 0 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = Fn1703(m, b7, 1)
	a = m.M
	if e == 0 {
		goto b
	}
	ax = 3
	ay = 2
	Z = base.B2i32(b5&ax == ay) ^ base.B2i32(b4&ax == ay)
	if Z != 0 {
		goto z
	}
	k = e
A:
	aJ = 8
	I = *(*int32)(unsafe.Add(a, uint32(l1+aJ)))
	J = *(*int32)(unsafe.Add(a, uint32(k+aJ)))
	if 15 < uint32(I|J) {
		goto B
	}
	aK = 12
	ck = *(*int32)(unsafe.Add(a, uint32(l1+aK)))
	aL = 3
	cl = *(*int32)(unsafe.Add(a, uint32(k+aK)))
	x = ck*(I&aL+-1) + cl*(1-J&aL)
k:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto l
	}
	Fn2144(m, k)
	a = m.M
l:
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	co = *(*int32)(unsafe.Add(a, uint32(b+12)))
	cp = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if cp&3 != 2 {
		goto C
	}
	if 0 <= x {
		goto m
	}
n:
	if Z == 0 {
		goto D
	}
	R = 20252448
	ai = *(*int32)(unsafe.Add(a, _consts[37]))
	aj = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 15 < uint32(ai|aj) {
		goto E
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a9 = 1
	ba = 3
	cA = *(*int32)(unsafe.Add(a, _consts[38]))
	cB = Fn1690(m, base.I64_extend_i32_s(cz*(a9-aj&ba))-base.I64_extend_i32_s(cA*(a9-ai&ba)))
	a = m.M
	q = cB
c:
	h = q
F:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bl {
		goto o
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	if bm != 0 {
		goto o
	}
	Fn2144(m, b)
	a = m.M
o:
	if h == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Z == 0 {
		goto G
	}
	bn = 8
	ao = *(*int32)(unsafe.Add(a, uint32(l1+bn)))
	ap = *(*int32)(unsafe.Add(a, uint32(c+bn)))
	if 15 < uint32(ao|ap) {
		goto H
	}
	bo = 12
	cL = *(*int32)(unsafe.Add(a, uint32(l1+bo)))
	bp = 1
	bq = 3
	cM = *(*int32)(unsafe.Add(a, uint32(c+bo)))
	cN = Fn1690(m, base.I64_extend_i32_s(cL*(bp-ao&bq))+base.I64_extend_i32_s(cM*(bp-ap&bq)))
	a = m.M
	s = cN
d:
	i = s
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto p
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto p
	}
	Fn2144(m, c)
	a = m.M
p:
	if i == 0 {
		goto b
	}
	cX = 0
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[39])))
	if U == cX {
		goto J
	}
	cY = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[39]))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[40]))) = cZ + -1
	Fn2197(m, U)
	a = m.M
	j = U
K:
	*(*int32)(unsafe.Add(a, uint32(j+20))) = i
	*(*int32)(unsafe.Add(a, uint32(j+16))) = h
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	c0 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0+85))))
	if c1&64 != 0 {
		goto L
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2+85))))
	if c3&64 == 0 {
		V = j
		goto g
	}
L:
	bK = *(*int32)(unsafe.Add(a, _consts[6]))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+3836)))
	bM = bL + 4
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	av = j + -8
	*(*int32)(unsafe.Add(a, uint32(bN))) = av
	bO = j + -4
	c4 = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN | c4&3
	bP = bK + 3824
	c5 = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = bL
	*(*int32)(unsafe.Add(a, uint32(bM))) = av
	bQ = j
M:
	l = bQ
	goto a
b:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if W == 0 {
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bR {
		goto j
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	if bS != 0 {
		goto j
	}
	Fn2144(m, W)
	a = m.M
j:
	z = 0
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X == z {
		l = z
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bT {
		l = z
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bU
	if bU != 0 {
		l = z
		goto a
	}
	Fn2144(m, X)
	a = m.M
	l = z
	goto a
z:
	o = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 15 < uint32(o) {
		goto N
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	n = 0 - base.I64_extend_i32_s(b8*(1-o&3))
	if 1029 < uint64(n+5) {
		goto O
	}
	v = base.I32_wrap_i64(n)<<4 + 20252432
h:
	H = v
q:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto r
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto r
	}
	Fn2144(m, e)
	a = m.M
r:
	if H == 0 {
		goto b
	}
	k = H
	goto A
N:
	f = int32(uint32(o) >> 3)
	if f < 536870909 {
		goto P
	}
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ce, 16870112)
	a = m.M
	p = cd
s:
	if p != 0 {
		goto Q
	}
	H = 0
	goto q
O:
	if uint64(n+-1073741824) < 18446744071562067969 {
		goto R
	}
	b9 = 0
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[41])))
	if C == b9 {
		goto S
	}
	ca = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[41]))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[42]))) = cb + -1
	Fn2197(m, C)
	a = m.M
	D = C
T:
	aa = base.I32_wrap_i64(n)
	aA = aa >> 31
	*(*int32)(unsafe.Add(a, uint32(D+12))) = aa ^ aA - aA
	aB = 8
	*(*int32)(unsafe.Add(a, uint32(D+aB))) = int32(uint32(aa)>>30)&2 | aB
	v = D
	goto h
R:
	bV = n >> 63
	bW = n ^ bV - bV
	if uint64(bW) < 1152921504606846976 {
		goto U
	}
	ab = 3
V:
	E = Fn1646(m, ab)
	a = m.M
	if E != 0 {
		goto W
	}
	v = 0
	goto h
S:
	u = Fn2372(m, 16)
	a = m.M
	if u == 0 {
		cc = Fn4137(m)
		a = m.M
		v = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 20189268
	az = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = az + 1
X:
	Fn2197(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+8))) = 1
	D = u
	goto T
W:
	*(*int32)(unsafe.Add(a, uint32(E+8))) = ab<<3 | base.I32_wrap_i64(int64(uint64(n)>>62))&2
	ac = E + 12
	aw = bW
Y:
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.I32_wrap_i64(aw) & 1073741823
	bX = int64(uint64(aw) >> 30)
	if bX != 0 {
		ac = ac + 4
		aw = bX
		goto Y
	}
	v = E
	goto h
U:
	ab = 2
	goto V
Q:
	aE = p + 8
	*(*int32)(unsafe.Add(a, uint32(aE))) = o & -5
	aF = f << 2
	if aF == 0 {
		goto Z
	}
	aG = 12
	base.MemoryCopy(m, p+aG, e+aG, aF)
Z:
	*(*int32)(unsafe.Add(a, uint32(aE))) = 2 - o&3 | o&-8
	H = p
	goto q
P:
	cf = base.B2i32(1 < uint32(f))
	if 1 < uint32(f) {
		goto t
	}
	cg = 0
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[41])))
	if G == cg {
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[41]))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[42]))) = ci + -1
	Fn2197(m, G)
	a = m.M
	ad = G
aa:
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = f<<3 | base.B2i32(f == 0)
	p = ad
	goto s
t:
	if 1 < uint32(f) {
		goto ab
	}
	aC = 1
ac:
	w = Fn2372(m, aC<<2+12)
	a = m.M
	if w == 0 {
		cj = Fn4137(m)
		a = m.M
		p = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 20189268
	aD = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < aD {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = aD + 1
ad:
	Fn2197(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w+8))) = 1
	ad = w
	goto aa
ab:
	aC = f
	goto ac
B:
	K = 3
	aM = J & K
	L = int32(uint32(J) >> (uint(K) % 32))
	aN = (I&K+-1)*int32(uint32(I)>>(uint(K)%32)) + (1-aM)*L
	if aN != 0 {
		x = aN
		goto k
	}
	aO = 0
	if L == aO {
		N = aO
		goto u
	}
	aP = L<<2 + 8
	ae = k + aP
	af = l1 + aP
	aQ = L + 1
ae:
	cm = *(*int32)(unsafe.Add(a, uint32(ae)))
	cn = *(*int32)(unsafe.Add(a, uint32(af)))
	aR = cm - cn
	if aR != 0 {
		N = aR
		goto u
	}
	aS = -4
	aT = aQ + -1
	if 2 <= aT {
		ae = ae + aS
		af = af + aS
		aQ = aT
		goto ae
	}
	N = 0
u:
	if aM == 2 {
		goto af
	}
	aU = N
ag:
	x = aU
	goto k
af:
	aU = 0 - N
	goto ag
m:
	if x != 0 {
		goto ah
	}
	if co&1 != 0 {
		goto n
	}
ah:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cq = 0
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[39])))
	if P == cq {
		goto ai
	}
	cr = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[39]))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[40]))) = cs + -1
	Fn2197(m, P)
	a = m.M
	g = P
aj:
	*(*int32)(unsafe.Add(a, uint32(g+20))) = y
	*(*int32)(unsafe.Add(a, uint32(g+16))) = b
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	ct = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct+85))))
	if cu&64 != 0 {
		goto ak
	}
	cv = *(*int32)(unsafe.Add(a, uint32(y+4)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv+85))))
	if cw&64 == 0 {
		Q = g
		goto i
	}
ak:
	a2 = *(*int32)(unsafe.Add(a, _consts[6]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+3836)))
	a4 = a3 + 4
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	ah = g + -8
	*(*int32)(unsafe.Add(a, uint32(a5))) = ah
	a6 = g + -4
	cx = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 | cx&3
	a7 = a2 + 3824
	cy = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = cy + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = a3
	*(*int32)(unsafe.Add(a, uint32(a4))) = ah
	a8 = g
al:
	l = a8
	goto a
C:
	if 0 < x {
		goto n
	}
	goto m
i:
	a8 = Q
	goto al
ai:
	aX = Fn4222(m, 20216096, 2)
	a = m.M
	if aX != 0 {
		g = aX
		goto aj
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aY {
		goto v
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	if aZ != 0 {
		goto v
	}
	Fn2144(m, b)
	a = m.M
v:
	ag = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		Q = ag
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		Q = ag
		goto i
	}
	Fn2144(m, y)
	a = m.M
	Q = ag
	goto i
D:
	S = 20252448
	al = *(*int32)(unsafe.Add(a, _consts[37]))
	am = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 15 < uint32(al|am) {
		goto am
	}
	cF = *(*int32)(unsafe.Add(a, _consts[38]))
	bf = 1
	bg = 3
	cG = *(*int32)(unsafe.Add(a, uint32(b+12)))
	cH = Fn1690(m, base.I64_extend_i32_s(cF*(bf-al&bg))+base.I64_extend_i32_s(cG*(bf-am&bg)))
	a = m.M
	r = cH
e:
	h = r
	goto F
E:
	bb = 3
	bc = ai & bb
	if aj&bb != 2 {
		goto an
	}
	if bc != 2 {
		goto ao
	}
	cC = Fn1712(m, R, b)
	a = m.M
	q = cC
	goto c
an:
	if bc != 2 {
		goto ap
	}
	cD = Fn1713(m, b, R)
	a = m.M
	q = cD
	goto c
ao:
	ak = Fn1713(m, b, R)
	a = m.M
	if ak == 0 {
		q = 0
		goto c
	}
	bd = ak + 8
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 2 - be&3 | be&-8
	q = ak
	goto c
ap:
	cE = Fn1712(m, b, R)
	a = m.M
	q = cE
	goto c
am:
	bh = 3
	bi = al & bh
	if am&bh != 2 {
		goto aq
	}
	if bi != 2 {
		goto ar
	}
	an = Fn1713(m, b, S)
	a = m.M
	if an != 0 {
		goto as
	}
	r = 0
	goto e
aq:
	if bi != 2 {
		goto at
	}
	cJ = Fn1712(m, b, S)
	a = m.M
	r = cJ
	goto e
ar:
	cI = Fn1712(m, S, b)
	a = m.M
	r = cI
	goto e
as:
	bj = an + 8
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 2 - bk&3 | bk&-8
	r = an
	goto e
at:
	cK = Fn1713(m, b, S)
	a = m.M
	r = cK
	goto e
G:
	bv = 8
	ar = *(*int32)(unsafe.Add(a, uint32(l1+bv)))
	as = *(*int32)(unsafe.Add(a, uint32(c+bv)))
	if 15 < uint32(ar|as) {
		goto au
	}
	bw = 12
	cR = *(*int32)(unsafe.Add(a, uint32(c+bw)))
	bx = 1
	by = 3
	cS = *(*int32)(unsafe.Add(a, uint32(l1+bw)))
	cT = Fn1690(m, base.I64_extend_i32_s(cR*(bx-as&by))-base.I64_extend_i32_s(cS*(bx-ar&by)))
	a = m.M
	t = cT
f:
	i = t
	goto I
H:
	br = 3
	bs = ao & br
	if ap&br != 2 {
		goto av
	}
	if bs != 2 {
		goto aw
	}
	aq = Fn1713(m, c, l1)
	a = m.M
	if aq != 0 {
		goto ax
	}
	s = 0
	goto d
av:
	if bs != 2 {
		goto ay
	}
	cP = Fn1712(m, c, l1)
	a = m.M
	s = cP
	goto d
aw:
	cO = Fn1712(m, l1, c)
	a = m.M
	s = cO
	goto d
ax:
	bt = aq + 8
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 2 - bu&3 | bu&-8
	s = aq
	goto d
ay:
	cQ = Fn1713(m, c, l1)
	a = m.M
	s = cQ
	goto d
au:
	bz = 3
	bA = ar & bz
	if as&bz != 2 {
		goto az
	}
	if bA != 2 {
		goto aA
	}
	cU = Fn1712(m, l1, c)
	a = m.M
	t = cU
	goto f
az:
	if bA != 2 {
		goto aB
	}
	cV = Fn1713(m, c, l1)
	a = m.M
	t = cV
	goto f
aA:
	at = Fn1713(m, c, l1)
	a = m.M
	if at == 0 {
		t = 0
		goto f
	}
	bB = at + 8
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 2 - bC&3 | bC&-8
	t = at
	goto f
aB:
	cW = Fn1712(m, c, l1)
	a = m.M
	t = cW
	goto f
g:
	bQ = V
	goto M
J:
	bF = Fn4222(m, 20216096, 2)
	a = m.M
	if bF != 0 {
		j = bF
		goto K
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bG {
		goto w
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	if bH != 0 {
		goto w
	}
	Fn2144(m, h)
	a = m.M
w:
	au = 0
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		V = au
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		V = au
		goto g
	}
	Fn2144(m, i)
	a = m.M
	V = au
	goto g
}
func Fn2557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var be, p, bf, bg, q, C, r, Y, D, E, Z, aa, f, g, ab, j int32
	var bh, k, bi, bj, bk, bl, bm, ac, bn, bo, bp, bq, br, ad, bs, bt int32
	var ae, s, F, bu, bv, af, ag, ah, ai, aj, t, ak, al, am, an, G int32
	var ao, ap, u, n, bw, bx, d, h, by, bz, v, w, bA, bB, aq, ar int32
	var H, o, as, at, au, av, aw, I, ax, bC, ay, bD, b, az, x, y int32
	var aA, J, aB, K, aC, aD, L, N, O, aE, l, aF, aG, aH, P, z int32
	var aI, aJ, Q, aK, aL, R, aM, A, aN, aO, S, aP, aQ, bE, bF, i int32
	var aR, aS, T, aT, aU, U, aV, aW, V, aX, aY, bG, bH, aZ, a0, c int32
	var a1, bI, a2, a3, B, bJ, a4, a5, a6, a7, a8, bK, a9, bL, ba, bb int32
	var bc, bd, W, X, bM, bN, bO, e int32
	_, _, _, _, _ = bm, br, bw, bx, bO
	be = m.G0
	p = be - 16
	m.G0 = p
	bf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bf != 20215752 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bg != 20215752 {
		goto e
	}
	q = 8
	C = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	r = *(*int32)(unsafe.Add(a, uint32(C+q)))
	Y = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	E = 16
	Z = D + E
	aa = *(*int32)(unsafe.Add(a, uint32(D+q)))
	f = aa + -1
	g = *(*int32)(unsafe.Add(a, uint32(Z+f<<2)))
	ab = C + E
	j = *(*int32)(unsafe.Add(a, uint32(ab)))
	bh = m.G0
	k = bh - 32
	m.G0 = k
	bi = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+87))))
	if bj&E != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[10]))
	bm = Fn4103(m, bl, 16974082, k)
	a = m.M
	d = bk
b:
	m.G0 = k + 32
	if d == 0 {
		e = Y
		goto a
	}
	h = r + f
	if h != 0 {
		goto n
	}
	b = 20309452
c:
	if b == 0 {
		goto o
	}
	if 1 <= f {
		goto p
	}
	l = 0
f:
	aF = b + 16
	aG = 2
	*(*int32)(unsafe.Add(a, uint32(aF+l<<(uint(aG)%32)))) = d
	if r < aG {
		goto g
	}
	if r == 2 {
		aN = 1
		aO = l
		goto q
	}
	aH = r + -1
	P = 0
	z = P
	aI = P
r:
	aJ = C + z
	Q = *(*int32)(unsafe.Add(a, uint32(aJ+20)))
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aK {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK + 1
s:
	aL = b + l<<2 + z
	*(*int32)(unsafe.Add(a, uint32(aL+20))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(aJ+24)))
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aM {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aM + 1
t:
	*(*int32)(unsafe.Add(a, uint32(aL+24))) = R
	A = aI + -2
	if P-aH&-2 != A {
		z = z + 8
		aI = A
		goto r
	}
	if aH&1 == 0 {
		goto g
	}
	aN = 1 - A
	aO = l - A
q:
	S = *(*int32)(unsafe.Add(a, uint32(ab+aN<<2)))
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aP {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aP + 1
u:
	*(*int32)(unsafe.Add(a, uint32(aF+aO<<2+4))) = S
g:
	aQ = 12
	bE = *(*int32)(unsafe.Add(a, uint32(l0+aQ)))
	bF = *(*int32)(unsafe.Add(a, uint32(l1+aQ)))
	i = Fn566(m, bE, bF)
	a = m.M
	if i != 0 {
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		e = 0
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	T = 0
	if aS == T {
		W = T
		X = b
		goto d
	}
	e = T
a:
	m.G0 = p + 16
	return e
e:
	*(*int32)(unsafe.Add(a, uint32(p))) = l1
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[10]))
	bO = Fn4103(m, bN, 16914731, p)
	a = m.M
	e = bM
	goto a
m:
	ac = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ac+87))))
	if bn&16 == 0 {
		bo = *(*int32)(unsafe.Add(a, uint32(ac+12)))
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = bo
		bp = 0
		bq = *(*int32)(unsafe.Add(a, _consts[10]))
		br = Fn4103(m, bq, 16859611, k+16)
		a = m.M
		d = bp
		goto b
	}
	ad = 20275416
	if g == ad {
		bs = Fn3076(m, j)
		a = m.M
		d = bs
		goto b
	}
	if j == ad {
		bt = Fn3076(m, g)
		a = m.M
		d = bt
		goto b
	}
	ae = 8
	s = *(*int32)(unsafe.Add(a, uint32(g+ae)))
	F = *(*int32)(unsafe.Add(a, uint32(j+ae)))
	if !(s <= F^2147483647) {
		bu = 0
		bv = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, bv, 16803190)
		a = m.M
		d = bu
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if af&64 != 0 {
		t = 127
		goto w
	}
	ag = 2
	ah = int32(uint32(af)>>(uint(ag)%32)) & 7
	if ah == ag {
		goto x
	}
	ai = 1114111
y:
	if ah == 1 {
		goto z
	}
	aj = ai
A:
	t = aj
w:
	ak = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if ak&64 != 0 {
		ap = t
		goto B
	}
	al = 2
	am = int32(uint32(ak)>>(uint(al)%32)) & 7
	if am == al {
		goto C
	}
	an = 1114111
D:
	if am == 1 {
		goto E
	}
	G = an
F:
	if uint32(G) < uint32(t) {
		goto G
	}
	ao = G
H:
	ap = ao
B:
	u = Fn3042(m, F+s, ap)
	a = m.M
	if u != 0 {
		goto I
	}
	d = 0
	goto b
x:
	ai = 65535
	goto y
z:
	aj = 255
	goto A
C:
	an = 65535
	goto D
E:
	G = 255
	goto F
G:
	ao = t
	goto H
I:
	n = 0
	bw = Fn3043(m, u, n, g, n, s, n)
	a = m.M
	bx = Fn3043(m, u, s, j, n, F, n)
	a = m.M
	d = u
	goto b
d:
	Fn2144(m, X)
	a = m.M
	e = W
	goto a
v:
	aV = 20215752
	aW = 0
	V = *(*int32)(unsafe.Add(a, _consts[44]))
	aX = *(*int32)(unsafe.Add(a, _consts[45]))
	if V&4 == aW {
		a0 = aX
		goto J
	}
	aY = *(*int32)(unsafe.Add(a, _consts[46]))
	bG = *(*int32)(unsafe.Add(a, uint32(aY+16)))
	bH = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	aZ = bG + bH
	a0 = aX + aZ<<2 + (aZ+3)&-4 + 4
J:
	c = Fn4221(m, a0, (int32(uint32(V)>>14)&1+base.B2i32(V&24 != aW))<<3)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = aV
	a1 = *(*int32)(unsafe.Add(a, _consts[47]))
	if 1073741823 < a1 {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = a1 + 1
K:
	Fn2197(m, c)
	a = m.M
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if bI&4 == 0 {
		goto h
	}
	Fn1893(m, c, aV)
	a = m.M
h:
	if c == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a2 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a3 + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = i
	B = c + -8
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if bJ == 0 {
		goto N
	}
	Fn2141(m, c, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		e = Y
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	U = 0
	if aU == U {
		W = U
		X = d
		goto d
	}
	e = U
	goto a
n:
	if !(-1 < h) {
		Fn4147(m, 16960884, 40)
		a = m.M
		b = 0
		goto c
	}
	if 20 < uint32(h) {
		goto O
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[6]))
	v = bz + h<<3
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[41])))
	if w == by {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[41]))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[42]))) = bB + -1
	Fn2197(m, w)
	a = m.M
	H = w
P:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = -1
	o = H
Q:
	as = h << 2
	if as == 0 {
		goto R
	}
	base.MemoryFill(m, o+16, int32(0), as)
R:
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	au = *(*int32)(unsafe.Add(a, uint32(at+3836)))
	av = au + 4
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	I = o + -8
	*(*int32)(unsafe.Add(a, uint32(aw))) = I
	ax = o + -4
	bC = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw | bC&3
	ay = at + 3824
	bD = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bD + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = au
	*(*int32)(unsafe.Add(a, uint32(av))) = I
	b = o
	goto c
k:
	b = 0
	goto c
S:
	ar = Fn4137(m)
	a = m.M
	if ar != 0 {
		o = ar
		goto Q
	}
	goto k
j:
	aq = Fn4222(m, 20216096, h)
	a = m.M
	if aq != 0 {
		H = aq
		goto P
	}
	goto k
O:
	if 536870907 < uint32(h) {
		goto S
	}
	goto j
p:
	if aa == 2 {
		N = 0
		goto T
	}
	az = 20
	x = b + az
	y = D + az
	aA = 0
U:
	J = *(*int32)(unsafe.Add(a, uint32(y+-4)))
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aB {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aB + 1
V:
	*(*int32)(unsafe.Add(a, uint32(x+-4))) = J
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aC + 1
W:
	*(*int32)(unsafe.Add(a, uint32(x))) = K
	aD = 8
	L = aA + 2
	if f&2147483646 != L {
		x = x + aD
		y = y + aD
		aA = L
		goto U
	}
	if f&1 == 0 {
		l = f
		goto f
	}
	N = L
T:
	O = *(*int32)(unsafe.Add(a, uint32(Z+N<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aE + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b+16+N<<2))) = O
	l = f
	goto f
i:
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ba {
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	if bb != 0 {
		goto l
	}
	Fn2144(m, b)
	a = m.M
l:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		e = c
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		e = c
		goto a
	}
	W = c
	X = i
	goto d
N:
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+3836)))
	a6 = a5 + 4
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = B
	a8 = c + -4
	bK = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 | bK&3
	a9 = a4 + 3824
	bL = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bL + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	*(*int32)(unsafe.Add(a, uint32(a6))) = B
	goto i
}
func Fn2563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var br, u, bs, bt, aa, p, q, F, G, H, ab, ac, ad, ae, af, bu int32
	var ag, I, ah, ai, aj, i, j, bv, bw, v, w, bx, by, ak, al, J int32
	var r, am, an, ao, ap, aq, K, ar, bz, as, bA, b, bB, bC, x, y int32
	var bD, bE, at, au, L, s, av, aw, ax, ay, az, N, aA, bF, aB, bG int32
	var c, O, aC, P, Q, aD, R, S, f, z, A, d, aE, bH, aF, h int32
	var bI, l, bJ, bK, bL, bM, bN, aG, bO, bP, bQ, bR, bS, aH, bT, bU int32
	var aI, B, T, bV, bW, aJ, aK, aL, aM, aN, C, aO, aP, aQ, aR, U int32
	var aS, aT, D, t, bX, bY, k, aU, aV, V, aW, aX, W, aY, aZ, a0 int32
	var a1, X, a2, a3, n, o, a4, Y, a5, a6, Z, a7, a8, bZ, b0, a9 int32
	var ba, e, bb, b1, bc, bd, E, b2, be, bf, bg, bh, bi, b3, bj, b4 int32
	var bk, bl, bm, bn, bo, b5, b6, b7, bp, bq, g int32
	_, _, _, _, _ = bN, bS, bX, bY, b7
	br = m.G0
	u = br - 16
	m.G0 = u
	if l2 == 0 {
		goto p
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, bt, 16805338)
	a = m.M
	g = bs
a:
	m.G0 = u + 16
	return g
p:
	aa = 1
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if q < aa {
		i = aa
		j = p
		goto q
	}
	F = 0
	G = l1 + 16
	H = F
	ab = q
	ac = F
	ad = F
r:
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(af+84)))
	ag = bu & 268435456
	if ag == 0 {
		goto s
	}
	I = H
	ah = 1
t:
	ai = ac + base.B2i32(ad == 0)
	aj = ab + -1
	if aj != 0 {
		G = G + 4
		H = I
		ab = aj
		ac = ai
		ad = ah
		goto r
	}
	i = ai + (int32(uint32(ag)>>28) ^ 1)
	j = I
q:
	if i != 0 {
		goto u
	}
	b = 20309452
d:
	if b == 0 {
		g = p
		goto a
	}
	if j != 0 {
		goto v
	}
	c = 20309452
e:
	if c == 0 {
		goto w
	}
	if 1 <= q {
		goto x
	}
	Y = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b+Y<<2+16))) = 20275416
y:
	a5 = 20215752
	a6 = 0
	Z = *(*int32)(unsafe.Add(a, _consts[44]))
	a7 = *(*int32)(unsafe.Add(a, _consts[45]))
	if Z&4 == a6 {
		ba = a7
		goto z
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[46]))
	bZ = *(*int32)(unsafe.Add(a, uint32(a8+16)))
	b0 = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	a9 = bZ + b0
	ba = a7 + a9<<2 + (a9+3)&-4 + 4
z:
	e = Fn4221(m, ba, (int32(uint32(Z)>>14)&1+base.B2i32(Z&24 != a6))<<3)
	a = m.M
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = a5
	bb = *(*int32)(unsafe.Add(a, _consts[47]))
	if 1073741823 < bb {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = bb + 1
A:
	Fn2197(m, e)
	a = m.M
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if b1&4 == 0 {
		goto g
	}
	Fn1893(m, e, a5)
	a = m.M
g:
	if e == 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bc {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bc + 1
B:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = b
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
C:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c
	E = e + -8
	b2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if b2 == 0 {
		goto D
	}
	Fn2141(m, e, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bp {
		g = p
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	if bq != 0 {
		g = p
		goto a
	}
	Fn2144(m, b)
	a = m.M
	g = p
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[10]))
	b7 = Fn4103(m, b6, 16977191, u)
	a = m.M
	g = b5
	goto a
s:
	if af != 20185956 {
		goto E
	}
	I = H + 1
	ah = 0
	goto t
u:
	if !(-1 < i) {
		Fn4147(m, 16960884, 40)
		a = m.M
		b = 0
		goto d
	}
	if 20 < uint32(i) {
		goto F
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[6]))
	v = bw + i<<3
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[41])))
	if w == bv {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[41]))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[42]))) = by + -1
	Fn2197(m, w)
	a = m.M
	J = w
G:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = -1
	r = J
H:
	am = i << 2
	if am == 0 {
		goto I
	}
	base.MemoryFill(m, r+16, int32(0), am)
I:
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+3836)))
	ap = ao + 4
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	K = r + -8
	*(*int32)(unsafe.Add(a, uint32(aq))) = K
	ar = r + -4
	bz = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq | bz&3
	as = an + 3824
	bA = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bA + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap))) = K
	b = r
	goto d
j:
	b = 0
	goto d
J:
	al = Fn4137(m)
	a = m.M
	if al != 0 {
		r = al
		goto H
	}
	goto j
i:
	ak = Fn4222(m, 20216096, i)
	a = m.M
	if ak != 0 {
		J = ak
		goto G
	}
	goto j
F:
	if 536870907 < uint32(i) {
		goto J
	}
	goto i
v:
	if !(-1 < j) {
		Fn4147(m, 16960884, 40)
		a = m.M
		c = 0
		goto e
	}
	if 20 < uint32(j) {
		goto K
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[6]))
	x = bC + j<<3
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[41])))
	if y == bB {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[41]))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[42]))) = bE + -1
	Fn2197(m, y)
	a = m.M
	L = y
L:
	*(*int32)(unsafe.Add(a, uint32(L+12))) = -1
	s = L
M:
	av = j << 2
	if av == 0 {
		goto N
	}
	base.MemoryFill(m, s+16, int32(0), av)
N:
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+3836)))
	ay = ax + 4
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	N = s + -8
	*(*int32)(unsafe.Add(a, uint32(az))) = N
	aA = s + -4
	bF = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = az | bF&3
	aB = aw + 3824
	bG = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bG + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = ax
	*(*int32)(unsafe.Add(a, uint32(ay))) = N
	c = s
	goto e
l:
	c = 0
	goto e
O:
	au = Fn4137(m)
	a = m.M
	if au != 0 {
		s = au
		goto M
	}
	goto l
k:
	at = Fn4222(m, 20216096, j)
	a = m.M
	if at != 0 {
		L = at
		goto L
	}
	goto l
K:
	if 536870907 < uint32(j) {
		goto O
	}
	goto k
m:
	Fn2144(m, c)
	a = m.M
	g = bo
	goto a
x:
	O = 16
	aC = b + O
	P = 0
	Q = P
	aD = P
	R = P
P:
	S = l1 + O + R<<2
	f = aD
	z = R
	A = 0
Q:
	d = *(*int32)(unsafe.Add(a, uint32(S)))
	aE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aE+87))))
	if bH&16 == 0 {
		goto R
	}
	if A == 0 {
		goto S
	}
	aF = b + 12 + f<<2
	h = *(*int32)(unsafe.Add(a, uint32(aF)))
	bI = m.G0
	l = bI - 32
	m.G0 = l
	bJ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+87))))
	if bK&16 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[10]))
	bN = Fn4103(m, bM, 16974082, l)
	a = m.M
	k = bL
b:
	m.G0 = l + 32
	if k != 0 {
		goto U
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	if aV != 0 {
		goto n
	}
	Fn2144(m, b)
	a = m.M
n:
	V = 0
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		g = V
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX == 0 {
		bo = V
		goto m
	}
	g = V
	goto a
V:
	if o != 0 {
		goto y
	}
	Y = n
	goto f
c:
	a4 = z + 1
	if q != a4 {
		S = S + 4
		f = n
		z = a4
		A = o
		goto Q
	}
	goto V
R:
	if aE != 20185956 {
		n = f
		o = A
		goto c
	}
	if A != 0 {
		X = f
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aC+f<<2))) = 20275416
	X = f + 1
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
X:
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(c+O+Q<<2))) = d
	if q+-1 != z {
		Q = Q + a3
		aD = X
		R = z + a3
		goto P
	}
	Y = X
	goto f
S:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a0 + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(aC+f<<2))) = d
	a1 = 1
	n = f + a1
	o = a1
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(aF))) = k
	W = 1
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		n = f
		o = W
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		n = f
		o = W
		goto c
	}
	Fn2144(m, h)
	a = m.M
	n = f
	o = W
	goto c
T:
	aG = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aG+87))))
	if bO&16 == 0 {
		bP = *(*int32)(unsafe.Add(a, uint32(aG+12)))
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = bP
		bQ = 0
		bR = *(*int32)(unsafe.Add(a, _consts[10]))
		bS = Fn4103(m, bR, 16859611, l+16)
		a = m.M
		k = bQ
		goto b
	}
	aH = 20275416
	if h == aH {
		bT = Fn3076(m, d)
		a = m.M
		k = bT
		goto b
	}
	if d == aH {
		bU = Fn3076(m, h)
		a = m.M
		k = bU
		goto b
	}
	aI = 8
	B = *(*int32)(unsafe.Add(a, uint32(h+aI)))
	T = *(*int32)(unsafe.Add(a, uint32(d+aI)))
	if !(B <= T^2147483647) {
		bV = 0
		bW = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, bW, 16803190)
		a = m.M
		k = bV
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if aJ&64 != 0 {
		C = 127
		goto Z
	}
	aK = 2
	aL = int32(uint32(aJ)>>(uint(aK)%32)) & 7
	if aL == aK {
		goto aa
	}
	aM = 1114111
ab:
	if aL == 1 {
		goto ac
	}
	aN = aM
ad:
	C = aN
Z:
	aO = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if aO&64 != 0 {
		aT = C
		goto ae
	}
	aP = 2
	aQ = int32(uint32(aO)>>(uint(aP)%32)) & 7
	if aQ == aP {
		goto af
	}
	aR = 1114111
ag:
	if aQ == 1 {
		goto ah
	}
	U = aR
ai:
	if uint32(U) < uint32(C) {
		goto aj
	}
	aS = U
ak:
	aT = aS
ae:
	D = Fn3042(m, T+B, aT)
	a = m.M
	if D != 0 {
		goto al
	}
	k = 0
	goto b
aa:
	aM = 65535
	goto ab
ac:
	aN = 255
	goto ad
af:
	aR = 65535
	goto ag
ah:
	U = 255
	goto ai
aj:
	aS = C
	goto ak
al:
	t = 0
	bX = Fn3043(m, D, t, h, t, B, t)
	a = m.M
	bY = Fn3043(m, D, B, d, t, T, t)
	a = m.M
	k = D
	goto b
h:
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	if bl != 0 {
		goto o
	}
	Fn2144(m, b)
	a = m.M
o:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		g = e
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		g = e
		goto a
	}
	bo = e
	goto m
D:
	be = *(*int32)(unsafe.Add(a, _consts[6]))
	bf = *(*int32)(unsafe.Add(a, uint32(be+3836)))
	bg = bf + 4
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = E
	bi = e + -4
	b3 = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh | b3&3
	bj = be + 3824
	b4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	*(*int32)(unsafe.Add(a, uint32(bg))) = E
	goto h
}
func Fn2687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bq, b, br, bs, bt, bu, Q, bv, bw, bx, by, ah, bz, bA, ai, aj int32
	var ak, al, am, an, ao, s, ap, aq, bB, ar, R, as, bC, at, au, t int32
	var A, bD, bE, bF, av, bG, bH, aw, bI, bJ, S, ax, T, ay, c, u int32
	var az, B, aA, k, l, bK, bL, v, aB, U, bM, bN, bO, bP, bQ, p int32
	var bR, bS, bT, bU, V, aC, aD, aE, aF, w, C, aG, q, bV, aH, W int32
	var X, aI, aJ, bW, D, E, bX, bY, aK, h, aL, aM, aN, aO, aP, Y int32
	var aQ, bZ, aR, b0, F, G, i, aS, b1, n, b2, aT, aU, r, b3, aV int32
	var aW, b4, aX, b5, aY, aZ, b6, a0, a1, a2, b7, x, a3, a4, a5, H int32
	var I, a6, a7, b8, b9, ca, cb, cc, cd, ce, cf, g, cg, ch, ci, cj int32
	var ck, cl, a8, a9, j, o, ba, Z, bb, cm, J, bc, cn, co, cp, cq int32
	var aa, ab, cr, d, cs, K, L, ct, ac, bd, cu, be, bf, bg, y, ad int32
	var cv, N, cw, ae, af, bh, bi, cx, cy, cz, e, z, O, bj, ag, bk int32
	var bl, bm, bn, P, bo, bp, f int32
	_, _, _, _, _, _ = bu, by, bP, b6, cc, cy
	bq = m.G0
	b = bq - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if br&1 == 0 {
		goto w
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bs
	bt = *(*int32)(unsafe.Add(a, _consts[10]))
	bu = Fn4103(m, bt, 17046991, b+32)
	a = m.M
	f = -1
a:
	m.G0 = b + 64
	return f
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if bv&16 == 0 {
		bw = *(*int32)(unsafe.Add(a, uint32(Q+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = bw
		bx = *(*int32)(unsafe.Add(a, _consts[10]))
		by = Fn4103(m, bx, 17044123, b)
		a = m.M
		f = -1
		goto a
	}
	if Q != 20225472 {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ah {
		A = l1
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah + 1
	A = l1
j:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(A+16))))
	if bD&3 != 0 {
		c = A
		goto k
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[6]))
	av = b + 56
	bG = *(*int32)(unsafe.Add(a, uint32(av)))
	bH = Fn3053(m, bF, bG, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av))) = bH
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aw+16))))
	if bI&3 != 0 {
		c = aw
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bJ, 16922153)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if ax <= 1073741823 {
		goto y
	}
	f = -1
	goto a
x:
	bz = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz+87))))
	if bA&16 != 0 {
		goto z
	}
	Fn4147(m, 16960939, 2441)
	a = m.M
	t = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	if t != 0 {
		A = t
		goto j
	}
	f = -1
	goto a
z:
	ai = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aj&64 != 0 {
		ao = 127
		goto A
	}
	ak = 2
	al = int32(uint32(aj)>>(uint(ak)%32)) & 7
	if al == ak {
		goto B
	}
	am = 1114111
C:
	if al == 1 {
		goto D
	}
	an = am
E:
	ao = an
A:
	s = Fn3042(m, ai, ao)
	a = m.M
	if s != 0 {
		goto F
	}
	t = 0
	goto l
B:
	am = 65535
	goto C
D:
	an = 255
	goto E
F:
	ap = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if ap&32 == 0 {
		goto G
	}
	if ap&64 != 0 {
		goto H
	}
	aq = 28
I:
	ar = s + aq
J:
	R = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if R&32 == 0 {
		goto K
	}
	if R&64 != 0 {
		goto L
	}
	as = 28
M:
	at = l1 + as
N:
	au = int32(uint32(R)>>2) & 7 * ai
	if au == 0 {
		goto O
	}
	base.MemoryCopy(m, ar, at, au)
O:
	t = s
	goto l
G:
	bB = *(*int32)(unsafe.Add(a, uint32(s+28)))
	ar = bB
	goto J
H:
	aq = 20
	goto I
K:
	bC = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	at = bC
	goto N
L:
	as = 20
	goto M
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	B = b + 60
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(u+192)))
	l = aA + (k^int32(uint32(c)>>3))&4095*12
	bK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[48])))
	if bK != k {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[49])))
	if bL != c {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[50])))
	if v != 0 {
		goto P
	}
	U = 1
n:
	*(*int32)(unsafe.Add(a, uint32(B))) = U
o:
	aF = 1
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == aF {
		W = az
		X = aF
		goto p
	}
	if w&1 == 0 {
		goto Q
	}
	C = w & -2
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aG {
		q = C
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aG + 1
	q = C
q:
	bV = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(bV+140)))
	if aH != 0 {
		goto R
	}
	W = q
	X = 0
p:
	aI = l0 + 132
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ != 0 {
		G = aJ
		goto S
	}
	bW = 0
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[51])))
	if E == bW {
		goto T
	}
	bX = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[51]))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[52]))) = bY + -1
	Fn2197(m, E)
	a = m.M
	h = E
U:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[6]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+3836)))
	aO = aN + 4
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	Y = h + -8
	*(*int32)(unsafe.Add(a, uint32(aP))) = Y
	aQ = h + -4
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP | bZ&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = aL
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = aL
	aR = aM + 3824
	b0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN
	*(*int32)(unsafe.Add(a, uint32(aO))) = Y
	F = h
V:
	*(*int32)(unsafe.Add(a, uint32(aI))) = F
	if F == 0 {
		goto r
	}
	G = F
S:
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aS = b + 52
	b1 = m.G0
	n = b1 - 16
	m.G0 = n
	b2 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if b2 != 20225472 {
		goto W
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aT != -1 {
		a2 = aT
		goto s
	}
W:
	aU = Fn2165(m, i)
	a = m.M
	if aU != -1 {
		a2 = aU
		goto s
	}
	r = Fn4125(m)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aV = *(*int32)(unsafe.Add(a, _consts[10]))
	if b3 == aV {
		goto X
	}
	Fn4105(m, r)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	a6 = -1
Y:
	m.G0 = n + 16
	if a6 < 0 {
		goto r
	}
	Fn2618(m, l0)
	a = m.M
	a7 = -1
	b8 = Fn1897(m, G, i, l2)
	a = m.M
	if a7 < b8 {
		goto Z
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[53]))
	cc = Fn4103(m, cb, 17049731, b+16)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, _consts[53]))
	ce = Fn4122(m, cd)
	a = m.M
	if ce == ca {
		goto d
	}
	cf = 0
	g = Fn4125(m)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, _consts[53]))
	ch = Fn4118(m, g, cg)
	a = m.M
	if ch == cf {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g+40)))
	if ci != 0 {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g+36)))
	if cj != 0 {
		goto e
	}
	ck = Fn2171(m, g, 20294932, i)
	a = m.M
	if ck != 0 {
		goto aa
	}
	cl = Fn2171(m, g, 20295528, l0)
	a = m.M
	if cl == 0 {
		goto e
	}
aa:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
ab:
	e = a7
b:
	z = e
	O = W
	bj = X
ac:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bk {
		goto t
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bl
	if bl != 0 {
		goto t
	}
	Fn2144(m, ag)
	a = m.M
t:
	if bj != 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bn
	if bn != 0 {
		goto h
	}
	Fn2144(m, O)
	a = m.M
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == 0 {
		f = z
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bo {
		f = z
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bp
	if bp != 0 {
		f = z
		goto a
	}
	Fn2144(m, P)
	a = m.M
	f = z
	goto a
y:
	T = -1
	ay = ax + T
	*(*int32)(unsafe.Add(a, uint32(S))) = ay
	if ay != 0 {
		f = T
		goto a
	}
	Fn2144(m, S)
	a = m.M
	f = T
	goto a
m:
	if k != 0 {
		p = k
		goto f
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(u+206))))
	if 999 < uint32(bM) {
		p = k
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bN != 20225472 {
		p = k
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 100 < bO {
		p = k
		goto f
	}
	bP = Fn2617(m, aA, u)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(u+192)))
	p = bQ
f:
	bR = Fn2632(m, u, c, B)
	a = m.M
	if -1 < bR {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	goto o
P:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(aB < 1073741824) {
		U = v | 1
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
	U = v
	goto n
ad:
	if p == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bS != 20225472 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 100 < bT {
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[50]))) = bU & -2
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[49])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[48]))) = p
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[49]))) = c
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aE
	if aE != 0 {
		goto c
	}
	Fn2144(m, V)
	a = m.M
c:
	goto o
r:
	e = -1
	goto b
R:
	cz = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, q, l0, l2)
	a = m.M
	z = cz
	O = q
	bj = 0
	goto ac
Q:
	if w != 0 {
		q = w
		goto q
	}
	W = 0
	X = 1
	goto p
T:
	aK = Fn4220(m, 20190240)
	a = m.M
	if aK != 0 {
		h = aK
		goto U
	}
	Fn1777(m, 20193444)
	a = m.M
	F = 0
	goto V
s:
	b7 = Fn1781(m, G, i, a2, n+12)
	a = m.M
	if b7 != -3 {
		goto af
	}
	H = -1
	I = 0
i:
	*(*int32)(unsafe.Add(a, uint32(aS))) = I
	a6 = H
	goto Y
X:
	aW = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if aW != 20193232 {
		goto ag
	}
	aY = 17036955
	aZ = aV
ah:
	*(*int32)(unsafe.Add(a, uint32(n))) = i
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	b6 = Fn4103(m, aZ, aY, n)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a1
	if a1 != 0 {
		goto g
	}
	Fn2144(m, r)
	a = m.M
	goto g
ag:
	b4 = Fn2627(m, aW, 20193232)
	a = m.M
	if b4 != 0 {
		goto ai
	}
	aX = 17036996
aj:
	b5 = *(*int32)(unsafe.Add(a, _consts[10]))
	aY = aX
	aZ = b5
	goto ah
ai:
	aX = 17036955
	goto aj
af:
	x = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if x == 0 {
		a3 = 0
		H = a3
		I = a3
		goto i
	}
	a4 = 1
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		H = a4
		I = x
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a5 + 1
	H = a4
	I = x
	goto i
Z:
	j = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ba = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ba < 5 {
		e = j
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if Z&28 != 4 {
		e = j
		goto b
	}
	if Z&32 == 0 {
		goto ak
	}
	if Z&64 != 0 {
		goto al
	}
	bb = 28
am:
	J = o + bb
an:
	bc = J + ba
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(bc+-2))))
	if cn != 95 {
		e = j
		goto b
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(bc+-1))))
	if co != 95 {
		e = j
		goto b
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cp != 95 {
		e = j
		goto b
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(J+1))))
	if cq != 95 {
		e = j
		goto b
	}
	aa = 20218152
ao:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == o {
		goto ap
	}
	if ab != 0 {
		aa = aa + 28
		goto ao
	}
ap:
	if ab == 0 {
		e = j
		goto b
	}
	cr = m.G0
	d = cr - 64
	m.G0 = d
	cs = *(*int32)(unsafe.Add(a, _consts[54]))
	if cs != 0 {
		goto aq
	}
	be = d + 16
ar:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bg == bf {
		goto u
	}
	y = bg
	ad = d + 16
as:
	if uint32(y) <= 20218128 {
		af = y
		goto v
	}
	cv = *(*int32)(unsafe.Add(a, uint32(y+4)))
	N = y
at:
	cw = *(*int32)(unsafe.Add(a, uint32(N+-24)))
	if cw != cv {
		af = N
		goto v
	}
	ae = N + -28
	if 20218128 < uint32(ae) {
		N = ae
		goto at
	}
	af = ae
v:
	*(*int32)(unsafe.Add(a, uint32(ad))) = af
	bh = ad + 4
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bi != 0 {
		y = bi
		ad = bh
		goto as
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cx == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 16
	cy = Fn2744(m, l0, o, d+8)
	a = m.M
u:
	m.G0 = d + 64
	e = j
	goto b
d:
	goto ab
e:
	Fn4105(m, g)
	a = m.M
	goto d
ak:
	cm = *(*int32)(unsafe.Add(a, uint32(o+28)))
	J = cm
	goto an
al:
	bb = 20
	goto am
aq:
	K = d + 16
	L = 20218128
au:
	ct = *(*int32)(unsafe.Add(a, uint32(L+24)))
	if ct != o {
		ac = K
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	ac = K + 4
av:
	bd = L + 28
	cu = *(*int32)(unsafe.Add(a, uint32(bd)))
	if cu != 0 {
		K = ac
		L = bd
		goto au
	}
	be = ac
	goto ar
}
func Fn2985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var e, ao, c, ap, aq, k, l, A, B, n, ar, C, D, E, F, G int32
	var o, H, p, f, I, as, at, q, J, K, L, N, au, av, aw, ax int32
	var ay, O, P, Q, R, r, g, S, T, az, aA, aB, h, U, V, d int32
	var aC, aD, s, W, X, Y, Z, aE, aF, t, u, aa, aG, b, aH, v int32
	var aI, w, aJ, x, aK, i, ab, ac, ad, ae, af, j, aL, ag, ah, ai int32
	var aj, y, ak, al, am, an, aM, aN, aO, aP, aQ, z int32
	e = 0
	ao = m.G0
	c = ao - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = l4 - (l3 + l5 + l6) - base.B2i32(l7 != e)
	if l7 == e {
		k = e
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l8)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	k = aq
f:
	l = l0 + 8
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	A = 16
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+A))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = l6
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = k
	n = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	ar = *(*int32)(unsafe.Add(a, uint32(l9+A)))
	switch ar + -32 {
	case 0:
		goto g
	default:
	case 11:
		goto h
	}
	G = 45
	if l2 != G {
		H = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 1
	o = G
b:
	*(*uint8)(unsafe.Add(a, uint32(l0+16))) = uint8(o)
	H = 1
i:
	if l6 != 0 {
		goto j
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = p
	O = l1
	P = k
	Q = H
	R = l5
	r = p
	g = p
k:
	S = O + Q + P + g + R
	T = 0
	az = *(*int32)(unsafe.Add(a, uint32(l9)))
	if az != 48 {
		h = T
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l9+4)))
	if aA != 61 {
		h = T
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l9+20)))
	h = g + aB - (S + r)
c:
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = h
	U = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if U != 0 {
		goto l
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = V
	t = V
	u = r
	aa = g
m:
	aG = *(*int32)(unsafe.Add(a, uint32(l9+20)))
	b = aG - (S + t + u) + aa
	if b < 1 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l9+4)))
	switch aH + -60 {
	default:
	case 1:
		goto n
	case 2:
		goto o
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33:
		goto p
	case 34:
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b
d:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = aI
r:
	if w != 0 {
		i = w
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aJ != 0 {
		i = 0
		goto a
	}
	x = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aK == x {
		ae = x
		goto s
	}
	i = x
a:
	ab = *(*int32)(unsafe.Add(a, uint32(l10)))
	ac = *(*int32)(unsafe.Add(a, uint32(l9)))
	if uint32(ac) < uint32(ab) {
		goto t
	}
	ad = ac
u:
	*(*int32)(unsafe.Add(a, uint32(l10))) = ad
	ae = i
s:
	af = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if af == 0 {
		goto v
	}
	j = *(*int32)(unsafe.Add(a, uint32(l10)))
	aL = *(*int32)(unsafe.Add(a, uint32(l8)))
	ag = *(*int32)(unsafe.Add(a, uint32(aL+16)))
	if ag&64 != 0 {
		goto w
	}
	ah = 2
	ai = int32(uint32(ag)>>(uint(ah)%32)) & 7
	if ai == ah {
		goto x
	}
	aj = 1114111
y:
	if ai == 1 {
		goto z
	}
	y = aj
A:
	if uint32(y) < uint32(j) {
		goto B
	}
	ak = y
C:
	an = ak
D:
	*(*int32)(unsafe.Add(a, uint32(l10))) = an
v:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = u + t + ae + af + aM + aN + aO + aP + aQ
e:
	m.G0 = c + 16
	return z
g:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	E = 45
	if l2 == E {
		goto E
	}
	F = 32
F:
	o = F
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	C = 45
	if l2 == C {
		goto G
	}
	D = 43
H:
	o = D
	goto b
G:
	D = C
	goto H
E:
	F = E
	goto F
j:
	f = 0
	I = 12
	as = *(*int32)(unsafe.Add(a, uint32(l8+I)))
	at = *(*int32)(unsafe.Add(a, uint32(l8+8)))
	q = Fn2992(m, f, f, f, f, l6, l6, as, at, c+I, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = q
	J = -1
	if q == J {
		z = J
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l10)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(L) < uint32(K) {
		goto I
	}
	N = L
J:
	*(*int32)(unsafe.Add(a, uint32(l10))) = N
	au = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	av = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	O = ax
	P = aw
	Q = ay
	R = au
	r = q
	g = av
	goto k
I:
	N = K
	goto J
l:
	d = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l8+12)))
	aD = *(*int32)(unsafe.Add(a, uint32(l8+4)))
	s = Fn2992(m, d, d, d, d, U, h, aC, aD, c+8, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = s
	W = -1
	if s == W {
		z = W
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l10)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(Y) < uint32(X) {
		goto K
	}
	Z = Y
L:
	*(*int32)(unsafe.Add(a, uint32(l10))) = Z
	aE = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	t = s
	u = aF
	aa = aE
	goto m
K:
	Z = X
	goto L
p:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	i = b
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	goto d
q:
	v = int32(uint32(b) >> 1)
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b - v
	w = v
	goto r
t:
	ad = ab
	goto u
w:
	al = 127
	if uint32(al) < uint32(j) {
		goto M
	}
	am = al
N:
	an = am
	goto D
x:
	aj = 65535
	goto y
z:
	y = 255
	goto A
B:
	ak = j
	goto C
M:
	am = j
	goto N
}
func Fn3087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var bm, b, bn, bo, bp, j, bq, br, C, bs, S, bt, bu, bv, w, T int32
	var U, x, V, bw, bx, W, h, by, X, bz, bA, p, Y, Z, bB, bC int32
	var bD, aa, D, bE, bF, q, ab, ac, bG, bH, bI, ad, E, bJ, r, ae int32
	var af, bK, bL, bM, ag, ah, y, s, ai, aj, k, ak, z, al, am, bN int32
	var F, G, bO, d, an, bP, bQ, bR, ao, bS, A, ap, bT, bU, bV, bW int32
	var bX, bY, aq, H, bZ, e, ar, as, b0, b1, b2, b3, l, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, at, f, cc, cd, au, I, ce, av, aw, J, ax int32
	var n, cf, cg, K, o, ay, ch, ci, L, az, aA, cj, ck, cl, N, aB int32
	var aC, aD, aE, cm, t, cn, O, aF, aG, aH, aI, aJ, aK, u, B, co int32
	var cp, aL, aM, aN, aO, aP, cq, cr, c, v, i, aQ, aR, aS, aT, aU int32
	var P, cs, ct, aV, cu, cv, cw, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, cx, a6, a7, cy, cz, a8, a9, ba, cA, bb, cB, cC, bc, bd, cD int32
	var be, cE, bf, Q, cF, bg, bh, bi, bj, R, bk, bl, g int32
	_, _, _, _, _, _, _, _ = bv, bD, bI, bM, b3, b6, cb, cg
	bm = m.G0
	b = bm - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bn != 0 {
		goto f
	}
	bo = 0
	bp = m.G0
	j = bp - 16
	m.G0 = j
	bq = *(*int32)(unsafe.Add(a, _consts[6]))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[56])))
	if l0 != 0 {
		goto v
	}
	C = 16798100
w:
	bs = Fn1869(m, br, C, j+12)
	a = m.M
	if bs < 0 {
		w = bo
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if S != 0 {
		w = S
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[57]))
	bv = Fn4103(m, bu, 17043047, j)
	a = m.M
	w = bt
g:
	m.G0 = j + 16
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	if w != 0 {
		goto f
	}
	g = -1
a:
	m.G0 = b + 32
	return g
f:
	T = *(*int32)(unsafe.Add(a, uint32(l7)))
	U = *(*int32)(unsafe.Add(a, uint32(l6)))
	x = *(*int32)(unsafe.Add(a, uint32(l8)))
	if x != 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(l4)))
	bw = *(*int32)(unsafe.Add(a, uint32(l5)))
	bx = m.G0
	W = 32
	h = bx - W
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h+16))) = T
	*(*int32)(unsafe.Add(a, uint32(h+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = l2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bw - V
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	by = *(*int32)(unsafe.Add(a, _consts[58]))
	X = Fn867(m, by, 16835669, h)
	a = m.M
	m.G0 = h + W
	*(*int32)(unsafe.Add(a, uint32(l8))) = X
	F = X
y:
	G = -1
	if F == 0 {
		g = G
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = Fn862(m, bO, F)
	a = m.M
	if d == 0 {
		g = G
		goto a
	}
	an = 4
	bP = *(*int32)(unsafe.Add(a, uint32(d+an)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+87))))
	if bQ&an != 0 {
		goto z
	}
	bR = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, bR, 16924908)
	a = m.M
b:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		g = G
		goto a
	}
	R = -1
	bk = bj + R
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		g = R
		goto a
	}
	bl = R
A:
	Fn2144(m, d)
	a = m.M
	g = bl
	goto a
v:
	C = l0
	goto w
x:
	bz = 0
	bA = m.G0
	p = bA - 16
	m.G0 = p
	Y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	Z = *(*int32)(unsafe.Add(a, _consts[55]))
	if Y == Z {
		goto h
	}
	bB = Fn2627(m, Y, Z)
	a = m.M
	if bB != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 16863807
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = x
	bC = *(*int32)(unsafe.Add(a, _consts[10]))
	bD = Fn4103(m, bC, 16976946, p)
	a = m.M
	aa = -1
B:
	m.G0 = p + 16
	if aa != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l8)))
	bE = 0
	bF = m.G0
	q = bF - 16
	m.G0 = q
	ab = *(*int32)(unsafe.Add(a, uint32(D+4)))
	ac = *(*int32)(unsafe.Add(a, _consts[55]))
	if ab == ac {
		goto j
	}
	bG = Fn2627(m, ab, ac)
	a = m.M
	if bG != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 16863807
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = D
	bH = *(*int32)(unsafe.Add(a, _consts[10]))
	bI = Fn4103(m, bH, 16976946, q)
	a = m.M
	ad = -1
C:
	m.G0 = q + 16
	if ad != 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l8)))
	bJ = m.G0
	r = bJ - 16
	m.G0 = r
	ae = *(*int32)(unsafe.Add(a, uint32(E+4)))
	af = *(*int32)(unsafe.Add(a, _consts[55]))
	if ae == af {
		goto k
	}
	bK = Fn2627(m, ae, af)
	a = m.M
	if bK != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 16863807
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = E
	bL = *(*int32)(unsafe.Add(a, _consts[10]))
	bM = Fn4103(m, bL, 16976946, r)
	a = m.M
	k = -1
c:
	m.G0 = r + 16
	if k == 0 {
		goto l
	}
i:
	ak = -1
	z = *(*int32)(unsafe.Add(a, uint32(l8)))
	if z == 0 {
		g = ak
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = 0
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < al {
		g = ak
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = am
	if am != 0 {
		goto l
	}
	Fn2144(m, z)
	a = m.M
l:
	bN = *(*int32)(unsafe.Add(a, uint32(l8)))
	F = bN
	goto y
h:
	*(*int32)(unsafe.Add(a, uint32(x+44))) = U
	aa = bz
	goto B
j:
	*(*int32)(unsafe.Add(a, uint32(D+48))) = T
	ad = bE
	goto C
k:
	ag = Fn3052(m, l3)
	a = m.M
	if ag == 0 {
		k = -1
		goto c
	}
	ah = E + 52
	y = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag
	s = 0
	if y == s {
		k = s
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		k = s
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aj
	if aj != 0 {
		k = s
		goto c
	}
	Fn2144(m, y)
	a = m.M
	k = s
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	ao = 16
	bS = m.G0
	A = bS - ao
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = b + ao
	ap = 4
	bT = *(*int32)(unsafe.Add(a, uint32(d+ap)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+87))))
	if bU&ap != 0 {
		goto D
	}
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn4116(m, bW, 16924329)
	a = m.M
	aq = bV
E:
	m.G0 = A + 16
	if aq == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l8)))
	bZ = m.G0
	e = bZ - 48
	m.G0 = e
	ar = *(*int32)(unsafe.Add(a, uint32(H+4)))
	as = *(*int32)(unsafe.Add(a, _consts[55]))
	if ar == as {
		goto m
	}
	b0 = Fn2627(m, ar, as)
	a = m.M
	if b0 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 16863807
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = H
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[10]))
	b3 = Fn4103(m, b2, 16976946, e+32)
	a = m.M
	f = b1
d:
	m.G0 = e + 48
	if f == 0 {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l5)))
	cd = *(*int32)(unsafe.Add(a, uint32(l4)))
	au = f + 16
	*(*int32)(unsafe.Add(a, uint32(l4))) = au
	I = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = au + I
	ce = *(*int32)(unsafe.Add(a, uint32(l7)))
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto n
	}
	Fn2144(m, f)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if -1 < J {
		n = J
		goto F
	}
	ax = J + I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	n = ax
F:
	if n < 0 {
		goto G
	}
	if n <= I {
		goto H
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	cf = *(*int32)(unsafe.Add(a, _consts[28]))
	cg = Fn4103(m, cf, 16845950, b)
	a = m.M
	goto b
D:
	bX = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bY = Fn4230(m, d, d+16, bX, 16924905, A+12, 0)
	a = m.M
	aq = bY
	goto E
m:
	l = *(*int32)(unsafe.Add(a, uint32(H+40)))
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 16801820
		b4 = 0
		b5 = *(*int32)(unsafe.Add(a, _consts[10]))
		b6 = Fn4103(m, b5, 16797031, e)
		a = m.M
		f = b4
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+87))))
	if b8&8 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = 16801820
		*(*int32)(unsafe.Add(a, uint32(e)+20)) = 16841824
		b9 = 0
		ca = *(*int32)(unsafe.Add(a, _consts[10]))
		cb = Fn4103(m, ca, 16859100, e+16)
		a = m.M
		f = b9
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		f = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = at + 1
	f = l
	goto d
H:
	K = cc - (ce + cd)
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if 1 < ay {
		goto I
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l5)))
	ci = *(*int32)(unsafe.Add(a, uint32(l4)))
	L = ci + n
	az = ch - L
	if K < az {
		aC = az
		aD = L
		goto o
	}
	c = o
	v = L
e:
	i = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if i != 0 {
		goto J
	}
	Q = 0
p:
	if Q == -1 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l7))) = cF
	*(*int32)(unsafe.Add(a, uint32(l9))) = v
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if bg <= 1073741823 {
		goto K
	}
	g = 0
	goto a
q:
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(l10+32))) = uint8(cn)
	O = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aF = O & 64
	if aF != 0 {
		aK = 127
		goto L
	}
	aG = 2
	aH = int32(uint32(O)>>(uint(aG)%32)) & 7
	if aH == aG {
		goto M
	}
	aI = 1114111
N:
	if aH == 1 {
		goto O
	}
	aJ = aI
P:
	aK = aJ
L:
	u = *(*int32)(unsafe.Add(a, uint32(l10+20)))
	B = *(*int32)(unsafe.Add(a, uint32(l10+24)))
	co = *(*int32)(unsafe.Add(a, uint32(l10+12)))
	if uint32(co) < uint32(aK) {
		goto Q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l10+16)))
	if B-u <= cp-u {
		c = o
		v = t
		goto e
	}
	if B != u {
		goto r
	}
	c = o
	v = t
	goto e
o:
	aE = l10 + 24
	cm = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aC - K + cm
	t = aD
	goto q
I:
	aA = l10 + 24
	cj = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ay + cj + -1
	ck = *(*int32)(unsafe.Add(a, uint32(l5)))
	cl = *(*int32)(unsafe.Add(a, uint32(l4)))
	N = cl + n
	aB = ck - N
	if aB <= K {
		t = N
		goto q
	}
	aC = aB
	aD = N
	goto o
M:
	aI = 65535
	goto N
O:
	aJ = 255
	goto P
r:
	if aF != 0 {
		aP = 127
		goto R
	}
	aL = 2
	aM = int32(uint32(O)>>(uint(aL)%32)) & 7
	if aM == aL {
		goto S
	}
	aN = 1114111
T:
	if aM == 1 {
		goto U
	}
	aO = aN
V:
	aP = aO
R:
	cq = Fn2996(m, l10, B-u, aP)
	a = m.M
	if cq == -1 {
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = cr
	v = t
	goto e
Q:
	if B == u {
		c = o
		v = t
		goto e
	}
	goto r
S:
	aN = 65535
	goto T
U:
	aO = 255
	goto V
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aQ&64 != 0 {
		P = 127
		goto W
	}
	aR = 2
	aS = int32(uint32(aQ)>>(uint(aR)%32)) & 7
	if aS == aR {
		goto X
	}
	aT = 1114111
Y:
	if aS == 1 {
		goto Z
	}
	aU = aT
aa:
	P = aU
W:
	cs = *(*int32)(unsafe.Add(a, uint32(l10+12)))
	if uint32(cs) < uint32(P) {
		goto ab
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l10+16)))
	aV = *(*int32)(unsafe.Add(a, uint32(l10+20)))
	if i <= ct-aV {
		bc = aV
		goto s
	}
ab:
	cu = *(*int32)(unsafe.Add(a, uint32(l10)))
	if cu != 0 {
		goto t
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l10+32))))
	if cv != 0 {
		goto t
	}
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(l10+33))) = uint8(cw)
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(l10))) = c
	aX = c + 16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY&64 != 0 {
		a3 = 127
		goto ad
	}
	aZ = 2
	a0 = int32(uint32(aY)>>(uint(aZ)%32)) & 7
	if a0 == aZ {
		goto ae
	}
	a1 = 1114111
af:
	if a0 == 1 {
		goto ag
	}
	a2 = a1
ah:
	a3 = a2
ad:
	*(*int32)(unsafe.Add(a, uint32(l10+12))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if a4&32 == 0 {
		goto ai
	}
	if a4&64 != 0 {
		goto aj
	}
	a5 = 28
ak:
	a6 = c + a5
al:
	*(*int32)(unsafe.Add(a, uint32(l10+4))) = a6
	a7 = 0
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l10+33))))
	if cy != 0 {
		a8 = a7
		a9 = a7
		goto am
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a8 = int32(uint32(cz)>>2) & 7
	a9 = i
am:
	*(*int32)(unsafe.Add(a, uint32(l10+16))) = a9
	*(*int32)(unsafe.Add(a, uint32(l10+8))) = a8
	ba = l10 + 20
	cA = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = cA + i
	Q = 0
	goto p
X:
	aT = 65535
	goto Y
Z:
	aU = 255
	goto aa
u:
	Q = bf
	goto p
s:
	bd = 0
	cD = *(*int32)(unsafe.Add(a, uint32(l10)))
	Fn3044(m, cD, bc, c, bd, i)
	a = m.M
	be = l10 + 20
	cE = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = cE + i
	bf = bd
	goto u
t:
	bb = -1
	cB = Fn2996(m, l10, i, P)
	a = m.M
	if cB == bb {
		bf = bb
		goto u
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l10+20)))
	bc = cC
	goto s
ae:
	a1 = 65535
	goto af
ag:
	a2 = 255
	goto ah
ai:
	cx = *(*int32)(unsafe.Add(a, uint32(c+28)))
	a6 = cx
	goto al
aj:
	a5 = 20
	goto ak
K:
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	bi = 0
	if bh != 0 {
		g = bi
		goto a
	}
	bl = bi
	goto A
}
func Fn3200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a3, j, o, a4, x, L, N, p, Z, y, z, g, aa, ab, ac, u int32
	var a5, a6, ad, a7, k, a8, a9, ba, ae, bb, d, bc, A, bd, B, be int32
	var af, C, bf, O, q, ag, ah, ai, aj, P, ak, al, am, Q, an, ao int32
	var bg, v, ap, bh, bi, aq, D, bj, bk, ar, bl, l, bm, bn, bo, as int32
	var bp, e, bq, E, br, F, bs, at, G, bt, R, r, au, av, aw, ax int32
	var S, ay, az, aA, T, aB, aC, bu, w, aD, bv, bw, bx, aE, aF, s int32
	var t, by, bz, h, bA, aG, aH, aI, bB, aJ, bC, bD, bE, aK, bF, bG int32
	var bH, bI, bJ, aL, aM, bK, aN, bL, bM, n, b, U, bN, c, aO, V int32
	var bO, aP, H, aQ, bP, W, bQ, aR, I, aS, bR, aT, bS, J, X, aU int32
	var K, aV, aW, bT, aX, aY, bU, bV, Y, aZ, a0, i, a1, a2, f int32
	_, _, _, _ = bb, bp, bJ, bV
	a3 = m.G0
	j = a3 - 32
	m.G0 = j
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	L = l1 + 16
	N = a4 + o
i:
	p = 0
	Z = Fn4244(m, L, o, l2, p, 20226964, p, 3, p, p, j+20)
	a = m.M
	if Z == p {
		f = p
		goto a
	}
	y = Z
	z = N
o:
	if z != 0 {
		goto p
	}
	b = 20275416
h:
	if l0 != 20225472 {
		goto q
	}
	f = b
a:
	m.G0 = j + 32
	return f
n:
	x = l1 + 16
	if x == 0 {
		L = x
		N = o
		goto i
	}
	if 4 <= uint32(o) {
		L = x
		N = o
		goto i
	}
	y = x
	z = o
	goto o
p:
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	if g == 0 {
		ac = z
		goto j
	}
	aa = z + -1
	if aa != 0 {
		ac = aa
		goto j
	}
	ab = 0
	s = ab
	t = ab
r:
	if t|s != 0 {
		goto s
	}
	by = Fn2152(m, g)
	a = m.M
	b = by
	goto h
j:
	u = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if u != 0 {
		goto t
	}
	aq = 0
u:
	D = *(*int32)(unsafe.Add(a, uint32(y+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(D+4)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+87))))
	if bk&16 != 0 {
		goto v
	}
	ar = 16859831
	bl = m.G0
	l = bl - 16
	m.G0 = l
	bm = *(*int32)(unsafe.Add(a, _consts[10]))
	if D != 20198636 {
		goto w
	}
	as = 16920033
x:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 17042723
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	bp = Fn4103(m, bm, 16847981, l)
	a = m.M
	m.G0 = l + 16
	f = 0
	goto a
k:
	if g != 0 {
		s = aE
		t = aF
		goto r
	}
	b = 20275416
	goto h
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+87))))
	if a6&16 != 0 {
		goto y
	}
	ad = 16859831
	a7 = m.G0
	k = a7 - 16
	m.G0 = k
	a8 = *(*int32)(unsafe.Add(a, _consts[10]))
	if u != 20198636 {
		goto z
	}
	ae = 16920033
A:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 17048049
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	bb = Fn4103(m, a8, 16847981, k)
	a = m.M
	m.G0 = k + 16
	f = 0
	goto a
y:
	d = Fn3114(m, u, j+16)
	a = m.M
	if d == 0 {
		goto B
	}
	if d&3 == 0 {
		q = d
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bc != 0 {
		goto C
	}
	ap = d - d
D:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ap == bh {
		goto E
	}
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bi, 16867040)
	a = m.M
B:
	f = 0
	goto a
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	ae = ba
	goto A
E:
	if uint32(ac) <= 1 {
		aE = d
		aF = 0
		goto k
	}
	aq = d
	goto u
d:
	ap = v - d
	goto D
c:
	ag = q + -5
	ah = q + -4
F:
	ai = 4
	aj = ag + ai
	P = ah + ai
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	al = -2139062144
	if (16843008-ak|ak)&al == al {
		ag = aj
		ah = P
		goto F
	}
	am = aj
	Q = P
G:
	an = 1
	ao = am + an
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bg != 0 {
		am = ao
		Q = Q + an
		goto G
	}
	v = ao
	goto d
C:
	A = d + 1
	if A&3 == 0 {
		q = A
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bd == 0 {
		v = A
		goto d
	}
	B = d + 2
	if B&3 == 0 {
		q = B
		goto c
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if be == 0 {
		v = B
		goto d
	}
	af = 3
	C = d + af
	if C&af == 0 {
		q = C
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bf == 0 {
		v = C
		goto d
	}
	O = d + 4
	if O&3 != 0 {
		v = O
		goto d
	}
	q = O
	goto c
v:
	e = Fn3114(m, D, j+12)
	a = m.M
	if e != 0 {
		goto H
	}
	f = 0
	goto a
w:
	bn = *(*int32)(unsafe.Add(a, uint32(D+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	as = bo
	goto x
H:
	if e&3 == 0 {
		r = e
		goto e
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bq != 0 {
		goto I
	}
	aD = e - e
J:
	bv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aD == bv {
		aE = aq
		aF = e
		goto k
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bx, 16867040)
	a = m.M
	f = bw
	goto a
f:
	aD = w - e
	goto J
e:
	au = r + -5
	av = r + -4
K:
	aw = 4
	ax = au + aw
	S = av + aw
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	az = -2139062144
	if (16843008-ay|ay)&az == az {
		au = ax
		av = S
		goto K
	}
	aA = ax
	T = S
L:
	aB = 1
	aC = aA + aB
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bu != 0 {
		aA = aC
		T = T + aB
		goto L
	}
	w = aC
	goto f
I:
	E = e + 1
	if E&3 == 0 {
		r = E
		goto e
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if br == 0 {
		w = E
		goto f
	}
	F = e + 2
	if F&3 == 0 {
		r = F
		goto e
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bs == 0 {
		w = F
		goto f
	}
	at = 3
	G = e + at
	if G&at == 0 {
		r = G
		goto e
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bt == 0 {
		w = G
		goto f
	}
	R = e + 4
	if R&3 != 0 {
		w = R
		goto f
	}
	r = R
	goto e
s:
	bz = m.G0
	h = bz - 48
	m.G0 = h
	if g != 0 {
		goto M
	}
	Fn4147(m, 16960939, 3475)
	a = m.M
	n = 0
b:
	m.G0 = h + 48
	b = n
	goto h
M:
	bA = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(bA+84)))
	if aG&134217728 == 0 {
		goto N
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aH != 0 {
		goto O
	}
	aI = 0
	bB = Fn3078(m, s, t)
	a = m.M
	if bB < aI {
		goto P
	}
	aJ = 20275416
Q:
	n = aJ
	goto b
N:
	if aG&268435456 == 0 {
		goto R
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, bE, 16948094)
	a = m.M
	n = bD
	goto b
O:
	bC = Fn3079(m, g+16, aH, s, t)
	a = m.M
	n = bC
	goto b
P:
	aJ = aI
	goto Q
R:
	aK = 0
	bF = Fn516(m, g, h+4, aK)
	a = m.M
	if !(-1 < bF) {
		bG = *(*int32)(unsafe.Add(a, uint32(g+4)))
		bH = *(*int32)(unsafe.Add(a, uint32(bG+12)))
		*(*int32)(unsafe.Add(a, uint32(h))) = bH
		bI = *(*int32)(unsafe.Add(a, _consts[10]))
		bJ = Fn4103(m, bI, 16944078, h)
		a = m.M
		n = aK
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aL != 0 {
		goto S
	}
	Fn515(m, h+4)
	a = m.M
	aM = 0
	bK = Fn3078(m, s, t)
	a = m.M
	if bK < aM {
		goto T
	}
	aN = 20275416
U:
	n = aN
	goto b
S:
	bL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bM = Fn3079(m, bL, aL, s, t)
	a = m.M
	Fn515(m, h+4)
	a = m.M
	n = bM
	goto b
T:
	aN = aM
	goto U
q:
	if b == 0 {
		f = b
		goto a
	}
	U = 0
	bN = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	c = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, l0, U)
	a = m.M
	if c == U {
		i = U
		goto g
	}
	aO = 16
	V = b + aO
	bO = *(*int32)(unsafe.Add(a, uint32(V)))
	aP = 8
	H = *(*int32)(unsafe.Add(a, uint32(b+aP)))
	*(*int32)(unsafe.Add(a, uint32(c+aP))) = H
	aQ = 12
	bP = *(*int32)(unsafe.Add(a, uint32(b+aQ)))
	*(*int32)(unsafe.Add(a, uint32(c+aQ))) = bP
	W = c + aO
	bQ = *(*int32)(unsafe.Add(a, uint32(W)))
	aR = 2
	I = int32(uint32(bO)>>(uint(aR)%32)) & 7
	aS = bQ&-64 | I<<(uint(aR)%32)
	*(*int32)(unsafe.Add(a, uint32(W))) = aS
	bR = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 0
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = aS&-228 | bR&64
	aT = 1
	switch I + -1 {
	case 0:
		goto V
	case 1:
		J = I
		X = aT
		goto l
	default:
	}
	J = 4
	X = aT
l:
	if int32(base.Ui32(int32(2147483647))>>(uint(base.I32_ctz(J))%32)) <= H {
		goto m
	}
	aU = H + 1
	K = Fn2362(m, J*aU)
	a = m.M
	if K == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c+28))) = K
	if X != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c+24))) = K
	*(*int32)(unsafe.Add(a, uint32(c+20))) = H
W:
	aV = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aV&32 == 0 {
		goto X
	}
	if aV&64 != 0 {
		goto Y
	}
	aW = 28
Z:
	aX = b + aW
aa:
	aY = I * aU
	if aY != 0 {
		goto ab
	}
	i = c
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a1 {
		f = i
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	if a2 != 0 {
		f = i
		goto a
	}
	Fn2144(m, b)
	a = m.M
	f = i
	goto a
V:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	J = 1
	X = base.B2i32(bS&64 == 0)
	goto l
m:
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	bV = Fn1132(m, bU)
	a = m.M
	Y = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		i = Y
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		i = Y
		goto g
	}
	Fn2144(m, c)
	a = m.M
	i = Y
	goto g
X:
	bT = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aX = bT
	goto aa
Y:
	aW = 20
	goto Z
ab:
	base.MemoryCopy(m, K, aX, aY)
	i = c
	goto g
}
func Fn3311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, c, d, e, b, g, s, O, aw, P, ax, Q, ay, R, az, S int32
	var aA, T, aB, n, U, t, u, h, v, w, i, x, V, aC, W, aD int32
	var X, aE, Y, aF, Z, aG, aa, aH, o, y, ab, ac, z, A, B, j int32
	var C, k, D, ad, aI, ae, aJ, af, aK, ag, aL, ah, aM, ai, aN, E int32
	var aj, p, F, G, H, I, f, l, J, ak, aO, al, aP, am, aQ, an int32
	var aR, ao, aS, ap, aT, K, L, aU, aV, aW, aX, aq, ar, aY, as, q int32
	var at, aZ, au, a0, av, a1, a2, r, a3, a4 int32
	_ = aX
	N = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(N)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(c < d) {
		return 1
	}
	e = c + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(b+16)))
	s = g & 32
	switch int32(uint32(g)>>2)&7 + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if s == 0 {
		goto m
	}
	if g&64 != 0 {
		goto n
	}
	S = 28
o:
	T = b + S
p:
	aB = *(*int32)(unsafe.Add(a, uint32(T+c<<2)))
	n = aB
c:
	if n == 91 {
		goto q
	}
	if n == 46 {
		goto r
	}
	r = 16869743
a:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, a4, r)
	a = m.M
	return a3
l:
	if s == 0 {
		goto s
	}
	if g&64 != 0 {
		goto t
	}
	Q = 28
u:
	R = b + Q
v:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(R+c<<1))))
	n = az
	goto c
k:
	if s == 0 {
		goto w
	}
	if g&64 != 0 {
		goto x
	}
	O = 28
y:
	P = b + O
z:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(P+c))))
	n = ax
	goto c
w:
	aw = *(*int32)(unsafe.Add(a, uint32(b+28)))
	P = aw
	goto z
x:
	O = 20
	goto y
s:
	ay = *(*int32)(unsafe.Add(a, uint32(b+28)))
	R = ay
	goto v
t:
	Q = 20
	goto u
m:
	aA = *(*int32)(unsafe.Add(a, uint32(b+28)))
	T = aA
	goto p
n:
	S = 20
	goto o
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if a1 == a2 {
		goto A
	}
	return 2
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = e
	ab = 16901948
	if e == d {
		r = ab
		goto a
	}
	ac = 2
	z = b + 28
	A = c<<(uint(ac)%32) + 4
	B = c<<1 + ac
	j = e
B:
	C = j + 1
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = C
	k = *(*int32)(unsafe.Add(a, uint32(b+16)))
	D = k & 32
	switch int32(uint32(k)>>2)&7 + -1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	if D == 0 {
		goto E
	}
	if k&64 != 0 {
		goto F
	}
	ah = 28
G:
	ai = b + ah
H:
	aN = *(*int32)(unsafe.Add(a, uint32(ai+A)))
	E = aN
d:
	if E == 93 {
		goto I
	}
	if d == C {
		r = ab
		goto a
	}
	A = A + 4
	B = B + 2
	j = C
	goto B
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = e
	if e != d {
		goto J
	}
	y = d
e:
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = y
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	goto b
J:
	U = 2
	t = b + 28
	u = c<<1 + U
	h = e
	v = c<<(uint(U)%32) + 4
K:
	w = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = w
	i = *(*int32)(unsafe.Add(a, uint32(b+16)))
	x = i & 32
	switch int32(uint32(i)>>2)&7 + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	if x == 0 {
		goto N
	}
	if i&64 != 0 {
		goto O
	}
	Z = 28
P:
	aa = b + Z
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(aa+v)))
	o = aH
f:
	if o == 91 {
		goto g
	}
	if o == 46 {
		goto g
	}
	if d != w {
		u = u + 2
		h = w
		v = v + 4
		goto K
	}
	y = d
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = h
	y = h
	goto e
M:
	if x == 0 {
		goto R
	}
	if i&64 != 0 {
		goto S
	}
	X = 28
T:
	Y = b + X
U:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(Y+u))))
	o = aF
	goto f
L:
	if x == 0 {
		goto V
	}
	if i&64 != 0 {
		goto W
	}
	V = 28
X:
	W = b + V
Y:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(W+h))))
	o = aD
	goto f
V:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	W = aC
	goto Y
W:
	V = 20
	goto X
R:
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	Y = aE
	goto U
S:
	X = 20
	goto T
N:
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	aa = aG
	goto Q
O:
	Z = 20
	goto P
I:
	aj = l3 + 8
	*(*int32)(unsafe.Add(a, uint32(aj))) = j
	p = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if j <= p {
		as = -1
		goto h
	}
	F = 0
	G = p
	H = p << 2
	I = p << 1
Z:
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = *(*int32)(unsafe.Add(a, uint32(f+16)))
	J = l & 32
	switch int32(uint32(l)>>2)&7 + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	if J == 0 {
		goto ac
	}
	if l&64 != 0 {
		goto ad
	}
	ao = 28
ae:
	ap = f + ao
af:
	aT = *(*int32)(unsafe.Add(a, uint32(ap+H)))
	K = aT
i:
	L = Fn3019(m, K)
	a = m.M
	if 0 <= L {
		goto ag
	}
	q = -1
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	if q != -1 {
		goto b
	}
	at = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*int32)(unsafe.Add(a, uint32(aZ+88)))
	if au == at {
		av = at
		goto ah
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(au+4)))
	av = a0
ah:
	if av == 0 {
		goto b
	}
	return 0
D:
	if D == 0 {
		goto ai
	}
	if k&64 != 0 {
		goto aj
	}
	af = 28
ak:
	ag = b + af
al:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(ag+B))))
	E = aL
	goto d
C:
	if D == 0 {
		goto am
	}
	if k&64 != 0 {
		goto an
	}
	ad = 28
ao:
	ae = b + ad
ap:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ae+j))))
	E = aJ
	goto d
am:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	ae = aI
	goto ap
an:
	ad = 20
	goto ao
ai:
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	ag = aK
	goto al
aj:
	af = 20
	goto ak
E:
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	ai = aM
	goto H
F:
	ah = 20
	goto G
h:
	q = as
	goto j
aq:
	as = aq
	goto h
ab:
	if J == 0 {
		goto ar
	}
	if l&64 != 0 {
		goto as
	}
	am = 28
at:
	an = f + am
au:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(an+I))))
	K = aR
	goto i
aa:
	if J == 0 {
		goto av
	}
	if l&64 != 0 {
		goto aw
	}
	ak = 28
ax:
	al = f + ak
ay:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(al+G))))
	K = aP
	goto i
av:
	aO = *(*int32)(unsafe.Add(a, uint32(f+28)))
	al = aO
	goto ay
aw:
	ak = 20
	goto ax
ar:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	an = aQ
	goto au
as:
	am = 20
	goto at
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(f+28)))
	ap = aS
	goto af
ad:
	ao = 20
	goto ae
ag:
	aU = base.I32_div_u_s(L^2147483647, int32(10))
	if !(F <= aU) {
		aV = 0
		aW = *(*int32)(unsafe.Add(a, _consts[5]))
		aX = Fn4103(m, aW, 16901717, aV)
		a = m.M
		q = -1
		goto j
	}
	aq = L + F*10
	ar = G + 1
	aY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ar < aY {
		F = aq
		G = ar
		H = H + 4
		I = I + 2
		goto Z
	}
	goto aq
A:
	r = 16901835
	goto a
}
func Fn3751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aj, b, ak, al, w, am, an, x, d, y, ao, ap, z, aq, A, ar int32
	var as, q, r, at, B, e, C, au, av, D, aw, E, ax, ay, F, G int32
	var H, I, az, J, aA, aB, l, aC, K, aD, n, aE, aF, aG, s, L int32
	var aH, f, aI, t, N, O, P, aJ, aK, aL, aM, h, i, Q, R, S int32
	var aN, aO, aP, aQ, T, aR, U, V, W, X, aS, Y, aT, aU, o, Z int32
	var aa, aV, k, ab, ac, u, aW, aX, aY, p, aZ, a0, a1, v, ad, a2 int32
	var ae, a3, af, a4, a5, a6, c, j, ag, ah, ai, a7, a8, a9, ba, g int32
	_, _, _ = aK, aO, a8
	aj = m.G0
	b = aj - 32
	m.G0 = b
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+3880)))
	if l7 != 0 {
		q = l7
		goto e
	}
	if al != 1 {
		q = l7
		goto e
	}
	w = 20537580
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(an+56)))
	if x == am {
		r = w
		goto j
	}
	d = x
o:
	y = int32(*(*int8)(unsafe.Add(a, uint32(d+38))))
	if 2 < y {
		goto p
	}
	if y == 1 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	z = ap & -2
	aq = *(*int32)(unsafe.Add(a, uint32(z+120)))
	if uint32(z+aq<<1+128) <= uint32(ao) {
		goto k
	}
p:
	A = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if A != 0 {
		d = A
		goto o
	}
	r = w
j:
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	B = *(*int32)(unsafe.Add(a, uint32(at+56)))
	if B == 0 {
		goto b
	}
	e = B
q:
	C = int32(*(*int8)(unsafe.Add(a, uint32(e+38))))
	if 2 < C {
		goto r
	}
	if C == 1 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+28)))
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	D = av & -2
	aw = *(*int32)(unsafe.Add(a, uint32(D+120)))
	if uint32(D+aw<<1+128) <= uint32(au) {
		goto l
	}
r:
	E = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if E != 0 {
		e = E
		goto q
	}
b:
	aR = Fn3752(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	g = aR
a:
	m.G0 = b + 32
	return g
m:
	U = 0
	V = 20279484
	W = b + 28
	X = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if X == 20190240 {
		goto s
	}
	if X != 20193232 {
		goto t
	}
s:
	aS = Fn1799(m, l1, V, W)
	a = m.M
	o = aS
f:
	if o < 0 {
		c = U
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Z != 0 {
		goto u
	}
	aa = 0
	aV = *(*int32)(unsafe.Add(a, _consts[60]))
	k = Fn3052(m, 16943844)
	a = m.M
	if k == aa {
		goto g
	}
	Fn4107(m, l0, aV, k)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto g
	}
	Fn2144(m, k)
	a = m.M
g:
	c = aa
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if j == 0 {
		g = c
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		g = c
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		g = c
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[61]))
	if ai == 0 {
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[62]))
	a8 = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, j, 1, a7)
	a = m.M
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+24)))
	m.T0[ba].(func(*base.Module, int32))(m, j)
	a = m.M
	g = c
	goto a
e:
	if q != 0 {
		goto m
	}
	r = 20537580
	goto j
k:
	ar = *(*int32)(unsafe.Add(a, uint32(d+12)))
	as = *(*int32)(unsafe.Add(a, uint32(d+20)))
	q = base.B2i32(ar == as)
	goto e
l:
	ax = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ay = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if ax != ay {
		goto b
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	if l2 == F {
		goto b
	}
	G = 20279520
	H = b + 28
	I = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if I == 20190240 {
		goto w
	}
	if I != 20193232 {
		goto x
	}
w:
	az = Fn1799(m, l2, G, H)
	a = m.M
	l = az
h:
	if !(-1 < l) {
		g = 0
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aC == 0 {
		goto b
	}
	K = -1
	aD = m.G0
	n = aD - 16
	m.G0 = n
	aE = Fn1653(m, l6, n+12)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aF == 0 {
		s = aE
		goto y
	}
	aG = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aG, 16791302)
	a = m.M
	s = -1
y:
	m.G0 = n + 16
	if s != -1 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if L == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if aH != 0 {
		h = K
		goto d
	}
n:
	f = Fn4397(m, l0, l4, l2, s)
	a = m.M
	if f == 0 {
		h = K
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = Fn577(m, aI, f)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		h = t
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		h = t
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[61]))
	if P == 0 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[62]))
	aK = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, f, 1, aJ)
	a = m.M
z:
	aL = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+24)))
	m.T0[aM].(func(*base.Module, int32))(m, f)
	a = m.M
	h = t
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, _consts[61]))
	if S == 0 {
		goto A
	}
	aN = *(*int32)(unsafe.Add(a, _consts[62]))
	aO = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, i, 1, aN)
	a = m.M
A:
	aP = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+24)))
	m.T0[aQ].(func(*base.Module, int32))(m, i)
	a = m.M
i:
	T = 0
	if h < T {
		g = T
		goto a
	}
	if h != 0 {
		goto m
	}
	goto b
x:
	J = Fn504(m, l2, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = J
	if J != 0 {
		l = 1
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, _consts[63]))
	aB = Fn4122(m, aA)
	a = m.M
	if aB == 0 {
		l = -1
		goto h
	}
	Fn4127(m)
	a = m.M
	l = 0
	goto h
t:
	Y = Fn504(m, l1, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W))) = Y
	if Y != 0 {
		o = 1
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, _consts[63]))
	aU = Fn4122(m, aT)
	a = m.M
	if aU == 0 {
		o = -1
		goto f
	}
	Fn4127(m)
	a = m.M
	o = 0
	goto f
u:
	if l3 != 0 {
		goto B
	}
	u = 20198636
C:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+3876)))
	if base.B2i32(Z == aX) == 0 {
		goto D
	}
	aY = m.G0
	p = aY - 16
	m.G0 = p
	aZ = Fn1653(m, l6, p+12)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if a0 == 0 {
		v = aZ
		goto E
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, a1, 16791302)
	a = m.M
	v = -1
E:
	m.G0 = p + 16
	if v != -1 {
		goto F
	}
	ad = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int32)(unsafe.Add(a, uint32(a2+88)))
	if ae == ad {
		af = ad
		goto G
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = a3
G:
	if af != 0 {
		c = U
		goto c
	}
F:
	a4 = Fn4403(m, l0, l4, l1, l2, u, l5, v)
	a = m.M
	c = a4
	goto c
B:
	u = l3
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a6 = Fn859(m, a5, b, 5, 0)
	a = m.M
	c = a6
	goto c
}
func Fn3916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aI, d, b, aJ, N, O, aK, v, P, Q, R, S, n, T, i, g int32
	var U, V, aL, aM, j, W, X, Y, Z, aa, ab, f, aN, aO, o, p int32
	var aP, aQ, ac, ad, w, k, ae, af, ag, ah, ai, x, aj, aR, ak, aS int32
	var e, al, am, y, an, z, aT, aU, aV, q, ao, aW, r, A, B, C int32
	var ap, aq, aX, D, E, aY, h, ar, as, at, au, aZ, l, av, aw, ax int32
	var s, F, G, H, a0, a1, a2, t, ay, a3, u, I, J, K, az, aA int32
	var a4, L, aB, aC, aD, aE, aF, aG, aH, c int32
	aI = m.G0
	d = aI - 16
	m.G0 = d
	if l1 != 20198636 {
		goto t
	}
	c = l1
a:
	m.G0 = d + 16
	return c
t:
	if l1 == 20214836 {
		c = l1
		goto a
	}
	b = Fn948(m, l1)
	a = m.M
	if b == 0 {
		c = 0
		goto a
	}
	aJ = Fn1839(m, l0, b, b, d+12, 1)
	a = m.M
	if aJ == 0 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = aK
	goto a
u:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Q
	if Q != 0 {
		goto i
	}
	Fn2144(m, v)
	a = m.M
i:
	if l2 == 0 {
		c = b
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if R != 20216096 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if S < 1 {
		c = b
		goto a
	}
	n = l1 + 16
	T = S
w:
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	g = Fn3916(m, l0, i, 1)
	a = m.M
	if g != 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U <= 1073741823 {
		goto y
	}
	c = 0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	y = d + 8
	an = 4
	z = *(*int32)(unsafe.Add(a, uint32(l1+an)))
	if z == 20213584 {
		goto b
	}
	if z == 20214160 {
		goto b
	}
	aT = Fn2627(m, z, 20213584)
	a = m.M
	if aT != 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aV = Fn2627(m, aU, 20214160)
	a = m.M
	if aV != 0 {
		goto b
	}
	Fn4147(m, 16960608, 3131)
	a = m.M
	D = -1
j:
	if D == 0 {
		goto k
	}
	E = e + 16
A:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = Fn3916(m, l0, aY, 1)
	a = m.M
	if h != 0 {
		goto B
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto l
	}
	Fn2144(m, e)
	a = m.M
l:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		goto c
	}
C:
	Fn2144(m, b)
	a = m.M
	c = 0
	goto a
m:
	Fn2144(m, b)
	a = m.M
	c = 0
	goto a
v:
	if R != 20214160 {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if f == 0 {
		c = b
		goto a
	}
	if f != 0 {
		goto D
	}
	e = 20309452
e:
	if e != 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if al <= 1073741823 {
		goto E
	}
	c = 0
	goto a
x:
	aL = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aL != 20216096 {
		j = g
		goto F
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+20)))
	j = aM
F:
	if j == i {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto f
	}
	Fn2144(m, i)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto n
	}
	Fn2144(m, g)
	a = m.M
n:
	ab = T + -1
	if ab != 0 {
		n = n + 4
		T = ab
		goto w
	}
	c = b
	goto a
y:
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V == 0 {
		goto m
	}
	c = 0
	goto a
D:
	if !(-1 < f) {
		Fn4147(m, 16960884, 40)
		a = m.M
		e = 0
		goto e
	}
	if 20 < uint32(f) {
		goto H
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	o = aO + f<<3
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41])))
	if p == aN {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41]))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[42]))) = aQ + -1
	Fn2197(m, p)
	a = m.M
	w = p
I:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = -1
	k = w
J:
	ae = f << 2
	if ae == 0 {
		goto K
	}
	base.MemoryFill(m, k+16, int32(0), ae)
K:
	af = *(*int32)(unsafe.Add(a, _consts[6]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+3836)))
	ah = ag + 4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	x = k + -8
	*(*int32)(unsafe.Add(a, uint32(ai))) = x
	aj = k + -4
	aR = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai | aR&3
	ak = af + 3824
	aS = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aS + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah))) = x
	e = k
	goto e
p:
	e = 0
	goto e
L:
	ad = Fn4137(m)
	a = m.M
	if ad != 0 {
		k = ad
		goto J
	}
	goto p
o:
	ac = Fn4222(m, 20216096, f)
	a = m.M
	if ac != 0 {
		w = ac
		goto I
	}
	goto p
H:
	if 536870907 < uint32(f) {
		goto L
	}
	goto o
E:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am == 0 {
		goto m
	}
	c = 0
	goto a
M:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aH
	if aH != 0 {
		goto q
	}
	Fn2144(m, l1)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aB
	c = b
	goto a
c:
	c = 0
	goto a
k:
	aB = Fn2461(m, e)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto r
	}
	Fn2144(m, e)
	a = m.M
r:
	if aB != 0 {
		goto M
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	if aF == 0 {
		goto C
	}
	goto c
b:
	q = *(*int32)(unsafe.Add(a, uint32(y)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ao < q {
		ap = q
		goto N
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	r = aW + q<<3
	A = q
O:
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if B == 0 {
		goto P
	}
	if B != 20214372 {
		goto Q
	}
P:
	C = A + 1
	if C <= ao {
		r = r + 8
		A = C
		goto O
	}
	ap = C
N:
	*(*int32)(unsafe.Add(a, uint32(y))) = ap + 1
	D = 0
	goto j
Q:
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = A + aq
	*(*int32)(unsafe.Add(a, uint32(d+an))) = B
	aX = *(*int32)(unsafe.Add(a, uint32(r+4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	D = aq
	goto j
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aZ == 20216096 {
		goto R
	}
	s = h
g:
	*(*int32)(unsafe.Add(a, uint32(E))) = s
	F = 4
	G = d + 8
	H = *(*int32)(unsafe.Add(a, uint32(l1+F)))
	if H == 20213584 {
		goto d
	}
	if H == 20214160 {
		goto d
	}
	a0 = Fn2627(m, H, 20213584)
	a = m.M
	if a0 != 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a2 = Fn2627(m, a1, 20214160)
	a = m.M
	if a2 != 0 {
		goto d
	}
	Fn4147(m, 16960608, 3131)
	a = m.M
	L = -1
s:
	if L != 0 {
		E = E + F
		goto A
	}
	goto k
R:
	l = *(*int32)(unsafe.Add(a, uint32(h+20)))
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = av + 1
S:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		s = l
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		s = l
		goto g
	}
	Fn2144(m, h)
	a = m.M
	s = l
	goto g
d:
	t = *(*int32)(unsafe.Add(a, uint32(G)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ay < t {
		az = t
		goto T
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	u = a3 + t<<3
	I = t
U:
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if J == 0 {
		goto V
	}
	if J != 20214372 {
		goto W
	}
V:
	K = I + 1
	if K <= ay {
		u = u + 8
		I = K
		goto U
	}
	az = K
T:
	*(*int32)(unsafe.Add(a, uint32(G))) = az + 1
	L = 0
	goto s
W:
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(G))) = I + aA
	*(*int32)(unsafe.Add(a, uint32(d+F))) = J
	a4 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	L = aA
	goto s
}
func Fn4383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, c, f, l, F, g, G, H, I, J, K, L, n, o, N, b int32
	var O, P, d, p, q, r, s, t, Q, u, R, S, v, w, x, y int32
	var T, j, U, V, k, z, h, A, B, e, C, D, i int32
	_, _ = H, Q
	E = m.G0
	c = E - 16
	m.G0 = c
	f = Fn3726(m, l3, l2, l2)
	a = m.M
	if f != 0 {
		goto i
	}
	l = Fn4110(m, l0)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = *(*int32)(unsafe.Add(a, uint32(F+3848)))
	if g == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if G != 20190240 {
		goto k
	}
	H = Fn1822(m, g, l1, 0)
	a = m.M
	Fn4131(m, l)
	a = m.M
l:
	i = 0
b:
	m.G0 = c + 16
	return i
i:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		goto f
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto f
	}
	Fn2144(m, f)
	a = m.M
f:
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = *(*int32)(unsafe.Add(a, uint32(N+3848)))
	if b != 0 {
		goto m
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[64]))
	d = Fn3052(m, 16844668)
	a = m.M
	if d == O {
		goto a
	}
	Fn4107(m, l0, P, d)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
a:
	y = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if y == 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if T != 0 {
		i = 0
		goto b
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	j = 0
	U = *(*int32)(unsafe.Add(a, _consts[60]))
	V = m.G0
	k = V - 16
	m.G0 = k
	z = l0 + 88
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	if h == j {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	e = Fn3064(m, 16844694, c)
	a = m.M
	if e == 0 {
		goto d
	}
	Fn4107(m, l0, U, e)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
d:
	m.G0 = k + 16
	i = j
	goto b
j:
	Fn4734(m, 16798323, 16782772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	I = Fn512(m, g, l1)
	a = m.M
	if -1 < I {
		goto g
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[63]))
	L = Fn4121(m, l0, K)
	a = m.M
	if L == J {
		goto g
	}
	Fn4109(m, l0)
	a = m.M
g:
	Fn4131(m, l)
	a = m.M
	goto l
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
o:
	s = c + 12
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if t == 20190240 {
		goto p
	}
	if t != 20193232 {
		goto q
	}
p:
	Q = Fn1799(m, b, l1, s)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto h
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x != 0 {
		i = x
		goto b
	}
	goto a
q:
	u = Fn504(m, b, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = u
	if u != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, _consts[63]))
	S = Fn4122(m, R)
	a = m.M
	if S == 0 {
		goto e
	}
	Fn4127(m)
	a = m.M
	goto e
}
func Fn4423(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a8, g, ab, a9, s, ba, ac, ad, bb, bc, bd, be, bf, C, bg, f int32
	var bh, bi, D, ae, bj, E, af, bk, F, ag, bl, t, ah, u, G, d int32
	var ai, H, bm, k, bn, I, bo, bp, bq, J, aj, br, p, ak, al, K int32
	var bs, v, am, an, e, ao, ap, aq, bt, bu, q, ar, as, at, au, L int32
	var bv, bw, bx, by, N, av, aw, ax, ay, o, az, bz, O, bA, i, aA int32
	var w, bB, bC, bD, l, bE, bF, aB, bG, bH, j, P, Q, bI, x, aC int32
	var bJ, bK, aD, bL, bM, aE, bN, bO, bP, bQ, r, aF, bR, aG, y, aH int32
	var aI, bS, bT, aJ, aK, c, aL, R, bU, S, bV, aM, aN, z, A, bW int32
	var bX, aO, n, aP, aQ, aR, aS, T, aT, bY, aU, bZ, U, h, b0, aV int32
	var b1, b2, aW, b3, aX, V, b4, b5, W, aY, b6, b7, aZ, a0, b8, a1 int32
	var a2, b9, ca, a3, B, a4, a5, X, cb, cc, cd, ce, Y, a6, a7, b int32
	var Z, aa int64
	_, _, _, _, _, _ = be, bD, bF, bH, bP, ce
	a8 = m.G0
	g = a8 - 32
	m.G0 = g
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	s = Fn3114(m, a9, 0)
	a = m.M
	ba = 0
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3864)))
	if ad < ba {
		goto o
	}
	if ad != 0 {
		goto A
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[65])))
	if base.B2i32(bb&256 != 0) == 0 {
		goto o
	}
A:
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[60]))
	be = Fn4103(m, bd, 16810184, g)
	a = m.M
	b = bc
a:
	m.G0 = g + 32
	return b
o:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	C = *(*int32)(unsafe.Add(a, uint32(bf+3848)))
	if C == 0 {
		goto B
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	if bg != -1 {
		goto C
	}
	f = 0
	bh = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if bh != 1 {
		goto D
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	D = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if bi != D {
		b = f
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	bj = Fn3169(m, D, 16803722)
	a = m.M
	if bj != 0 {
		goto E
	}
	E = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[66])))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if af < 1073741824 {
		u = E
		G = af
		goto h
	}
	d = E
i:
	ai = 8
	H = *(*int32)(unsafe.Add(a, uint32(l2+ai)))
	bm = m.G0
	k = bm - 16
	m.G0 = k
	bn = *(*int32)(unsafe.Add(a, uint32(l0+ai)))
	I = *(*int32)(unsafe.Add(a, uint32(bn+3848)))
	if I != 0 {
		goto F
	}
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4115(m, l0, bp, 16844668)
	a = m.M
	e = bo
d:
	m.G0 = k + 16
	if e != 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		b = f
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		b = f
		goto a
	}
	Fn2144(m, d)
	a = m.M
	b = f
	goto a
j:
	cd = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	ce = Fn512(m, C, cd)
	a = m.M
	Y = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		b = Y
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		b = Y
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = Y
	goto a
B:
	cb = *(*int32)(unsafe.Add(a, _consts[67]))
	cc = Fn12625(m, cb)
	a = m.M
	Fn4723(m, cc, 1, 16798323, 16782772, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aL = 8
	R = *(*int32)(unsafe.Add(a, uint32(l1+aL)))
	bU = *(*int32)(unsafe.Add(a, uint32(l0+aL)))
	S = bU + 3852
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if bV != 0 {
		goto q
	}
	aM = 0
	aN = 0
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[68])))
	if A == aN {
		goto H
	}
	bW = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[68]))) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[69]))) = bX + -1
	Fn2197(m, A)
	a = m.M
	n = A
I:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = 0
	aP = *(*int32)(unsafe.Add(a, _consts[6]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+3836)))
	aR = aQ + 4
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	T = n + -8
	*(*int32)(unsafe.Add(a, uint32(aS))) = T
	aT = n + -4
	bY = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS | bY&3
	*(*int32)(unsafe.Add(a, uint32(n+16))) = aM
	*(*int32)(unsafe.Add(a, uint32(n+8))) = aM
	aU = aP + 3824
	bZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aR))) = T
	U = n
J:
	*(*int32)(unsafe.Add(a, uint32(S))) = U
	if U == 0 {
		goto j
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(S)))
	b0 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if R < b0 {
		goto K
	}
	aV = 20198636
	b1 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+84)))
	if b2&33554432 == 0 {
		goto L
	}
	aW = *(*int32)(unsafe.Add(a, _consts[70]))
	if 1073741823 < aW {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = aW + 1
M:
	b3 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aX = h + 8
	V = *(*int32)(unsafe.Add(a, uint32(aX)))
	if b3 <= V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = V + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(b4+V<<2))) = aV
	W = 0
r:
	if 0 <= W {
		goto q
	}
	goto j
C:
	o = 0
	az = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if az == o {
		b = o
		goto a
	}
	bz = Fn4453(m, az, l2, g+8)
	a = m.M
	if -1 < bz {
		goto O
	}
	O = g + 8
	bA = m.G0
	i = bA - 48
	m.G0 = i
	aA = *(*int32)(unsafe.Add(a, uint32(g+20)))
	w = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(aA)))
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(O))) = Z
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = Z
	switch bB {
	case 0:
		goto P
	case 1:
		l = 16878748
		goto b
	case 2:
		goto Q
	case 3:
		goto R
	case 4:
		goto S
	case 5:
		goto T
	case 6:
		goto U
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	bC = *(*int32)(unsafe.Add(a, _consts[59]))
	bD = Fn4103(m, bC, 16879828, i)
	a = m.M
k:
	m.G0 = i + 48
	b = o
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
	d = u
	goto i
D:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(bl+16)))
	if t == 0 {
		b = f
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		d = t
		goto i
	}
	u = t
	G = ah
	goto h
E:
	bk = Fn3169(m, D, 16835801)
	a = m.M
	if bk != 0 {
		b = f
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[71])))
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if ag < 1073741824 {
		u = F
		G = ag
		goto h
	}
	d = F
	goto i
G:
	aq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aq == 20198044 {
		goto s
	}
	bt = Fn2627(m, aq, 20198044)
	a = m.M
	if bt != 0 {
		goto s
	}
	Fn4147(m, 16960855, 833)
	a = m.M
	q = 0
V:
	if q != 0 {
		goto W
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto t
	}
	Fn2144(m, d)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		b = f
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		b = f
		goto a
	}
	Fn2144(m, e)
	a = m.M
	b = f
	goto a
F:
	bq = Fn508(m, I, H, k+12)
	a = m.M
	if bq < 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if J == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if aj == 20198044 {
		e = J
		goto d
	}
	br = Fn2627(m, aj, 20198044)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if br != 0 {
		e = p
		goto d
	}
	if p == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto f
	}
	Fn2144(m, p)
	a = m.M
f:
	K = Fn2091(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = K
	if K == 0 {
		goto e
	}
	bs = Fn510(m, I, H, K)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bs == 0 {
		e = v
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		goto e
	}
	Fn2144(m, v)
	a = m.M
e:
	e = 0
	goto d
W:
	if q == 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if d == 0 {
		goto X
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L+84)))
	if bv&536870912 != 0 {
		goto Y
	}
X:
	if L == 20193232 {
		goto Z
	}
	bw = Fn2627(m, L, 20193232)
	a = m.M
	if bw == 0 {
		goto u
	}
Z:
	bx = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, bx, 16792923)
	a = m.M
	N = -1
v:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto w
	}
	Fn2144(m, d)
	a = m.M
w:
	if -1 < N {
		c = e
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		b = f
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		b = f
		goto a
	}
	Fn2144(m, e)
	a = m.M
	b = f
	goto a
s:
	bu = *(*int32)(unsafe.Add(a, uint32(e+8)))
	q = bu
	goto V
Y:
	by = Fn1825(m, q, d, 1, 0)
	a = m.M
	N = by
	goto v
u:
	Fn4147(m, 16960634, 4369)
	a = m.M
	N = -1
	goto v
O:
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = g + 8
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(P))) = aa
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q == 0 {
		goto c
	}
	bI = m.G0
	x = bI - 16
	m.G0 = x
	aC = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aC == 20198044 {
		goto x
	}
	bJ = Fn2627(m, aC, 20198044)
	a = m.M
	if bJ != 0 {
		goto x
	}
	bK = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, bK, 16923486)
	a = m.M
	r = -1
g:
	m.G0 = x + 16
	if -1 < r {
		goto c
	}
	aF = 0
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = bR + 88
	y = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF
	if y == aF {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto c
	}
	Fn2144(m, y)
	a = m.M
c:
	bS = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	bT = Fn510(m, C, bS, j)
	a = m.M
	if bT != -1 {
		c = j
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		b = o
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		b = o
		goto a
	}
	Fn2144(m, j)
	a = m.M
	b = o
	goto a
aa:
	Fn4105(m, w)
	a = m.M
	goto k
y:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	bG = *(*int32)(unsafe.Add(a, _consts[59]))
	bH = Fn4103(m, bG, aB, i+16)
	a = m.M
	goto k
P:
	if w != 0 {
		goto aa
	}
	aB = 0
	goto y
b:
	if w == 0 {
		aB = l
		goto y
	}
	Fn4105(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = s
	bE = *(*int32)(unsafe.Add(a, _consts[59]))
	bF = Fn4135(m, bE, l, i+32)
	a = m.M
	goto k
Q:
	l = 16878867
	goto b
U:
	l = 16923138
	goto b
T:
	l = 16923082
	goto b
S:
	l = 16906611
	goto b
R:
	l = 16801287
	goto b
x:
	if Q != 0 {
		goto ab
	}
	aD = -1
	bL = Fn4117(m)
	a = m.M
	if bL != 0 {
		r = aD
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn4116(m, bM, 16986391)
	a = m.M
	r = aD
	goto g
ab:
	aE = Fn2105(m, j)
	a = m.M
	if aE == 0 {
		bN = *(*int32)(unsafe.Add(a, _consts[59]))
		bO = Fn2106(m, j)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(x))) = bO
		bP = Fn4103(m, bN, 16964383, x)
		a = m.M
		r = -1
		goto g
	}
	bQ = Fn1870(m, aE, 16966649, Q)
	a = m.M
	r = bQ
	goto g
ac:
	U = aN
	goto J
H:
	aO = Fn4220(m, 20187664)
	a = m.M
	if aO == 0 {
		goto ac
	}
	n = aO
	goto I
K:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 1
ad:
	b6 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+87))))
	if b7&2 != 0 {
		goto ae
	}
	if c == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto l
	}
	Fn2144(m, c)
	a = m.M
l:
	Fn4147(m, 16960581, 480)
	a = m.M
	X = -1
z:
	if X <= -1 {
		goto j
	}
	b = c
	goto a
L:
	Fn4147(m, 16960581, 569)
	a = m.M
	W = -1
	goto r
N:
	b5 = Fn1566(m, h, aV)
	a = m.M
	W = b5
	goto r
ae:
	b8 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if uint32(R) < uint32(b8) {
		goto af
	}
	if c == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto m
	}
	Fn2144(m, c)
	a = m.M
m:
	b9 = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4116(m, b9, 16929323)
	a = m.M
	X = -1
	goto z
af:
	ca = *(*int32)(unsafe.Add(a, uint32(h+12)))
	a3 = ca + R<<2
	B = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = c
	if B == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto n
	}
	Fn2144(m, B)
	a = m.M
n:
	X = 0
	goto z
}
func Fn5003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, bG, b, bH, bI, bJ, A, I, bK, bL, aj, bM, ak, bN, al, v int32
	var bO, o, J, bP, bQ, bR, bS, am, an, p, bT, ao, bU, ap, K, aq int32
	var ar, bV, h, B, w, as, L, bW, i, N, bX, bY, bZ, at, au, q int32
	var b0, av, aw, b1, ax, b2, ay, az, b3, aA, aB, aC, b4, x, aD, aE int32
	var aF, C, D, O, aG, b5, b6, b7, b8, b9, E, aH, ca, cb, P, aI int32
	var aJ, aK, cc, aL, cd, aM, aN, j, Q, R, ce, cf, cg, aO, aP, ch int32
	var S, aQ, aR, e, d, f, T, r, ci, k, U, cj, ck, cl, aS, aT int32
	var F, s, cm, aU, aV, cn, aW, co, aX, aY, cp, aZ, a0, a1, cq, cr int32
	var g, cs, G, a2, ct, cu, a3, cv, a4, cw, a5, l, V, W, cx, cy int32
	var cz, a6, a7, cA, X, a8, a9, Y, ba, bb, bc, cB, bd, cC, be, y int32
	var cD, t, Z, cE, cF, cG, cH, bf, bg, u, cI, bh, cJ, bi, aa, bj int32
	var bk, cK, n, ab, bl, bm, ac, ad, cL, cM, cN, bn, bo, cO, ae, af int32
	var bp, bq, ag, ah, br, cP, bs, cQ, bt, bu, bv, ai, bw, bx, by, bz int32
	var bA, bB, H, bC, bD, bE, bF, c int32
	_, _, _, _, _ = bU, b3, cp, cq, cJ
	z = 0
	bG = m.G0
	b = bG - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = z
D:
	bH = Fn1785(m, l0, b, b+12, b+8, 0)
	a = m.M
	if bH == 0 {
		goto E
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bJ = m.G0
	A = bJ - 16
	m.G0 = A
	I = Fn1653(m, bI, A+12)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bK == 0 {
		goto F
	}
	bL = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bL, 16900847)
	a = m.M
F:
	m.G0 = A + 16
	if I != -1 {
		goto m
	}
	aj = 0
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = *(*int32)(unsafe.Add(a, uint32(bM+88)))
	if ak == aj {
		al = aj
		goto G
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	al = bN
G:
	if al == 0 {
		goto m
	}
	c = 0
a:
	m.G0 = b + 16
	return c
E:
	e = 0
	d = Fn1648(m, 16384)
	a = m.M
	if d == e {
		c = e
		goto a
	}
	f = Fn571(m, l3)
	a = m.M
	if f == 0 {
		goto H
	}
	T = Fn572(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	if T == 0 {
		goto I
	}
	r = T
J:
	ci = m.G0
	k = ci - 16
	m.G0 = k
	U = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if U == 20193232 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(U+84)))
	if cj&536870912 != 0 {
		goto i
	}
	ck = Fn2627(m, U, 20193232)
	a = m.M
	if ck != 0 {
		goto i
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	g = 0
d:
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if g == 0 {
		goto K
	}
	if l5 == 0 {
		goto L
	}
	cs = m.G0
	G = cs - 16
	m.G0 = G
	a2 = Fn1653(m, g, G+12)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if ct == 0 {
		goto M
	}
	cu = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, cu, 16900847)
	a = m.M
M:
	m.G0 = G + 16
	if a2 != -1 {
		goto N
	}
	a3 = 0
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = *(*int32)(unsafe.Add(a, uint32(cv+88)))
	if a4 == a3 {
		a5 = a3
		goto O
	}
	cw = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	a5 = cw
O:
	if a5 != 0 {
		goto b
	}
N:
	l = Fn1648(m, a2|64)
	a = m.M
	if l == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if cx&32 != 0 {
		goto P
	}
	if W == 20193232 {
		goto Q
	}
	cy = Fn2627(m, W, 20193232)
	a = m.M
	if cy == 0 {
		goto R
	}
Q:
	cz = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, cz, 16792923)
	a = m.M
	X = -1
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto o
	}
	Fn2144(m, l)
	a = m.M
o:
	if X < 0 {
		goto b
	}
L:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ba {
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bb
	if bb != 0 {
		goto c
	}
	ag = Y
p:
	Fn2144(m, ag)
	a = m.M
c:
	ah = Fn572(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	if ah != 0 {
		r = ah
		goto J
	}
I:
	br = 0
	cP = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*int32)(unsafe.Add(a, uint32(cP+88)))
	if bs == br {
		bt = br
		goto S
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	bt = cQ
S:
	if bt != 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto q
	}
	Fn2144(m, f)
	a = m.M
q:
	ai = 1
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		c = ai
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		c = ai
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = ai
	goto a
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bO = m.G0
	o = bO - 16
	m.G0 = o
	J = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	if J == 20213584 {
		goto g
	}
	if J == 20214160 {
		goto g
	}
	bP = Fn2627(m, J, 20213584)
	a = m.M
	if bP != 0 {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bR = Fn2627(m, bQ, 20214160)
	a = m.M
	if bR != 0 {
		goto g
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	h = -1
e:
	m.G0 = o + 16
	if h < 0 {
		c = 0
		goto a
	}
	B = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = 4
	L = b + as
	bW = m.G0
	i = bW - 16
	m.G0 = i
	N = *(*int32)(unsafe.Add(a, uint32(l1+as)))
	if N == 20193232 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(N+84)))
	if bX&536870912 != 0 {
		goto j
	}
	bY = Fn2627(m, N, 20193232)
	a = m.M
	if bY != 0 {
		goto j
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	O = -1
r:
	m.G0 = i + 16
	if O < 0 {
		c = B
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aG != 0 {
		goto T
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[63]))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, b8, b6, b7)
	a = m.M
	c = b5
	goto a
g:
	bS = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if bS != 20225472 {
		goto U
	}
	am = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if am != -1 {
		ar = am
		goto s
	}
U:
	an = Fn2165(m, v)
	a = m.M
	if an != -1 {
		ar = an
		goto s
	}
	p = Fn4125(m)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ao = *(*int32)(unsafe.Add(a, _consts[10]))
	if bT == ao {
		goto V
	}
	Fn4105(m, p)
	a = m.M
	h = -1
	goto e
s:
	bV = Fn2442(m, l4, v, ar, o+12)
	a = m.M
	h = bV
	goto e
V:
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p
	bU = Fn4103(m, ao, 17037031, o)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		h = -1
		goto e
	}
	K = -1
	aq = ap + K
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		h = K
		goto e
	}
	Fn2144(m, p)
	a = m.M
	h = K
	goto e
j:
	bZ = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if bZ != 20225472 {
		goto W
	}
	at = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if at != -1 {
		aC = at
		goto t
	}
W:
	au = Fn2165(m, w)
	a = m.M
	if au != -1 {
		aC = au
		goto t
	}
	q = Fn4125(m)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	av = *(*int32)(unsafe.Add(a, _consts[10]))
	if b0 == av {
		goto X
	}
	Fn4105(m, q)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	O = -1
	goto r
t:
	b4 = Fn1781(m, l1, w, aC, i+12)
	a = m.M
	if b4 != -3 {
		goto Y
	}
	C = 0
	D = -1
l:
	*(*int32)(unsafe.Add(a, uint32(L))) = C
	O = D
	goto r
X:
	aw = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aw != 20193232 {
		goto Z
	}
	ay = 17036955
	az = av
aa:
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	b3 = Fn4103(m, az, ay, i)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto k
	}
	Fn2144(m, q)
	a = m.M
	goto k
Z:
	b1 = Fn2627(m, aw, 20193232)
	a = m.M
	if b1 != 0 {
		goto ab
	}
	ax = 17036996
ac:
	b2 = *(*int32)(unsafe.Add(a, _consts[10]))
	ay = ax
	az = b2
	goto aa
ab:
	ax = 17036955
	goto ac
Y:
	x = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if x == 0 {
		aD = 0
		C = aD
		D = aD
		goto l
	}
	aE = 1
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		C = x
		D = aE
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aF + 1
	C = x
	D = aE
	goto l
T:
	b9 = m.G0
	E = b9 - 16
	m.G0 = E
	aH = Fn1653(m, aG, E+12)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if ca == 0 {
		goto ad
	}
	cb = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, cb, 16900847)
	a = m.M
ad:
	m.G0 = E + 16
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aJ
	if aJ != 0 {
		goto u
	}
	Fn2144(m, P)
	a = m.M
u:
	if aH != -1 {
		goto ae
	}
	aK = 0
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*int32)(unsafe.Add(a, uint32(cc+88)))
	if aL == aK {
		aM = aK
		goto af
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	aM = cd
af:
	if aM != 0 {
		c = B
		goto a
	}
ae:
	if h != 0 {
		goto ag
	}
	aN = I
ah:
	j = Fn1648(m, aH<<12|aN)
	a = m.M
	if j == 0 {
		c = B
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(R+87))))
	if ce&32 != 0 {
		goto ai
	}
	if R == 20193232 {
		goto aj
	}
	cf = Fn2627(m, R, 20193232)
	a = m.M
	if cf == 0 {
		goto ak
	}
aj:
	cg = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, cg, 16792923)
	a = m.M
	S = -1
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto w
	}
	Fn2144(m, j)
	a = m.M
w:
	if -1 < S {
		goto D
	}
	c = B
	goto a
ag:
	aN = I | 2048
	goto ah
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aO + 1
al:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aP + 1
am:
	ch = Fn1792(m, l0, Q, j)
	a = m.M
	S = ch
	goto v
ak:
	Fn4147(m, 16960634, 2799)
	a = m.M
	S = -1
	goto v
H:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		c = e
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		c = e
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = e
	goto a
b:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		goto x
	}
	Fn2144(m, d)
	a = m.M
x:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto y
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto y
	}
	Fn2144(m, f)
	a = m.M
y:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H == 0 {
		c = e
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		c = e
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		c = e
		goto a
	}
	Fn2144(m, H)
	a = m.M
	c = e
	goto a
i:
	cl = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cl != 20225472 {
		goto an
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if aS != -1 {
		a1 = aS
		goto z
	}
an:
	aT = Fn2165(m, r)
	a = m.M
	if aT != -1 {
		a1 = aT
		goto z
	}
	F = 0
	s = Fn4125(m)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aU = *(*int32)(unsafe.Add(a, _consts[10]))
	if cm == aU {
		goto ao
	}
	Fn4105(m, s)
	a = m.M
	g = F
	goto d
z:
	cq = Fn1781(m, l0, r, a1, k+12)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = cr
	goto d
ao:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aV != 20193232 {
		goto ap
	}
	aX = 17036955
	aY = aU
aq:
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	cp = Fn4103(m, aY, aX, k)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		g = F
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		g = F
		goto d
	}
	Fn2144(m, s)
	a = m.M
	g = F
	goto d
ap:
	cn = Fn2627(m, aV, 20193232)
	a = m.M
	if cn != 0 {
		goto ar
	}
	aW = 17036996
as:
	co = *(*int32)(unsafe.Add(a, _consts[10]))
	aX = aW
	aY = co
	goto aq
ar:
	aW = 17036955
	goto as
K:
	bc = 0
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = *(*int32)(unsafe.Add(a, uint32(cB+88)))
	if bd == bc {
		be = bc
		goto at
	}
	cC = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	be = cC
at:
	if be != 0 {
		goto b
	}
	if l2 == 0 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cD = m.G0
	t = cD - 16
	m.G0 = t
	Z = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if Z == 20213584 {
		goto h
	}
	if Z == 20214160 {
		goto h
	}
	cE = Fn2627(m, Z, 20213584)
	a = m.M
	if cE != 0 {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	cG = Fn2627(m, cF, 20214160)
	a = m.M
	if cG != 0 {
		goto h
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	n = -1
f:
	m.G0 = t + 16
	if n < 0 {
		goto b
	}
	if n != 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bl {
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bm
	if bm == 0 {
		ag = ab
		goto p
	}
	goto c
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a6 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a6 + 1
au:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a7 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a7 + 1
av:
	cA = Fn1792(m, l0, V, l)
	a = m.M
	X = cA
	goto n
R:
	Fn4147(m, 16960634, 2799)
	a = m.M
	X = -1
	goto n
A:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if cL&32 != 0 {
		goto aw
	}
	if ad == 20193232 {
		goto ax
	}
	cM = Fn2627(m, ad, 20193232)
	a = m.M
	if cM == 0 {
		goto ay
	}
ax:
	cN = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, cN, 16792923)
	a = m.M
	ae = -1
B:
	if ae < 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bp {
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bq
	if bq != 0 {
		goto c
	}
	ag = af
	goto p
h:
	cH = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if cH != 20225472 {
		goto az
	}
	bf = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if bf != -1 {
		bk = bf
		goto C
	}
az:
	bg = Fn2165(m, y)
	a = m.M
	if bg != -1 {
		bk = bg
		goto C
	}
	u = Fn4125(m)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(u+4)))
	bh = *(*int32)(unsafe.Add(a, _consts[10]))
	if cI == bh {
		goto aA
	}
	Fn4105(m, u)
	a = m.M
	n = -1
	goto f
C:
	cK = Fn2442(m, l2, y, bk, t+12)
	a = m.M
	n = cK
	goto f
aA:
	*(*int32)(unsafe.Add(a, uint32(t))) = y
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = u
	cJ = Fn4103(m, bh, 17037031, t)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bi {
		n = -1
		goto f
	}
	aa = -1
	bj = bi + aa
	*(*int32)(unsafe.Add(a, uint32(u))) = bj
	if bj != 0 {
		n = aa
		goto f
	}
	Fn2144(m, u)
	a = m.M
	n = aa
	goto f
aw:
	bn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bn {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bn + 1
aB:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bo + 1
aC:
	cO = Fn1792(m, l0, ac, d)
	a = m.M
	ae = cO
	goto B
ay:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ae = -1
	goto B
}
func Fn5146(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, l, W, X, Y, n, o, x, Z, aa, ab, y, c, z, ac, ad int32
	var ae, A, af, B, ag, C, ah, j, b, f, p, d, ai, aj, ak, al int32
	var D, E, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, F, ay int32
	var az, aA, aB, aC, k, h, g, q, e, aD, aE, r, aF, i, aG, G int32
	var H, aH, aI, aJ, I, J, K, aK, aL, s, L, t, u, N, O, P int32
	var aM, v, Q, R, S, aN, aO, aP, aQ, aR, aS, T, aT, aU, aV, w int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, U, ba int32
	var bb, bc int32
	V = m.G0
	l = V - 16
	m.G0 = l
	if l2 == 0 {
		goto j
	}
r:
	W = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = W
	X = Fn12336(m, l0, 17056669, 32)
	a = m.M
	if -1 < X {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, _consts[72]))
	if Y == 27 {
		goto r
	}
j:
	if uint32(l1) < 256 {
		goto a
	}
	if l1 == -842150451 {
		goto a
	}
	if l1 == -572662307 {
		goto a
	}
	if l1 == -33686019 {
		goto a
	}
	if 4294967039 < uint32(l1) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if uint32(n) < 256 {
		goto a
	}
	if n == -842150451 {
		goto a
	}
	if n == -572662307 {
		goto a
	}
	if n == -33686019 {
		goto a
	}
	if 4294967039 < uint32(n) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if -2 < o {
		goto s
	}
	if o == -842150451 {
		goto a
	}
	if o == -572662307 {
		goto a
	}
	if o == -33686019 {
		goto a
	}
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	if y == 0 {
		goto k
	}
	c = y
	z = 0
u:
	if uint32(c) < 256 {
		goto g
	}
	if c == -842150451 {
		goto g
	}
	if c == -572662307 {
		goto g
	}
	if c == -33686019 {
		goto g
	}
	if uint32(c) < 4294967040 {
		goto v
	}
g:
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = ac
	ad = Fn12336(m, l0, 17056370, 16)
	a = m.M
	if -1 < ad {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, _consts[72]))
	if ae == 27 {
		goto g
	}
f:
	m.G0 = l + 16
	return
a:
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = Z
	aa = Fn12336(m, l0, 17056306, 23)
	a = m.M
	if -1 < aa {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, _consts[72]))
	if ab == 27 {
		goto a
	}
w:
	goto f
s:
	x = 1
	if uint32(x) < uint32(o+x) {
		goto t
	}
	goto a
k:
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = ba
	bb = Fn12336(m, l0, 17056330, 20)
	a = m.M
	if -1 < bb {
		goto x
	}
	bc = *(*int32)(unsafe.Add(a, _consts[72]))
	if bc == 27 {
		goto k
	}
x:
	goto f
v:
	A = *(*int32)(unsafe.Add(a, uint32(c+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+38))))
	if af == 3 {
		goto l
	}
	B = c + 12
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	if ag == 0 {
		goto b
	}
	C = c + 16
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if ah == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(j) < 256 {
		goto b
	}
	if j == -842150451 {
		goto b
	}
	if j == -572662307 {
		goto b
	}
	if j == -33686019 {
		goto b
	}
	if 4294967039 < uint32(j) {
		goto b
	}
	b = j & -2
	f = 1
	if uint32(b) < 256 {
		d = f
		goto d
	}
	if b == -842150451 {
		d = f
		goto d
	}
	if b == -572662307 {
		d = f
		goto d
	}
	if b == -33686019 {
		d = f
		goto d
	}
	if 4294967039 < uint32(b) {
		d = f
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(p) < 256 {
		d = f
		goto d
	}
	if p == -842150451 {
		d = f
		goto d
	}
	if p == -572662307 {
		d = f
		goto d
	}
	if p == -33686019 {
		d = f
		goto d
	}
	d = base.B2i32(4294967039 < uint32(p))
d:
	if d != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ai != 20157512 {
		goto b
	}
y:
	aj = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = aj
	ak = Fn12336(m, l0, 17052395, 7)
	a = m.M
	if -1 < ak {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, _consts[72]))
	if al == 27 {
		goto y
	}
z:
	D = b + 80
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(E+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if an&16 == 0 {
		goto h
	}
A:
	ao = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = ao
	ap = Fn12336(m, l0, 17051823, 1)
	a = m.M
	if -1 < ap {
		goto B
	}
	aq = *(*int32)(unsafe.Add(a, _consts[72]))
	if aq == 27 {
		goto A
	}
B:
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	Fn5144(m, l0, ar)
	a = m.M
C:
	as = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = as
	at = Fn12336(m, l0, 17051823, 1)
	a = m.M
	if -1 < at {
		goto D
	}
	au = *(*int32)(unsafe.Add(a, _consts[72]))
	if au == 27 {
		goto C
	}
D:
	F = 0
m:
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = ay
	az = Fn12336(m, l0, 17052377, 7)
	a = m.M
	if -1 < az {
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, _consts[72]))
	if aA == 27 {
		goto m
	}
E:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if aC == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(k) < 256 {
		goto c
	}
	if k == -842150451 {
		goto c
	}
	if k == -572662307 {
		goto c
	}
	if k == -33686019 {
		goto c
	}
	if 4294967039 < uint32(k) {
		goto c
	}
	h = k & -2
	g = 1
	if uint32(h) < 256 {
		e = g
		goto e
	}
	if h == -842150451 {
		e = g
		goto e
	}
	if h == -572662307 {
		e = g
		goto e
	}
	if h == -33686019 {
		e = g
		goto e
	}
	if 4294967039 < uint32(h) {
		e = g
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(q) < 256 {
		e = g
		goto e
	}
	if q == -842150451 {
		e = g
		goto e
	}
	if q == -572662307 {
		e = g
		goto e
	}
	if q == -33686019 {
		e = g
		goto e
	}
	e = base.B2i32(4294967039 < uint32(q))
e:
	if e != 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aD != 20157512 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+28)))
	r = aE - h + -128
	if r < 0 {
		goto c
	}
	aF = m.G0
	i = aF - 32
	m.G0 = i
	if -1 < r {
		goto F
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+44)))
	s = aG
i:
	m.G0 = i + 32
	if s < 0 {
		goto c
	}
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(L)
	t = s
	u = L
G:
	N = 9
	O = 10
	P = base.I32_div_u_s(t, O)
	aM = t - P*O | 48
	*(*uint8)(unsafe.Add(a, uint32(l+5+u+N))) = uint8(aM)
	v = u + -1
	if uint32(N) < uint32(t) {
		t = P
		u = v
		goto G
	}
	Q = 0 - v
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto H
	}
	S = R
n:
	aN = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = aN
	aO = Fn12336(m, l0, l+5+v+10, S)
	a = m.M
	if -1 < aO {
		goto I
	}
	aP = *(*int32)(unsafe.Add(a, _consts[72]))
	if aP == 27 {
		goto n
	}
I:
	T = F
o:
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = aT
	aU = Fn12336(m, l0, 17052275, 4)
	a = m.M
	if -1 < aU {
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, _consts[72]))
	if aV == 27 {
		goto o
	}
J:
	w = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if w == 0 {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(w+4)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+87))))
	if aX&16 != 0 {
		goto K
	}
p:
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = aY
	aZ = Fn12336(m, l0, 16995433, 3)
	a = m.M
	if -1 < aZ {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[72]))
	if a0 == 27 {
		goto p
	}
q:
	a1 = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = a1
	a2 = Fn12336(m, l0, 17063705, 1)
	a = m.M
	if -1 < a2 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[72]))
	if a3 == 27 {
		goto q
	}
b:
	a7 = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = a7
	a8 = Fn12336(m, l0, 17056351, 18)
	a = m.M
	if -1 < a8 {
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[72]))
	if a9 == 27 {
		goto b
	}
L:
	goto f
l:
	if A == 0 {
		goto f
	}
	U = z + 1
	if U != 100 {
		c = A
		z = U
		goto u
	}
	goto f
h:
	av = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = av
	aw = Fn12336(m, l0, 16995433, 3)
	a = m.M
	if -1 < aw {
		goto M
	}
	ax = *(*int32)(unsafe.Add(a, _consts[72]))
	if ax == 27 {
		goto h
	}
M:
	F = 1
	goto m
c:
	aQ = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = aQ
	aR = Fn12336(m, l0, 16995433, 3)
	a = m.M
	if -1 < aR {
		goto N
	}
	aS = *(*int32)(unsafe.Add(a, _consts[72]))
	if aS == 27 {
		goto c
	}
N:
	T = 1
	goto o
F:
	G = *(*int32)(unsafe.Add(a, uint32(b+112)))
	if G == 0 {
		goto O
	}
	H = *(*int32)(unsafe.Add(a, uint32(G+68)))
	if H != 0 {
		aH = Fn4506(m, b, H, int32(uint32(r)>>1))
		a = m.M
		s = aH
		goto i
	}
O:
	aI = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aI<<1 <= r {
		s = -1
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	aJ = *(*int32)(unsafe.Add(a, uint32(b+44)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aJ
	I = *(*int32)(unsafe.Add(a, uint32(b+92)))
	J = I + 16
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = J
	K = 8
	aK = *(*int32)(unsafe.Add(a, uint32(I+K)))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = J + aK
	aL = Fn927(m, r, i+K)
	a = m.M
	s = aL
	goto i
H:
	S = Q
	goto n
K:
	Fn5144(m, l0, w)
	a = m.M
P:
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = a4
	a5 = Fn12336(m, l0, 17063705, 1)
	a = m.M
	if -1 < a5 {
		goto Q
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[72]))
	if a6 == 27 {
		goto P
	}
Q:
	if T == 0 {
		goto l
	}
	goto b
	goto b
}
func Fn5297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, ay, b, az, Q, R, k, S, e, n, D, T, E, U, aA, r int32
	var aB, aC, aD, s, V, aE, W, aF, X, Y, l, F, Z, aG, t, aH int32
	var aI, aJ, u, aa, aK, ab, aL, ac, ad, G, o, ae, aM, v, aN, aO int32
	var aP, w, af, aQ, ag, aR, ah, ai, H, x, aj, aS, y, aT, aU, aV int32
	var z, ak, aW, al, aX, am, an, ao, I, J, ap, aY, A, aZ, a0, a1 int32
	var B, aq, a2, ar, a3, as, at, a4, a5, f, g, h, i, j, au, a6 int32
	var a7, a8, C, a9, d, K, p, ba, av, bb, bc, bd, be, bf, bg, bh int32
	var L, bi, bj, N, bk, bl, O, aw, ax, c, bm int32
	var q int64
	_, _, _ = a7, bj, bl
	P = 0
	ay = m.G0
	b = ay - 112
	m.G0 = b
	if l3 == P {
		Q = P
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	Q = az
i:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	if l1 == R {
		goto e
	}
	if 6 < uint32(l2) {
		goto e
	}
	if l3 == 0 {
		e = l1
		goto j
	}
e:
	k = 0
	S = Fn4244(m, l1, l2, k, l3, 20431076, k, 6, k, k, b+80)
	a = m.M
	if S == k {
		c = k
		goto a
	}
	e = S
j:
	n = 0
	D = 15
	T = 8
	E = Q + l2
	if E != 0 {
		goto k
	}
	f = -1
	g = 8
	h = n
	i = D
	j = T
b:
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if au == 20198044 {
		goto f
	}
	a6 = Fn2627(m, au, 20198044)
	a = m.M
	if a6 != 0 {
		goto f
	}
	a7 = Fn4136(m)
	a = m.M
	C = 0
l:
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	d = Fn5298(m, a9)
	a = m.M
	if d == 0 {
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 2127
	*(*int32)(unsafe.Add(a, uint32(d+40))) = 2128
	*(*int32)(unsafe.Add(a, uint32(d+48))) = 0
	K = d + 8
	*(*int64)(unsafe.Add(a, uint32(K))) = 0
	p = Fn8078(m, K, f, j, i, g, h, 17002206, 56)
	a = m.M
	switch p + 4 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	case 4:
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if p == -6 {
		goto p
	}
	L = bh
q:
	if L != 0 {
		N = L
		goto d
	}
	switch p + 5 {
	case 0:
		N = 16892430
		goto d
	default:
	case 2:
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(C+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16799761
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	bj = Fn4103(m, bi, 16859088, b)
	a = m.M
c:
	O = 0
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		c = O
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		c = O
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = O
a:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bm == 0 {
		goto s
	}
	Fn515(m, b+32)
	a = m.M
s:
	m.G0 = b + 112
	return c
k:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if U != 0 {
		goto t
	}
	l = -1
	F = E
u:
	Z = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if Z != 0 {
		goto v
	}
	G = F
	o = 8
w:
	ae = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ae != 0 {
		goto x
	}
	H = G
	x = 15
y:
	aj = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aj != 0 {
		goto z
	}
	ao = H
	I = 8
A:
	J = 0
	ap = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if ap == J {
		at = J
		goto g
	}
	aY = m.G0
	A = aY - 16
	m.G0 = A
	aZ = Fn1653(m, ap, A+12)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if a0 == 0 {
		B = aZ
		goto B
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, a1, 16791302)
	a = m.M
	B = -1
B:
	m.G0 = A + 16
	if B != -1 {
		goto h
	}
	aq = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*int32)(unsafe.Add(a, uint32(a2+88)))
	if ar == aq {
		as = aq
		goto C
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	as = a3
C:
	if as == 0 {
		goto h
	}
	c = 0
	goto a
t:
	aA = m.G0
	r = aA - 16
	m.G0 = r
	aB = Fn1653(m, U, r+12)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aC == 0 {
		s = aB
		goto D
	}
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aD, 16791302)
	a = m.M
	s = -1
D:
	m.G0 = r + 16
	if s != -1 {
		goto E
	}
	V = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*int32)(unsafe.Add(a, uint32(aE+88)))
	if W == V {
		X = V
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = aF
F:
	if X != 0 {
		c = 0
		goto a
	}
E:
	Y = E + -1
	if Y != 0 {
		l = s
		F = Y
		goto u
	}
	f = s
	g = 8
	h = n
	i = D
	j = T
	goto b
v:
	aG = m.G0
	t = aG - 16
	m.G0 = t
	aH = Fn1653(m, Z, t+12)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aI == 0 {
		u = aH
		goto G
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aJ, 16791302)
	a = m.M
	u = -1
G:
	m.G0 = t + 16
	if u != -1 {
		goto H
	}
	aa = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, uint32(aK+88)))
	if ab == aa {
		ac = aa
		goto I
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = aL
I:
	if ac != 0 {
		c = 0
		goto a
	}
H:
	ad = F + -1
	if ad != 0 {
		G = ad
		o = u
		goto w
	}
	f = l
	g = 8
	h = n
	i = D
	j = u
	goto b
x:
	aM = m.G0
	v = aM - 16
	m.G0 = v
	aN = Fn1653(m, ae, v+12)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aO == 0 {
		w = aN
		goto J
	}
	aP = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aP, 16791302)
	a = m.M
	w = -1
J:
	m.G0 = v + 16
	if w != -1 {
		goto K
	}
	af = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*int32)(unsafe.Add(a, uint32(aQ+88)))
	if ag == af {
		ah = af
		goto L
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ah = aR
L:
	if ah != 0 {
		c = 0
		goto a
	}
K:
	ai = G + -1
	if ai != 0 {
		H = ai
		x = w
		goto y
	}
	f = l
	g = 8
	h = n
	i = w
	j = o
	goto b
z:
	aS = m.G0
	y = aS - 16
	m.G0 = y
	aT = Fn1653(m, aj, y+12)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aU == 0 {
		z = aT
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aV, 16791302)
	a = m.M
	z = -1
M:
	m.G0 = y + 16
	if z != -1 {
		goto N
	}
	ak = 0
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*int32)(unsafe.Add(a, uint32(aW+88)))
	if al == ak {
		am = ak
		goto O
	}
	aX = *(*int32)(unsafe.Add(a, uint32(al+4)))
	am = aX
O:
	if am != 0 {
		c = 0
		goto a
	}
N:
	an = H + -1
	if an == 0 {
		f = l
		g = z
		h = n
		i = x
		j = o
		goto b
	}
	ao = an
	I = z
	goto A
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	a5 = Fn516(m, a4, b+32, 0)
	a = m.M
	if a5 != 0 {
		c = J
		goto a
	}
	f = l
	g = I
	h = at
	i = x
	j = o
	goto b
h:
	if uint32(ao) < 2 {
		f = l
		g = I
		h = B
		i = x
		j = o
		goto b
	}
	at = B
	goto g
f:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	C = a8
	goto l
n:
	bg = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bg, 16878069)
	a = m.M
	goto c
m:
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bf, 16799716)
	a = m.M
	goto c
o:
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(d+73))) = uint8(ba)
	av = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if av == 0 {
		c = d
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bc = Fn8082(m, K, av, bb)
	a = m.M
	switch bc + 2 {
	case 0:
		goto P
	default:
	case 2:
		c = d
		goto a
	}
	be = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, be, 17039067)
	a = m.M
	goto c
P:
	bd = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bd, 16782810)
	a = m.M
	goto c
d:
	bk = *(*int32)(unsafe.Add(a, uint32(C+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16799761
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	bl = Fn4103(m, bk, 16855065, b+16)
	a = m.M
	goto c
p:
	L = 16899531
	goto q
r:
	N = 16962193
	goto d
}
func Fn5718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, h, ag, C, p, k, q, l, D, i, ah, E, F, G, r, H int32
	var s, I, J, t, u, v, K, ai, w, e, L, N, aj, ak, x, al int32
	var am, y, an, n, o, ao, ap, O, aq, P, ar, Q, as, at, f, z int32
	var au, av, aw, R, ax, S, A, ay, g, T, b, az, aA, U, aB, V int32
	var d, W, aC, X, Y, B, Z, aD, aE, aF, aa, ab, aG, ac, aH, ad int32
	var aI, aJ, ae, j int32
	var c int64
	_, _, _ = am, at, aA
	af = m.G0
	h = af - 32
	m.G0 = h
	if l2 != 0 {
		goto j
	}
	C = 0
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	k = -1
	q = l1 + 16
	if q == 0 {
		goto e
	}
	if l2 != 0 {
		goto e
	}
	if uint32(p+-1) < 4 {
		i = q
		goto l
	}
e:
	l = 0
	D = Fn4244(m, q, p, l2, l, 20441148, 1, 4, l, l, h+16)
	a = m.M
	if D == l {
		j = k
		goto b
	}
	i = D
l:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	E = 1
	F = C + p
	G = F + -1
	if G != 0 {
		goto m
	}
	u = 20198636
	v = E
f:
	w = u
	e = 20198636
	L = v
n:
	N = l0 + 76
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if aj == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4116(m, ak, 16950588)
	a = m.M
	j = k
b:
	m.G0 = h + 32
	return j
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	C = ag
	goto k
g:
	ai = *(*int32)(unsafe.Add(a, uint32(i+12)))
	w = s
	e = ai
	L = K
	goto n
m:
	r = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if r != 0 {
		goto p
	}
	s = 20198636
	I = G
q:
	J = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if J != 0 {
		goto r
	}
	K = 1
	goto g
p:
	H = F + -2
	if H == 0 {
		u = r
		v = E
		goto f
	}
	s = r
	I = H
	goto q
r:
	t = Fn2163(m, J)
	a = m.M
	if t < 0 {
		j = k
		goto b
	}
	if 2 <= uint32(I) {
		K = t
		goto g
	}
	u = s
	v = t
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	x = l0 + 28
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if al == 0 {
		goto s
	}
	am = Fn5715(m, l0)
	a = m.M
s:
	y = 5
	if w == 20198636 {
		f = y
		goto d
	}
	an = m.G0
	n = an - 16
	m.G0 = n
	o = Fn1653(m, w, n+12)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ao == 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ap, 16900847)
	a = m.M
t:
	m.G0 = n + 16
	if -1 < o {
		goto u
	}
	if o != -1 {
		f = y
		goto d
	}
	O = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(aq+88)))
	if P == O {
		Q = O
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = ar
v:
	if Q != 0 {
		goto a
	}
	f = y
d:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = base.B2i32(f != z)
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = f
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = base.B2i32(L != z) & base.B2i32(uint32(f) < 3)
	au = Fn2158(m, ah, 20302124, x)
	a = m.M
	if au < z {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if av != 0 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, aw, 16913208)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l0+76))) = 0
	j = k
	goto b
c:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(l0+76))) = ae
	j = ae
	goto b
u:
	if uint32(o) < 6 {
		f = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 5
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	at = Fn4103(m, as, 16958537, h)
	a = m.M
	goto a
w:
	R = 0
	if e == 20198636 {
		A = R
		goto h
	}
	if e == 0 {
		A = R
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if ax < 5 {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
y:
	A = e
h:
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = A
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ay != 0 {
		goto i
	}
	g = Fn2362(m, 16)
	a = m.M
	if g == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 7
	T = 8
	*(*int32)(unsafe.Add(a, uint32(g+T))) = T
	b = Fn2362(m, 64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = b
	if b != 0 {
		goto A
	}
	Fn2365(m, g)
	a = m.M
z:
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = Fn1132(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	goto a
B:
	aJ = Fn2158(m, l0, 20288256, Z)
	a = m.M
	if 0 <= aJ {
		goto c
	}
	goto a
x:
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aI, 17000554)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = 0
	U = l0 + 32
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if aB != 0 {
		goto C
	}
	V = 4096
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = V
	d = Fn2372(m, 4113)
	a = m.M
	if d == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20154224
	W = *(*int32)(unsafe.Add(a, _consts[73]))
	if 1073741823 < W {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = W + 1
E:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = V
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[74]))) = uint8(aC)
	Y = d
F:
	B = Y
G:
	*(*int32)(unsafe.Add(a, uint32(U))) = B
	if B == 0 {
		goto a
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0+80))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0+64))) = 0
	Z = l0 + 20
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aD != 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+72)))
	if aF != 2395 {
		goto B
	}
	aa = Fn2161(m, l0, 20288256, 0, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = aa
	if aa != 0 {
		goto c
	}
	ab = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, uint32(aG+88)))
	if ac == ab {
		ad = ab
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ad = aH
H:
	if ad != 0 {
		goto a
	}
	goto c
A:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	goto i
D:
	X = Fn4137(m)
	a = m.M
	if X != 0 {
		Y = X
		goto F
	}
	B = 0
	goto G
}
func Fn6119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aE, c, h, aF, v, C, D, i, P, w, x, Q, n, R, S, T int32
	var U, aG, aH, j, V, W, X, aI, Y, o, E, aJ, Z, aa, y, ab int32
	var ac, z, ad, ae, af, F, G, aK, aL, f, k, aM, l, H, ag, ah int32
	var aN, aO, ai, aj, b, ak, aP, I, al, A, aQ, am, an, ao, ap, aq int32
	var aR, ar, aS, aT, aU, aV, as, aW, aX, aY, e, aZ, p, J, a0, K int32
	var L, d, N, at, q, a1, a2, a3, a4, a5, a6, a7, r, a8, au, a9 int32
	var ba, bb, av, aw, bc, bd, s, be, ax, bf, bg, bh, bi, bj, bk, bl int32
	var ay, bm, az, bn, bo, bp, bq, aA, O, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, aB, t, bA, bB, bC, aC, aD, bD, B, g int32
	var u int64
	_, _, _, _, _, _, _, _ = a2, a4, ba, bg, bu, bx, by, bC
	aE = m.G0
	c = aE - 64
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	C = l1 + 16
	D = aF + h
h:
	i = 0
	P = Fn4244(m, C, h, l2, i, 20451408, i, 1, i, i, c+4)
	a = m.M
	if P == i {
		g = i
		goto a
	}
	w = P
	x = D
s:
	if x != 0 {
		goto t
	}
	Q = 1
	F = Q
	G = Q
i:
	if F == 0 {
		goto u
	}
	if G != 0 {
		f = 0
		goto f
	}
u:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, aL, 17009833)
	a = m.M
	g = aK
a:
	m.G0 = c + 64
	return g
r:
	v = l1 + 16
	if v == 0 {
		C = v
		D = h
		goto h
	}
	if 2 <= uint32(h) {
		C = v
		D = h
		goto h
	}
	w = v
	x = h
	goto s
f:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	aM = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	l = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if H&4 == k {
		aj = ag
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	aN = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	aO = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	ai = aN + aO
	aj = ag + ai<<2 + (ai+3)&-4 + 4
v:
	b = Fn4221(m, aj, (int32(uint32(H)>>14)&1+base.B2i32(H&24 != k))<<3)
	a = m.M
	if b == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ak {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak + 1
w:
	Fn2197(m, b)
	a = m.M
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if aP&4 == 0 {
		goto j
	}
	Fn1893(m, b, l0)
	a = m.M
j:
	if b == 0 {
		goto d
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = I
	al = 8
	*(*uint8)(unsafe.Add(a, uint32(b+al))) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(b+12))) = 0
	A = b + -8
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if aQ == I {
		goto x
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	if n == 0 {
		S = x
		goto k
	}
	R = x + -1
	if R != 0 {
		S = R
		goto k
	}
	j = 0
l:
	if n == 0 {
		goto m
	}
	if j != 0 {
		goto m
	}
	f = n
	goto f
k:
	T = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if T == 0 {
		goto y
	}
	U = 0
	aG = Fn2163(m, T)
	a = m.M
	if aG < U {
		g = U
		goto a
	}
	if S == 1 {
		j = 0
		goto l
	}
y:
	aH = *(*int32)(unsafe.Add(a, uint32(w+8)))
	j = aH
	goto l
m:
	V = 0
	W = base.B2i32(j == V)
	X = base.B2i32(n == V)
	if n != 0 {
		F = X
		G = W
		goto i
	}
	if j == 0 {
		F = X
		G = W
		goto i
	}
	aI = 0
	Y = *(*int32)(unsafe.Add(a, _consts[75]))
	o = Fn3052(m, 16955040)
	a = m.M
	if o != 0 {
		goto z
	}
	af = -1
A:
	if af < 0 {
		g = aI
		goto a
	}
	f = j
	goto f
z:
	E = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[76]))
	if Y != 0 {
		goto B
	}
	Z = aJ
C:
	aa = 0
	y = Fn3416(m, o, Z, 1, aa, aa)
	a = m.M
	if y != 0 {
		goto D
	}
	z = -1
g:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto n
	}
	Fn2144(m, o)
	a = m.M
n:
	af = z
	goto A
D:
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ab {
		z = E
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ac
	if ac != 0 {
		z = E
		goto g
	}
	Fn2144(m, y)
	a = m.M
	z = E
	goto g
B:
	Z = Y
	goto C
e:
	Fn515(m, c+16)
	a = m.M
	g = B
	goto a
d:
	if f == 0 {
		g = k
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bD == 0 {
		g = k
		goto a
	}
	B = k
	goto e
E:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if l0 != aT {
		goto F
	}
	e = 9
b:
	aZ = m.G0
	p = aZ - 16
	m.G0 = p
	if 6 <= uint32((e+-8)&255) {
		goto G
	}
	J = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[77]))))
	K = Fn12727(m, a0, 1)
	a = m.M
	if K == J {
		q = J
		goto o
	}
	L = Fn12727(m, 25, 8)
	a = m.M
	if L == 0 {
		at = J
		goto p
	}
	d = Fn12722(m, 24)
	a = m.M
	if d == 0 {
		goto H
	}
	N = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(N)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	q = d
o:
	m.G0 = p + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = q
	if q != 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = Fn1132(m, a3)
	a = m.M
c:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	if aD != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
	goto d
x:
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	an = *(*int32)(unsafe.Add(a, uint32(am+3836)))
	ao = an + 4
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = A
	aq = b + -4
	aR = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap | aR&3
	ar = am + 3824
	aS = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aS + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = an
	*(*int32)(unsafe.Add(a, uint32(ao))) = A
	goto E
J:
	by = 0
	bz = m.G0
	aB = 16
	t = bz - aB
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t))) = 16961341
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 180
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*int32)(unsafe.Add(a, _consts[59]))
	bC = Fn4108(m, bA, bB, 16879944, t)
	a = m.M
	m.G0 = t + aB
	goto c
F:
	aU = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if l0 == aU {
		e = al
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if l0 == aV {
		e = 10
		goto b
	}
	as = 12
	aW = *(*int32)(unsafe.Add(a, uint32(l+as)))
	if l0 == aW {
		e = 11
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if l0 == aX {
		e = as
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l+20)))
	if l0 != aY {
		goto J
	}
	e = 13
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(p))) = 16961452
	a1 = *(*int32)(unsafe.Add(a, _consts[67]))
	a2 = Fn12634(m, a1, 17055801, p)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn12725(m, K)
	a = m.M
	q = at
	goto o
H:
	Fn12725(m, L)
	a = m.M
	at = d
	goto p
I:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if a5&254 == 12 {
		av = 0
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a7 = m.G0
	r = a7 - 16
	m.G0 = r
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	au = (a8 + -8) & 255
	if uint32(au) < 4 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 234
	*(*int32)(unsafe.Add(a, uint32(r))) = 16961452
	a9 = *(*int32)(unsafe.Add(a, _consts[67]))
	ba = Fn12634(m, a9, 17055801, r)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aw = 16
	*(*int32)(unsafe.Add(a, uint32(b+aw))) = av
	bc = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bd = m.G0
	s = bd - aw
	m.G0 = s
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	ax = (be + -8) & 255
	if uint32(ax) < 6 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(s))) = 16961452
	bf = *(*int32)(unsafe.Add(a, _consts[67]))
	bg = Fn12634(m, bf, 17055801, s)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	av = bb
	goto q
K:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[78]))))
	m.G0 = r + 16
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bh
	if f != 0 {
		goto O
	}
	B = b
	goto e
L:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[79]))))
	m.G0 = s + 16
	goto N
O:
	bi = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+87))))
	if bj&16 != 0 {
		bk = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, bk, 16904423)
		a = m.M
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(bl+80)))
	if ay != 0 {
		goto P
	}
	az = 0
Q:
	if az == 0 {
		bn = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, bn, 16951514)
		a = m.M
		goto c
	}
	bo = Fn516(m, f, c+16, 0)
	a = m.M
	if bo == -1 {
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bp < 2 {
		goto R
	}
	bq = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn4116(m, bq, 16887575)
	a = m.M
	Fn515(m, c+16)
	a = m.M
	goto c
P:
	bm = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = base.B2i32(bm != 0)
	goto Q
R:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aA < 2049 {
		goto S
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, O)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bu = Fn8175(m, br, bs, bt)
	a = m.M
	if O != 0 {
		goto T
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bv = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bx = Fn8175(m, bv, bw, aA)
	a = m.M
	B = b
	goto e
U:
	B = b
	goto e
T:
	Fn4781(m, O)
	a = m.M
	goto U
}
func Fn6252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aW, b, aX, aY, J, aZ, K, a0, L, N, O, P, Q, a1, a2, q int32
	var a3, R, e, S, a4, a5, a6, T, U, a7, r, a8, s, a9, V, f int32
	var W, ba, bb, bc, X, Y, bd, t, Z, aa, ab, ac, D, be, c, u int32
	var bf, bg, bh, d, ad, bi, bj, v, E, bk, ae, w, af, ag, bl, bm int32
	var bn, ah, h, ai, aj, ak, bo, bp, n, al, am, an, bq, F, ao, g int32
	var o, ap, aq, i, ar, as, at, au, br, av, aw, j, bs, ax, ay, bt int32
	var bu, bv, x, G, bw, az, y, aA, aB, bx, by, bz, aC, aD, aE, aF int32
	var bA, aG, bB, aH, bC, bD, aI, H, bE, k, aJ, bF, bG, l, bH, z int32
	var aK, bI, bJ, bK, bL, A, I, aL, aM, p, aN, aO, aP, bM, aQ, B int32
	var aR, aS, bN, bO, aT, C, aU, aV int32
	_, _ = br, bL
	aW = m.G0
	b = aW - 48
	m.G0 = b
	aX = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+80)))
	if aY == 0 {
		goto a
	}
	J = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(aZ+88)))
	if K == J {
		L = J
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = a0
x:
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if N == 0 {
		goto l
	}
	O = l0 + 40
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto l
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = Q
	a1 = Fn6206(m, l0, N, P)
	a = m.M
	if a1 < Q {
		goto a
	}
l:
	a2 = m.G0
	q = a2 - 16
	m.G0 = q
	if l1 != 0 {
		goto y
	}
	e = 20198636
z:
	S = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if S == 0 {
		r = e
		goto f
	}
	a4 = Fn1799(m, S, e, q+12)
	a = m.M
	if a4 != 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a6 = Fn1807(m, a5, e, e)
	a = m.M
	if a6 == 0 {
		r = e
		goto f
	}
A:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto m
	}
	Fn2144(m, e)
	a = m.M
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = a7
f:
	m.G0 = q + 16
	a8 = m.G0
	s = a8 - 16
	m.G0 = s
	if l2 != 0 {
		goto B
	}
	f = 20198636
C:
	W = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if W == 0 {
		t = f
		goto g
	}
	ba = Fn1799(m, W, f, s+12)
	a = m.M
	if ba != 0 {
		goto D
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bc = Fn1807(m, bb, f, f)
	a = m.M
	if bc == 0 {
		t = f
		goto g
	}
D:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto n
	}
	Fn2144(m, f)
	a = m.M
n:
	bd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = bd
g:
	m.G0 = s + 16
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l4
	Z = 2865
	*(*int32)(unsafe.Add(a, uint32(b+32))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	aa = 17030226
	ab = 16
	ac = b + ab
	D = 0
	be = m.G0
	c = be - ab
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	u = Fn4648(m, aa, D)
	a = m.M
	if u < D {
		d = D
		goto h
	}
	if u != 0 {
		goto E
	}
	d = 20198636
h:
	m.G0 = c + 16
	ad = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if d != 0 {
		goto F
	}
	if ad == 0 {
		goto o
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[81]))
	if bj == bi {
		goto o
	}
	v = 20453936
	E = 0
G:
	bk = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ae = bk + E
	w = *(*int32)(unsafe.Add(a, uint32(ae)))
	if w == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ag
	if ag != 0 {
		goto i
	}
	Fn2144(m, w)
	a = m.M
i:
	bl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bm = *(*int32)(unsafe.Add(a, uint32(v+-28)))
	m.T0[bm].(func(*base.Module, int32, int32))(m, bl, 0)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if bn != 0 {
		v = v + 32
		E = E + 4
		goto G
	}
o:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ah == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ah+132))) = 2863
a:
	m.G0 = b + 48
	return
y:
	a3 = Fn12685(m, l1)
	a = m.M
	R = Fn3123(m, l1, a3, 16798100)
	a = m.M
	if R != 0 {
		e = R
		goto z
	}
	r = 0
	goto f
B:
	a9 = Fn12685(m, l2)
	a = m.M
	V = Fn3123(m, l2, a9, 16798100)
	a = m.M
	if V != 0 {
		f = V
		goto C
	}
	t = 0
	goto g
E:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bf
	if u == 1 {
		bg = Fn4649(m, c+8, c+4)
		a = m.M
		d = bg
		goto h
	}
	bh = Fn4650(m, c+8, c+4, 0, u)
	a = m.M
	d = bh
	goto h
F:
	h = *(*int32)(unsafe.Add(a, uint32(ad+80)))
	if h != 0 {
		goto H
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
I:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	n = Fn860(m, bp, h, d, bo)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto p
	}
	Fn2144(m, h)
	a = m.M
p:
	if n != 0 {
		goto b
	}
	an = 755
	bq = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = Fn4110(m, F)
	a = m.M
	g = Fn1776(m)
	a = m.M
	if g == bq {
		goto c
	}
	o = Fn925(m, 16961100, 16894097, an)
	a = m.M
	if o != 0 {
		goto J
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
c:
	Fn4131(m, ao)
	a = m.M
K:
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j+520)))
	switch bs {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto q
	}
	Fn2144(m, d)
	a = m.M
q:
	if n != 0 {
		goto P
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if bt == 0 {
		goto r
	}
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[81]))
	if bv == bu {
		goto r
	}
	x = 20453936
	G = 0
Q:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	az = bw + G
	y = *(*int32)(unsafe.Add(a, uint32(az)))
	if y == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		goto j
	}
	Fn2144(m, y)
	a = m.M
j:
	bx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	by = *(*int32)(unsafe.Add(a, uint32(x+-28)))
	m.T0[by].(func(*base.Module, int32, int32))(m, bx, 0)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if bz != 0 {
		x = x + 32
		G = G + 4
		goto Q
	}
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aC == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aC+132))) = 2863
R:
	goto a
J:
	i = Fn1402(m, F, o, g, 0)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto s
	}
	Fn2144(m, g)
	a = m.M
s:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto t
	}
	Fn2144(m, o)
	a = m.M
t:
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i+20))) = an
	Fn4100(m, F, ao)
	a = m.M
	br = Fn5136(m, i)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto u
	}
	Fn2144(m, i)
	a = m.M
u:
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(j+520))) = 2
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(j+304))) = 36
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(j+520))) = 2
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(j+304))) = 44
	goto b
P:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto v
	}
	Fn2144(m, n)
	a = m.M
v:
	aF = 0
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = *(*int32)(unsafe.Add(a, uint32(bA+88)))
	if aG == aF {
		aH = aF
		goto S
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	aH = bB
S:
	if aH == 0 {
		goto a
	}
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = bD + 88
	H = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bC
	*(*int32)(unsafe.Add(a, uint32(b))) = 16894097
	bE = m.G0
	k = bE - 48
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	aJ = k + 12
	Fn2994(m, aJ)
	a = m.M
	bF = Fn3065(m, aJ, 16911619, b)
	a = m.M
	if -1 < bF {
		goto T
	}
	Fn2998(m, k+12)
	a = m.M
	l = 0
U:
	m.G0 = k + 48
	if l == 0 {
		goto V
	}
	bH = m.G0
	z = bH - 16
	m.G0 = z
	aK = *(*int32)(unsafe.Add(a, uint32(H+4)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aK+87))))
	if bI&64 != 0 {
		goto W
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bJ
	bK = *(*int32)(unsafe.Add(a, _consts[10]))
	bL = Fn4103(m, bK, 17046154, z)
	a = m.M
	p = -1
d:
	m.G0 = z + 16
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto w
	}
	Fn2144(m, l)
	a = m.M
w:
	if -1 < p {
		goto e
	}
V:
	aP = 0
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = bM + 88
	B = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP
	if B == aP {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto e
	}
	Fn2144(m, B)
	a = m.M
e:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = bO + 88
	C = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = H
	if C == bN {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	if aV != 0 {
		goto k
	}
	Fn2144(m, C)
	a = m.M
k:
	goto a
T:
	bG = Fn3011(m, k+12)
	a = m.M
	l = bG
	goto U
W:
	A = Fn1146(m, H, l)
	a = m.M
	if A == 0 {
		p = -1
		goto d
	}
	I = 0
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		p = I
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		p = I
		goto d
	}
	Fn2144(m, A)
	a = m.M
	p = I
	goto d
}
func Fn6529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, c, ay, az, k, aA, aB, o, i, d, E, t, F, z, aC, G int32
	var u, H, I, aD, A, aE, J, K, L, b, N, O, l, aF, aG, P int32
	var j, Q, v, R, S, T, U, h, aH, aI, B, aJ, aK, aL, C, aM int32
	var q, aN, aO, aP, V, W, w, aQ, D, aR, aS, X, r, x, aT, Y int32
	var Z, aa, ab, ac, p, ad, ae, aU, af, ag, ah, aV, ai, aW, y, n int32
	var aj, ak, al, am, an, ao, ap, aq, e, f, ar, as, at, au, s, av int32
	var aw, g int32
	_, _ = aJ, aN
	ax = m.G0
	c = ax - 32
	m.G0 = c
	ay = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+87))))
	if az&16 != 0 {
		o = l1
		i = 0
		goto k
	}
	k = Fn2152(m, l1)
	a = m.M
	if k != 0 {
		goto q
	}
	g = 0
a:
	m.G0 = c + 32
	return g
b:
	if i == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto f
	}
	Fn2144(m, i)
	a = m.M
f:
	if f == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto g
	}
	Fn2144(m, f)
	a = m.M
g:
	s = 0
	if e == s {
		g = s
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		g = s
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		g = s
		goto a
	}
	Fn2144(m, e)
	a = m.M
	g = s
	goto a
c:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		e = b
		f = d
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		e = b
		f = d
		goto b
	}
	Fn2144(m, j)
	a = m.M
	e = b
	f = d
	goto b
l:
	Fn2144(m, ao)
	a = m.M
	g = an
	goto a
h:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	O = 8
	l = *(*int32)(unsafe.Add(a, uint32(b+O)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if l2 != 0 {
		goto r
	}
	P = N
s:
	j = Fn6519(m, aF, l0+12, b, c+28, aG, P)
	a = m.M
	if j != 0 {
		goto t
	}
	Q = l0 + 24
	v = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	if v != 0 {
		goto u
	}
	e = b
	f = 0
	goto b
v:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		b = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
	b = o
	goto h
w:
	e = 0
	f = d
	goto b
x:
	A = 0
	aE = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, aE, 17007674)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		g = A
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K == 0 {
		an = A
		ao = k
		goto l
	}
	g = A
	goto a
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if d == 0 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		z = d
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		z = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
	z = t
m:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	Fn3176(m, c+28, o)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aC == 0 {
		goto w
	}
	G = l0 + 24
	u = *(*int32)(unsafe.Add(a, uint32(G)))
	if u == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	if I != 0 {
		goto i
	}
	Fn2144(m, u)
	a = m.M
i:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b = aD
	goto h
q:
	aA = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+87))))
	if aB&16 == 0 {
		goto x
	}
	o = k
	i = k
	goto k
t:
	if d == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto j
	}
	Fn2144(m, d)
	a = m.M
j:
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l <= h {
		goto n
	}
	if l-h < 3 {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	B = 16
	*(*int32)(unsafe.Add(a, uint32(c+B))) = 16785954
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[82]))
	aL = m.G0
	C = aL - B
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	q = Fn868(m, aM, aK, 16835663, c)
	a = m.M
	m.G0 = C + B
	if q == 0 {
		goto c
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[82]))
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, aP, aO, q)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		goto c
	}
	Fn2144(m, q)
	a = m.M
	goto c
r:
	P = 3
	goto s
u:
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(R <= 1073741823) {
		e = b
		f = 0
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = S
	if S != 0 {
		e = b
		f = 0
		goto b
	}
	Fn2144(m, v)
	a = m.M
	e = b
	f = 0
	goto b
n:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak != 0 {
		goto o
	}
	Fn2144(m, b)
	a = m.M
o:
	if i == 0 {
		g = j
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		g = j
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		g = j
		goto a
	}
	an = j
	ao = i
	goto l
y:
	w = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if h != 0 {
		goto p
	}
	if l < w {
		goto p
	}
	aQ = Fn3182(m, b)
	a = m.M
	n = aQ
d:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = n
	if n == 0 {
		goto c
	}
	goto n
p:
	if h < 0 {
		goto z
	}
	if l < w {
		goto A
	}
	D = w
B:
	if -1 < D {
		goto C
	}
z:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4116(m, aS, 16929449)
	a = m.M
	n = aR
	goto d
C:
	X = 20275416
	if l < h {
		y = X
		goto e
	}
	if w <= h {
		y = X
		goto e
	}
	r = D - h
	x = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if x&64 == 0 {
		goto D
	}
	if x&32 == 0 {
		goto E
	}
	Y = b + 20
F:
	Z = Y + h
	if r != 1 {
		goto G
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	ab = aa & 255
	if aa < 0 {
		goto H
	}
	ac = ab*24 + 20302276
I:
	n = ac
	goto d
A:
	D = l
	goto B
e:
	n = y
	goto d
D:
	ag = b + 28
	ah = int32(uint32(x)>>2) & 7
	if x&32 != 0 {
		ai = ag
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = aV
J:
	aW = Fn3056(m, ah, ai+ah*h, r)
	a = m.M
	y = aW
	goto e
E:
	aT = *(*int32)(unsafe.Add(a, uint32(b+28)))
	Y = aT
	goto F
G:
	p = Fn3042(m, r, 127)
	a = m.M
	if p != 0 {
		goto K
	}
	n = 0
	goto d
H:
	ac = ab<<5 + 20301252
	goto I
K:
	ad = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if ad&32 == 0 {
		goto L
	}
	if ad&64 != 0 {
		goto M
	}
	ae = 28
N:
	af = p + ae
O:
	if r == 0 {
		y = p
		goto e
	}
	base.MemoryCopy(m, af, Z, r)
	n = p
	goto d
L:
	aU = *(*int32)(unsafe.Add(a, uint32(p+28)))
	af = aU
	goto O
M:
	ae = 20
	goto N
}
func Fn6539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, am, b, an, F, j, G, x, H, ao, ap, I, aq, J, K, k int32
	var r, c, i, ar, as, L, s, at, au, y, N, av, z, e, aw, O int32
	var P, Q, R, ax, S, A, B, ay, az, aA, aB, aC, l, n, o, C int32
	var aD, aE, T, U, aF, aG, V, f, aH, p, aI, aJ, aK, W, X, Y int32
	var aL, d, D, Z, aa, aM, ab, aN, aO, ac, ad, ae, af, aP, g, t int32
	var ag, ah, aQ, aR, aS, u, ai, aj, v, ak, al, h, aT int32
	var q, w int64
	_, _, _ = as, au, aI
	E = 0
	am = m.G0
	b = am - 112
	m.G0 = b
	if l3 == E {
		F = E
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	F = an
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	if l3 != 0 {
		goto h
	}
	if l1 == 0 {
		goto h
	}
	if uint32(l2+-1) < 2 {
		x = l1
		goto n
	}
h:
	j = 0
	G = Fn4244(m, l1, l2, j, l3, 20461056, 1, 2, j, j, b+52)
	a = m.M
	if G == j {
		h = j
		goto a
	}
	x = G
n:
	H = 0
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	ap = Fn516(m, ao, b+8, H)
	a = m.M
	if ap != 0 {
		h = H
		goto a
	}
	if F+l2 == 1 {
		K = 0
		goto o
	}
	I = 0
	aq = *(*int32)(unsafe.Add(a, uint32(x+4)))
	J = Fn2163(m, aq)
	a = m.M
	if J < I {
		h = I
		goto a
	}
	K = J
o:
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = b + 76
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 127
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if i != 0 {
		goto p
	}
	z = k
	e = r
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e + z
	aw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw + z
	O = l0 + 8
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(Q) <= uint32(P) {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(O)))
	ax = *(*int32)(unsafe.Add(a, uint32(R+24)))
	S = m.T0[ax].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0+12, R, b+60, Q-P, c)
	a = m.M
	switch S + 2 {
	case 0, 2:
		goto i
	default:
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aS = Fn6521(m, aQ, b+60, aR, S)
	a = m.M
	if aS == 0 {
		goto r
	}
b:
	if e == 0 {
		goto c
	}
	if e == r {
		goto c
	}
	Fn2365(m, e)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj != 0 {
		goto d
	}
	Fn2144(m, u)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto e
	}
	Fn2144(m, v)
	a = m.M
e:
	h = 0
a:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aT == 0 {
		goto s
	}
	Fn515(m, b+8)
	a = m.M
s:
	m.G0 = b + 112
	return h
p:
	if !(k <= i^2147483647) {
		ar = *(*int32)(unsafe.Add(a, _consts[0]))
		as = Fn1132(m, ar)
		a = m.M
		goto c
	}
	L = i + k
	s = Fn2362(m, L)
	a = m.M
	if s == 0 {
		at = *(*int32)(unsafe.Add(a, _consts[0]))
		au = Fn1132(m, at)
		a = m.M
		goto c
	}
	y = l0 + 32
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if N == 0 {
		goto t
	}
	base.MemoryCopy(m, s, l0+24, N)
t:
	if k == 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	base.MemoryCopy(m, s+av, r, k)
u:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = L
	e = s
	goto q
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		l = B
		n = A
		goto j
	}
	if uint32(A) <= uint32(B) {
		l = B
		n = A
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	az = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aA = Fn6521(m, ay, b+60, az, -2)
	a = m.M
	if aA != 0 {
		goto v
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = aC
	n = aB
j:
	if uint32(n) <= uint32(l) {
		goto k
	}
	o = n - l
	C = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if C^2147483647 < o {
		goto w
	}
	if C+o < 9 {
		goto x
	}
w:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	U = n - T
	aF = 0
	aG = m.G0
	V = 32
	f = aG - V
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f+16))) = U
	*(*int32)(unsafe.Add(a, uint32(f+20))) = 16785954
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aF
	aH = *(*int32)(unsafe.Add(a, _consts[58]))
	p = Fn867(m, aH, 16835669, f)
	a = m.M
	m.G0 = f + V
	if p == 0 {
		goto b
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[58]))
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, aK, aJ, p)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto b
	}
	Fn2144(m, p)
	a = m.M
	goto b
k:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if D != 0 {
		goto y
	}
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	aM = Fn3036(m)
	a = m.M
	g = aM
g:
	if g == 0 {
		goto b
	}
	if e == r {
		goto z
	}
	Fn2365(m, e)
	a = m.M
z:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		h = g
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		h = g
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		h = g
		goto a
	}
	Fn2144(m, t)
	a = m.M
	h = g
	goto a
x:
	if o == 0 {
		goto A
	}
	base.MemoryCopy(m, l0+C+24, l, o)
A:
	Y = l0 + 32
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aL + o
	goto k
v:
	if i == 0 {
		goto B
	}
	base.MemoryCopy(m, l0+24, e, i)
B:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = i
	goto b
y:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b+109))))
	if aN != ab {
		g = d
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aO != D {
		goto C
	}
	af = d
D:
	aP = Fn3040(m, af)
	a = m.M
	g = aP
	goto g
C:
	ac = Fn3041(m, d, D)
	a = m.M
	if ac != 0 {
		af = ac
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto l
	}
	Fn2144(m, d)
	a = m.M
l:
	g = 0
	goto g
}
func Fn6794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, d, ay, G, o, H, g, az, aA, p, aB, aC, aD, c, I, aE int32
	var J, aF, K, q, L, N, O, P, h, Q, z, R, S, A, T, U int32
	var r, V, W, B, C, aG, e, aH, aI, aJ, s, aK, X, Y, Z, aa int32
	var aL, D, E, ab, aM, t, ac, ad, aN, ae, u, af, ag, ah, aO, ai int32
	var aP, aj, i, j, k, l, aQ, aR, aS, aT, aU, aV, aW, aX, ak, aY int32
	var aZ, al, am, F, v, an, ao, a0, a1, ap, f, a2, aq, a3, w, n int32
	var a4, a5, x, ar, as, at, y, a6, au, av, aw, a7, a8, a9, ba, b int32
	_, _ = a5, ba
	ax = m.G0
	d = ax - 48
	m.G0 = d
	if l3 != 0 {
		goto p
	}
	G = 0
q:
	if l3 != 0 {
		goto g
	}
	if l1 == 0 {
		goto g
	}
	if uint32(l2+-1) < 4 {
		g = l1
		goto r
	}
g:
	o = 0
	H = Fn4244(m, l1, l2, o, l3, 20468080, 1, 4, o, o, d+16)
	a = m.M
	if H == o {
		b = o
		goto a
	}
	g = H
r:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = m.G0
	p = aA - 16
	m.G0 = p
	aB = Fn1653(m, az, p+12)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aC == 0 {
		c = aB
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aD, 16791302)
	a = m.M
	c = -1
s:
	m.G0 = p + 16
	if c != -1 {
		goto h
	}
	I = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(aE+88)))
	if J == I {
		K = I
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = aF
t:
	if K == 0 {
		goto h
	}
	b = 0
a:
	m.G0 = d + 48
	return b
p:
	ay = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	G = ay
	goto q
h:
	q = 100
	L = 1
	N = G + l2
	O = N + -1
	if O != 0 {
		goto u
	}
	P = 0
	i = P
	j = q
	k = L
	l = P
b:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = i
	aQ = *(*int32)(unsafe.Add(a, _consts[83]))
	if aQ == c {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, _consts[84]))
	if aR == c {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, _consts[85]))
	if aS == c {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, _consts[86]))
	if aT == c {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, _consts[87]))
	if aU == c {
		goto c
	}
	if 4294967232 <= uint32(c+-65) {
		goto v
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aW, 16929704)
	a = m.M
	b = aV
	goto a
u:
	h = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if h == 0 {
		z = O
		goto i
	}
	Q = N + -2
	if Q != 0 {
		z = Q
		goto i
	}
	i = h
	j = q
	k = L
	l = 0
	goto b
i:
	R = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if R != 0 {
		goto w
	}
	U = z
	r = 1
x:
	V = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if V != 0 {
		goto y
	}
	C = 0
z:
	aG = *(*int32)(unsafe.Add(a, uint32(g+16)))
	e = Fn507(m, aG)
	a = m.M
	if e == 0 {
		goto A
	}
	if e != 0 {
		goto B
	}
	Fn4147(m, 16960771, 714)
	a = m.M
j:
	ae = -1
C:
	u = ae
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
	if u != -1 {
		i = h
		j = u
		k = r
		l = C
		goto b
	}
A:
	ah = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*int32)(unsafe.Add(a, uint32(aO+88)))
	if ai == ah {
		aj = ah
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	aj = aP
D:
	if aj == 0 {
		goto E
	}
	b = 0
	goto a
w:
	S = 0
	A = Fn2163(m, R)
	a = m.M
	if A < S {
		b = S
		goto a
	}
	T = z + -1
	if T != 0 {
		U = T
		r = A
		goto x
	}
	i = h
	j = q
	k = A
	l = 0
	goto b
y:
	W = 0
	B = Fn2163(m, V)
	a = m.M
	if B < W {
		b = W
		goto a
	}
	if U == 1 {
		i = h
		j = q
		k = r
		l = B
		goto b
	}
	C = B
	goto z
B:
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+87))))
	if aI&1 == 0 {
		aJ = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, aJ, 16951298)
		a = m.M
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(15 < uint32(s)) {
		aK = *(*int32)(unsafe.Add(a, uint32(e+12)))
		u = aK * (1 - s&3)
		goto k
	}
	X = 3
	Y = int32(uint32(s) >> (uint(X) % 32))
	Z = s & X
	aa = Y<<2 + e
	aL = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	D = aL
	E = aa + 4
	ab = Y + -1
F:
	if 3 < uint32(D) {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	t = aM | D<<30
	ac = ab + -1
	if 0 < ac {
		D = t
		E = E + -4
		ab = ac
		goto F
	}
	if t < 0 {
		goto G
	}
	u = t * (1 - Z)
	goto k
d:
	aN = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aN, 16803312)
	a = m.M
	goto j
G:
	if uint32(Z) < 2 {
		goto d
	}
	ad = -2147483648
	if t == ad {
		ae = ad
		goto C
	}
	goto d
E:
	i = h
	j = -1
	k = r
	l = C
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[64]))
	ba = Fn4103(m, a9, 16955364, d)
	a = m.M
	b = a8
	goto a
v:
	aX = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if ak == 0 {
		aY = 0
		aZ = *(*int32)(unsafe.Add(a, _consts[64]))
		Fn4116(m, aZ, 16914421)
		a = m.M
		b = aY
		goto a
	}
	al = Fn6784(m, d+44)
	a = m.M
	if al < 0 {
		b = aX
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[88]))
	if am != 0 {
		ap = am
		goto m
	}
	F = Fn2363(m, 65, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[88])) = F
	if F != 0 {
		ap = F
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if v == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	if ao != 0 {
		goto e
	}
	Fn2144(m, v)
	a = m.M
e:
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = Fn1132(m, a0)
	a = m.M
	b = a1
	goto a
m:
	f = ap + c<<5
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a2 != 0 {
		goto n
	}
	if uint32(c) < 65 {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 28
	w = 1914
o:
	if w != 1914 {
		goto I
	}
	n = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[89]))
	a5 = Fn4139(m, a4, n, n)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if x == 0 {
		b = n
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		b = n
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		b = n
		goto a
	}
	Fn2144(m, x)
	a = m.M
	b = n
	goto a
n:
	at = f + 4
	y = *(*int32)(unsafe.Add(a, uint32(at)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(at))) = a6
	if y == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	if av != 0 {
		goto f
	}
	Fn2144(m, y)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = l
	*(*int32)(unsafe.Add(a, uint32(f+12))) = k
	aw = 8
	*(*int32)(unsafe.Add(a, uint32(f+aw))) = al
	a7 = *(*int32)(unsafe.Add(a, uint32(ak+aw)))
	*(*int32)(unsafe.Add(a, uint32(f+28))) = j
	*(*int32)(unsafe.Add(a, uint32(f+24))) = a7
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	b = 20198636
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = w
	goto n
H:
	switch c + -9 {
	case 0, 10:
		goto J
	default:
	}
	aq = c << 2
	a3 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[90]))) = 3385
	w = a3
	goto o
J:
	*(*int32)(unsafe.Add(a, _consts[72])) = 28
	w = 1914
	goto o
}
func Fn7000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, d, s, b, af, A, ag, ah, t, ai, l, aj, ak, i, u, B int32
	var al, C, am, D, an, E, ao, F, ap, G, aq, v, ar, as, at, w int32
	var H, au, I, av, aw, ax, g, x, ay, az, J, aA, K, aB, aC, aD int32
	var L, aE, h, aF, N, O, j, n, k, P, Q, o, aG, aH, p, aI int32
	var aJ, aK, e, R, aL, S, aM, T, aN, aO, q, aP, aQ, aR, f, U int32
	var aS, V, aT, W, aU, aV, r, aW, aX, aY, y, aZ, X, a0, Y, a1 int32
	var Z, aa, a2, a3, a4, ab, a5, a6, a7, ac, a8, ad, a9, ba, z, bb int32
	var bc, bd, c int32
	_, _, _, _ = at, a4, a7, bd
	ae = m.G0
	d = ae - 64
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if s != 1 {
		goto j
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	af = *(*int32)(unsafe.Add(a, uint32(b+4)))
	A = *(*int32)(unsafe.Add(a, uint32(af+84)))
	if A&134217728 == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ag != 4 {
		goto b
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(b+18))))
	if 11 < uint32(ah+-1) {
		goto b
	}
	t = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	l = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, l0, t)
	a = m.M
	if l == t {
		c = t
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int32)(unsafe.Add(a, uint32(l+8))) = -1
	*(*int32)(unsafe.Add(a, uint32(l+13))) = aj
	c = l
a:
	m.G0 = d + 64
	return c
d:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	aH = m.G0
	p = aH - 16
	m.G0 = p
	aI = Fn1653(m, aG, p+12)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aJ == 0 {
		e = aI
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aK, 16791302)
	a = m.M
	e = -1
l:
	m.G0 = p + 16
	if e != -1 {
		goto e
	}
	R = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*int32)(unsafe.Add(a, uint32(aL+88)))
	if S == R {
		T = R
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(S+4)))
	T = aM
m:
	if T == 0 {
		goto e
	}
	c = 0
	goto a
c:
	k = 0
	P = 3
	Q = Fn4244(m, n, s, l2, k, 20476308, P, P, k, k, d+52)
	a = m.M
	if Q == k {
		c = k
		goto a
	}
	o = Q
	goto d
j:
	j = l1 + 16
	if j == 0 {
		n = j
		goto c
	}
	if l2 != 0 {
		n = j
		goto c
	}
	if s == 3 {
		o = j
		goto d
	}
	n = j
	goto c
b:
	n = l1 + 16
	goto c
k:
	if A&268435456 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ak != 4 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+16)))
	u = i & 32
	switch int32(uint32(i)>>2)&7 + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	if u == 0 {
		goto p
	}
	if i&64 != 0 {
		goto q
	}
	F = 28
r:
	G = b + F
s:
	aq = *(*int32)(unsafe.Add(a, uint32(G+8)))
	v = aq
f:
	if 11 < uint32(v+-1) {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+87))))
	if as&16 != 0 {
		goto t
	}
	at = Fn4136(m)
	a = m.M
	g = 0
g:
	if g != 0 {
		goto u
	}
	x = 0
	ay = *(*int32)(unsafe.Add(a, _consts[82]))
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(az+88)))
	if J == x {
		K = x
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = aA
v:
	aB = Fn4118(m, K, ay)
	a = m.M
	if aB == 0 {
		c = x
		goto a
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aD, 17017389)
	a = m.M
	c = aC
	goto a
o:
	if u == 0 {
		goto w
	}
	if i&64 != 0 {
		goto x
	}
	D = 28
y:
	E = b + D
z:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(E+4))))
	v = ao
	goto f
n:
	if u == 0 {
		goto A
	}
	if i&64 != 0 {
		goto B
	}
	B = 28
C:
	C = b + B
D:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C+2))))
	v = am
	goto f
A:
	al = *(*int32)(unsafe.Add(a, uint32(b+28)))
	C = al
	goto D
B:
	B = 20
	goto C
w:
	an = *(*int32)(unsafe.Add(a, uint32(b+28)))
	E = an
	goto z
x:
	D = 20
	goto y
p:
	ap = *(*int32)(unsafe.Add(a, uint32(b+28)))
	G = ap
	goto s
q:
	F = 20
	goto r
u:
	L = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	h = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, l0, L)
	a = m.M
	if h == L {
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(h+8))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+13))) = aF
E:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		c = h
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		c = h
		goto a
	}
	Fn2144(m, g)
	a = m.M
	c = h
	goto a
t:
	w = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if w&28 != 4 {
		goto F
	}
	if w&32 == 0 {
		goto G
	}
	if w&64 != 0 {
		goto H
	}
	H = 28
I:
	I = b + H
J:
	av = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aw = Fn740(m, I, av)
	a = m.M
	g = aw
	goto g
F:
	ax = Fn3099(m, b, 0, 256)
	a = m.M
	g = ax
	goto g
G:
	au = *(*int32)(unsafe.Add(a, uint32(b+28)))
	I = au
	goto J
H:
	H = 20
	goto I
e:
	aN = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aO = m.G0
	q = aO - 16
	m.G0 = q
	aP = Fn1653(m, aN, q+12)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aQ == 0 {
		f = aP
		goto K
	}
	aR = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aR, 16791302)
	a = m.M
	f = -1
K:
	m.G0 = q + 16
	if f != -1 {
		goto L
	}
	U = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(aS+88)))
	if V == U {
		W = U
		goto M
	}
	aT = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = aT
M:
	if W != 0 {
		c = 0
		goto a
	}
L:
	aU = *(*int32)(unsafe.Add(a, uint32(o+8)))
	aV = m.G0
	r = aV - 16
	m.G0 = r
	aW = Fn1653(m, aU, r+12)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aX == 0 {
		y = aW
		goto N
	}
	aY = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aY, 16791302)
	a = m.M
	y = -1
N:
	m.G0 = r + 16
	if y != -1 {
		aZ = Fn6953(m, e, f, y, l0)
		a = m.M
		c = aZ
		goto a
	}
	X = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(a0+88)))
	if Y == X {
		Z = X
		goto O
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = a1
O:
	if Z != 0 {
		c = 0
		goto a
	}
	aa = -10000
	if !(uint32(aa) < uint32(e+aa)) {
		*(*int64)(unsafe.Add(a, uint32(d))) = 42945377992705
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
		a2 = 0
		a3 = *(*int32)(unsafe.Add(a, _consts[5]))
		a4 = Fn4103(m, a3, 16956848, d)
		a = m.M
		c = a2
		goto a
	}
	ab = -13
	if !(uint32(ab) < uint32(f+ab)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
		a5 = 0
		a6 = *(*int32)(unsafe.Add(a, _consts[5]))
		a7 = Fn4103(m, a6, 16956879, d+16)
		a = m.M
		c = a5
		goto a
	}
	if e&3 != 0 {
		goto h
	}
	if f != 2 {
		goto h
	}
	ac = e & 65535
	a8 = base.I32_rem_u_s(ac, int32(400))
	ad = 29
	a9 = base.I32_rem_u_s(ac, int32(100))
	if a9 != 0 {
		z = ad
		goto i
	}
	if a8 == 0 {
		z = ad
		goto i
	}
h:
	ba = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[91])))
	z = ba
i:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = e
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[5]))
	bd = Fn4103(m, bc, 16898352, d+32)
	a = m.M
	c = bb
	goto a
}
func Fn7542(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, d, e, c, au, av, aw, ax, Y, C, f, ay, az, aA, aB, Z int32
	var D, g, aC, aD, aE, aF, aa, E, h, aG, aH, aI, aJ, ab, F, i int32
	var aK, aL, aM, aN, ac, G, j, aO, aP, aQ, aR, ad, H, k, aS, aT int32
	var aU, aV, ae, I, l, aW, aX, aY, aZ, af, J, n, a0, a1, a2, a3 int32
	var ag, K, o, a4, a5, a6, a7, ah, L, p, a8, a9, ba, bb, ai, N int32
	var q, bc, bd, be, bf, aj, O, r, bg, bh, bi, bj, ak, P, s, bk int32
	var bl, bm, bn, al, Q, t, bo, bp, bq, br, am, R, u, bs, bt, bu int32
	var bv, an, S, v, bw, bx, by, bz, ao, T, w, bA, bB, bC, bD, ap int32
	var U, x, bE, bF, bG, bH, aq, V, y, bI, bJ, bK, bL, ar, W, z int32
	var bM, bN, bO, bP, as, X, A, bQ, bR, bS, bT, at, bU, b int32
	B = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = Fn2642(m, B, 20489972, B, l0, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	c = -1
	if e == 0 {
		b = c
		goto a
	}
	au = Fn2608(m, e)
	a = m.M
	if au != 0 {
		goto b
	}
	av = Fn2678(m, e)
	a = m.M
	if 0 <= av {
		goto b
	}
	Y = -1
x:
	if Y < 0 {
		b = c
		goto a
	}
	C = 0
	f = Fn2642(m, C, 20489992, C, l0, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+4))) = f
	if f == 0 {
		b = c
		goto a
	}
	ay = Fn2608(m, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = Fn2678(m, f)
	a = m.M
	if 0 <= az {
		goto c
	}
	Z = -1
y:
	if Z < 0 {
		b = c
		goto a
	}
	D = 0
	g = Fn2642(m, D, 20490012, D, l0, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = g
	if g == 0 {
		b = c
		goto a
	}
	aC = Fn2608(m, g)
	a = m.M
	if aC != 0 {
		goto d
	}
	aD = Fn2678(m, g)
	a = m.M
	if 0 <= aD {
		goto d
	}
	aa = -1
z:
	if aa < 0 {
		b = c
		goto a
	}
	E = 0
	h = Fn2642(m, E, 20490032, E, l0, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = h
	if h == 0 {
		b = c
		goto a
	}
	aG = Fn2608(m, h)
	a = m.M
	if aG != 0 {
		goto e
	}
	aH = Fn2678(m, h)
	a = m.M
	if 0 <= aH {
		goto e
	}
	ab = -1
A:
	if ab < 0 {
		b = c
		goto a
	}
	F = 0
	i = Fn2642(m, F, 20490052, F, l0, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+16))) = i
	if i == 0 {
		b = c
		goto a
	}
	aK = Fn2608(m, i)
	a = m.M
	if aK != 0 {
		goto f
	}
	aL = Fn2678(m, i)
	a = m.M
	if 0 <= aL {
		goto f
	}
	ac = -1
B:
	if ac < 0 {
		b = c
		goto a
	}
	G = 0
	j = Fn2642(m, G, 20490072, G, l0, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+20))) = j
	if j == 0 {
		b = c
		goto a
	}
	aO = Fn2608(m, j)
	a = m.M
	if aO != 0 {
		goto g
	}
	aP = Fn2678(m, j)
	a = m.M
	if 0 <= aP {
		goto g
	}
	ad = -1
C:
	if ad < 0 {
		b = c
		goto a
	}
	H = 0
	k = Fn2642(m, H, 20490092, H, l0, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+24))) = k
	if k == 0 {
		b = c
		goto a
	}
	aS = Fn2608(m, k)
	a = m.M
	if aS != 0 {
		goto h
	}
	aT = Fn2678(m, k)
	a = m.M
	if 0 <= aT {
		goto h
	}
	ae = -1
D:
	if ae < 0 {
		b = c
		goto a
	}
	I = 0
	l = Fn2642(m, I, 20490112, I, l0, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+28))) = l
	if l == 0 {
		b = c
		goto a
	}
	aW = Fn2608(m, l)
	a = m.M
	if aW != 0 {
		goto i
	}
	aX = Fn2678(m, l)
	a = m.M
	if 0 <= aX {
		goto i
	}
	af = -1
E:
	if af < 0 {
		b = c
		goto a
	}
	J = 0
	n = Fn2642(m, J, 20490132, J, l0, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+32))) = n
	if n == 0 {
		b = c
		goto a
	}
	a0 = Fn2608(m, n)
	a = m.M
	if a0 != 0 {
		goto j
	}
	a1 = Fn2678(m, n)
	a = m.M
	if 0 <= a1 {
		goto j
	}
	ag = -1
F:
	if ag < 0 {
		b = c
		goto a
	}
	K = 0
	o = Fn2642(m, K, 20490152, K, l0, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+36))) = o
	if o == 0 {
		b = c
		goto a
	}
	a4 = Fn2608(m, o)
	a = m.M
	if a4 != 0 {
		goto k
	}
	a5 = Fn2678(m, o)
	a = m.M
	if 0 <= a5 {
		goto k
	}
	ah = -1
G:
	if ah < 0 {
		b = c
		goto a
	}
	L = 0
	p = Fn2642(m, L, 20490172, L, l0, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+40))) = p
	if p == 0 {
		b = c
		goto a
	}
	a8 = Fn2608(m, p)
	a = m.M
	if a8 != 0 {
		goto l
	}
	a9 = Fn2678(m, p)
	a = m.M
	if 0 <= a9 {
		goto l
	}
	ai = -1
H:
	if ai < 0 {
		b = c
		goto a
	}
	N = 0
	q = Fn2642(m, N, 20490192, N, l0, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+44))) = q
	if q == 0 {
		b = c
		goto a
	}
	bc = Fn2608(m, q)
	a = m.M
	if bc != 0 {
		goto m
	}
	bd = Fn2678(m, q)
	a = m.M
	if 0 <= bd {
		goto m
	}
	aj = -1
I:
	if aj < 0 {
		b = c
		goto a
	}
	O = 0
	r = Fn2642(m, O, 20490212, O, l0, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+48))) = r
	if r == 0 {
		b = c
		goto a
	}
	bg = Fn2608(m, r)
	a = m.M
	if bg != 0 {
		goto n
	}
	bh = Fn2678(m, r)
	a = m.M
	if 0 <= bh {
		goto n
	}
	ak = -1
J:
	if ak < 0 {
		b = c
		goto a
	}
	P = 0
	s = Fn2642(m, P, 20490232, P, l0, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+52))) = s
	if s == 0 {
		b = c
		goto a
	}
	bk = Fn2608(m, s)
	a = m.M
	if bk != 0 {
		goto o
	}
	bl = Fn2678(m, s)
	a = m.M
	if 0 <= bl {
		goto o
	}
	al = -1
K:
	if al < 0 {
		b = c
		goto a
	}
	Q = 0
	t = Fn2642(m, Q, 20490252, Q, l0, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+56))) = t
	if t == 0 {
		b = c
		goto a
	}
	bo = Fn2608(m, t)
	a = m.M
	if bo != 0 {
		goto p
	}
	bp = Fn2678(m, t)
	a = m.M
	if 0 <= bp {
		goto p
	}
	am = -1
L:
	if am < 0 {
		b = c
		goto a
	}
	R = 0
	u = Fn2642(m, R, 20490272, R, l0, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+60))) = u
	if u == 0 {
		b = c
		goto a
	}
	bs = Fn2608(m, u)
	a = m.M
	if bs != 0 {
		goto q
	}
	bt = Fn2678(m, u)
	a = m.M
	if 0 <= bt {
		goto q
	}
	an = -1
M:
	if an < 0 {
		b = c
		goto a
	}
	S = 0
	v = Fn2642(m, S, 20490292, S, l0, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+64))) = v
	if v == 0 {
		b = c
		goto a
	}
	bw = Fn2608(m, v)
	a = m.M
	if bw != 0 {
		goto r
	}
	bx = Fn2678(m, v)
	a = m.M
	if 0 <= bx {
		goto r
	}
	ao = -1
N:
	if ao < 0 {
		b = c
		goto a
	}
	T = 0
	w = Fn2642(m, T, 20490312, T, l0, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+68))) = w
	if w == 0 {
		b = c
		goto a
	}
	bA = Fn2608(m, w)
	a = m.M
	if bA != 0 {
		goto s
	}
	bB = Fn2678(m, w)
	a = m.M
	if 0 <= bB {
		goto s
	}
	ap = -1
O:
	if ap < 0 {
		b = c
		goto a
	}
	U = 0
	x = Fn2642(m, U, 20490332, U, l0, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+72))) = x
	if x == 0 {
		b = c
		goto a
	}
	bE = Fn2608(m, x)
	a = m.M
	if bE != 0 {
		goto t
	}
	bF = Fn2678(m, x)
	a = m.M
	if 0 <= bF {
		goto t
	}
	aq = -1
P:
	if aq < 0 {
		b = c
		goto a
	}
	V = 0
	y = Fn2642(m, V, 20490352, V, l0, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+76))) = y
	if y == 0 {
		b = c
		goto a
	}
	bI = Fn2608(m, y)
	a = m.M
	if bI != 0 {
		goto u
	}
	bJ = Fn2678(m, y)
	a = m.M
	if 0 <= bJ {
		goto u
	}
	ar = -1
Q:
	if ar < 0 {
		b = c
		goto a
	}
	W = 0
	z = Fn2642(m, W, 20490372, W, l0, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+80))) = z
	if z == 0 {
		b = c
		goto a
	}
	bM = Fn2608(m, z)
	a = m.M
	if bM != 0 {
		goto v
	}
	bN = Fn2678(m, z)
	a = m.M
	if 0 <= bN {
		goto v
	}
	as = -1
R:
	if as < 0 {
		b = c
		goto a
	}
	X = 0
	A = Fn2642(m, X, 20490392, X, l0, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+84))) = A
	if A == 0 {
		b = c
		goto a
	}
	bQ = Fn2608(m, A)
	a = m.M
	if bQ != 0 {
		goto w
	}
	bR = Fn2678(m, A)
	a = m.M
	if 0 <= bR {
		goto w
	}
	at = -1
S:
	if at < 0 {
		b = c
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d+80)))
	*(*int32)(unsafe.Add(a, uint32(bU+4))) = 20217284
	b = 0
a:
	return b
b:
	aw = Fn2619(m, e)
	a = m.M
	ax = Fn4654(m, l0, aw, e)
	a = m.M
	Y = ax
	goto x
c:
	aA = Fn2619(m, f)
	a = m.M
	aB = Fn4654(m, l0, aA, f)
	a = m.M
	Z = aB
	goto y
d:
	aE = Fn2619(m, g)
	a = m.M
	aF = Fn4654(m, l0, aE, g)
	a = m.M
	aa = aF
	goto z
e:
	aI = Fn2619(m, h)
	a = m.M
	aJ = Fn4654(m, l0, aI, h)
	a = m.M
	ab = aJ
	goto A
f:
	aM = Fn2619(m, i)
	a = m.M
	aN = Fn4654(m, l0, aM, i)
	a = m.M
	ac = aN
	goto B
g:
	aQ = Fn2619(m, j)
	a = m.M
	aR = Fn4654(m, l0, aQ, j)
	a = m.M
	ad = aR
	goto C
h:
	aU = Fn2619(m, k)
	a = m.M
	aV = Fn4654(m, l0, aU, k)
	a = m.M
	ae = aV
	goto D
i:
	aY = Fn2619(m, l)
	a = m.M
	aZ = Fn4654(m, l0, aY, l)
	a = m.M
	af = aZ
	goto E
j:
	a2 = Fn2619(m, n)
	a = m.M
	a3 = Fn4654(m, l0, a2, n)
	a = m.M
	ag = a3
	goto F
k:
	a6 = Fn2619(m, o)
	a = m.M
	a7 = Fn4654(m, l0, a6, o)
	a = m.M
	ah = a7
	goto G
l:
	ba = Fn2619(m, p)
	a = m.M
	bb = Fn4654(m, l0, ba, p)
	a = m.M
	ai = bb
	goto H
m:
	be = Fn2619(m, q)
	a = m.M
	bf = Fn4654(m, l0, be, q)
	a = m.M
	aj = bf
	goto I
n:
	bi = Fn2619(m, r)
	a = m.M
	bj = Fn4654(m, l0, bi, r)
	a = m.M
	ak = bj
	goto J
o:
	bm = Fn2619(m, s)
	a = m.M
	bn = Fn4654(m, l0, bm, s)
	a = m.M
	al = bn
	goto K
p:
	bq = Fn2619(m, t)
	a = m.M
	br = Fn4654(m, l0, bq, t)
	a = m.M
	am = br
	goto L
q:
	bu = Fn2619(m, u)
	a = m.M
	bv = Fn4654(m, l0, bu, u)
	a = m.M
	an = bv
	goto M
r:
	by = Fn2619(m, v)
	a = m.M
	bz = Fn4654(m, l0, by, v)
	a = m.M
	ao = bz
	goto N
s:
	bC = Fn2619(m, w)
	a = m.M
	bD = Fn4654(m, l0, bC, w)
	a = m.M
	ap = bD
	goto O
t:
	bG = Fn2619(m, x)
	a = m.M
	bH = Fn4654(m, l0, bG, x)
	a = m.M
	aq = bH
	goto P
u:
	bK = Fn2619(m, y)
	a = m.M
	bL = Fn4654(m, l0, bK, y)
	a = m.M
	ar = bL
	goto Q
v:
	bO = Fn2619(m, z)
	a = m.M
	bP = Fn4654(m, l0, bO, z)
	a = m.M
	as = bP
	goto R
w:
	bS = Fn2619(m, A)
	a = m.M
	bT = Fn4654(m, l0, bS, A)
	a = m.M
	at = bT
	goto S
}
func Fn8072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, N, bv, p, q, O, P, Q, r, R, S, T, U, V, s int32
	var c, bw, W, bx, X, by, Y, bz, Z, bA, aa, bB, ab, bC, ac, bD int32
	var ad, bE, ae, bF, af, bG, ag, bH, ah, bI, ai, bJ, aj, bK, ak, bL int32
	var t, al, am, an, k, l, u, f, ao, ap, aq, ar, b, as, at, au int32
	var bM, av, bN, aw, bO, ax, bP, ay, bQ, az, bR, aA, bS, aB, bT, aC int32
	var bU, aD, bV, aE, bW, aF, bX, aG, bY, aH, bZ, aI, b0, aJ, aK, b1 int32
	var n, v, aL, o, w, i, x, y, aM, aN, aO, z, aP, aQ, aR, aS int32
	var aT, aU, b2, A, aV, aW, aX, aY, B, C, aZ, g, a0, a1, b3, a2 int32
	var b4, a3, b5, a4, b6, D, a5, a6, j, E, b7, a7, a8, F, a9, ba int32
	var bb, bc, bd, be, b8, G, bf, bg, bh, bi, H, I, bj, h, bk, bl int32
	var b9, bm, ca, bn, cb, bo, cc, J, bp, bq, K, L, br, cd, ce, bs int32
	var bt, bu int32
	d = l0 & 65535
	e = int32(uint32(l0) >> 16)
	N = 1
	if l2 != N {
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	p = d + bv
	if 65520 < uint32(p) {
		goto d
	}
	q = p
e:
	O = q + e
	P = O << 16
	if 65520 < uint32(O) {
		goto f
	}
	Q = P
g:
	return Q | q
c:
	if l1 == 0 {
		bu = N
		goto h
	}
	if uint32(l2) < 16 {
		goto i
	}
	if uint32(l2) < 5552 {
		ao = l1
		ap = l2
		aq = d
		ar = e
		goto j
	}
	r = l1
	R = l2
	S = d
	T = e
k:
	U = S
	V = T
	s = 0
l:
	c = r + s
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	W = U + bw
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	X = W + bx
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	Y = X + by
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	Z = Y + bz
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	aa = Z + bA
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	ab = aa + bB
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	ac = ab + bC
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	ad = ac + bD
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	ae = ad + bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	af = ae + bF
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	ag = af + bG
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	ah = ag + bH
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	ai = ah + bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	aj = ai + bJ
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	ak = aj + bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c+15))))
	t = ak + bL
	al = W + V + X + Y + Z + aa + ab + ac + ad + ae + af + ag + ah + ai + aj + ak + t
	am = s + 16
	if am != 5552 {
		U = t
		V = al
		s = am
		goto l
	}
	an = 65521
	k = base.I32_rem_u_s(al, an)
	l = base.I32_rem_u_s(t, an)
	u = r + 5552
	f = R + -5552
	if 5551 < uint32(f) {
		r = u
		R = f
		S = l
		T = k
		goto k
	}
	if f == 0 {
		bs = l
		bt = k
		goto m
	}
	if uint32(f) < 16 {
		w = u
		i = f
		x = l
		y = k
		goto n
	}
	ao = u
	ap = f
	aq = l
	ar = k
j:
	b = ao
	as = ap
	at = aq
	au = ar
o:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	av = at + bM
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	aw = av + bN
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	ax = aw + bO
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	ay = ax + bP
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	az = ay + bQ
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	aA = az + bR
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	aB = aA + bS
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	aC = aB + bT
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	aD = aC + bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	aE = aD + bV
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	aF = aE + bW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	aG = aF + bX
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	aH = aG + bY
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	aI = aH + bZ
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	aJ = aI + b0
	aK = 15
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+aK))))
	n = aJ + b1
	v = av + au + aw + ax + ay + az + aA + aB + aC + aD + aE + aF + aG + aH + aI + aJ + n
	aL = b + 16
	o = as + -16
	if uint32(aK) < uint32(o) {
		b = aL
		as = o
		at = n
		au = v
		goto o
	}
	if o == 0 {
		K = n
		L = v
		goto a
	}
	w = aL
	i = o
	x = n
	y = v
n:
	aM = i & 3
	if aM != 0 {
		goto p
	}
	bh = i
	bi = w
	H = x
	I = y
q:
	if uint32(i) < 4 {
		K = H
		L = I
		goto a
	}
	bj = bh
	h = bi
	bk = H
	bl = I
r:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bm = bk + b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	bn = bm + ca
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	bo = bn + cb
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	J = bo + cc
	bp = J + (bo + (bn + (bm + bl)))
	bq = bj + -4
	if bq != 0 {
		bj = bq
		h = h + 4
		bk = J
		bl = bp
		goto r
	}
	K = J
	L = bp
a:
	br = 65521
	cd = base.I32_rem_u_s(L, br)
	ce = base.I32_rem_u_s(K, br)
	bs = ce
	bt = cd
m:
	bu = bt<<16 | bs
h:
	return bu
d:
	q = p + -65521
	goto e
f:
	Q = P + 983040
	goto g
p:
	a8 = i
	F = w
	a9 = x
	ba = y
	bb = aM
s:
	bc = F + 1
	bd = -1
	be = a8 + bd
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	G = a9 + b8
	bf = G + ba
	bg = bb + bd
	if bg != 0 {
		a8 = be
		F = bc
		a9 = G
		ba = bf
		bb = bg
		goto s
	}
	bh = be
	bi = bc
	H = G
	I = bf
	goto q
i:
	if l2 == 0 {
		j = d
		E = e
		goto b
	}
	aN = l2 & 3
	if aN != 0 {
		goto t
	}
	aX = l2
	aY = l1
	B = d
	C = e
u:
	if uint32(l2) < 4 {
		j = B
		E = C
		goto b
	}
	aZ = aX
	g = aY
	a0 = B
	a1 = C
v:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	a2 = a0 + b3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	a3 = a2 + b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	a4 = a3 + b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	D = a4 + b6
	a5 = D + (a4 + (a3 + (a2 + a1)))
	a6 = aZ + -4
	if a6 != 0 {
		aZ = a6
		g = g + 4
		a0 = D
		a1 = a5
		goto v
	}
	j = D
	E = a5
b:
	b7 = base.I32_rem_u_s(E, int32(65521))
	if 65520 < uint32(j) {
		goto w
	}
	a7 = j
x:
	return b7<<16 | a7
t:
	aO = l2
	z = l1
	aP = d
	aQ = e
	aR = aN
y:
	aS = z + 1
	aT = -1
	aU = aO + aT
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	A = aP + b2
	aV = A + aQ
	aW = aR + aT
	if aW != 0 {
		aO = aU
		z = aS
		aP = A
		aQ = aV
		aR = aW
		goto y
	}
	aX = aU
	aY = aS
	B = A
	C = aV
	goto u
w:
	a7 = j + -65521
	goto x
}
func Fn8229(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ap, b, d, B, E, aq, h, ar, r, as, at, au, i, av, s, aw int32
	var ax, t, C, R, S, T, o, q, ay, u, D, az, g, F, U, w int32
	var aA, V, G, W, H, X, aB, Y, x, Z, aC, aa, j, aD, ab, ac int32
	var ad, I, J, y, z, n, K, L, N, O, ae, aE, c, af, ag, aF int32
	var v, aG, A, ah, aH, aI, aJ, aK, aL, aM, aN, k, l, f, aO, e int32
	var aP, aQ, aR, aS, ai, aT, aU, aV, aW, aj, P, aX int32
	var aY, aZ, a0, a1, a2, a3, ak, al, am, a4, a5, a6, a7, an, Q, p int64
	var ao int64
	_, _, _, _ = at, ax, aU, aX
	ap = m.G0
	b = ap - 544
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	h = *(*int32)(unsafe.Add(a, uint32(E+4)))
	ar = m.G0
	r = ar - 16
	m.G0 = r
	switch aq & 255 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	case 8:
		goto s
	case 9:
		goto t
	case 10:
		goto u
	case 11, 13:
		goto b
	case 12:
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 681
	*(*int32)(unsafe.Add(a, uint32(r))) = 16961410
	as = *(*int32)(unsafe.Add(a, _consts[67]))
	at = Fn12634(m, as, 17054609, r)
	a = m.M
	Fn12462(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	i = *(*int32)(unsafe.Add(a, uint32(B+4)))
	av = m.G0
	s = av - 16
	m.G0 = s
	switch au & 255 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	case 8:
		goto F
	case 9:
		goto G
	case 10:
		goto H
	case 11, 13:
		goto c
	case 12:
		goto I
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 681
	*(*int32)(unsafe.Add(a, uint32(s))) = 16961410
	aw = *(*int32)(unsafe.Add(a, _consts[67]))
	ax = Fn12634(m, aw, 17054609, s)
	a = m.M
	Fn12462(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = r + 16
	goto w
k:
	Fn8112(m, h)
	a = m.M
	goto b
v:
	Fn8201(m, h, 0, 64)
	a = m.M
	goto b
u:
	Fn8188(m, h, 0, 32)
	a = m.M
	goto b
t:
	Fn8168(m, 11, h)
	a = m.M
	goto b
s:
	Fn8168(m, 10, h)
	a = m.M
	goto b
r:
	Fn8168(m, 8, h)
	a = m.M
	goto b
q:
	Fn8168(m, 9, h)
	a = m.M
	goto b
p:
	Fn8141(m, h)
	a = m.M
	goto b
o:
	Fn8146(m, h)
	a = m.M
	goto b
n:
	Fn8132(m, h)
	a = m.M
	goto b
m:
	Fn8137(m, h)
	a = m.M
	goto b
l:
	Fn8122(m, h)
	a = m.M
	goto b
J:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if 14 <= uint32(t) {
		goto K
	}
	switch t {
	default:
		C = 5
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	case 4:
		R = 2
		goto h
	case 5:
		goto O
	case 6:
		goto P
	case 7:
		goto Q
	case 8:
		goto R
	case 9:
		goto S
	case 10, 11:
		S = 6
		goto i
	case 12, 13:
		goto T
	}
g:
	base.MemoryFill(m, b+368, int32(0), int32(168))
	o = C
	q = 64
e:
	if uint32(q) < uint32(d) {
		goto U
	}
	switch t {
	default:
	case 4, 5, 12, 13:
		u = 128
		goto f
	case 6:
		goto V
	case 7:
		goto W
	case 8:
		goto X
	case 9:
		goto Y
	}
	u = 64
f:
	if uint32(u) < uint32(d) {
		goto Z
	}
V:
	if d == 0 {
		goto a
	}
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, b+368, l0, d)
a:
	ag = 168
	base.MemoryFill(m, b+192, int32(54), ag)
	base.MemoryFill(m, b+16, int32(92), ag)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[92]))))
	v = 0
aa:
	if uint32(v) < uint32(aF) {
		goto ab
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[92]))))
	A = 0
ac:
	if uint32(aG) <= uint32(A) {
		goto ad
	}
	ah = b + 16 + A
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b+368+A))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	aJ = aH ^ aI
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(aJ)
	A = A + 1
	goto ac
c:
	m.G0 = s + 16
	goto J
x:
	Fn8112(m, i)
	a = m.M
	goto c
I:
	Fn8201(m, i, 0, 64)
	a = m.M
	goto c
H:
	Fn8188(m, i, 0, 32)
	a = m.M
	goto c
G:
	Fn8168(m, 11, i)
	a = m.M
	goto c
F:
	Fn8168(m, 10, i)
	a = m.M
	goto c
E:
	Fn8168(m, 8, i)
	a = m.M
	goto c
D:
	Fn8168(m, 9, i)
	a = m.M
	goto c
C:
	Fn8141(m, i)
	a = m.M
	goto c
B:
	Fn8146(m, i)
	a = m.M
	goto c
A:
	Fn8132(m, i)
	a = m.M
	goto c
z:
	Fn8137(m, i)
	a = m.M
	goto c
y:
	Fn8122(m, i)
	a = m.M
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 175
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961410
	aV = *(*int32)(unsafe.Add(a, _consts[67]))
	aW = m.G0
	aj = 16
	P = aW - aj
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = b
	aX = Fn12717(m, aV, 17054609, b)
	a = m.M
	m.G0 = P + aj
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.MemoryFill(m, b+368, int32(0), int32(168))
	if t&14 == 12 {
		goto ae
	}
	T = 64
af:
	o = S
	q = T
	goto e
T:
	S = 7
	goto i
h:
	base.MemoryFill(m, b+368, int32(0), int32(168))
	o = R
	q = 128
	goto e
O:
	R = 3
	goto h
L:
	C = 4
	goto g
S:
	base.MemoryFill(m, b+368, int32(0), int32(168))
	o = 11
	q = 72
	goto e
R:
	base.MemoryFill(m, b+368, int32(0), int32(168))
	o = 10
	q = 104
	goto e
Q:
	base.MemoryFill(m, b+368, int32(0), int32(168))
	o = 8
	q = 136
	goto e
P:
	base.MemoryFill(m, b+368, int32(0), int32(168))
	o = 9
	q = 144
	goto e
N:
	C = 1
	goto g
M:
	C = 0
	goto g
ae:
	T = 128
	goto af
Z:
	switch t {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto aj
	case 5:
		goto ak
	case 6:
		goto al
	case 7:
		goto am
	case 8:
		goto an
	case 9:
		goto ao
	case 10:
		goto ap
	case 11, 13:
		goto a
	case 12:
		goto aq
	}
	D = 0
	az = m.G0
	g = az - 144
	m.G0 = g
	aY = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(g))) = aZ
	F = 6
	U = int32(uint32(d) >> (uint(F) % 32))
	w = d & 63
	aA = base.B2i32(w == D)
	V = U - aA&base.B2i32(U != D)
	Fn8114(m, g, l0, V)
	a = m.M
	G = V << (uint(F) % 32)
	W = l0 + G
	H = d - G
	Fn8114(m, g, W, int32(uint32(H)>>(uint(F)%32)))
	a = m.M
	base.MemoryFill(m, g+16, D, int32(128))
	if w == D {
		goto ar
	}
	base.MemoryCopy(m, g+16, W+H&-64, w)
ar:
	X = g + 16 + w
	aB = 128
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aB)
	Y = X + 1
	x = (55 - d) & 63
	if x == 0 {
		goto j
	}
	if x == 0 {
		goto j
	}
	base.MemoryFill(m, Y, int32(0), x)
j:
	*(*int64)(unsafe.Add(a, uint32(Y+x))) = (base.I64_extend_i32_u(H) + base.I64_extend_i32_u(G)) << 3
	Fn8114(m, g, g+16, int32(uint32(w+x+9)>>6))
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b+368))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b+376))) = a1
	m.G0 = g + 144
	goto a
U:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[95]))))
	u = ay
	goto f
Y:
	u = 72
	goto f
X:
	u = 104
	goto f
W:
	u = 136
	goto f
aq:
	af = 0
	Fn8212(m, b+368, 64, l0, d, af, af)
	a = m.M
	goto a
ap:
	ae = 0
	aE = m.G0
	c = aE - 160
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 1541459225
	ak = 2270897968188319884
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = ak
	al = 5840696474933916986
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = al
	am = 4354685563809803909
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = am
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = 7640891574408236313
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = al
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1795745351
	Fn8200(m, c, c+64, ae, ae, d, l0)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = a7
	base.MemoryCopy(m, b+368, c+128, int32(32))
	Fn8214(m, c+128, 32)
	a = m.M
	an = 64
	Fn8214(m, c, an)
	a = m.M
	Fn8214(m, c+64, an)
	a = m.M
	m.G0 = c + 160
	goto a
ao:
	Fn8187(m, b+368, l0, d)
	a = m.M
	goto a
an:
	Fn8186(m, b+368, l0, d)
	a = m.M
	goto a
am:
	Fn8185(m, b+368, l0, d)
	a = m.M
	goto a
al:
	Fn8184(m, b+368, l0, d)
	a = m.M
	goto a
ak:
	Fn8165(m, b+368, l0, d)
	a = m.M
	goto a
aj:
	Fn8167(m, b+368, l0, d)
	a = m.M
	goto a
ai:
	Fn8156(m, b+368, l0, d)
	a = m.M
	goto a
ah:
	Fn8158(m, b+368, l0, d)
	a = m.M
	goto a
ag:
	Z = 0
	aC = m.G0
	aa = 32
	j = aC - aa
	m.G0 = j
	aD = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aD
	a2 = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(j))) = a3
	ab = 6
	ac = int32(uint32(d) >> (uint(ab) % 32))
	ad = ac - base.B2i32(d&63 == Z)&base.B2i32(ac != Z)
	Fn8124(m, j, l0, ad)
	a = m.M
	I = ad << (uint(ab) % 32)
	Fn8125(m, j, base.I64_extend_i32_u(I), l0+I, d-I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	y = 16
	z = -16711936
	n = 8
	*(*int32)(unsafe.Add(a, uint32(b+368))) = int32(uint32((J^base.I32_rotr(J, y))&z)>>(uint(n)%32)) ^ base.I32_rotr(J, n)
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b+372))) = int32(uint32((K^base.I32_rotr(K, y))&z)>>(uint(n)%32)) ^ base.I32_rotr(K, n)
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b+376))) = int32(uint32((L^base.I32_rotr(L, y))&z)>>(uint(n)%32)) ^ base.I32_rotr(L, n)
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b+380))) = int32(uint32((N^base.I32_rotr(N, y))&z)>>(uint(n)%32)) ^ base.I32_rotr(N, n)
	O = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b+384))) = int32(uint32((O^base.I32_rotr(O, y))&z)>>(uint(n)%32)) ^ base.I32_rotr(O, n)
	m.G0 = j + aa
	goto a
ad:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	k = *(*int32)(unsafe.Add(a, uint32(B+4)))
	Q = 0
	l = b + 16
	f = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[92]))))
	aO = m.G0
	e = aO - 176
	m.G0 = e
	switch aN & 255 {
	case 0:
		goto as
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	case 6:
		goto ay
	case 7:
		goto az
	case 8:
		goto aA
	case 9:
		goto aB
	case 10:
		goto aC
	case 11, 13:
		goto d
	case 12:
		goto aD
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 810
	*(*int32)(unsafe.Add(a, uint32(e))) = 16961410
	aT = *(*int32)(unsafe.Add(a, _consts[67]))
	aU = Fn12634(m, aT, 17054609, e)
	a = m.M
	Fn12462(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b+368+v))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b+192+v))))
	aM = aK ^ aL
	*(*uint8)(unsafe.Add(a, uint32(l1+v))) = uint8(aM)
	v = v + 1
	goto aa
aE:
	m.G0 = b + 544
	return
d:
	m.G0 = e + 176
	goto aE
as:
	Fn8114(m, k, l, int32(uint32(f)>>6))
	a = m.M
	goto d
aD:
	ai = e + 48
	base.MemoryFill(m, ai, int32(0), int32(128))
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ao
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ao
	Fn8202(m, f&-128, ai, k, e+16, l, int32(uint32(f)>>7))
	a = m.M
	goto d
aC:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = p
	Fn8189(m, f&-64, e+48, k, Q, l, int32(uint32(f)>>6))
	a = m.M
	goto d
aB:
	aS = base.I32_div_u_s(f, int32(72))
	Fn8169(m, 11, k, l, aS)
	a = m.M
	goto d
aA:
	aR = base.I32_div_u_s(f, int32(104))
	Fn8169(m, 10, k, l, aR)
	a = m.M
	goto d
az:
	aQ = base.I32_div_u_s(f, int32(136))
	Fn8169(m, 8, k, l, aQ)
	a = m.M
	goto d
ay:
	aP = base.I32_div_u_s(f, int32(144))
	Fn8169(m, 9, k, l, aP)
	a = m.M
	goto d
ax:
	Fn8142(m, f&-128, l, k)
	a = m.M
	goto d
aw:
	Fn8147(m, f&-128, l, k)
	a = m.M
	goto d
av:
	Fn8133(m, f&-64, l, k)
	a = m.M
	goto d
au:
	Fn8138(m, f&-64, l, k)
	a = m.M
	goto d
at:
	Fn8124(m, k, l, int32(uint32(f)>>6))
	a = m.M
	goto d
}
func Fn8252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, ap, cC, N, cD, cE, O, aq, cF, b, t, ar, as, P, u, v int32
	var w, at, n, cG, cH, au, av, cI, aw, cJ, cK, c, x, ax, ay, Q int32
	var y, z, A, az, o, cL, cM, aA, aB, cN, aC, B, aD, R, aE, S int32
	var aF, aG, T, U, V, W, aH, X, h, Y, p, aI, aJ, aK, aL, C int32
	var D, aM, aN, cO, aO, cP, cQ, Z, aP, aQ, aa, aR, aS, q, cR, aT int32
	var aU, i, cS, ab, f, j, E, aV, aW, aX, aY, ac, cT, aZ, a0, ad int32
	var cU, cV, d, F, a1, a2, ae, G, H, I, a3, r, cW, cX, a4, a5 int32
	var cY, a6, a7, a8, a9, cZ, af, ag, ah, ba, bb, bc, bd, c0, be, c1 int32
	var c2, c3, ai, bf, bg, bh, g, bi, bj, c4, bk, c5, bl, aj, c6, c7 int32
	var c8, bm, e, c9, da, db, ak, dc, bn, al, am, an, bo, bp, ao, dd int32
	var s, de, df, dg, bq, dh, br, di, bs, dj, bt, dk, dl, k int32
	var bu, bv, dm, dn, do, bw, bx, by, bz, bA, bB, dp, bC, bD, J, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, dq, bR, bS, dr int64
	var ds, dt, bT, bU, bV, bW, bX, bY, du, bZ, b0, K, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, dv, ce, cf, dw, dx, dy, cg int64
	var ch, ci, cj, ck, cl, dz, cm, cn, L, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, dA, cB int64
	_, _, _, _ = cG, cL, cW, da
	l = Fn12685(m, l2)
	a = m.M
	ap = l1 + 8
	cC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cC != 0 {
		goto g
	}
	if l3 != 0 {
		goto h
	}
	return 0
a:
	return k
b:
	de = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	df = Fn8243(m, de, l3, 8331)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = s << 2
	*(*int32)(unsafe.Add(a, uint32(dg+bq))) = df
	dh = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(dh+bq)))
	if br != 0 {
		goto i
	}
	return 0
g:
	cK = m.G0
	c = cK - 64
	m.G0 = c
	x = l0
j:
	ax = *(*int32)(unsafe.Add(a, uint32(x+516)))
	if ax != 0 {
		x = ax
		goto j
	}
	bR = *(*int64)(unsafe.Add(a, uint32(x+536)))
	bS = *(*int64)(unsafe.Add(a, uint32(x+544)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	ay = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ay
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bS ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bR ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bS ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bR ^ 8317987319222330741
	Q = l2 + l
	y = c + 48
	z = l2
k:
	if uint32(Q) <= uint32(z) {
		goto d
	}
	A = z
	az = Q - z
l:
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cL = base.B2i32(uint32(y) <= uint32(o))
	if uint32(y) <= uint32(o) {
		aC = A
		goto m
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o + aA
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(cM)
	aB = az + -1
	if aB != 0 {
		A = A + aA
		az = aB
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(cN) < uint32(y) {
		goto d
	}
	aC = Q
m:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ay
	dr = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dr + 8
	ds = *(*int64)(unsafe.Add(a, uint32(c)+24))
	dt = *(*int64)(unsafe.Add(a, uint32(c)+32))
	bT = *(*int64)(unsafe.Add(a, uint32(c)+40))
	bU = dt ^ bT
	bV = ds + bU
	bW = 16
	bX = bV ^ base.I64_rotl(bU, bW)
	bY = 21
	du = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	b0 = du + bZ
	K = 32
	b1 = bX + base.I64_rotl(b0, K)
	b2 = base.I64_rotl(bX, bY) ^ b1
	b3 = 13
	b4 = b0 ^ base.I64_rotl(bZ, b3)
	b5 = bV + b4
	b6 = b2 + base.I64_rotl(b5, K)
	b7 = 17
	b8 = b5 ^ base.I64_rotl(b4, b7)
	b9 = b1 + b8
	ca = b9 ^ base.I64_rotl(b8, b3)
	cb = b6 + ca
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cb ^ base.I64_rotl(ca, b7)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_rotl(cb, K)
	cc = b6 ^ base.I64_rotl(b2, bW)
	cd = cc + base.I64_rotl(b9, K)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_rotl(cc, bY) ^ cd
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cd ^ bT
	if uint32(y) <= uint32(o) {
		z = aC
		goto k
	}
d:
	dv = Fn8354(m, c+8)
	a = m.M
	m.G0 = c + 64
	B = base.I32_wrap_i64(dv)
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(ap)))
	aE = R + -1
	S = B & aE
	aF = *(*int32)(unsafe.Add(a, uint32(aD+S<<2)))
	if aF == 0 {
		aS = S
		goto n
	}
	aG = 0
	T = S
	U = aG
	V = aF
o:
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if l != 0 {
		goto p
	}
	aO = 0
q:
	if aO != 0 {
		goto r
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(W+l))))
	if cP == 0 {
		k = V
		goto a
	}
r:
	if U&255 != 0 {
		Z = U
		goto s
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	Z = int32(uint32(B&(aG-R))>>(uint(cQ+-1)%32))&int32(uint32(aE)>>2) | 1
s:
	aP = Z & 255
	if uint32(T) < uint32(aP) {
		goto t
	}
	aQ = 0
u:
	aa = aQ + (T - aP)
	aR = *(*int32)(unsafe.Add(a, uint32(aD+aa<<2)))
	if aR != 0 {
		T = aa
		U = Z
		V = aR
		goto o
	}
	aS = aa
n:
	q = 0
	if l3 == q {
		k = q
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if int32(uint32(cR)>>(uint(aT+-1)%32)) == 0 {
		s = aS
		goto b
	}
	aU = aT + 1
	i = aU & 255
	if 31 < uint32(i) {
		k = q
		goto a
	}
	if 29 < uint32(i) {
		k = q
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ab = int32(4) << (uint(i) % 32)
	f = Fn8243(m, cS, ab, 8300)
	a = m.M
	if f == 0 {
		k = q
		goto a
	}
	j = int32(1) << (uint(i) % 32)
	if ab == 0 {
		goto v
	}
	base.MemoryFill(m, f, int32(0), ab)
v:
	E = int32(int64(j) + int64(int32(-1)))
	aV = l1 + 8
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW == 0 {
		goto w
	}
	aX = 0
	aY = aW
	ac = aX
x:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = ac << 2
	a0 = *(*int32)(unsafe.Add(a, uint32(cT+aZ)))
	if a0 == 0 {
		ai = aY
		goto y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(a0)))
	cU = Fn12685(m, ad)
	a = m.M
	cV = m.G0
	d = cV - 64
	m.G0 = d
	F = l0
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(F+516)))
	if a1 != 0 {
		F = a1
		goto z
	}
	ce = *(*int64)(unsafe.Add(a, uint32(F+536)))
	cf = *(*int64)(unsafe.Add(a, uint32(F+544)))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 0
	a2 = d + 40
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a2
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cf ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ce ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cf ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ce ^ 8317987319222330741
	ae = ad + cU
	G = d + 48
	H = ad
A:
	if uint32(ae) <= uint32(H) {
		goto e
	}
	I = H
	a3 = ae - H
B:
	r = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cW = base.B2i32(uint32(G) <= uint32(r))
	if uint32(G) <= uint32(r) {
		a6 = I
		goto C
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = r + a4
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(cX)
	a5 = a3 + -1
	if a5 != 0 {
		I = I + a4
		a3 = a5
		goto B
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if uint32(cY) < uint32(G) {
		goto e
	}
	a6 = ae
C:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a2
	dw = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = dw + 8
	dx = *(*int64)(unsafe.Add(a, uint32(d)+24))
	dy = *(*int64)(unsafe.Add(a, uint32(d)+32))
	cg = *(*int64)(unsafe.Add(a, uint32(d)+40))
	ch = dy ^ cg
	ci = dx + ch
	cj = 16
	ck = ci ^ base.I64_rotl(ch, cj)
	cl = 21
	dz = *(*int64)(unsafe.Add(a, uint32(d)+8))
	cm = *(*int64)(unsafe.Add(a, uint32(d)+16))
	cn = dz + cm
	L = 32
	co = ck + base.I64_rotl(cn, L)
	cp = base.I64_rotl(ck, cl) ^ co
	cq = 13
	cr = cn ^ base.I64_rotl(cm, cq)
	cs = ci + cr
	ct = cp + base.I64_rotl(cs, L)
	cu = 17
	cv = cs ^ base.I64_rotl(cr, cu)
	cw = co + cv
	cx = cw ^ base.I64_rotl(cv, cq)
	cy = ct + cx
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cy ^ base.I64_rotl(cx, cu)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_rotl(cy, L)
	cz = ct ^ base.I64_rotl(cp, cj)
	cA = cz + base.I64_rotl(cw, L)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = base.I64_rotl(cz, cl) ^ cA
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cA ^ cg
	if uint32(G) <= uint32(r) {
		H = a6
		goto A
	}
e:
	dA = Fn8354(m, d+8)
	a = m.M
	m.G0 = d + 64
	a7 = base.I32_wrap_i64(dA)
	a8 = a7 & E
	a9 = f + a8<<2
	cZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cZ == 0 {
		be = a9
		goto D
	}
	af = a8
	ag = 0
E:
	if ag&255 != 0 {
		goto F
	}
	ah = int32(uint32(a7&(aX-j))>>(uint(i+-1)%32))&int32(uint32(E)>>2) | 1
G:
	ba = ah & 255
	if uint32(af) < uint32(ba) {
		goto H
	}
	bb = 0
I:
	bc = bb + (af - ba)
	bd = f + bc<<2
	c0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if c0 != 0 {
		af = bc
		ag = ah
		goto E
	}
	be = bd
D:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+aZ)))
	*(*int32)(unsafe.Add(a, uint32(be))) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	ai = c3
y:
	bf = ac + 1
	if uint32(bf) < uint32(ai) {
		aY = ai
		ac = bf
		goto x
	}
w:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bg == 0 {
		goto J
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	g = bh
K:
	bi = *(*int32)(unsafe.Add(a, uint32(g+516)))
	if bi != 0 {
		g = bi
		goto K
	}
	bj = g + 592
	c4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = bg + -8
	c5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = c5 + 8
	aj = c4 - bl
	*(*int32)(unsafe.Add(a, uint32(bj))) = aj
	c6 = *(*int32)(unsafe.Add(a, uint32(g+600)))
	if !(uint32(c6) < 2) {
		c7 = *(*int32)(unsafe.Add(a, uint32(g+596)))
		c8 = m.G0
		bm = 48
		e = c8 - bm
		m.G0 = e
		cB = *(*int64)(unsafe.Add(a, uint32(g+560)))
		*(*int32)(unsafe.Add(a, uint32(e+40))) = 8317
		*(*int32)(unsafe.Add(a, uint32(e+28))) = c7
		*(*int32)(unsafe.Add(a, uint32(e+24))) = aj
		*(*int32)(unsafe.Add(a, uint32(e+20))) = bl
		*(*int32)(unsafe.Add(a, uint32(e+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(e+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(aj), base.F32_convert_i64_u(cB)))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = cB
		*(*int32)(unsafe.Add(a, uint32(e))) = g
		c9 = *(*int32)(unsafe.Add(a, _consts[67]))
		da = Fn12634(m, c9, 17058643, e)
		a = m.M
		m.G0 = e + bm
	}
	db = *(*int32)(unsafe.Add(a, uint32(bh+20)))
	m.T0[db].(func(*base.Module, int32))(m, bk)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = j
	*(*uint8)(unsafe.Add(a, uint32(l1+4))) = uint8(aU)
	ak = E & B
	dc = *(*int32)(unsafe.Add(a, uint32(f+ak<<2)))
	if dc == 0 {
		s = ak
		goto b
	}
	bn = 0
	al = ak
	am = bn
L:
	if am&255 != 0 {
		goto M
	}
	an = int32(uint32(B&(bn-j))>>(uint(i+-1)%32))&int32(uint32(E)>>2) | 1
N:
	bo = an & 255
	if uint32(al) < uint32(bo) {
		goto O
	}
	bp = 0
P:
	ao = bp + (al - bo)
	dd = *(*int32)(unsafe.Add(a, uint32(f+ao<<2)))
	if dd != 0 {
		al = ao
		am = an
		goto L
	}
	s = ao
	goto b
h:
	N = l1 + 8
	*(*int32)(unsafe.Add(a, uint32(N))) = 64
	cD = 6
	*(*uint8)(unsafe.Add(a, uint32(l1+4))) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	O = Fn8243(m, cE, 256, 8260)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	if O == 0 {
		aq = 0
		*(*int32)(unsafe.Add(a, uint32(N))) = aq
		return aq
	}
	base.MemoryFill(m, O, int32(0), int32(256))
	cF = m.G0
	b = cF - 64
	m.G0 = b
	t = l0
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(t+516)))
	if ar != 0 {
		t = ar
		goto Q
	}
	bu = *(*int64)(unsafe.Add(a, uint32(t+536)))
	bv = *(*int64)(unsafe.Add(a, uint32(t+544)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	as = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bu ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu ^ 8317987319222330741
	P = l2 + l
	u = b + 48
	v = l2
R:
	if uint32(P) <= uint32(v) {
		goto f
	}
	w = v
	at = P - v
S:
	n = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cG = base.B2i32(uint32(u) <= uint32(n))
	if uint32(u) <= uint32(n) {
		aw = w
		goto T
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	au = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n + au
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(cH)
	av = at + -1
	if av != 0 {
		w = w + au
		at = av
		goto S
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(cI) < uint32(u) {
		goto f
	}
	aw = P
T:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	dm = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dm + 8
	dn = *(*int64)(unsafe.Add(a, uint32(b)+24))
	do = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bx = do ^ bw
	by = dn + bx
	bz = 16
	bA = by ^ base.I64_rotl(bx, bz)
	bB = 21
	dp = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bD = dp + bC
	J = 32
	bE = bA + base.I64_rotl(bD, J)
	bF = base.I64_rotl(bA, bB) ^ bE
	bG = 13
	bH = bD ^ base.I64_rotl(bC, bG)
	bI = by + bH
	bJ = bF + base.I64_rotl(bI, J)
	bK = 17
	bL = bI ^ base.I64_rotl(bH, bK)
	bM = bE + bL
	bN = bM ^ base.I64_rotl(bL, bG)
	bO = bJ + bN
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO ^ base.I64_rotl(bN, bK)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(bO, J)
	bP = bJ ^ base.I64_rotl(bF, bz)
	bQ = bP + base.I64_rotl(bM, J)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_rotl(bP, bB) ^ bQ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ ^ bw
	if uint32(u) <= uint32(n) {
		v = aw
		goto R
	}
f:
	dq = Fn8354(m, b+8)
	a = m.M
	m.G0 = b + 64
	cJ = *(*int32)(unsafe.Add(a, uint32(N)))
	s = base.I32_wrap_i64(dq) & (cJ + -1)
	goto b
p:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aH != 0 {
		goto U
	}
	aM = W
	aN = 0
V:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	aO = aN - cO
	goto q
U:
	X = l2 + 1
	h = W
	Y = l + -1
	p = aH
W:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p&255 != aI {
		C = h
		D = p
		goto c
	}
	if aI == 0 {
		C = h
		D = p
		goto c
	}
	if Y == 0 {
		C = h
		D = p
		goto c
	}
	aJ = 1
	aK = h + aJ
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aL != 0 {
		X = X + aJ
		h = aK
		Y = Y + -1
		p = aL
		goto W
	}
	C = aK
	D = 0
c:
	aM = C
	aN = D & 255
	goto V
t:
	aQ = R
	goto u
F:
	ah = ag
	goto G
H:
	bb = j
	goto I
M:
	an = am
	goto N
O:
	bp = j
	goto P
i:
	if l3 == 0 {
		goto X
	}
	base.MemoryFill(m, br, int32(0), l3)
X:
	di = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = di + s<<2
	dj = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = l2
	bt = l1 + 12
	dk = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = dk + 1
	dl = *(*int32)(unsafe.Add(a, uint32(bs)))
	k = dl
	goto a
}
func Fn8262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, D, E, F, am, r, G, H, I, J, f, k, K, an, i int32
	var j, ao, s, L, N, ap, t, c, O, P, Q, aq, R, S, T, U int32
	var V, W, ar, as, e, g, X, at, au, av, h, Y, Z, aw, u, ax int32
	var ay, v, az, w, l, x, aa, aA, y, ab, n, aB, ac, aC, o, z int32
	var aD, aE, ad, aF, d int32
	var ae, af, ag, A, ah, aG, B, p, C, q int64
	var ai, aH, aj, ak float32
	_, _, _ = aq, av, az
	al = m.G0
	b = al - 48
	m.G0 = b
	D = l0 + 308
	*(*int32)(unsafe.Add(a, uint32(D))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	E = l0 + 164
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	r = m.T0[am].(func(*base.Module, int32, int32, int32, int32) int32)(m, F, l1, l2, b+40)
	a = m.M
	G = l0 + 312
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if 1 <= r {
		goto e
	}
	o = r
	z = l1
f:
	if o == 0 {
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	if aD&255 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	d = 0
a:
	m.G0 = b + 48
	return d
e:
	I = l1
	J = r
	f = H
	k = l1
g:
	switch J + -12 {
	case 0:
		goto h
	default:
		l = f
		x = k
	case 2:
		goto i
	case 17:
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(D))) = l
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	y = m.T0[aA].(func(*base.Module, int32, int32, int32, int32) int32)(m, aa, l, l2, b+40)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(G))) = ab
	if y < 1 {
		o = y
		z = x
		goto f
	}
	I = l
	J = y
	f = ab
	k = x
	goto g
c:
	if n == 0 {
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	if aB&255 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	d = 0
	goto a
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	l = w
	x = w
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	d = 2
	goto a
i:
	c = l0
	O = -1
m:
	P = O + 1
	Q = *(*int32)(unsafe.Add(a, uint32(c+516)))
	if Q != 0 {
		c = Q
		O = P
		goto m
	}
	aq = base.B2i32(l0 == c)
	if l0 == c {
		goto n
	}
	R = 568
o:
	ae = *(*int64)(unsafe.Add(a, uint32(c+R)))
	S = f - k
	af = base.I64_extend_i32_s(S)
	if uint64(af^-1) < uint64(ae) {
		goto p
	}
	T = c + 560
	U = c + 568
	if l0 == c {
		goto q
	}
	V = U
r:
	*(*int64)(unsafe.Add(a, uint32(V))) = ae + af
	ag = *(*int64)(unsafe.Add(a, uint32(U)))
	A = *(*int64)(unsafe.Add(a, uint32(T)))
	ah = ag + A
	if A == 0 {
		goto s
	}
	ai = base.F32_div(base.F32_convert_i64_u(ah), base.F32_convert_i64_u(A))
t:
	aG = *(*int64)(unsafe.Add(a, uint32(c+584)))
	if uint64(ah) < uint64(aG) {
		W = 0
		goto u
	}
	aH = *(*float32)(unsafe.Add(a, uint32(c+580)))
	W = base.F32_le(ai, aH) ^ 1
u:
	ar = *(*int32)(unsafe.Add(a, uint32(c+576)))
	if uint32(ar) < 2 {
		goto v
	}
	as = m.G0
	e = as - 48
	m.G0 = e
	g = c
w:
	X = *(*int32)(unsafe.Add(a, uint32(g+516)))
	if X != 0 {
		g = X
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(g+576)))
	if at == 0 {
		goto x
	}
	B = *(*int64)(unsafe.Add(a, uint32(g+568)))
	p = *(*int64)(unsafe.Add(a, uint32(g+560)))
	if p == 0 {
		goto y
	}
	aj = base.F32_div(base.F32_convert_i64_u(B+p), base.F32_convert_i64_u(p))
z:
	*(*int32)(unsafe.Add(a, uint32(e+32))) = 17063712
	*(*float64)(unsafe.Add(a, uint32(e+24))) = base.F64_promote_f32(aj)
	*(*int64)(unsafe.Add(a, uint32(e+16))) = B
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	au = *(*int32)(unsafe.Add(a, _consts[67]))
	av = Fn12634(m, au, 16856936, e)
	a = m.M
x:
	m.G0 = e + 48
	Fn8346(m, c, P, k, f, S, 5357, 0)
	a = m.M
v:
	if W == 0 {
		goto l
	}
p:
	h = l0
A:
	Y = *(*int32)(unsafe.Add(a, uint32(h+516)))
	if Y != 0 {
		h = Y
		goto A
	}
	Z = 43
	aw = *(*int32)(unsafe.Add(a, uint32(h+576)))
	if aw == 0 {
		d = Z
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(h+568)))
	q = *(*int64)(unsafe.Add(a, uint32(h+560)))
	if q == 0 {
		goto B
	}
	ak = base.F32_div(base.F32_convert_i64_u(C+q), base.F32_convert_i64_u(q))
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 17056240
	*(*float64)(unsafe.Add(a, uint32(b+24))) = base.F64_promote_f32(ak)
	u = 16
	*(*int64)(unsafe.Add(a, uint32(b+u))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	ax = *(*int32)(unsafe.Add(a, _consts[67]))
	ay = m.G0
	v = ay - u
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = b
	az = Fn12717(m, ax, 16856936, b)
	a = m.M
	m.G0 = v + u
	d = Z
	goto a
h:
	K = Fn8329(m, l0, 0, I, f)
	a = m.M
	if K != 0 {
		d = K
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+520)))
	if an == 2 {
		d = 35
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4466
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	s = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, i, l2, b+44)
	a = m.M
	if s < 1 {
		n = s
		goto c
	}
	L = s
D:
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if L == 29 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	t = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, N, l2, b+44)
	a = m.M
	if t < 1 {
		n = t
		goto c
	}
	L = t
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l3))) = N
	d = 2
	goto a
n:
	R = 560
	goto o
q:
	V = T
	goto r
s:
	ai = base.F32_div(base.F32_convert_i64_u(ag+22), float32(22))
	goto t
y:
	aj = base.F32_div(base.F32_convert_i64_u(B+22), float32(22))
	goto z
B:
	ak = base.F32_div(base.F32_convert_i64_u(C+22), float32(22))
	goto C
d:
	if !(-3 < n) {
		ac = 0
		aC = Fn8335(m, l0, j, i, l2, ac, ac)
		a = m.M
		d = aC
		goto a
	}
	d = 4 - n
	goto a
b:
	if !(uint32(o+2) < 3) {
		aE = *(*int32)(unsafe.Add(a, uint32(l0+164)))
		ad = 0
		aF = Fn8335(m, l0, aE, z, l2, ad, ad)
		a = m.M
		d = aF
		goto a
	}
	d = 4 - o
	goto a
}
func Fn8753(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, ac, b, g, h, ad, ae, s, c, t, u, v, w, x, p, y int32
	var af, z, ag, e, ah, ai, aj, ak, i, al, am, an, ao, j, A, d int32
	var ap, q, B, C, f, aq, ar, as, D, at, E, au, F, k, l, G int32
	var H, I, J, K, L, N, O, n, o, P, Q, R, S, T, U, V int32
	var W, r, X, Y, Z, aa int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	_ = am
	ab = 0
	ac = m.G0
	b = ac - 112
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	if h == ab {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52]))) = ae + -1
	Fn2197(m, h)
	a = m.M
	c = h
n:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	p = c + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = p
	y = c + -4
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | af&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = t
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = t
	z = u + 3824
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	e = c
o:
	if e == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if ah == 3 {
		goto h
	}
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	switch ai {
	default:
	case 2:
		goto q
	case 3:
		goto h
	}
	aj = 0
	ak = 2
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(ak)
	i = Fn12722(m, 112)
	a = m.M
	if i == aj {
		goto r
	}
	al = 32
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	am = 0
	an = 3
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(an)
	*(*int32)(unsafe.Add(a, _consts[100])) = i
h:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	j = b + 36
c:
	Fn8847(m, b+24, b+8)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A == 2 {
		goto s
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if A&1 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ap = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ap
	aw = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ay
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	if Y != 0 {
		goto i
	}
	Fn2144(m, r)
	a = m.M
i:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
e:
	m.G0 = b + 112
	return
p:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	s = Fn4220(m, 20190240)
	a = m.M
	if s != 0 {
		c = s
		goto n
	}
	Fn1777(m, 20193444)
	a = m.M
	e = 0
	goto o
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
t:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	Fn8830(m, b+72, b+64, l2)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq != 1 {
		goto u
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
b:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto j
	}
	Fn2144(m, d)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
	goto d
s:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto k
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = C
	if C != 0 {
		goto k
	}
	Fn2144(m, q)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto e
a:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto l
	}
	Fn2144(m, d)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
v:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = D
	o = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = E
	if o == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto f
	}
	Fn2144(m, o)
	a = m.M
f:
	if n == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto a
	}
	Fn2144(m, n)
	a = m.M
	goto a
u:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar != 1 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+80))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = at
	E = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = as
	au = *(*int32)(unsafe.Add(a, _consts[100]))
	F = au + 8
	Fn8832(m, b+72, b+4, b+64, F, b+68, F, l2)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if aD != 1 {
		goto v
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	k = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = E
	l = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = D
	if k == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto g
	}
	Fn2144(m, k)
	a = m.M
g:
	if l == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
	goto b
}
func Fn8890(m *base.Module, l0 int32) int32 {
	a := m.M
	var ao, b, v, ap, aq, ar, as, n, w, D, at, E, F, G, H, I int32
	var J, au, x, y, K, L, N, av, aw, z, O, h, ax, ay, P, Q int32
	var R, i, az, aA, S, T, U, j, aB, aC, V, W, X, k, aD, aE int32
	var Y, Z, aa, l, aF, aG, ab, ac, aH, aI, ad, o, aJ, aK, aL, aM int32
	var e, ae, af, aN, aO, aP, aQ, aR, aS, p, aT, f, q, ag, r, ah int32
	var aU, ai, c, aV, s, aW, aX, aY, A, t, aZ, a0, aj, u, ak, al int32
	var a1, g, a2, a3, a4, B, a5, d, C, am, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, an int64
	_, _ = at, a6
	ao = m.G0
	b = ao - 112
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, _consts[101]))
	if v <= -1 {
		goto m
	}
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = v + 1
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if aq == ap {
		goto n
	}
	ar = 0
	as = m.G0
	n = as - 16
	m.G0 = n
	w = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if w == 1 {
		goto o
	}
	D = w
p:
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(D)
	if w != 1 {
		goto f
	}
	at = 0
	E = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	F = 1
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(E)
	if E == F {
		goto q
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[106]))
	if H == G {
		goto r
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[107]))
	au = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, _consts[108])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[106])) = I
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(I)
	x = G
s:
	y = *(*int32)(unsafe.Add(a, uint32(J+x)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto h
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = L
	if L != 0 {
		goto h
	}
	Fn2144(m, y)
	a = m.M
h:
	N = x + 4
	if H<<2 != N {
		x = N
		goto s
	}
	if au == 0 {
		goto f
	}
	Fn12725(m, J)
	a = m.M
f:
	m.G0 = n + 16
n:
	aw = Fn8891(m, l0, 4656)
	a = m.M
	if aw != 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if z != 0 {
		goto u
	}
	O = -1
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = O
	if z != 0 {
		goto w
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if h == 0 {
		goto a
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[101]))
	if ax < ay {
		goto x
	}
	Fn8601(m, h)
	a = m.M
a:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = R
	i = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if i == R {
		goto b
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[101]))
	if az < aA {
		goto y
	}
	Fn8601(m, i)
	a = m.M
b:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = U
	j = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if j == U {
		goto c
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[101]))
	if aB < aC {
		goto z
	}
	Fn8601(m, j)
	a = m.M
c:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = X
	k = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if k == X {
		goto d
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[101]))
	if aD < aE {
		goto A
	}
	Fn8601(m, k)
	a = m.M
d:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = aa
	l = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if l == aa {
		goto e
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[101]))
	if aF < aG {
		goto B
	}
	Fn8601(m, l)
	a = m.M
e:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = C
	am = C
C:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = a7 + -1
	m.G0 = b + 112
	return am
D:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	a5 = m.G0
	d = a5 - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 111
	an = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(an)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(an)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a4 = m.G0
	B = a4 - 16
	m.G0 = B
	if v != -1 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, B+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	D = ar
	goto p
r:
	av = 0
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(av)
	goto f
q:
	Fn10203(m, n+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	am = -1
	goto C
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(t+12)))
	Fn8567(m, A, a2, a3)
	a = m.M
	goto i
H:
	a1 = m.G0
	g = a1 - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(g))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(g)
	Fn8594(m, 16780778, g+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if A != 0 {
		goto G
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = a0 + 88
	u = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = t
	if u == aZ {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto g
	}
	Fn2144(m, u)
	a = m.M
g:
	goto i
k:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aW != 1 {
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	A = aY
	t = aX
	goto j
I:
	r = b + 8
	ah = 0
	aU = m.G0
	ai = 48
	c = aU - ai
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ah)
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aV)
	Fn11411(m, c+36, c+47)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = bd
	m.G0 = c + ai
	s = b + 48
	be = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = bh
	goto k
J:
	f = b + 48
	q = Fn12722(m, 8)
	a = m.M
	if q != 0 {
		goto K
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	aR = Fn8815(m, b, 19766309, 16)
	a = m.M
	if aR != 0 {
		goto E
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	p = Fn12723(m, 12)
	a = m.M
	if p == 0 {
		goto D
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aT
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(p))) = a9
	A = p
	t = 19765380
	goto j
t:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = aI + 88
	o = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aH
	if o == 0 {
		goto J
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, _consts[103]))
	if aK == 2 {
		goto L
	}
	aL = 0
	aM = m.G0
	e = aM - 16
	m.G0 = e
	ae = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = aL
	af = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 111
	aN = *(*int32)(unsafe.Add(a, _consts[103]))
	if aN != 2 {
		goto M
	}
	Fn4273(m, af)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = ae
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if aP == aO {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = e + 16
L:
	aQ = *(*int32)(unsafe.Add(a, _consts[104]))
	if aJ != aQ {
		goto I
	}
	Fn8570(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	O = z
	goto v
x:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
y:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto b
	}
	Fn2144(m, i)
	a = m.M
	goto b
z:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
	goto c
A:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
	goto d
B:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto e
	}
	Fn2144(m, l)
	a = m.M
	goto e
M:
	Fn11406(m, e+4)
	a = m.M
	goto l
K:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(q))) = 19765396
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ag)
	goto k
F:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9462(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, R, b, S, T, q, U, V, f, r, s, W, X, Y, Z, t int32
	var d, u, aa, v, ab, c, w, k, ac, l, ad, ae, af, n, ag, x int32
	var y, z, ah, h, o, ai, aj, A, ak, al, am, B, C, an, ao, ap int32
	var aq, ar, D, E, as, at, au, p, F, av, G, H, I, aw, e, ax int32
	var ay, az, J, aA, aB, g, K, L, aC, aD, aE, aF, N, aG, O, j int32
	var P, aH, i, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7 int64
	_, _ = Q, ax
	Q = 0
	R = m.G0
	b = R - 64
	m.G0 = b
	aJ = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aJ
	S = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 63
	if S == 2 {
		t = 20511388
		goto j
	}
	T = 20511384
	q = b + 48
	U = 0
	V = m.G0
	f = V - 32
	m.G0 = f
	r = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = U
	s = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = r
	W = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	aK = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aK
	X = *(*int32)(unsafe.Add(a, _consts[110]))
	if X != 2 {
		goto k
	}
	Fn4273(m, s)
	a = m.M
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = r
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if Z == Y {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = f + 32
	t = 20511388
j:
	d = b + 8
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	v = 0
	ab = m.G0
	c = ab - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v
	w = Fn1799(m, u, aa, c+44)
	a = m.M
	if w < v {
		goto l
	}
	if w == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn8810(m, c, k)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac == 0 {
		goto n
	}
	aL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aO
	x = 1
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto a
	}
	Fn2144(m, k)
	a = m.M
a:
	m.G0 = c + 96
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ah != 1 {
		goto p
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
b:
	m.G0 = b + 64
	return
k:
	Fn8670(m, T, f+8)
	a = m.M
	goto g
q:
	Fn8570(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ag
	aT = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = aT
	x = 0
	goto o
m:
	*(*int64)(unsafe.Add(a, uint32(d))) = -4294967296
	goto a
l:
	l = Fn4125(m)
	a = m.M
	if l == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ae = *(*int32)(unsafe.Add(a, _consts[103]))
	if ae == 2 {
		goto s
	}
	Fn8564(m, c+95)
	a = m.M
s:
	af = *(*int32)(unsafe.Add(a, _consts[104]))
	if ad == af {
		goto q
	}
	Fn8565(m, c+56, l)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	n = c + 56
	aP = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aS
	goto a
r:
	Fn8566(m, c+56)
	a = m.M
	goto t
u:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == -1 {
		e = 0
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch ai + -3 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
h:
	p = Fn12723(m, 8)
	a = m.M
	if p == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 56
	*(*int32)(unsafe.Add(a, uint32(p))) = 19607976
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(F)
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if o == 0 {
		goto b
	}
e:
	Fn12726(m, h)
	a = m.M
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	ax = 0
	a2 = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = a2
	ay = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 63
	if ay == 2 {
		N = 20511404
		goto z
	}
	az = 20511400
	J = b + 48
	aA = 0
	aB = m.G0
	g = aB - 32
	m.G0 = g
	K = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = aA
	L = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = K
	aC = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aC
	a3 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a3
	aD = *(*int32)(unsafe.Add(a, _consts[112]))
	if aD != 2 {
		goto A
	}
	Fn4273(m, L)
	a = m.M
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = K
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if aF == aE {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = g + 32
	N = 20511404
z:
	Fn9350(m, b+8, u, N)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aG == 0 {
		goto B
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if e == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + -1
	if O != 1 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn8868(m, j+8)
	a = m.M
	if j == -1 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = P + -1
	if P != 1 {
		goto d
	}
	Fn12725(m, j)
	a = m.M
d:
	if uint32(o+-1) <= 4294967293 {
		goto e
	}
	goto b
x:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	if I < 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	e = aw
	goto c
D:
	Fn9436(m, b+8, l2)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if av != 1 {
		goto C
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	goto y
w:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if at^1634692198|(au^116) == 0 {
		goto D
	}
	goto h
v:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	A = h + 2
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if (aj^28265|(ak^116))&65535 != 0 {
		goto E
	}
	al = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if al == 3 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 20505784
	Fn9434(m, 20505788, b+8)
	a = m.M
F:
	am = 0
	B = *(*int32)(unsafe.Add(a, _consts[114]))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
	if C < am {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, _consts[114]))
	e = an
	goto c
E:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if (ao^29811|(ap^114))&65535 != 0 {
		goto h
	}
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if aq == 3 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 20504608
	Fn9434(m, 20504612, b+8)
	a = m.M
G:
	ar = 0
	D = *(*int32)(unsafe.Add(a, _consts[116]))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E + 1
	if E < ar {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, _consts[116]))
	e = as
	goto c
A:
	Fn8670(m, az, g+8)
	a = m.M
	goto i
B:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = Fn12723(m, 112)
	a = m.M
	if i == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aH
	aI = 43
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(aI)
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if 4294967293 < uint32(o+-1) {
		goto b
	}
	goto e
	goto e
}
func Fn9702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aN, b, G, aO, aP, O, aQ, aR, aS, e, H, aT, f, I, aU, aV int32
	var aW, P, Q, h, aX, R, S, aY, T, aZ, U, V, a0, W, X, Y int32
	var a1, q, Z, aa, ab, u, v, r, a2, ac, a3, a4, ad, i, a5, a6 int32
	var a7, a8, j, ae, af, a9, ba, bb, bc, w, ag, bd, ah, c, be, k int32
	var x, ai, aj, ak, l, al, J, bf, s, y, z, bg, am, an, ao, g int32
	var ap, aq, bh, A, ar, bi, bj, bk, bl, as, B, bm, bn, bo, bp, n int32
	var at, au, bq, br, bs, bt, av, aw, o, ax, K, bu, t, C, D, bv int32
	var ay, az, aA, E, aB, bw, aC, d, bx, p, L, by, F, bz, aD, bA int32
	var bB, bC, aE, aF, aG, aH, aI, aJ, aK int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, aL, bL, bM, bN, bO, bP, aM, bQ int64
	var bR, bS, bT, bU, bV, N, bW int64
	_ = a0
	aN = m.G0
	b = aN - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19592047
	if l1 == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if -1 < l3 {
		goto p
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn4116(m, aP, 16907809)
	a = m.M
	e = aO
c:
	if e == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	H = b + 144
	aT = m.G0
	f = aT - 16
	m.G0 = f
	I = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if I == 20193232 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(I+84)))
	if aU&536870912 != 0 {
		goto d
	}
	aV = Fn2627(m, I, 20193232)
	a = m.M
	if aV != 0 {
		goto d
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	r = -1
g:
	m.G0 = f + 16
	if r < 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if r != 0 {
		goto s
	}
	ac = 0
t:
	g = ac
h:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
i:
	if 0 <= r {
		goto u
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 160
	return
v:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8570(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aL = base.I64_extend_i32_u(int32(4606)) << 32
	aj = 8
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL | base.I64_extend_i32_u(b+aj)
	ak = 16
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL | base.I64_extend_i32_u(b+ak)
	l = l0 + aj
	al = 16787275
	J = b + 56
	bf = m.G0
	s = bf - ak
	m.G0 = s
	if J&1 == 0 {
		goto x
	}
	y = Fn12722(m, 8)
	a = m.M
	if y == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = al
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = int32(uint32(J) >> 1)
	am = 19578072
	an = y
z:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ao)
	m.G0 = s + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
p:
	if l2 != 0 {
		O = 0
		aQ = Fn3050(m, l2, l3, 1, O, O)
		a = m.M
		e = aQ
		goto c
	}
	if l3 == 0 {
		e = 20275416
		goto c
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn4116(m, aS, 16907861)
	a = m.M
	e = aR
	goto c
r:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = a4 + 88
	i = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = a3
	if i == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a6 = *(*int32)(unsafe.Add(a, _consts[103]))
	if a6 == 2 {
		goto B
	}
	a7 = 0
	a8 = m.G0
	j = a8 - 16
	m.G0 = j
	ae = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = a7
	af = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 159
	a9 = *(*int32)(unsafe.Add(a, _consts[103]))
	if a9 != 2 {
		goto C
	}
	Fn4273(m, af)
	a = m.M
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = ae
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if bb == ba {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = j + 16
B:
	bc = *(*int32)(unsafe.Add(a, _consts[104]))
	if a5 == bc {
		goto w
	}
	w = b + 64
	ag = 0
	bd = m.G0
	ah = 48
	c = bd - ah
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ag)
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(be)
	Fn11411(m, c+36, c+47)
	a = m.M
	bD = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = bG
	m.G0 = c + ah
	bH = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bK
	g = i
	goto h
d:
	aW = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aW != 20225472 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if P != -1 {
		Y = P
		goto k
	}
D:
	Q = Fn2165(m, e)
	a = m.M
	if Q != -1 {
		Y = Q
		goto k
	}
	h = Fn4125(m)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(h+4)))
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	if aX == R {
		goto E
	}
	Fn4105(m, h)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	r = -1
	goto g
k:
	a1 = Fn1781(m, G, e, Y, f+12)
	a = m.M
	if a1 != -3 {
		goto F
	}
	u = 0
	v = -1
f:
	*(*int32)(unsafe.Add(a, uint32(H))) = u
	r = v
	goto g
E:
	S = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if S != 20193232 {
		goto G
	}
	U = 17036955
	V = R
H:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	a0 = Fn4103(m, V, U, f)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto e
	}
	Fn2144(m, h)
	a = m.M
	goto e
G:
	aY = Fn2627(m, S, 20193232)
	a = m.M
	if aY != 0 {
		goto I
	}
	T = 17036996
J:
	aZ = *(*int32)(unsafe.Add(a, _consts[10]))
	U = T
	V = aZ
	goto H
I:
	T = 17036955
	goto J
F:
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q == 0 {
		Z = 0
		u = Z
		v = Z
		goto f
	}
	aa = 1
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		u = q
		v = aa
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 1
	u = q
	v = aa
	goto f
s:
	ac = a2
	goto t
A:
	k = b + 24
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
C:
	Fn11406(m, j+4)
	a = m.M
	goto j
L:
	g = i
	goto h
K:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(x))) = 19765396
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ai)
	goto L
M:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8591(m, s+4, al, J)
	a = m.M
	z = Fn12722(m, 12)
	a = m.M
	if z == 0 {
		goto M
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bg
	bL = *(*int64)(unsafe.Add(a, uint32(s)+4))
	*(*int64)(unsafe.Add(a, uint32(z))) = bL
	am = 19577000
	an = z
	goto z
u:
	if g == 0 {
		goto N
	}
	bh = m.G0
	A = bh - 16
	m.G0 = A
	ar = Fn1653(m, g, A+12)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bi == 0 {
		goto O
	}
	bj = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bj, 16900847)
	a = m.M
O:
	m.G0 = A + 16
	if ar != -1 {
		goto l
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	as = bl + 88
	B = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bk
	if B == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bn = *(*int32)(unsafe.Add(a, _consts[103]))
	if bn == 2 {
		goto P
	}
	bo = 0
	bp = m.G0
	n = bp - 16
	m.G0 = n
	at = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = bo
	au = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b + 159
	bq = *(*int32)(unsafe.Add(a, _consts[103]))
	if bq != 2 {
		goto Q
	}
	Fn4273(m, au)
	a = m.M
	br = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = at
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if bs == br {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = n + 16
P:
	bt = *(*int32)(unsafe.Add(a, _consts[104]))
	if bm != bt {
		goto R
	}
	Fn8570(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ar
	aI = 0
	goto n
R:
	E = b + 112
	aB = 0
	bw = m.G0
	aC = 48
	d = bw - aC
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aB)
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bx)
	Fn11411(m, d+36, d+47)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(E))) = bU
	m.G0 = d + aC
	p = *(*int32)(unsafe.Add(a, uint32(b)+136))
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	by = *(*int32)(unsafe.Add(a, uint32(b)+128))
	m.T0[l4].(func(*base.Module, int32))(m, b)
	a = m.M
	bV = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bV
	N = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N | base.I64_extend_i32_u(b+96)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N | base.I64_extend_i32_u(b+16)
	Fn8591(m, b+144, 16779125, b+56)
	a = m.M
	F = Fn12723(m, 12)
	a = m.M
	if F == 0 {
		goto v
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bz
	bW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(F))) = bW
	if by == 0 {
		goto b
	}
	if L == 0 {
		goto S
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if aD == 0 {
		goto T
	}
	m.T0[aD].(func(*base.Module, int32))(m, L)
	a = m.M
T:
	bA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bA != 0 {
		Fn12726(m, L)
		a = m.M
	}
b:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = F
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aG)
	aI = aH
	goto n
N:
	aM = base.I64_extend_i32_u(int32(4606)) << 32
	av = 8
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM | base.I64_extend_i32_u(b+av)
	aw = 16
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM | base.I64_extend_i32_u(b+aw)
	o = l0 + av
	ax = 16787275
	K = b + 56
	bu = m.G0
	t = bu - aw
	m.G0 = t
	if K&1 == 0 {
		goto U
	}
	C = Fn12722(m, 8)
	a = m.M
	if C == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ax
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = int32(uint32(K) >> 1)
	ay = 19578072
	az = C
W:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+28)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aA)
	m.G0 = t + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
Q:
	Fn11406(m, n+4)
	a = m.M
	goto m
X:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn8591(m, t+4, ax, K)
	a = m.M
	D = Fn12722(m, 12)
	a = m.M
	if D == 0 {
		goto X
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bv
	bQ = *(*int64)(unsafe.Add(a, uint32(t)+4))
	*(*int64)(unsafe.Add(a, uint32(D))) = bQ
	ay = 19577000
	az = D
	goto W
S:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[101]))
	if !(bB < bC) {
		Fn8601(m, p)
		a = m.M
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto b
	}
	Fn2144(m, p)
	a = m.M
	goto b
}
func Fn9888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, B, n, f, o, h, C, D, p, E, F, G, H, I, J int32
	var i, K, q, r, L, s, t, N, O, P, u, v, d, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, e, ad, ae, af, ag, ah int32
	var w, ai, aj, ak, al, am, an, ao, ap, x, g, y, j, aq, z, ar int32
	var k, as, at, au, l, av, aw, ax, ay, az, aA, aB, aC, aD, c int32
	var aE, aF int64
	A = m.G0
	b = A - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == -1 {
		goto g
	}
	n = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(o)+12))
	C = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19612471, 10)
	a = m.M
	if C != 0 {
		c = n
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if D&128 != 0 {
		goto h
	}
	p = 1
	E = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630311, p)
	a = m.M
	if E != 0 {
		c = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 19580001, 18)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	i = 1
	K = Fn8678(m, b+20, 19589395, 10, b+8, 4852)
	a = m.M
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if r != i {
		goto i
	}
	if q&1 == 0 {
		goto j
	}
i:
	if r != 0 {
		c = i
		goto a
	}
	if q&1 == 0 {
		goto b
	}
	c = i
a:
	m.G0 = b + 48
	return c
c:
	c = 1
	goto a
g:
	x = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aq = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, g, 19642124, 6)
	a = m.M
	if aq != 0 {
		c = x
		goto a
	}
	z = l0 + 4
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ar&128 != 0 {
		goto k
	}
	k = 1
	as = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630311, k)
	a = m.M
	if as != 0 {
		c = k
		goto a
	}
	at = Fn9890(m, z, l1)
	a = m.M
	if at == 0 {
		goto d
	}
	c = k
	goto a
b:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, am, 19775928, 1)
	a = m.M
	c = ap
	goto a
j:
	e = *(*int32)(unsafe.Add(a, uint32(K)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if ad&128 != 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, ae, 19630533, 2)
	a = m.M
	if ah == 0 {
		goto b
	}
	c = 1
	goto a
h:
	L = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630312, 2)
	a = m.M
	if L != 0 {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19630584
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 7
	t = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	N = Fn9216(m, t, 19580001, 18)
	a = m.M
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 20
	P = Fn8678(m, b+40, 19589395, 10, b+36, 4852)
	a = m.M
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if v != s {
		goto e
	}
	if u&1 != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if Q&128 != 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 19630533, 2)
	a = m.M
	if U != 0 {
		goto c
	}
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, 19630309, 2)
	a = m.M
	if ac == 0 {
		goto b
	}
	c = 1
	goto a
m:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, 19774971, 1)
	a = m.M
	if Y != 0 {
		goto c
	}
	goto f
e:
	if v != 0 {
		goto c
	}
	if u&1 == 0 {
		goto f
	}
	goto c
l:
	w = 1
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, 19774971, w)
	a = m.M
	if al != 0 {
		c = w
		goto a
	}
	goto b
d:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, aA, 19775928, 1)
	a = m.M
	c = aD
	goto a
k:
	au = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630312, 2)
	a = m.M
	if au != 0 {
		c = x
		goto a
	}
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19630584
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 8
	av = Fn9890(m, z, b+20)
	a = m.M
	if av != 0 {
		c = l
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, aw, 19630309, 2)
	a = m.M
	if az != 0 {
		c = l
		goto a
	}
	goto d
	goto d
}
func Fn9989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, B, n, f, o, h, C, D, p, E, F, G, H, I, J int32
	var i, K, q, r, L, s, t, N, O, P, u, v, d, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, e, ad, ae, af, ag, ah int32
	var w, ai, aj, ak, al, am, an, ao, ap, x, g, y, j, aq, z, ar int32
	var k, as, at, au, l, av, aw, ax, ay, az, aA, aB, aC, aD, c int32
	var aE, aF int64
	A = m.G0
	b = A - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == -1 {
		goto g
	}
	n = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(o)+12))
	C = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19612471, 10)
	a = m.M
	if C != 0 {
		c = n
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if D&128 != 0 {
		goto h
	}
	p = 1
	E = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630311, p)
	a = m.M
	if E != 0 {
		c = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 19580001, 18)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	i = 1
	K = Fn8678(m, b+20, 19589395, 10, b+8, 4852)
	a = m.M
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if r != i {
		goto i
	}
	if q&1 == 0 {
		goto j
	}
i:
	if r != 0 {
		c = i
		goto a
	}
	if q&1 == 0 {
		goto b
	}
	c = i
a:
	m.G0 = b + 48
	return c
c:
	c = 1
	goto a
g:
	x = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aq = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, g, 19642124, 6)
	a = m.M
	if aq != 0 {
		c = x
		goto a
	}
	z = l0 + 4
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ar&128 != 0 {
		goto k
	}
	k = 1
	as = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630311, k)
	a = m.M
	if as != 0 {
		c = k
		goto a
	}
	at = Fn9890(m, z, l1)
	a = m.M
	if at == 0 {
		goto d
	}
	c = k
	goto a
b:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, am, 19775928, 1)
	a = m.M
	c = ap
	goto a
j:
	e = *(*int32)(unsafe.Add(a, uint32(K)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if ad&128 != 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, ae, 19630533, 2)
	a = m.M
	if ah == 0 {
		goto b
	}
	c = 1
	goto a
h:
	L = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630312, 2)
	a = m.M
	if L != 0 {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19630584
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 7
	t = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	N = Fn9216(m, t, 19580001, 18)
	a = m.M
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 20
	P = Fn8678(m, b+40, 19589395, 10, b+36, 4852)
	a = m.M
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if v != s {
		goto e
	}
	if u&1 != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if Q&128 != 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 19630533, 2)
	a = m.M
	if U != 0 {
		goto c
	}
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, 19630309, 2)
	a = m.M
	if ac == 0 {
		goto b
	}
	c = 1
	goto a
m:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, 19774971, 1)
	a = m.M
	if Y != 0 {
		goto c
	}
	goto f
e:
	if v != 0 {
		goto c
	}
	if u&1 == 0 {
		goto f
	}
	goto c
l:
	w = 1
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, 19774971, w)
	a = m.M
	if al != 0 {
		c = w
		goto a
	}
	goto b
d:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, aA, 19775928, 1)
	a = m.M
	c = aD
	goto a
k:
	au = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630312, 2)
	a = m.M
	if au != 0 {
		c = x
		goto a
	}
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19630584
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 8
	av = Fn9890(m, z, b+20)
	a = m.M
	if av != 0 {
		c = l
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, aw, 19630309, 2)
	a = m.M
	if az != 0 {
		c = l
		goto a
	}
	goto d
	goto d
}
func Fn10022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, R, b, S, T, u, U, V, f, v, w, W, X, Y, Z, q int32
	var e, aa, x, ab, c, ac, y, o, ad, ae, af, p, h, j, ag, g int32
	var ah, z, A, k, B, C, ai, aj, i, l, ak, al, am, D, E, an int32
	var ao, F, G, ap, H, aq, ar, r, I, J, K, L, s, t, d, as int32
	var N, n, O int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, P, aR int64
	_ = Q
	Q = 0
	R = m.G0
	b = R - 224
	m.G0 = b
	at = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = at
	S = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b + 223
	if S == 2 {
		q = 20514372
		goto j
	}
	T = 20514368
	u = b + 208
	U = 0
	V = m.G0
	f = V - 32
	m.G0 = f
	v = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = U
	w = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	W = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	au = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = au
	X = *(*int32)(unsafe.Add(a, _consts[118]))
	if X != 2 {
		goto k
	}
	Fn4273(m, w)
	a = m.M
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = v
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if Z == Y {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = f + 32
	q = 20514372
j:
	e = b + 72
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = 0
	ab = m.G0
	c = ab - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	y = Fn1799(m, aa, ac, c+8)
	a = m.M
	if y < x {
		goto l
	}
	if y != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(c+4)
	Fn9433(m, b+80, 16780778, c+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
b:
	m.G0 = c + 64
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag != 1 {
		goto n
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 224
	return
k:
	Fn8670(m, T, f+8)
	a = m.M
	goto e
o:
	Fn8570(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	if j < 1073741824 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	goto b
l:
	o = Fn4125(m)
	a = m.M
	if o == 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ae = *(*int32)(unsafe.Add(a, _consts[103]))
	if ae == 2 {
		goto r
	}
	Fn8564(m, c+63)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, _consts[104]))
	if ad == af {
		goto o
	}
	Fn8565(m, c+24, o)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	p = c + 24
	av = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ay
	goto b
q:
	Fn8566(m, c+24)
	a = m.M
	goto s
p:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = j + 1
	if j == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	if j != 0 {
		goto b
	}
	Fn2144(m, h)
	a = m.M
	goto b
n:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	Fn9804(m, b+24, b+68, l2, l3)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ah != 1 {
		goto t
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
t:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto f
	}
	Fn2144(m, g)
	a = m.M
f:
	Fn10106(m, b+112, l1)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ai != 1 {
		goto u
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N + -1
	if N != 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+20)))
	Fn9752(m, n+8)
	a = m.M
	if n == -1 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = O + -1
	if O != 1 {
		goto g
	}
	Fn12725(m, n)
	a = m.M
g:
	goto a
u:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+120))
	l = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9427(m, b+152, b+112|4)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ak != 1 {
		goto v
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[101]))
	if al < am {
		goto w
	}
	Fn8601(m, l)
	a = m.M
d:
	if i == 0 {
		goto c
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[101]))
	if an < ao {
		goto x
	}
	Fn8601(m, i)
	a = m.M
	goto c
v:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	aP = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	H = 8
	Fn9805(m, b+H, k+H)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aQ
	P = 32
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(int32(4606))<<(uint(P)%64) | base.I64_extend_i32_u(b+208)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(int32(4631))<<(uint(P)%64) | base.I64_extend_i32_u(b+24)
	Fn8591(m, b+196, 16968313, b+72)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aq != 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn12726(m, ar)
		a = m.M
	}
	if l2 == 0 {
		goto y
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if I < 1073741824 {
		L = I
		s = r
		goto h
	}
	t = r
i:
	d = Fn12723(m, 112)
	a = m.M
	if d == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 31
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	aR = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aR
	as = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = as
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
w:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto d
	}
	Fn2144(m, l)
	a = m.M
	goto d
x:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
	t = s
	goto i
y:
	J = 20198636
	K = *(*int32)(unsafe.Add(a, _consts[70]))
	if 1073741823 < K {
		t = J
		goto i
	}
	L = K
	s = J
	goto h
z:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, R, b, S, T, u, U, V, f, v, w, W, X, Y, Z, q int32
	var e, aa, x, ab, c, ac, y, o, ad, ae, af, p, h, j, ag, g int32
	var ah, z, A, k, B, C, ai, aj, i, l, ak, al, am, D, E, an int32
	var ao, F, G, ap, H, aq, ar, r, I, J, K, L, s, t, d, as int32
	var N, n, O int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, P, aR int64
	_ = Q
	Q = 0
	R = m.G0
	b = R - 224
	m.G0 = b
	at = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = at
	S = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b + 223
	if S == 2 {
		q = 20513396
		goto j
	}
	T = 20513392
	u = b + 208
	U = 0
	V = m.G0
	f = V - 32
	m.G0 = f
	v = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = U
	w = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	W = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	au = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = au
	X = *(*int32)(unsafe.Add(a, _consts[120]))
	if X != 2 {
		goto k
	}
	Fn4273(m, w)
	a = m.M
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = v
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if Z == Y {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = f + 32
	q = 20513396
j:
	e = b + 72
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = 0
	ab = m.G0
	c = ab - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	y = Fn1799(m, aa, ac, c+8)
	a = m.M
	if y < x {
		goto l
	}
	if y != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(c+4)
	Fn9433(m, b+80, 16780778, c+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
b:
	m.G0 = c + 64
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag != 1 {
		goto n
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 224
	return
k:
	Fn8670(m, T, f+8)
	a = m.M
	goto e
o:
	Fn8570(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	if j < 1073741824 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	goto b
l:
	o = Fn4125(m)
	a = m.M
	if o == 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ae = *(*int32)(unsafe.Add(a, _consts[103]))
	if ae == 2 {
		goto r
	}
	Fn8564(m, c+63)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, _consts[104]))
	if ad == af {
		goto o
	}
	Fn8565(m, c+24, o)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	p = c + 24
	av = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ay
	goto b
q:
	Fn8566(m, c+24)
	a = m.M
	goto s
p:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = j + 1
	if j == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	if j != 0 {
		goto b
	}
	Fn2144(m, h)
	a = m.M
	goto b
n:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	Fn9804(m, b+24, b+68, l2, l3)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ah != 1 {
		goto t
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
t:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto f
	}
	Fn2144(m, g)
	a = m.M
f:
	Fn10106(m, b+112, l1)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ai != 1 {
		goto u
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N + -1
	if N != 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+20)))
	Fn9752(m, n+8)
	a = m.M
	if n == -1 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = O + -1
	if O != 1 {
		goto g
	}
	Fn12725(m, n)
	a = m.M
g:
	goto a
u:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+120))
	l = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9427(m, b+152, b+112|4)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ak != 1 {
		goto v
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[101]))
	if al < am {
		goto w
	}
	Fn8601(m, l)
	a = m.M
d:
	if i == 0 {
		goto c
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[101]))
	if an < ao {
		goto x
	}
	Fn8601(m, i)
	a = m.M
	goto c
v:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	aP = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	H = 8
	Fn9805(m, b+H, k+H)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aQ
	P = 32
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(int32(4606))<<(uint(P)%64) | base.I64_extend_i32_u(b+208)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(int32(4631))<<(uint(P)%64) | base.I64_extend_i32_u(b+24)
	Fn8591(m, b+196, 16968339, b+72)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aq != 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn12726(m, ar)
		a = m.M
	}
	if l2 == 0 {
		goto y
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if I < 1073741824 {
		L = I
		s = r
		goto h
	}
	t = r
i:
	d = Fn12723(m, 112)
	a = m.M
	if d == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 30
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	aR = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aR
	as = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = as
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
w:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto d
	}
	Fn2144(m, l)
	a = m.M
	goto d
x:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
	t = s
	goto i
y:
	J = 20198636
	K = *(*int32)(unsafe.Add(a, _consts[70]))
	if 1073741823 < K {
		t = J
		goto i
	}
	L = K
	s = J
	goto h
z:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10052(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a0, a1, b, a2, a3, V, a4, a5, j, W, X, a6, a7, a8, a9, Y int32
	var r, u, Z, O, ba, k, P, bb, bc, bd, aa, ab, o, be, ac, ad int32
	var bf, ae, bg, af, ag, bh, ah, ai, aj, bi, s, ak, al, am, v, w int32
	var x, bj, bk, an, y, bl, bm, bn, bo, p, ao, ap, bp, bq, br, bs int32
	var z, aq, bt, ar, f, bu, q, A, as, B, g, C, bv, c, D, E int32
	var bw, bx, by, t, Q, bz, bA, F, bB, at, au, R, av, bC, S, aw int32
	var ax, ay, az, bD, bE, bF, aA, bG, bH, l, aB, aC, bI, bJ, bK, bL int32
	var aD, h, aE, aF, bM, d, aG, G, bN, H, bO, bP, bQ, bR, I, bS int32
	var bT, aH, aI, aJ, bU, T, i, bV, aK, bW, e, aL, J, bX, K, bY int32
	var bZ, b0, b1, L, b2, b3, aM, aN, aO, b4, b5, N, n, aP, aQ, aR int32
	var aS int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, co, cp, aT, aU, aV, aW, cq, cr, cs, ct, cu, cv, cw, cx int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, U, aX int64
	var aY, aZ int64
	_, _ = bh, bD
	a0 = 0
	a1 = m.G0
	b = a1 - 208
	m.G0 = b
	b6 = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = b6
	a2 = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 207
	if a2 == 2 {
		Y = 20512060
		goto r
	}
	a3 = 20512056
	V = b + 160
	a4 = 0
	a5 = m.G0
	j = a5 - 32
	m.G0 = j
	W = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = a4
	X = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = W
	a6 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = a6
	b7 = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = b7
	a7 = *(*int32)(unsafe.Add(a, _consts[122]))
	if a7 != 2 {
		goto s
	}
	Fn4273(m, X)
	a = m.M
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = W
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if a9 == a8 {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = j + 32
	Y = 20512060
r:
	r = *(*int32)(unsafe.Add(a, uint32(Y)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	Z = 4
	O = b + Z
	ba = m.G0
	k = ba - 16
	m.G0 = k
	P = *(*int32)(unsafe.Add(a, uint32(u+Z)))
	if P == 20193232 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(P+84)))
	if bb&536870912 != 0 {
		goto c
	}
	bc = Fn2627(m, P, 20193232)
	a = m.M
	if bc != 0 {
		goto c
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	x = -1
g:
	m.G0 = k + 16
	if x < 0 {
		goto t
	}
	if x != 0 {
		goto u
	}
	az = 0
v:
	bD = 0
	cq = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = cq
	bE = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 207
	if bE == 2 {
		aD = 20506260
		goto w
	}
	bF = 20506256
	aA = b + 160
	bG = 0
	bH = m.G0
	l = bH - 32
	m.G0 = l
	aB = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = bG
	aC = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aB
	bI = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bI
	cr = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cr
	bJ = *(*int32)(unsafe.Add(a, _consts[124]))
	if bJ != 2 {
		goto x
	}
	Fn4273(m, aC)
	a = m.M
	bK = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = aB
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if bL == bK {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = l + 32
	aD = 20506260
w:
	h = b + 160
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = 0
	bM = m.G0
	d = bM - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aF
	aG = Fn1799(m, u, aE, d+44)
	a = m.M
	if aG < aF {
		goto y
	}
	if aG == 0 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn8690(m, d, G)
	a = m.M
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bN == 0 {
		goto A
	}
	cs = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cv
	aH = 1
B:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aI {
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ
	if aJ != 0 {
		goto a
	}
	Fn2144(m, G)
	a = m.M
a:
	m.G0 = d + 96
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if bU != 1 {
		goto C
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cD
D:
	U = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	aX = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+10)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+18)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+26)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+34)) = U
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aY
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
i:
	m.G0 = b + 208
	return
s:
	Fn8670(m, a3, j+8)
	a = m.M
	goto f
E:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8594(m, 19779544, 81, 19618188)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8570(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ay = S & 255
	if 7 < uint32(ay) {
		goto j
	}
	if int32(base.Ui32(int32(253))>>(uint(ay)%32))&1 == 0 {
		goto j
	}
	az = base.I32_wrap_i64(int64(base.Ui64(int64(578437695752306689)) >> (uint(base.I64_extend_i32_u(S<<3)&248) % 64)))
	goto v
k:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+149))
	*(*int64)(unsafe.Add(a, uint32(b)+71)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+141))
	*(*int64)(unsafe.Add(a, uint32(b)+63)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+133))
	*(*int64)(unsafe.Add(a, uint32(b)+55)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+125))
	*(*int64)(unsafe.Add(a, uint32(b)+47)) = aW
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aT
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aU
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aV
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto i
u:
	g = b + 160
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bv = m.G0
	c = bv - 96
	m.G0 = c
	D = Fn1654(m, C)
	a = m.M
	if D != -1 {
		goto H
	}
	E = Fn4125(m)
	a = m.M
	if E != 0 {
		goto I
	}
	Q = 19642038
l:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = c + 64
	bz = Fn8815(m, c+76, Q, 38)
	a = m.M
	if bz != 0 {
		goto J
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bA
	ck = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ck
	F = Fn12722(m, 12)
	a = m.M
	if F == 0 {
		goto K
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bB
	cl = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(F))) = cl
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = F
	au = 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(at)
	R = au
m:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(R)
	m.G0 = c + 96
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if av != 1 {
		goto L
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+149)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+141)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+133)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+125)) = cp
	S = a0
M:
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto n
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ax
	if ax != 0 {
		goto n
	}
	Fn2144(m, C)
	a = m.M
n:
	if av == 0 {
		goto G
	}
	goto k
t:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	an = bk + 88
	y = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bj
	if y == 0 {
		goto N
	}
	bl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bm = *(*int32)(unsafe.Add(a, _consts[103]))
	if bm == 2 {
		goto O
	}
	bn = 0
	bo = m.G0
	p = bo - 16
	m.G0 = p
	ao = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = bn
	ap = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b + 207
	bp = *(*int32)(unsafe.Add(a, _consts[103]))
	if bp != 2 {
		goto P
	}
	Fn4273(m, ap)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = ao
	br = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if br == bq {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = p + 16
O:
	bs = *(*int32)(unsafe.Add(a, _consts[104]))
	if bl == bs {
		goto F
	}
	z = b + 88
	aq = 0
	bt = m.G0
	ar = 48
	f = bt - ar
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aq)
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(bu)
	Fn11411(m, f+36, f+47)
	a = m.M
	b8 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(z))) = cb
	m.G0 = f + ar
Q:
	B = b + 88
	cc = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+125)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+133)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+141)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+149)) = cf
	goto k
c:
	bd = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bd != 20225472 {
		goto R
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if aa != -1 {
		aj = aa
		goto p
	}
R:
	ab = Fn2165(m, r)
	a = m.M
	if ab != -1 {
		aj = ab
		goto p
	}
	o = Fn4125(m)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	if be == ac {
		goto S
	}
	Fn4105(m, o)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	x = -1
	goto g
p:
	bi = Fn1781(m, u, r, aj, k+12)
	a = m.M
	if bi != -3 {
		goto T
	}
	v = 0
	w = -1
e:
	*(*int32)(unsafe.Add(a, uint32(O))) = v
	x = w
	goto g
S:
	ad = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if ad != 20193232 {
		goto U
	}
	af = 17036955
	ag = ac
V:
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = o
	bh = Fn4103(m, ag, af, k)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto d
	}
	Fn2144(m, o)
	a = m.M
	goto d
U:
	bf = Fn2627(m, ad, 20193232)
	a = m.M
	if bf != 0 {
		goto W
	}
	ae = 17036996
X:
	bg = *(*int32)(unsafe.Add(a, _consts[10]))
	af = ae
	ag = bg
	goto V
W:
	ae = 17036955
	goto X
T:
	s = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if s == 0 {
		ak = 0
		v = ak
		w = ak
		goto e
	}
	al = 1
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		v = s
		w = al
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
	v = s
	w = al
	goto e
N:
	q = b + 88
	A = Fn12722(m, 8)
	a = m.M
	if A != 0 {
		goto Y
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn11406(m, p+4)
	a = m.M
	goto o
Y:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(A))) = 19765396
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+28)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(as)
	goto Q
K:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8600(m, 20089860, 55, c+95, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(D)
	R = 0
	goto m
aa:
	Fn8570(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if 0 <= D {
		goto ab
	}
	Q = 19642038
	goto l
I:
	bw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bx = *(*int32)(unsafe.Add(a, _consts[103]))
	if bx == 2 {
		goto ac
	}
	Fn8564(m, c+95)
	a = m.M
ac:
	by = *(*int32)(unsafe.Add(a, _consts[104]))
	if bw == by {
		goto aa
	}
	t = c + 32
	Fn8565(m, t, E)
	a = m.M
	cg = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cj
	R = 1
	goto m
ab:
	if uint32(D) <= 255 {
		goto Z
	}
	Q = 19642000
	goto l
L:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+161)))
	S = bC + -1
	goto M
x:
	Fn8670(m, bF, l+8)
	a = m.M
	goto h
ad:
	Fn8570(m, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(bT)
	aH = 0
	goto B
z:
	bS = 512
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bS)
	goto a
y:
	H = Fn4125(m)
	a = m.M
	if H == 0 {
		goto ae
	}
	bO = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bP = *(*int32)(unsafe.Add(a, _consts[103]))
	if bP == 2 {
		goto af
	}
	Fn8564(m, d+95)
	a = m.M
af:
	bQ = *(*int32)(unsafe.Add(a, _consts[104]))
	if bO == bQ {
		goto ad
	}
	Fn8565(m, d+56, H)
	a = m.M
ag:
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bR)
	I = d + 56
	cw = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cz
	goto a
ae:
	Fn8566(m, d+56)
	a = m.M
	goto ag
C:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+161)))
	if l2 == 0 {
		N = T
		goto q
	}
	if T&255 != 2 {
		N = T
		goto q
	}
	i = b + 120
	bV = *(*int32)(unsafe.Add(a, uint32(l2)))
	aK = 0
	bW = m.G0
	e = bW - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aK
	aL = Fn1799(m, bV, aE, e+44)
	a = m.M
	if aL < aK {
		goto ah
	}
	if aL == 0 {
		goto ai
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Fn8690(m, e, J)
	a = m.M
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bX == 0 {
		goto aj
	}
	cE = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cH
	aM = 1
ak:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aN {
		goto b
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aO
	if aO != 0 {
		goto b
	}
	Fn2144(m, J)
	a = m.M
b:
	m.G0 = e + 96
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if b4 != 0 {
		goto D
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	N = b5
q:
	n = Fn12723(m, 112)
	a = m.M
	if n == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 63
	*(*int64)(unsafe.Add(a, uint32(n))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = aP
	aQ = 255
	aR = az & aQ
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aR
	if N&aQ == 2 {
		goto al
	}
	aS = N
am:
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = base.B2i32(aR != 0)
	goto i
an:
	Fn8570(m, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(b3)
	aM = 0
	goto ak
ai:
	b2 = 512
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(b2)
	goto b
ah:
	K = Fn4125(m)
	a = m.M
	if K == 0 {
		goto ao
	}
	bY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bZ = *(*int32)(unsafe.Add(a, _consts[103]))
	if bZ == 2 {
		goto ap
	}
	Fn8564(m, e+95)
	a = m.M
ap:
	b0 = *(*int32)(unsafe.Add(a, _consts[104]))
	if bY == b0 {
		goto an
	}
	Fn8565(m, e+56, K)
	a = m.M
aq:
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(b1)
	L = e + 56
	cI = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cL
	goto b
ao:
	Fn8566(m, e+56)
	a = m.M
	goto aq
al:
	aS = aP
	goto am
}
func Fn10117(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var au, av, b, aw, ax, G, ay, az, d, H, I, aA, aB, aC, aD, J int32
	var q, aE, aF, e, k, K, aG, A, r, aH, aI, aJ, aK, aL, L, aM int32
	var aN, aO, s, aP, N, O, aQ, aR, aS, P, aT, aU, f, Q, R, aV int32
	var aW, aX, aY, S, T, c, l, B, aZ, g, C, a0, a1, a2, U, V int32
	var h, a3, W, X, a4, Y, a5, Z, aa, a6, ab, ac, ad, a7, n, ae int32
	var af, ag, t, u, o, i, v, a8, w, ah, x, a9, ba, bb, p, ai int32
	var aj, bc, bd, be, D, y, bf, bg, bh, bi, j, z, ak, bj, bk, E int32
	var al, am, F, bl, an, ao, ap, aq, ar, as int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, at, bF, bG, bH, bI, bJ, bK, bL, bM int64
	_, _, _ = au, aQ, a6
	au = 0
	av = m.G0
	b = av - 112
	m.G0 = b
	bm = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bm
	aw = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 111
	if aw == 2 {
		J = 20505748
		goto p
	}
	ax = 20505744
	G = b + 8
	ay = 0
	az = m.G0
	d = az - 32
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = ay
	I = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	aA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aA
	bn = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bn
	aB = *(*int32)(unsafe.Add(a, _consts[126]))
	if aB != 2 {
		goto q
	}
	Fn4273(m, I)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = H
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if aD == aC {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = d + 32
	J = 20505748
p:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn9339(m, b+64, q, aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aF != 1 {
		goto r
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 112
	return
q:
	Fn8670(m, ax, d+8)
	a = m.M
	goto e
r:
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if e == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	k = Fn3114(m, e, b+8)
	a = m.M
	if k != 0 {
		goto t
	}
	K = b + 72
	aG = m.G0
	A = aG - 16
	m.G0 = A
	r = Fn4125(m)
	a = m.M
	if r == 0 {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aI = *(*int32)(unsafe.Add(a, _consts[103]))
	if aI == 2 {
		goto v
	}
	Fn8564(m, A+15)
	a = m.M
v:
	aJ = *(*int32)(unsafe.Add(a, _consts[104]))
	if aH == aJ {
		goto w
	}
	Fn8565(m, K, r)
	a = m.M
x:
	m.G0 = A + 16
	bs = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bu
	aK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aL
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto a
	}
y:
	Fn2144(m, e)
	a = m.M
	goto a
g:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto a
	}
	goto y
z:
	ap = o
	aq = 0
	goto g
h:
	aQ = 0
	bw = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bw
	aR = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 111
	if aR == 2 {
		S = 20505764
		goto A
	}
	aS = 20505760
	P = b + 64
	aT = 0
	aU = m.G0
	f = aU - 32
	m.G0 = f
	Q = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = aT
	R = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Q
	aV = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aV
	bx = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bx
	aW = *(*int32)(unsafe.Add(a, _consts[128]))
	if aW != 2 {
		goto B
	}
	Fn4273(m, R)
	a = m.M
	aX = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = Q
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if aY == aX {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = f + 32
	S = 20505764
A:
	T = 4
	c = b + 32 | T
	l = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	B = b + 8
	aZ = m.G0
	g = aZ - 16
	m.G0 = g
	C = *(*int32)(unsafe.Add(a, uint32(q+T)))
	if C == 20193232 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C+84)))
	if a0&536870912 != 0 {
		goto b
	}
	a1 = Fn2627(m, C, 20193232)
	a = m.M
	if a1 != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	o = -1
j:
	m.G0 = g + 16
	if o < 0 {
		goto C
	}
	if o == 0 {
		goto z
	}
	i = b + 64
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = m.G0
	w = a8 - 48
	m.G0 = w
	ah = Fn1654(m, v)
	a = m.M
	if ah != -1 {
		goto k
	}
	x = Fn4125(m)
	a = m.M
	if x == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ba = *(*int32)(unsafe.Add(a, _consts[103]))
	if ba == 2 {
		goto D
	}
	Fn8564(m, w+47)
	a = m.M
D:
	bb = *(*int32)(unsafe.Add(a, _consts[104]))
	if a9 == bb {
		goto E
	}
	p = w + 8
	Fn8565(m, p, x)
	a = m.M
	by = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bB
	ai = 1
F:
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	m.G0 = w + 48
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aj == 0 {
		goto G
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(c))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bE
	bc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	E = bd
H:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto l
	}
	Fn2144(m, v)
	a = m.M
l:
	if aj == 0 {
		ap = E
		aq = 1
		goto g
	}
	F = E
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	bl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bl
	bK = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bM
	goto f
I:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934592
	goto a
t:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	switch L + -4 {
	case 0:
		goto J
	default:
	case 2:
		goto K
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4730))<<32 | base.I64_extend_i32_u(b+24)
	Fn8591(m, b+64, 16778428, b+8)
	a = m.M
	s = Fn12723(m, 12)
	a = m.M
	if s == 0 {
		goto I
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aP
	bv = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(s))) = bv
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578024
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(N)
	goto f
w:
	Fn8570(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8566(m, K)
	a = m.M
	goto x
K:
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(k+4))))
	if aN^1970566502|(aO^25970) != 0 {
		goto n
	}
	O = 1
	goto h
J:
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if aM != 1953718640 {
		goto n
	}
	O = 0
	goto h
B:
	Fn8670(m, aS, f+8)
	a = m.M
	goto i
G:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	E = bk
	goto H
C:
	be = m.G0
	D = be - 16
	m.G0 = D
	y = Fn4125(m)
	a = m.M
	if y == 0 {
		at = 0
		goto L
	}
	bf = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bg = *(*int32)(unsafe.Add(a, _consts[103]))
	if bg == 2 {
		goto M
	}
	Fn8564(m, D+15)
	a = m.M
M:
	bh = *(*int32)(unsafe.Add(a, _consts[104]))
	if bf == bh {
		goto N
	}
	Fn8565(m, b+72, y)
	a = m.M
	at = 1
L:
	*(*int64)(unsafe.Add(a, uint32(b+64))) = at
	m.G0 = D + 16
	bF = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if bF != 1 {
		goto O
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bJ
	bi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	F = bi
	goto m
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a2 != 20225472 {
		goto P
	}
	U = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if U != -1 {
		ad = U
		goto o
	}
P:
	V = Fn2165(m, l)
	a = m.M
	if V != -1 {
		ad = V
		goto o
	}
	h = Fn4125(m)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	if a3 == W {
		goto Q
	}
	Fn4105(m, h)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	o = -1
	goto j
o:
	a7 = Fn1781(m, q, l, ad, g+12)
	a = m.M
	if a7 != -3 {
		goto R
	}
	t = 0
	u = -1
d:
	*(*int32)(unsafe.Add(a, uint32(B))) = t
	o = u
	goto j
Q:
	X = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if X != 20193232 {
		goto S
	}
	Z = 17036955
	aa = W
T:
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	a6 = Fn4103(m, aa, Z, g)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
	goto c
S:
	a4 = Fn2627(m, X, 20193232)
	a = m.M
	if a4 != 0 {
		goto U
	}
	Y = 17036996
V:
	a5 = *(*int32)(unsafe.Add(a, _consts[10]))
	Z = Y
	aa = a5
	goto T
U:
	Y = 17036955
	goto V
R:
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if n == 0 {
		ae = 0
		t = ae
		u = ae
		goto d
	}
	af = 1
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		t = n
		u = af
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
	t = n
	u = af
	goto d
E:
	Fn8570(m, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ah
	ai = 0
	goto F
N:
	Fn8570(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	j = b + 32
	z = Fn12722(m, 8)
	a = m.M
	if z != 0 {
		goto W
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	F = bj
	goto m
W:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(z))) = 19765396
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ak)
	goto X
}
func Fn10358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aE, aF, b, aG, aH, H, aI, aJ, h, I, J, aK, aL, aM, aN, K int32
	var u, aO, aP, aQ, L, aR, aS, N, v, aT, aU, aV, aW, l, O, P int32
	var aX, aY, aZ, a0, w, Q, a1, R, c, a2, n, x, S, a3, a4, a5 int32
	var T, a6, a7, i, U, V, a8, a9, ba, bb, W, bc, bd, be, X, bf int32
	var bg, Y, y, bh, bi, bj, bk, o, Z, aa, bl, bm, bn, bo, z, ab int32
	var bp, ac, d, bq, p, A, ad, br, bs, bt, ae, bu, bv, j, af, ag int32
	var bw, bx, by, bz, ah, ai, bA, aj, bB, bC, ak, B, bD, bE, bF, bG int32
	var q, al, am, bH, bI, bJ, bK, C, an, bL, ao, e, bM, r, D, ap int32
	var aq, ar, bN, bO, bP, as, bQ, bR, k, at, au, bS, bT, bU, bV, av int32
	var bW, bX, bY, aw, bZ, b0, ax, E, b1, b2, b3, b4, s, ay, az, b5 int32
	var b6, b7, b8, F, aA, b9, aB, f, ca, t, G, aC, g int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, aD int64
	_, _, _, _ = aE, a3, br, bN
	aE = 0
	aF = m.G0
	b = aF - 192
	m.G0 = b
	cb = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cb
	aG = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 191
	if aG == 2 {
		K = 20507076
		goto l
	}
	aH = 20507072
	H = b + 132
	aI = 0
	aJ = m.G0
	h = aJ - 32
	m.G0 = h
	I = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = aI
	J = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	aK = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aK
	cc = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cc
	aL = *(*int32)(unsafe.Add(a, _consts[130]))
	if aL != 2 {
		goto m
	}
	Fn4273(m, J)
	a = m.M
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = I
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if aN == aM {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = h + 32
	K = 20507076
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(K)))
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	aQ = Fn2180(m, u, aO, aP, 0)
	a = m.M
	if aQ != -1 {
		goto n
	}
	L = b + 16
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	N = aS + 88
	v = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aR
	if v == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aU = *(*int32)(unsafe.Add(a, _consts[103]))
	if aU == 2 {
		goto p
	}
	aV = 0
	aW = m.G0
	l = aW - 16
	m.G0 = l
	O = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = aV
	P = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b + 191
	aX = *(*int32)(unsafe.Add(a, _consts[103]))
	if aX != 2 {
		goto q
	}
	Fn4273(m, P)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = O
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if aZ == aY {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = l + 16
p:
	a0 = *(*int32)(unsafe.Add(a, _consts[104]))
	if aT == a0 {
		goto r
	}
	w = b + 16
	Q = 0
	a1 = m.G0
	R = 48
	c = a1 - R
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(Q)
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(a2)
	Fn11411(m, c+36, c+47)
	a = m.M
	cd = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = cg
	m.G0 = c + R
	g = L
a:
	cz = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cC
	aD = 1
s:
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	m.G0 = b + 192
	return
m:
	Fn8670(m, aH, h+8)
	a = m.M
	goto b
t:
	Fn8570(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8570(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8570(m, y)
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
n:
	a3 = 0
	ch = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ch
	a4 = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 191
	if a4 == 2 {
		W = 20507124
		goto w
	}
	a5 = 20507120
	T = b + 132
	a6 = 0
	a7 = m.G0
	i = a7 - 32
	m.G0 = i
	U = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = a6
	V = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = U
	a8 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a8
	ci = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ci
	a9 = *(*int32)(unsafe.Add(a, _consts[132]))
	if a9 != 2 {
		goto x
	}
	Fn4273(m, V)
	a = m.M
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = U
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if bb == ba {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = i + 32
	W = 20507124
w:
	bc = *(*int32)(unsafe.Add(a, uint32(W)))
	bd = *(*int32)(unsafe.Add(a, uint32(l3)))
	be = Fn2180(m, u, bc, bd, 0)
	a = m.M
	if be != -1 {
		goto y
	}
	X = b + 56
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = bg + 88
	y = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bf
	if y == 0 {
		goto z
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bi = *(*int32)(unsafe.Add(a, _consts[103]))
	if bi == 2 {
		goto A
	}
	bj = 0
	bk = m.G0
	o = bk - 16
	m.G0 = o
	Z = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = bj
	aa = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b + 191
	bl = *(*int32)(unsafe.Add(a, _consts[103]))
	if bl != 2 {
		goto B
	}
	Fn4273(m, aa)
	a = m.M
	bm = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = Z
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if bn == bm {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = o + 16
A:
	bo = *(*int32)(unsafe.Add(a, _consts[104]))
	if bh == bo {
		goto v
	}
	z = b + 56
	ab = 0
	bp = m.G0
	ac = 48
	d = bp - ac
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ab)
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bq)
	Fn11411(m, d+36, d+47)
	a = m.M
	cj = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(z))) = cm
	m.G0 = d + ac
	g = X
	goto a
o:
	n = b + 16
	x = Fn12722(m, 8)
	a = m.M
	if x != 0 {
		goto C
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn11406(m, l+4)
	a = m.M
	goto c
D:
	g = L
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(x))) = 19765396
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(S)
	goto D
x:
	Fn8670(m, a5, i+8)
	a = m.M
	goto d
y:
	br = 0
	cn = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	bs = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 191
	if bs == 2 {
		ah = 20507092
		goto E
	}
	bt = 20507088
	ae = b + 132
	bu = 0
	bv = m.G0
	j = bv - 32
	m.G0 = j
	af = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = bu
	ag = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = af
	bw = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bw
	co = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = co
	bx = *(*int32)(unsafe.Add(a, _consts[134]))
	if bx != 2 {
		goto F
	}
	Fn4273(m, ag)
	a = m.M
	by = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = af
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if bz == by {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = j + 32
	ah = 20507092
E:
	ai = *(*int32)(unsafe.Add(a, _consts[70]))
	if 1073741823 < ai {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = ai + 1
G:
	bA = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = Fn2180(m, u, bA, 20198636, 0)
	a = m.M
	if aj != -1 {
		goto g
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = bC + 88
	B = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bB
	if B == 0 {
		goto H
	}
	bD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bE = *(*int32)(unsafe.Add(a, _consts[103]))
	if bE == 2 {
		goto I
	}
	bF = 0
	bG = m.G0
	q = bG - 16
	m.G0 = q
	al = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = bF
	am = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = b + 191
	bH = *(*int32)(unsafe.Add(a, _consts[103]))
	if bH != 2 {
		goto J
	}
	Fn4273(m, am)
	a = m.M
	bI = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = al
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if bJ == bI {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = q + 16
I:
	bK = *(*int32)(unsafe.Add(a, _consts[104]))
	if bD == bK {
		goto u
	}
	C = b + 96
	an = 0
	bL = m.G0
	ao = 48
	e = bL - ao
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(an)
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bM)
	Fn11411(m, e+36, e+47)
	a = m.M
	cp = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(C))) = cs
	m.G0 = e + ao
g:
	aq = *(*int32)(unsafe.Add(a, _consts[70]))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, _consts[70])) = ar
	if ar != 0 {
		goto i
	}
	Fn2144(m, 20198636)
	a = m.M
i:
	if aj != -1 {
		goto K
	}
	g = b + 96
	goto a
z:
	p = b + 56
	A = Fn12722(m, 8)
	a = m.M
	if A != 0 {
		goto L
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn11406(m, o+4)
	a = m.M
	goto e
M:
	g = X
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(A))) = 19765396
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+28)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ad)
	goto M
F:
	Fn8670(m, bt, j+8)
	a = m.M
	goto f
H:
	r = b + 96
	D = Fn12722(m, 8)
	a = m.M
	if D != 0 {
		goto N
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn11406(m, q+4)
	a = m.M
	goto h
N:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(D))) = 19765396
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+28)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ap)
	goto g
K:
	bN = 0
	ct = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ct
	bO = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 191
	if bO == 2 {
		av = 20507108
		goto O
	}
	bP = 20507104
	as = b + 132
	bQ = 0
	bR = m.G0
	k = bR - 32
	m.G0 = k
	at = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = bQ
	au = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = au
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = at
	bS = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bS
	cu = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cu
	bT = *(*int32)(unsafe.Add(a, _consts[136]))
	if bT != 2 {
		goto P
	}
	Fn4273(m, au)
	a = m.M
	bU = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = at
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if bV == bU {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = k + 32
	av = 20507108
O:
	bW = *(*int32)(unsafe.Add(a, uint32(av)))
	bX = *(*int32)(unsafe.Add(a, uint32(l4)))
	bY = Fn2180(m, u, bW, bX, 0)
	a = m.M
	if bY != -1 {
		aD = 0
		goto s
	}
	aw = b + 152
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = b0 + 88
	E = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bZ
	if E == 0 {
		goto Q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b2 = *(*int32)(unsafe.Add(a, _consts[103]))
	if b2 == 2 {
		goto R
	}
	b3 = 0
	b4 = m.G0
	s = b4 - 16
	m.G0 = s
	ay = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = b3
	az = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b + 191
	b5 = *(*int32)(unsafe.Add(a, _consts[103]))
	if b5 != 2 {
		goto S
	}
	Fn4273(m, az)
	a = m.M
	b6 = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = ay
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if b7 == b6 {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = s + 16
R:
	b8 = *(*int32)(unsafe.Add(a, _consts[104]))
	if b1 == b8 {
		goto t
	}
	F = b + 152
	aA = 0
	b9 = m.G0
	aB = 48
	f = b9 - aB
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aA)
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(ca)
	Fn11411(m, f+36, f+47)
	a = m.M
	cv = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(F))) = cy
	m.G0 = f + aB
	g = aw
	goto a
P:
	Fn8670(m, bP, k+8)
	a = m.M
	goto j
Q:
	t = b + 152
	G = Fn12722(m, 8)
	a = m.M
	if G != 0 {
		goto T
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn11406(m, s+4)
	a = m.M
	goto k
U:
	g = aw
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(G))) = 19765396
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+28)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aC)
	goto U
}
func Fn10431(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bU, b, K, bV, B, bW, am, an, ao, bX, bY, bZ, k, ap, r, L int32
	var N, b0, s, t, w, aq, b1, b2, ar, O, as, b3, b4, b5, at, au int32
	var P, Q, x, av, R, o, b6, aw, C, ax, b7, b8, ay, az, aA, aB int32
	var D, aC, b9, ca, S, aD, T, cb, cc, cd, ce, aE, aF, c, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, e, f, cf, cg, ch, E, y int32
	var ci, aR, aS, aT, U, aU, cj, aV, ck, aW, V, z, cl, cm, aX, i int32
	var l, cn, j, aY, co, cp, aZ, a0, W, a1, A, cq, n, a2, a3, a4 int32
	var p, cr, a5, F, a6, cs, ct, a7, a8, a9, ba, G, bb, cu, cv, X int32
	var bc, Y, cw, cx, cy, cz, bd, be, d, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, g, h, cA, cB, cC, H, Z, cD, bq, cE, br, bs int32
	var cF int32
	var bt, bu, bv, cG, cH, aa, cI, ab, ac, cJ, cK, bw, ad, bx, cL, q int64
	var by, bz, bA, ae, I, bB, bC, u, bD, bE, cM, bF, af, cN, cO, bG int64
	var bH, ag, bI, cP, cQ, bJ, bK, bL, J, bM, bN, ah, ai, aj, v, bO int64
	var bP, cR, bQ, ak, cS, cT, bR, bS, al, bT int64
	_, _ = bX, b2
	bU = m.G0
	b = bU - 64
	m.G0 = b
	K = b + 40
	bV = m.G0
	B = bV - 16
	m.G0 = B
	bW = *(*int32)(unsafe.Add(a, _consts[137]))
	am = Fn12342(m, bW, 1, B+8)
	a = m.M
	if am == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = am
	ao = -1
n:
	m.G0 = B + 16
	if ao != -1 {
		goto o
	}
	bX = 0
	cH = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	bY = *(*int32)(unsafe.Add(a, _consts[138]))
	if bY == 20103312 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = 20103312
p:
	aa = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cH << (uint(aa) % 64)
	bZ = m.G0
	k = bZ - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(k))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 20103512
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 24
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aa)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aa)%64) | base.I64_extend_i32_u(k)
	Fn8594(m, 16780435, k+16, 20103544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 1000000000 <= uint32(ap) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	cI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	r = b + 40
	L = b + 8
	N = b + 24
	b0 = m.G0
	s = b0 - 32
	m.G0 = s
	t = *(*int32)(unsafe.Add(a, uint32(L)+8))
	w = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(L)))
	ac = *(*int64)(unsafe.Add(a, uint32(N)))
	if ab == ac {
		goto r
	}
	aq = base.B2i32(ac <= ab)
s:
	if aq != 0 {
		goto t
	}
	Fn12203(m, s+8, N, L)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = b1
	cJ = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = cK ^ 1
u:
	m.G0 = s + 32
	cL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if cL != 1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	b3 = 19
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(b3)
d:
	m.G0 = b + 64
	return
m:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = an
	bt = *(*int64)(unsafe.Add(a, uint32(B)+8))
	bu = 1000000000
	bv = base.I64_div_u_s(bt, bu)
	*(*int64)(unsafe.Add(a, uint32(K))) = bv
	cG = bt - bv*bu
	*(*uint32)(unsafe.Add(a, uint32(K)+8)) = uint32(cG)
	ao = an
	goto n
w:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cD
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bq = 60
	cE = base.I32_rem_u_s(H, bq)
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(cE)
	br = 3600
	bs = base.I32_div_u_s(H, br)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bs)
	cF = base.I32_div_u_s((H-bs*br)&65535, bq)
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(cF)
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(Z)
	goto d
g:
	p = b + 24
	if v < -62167219200 {
		goto x
	}
	if 253402300799 < v {
		goto y
	}
	bO = v + 62167219200
	bP = base.I64_div_u_s(bO, int64(31536000))
	cR = base.I64_div_u_s(bO, int64(86400))
	if v < -62135683200 {
		bR = 0
		goto z
	}
	bQ = -1
	ak = bP + bQ
	cS = base.I64_div_u_s(ak, int64(100))
	cT = base.I64_div_u_s(ak, int64(400))
	bR = int64(uint64(ak)>>2) - cS + cT ^ bQ
z:
	cr = base.I32_rem_u_s(base.I32_wrap_i64(cR), int32(365))
	a5 = base.I32_wrap_i64(bR + base.I64_extend_i32_u(cr))
	F = base.I32_wrap_i64(bP)
	a6 = F & 65535
	cs = base.I32_rem_u_s(a6, int32(100))
	if cs == 0 {
		goto A
	}
	a7 = F & 3
B:
	a8 = a5 + 1
	if 32767 <= uint32(a5&65535) {
		goto C
	}
	bd = base.B2i32(a7 == 0)
	be = F
	d = a8
D:
	if bd != 0 {
		goto E
	}
	bf = d & 65535
	if uint32(bf) < 32 {
		goto F
	}
	if uint32(bf) < 60 {
		goto G
	}
	bg = d & 65535
	if uint32(bg) < 91 {
		goto H
	}
	if uint32(bg) < 121 {
		goto I
	}
	bh = d & 65535
	if uint32(bh) < 152 {
		goto J
	}
	if uint32(bh) < 182 {
		goto K
	}
	bi = d & 65535
	if uint32(bi) < 213 {
		goto L
	}
	if uint32(bi) < 244 {
		goto M
	}
	bj = d & 65535
	if uint32(bj) < 274 {
		goto N
	}
	if uint32(bj) < 305 {
		goto O
	}
	if uint32(d&65535) < 335 {
		goto P
	}
	g = 786432
	h = d + -78
a:
	bS = 86400
	al = base.I64_rem_s(v, bS)
	if al < 0 {
		goto Q
	}
	bT = al
R:
	*(*uint32)(unsafe.Add(a, uint32(p)+8)) = uint32(bT)
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = h<<24 | g | be&65535
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cA)
h:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if cB == 0 {
		goto S
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	Z = cC
	goto f
T:
	a2 = 1000000
	a3 = base.I32_div_u_s(A, a2)
	v = ai + base.I64_extend_i32_u(a3)
	a4 = A - a3*a2
	goto g
q:
	aj = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(20103420))<<(uint(aj)%64) | 2
	cq = m.G0
	n = cq - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(n))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 20103512
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 24
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aj)%64) | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aj)%64) | base.I64_extend_i32_u(n)
	Fn8594(m, 16780435, n+16, 20103528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn8568(m, 20103268, 25, 20103296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	b2 = base.B2i32(uint32(t) < uint32(w))
	if uint32(t) < uint32(w) {
		goto V
	}
	bw = 0
W:
	ad = bw - ac + ab
	if uint32(t) < uint32(w) {
		goto X
	}
	ar = t
Y:
	O = ar - w
	if uint32(O) < 1000000000 {
		as = O
		bx = ad
		goto Z
	}
	if ad == -1 {
		goto U
	}
	as = O + -1000000000
	bx = ad + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	goto u
r:
	aq = base.B2i32(uint32(w) <= uint32(t))
	goto s
V:
	bw = -1
	goto W
X:
	ar = t + 1000000000
	goto Y
v:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b5 = base.I32_div_u_s(b4, int32(1000))
	q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if -1 < q {
		by = q
		goto i
	}
	if q != int64(-9223372036854775807-1) {
		goto aa
	}
	y = 37
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(y)
	goto d
ab:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	aR = 60
	aS = base.I32_rem_u_s(E, aR)
	*(*uint8)(unsafe.Add(a, uint32(b)+54)) = uint8(aS)
	aT = 3600
	U = base.I32_div_u_s(E, aT)
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(U)
	aU = base.I32_div_u_s((E-U*aT)&65535, aR)
	*(*uint8)(unsafe.Add(a, uint32(b)+53)) = uint8(aU)
	if l1 != 0 {
		goto ac
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cj
	cP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cQ
	goto d
i:
	if uint64(by) < 20000000001 {
		I = q
		P = 0
		goto ad
	}
	bz = 1000
	bA = base.I64_div_s(q, bz)
	ae = q - bA*bz
	at = base.I32_wrap_i64(ae) * 1000
	if ae < 0 {
		goto ae
	}
	au = at
af:
	I = ae>>63 + bA
	P = au
ad:
	Q = 39
	x = P + b5
	if uint32(x) < uint32(P) {
		y = Q
		goto e
	}
	if 1000000 <= uint32(x) {
		goto ag
	}
	R = x
	u = I
ah:
	o = b + 24
	if u < -62167219200 {
		goto ai
	}
	if 253402300799 < u {
		goto aj
	}
	bD = u + 62167219200
	bE = base.I64_div_u_s(bD, int64(31536000))
	cM = base.I64_div_u_s(bD, int64(86400))
	if u < -62135683200 {
		bG = 0
		goto ak
	}
	bF = -1
	af = bE + bF
	cN = base.I64_div_u_s(af, int64(100))
	cO = base.I64_div_u_s(af, int64(400))
	bG = int64(uint64(af)>>2) - cN + cO ^ bF
ak:
	b6 = base.I32_rem_u_s(base.I32_wrap_i64(cM), int32(365))
	aw = base.I32_wrap_i64(bG + base.I64_extend_i32_u(b6))
	C = base.I32_wrap_i64(bE)
	ax = C & 65535
	b7 = base.I32_rem_u_s(ax, int32(100))
	if b7 == 0 {
		goto al
	}
	ay = C & 3
am:
	az = aw + 1
	if 32767 <= uint32(aw&65535) {
		goto an
	}
	aE = base.B2i32(ay == 0)
	aF = C
	c = az
ao:
	if aE != 0 {
		goto ap
	}
	aG = c & 65535
	if uint32(aG) < 32 {
		goto aq
	}
	if uint32(aG) < 60 {
		goto ar
	}
	aH = c & 65535
	if uint32(aH) < 91 {
		goto as
	}
	if uint32(aH) < 121 {
		goto at
	}
	aI = c & 65535
	if uint32(aI) < 152 {
		goto au
	}
	if uint32(aI) < 182 {
		goto av
	}
	aJ = c & 65535
	if uint32(aJ) < 213 {
		goto aw
	}
	if uint32(aJ) < 244 {
		goto ax
	}
	aK = c & 65535
	if uint32(aK) < 274 {
		goto ay
	}
	if uint32(aK) < 305 {
		goto az
	}
	if uint32(c&65535) < 335 {
		goto aA
	}
	e = 786432
	f = c + -78
b:
	bH = 86400
	ag = base.I64_rem_s(u, bH)
	if ag < 0 {
		goto aB
	}
	bI = ag
aC:
	*(*uint32)(unsafe.Add(a, uint32(o)+8)) = uint32(bI)
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f<<24 | e | aF&65535
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(cf)
j:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if cg == 0 {
		goto aD
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	y = ch
	goto e
aa:
	by = 0 - q
	goto i
ae:
	au = at + 1000000
	goto af
ag:
	av = base.I32_div_u_s(x, int32(1000000))
	bB = base.I64_extend_i32_u(av)
	bC = I + bB
	if base.B2i32(bB < 0)^base.B2i32(bC < I) != 0 {
		y = Q
		goto e
	}
	R = x - av*1000000
	u = bC
	goto ah
aj:
	cd = 38
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(cd)
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ce)
	goto j
ai:
	cb = 37
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(cb)
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(cc)
	goto j
al:
	b8 = base.I32_rem_u_s(ax, int32(400))
	ay = b8
	goto am
an:
	aA = C
	aB = az
aE:
	D = aA + -1
	aC = D & 65535
	b9 = base.I32_rem_u_s(aC, int32(100))
	if b9 == 0 {
		goto aF
	}
	S = D & 3
aG:
	if S != 0 {
		goto aH
	}
	aD = 366
aI:
	T = base.I32_extend16_s(aD + aB)
	if T < 1 {
		aA = D
		aB = T
		goto aE
	}
	aE = base.B2i32(S == 0)
	aF = D
	c = T
	goto ao
aF:
	ca = base.I32_rem_u_s(aC, int32(400))
	S = ca
	goto aG
aH:
	aD = 365
	goto aI
aJ:
	e = 655360
	f = c + -18
	goto b
aK:
	e = 589824
	f = c + 12
	goto b
aL:
	e = 524288
	f = c + 43
	goto b
aM:
	e = 458752
	f = c + 74
	goto b
aN:
	e = 393216
	f = c + 104
	goto b
aO:
	e = 327680
	f = c + -121
	goto b
aP:
	e = 262144
	f = c + -91
	goto b
aQ:
	e = 196608
	f = c + -60
	goto b
aR:
	e = 131072
	f = c + -31
	goto b
aS:
	e = 65536
	f = c
	goto b
az:
	e = 655360
	f = c + -17
	goto b
ay:
	e = 589824
	f = c + 13
	goto b
ax:
	e = 524288
	f = c + 44
	goto b
aw:
	e = 458752
	f = c + 75
	goto b
av:
	e = 393216
	f = c + 105
	goto b
au:
	e = 327680
	f = c + -120
	goto b
at:
	e = 262144
	f = c + -90
	goto b
as:
	e = 196608
	f = c + -59
	goto b
ar:
	e = 131072
	f = c + -31
	goto b
aq:
	e = 65536
	f = c
	goto b
k:
	e = 720896
	f = aQ
	goto b
ap:
	aL = c & 65535
	if uint32(aL) < 32 {
		goto aS
	}
	if uint32(aL) < 61 {
		goto aR
	}
	aM = c & 65535
	if uint32(aM) < 92 {
		goto aQ
	}
	if uint32(aM) < 122 {
		goto aP
	}
	aN = c & 65535
	if uint32(aN) < 153 {
		goto aO
	}
	if uint32(aN) < 183 {
		goto aN
	}
	aO = c & 65535
	if uint32(aO) < 214 {
		goto aM
	}
	if uint32(aO) < 245 {
		goto aL
	}
	aP = c & 65535
	if uint32(aP) < 275 {
		goto aK
	}
	if uint32(aP) < 306 {
		goto aJ
	}
	if uint32(c&65535) < 336 {
		goto aT
	}
	e = 786432
	f = c + -79
	goto b
aA:
	aQ = c + -48
	goto k
aT:
	aQ = c + -49
	goto k
aB:
	bI = ag + bH
	goto aC
aD:
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(E) < 86400 {
		goto ab
	}
	y = Q
	goto e
ac:
	aV = l1 >> 31
	if !(l1^aV-aV < 86400) {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 2
		ck = 17
		*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ck)
		goto d
	}
	aW = 0
	V = b + 56
	z = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	cl = base.I32_rem_u_s(z, int32(100))
	if cl == aW {
		goto aU
	}
	aX = z & 3
aV:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	l = base.B2i32(aX == 0)
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	switch cn + -1 {
	case 0:
		j = i
		goto c
	case 1:
		goto aW
	case 2:
		goto aX
	case 3:
		goto aY
	case 4:
		goto aZ
	case 5:
		goto a0
	case 6:
		goto a1
	case 7:
		goto a2
	case 8:
		goto a3
	case 9:
		goto a4
	case 10:
		goto a5
	default:
	}
	j = l + i + 334
c:
	bJ = base.I64_extend_i32_u(z)
	if z != 0 {
		goto a6
	}
	bL = 0
a7:
	J = (bJ*365+base.I64_extend_i32_u(j+-1)&65535+bL)*86400 + -62167219200 + base.I64_extend_i32_s(l1) + base.I64_extend_i32_u(U*3600) + base.I64_extend_i32_u(aU*60)&65532 + base.I64_extend_i32_u(aS)
	if uint64(J+20000000000) < 40000000001 {
		ai = J
		W = aW
		goto a8
	}
	bM = 1000
	bN = base.I64_div_s(J, bM)
	ah = J - bN*bM
	aZ = base.I32_wrap_i64(ah) * 1000
	if ah < 0 {
		goto a9
	}
	a0 = aZ
ba:
	ai = ah>>63 + bN
	W = a0
a8:
	a1 = 39
	A = W + R
	if uint32(A) < uint32(W) {
		Z = a1
		goto f
	}
	if 999999 < uint32(A) {
		goto T
	}
	v = ai
	a4 = A
	goto g
aU:
	cm = base.I32_rem_u_s(z, int32(400))
	aX = cm
	goto aV
a5:
	j = l + i + 304
	goto c
a4:
	j = l + i + 273
	goto c
a3:
	j = l + i + 243
	goto c
a2:
	j = l + i + 212
	goto c
a1:
	j = l + i + 181
	goto c
a0:
	j = l + i + 151
	goto c
aZ:
	j = l + i + 120
	goto c
aY:
	j = l + i + 90
	goto c
aX:
	j = l + i + 59
	goto c
aW:
	j = i + 31
	goto c
a6:
	bK = bJ + -1
	aY = base.I32_wrap_i64(bK) & 65535
	co = base.I32_div_u_s(aY, int32(100))
	cp = base.I32_div_u_s(aY, int32(400))
	bL = int64(uint64(bK)>>2) - base.I64_extend_i32_u(co) + base.I64_extend_i32_u(cp) + 1
	goto a7
a9:
	a0 = aZ + 1000000
	goto ba
y:
	cy = 38
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(cy)
	cz = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cz)
	goto h
x:
	cw = 37
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(cw)
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cx)
	goto h
A:
	ct = base.I32_rem_u_s(a6, int32(400))
	a7 = ct
	goto B
C:
	a9 = F
	ba = a8
bb:
	G = a9 + -1
	bb = G & 65535
	cu = base.I32_rem_u_s(bb, int32(100))
	if cu == 0 {
		goto bc
	}
	X = G & 3
bd:
	if X != 0 {
		goto be
	}
	bc = 366
bf:
	Y = base.I32_extend16_s(bc + ba)
	if Y < 1 {
		a9 = G
		ba = Y
		goto bb
	}
	bd = base.B2i32(X == 0)
	be = G
	d = Y
	goto D
bc:
	cv = base.I32_rem_u_s(bb, int32(400))
	X = cv
	goto bd
be:
	bc = 365
	goto bf
bg:
	g = 655360
	h = d + -18
	goto a
bh:
	g = 589824
	h = d + 12
	goto a
bi:
	g = 524288
	h = d + 43
	goto a
bj:
	g = 458752
	h = d + 74
	goto a
bk:
	g = 393216
	h = d + 104
	goto a
bl:
	g = 327680
	h = d + -121
	goto a
bm:
	g = 262144
	h = d + -91
	goto a
bn:
	g = 196608
	h = d + -60
	goto a
bo:
	g = 131072
	h = d + -31
	goto a
bp:
	g = 65536
	h = d
	goto a
O:
	g = 655360
	h = d + -17
	goto a
N:
	g = 589824
	h = d + 13
	goto a
M:
	g = 524288
	h = d + 44
	goto a
L:
	g = 458752
	h = d + 75
	goto a
K:
	g = 393216
	h = d + 105
	goto a
J:
	g = 327680
	h = d + -120
	goto a
I:
	g = 262144
	h = d + -90
	goto a
H:
	g = 196608
	h = d + -59
	goto a
G:
	g = 131072
	h = d + -31
	goto a
F:
	g = 65536
	h = d
	goto a
l:
	g = 720896
	h = bp
	goto a
E:
	bk = d & 65535
	if uint32(bk) < 32 {
		goto bp
	}
	if uint32(bk) < 61 {
		goto bo
	}
	bl = d & 65535
	if uint32(bl) < 92 {
		goto bn
	}
	if uint32(bl) < 122 {
		goto bm
	}
	bm = d & 65535
	if uint32(bm) < 153 {
		goto bl
	}
	if uint32(bm) < 183 {
		goto bk
	}
	bn = d & 65535
	if uint32(bn) < 214 {
		goto bj
	}
	if uint32(bn) < 245 {
		goto bi
	}
	bo = d & 65535
	if uint32(bo) < 275 {
		goto bh
	}
	if uint32(bo) < 306 {
		goto bg
	}
	if uint32(d&65535) < 336 {
		goto bq
	}
	g = 786432
	h = d + -79
	goto a
P:
	bp = d + -48
	goto l
bq:
	bp = d + -49
	goto l
Q:
	bT = al + bS
	goto R
S:
	H = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(H) < 86400 {
		goto w
	}
	Z = a1
	goto f
}
func Fn10490(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, b, J, af, K, g, o, e, ag, L, l, s, t, ah, ai, aj int32
	var d, c, f, u, N, h, i, ak, al, O, am, an, ao, ap, aq, P int32
	var ar, Q, as, at, au, av, y, p, q, aw, ax, r, ay, az, aA, aB int32
	var z, v, R, S, aC, j, A, T, U, aD, V, W, B, C, aE, aF int32
	var aG, aH, aI, D, aJ, X, aK, aL, aM, aN, w, E, aO, n, aP, aQ int32
	var aR, aS, Y, x, Z, aT, k, F, aa, ab, aU, ac, ad, G, H, aV int32
	var aW, aX, aY, aZ, I, a0 int32
	var a1, a2 int64
	_ = aK
	ae = m.G0
	b = ae - 64
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J != 1 {
		goto p
	}
	K = l0 + 4
q:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(K)))
	if e == 0 {
		goto c
	}
	if uint32(e) < uint32(g) {
		goto r
	}
	if g == e {
		goto c
	}
s:
	Fn11158(m, o, g, e, g, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = h + N
	if i == 0 {
		goto e
	}
	if uint32(i) < uint32(d) {
		goto t
	}
	if i == d {
		goto e
	}
u:
	Fn11158(m, c, d, i, d, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	d = e
	c = o
	f = l
	u = t
	goto d
v:
	Fn8571(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = aj
	c = ai
	f = 0
	u = 1
	goto d
p:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if af == 0 {
		goto w
	}
	K = l0 + 12
	goto q
c:
	L = o + e
	l = g - e
	if g == e {
		t = 1
		goto j
	}
	s = Fn12723(m, l)
	a = m.M
	if s == 0 {
		goto v
	}
	if l == 0 {
		t = s
		goto j
	}
	base.MemoryCopy(m, s, L, l)
	t = s
j:
	if uint32(e) <= uint32(g) {
		goto x
	}
	d = g
	c = o
	f = l
	u = t
	goto d
r:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(o+e))))
	if ag < -64 {
		goto s
	}
	goto c
x:
	if e == 0 {
		goto f
	}
	if uint32(g) <= uint32(e) {
		goto f
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if -65 < ah {
		goto f
	}
	Fn8594(m, 20105404, 97, 20106360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if d == i {
		O = N
		goto y
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+i))))
	O = base.B2i32(al != 47)
y:
	if h == 0 {
		goto g
	}
	if uint32(h) < uint32(d) {
		goto z
	}
	if h == d {
		goto g
	}
A:
	Fn11158(m, c, d, 0, h, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(c+i))))
	if ak < -64 {
		goto u
	}
	goto e
g:
	switch h + -2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
	}
a:
	p = 2
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(d) < uint32(q) {
		goto k
	}
	if q == 0 {
		goto h
	}
	if uint32(d) <= uint32(q) {
		goto h
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(c+q))))
	if -65 < aw {
		goto h
	}
	Fn8594(m, 20105404, 97, 20106456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	am = int32(*(*int8)(unsafe.Add(a, uint32(c+h))))
	if am < -64 {
		goto A
	}
	goto g
i:
	p = y
	goto b
F:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av != 1701603686 {
		goto a
	}
	y = 0
	goto i
C:
	P = 1
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Q = c + 2
	as = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if (ar^29559|(as^115))&65535 == 0 {
		y = P
		goto i
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if (at^29798|(au^112))&65535 == 0 {
		y = P
		goto i
	}
	goto a
B:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aq != 29559 {
		goto a
	}
	p = 1
	goto b
E:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if ao^1886680168|(ap^115) != 0 {
		goto a
	}
	p = 1
	goto b
D:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an != 1886680168 {
		goto F
	}
	p = 1
	goto b
k:
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	r = l0 + 16
	ay = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	a1 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	if O != 0 {
		goto G
	}
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(az)
	Fn12290(m, b+16, b+24, p&255, b+63, l1, l1+l2)
	a = m.M
H:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aO
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(r))) = a2
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if J == 0 {
		goto I
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n - d + aP
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aQ != 1 {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n - d + aR
J:
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(f) <= uint32(aS-n) {
		goto K
	}
	Y = 16
	x = l0 + Y
	Z = 1
	aT = m.G0
	k = aT - Y
	m.G0 = k
	F = f + n
	if uint32(f) <= uint32(F) {
		goto L
	}
	aa = 0
	Fn8633(m, aa, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	goto k
G:
	if l2 != 0 {
		goto M
	}
	w = l1
	E = 0
l:
	Fn12277(m, b+8, b+24, w, w+E)
	a = m.M
	goto H
M:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aA != 47 {
		w = l1
		E = l2
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 2 < uint32(aB-z) {
		D = z
		goto m
	}
	v = b + 24
	R = 3
	S = 1
	aC = m.G0
	j = aC - 16
	m.G0 = j
	A = R + z
	if uint32(R) <= uint32(A) {
		goto N
	}
	T = 0
	Fn8633(m, T, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = aJ + D
	aK = 0
	aL = int32(*(*uint16)(unsafe.Add(a, _consts[139])))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(aL)
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	*(*uint8)(unsafe.Add(a, uint32(X)+2)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 3
	if l2 == 1 {
		goto O
	}
	aN = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if aN < -64 {
		goto P
	}
O:
	w = l1 + 1
	E = l2 + -1
	goto l
Q:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	D = aI
	goto m
N:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	aD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	V = 8
	W = U << 1
	if uint32(A) < uint32(W) {
		goto R
	}
	B = A
S:
	if uint32(B) < uint32(V) {
		goto T
	}
	C = B
U:
	Fn12274(m, j+4, U, aD, C, S, S)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aE != 1 {
		goto V
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, aF, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	B = W
	goto S
T:
	C = V
	goto U
V:
	aH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = C
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aH
	m.G0 = j + 16
	goto Q
P:
	Fn11158(m, l1, l2, 1, l2, 20105284)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = b + 64
	return
o:
	if f == 0 {
		goto W
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, a0+I, u, f)
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = I + f
	Fn12726(m, u)
	a = m.M
	goto n
K:
	if f != 0 {
		I = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n + f
	goto n
X:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	I = aZ
	goto o
L:
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	aU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ac = 8
	ad = ab << 1
	if uint32(F) < uint32(ad) {
		goto Y
	}
	G = F
Z:
	if uint32(G) < uint32(ac) {
		goto aa
	}
	H = G
ab:
	Fn12274(m, k+4, ab, aU, H, Z, Z)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aV != 1 {
		goto ac
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8633(m, aW, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	G = ad
	goto Z
aa:
	H = ac
	goto ab
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = H
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aY
	m.G0 = k + 16
	goto X
}
func Fn10502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, n, T, w, x, U, V, h, W, y, X, z, A, Y, Z int32
	var f, B, d, aa, i, o, p, c, C, D, ab, ac, j, ad, k, l int32
	var q, E, e, F, ae, r, s, t, u, G, v, H, I, af, ag, ah int32
	var ai, aj, ak, al, J, K, am, an, g, ao, L, N int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, O, P int64
	var Q, R, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM float64
	S = m.G0
	b = S - 112
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if n == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn10249(m, b+40, T+8, l2, l3)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if x == -1 {
		goto i
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
c:
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = n
a:
	m.G0 = b + 112
	return
h:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if z == 2 {
		goto j
	}
	A = z
k:
	if A&1 == 0 {
		goto l
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if Y&255 == 0 {
		goto m
	}
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn10249(m, b+40, Z+8, l2, l3)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if B == -1 {
		goto n
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	goto a
i:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn10576(m, b+40, U, V, h, w, l2)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if W != -1 {
		at = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = at
		au = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = au
		av = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = av
		aw = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
		ax = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ax
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = y + 1
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	goto c
p:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8571(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if af != 2 {
		goto r
	}
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(ag)
r:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	Fn10370(m, b+40, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ai != 1 {
		goto s
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = R
	aD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = Q
	aE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = P
	aF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = O
	aG = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aG
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aj
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[101]))
	if ak < al {
		goto t
	}
	Fn8601(m, f)
	a = m.M
	goto a
m:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d != 0 {
		goto u
	}
	o = 1
d:
	p = Fn12723(m, 72)
	a = m.M
	if p == 0 {
		goto p
	}
	c = b + 8
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if C < 0 {
		goto v
	}
	D = 3
w:
	switch D {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
b:
	I = b + 40
	Fn10560(m, I, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -2147483633
	base.MemoryCopy(m, p, I, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
j:
	A = X
	goto k
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = Fn12723(m, d)
	a = m.M
	if i == 0 {
		goto q
	}
	if d == 0 {
		o = i
		goto d
	}
	base.MemoryCopy(m, i, aa, d)
	o = i
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	goto b
e:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8633(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8633(m, 4, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
	if H < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	goto b
C:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
	if 0 <= G {
		goto E
	}
	goto e
B:
	E = -1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ae != E {
		goto H
	}
	s = F
	t = E
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	aM = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aM
	goto b
z:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j != 0 {
		goto I
	}
	q = 4
g:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aC
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(ab)
	goto b
v:
	D = C ^ -2147483648
	goto w
I:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = j << 2
	l = Fn12722(m, k)
	a = m.M
	if l == 0 {
		goto G
	}
	if k == 0 {
		q = l
		goto g
	}
	base.MemoryCopy(m, l, ad, k)
	q = l
	goto g
H:
	if e == 0 {
		s = 1
		t = 0
		goto f
	}
	r = Fn12722(m, e)
	a = m.M
	if r == 0 {
		goto F
	}
	if e == 0 {
		goto J
	}
	base.MemoryCopy(m, r, F, e)
J:
	s = r
	t = e
	goto f
s:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10576(m, b+40, am, an, g, f, l2)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ao == -1 {
		goto K
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
t:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto a
}
func Fn10524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, b, ag, ah, ai, aj, i, u, ak, al, A, j, am, an, ao, ap int32
	var d, B, C, aq, ar, as, at, k, D, au, E, c, av, l, F, n int32
	var aw, ax, G, v, H, o, w, I, x, y, J, e, p, K, ay, z int32
	var q, L, az, aA, aB, r, aC, s, aD, N, O, f, aE, aF, P, Q int32
	var g, aG, aH, R, S, h, aI, aJ, T, U, aK, aL, aM, aN, V, W int32
	var t, aO int32
	var X, Y, Z, aa, aP, aQ, aR, aS, aT, aU, aV, aW, ab, ac, ad, ae int64
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	af = m.G0
	b = af - 208
	m.G0 = b
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if ag != 0 {
		goto o
	}
	Fn10563(m, b+160, l2)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ah == 0 {
		goto p
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = aa
	aP = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = Z
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = Y
	aR = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = X
	aS = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aS
	ai = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ai
d:
	m.G0 = b + 208
	return
i:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	goto i
j:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ba
	Fn10570(m, l0, b+160, l2)
	a = m.M
	goto d
e:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto k
	}
	Fn2144(m, i)
	a = m.M
k:
	if u != 0 {
		goto q
	}
	t = b + 128
	a3 = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	goto j
f:
	q = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if q == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < L {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(az)
	Fn10563(m, b+160, l2)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aA != 1 {
		goto r
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = ae
	aX = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = ad
	aY = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = ac
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = ab
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a0
	aB = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aB
	r = b + 44
	aC = 0
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	aD = *(*int32)(unsafe.Add(a, _consts[101]))
	if aC < aD {
		goto s
	}
	Fn8601(m, s)
	a = m.M
g:
	f = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if f == 0 {
		goto a
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[101]))
	if aE < aF {
		goto t
	}
	Fn8601(m, f)
	a = m.M
a:
	g = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if g == 0 {
		goto b
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[101]))
	if aG < aH {
		goto u
	}
	Fn8601(m, g)
	a = m.M
b:
	h = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if h == 0 {
		goto c
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[101]))
	if aI < aJ {
		goto v
	}
	Fn8601(m, h)
	a = m.M
w:
	goto d
x:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	z = ay
	goto f
z:
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	e = b + 128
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
	l = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if l == 0 {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if F < 1073741824 {
		v = l
		H = F
		goto m
	}
	o = l
h:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
D:
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x != 0 {
		goto E
	}
	z = 0
	goto f
p:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(b)+164))
	u = Fn862(m, aj, i)
	a = m.M
	if u != 0 {
		goto e
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	A = al + 88
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ak
	if j == 0 {
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+4))
	an = *(*int32)(unsafe.Add(a, _consts[103]))
	if an == 2 {
		goto F
	}
	ao = 0
	ap = m.G0
	d = ap - 16
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = ao
	C = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b + 207
	aq = *(*int32)(unsafe.Add(a, _consts[103]))
	if aq != 2 {
		goto G
	}
	Fn4273(m, C)
	a = m.M
	ar = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = B
	as = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if as == ar {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = d + 16
F:
	at = *(*int32)(unsafe.Add(a, _consts[104]))
	if am == at {
		goto x
	}
	k = b + 128
	D = 0
	au = m.G0
	E = 48
	c = au - E
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(D)
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(av)
	Fn11411(m, c+36, c+47)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = aW
	m.G0 = c + E
	goto e
G:
	Fn11406(m, d+4)
	a = m.M
	goto n
m:
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
	o = v
	goto h
C:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if n == 0 {
		o = 0
		goto h
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[101]))
	if ax <= aw {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		o = n
		goto h
	}
	v = n
	H = G
	goto m
E:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if J < 1073741824 {
		goto y
	}
	z = y
	goto f
B:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(p))) = 19765396
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(K)
	goto e
r:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = a2
	aK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn10416(m, b, aM, b+64)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	if aN == 0 {
		goto i
	}
	goto j
s:
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = O
	if O != 0 {
		goto g
	}
	Fn2144(m, s)
	a = m.M
	goto g
t:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
u:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
	goto b
c:
	goto w
v:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
	goto c
}
func Fn10692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ah, b, ai, E, F, aj, ak, al, am, G, H, I, y, J, K, L int32
	var h, an, p, z, d, q, A, ao, ap, N, aq, ar, as, g, at, r int32
	var au, av, O, s, aw, ax, ay, az, j, P, Q, aA, aB, aC, aD, t int32
	var R, aE, S, c, aF, k, u, T, v, U, V, W, e, l, X, aG int32
	var aH, aI, aJ, Y, aK, n, Z, aL, aa, ab, ac, ad, aM, B, aN, i int32
	var w, C, ae, af, o, f, x, D, ag int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	ah = m.G0
	b = ah - 160
	m.G0 = b
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if E == 2 {
		goto n
	}
	F = E
o:
	if F&1 == 0 {
		goto p
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	if aj&255 == 0 {
		goto q
	}
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 254 <= uint32((ak+-1)&255) {
		goto r
	}
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(al)
r:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn10728(m, b+72, am, l2, l3)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H != -1 {
		goto s
	}
	if G == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	y = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741824 <= J {
		L = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
	K = *(*int32)(unsafe.Add(a, uint32(I)))
	if K == 0 {
		goto c
	}
	L = K
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
a:
	m.G0 = b + 160
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
e:
	if r != 0 {
		goto u
	}
	e = b + 8
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
v:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if aG == 3 {
		goto w
	}
	aH = Fn8991(m, e)
	a = m.M
	Y = aH
x:
	aK = *(*int32)(unsafe.Add(a, uint32(Y)))
	n = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
y:
	aL = Fn4118(m, n, l)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto f
	}
	Fn2144(m, n)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto g
	}
	Fn2144(m, l)
	a = m.M
g:
	if aL != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	a0 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a7
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aM
	goto a
A:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	goto a
C:
	Fn8571(m, 1, l3)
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
	Fn8571(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if -1 < l3 {
		goto F
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn4116(m, ap, 16907809)
	a = m.M
	g = ao
b:
	if g == 0 {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	r = Fn862(m, at, g)
	a = m.M
	if r == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	U = 0
	goto d
q:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h != 0 {
		goto H
	}
	z = 1
h:
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto D
	}
	if l3 == 0 {
		A = 1
		goto i
	}
	q = Fn12723(m, l3)
	a = m.M
	if q == 0 {
		goto C
	}
	if l3 == 0 {
		A = q
		goto i
	}
	base.MemoryCopy(m, q, l2, l3)
	A = q
i:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
n:
	F = ai
	goto o
H:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = Fn12723(m, h)
	a = m.M
	if p == 0 {
		goto E
	}
	if h == 0 {
		z = p
		goto h
	}
	base.MemoryCopy(m, p, an, h)
	z = p
	goto h
F:
	if l2 != 0 {
		N = 0
		aq = Fn3050(m, l2, l3, 1, N, N)
		a = m.M
		g = aq
		goto b
	}
	if l3 == 0 {
		g = 20275416
		goto b
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn4116(m, as, 16907861)
	a = m.M
	g = ar
	goto b
G:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	O = av + 88
	s = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = au
	if s == 0 {
		goto I
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ax = *(*int32)(unsafe.Add(a, _consts[103]))
	if ax == 2 {
		goto J
	}
	ay = 0
	az = m.G0
	j = az - 16
	m.G0 = j
	P = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = ay
	Q = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 159
	aA = *(*int32)(unsafe.Add(a, _consts[103]))
	if aA != 2 {
		goto K
	}
	Fn4273(m, Q)
	a = m.M
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = P
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if aC == aB {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = j + 16
J:
	aD = *(*int32)(unsafe.Add(a, _consts[104]))
	if aw == aD {
		goto A
	}
	t = b + 120
	R = 0
	aE = m.G0
	S = 48
	c = aE - S
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(R)
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aF)
	Fn11411(m, c+36, c+47)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = aR
	m.G0 = c + S
L:
	v = b + 120
	aS = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	U = 1
	goto d
I:
	k = b + 120
	u = Fn12722(m, 8)
	a = m.M
	if u != 0 {
		goto M
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn11406(m, j+4)
	a = m.M
	goto j
M:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = 19765396
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(T)
	goto L
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	goto a
z:
	a8 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	B = b + 72 | 4
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 0 {
		goto N
	}
	C = 1
k:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483613
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	af = 72
	o = b + af
	f = Fn12722(m, af)
	a = m.M
	if f == ae {
		goto O
	}
	if l3 == 0 {
		D = 1
		goto l
	}
	x = Fn12722(m, l3)
	a = m.M
	if x == 0 {
		goto P
	}
	if l3 == 0 {
		D = x
		goto l
	}
	base.MemoryCopy(m, x, l2, l3)
	D = x
l:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = -1
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	bc = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	Fn9035(m, b+40)
	a = m.M
	goto a
m:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aI != 1 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aJ != 0 {
		goto m
	}
	Y = b + 32
	goto x
Q:
	Fn8633(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	w = Fn12722(m, i)
	a = m.M
	if w == 0 {
		goto Q
	}
	if i == 0 {
		C = w
		goto k
	}
	base.MemoryCopy(m, w, aN, i)
	C = w
	goto k
P:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10724(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, i, f, y int64
	var ae, b, af, z, ag, ah, s, A, ai, B, C, aj, ak, c, t, p int32
	var u, D, E, al, d, F, q, v, am, e, G, r, w, an, x, H int32
	var ao, ap, aq, ar, j, k, l, n, g, h, I, J, as int32
	_ = an
	o = 0
	ae = m.G0
	b = ae - 48
	m.G0 = b
	Fn10195(m, b+24, l1, l2)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if af != 1 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch ah + -1 {
	case 0, 1:
		goto j
	default:
	case 13:
		goto k
	}
d:
	Fn10196(m, b+12, l1, l2)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B == -2 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn10195(m, b+24, C, aj)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ak == 0 {
		goto m
	}
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto n
	}
	t = 1
	if l2 == 0 {
		u = t
		goto e
	}
	p = Fn12723(m, l2)
	a = m.M
	if p == 0 {
		goto o
	}
	if l2 == 0 {
		u = p
		goto e
	}
	base.MemoryCopy(m, p, l1, l2)
	u = p
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	D = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = D
	E = 0
	N = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = N
	O = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O
	P = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = R
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch al + D {
	case 0:
		goto p
	case 1:
		goto q
	default:
		j = E
		k = t
		l = c
		i = o
	}
b:
	if B < 1 {
		n = j
		g = k
		h = l
		f = i
		goto a
	}
	Fn12726(m, C)
	a = m.M
	n = j
	g = k
	h = l
	f = i
a:
	if n == -1 {
		goto r
	}
	I = g
	J = h
	y = f
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
t:
	m.G0 = b + 48
	return
r:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(as)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto t
c:
	j = E
	k = t
	l = c
	i = o
	goto b
f:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn12726(m, ar)
	a = m.M
	goto c
o:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aq != 0 {
		goto f
	}
	goto c
p:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ap == 0 {
		goto c
	}
	goto f
m:
	x = -1
	H = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if H == x {
		goto y
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+40))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+36))
	j = x
	k = ao
	l = H
	i = ac
	goto b
l:
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto v
	}
	G = 1
	if l2 == 0 {
		w = G
		goto g
	}
	r = Fn12723(m, l2)
	a = m.M
	if r == 0 {
		goto u
	}
	if l2 == 0 {
		w = r
		goto g
	}
	base.MemoryCopy(m, r, l1, l2)
	w = r
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = -1
	an = 0
	X = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ab
	I = G
	J = e
	y = o
	goto s
k:
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto x
	}
	F = 1
	if l2 == 0 {
		v = F
		goto h
	}
	q = Fn12723(m, l2)
	a = m.M
	if q == 0 {
		goto w
	}
	if l2 == 0 {
		v = q
		goto h
	}
	base.MemoryCopy(m, q, l1, l2)
	v = q
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	am = 0
	S = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = S
	T = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = T
	U = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = U
	V = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = V
	W = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = W
	n = am
	g = F
	h = d
	f = o
	goto a
j:
	if ag == 0 {
		goto d
	}
	Fn12726(m, z)
	a = m.M
	goto d
i:
	s = -1
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if A != s {
		K = *(*int64)(unsafe.Add(a, uint32(b)+40))
		ai = *(*int32)(unsafe.Add(a, uint32(b)+36))
		n = s
		g = ai
		h = A
		f = K
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+40))
	n = s
	g = 0
	h = -2147483648
	f = L
	goto a
y:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+40))
	j = x
	k = z
	l = -2147483648
	i = ad
	goto b
}
func Fn10840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, i, D, l, n, E, F, g, G, H, o, I, p, q, J int32
	var K, e, r, d, L, h, j, k, c, s, t, N, O, P, Q, R int32
	var S, T, u, v, U, V, f, W, X, w, x int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, y, z, A int64
	var B, al, am, an, ao, ap, aq, ar, as, at int64
	C = m.G0
	b = C - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn10252(m, b+40, D+8, l2, l3)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if n == -1 {
		goto e
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
b:
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = i
a:
	m.G0 = b + 80
	return
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if p == 2 {
		goto f
	}
	q = p
g:
	if q&1 == 0 {
		goto h
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if J&255 == 0 {
		goto i
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn10252(m, b+40, K+8, l2, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if r == -1 {
		goto j
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	goto a
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10369(m, b+40, E, F, g, l, G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if H != -1 {
		ac = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac
		ad = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ad
		ae = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae
		af = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
		ag = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ag
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto b
l:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8571(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if N != 2 {
		goto n
	}
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(O)
n:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	Fn10370(m, b+40, P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Q != 1 {
		goto o
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = B
	al = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = A
	am = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = z
	an = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = y
	ao = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ao
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = R
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[101]))
	if S < T {
		goto p
	}
	Fn8601(m, e)
	a = m.M
	goto a
i:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d != 0 {
		goto q
	}
	j = 1
c:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
r:
	t = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483633
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
f:
	q = I
	goto g
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = Fn12723(m, d)
	a = m.M
	if h == 0 {
		goto m
	}
	if d == 0 {
		j = h
		goto c
	}
	base.MemoryCopy(m, h, L, d)
	j = h
	goto c
o:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10369(m, b+40, U, V, f, e, W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if X == -1 {
		goto s
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
p:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto a
}
func Fn10989(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bs, bt, b, S, T, bu, bv, au, h, av, aw, ax, ay, az, al, aA int32
	var bw, aB, bx, e, aC, i, p, j, by, am, an, aD, bz, bA, r, s int32
	var bB, bC, U, V, F, bD, ao, ap, bE, t, G, aE, aF, aG, u, bF int32
	var W, bG, bH, bI, X, aH, aI, aJ, aK, aL, d, k, l, bJ, Y, H int32
	var bK, bL, v, bM, I, bN, w, bO, bP, J, K, L, aM, bQ, bR, x int32
	var N, aN, aO, aP, y, bS, Z, bT, bU, bV, aa, aQ, aR, aS, aT, bW int32
	var ab, ac, z, q, bX, bY, aU, aq, O, bZ, A, P, aV, aW, aX, B int32
	var b0, ad, b1, b2, b3, ae, aY, aZ, a0, a1, b4, b5, a2, a3, f, g int32
	var ar, b6, b7, b8, b9, ca, a4, cb, as, cc, cd, ce, C, Q, R, cf int32
	var cg, a5, af, a6, a7, a8, a9, ba, n, o, at, ch, ci, cj, bb, bc int32
	var ck, ag, cl, cm, bd, ah, cn, co, cp, cq, D, be, bf, cr, cs, ct int32
	var cu, ai, bg, cv, bh, c, cw, E, aj, bi, bj, bk, bl, bm, ak, bn int32
	var bo int32
	var cx, cy, cz, cA, bp, cB, cC, cD, cE, cF, cG, cH, cI, cJ, bq, cK int64
	var cL, cM, cN, cO, cP, cQ, cR, cS, br, cT, cU, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, c5 int64
	bs = 0
	bt = m.G0
	b = bt - 112
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[51])))
	if T == bs {
		goto H
	}
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[51]))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[52]))) = bv + -1
	Fn2197(m, T)
	a = m.M
	h = T
I:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+3836)))
	ay = ax + 4
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	al = h + -8
	*(*int32)(unsafe.Add(a, uint32(az))) = al
	aA = h + -4
	bw = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = az | bw&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = av
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = av
	aB = aw + 3824
	bx = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bx + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = ax
	*(*int32)(unsafe.Add(a, uint32(ay))) = al
	e = h
J:
	if e == 0 {
		goto K
	}
	aC = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if j == 0 {
		goto h
	}
	if uint32(j) < uint32(i) {
		goto L
	}
	if i == j {
		goto h
	}
M:
	Fn8634(m, p, i, j, i, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8570(m, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn11158(m, ac, ab, q, z, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 112
	return
P:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
	goto d
q:
	O = b + 24
	bZ = m.G0
	A = bZ - 48
	m.G0 = A
	P = Fn3049(m, 19594603, 4)
	a = m.M
	if P == 0 {
		goto Q
	}
	if aq == 0 {
		goto R
	}
	aV = Fn3049(m, aq, aU)
	a = m.M
	if aV != 0 {
		B = aV
		goto i
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aU = z - q
	aq = ac + q
	goto q
r:
	if z == ab {
		goto j
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(ac+z))))
	if bY <= -65 {
		goto c
	}
	goto j
S:
	bX = int32(*(*int8)(unsafe.Add(a, uint32(ac+q))))
	if bX <= -65 {
		goto c
	}
	goto r
K:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	au = Fn4220(m, 20190240)
	a = m.M
	if au != 0 {
		h = au
		goto I
	}
	Fn1777(m, 20193444)
	a = m.M
	e = 0
	goto J
T:
	F = b + 24
	bD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ao != 0 {
		goto U
	}
	ap = 0
V:
	bE = m.G0
	t = bE - 48
	m.G0 = t
	G = Fn3049(m, 19594607, 8)
	a = m.M
	if G == 0 {
		goto W
	}
	if ap == 0 {
		goto X
	}
	aE = Fn3049(m, ap, ao)
	a = m.M
	if aE != 0 {
		u = aE
		goto k
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	am = 1
	an = 0
	if uint32(i-j) < 3 {
		U = am
		V = an
		goto l
	}
	aD = p + j
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aD+2))))
	if (bz^12090|(bA^47))&65535 != 0 {
		U = am
		V = an
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	s = j + 3
	if uint32(r) <= uint32(s) {
		U = am
		V = an
		goto l
	}
	if uint32(i) < uint32(r) {
		goto m
	}
	if s == 0 {
		goto Y
	}
	bB = int32(*(*int8)(unsafe.Add(a, uint32(p+s))))
	if bB <= -65 {
		goto m
	}
Y:
	if r == i {
		goto Z
	}
	bC = int32(*(*int8)(unsafe.Add(a, uint32(p+r))))
	if bC <= -65 {
		goto m
	}
Z:
	U = p + s
	V = r - s
l:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(aC))) = U
	goto T
L:
	by = int32(*(*int8)(unsafe.Add(a, uint32(p+j))))
	if by < -64 {
		goto M
	}
	goto h
m:
	Fn8634(m, p, i, s, r, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ap = bD
	goto V
aa:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if cB != 1 {
		goto ab
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cF
	goto e
ac:
	Fn8570(m, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bF = Fn1807(m, e, G, u)
	a = m.M
	if -1 < bF {
		bp = 0
		goto ad
	}
	W = Fn4125(m)
	a = m.M
	if W == 0 {
		goto ae
	}
	bG = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bH = *(*int32)(unsafe.Add(a, _consts[103]))
	if bH == 2 {
		goto af
	}
	Fn8564(m, t+47)
	a = m.M
af:
	bI = *(*int32)(unsafe.Add(a, _consts[104]))
	if bG == bI {
		goto ac
	}
	Fn8565(m, t+8, W)
	a = m.M
ag:
	X = t + 8
	cx = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cA
	bp = 1
ad:
	*(*int64)(unsafe.Add(a, uint32(F))) = bp
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto s
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto s
	}
	Fn2144(m, u)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aK
	if aK != 0 {
		goto t
	}
	Fn2144(m, G)
	a = m.M
t:
	m.G0 = t + 48
	goto aa
X:
	aF = 20198636
	aG = *(*int32)(unsafe.Add(a, _consts[70]))
	if 1073741823 < aG {
		u = aF
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = aG + 1
	u = aF
	goto k
ae:
	Fn8566(m, t+8)
	a = m.M
	goto ag
ab:
	aL = b + 8
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if l == 0 {
		goto n
	}
	if uint32(l) < uint32(d) {
		goto ah
	}
	if d == l {
		goto n
	}
ai:
	Fn8634(m, k, d, l, d, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	L = b + 24
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bR = m.G0
	x = bR - 48
	m.G0 = x
	N = Fn3049(m, 19594615, 8)
	a = m.M
	if N == 0 {
		goto ak
	}
	if aM == 0 {
		goto al
	}
	aN = Fn3049(m, aM, bQ)
	a = m.M
	if aN != 0 {
		y = aN
		goto o
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Y = 0
	if 3 <= uint32(d-l) {
		goto am
	}
	J = l
	K = Y
f:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(aL))) = K
	goto aj
ah:
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(k+l))))
	if bJ < -64 {
		goto ai
	}
	goto n
g:
	Fn8634(m, k, d, I, w, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn8611(m, v, d, 20105548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	H = k + l
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(H+2))))
	if (bK^12090|(bL^47))&65535 != 0 {
		J = H
		K = Y
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if v == d {
		J = H
		K = Y
		goto f
	}
	if uint32(d) <= uint32(v) {
		goto an
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(k+v))))
	if bM != 58 {
		J = H
		K = Y
		goto f
	}
	I = v + 1
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	w = bN + -1
	if uint32(w) <= uint32(v) {
		goto g
	}
	if uint32(d) < uint32(w) {
		goto g
	}
	if I == d {
		goto u
	}
	bO = int32(*(*int8)(unsafe.Add(a, uint32(k+I))))
	if bO < -64 {
		goto g
	}
	if w == d {
		goto u
	}
	bP = int32(*(*int8)(unsafe.Add(a, uint32(k+w))))
	if bP <= -65 {
		goto g
	}
u:
	J = w - I
	K = k + I
	goto f
ao:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if cK != 1 {
		goto ap
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cO
	goto e
aq:
	Fn8570(m, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bS = Fn1807(m, e, N, y)
	a = m.M
	if -1 < bS {
		bq = 0
		goto ar
	}
	Z = Fn4125(m)
	a = m.M
	if Z == 0 {
		goto as
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bU = *(*int32)(unsafe.Add(a, _consts[103]))
	if bU == 2 {
		goto at
	}
	Fn8564(m, x+47)
	a = m.M
at:
	bV = *(*int32)(unsafe.Add(a, _consts[104]))
	if bT == bV {
		goto aq
	}
	Fn8565(m, x+8, Z)
	a = m.M
au:
	aa = x + 8
	cG = *(*int64)(unsafe.Add(a, uint32(aa)+24))
	*(*int64)(unsafe.Add(a, uint32(L)+32)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = cJ
	bq = 1
ar:
	*(*int64)(unsafe.Add(a, uint32(L))) = bq
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto v
	}
	Fn2144(m, y)
	a = m.M
v:
	aS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aT
	if aT != 0 {
		goto w
	}
	Fn2144(m, N)
	a = m.M
w:
	m.G0 = x + 48
	goto ao
al:
	aO = 20198636
	aP = *(*int32)(unsafe.Add(a, _consts[70]))
	if 1073741823 < aP {
		y = aO
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = aP + 1
	y = aO
	goto o
as:
	Fn8566(m, x+8)
	a = m.M
	goto au
ap:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if bW == 0 {
		aU = ao
		aq = 0
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(z) < uint32(q) {
		goto c
	}
	if uint32(ab) < uint32(z) {
		goto c
	}
	if q == ab {
		goto j
	}
	if q != 0 {
		goto S
	}
	goto r
av:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if cT != 1 {
		goto aw
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cX
	goto e
ax:
	Fn8570(m, ad)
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
i:
	b0 = Fn1807(m, e, P, B)
	a = m.M
	if -1 < b0 {
		br = 0
		goto ay
	}
	ad = Fn4125(m)
	a = m.M
	if ad == 0 {
		goto az
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	b2 = *(*int32)(unsafe.Add(a, _consts[103]))
	if b2 == 2 {
		goto aA
	}
	Fn8564(m, A+47)
	a = m.M
aA:
	b3 = *(*int32)(unsafe.Add(a, _consts[104]))
	if b1 == b3 {
		goto ax
	}
	Fn8565(m, A+8, ad)
	a = m.M
aB:
	ae = A + 8
	cP = *(*int64)(unsafe.Add(a, uint32(ae)+24))
	*(*int64)(unsafe.Add(a, uint32(O)+32)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = cS
	br = 1
ay:
	*(*int64)(unsafe.Add(a, uint32(O))) = br
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto x
	}
	Fn2144(m, B)
	a = m.M
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a0 {
		goto y
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a1
	if a1 != 0 {
		goto y
	}
	Fn2144(m, P)
	a = m.M
y:
	m.G0 = A + 48
	goto av
R:
	aW = 20198636
	aX = *(*int32)(unsafe.Add(a, _consts[70]))
	if 1073741823 < aX {
		B = aW
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = aX + 1
	B = aW
	goto i
az:
	Fn8566(m, A+8)
	a = m.M
	goto aB
aw:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+28)))
	if b4 != 1 {
		goto aC
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	a2 = 0
	a3 = Fn3050(m, 19594623, 4, 1, a2, a2)
	a = m.M
	if a3 != 0 {
		a6 = a3
		a7 = b5
		goto z
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	at = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(at+87))))
	if ch&32 != 0 {
		goto aD
	}
	if at == 20193232 {
		goto aE
	}
	ci = Fn2627(m, at, 20193232)
	a = m.M
	if ci == 0 {
		goto aF
	}
aE:
	cj = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, cj, 16792923)
	a = m.M
	ag = -1
A:
	if -1 < ag {
		goto B
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = cm + 88
	ah = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cl
	if ah == 0 {
		goto aG
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	co = *(*int32)(unsafe.Add(a, _consts[103]))
	if co == 2 {
		goto aH
	}
	cp = 0
	cq = m.G0
	D = cq - 16
	m.G0 = D
	be = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = cp
	bf = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = b + 111
	cr = *(*int32)(unsafe.Add(a, _consts[103]))
	if cr != 2 {
		goto aI
	}
	Fn4273(m, bf)
	a = m.M
	cs = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = be
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if ct == cs {
		goto C
	}
	Fn8563(m)
	a = m.M
C:
	m.G0 = D + 16
aH:
	cu = *(*int32)(unsafe.Add(a, _consts[104]))
	if cn == cu {
		goto N
	}
	ai = b + 72
	bg = 0
	cv = m.G0
	bh = 48
	c = cv - bh
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(bg)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(bg)
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(cw)
	Fn11411(m, c+36, c+47)
	a = m.M
	cY = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(ai))) = c1
	m.G0 = c + bh
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 1
B:
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto D
	}
	Fn2144(m, o)
	a = m.M
D:
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bm
	if bm != 0 {
		goto E
	}
	Fn2144(m, n)
	a = m.M
E:
	if -1 < ag {
		goto P
	}
	ak = b + 72
	c2 = *(*int64)(unsafe.Add(a, uint32(ak)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c5
	goto e
aJ:
	a9 = 20198636
	ba = *(*int32)(unsafe.Add(a, _consts[70]))
	if 1073741823 < ba {
		n = af
		o = a9
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = ba + 1
	n = af
	o = a9
	goto p
z:
	a8 = Fn1648(m, a7&65535)
	a = m.M
	if a8 != 0 {
		n = a6
		o = a8
		goto p
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f == 0 {
		C = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(f) < uint32(ar) {
		goto aK
	}
	if f == ar {
		goto F
	}
aL:
	Fn8634(m, g, ar, 0, f, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	a5 = 0
	af = Fn3050(m, 19594623, 4, 1, a5, a5)
	a = m.M
	if af == 0 {
		goto O
	}
	if cg&1 == 0 {
		goto aJ
	}
	a6 = af
	a7 = cf
	goto z
b:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(R)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(Q)
	goto aM
G:
	Q = 1
	R = 80
	goto b
a:
	Q = 0
	R = C
	goto b
F:
	switch f + -2 {
	case 0:
		goto aN
	case 1:
		goto aO
	case 2:
		goto aP
	case 3:
		goto aQ
	default:
		C = f
		goto a
	}
aK:
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(g+f))))
	if b6 < -64 {
		goto aL
	}
	goto F
aO:
	a4 = 1
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	as = g + 2
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if (cb^29559|(cc^115))&65535 != 0 {
		goto aR
	}
	Q = a4
	R = 443
	goto b
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if b9^1886680168|(ca^115) != 0 {
		C = f
		goto a
	}
	Q = 1
	R = 443
	goto b
aN:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if b8 == 29559 {
		goto G
	}
	C = f
	goto a
aP:
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b7 != 1886680168 {
		C = f
		goto a
	}
	goto G
aR:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if (cd^29798|(ce^112))&65535 != 0 {
		C = as
		goto a
	}
	Q = a4
	R = 21
	goto b
aD:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bb + 1
aS:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bc + 1
aT:
	ck = Fn1792(m, e, n, o)
	a = m.M
	ag = ck
	goto A
aF:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ag = -1
	goto A
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	E = b + 72
	aj = Fn12722(m, 8)
	a = m.M
	if aj != 0 {
		goto aU
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn11406(m, D+4)
	a = m.M
	goto C
aU:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aj))) = 19765396
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+28)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bi)
	goto B
}
func Fn10999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, u, ak, al, am, an, q, v, G, ao, H, I, J, K, L int32
	var N, ap, w, x, O, P, Q, aq, ar, as, at, c, au, av, R, S int32
	var r, T, aw, ax, ay, U, j, d, az, aA, V, k, W, s, X, y int32
	var z, A, Y, Z, aB, i, aC, B, aa, C, aD, ab, f, aE, n, o int32
	var p, aF, aG, ac, ad, aH, aI, ae, af, h, g, e, aJ, aK, ag, t int32
	var ah, ai, aL, aM, aN, l, D, E, aO, aP, aQ, F int32
	var aR int64
	_, _ = ao, aO
	aj = m.G0
	b = aj - 128
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, _consts[101]))
	if u <= -1 {
		goto h
	}
	ak = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = u + 1
	al = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if al == ak {
		goto i
	}
	am = 0
	an = m.G0
	q = an - 16
	m.G0 = q
	v = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if v == 1 {
		goto j
	}
	G = v
k:
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(G)
	if v != 1 {
		goto c
	}
	ao = 0
	H = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	I = 1
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(H)
	if H == I {
		goto l
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[106]))
	if K == J {
		goto m
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[107]))
	ap = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, _consts[108])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[106])) = L
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(L)
	w = J
n:
	x = *(*int32)(unsafe.Add(a, uint32(N+w)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = P
	if P != 0 {
		goto f
	}
	Fn2144(m, x)
	a = m.M
f:
	Q = w + 4
	if K<<2 != Q {
		w = Q
		goto n
	}
	if ap == 0 {
		goto c
	}
	Fn12725(m, N)
	a = m.M
c:
	m.G0 = q + 16
i:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	Fn8609(m, b+88, 19593928, l1, l2, b, 2)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if aR != 1 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+120))
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	h = at
	g = as
	e = ar
a:
	if h != 1 {
		goto p
	}
	if g != 0 {
		goto q
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = aK + 88
	t = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = e
	if t == aJ {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		goto d
	}
	Fn2144(m, t)
	a = m.M
d:
	E = 0
g:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = aP + -1
	m.G0 = b + 128
	return E
r:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aQ = m.G0
	F = aQ - 16
	m.G0 = F
	if u != -1 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, F+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	G = am
	goto k
m:
	aq = 0
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(aq)
	goto c
l:
	Fn10203(m, q+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	D = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c
	E = D
	goto g
o:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if av&4 != 0 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, _consts[151]))
	if 1073741823 < R {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = R + 1
w:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
x:
	r = Fn12723(m, 8)
	a = m.M
	if r == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 20216096
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(T)
	Fn8641(m, b+16, 19593900, 4, b+88)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h = ay
	g = ax
	e = aw
	goto a
b:
	Fn8599(m, b+88, 20217688, l0)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aE != 1 {
		goto t
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+120))
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[101]))
	if aF < aG {
		goto y
	}
	Fn8601(m, c)
	a = m.M
e:
	if f == 0 {
		h = p
		g = o
		e = n
		goto a
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[101]))
	if aH < aI {
		goto z
	}
	Fn8601(m, f)
	a = m.M
	h = p
	g = o
	e = n
	goto a
A:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		C = B
		goto B
	}
	aa = B + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	C = aa
B:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aD == 0 {
		goto C
	}
	f = d
	goto b
u:
	aB = m.G0
	i = aB - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19759420
	aC = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn11145(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
D:
	j = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d == j {
		f = j
		goto b
	}
	if d == 20198636 {
		f = j
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+87)))
	if aA&32 != 0 {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, _consts[152]))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = V + 1
E:
	k = b + 88
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
F:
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
H:
	Fn8641(m, b+56, 19593904, 6, b+88)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		h = A
		g = z
		e = y
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		h = A
		g = z
		e = y
		goto a
	}
	Fn2144(m, c)
	a = m.M
	h = A
	g = z
	e = y
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(X)
	goto H
C:
	if 1073741823 < C {
		f = j
		goto b
	}
	ab = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		f = j
		goto b
	}
	Fn2144(m, d)
	a = m.M
	f = j
	goto b
y:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto e
	}
	Fn2144(m, c)
	a = m.M
	goto e
z:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		h = p
		g = o
		e = n
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		h = p
		g = o
		e = n
		goto a
	}
	Fn2144(m, f)
	a = m.M
	h = p
	g = o
	e = n
	goto a
p:
	aN = m.G0
	l = aN - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(l))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(l)
	Fn8594(m, 16780778, l+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aL = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(e+12)))
	Fn8567(m, g, aL, aM)
	a = m.M
	E = 0
	goto g
s:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11250(m *base.Module, l0 int32) int32 {
	a := m.M
	var aZ, b, Y, a0, a1, a2, a3, x, Z, ao, a4, ap, aq, ar, as, at int32
	var au, a5, aa, ab, av, aw, ax, a6, a7, s, y, a8, ay, az, t, g int32
	var f, aA, ac, d, z, A, B, aB, a9, ba, ad, bb, ae, aC, aD, bc int32
	var C, af, aE, bd, ag, be, ah, bf, ai, u, D, bg, aF, v, bh, E int32
	var bi, bj, bk, F, bl, bm, G, aj, bn, bo, aG, bp, k, bq, ak, br int32
	var bs, aH, H, bt, bu, bv, bw, l, aI, aJ, bx, by, bz, bA, I, aK int32
	var bB, aL, e, bC, n, J, aM, bD, bE, bF, bG, bH, bI, bJ, o, K int32
	var aN, aO, L, bK, bL, i, bM, bN, bO, N, aP, aQ, O, bP, bQ, aR int32
	var P, bR, bS, bT, al, Q, bU, bV, bW, p, R, aS, bX, bY, bZ, b0 int32
	var q, b1, b2, am, b3, j, S, T, U, b4, b5, r, V, w, b6, b7 int32
	var aT, W, aU, aV, b8, b9, an, ca, cb int32
	var h, c, cc, cd, ce, X, cf, cg, ch, ci, aW, aX, cj, ck, cl, cm int64
	var cn, aY int64
	_, _ = a4, ca
	aZ = m.G0
	b = aZ - 144
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, _consts[101]))
	if Y <= -1 {
		goto s
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = Y + 1
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if a1 == a0 {
		goto t
	}
	a2 = 0
	a3 = m.G0
	x = a3 - 16
	m.G0 = x
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if Z == 1 {
		goto u
	}
	ao = Z
v:
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(ao)
	if Z != 1 {
		goto e
	}
	a4 = 0
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	aq = 1
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(x)+15)) = uint8(ap)
	if ap == aq {
		goto w
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[106]))
	if as == ar {
		goto x
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[107]))
	a5 = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, _consts[108])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[106])) = at
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(at)
	aa = ar
y:
	ab = *(*int32)(unsafe.Add(a, uint32(au+aa)))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw
	if aw != 0 {
		goto k
	}
	Fn2144(m, ab)
	a = m.M
k:
	ax = aa + 4
	if as<<2 != ax {
		aa = ax
		goto y
	}
	if a5 == 0 {
		goto e
	}
	Fn12725(m, au)
	a = m.M
e:
	m.G0 = x + 16
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = a7
z:
	if s == -1 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a8 = base.B2i32(y == s)
	if y == s {
		goto B
	}
	ay = y
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ay
	if a8 == 0 {
		s = y
		goto z
	}
	az = 16
	t = b + az
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+az)))
	if f == 0 {
		goto l
	}
	aA = f + -7
	if uint32(f) < uint32(aA) {
		goto D
	}
	ac = aA
E:
	d = 0
F:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g+d))))
	A = base.I32_extend8_s(z)
	if A < 0 {
		goto G
	}
	if ((g+3)&-4-g-d)&3 != 0 {
		goto H
	}
	if uint32(ac) <= uint32(d) {
		u = d
		goto m
	}
	B = d
I:
	aB = g + B
	a9 = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(aB)))
	if (a9|ba)&-2139062144 != 0 {
		u = B
		goto m
	}
	ad = B + 8
	if uint32(ad) < uint32(ac) {
		B = ad
		goto I
	}
	u = ad
m:
	if uint32(f) <= uint32(u) {
		v = u
		goto b
	}
	D = u
J:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(g+D))))
	if bg < 0 {
		v = D
		goto b
	}
	aF = D + 1
	if f != aF {
		D = aF
		goto J
	}
l:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
K:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bh != 1 {
		goto L
	}
	E = Fn12723(m, 8)
	a = m.M
	if E == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 13
	*(*int32)(unsafe.Add(a, uint32(E))) = 19760000
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bi + -1
	V = E
	w = 19760016
n:
	if V != 0 {
		goto N
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = b7 + 88
	W = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = w
	if W == b6 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aU {
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aV
	if aV != 0 {
		goto f
	}
	Fn2144(m, W)
	a = m.M
f:
	an = 0
o:
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = cb + -1
	m.G0 = b + 144
	return an
c:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b4 + -1
	if U == 1 {
		V = S
		w = T
		goto n
	}
	b5 = m.G0
	r = b5 - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(r))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(r)
	Fn8594(m, 16780778, r+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn8570(m, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	b3 = m.G0
	j = b3 - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(j))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 143
	aY = 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aY)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aY)%64) | base.I64_extend_i32_u(j)
	Fn8594(m, 16780435, j+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	b2 = m.G0
	am = b2 - 16
	m.G0 = am
	if Y != -1 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, am+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ao = a2
	goto v
x:
	a6 = 0
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(a6)
	goto e
w:
	Fn10203(m, x+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	bm = 0
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	aj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[153])))
	if aj == bm {
		goto S
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[153]))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[154]))) = bo + -1
	k = aj
T:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(k))) = X
	*(*int32)(unsafe.Add(a, uint32(k+28))) = 127
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(k+32))) = uint8(bq)
	ak = k
U:
	if ak != 0 {
		goto V
	}
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = bs + 88
	H = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = br
	if H == 0 {
		goto W
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bu = *(*int32)(unsafe.Add(a, _consts[103]))
	if bu == 2 {
		goto X
	}
	bv = 0
	bw = m.G0
	l = bw - 16
	m.G0 = l
	aI = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = bv
	aJ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b + 143
	bx = *(*int32)(unsafe.Add(a, _consts[103]))
	if bx != 2 {
		goto Y
	}
	Fn4273(m, aJ)
	a = m.M
	by = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = aI
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if bz == by {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	m.G0 = l + 16
X:
	bA = *(*int32)(unsafe.Add(a, _consts[104]))
	if bt == bA {
		goto O
	}
	I = b + 104
	aK = 0
	bB = m.G0
	aL = 48
	e = bB - aL
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aK)
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bC)
	Fn11411(m, e+36, e+47)
	a = m.M
	cf = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(I))) = ci
	m.G0 = e + aL
Z:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	S = bE
	T = bD
	U = bF
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	bj = Fn8815(m, b+16, 19766285, 24)
	a = m.M
	if bj != 0 {
		goto Q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	cc = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cc
	F = Fn12723(m, 12)
	a = m.M
	if F == 0 {
		goto P
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bl
	cd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(F))) = cd
	V = F
	w = 19765380
	goto n
B:
	ay = s + 1
	goto C
D:
	ac = 0
	goto E
b:
	if uint32(v) < uint32(f) {
		d = v
		goto F
	}
	goto l
H:
	v = d + 1
	goto b
G:
	h = 1103806595072
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[155]))))
	switch bb + -2 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	default:
		c = h
	}
a:
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = c | base.I64_extend_i32_u(d)
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto K
g:
	v = ai + 1
	goto b
d:
	ah = d + 2
	if uint32(f) <= uint32(ah) {
		c = 0
		goto a
	}
	bf = int32(*(*int8)(unsafe.Add(a, uint32(g+ah))))
	if bf <= -65 {
		ai = ah
		goto g
	}
	c = 2203318222848
	goto a
ad:
	af = int32(*(*int8)(unsafe.Add(a, uint32(g+aD))))
	switch z + -240 {
	case 0:
		goto ae
	default:
	case 4:
		goto af
	}
	if 2 < uint32((A+15)&255) {
		c = h
		goto a
	}
	if af < -64 {
		goto h
	}
	c = h
	goto a
ag:
	C = int32(*(*int8)(unsafe.Add(a, uint32(g+aC))))
	switch z + -224 {
	case 0:
		goto ah
	default:
	case 13:
		goto ai
	}
	if uint32((A+31)&255) < 12 {
		goto aj
	}
	if A&-2 != -18 {
		c = h
		goto a
	}
	if C < -64 {
		goto d
	}
	c = h
	goto a
ak:
	bc = int32(*(*int8)(unsafe.Add(a, uint32(g+ae))))
	if -65 < bc {
		c = h
		goto a
	}
	ai = ae
	goto g
ac:
	aD = d + 1
	if uint32(aD) < uint32(f) {
		goto ad
	}
	c = 0
	goto a
ab:
	aC = d + 1
	if uint32(aC) < uint32(f) {
		goto ag
	}
	c = 0
	goto a
aa:
	ae = d + 1
	if uint32(ae) < uint32(f) {
		goto ak
	}
	c = 0
	goto a
ai:
	if -97 < C {
		c = h
		goto a
	}
	goto d
ah:
	if C&-32 == -96 {
		goto d
	}
	c = h
	goto a
aj:
	if C < -64 {
		goto d
	}
	c = h
	goto a
h:
	aE = d + 2
	if uint32(aE) < uint32(f) {
		goto al
	}
	c = 0
	goto a
af:
	if -113 < af {
		c = h
		goto a
	}
	goto h
ae:
	if uint32((af+112)&255) < 48 {
		goto h
	}
	c = h
	goto a
al:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(g+aE))))
	if !(bd <= -65) {
		c = 2203318222848
		goto a
	}
	ag = d + 3
	if uint32(f) <= uint32(ag) {
		c = 0
		goto a
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(g+ag))))
	if be < -64 {
		ai = ag
		goto g
	}
	c = 3302829850624
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	bG = Fn8682(m, b+16, 19761224, 17041185, b+8)
	a = m.M
	aW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if bG == 0 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	if base.I32_wrap_i64(aW)&1 == 0 {
		goto an
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if K == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aO
	if aO != 0 {
		goto i
	}
	Fn2144(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	bK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[154])))
	if bK != 0 {
		goto ao
	}
	bL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(o))) = bL
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[154]))) = 1
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[153]))) = o
ap:
	S = bI
	T = bH
	U = bJ
	goto c
S:
	aG = Fn2362(m, 36)
	a = m.M
	if aG != 0 {
		k = aG
		goto T
	}
	bp = Fn4137(m)
	a = m.M
	ak = bp
	goto U
W:
	n = b + 104
	J = Fn12722(m, 8)
	a = m.M
	if J != 0 {
		goto aq
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn11406(m, l+4)
	a = m.M
	goto p
aq:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(J))) = 19765396
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aM)
	goto Z
ar:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b1 + -1
	an = aR
	goto o
an:
	b0 = m.G0
	q = b0 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 14
	*(*int32)(unsafe.Add(a, uint32(q))) = 19765224
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(q)
	Fn8594(m, 16780778, q+8, 19765240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if base.I32_wrap_i64(aW)&1 == 0 {
		goto as
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if N == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aQ
	if aQ != 0 {
		goto j
	}
	Fn2144(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	bP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[154])))
	if bP != 0 {
		goto at
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[154]))) = 1
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[153]))) = i
au:
	S = bN
	T = bM
	U = bO
	goto c
q:
	goto ap
ao:
	Fn2365(m, o)
	a = m.M
	goto q
as:
	aR = Fn3011(m, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	bR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[154])))
	if bR != 0 {
		goto av
	}
	bS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[154]))) = 1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[153]))) = i
aw:
	if aR != 0 {
		goto ar
	}
	bT = m.G0
	al = bT - 16
	m.G0 = al
	Q = Fn4125(m)
	a = m.M
	if Q == 0 {
		aX = 0
		goto ax
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bV = *(*int32)(unsafe.Add(a, _consts[103]))
	if bV == 2 {
		goto ay
	}
	Fn8564(m, al+15)
	a = m.M
ay:
	bW = *(*int32)(unsafe.Add(a, _consts[104]))
	if bU == bW {
		goto az
	}
	Fn8565(m, b+104, Q)
	a = m.M
	aX = 1
ax:
	*(*int64)(unsafe.Add(a, uint32(b+96))) = aX
	m.G0 = al + 16
	cj = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if cj != 1 {
		goto aA
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
aB:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	S = bY
	T = bX
	U = bZ
	goto c
r:
	goto au
at:
	Fn2365(m, i)
	a = m.M
	goto r
av:
	Fn2365(m, i)
	a = m.M
	goto aw
az:
	Fn8570(m, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	p = b + 64
	R = Fn12722(m, 8)
	a = m.M
	if R != 0 {
		goto aC
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(R))) = 19765396
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+28)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aS)
	goto aD
R:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	b8 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	Fn8567(m, V, b8, b9)
	a = m.M
	an = 0
	goto o
}
func Fn11374(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, i, U, V, c, W, X, g, e, d, h, z, f, j, k int32
	var A, B, C, Y, D, Z, aa, E, ab, F, l, ac, G, ad, ae, n int32
	var af, ag, ah, ai, H, o, p, aj, q, I, ak, al, J, K, L, N int32
	var O, P, am, an, Q, ao, ap, R, r, s, t, u, S, v, w, x int32
	var y, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	T = m.G0
	b = T - 32
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if i != 1 {
		goto k
	}
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if U != 0 {
		V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		Fn12726(m, V)
		a = m.M
	}
a:
	m.G0 = b + 32
	return
k:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	switch c {
	default:
	case 1:
		goto l
	case 2:
		goto m
	}
	if i == 0 {
		goto e
	}
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(C) <= uint32(B) {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn11378(m, b+4, b+16, D, Z)
	a = m.M
	if B != 0 {
		F = D
		goto f
	}
g:
	l = 1
	if c == l {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ac != 0 {
		goto q
	}
	G = 1
r:
	n = G
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(n)
	ay = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	goto a
b:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aq == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn12726(m, ar)
	a = m.M
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(w)
	goto a
s:
	if uint32(p) < 4 {
		v = p
		w = q
		x = 0
		y = o
		goto c
	}
	Fn12726(m, o)
	a = m.M
	S = 0
	v = S
	w = q
	x = S
	y = 4
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(u)
	goto a
i:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11379(m, b+16, e, d)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if an != 0 {
		Fn12726(m, e)
		a = m.M
	}
	if Q != 0 {
		goto t
	}
	R = 1
u:
	r = ao
	s = ap
	t = Q
	u = R
	goto d
v:
	P = 0
	goto i
w:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11379(m, b+16, e, d)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if al != 0 {
		Fn12726(m, e)
		a = m.M
	}
	L = 4
	N = 1
	if uint32(L) <= uint32(K) {
		goto x
	}
	r = J
	s = K
	t = 0
	u = N
	goto d
y:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	Fn11379(m, b+16, g, h)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aj != 0 {
		Fn12726(m, g)
		a = m.M
	}
	q = 1
	if c == q {
		goto s
	}
	if H != 0 {
		goto z
	}
	I = 1
A:
	v = p
	w = I
	x = H
	y = o
	goto c
j:
	ag = 0
	az = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ah == ag {
		goto b
	}
	Fn12726(m, g)
	a = m.M
	goto b
B:
	switch c {
	default:
		P = 2
		goto i
	case 1:
		goto w
	case 2:
		goto v
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == h {
		goto C
	}
	A = base.B2i32(uint32(h) < uint32(d)) - base.B2i32(uint32(d) < uint32(h))
D:
	switch A & 255 {
	case 0:
		goto j
	case 1:
		goto y
	default:
		goto B
	}
m:
	if i == 0 {
		goto n
	}
	goto e
l:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	X = 2 - W
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(X)
	goto b
C:
	z = -4
	f = d << 2
E:
	if f == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+z+f)))
	k = *(*int32)(unsafe.Add(a, uint32(g+z+f)))
	if j == k {
		f = f + -4
		goto E
	}
	A = base.B2i32(uint32(k) < uint32(j)) - base.B2i32(uint32(j) < uint32(k))
	goto D
f:
	Fn12726(m, F)
	a = m.M
	goto g
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn11378(m, b+4, b+16, E, ab)
	a = m.M
	if C == 0 {
		goto g
	}
	F = E
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(ad) < 4 {
		n = l
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12726(m, ae)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 17179869184
	n = l
	goto h
q:
	G = c
	goto r
z:
	I = c
	goto A
x:
	Fn12726(m, J)
	a = m.M
	O = 0
	r = L
	s = O
	t = O
	u = N
	goto d
t:
	R = P
	goto u
}
func Fn11596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, a4, c, aa, g, s, k, ab, a5, h, f, a6, a7, t, a8, n int32
	var a9, i, u, ac, ba, ad, v, ae, bb, bc, bd, be, bf, w, af, ag int32
	var d, x, y, ah, ai, aj, ak, al, am, an, ao, z, ap, aq, ar, as int32
	var at, A, au, av, aw, ax, ay, az, o, p, B, C, q, r, aA, aB int32
	var aC, e, aD, bg, D, aE, aF, bh, aG, aH, E, bi, aI, bj, F, aJ int32
	var aK, aL, aM, aN, aO, aP, G, H, aQ, bk, bl, bm, bn, bo, aR, aS int32
	var aT, aU, aV, aW, I, J, aX, aY, aZ, a0, a1, a2, K, a3, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, b, bp, bq, l int32
	var br, bs, bt, bu, bv, bw, bx int64
	j = 0
	a4 = m.G0
	c = a4 - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 17179869184
	if l2 != 0 {
		goto c
	}
	aa = 1
	g = 0
	L = aa
	N = j
	O = aa
	P = g
	Q = g
	R = g
	S = g
	T = g
	U = g
	V = g
	W = g
	X = j
	Y = j
	Z = j
a:
	b = Fn12723(m, 52)
	a = m.M
	if b != 0 {
		goto d
	}
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	s = -1
	k = 0
	ab = 4
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	h = *(*int32)(unsafe.Add(a, uint32(a5)+24))
	f = Fn12723(m, 52)
	a = m.M
	if f == 0 {
		goto f
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+50)))
	*(*uint8)(unsafe.Add(a, uint32(f)+50)) = uint8(a6)
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+48)))
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(a7)
	br = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bw
	t = s + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != a8 {
		w = ab
		goto b
	}
	n = c + 12
	a9 = m.G0
	i = a9 - 16
	m.G0 = i
	u = 4
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ad = ac << 1
	if uint32(u) < uint32(ad) {
		goto g
	}
	v = u
h:
	ae = 4
	Fn11529(m, i+u, ac, ba, v, ae, ae)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bb != 1 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, bc, bd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = *(*int32)(unsafe.Add(a, uint32(ag)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+49)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+40))
	al = *(*int32)(unsafe.Add(a, uint32(d)+36))
	am = *(*int32)(unsafe.Add(a, uint32(d)+32))
	an = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+24))
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t != 0 {
		goto k
	}
	L = ah
	N = ai
	O = aj
	P = ak
	Q = al
	R = am
	S = an
	T = ao
	U = ap
	V = x
	W = y
	X = z
	Y = aq
	Z = ar
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(w+k))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s + 2
	af = k + 4
	if l2<<2 != af {
		s = t
		k = af
		ab = w
		goto e
	}
	goto j
l:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = bf
	goto b
g:
	v = ad
	goto h
i:
	be = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = be
	m.G0 = i + 16
	goto l
k:
	as = 1
	at = ah
	A = ai
	au = aj
	av = ak
	aw = al
	ax = am
	ay = an
	az = ao
	o = x
	p = y
	B = ap
	C = ag + 8
	q = aq
	r = ar
	aA = k + 0
	aB = y ^ as
	aC = x ^ as
m:
	e = *(*int32)(unsafe.Add(a, uint32(C+-4)))
	aD = 0
	if au&1 == aD {
		D = aD
		goto n
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	D = bg
n:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if B != 1 {
		aG = aE
		goto o
	}
	aF = 0
	if aE == aF {
		E = aF
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aG = base.B2i32(z != bh)
o:
	if aG != 0 {
		goto q
	}
	aH = B
r:
	E = aH
p:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aI = 0
	if at&1 == aI {
		F = aI
		goto s
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+49)))
	F = bj
s:
	aJ = A + bi
	if aB&1 == 0 {
		goto t
	}
	G = p
	H = r
	aQ = 1
u:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aC&1 == 0 {
		goto v
	}
	I = o
	J = q
	aX = 1
w:
	aY = bk | av
	aZ = bl | aw
	a0 = bm & ax
	a1 = bn & ay
	a2 = bo | az
	if uint32(aJ) < uint32(A) {
		goto x
	}
	K = aJ
y:
	a3 = aA + -4
	if a3 == 0 {
		L = F
		N = K
		O = D
		P = aY
		Q = aZ
		R = a0
		S = a1
		T = a2
		U = E
		V = I
		W = G
		X = z
		Y = J
		Z = H
		goto a
	}
	at = F
	A = K
	au = D
	av = aY
	aw = aZ
	ax = a0
	ay = a1
	az = a2
	o = I
	p = G
	B = E
	C = C + 4
	q = J
	r = H
	aA = a3
	aB = aQ
	aC = aX
	goto m
q:
	aH = 0
	goto r
t:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = p & base.B2i32(uint32(r) <= uint32(aK))
	if aL != 0 {
		goto z
	}
	aM = aK
A:
	if aL != 0 {
		goto B
	}
	aN = 1
C:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if aO != 0 {
		goto D
	}
	aP = 0
E:
	G = aP
	H = aM
	aQ = aO ^ 1
	goto u
z:
	aM = r
	goto A
B:
	aN = p
	goto C
D:
	aP = aN
	goto E
v:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = o & base.B2i32(uint32(aR) <= uint32(q))
	if aS != 0 {
		goto F
	}
	aT = aR
G:
	if aS != 0 {
		goto H
	}
	aU = 1
I:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aV != 0 {
		goto J
	}
	aW = 0
K:
	I = aW
	J = aT
	aX = aV ^ 1
	goto w
F:
	aT = q
	goto G
H:
	aU = o
	goto I
J:
	aW = aU
	goto K
x:
	K = -1
	goto y
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+50)) = uint8(L)
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	bx = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = bx
	bq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bq
	base.MemoryCopy(m, c+24, l0, int32(76))
	l = Fn12723(m, 100)
	a = m.M
	if l != 0 {
		*(*int64)(unsafe.Add(a, uint32(l))) = 4294967297
		base.MemoryCopy(m, l+8, c+24, int32(88))
		*(*int32)(unsafe.Add(a, uint32(l)+96)) = b
		m.G0 = c + 112
		return l
	}
	Fn11121(m, 100, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11671(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aF, d, p, aG, v, aH, aI, af, w, aJ, ag, ah, I, ai, J, aj int32
	var ak, aK, K, x, aL, b, n, aM, L, al, aN, am, an, aO, aP, aQ int32
	var y, aR, aS, ao, N, o, ap, e, f, q, aq, O, g, z, A, B int32
	var ar, aT, aU, P, aV, Q, as, at, aW, C, R, au, aX, S, aY, T int32
	var aZ, U, r, D, a0, av, s, a1, h, t, a2, a3, E, V, aw, u int32
	var W, ax, X, ay, a4, az, F, G, H, i, Y, aA, a5, k, aB, Z int32
	var aa, aC, a6, a7, j, aD, a8, a9 int32
	var ba, l, c, ab, ac, bb, bc, ad, aE, ae int64
	aF = m.G0
	d = aF - 32
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p == 0 {
		goto p
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aG != 1 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p != 1 {
		goto h
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if aH != aI {
		goto h
	}
	af = 1
	w = Fn12723(m, af)
	a = m.M
	if w == 0 {
		goto r
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aJ)
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ag
	e = af
	f = w
i:
	q = d + 16
	if e == 0 {
		goto j
	}
	aq = e + -7
	if uint32(e) < uint32(aq) {
		goto s
	}
	O = aq
t:
	g = 0
u:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f+g))))
	A = base.I32_extend8_s(z)
	if A < 0 {
		goto v
	}
	if ((f+3)&-4-f-g)&3 != 0 {
		goto w
	}
	if uint32(O) <= uint32(g) {
		r = g
		goto k
	}
	B = g
x:
	ar = f + B
	aT = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if (aT|aU)&-2139062144 != 0 {
		r = B
		goto k
	}
	P = B + 8
	if uint32(P) < uint32(O) {
		B = P
		goto x
	}
	r = P
k:
	if uint32(e) <= uint32(r) {
		s = r
		goto b
	}
	D = r
y:
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(f+D))))
	if a0 < 0 {
		s = D
		goto b
	}
	av = D + 1
	if e != av {
		D = av
		goto y
	}
j:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = Fn12723(m, 52)
	a = m.M
	if h == 0 {
		goto A
	}
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = ab
	t = 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = ab
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 0
	a2 = 257
	*(*uint16)(unsafe.Add(a, uint32(h)+49)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	a3 = a1 ^ t
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a8 != 0 {
		a9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		Fn12726(m, a9)
		a = m.M
	}
B:
	m.G0 = d + 32
	return
m:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = Fn12723(m, 52)
	a = m.M
	if j != 0 {
		goto C
	}
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k = Fn12723(m, 52)
	a = m.M
	if k == 0 {
		goto D
	}
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = ad
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aB
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(k))) = aE
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = ad
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = ad
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = Z
	*(*uint8)(unsafe.Add(a, uint32(k)+50)) = uint8(Z)
	*(*uint16)(unsafe.Add(a, uint32(k)+48)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	goto l
c:
	i = Fn12723(m, 52)
	a = m.M
	if i != 0 {
		goto E
	}
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	az = 1
	Fn11121(m, az, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	X = 1
	ay = -1
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(v+p<<(uint(X)%32)+ay))))
	F = base.B2i32(ay < a4)
	G = X
	H = X
	goto c
F:
	E = 1
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(V) < 128 {
		u = E
		goto o
	}
	if uint32(V) < 2048 {
		u = 2
		goto o
	}
	if uint32(V) < 65536 {
		goto G
	}
	aw = 4
H:
	u = aw
o:
	W = *(*int32)(unsafe.Add(a, uint32(x+p<<3+-4)))
	if 128 <= uint32(W) {
		goto I
	}
	F = E
	G = u
	H = 1
	goto c
q:
	K = d + 4
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = m.G0
	b = aL - 48
	m.G0 = b
	if p != 1 {
		goto J
	}
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	aM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if n == aM {
		goto K
	}
J:
	*(*int32)(unsafe.Add(a, uint32(K))) = -1
L:
	m.G0 = b + 48
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ao == -1 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(ao) <= uint32(o) {
		goto M
	}
	if o != 0 {
		goto N
	}
	Fn12726(m, N)
	a = m.M
	goto n
p:
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(ah)
	I = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 4294967296
	Fn11584(m, d+16)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	J = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if J == I {
		aa = I
		aC = ah
		goto m
	}
	aj = 1
	ak = -1
	aK = int32(*(*int8)(unsafe.Add(a, uint32(ai+J<<(uint(aj)%32)+ak))))
	aa = aj
	aC = base.B2i32(ak < aK)
	goto m
O:
	Fn8600(m, 20089860, 55, b+47, 20089844, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(n) < 128 {
		goto P
	}
	L = n&63 | -128
	al = int32(uint32(n) >> 6)
	if 2048 <= uint32(n) {
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(L)
	aN = al | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aN)
	y = 2
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 20089820
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	aR = Fn8815(m, b+28, b+12, y)
	a = m.M
	if aR != 0 {
		goto O
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aS
	ba = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(K))) = ba
	goto L
P:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	y = 1
	goto e
Q:
	am = int32(uint32(n) >> 12)
	an = al&63 | -128
	if !(65535 < uint32(n)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(L)
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(an)
		aO = am | 224
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aO)
		y = 3
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(an)
	aP = am&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(aP)
	aQ = int32(uint32(n)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aQ)
	y = 4
	goto e
M:
	if o == 0 {
		goto n
	}
	e = o
	f = N
	goto i
N:
	ap = Fn12728(m, N, o)
	a = m.M
	if ap != 0 {
		e = o
		f = ap
		goto i
	}
	Fn8571(m, 1, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	O = 0
	goto t
b:
	if uint32(s) < uint32(e) {
		g = s
		goto u
	}
	goto j
w:
	s = g + 1
	goto b
v:
	l = 1103806595072
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[155]))))
	switch aV + -2 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
		c = l
	}
a:
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = c | base.I64_extend_i32_u(g)
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	goto z
f:
	s = U + 1
	goto b
d:
	T = g + 2
	if uint32(e) <= uint32(T) {
		c = 0
		goto a
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(f+T))))
	if aZ <= -65 {
		U = T
		goto f
	}
	c = 2203318222848
	goto a
U:
	R = int32(*(*int8)(unsafe.Add(a, uint32(f+at))))
	switch z + -240 {
	case 0:
		goto V
	default:
	case 4:
		goto W
	}
	if 2 < uint32((A+15)&255) {
		c = l
		goto a
	}
	if R < -64 {
		goto g
	}
	c = l
	goto a
X:
	C = int32(*(*int8)(unsafe.Add(a, uint32(f+as))))
	switch z + -224 {
	case 0:
		goto Y
	default:
	case 13:
		goto Z
	}
	if uint32((A+31)&255) < 12 {
		goto aa
	}
	if A&-2 != -18 {
		c = l
		goto a
	}
	if C < -64 {
		goto d
	}
	c = l
	goto a
ab:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(f+Q))))
	if -65 < aW {
		c = l
		goto a
	}
	U = Q
	goto f
T:
	at = g + 1
	if uint32(at) < uint32(e) {
		goto U
	}
	c = 0
	goto a
S:
	as = g + 1
	if uint32(as) < uint32(e) {
		goto X
	}
	c = 0
	goto a
R:
	Q = g + 1
	if uint32(Q) < uint32(e) {
		goto ab
	}
	c = 0
	goto a
Z:
	if -97 < C {
		c = l
		goto a
	}
	goto d
Y:
	if C&-32 == -96 {
		goto d
	}
	c = l
	goto a
aa:
	if C < -64 {
		goto d
	}
	c = l
	goto a
g:
	au = g + 2
	if uint32(au) < uint32(e) {
		goto ac
	}
	c = 0
	goto a
W:
	if -113 < R {
		c = l
		goto a
	}
	goto g
V:
	if uint32((R+112)&255) < 48 {
		goto g
	}
	c = l
	goto a
ac:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(f+au))))
	if !(aX <= -65) {
		c = 2203318222848
		goto a
	}
	S = g + 3
	if uint32(e) <= uint32(S) {
		c = 0
		goto a
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(f+S))))
	if aY < -64 {
		U = S
		goto f
	}
	c = 3302829850624
	goto a
G:
	aw = 3
	goto H
I:
	if uint32(W) < 2048 {
		F = E
		G = u
		H = 2
		goto c
	}
	if uint32(W) < 65536 {
		goto ad
	}
	ax = 4
ae:
	F = E
	G = u
	H = ax
	goto c
ad:
	ax = 3
	goto ae
E:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = ac
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = ac
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = ac
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = aA
	*(*uint16)(unsafe.Add(a, uint32(i)+49)) = uint16(aA)
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bc
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a5
	goto B
D:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = ae
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = ae
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = ae
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = aD
	*(*uint16)(unsafe.Add(a, uint32(j)+49)) = uint16(aD)
	*(*uint8)(unsafe.Add(a, uint32(j)+48)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967298
	goto l
}
func Fn11809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, C, D, E, r, j, F, G, c, H, I, J, k int32
	var l, n, s, t, K, L, u, N, O, P, Q, R, S, v, o, T int32
	var U, V, W, p, X, q, Y, i, w, Z, aa, ab, h, ac, d, ad int32
	var ae, af, ag, e, ah, f, g int32
	var ai, aj, ak, x, al, am, y int64
	z = m.G0
	b = z - 96
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l1)+1700))
	B = *(*int32)(unsafe.Add(a, uint32(A)+324))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if uint32(C<<1) < uint32(l5) {
		goto f
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if D == 1 {
		goto g
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ai^2|aj == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if E == 2 {
		goto i
	}
	Fn11704(m, b+56, l1, l2+216, l3)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r != 2 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32(F) < 2 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+84)
	G = m.G0
	c = G - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16779917
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 96
	return
c:
	f = 0
	g = l3
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	y = 32
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(int32(4630))<<(uint(y)%64) | base.I64_extend_i32_u(b+88)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4956))<<(uint(y)%64) | base.I64_extend_i32_u(b+40)
	ag = m.G0
	e = ag - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 16778523
	ah = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn11712(m, b+8, l1, l2, l3, l4, l5)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = af
	g = ae
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+88)
	ac = m.G0
	d = ac - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 16779917
	ad = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8672(m, 19631636, 43, 19772728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8594(m, 19779544, 81, 19769236)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8672(m, 19631636, 43, 19772728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8594(m, 19779544, 81, 19769236)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if K == -1 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	if L != 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+1416))
	N = *(*int32)(unsafe.Add(a, uint32(u)+304))
	O = *(*int32)(unsafe.Add(a, uint32(u)+308))
	if N != O {
		goto e
	}
p:
	Fn11712(m, b+32, l1, l2, l3, l4, l5)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	f = Q
	g = P
	goto a
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if J == 0 {
		goto c
	}
	k = 1
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	n = l << (uint(k) % 32)
	s = n | k
	x = *(*int64)(unsafe.Add(a, uint32(b)+44))
	if uint32(l5) <= uint32(n) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l4+n<<2))) = base.I32_wrap_i64(x) + 1
q:
	if uint32(l5) <= uint32(s) {
		f = k
		g = l
		goto a
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l4+s<<2))) = base.I32_wrap_i64(int64(uint64(x)>>32)) + t
	f = t
	g = l
	goto a
j:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	goto b
k:
	Fn12726(m, j)
	a = m.M
	Fn11706(m, b+40, l1, l2, l3)
	a = m.M
	goto b
h:
	Fn11706(m, b+40, l1, l2, l3)
	a = m.M
	goto b
e:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if R == 1 {
		goto o
	}
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if al^2|am == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if S == 2 {
		goto n
	}
	Fn11704(m, b+56, l1, l2+216, l3)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v != 2 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 2 <= uint32(T) {
		goto m
	}
	Fn12726(m, o)
	a = m.M
	Fn11712(m, b+16, l1, l2, l3, l4, l5)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = V
	g = U
	goto a
r:
	if v == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	q = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	if uint32(i+1) < uint32(p) {
		goto d
	}
	if uint32(q) < uint32(i) {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	Fn11712(m, b+24, l1, l2, b+56, l4, l5)
	a = m.M
	w = 1
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Z == w {
		aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
		f = w
		g = aa
		goto a
	}
	ab = m.G0
	h = ab - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 19
	*(*int32)(unsafe.Add(a, uint32(h))) = 19775860
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(h)
	Fn8594(m, 16780778, h+8, 19775880)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aC, i, O, P, c, aD, d, aE, e, aF, b, Q, R, f, q, r int32
	var s, t, aG, S, l, T, U, V, W, X, aH, aI, u, Y, v, Z int32
	var g, w, x, y, z, A, aJ, aa, n, ab, ac, ad, ae, af, aK, aL int32
	var B, ag, C, ah, h, D, E, F, G, H, aM, ai, o, aj, ak, al int32
	var am, an, aN, aO, I, ao, k, aP, p, J, ap, aQ, aq, K, L, ar int32
	var as, at, au, j, N, av, aR, aw, aS, ax, aT, ay, aU, az, aV, aW int32
	var aA, aB int32
	aC = m.G0
	i = aC - 4112
	m.G0 = i
	O = -1
	if O < l0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 28
	aB = O
g:
	m.G0 = i + 4112
	return aB
f:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = P
	if l2 != 0 {
		goto h
	}
	c = i + 12
i:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 != 0 {
		goto j
	}
	d = i + 12
k:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if l3 != 0 {
		goto l
	}
	e = i + 12
m:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	b = i - ((aD+aE+aF)<<3+15)&-16
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q == 0 {
		v = P
		goto n
	}
	R = 0
	f = R
	q = R
o:
	r = *(*int32)(unsafe.Add(a, uint32(d+4+q<<2)))
	if l0 <= r {
		u = f
		goto p
	}
	if f != 0 {
		goto q
	}
	l = 0
r:
	if l != f {
		V = f
		W = l
		goto s
	}
	T = l
t:
	U = b + f<<3
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = r
	V = f + 1
	W = T
s:
	X = b + W<<3
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(X)+4)))
	aI = aH | 1
	*(*uint16)(unsafe.Add(a, uint32(X)+4)) = uint16(aI)
	u = V
p:
	Y = q + 1
	if Y != Q {
		f = u
		q = Y
		goto o
	}
	v = u
n:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z == 0 {
		C = v
		goto u
	}
	g = v
	w = 0
v:
	x = *(*int32)(unsafe.Add(a, uint32(c+4+w<<2)))
	if l0 <= x {
		B = g
		goto w
	}
	y = 0
	if g == y {
		n = y
		goto a
	}
	z = b
	A = y
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aJ == x {
		n = A
		goto a
	}
	aa = A + 1
	if g != aa {
		z = z + 8
		A = aa
		goto x
	}
	ab = g
y:
	ac = b + g<<3
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = x
	ad = g + 1
	ae = ab
z:
	af = b + ae<<3
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(af)+4)))
	aL = aK | 2
	*(*uint16)(unsafe.Add(a, uint32(af)+4)) = uint16(aL)
	B = ad
w:
	ag = w + 1
	if ag != Z {
		g = B
		w = ag
		goto v
	}
	C = B
u:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if ah == 0 {
		k = C
		goto A
	}
	h = C
	D = 0
B:
	E = *(*int32)(unsafe.Add(a, uint32(e+4+D<<2)))
	if l0 <= E {
		I = h
		goto C
	}
	F = 0
	if h == F {
		o = F
		goto b
	}
	G = b
	H = F
D:
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	if aM == E {
		o = H
		goto b
	}
	ai = H + 1
	if h != ai {
		G = G + 8
		H = ai
		goto D
	}
	aj = h
E:
	ak = b + h<<3
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = E
	al = h + 1
	am = aj
F:
	an = b + am<<3
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(an)+4)))
	aO = aN | 512
	*(*uint16)(unsafe.Add(a, uint32(an)+4)) = uint16(aO)
	I = al
C:
	ao = D + 1
	if ao != ah {
		h = I
		D = ao
		goto B
	}
	k = I
A:
	aP = Fn12438(m, b, k, l4, l5)
	a = m.M
	if aP < 0 {
		goto c
	}
	if k == 0 {
		goto G
	}
	J = b + 6
	ap = k
H:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if aQ&64 != 0 {
		goto I
	}
	aq = ap + -1
	if aq == 0 {
		goto J
	}
	J = J + 8
	ap = aq
	goto H
h:
	c = l2
	goto i
j:
	d = l1
	goto k
l:
	e = l3
	goto m
q:
	s = b
	t = 0
K:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if aG == r {
		l = t
		goto r
	}
	S = t + 1
	if f != S {
		s = s + 8
		t = S
		goto K
	}
	T = f
	goto t
a:
	if n != g {
		ad = g
		ae = n
		goto z
	}
	ab = n
	goto y
b:
	if o != h {
		al = h
		am = o
		goto F
	}
	aj = o
	goto E
d:
	aB = aA
	goto g
e:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = aV + aW + az
	goto d
J:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	L = i + 16
	if l3 != 0 {
		goto L
	}
	ar = L
M:
	if l2 != 0 {
		goto N
	}
	as = L
O:
	if l1 != 0 {
		goto P
	}
	at = L
Q:
	au = k
	j = b
R:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(j+6))))
	if N&1 == 0 {
		goto S
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(at+av<<2))) = aR
S:
	if N&2 == 0 {
		goto T
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(as+aw<<2))) = aS
T:
	if N&512 == 0 {
		goto U
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(ar+ax<<2))) = aT
U:
	ay = au + -1
	if ay != 0 {
		au = ay
		j = j + 8
		goto R
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	az = aU
	goto e
c:
	aA = -1
	goto d
G:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	az = p
	goto e
I:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8
	goto c
L:
	ar = l3 + 4
	goto M
N:
	as = l2 + 4
	goto O
P:
	at = l1 + 4
	goto Q
}
func Fn12724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, A, q, c, b, o, ab, ac, ad, B, ae, af, ag, p, j, C int32
	var f, r, ah, ai, k, D, E, F, G, H, g, l, s, n, I, J int32
	var d, K, L, aj, ak, al, am, t, u, N, an, e, O, P, v, Q int32
	var R, S, ao, w, T, U, i, x, V, W, X, ap, y, h, aq, Y int32
	var Z, aa int32
	_, _, _, _ = ac, af, ah, ak
	z = -8
	A = 15
	q = l0 + (z-l0)&A
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l2 | 3
	c = l1 + (z-l1)&A
	b = q + l2
	o = c - b
	ab = *(*int32)(unsafe.Add(a, _consts[158]))
	if c != ab {
		goto f
	}
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[158])) = b
	ad = *(*int32)(unsafe.Add(a, _consts[159]))
	B = ad + o
	*(*int32)(unsafe.Add(a, _consts[159])) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B | 1
b:
	return q + 8
f:
	ae = *(*int32)(unsafe.Add(a, _consts[160]))
	if c == ae {
		af = 0
		*(*int32)(unsafe.Add(a, _consts[160])) = b
		ag = *(*int32)(unsafe.Add(a, _consts[161]))
		p = ag + o
		*(*int32)(unsafe.Add(a, _consts[161])) = p
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = p | 1
		*(*int32)(unsafe.Add(a, uint32(b+p))) = p
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&3 != 1 {
		e = o
		O = j
		P = c
		goto g
	}
	C = j & -8
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 255 < uint32(j) {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != r {
		goto i
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = ai & base.I32_rotl(int32(-2), int32(uint32(j)>>3))
a:
	N = c + C
	an = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = C + o
	O = an
	P = N
g:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O & -2
	*(*int32)(unsafe.Add(a, uint32(b+e))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e | 1
	if 255 < uint32(e) {
		goto j
	}
	v = e & 248
	Q = v + 20543744
	R = *(*int32)(unsafe.Add(a, _consts[162]))
	S = int32(1) << (uint(int32(uint32(e)>>3)) % 32)
	if R&S != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[162])) = int32(int64(R) | int64(S))
	w = Q
l:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[163]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if f == c {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	d = f
c:
	if k == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = K << 2
	aj = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[164])))
	if c != aj {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[164]))) = d
	if d != 0 {
		goto d
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = al & base.I32_rotl(int32(-2), K)
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = f
	goto a
m:
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if E == 0 {
		goto o
	}
	G = E
	H = c + 20
p:
	l = G
	n = H
	g = l
	s = n
e:
	I = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if I != 0 {
		l = I
		n = g + 20
		g = l
		s = n
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if J != 0 {
		l = J
		n = g + 16
		g = l
		s = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	d = g
	goto c
q:
	d = 0
	goto c
o:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F == 0 {
		goto q
	}
	G = F
	H = c + 16
	goto p
d:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if t == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = d
r:
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = d
	goto a
n:
	am = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if am != c {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = d
t:
	if d == 0 {
		goto a
	}
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = d
	goto t
j:
	if 16777215 < uint32(e) {
		i = 31
		goto u
	}
	T = base.I32_clz(int32(uint32(e) >> 8))
	U = 1
	i = int32(uint32(e)>>(uint(38-T)%32))&U | T<<(uint(U)%32) ^ 62
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	x = i << 2
	V = *(*int32)(unsafe.Add(a, _consts[165]))
	W = int32(1) << (uint(i) % 32)
	if V&W != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[164]))) = b
	*(*int32)(unsafe.Add(a, _consts[165])) = int32(int64(V) | int64(W))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x + 20544008
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	goto b
k:
	ao = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[163])))
	w = ao
	goto l
v:
	if i == 31 {
		goto w
	}
	X = 25 - int32(uint32(i)>>1)
x:
	ap = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[164])))
	y = e << (uint(X) % 32)
	h = ap
y:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aq&-8 == e {
		goto z
	}
	Y = h + int32(uint32(y)>>29)&4
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if Z != 0 {
		y = y << 1
		h = Z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Y+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	goto b
w:
	X = 0
	goto x
z:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	goto b
}
